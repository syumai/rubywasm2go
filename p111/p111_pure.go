package p111

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p101"
	"unsafe"
)

func Fn57(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a3, a4, a5, a6, a7, s, a8, a9, ba, bb, bc, bd, be, c, e int32
	var aE, Q, h, f, g, bf, bg, bh, bi, bj, bk, bl, i, bm, j, bn int32
	var R, aa, z, S, T, d, A, bo, aF, bp, aG, bq, br, bs, aH, U int32
	var bt, aI, aJ, ab, t, u, bu, B, aK, ac, ad, ae, bv, aL, bw, bx int32
	var V, C, by, bz, W, bA, bB, bC, x, bD, af, bE, ag, aM, D, aN int32
	var aO, bF, aP, aQ, bG, bH, aR, bI, ah, aS, aT, bJ, aU, bK, E, F int32
	var G, H, I, bL, aV, bM, bN, bO, bP, bQ, ai, bR, bS, bT, J, aj int32
	var aW, bU, bV, bW, bX, bY, bZ, b0, ak, b1, b2, X, aX, b3, aY, aZ int32
	var b4, b5, b6, b7, al, b8, a0, b9, ca, a1, a2, cb, cc, cd, ce, cf int32
	var cg, am, ch, ci, cj, ck, cl, an, ao, ap, aq, ar, cm, cn, Y, co int32
	var cp, cq, y, K, L, N, O, P, cr, cs, ct, Z, as, at, au, av int32
	var aw, cu, cv, cw, ax, ay, az, aA, aB, aC, cx, cy, aD, cz, cA, cB int32
	var k, l, n, o, p, q, r, cC, cD, cE, cF, cG, cH, v, cI, cJ int32
	var cK int32
	w = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	c = l0
	e = l1
	aE = w
	Q = w
	h = w
	f = w
	g = w
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	i = w
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	j = base.B2i32(e == 0)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	T = j
	d = Q
	A = h
n:
	bo = m.G1
	if A != 0 {
		goto o
	}
	aF = 1
p:
	if aF != 0 {
		goto q
	}
	U = T
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	ab = U
	t = A
	u = f
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	ad = ab
	ae = g
v:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	V = ad
	C = ae
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	W = V
B:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	x = C
D:
	bD = m.G1
	if bD == 0 {
		goto E
	}
	E = W
	F = d
	G = t
	H = u
	I = x
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
	an = E
	ao = F
	ap = G
	aq = H
	ar = I
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	Y = c
K:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	y = Y
	K = an
	L = ao
	N = ap
	O = aq
	P = ar
c:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	Z = y
	as = K
	at = L
	au = N
	av = O
	aw = P
R:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	ax = Z
	ay = as
	az = at
	aA = au
	aB = av
	aC = aw
d:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	aD = ax
W:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 7) != 0 {
		goto X
	}
Y:
	cB = m.G1
	if cB == 0 {
		goto Z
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
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+24))
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = a8
	e = be
	aE = a9
	Q = ba
	h = bb
	f = bc
	g = bd
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = r
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	i = bl
	goto j
k:
	j = aE
	goto l
m:
	if j != 0 {
		E = j
		F = Q
		G = h
		H = f
		I = g
		goto b
	}
	if e&3 != 0 {
		E = j
		F = Q
		G = h
		H = f
		I = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&31 != 7 {
		E = j
		F = R
		G = h
		H = f
		I = g
		goto b
	}
	if R&8192 != 0 {
		goto aa
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 16385 <= uint32(aa) {
		an = j
		ao = aa
		ap = h
		aq = f
		ar = g
		goto I
	}
	z = aa
ab:
	if c == 0 {
		y = c
		K = j
		L = z
		N = h
		O = f
		P = g
		goto c
	}
	if c&3 != 0 {
		y = c
		K = j
		L = z
		N = h
		O = f
		P = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&2048 != 0 {
		y = c
		K = S
		L = z
		N = h
		O = f
		P = g
		goto c
	}
	T = S
	d = z
	A = base.B2i32(S&16415 != 16389)
	goto n
aa:
	z = int32(uint32(R)>>15) & 127
	goto ab
o:
	aF = bo
	goto p
q:
	bp = m.G1
	aG = 0
	if base.B2i32(bp == aG)|base.B2i32(i == aG) != 0 {
		goto ac
	}
ad:
	br = m.G1
	if br != 0 {
		goto ae
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = bs
af:
	U = aH
	goto r
ac:
	m.StepsLeft = b - 1
	Fn9551(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		k = c
		l = T
		n = d
		o = A
		p = f
		q = g
		r = 0
		goto a
	}
	goto ad
ae:
	aH = T
	goto af
s:
	if U&31 != 12 {
		Z = c
		as = U
		at = d
		au = A
		av = f
		aw = g
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = aI & -2
	ab = aJ
	t = aJ
	u = aI
	goto t
u:
	B = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = base.B2i32(B == 25404480)
	if B == 25404480 {
		V = B
		C = aK
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if ac != 0 {
		B = ac
		goto ag
	}
	ad = ac
	ae = aK
	goto v
w:
	m.StepsLeft = b - 1
	Fn5108(m, t, 25404480)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bw = m.G1
	if bw == aL {
		k = c
		l = ad
		n = d
		o = t
		p = u
		q = ae
		r = aL
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if u&1 != 0 {
		ax = c
		ay = V
		az = d
		aA = t
		aB = u
		aC = C
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bz != 0 {
		ax = c
		ay = V
		az = d
		aA = t
		aB = u
		aC = C
		goto d
	}
	W = d<<2 + 4
	goto B
C:
	m.StepsLeft = b - 1
	bB = Fn5807(m, W)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = c
		l = W
		n = d
		o = t
		p = u
		q = C
		r = 2
		goto a
	}
	x = bB
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	if d == 0 {
		goto e
	}
	af = e + 12
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bE & 8192
	aM = 0
	if d != 1 {
		goto ah
	}
	aS = aM
ai:
	aT = aS << 2
	if ag != 0 {
		goto aj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = bJ
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(aU+aT)))
	*(*int32)(unsafe.Add(a, uint32(aT+(x+4)))) = bK
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	m.StepsLeft = b
	return c
ah:
	D = 4
	aN = aM
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = D + x
	if ag != 0 {
		goto am
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = bF
an:
	aQ = 4
	bG = *(*int32)(unsafe.Add(a, uint32(aP+D-aQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bG
	if ag != 0 {
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = bH
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(aR+D)))
	*(*int32)(unsafe.Add(a, uint32(aO+aQ))) = bI
	ah = aN + 2
	if d&32766 != ah {
		D = D + 8
		aN = ah
		goto al
	}
	if d&1 == 0 {
		goto e
	}
	aS = ah
	goto ai
am:
	aP = af
	goto an
ao:
	aR = af
	goto ap
aj:
	aU = af
	goto ak
F:
	aV = 0
	bM = m.G1
	if bM == 2 {
		goto aq
	}
	J = e
	aj = 7
	aW = aV
ar:
	bU = m.G1
	if bU == 2 {
		goto as
	}
	ak = aV
at:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto au
	}
	X = base.B2i32(J != 10)
av:
	if X != 0 {
		goto aw
	}
	aX = 1
ax:
	if aX != 0 {
		goto ay
	}
az:
	b6 = m.G1
	if b6 == 0 {
		goto aA
	}
	al = X
aB:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(ak == 1) != 0 {
		goto aC
	}
aD:
	ca = m.G1
	if ca == 0 {
		goto aE
	}
aF:
	ck = m.G1
	if ck == 1 {
		k = c
		l = E
		n = F
		o = G
		p = H
		q = I
		r = 3
		goto a
	}
	goto G
aq:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	J = bR
	aj = bS
	aW = bT
	goto ar
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a2
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(am))) = J
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = a1
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	goto aF
as:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ak = b0
	goto at
au:
	X = aW
	goto av
aw:
	aX = b1
	goto ax
ay:
	b3 = m.G1
	aY = 0
	if base.B2i32(b3 == aY)|base.B2i32(ak == aY) != 0 {
		goto aG
	}
aH:
	b5 = m.G1
	if b5 == 0 {
		goto aI
	}
	goto az
aG:
	aZ = 0
	m.StepsLeft = b - 1
	Fn5098(m, 25280938, aZ)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		a1 = X
		a2 = aZ
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	b7 = Fn5112(m, J)
	a = m.M
	b = m.StepsLeft
	al = b7
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5111(m, J, al, aj)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b9 = m.G1
	if b9 == a0 {
		a1 = al
		a2 = a0
		goto f
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = cn
	goto K
L:
	m.StepsLeft = b - 1
	Fn5068(m, Y, 25273509, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = Y
		l = an
		n = ao
		o = ap
		p = aq
		q = ar
		r = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5212(m, y)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		k = y
		l = K
		n = L
		o = N
		p = O
		q = P
		r = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5109(m, Z, 25281636)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = Z
		l = as
		n = at
		o = au
		p = av
		q = aw
		r = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = cy
	goto W
X:
	m.StepsLeft = b - 1
	Fn5068(m, aD, 25286109, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = aD
		l = ay
		n = az
		o = aA
		p = aB
		q = aC
		r = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var D, ag, ah, ai, aj, ak, l, al, am, an, ao, b, t, f, u, ap int32
	var aq, ar, as, at, au, av, v, aw, ax, ay, n, az, E, aA, F, aB int32
	var aC, aD, aE, aF, G, g, o, H, I, aG, J, aH, aI, aJ, K, w int32
	var aK, aL, aM, aN, L, c, N, aO, d, O, aP, P, Q, R, aQ, S int32
	var aR, x, aS, y, aT, aU, p, aV, q, aW, aX, aY, h, aZ, i, a0 int32
	var a1, a2, a3, j, a4, T, U, V, a5, a6, a7, a8, a9, ba, r, bb int32
	var bc, bd int32
	var z, W, A, X, Y, Z, B, aa, C, ab, ac, k, s, ad, ae, af int64
	D = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	b = l0
	t = l1
	f = l2
	u = D
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	v = D
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	n = t
h:
	az = m.G1
	if n != 0 {
		goto i
	}
	E = 1
j:
	if E != 0 {
		goto k
	}
l:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = f >> 1
	o = G
	H = base.B2i32(19 < uint32(aF-G))
n:
	if H != 0 {
		goto o
	}
	I = 1
p:
	if I != 0 {
		goto q
	}
	w = o
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
t:
	m.StepsLeft = e
	return
c:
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
	t = am
	f = an
	u = ao
	goto d
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = V
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = u
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	m.StepsLeft = e
	return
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
	ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+41)))
	n = base.B2i32(ay != 1)
	goto h
i:
	E = az
	goto j
k:
	aA = m.G1
	F = 0
	if base.B2i32(aA == F)|base.B2i32(v == F) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	goto l
u:
	m.StepsLeft = e - 1
	Fn239(m, b, f)
	a = m.M
	e = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		T = n
		U = f
		V = 0
		goto b
	}
	goto v
w:
	m.StepsLeft = e
	return
m:
	g = n
	o = f
	H = u
	goto n
o:
	I = aD
	goto p
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(v == 1) != 0 {
		goto x
	}
y:
	aI = m.G1
	if aI != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = aJ
A:
	w = K
	goto r
x:
	m.StepsLeft = e - 1
	Fn226(m, b, 20)
	a = m.M
	e = m.StepsLeft
	J = 1
	aH = m.G1
	if aH == J {
		T = g
		U = o
		V = J
		goto b
	}
	goto y
z:
	K = o
	goto A
s:
	if g < 0 {
		goto B
	}
	c = g
	N = w
C:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aO + N
	if uint32(c) <= 99 {
		goto D
	}
	z = base.I64_extend_i32_u(c)
	if uint32(c) <= 999999 {
		goto E
	}
	if uint32(c) <= 99999999 {
		goto F
	}
	ac = z * 1441151881
	k = 57
	h = 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ac)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aZ)
	i = d - base.B2i32(uint32(c) < 1000000000)
	s = 100
	ad = ac & 144115188075855871 * s
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(a0)
	ae = ad & 144115188075855868 * s
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a1)
	af = ae & 144115188075855856 * s
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a2)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af&144115188075855808*s)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(a3)
	j = i + 10
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j - a4
	goto t
B:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = 45
	*(*uint8)(unsafe.Add(a, uint32(aL+w))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	c = 0 - g
	N = L
	goto C
D:
	O = 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(O)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aP)
	if uint32(c) < 10 {
		goto G
	}
	P = 2
H:
	j = d + P
	goto a
G:
	P = O
	goto H
E:
	if !(uint32(c) <= 9999) {
		W = z * 429497
		A = 32
		x = 1
		aS = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(A)%64)))<<(uint(x)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aS)
		y = d - base.B2i32(uint32(c) < 100000)
		X = 100
		Y = W & 4294967295 * X
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(A)%64)))<<(uint(x)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(aT)
		aU = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y&4294967292*X)>>(uint(A)%64)))<<(uint(x)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(aU)
		j = y + 6
		goto a
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(c), float64(167773.16)))
	R = 23
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&510)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aQ)
	S = d - base.B2i32(uint32(c) < 1000)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Q&16777215*100)>>(uint(R)%32))&254)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(aR)
	j = S + 4
	goto a
F:
	Z = z * 281474977
	p = 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Z)>>48))<<(uint(p)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aV)
	q = d - base.B2i32(uint32(c) < 10000000)
	B = 100
	aa = int64(uint64(Z)>>16) & 4294967295 * B
	C = 32
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aa)>>(uint(C)%64)))<<(uint(p)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aW)
	ab = aa & 4294967292 * B
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ab)>>(uint(C)%64)))<<(uint(p)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ab&4294967280*B)>>(uint(C)%64)))<<(uint(p)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aY)
	j = q + 8
	goto a
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bu, bv, bw, bx, by, k, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var g, d, c, P, aC, aD, ai, q, r, bI, bJ, bK, bL, bM, bN, bO int32
	var l, bP, bQ, aE, bR, Q, n, bS, aF, aj, bT, bU, bV, bW, bX, R int32
	var bY, bZ, b0, b1, ak, S, aG, aH, b2, b3, b4, b5, b6, b7, b8, aI int32
	var b9, ca, al, aJ, am, an, cb, aK, aL, cc, cd, aM, ce, cf, cg, ch int32
	var ci, cj, ck, T, cl, cm, cn, aN, co, h, cp, s, cq, cr, G, cs int32
	var aO, ct, aP, cu, cv, cw, aQ, e, cx, cy, aR, aS, ao, i, j, cz int32
	var U, ap, aq, cA, cB, cC, aT, cD, aU, cE, ar, cF, cG, E, o, cH int32
	var aV, cI, cJ, f, cK, as, cL, V, W, cM, aW, cN, aX, cO, cP, cQ int32
	var cR, cS, aY, cT, cU, D, aZ, cV, cW, cX, cY, cZ, c0, c1, a0, c2 int32
	var c3, at, c4, c5, au, c6, a1, a2, c7, c8, a3, a4, c9, da, db, dc int32
	var dd, de, df, a5, dg, dh, di, a6, dj, X, dk, dl, a7, av, Y, dm int32
	var a8, dn, a9, ba, Z, aa, t, do, dp, dq, bb, ab, bc, bd, dr, ds int32
	var dt, du, be, aw, dv, dw, dx, bf, dy, bg, bh, bi, bj, bk, bl, dz int32
	var H, I, F, J, K, L, dA, dB, dC, ac, ad, N, ae, af, ag, dD int32
	var bm, dE, dF, dG, dH, dI, ax, dJ, dK, dL, O, ay, bn, dM, dN, dO int32
	var dP, dQ, dR, dS, az, dT, dU, ah, bo, dV, bp, bq, dW, dX, dY, dZ int32
	var aA, d0, br, d1, d2, bs, bt, d3, d4, d5, d6, d7, d8, aB, d9, ea int32
	var eb, ec, ed, u, v, w, x, y, z, A, B, ee, ef, eg, eh, ei int32
	var ej, p, ek, el, em int32
	C = 0
	bu = m.G1
	if bu == 2 {
		goto g
	}
	g = l0
	d = l1
	c = l2
	P = C
	aC = C
	aD = C
	ai = C
	q = C
	r = C
h:
	bI = m.G1
	if bI == 2 {
		goto i
	}
	l = C
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	Q = aC
	n = aD
l:
	bS = m.G1
	aF = 0
	if base.B2i32(bS == aF)|base.B2i32(l == aF) != 0 {
		goto m
	}
	h = ai
n:
	cp = m.G1
	if cp != 0 {
		goto o
	}
	s = base.B2i32(h == 0)
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	G = P
r:
	cs = m.G1
	if G != 0 {
		goto s
	}
	aO = 1
t:
	if aO != 0 {
		goto u
	}
	e = G
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	ao = s
	i = q
	j = r
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	aq = ao
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	aT = aq
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	E = d
	o = aT
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	f = e
H:
	cK = m.G1
	if cK == 0 {
		goto I
	}
	V = E
	W = c
J:
	cM = m.G1
	if W != 0 {
		goto K
	}
	aW = 1
L:
	if aW != 0 {
		goto M
	}
	av = V
	Y = f
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	Z = av
	aa = W
	t = Y
P:
	do = m.G1
	dp = m.G1
	if dp != 0 {
		goto Q
	}
	if Z != 0 {
		bf = Z
		goto R
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = bb
	bc = base.B2i32(uint32(t) <= uint32(dq-bb))
S:
	if bc != 0 {
		goto T
	}
	bd = 1
U:
	if bd != 0 {
		goto V
	}
	aw = ab
W:
	dv = m.G1
	if dv == 0 {
		goto X
	}
Y:
	bf = aw
R:
	dy = m.G1
	if dy == 0 {
		goto Z
	}
aa:
	bg = bf
	bh = aa
	bi = t
	bj = o
	bk = i
	bl = j
ab:
	dz = m.G1
	if dz == 0 {
		goto ac
	}
	H = bg
	I = bh
	F = bi
	J = bj
	K = bk
	L = bl
b:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
ae:
	dC = m.G1
	if dC == 0 {
		goto af
	}
	ac = H
	ad = I
	N = F
	ae = J
	af = K
	ag = L
c:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 7) != 0 {
		goto ag
	}
ah:
	ed = m.G1
	if ed == 0 {
		goto ai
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
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = bz
	d = bH
	c = bA
	P = bB
	aC = bC
	aD = bD
	ai = bE
	q = bF
	r = bG
	goto h
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = B
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = A
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 36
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
	l = bO
	goto j
k:
	bQ = m.G0
	aE = bQ - 16
	m.G0 = aE
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = bR
	n = aE
	goto l
m:
	aj = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	ak = c
	S = Q
	aG = aj
	aH = aj
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	aI = aj
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	am = aG
	an = aH
ao:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(aI == aK) != 0 {
		goto ap
	}
	aM = S
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	co = m.G1
	if co == 1 {
		u = d
		v = c
		w = P
		x = Q
		y = ai
		z = q
		A = r
		B = 0
		goto a
	}
	h = aN
	goto n
aj:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ak = bY
	S = bZ
	aG = b1
	aH = b0
	goto ak
as:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aL
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ak
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = am
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aN = 0
	goto d
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aI = b8
	goto am
an:
	ca = m.G0
	al = ca - 16
	m.G0 = al
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aJ
	am = aJ
	an = al
	goto ao
ap:
	aL = 0
	m.StepsLeft = b - 1
	cc = Fn10881(m, am, ak, S, aL)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto as
	}
	aM = cc
	goto aq
ar:
	m.G0 = an + 16
	aN = aM
	goto d
o:
	s = Q
	goto p
q:
	if s != 0 {
		bg = d
		bh = c
		bi = P
		bj = s
		bk = q
		bl = r
		goto ab
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = cr
	goto r
s:
	aO = cs
	goto t
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 1) != 0 {
		goto at
	}
au:
	cv = m.G1
	if cv != 0 {
		goto av
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = cw
aw:
	e = aQ
	goto v
at:
	m.StepsLeft = b - 1
	Fn241(m, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cu = m.G1
	if cu == aP {
		u = d
		v = c
		w = G
		x = s
		y = h
		z = q
		A = r
		B = aP
		goto a
	}
	goto au
av:
	aQ = G
	goto aw
w:
	if e == 0 {
		H = d
		I = c
		F = e
		J = s
		K = q
		L = r
		goto b
	}
	if e&3 != 0 {
		H = d
		I = c
		F = e
		J = s
		K = q
		L = r
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if cy&31 != 12 {
		H = d
		I = c
		F = e
		J = s
		K = q
		L = r
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = aR & -2
	ao = aS
	i = aR
	j = aS
	goto x
y:
	U = ao
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 25589200 {
		aT = U
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if ap != 0 {
		U = ap
		goto ax
	}
	aq = ap
	goto z
A:
	m.StepsLeft = b - 1
	Fn5108(m, j, 25589200)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		u = d
		v = c
		w = e
		x = aq
		y = h
		z = i
		A = j
		B = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aU = e + 20
	if i&1 == 0 {
		goto ay
	}
	ar = aU
az:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	E = cG
	o = ar
	goto F
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	ar = cE
	goto az
G:
	aV = 1
	m.StepsLeft = b - 1
	cI = Fn10868(m, c, E, aV, n)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aV {
		u = E
		v = c
		w = e
		x = o
		y = h
		z = i
		A = j
		B = 3
		goto a
	}
	f = cI
	goto H
I:
	if f == 0 {
		ac = E
		ad = c
		N = f
		ae = o
		af = i
		ag = j
		goto c
	}
	if f&3 != 0 {
		ac = E
		ad = c
		N = f
		ae = o
		af = i
		ag = j
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&31 != 5 {
		ac = as
		ad = c
		N = f
		ae = o
		af = i
		ag = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	cL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	V = as
	W = base.B2i32(cL == 0)
	goto J
K:
	aW = cM
	goto L
M:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 4) != 0 {
		goto aA
	}
	X = f
aB:
	dk = m.G1
	if dk != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	dl = *(*int32)(unsafe.Add(a, uint32(X)))
	a7 = dl
aD:
	av = a7
	Y = X
	goto N
aA:
	aX = 0
	cO = m.G1
	if cO == 2 {
		goto aE
	}
	D = f
	aZ = aX
aF:
	cV = m.G1
	if cV == 2 {
		goto aG
	}
	a0 = aX
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	at = aZ
aJ:
	c4 = m.G1
	if c4 == 0 {
		goto aK
	}
	au = at
aL:
	c6 = m.G1
	a1 = 0
	if base.B2i32(c6 == a1)|base.B2i32(a0 == a1) != 0 {
		goto aM
	}
	a3 = D
aN:
	a4 = a3
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dj = m.G1
	if dj == 1 {
		u = V
		v = W
		w = f
		x = o
		y = h
		z = i
		A = j
		B = 4
		goto a
	}
	X = a6
	goto aB
aE:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	cU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	D = cT
	aZ = cU
	goto aF
aQ:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = D
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	a6 = 0
	goto e
aG:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a0 = c1
	goto aH
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	at = base.B2i32(c3&18432 == 2048)
	goto aJ
aK:
	if at != 0 {
		a4 = D
		goto aO
	}
	m.StepsLeft = b - 1
	c5 = Fn7611(m, D)
	a = m.M
	b = m.StepsLeft
	au = c5
	goto aL
aM:
	a2 = 1
	m.StepsLeft = b - 1
	c7 = Fn9514(m, au, D, a2)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == a2 {
		goto aQ
	}
	a3 = c7
	goto aN
aP:
	a6 = a4
	goto e
aC:
	a7 = V
	goto aD
O:
	a8 = Y + 16
	if av&8192 != 0 {
		goto aR
	}
	a9 = a8
aS:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = base.B2i32(ba == 0)
	aa = a9
	t = ba
	goto P
aR:
	dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dn
	goto aS
Q:
	ab = Z
	bc = o
	goto S
T:
	bd = do
	goto U
V:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 5) != 0 {
		goto aT
	}
aU:
	dt = m.G1
	if dt != 0 {
		goto aV
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = du
aW:
	aw = be
	goto W
aT:
	m.StepsLeft = b - 1
	Fn226(m, g, t)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		u = ab
		v = aa
		w = t
		x = o
		y = h
		z = i
		A = j
		B = 5
		goto a
	}
	goto aU
aV:
	be = ab
	goto aW
X:
	if t != 0 {
		goto aX
	}
aY:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t + dx
	goto Y
aX:
	dw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, dw+aw, aa, t)
	goto aY
Z:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	goto aa
ac:
	m.G0 = n + 16
	m.StepsLeft = b
	return base.B2i32(h != 0)
ad:
	m.StepsLeft = b - 1
	Fn5109(m, F, 25258843)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		u = H
		v = I
		w = F
		x = J
		y = h
		z = K
		A = L
		B = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bm = 0
	dE = m.G1
	if dE == 2 {
		goto aZ
	}
	O = N
	ay = 5
	bn = bm
a0:
	dM = m.G1
	if dM == 2 {
		goto a1
	}
	az = bm
a2:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto a3
	}
	ah = base.B2i32(O != 10)
a4:
	if ah != 0 {
		goto a5
	}
	bo = 1
a6:
	if bo != 0 {
		goto a7
	}
a8:
	dY = m.G1
	if dY == 0 {
		goto a9
	}
	aA = ah
ba:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(az == 1) != 0 {
		goto bb
	}
bc:
	d2 = m.G1
	if d2 == 0 {
		goto bd
	}
be:
	ec = m.G1
	if ec == 1 {
		u = ac
		v = ad
		w = N
		x = ae
		y = h
		z = af
		A = ag
		B = 7
		goto a
	}
	goto ah
aZ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	dK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	O = dJ
	ay = dK
	bn = dL
	goto a0
f:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bt
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bs
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto be
a1:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	az = dS
	goto a2
a3:
	ah = bn
	goto a4
a5:
	bo = dT
	goto a6
a7:
	dV = m.G1
	bp = 0
	if base.B2i32(dV == bp)|base.B2i32(az == bp) != 0 {
		goto bf
	}
bg:
	dX = m.G1
	if dX == 0 {
		goto bh
	}
	goto a8
bf:
	bq = 0
	m.StepsLeft = b - 1
	Fn5098(m, 25280938, bq)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bs = ah
		bt = bq
		goto f
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	dZ = Fn5112(m, O)
	a = m.M
	b = m.StepsLeft
	aA = dZ
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5111(m, O, aA, ay)
	a = m.M
	b = m.StepsLeft
	br = 1
	d1 = m.G1
	if d1 == br {
		bs = aA
		bt = br
		goto f
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, co, cp, cq, cr, cs, x, ct, cu, cv, cw, cx, cy, c, a7, y int32
	var a8, a9, q, cz, cA, cB, cC, cD, cE, cF, d, cG, cH, ba, bb, bc int32
	var k, G, u, cI, cJ, Q, cK, cL, R, cM, bd, S, cN, cO, cP, cQ int32
	var cR, H, cS, cT, cU, cV, cW, az, T, aA, be, bf, cX, cY, cZ, c0 int32
	var c1, c2, c3, bg, c4, c5, aB, aC, U, c6, bh, c7, c8, bi, c9, da int32
	var bj, db, dc, dd, de, df, dg, I, dh, di, dj, bk, dk, aD, dl, bl int32
	var bm, bn, dm, V, dn, bo, W, do, dp, dq, dr, ds, z, dt, du, dv int32
	var dw, dx, dy, A, aE, r, bp, aF, bq, dz, dA, dB, dC, dD, dE, dF int32
	var br, dG, dH, bs, s, J, dI, bt, dJ, dK, bu, dL, X, dM, bv, dN int32
	var aG, dO, bw, dP, dQ, Y, dR, dS, dT, dU, dV, dW, B, dX, dY, dZ int32
	var bx, by, d0, aH, d1, d2, d3, Z, aa, d4, aI, d5, d6, d7, d8, d9 int32
	var ab, ea, eb, ec, ed, aJ, ac, bz, bA, ee, ef, eg, eh, ei, ej, ek int32
	var bB, el, em, aK, aL, ad, en, bC, eo, ep, bD, eq, er, bE, es, et int32
	var eu, ev, ew, ex, ae, ey, ez, eA, bF, eB, K, eC, eD, L, bG, eE int32
	var bH, eF, eG, eH, eI, eJ, eK, eL, bI, eM, eN, eO, eP, eQ, eR, eS int32
	var bJ, eT, eU, af, eV, bK, eW, eX, aM, eY, eZ, e0, e1, e2, e3, bL int32
	var e4, e5, e6, e7, e8, bM, e9, ag, fa, fb, fc, ah, ai, fd, fe, ff int32
	var bN, l, bO, aj, fg, bP, aN, fh, fi, fj, n, fk, C, fl, fm, fn int32
	var fo, fp, D, fq, fr, fs, ft, fu, fv, o, bQ, bR, ak, aO, al, fw int32
	var fx, fy, fz, fA, fB, fC, aP, fD, aQ, fE, bS, bT, am, aR, fF, aS int32
	var aT, aU, bU, fG, N, an, ao, ap, aq, fH, bV, fI, fJ, aV, fK, aW int32
	var aX, aY, aZ, a0, fL, fM, bW, fN, bX, ar, fO, bY, bZ, b0, b1, b2 int32
	var b3, fP, fQ, fR, fS, fT, fU, E, fV, fW, fX, b4, fY, a1, fZ, a2 int32
	var f0, f1, f2, f3, f4, as, f5, f6, f7, f8, a3, at, b5, b6, f9, ga int32
	var gb, gc, gd, ge, gf, b7, gg, gh, a4, a5, au, gi, b8, gj, gk, b9 int32
	var gl, gm, ca, gn, gp, gq, gr, gs, gt, av, gu, gv, gw, cb, gx, p int32
	var gy, gz, aw, cc, gA, gB, gC, cd, gD, v, gE, ax, gF, ce, cf, cg int32
	var a6, gG, gH, gI, ch, gJ, t, O, gK, ci, gL, gM, gN, gO, gP, gQ int32
	var gR, ay, gS, gT, gU, gV, gW, gX, gY, gZ, cj, ck, g0, g1, cl, g2 int32
	var g3, g4, g5, g6, g7, cm, g8, g9, ha, hb, hc, cn, hd, w, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, e, f, g, h, i, j, ho, hp int32
	var hq, hr, hs, ht, F, hu, hv, hw int32
	var hx, hy, hz, hA int64
	_, _, _ = hf, hi, hl
	P = 0
	co = m.G1
	if co == 2 {
		goto p
	}
	c = l0
	a7 = l1
	y = l2
	a8 = P
	a9 = P
	q = P
q:
	cz = m.G1
	if cz == 2 {
		goto r
	}
	d = P
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	k = a7
	G = a8
	u = a9
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	Q = y
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	R = Q
y:
	cM = m.G1
	bd = 0
	if base.B2i32(cM == bd)|base.B2i32(d == bd) != 0 {
		goto z
	}
	aD = R
A:
	dl = m.G1
	if dl == 0 {
		goto B
	}
	bm = aD
C:
	bn = bm
D:
	dm = m.G1
	if dm != 0 {
		goto E
	}
	V = k + 32
F:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	aH = V
H:
	d1 = m.G1
	if d1 == 0 {
		goto I
	}
	Z = aH
	aa = G
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	K = Z
L:
	eC = m.G1
	eD = m.G1
	if eD != 0 {
		goto M
	}
	L = base.B2i32(K != 2)
N:
	if L != 0 {
		goto O
	}
	bG = 1
P:
	if bG != 0 {
		goto Q
	}
	l = K
	bO = L
	aj = u
R:
	fg = m.G1
	if fg == 0 {
		goto S
	}
	aN = bO
T:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	n = aN
V:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	a1 = aj
X:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
	p = a1
Z:
	gy = m.G1
	gz = m.G1
	if gz != 0 {
		goto aa
	}
	aw = base.B2i32(p != 2)
ab:
	if aw != 0 {
		goto ac
	}
	cc = 1
ad:
	if cc != 0 {
		goto ae
	}
	v = c
af:
	gE = m.G1
	if gE != 0 {
		goto ag
	}
	ax = base.B2i32(p == 0)
ah:
	gF = m.G1
	if gF == 0 {
		goto ai
	}
	a6 = ax
aj:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 9) != 0 {
		goto ak
	}
	ch = v
al:
	gJ = m.G1
	if gJ == 0 {
		goto b
	}
	t = ch
	O = a6
c:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
	w = O
an:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(d == 11) != 0 {
		goto ao
	}
ap:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(d == 12) != 0 {
		goto aq
	}
ar:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(d == 13) != 0 {
		goto as
	}
b:
	hn = m.G1
	if hn == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 24
	cs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = ct
	a7 = cy
	y = cu
	a8 = cv
	a9 = cw
	q = cx
	goto q
a:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = j
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = i
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 24
	m.StepsLeft = b
	return 0
r:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	d = cF
	goto s
t:
	cH = m.G0
	ba = cH + -64
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	k = ba
	G = base.B2i32(bb < bc)
	u = bc
	goto u
v:
	if G != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Q = base.B2i32(cJ == 0)
	goto w
x:
	if Q != 0 {
		bn = Q
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	R = cL
	goto y
z:
	S = 0
	cN = m.G1
	if cN == 2 {
		goto au
	}
	az = R
	T = c
	aA = S
	be = S
	bf = S
av:
	cX = m.G1
	if cX == 2 {
		goto aw
	}
	bg = S
ax:
	c4 = m.G1
	if c4 == 0 {
		goto ay
	}
	aC = be
	U = bf
az:
	c6 = m.G1
	bh = 0
	if base.B2i32(c6 == bh)|base.B2i32(bg == bh) != 0 {
		goto aA
	}
	bi = T
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		e = c
		f = R
		g = G
		h = u
		i = q
		j = 0
		goto a
	}
	aD = bk
	goto A
au:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(H)))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(H)+16))
	az = cS
	T = cT
	aA = cU
	be = cW
	bf = cV
	goto av
aD:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aC
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bk = 0
	goto f
aw:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bg = c3
	goto ax
ay:
	c5 = m.G0
	aB = c5 - 16
	m.G0 = aB
	aC = aB + 12
	U = aB
	goto az
aA:
	m.StepsLeft = b - 1
	c7 = Fn6005(m, az, T, aC)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aD
	}
	bi = c7
	goto aB
aC:
	da = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.G0 = U + 16
	if bi != 0 {
		goto aE
	}
	bj = aA
aF:
	bk = bj
	goto f
aE:
	bj = da
	goto aF
B:
	bl = aD & -3
	if bl != 0 {
		goto b
	}
	bm = bl
	goto C
E:
	V = bn
	goto F
G:
	bo = 2
	W = 0
	do = m.G1
	if do == bo {
		goto aG
	}
	A = c
	aE = bo
	r = V
	bp = W
	aF = W
	bq = W
aH:
	dz = m.G1
	if dz == 2 {
		goto aI
	}
	br = W
aJ:
	dG = m.G1
	if dG == 0 {
		goto aK
	}
	s = bp
	J = bq
aL:
	dI = m.G1
	bt = 0
	if base.B2i32(dI == bt)|base.B2i32(br == bt) != 0 {
		goto aM
	}
	bu = aF
aN:
	dL = m.G1
	if dL == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	by = 1
	d0 = m.G1
	if d0 == by {
		e = c
		f = V
		g = G
		h = u
		i = q
		j = by
		goto a
	}
	aH = bx
	goto H
aG:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 24
	ds = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(z)))
	du = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = dt
	aE = dy
	r = du
	bp = dv
	aF = dw
	bq = dx
	goto aH
aP:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = J
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	bx = 0
	goto g
aI:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	br = dF
	goto aJ
aK:
	dH = m.G0
	bs = dH - 32
	m.G0 = bs
	s = bs
	J = 0
	goto aL
aM:
	m.StepsLeft = b - 1
	dJ = Fn10309(m, A, s)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aP
	}
	bu = dJ
	goto aN
aO:
	if A != bu {
		Y = J
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if X == 0 {
		goto h
	}
	if X&3 != 0 {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	if dM&31 == 28 {
		Y = J
		goto d
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bv < 2 {
		Y = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	dN = *(*int32)(unsafe.Add(a, uint32(A+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(dN+32)))
	if aG&1 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	dO = Fn9988(m, aG)
	a = m.M
	b = m.StepsLeft
	bw = dO
aR:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = bw
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bv
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = dQ
	*(*int32)(unsafe.Add(a, uint32(r+28))) = aE
	hx = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(r+20))) = hx
	Y = 1
d:
	m.G0 = s + 32
	bx = Y
	goto g
aQ:
	bw = aG<<8 | 14
	goto aR
I:
	if aH == 0 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	d3 = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = d3
	aa = d2
	goto J
K:
	aI = 0
	d5 = m.G1
	if d5 == 2 {
		goto aS
	}
	aJ = Z
	ac = aa
	bz = aI
	bA = aI
aT:
	ee = m.G1
	if ee == 2 {
		goto aU
	}
	bB = aI
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	aL = bz
	ad = bA
aX:
	en = m.G1
	bC = 0
	if base.B2i32(en == bC)|base.B2i32(bB == bC) != 0 {
		goto aY
	}
	bD = ac
aZ:
	eq = m.G1
	if eq == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eB = m.G1
	if eB == 1 {
		e = c
		f = Z
		g = aa
		h = u
		i = q
		j = 2
		goto a
	}
	K = bF
	goto L
aS:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	eb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aJ = ea
	ac = eb
	bz = ed
	bA = ec
	goto aT
a1:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aL
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	bF = 0
	goto i
aU:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bB = ek
	goto aV
aW:
	em = m.G0
	aK = em - 16
	m.G0 = aK
	aL = aK + 12
	ad = aK
	goto aX
aY:
	m.StepsLeft = b - 1
	eo = Fn6005(m, aJ, ac, aL)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a1
	}
	bD = eo
	goto aZ
a0:
	er = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.G0 = ad + 16
	if bD != 0 {
		goto a2
	}
	bE = 2
a3:
	bF = bE
	goto i
a2:
	bE = er
	goto a3
M:
	L = aa
	goto N
O:
	bG = eC
	goto P
Q:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 3) != 0 {
		goto a4
	}
	ag = K
a5:
	fa = m.G1
	if fa == 0 {
		goto a6
	}
	ah = L
	ai = u
a7:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 4) != 0 {
		goto a8
	}
	bN = ah
a9:
	l = ag
	bO = bN
	aj = ai
	goto R
a4:
	bH = 0
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	bI = bH
bb:
	eM = m.G1
	if eM == 2 {
		goto bc
	}
	bJ = bH
bd:
	eT = m.G1
	if eT == 0 {
		goto be
	}
	af = bI
bf:
	eV = m.G1
	bK = 0
	if base.B2i32(eV == bK)|base.B2i32(bJ == bK) != 0 {
		goto bg
	}
	aM = af
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e9 = m.G1
	if e9 == 1 {
		e = c
		f = K
		g = L
		h = u
		i = q
		j = 3
		goto a
	}
	ag = bM
	goto a5
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bI = eL
	goto bb
bj:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + bL
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = af
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bL
	bM = 0
	goto j
bc:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bJ = eS
	goto bd
be:
	eU = *(*int32)(unsafe.Add(a, _consts[8]))
	af = eU
	goto bf
bg:
	m.StepsLeft = b - 1
	eW = Fn5634(m, af, 8, 40)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bj
	}
	aM = eW
	goto bh
bi:
	*(*int64)(unsafe.Add(a, uint32(aM+12))) = 2
	bM = aM
	goto j
a6:
	fb = *(*int32)(unsafe.Add(a, uint32(k)+40))
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = fc
	ai = fb
	goto a7
a8:
	m.StepsLeft = b - 1
	fe = Fn6022(m, ah, ai, ag)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		e = c
		f = ag
		g = ah
		h = ai
		i = q
		j = 4
		goto a
	}
	bN = fe
	goto a9
S:
	bP = k + 16
	hy = *(*int64)(unsafe.Add(a, uint32(k)+52))
	*(*int64)(unsafe.Add(a, uint32(bP))) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(k)+44))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = hA
	aN = bP
	goto T
U:
	m.StepsLeft = b - 1
	fi = Fn3998(m, 6, k)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = c
		f = l
		g = aN
		h = aj
		i = q
		j = 5
		goto a
	}
	n = fi
	goto V
W:
	C = 0
	fl = m.G1
	if fl == 2 {
		goto bk
	}
	o = n
	bQ = C
	bR = C
	ak = C
	aO = C
	al = C
bl:
	fw = m.G1
	if fw == 2 {
		goto bm
	}
	aP = C
bn:
	fD = m.G1
	if fD != 0 {
		goto bo
	}
	aQ = base.B2i32(o == 0)
bp:
	fE = m.G1
	if fE == 0 {
		goto bq
	}
	am = aQ
	aR = bR
br:
	fF = m.G1
	if fF == 0 {
		goto bs
	}
	N = am
	an = aR
	ao = ak
	ap = aO
	aq = al
bt:
	fH = m.G1
	bV = 0
	if base.B2i32(fH == bV)|base.B2i32(aP == bV) != 0 {
		goto bu
	}
	aV = an
bv:
	fK = m.G1
	if fK == 0 {
		goto bw
	}
bx:
	aW = N
	aX = aV
	aY = ao
	aZ = ap
	a0 = aq
k:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aP == 1) != 0 {
		goto by
	}
	bX = o
bz:
	ar = bX
e:
	fO = m.G1
	if fO == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fY = m.G1
	if fY == 1 {
		e = c
		f = l
		g = n
		h = aj
		i = q
		j = 6
		goto a
	}
	a1 = b4
	goto X
bk:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 24
	fp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(D)))
	fr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = fq
	bQ = fv
	bR = fu
	ak = fr
	aO = fs
	al = ft
	goto bl
m:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = b3
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = b2
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	b4 = 0
	goto l
bm:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aP = fC
	goto bn
bo:
	aQ = bQ
	goto bp
bq:
	if aQ != 0 {
		ar = o
		goto e
	}
	if o&3 != 0 {
		ar = o
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = bS & 2048
	if bT != 0 {
		ar = o
		goto e
	}
	am = bS & 16789504
	aR = bT
	goto br
bs:
	if am != 0 {
		aW = am
		aX = aR
		aY = ak
		aZ = aO
		a0 = al
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aT = o + 16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU <= aS {
		aW = aS
		aX = aU
		aY = ak
		aZ = aT
		a0 = al
		goto k
	}
	bU = o + 20
	fG = *(*int32)(unsafe.Add(a, uint32(bU)))
	N = aS
	an = aU
	ao = fG
	ap = aT
	aq = bU
	goto bt
bu:
	m.StepsLeft = b - 1
	fI = Fn5830(m, ao, N, 4, an)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bY = N
		bZ = an
		b0 = ao
		b1 = ap
		b2 = aq
		b3 = 0
		goto m
	}
	aV = fI
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(ap))) = N
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV
	goto bx
by:
	m.StepsLeft = b - 1
	fM = Fn7634(m, o)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fN = m.G1
	if fN == bW {
		bY = aW
		bZ = aX
		b0 = aY
		b1 = aZ
		b2 = a0
		b3 = bW
		goto m
	}
	bX = fM
	goto bz
bA:
	b4 = ar
	goto l
Y:
	a2 = 0
	f0 = m.G1
	if f0 == 2 {
		goto bB
	}
	a3 = l
	at = n
	b5 = a2
	b6 = a2
bC:
	f9 = m.G1
	if f9 == 2 {
		goto bD
	}
	b7 = a2
bE:
	gg = m.G1
	if gg == 0 {
		goto bF
	}
	a5 = b5
	au = b6
bG:
	gi = m.G1
	b8 = 0
	if base.B2i32(gi == b8)|base.B2i32(b7 == b8) != 0 {
		goto bH
	}
	b9 = at
bI:
	gl = m.G1
	if gl == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gx = m.G1
	if gx == 1 {
		e = c
		f = l
		g = n
		h = a1
		i = q
		j = 7
		goto a
	}
	p = cb
	goto Z
bB:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 16
	f4 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(as)))
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a3 = f5
	at = f6
	b5 = f8
	b6 = f7
	goto bC
bK:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a3
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a5
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 16
	cb = 0
	goto n
bD:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	b7 = gf
	goto bE
bF:
	gh = m.G0
	a4 = gh - 16
	m.G0 = a4
	a5 = a4 + 12
	au = a4
	goto bG
bH:
	m.StepsLeft = b - 1
	gj = Fn6005(m, a3, at, a5)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto bK
	}
	b9 = gj
	goto bI
bJ:
	gm = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.G0 = au + 16
	if b9 != 0 {
		goto bL
	}
	ca = 2
bM:
	cb = ca
	goto n
bL:
	ca = gm
	goto bM
aa:
	aw = q
	goto ab
ac:
	cc = gy
	goto ad
ae:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 8) != 0 {
		goto bN
	}
	cd = c
bO:
	gD = m.G1
	if gD == 0 {
		goto b
	}
	v = cd
	goto af
bN:
	m.StepsLeft = b - 1
	gB = Fn6022(m, l, n, c)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		e = c
		f = l
		g = n
		h = p
		i = aw
		j = 8
		goto a
	}
	cd = gB
	goto bO
ag:
	ax = aw
	goto ah
ai:
	if ax != 0 {
		t = v
		O = ax
		goto c
	}
	ce = p & 3
	if ce != 0 {
		t = v
		O = ce
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	cg = base.B2i32(cf&31 != 7)
	if cf&31 != 7 {
		t = v
		O = cg
		goto c
	}
	a6 = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	gH = Fn4016(m, p, v)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		e = v
		f = l
		g = n
		h = p
		i = a6
		j = 9
		goto a
	}
	ch = gH
	goto al
am:
	ci = 2
	gL = m.G1
	if gL == ci {
		goto bP
	}
	ay = ci
bQ:
	gS = m.G1
	gT = m.G1
	if gT == 2 {
		goto bR
	}
	cj = 0
bS:
	if base.B2i32(gS == 0)|base.B2i32(cj == 0) != 0 {
		goto bT
	}
	cl = ay
bU:
	g2 = m.G1
	if g2 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hd = m.G1
	if hd == 1 {
		e = t
		f = l
		g = n
		h = p
		i = O
		j = 10
		goto a
	}
	w = cn
	goto an
bP:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	ay = gR
	goto bQ
bW:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = ck
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + cm
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ay
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + cm
	cn = 0
	goto o
bR:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cj = gZ
	goto bS
bT:
	ck = 0
	m.StepsLeft = b - 1
	g0 = Fn3996(m, ck, ay)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto bW
	}
	cl = g0
	goto bU
bV:
	cn = cl
	goto o
ao:
	m.StepsLeft = b - 1
	hf = Fn4016(m, w, p)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		e = t
		f = l
		g = n
		h = p
		i = w
		j = 11
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	hi = Fn4016(m, w, t)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		e = t
		f = l
		g = n
		h = p
		i = w
		j = 12
		goto a
	}
	goto ar
as:
	m.StepsLeft = b - 1
	hl = Fn6022(m, l, n, w)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		e = t
		f = l
		g = n
		h = p
		i = w
		j = 13
		goto a
	}
	goto b
at:
	m.G0 = k - -64
	m.StepsLeft = b
	return 0
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cl, cm, cn, co, cp, s, cq, cr, cs, ct, cu, cv, cw, d, z int32
	var c, aZ, a0, f, r, cx, cy, cz, cA, cB, cC, cD, g, cE, cF, a1 int32
	var e, ak, cG, cH, al, cI, a2, am, an, cJ, a3, a4, cK, cL, cM, cN int32
	var cO, ao, cP, cQ, cR, I, ap, aq, cS, cT, cU, cV, cW, cX, cY, ar int32
	var cZ, a5, c0, c1, as, c2, a6, c3, c4, a7, a8, c5, c6, c7, c8, c9 int32
	var da, at, db, dc, dd, de, df, a9, au, dg, ba, av, dh, J, di, aw int32
	var dj, dk, dl, dm, dn, bb, do, dp, K, bc, dq, dr, ds, dt, du, dv int32
	var dw, bd, dx, be, t, bf, dy, dz, dA, bg, dB, dC, ax, dD, bh, dE int32
	var dF, dG, dH, dI, dJ, dK, bi, dL, dM, dN, bj, bk, dO, bl, dP, bm int32
	var L, N, dQ, ay, dR, dS, dT, dU, dV, bn, dW, dX, O, bo, dY, dZ int32
	var d0, d1, d2, d3, d4, bp, d5, bq, u, br, d6, d7, d8, bs, d9, ea int32
	var az, eb, bt, ec, ed, ee, ef, eg, eh, ei, bu, ej, ek, el, bv, em int32
	var bw, en, eo, P, ep, bx, eq, er, es, et, eu, by, ev, ew, Q, bz int32
	var ex, aA, ey, ez, eA, eB, eC, eD, eE, eF, bA, eG, eH, aB, eI, bB int32
	var eJ, eK, aC, eL, eM, eN, eO, eP, eQ, bC, eR, eS, eT, bD, eU, w int32
	var eV, eW, A, eX, eY, R, bE, eZ, e0, bF, e1, S, B, p, q, e2 int32
	var e3, T, e4, U, e5, bG, V, e6, aD, x, bH, bI, bJ, bK, aE, bL int32
	var bM, bN, aF, bO, bP, e7, C, bQ, W, e8, bR, e9, fa, fb, fc, fd int32
	var bS, fe, ff, X, bT, fg, aG, fh, fi, fj, fk, fl, fm, fn, fo, bU int32
	var fp, fq, aH, fr, bV, fs, ft, aI, fu, fv, fw, fx, fy, fz, bW, fA int32
	var fB, fC, bX, fD, aJ, fE, bY, D, fF, fG, Y, fH, bZ, fI, fJ, fK int32
	var fL, fM, b0, fN, fO, Z, b1, fP, aK, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, b2, fY, fZ, aL, f0, b3, f1, f2, aM, f3, f4, f5, f6, f7, f8 int32
	var b4, f9, ga, gb, b5, gc, E, gd, ge, gf, b6, gg, gh, aa, ab, gi int32
	var gj, gk, b7, gl, aN, b8, gm, b9, ca, gn, cb, gp, cc, cd, ce, F int32
	var G, H, aO, gq, cf, gr, gs, gt, gu, gv, gw, gx, cg, gy, gz, gA int32
	var gB, gC, gD, gE, ch, gF, gG, ac, gH, ci, gI, gJ, aP, gK, gL, gM int32
	var gN, gO, gP, cj, gQ, gR, gS, gT, gU, ck, gV, ad, gW, gX, gY, aQ int32
	var gZ, aR, ae, af, ag, ah, ai, g0, g1, aj, g2, g3, g4, aS, aT, aU int32
	var aV, aW, aX, g5, g6, aY, g7, g8, g9, h, i, j, k, l, n, o int32
	var ha, hb, hc, hd, he, hf, v, hg, hh, hi int32
	y = 0
	cl = m.G1
	if cl == 2 {
		goto r
	}
	d = l0
	z = l1
	c = l2
	aZ = y
	a0 = y
	f = y
	r = y
s:
	cx = m.G1
	if cx == 2 {
		goto t
	}
	g = y
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	e = aZ
	ak = a0
w:
	cG = m.G1
	if cG|ak == 0 {
		goto x
	}
	am = z
	an = ak
y:
	cJ = m.G1
	a3 = 0
	if base.B2i32(cJ == a3)|base.B2i32(g == a3) != 0 {
		goto z
	}
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	a9 = am
	au = an
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	ba = a9
	av = au
E:
	dh = m.G1
	if dh != 0 {
		goto F
	}
	J = e + 12
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	bl = J
I:
	dP = m.G1
	if dP != 0 {
		goto J
	}
	bm = e + 8
K:
	L = av
	N = bm
L:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	bw = N
N:
	en = m.G1
	if en == 0 {
		goto O
	}
	P = bw
P:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	w = P
R:
	eV = m.G1
	if eV == 0 {
		goto S
	}
	A = L
T:
	eX = m.G1
	if eX == 0 {
		goto U
	}
	S = d
	B = w
	p = A
	q = r
V:
	e2 = m.G1
	if e2 == 0 {
		goto W
	}
	W = S
X:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	aJ = B
Z:
	fE = m.G1
	if fE == 0 {
		F = W
		G = aJ
		H = c
		aO = f
		goto aa
	}
	bY = W
	D = aJ
ab:
	fF = m.G1
	if fF == 0 {
		goto ac
	}
	Y = bY
ad:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	E = Y
af:
	gd = m.G1
	if gd == 0 {
		goto ag
	}
	aa = E
	ab = D
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	b7 = ab
aj:
	gl = m.G1
	if gl == 0 {
		goto ak
	}
	cc = aa
	cd = c
	ce = f
al:
	F = cc
	G = b7
	H = cd
	aO = ce
aa:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	ad = aO
an:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
	aQ = F
ap:
	gZ = m.G1
	if gZ == 0 {
		goto aq
	}
	aR = aQ
	ae = G
	af = H
	ag = p
	ah = ad
	ai = q
d:
	g0 = m.G1
	if g0 == 0 {
		goto ar
	}
	aj = aR
as:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
au:
	g4 = m.G1
	if g4 == 0 {
		goto av
	}
	aS = aj
	aT = ae
	aU = af
	aV = ag
	aW = ah
	aX = ai
e:
	g5 = m.G1
	if g5 == 0 {
		goto aw
	}
	aY = aS
ax:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 10) != 0 {
		goto ay
	}
az:
	g9 = m.G1
	if g9 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cq
	z = cw
	c = cr
	aZ = cs
	a0 = ct
	f = cu
	r = cv
	goto s
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = o
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 28
	m.StepsLeft = b
	return 0
t:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	g = cD
	goto u
v:
	cF = m.G0
	a1 = cF - 16
	m.G0 = a1
	e = a1
	ak = base.B2i32(d <= 0)
	goto w
x:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cH
	al = base.B2i32(d == 1)
	if d == 1 {
		a9 = z
		au = al
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cI
	a2 = base.B2i32(d == 2)
	if d == 2 {
		ba = a2
		av = al
		goto E
	}
	am = a2
	an = al
	goto y
z:
	a4 = 2
	cK = m.G1
	if cK == a4 {
		goto aB
	}
	I = d
	ap = 1
	aq = a4
aC:
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	ar = 0
aE:
	cZ = m.G1
	a5 = 0
	if base.B2i32(cZ == a5)|base.B2i32(ar == a5) != 0 {
		goto aF
	}
	as = I
aG:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ar == 1) != 0 {
		goto aH
	}
aI:
	c4 = m.G1
	if c4 == 0 {
		goto aJ
	}
aK:
	de = m.G1
	if de == 1 {
		h = d
		i = am
		j = c
		k = an
		l = f
		n = r
		o = 0
		goto a
	}
	goto A
aB:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	I = cP
	ap = cQ
	aq = cR
	goto aC
f:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = a8
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto aK
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ar = cY
	goto aE
aF:
	m.StepsLeft = b - 1
	c0 = Fn10834(m, I, ap, aq)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		a7 = I
		a8 = 0
		goto f
	}
	as = c0
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5242(m, as)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c3 = m.G1
	if c3 == a6 {
		a7 = as
		a8 = a6
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	L = au
	N = e + 12
	goto L
F:
	J = ba
	goto G
H:
	aw = 0
	dj = m.G1
	if dj == 2 {
		goto aL
	}
	K = J
	bc = aw
aM:
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	bd = aw
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	t = bc
	bf = aw
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
aS:
	dA = m.G1
	bg = 0
	if base.B2i32(dA == bg)|base.B2i32(bd == bg) != 0 {
		goto aT
	}
	ax = t
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
aW:
	bh = ax
aX:
	dE = m.G1
	if dE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = 1
	dO = m.G1
	if dO == bk {
		h = d
		i = J
		j = c
		k = av
		l = f
		n = r
		o = bk
		goto a
	}
	bl = bj
	goto I
aL:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bb)))
	dp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	K = do
	bc = dp
	goto aM
aZ:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = K
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = t
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	bj = 0
	goto g
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bd = dw
	goto aO
aP:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	t = be
	bf = base.B2i32(be == 0)
	goto aQ
aR:
	if bf != 0 {
		goto h
	}
	if t&3 != 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	if dz&31 == 5 {
		bh = t
		goto aX
	}
h:
	goto aS
aT:
	m.StepsLeft = b - 1
	dB = Fn7654(m, t, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aZ
	}
	ax = dB
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	goto aW
aY:
	bj = bh
	goto g
J:
	bm = bl
	goto K
M:
	ay = 0
	dR = m.G1
	if dR == 2 {
		goto a0
	}
	O = N
	bo = ay
a1:
	dY = m.G1
	if dY == 2 {
		goto a2
	}
	bp = ay
a3:
	d5 = m.G1
	if d5 == 0 {
		goto a4
	}
	u = bo
	br = ay
a5:
	d6 = m.G1
	if d6 == 0 {
		goto a6
	}
a7:
	d8 = m.G1
	bs = 0
	if base.B2i32(d8 == bs)|base.B2i32(bp == bs) != 0 {
		goto a8
	}
	az = u
a9:
	eb = m.G1
	if eb == 0 {
		goto ba
	}
bb:
	bt = az
bc:
	ec = m.G1
	if ec == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		h = d
		i = N
		j = c
		k = L
		l = f
		n = r
		o = 2
		goto a
	}
	bw = bv
	goto N
a0:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bn)))
	dX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	O = dW
	bo = dX
	goto a1
be:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = O
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = u
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	bv = 0
	goto i
a2:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bp = d4
	goto a3
a4:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	u = bq
	br = base.B2i32(bq == 0)
	goto a5
a6:
	if br != 0 {
		goto j
	}
	if u&3 != 0 {
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if d7&31 == 5 {
		bt = u
		goto bc
	}
j:
	goto a7
a8:
	m.StepsLeft = b - 1
	d9 = Fn7654(m, u, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto be
	}
	az = d9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	goto bb
bd:
	bv = bt
	goto i
O:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = eo
	goto P
Q:
	bx = 0
	eq = m.G1
	if eq == 2 {
		goto bf
	}
	Q = P
	bz = bx
bg:
	ex = m.G1
	if ex != 0 {
		goto bh
	}
	aA = 0
bi:
	ey = m.G1
	ez = m.G1
	if ez == 2 {
		goto bj
	}
	bA = bx
bk:
	if base.B2i32(ey == 0)|base.B2i32(bA == 0) != 0 {
		goto bl
	}
	aB = Q
bm:
	eI = m.G1
	if eI == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eU = m.G1
	if eU == 1 {
		h = d
		i = P
		j = c
		k = L
		l = f
		n = r
		o = 3
		goto a
	}
	w = bD
	goto R
bo:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Q
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aA
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	bD = 0
	goto k
bf:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(by)))
	ew = *(*int32)(unsafe.Add(a, uint32(by)+4))
	Q = ev
	bz = ew
	goto bg
bh:
	aA = bz
	goto bi
bj:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bA = eF
	goto bk
bl:
	m.StepsLeft = b - 1
	eG = Fn4593(m, Q)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bo
	}
	aB = eG
	goto bm
bn:
	if aB < 0 {
		aC = aA
		goto l
	}
	bB = aB & 16777215
	eJ = *(*int32)(unsafe.Add(a, _consts[9]))
	if eJ <= bB {
		aC = 0
		goto l
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bB<<4)+uint32(_consts[10])))
	aC = eK
l:
	bD = aC
	goto k
S:
	eW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	A = base.B2i32(eW != 1)
	goto T
U:
	if A != 0 {
		aR = d
		ae = w
		af = c
		ag = A
		ah = f
		ai = r
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(w+71))))
	if eY&1 != 0 {
		aR = d
		ae = w
		af = c
		ag = A
		ah = f
		ai = r
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = R + 16
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if eZ&32 != 0 {
		goto bp
	}
	bF = bE
bq:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = base.B2i32(d != 1)
	B = R
	p = bF
	q = e1
	goto V
bp:
	e0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = e0
	goto bq
W:
	if S != 0 {
		bY = S
		D = B
		goto ab
	}
	if c&3 == 0 {
		x = c
		goto b
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e3 == 0 {
		goto br
	}
	T = c + 1
	if T&3 == 0 {
		x = T
		goto b
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if e4 == 0 {
		C = T
		goto c
	}
	U = c + 2
	if U&3 == 0 {
		x = U
		goto b
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if e5 == 0 {
		C = U
		goto c
	}
	bG = 3
	V = c + bG
	if V&bG == 0 {
		x = V
		goto b
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if e6 == 0 {
		C = V
		goto c
	}
	aD = c + 4
	if aD&3 != 0 {
		C = aD
		goto c
	}
	x = aD
b:
	bH = x - 5
	bI = x - 4
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	aE = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aE
		goto bs
	}
	bN = bK
	aF = aE
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e7 != 0 {
		bN = bP
		aF = aF + bO
		goto bt
	}
	C = bP
c:
	bQ = C - c
bu:
	W = bQ
	goto X
br:
	bQ = 0
	goto bu
Y:
	bR = 0
	e9 = m.G1
	if e9 == 2 {
		goto bv
	}
	X = B
	bT = bR
bw:
	fg = m.G1
	if fg != 0 {
		goto bx
	}
	aG = 0
by:
	fh = m.G1
	fi = m.G1
	if fi == 2 {
		goto bz
	}
	bU = bR
bA:
	if base.B2i32(fh == 0)|base.B2i32(bU == 0) != 0 {
		goto bB
	}
	aH = X
bC:
	fr = m.G1
	if fr == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		h = W
		i = B
		j = c
		k = p
		l = f
		n = q
		o = 4
		goto a
	}
	aJ = bX
	goto Z
bE:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = X
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aG
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	bX = 0
	goto m
bv:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bS)))
	ff = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	X = fe
	bT = ff
	goto bw
bx:
	aG = bT
	goto by
bz:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bU = fo
	goto bA
bB:
	m.StepsLeft = b - 1
	fp = Fn4593(m, X)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bE
	}
	aH = fp
	goto bC
bD:
	if aH < 0 {
		aI = aG
		goto n
	}
	bV = aH & 16777215
	fs = *(*int32)(unsafe.Add(a, _consts[9]))
	if fs <= bV {
		aI = 0
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[10])))
	aI = ft
n:
	bX = aI
	goto m
ac:
	fG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = fG
	goto ad
ae:
	bZ = 0
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	Z = Y
	b1 = bZ
bG:
	fP = m.G1
	if fP != 0 {
		goto bH
	}
	aK = 0
bI:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto bJ
	}
	b2 = bZ
bK:
	if base.B2i32(fQ == 0)|base.B2i32(b2 == 0) != 0 {
		goto bL
	}
	aL = Z
bM:
	f0 = m.G1
	if f0 == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		h = Y
		i = D
		j = c
		k = p
		l = f
		n = q
		o = 5
		goto a
	}
	E = b5
	goto af
bO:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = Z
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aK
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	b5 = 0
	goto o
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(b0)))
	fO = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	Z = fN
	b1 = fO
	goto bG
bH:
	aK = b1
	goto bI
bJ:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	b2 = fX
	goto bK
bL:
	m.StepsLeft = b - 1
	fY = Fn4593(m, Z)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bO
	}
	aL = fY
	goto bM
bN:
	if aL < 0 {
		aM = aK
		goto p
	}
	b3 = aL & 16777215
	f1 = *(*int32)(unsafe.Add(a, _consts[9]))
	if f1 <= b3 {
		aM = 0
		goto p
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[10])))
	aM = f2
p:
	b5 = aM
	goto o
ag:
	ge = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ge != 1 {
		aS = E
		aT = D
		aU = c
		aV = p
		aW = f
		aX = q
		goto e
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(E+71))))
	b6 = gf & 1
	if b6 != 0 {
		aS = b6
		aT = D
		aU = c
		aV = p
		aW = f
		aX = q
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = gh
	ab = gg
	goto ah
ai:
	m.StepsLeft = b - 1
	gj = Fn4630(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		h = aa
		i = ab
		j = c
		k = p
		l = f
		n = q
		o = 6
		goto a
	}
	b7 = gj
	goto aj
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = aN + 16
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	b9 = 0
	ca = base.B2i32(gm&32 == b9)
	if ca == b9 {
		goto bP
	}
	cb = b8
bQ:
	gp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	cc = gp
	cd = cb
	ce = ca
	goto al
bP:
	gn = *(*int32)(unsafe.Add(a, uint32(b8)))
	cb = gn
	goto bQ
am:
	cf = 0
	gr = m.G1
	if gr == 2 {
		goto bR
	}
	cg = cf
bS:
	gy = m.G1
	if gy == 2 {
		goto bT
	}
	ch = cf
bU:
	gF = m.G1
	if gF == 0 {
		goto bV
	}
	ac = cg
bW:
	gH = m.G1
	ci = 0
	if base.B2i32(gH == ci)|base.B2i32(ch == ci) != 0 {
		goto bX
	}
	aP = ac
bY:
	gK = m.G1
	if gK == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gV = m.G1
	if gV == 1 {
		h = F
		i = G
		j = H
		k = p
		l = aO
		n = q
		o = 7
		goto a
	}
	ad = ck
	goto an
bR:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cg = gx
	goto bS
b0:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + cj
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = ac
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + cj
	ck = 0
	goto q
bT:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ch = gE
	goto bU
bV:
	gG = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = gG
	goto bW
bX:
	m.StepsLeft = b - 1
	gI = Fn5634(m, ac, 8, 40)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto b0
	}
	aP = gI
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(aP+12))) = 2
	ck = aP
	goto q
ao:
	m.StepsLeft = b - 1
	gX = Fn607(m, p, q, H, F, ad, G)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		h = F
		i = G
		j = H
		k = p
		l = ad
		n = q
		o = 8
		goto a
	}
	aQ = gX
	goto ap
aq:
	m.G0 = e + 16
	m.StepsLeft = b
	return aQ
ar:
	g1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = g1
	goto as
at:
	m.StepsLeft = b - 1
	Fn5068(m, aj, 25252106, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		h = aj
		i = ae
		j = af
		k = ag
		l = ah
		n = ai
		o = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = g6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5068(m, aY, 25252056, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = aY
		i = aT
		j = aU
		k = aV
		l = aW
		n = aX
		o = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn627(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, b5, b6, b7, b8, b9, v, ca, cb, cc, cd, ce, cf, C, a6, o int32
	var a7, p, q, cg, ch, ci, cj, ck, cl, cm, f, cn, co, a8, cp, a9 int32
	var au, ba, cq, cr, T, d, cs, ct, av, bb, cu, bc, cv, cw, bd, cx int32
	var D, cy, be, E, cz, cA, cB, cC, cD, w, cE, cF, cG, cH, cI, cJ int32
	var U, aw, ax, ay, az, bf, cK, cL, cM, cN, cO, cP, cQ, bg, cR, cS int32
	var aA, cT, bh, cU, cV, bi, cW, cX, cY, cZ, c0, c1, c2, x, c3, c4 int32
	var c5, bj, c6, aB, c7, c, F, c8, c9, bk, bl, aC, r, V, da, G int32
	var bm, aD, aE, aF, db, bn, dc, dd, bo, aG, de, W, df, bp, aH, H int32
	var X, e, dg, aI, dh, di, dj, dk, dl, I, dm, dn, do, dp, J, g int32
	var bq, br, dq, dr, ds, dt, du, dv, dw, Y, dx, dy, bs, dz, Z, y int32
	var dA, bt, bu, dB, dC, aa, dD, dE, K, dF, dG, bv, dH, ab, dI, bw int32
	var bx, by, dJ, dK, bz, bA, dL, aJ, dM, dN, aK, aL, aM, dO, dP, dQ int32
	var dR, dS, dT, L, dU, dV, dW, dX, dY, bB, bC, ac, bD, bE, dZ, ad int32
	var s, d0, d1, d2, d3, d4, ae, z, d5, aN, d6, d7, d8, d9, ea, af int32
	var eb, ec, ed, ee, ag, aO, bF, bG, ef, eg, eh, ei, ej, ek, el, bH int32
	var em, en, eo, aP, aQ, ep, bI, eq, er, bJ, es, et, eu, ev, ew, ex int32
	var ey, ah, ez, eA, eB, bK, eC, ai, eD, eE, eF, aR, eG, eH, bL, bM int32
	var aS, N, t, eI, aj, aT, aU, eJ, eK, eL, bN, eM, eN, bO, aV, O int32
	var ak, eO, eP, eQ, eR, eS, eT, bP, eU, eV, al, am, eW, eX, eY, eZ int32
	var e0, e1, e2, bQ, e3, e4, e5, bR, e6, e7, e8, e9, fa, fb, fc, bS int32
	var fd, fe, ff, fg, fh, aW, bT, an, aX, aY, aZ, a0, fi, A, P, Q int32
	var R, S, fj, fk, fl, ao, ap, aq, ar, as, fm, bU, fn, fo, fp, fq int32
	var fr, fs, ft, bV, fu, fv, fw, fx, fy, fz, fA, bW, fB, fC, a1, fD int32
	var bX, bY, fE, fF, fG, fH, fI, fJ, fK, bZ, fL, fM, fN, fO, fP, fQ int32
	var fR, a2, b0, b1, b2, b3, fS, fT, fU, h, i, j, k, l, n, fV int32
	var fW, fX, fY, fZ, f0, B, f1, f2, f3 int32
	var f4, a3, f5, f6, at, f7, a4, a5, f8, f9, b4 int64
	u = 0
	b5 = m.G1
	if b5 == 2 {
		goto j
	}
	C = l0
	a6 = u
	o = u
	a7 = u
	p = u
	q = u
k:
	cg = m.G1
	if cg == 2 {
		goto l
	}
	f = u
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	T = a6
	d = a7
o:
	cs = m.G1
	if cs == 0 {
		goto p
	}
	D = T
q:
	cy = m.G1
	be = 0
	if base.B2i32(cy == be)|base.B2i32(f == be) != 0 {
		goto r
	}
	aB = C
s:
	c7 = m.G1
	if c7 == 0 {
		an = aB
		aX = D
		aY = o
		aZ = p
		a0 = q
		goto f
	}
	c = aB
	F = D
t:
	c8 = m.G1
	if c8 == 0 {
		goto u
	}
	aC = F
	r = p
	V = q
v:
	da = m.G1
	if da == 0 {
		goto w
	}
	aE = aC
	aF = o
x:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	bo = aE
	aG = aF
B:
	de = m.G1
	if de == 0 {
		goto C
	}
	H = bo
	X = aG
	e = V
D:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	dY = m.G1
	if dY == 0 {
		goto G
	}
	bC = X
H:
	ac = H
	bD = bC
	bE = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	ad = bD
	s = bE
K:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	ae = ac
	z = ad
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	ai = ae
Q:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	aR = ai
S:
	eG = m.G1
	if eG == 0 {
		goto T
	}
	aS = aR
	N = z
	t = s
U:
	eI = m.G1
	if eI == 0 {
		goto V
	}
	aU = aS
W:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	eL = m.G1
	if eL == 0 {
		goto Z
	}
	bN = aU
aa:
	eM = m.G1
	if eM == 0 {
		goto ab
	}
	O = bN
	ak = N
ac:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	fh = m.G1
	if fh == 0 {
		goto af
	}
	bT = ak
ag:
	an = c
	aX = O
	aY = bT
	aZ = t
	a0 = e
f:
	fi = m.G1
	if fi == 0 {
		goto ah
	}
	A = an
	P = aX
	Q = aY
	R = aZ
	S = a0
c:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
aj:
	fl = m.G1
	if fl == 0 {
		goto ak
	}
	ao = A
	ap = P
	aq = Q
	ar = R
	as = S
g:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	fR = m.G1
	if fR == 0 {
		goto an
	}
	a2 = ao
	b0 = ap
	b1 = aq
	b2 = ar
	b3 = as
ao:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
aq:
	fU = m.G1
	if fU == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 24
	b9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = ca
	a6 = cf
	o = cb
	a7 = cc
	p = cd
	q = ce
	goto k
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = n
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 24
	m.StepsLeft = b
	return 0
l:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	f = cm
	goto m
n:
	co = m.G0
	a8 = co - 32
	m.G0 = a8
	cp = m.G0
	a9 = 16
	au = cp - a9
	m.G0 = au
	m.StepsLeft = b - 1
	ba = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ba
	cq = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cr = Fn10815(m, cq)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + a9
	T = base.B2i32(cr != 0)
	d = a8
	goto o
p:
	if T != 0 {
		c = C
		F = T
		goto t
	}
	ct = m.G0
	av = ct - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bb = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bb
	cu = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	bc = Fn10839(m, cu)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto as
	}
	bd = 0
at:
	m.G0 = av + 16
	m.StepsLeft = b - 1
	cx = Fn9988(m, bd)
	a = m.M
	b = m.StepsLeft
	D = cx
	goto q
as:
	cv = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+32)))
	bd = cw
	goto at
r:
	E = 0
	cz = m.G1
	if cz == 2 {
		goto au
	}
	U = C
	aw = D
	ax = E
	ay = E
	az = E
	bf = E
av:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	bg = E
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	aA = bf
az:
	cT = m.G1
	bh = 0
	if base.B2i32(cT == bh)|base.B2i32(bg == bh) != 0 {
		goto aA
	}
	bi = U
aB:
	cW = m.G1
	if cW == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c6 = m.G1
	if c6 == 1 {
		h = C
		i = D
		j = o
		k = p
		l = q
		n = 0
		goto a
	}
	aB = bj
	goto s
au:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	U = cE
	aw = cF
	ax = cG
	ay = cH
	az = cI
	bf = cJ
	goto av
aD:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aA
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	bj = 0
	goto h
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bg = cQ
	goto ax
ay:
	m.StepsLeft = b - 1
	cS = Fn5279(m)
	a = m.M
	b = m.StepsLeft
	aA = cS
	goto az
aA:
	m.StepsLeft = b - 1
	cU = Fn4902(m, U, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aD
	}
	bi = cU
	goto aB
aC:
	bj = bi
	goto h
u:
	if c == 0 {
		A = c
		P = F
		Q = o
		R = p
		S = q
		goto c
	}
	if c&3 != 0 {
		A = c
		P = F
		Q = o
		R = p
		S = q
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c9&31 != 12 {
		A = c
		P = F
		Q = o
		R = p
		S = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = bk & -2
	aC = bl
	r = bk
	V = bl
	goto v
w:
	G = aC
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = base.B2i32(G == 25614836)
	if G == 25614836 {
		bo = G
		aG = bm
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if aD != 0 {
		G = aD
		goto aE
	}
	aE = aD
	aF = bm
	goto x
y:
	m.StepsLeft = b - 1
	Fn5108(m, V, 25614836)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dc = m.G1
	if dc == bn {
		h = c
		i = aE
		j = aF
		k = r
		l = V
		n = bn
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	W = c + 20
	if r&1 != 0 {
		goto aF
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	bp = df
aG:
	aH = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if aH == 0 {
		ao = c
		ap = aH
		aq = aG
		ar = r
		as = W
		goto g
	}
	H = aH
	X = d + 16
	e = W
	goto D
aF:
	bp = W
	goto aG
E:
	aI = 0
	dh = m.G1
	if dh == 2 {
		goto aH
	}
	J = X
	g = H
	bq = aI
	br = aI
	a3 = 0
aI:
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	Y = aI
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
	Z = bq
	y = br
aM:
	dA = m.G1
	bt = 0
	if base.B2i32(dA == bt)|base.B2i32(Y == bt) != 0 {
		goto aN
	}
	at = a3
aO:
	dC = m.G1
	if dC != 0 {
		goto aP
	}
	aa = base.B2i32(at < 0)
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	K = aa
aS:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(Y == 1) != 0 {
		goto aT
	}
	ab = y
aU:
	dI = m.G1
	bw = 0
	if base.B2i32(dI == bw)&base.B2i32(bw <= ab) != 0 {
		bz = K
		bA = ab
		goto aV
	}
	bx = K
	by = ab
aW:
	dJ = m.G1
	if dJ == 0 {
		goto aX
	}
	bz = bx
	bA = by
aV:
	dL = m.G1
	if dL == 0 {
		goto aY
	}
aZ:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(Y == 2) != 0 {
		goto a0
	}
b:
	dX = m.G1
	if dX == 1 {
		h = c
		i = H
		j = X
		k = r
		l = e
		n = 2
		goto a
	}
	goto F
aH:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(I)))
	dn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	do = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f4 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = dm
	g = dp
	bq = dn
	br = do
	a3 = f4
	goto aI
d:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aM
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = a4
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	goto b
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	Y = dw
	goto aK
aL:
	if g != 0 {
		bs = g + 44
		base.MemoryFill(m, bs, int32(0), int32(1024))
		dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
		Z = dz
		y = bs
		goto aM
	}
	m.StepsLeft = b - 1
	dy = Fn5334(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dy))) = 28
	f5 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(J))) = f5
	goto b
aN:
	bu = 0
	m.StepsLeft = b - 1
	f6 = Fn12470(m, Z, 0, bu)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aK = Z
		aL = y
		a4 = a3
		aM = bu
		goto d
	}
	at = f6
	goto aO
aP:
	aa = Z
	goto aQ
aR:
	if aa != 0 {
		bx = aa
		by = y
		goto aW
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = dE
	goto aS
aT:
	m.StepsLeft = b - 1
	dG = Fn12473(m, K, y, 1024)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dH = m.G1
	if dH == bv {
		aK = K
		aL = y
		a4 = at
		aM = bv
		goto d
	}
	ab = dG
	goto aU
aX:
	f7 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(J))) = f7
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dK | 2
	goto b
aY:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn260(m, J, g)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aK = bz
		aL = bA
		a4 = at
		aM = 2
		goto d
	}
	goto b
G:
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a5
	bB = base.B2i32(base.I32_wrap_i64(a5) == 0)
	if base.I32_wrap_i64(a5) == 0 {
		an = c
		aX = H
		aY = bB
		aZ = r
		a0 = e
		goto f
	}
	bC = bB
	goto H
J:
	f8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f8
	ad = d + 16
	s = d + 8
	goto K
L:
	m.StepsLeft = b - 1
	Fn255(m, ad, ac, s)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = c
		i = ac
		j = ad
		k = s
		l = e
		n = 3
		goto a
	}
	goto M
N:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = d4
	z = d3
	goto O
P:
	aN = 0
	d6 = m.G1
	if d6 == 2 {
		goto a1
	}
	ag = ae
	aO = z
	bF = aN
	bG = aN
a2:
	ef = m.G1
	if ef == 2 {
		goto a3
	}
	bH = aN
a4:
	em = m.G1
	if em == 0 {
		goto a5
	}
	aP = bF
	aQ = bG
a6:
	ep = m.G1
	bI = 0
	if base.B2i32(ep == bI)|base.B2i32(bH == bI) != 0 {
		goto a7
	}
	bJ = ag
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		h = c
		i = ae
		j = z
		k = s
		l = e
		n = 4
		goto a
	}
	ai = bK
	goto Q
a1:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(af)))
	ec = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = eb
	aO = ec
	bF = ee
	bG = ed
	goto a2
ba:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aP
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	bK = 0
	goto i
a3:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bH = el
	goto a4
a5:
	en = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	eo = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	aP = en
	aQ = eo
	goto a6
a7:
	m.StepsLeft = b - 1
	eq = Fn9507(m, aP, ag, aO, aQ)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto ba
	}
	bJ = eq
	goto a8
a9:
	bK = bJ
	goto i
R:
	m.StepsLeft = b - 1
	eE = Fn11067(m, ai)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = c
		i = ai
		j = z
		k = s
		l = e
		n = 5
		goto a
	}
	aR = eE
	goto S
T:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if eH&31 != 12 {
		a2 = c
		b0 = aR
		b1 = z
		b2 = s
		b3 = e
		goto ao
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = bL & -2
	aS = bM
	N = bM
	t = bL
	goto U
V:
	aj = aS
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 25614836 {
		bN = aj
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if aT != 0 {
		aj = aT
		goto bb
	}
	aU = aT
	goto W
X:
	m.StepsLeft = b - 1
	Fn5108(m, N, 25614836)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		h = c
		i = aU
		j = N
		k = t
		l = e
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if t&1 != 0 {
		goto bc
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = eN
bd:
	aV = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if aV == 0 {
		ao = c
		ap = aV
		aq = N
		ar = t
		as = e
		goto g
	}
	O = aV
	ak = d + 16
	goto ac
bc:
	bO = e
	goto bd
ad:
	eP = m.G1
	if eP == 2 {
		goto be
	}
	al = ak
	am = O
bf:
	eW = m.G1
	if eW == 2 {
		goto bg
	}
	bQ = 0
bh:
	e3 = m.G1
	if e3|am == 0 {
		goto bi
	}
	e5 = m.G1
	bR = 0
	if base.B2i32(e5 == bR)|base.B2i32(bQ == bR) != 0 {
		goto bj
	}
e:
	fg = m.G1
	if fg == 1 {
		h = c
		i = O
		j = ak
		k = t
		l = e
		n = 7
		goto a
	}
	goto ae
be:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bP)))
	eV = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	al = eU
	am = eV
	goto bf
bk:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = al
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = am
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	goto e
bg:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bQ = e2
	goto bh
bi:
	m.StepsLeft = b - 1
	e4 = Fn5334(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e4))) = 28
	f9 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(al))) = f9
	goto e
bj:
	m.StepsLeft = b - 1
	Fn260(m, al, am)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bk
	}
	goto e
af:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b4
	aW = base.I32_wrap_i64(b4)
	if aW != 0 {
		ac = O
		bD = aW
		bE = t
		goto I
	}
	bT = aW
	goto ag
ah:
	m.G0 = d + 32
	m.StepsLeft = b
	return an
ai:
	m.StepsLeft = b - 1
	Fn5109(m, A, 25238042)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		h = A
		i = P
		j = Q
		k = R
		l = S
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bU = 0
	fn = m.G1
	if fn == 2 {
		goto bl
	}
	bV = bU
bm:
	fu = m.G1
	if fu == 2 {
		goto bn
	}
	bW = bU
bo:
	fB = m.G1
	if fB == 0 {
		goto bp
	}
	a1 = bV
bq:
	fD = m.G1
	bX = 0
	if base.B2i32(fD == bX)|base.B2i32(bW == bX) != 0 {
		goto br
	}
bs:
	fF = m.G1
	if fF == 0 {
		goto bt
	}
bu:
	fQ = m.G1
	if fQ == 1 {
		h = ao
		i = ap
		j = aq
		k = ar
		l = as
		n = 9
		goto a
	}
	goto am
bl:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	bV = ft
	goto bm
bv:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bY
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + bZ
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = a1
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + bZ
	goto bu
bn:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bW = fA
	goto bo
bp:
	fC = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = fC
	goto bq
br:
	bY = 0
	m.StepsLeft = b - 1
	Fn5068(m, a1, 25270018, bY)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	Fn5109(m, a2, 25238042)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = a2
		i = b0
		j = b1
		k = b2
		l = b3
		n = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bL, bM, bN, bO, bP, v, bQ, bR, bS, bT, bU, d, af, n, aR int32
	var aS, bV, bW, bX, bY, bZ, b0, b1, e, b2, aT, ag, s, c, o, b3 int32
	var b4, I, b5, aU, ah, b6, b7, b8, b9, ca, aV, cb, cc, J, aW, cd int32
	var ce, cf, cg, ch, ci, cj, aX, ck, aY, p, aZ, cl, cm, cn, a0, co int32
	var cp, ai, cq, a1, cr, cs, ct, cu, cv, cw, cx, a2, cy, cz, cA, a3 int32
	var cB, a4, cC, cD, K, cE, aj, cF, cG, cH, cI, cJ, ak, cK, cL, cM int32
	var t, L, al, cN, cO, cP, cQ, cR, cS, cT, N, cU, a5, cV, cW, O int32
	var cX, cY, cZ, a6, a7, P, a8, a9, c0, c1, ba, c2, bb, am, c3, c4 int32
	var an, c5, bc, c6, c7, bd, c8, ao, ap, aq, c9, da, db, dc, dd, de int32
	var ar, df, dg, dh, be, bf, di, q, dj, bg, bh, dk, dl, as, dm, bi int32
	var bj, at, w, x, dn, Q, au, av, do, dp, dq, bk, dr, bl, ds, R int32
	var aw, S, k, T, r, dt, du, dv, dw, y, dx, dy, bm, ax, bn, dz int32
	var dA, bo, dB, z, dC, dD, dE, ay, dF, l, U, dG, dH, V, dI, az int32
	var dJ, dK, dL, dM, dN, W, dO, dP, dQ, dR, X, aA, bp, bq, dS, dT int32
	var dU, dV, dW, dX, dY, br, dZ, d0, d1, aB, aC, d2, bs, d3, d4, bt int32
	var d5, d6, d7, d8, d9, ea, eb, Y, ec, ed, ee, bu, ef, A, eg, u int32
	var eh, ei, ej, Z, ek, aa, bv, ab, ac, B, ad, el, C, D, E, F int32
	var em, bw, en, eo, ep, eq, er, bx, es, et, aD, by, eu, ev, ew, ex int32
	var ey, ez, eA, bz, eB, eC, aE, eD, aF, aG, eE, bA, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, bB, eN, eO, eP, eQ, eR, ae, aH, aI, aJ, eS, eT int32
	var eU, aK, aL, aM, aN, eV, bC, eW, eX, eY, eZ, e0, e1, e2, bD, e3 int32
	var e4, e5, e6, e7, e8, e9, bE, fa, fb, aO, fc, bF, bG, fd, fe, ff int32
	var fg, fh, fi, fj, bH, fk, fl, fm, fn, fo, fp, fq, aP, bI, bJ, bK int32
	var fr, fs, aQ, ft, fu, fv, f, g, h, i, j, fw, fx, fy, fz, fA int32
	var fB, G, fC, fD, fE int32
	var fF, fG int64
	H = 0
	bL = m.G1
	if bL == 2 {
		goto i
	}
	d = l0
	af = l1
	n = H
	aR = H
	aS = H
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	e = H
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	s = af
	c = aR
	o = aS
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	I = s
p:
	b5 = m.G1
	aU = 0
	if base.B2i32(b5 == aU)|base.B2i32(e == aU) != 0 {
		goto q
	}
	a4 = I
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	K = a4
t:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	q = K
v:
	dj = m.G1
	if dj == 0 {
		goto w
	}
	at = q
	w = n
	x = o
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	av = at
z:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
	bk = av
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	S = d
	k = bk
	T = w
	r = x
F:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	y = T
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	z = S
L:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	ay = y
N:
	dF = m.G1
	if dF == 0 {
		ab = z
		ac = k
		B = ay
		ad = r
		goto b
	}
	l = z
	U = ay
O:
	dG = m.G1
	if dG == 0 {
		goto P
	}
	V = r
Q:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	A = U
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	u = V
U:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
	Z = k
W:
	ek = m.G1
	if ek == 0 {
		goto X
	}
	bv = Z
Y:
	ab = l
	ac = bv
	B = A
	ad = u
b:
	el = m.G1
	if el == 0 {
		goto Z
	}
	C = ab
	D = ac
	E = B
	F = ad
c:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	eR = m.G1
	if eR == 0 {
		goto ac
	}
	ae = C
	aH = D
	aI = E
	aJ = F
ad:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
af:
	eU = m.G1
	if eU == 0 {
		goto ag
	}
	aK = ae
	aL = aH
	aM = aI
	aN = aJ
ah:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 9) != 0 {
		goto ai
	}
aj:
	fq = m.G1
	if fq == 0 {
		goto ak
	}
	aP = aK
	bI = aL
	bJ = aM
	bK = aN
al:
	fr = m.G1
	if fr == 0 {
		goto am
	}
	aQ = aP
an:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 10) != 0 {
		goto ao
	}
ap:
	fv = m.G1
	if fv == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bQ
	af = bU
	n = bS
	aR = bR
	aS = bT
	goto j
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = j
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 20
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
	e = b1
	goto l
m:
	aT = m.G0
	ag = aT - 48
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = af
	s = base.B2i32(d == 0)
	c = ag
	o = aT
	goto n
o:
	if s != 0 {
		C = d
		D = s
		E = n
		F = o
		goto c
	}
	if d&3 != 0 {
		C = d
		D = s
		E = n
		F = o
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b4&8 != 0 {
		C = d
		D = s
		E = n
		F = o
		goto c
	}
	I = c + 44
	goto p
q:
	ah = 0
	b6 = m.G1
	if b6 == 2 {
		goto ar
	}
	J = I
	aW = ah
as:
	cd = m.G1
	if cd == 2 {
		goto at
	}
	aX = ah
au:
	ck = m.G1
	if ck == 0 {
		goto av
	}
	p = aW
	aZ = ah
aw:
	cl = m.G1
	if cl == 0 {
		goto ax
	}
ay:
	cn = m.G1
	a0 = 0
	if base.B2i32(cn == a0)|base.B2i32(aX == a0) != 0 {
		goto az
	}
	ai = p
aA:
	cq = m.G1
	if cq == 0 {
		goto aB
	}
aC:
	a1 = ai
aD:
	cr = m.G1
	if cr == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = m.G1
	if cB == 1 {
		f = d
		g = I
		h = n
		i = o
		j = 0
		goto a
	}
	a4 = a3
	goto r
ar:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	cc = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	J = cb
	aW = cc
	goto as
aF:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = J
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	a3 = 0
	goto e
at:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aX = cj
	goto au
av:
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	p = aY
	aZ = base.B2i32(aY == 0)
	goto aw
ax:
	if aZ != 0 {
		goto f
	}
	if p&3 != 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if cm&31 == 5 {
		a1 = p
		goto aD
	}
f:
	goto ay
az:
	m.StepsLeft = b - 1
	co = Fn7654(m, p, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aF
	}
	ai = co
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	goto aC
aE:
	a3 = a1
	goto e
s:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = cD
	goto t
u:
	aj = 0
	cF = m.G1
	if cF == 2 {
		goto aG
	}
	t = K
	L = aj
	al = aj
aH:
	cN = m.G1
	if cN == 2 {
		goto aI
	}
	N = aj
aJ:
	cU = m.G1
	a5 = 0
	if base.B2i32(cU == a5)|base.B2i32(N == a5) != 0 {
		goto aK
	}
	O = al
aL:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto aM
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	a6 = 127
	a7 = int32(uint32(cZ)>>22) & a6
	P = a7
	a8 = base.B2i32(a7 != a6)
aN:
	if a8 != 0 {
		goto aO
	}
	a9 = 1
aP:
	if a9 != 0 {
		goto aQ
	}
	am = P
aR:
	c3 = m.G1
	if c3 == 0 {
		goto aS
	}
	an = am
aT:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(N == 2) != 0 {
		goto aU
	}
	bd = t
aV:
	c8 = m.G1
	if c8 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = 1
	di = m.G1
	if di == bf {
		f = d
		g = K
		h = n
		i = o
		j = bf
		goto a
	}
	q = be
	goto v
aG:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = cK
	L = cM
	al = cL
	goto aH
d:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aq
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ap
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	be = 0
	goto g
aI:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	N = cT
	goto aJ
aK:
	m.StepsLeft = b - 1
	cV = Fn4651(m)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ao = L
		ap = al
		aq = 0
		goto d
	}
	O = cV
	goto aL
aM:
	P = L
	a8 = L
	goto aN
aO:
	a9 = cX
	goto aP
aQ:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(N == 1) != 0 {
		goto aX
	}
	bb = P
aY:
	am = bb
	goto aR
aX:
	m.StepsLeft = b - 1
	c1 = Fn4593(m, t)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c2 = m.G1
	if c2 == ba {
		ao = P
		ap = O
		aq = ba
		goto d
	}
	bb = c1
	goto aY
aS:
	m.StepsLeft = b - 1
	c4 = Fn4600(m, am)
	a = m.M
	b = m.StepsLeft
	an = c4
	goto aT
aU:
	bc = 2
	m.StepsLeft = b - 1
	c6 = Fn9543(m, t, an, O, 0, bc)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ao = an
		ap = O
		aq = bc
		goto d
	}
	bd = c6
	goto aV
aW:
	be = bd
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	bg = q + 16
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if dk&32 != 0 {
		goto aZ
	}
	as = bg
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = as
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if dm&31 != 12 {
		ae = d
		aH = q
		aI = as
		aJ = bh
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = bi & -2
	at = bj
	w = bi
	x = bj
	goto x
aZ:
	dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	as = dl
	goto a0
y:
	Q = at
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 25614836 {
		bk = Q
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	if au != 0 {
		Q = au
		goto a1
	}
	av = au
	goto z
A:
	m.StepsLeft = b - 1
	Fn5108(m, x, 25614836)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = d
		g = av
		h = w
		i = x
		j = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bl = d + 20
	if w&1 == 0 {
		goto a2
	}
	R = bl
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aw == 0 {
		aK = R
		aL = aw
		aM = w
		aN = x
		goto ah
	}
	fF = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fF
	S = R
	k = aw
	T = c + 16
	r = c + 28
	goto F
a2:
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	R = ds
	goto a3
G:
	m.StepsLeft = b - 1
	Fn255(m, r, k, T)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = S
		g = k
		h = T
		i = r
		j = 3
		goto a
	}
	goto H
I:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = dw
	goto J
K:
	if y != 0 {
		l = S
		U = y
		goto O
	}
	dy = m.G0
	bm = 16
	ax = dy - bm
	m.G0 = ax
	m.StepsLeft = b - 1
	bn = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bn
	dz = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	dA = Fn10815(m, dz)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + bm
	bo = base.B2i32(dA != 0)
	if bo != 0 {
		dB = *(*int32)(unsafe.Add(a, uint32(c)+44))
		z = dB
		goto L
	}
	ab = bo
	ac = k
	B = 2
	ad = r
	goto b
M:
	m.StepsLeft = b - 1
	dD = Fn11067(m, z)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		f = z
		g = k
		h = y
		i = r
		j = 4
		goto a
	}
	ay = dD
	goto N
P:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = dH
	goto Q
R:
	az = 0
	dJ = m.G1
	if dJ == 2 {
		goto a4
	}
	X = U
	aA = V
	bp = az
	bq = az
a5:
	dS = m.G1
	if dS == 2 {
		goto a6
	}
	br = az
a7:
	dZ = m.G1
	if dZ == 0 {
		goto a8
	}
	aB = bp
	aC = bq
a9:
	d2 = m.G1
	bs = 0
	if base.B2i32(d2 == bs)|base.B2i32(br == bs) != 0 {
		goto ba
	}
	bt = X
bb:
	d5 = m.G1
	if d5 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ef = m.G1
	if ef == 1 {
		f = l
		g = k
		h = U
		i = V
		j = 5
		goto a
	}
	A = bu
	goto S
a4:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(W)))
	dP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dO
	aA = dP
	bp = dR
	bq = dQ
	goto a5
bd:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 16
	bu = 0
	goto h
a6:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	br = dY
	goto a7
a8:
	d0 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	d1 = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	aB = d0
	aC = d1
	goto a9
ba:
	m.StepsLeft = b - 1
	d3 = Fn9507(m, aB, X, aA, aC)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto bd
	}
	bt = d3
	goto bb
bc:
	bu = bt
	goto h
T:
	fG = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fG
	u = c + 8
	goto U
V:
	m.StepsLeft = b - 1
	ei = Fn257(m, k, u)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = l
		g = k
		h = A
		i = u
		j = 6
		goto a
	}
	Z = ei
	goto W
X:
	if Z != 0 {
		aP = l
		bI = Z
		bJ = A
		bK = u
		goto al
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa < 0 {
		ab = l
		ac = aa
		B = A
		ad = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa - 1
	bv = aa
	goto Y
Z:
	m.G0 = c + 48
	m.StepsLeft = b
	return B
aa:
	bw = 0
	en = m.G1
	if en == 2 {
		goto be
	}
	aD = 25316021
	by = bw
bf:
	eu = m.G1
	if eu == 2 {
		goto bg
	}
	bz = bw
bh:
	eB = m.G1
	if eB == 0 {
		goto bi
	}
	aF = aD
	aG = by
bj:
	eE = m.G1
	bA = 0
	if base.B2i32(eE == bA)|base.B2i32(bz == bA) != 0 {
		goto bk
	}
bl:
	eG = m.G1
	if eG == 0 {
		goto bm
	}
bn:
	eQ = m.G1
	if eQ == 1 {
		f = C
		g = D
		h = E
		i = F
		j = 7
		goto a
	}
	goto ab
be:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bx)))
	et = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aD = es
	by = et
	goto bf
bo:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aF
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aG
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	goto bn
bg:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bz = eA
	goto bh
bi:
	eC = m.G0
	aE = eC - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	eD = *(*int32)(unsafe.Add(a, _consts[14]))
	aF = eD
	aG = aE
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5068(m, aF, 25203033, aG)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bo
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5109(m, ae, 25238042)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		f = ae
		g = aH
		h = aI
		i = aJ
		j = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bC = 0
	eW = m.G1
	if eW == 2 {
		goto bp
	}
	bD = bC
bq:
	e3 = m.G1
	if e3 == 2 {
		goto br
	}
	bE = bC
bs:
	fa = m.G1
	if fa == 0 {
		goto bt
	}
	aO = bD
bu:
	fc = m.G1
	bF = 0
	if base.B2i32(fc == bF)|base.B2i32(bE == bF) != 0 {
		goto bv
	}
bw:
	fe = m.G1
	if fe == 0 {
		goto bx
	}
by:
	fp = m.G1
	if fp == 1 {
		f = aK
		g = aL
		h = aM
		i = aN
		j = 9
		goto a
	}
	goto aj
bp:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bD = e2
	goto bq
bz:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bG
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + bH
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = aO
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + bH
	goto by
br:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	bE = e9
	goto bs
bt:
	fb = *(*int32)(unsafe.Add(a, _consts[13]))
	aO = fb
	goto bu
bv:
	bG = 0
	m.StepsLeft = b - 1
	Fn5068(m, aO, 25270018, bG)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bz
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(aP))) = -1
	fs = *(*int32)(unsafe.Add(a, _consts[13]))
	aQ = fs
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5068(m, aQ, 25291435, 0)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = aQ
		g = bI
		h = bJ
		i = bK
		j = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, bd, be, bf, bg, bh, g, bi, bj, bk, bl, bm, bn, bo, b, d int32
	var e, aE, aF, aG, w, bp, bq, br, bs, bt, bu, bv, h, bw, bx, aH int32
	var aa, i, by, D, bz, ab, x, bA, ac, aI, bB, bC, ad, aJ, bD, bE int32
	var ae, aK, bF, bG, aL, E, bH, af, F, aM, bI, bJ, aN, bK, bL, G int32
	var k, bM, aO, aP, bN, bO, ag, bP, H, bQ, aQ, bR, ah, bS, aR, bT int32
	var bU, aS, ai, aj, ak, al, bV, I, am, y, l, an, bW, aT, bX, bY int32
	var bZ, b0, b1, J, b2, b3, b4, b5, K, ao, ap, aU, b6, b7, b8, b9 int32
	var ca, cb, cc, aV, cd, ce, aq, cf, aW, cg, ch, aX, ci, cj, ck, cl int32
	var cm, cn, co, L, cp, cq, cr, aY, aZ, cs, ar, ct, cu, cv, N, O int32
	var P, cw, a0, cx, cy, a1, cz, cA, cB, z, f, a2, a3, Q, cC, cD int32
	var A, B, cE, a4, R, cF, a5, cG, cH, as, cI, cJ, cK, at, au, av int32
	var cL, n, S, C, aw, cM, a6, cN, cO, cP, cQ, cR, T, cS, cT, cU int32
	var cV, U, ax, ay, a7, cW, cX, cY, cZ, c0, c1, c2, a8, c3, c4, az int32
	var c5, a9, c6, c7, ba, c8, c9, da, db, dc, dd, de, V, df, dg, dh int32
	var bb, di, aA, dj, dk, dl, W, X, dm, bc, dn, do, dp, dq, dr, Y int32
	var aB, aC, Z, ds, dt, aD, du, dv, dw, dx, o, p, q, r, s, t int32
	var u, dy, dz, dA, dB, dC, dD, j, dE, dF, dG int32
	_, _ = dn, dv
	v = 0
	bd = m.G1
	if bd == 2 {
		goto k
	}
	b = l0
	d = l1
	e = l2
	aE = v
	aF = v
	aG = v
	w = v
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	h = v
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	aa = aF
	i = aG
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	G = aE
	k = aa
r:
	bM = m.G1
	aO = 0
	if base.B2i32(bM == aO)|base.B2i32(h == aO) != 0 {
		goto s
	}
	ag = G
t:
	bP = m.G1
	if bP != 0 {
		goto u
	}
	H = base.B2i32(ag == 0)
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	I = d
	am = e
	y = H
	l = k
	an = w
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ar = I
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	N = ar
	O = am
	P = an
B:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	a1 = N
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	z = a1
	f = O
	a2 = y
	a3 = l
	Q = P
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	A = a2
	B = a3
H:
	cE = m.G1
	if cE == 0 {
		goto I
	}
	n = z
	S = f
	C = A
	aw = B
J:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	aA = S
L:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	W = aA
	X = aw
N:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	Y = n
	aB = W
	aC = C
	Z = X
d:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	aD = b
S:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
a:
	dx = m.G1
	if dx == 0 {
		goto U
	}
V:
	m.StepsLeft = c
	return
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = bi
	d = bo
	e = bj
	aE = bl
	aF = bk
	aG = bm
	w = bn
	goto l
b:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = u
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 28
	m.StepsLeft = c
	return
m:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	h = bv
	goto n
o:
	bx = m.G0
	aH = bx - 32
	m.G0 = aH
	aa = base.B2i32(d == 3889)
	i = aH
	goto p
q:
	if aa != 0 {
		goto a
	}
	if uint32(d) < 175 {
		goto c
	}
	if d&14 != 0 {
		goto c
	}
	D = 0
	bz = m.G0
	ab = bz - 16
	if 174 < uint32(d) {
		goto W
	}
	x = d
X:
	if x == 0 {
		af = D
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(bA) <= uint32(x) {
		af = D
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	aI = ac + 20
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if bB&1 == 0 {
		goto Y
	}
	ad = aI
Z:
	aJ = int32(uint32(x) >> 9)
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bD) <= uint32(aJ) {
		E = D
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bE+aJ<<2)))
	if ae == 0 {
		E = D
		goto f
	}
	aK = ae + 20
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if bF&1 == 0 {
		goto aa
	}
	aL = aK
ab:
	E = aL + x&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	if E == 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E+4)))
	af = bH
e:
	F = af
ad:
	if F == 0 {
		goto c
	}
	aM = F + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bI&32 != 0 {
		goto ae
	}
	aN = aM
af:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bK == 95 {
		goto a
	}
c:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	G = bL
	k = 0
	goto r
W:
	x = int32(uint32(d) >> 4)
	goto X
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	ad = bC
	goto Z
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bG
	goto ab
ac:
	F = 0
	goto ad
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bJ
	goto af
s:
	aP = 0
	m.StepsLeft = c - 1
	bN = Fn9417(m, G, d, aP)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = b
		p = d
		q = e
		r = G
		s = k
		t = w
		u = aP
		goto b
	}
	ag = bN
	goto t
u:
	H = ag
	goto v
w:
	if H != 0 {
		z = d
		f = e
		a2 = H
		a3 = k
		Q = w
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ != bR {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah != aQ {
		ai = e
		aj = 0
		ak = k
		al = ah
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS + aR
	ai = aS
	aj = bS
	ak = bU
	al = ah
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	I = bV
	am = ai
	y = aj
	l = ak
	an = al
	goto x
ag:
	ai = e
	aj = 0
	ak = k
	al = w
	goto g
y:
	aT = 0
	bX = m.G1
	if bX == 2 {
		goto ah
	}
	K = 25268797
	ao = 24
	ap = I
	aU = aT
ai:
	b6 = m.G1
	if b6 == 2 {
		goto aj
	}
	aV = aT
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	aq = aU
am:
	cf = m.G1
	aW = 0
	if base.B2i32(cf == aW)|base.B2i32(aV == aW) != 0 {
		goto an
	}
	aX = K
ao:
	ci = m.G1
	if ci == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = 1
	cs = m.G1
	if cs == aZ {
		o = b
		p = I
		q = am
		r = y
		s = l
		t = an
		u = aZ
		goto b
	}
	ar = aY
	goto z
ah:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = b2
	ao = b3
	ap = b4
	aU = b5
	goto ai
aq:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aq
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aY = 0
	goto h
aj:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aV = cc
	goto ak
al:
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = ce
	goto am
an:
	m.StepsLeft = c - 1
	cg = Fn9507(m, aq, K, ao, ap)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aq
	}
	aX = cg
	goto ao
ap:
	aY = aX
	goto h
A:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ar
	cv = *(*int32)(unsafe.Add(a, _consts[17]))
	N = cv
	O = cu
	P = i + 16
	goto B
C:
	a0 = 1
	m.StepsLeft = c - 1
	cx = Fn10868(m, O, N, a0, P)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == a0 {
		o = b
		p = N
		q = O
		r = y
		s = l
		t = P
		u = 2
		goto b
	}
	a1 = cx
	goto D
E:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	cB = cA | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(cB)
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	goto a
G:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	A = base.B2i32(z == 0)
	B = cD
	goto H
I:
	if A != 0 {
		Y = z
		aB = f
		aC = A
		Z = B
		goto d
	}
	if B&268435456 == 0 {
		Y = z
		aB = f
		aC = A
		Z = B
		goto d
	}
	a4 = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != cF {
		goto ar
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cG = base.B2i32(a5 != R)
	if a5 != R {
		at = a4
		au = 0
		av = cG
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as + cK
	at = cJ
	au = cH
	av = as
i:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	n = at
	S = cL
	C = au
	aw = av
	goto J
ar:
	at = a4
	au = 0
	av = R
	goto i
K:
	a6 = 0
	cN = m.G1
	if cN == 2 {
		goto as
	}
	U = 25227681
	ax = 39
	ay = S
	a7 = a6
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a8 = a6
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	az = a7
ax:
	c5 = m.G1
	a9 = 0
	if base.B2i32(c5 == a9)|base.B2i32(a8 == a9) != 0 {
		goto ay
	}
	ba = U
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	di = m.G1
	if di == 1 {
		o = b
		p = n
		q = S
		r = C
		s = aw
		t = Q
		u = 3
		goto b
	}
	aA = bb
	goto L
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cS
	ax = cT
	ay = cU
	a7 = cV
	goto at
aB:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	bb = 0
	goto j
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a8 = c2
	goto av
aw:
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	az = c4
	goto ax
ay:
	m.StepsLeft = c - 1
	c6 = Fn9507(m, az, U, ax, ay)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aB
	}
	ba = c6
	goto az
aA:
	bb = ba
	goto j
M:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	dl = *(*int32)(unsafe.Add(a, _consts[17]))
	W = dl
	X = dk
	goto N
O:
	bc = 1
	m.StepsLeft = c - 1
	dn = Fn10868(m, X, W, bc, i)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bc {
		o = b
		p = n
		q = W
		r = C
		s = X
		t = Q
		u = 4
		goto b
	}
	goto P
Q:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	dr = dq | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(dr)
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z | 536870912
	dt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aD = dt
	goto S
T:
	m.StepsLeft = c - 1
	dv = Fn9420(m, aD, Y, 0)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = aD
		p = Y
		q = aB
		r = aC
		s = Z
		t = Q
		u = 5
		goto b
	}
	goto a
U:
	m.G0 = i + 32
	goto V
}
func Fn1620(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dg, dh, di, dj, dk, v, dl, dm, dn, do, dp, dq, o, aB, aC int32
	var bz, aD, p, dr, ds, dt, du, dv, dw, dx, e, dy, dz, bA, c, dA int32
	var bB, W, dB, dC, dD, dE, dF, X, dG, dH, dI, dJ, r, w, G, bC int32
	var dK, dL, dM, dN, dO, dP, dQ, aE, dR, x, dS, dT, bD, bE, bF, Y int32
	var Z, dU, aF, bG, dV, bH, dW, dX, dY, bI, dZ, bJ, aa, ab, d0, d1 int32
	var aG, d2, bK, d3, d4, bL, bM, bN, bO, d5, d6, d7, d8, d9, ea, ac int32
	var eb, ec, ed, bP, ee, g, ef, bQ, ad, ae, eg, bR, H, af, eh, bS int32
	var aH, ei, bT, aI, aJ, ej, ag, ek, el, em, en, eo, I, ep, eq, er int32
	var es, et, aK, ah, bU, aL, bV, eu, ev, ew, ex, ey, ez, eA, aM, eB int32
	var bW, aN, aO, aP, eC, bX, eD, eE, y, eF, bY, eG, eH, bZ, aQ, eI int32
	var b0, eJ, eK, b1, b2, b3, eL, eM, eN, eO, eP, eQ, J, eR, eS, eT int32
	var b4, b5, eU, aR, eV, s, eW, b6, eX, z, A, eY, b7, K, ai, eZ int32
	var b8, aS, e0, b9, ca, aj, e1, ak, e2, e3, e4, e5, e6, L, e7, e8 int32
	var e9, fa, fb, aT, al, cb, aU, cc, fc, fd, fe, ff, fg, fh, fi, aV int32
	var fj, cd, aW, aX, aY, fk, ce, fl, fm, B, fn, cf, fo, fp, cg, aZ int32
	var fq, ch, fr, fs, ci, cj, ck, ft, fu, fv, fw, fx, fy, N, fz, fA int32
	var fB, cl, fC, a0, fD, q, fE, cm, fF, fG, fH, am, fI, cn, O, an int32
	var fJ, co, a1, fK, cp, cq, cr, fL, cs, ao, a2, a3, fM, ap, fN, fO int32
	var fP, fQ, fR, P, fS, fT, fU, fV, fW, a4, aq, ct, a5, cu, fX, fY int32
	var fZ, f0, f1, f2, f3, a6, f4, cv, a7, a8, a9, f5, cw, f6, f7, C int32
	var f8, cx, f9, ga, cy, ba, gb, cz, gc, gd, cA, cB, cC, ge, gf, gg int32
	var gh, gi, gj, Q, gk, gl, gm, cD, gn, bb, gp, f, bc, bd, d, gq int32
	var R, gr, ar, gs, cE, gt, gu, gv, gw, gx, be, gy, gz, gA, as, bf int32
	var cF, gB, gC, gD, gE, gF, gG, gH, cG, gI, gJ, bg, gK, cH, cI, gL int32
	var gM, cJ, gN, gO, gP, gQ, gR, gS, gT, bh, gU, gV, gW, cK, gX, bi int32
	var gY, bj, bk, gZ, at, g0, g1, g2, g3, g4, bl, g5, g6, g7, au, bm int32
	var cL, g8, g9, ha, hb, hc, hd, he, cM, hf, hg, bn, hh, cN, cO, hi int32
	var hj, cP, hk, hl, hm, hn, ho, hp, hq, bo, hr, hs, ht, cQ, hu, cR int32
	var hv, hw, cS, t, S, hx, cT, cU, hy, hz, cV, hA, D, hB, hC, hD int32
	var bp, hE, hF, hG, av, hH, hI, hJ, bq, hK, cW, T, aw, hL, cX, br int32
	var hM, cY, cZ, c0, hN, c1, ax, c2, c3, hO, ay, hP, hQ, hR, hS, hT int32
	var U, hU, hV, hW, hX, hY, bs, az, c4, bt, c5, hZ, h0, h1, h2, h3 int32
	var h4, h5, bu, h6, c6, bv, bw, bx, h7, c7, h8, h9, E, ia, c8, ib int32
	var ic, c9, by, id, da, ie, ig, db, dc, dd, ih, ii, ij, ik, il, im int32
	var V, in, io, ip, de, iq, df, aA, ir, h, i, j, k, l, n, is int32
	var it, iu, iv, iw, ix, F, iy, iz, iA int32
	u = 0
	dg = m.G1
	if dg == 2 {
		goto x
	}
	o = l0
	aB = u
	aC = u
	bz = u
	aD = u
	p = u
y:
	dr = m.G1
	if dr == 2 {
		goto z
	}
	e = u
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	c = bz
C:
	dA = m.G1
	bB = 0
	if base.B2i32(dA == bB)|base.B2i32(e == bB) != 0 {
		goto D
	}
	g = aD
E:
	ef = m.G1
	if ef == 0 {
		goto F
	}
	ad = aB
	ae = aC
G:
	eg = m.G1
	if eg == 0 {
		goto H
	}
	aJ = o
I:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	aR = aJ
K:
	eV = m.G1
	if eV == 0 {
		aA = aR
		goto f
	}
	s = aR
L:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	z = ad
	A = ae
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	aj = s
P:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	a0 = aj
R:
	fD = m.G1
	if fD == 0 {
		aA = a0
		goto f
	}
	q = a0
S:
	fE = m.G1
	if z != 0 {
		goto T
	}
	cm = 1
U:
	if cm != 0 {
		goto V
	}
	f = q
	bc = z
	bd = A
	d = g
W:
	gq = m.G1
	if gq != 0 {
		goto X
	}
	R = base.B2i32(bc < 6)
Y:
	gr = m.G1
	if gr == 0 {
		goto Z
	}
	ar = bd
aa:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bi = R
ac:
	gY = m.G1
	if gY == 0 {
		t = bi
		S = ar
		goto ad
	}
	bj = bi
	bk = ar
ae:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	cR = bj
ag:
	hv = m.G1
	if hv == 0 {
		goto ah
	}
	cS = bk
ai:
	t = cR
	S = cS
ad:
	hx = m.G1
	if hx == 0 {
		goto aj
	}
	D = p
ak:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	bp = S
am:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	av = bp
ao:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
	bq = t
aq:
	hK = m.G1
	if hK == 0 {
		goto ar
	}
	ax = f
	c2 = d
	c3 = D
as:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	df = ax
au:
	aA = df
f:
	ir = m.G1
	if ir == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+16))
	do = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	o = dl
	aB = dp
	aC = dn
	bz = dq
	aD = dm
	p = do
	goto y
a:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = n
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = l
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 24
	m.StepsLeft = b
	return 0
z:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	e = dx
	goto A
B:
	dz = m.G0
	bA = dz - 80
	m.G0 = bA
	c = bA
	goto C
D:
	W = 0
	dB = m.G1
	if dB == 2 {
		goto aw
	}
	r = o
	w = 25746108
	G = W
	bC = W
ax:
	dK = m.G1
	if dK == 2 {
		goto ay
	}
	aE = W
az:
	dR = m.G1
	if dR != 0 {
		goto aA
	}
	x = base.B2i32(r == 0)
aB:
	dS = m.G1
	if dS == 0 {
		goto aC
	}
	bF = W
	Y = G
	Z = x
aD:
	dU = m.G1
	if dU == 0 {
		goto aE
	}
aF:
	dV = m.G1
	bH = 0
	if base.B2i32(dV == bH)|base.B2i32(aE == bH) != 0 {
		goto aG
	}
aH:
	dX = m.G1
	if dX == 0 {
		goto aI
	}
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	aa = Y
	ab = Z
g:
	d0 = m.G1
	if d0 == 0 {
		goto aL
	}
	aG = w
aM:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aE == 1) != 0 {
		goto aN
	}
aO:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		h = o
		i = aB
		j = aC
		k = aD
		l = p
		n = 0
		goto a
	}
	g = bP
	goto E
aw:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	dH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = dG
	w = dH
	G = dJ
	bC = dI
	goto ax
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bO
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bM
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	bP = 0
	goto h
ay:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aE = dQ
	goto az
aA:
	x = bC
	goto aB
aC:
	if x != 0 {
		aa = G
		ab = x
		goto g
	}
	if r&3 != 0 {
		aa = G
		ab = x
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if dT&31 != 12 {
		aa = G
		ab = x
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bE = bD & -2
	bF = bE
	Y = bD
	Z = bE
	goto aD
aE:
	aF = bF
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == aF {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if bG != 0 {
		aF = bG
		goto aQ
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5108(m, Z, w)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bL = w
		bM = Y
		bN = Z
		bO = 0
		goto i
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bI = r + 20
	if Y&1 != 0 {
		goto aR
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dZ
aS:
	bP = bJ
	goto h
aR:
	bJ = bI
	goto aS
aL:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = d1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5109(m, r, aG)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d3 = m.G1
	if d3 == bK {
		bL = aG
		bM = aa
		bN = ab
		bO = bK
		goto i
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = base.B2i32(bQ != 2)
	ae = bQ
	goto G
H:
	if ad != 0 {
		s = o
		goto L
	}
	if o == 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	H = o + 4
b:
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af == 0 {
		goto aT
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if eh&8220 != 0 {
		goto aU
	}
	bT = af
aV:
	aI = bT
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = aI
	goto I
j:
	switch o {
	case 0:
		H = 28510356
		goto b
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if o&1 != 0 {
		goto aZ
	}
	bR = 28511836
a0:
	H = bR
	goto b
aY:
	H = 28510352
	goto b
aX:
	H = 28510348
	goto b
aZ:
	bR = 28510284
	goto a0
aT:
	aI = 0
	goto aW
aU:
	bS = af
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bS+20)))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ei&8220 != 0 {
		bS = aH
		goto a1
	}
	bT = aH
	goto aV
J:
	ag = 0
	ek = m.G1
	if ek == 2 {
		goto a2
	}
	aK = 25332152
	ah = c
	bU = ag
	aL = ag
	bV = ag
a3:
	eu = m.G1
	if eu == 2 {
		goto a4
	}
	aM = ag
a5:
	eB = m.G1
	if eB == 0 {
		goto a6
	}
	aO = bU
	aP = bV
a7:
	eC = m.G1
	bX = 0
	if base.B2i32(eC == bX)|base.B2i32(aM == bX) != 0 {
		goto a8
	}
	y = aO
a9:
	eF = m.G1
	if eF == 0 {
		goto ba
	}
	aQ = aL
bb:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aM == 1) != 0 {
		goto bc
	}
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b5 = 1
	eU = m.G1
	if eU == b5 {
		h = aJ
		i = ad
		j = ae
		k = g
		l = p
		n = b5
		goto a
	}
	aR = b4
	goto K
a2:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 20
	eo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	er = *(*int32)(unsafe.Add(a, uint32(I)+12))
	es = *(*int32)(unsafe.Add(a, uint32(I)+16))
	et = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aK = ep
	ah = et
	bU = eq
	aL = er
	bV = es
	goto a3
l:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = b3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aP
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	b4 = 0
	goto k
a4:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aM = eA
	goto a5
a6:
	bW = m.G0
	aN = bW - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ah
	aO = bW
	aP = aN
	goto a7
a8:
	m.StepsLeft = b - 1
	eD = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		b1 = aO
		b2 = aL
		b3 = 0
		goto l
	}
	y = eD
	goto a9
ba:
	bY = y + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if eG&32 != 0 {
		goto bf
	}
	bZ = bY
bg:
	aQ = bZ
	goto bb
bf:
	eH = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = eH
	goto bg
bc:
	m.StepsLeft = b - 1
	Fn9396(m, y, aQ, aK, ah)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eJ = m.G1
	if eJ == b0 {
		b1 = y
		b2 = aQ
		b3 = b0
		goto l
	}
	goto bd
be:
	m.G0 = aP + 16
	b4 = y
	goto k
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = b6
	A = base.B2i32(b6 < eX)
	goto N
O:
	if A != 0 {
		q = s
		goto S
	}
	if s == 0 {
		goto m
	}
	if s&3 != 0 {
		goto m
	}
	K = s + 4
c:
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if ai == 0 {
		goto bh
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if eZ&8220 != 0 {
		goto bi
	}
	b9 = ai
bj:
	ca = b9
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ca
	aj = c - -64
	goto P
m:
	switch s {
	case 0:
		K = 28510356
		goto c
	default:
	case 2:
		goto bl
	case 6:
		goto bm
	}
	if s&1 != 0 {
		goto bn
	}
	b7 = 28511836
bo:
	K = b7
	goto c
bm:
	K = 28510352
	goto c
bl:
	K = 28510348
	goto c
bn:
	b7 = 28510284
	goto bo
bh:
	ca = 0
	goto bk
bi:
	b8 = ai
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b8+20)))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if e0&8220 != 0 {
		b8 = aS
		goto bp
	}
	b9 = aS
	goto bj
Q:
	ak = 0
	e2 = m.G1
	if e2 == 2 {
		goto bq
	}
	aT = 25331590
	al = aj
	cb = ak
	aU = ak
	cc = ak
br:
	fc = m.G1
	if fc == 2 {
		goto bs
	}
	aV = ak
bt:
	fj = m.G1
	if fj == 0 {
		goto bu
	}
	aX = cb
	aY = cc
bv:
	fk = m.G1
	ce = 0
	if base.B2i32(fk == ce)|base.B2i32(aV == ce) != 0 {
		goto bw
	}
	B = aX
bx:
	fn = m.G1
	if fn == 0 {
		goto by
	}
	aZ = aU
bz:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aV == 1) != 0 {
		goto bA
	}
bB:
	fs = m.G1
	if fs == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fC = m.G1
	if fC == 1 {
		h = aj
		i = z
		j = A
		k = g
		l = p
		n = 2
		goto a
	}
	a0 = cl
	goto R
bq:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	e8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aT = e7
	al = fb
	cb = e8
	aU = e9
	cc = fa
	goto br
o:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ck
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aY
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 20
	cl = 0
	goto n
bs:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aV = fi
	goto bt
bu:
	cd = m.G0
	aW = cd - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = al
	aX = cd
	aY = aW
	goto bv
bw:
	m.StepsLeft = b - 1
	fl = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		ci = aX
		cj = aU
		ck = 0
		goto o
	}
	B = fl
	goto bx
by:
	cf = B + 16
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fo&32 != 0 {
		goto bD
	}
	cg = cf
bE:
	aZ = cg
	goto bz
bD:
	fp = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = fp
	goto bE
bA:
	m.StepsLeft = b - 1
	Fn9396(m, B, aZ, aT, al)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fr = m.G1
	if fr == ch {
		ci = B
		cj = aZ
		ck = ch
		goto o
	}
	goto bB
bC:
	m.G0 = aY + 16
	cl = B
	goto n
T:
	cm = fE
	goto U
V:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 3) != 0 {
		goto bF
	}
	am = A
bG:
	fI = m.G1
	if fI == 0 {
		goto bH
	}
	ao = q
	a2 = z
	a3 = g
bI:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 4) != 0 {
		goto bJ
	}
	bb = ao
bK:
	gp = m.G1
	if gp == 0 {
		aA = bb
		goto f
	}
	f = bb
	bc = a2
	bd = am
	d = a3
	goto W
bF:
	m.StepsLeft = b - 1
	fG = Fn1626(m, g)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = q
		i = z
		j = A
		k = g
		l = p
		n = 3
		goto a
	}
	am = fG
	goto bG
bH:
	if q == 0 {
		goto p
	}
	if q&3 != 0 {
		goto p
	}
	O = q + 4
d:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if an == 0 {
		goto bL
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if fJ&8220 != 0 {
		goto bM
	}
	cp = an
bN:
	cq = cp
bO:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cq
	ao = c + 16
	a2 = cr
	a3 = cs
	goto bI
p:
	switch q {
	case 0:
		O = 28510356
		goto d
	default:
	case 2:
		goto bP
	case 6:
		goto bQ
	}
	if q&1 != 0 {
		goto bR
	}
	cn = 28511836
bS:
	O = cn
	goto d
bQ:
	O = 28510352
	goto d
bP:
	O = 28510348
	goto d
bR:
	cn = 28510284
	goto bS
bL:
	cq = 0
	goto bO
bM:
	co = an
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(co+20)))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if fK&8220 != 0 {
		co = a1
		goto bT
	}
	cp = a1
	goto bN
bJ:
	ap = 0
	fN = m.G1
	if fN == 2 {
		goto bU
	}
	a4 = 25332409
	aq = ao
	ct = ap
	a5 = ap
	cu = ap
bV:
	fX = m.G1
	if fX == 2 {
		goto bW
	}
	a6 = ap
bX:
	f4 = m.G1
	if f4 == 0 {
		goto bY
	}
	a8 = ct
	a9 = cu
bZ:
	f5 = m.G1
	cw = 0
	if base.B2i32(f5 == cw)|base.B2i32(a6 == cw) != 0 {
		goto b0
	}
	C = a8
b1:
	f8 = m.G1
	if f8 == 0 {
		goto b2
	}
	ba = a5
b3:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(a6 == 1) != 0 {
		goto b4
	}
b5:
	gd = m.G1
	if gd == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gn = m.G1
	if gn == 1 {
		h = ao
		i = a2
		j = am
		k = a3
		l = p
		n = 4
		goto a
	}
	bb = cD
	goto bK
bU:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 20
	fR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(P)))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a4 = fS
	aq = fW
	ct = fT
	a5 = fU
	cu = fV
	goto bV
r:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cC
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a9
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 20
	cD = 0
	goto q
bW:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	a6 = f3
	goto bX
bY:
	cv = m.G0
	a7 = cv - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aq
	a8 = cv
	a9 = a7
	goto bZ
b0:
	m.StepsLeft = b - 1
	f6 = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		cA = a8
		cB = a5
		cC = 0
		goto r
	}
	C = f6
	goto b1
b2:
	cx = C + 16
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if f9&32 != 0 {
		goto b7
	}
	cy = cx
b8:
	ba = cy
	goto b3
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = ga
	goto b8
b4:
	m.StepsLeft = b - 1
	Fn9396(m, C, ba, a4, aq)
	a = m.M
	b = m.StepsLeft
	cz = 1
	gc = m.G1
	if gc == cz {
		cA = C
		cB = ba
		cC = cz
		goto r
	}
	goto b5
b6:
	m.G0 = a9 + 16
	cD = C
	goto q
X:
	R = bc
	goto Y
Z:
	if R != 0 {
		bj = R
		bk = bd
		goto ae
	}
	ar = 5
	goto aa
ab:
	cE = 0
	gt = m.G1
	if gt == 2 {
		goto b9
	}
	as = 25348281
	bf = 3
	cF = cE
ca:
	gB = m.G1
	if gB == 2 {
		goto cb
	}
	cG = cE
cc:
	gI = m.G1
	if gI == 0 {
		goto cd
	}
	bg = cF
ce:
	gK = m.G1
	cH = 0
	if base.B2i32(gK == cH)|base.B2i32(cG == cH) != 0 {
		goto cf
	}
	cJ = as
cg:
	gN = m.G1
	if gN == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gX = m.G1
	if gX == 1 {
		h = f
		i = R
		j = ar
		k = d
		l = p
		n = 5
		goto a
	}
	bi = cK
	goto ac
b9:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(be)))
	gz = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(be)+8))
	as = gy
	bf = gz
	cF = gA
	goto ca
ci:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = cI
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = as
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 12
	cK = 0
	goto s
cb:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	cG = gH
	goto cc
cd:
	gJ = *(*int32)(unsafe.Add(a, _consts[12]))
	bg = gJ
	goto ce
cf:
	cI = 0
	m.StepsLeft = b - 1
	gL = Fn9538(m, bg, as, bf, cI)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto ci
	}
	cJ = gL
	goto cg
ch:
	cK = cJ
	goto s
af:
	at = 0
	g0 = m.G1
	if g0 == 2 {
		goto cj
	}
	au = at
	bm = at
	cL = at
ck:
	g8 = m.G1
	if g8 == 2 {
		goto cl
	}
	cM = at
cm:
	hf = m.G1
	if hf == 0 {
		goto cn
	}
	bn = cL
co:
	hh = m.G1
	cN = 0
	if base.B2i32(hh == cN)|base.B2i32(cM == cN) != 0 {
		goto cp
	}
	cP = au
cq:
	hk = m.G1
	if hk == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hu = m.G1
	if hu == 1 {
		h = f
		i = bj
		j = bk
		k = d
		l = p
		n = 6
		goto a
	}
	cR = cQ
	goto ag
cj:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 12
	g4 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	au = g5
	bm = g6
	cL = g7
	goto ck
cs:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = cO
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = au
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	cQ = 0
	goto t
cl:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	cM = he
	goto cm
cn:
	hg = *(*int32)(unsafe.Add(a, _consts[12]))
	bn = hg
	goto co
cp:
	cO = 0
	m.StepsLeft = b - 1
	hi = Fn9538(m, bn, au, bm, cO)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto cs
	}
	cP = hi
	goto cq
cr:
	cQ = cP
	goto t
ah:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = hw
	goto ai
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = cT + 16
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1)))
	if hy&32 != 0 {
		goto ct
	}
	cV = cU
cu:
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = cV + hA - S
	goto ak
ct:
	hz = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = hz
	goto cu
al:
	m.StepsLeft = b - 1
	hC = Fn9552(m, t, D, S)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		h = f
		i = t
		j = S
		k = d
		l = D
		n = 7
		goto a
	}
	bp = hC
	goto am
an:
	m.StepsLeft = b - 1
	hF = Fn9676(m, t)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		h = f
		i = t
		j = bp
		k = d
		l = D
		n = 8
		goto a
	}
	av = hF
	goto ao
ap:
	m.StepsLeft = b - 1
	hI = Fn1626(m, d)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		h = f
		i = t
		j = av
		k = d
		l = D
		n = 9
		goto a
	}
	bq = hI
	goto aq
ar:
	if f == 0 {
		goto u
	}
	if f&3 != 0 {
		goto u
	}
	T = f + 4
e:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw == 0 {
		goto cv
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if hL&8220 != 0 {
		goto cw
	}
	cY = aw
cx:
	cZ = cY
cy:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cZ
	ax = c + 32
	c2 = c1
	c3 = c0
	goto as
u:
	switch f {
	case 0:
		T = 28510356
		goto e
	default:
	case 2:
		goto cz
	case 6:
		goto cA
	}
	if f&1 != 0 {
		goto cB
	}
	cW = 28511836
cC:
	T = cW
	goto e
cA:
	T = 28510352
	goto e
cz:
	T = 28510348
	goto e
cB:
	cW = 28510284
	goto cC
cv:
	cZ = 0
	goto cy
cw:
	cX = aw
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(cX+20)))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if hM&8220 != 0 {
		cX = br
		goto cD
	}
	cY = br
	goto cx
at:
	ay = 0
	hP = m.G1
	if hP == 2 {
		goto cE
	}
	bs = 25332432
	az = ax
	c4 = ay
	bt = ay
	c5 = ay
cF:
	hZ = m.G1
	if hZ == 2 {
		goto cG
	}
	bu = ay
cH:
	h6 = m.G1
	if h6 == 0 {
		goto cI
	}
	bw = c4
	bx = c5
cJ:
	h7 = m.G1
	c7 = 0
	if base.B2i32(h7 == c7)|base.B2i32(bu == c7) != 0 {
		goto cK
	}
	E = bw
cL:
	ia = m.G1
	if ia == 0 {
		goto cM
	}
	by = bt
cN:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bu == 1) != 0 {
		goto cO
	}
cP:
	ig = m.G1
	if ig == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iq = m.G1
	if iq == 1 {
		h = ax
		i = bq
		j = av
		k = c2
		l = c3
		n = 10
		goto a
	}
	df = de
	goto au
cE:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 20
	hT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(U)))
	hV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bs = hU
	az = hY
	c4 = hV
	bt = hW
	c5 = hX
	goto cF
w:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = dd
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bs
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bx
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 20
	de = 0
	goto v
cG:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	bu = h5
	goto cH
cI:
	c6 = m.G0
	bv = c6 - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = az
	bw = c6
	bx = bv
	goto cJ
cK:
	m.StepsLeft = b - 1
	h8 = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		db = bw
		dc = bt
		dd = 0
		goto w
	}
	E = h8
	goto cL
cM:
	c8 = E + 16
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if ib&32 != 0 {
		goto cR
	}
	c9 = c8
cS:
	by = c9
	goto cN
cR:
	ic = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = ic
	goto cS
cO:
	m.StepsLeft = b - 1
	Fn9396(m, E, by, bs, az)
	a = m.M
	b = m.StepsLeft
	da = 1
	ie = m.G1
	if ie == da {
		db = E
		dc = by
		dd = da
		goto w
	}
	goto cP
cQ:
	m.G0 = bx + 16
	de = E
	goto v
av:
	m.G0 = c + 80
	m.StepsLeft = b
	return aA
}
func Fn1915(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, dp, dq, dr, ds, dt, aw, du, dv, dw, h, D, bE, dx, dy, dz int32
	var dA, dB, dC, dD, d, dE, dF, bF, bG, dG, bH, c, bI, j, dH, dI int32
	var E, dJ, bJ, ax, dK, dL, dM, dN, dO, F, dP, dQ, dR, dS, ay, k int32
	var bK, bL, dT, dU, dV, dW, dX, dY, dZ, az, d0, d1, bM, d2, l, aA int32
	var d3, bN, d4, d5, aB, d6, G, d7, aC, d8, d9, bO, ea, bP, bQ, eb int32
	var ec, ed, ee, ef, eg, H, eh, ei, ej, bR, ek, I, el, em, en, eo int32
	var ep, eq, er, es, aD, et, eu, ev, ew, ex, ey, ez, eA, bS, eB, eC int32
	var eD, eE, eF, eG, eH, bT, eI, eJ, eK, eL, eM, bU, eN, eO, bV, eP int32
	var eQ, J, eR, aE, eS, eT, eU, eV, eW, K, eX, eY, eZ, e0, aF, n int32
	var bW, bX, e1, e2, e3, e4, e5, e6, e7, aG, e8, e9, bY, fa, o, aH int32
	var fb, bZ, fc, fd, aI, fe, L, ff, aJ, fg, fh, b0, fi, b1, b2, fj int32
	var fk, fl, fm, fn, fo, N, fp, fq, fr, b3, fs, O, ft, fu, fv, fw int32
	var fx, fy, fz, fA, aK, fB, fC, fD, fE, fF, fG, fH, fI, b4, fJ, fK int32
	var fL, fM, fN, fO, fP, b5, fQ, fR, fS, fT, fU, fV, fW, b6, fX, fY int32
	var P, fZ, aL, f0, f1, f2, f3, f4, Q, f5, f6, f7, f8, aM, p, b7 int32
	var b8, f9, ga, gb, gc, gd, ge, gf, aN, gg, gh, b9, gi, q, aO, gj int32
	var ca, gk, gl, aP, gm, R, gn, aQ, gp, gq, cb, gr, cc, cd, gs, gt int32
	var gu, gv, gw, gx, S, gy, gz, gA, ce, gB, T, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, aR, gK, gL, gM, gN, gO, gP, gQ, gR, cf, gS, gT, gU int32
	var gV, gW, gX, gY, cg, gZ, g0, g1, g2, g3, g4, g5, ch, g6, g7, U int32
	var g8, aS, g9, ha, hb, hc, hd, V, he, hf, hg, hh, aT, r, ci, cj int32
	var hi, hj, hk, hl, hm, hn, ho, aU, hp, hq, ck, hr, s, aV, hs, cl int32
	var ht, hu, aW, hv, W, hw, aX, hx, hy, cm, hz, cn, co, hA, hB, hC int32
	var hD, hE, hF, X, hG, hH, hI, cp, hJ, Y, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, aY, hS, hT, hU, hV, hW, hX, hY, hZ, cq, h0, h1, h2, h3 int32
	var h4, h5, h6, cr, h7, h8, h9, ia, ib, ic, id, cs, ie, ig, Z, ih int32
	var aZ, ii, ij, ik, il, im, aa, in, io, ip, iq, a0, t, ct, cu, ir int32
	var is, it, iu, iv, iw, ix, a1, iy, iz, cv, iA, u, a2, iB, cw, iC int32
	var iD, a3, iE, ab, iF, a4, iG, iH, cx, iI, cy, cz, iJ, iK, iL, iM int32
	var iN, iO, ac, iP, iQ, iR, cA, iS, ad, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, a5, i1, i2, i3, i4, i5, i6, i7, i8, cB, i9, ja, jb, jc, jd int32
	var je, jf, cC, jg, jh, ji, jj, jk, jl, jm, cD, jn, jo, ae, jp, a6 int32
	var jq, jr, js, jt, ju, af, jv, jw, jx, jy, a7, v, cE, cF, jz, jA int32
	var jB, jC, jD, jE, jF, a8, jG, jH, cG, jI, w, a9, jJ, cH, jK, jL int32
	var ba, jM, ag, jN, bb, jO, jP, cI, jQ, cJ, cK, jR, jS, jT, jU, jV int32
	var jW, ah, jX, jY, jZ, cL, j0, ai, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var bc, j9, ka, kb, kc, kd, ke, kf, kg, cM, kh, ki, kj, kk, kl, km int32
	var kn, cN, ko, kp, kq, kr, ks, kt, ku, cO, kv, kw, aj, kx, bd, ky int32
	var kz, kA, kB, kC, ak, kD, kE, kF, kG, be, x, cP, cQ, kH, kI, kJ int32
	var kK, kL, kM, kN, bf, kO, kP, cR, kQ, y, bg, kR, cS, kS, kT, bh int32
	var kU, al, kV, bi, kW, kX, cT, kY, cU, cV, kZ, k0, k1, k2, k3, k4 int32
	var am, k5, k6, k7, cW, k8, an, k9, la, lb, lc, ld, le, lf, lg, bj int32
	var lh, li, lj, lk, ll, lm, ln, lo, cX, lp, lq, lr, ls, lt, lu, lv int32
	var cY, lw, lx, ly, lz, lA, lB, lC, bk, lD, lE, lF, lG, lH, lI, lJ int32
	var lK, ao, lL, lM, lN, lO, lP, lQ, lR, bl, lS, cZ, lT, lU, bm, lV int32
	var c0, lW, lX, c1, c2, lY, lZ, l2, l3, l4, c3, l5, l6, l7, l8, l9 int32
	var ma, mb, bn, mc, md, z, me, ap, mf, mg, mh, mi, mj, A, mk, ml int32
	var mm, mn, mo, bo, aq, c4, bp, c5, mp, mq, mr, ms, mt, mu, mv, bq int32
	var mw, c6, br, bs, bt, mx, c7, my, mz, i, mA, c8, mB, mC, c9, bu int32
	var mD, da, mE, mF, db, dc, dd, mG, mH, mI, mJ, mK, mL, B, mM, mN int32
	var mO, de, mP, ar, mQ, df, mR, mS, mT, mU, mV, bv, mW, mX, mY, bw int32
	var bx, dg, mZ, m0, m1, m2, m3, m4, m5, by, m6, m7, C, m8, as, at int32
	var m9, dh, na, nb, di, nc, au, nd, bz, ne, nf, dj, ng, dk, dl, nh int32
	var ni, nj, nk, nl, nm, bA, nn, no, np, dm, nq, bB, nr, ns, nt, nu int32
	var nv, nw, nx, ny, bC, nz, nA, nB, nC, nD, nE, nF, nG, dn, nH, nI int32
	var nJ, nK, nL, nM, nN, do, nO, nP, nQ, nR, nS, nT, nU, e, f, g int32
	var nV, nW, nX, nY, nZ, n0, bD, n1, n2, n3 int32
	av = 0
	dp = m.G1
	if dp == 2 {
		goto u
	}
	h = l0
	D = l1
	bE = av
v:
	dx = m.G1
	if dx == 2 {
		goto w
	}
	d = av
x:
	dE = m.G1
	if dE == 0 {
		goto y
	}
	c = D
	bI = av
	j = bE
z:
	dH = m.G1
	if dH == 0 {
		goto A
	}
	E = h
B:
	dJ = m.G1
	bJ = 0
	if base.B2i32(dJ == bJ)|base.B2i32(d == bJ) != 0 {
		goto C
	}
	I = E
D:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
F:
	eO = m.G1
	if eO == 0 {
		goto G
	}
	bV = I
H:
	eP = m.G1
	if eP == 0 {
		goto I
	}
	J = bV
J:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	O = J
L:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	fW = m.G1
	if fW == 0 {
		goto O
	}
	b6 = O
P:
	fX = m.G1
	if fX == 0 {
		goto Q
	}
	P = b6
R:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	T = P
T:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
V:
	g5 = m.G1
	if g5 == 0 {
		goto W
	}
	ch = T
X:
	g6 = m.G1
	if g6 == 0 {
		goto Y
	}
	U = ch
Z:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	Y = U
ab:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
ad:
	id = m.G1
	if id == 0 {
		goto ae
	}
	cs = Y
af:
	ie = m.G1
	if ie == 0 {
		goto ag
	}
	Z = cs
ah:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	ad = Z
aj:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 9) != 0 {
		goto ak
	}
al:
	jm = m.G1
	if jm == 0 {
		goto am
	}
	cD = ad
an:
	jn = m.G1
	if jn == 0 {
		goto ao
	}
	ae = cD
ap:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
	ai = ae
ar:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
at:
	ku = m.G1
	if ku == 0 {
		goto au
	}
	cO = ai
av:
	kv = m.G1
	if kv == 0 {
		goto aw
	}
	aj = cO
ax:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
	an = aj
az:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(d == 13) != 0 {
		goto aA
	}
aB:
	lC = m.G1
	if lC == 0 {
		goto aC
	}
	bk = an
aD:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(d == 14) != 0 {
		goto aE
	}
aF:
	mb = m.G1
	if mb == 0 {
		goto aG
	}
	bn = bk
aH:
	mc = m.G1
	if mc == 0 {
		goto aI
	}
	z = bn
aJ:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 15) != 0 {
		goto aK
	}
	ar = c
aL:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(d == 16) != 0 {
		goto aM
	}
	bB = z
aN:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 17) != 0 {
		goto aO
	}
aP:
	nU = m.G1
	if nU == 0 {
		goto aQ
	}
	m.StepsLeft = b
	return
u:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	h = du
	D = dv
	bE = dw
	goto v
a:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = g
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 4
	n0 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = e
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = j
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 12
	m.StepsLeft = b
	return
w:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	d = dD
	goto x
y:
	dF = m.G0
	bF = dF - 16
	m.G0 = bF
	if D != 0 {
		goto aR
	}
	if uint32(h-3) < 4294967287 {
		goto aS
	}
	bG = 2 - h
aT:
	dG = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[18])))
	bH = dG
aU:
	c = bH
	bI = h + 6
	j = bF
	goto z
aR:
	bH = D
	goto aU
aS:
	bG = 9
	goto aT
A:
	switch bI {
	case 0:
		cD = h
		goto an
	case 1:
		cs = h
		goto af
	case 2:
		cO = h
		goto av
	case 3:
		ch = h
		goto X
	case 4:
		b6 = h
		goto P
	case 5:
		bk = h
		goto aD
	default:
		bn = h
		goto aH
	case 7:
	case 8:
		bV = h
		goto H
	}
	dI = *(*int32)(unsafe.Add(a, _consts[20]))
	E = dI
	goto B
C:
	ax = 0
	dK = m.G1
	if dK == 2 {
		goto aV
	}
	ay = E
	k = c
	bK = ax
	bL = ax
aW:
	dT = m.G1
	if dT == 2 {
		goto aX
	}
	az = ax
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	l = bK
	aA = bL
a0:
	d3 = m.G1
	bN = 0
	if base.B2i32(d3 == bN)|base.B2i32(az == bN) != 0 {
		goto a1
	}
	aB = k
a2:
	d6 = m.G1
	if d6 == 0 {
		goto a3
	}
	G = aB
a4:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(az == 1) != 0 {
		goto a5
	}
	bO = G
a6:
	ea = m.G1
	if ea == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ek = m.G1
	if ek == 1 {
		e = E
		f = c
		g = 0
		goto a
	}
	I = bR
	goto D
aV:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 16
	dO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ay = dP
	k = dS
	bK = dQ
	bL = dR
	goto aW
c:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bQ
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aA
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	bR = 0
	goto b
aX:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	az = dZ
	goto aY
aZ:
	d1 = m.G0
	bM = d1 - 16
	m.G0 = bM
	m.StepsLeft = b - 1
	d2 = Fn12711(m, k)
	a = m.M
	b = m.StepsLeft
	l = bM
	aA = d2
	goto a0
a1:
	m.StepsLeft = b - 1
	d4 = Fn9529(m, k, aA)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bP = k
		bQ = 0
		goto c
	}
	aB = d4
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aB
	G = l + 12
	goto a4
a5:
	aC = 1
	m.StepsLeft = b - 1
	d8 = Fn7645(m, aC, G, ay)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == aC {
		bP = G
		bQ = aC
		goto c
	}
	bO = d8
	goto a6
a7:
	m.G0 = l + 16
	bR = bO
	goto b
E:
	em = m.G1
	if em == 2 {
		goto a8
	}
	aD = I
a9:
	et = m.G1
	eu = m.G1
	if eu == 2 {
		goto ba
	}
	bS = 0
bb:
	if base.B2i32(et == 0)|base.B2i32(bS == 0) != 0 {
		goto bc
	}
bd:
	eC = m.G1
	if eC == 0 {
		goto be
	}
bf:
	bU = 1
	eN = m.G1
	if eN == bU {
		e = I
		f = c
		g = bU
		goto a
	}
	goto F
a8:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aD = es
	goto a9
bg:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bT
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aD
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + bT
	goto bf
ba:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bS = eA
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5266(m, aD, 6, 10)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	eQ = *(*int32)(unsafe.Add(a, _consts[21]))
	J = eQ
	goto J
K:
	aE = 0
	eS = m.G1
	if eS == 2 {
		goto bh
	}
	aF = J
	n = c
	bW = aE
	bX = aE
bi:
	e1 = m.G1
	if e1 == 2 {
		goto bj
	}
	aG = aE
bk:
	e8 = m.G1
	if e8 == 0 {
		goto bl
	}
	o = bW
	aH = bX
bm:
	fb = m.G1
	bZ = 0
	if base.B2i32(fb == bZ)|base.B2i32(aG == bZ) != 0 {
		goto bn
	}
	aI = n
bo:
	fe = m.G1
	if fe == 0 {
		goto bp
	}
	L = aI
bq:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aG == 1) != 0 {
		goto br
	}
	b0 = L
bs:
	fi = m.G1
	if fi == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fs = m.G1
	if fs == 1 {
		e = J
		f = c
		g = 2
		goto a
	}
	O = b3
	goto L
bh:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aF = eX
	n = e0
	bW = eY
	bX = eZ
	goto bi
e:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = b2
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aH
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	b3 = 0
	goto d
bj:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aG = e7
	goto bk
bl:
	e9 = m.G0
	bY = e9 - 16
	m.G0 = bY
	m.StepsLeft = b - 1
	fa = Fn12711(m, n)
	a = m.M
	b = m.StepsLeft
	o = bY
	aH = fa
	goto bm
bn:
	m.StepsLeft = b - 1
	fc = Fn9529(m, n, aH)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		b1 = n
		b2 = 0
		goto e
	}
	aI = fc
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	L = o + 12
	goto bq
br:
	aJ = 1
	m.StepsLeft = b - 1
	fg = Fn7645(m, aJ, L, aF)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == aJ {
		b1 = L
		b2 = aJ
		goto e
	}
	b0 = fg
	goto bs
bt:
	m.G0 = o + 16
	b3 = b0
	goto d
M:
	fu = m.G1
	if fu == 2 {
		goto bu
	}
	aK = O
bv:
	fB = m.G1
	fC = m.G1
	if fC == 2 {
		goto bw
	}
	b4 = 0
bx:
	if base.B2i32(fB == 0)|base.B2i32(b4 == 0) != 0 {
		goto by
	}
bz:
	fK = m.G1
	if fK == 0 {
		goto bA
	}
bB:
	fV = m.G1
	if fV == 1 {
		e = O
		f = c
		g = 3
		goto a
	}
	goto N
bu:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aK = fA
	goto bv
bC:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + b5
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aK
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + b5
	goto bB
bw:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	b4 = fI
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5266(m, aK, 6, 10)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fY = *(*int32)(unsafe.Add(a, _consts[22]))
	P = fY
	goto R
S:
	aL = 0
	f0 = m.G1
	if f0 == 2 {
		goto bD
	}
	aM = P
	p = c
	b7 = aL
	b8 = aL
bE:
	f9 = m.G1
	if f9 == 2 {
		goto bF
	}
	aN = aL
bG:
	gg = m.G1
	if gg == 0 {
		goto bH
	}
	q = b7
	aO = b8
bI:
	gj = m.G1
	ca = 0
	if base.B2i32(gj == ca)|base.B2i32(aN == ca) != 0 {
		goto bJ
	}
	aP = p
bK:
	gm = m.G1
	if gm == 0 {
		goto bL
	}
	R = aP
bM:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aN == 1) != 0 {
		goto bN
	}
	cb = R
bO:
	gr = m.G1
	if gr == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gB = m.G1
	if gB == 1 {
		e = P
		f = c
		g = 4
		goto a
	}
	T = ce
	goto T
bD:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 16
	f4 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	f6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aM = f5
	p = f8
	b7 = f6
	b8 = f7
	goto bE
g:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cd
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aO
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 16
	ce = 0
	goto f
bF:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	aN = gf
	goto bG
bH:
	gh = m.G0
	b9 = gh - 16
	m.G0 = b9
	m.StepsLeft = b - 1
	gi = Fn12711(m, p)
	a = m.M
	b = m.StepsLeft
	q = b9
	aO = gi
	goto bI
bJ:
	m.StepsLeft = b - 1
	gk = Fn9529(m, p, aO)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		cc = p
		cd = 0
		goto g
	}
	aP = gk
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aP
	R = q + 12
	goto bM
bN:
	aQ = 1
	m.StepsLeft = b - 1
	gp = Fn7645(m, aQ, R, aM)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == aQ {
		cc = R
		cd = aQ
		goto g
	}
	cb = gp
	goto bO
bP:
	m.G0 = q + 16
	ce = cb
	goto f
U:
	gD = m.G1
	if gD == 2 {
		goto bQ
	}
	aR = T
bR:
	gK = m.G1
	gL = m.G1
	if gL == 2 {
		goto bS
	}
	cf = 0
bT:
	if base.B2i32(gK == 0)|base.B2i32(cf == 0) != 0 {
		goto bU
	}
bV:
	gT = m.G1
	if gT == 0 {
		goto bW
	}
bX:
	g4 = m.G1
	if g4 == 1 {
		e = T
		f = c
		g = 5
		goto a
	}
	goto V
bQ:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	aR = gJ
	goto bR
bY:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + cg
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = aR
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + cg
	goto bX
bS:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cf = gR
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn5266(m, aR, 6, 10)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto bY
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	g7 = *(*int32)(unsafe.Add(a, _consts[23]))
	U = g7
	goto Z
aa:
	aS = 0
	g9 = m.G1
	if g9 == 2 {
		goto bZ
	}
	aT = U
	r = c
	ci = aS
	cj = aS
b0:
	hi = m.G1
	if hi == 2 {
		goto b1
	}
	aU = aS
b2:
	hp = m.G1
	if hp == 0 {
		goto b3
	}
	s = ci
	aV = cj
b4:
	hs = m.G1
	cl = 0
	if base.B2i32(hs == cl)|base.B2i32(aU == cl) != 0 {
		goto b5
	}
	aW = r
b6:
	hv = m.G1
	if hv == 0 {
		goto b7
	}
	W = aW
b8:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(aU == 1) != 0 {
		goto b9
	}
	cm = W
ca:
	hz = m.G1
	if hz == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hJ = m.G1
	if hJ == 1 {
		e = U
		f = c
		g = 6
		goto a
	}
	Y = cp
	goto ab
bZ:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 16
	hd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(V)))
	hf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aT = he
	r = hh
	ci = hf
	cj = hg
	goto b0
i:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = co
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aV
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 16
	cp = 0
	goto h
b1:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	aU = ho
	goto b2
b3:
	hq = m.G0
	ck = hq - 16
	m.G0 = ck
	m.StepsLeft = b - 1
	hr = Fn12711(m, r)
	a = m.M
	b = m.StepsLeft
	s = ck
	aV = hr
	goto b4
b5:
	m.StepsLeft = b - 1
	ht = Fn9529(m, r, aV)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		cn = r
		co = 0
		goto i
	}
	aW = ht
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aW
	W = s + 12
	goto b8
b9:
	aX = 1
	m.StepsLeft = b - 1
	hx = Fn7645(m, aX, W, aT)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == aX {
		cn = W
		co = aX
		goto i
	}
	cm = hx
	goto ca
cb:
	m.G0 = s + 16
	cp = cm
	goto h
ac:
	hL = m.G1
	if hL == 2 {
		goto cc
	}
	aY = Y
cd:
	hS = m.G1
	hT = m.G1
	if hT == 2 {
		goto ce
	}
	cq = 0
cf:
	if base.B2i32(hS == 0)|base.B2i32(cq == 0) != 0 {
		goto cg
	}
ch:
	h1 = m.G1
	if h1 == 0 {
		goto ci
	}
cj:
	ic = m.G1
	if ic == 1 {
		e = Y
		f = c
		g = 7
		goto a
	}
	goto ad
cc:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aY = hR
	goto cd
ck:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + cr
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = aY
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + cr
	goto cj
ce:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	cq = hZ
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5266(m, aY, 6, 10)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		goto ck
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ig = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = ig
	goto ah
ai:
	aZ = 0
	ii = m.G1
	if ii == 2 {
		goto cl
	}
	a0 = Z
	t = c
	ct = aZ
	cu = aZ
cm:
	ir = m.G1
	if ir == 2 {
		goto cn
	}
	a1 = aZ
co:
	iy = m.G1
	if iy == 0 {
		goto cp
	}
	u = ct
	a2 = cu
cq:
	iB = m.G1
	cw = 0
	if base.B2i32(iB == cw)|base.B2i32(a1 == cw) != 0 {
		goto cr
	}
	a3 = t
cs:
	iE = m.G1
	if iE == 0 {
		goto ct
	}
	ab = a3
cu:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(a1 == 1) != 0 {
		goto cv
	}
	cx = ab
cw:
	iI = m.G1
	if iI == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iS = m.G1
	if iS == 1 {
		e = Z
		f = c
		g = 8
		goto a
	}
	ad = cA
	goto aj
cl:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 16
	im = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(aa)))
	io = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a0 = in
	t = iq
	ct = io
	cu = ip
	goto cm
k:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = cz
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = a2
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 16
	cA = 0
	goto j
cn:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	a1 = ix
	goto co
cp:
	iz = m.G0
	cv = iz - 16
	m.G0 = cv
	m.StepsLeft = b - 1
	iA = Fn12711(m, t)
	a = m.M
	b = m.StepsLeft
	u = cv
	a2 = iA
	goto cq
cr:
	m.StepsLeft = b - 1
	iC = Fn9529(m, t, a2)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		cy = t
		cz = 0
		goto k
	}
	a3 = iC
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a3
	ab = u + 12
	goto cu
cv:
	a4 = 1
	m.StepsLeft = b - 1
	iG = Fn7645(m, a4, ab, a0)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == a4 {
		cy = ab
		cz = a4
		goto k
	}
	cx = iG
	goto cw
cx:
	m.G0 = u + 16
	cA = cx
	goto j
ak:
	iU = m.G1
	if iU == 2 {
		goto cy
	}
	a5 = ad
cz:
	i1 = m.G1
	i2 = m.G1
	if i2 == 2 {
		goto cA
	}
	cB = 0
cB:
	if base.B2i32(i1 == 0)|base.B2i32(cB == 0) != 0 {
		goto cC
	}
cD:
	ja = m.G1
	if ja == 0 {
		goto cE
	}
cF:
	jl = m.G1
	if jl == 1 {
		e = ad
		f = c
		g = 9
		goto a
	}
	goto al
cy:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	a5 = i0
	goto cz
cG:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + cC
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = a5
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + cC
	goto cF
cA:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cB = i8
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5266(m, a5, 6, 10)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cG
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	jo = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = jo
	goto ap
aq:
	a6 = 0
	jq = m.G1
	if jq == 2 {
		goto cH
	}
	a7 = ae
	v = c
	cE = a6
	cF = a6
cI:
	jz = m.G1
	if jz == 2 {
		goto cJ
	}
	a8 = a6
cK:
	jG = m.G1
	if jG == 0 {
		goto cL
	}
	w = cE
	a9 = cF
cM:
	jJ = m.G1
	cH = 0
	if base.B2i32(jJ == cH)|base.B2i32(a8 == cH) != 0 {
		goto cN
	}
	ba = v
cO:
	jM = m.G1
	if jM == 0 {
		goto cP
	}
	ag = ba
cQ:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(a8 == 1) != 0 {
		goto cR
	}
	cI = ag
cS:
	jQ = m.G1
	if jQ == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j0 = m.G1
	if j0 == 1 {
		e = ae
		f = c
		g = 10
		goto a
	}
	ai = cL
	goto ar
cH:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 16
	ju = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(af)))
	jw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a7 = jv
	v = jy
	cE = jw
	cF = jx
	goto cI
m:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = cK
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a9
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	cL = 0
	goto l
cJ:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	a8 = jF
	goto cK
cL:
	jH = m.G0
	cG = jH - 16
	m.G0 = cG
	m.StepsLeft = b - 1
	jI = Fn12711(m, v)
	a = m.M
	b = m.StepsLeft
	w = cG
	a9 = jI
	goto cM
cN:
	m.StepsLeft = b - 1
	jK = Fn9529(m, v, a9)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		cJ = v
		cK = 0
		goto m
	}
	ba = jK
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ba
	ag = w + 12
	goto cQ
cR:
	bb = 1
	m.StepsLeft = b - 1
	jO = Fn7645(m, bb, ag, a7)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == bb {
		cJ = ag
		cK = bb
		goto m
	}
	cI = jO
	goto cS
cT:
	m.G0 = w + 16
	cL = cI
	goto l
as:
	j2 = m.G1
	if j2 == 2 {
		goto cU
	}
	bc = ai
cV:
	j9 = m.G1
	ka = m.G1
	if ka == 2 {
		goto cW
	}
	cM = 0
cX:
	if base.B2i32(j9 == 0)|base.B2i32(cM == 0) != 0 {
		goto cY
	}
cZ:
	ki = m.G1
	if ki == 0 {
		goto c0
	}
c1:
	kt = m.G1
	if kt == 1 {
		e = ai
		f = c
		g = 11
		goto a
	}
	goto at
cU:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	bc = j8
	goto cV
c2:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	cN = 4
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + cN
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = bc
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + cN
	goto c1
cW:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	cM = kg
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5266(m, bc, 6, 10)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto c2
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	kw = *(*int32)(unsafe.Add(a, _consts[25]))
	aj = kw
	goto ax
ay:
	bd = 0
	ky = m.G1
	if ky == 2 {
		goto c3
	}
	be = aj
	x = c
	cP = bd
	cQ = bd
c4:
	kH = m.G1
	if kH == 2 {
		goto c5
	}
	bf = bd
c6:
	kO = m.G1
	if kO == 0 {
		goto c7
	}
	y = cP
	bg = cQ
c8:
	kR = m.G1
	cS = 0
	if base.B2i32(kR == cS)|base.B2i32(bf == cS) != 0 {
		goto c9
	}
	bh = x
da:
	kU = m.G1
	if kU == 0 {
		goto db
	}
	al = bh
dc:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(bf == 1) != 0 {
		goto dd
	}
	cT = al
de:
	kY = m.G1
	if kY == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k8 = m.G1
	if k8 == 1 {
		e = aj
		f = c
		g = 12
		goto a
	}
	an = cW
	goto az
c3:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 16
	kC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(ak)))
	kE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	be = kD
	x = kG
	cP = kE
	cQ = kF
	goto c4
o:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = cV
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bg
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 16
	cW = 0
	goto n
c5:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	bf = kN
	goto c6
c7:
	kP = m.G0
	cR = kP - 16
	m.G0 = cR
	m.StepsLeft = b - 1
	kQ = Fn12711(m, x)
	a = m.M
	b = m.StepsLeft
	y = cR
	bg = kQ
	goto c8
c9:
	m.StepsLeft = b - 1
	kS = Fn9529(m, x, bg)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		cU = x
		cV = 0
		goto o
	}
	bh = kS
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bh
	al = y + 12
	goto dc
dd:
	bi = 1
	m.StepsLeft = b - 1
	kW = Fn7645(m, bi, al, be)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == bi {
		cU = al
		cV = bi
		goto o
	}
	cT = kW
	goto de
df:
	m.G0 = y + 16
	cW = cT
	goto n
aA:
	la = m.G1
	if la == 2 {
		goto dg
	}
	bj = an
dh:
	lh = m.G1
	li = m.G1
	if li == 2 {
		goto di
	}
	cX = 0
dj:
	if base.B2i32(lh == 0)|base.B2i32(cX == 0) != 0 {
		goto dk
	}
dl:
	lq = m.G1
	if lq == 0 {
		goto dm
	}
dn:
	lB = m.G1
	if lB == 1 {
		e = an
		f = c
		g = 13
		goto a
	}
	goto aB
dg:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	bj = lg
	goto dh
do:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + cY
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = bj
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + cY
	goto dn
di:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 4
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	cX = lo
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5266(m, bj, 6, 10)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto do
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	lE = m.G1
	if lE == 2 {
		goto dp
	}
	ao = c
dq:
	lL = m.G1
	if lL == 2 {
		goto dr
	}
	bl = 0
ds:
	lS = m.G1
	cZ = 0
	if base.B2i32(lS == cZ)|base.B2i32(bl == cZ) != 0 {
		goto dt
	}
	bm = ao
du:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(bl == 1) != 0 {
		goto dv
	}
dw:
	lX = m.G1
	if lX == 0 {
		goto dx
	}
dy:
	ma = m.G1
	if ma == 1 {
		e = bk
		f = c
		g = 14
		goto a
	}
	goto aF
dp:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	ao = lK
	goto dq
p:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = c2
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + c3
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = c1
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + c3
	goto dy
dr:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	bl = lR
	goto ds
dt:
	m.StepsLeft = b - 1
	lT = Fn5200(m, ao)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		c1 = ao
		c2 = 0
		goto p
	}
	bm = lT
	goto du
dv:
	m.StepsLeft = b - 1
	Fn5242(m, bm)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	lW = m.G1
	if lW == c0 {
		c1 = bm
		c2 = c0
		goto p
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	md = *(*int32)(unsafe.Add(a, _consts[26]))
	z = md
	goto aJ
aK:
	ap = 0
	mf = m.G1
	if mf == 2 {
		goto dz
	}
	bo = 25207972
	aq = j
	c4 = ap
	bp = ap
	c5 = ap
dA:
	mp = m.G1
	if mp == 2 {
		goto dB
	}
	bq = ap
dC:
	mw = m.G1
	if mw == 0 {
		goto dD
	}
	bs = c4
	bt = c5
dE:
	mx = m.G1
	c7 = 0
	if base.B2i32(mx == c7)|base.B2i32(bq == c7) != 0 {
		goto dF
	}
	i = bs
dG:
	mA = m.G1
	if mA == 0 {
		goto dH
	}
	bu = bp
dI:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(bq == 1) != 0 {
		goto dJ
	}
dK:
	mF = m.G1
	if mF == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mP = m.G1
	if mP == 1 {
		e = z
		f = c
		g = 15
		goto a
	}
	ar = de
	goto aL
dz:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 20
	mj = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(A)))
	ml = *(*int32)(unsafe.Add(a, uint32(A)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bo = mk
	aq = mo
	c4 = ml
	bp = mm
	c5 = mn
	goto dA
r:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = dd
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 4
	mL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bt
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 20
	de = 0
	goto q
dB:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	bq = mv
	goto dC
dD:
	c6 = m.G0
	br = c6 - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = aq
	bs = c6
	bt = br
	goto dE
dF:
	m.StepsLeft = b - 1
	my = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		db = bs
		dc = bp
		dd = 0
		goto r
	}
	i = my
	goto dG
dH:
	c8 = i + 16
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mB&32 != 0 {
		goto dM
	}
	c9 = c8
dN:
	bu = c9
	goto dI
dM:
	mC = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = mC
	goto dN
dJ:
	m.StepsLeft = b - 1
	Fn9396(m, i, bu, bo, aq)
	a = m.M
	b = m.StepsLeft
	da = 1
	mE = m.G1
	if mE == da {
		db = i
		dc = bu
		dd = da
		goto r
	}
	goto dK
dL:
	m.G0 = bt + 16
	de = i
	goto q
aM:
	df = 0
	mR = m.G1
	if mR == 2 {
		goto dO
	}
	bw = z
	bx = ar
	dg = df
dP:
	mZ = m.G1
	if mZ == 2 {
		goto dQ
	}
	by = df
dR:
	m6 = m.G1
	if m6 == 0 {
		goto dS
	}
	as = bx
	at = dg
dT:
	m9 = m.G1
	dh = 0
	if base.B2i32(m9 == dh)|base.B2i32(by == dh) != 0 {
		goto dU
	}
	di = as
dV:
	nc = m.G1
	if nc != 0 {
		goto dW
	}
	au = at + 8
dX:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(by == 1) != 0 {
		goto dY
	}
	dj = au
dZ:
	ng = m.G1
	if ng == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nq = m.G1
	if nq == 1 {
		e = z
		f = ar
		g = 16
		goto a
	}
	bB = dm
	goto aN
dO:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 12
	mV = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(bv)))
	mX = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	mY = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = mW
	bx = mY
	dg = mX
	goto dP
t:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = dl
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = at
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 12
	dm = 0
	goto s
dQ:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	by = m5
	goto dR
dS:
	m7 = m.G0
	C = m7 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bx
	m.StepsLeft = b - 1
	m8 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = m8
	as = C + 8
	at = C
	goto dT
dU:
	m.StepsLeft = b - 1
	na = Fn9602(m, as)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		dk = as
		dl = 0
		goto t
	}
	di = na
	goto dV
dW:
	au = di
	goto dX
dY:
	bz = 1
	m.StepsLeft = b - 1
	ne = Fn7645(m, bz, au, bw)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == bz {
		dk = au
		dl = bz
		goto t
	}
	dj = ne
	goto dZ
d0:
	m.G0 = at + 16
	dm = dj
	goto s
aO:
	ns = m.G1
	if ns == 2 {
		goto d1
	}
	bC = bB
d2:
	nz = m.G1
	nA = m.G1
	if nA == 2 {
		goto d3
	}
	dn = 0
d4:
	if base.B2i32(nz == 0)|base.B2i32(dn == 0) != 0 {
		goto d5
	}
d6:
	nI = m.G1
	if nI == 0 {
		goto d7
	}
d8:
	nT = m.G1
	if nT == 1 {
		e = bB
		f = ar
		g = 17
		goto a
	}
	goto aP
d1:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	bC = ny
	goto d2
d9:
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = 0
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	do = 4
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + do
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = bC
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + do
	goto d8
d3:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 4
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	dn = nG
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn5266(m, bC, 6, 10)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		goto d9
	}
	goto d6
d7:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, aO, Z, n, d int32
	var aa, ab, q, aP, aQ, aR, aS, aT, aU, aV, e, aW, aX, ac, ad, ae int32
	var aY, c, af, N, x, aZ, a0, y, a1, ag, a2, a3, o, a4, ah, O int32
	var ai, aj, a5, a6, z, a7, a8, ak, a9, v, ba, A, bb, bc, bd, be int32
	var B, bf, bg, bh, C, bi, al, am, P, Q, bj, D, bk, R, bl, bm int32
	var bn, bo, bp, S, bq, br, bs, E, an, ao, bt, bu, bv, bw, bx, by int32
	var bz, ap, bA, bB, F, T, G, bC, aq, ar, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, U, bM, bN, bO, bP, bQ, bR, p, f, as, bS, bT, s int32
	var H, bU, at, bV, bW, V, bX, t, bY, bZ, b0, au, av, b1, b2, I int32
	var b3, b4, b5, J, b6, aw, ax, ay, W, b7, b8, K, b9, ca, cb, X int32
	var cc, L, az, aA, aB, aC, cd, ce, cf, aD, cg, ch, Y, ci, g, h int32
	var i, j, k, l, cj, ck, cl, cm, cn, co, u, cp, cq, cr int32
	var cs, ct, cu int64
	_ = bD
	w = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	Z = l0
	n = l1
	d = l2
	aa = w
	ab = w
	q = w
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	e = w
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	c = Z
	af = aa
j:
	N = af
	x = ab
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	y = N
l:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(e == ag) != 0 {
		goto m
	}
	o = y
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	z = x
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	v = z
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	A = o
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	B = A
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	C = B
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	am = C
B:
	P = am
	Q = v
C:
	bj = m.G1
	if bj != 0 {
		goto D
	}
	D = c + 72
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	p = D
	f = P
	as = Q
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	s = as
	H = q
K:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	V = H
M:
	bX = m.G1
	if bX == 0 {
		goto N
	}
	t = V
O:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	au = s
Q:
	av = au
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto S
	}
	I = av
T:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	J = I
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
	ay = J
X:
	W = ay
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	K = d
aa:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
	X = K
ac:
	cc = m.G1
	if cc == 0 {
		goto ad
	}
	aD = f
ae:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	Y = p
c:
	ci = m.G1
	if ci == 0 {
		goto ah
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
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = aJ
	n = aO
	d = aK
	aa = aL
	ab = aM
	q = aN
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = l
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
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
	e = aV
	goto h
i:
	aX = m.G0
	ac = aX - 80
	m.G0 = ac
	ad = 0
	ae = base.B2i32(n == ad)
	if ae == ad {
		goto ai
	}
aj:
	aY = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(aY)
	c = ac
	af = ae
	goto j
ai:
	base.MemoryFill(m, d, int32(0), n)
	goto aj
k:
	a0 = *(*int32)(unsafe.Add(a, _consts[28]))
	y = a0
	goto l
m:
	m.StepsLeft = b - 1
	a2 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, 25237856, 67108864, 420)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		g = n
		h = d
		i = y
		j = x
		k = q
		l = 0
		goto a
	}
	o = a2
	goto n
o:
	ah = 0
	O = base.B2i32(ah <= o)
	if O == ah {
		goto ak
	}
	a5 = base.B2i32(2 < uint32(o))
	if 2 < uint32(o) {
		p = n
		f = o
		as = a5
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[29]))
	z = a6
	goto p
ak:
	ai = *(*int32)(unsafe.Add(a, _consts[30]))
	aj = base.B2i32(ai == 27)
	if ai == 27 {
		N = aj
		x = O
		goto b
	}
	P = aj
	Q = O
	goto C
q:
	m.StepsLeft = b - 1
	a8 = m.T0[z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		g = n
		h = d
		i = o
		j = z
		k = q
		l = ak
		goto a
	}
	v = a8
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25237856
	A = c - -64
	goto t
u:
	m.StepsLeft = b - 1
	Fn2268(m, 28, 25295729, A)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = n
		h = d
		i = A
		j = v
		k = q
		l = 2
		goto a
	}
	goto v
w:
	be = *(*int32)(unsafe.Add(a, _consts[28]))
	B = be
	goto x
y:
	m.StepsLeft = b - 1
	bg = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, 25239184, 67108864, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		g = n
		h = d
		i = B
		j = v
		k = q
		l = 3
		goto a
	}
	C = bg
	goto z
A:
	al = base.B2i32(0 <= C)
	if 0 <= C {
		N = al
		x = v
		goto b
	}
	am = al
	goto B
D:
	D = n
	goto E
F:
	R = 0
	bl = m.G1
	if bl == 2 {
		goto al
	}
	E = D
	an = R
	ao = R
am:
	bt = m.G1
	if bt == 2 {
		goto an
	}
	ap = R
ao:
	bA = m.G1
	if bA == 0 {
		goto ap
	}
	T = an
	G = ao
aq:
	bC = m.G1
	aq = 0
	if base.B2i32(bC == aq)|base.B2i32(ap == aq) != 0 {
		goto ar
	}
as:
	bF = m.G1
	if bF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		g = D
		h = d
		i = P
		j = Q
		k = q
		l = 4
		goto a
	}
	goto G
al:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	br = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(S)+8))
	E = bq
	an = bs
	ao = br
	goto am
au:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ar
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	goto d
an:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ap = bz
	goto ao
ap:
	bB = m.G0
	F = bB - 16
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	T = F + 8
	G = F
	goto aq
ar:
	ar = 0
	m.StepsLeft = b - 1
	bD = Fn12483(m, ar, 1000000000, T)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto au
	}
	goto as
at:
	cs = *(*int64)(unsafe.Add(a, uint32(G)+8))
	ct = base.I64_div_u_s(cs, int64(1000000000))
	if E != 0 {
		goto av
	}
aw:
	m.G0 = G + 16
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(E))) = ct
	goto aw
H:
	cu = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(d))) = cu
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	Y = 12
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[31]))
	s = bT
	H = c + 48
	goto K
L:
	at = 1
	m.StepsLeft = b - 1
	bV = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, at, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == at {
		g = p
		h = d
		i = f
		j = s
		k = H
		l = 5
		goto a
	}
	V = bV
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V | 1
	t = c + 32
	goto O
P:
	m.StepsLeft = b - 1
	bZ = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, 2, t)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = p
		h = d
		i = f
		j = s
		k = t
		l = 6
		goto a
	}
	au = bZ
	goto Q
S:
	b2 = *(*int32)(unsafe.Add(a, _consts[32]))
	I = b2
	goto T
U:
	m.StepsLeft = b - 1
	b4 = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, d, p)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		g = p
		h = d
		i = f
		j = I
		k = t
		l = 7
		goto a
	}
	J = b4
	goto V
W:
	if 0 <= J {
		W = J
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, _consts[30]))
	ax = base.B2i32(aw == 27)
	if aw == 27 {
		av = ax
		goto R
	}
	ay = ax
	goto X
Z:
	b8 = *(*int32)(unsafe.Add(a, _consts[29]))
	K = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	ca = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = p
		h = K
		i = f
		j = W
		k = t
		l = 8
		goto a
	}
	X = ca
	goto ac
ad:
	if X == 0 {
		Y = p
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[30]))
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	if az == 0 {
		goto ax
	}
	aB = az
ay:
	if uint32(L) <= 76 {
		goto az
	}
	aC = 0
aA:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[34]))))
	ce = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.StepsLeft = b - 1
	cf = Fn12592(m, cd+28450000, ce)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25404479
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25262548
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 49066
	aD = L
	goto ae
ax:
	aA = 28749508
	*(*int32)(unsafe.Add(a, _consts[33])) = aA
	aB = aA
	goto ay
az:
	aC = L
	goto aA
af:
	m.StepsLeft = b - 1
	Fn2268(m, 4106, 25208569, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = p
		h = X
		i = aD
		j = W
		k = t
		l = 9
		goto a
	}
	goto ag
ah:
	m.G0 = c + 80
	m.StepsLeft = b
	return Y
}
func Fn2428(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aW, aX, aY, aZ, a0, x, a1, a2, a3, a4, e, ak, al, q, a5 int32
	var a6, a7, a8, a9, ba, bb, f, bc, bd, r, y, be, am, bf, an, bg int32
	var bh, S, bi, ao, z, bj, bk, A, bl, bm, B, bn, bo, ap, bp, s int32
	var bq, br, bs, C, D, bt, bu, bv, g, bw, bx, by, E, T, bz, bA int32
	var bB, U, bC, bD, bE, V, bF, bG, bH, o, aq, ar, as, at, W, bI int32
	var bJ, F, G, bK, bL, bM, H, bN, bO, au, d, X, Y, bP, I, av int32
	var aw, Z, p, J, bQ, ax, aa, bR, ab, bS, bT, bU, bV, bW, ac, bX int32
	var bY, bZ, c, ay, az, b0, b1, b2, b3, b4, b5, b6, ad, b7, aA, h int32
	var ae, b8, K, b9, ca, cb, aB, aC, aD, L, N, cc, aE, aF, cd, ce int32
	var af, cf, aG, cg, ch, ci, cj, ck, aH, aI, t, ag, cl, cm, cn, co int32
	var cp, cq, aJ, cr, O, cs, ct, aK, P, cu, cv, aL, ah, cw, aM, aN int32
	var aO, cx, cy, cz, cA, cB, cC, ai, cD, cE, cF, aP, cG, Q, cH, cI int32
	var aj, cJ, cK, cL, aQ, cM, cN, cO, aR, u, cP, i, j, k, l, n int32
	var cQ, cR, cS, cT, cU, cV, R, cW, cX, cY int32
	var aS, aT, aU, aV, v, cZ, c0 int64
	_, _ = bD, bG
	w = 0
	aW = m.G1
	if aW == 2 {
		goto k
	}
	e = l0
	ak = w
	al = w
	q = w
l:
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	f = w
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	r = ak
	y = al
p:
	be = m.G1
	if r != 0 {
		goto q
	}
	am = 1
r:
	if am != 0 {
		goto s
	}
	z = r
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	A = y
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	B = A
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	s = z
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	C = B
	D = q
B:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	g = s
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	E = C
	T = D
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	U = T
H:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	as = g
	at = E
	W = U
J:
	bI = m.G1
	if bI == 0 {
		goto K
	}
	F = as
	G = at
L:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	H = F
N:
	bN = m.G1
	if bN == 0 {
		goto O
	}
	au = W
P:
	d = H
	X = G
	Y = au
e:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	Z = e
	p = X
	J = Y
R:
	bQ = m.G1
	if bQ == 0 {
		goto S
	}
	aa = Z
T:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	Q = aa
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	aj = Q
X:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	cL = m.G1
	if cL == 0 {
		goto aa
	}
	aQ = aj
ab:
	cM = m.G1
	if cM == 0 {
		goto ac
	}
c:
	cO = m.G1
	if cO != 0 {
		goto ad
	}
	aR = d
ae:
	u = aR
b:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = a1
	ak = a4
	al = a2
	q = a3
	goto l
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = n
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = l
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	m.StepsLeft = b
	return 0
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto n
o:
	if e != 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[35]))
		r = bd
		y = 0
		goto p
	}
	m.StepsLeft = b
	return 0
q:
	am = be
	goto r
s:
	bf = m.G1
	an = 0
	if base.B2i32(bf == an)|base.B2i32(f == an) != 0 {
		goto ag
	}
	S = r
ah:
	bi = m.G1
	if S != 0 {
		goto ai
	}
	ao = 1
aj:
	if ao == 0 {
		u = y
		goto b
	}
	z = S
	goto t
ag:
	m.StepsLeft = b - 1
	bg = Fn2279(m)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		i = e
		j = r
		k = y
		l = q
		n = 0
		goto a
	}
	S = bg
	goto ah
ai:
	ao = bi
	goto aj
u:
	bk = *(*int32)(unsafe.Add(a, _consts[36]))
	A = base.B2i32(bk == 0)
	goto v
w:
	if A != 0 {
		as = z
		at = A
		W = q
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, _consts[38]))
	B = bm
	goto x
y:
	m.StepsLeft = b - 1
	bo = m.T0[B].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bp = m.G1
	if bp == ap {
		i = e
		j = z
		k = B
		l = q
		n = ap
		goto a
	}
	s = bo
	goto z
A:
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(br) <= 39 {
		goto ak
	}
al:
	aS = *(*int64)(unsafe.Add(a, _consts[40]))
	if aS <= 0 {
		goto d
	}
	aT = base.I64_extend_i32_s(s)
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if aS-aT <= aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
d:
	bs = *(*int32)(unsafe.Add(a, _consts[37]))
	C = 0
	D = bs
	goto B
ak:
	*(*int32)(unsafe.Add(a, _consts[39])) = 40
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	aV = *(*int64)(unsafe.Add(a, _consts[43]))
	if aV == 0 {
		goto d
	}
	if aU < aV-aT {
		goto d
	}
	u = 0
	goto b
C:
	m.StepsLeft = b - 1
	bu = m.T0[D].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = e
		j = s
		k = C
		l = D
		n = 2
		goto a
	}
	g = bu
	goto D
E:
	bx = base.B2i32(g == 0)
	if g == 0 {
		u = C
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[44]))
	E = by
	T = bx
	goto F
G:
	m.StepsLeft = b - 1
	bA = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = e
		j = g
		k = E
		l = T
		n = 3
		goto a
	}
	U = bA
	goto H
I:
	bD = 28484600
	bE = *(*int32)(unsafe.Add(a, _consts[41]))
	V = U + bE
	*(*int32)(unsafe.Add(a, _consts[41])) = V
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(bF) < uint32(V) {
		goto an
	}
ao:
	bG = 28484636
	bH = *(*int32)(unsafe.Add(a, _consts[46]))
	o = bH + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = o
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	ar = base.B2i32(uint32(o) <= uint32(aq))
	if uint32(o) <= uint32(aq) {
		d = g
		X = o
		Y = ar
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	d = g
	X = o
	Y = ar
	goto e
an:
	*(*int32)(unsafe.Add(a, _consts[45])) = V
	goto ao
K:
	bJ = *(*int32)(unsafe.Add(a, _consts[37]))
	F = bJ
	G = 0
	goto L
M:
	m.StepsLeft = b - 1
	bL = m.T0[F].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		i = e
		j = F
		k = G
		l = W
		n = 4
		goto a
	}
	H = bL
	goto N
O:
	bO = base.B2i32(H == 0)
	if H == 0 {
		u = G
		goto b
	}
	au = bO
	goto P
Q:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	cZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c0
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	aw = I & 61439
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aw)
	Z = aw
	p = I
	J = base.B2i32(I&18 == av)
	goto R
S:
	if J != 0 {
		aQ = Z
		goto ab
	}
	ax = p&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ax)
	aa = ax
	goto T
U:
	ab = 0
	bS = m.G1
	if bS == 2 {
		goto ap
	}
	c = d
	ay = ab
	az = ab
aq:
	b0 = m.G1
	if b0 == 2 {
		goto ar
	}
	ad = ab
as:
	b7 = m.G1
	if b7 == 0 {
		goto at
	}
	h = ay
	ae = az
au:
	b8 = m.G1
	if b8 == 0 {
		goto av
	}
	K = ae
aw:
	b9 = m.G1
	if b9 == 0 {
		goto ax
	}
	L = h
	N = K
ay:
	cc = m.G1
	aE = 0
	if base.B2i32(cc == aE)|base.B2i32(ad == aE) != 0 {
		goto az
	}
	af = N
aA:
	cf = m.G1
	if cf == 0 {
		goto aB
	}
	aI = L
aC:
	t = aI
	ag = af
f:
	cl = m.G1
	if cl == 0 {
		goto aD
	}
aE:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ad == 1) != 0 {
		goto aF
	}
	O = t
aG:
	cs = m.G1
	if cs == 0 {
		goto aH
	}
	aK = O
aI:
	P = aK
g:
	cu = m.G1
	if cu == 0 {
		goto aJ
	}
	aL = P
aK:
	ah = aL
h:
	cw = m.G1
	if cw == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		i = aa
		j = d
		k = p
		l = J
		n = 5
		goto a
	}
	Q = aP
	goto V
ap:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = bX
	ay = bZ
	az = bY
	goto aq
j:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aO
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aN
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	aP = 0
	goto i
ar:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ad = b6
	goto as
at:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	h = aA
	ae = base.B2i32(aA&18 == 0)
	goto au
av:
	if ae != 0 {
		P = h
		goto g
	}
	K = base.B2i32(h&1024 == 0)
	goto aw
ax:
	if K != 0 {
		t = h
		ag = K
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = ca + cb
	if aB <= 0 {
		goto aM
	}
	aD = aB
aN:
	L = 7
	N = aD
	goto ay
aM:
	aC = 1
	if h&16 == 0 {
		t = h
		ag = aC
		goto f
	}
	aD = aC
	goto aN
az:
	aF = 1
	m.StepsLeft = b - 1
	cd = Fn2344(m, c, N, aF)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aF {
		aM = L
		aN = N
		aO = 0
		goto j
	}
	af = cd
	goto aA
aB:
	if af != 0 {
		ah = L
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG != 0 {
		goto aO
	}
aP:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci + cj
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aH = ck & -1537
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aH)
	aI = aH
	goto aC
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, cg+ch, int32(0), aG)
	goto aP
aD:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cm != 0 {
		goto aQ
	}
aR:
	goto aE
aQ:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cn == co {
		P = t
		goto g
	}
	goto aR
aF:
	m.StepsLeft = b - 1
	cq = Fn2430(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cr = m.G1
	if cr == aJ {
		aM = t
		aN = ag
		aO = aJ
		goto j
	}
	O = cq
	goto aG
aH:
	if O != 0 {
		ah = O
		goto h
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aK = ct
	goto aI
aJ:
	cv = P & 49151
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cv)
	aL = 0
	goto aK
aL:
	aP = ah
	goto i
W:
	cI = base.B2i32(Q == 0)
	if Q == 0 {
		goto c
	}
	aj = cI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2411(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		i = aj
		j = d
		k = p
		l = J
		n = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return 0
ac:
	if aQ&1 == 0 {
		goto c
	}
	cN = p & 58861
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cN)
	goto c
ad:
	aR = p
	goto ae
af:
	m.StepsLeft = b
	return u
}
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ay, az, aA, aB, aC, q, aD, aE, aF, aG, aH, u, Q, E, Z int32
	var R, aI, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aa, c, aR, S, ab int32
	var ac, v, w, F, aS, ad, ae, aT, aU, aV, af, aW, aX, n, T, d int32
	var aY, aZ, G, a0, o, p, a1, a2, a3, a4, a5, a6, a7, H, a8, a9 int32
	var ba, I, bb, bc, bd, f, x, ag, be, J, bf, bg, ah, K, bh, bi int32
	var bj, y, bk, bl, bm, L, z, ai, N, bn, r, bo, U, O, aj, bp int32
	var ak, V, bq, A, B, br, W, al, C, am, an, bs, ao, bt, bu, bv int32
	var bw, bx, ap, by, s, bz, bA, bB, bC, bD, bE, bF, aq, bG, bH, bI int32
	var ar, as, X, bJ, at, bK, bL, bM, bN, bO, bP, bQ, bR, bS, au, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, av, P, b1, g, h, i, j, k, b2 int32
	var b3, b4, b5, b6, b7, t, b8, b9, ca int32
	var cb, l, aw, ax, cc, Y int64
	D = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	u = l0
	Q = l1
	l = l2
	E = D
	Z = D
	R = D
i:
	aI = m.G1
	if aI == 2 {
		goto j
	}
	e = D
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	c = Z
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	v = u
	w = Q
	F = R
o:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(e == ad) != 0 {
		goto p
	}
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aX = m.G1
	if aX == 0 {
		P = w
		goto c
	}
	n = v
	T = w
	d = F
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	G = E
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	o = T
	p = G
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
D:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	H = n
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	I = H
L:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	bd = m.G1
	if bd == 0 {
		P = o
		goto c
	}
	f = I
	x = o
	ag = p
O:
	be = m.G1
	if be != 0 {
		goto P
	}
	J = base.B2i32(x <= 0)
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	K = x
S:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bj = m.G1
	if bj == 0 {
		P = K
		goto c
	}
	y = K
V:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+100))
	L = y - 1
	z = bm + L*40
	ai = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if ai == 0 {
		A = y
		B = L
		goto b
	}
	if 32 < uint32(y) {
		goto X
	}
	N = int32(1) << (uint(L) % 32)
Y:
	if ai&N == 0 {
		A = N
		B = L
		goto b
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	r = bn & 4
	bo = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if bo&N != 0 {
		goto Z
	}
	bp = base.B2i32(r == 0)
	if r == 0 {
		V = bp
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(ax == l)
	if ax == l {
		A = ak
		B = r
		goto b
	}
	V = ak
d:
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(bq)
	A = V
	B = r
b:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	W = A
	al = B
	C = z
	am = base.B2i32(br&144 == 0)
aa:
	if am != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
ae:
	bY = m.G1
	if bY == 0 {
		goto af
	}
e:
	b0 = m.G1
	if b0 != 0 {
		goto ag
	}
	av = 0
ah:
	P = av
c:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cb = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+24))
	u = aD
	Q = aE
	l = cb
	E = aH
	Z = aF
	R = aG
	goto i
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = k
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = i
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 28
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
	e = aO
	goto k
l:
	aQ = m.G0
	aa = aQ + -64
	m.G0 = aa
	c = aa
	goto m
n:
	if u != 0 {
		goto aj
	}
	ab = R
	ac = 25180902
ak:
	v = ac
	w = 21
	F = ab
	goto o
aj:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if S != 0 {
		n = u
		T = Q
		d = S
		goto v
	}
	ab = S
	ac = 25180857
	goto ak
p:
	ae = 0
	m.StepsLeft = b - 1
	Fn2268(m, 21, v, ae)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = v
		h = w
		i = E
		j = F
		k = ae
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337797
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96745
	*(*int32)(unsafe.Add(a, uint32(c))) = 25261572
	goto s
t:
	m.StepsLeft = b - 1
	Fn2268(m, 21, 25303359, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	aW = m.G1
	if aW == af {
		g = v
		h = w
		i = E
		j = F
		k = af
		goto a
	}
	goto u
w:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+151)))
	G = base.B2i32(aZ == 1)
	goto x
y:
	if G != 0 {
		f = n
		x = T
		ag = G
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25337797
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96749
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25261572
	o = 21
	p = c + 48
	goto z
A:
	m.StepsLeft = b - 1
	Fn2268(m, 21, 25303359, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = n
		h = o
		i = p
		j = d
		k = 2
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 21
	goto D
E:
	m.StepsLeft = b - 1
	Fn2351(m, d, 21)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = n
		h = o
		i = p
		j = d
		k = 3
		goto a
	}
	goto F
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	H = c + 32
	goto H
I:
	m.StepsLeft = b - 1
	Fn2268(m, 21, 25303446, H)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = H
		h = o
		i = p
		j = d
		k = 4
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25337797
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96753
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25261572
	I = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn2268(m, 21, 25303359, I)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = I
		h = o
		i = p
		j = d
		k = 5
		goto a
	}
	goto N
P:
	J = ag
	goto Q
R:
	if J == 0 {
		goto al
	}
am:
	ah = 25
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ah
	K = ah
	goto S
al:
	bg = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if x <= bg {
		y = x
		goto V
	}
	goto am
T:
	m.StepsLeft = b - 1
	Fn2351(m, d, 25)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = f
		h = K
		i = J
		j = d
		k = 6
		goto a
	}
	goto U
W:
	W = y
	al = J
	C = d
	am = f
	goto aa
X:
	N = -2147483648
	goto Y
Z:
	U = 0
	if r == U {
		O = U
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(z)))
	if aw < 0 {
		O = U
		goto f
	}
	O = base.B2i32(uint64(aw) < 2)
f:
	aj = base.B2i32(base.B2i32(uint64(l) < 2) != O)
	if base.B2i32(uint64(l) < 2) != O {
		V = aj
		goto d
	}
	A = aj
	B = r
	goto b
ab:
	an = bk
	goto ac
ad:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
ao:
	bX = m.G1
	if bX == 0 {
		goto e
	}
	goto ae
an:
	ao = 0
	bt = m.G1
	if bt == 2 {
		goto ap
	}
	s = C
	Y = l
aq:
	bz = m.G1
	if bz == 2 {
		goto ar
	}
	aq = ao
as:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto at
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	ar = base.B2i32(bI&144 == 0)
au:
	if ar != 0 {
		goto av
	}
	as = 1
aw:
	X = 0
	bJ = m.G1
	if base.B2i32(bJ == X)|base.B2i32(aq == X) != 0 {
		goto ax
	}
	at = X
ay:
	if at != 0 {
		goto az
	}
aA:
	bL = m.G1
	if bL == 0 {
		goto aB
	}
g:
	bW = m.G1
	if bW == 1 {
		g = f
		h = W
		i = al
		j = C
		k = 7
		goto a
	}
	goto ao
ap:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	cc = *(*int64)(unsafe.Add(a, uint32(ap)+4))
	s = by
	Y = cc
	goto aq
aC:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = Y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	goto g
ar:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aq = bF
	goto as
at:
	ar = ao
	goto au
av:
	as = bG
	goto aw
ax:
	at = as
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2348(m, s)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aC
	}
	goto aA
aB:
	bM = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bM)
	*(*int64)(unsafe.Add(a, uint32(s))) = Y
	goto g
af:
	bZ = 4
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(bZ)
	*(*int64)(unsafe.Add(a, uint32(C))) = l
	goto e
ag:
	av = W
	goto ah
ai:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
}
func Fn2804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, Q, J, R, K, aJ, aK, L, S, aL, aM, o, p int32
	var q, bB, bC, bD, bE, bF, bG, bH, l, bI, bJ, aN, T, aO, N, j int32
	var r, s, bK, aP, bL, aQ, bM, bN, U, bO, aR, aS, bP, aT, aU, V int32
	var W, bQ, bR, aV, bS, X, bT, aW, aX, aY, aj, bU, aZ, a0, e, Y int32
	var bV, ak, a1, al, am, an, n, bW, a2, a3, k, ao, a4, h, i, O int32
	var bX, bY, f, bZ, b0, b1, Z, b2, aa, b3, b4, b5, ab, b6, ap, a5 int32
	var aq, ar, b7, as, t, b8, b9, ca, u, cb, at, a6, a7, a8, a9, ba int32
	var ac, ad, au, av, aw, ax, cc, bb, ae, ay, af, az, aA, aB, aC, aD int32
	var cd, ce, cf, bc, cg, v, w, x, y, z, A, B, C, D, ch, ci int32
	var cj, ck, cl, cm, d, cn, co, cp int32
	var bd, cq, cr, be, ag, cs, E, P, aE, F, G, aF, ct, bf, bg, cu int64
	var aG, aH, bh, ah, ai, aI, bi, H, I int64
	g = 0
	bd = 0
	bj = m.G1
	if bj == 2 {
		goto d
	}
	Q = l0
	J = l1
	R = l2
	K = l3
	aJ = g
	aK = g
	L = g
	S = g
	be = bd
	aL = g
	aM = g
	o = g
	ag = bd
	p = g
	q = g
e:
	bB = m.G1
	if bB == 2 {
		goto f
	}
	l = g
g:
	bI = m.G1
	if bI == 0 {
		goto h
	}
	N = aJ
	j = aK
	E = be
	r = aL
	s = aM
i:
	bK = m.G1
	aP = 0
	if s&base.B2i32(bK == aP) == aP {
		goto j
	}
	aS = N
k:
	bP = m.G1
	if bP == 0 {
		goto l
	}
	V = aS
	W = S
	P = ag
m:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	X = L
o:
	bT = m.G1
	if X != 0 {
		goto p
	}
	aW = 1
q:
	if aW == 0 {
		a0 = V
		e = X
		Y = W
		F = P
		goto r
	}
	aX = V
	aY = X
	aj = W
	aE = P
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	a0 = aX
	e = aY
	Y = aj
	F = aE
r:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	al = a0
	am = j
	an = Y
	n = s
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	a2 = an
	a3 = o
	k = p
x:
	ao = al
	a4 = am
	h = a2
	G = E
	i = a3
	O = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if bX == 0 {
		goto z
	}
	f = a4
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	Z = ao
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	aa = Z
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	ab = aa
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	bf = G
	a5 = O
I:
	aq = ab
	bg = bf
	ar = a5
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	as = aq
	aG = bg
	t = ar
L:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	u = as
N:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	a8 = f
	a9 = h
	bh = aG
	ba = i
P:
	ac = u
	ad = a8
	au = a9
	ah = bh
	av = ba
	aw = k
	ax = t
b:
	cc = m.G1
	if ad != 0 {
		goto Q
	}
	bb = 1
R:
	if bb == 0 {
		bc = ac
		bi = ah
		goto S
	}
	ae = ac
	ay = ad
	af = e
	az = au
	ai = ah
	aA = n
	aB = av
	aI = F
	aC = aw
	aD = ax
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
W:
	bc = ae
	bi = ai
S:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int64)(unsafe.Add(a, uint32(c)+52))
	by = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bo
	J = bA
	R = bp
	K = bq
	aJ = br
	aK = bs
	L = bt
	S = bu
	be = cq
	aL = bv
	aM = bw
	o = bx
	ag = cr
	p = by
	q = bz
	goto e
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = C
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 68
	m.StepsLeft = b
	return 0
f:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	l = bH
	goto g
h:
	bJ = m.G0
	aN = bJ - 16
	m.G0 = aN
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	T = 2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T < J {
		T = T << 1
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	N = aO
	j = T
	E = cs
	r = aN
	s = base.B2i32(aO == 0)
	goto i
j:
	bL = m.G1
	aQ = 0
	if base.B2i32(bL == aQ)|base.B2i32(l == aQ) != 0 {
		goto Z
	}
	U = N
aa:
	bO = m.G1
	if U != 0 {
		goto ab
	}
	aR = 1
ac:
	if aR == 0 {
		aX = U
		aY = L
		aj = S
		aE = ag
		goto s
	}
	aS = U
	goto k
Z:
	m.StepsLeft = b - 1
	bM = m.T0[N].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = N
		w = j
		x = L
		y = S
		H = E
		z = s
		A = o
		I = ag
		B = p
		C = q
		D = 0
		goto a
	}
	U = bM
	goto aa
ab:
	aR = bO
	goto ac
l:
	aT = j * 60
	aU = aT + 16
	V = aT
	W = aU
	P = base.I64_extend_i32_u(aU)
	goto m
n:
	m.StepsLeft = b - 1
	bR = Fn2283(m, P)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bS = m.G1
	if bS == aV {
		v = V
		w = j
		x = L
		y = W
		H = E
		z = s
		A = o
		I = P
		B = p
		C = q
		D = aV
		goto a
	}
	X = bR
	goto o
p:
	aW = bT
	goto q
t:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	ae = 7
	ay = j
	af = aZ
	az = aj
	ai = E
	aA = s
	aB = o
	aI = aE
	aC = p
	aD = q
	goto c
u:
	if Y != 0 {
		goto ad
	}
ae:
	ak = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak + j*56
	al = 0
	am = 1
	an = ak
	n = base.B2i32(J <= a1)
	goto v
ad:
	base.MemoryFill(m, e, int32(0), Y)
	goto ae
w:
	if n != 0 {
		ac = al
		ad = am
		au = an
		ah = E
		av = o
		aw = p
		ax = q
		goto b
	}
	a2 = 0
	a3 = 1
	k = Q + 48
	goto x
z:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = h + bY
	goto A
B:
	m.StepsLeft = b - 1
	b0 = Fn2885(m, Q, f, k, G)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = ao
		w = f
		x = e
		y = h
		H = G
		z = n
		A = i
		I = F
		B = k
		C = O
		D = 2
		goto a
	}
	Z = b0
	goto C
D:
	if Z != 0 {
		aq = Z
		bg = G
		ar = O
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	aa = r + 8
	goto E
F:
	m.StepsLeft = b - 1
	b4 = Fn2886(m, f, aa)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		v = aa
		w = f
		x = e
		y = h
		H = G
		z = n
		A = i
		I = F
		B = k
		C = O
		D = 3
		goto a
	}
	ab = b4
	goto G
H:
	ap = f + 8
	aF = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = aF + ct
	if ab == 0 {
		as = ab
		aG = aF
		t = ap
		goto L
	}
	bf = aF
	a5 = ap
	goto I
K:
	cu = *(*int64)(unsafe.Add(a, uint32(f+8)))
	ae = aq
	ay = f
	af = e
	az = h
	ai = cu
	aA = n
	aB = i
	aI = F
	aC = k
	aD = ar
	goto c
M:
	m.StepsLeft = b - 1
	b9 = Fn2884(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		v = as
		w = f
		x = e
		y = h
		H = aG
		z = n
		A = i
		I = F
		B = k
		C = t
		D = 4
		goto a
	}
	u = b9
	goto N
O:
	aH = *(*int64)(unsafe.Add(a, uint32(t)))
	at = base.B2i32(u == 0)
	if J <= i {
		ac = u
		ad = at
		au = h
		ah = aH
		av = i
		aw = k
		ax = t
		goto b
	}
	a6 = h + 56
	a7 = i + 1
	if u == 0 {
		ao = u
		a4 = at
		h = a6
		G = aH
		i = a7
		O = t
		goto y
	}
	a8 = at
	a9 = a6
	bh = aH
	ba = a7
	goto P
Q:
	bb = cc
	goto R
T:
	m.StepsLeft = b - 1
	Fn2747(m, af)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		v = ae
		w = ay
		x = af
		y = az
		H = ai
		z = aA
		A = aB
		I = aI
		B = aC
		C = aD
		D = 5
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(R))) = bi
	m.G0 = r + 16
	m.StepsLeft = b
	return bc
}
func Fn2927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, i, K, ah, ai, a3 int32
	var a4, a5, a6, a7, a8, a9, h, ba, aj, c, s, bb, bc, bd, be, ak int32
	var al, am, L, bf, bg, N, bh, bi, bj, an, O, bk, ao, P, bl, bm int32
	var bn, bo, bp, t, bq, br, bs, e, Q, R, bt, bu, bv, bw, bx, by int32
	var bz, S, bA, ap, bB, bC, u, bD, bE, bF, bG, bH, aq, bI, ar, T int32
	var bJ, as, bK, bL, at, au, o, bM, av, bN, aw, ax, ay, bO, bP, bQ int32
	var bR, bS, bT, v, bU, bV, bW, az, bX, U, bY, w, bZ, b0, x, b1 int32
	var b2, y, b3, b4, aA, b5, j, b6, b7, b8, z, b9, ca, cb, g, cc int32
	var cd, A, ce, cf, cg, V, ch, ci, cj, W, ck, cl, cm, X, cn, aB int32
	var Y, co, cp, B, cq, cr, cs, Z, ct, C, D, cu, aa, cv, cw, cx int32
	var cy, cz, E, cA, cB, cC, f, ab, ac, cD, cE, cF, cG, cH, cI, cJ int32
	var ad, cK, aC, cL, cM, F, cN, cO, cP, cQ, cR, aD, cS, aE, ae, cT int32
	var aF, cU, cV, aG, aH, p, cW, aI, cX, aJ, aK, aL, cY, cZ, c0, c1 int32
	var c2, c3, G, c4, c5, c6, aM, c7, aN, q, c8, aO, H, c9, d, da int32
	var aP, db, dc, dd, de, k, l, n, df, dg, dh, di, dj, dk, I, dl int32
	var dm, dn int32
	var do, af, aQ, aR, aS, aT, dp, ag int64
	_, _ = ci, cl
	J = 0
	aU = m.G1
	if aU == 2 {
		goto m
	}
	i = l0
	K = l1
	ah = J
	ai = J
n:
	a3 = m.G1
	if a3 == 2 {
		goto o
	}
	h = J
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	c = ah
	s = ai
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	O = s
t:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(h == ao) != 0 {
		goto u
	}
	U = O
v:
	bY = m.G1
	if bY == 0 {
		q = U
		goto g
	}
	w = U
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	x = c
y:
	b1 = m.G1
	if b1 == 0 {
		goto z
	}
	y = x
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	j = w
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	z = y
E:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	g = j
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	A = z
I:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	V = A
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	aB = V
	Y = g
M:
	co = m.G1
	if co == 0 {
		goto N
	}
	B = aB
O:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	Z = Y
Q:
	ct = m.G1
	if ct == 0 {
		q = Z
		goto g
	}
	C = B
	D = Z
h:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
	aN = D
S:
	q = aN
g:
	c8 = m.G1
	if q != 0 {
		goto T
	}
	aO = 1
U:
	if aO == 0 {
		d = q
		goto d
	}
	H = q
e:
	c9 = m.G1
	if c9 == 0 {
		goto V
	}
	d = H
d:
	da = m.G1
	if da == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = aZ
	K = a2
	ah = a0
	ai = a1
	goto n
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = n
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	m.StepsLeft = b
	return 0
o:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	h = a9
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = aj
	s = base.B2i32(aj == 0)
	goto r
s:
	if s != 0 {
		w = s
		goto w
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+332)))
	if uint32(bc) <= 239 {
		goto X
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if L != 0 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if N != 0 {
		goto Z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+352))
	an = bj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = an
	O = an
	goto t
X:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if bd == 0 {
		goto aa
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	am = base.B2i32(al == 0)
	if al == 0 {
		C = c
		D = am
		goto h
	}
	H = am
	goto e
aa:
	be = *(*int32)(unsafe.Add(a, uint32(c)+348))
	ak = be + 1
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = ak
	C = c
	D = ak
	goto h
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = bg + 1
	d = L
	goto d
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = bi + 1
	d = N
	goto d
u:
	P = 0
	bl = m.G1
	if bl == 2 {
		goto ab
	}
	e = c
	af = 240
	Q = P
	R = P
ac:
	bt = m.G1
	if bt == 2 {
		goto ad
	}
	S = P
ae:
	bA = m.G1
	ap = 0
	if base.B2i32(bA == ap)|base.B2i32(S == ap) != 0 {
		goto af
	}
	u = Q
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
	T = R
ai:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(S == 1) != 0 {
		goto aj
	}
ak:
	bL = m.G1
	if bL == 0 {
		goto al
	}
b:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = m.G1
	if bX == 1 {
		k = c
		l = O
		n = 0
		goto a
	}
	U = az
	goto v
ab:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	do = *(*int64)(unsafe.Add(a, uint32(t)+4))
	e = bq
	af = do
	Q = br
	R = bs
	goto ac
j:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ay
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ax
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	az = 0
	goto i
ad:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	S = bz
	goto ae
af:
	m.StepsLeft = b - 1
	bB = Fn2283(m, af)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aw = Q
		ax = R
		ay = 0
		goto j
	}
	u = bB
	goto ag
ah:
	if u != 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if bE != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if bF != 0 {
		goto b
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < bH {
		goto an
	}
ao:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(aq)
	bI = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = bI + 1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if ar == aq {
		goto b
	}
	T = ar
	goto ai
an:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto ao
aj:
	m.StepsLeft = b - 1
	Fn2343(m, T, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bK = m.G1
	if bK == as {
		aw = u
		ax = T
		ay = as
		goto j
	}
	goto ak
al:
	at = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 7
	au = *(*int32)(unsafe.Add(a, uint32(at)+164))
	if au == 0 {
		goto b
	}
	o = au
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	bM = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = bM + 1
	av = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if av != 0 {
		o = av
		goto ap
	}
	goto b
am:
	az = u
	goto i
x:
	b0 = *(*int32)(unsafe.Add(a, _consts[36]))
	x = base.B2i32(b0 == 0)
	goto y
z:
	if x != 0 {
		aB = x
		Y = w
		goto M
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[38]))
	y = b2
	goto A
B:
	m.StepsLeft = b - 1
	b4 = m.T0[y].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b5 = m.G1
	if b5 == aA {
		k = y
		l = w
		n = aA
		goto a
	}
	j = b4
	goto C
D:
	b7 = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(b7) <= 239 {
		goto aq
	}
ar:
	aQ = *(*int64)(unsafe.Add(a, _consts[40]))
	if aQ <= 0 {
		goto f
	}
	aR = base.I64_extend_i32_s(j)
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if aQ-aR <= aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
f:
	b8 = *(*int32)(unsafe.Add(a, _consts[37]))
	z = b8
	goto E
aq:
	*(*int32)(unsafe.Add(a, _consts[39])) = 240
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	aT = *(*int64)(unsafe.Add(a, _consts[43]))
	if aT == 0 {
		goto f
	}
	if aS < aT-aR {
		goto f
	}
	H = j
	goto e
F:
	m.StepsLeft = b - 1
	ca = m.T0[z].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = z
		l = j
		n = 2
		goto a
	}
	g = ca
	goto G
H:
	if g == 0 {
		H = g
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, _consts[44]))
	A = cd
	goto I
J:
	m.StepsLeft = b - 1
	cf = m.T0[A].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = A
		l = g
		n = 3
		goto a
	}
	V = cf
	goto K
L:
	ci = 28484600
	cj = *(*int32)(unsafe.Add(a, _consts[41]))
	W = cj + V
	*(*int32)(unsafe.Add(a, _consts[41])) = W
	ck = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(ck) < uint32(W) {
		goto at
	}
au:
	cl = 28484636
	cm = *(*int32)(unsafe.Add(a, _consts[46]))
	X = cm + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = X
	cn = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(X) <= uint32(cn) {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = X
	d = g
	goto d
at:
	*(*int32)(unsafe.Add(a, _consts[45])) = W
	goto au
N:
	cp = *(*int32)(unsafe.Add(a, _consts[37]))
	B = cp
	goto O
P:
	m.StepsLeft = b - 1
	cr = m.T0[B].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		k = B
		l = Y
		n = 4
		goto a
	}
	Z = cr
	goto Q
R:
	aa = 0
	cv = m.G1
	if cv == 2 {
		goto av
	}
	f = C
	ag = 240
	ab = aa
	ac = aa
aw:
	cD = m.G1
	if cD == 2 {
		goto ax
	}
	ad = aa
ay:
	cK = m.G1
	aC = 0
	if base.B2i32(cK == aC)|base.B2i32(ad == aC) != 0 {
		goto az
	}
	F = ab
aA:
	cN = m.G1
	if cN == 0 {
		goto aB
	}
	ae = ac
aC:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ad == 1) != 0 {
		goto aD
	}
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
c:
	cX = m.G1
	if cX == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c7 = m.G1
	if c7 == 1 {
		k = C
		l = D
		n = 5
		goto a
	}
	aN = aM
	goto S
av:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dp = *(*int64)(unsafe.Add(a, uint32(E)+4))
	f = cA
	ag = dp
	ab = cB
	ac = cC
	goto aw
l:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aL
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aK
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	aM = 0
	goto k
ax:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ad = cJ
	goto ay
az:
	m.StepsLeft = b - 1
	cL = Fn2283(m, ag)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aJ = ab
		aK = ac
		aL = 0
		goto l
	}
	F = cL
	goto aA
aB:
	if F != 0 {
		goto c
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if cO != 0 {
		goto c
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if cP != 0 {
		goto c
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if 0 < cR {
		goto aH
	}
aI:
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(aD)
	cS = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = cS + 1
	aE = *(*int32)(unsafe.Add(a, uint32(f)+288))
	if aE == aD {
		goto c
	}
	ae = aE
	goto aC
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = 1
	goto aI
aD:
	m.StepsLeft = b - 1
	Fn2343(m, ae, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cU = m.G1
	if cU == aF {
		aJ = F
		aK = ae
		aL = aF
		goto l
	}
	goto aE
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+288))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 7
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+164))
	if aH == 0 {
		goto c
	}
	p = aH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	cW = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = cW + 1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if aI != 0 {
		p = aI
		goto aJ
	}
	goto c
aG:
	aM = F
	goto k
T:
	aO = c8
	goto U
V:
	m.StepsLeft = b
	return 7
W:
	aP = 0
	base.MemoryFill(m, d, aP, int32(240))
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d + 74
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	dc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dc
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(dd)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(de)
	m.StepsLeft = b
	return aP
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, au, av, aw, ax, ay, n, az, aA, aB, o, E, F, aC, aD, aE int32
	var aF, aG, aH, aI, G, aJ, aK, H, I, p, q, r, aL, J, aM, g int32
	var s, K, L, N, aN, O, h, P, aO, aP, Q, R, S, t, u, v int32
	var w, aQ, T, aR, i, x, U, V, W, aS, X, j, Y, aT, aU, Z int32
	var aa, aV, ab, ac, y, z, A, aW, ad, aX, k, B, ae, af, ag, aY int32
	var ah, l, ai, aZ, a0, aj, ak, a1, al, am, C, d, e, an, c, a2 int32
	var ao, ap, aq, a3, ar, a4, a5, as, at, a6, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf int32
	f = 0
	au = m.G1
	if au == 2 {
		goto m
	}
	o = l0
	E = f
	F = f
n:
	aC = m.G1
	if aC == 2 {
		goto o
	}
	G = f
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	e = E
	an = f
	c = F
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	a3 = m.G1
	ar = 0
	if base.B2i32(a3 == ar)|base.B2i32(G == ar) != 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 != 0 {
		goto w
	}
	as = 1
x:
	at = as
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = az
	E = aB
	F = aA
	goto n
A:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return 0
o:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	G = aI
	goto p
q:
	aK = m.G0
	H = aK - 32
	m.G0 = H
	I = 0
	if l1 == I {
		d = I
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q * 3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))))
	if p != aL {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto b
	}
	if p == 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[50]))))
	g = aM + 27733136
	s = J
	K = p + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L == 0 {
		goto D
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[51]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[51]))))
	if N != O {
		Q = N
		R = O
		goto g
	}
	h = 1
	P = K - h
	if uint32(h) < uint32(P) {
		g = g + h
		s = s + h
		K = P
		goto C
	}
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[52]))))
	if l2 == 0 {
		d = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v * 3
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))))
	if u != aQ {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T == 0 {
		goto c
	}
	if u == 0 {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[50]))))
	i = aR + 27733136
	x = T
	U = u + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 0 {
		goto G
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[51]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[51]))))
	if W != X {
		Z = W
		aa = X
		goto i
	}
	j = 1
	Y = U - j
	if uint32(j) < uint32(Y) {
		i = i + j
		x = x + j
		U = Y
		goto F
	}
h:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[52]))))
	ab = t | aV
	ac = ab & 255
	if l3 == 0 {
		d = ac
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z * 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[49]))))
	if y != aW {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ad == 0 {
		goto d
	}
	if y == 0 {
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[50]))))
	k = aX + 27733136
	B = ad
	ae = y + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af == 0 {
		goto J
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[51]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[51]))))
	if ag != ah {
		aj = ag
		ak = ah
		goto k
	}
	l = 1
	ai = ae - l
	if uint32(l) < uint32(ai) {
		k = k + l
		B = B + l
		ae = ai
		goto I
	}
j:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))))
	d = a1 | ab&255
a:
	e = d
	an = base.B2i32(d&56 == 32)
	c = H
	goto r
e:
	d = C | 128
	goto a
K:
	C = 0
	goto e
b:
	S = q + 1
	if S != 7 {
		q = S
		goto B
	}
	goto K
g:
	if Q == R {
		goto f
	}
	goto b
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[51]))))
	Q = 0
	R = aP
	goto g
L:
	C = t
	goto e
c:
	am = v + 1
	if am != 7 {
		v = am
		goto E
	}
	goto L
i:
	if Z != aa {
		goto c
	}
	goto h
G:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[51]))))
	Z = 0
	aa = aU
	goto i
M:
	C = ac
	goto e
d:
	al = z + 1
	if al != 7 {
		z = al
		goto H
	}
	goto M
k:
	if aj != ak {
		goto d
	}
	goto j
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[51]))))
	aj = 0
	ak = a0
	goto k
s:
	if an != 0 {
		goto l
	}
	ao = 33
	if e&ao == ao {
		goto l
	}
	if e&128 == 0 {
		at = e
		goto y
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l3 != 0 {
		goto N
	}
	ap = 25384789
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	if l2 != 0 {
		goto P
	}
	aq = 25384789
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	goto t
N:
	ap = 25384788
	goto O
P:
	aq = 25384788
	goto Q
u:
	m.StepsLeft = b - 1
	Fn2343(m, o, 25308066, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto A
	}
	goto v
w:
	as = e
	goto x
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return at
}
func Fn3174(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bj, bk, bl, bm, bn, d, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, o, g, at, au, av, aw, ax, ay, az, aA, aB, bz, bA, bB int32
	var bC, bD, bE, bF, B, bG, bH, aC, bI, aD, bJ, ab, b, ac, bK, aE int32
	var aF, aG, ad, C, D, E, F, aH, bL, bM, aI, aJ, G, i, j, bN int32
	var H, bO, aK, aL, aM, p, ae, aN, I, aO, bP, aP, af, J, q, bQ int32
	var K, bR, aQ, bS, bT, aR, bU, bV, aS, r, bW, aT, L, aU, aV, aW int32
	var aX, ag, s, k, l, n, bX, aY, N, O, bY, h, bZ, P, b0, aZ int32
	var Q, a0, a1, t, ah, a2, R, a3, b1, a4, ai, S, u, b2, T, b3 int32
	var b4, a5, b5, a6, b6, b7, a7, v, b8, a8, U, a9, ba, bb, bc, V int32
	var w, x, y, z, A, b9, ca, W, cb, cc, X, Y, cd, Z, aa, ce int32
	var cf, cg, bd, aj, ak, ch, al, be, bf, bg, ci, cj, bh, bi, ck, am int32
	var an, ao, ap, aq, ar, as, cl, cm, cn, co, cp, cq, e, cr, cs, ct int32
	f = 0
	bj = m.G1
	if bj == 2 {
		goto e
	}
	o = l0
	g = l1
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	B = f
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	ab = at
	b = au
	ac = av
j:
	bK = m.G1
	if bK == 0 {
		goto k
	}
	aE = aA
l:
	aF = ab
	aG = ac
	ad = aw
	C = ax
	D = ay
	E = az
	F = aE
	aH = aB
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = m.G1
	if bL == 0 {
		goto n
	}
	G = aF
	i = aG
	j = aH
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	aK = G
	aL = ad
	aM = D
q:
	p = aK
	ae = aL
	aN = C
	I = aM
	aO = E
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = m.G1
	if bP == 0 {
		goto s
	}
	J = aN
	q = aO
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	K = ae
v:
	bR = m.G1
	aQ = 0
	if base.B2i32(bR == aQ)|base.B2i32(B == aQ) != 0 {
		goto w
	}
	aR = K
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	aS = aR
z:
	r = aS
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	aV = p
	aW = J
	aX = I
C:
	ag = aV
	s = r
	k = aW
	l = aX
	n = q
c:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	N = ag
	O = i
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	aZ = N
	Q = O
	a0 = s
	a1 = l
G:
	t = aZ
	ah = a0
	a2 = k
	R = a1
	a3 = n
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	S = a2
	u = a3
J:
	b2 = m.G1
	if b2 == 0 {
		goto K
	}
	T = ah
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(B == 1) != 0 {
		goto M
	}
	a6 = T
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	a7 = a6
P:
	v = a7
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ba = t
	bb = S
	bc = R
S:
	V = ba
	w = Q
	x = v
	y = bb
	z = bc
	A = u
a:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	W = V
U:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	Z = W
	aa = w
W:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(B == 2) != 0 {
		goto X
	}
	bd = Z
Y:
	aj = bd
	ak = aa
d:
	ch = m.G1
	if ch == 0 {
		goto Z
	}
	bg = aj
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	bh = bg
ac:
	bi = bh
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
af:
	m.StepsLeft = c
	return
e:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 44
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bo
	g = by
	at = bp
	au = bq
	av = br
	aw = bs
	ax = bt
	ay = bu
	az = bv
	aA = bw
	aB = bx
	goto f
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = as
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 44
	m.StepsLeft = c
	return
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	B = bF
	goto h
i:
	bH = m.G0
	aC = bH - 32
	m.G0 = aC
	bI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = bI | 131072
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aD
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ab = aD
	b = aC
	ac = base.B2i32(bJ <= 0)
	goto j
k:
	if ac != 0 {
		bi = ab
		goto ad
	}
	aE = 0
	goto l
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(bM+F*24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	G = base.B2i32(aJ == 0)
	i = aJ
	j = aI
	goto o
p:
	if G != 0 {
		ag = G
		s = ad
		k = C
		l = D
		n = E
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = base.B2i32(H <= 0)
	if H <= 0 {
		ag = bO
		s = H
		k = C
		l = D
		n = E
		goto c
	}
	aK = i + 8
	aL = H
	aM = 0
	goto q
s:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1492
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1493
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	J = aP
	q = base.B2i32(aP == af)
	goto t
u:
	if q != 0 {
		r = ae
		goto A
	}
	K = b + 4
	goto v
w:
	m.StepsLeft = c - 1
	bS = Fn2498(m, K, J)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		am = p
		an = i
		ao = K
		ap = J
		aq = I
		ar = q
		as = 0
		goto b
	}
	aR = bS
	goto x
y:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = bV
	goto z
B:
	aT = p + 16
	L = I + 1
	aU = base.B2i32(L < r)
	if L < r {
		p = aT
		ae = r
		aN = aU
		I = L
		aO = q
		goto r
	}
	aV = aT
	aW = aU
	aX = L
	goto C
D:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = aY
	O = base.B2i32(aY == 0)
	goto E
F:
	if O != 0 {
		V = N
		w = O
		x = s
		y = k
		z = l
		A = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bZ = base.B2i32(h == 0)
	if h == 0 {
		V = bZ
		w = h
		x = s
		y = k
		z = l
		A = n
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = base.B2i32(P <= 0)
	if P <= 0 {
		V = b0
		w = h
		x = P
		y = k
		z = l
		A = n
		goto a
	}
	aZ = h + 8
	Q = h
	a0 = P
	a1 = 0
	goto G
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1492
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1493
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	S = a4
	u = base.B2i32(a4 == ai)
	goto J
K:
	if u != 0 {
		v = ah
		goto Q
	}
	T = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn2498(m, T, S)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	b5 = m.G1
	if b5 == a5 {
		am = t
		an = Q
		ao = T
		ap = S
		aq = R
		ar = u
		as = a5
		goto b
	}
	a6 = b4
	goto N
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a7 = b7
	goto P
R:
	a8 = t + 16
	U = R + 1
	a9 = base.B2i32(U < v)
	if U < v {
		t = a8
		ah = v
		a2 = a9
		R = U
		a3 = u
		goto H
	}
	ba = a8
	bb = a9
	bc = U
	goto S
T:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	W = base.B2i32(ca&1 == 0)
	goto U
V:
	if W != 0 {
		aj = W
		ak = w
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+44))
	X = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1492
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1493
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	cd = base.B2i32(X == Y)
	if X == Y {
		aj = X
		ak = cd
		goto d
	}
	Z = X
	aa = b + 4
	goto W
X:
	m.StepsLeft = c - 1
	cf = Fn2498(m, aa, Z)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		am = Z
		an = aa
		ao = x
		ap = y
		aq = z
		ar = A
		as = 2
		goto b
	}
	bd = cf
	goto Y
Z:
	al = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(o)+40))
	bf = base.B2i32(al < be)
	if al < be {
		aF = bf
		aG = ak
		ad = x
		C = y
		D = z
		E = A
		F = al
		aH = j
		goto m
	}
	bg = bf
	goto aa
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = cj
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bi & -131073
	m.G0 = b + 32
	goto af
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bi, bj, bk, bl, bm, g, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var z, A, S, B, au, av, aw, ax, ay, bw, bx, by, bz, bA, bB, bC int32
	var u, bD, az, T, e, bE, U, bF, i, j, C, bG, aA, aB, aC, p int32
	var bH, aD, aE, aF, aG, bI, bJ, bK, aH, aI, v, D, q, V, r, aJ int32
	var bL, bM, bN, aK, aL, bO, aM, bP, E, F, W, X, bQ, aN, bR, bS int32
	var c, bT, bU, bV, G, k, Y, bW, aO, bX, aP, bY, bZ, Z, aQ, H int32
	var s, b0, b1, b2, b3, aa, b4, b5, b6, b7, b8, ab, b9, ca, cb, d int32
	var aR, aS, cc, cd, ce, cf, cg, ch, ci, ac, cj, aT, l, ad, ck, I int32
	var cl, cm, cn, aU, aV, aW, ae, J, co, aX, aY, cp, cq, af, cr, aZ int32
	var cs, ct, cu, cv, cw, a0, a1, w, ag, cx, cy, cz, cA, cB, cC, a2 int32
	var cD, ah, cE, cF, a3, ai, cG, cH, cI, a4, a5, a6, cJ, cK, cL, cM int32
	var cN, cO, aj, cP, cQ, cR, cS, cT, cU, a7, K, cV, a8, ak, cW, al int32
	var am, cX, cY, L, x, cZ, a9, ba, y, n, an, c0, c1, c2, ao, bb int32
	var ap, bc, bd, c3, be, aq, bf, ar, bg, c4, c5, c6, f, c7, N, O int32
	var P, Q, R, c8, c9, da, db, dc, dd, h, de, df, dg int32
	var dh, di, bh, dj, dk, as, t int64
	var at float64
	o = 0
	bi = m.G1
	if bi == 2 {
		goto p
	}
	z = l0
	A = l1
	S = l2
	B = l3
	au = o
	av = o
	aw = o
	ax = o
	ay = o
q:
	bw = m.G1
	if bw == 2 {
		goto r
	}
	u = o
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	T = au
	e = aw
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	U = T
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	v = z
	D = S
	q = U
	V = av
	r = e
	aJ = ax
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	E = q
	F = V
	W = aJ
	X = ay
A:
	bQ = m.G1
	aN = 0
	if base.B2i32(bQ == aN)|base.B2i32(u == aN) != 0 {
		goto B
	}
	c = E
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	G = F
	k = r
	Y = W
E:
	bW = m.G1
	if G != 0 {
		goto F
	}
	aO = 1
G:
	if aO != 0 {
		goto H
	}
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	H = G
	s = Y
K:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
M:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(u == 2) != 0 {
		goto N
	}
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	a7 = s
Q:
	K = a7
f:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	am = k
S:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(u == 3) != 0 {
		goto T
	}
U:
	L = c
	x = am
d:
	cZ = m.G1
	if cZ == 0 {
		goto V
	}
	bb = v
	ap = D
	bc = L
	bd = x
W:
	c3 = m.G1
	if c3 != 0 {
		goto X
	}
	be = base.B2i32(ap == 0)
Y:
	aq = bb
	bf = bc
	ar = bd
	bg = be
Z:
	c4 = m.G1
	if c4 == 0 {
		goto aa
	}
	f = ar
a:
	c7 = m.G1
	if c7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 36
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = bn
	A = bv
	S = bo
	B = bp
	au = bq
	av = br
	aw = bs
	ax = bt
	ay = bu
	goto q
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = R
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = X
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 36
	m.StepsLeft = b
	return 0
r:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	u = bC
	goto s
t:
	az = 0
	T = base.B2i32(z == az)
	e = az
	goto u
v:
	if T != 0 {
		f = e
		goto a
	}
	U = 1
	goto w
x:
	i = z
	j = S
	C = U
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if bG&8 != 0 {
		bb = i
		ap = j
		bc = C
		bd = e
		goto W
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aB = aA - 173
	switch aB {
	case 0:
		goto ad
	case 1:
		aE = i
		goto g
	default:
	}
	if j == 0 {
		f = e
		goto a
	}
	if aA != 157 {
		f = e
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bI == 0 {
		f = e
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+34)))
	if bK&128 != 0 {
		f = e
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(j)+260))
	v = i
	D = j
	q = aI
	V = base.B2i32(aI == aH)
	r = aH
	aJ = aB
	goto y
ae:
	m.StepsLeft = b
	return 0
g:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aG != 0 {
		i = aG
		j = aF
		C = aF - C
		goto ac
	}
	goto ae
ad:
	aC = i
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if p == 0 {
		f = e
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if bH&8 != 0 {
		aq = p
		bf = C
		ar = e
		bg = 1
		goto Z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD == 173 {
		aC = p
		goto af
	}
	if aD != 174 {
		f = e
		goto a
	}
	aE = p
	goto g
z:
	if V != 0 {
		L = q
		x = r
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)+100))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(v)+32)))
	aK = bM + bN*40
	aL = aK - 24
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = bO & 1
	if aM != 0 {
		L = q
		x = r
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	E = bP
	F = aK
	W = aM
	X = aL
	goto A
B:
	m.StepsLeft = b - 1
	bR = Fn2360(m, E)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		N = E
		O = F
		P = r
		Q = W
		R = 0
		goto b
	}
	c = bR
	goto C
D:
	bU = base.B2i32(c == 0)
	if c == 0 {
		L = c
		x = r
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	G = base.B2i32(bV&144 == 0)
	k = F - 40
	Y = bU
	goto E
F:
	aO = bW
	goto G
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(u == 1) != 0 {
		goto ag
	}
ah:
	goto I
ag:
	m.StepsLeft = b - 1
	Fn2348(m, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bY = m.G1
	if bY == aP {
		N = c
		O = G
		P = k
		Q = Y
		R = aP
		goto b
	}
	goto ah
J:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	dh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = di
	aQ = Z & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aQ)
	H = base.B2i32(Z&18 == 0)
	s = aQ
	goto K
L:
	if H != 0 {
		K = s
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if b1&32 != 0 {
		K = s
		goto f
	}
	b2 = s | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b2)
	goto M
N:
	aa = 0
	b4 = m.G1
	if b4 == 2 {
		goto ai
	}
	d = c
	aR = aa
	aS = aa
aj:
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	ac = aa
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	l = aR
	ad = aS
an:
	ck = m.G1
	if ck == 0 {
		goto ao
	}
	I = ad
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	ae = l
	J = I
ar:
	co = m.G1
	aX = 0
	if base.B2i32(co == aX)|base.B2i32(ac == aX) != 0 {
		goto as
	}
	af = J
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	a1 = ae
av:
	w = a1
	ag = af
h:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
ax:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ac == 1) != 0 {
		goto ay
	}
	ah = w
az:
	cE = m.G1
	if cE == 0 {
		goto aA
	}
	a3 = ah
aB:
	ai = a3
i:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
e:
	cI = m.G1
	if cI == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cS = m.G1
	if cS == 1 {
		N = c
		O = H
		P = k
		Q = s
		R = 2
		goto b
	}
	goto O
ai:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = b9
	aR = cb
	aS = ca
	goto aj
k:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = a6
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a5
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	goto j
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ac = ci
	goto al
am:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = aT
	ad = base.B2i32(aT&18 == 0)
	goto an
ao:
	if ad != 0 {
		ai = l
		goto i
	}
	I = base.B2i32(l&1024 == 0)
	goto ap
aq:
	if I != 0 {
		w = l
		ag = I
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = cm + cn
	if aU <= 0 {
		goto aD
	}
	aW = aU
aE:
	ae = 7
	J = aW
	goto ar
aD:
	aV = 1
	if l&16 == 0 {
		w = l
		ag = aV
		goto h
	}
	aW = aV
	goto aE
as:
	aY = 1
	m.StepsLeft = b - 1
	cp = Fn2344(m, d, J, aY)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aY {
		a4 = ae
		a5 = J
		a6 = 0
		goto k
	}
	af = cp
	goto at
au:
	if af != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ != 0 {
		goto aF
	}
aG:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu + cv
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	a0 = cw & -1537
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(a0)
	a1 = a0
	goto av
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, cs+ct, int32(0), aZ)
	goto aG
aw:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cy != 0 {
		goto aH
	}
aI:
	goto ax
aH:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cz == cA {
		ai = w
		goto i
	}
	goto aI
ay:
	m.StepsLeft = b - 1
	cC = Fn2430(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cD = m.G1
	if cD == a2 {
		a4 = w
		a5 = ag
		a6 = a2
		goto k
	}
	ah = cC
	goto az
aA:
	if ah != 0 {
		goto e
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	a3 = cF
	goto aB
aC:
	cH = ai & 49151
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cH)
	goto e
P:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a7 = cU
	goto Q
R:
	a8 = 0
	if int64(1)<<(uint(base.I64_extend_i32_u(K))%64)&1347440720 == 0 {
		al = a8
		goto l
	}
	bh = 0
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if ak&36 != 0 {
		goto aJ
	}
	if ak&8 != 0 {
		goto aK
	}
	if ak&18 == 0 {
		as = bh
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW == 0 {
		as = bh
		goto m
	}
	m.StepsLeft = b - 1
	dk = Fn2290(m, c)
	a = m.M
	b = m.StepsLeft
	as = dk
m:
	t = as
c:
	if 2147483647 < uint64(t) {
		al = a8
		goto l
	}
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(t)
	al = 1
l:
	am = al
	goto S
aJ:
	dj = *(*int64)(unsafe.Add(a, uint32(c)))
	t = dj
	goto c
aK:
	at = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(at, float64(-9.223372036854775e+18)) != 0 {
		goto aL
	}
	if base.F64_gt(at, float64(9.223372036854775e+18)) != 0 {
		goto aM
	}
	t = base.I64_trunc_sat_f64_s(at)
	goto c
aL:
	t = int64(-9223372036854775807 - 1)
	goto c
aM:
	t = 9223372036854775807
	goto c
T:
	m.StepsLeft = b - 1
	Fn2411(m, c)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		N = c
		O = H
		P = am
		Q = K
		R = 3
		goto b
	}
	goto U
V:
	a9 = 1
	ba = int32(*(*int16)(unsafe.Add(a, uint32(v)+32)))
	if 31 < ba {
		goto aN
	}
	y = a9 << (uint(ba-a9) % 32)
aO:
	n = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if B != 0 {
		goto aP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+224))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = c1 & (y ^ -1)
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+220))
	ao = c2
n:
	*(*int32)(unsafe.Add(a, uint32(n)+220)) = ao | y
	f = x
	goto a
aN:
	y = -2147483648
	goto aO
aP:
	an = *(*int32)(unsafe.Add(a, uint32(n)+220))
	if y&an != 0 {
		ao = an
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+224))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = y | c0
	ao = an
	goto n
X:
	be = ap
	goto Y
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = c5 * bf
	if B == 0 {
		goto o
	}
	if bg == 0 {
		goto o
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	if c6 != 0 {
		f = ar
		goto a
	}
o:
	m.StepsLeft = b
	return 1
ab:
	m.StepsLeft = b
	return f
}
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aQ, aR, aS, aT, aU, l, aV, aW, aX, aY, aZ, z, K, F, aa int32
	var ab, a0, a1, a2, a3, a4, a5, a6, h, a7, a8, ac, L, e, N, a9 int32
	var i, G, ba, bb, ad, A, bc, bd, be, bf, ae, af, O, n, o, ag int32
	var P, bg, Q, R, bh, ah, bi, p, bj, q, bk, bl, bm, ai, bn, f int32
	var bo, aj, bp, ak, bq, br, bs, bt, bu, al, bv, bw, r, S, bx, by int32
	var bz, bA, bB, bC, bD, T, bE, bF, am, bG, B, an, ao, bH, ap, bI int32
	var bJ, bK, bL, bM, U, bN, aq, bO, d, V, bP, bQ, bR, bS, ar, bT int32
	var as, W, bU, at, bV, bW, au, av, C, bX, aw, ax, ay, az, bY, bZ int32
	var b0, b1, b2, b3, aA, b4, b5, b6, b7, b8, b9, ca, cb, H, cc, cd int32
	var I, ce, cf, cg, X, ch, ci, cj, ck, cl, aB, aC, aD, cm, cn, J int32
	var co, cp, cq, aE, aF, cr, cs, aG, ct, s, aH, aI, cu, cv, cw, cx int32
	var cy, cz, cA, cB, t, u, v, cC, cD, cE, cF, cG, cH, w, cI, cJ int32
	var cK int32
	var aJ, cL, cM, g, aK, Y, aL, aM, cN int64
	var cO, j, x, k, aN, Z, cP, cQ, aO, c, cR, aP, D, y float64
	_, _, _, _ = bf, ca, ci, ck
	E = 0
	aJ = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	z = l0
	K = l1
	F = l2
	aa = E
	j = float64(0)
	ab = E
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	h = E
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	L = K
	e = aa
	N = ab
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	n = L
	o = F
	Z = j
	ag = E
	P = N
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	R = o
q:
	bh = m.G1
	ah = 0
	if base.B2i32(bh == ah)|base.B2i32(h == ah) != 0 {
		goto r
	}
	aO = Z
s:
	p = R
	c = aO
e:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	q = n
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	f = p
y:
	bo = m.G1
	if f != 0 {
		goto z
	}
	aj = 1
A:
	if aj != 0 {
		goto B
	}
C:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
	H = q
E:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	I = H
G:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	X = I
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	aC = X
K:
	aD = aC
L:
	cm = m.G1
	if cm == 0 {
		goto M
	}
	J = aD
N:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	cq = m.G1
	if cq == 0 {
		goto Q
	}
	aP = c
R:
	aE = J
	aF = f
	D = aP
S:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+17)))
	s = aG
	aH = base.B2i32(ct&144 == 0)
U:
	if aH != 0 {
		goto V
	}
	aI = 1
W:
	if aI != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
f:
	cz = m.G1
	if cz == 0 {
		goto aa
	}
d:
	cB = m.G1
	if cB == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cO = *(*float64)(unsafe.Add(a, uint32(l)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	z = aV
	K = aW
	F = aX
	aa = aZ
	j = cO
	ab = aY
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = v
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = e
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = b
	return
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	h = a6
	goto k
l:
	a8 = m.G0
	ac = a8 - 32
	m.G0 = ac
	L = base.B2i32(K != 2)
	e = ac
	N = 0
	goto m
n:
	if L == 0 {
		goto ad
	}
	aN = j
	ae = N
ae:
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(O))%64)&-6148914691236517206 != 0 {
		goto d
	}
	n = af
	o = O
	Z = aN
	ag = base.B2i32(O&8 == 0)
	P = ae
	goto o
ad:
	i = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(G))%64)&-6148914691236517206 != 0 {
		goto d
	}
	if G&36 != 0 {
		goto af
	}
	if G&8 != 0 {
		goto ag
	}
	if G&18 == 0 {
		k = j
		g = aJ
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ba == 0 {
		k = j
		g = aJ
		goto b
	}
	bb = m.G0
	ad = 16
	A = bb - ad
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	m.StepsLeft = b - 1
	bf = Fn2492(m, bc, A+8, bd, be)
	a = m.M
	b = m.StepsLeft
	cM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + ad
	k = j
	g = cM
b:
	aK = 0
	if aK < g {
		goto ah
	}
	Y = aK
ai:
	aL = 30
	if Y < aL {
		goto aj
	}
	aM = aL
ak:
	aN = k
	ae = base.I32_wrap_i64(aM)
	goto ae
af:
	cL = *(*int64)(unsafe.Add(a, uint32(i)))
	k = j
	g = cL
	goto b
ag:
	x = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(x, float64(-9.223372036854775e+18)) != 0 {
		goto al
	}
	if base.F64_gt(x, float64(9.223372036854775e+18)) != 0 {
		goto am
	}
	k = x
	g = base.I64_trunc_sat_f64_s(x)
	goto b
al:
	k = x
	g = int64(-9223372036854775807 - 1)
	goto b
am:
	k = x
	g = 9223372036854775807
	goto b
ah:
	Y = g
	goto ai
aj:
	aM = Y
	goto ak
p:
	if ag == 0 {
		goto an
	}
	if o&36 != 0 {
		goto ao
	}
	Q = o & 18
	if Q == 0 {
		p = Q
		c = float64(0)
		goto e
	}
	R = Q
	goto q
an:
	cP = *(*float64)(unsafe.Add(a, uint32(n)))
	p = o
	c = cP
	goto e
ao:
	cN = *(*int64)(unsafe.Add(a, uint32(n)))
	p = o
	c = base.F64_convert_i64_s(cN)
	goto e
r:
	m.StepsLeft = b - 1
	cQ = Fn2291(m, n)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = n
		u = R
		y = Z
		v = 0
		goto a
	}
	aO = cQ
	goto s
t:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = c
	q = base.F64_gt(base.F64_abs(c), float64(4.503599627370496e+15))
	goto u
v:
	if q != 0 {
		aE = q
		aF = p
		D = c
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	goto w
x:
	m.StepsLeft = b - 1
	bm = Fn2304(m, 25253943, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		t = q
		u = p
		y = c
		v = ai
		goto a
	}
	f = bm
	goto y
z:
	aj = bo
	goto A
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 2) != 0 {
		goto ap
	}
aq:
	b8 = m.G1
	if b8 == 0 {
		goto d
	}
	goto C
ap:
	ak = 0
	bq = m.G1
	if bq == 2 {
		goto ar
	}
	r = z
	S = ak
as:
	bx = m.G1
	if bx == 2 {
		goto at
	}
	T = ak
au:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto av
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	B = am
	an = base.B2i32(bG&144 == 0)
aw:
	if an != 0 {
		goto ax
	}
	ao = 1
ay:
	if ao != 0 {
		goto az
	}
aA:
	bL = m.G1
	if bL == 0 {
		goto aB
	}
aC:
	U = B
aD:
	bN = m.G1
	if bN == 0 {
		goto aE
	}
	d = r
	V = U
aF:
	bP = m.G1
	if bP == 0 {
		goto aG
	}
	W = V
aH:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
aJ:
	bW = m.G1
	if bW == 0 {
		goto aK
	}
c:
	b7 = m.G1
	if b7 == 1 {
		t = q
		u = f
		y = c
		v = 2
		goto a
	}
	goto aq
ar:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = bv
	S = bw
	goto as
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto c
at:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	T = bD
	goto au
av:
	B = S
	an = S
	goto aw
ax:
	ao = bE
	goto ay
az:
	bH = m.G1
	ap = 0
	if base.B2i32(bH == ap)|base.B2i32(T == ap) != 0 {
		goto aL
	}
aM:
	bJ = m.G1
	if bJ == 0 {
		goto aN
	}
	goto aA
aL:
	m.StepsLeft = b - 1
	Fn2348(m, B)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ax = r
		ay = B
		az = 0
		goto g
	}
	goto aM
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	U = bK
	goto aD
aB:
	bM = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(bM)
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 7
	aq = *(*int32)(unsafe.Add(a, uint32(U)+20))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+83)))
	d = aq
	V = bO
	goto aF
aG:
	if V != 0 {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bQ != 0 {
		goto c
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bS {
		goto aO
	}
aP:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ar)
	bT = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bT + 1
	as = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if as == ar {
		goto c
	}
	W = as
	goto aH
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aP
aI:
	m.StepsLeft = b - 1
	Fn2343(m, W, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	at = 1
	bV = m.G1
	if bV == at {
		ax = d
		ay = W
		az = at
		goto g
	}
	goto aJ
aK:
	au = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 7
	av = *(*int32)(unsafe.Add(a, uint32(au)+164))
	if av == 0 {
		goto c
	}
	C = av
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 7
	bX = *(*int32)(unsafe.Add(a, uint32(C)+40))
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = bX + 1
	aw = *(*int32)(unsafe.Add(a, uint32(C)+164))
	if aw != 0 {
		C = aw
		goto aQ
	}
	goto c
D:
	m.StepsLeft = b - 1
	ca = Fn2608(m, f, e+24)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, _consts[36]))
	H = base.B2i32(cb == 0)
	goto E
F:
	if H != 0 {
		aD = H
		goto L
	}
	cd = *(*int32)(unsafe.Add(a, _consts[44]))
	I = cd
	goto G
H:
	m.StepsLeft = b - 1
	cf = m.T0[I].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		t = I
		u = f
		y = c
		v = 3
		goto a
	}
	X = cf
	goto I
J:
	ci = 28484600
	cj = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cj - X
	ck = 28484636
	cl = *(*int32)(unsafe.Add(a, _consts[46]))
	aB = cl - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = aB
	aC = aB
	goto K
M:
	cn = *(*int32)(unsafe.Add(a, _consts[53]))
	J = cn
	goto N
O:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		t = J
		u = f
		y = c
		v = 4
		goto a
	}
	goto P
Q:
	cR = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aP = cR
	goto R
T:
	s = aF
	aH = z
	goto U
V:
	aI = cr
	goto W
X:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
aS:
	cw = m.G1
	if cw == 0 {
		goto f
	}
	goto Y
aR:
	m.StepsLeft = b - 1
	Fn2348(m, s)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		t = aE
		u = s
		y = D
		v = 5
		goto a
	}
	goto aS
Z:
	cy = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cy)
	goto f
aa:
	if base.F64_ne(D, D) != 0 {
		goto d
	}
	cA = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cA)
	*(*float64)(unsafe.Add(a, uint32(s))) = D
	goto d
ab:
	m.G0 = e + 32
	goto ac
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, g, i, O, Y, Z, aa, ab, P, ac, ad, ae, aN, aO, aP int32
	var aQ, aR, aS, aT, j, aU, aV, af, aW, aX, aY, aZ, ag, a0, Q, ah int32
	var a1, x, y, e, k, z, A, R, a2, ai, a3, aj, a4, a5, F, a6 int32
	var l, a7, ak, B, a8, a9, al, ba, c, bb, am, S, an, ao, ap, G int32
	var w, bc, bd, be, C, bf, bg, H, bh, bi, bj, I, bk, T, bl, aq int32
	var ar, D, E, bm, bn, J, bo, bp, bq, as, br, bs, K, bt, bu, L int32
	var bv, bw, bx, U, by, bz, bA, bB, bC, at, au, av, V, bD, bE, W int32
	var bF, bG, bH, aw, N, bI, o, p, q, r, s, t, u, bJ, bK, bL int32
	var bM, bN, bO, f, bP, bQ, bR int32
	var bS, X, n, v int64
	_, _ = bz, bB
	h = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	g = l0
	i = l1
	O = l2
	Y = h
	Z = h
	aa = h
	ab = h
	P = h
	ac = h
	ad = h
	X = 0
	ae = h
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	j = h
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	x = Y
	y = Z
	e = aa
	k = ab
	z = ac
	A = ad
	R = ae
i:
	a2 = m.G1
	if z != 0 {
		goto j
	}
	ai = 1
k:
	if ai == 0 {
		l = z
		goto c
	}
	a3 = m.G1
	aj = 0
	if base.B2i32(a3 == aj)|base.B2i32(j == aj) != 0 {
		goto l
	}
	F = z
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	l = F
c:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	B = P
	n = X
p:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	c = y
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	G = x
	w = B
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	C = k
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	H = G
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	I = C
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	aq = g
D:
	ar = aq
	D = H
	E = I
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	J = ar
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
	as = J
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	K = as
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	L = K
M:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
	U = D
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	au = L
Q:
	av = au
	V = U
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	W = av
T:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	aw = V
X:
	N = aw
b:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 52
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bS = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aC
	i = aM
	O = aD
	Y = aE
	Z = aF
	aa = aG
	ab = aH
	P = aI
	ac = aK
	ad = aJ
	X = bS
	ae = aL
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = u
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = R
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 52
	m.StepsLeft = b
	return 0
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	j = aT
	goto g
h:
	aV = m.G0
	af = aV - 32
	m.G0 = af
	aW = *(*int32)(unsafe.Add(a, uint32(i)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if ag != 0 {
		goto Z
	}
	Q = 0
aa:
	ah = 2
	a1 = base.I32_div_s(Q+ah, ah)
	x = Q
	y = a1
	e = af
	k = aZ
	z = aY
	A = aX
	R = aW
	goto i
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	Q = a0
	goto aa
j:
	ai = a2
	goto k
l:
	m.StepsLeft = b - 1
	a4 = Fn2279(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		o = g
		p = x
		q = y
		r = k
		s = P
		t = z
		v = X
		u = 0
		goto a
	}
	F = a4
	goto m
n:
	if F == 0 {
		l = F
		goto c
	}
	N = 7
	goto b
o:
	ak = y<<3 + 20
	B = ak
	n = base.I64_extend_i32_u(ak)
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn2283(m, n)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		o = g
		p = x
		q = y
		r = k
		s = B
		t = l
		v = n
		u = al
		goto a
	}
	c = a9
	goto r
s:
	if c == 0 {
		goto ab
	}
	if B != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	am = *(*int32)(unsafe.Add(a, uint32(A)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if O != 0 {
		goto ae
	}
	an = 25327566
af:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = an
	if k != 0 {
		goto ag
	}
	ao = 25404479
ah:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ao
	if k != 0 {
		goto ai
	}
	ap = 25404479
aj:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	G = S
	w = am
	goto t
ab:
	N = 7
	goto b
ac:
	base.MemoryFill(m, c, int32(0), B)
	goto ad
ae:
	an = 25327497
	goto af
ag:
	ao = k
	goto ah
ai:
	ap = 25384745
	goto aj
u:
	m.StepsLeft = b - 1
	bd = Fn3792(m, c, A, e, e)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		o = g
		p = G
		q = c
		r = k
		s = w
		t = l
		v = n
		u = 2
		goto a
	}
	C = bd
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = c
	goto x
y:
	if C != 0 {
		ar = g
		D = G
		E = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = i
	H = 0
	goto z
A:
	m.StepsLeft = b - 1
	bi = Fn3715(m, i)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = g
		p = H
		q = c
		r = C
		s = w
		t = l
		v = n
		u = 3
		goto a
	}
	I = bi
	goto B
C:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	bl = base.B2i32(I == T)
	if I == T {
		N = H
		goto b
	}
	aq = bl
	goto D
F:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bn
	goto G
H:
	m.StepsLeft = b - 1
	bp = Fn2337(m, J)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		o = J
		p = D
		q = c
		r = E
		s = w
		t = l
		v = n
		u = 4
		goto a
	}
	as = bp
	goto I
J:
	bs = *(*int32)(unsafe.Add(a, _consts[36]))
	K = base.B2i32(bs == 0)
	goto K
L:
	if K != 0 {
		av = K
		V = D
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, _consts[44]))
	L = bu
	goto M
N:
	m.StepsLeft = b - 1
	bw = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = L
		p = D
		q = c
		r = E
		s = w
		t = l
		v = n
		u = 5
		goto a
	}
	U = bw
	goto O
P:
	bz = 28484600
	bA = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = bA - U
	bB = 28484636
	bC = *(*int32)(unsafe.Add(a, _consts[46]))
	at = bC - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = at
	au = at
	goto Q
S:
	bE = *(*int32)(unsafe.Add(a, _consts[53]))
	W = bE
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = W
		p = V
		q = c
		r = E
		s = w
		t = l
		v = n
		u = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	aw = E
	goto X
Y:
	m.G0 = e + 32
	m.StepsLeft = b
	return N
}
func Fn3734(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aA, aB, aC, aD, aE, n, aF, aG, aH, aI, aJ, aK, aL, o, T int32
	var U, V, W, X, Y, aM, aN, aO, aP, aQ, aR, aS, e, aT, Z, aa int32
	var aU, ab, ac, aV, aW, aX, z, c, s, d, f, O, aY, ad, ae, aZ int32
	var a0, t, a1, af, A, g, a2, ag, a3, ah, a4, B, a5, a6, ai, a7 int32
	var C, a8, aj, ak, al, am, an, ao, u, v, a9, ba, bb, ap, aq, ar int32
	var as, bc, bd, at, P, D, w, p, be, bf, bg, E, bh, bi, F, bj int32
	var bk, G, H, bl, bm, bn, I, bo, au, av, x, bp, bq, J, br, bs int32
	var K, bt, bu, bv, L, bw, aw, ax, bx, by, bz, N, bA, bB, bC, y int32
	var bD, ay, bE, bF, bG, Q, bH, R, S, az, bI, bJ, bK, q, bL, h int32
	var i, j, k, bM, bN, bO, bP, bQ, bR, r, bS, bT, bU int32
	var bV, bW int64
	_ = bJ
	l = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	o = l0
	T = l
	U = l
	V = l
	W = l
	X = l
	Y = l
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	e = l
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	z = T
	c = U
	s = V
	d = W
	f = X
	O = Y
i:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(e == ad) != 0 {
		goto j
	}
	t = z
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	A = t
	g = s
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	B = A
o:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	C = B
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	an = C
	ao = f
s:
	u = an
	v = ao
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	ap = u
u:
	aq = ap
	ar = g
	as = v
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	D = aq
	w = ar
	p = as
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	E = D
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	F = E
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	G = F
	H = w
D:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	I = G
F:
	bo = m.G1
	if I != 0 {
		goto G
	}
	au = 1
H:
	if au == 0 {
		q = I
		goto b
	}
	av = I
	x = H
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	J = av
K:
	br = m.G1
	if br == 0 {
		goto L
	}
	K = J
M:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	L = K
O:
	bw = m.G1
	if L != 0 {
		goto P
	}
	aw = 1
Q:
	if aw == 0 {
		q = L
		goto b
	}
	ax = L
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	N = ax
T:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	y = N
V:
	bD = m.G1
	if y != 0 {
		goto W
	}
	ay = 1
X:
	if ay == 0 {
		q = y
		goto b
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
	Q = y
Z:
	bH = m.G1
	if bH == 0 {
		q = Q
		goto b
	}
	R = Q
	S = x
	az = p
aa:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	q = R
b:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aF
	T = aL
	U = aG
	V = aH
	W = aI
	X = aJ
	Y = aK
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = k
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = O
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 28
	m.StepsLeft = b
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto g
h:
	Z = m.G0
	aa = Z + -64
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	z = aX
	c = aa
	s = aW
	d = aU
	f = aV
	O = Z + -4
	goto i
j:
	ae = 0
	m.StepsLeft = b - 1
	aZ = Fn2493(m, f, s, z, 25244760, 10, ae, O)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		h = z
		i = s
		j = f
		k = ae
		goto a
	}
	t = aZ
	goto k
l:
	switch t {
	case 0:
	case 1:
		aq = t
		ar = s
		as = f
		goto v
	default:
		q = t
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	A = base.B2i32(af == 0)
	g = af
	goto m
n:
	if A != 0 {
		u = A
		v = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = base.B2i32(ag == 0)
	if ag == 0 {
		u = a3
		v = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = base.B2i32(ah < 4)
	if ah < 4 {
		u = a4
		v = f
		goto c
	}
	B = c + 56
	goto o
p:
	m.StepsLeft = b - 1
	a6 = Fn2523(m, g, B, 4, 0, 1575)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a7 = m.G1
	if a7 == ai {
		h = B
		i = g
		j = f
		k = ai
		goto a
	}
	C = a6
	goto q
r:
	if C != 0 {
		R = C
		S = g
		az = f
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ak = 16711935
	al = base.I32_rotr(aj&ak, int32(8))
	am = al | base.I32_rotr(aj, int32(24))&ak
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = am
	an = am
	ao = al
	goto s
t:
	m.StepsLeft = b - 1
	ba = Fn2521(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		h = u
		i = g
		j = v
		k = 2
		goto a
	}
	ap = ba
	goto u
w:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	D = c + 32
	w = bd
	p = P
	goto x
y:
	m.StepsLeft = b - 1
	bf = Fn3696(m, w, 0, 25333573, D)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = D
		i = w
		j = p
		k = 3
		goto a
	}
	E = bf
	goto z
A:
	if E != 0 {
		q = E
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+56))
	F = base.B2i32(bi == 0)
	goto B
C:
	if F != 0 {
		av = F
		x = w
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	G = bk
	H = c + 16
	goto D
E:
	m.StepsLeft = b - 1
	bm = Fn3696(m, G, 0, 25333874, H)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		h = G
		i = H
		j = p
		k = 4
		goto a
	}
	I = bm
	goto F
G:
	au = bo
	goto H
J:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = base.B2i32(bq != 3)
	goto K
L:
	if J != 0 {
		ax = J
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bW
	K = bs
	goto M
N:
	m.StepsLeft = b - 1
	bu = Fn3696(m, K, 0, 25333661, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = K
		i = x
		j = p
		k = 5
		goto a
	}
	L = bu
	goto O
P:
	aw = bw
	goto Q
S:
	by = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = bz
	goto T
U:
	m.StepsLeft = b - 1
	bB = Fn3771(m, N)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = N
		i = x
		j = p
		k = 6
		goto a
	}
	y = bB
	goto V
W:
	ay = bD
	goto X
Y:
	m.StepsLeft = b - 1
	bF = Fn3748(m, o, 25233791, 0, 4)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = y
		i = x
		j = p
		k = 7
		goto a
	}
	Q = bF
	goto Z
ab:
	m.StepsLeft = b - 1
	bJ = Fn2521(m, S)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = R
		i = S
		j = az
		k = 8
		goto a
	}
	goto ac
ad:
	m.G0 = c - -64
	m.StepsLeft = b
	return q
}
func Fn3819(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, b9, ca, cb, cc, cd, d, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, q, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, cr, cs, ct, cu, cv, cw, cx, V, cy, cz, aI, W, aJ, X, cA int32
	var Y, aK, Z, aL, aM, c, aa, ab, r, cB, cC, aN, cD, aO, aP, aQ int32
	var aR, v, ac, aS, o, aT, aU, aV, p, A, cE, h, B, aW, C, cF int32
	var aX, aY, aZ, a0, i, ad, a1, a2, a3, ae, a4, w, a5, D, a6, af int32
	var a7, a8, ag, E, a9, ba, bb, bc, bd, be, cG, bf, j, cH, F, G int32
	var s, k, ah, bg, bh, bi, ai, bj, x, bk, H, bl, aj, bm, bn, ak int32
	var I, bo, bp, bq, br, bs, bt, cI, bu, l, bv, cJ, t, al, J, u int32
	var K, cK, cL, y, cM, bw, cN, bx, cO, cP, L, cQ, by, N, cR, bz int32
	var O, cS, cT, bA, cU, P, cV, bB, bC, bD, bE, cW, am, bF, an, cX int32
	var bG, bH, bI, cY, Q, bJ, cZ, bK, R, c0, c1, S, c2, n, c3, c4 int32
	var c5, bL, bM, bN, ao, bO, c6, bP, ap, c7, c8, c9, T, bQ, aq, bR int32
	var bS, bT, da, db, ar, as, at, bU, bV, dc, z, bW, bX, bY, dd, de int32
	var df, dg, dh, di, e, dj, dk, dl int32
	var bZ, dm, dn, b0, b1, b2, b3, U, b4, do, dp, b5, au, av, dq, b6 int64
	var aw, b7, b8 int64
	g = 0
	bZ = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	q = l0
	b = l1
	ax = g
	ay = g
	az = g
	aA = g
	aB = g
	aC = g
	aD = g
	aE = g
	b0 = bZ
	aF = g
	aG = g
	b1 = bZ
	aH = g
k:
	cr = m.G1
	if cr == 2 {
		goto l
	}
	V = g
m:
	cy = m.G1
	if cy == 0 {
		goto n
	}
	Z = ax
	aL = ay
	aM = aA
	c = aC
	aa = aD
	ab = aE
	b3 = b0
	r = aF
o:
	cB = m.G1
	if cB == 0 {
		goto p
	}
	aP = Z
	aQ = aa
	aR = ab
	v = aG
	ac = aH
q:
	aS = aP
	o = aL
	aT = az
	aU = aM
	aV = aB
	p = aQ
	A = aR
	U = b3
	b4 = b1
r:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	cE = m.G1
	if cE == 0 {
		goto s
	}
	t = aS
	al = o
	J = aT
	u = aU
	K = aV
	au = b4
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	y = J
v:
	cM = m.G1
	if y != 0 {
		goto w
	}
	bw = 1
x:
	if bw != 0 {
		goto y
	}
	N = y
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	O = u
	av = U
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(V == 1) != 0 {
		goto C
	}
	P = t
D:
	cV = m.G1
	if P != 0 {
		goto E
	}
	bB = 1
F:
	if bB == 0 {
		am = P
		bF = N
		an = O
		goto G
	}
	bC = P
	bD = N
	bE = O
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	am = bC
	bF = bD
	an = bE
G:
	cX = m.G1
	if cX != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	dq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b6 = dq
K:
	bG = am
	bH = bF
	bI = an
	aw = b6
L:
	cY = m.G1
	if cY == 0 {
		goto M
	}
	bK = p
N:
	R = bK
d:
	c0 = m.G1
	if c0 == 0 {
		goto O
	}
P:
	m.StepsLeft = f
	return
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 68
	cd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dm = *(*int64)(unsafe.Add(a, uint32(d)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	co = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dn = *(*int64)(unsafe.Add(a, uint32(d)+56))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = ce
	b = cq
	ax = cf
	ay = cg
	az = ch
	aA = ci
	aB = cj
	aC = ck
	aD = cl
	aE = cm
	b0 = dm
	aF = cn
	aG = co
	b1 = dn
	aH = cp
	goto k
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bY
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ac
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 68
	m.StepsLeft = f
	return
l:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	V = cx
	goto m
n:
	cz = m.G0
	aI = cz - 16
	m.G0 = aI
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cA = base.B2i32(X < W)
	if X < W {
		goto Q
	}
	Y = W
R:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aK = base.I32_wrap_i64(b2)
	Z = base.B2i32(Y <= aK)
	aL = aK
	aM = cA
	c = aI
	aa = 0
	ab = aJ
	b3 = b2
	r = Y
	goto o
Q:
	Y = X
	goto R
p:
	if Z != 0 {
		R = aa
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	aN = 0
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	aP = aO
	aQ = aN
	aR = aN
	v = cC
	ac = base.B2i32(aO != 1)
	goto q
s:
	h = o + v
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aW = base.I32_extend8_s(B)
	if ac == 0 {
		goto S
	}
	if 0 <= aW {
		F = 1
		G = B
		goto e
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	aZ = aY & 255
	if 0 <= aY {
		goto T
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= a0 {
		goto U
	}
	i = c + 8
	ad = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= ad {
		goto V
	}
	a1 = 255
	a2 = ad & a1
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	ae = a3 & a1
	if 0 <= a3 {
		goto W
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	w = (a4&127 | a2<<14) & 2080895
	if 0 <= a4 {
		goto X
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	D = (ae<<14 | a5&127) & 2080895
	if 0 <= a5 {
		goto Y
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	af = a6 | w<<14
	a7 = base.I32_extend8_s(a6)
	if 0 <= a7 {
		goto Z
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	ag = a8&255 | D<<14
	E = D | w<<7
	if 0 <= a8 {
		goto aa
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	ba = a9&255 | af<<14
	if 0 <= a9 {
		goto ab
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	bd = bc&255 | ag<<14
	be = ba & 2080895
	if 0 <= bc {
		goto ac
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bf = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bd<<8&532709120|(cG|be<<(uint(bf)%32))) | base.I64_extend_i32_u(int32(uint32(a7)>>3)&bf|E<<4)<<32
	j = 9
a:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = j
	G = cH & 2147483647
e:
	s = o + F + int32(uint32(G)>>1)
f:
	if r <= s {
		R = p
		goto d
	}
	k = s + v
	ah = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= ah {
		goto ad
	}
	bg = 255
	bh = ah & bg
	bi = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	ai = bi & bg
	if 0 <= bi {
		goto ae
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	x = (bj&127 | bh<<14) & 2080895
	if 0 <= bj {
		goto af
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	H = (ai<<14 | bk&127) & 2080895
	if 0 <= bk {
		goto ag
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	aj = bl | x<<14
	bm = base.I32_extend8_s(bl)
	if 0 <= bm {
		goto ah
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	ak = bn&255 | H<<14
	I = H | x<<7
	if 0 <= bn {
		goto ai
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	bp = bo&255 | aj<<14
	if 0 <= bo {
		goto aj
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	bs = br&255 | ak<<14
	bt = bp & 2080895
	if 0 <= br {
		goto ak
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	bu = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bs<<8&532709120|(cI|bt<<(uint(bu)%32))) | base.I64_extend_i32_u(int32(uint32(bm)>>3)&bu|I<<4)<<32
	l = 9
b:
	do = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dp = *(*int64)(unsafe.Add(a, uint32(c)))
	b5 = do + dp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = cJ
	al = s
	J = base.B2i32(bv <= p)
	u = bv
	K = l
	au = b5
	goto t
S:
	if aW != 0 {
		s = o
		goto f
	}
	C = o + 1
	if r <= C {
		goto al
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(C+v))))
	if cF != 0 {
		goto am
	}
	aX = o + 2
an:
	s = aX
	goto f
al:
	s = C
	goto f
am:
	aX = C
	goto an
T:
	F = 2
	G = aZ | B<<7&16256
	goto e
U:
	F = 3
	G = aZ<<7&16256 | B<<14&2080768 | a0
	goto e
V:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ad) & 255
	j = 1
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(a2<<7&16256 | ae)
	j = 2
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(w | ae<<7&16256)
	j = 3
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(D | w<<7)
	j = 4
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(af|D<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	j = 5
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ag|af<<7&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	j = 6
	goto a
ab:
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ba&-266354561|ag<<(uint(bb)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>11))<<32
	j = bb
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bd&-266354561|be<<7) | base.I64_extend_i32_u(int32(uint32(E)>>4))<<32
	j = 8
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ah) & 255
	l = 1
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bh<<7&16256 | ai)
	l = 2
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(x | ai<<7&16256)
	l = 3
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(H | x<<7)
	l = 4
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aj|H<<7) | base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
	l = 5
	goto b
ai:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ak|aj<<7&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>18))<<32
	l = 6
	goto b
aj:
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bp&-266354561|ak<<(uint(bq)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>11))<<32
	l = bq
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bs&-266354561|bt<<7) | base.I64_extend_i32_u(int32(uint32(I)>>4))<<32
	l = 8
	goto b
u:
	if J == 0 {
		bG = t
		bH = J
		bI = u
		aw = U
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, _consts[35]))
	y = cL
	goto v
w:
	bw = cM
	goto x
y:
	cN = m.G1
	bx = 0
	if base.B2i32(cN == bx)|base.B2i32(V == bx) != 0 {
		goto ao
	}
	L = y
ap:
	cQ = m.G1
	if L != 0 {
		goto aq
	}
	by = 1
ar:
	if by == 0 {
		bC = t
		bD = L
		bE = u
		goto H
	}
	N = L
	goto z
ao:
	m.StepsLeft = f - 1
	cO = Fn2279(m)
	a = m.M
	f = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		bW = y
		bX = u
		b8 = U
		bY = 0
		goto g
	}
	L = cO
	goto ap
aq:
	by = cQ
	goto ar
A:
	bz = u + 8
	O = bz
	av = base.I64_extend_i32_s(bz) << 2
	goto B
C:
	m.StepsLeft = f - 1
	cT = Fn2286(m, t, av)
	a = m.M
	f = m.StepsLeft
	bA = 1
	cU = m.G1
	if cU == bA {
		bW = N
		bX = O
		b8 = av
		bY = bA
		goto g
	}
	P = cT
	goto D
E:
	bB = cV
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 7
	R = p
	goto d
J:
	b6 = au
	goto K
M:
	Q = al + K
	b7 = base.I64_extend_i32_s(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*uint32)(unsafe.Add(a, uint32(bG+A))) = uint32(aw)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bJ = p + 1
	cZ = base.B2i32(Q < r)
	if Q < r {
		aS = cZ
		o = Q
		aT = bH
		aU = bI
		aV = K
		p = bJ
		A = A + 4
		U = b7
		b4 = aw
		goto r
	}
	bK = bJ
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c1 = m.G0
	S = c1 - 16
	m.G0 = S
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if c2 == 0 {
		goto as
	}
at:
	m.G0 = S + 16
	m.G0 = c + 16
	goto P
as:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+68))
	if c4 == 1 {
		goto au
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	T = c9 + n
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aq = bQ & 255
	if 0 <= bQ {
		goto av
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	bS = bR & 255
	if 0 <= bR {
		goto aw
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	if 0 <= bT {
		goto ax
	}
	m.StepsLeft = f - 1
	da = Fn3810(m, T, S+8)
	a = m.M
	f = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ar = da
	as = db & 2147483647
h:
	at = as
	bU = ar + n
ay:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(at) >> (uint(bV) % 32))
	dc = at & bV
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(dc)
	z = bU
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(z)
	goto at
au:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bL < bN {
		goto az
	}
	ao = bN
aA:
	if ao <= n {
		goto aB
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bM)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bO+n))))
	if c6 != 0 {
		goto aC
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bP)
	ap = n + bP
	if ao <= ap {
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bO))))
	if c7 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	z = n + 2
	goto c
az:
	ao = bL
	goto aA
aB:
	z = n
	goto c
aC:
	z = n
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	z = ap
	goto c
av:
	at = aq
	bU = n + 1
	goto ay
aw:
	ar = 2
	as = aq<<7&16256 | bS
	goto h
ax:
	ar = 3
	as = bS<<7&16256 | aq<<14&2080768 | bT
	goto h
}
func Fn3951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, a6, a7, a8, a9, ba, h, bb, bc, bd, be, bf, bg, B, c, L int32
	var ab, ac, ad, bh, bi, bj, bk, bl, bm, bn, i, bo, bp, bq, N, O int32
	var br, as, at, bs, bt, e, C, bu, bv, au, bw, bx, by, j, f, g int32
	var bz, D, bA, av, bB, bC, P, ae, bD, af, bE, bF, Q, ag, bG, bH int32
	var bI, R, E, bJ, bK, bL, F, ah, bM, l, bN, bO, aw, bP, n, S int32
	var bQ, ax, bR, ay, bS, bT, bU, bV, bW, az, bX, o, bY, bZ, b0, b1 int32
	var b2, b3, b4, aA, b5, b6, b7, aB, aC, ai, b8, aD, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, aE, ci, cj, ck, cl, cm, cn, co, T, U, cp int32
	var cq, aF, aj, cr, cs, ct, V, cu, aG, cv, cw, ak, al, cx, aH, cy int32
	var p, W, cz, aI, cA, aJ, cB, cC, cD, cE, cF, aK, cG, q, cH, cI int32
	var cJ, cK, cL, cM, cN, aL, cO, cP, cQ, aM, aN, am, cR, aO, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, aP, c1, c2, c3, c4, c5, c6, c7, X int32
	var aQ, aR, c8, c9, da, aS, r, Y, G, db, dc, aT, dd, H, aU, aV int32
	var de, aW, df, dg, dh, di, dj, aX, dk, s, dl, dm, dn, do, dp, dq int32
	var dr, aY, ds, dt, du, aZ, a0, an, dv, a1, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, a2, dF, dG, dH, dI, dJ, dK, dL, dM, t, u, v, w int32
	var x, y, z, dN, dO, dP, dQ, dR, dS, k, dT, dU, dV int32
	var dW, d, dX, I, dY, ao, ap, a3, dZ, J, d0, aq, a4, Z, a5, aa int64
	var d1, ar, A int64
	K = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	B = l0
	c = l1
	L = l2
	ab = K
	d = 0
	ac = K
	ad = K
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	i = K
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	N = B
	O = L
m:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(i == as) != 0 {
		goto n
	}
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	e = N
	C = O
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	j = ab
	f = ac
	g = ad
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	D = C
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	P = e
	ae = D
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	Q = P
	ag = ae
A:
	bG = m.G1
	if bG == 0 {
		goto B
	}
	R = Q
	E = ag
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	F = R
	ah = E
E:
	bM = m.G1
	if bM != 0 {
		goto F
	}
	l = ah - 1
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
	n = F
	S = c
	I = d
I:
	bQ = m.G1
	if S != 0 {
		goto J
	}
	ax = 1
K:
	if ax != 0 {
		goto L
	}
M:
	cn = m.G1
	if cn == 0 {
		goto N
	}
	T = n
	U = S
	ap = I
O:
	cp = m.G1
	if cp == 0 {
		goto P
	}
	V = T
Q:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
S:
	cw = m.G1
	if cw == 0 {
		goto T
	}
	ak = V
	al = U
	a3 = ap
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	p = ak
	W = al
	J = a3
W:
	cz = m.G1
	if W != 0 {
		goto X
	}
	aI = 1
Y:
	if aI != 0 {
		goto Z
	}
aa:
	c6 = m.G1
	if c6 == 0 {
		goto ab
	}
	X = p
	aQ = W
	aR = l
	a4 = J
ac:
	c8 = m.G1
	if c8 != 0 {
		goto ad
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(X)+44))
	da = *(*int32)(unsafe.Add(a, uint32(X)+36))
	aS = c9 + da<<3
ae:
	r = aQ
	Y = aR
	Z = a4
	G = aS
c:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto af
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(G)))
	if a5 <= 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+17)))
	H = aT
	aa = a5
	aU = base.B2i32(dd&144 == 0)
ag:
	if aU != 0 {
		goto ah
	}
	aV = 1
ai:
	if aV != 0 {
		goto aj
	}
ak:
	dK = m.G1
	if dK == 0 {
		goto al
	}
a:
	dM = m.G1
	if dM == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 32
	ba = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(h)+12))
	be = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	B = bb
	c = bc
	L = bd
	ab = bg
	d = dW
	ac = be
	ad = bf
	goto i
b:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = z
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = w
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 32
	m.StepsLeft = b
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = bn
	goto k
l:
	if L != 0 {
		e = B
		C = L
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+60))
	N = bq
	O = bp
	goto m
n:
	at = 1
	m.StepsLeft = b - 1
	Fn2432(m, c, O, N, at, -1)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == at {
		t = N
		u = c
		v = O
		w = ab
		A = d
		x = ac
		y = ad
		z = 0
		goto b
	}
	goto o
p:
	m.StepsLeft = b
	return 0
r:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(au)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	j = by
	f = bw
	g = au
	goto s
t:
	switch j {
	case 0:
	case 1:
		R = e
		E = C
		goto C
	default:
		F = e
		ah = C
		goto E
	}
	D = C - 1
	goto u
v:
	switch D {
	case 0:
	case 1:
		X = e
		aQ = c
		aR = D
		a4 = d
		goto ac
	default:
		Q = e
		ag = D
		goto A
	}
	if f == 1 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(av+bB<<2)))
	P = bC
	ae = av
	goto w
x:
	af = 1
	m.StepsLeft = b - 1
	Fn2432(m, c, P, -1, af, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == af {
		t = P
		u = c
		v = ae
		w = j
		A = d
		x = f
		y = g
		z = af
		goto b
	}
	goto y
z:
	m.StepsLeft = b
	return 0
B:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	r = c
	Y = ag
	Z = d
	G = bH + bI<<3
	goto c
D:
	if E != 1 {
		bL = *(*int32)(unsafe.Add(a, uint32(R)+40))
		r = c
		Y = E
		Z = d
		G = bL
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)+44))
	r = c
	Y = E
	Z = d
	G = bK
	goto c
F:
	l = ah
	goto G
H:
	switch l {
	case 0:
	case 1:
		T = F
		U = c
		ap = d
		goto O
	default:
		ak = F
		al = c
		a3 = d
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dX = *(*int64)(unsafe.Add(a, uint32(bO)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+17)))
	n = aw
	S = base.B2i32(bP&144 == 0)
	I = dX
	goto I
J:
	ax = bQ
	goto K
L:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 2) != 0 {
		goto an
	}
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	goto M
an:
	ay = 0
	bS = m.G1
	if bS == 2 {
		goto aq
	}
	o = n
	ao = I
ar:
	bY = m.G1
	if bY == 2 {
		goto as
	}
	aA = ay
at:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto au
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	aB = base.B2i32(b7&144 == 0)
av:
	if aB != 0 {
		goto aw
	}
	aC = 1
ax:
	ai = 0
	b8 = m.G1
	if base.B2i32(b8 == ai)|base.B2i32(aA == ai) != 0 {
		goto ay
	}
	aD = ai
az:
	if aD != 0 {
		goto aA
	}
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
d:
	cl = m.G1
	if cl == 1 {
		t = n
		u = S
		v = l
		w = j
		A = I
		x = f
		y = g
		z = 2
		goto b
	}
	goto ao
aq:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	dY = *(*int64)(unsafe.Add(a, uint32(az)+4))
	o = bX
	ao = dY
	goto ar
aD:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = o
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = ao
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto d
as:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aA = b4
	goto at
au:
	aB = ay
	goto av
aw:
	aC = b5
	goto ax
ay:
	aD = aC
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2348(m, o)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aD
	}
	goto aB
aC:
	cb = 4
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(o))) = ao
	goto d
ap:
	m.StepsLeft = b
	return 0
N:
	co = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(n))) = I
	m.StepsLeft = b
	return 0
P:
	switch f {
	case 0:
		goto aE
	default:
		goto a
	case 2:
		goto aF
	}
e:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cr <= aj {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aj<<2)))
	V = ct
	goto Q
aF:
	aF = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if aF < 0 {
		goto a
	}
	aj = aF
	goto e
aE:
	cq = *(*int32)(unsafe.Add(a, uint32(T)+76))
	aj = cq & 2147483647
	goto e
R:
	aG = 1
	m.StepsLeft = b - 1
	Fn2432(m, U, V, -1, aG, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == aG {
		t = V
		u = U
		v = l
		w = j
		A = ap
		x = f
		y = g
		z = 3
		goto b
	}
	goto S
T:
	m.StepsLeft = b
	return 0
V:
	if f != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(ak)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+17)))
	p = aH
	W = base.B2i32(cy&144 == 0)
	J = dZ & 2147483647
	goto W
X:
	aI = cz
	goto Y
Z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 4) != 0 {
		goto aG
	}
aH:
	c5 = m.G1
	if c5 == 0 {
		goto aI
	}
	goto aa
aG:
	aJ = 0
	cB = m.G1
	if cB == 2 {
		goto aJ
	}
	q = p
	aq = J
aK:
	cH = m.G1
	if cH == 2 {
		goto aL
	}
	aL = aJ
aM:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto aN
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	aM = base.B2i32(cQ&144 == 0)
aO:
	if aM != 0 {
		goto aP
	}
	aN = 1
aQ:
	am = 0
	cR = m.G1
	if base.B2i32(cR == am)|base.B2i32(aL == am) != 0 {
		goto aR
	}
	aO = am
aS:
	if aO != 0 {
		goto aT
	}
aU:
	cT = m.G1
	if cT == 0 {
		goto aV
	}
f:
	c4 = m.G1
	if c4 == 1 {
		t = p
		u = W
		v = l
		w = j
		A = J
		x = f
		y = g
		z = 4
		goto b
	}
	goto aH
aJ:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aK)))
	d0 = *(*int64)(unsafe.Add(a, uint32(aK)+4))
	q = cG
	aq = d0
	goto aK
aW:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = q
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = aq
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	goto f
aL:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aL = cN
	goto aM
aN:
	aM = aJ
	goto aO
aP:
	aN = cO
	goto aQ
aR:
	aO = aN
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2348(m, q)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aW
	}
	goto aU
aV:
	cU = 4
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cU)
	*(*int64)(unsafe.Add(a, uint32(q))) = aq
	goto f
aI:
	m.StepsLeft = b
	return 0
ab:
	c7 = 4
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(c7)
	*(*int64)(unsafe.Add(a, uint32(p))) = J
	m.StepsLeft = b
	return 0
ad:
	aS = X
	goto ae
af:
	H = G
	aa = Z
	aU = r
	goto ag
ah:
	aV = db
	goto ai
aj:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 5) != 0 {
		goto aX
	}
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	goto ak
aX:
	aW = 0
	df = m.G1
	if df == 2 {
		goto a0
	}
	s = H
	ar = aa
a1:
	dl = m.G1
	if dl == 2 {
		goto a2
	}
	aY = aW
a3:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto a4
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	aZ = base.B2i32(du&144 == 0)
a5:
	if aZ != 0 {
		goto a6
	}
	a0 = 1
a7:
	an = 0
	dv = m.G1
	if base.B2i32(dv == an)|base.B2i32(aY == an) != 0 {
		goto a8
	}
	a1 = an
a9:
	if a1 != 0 {
		goto ba
	}
bb:
	dx = m.G1
	if dx == 0 {
		goto bc
	}
g:
	dI = m.G1
	if dI == 1 {
		t = H
		u = r
		v = Y
		w = j
		A = aa
		x = f
		y = g
		z = 5
		goto b
	}
	goto aY
a0:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aX)))
	d1 = *(*int64)(unsafe.Add(a, uint32(aX)+4))
	s = dk
	ar = d1
	goto a1
bd:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = s
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = ar
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	goto g
a2:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aY = dr
	goto a3
a4:
	aZ = aW
	goto a5
a6:
	a0 = ds
	goto a7
a8:
	a1 = a0
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2348(m, s)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto bd
	}
	goto bb
bc:
	dy = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(dy)
	*(*int64)(unsafe.Add(a, uint32(s))) = ar
	goto g
aZ:
	m.StepsLeft = b
	return 0
al:
	dL = 4
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(H))) = aa
	goto a
am:
	m.StepsLeft = b
	return 0
}
func Fn4515(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, bk, bl, bm, bn, bo, p, bp, bq, br, bs, bt, b, d, az, aA int32
	var aB, bu, bv, bw, bx, by, bz, bA, f, bB, bC, aC, g, q, bD, bE int32
	var aD, aE, bF, bG, E, bH, aF, aG, bI, bJ, bK, bL, bM, Y, bN, bO int32
	var bP, r, Z, aH, bQ, bR, bS, bT, bU, bV, bW, aI, bX, s, bY, aJ int32
	var aK, bZ, b0, F, b1, aL, b2, b3, G, b4, b5, b6, b7, b8, b9, aa int32
	var ca, cb, cc, ab, cd, H, ce, cf, aM, aN, ac, cg, aO, aP, ch, I int32
	var aQ, ad, ae, ci, cj, aR, ck, af, cl, k, t, cm, J, cn, aS, aT int32
	var ag, l, co, cp, K, cq, aU, cr, cs, ct, cu, cv, ah, cw, cx, cy int32
	var u, ai, aV, cz, cA, cB, cC, cD, cE, cF, aW, cG, v, cH, aX, aY int32
	var cI, cJ, L, cK, aZ, cL, cM, N, cN, cO, cP, cQ, cR, cS, aj, cT int32
	var cU, cV, ak, cW, O, cX, cY, a0, P, cZ, c0, c1, Q, c2, a1, c3 int32
	var c4, c5, c6, c7, al, c8, c9, da, w, am, a2, db, dc, dd, de, df int32
	var dg, dh, a3, di, x, dj, a4, a5, dk, dl, R, dm, a6, dn, do, S int32
	var dp, dq, dr, ds, dt, du, an, dv, dw, dx, ao, dy, T, dz, dA, dB int32
	var a7, dC, a8, ap, dD, dE, dF, aq, dG, ar, dH, dI, dJ, as, dK, U int32
	var dL, n, at, dM, a9, ba, y, o, dN, dO, V, dP, bb, dQ, dR, dS int32
	var dT, dU, au, dV, dW, dX, z, av, bc, dY, dZ, d0, d1, d2, d3, d4 int32
	var bd, d5, A, d6, be, bf, d7, d8, W, d9, bg, ea, eb, X, ec, ed int32
	var ee, ef, eg, eh, aw, ei, ej, ek, ax, el, B, em, en, bh, ay, eo int32
	var bi, ep, eq, bj, e, er, h, i, j, es, et, eu, ev, ew, ex, C int32
	var ey, ez, eA int32
	D = 0
	bk = m.G1
	if bk == 2 {
		goto q
	}
	b = l0
	d = l1
	az = D
	aA = D
	aB = D
r:
	bu = m.G1
	if bu == 2 {
		goto s
	}
	f = D
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	g = az
	q = aB
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	E = aA
x:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(f == aF) != 0 {
		goto y
	}
	H = E
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	ad = g
	ae = H
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	af = ad
D:
	cl = m.G1
	if cl == 0 {
		e = af
		goto a
	}
	k = af
	t = ae
c:
	cm = m.G1
	if cm != 0 {
		goto E
	}
	J = base.B2i32(b == 0)
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	ag = k
	l = J
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	K = ag
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	O = K
L:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	a0 = O
N:
	P = a0
O:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	Q = P
Q:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	T = Q
S:
	dz = m.G1
	if dz == 0 {
		goto T
	}
	a7 = T
U:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	ap = a7
W:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	aq = ap
Y:
	dG = m.G1
	if dG == 0 {
		e = aq
		goto a
	}
	ar = aq
Z:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	as = ar
ab:
	dK = m.G1
	if dK == 0 {
		e = as
		goto a
	}
	U = as
n:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
	n = U
	at = l
o:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	ba = at
ae:
	y = n
	o = ba
d:
	dN = m.G1
	if dN == 0 {
		goto af
	}
	V = y
ag:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	B = V
ai:
	em = m.G1
	if em == 0 {
		goto aj
	}
	ay = B
ak:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	bj = ay
am:
	e = bj
a:
	er = m.G1
	if er == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = bp
	d = bt
	az = bq
	aA = br
	aB = bs
	goto r
b:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = j
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	m.StepsLeft = c
	return 0
s:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	f = bA
	goto t
u:
	bC = m.G0
	aC = bC - 16
	m.G0 = aC
	g = b & 1
	q = aC
	goto v
w:
	if g == 0 {
		goto ao
	}
ap:
	bG = *(*int32)(unsafe.Add(a, _consts[54]))
	E = bG
	goto x
ao:
	bE = base.B2i32(b == 0)
	if b == 0 {
		k = g
		t = bE
		goto c
	}
	aD = b & 2
	if aD != 0 {
		k = g
		t = aD
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		k = g
		t = bF
		goto c
	}
	goto ap
y:
	aG = 0
	bI = m.G1
	if bI == 2 {
		goto aq
	}
	r = E
	Z = 42
	aH = aG
ar:
	bQ = m.G1
	if bQ == 2 {
		goto as
	}
	aI = aG
at:
	bX = m.G1
	if bX == 0 {
		goto au
	}
	s = aH
av:
	bY = m.G1
	aJ = 0
	if base.B2i32(bY == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aw
	}
	F = r
ax:
	b1 = m.G1
	if b1 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		h = g
		i = E
		j = 0
		goto b
	}
	H = ab
	goto z
aq:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	r = bN
	Z = bO
	aH = bP
	goto ar
az:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aK
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = s
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	ab = 0
	goto e
as:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aI = bW
	goto at
au:
	if r != 0 {
		s = 0
		goto av
	}
	ab = 1
	goto e
aw:
	aK = 0
	m.StepsLeft = c - 1
	bZ = Fn10859(m, r, Z, aK)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto az
	}
	F = bZ
	goto ax
ay:
	if F == 0 {
		G = s
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if aL == 0 {
		G = s
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if b2&15 == 7 {
		G = s
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(uint32(b3)>>20) & 1
f:
	ab = G
	goto e
A:
	cf = base.B2i32(H == 0)
	if H == 0 {
		k = g
		t = cf
		goto c
	}
	aM = 1
	if d == aM {
		e = aM
		goto a
	}
	aN = b - 1
	switch aN {
	case 0:
		goto aA
	default:
		I = aN
	case 2:
		e = d
		goto a
	}
g:
	aQ = base.B2i32(d != 3)
	if aQ == 0 {
		goto aB
	}
	ad = aQ
	ae = I
	goto B
aA:
	ac = 1
	if d&ac != 0 {
		e = ac
		goto a
	}
	cg = base.B2i32(d == 0)
	if d == 0 {
		I = cg
		goto g
	}
	aO = d & 2
	if aO != 0 {
		I = aO
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = base.B2i32(aP&31 == 10)
	if aP&31 == 10 {
		e = ac
		goto a
	}
	I = ch
	goto g
aB:
	e = b
	goto a
C:
	m.StepsLeft = c - 1
	cj = Fn7451(m, b, d)
	a = m.M
	c = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		h = ad
		i = ae
		j = aR
		goto b
	}
	af = cj
	goto D
E:
	J = t
	goto F
G:
	if J != 0 {
		n = k
		at = J
		goto o
	}
	aS = b & 3
	if aS != 0 {
		n = k
		at = aS
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = aT
	l = base.B2i32(aT&31 != 4)
	goto H
I:
	if l != 0 {
		P = ag
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, _consts[55]))
	K = cp
	goto J
K:
	aU = 0
	cr = m.G1
	if cr == 2 {
		goto aC
	}
	u = K
	ai = 42
	aV = aU
aD:
	cz = m.G1
	if cz == 2 {
		goto aE
	}
	aW = aU
aF:
	cG = m.G1
	if cG == 0 {
		goto aG
	}
	v = aV
aH:
	cH = m.G1
	aX = 0
	if base.B2i32(cH == aX)|base.B2i32(aW == aX) != 0 {
		goto aI
	}
	L = u
aJ:
	cK = m.G1
	if cK == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		h = K
		i = l
		j = 2
		goto b
	}
	O = ak
	goto L
aC:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	u = cw
	ai = cx
	aV = cy
	goto aD
aL:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aY
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = u
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = v
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	ak = 0
	goto h
aE:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aW = cF
	goto aF
aG:
	if u != 0 {
		v = 0
		goto aH
	}
	ak = 1
	goto h
aI:
	aY = 0
	m.StepsLeft = c - 1
	cI = Fn10859(m, u, ai, aY)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aL
	}
	L = cI
	goto aJ
aK:
	if L == 0 {
		N = v
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aZ == 0 {
		N = v
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cL&15 == 7 {
		N = v
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(L)))
	N = int32(uint32(cM)>>20) & 1
i:
	ak = N
	goto h
M:
	if O != 0 {
		a7 = O
		goto U
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = cY
	goto N
P:
	c0 = base.B2i32(P&31 != 15)
	if P&31 != 15 {
		U = c0
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = c1
	goto Q
R:
	a1 = 0
	c3 = m.G1
	if c3 == 2 {
		goto aM
	}
	w = Q
	am = 42
	a2 = a1
aN:
	db = m.G1
	if db == 2 {
		goto aO
	}
	a3 = a1
aP:
	di = m.G1
	if di == 0 {
		goto aQ
	}
	x = a2
aR:
	dj = m.G1
	a4 = 0
	if base.B2i32(dj == a4)|base.B2i32(a3 == a4) != 0 {
		goto aS
	}
	R = w
aT:
	dm = m.G1
	if dm == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dy = m.G1
	if dy == 1 {
		h = Q
		i = l
		j = 3
		goto b
	}
	T = ao
	goto S
aM:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	da = *(*int32)(unsafe.Add(a, uint32(al)+8))
	w = c8
	am = c9
	a2 = da
	goto aN
aV:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a5
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = x
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	ao = 0
	goto j
aO:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a3 = dh
	goto aP
aQ:
	if w != 0 {
		x = 0
		goto aR
	}
	ao = 1
	goto j
aS:
	a5 = 0
	m.StepsLeft = c - 1
	dk = Fn10859(m, w, am, a5)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aV
	}
	R = dk
	goto aT
aU:
	if R == 0 {
		S = x
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if a6 == 0 {
		S = x
		goto k
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if dn&15 == 7 {
		S = x
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	S = int32(uint32(do)>>20) & 1
k:
	ao = S
	goto j
T:
	dA = base.B2i32(T == 0)
	if T == 0 {
		U = dA
		goto n
	}
	dB = base.B2i32(d != 3)
	if d != 3 {
		ar = dB
		goto Z
	}
	e = b
	goto a
V:
	a8 = base.B2i32(d != 3)
	if a8 != 0 {
		ap = a8
		goto W
	}
	e = b
	goto a
X:
	m.StepsLeft = c - 1
	dE = Fn7429(m, b, d)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		h = ap
		i = l
		j = 4
		goto b
	}
	aq = dE
	goto Y
aa:
	m.StepsLeft = c - 1
	dI = Fn8657(m, b, d)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = ar
		i = l
		j = 5
		goto b
	}
	as = dI
	goto ab
ac:
	y = U
	o = b + 4
	goto d
ad:
	switch b {
	case 0:
		y = n
		o = 28510356
		goto d
	default:
	case 2:
		goto aW
	case 6:
		goto aX
	}
	if n != 0 {
		goto aY
	}
	a9 = 28511836
aZ:
	ba = a9
	goto ae
aX:
	y = n
	o = 28510352
	goto d
aW:
	y = n
	o = 28510348
	goto d
aY:
	a9 = 28510284
	goto aZ
af:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	V = dO
	goto ag
ah:
	bb = 0
	dQ = m.G1
	if dQ == 2 {
		goto a0
	}
	z = V
	av = 42
	bc = bb
a1:
	dY = m.G1
	if dY == 2 {
		goto a2
	}
	bd = bb
a3:
	d5 = m.G1
	if d5 == 0 {
		goto a4
	}
	A = bc
a5:
	d6 = m.G1
	be = 0
	if base.B2i32(d6 == be)|base.B2i32(bd == be) != 0 {
		goto a6
	}
	W = z
a7:
	d9 = m.G1
	if d9 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	el = m.G1
	if el == 1 {
		h = V
		i = o
		j = 6
		goto b
	}
	B = ax
	goto ai
a0:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(au)))
	dW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(au)+8))
	z = dV
	av = dW
	bc = dX
	goto a1
a9:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bf
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = A
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	ax = 0
	goto l
a2:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bd = d4
	goto a3
a4:
	if z != 0 {
		A = 0
		goto a5
	}
	ax = 1
	goto l
a6:
	bf = 0
	m.StepsLeft = c - 1
	d7 = Fn10859(m, z, av, bf)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a9
	}
	W = d7
	goto a7
a8:
	if W == 0 {
		X = A
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if bg == 0 {
		X = A
		goto m
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ea&15 == 7 {
		X = A
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(W)))
	X = int32(uint32(eb)>>20) & 1
m:
	ax = X
	goto l
aj:
	if d != 3 {
		bh = B
		goto p
	}
	en = base.B2i32(B == 0)
	if B == 0 {
		bh = en
		goto p
	}
	e = b
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	ay = bh
	goto ak
al:
	bi = 1
	m.StepsLeft = c - 1
	ep = Fn10868(m, b, 42, bi, q)
	a = m.M
	c = m.StepsLeft
	eq = m.G1
	if eq == bi {
		h = ay
		i = o
		j = 7
		goto b
	}
	bj = ep
	goto am
an:
	m.G0 = q + 16
	m.StepsLeft = c
	return e
}
func Fn4545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bk, bl, bm, bn, bo, G, bp, bq, br, bs, j, e, aD, x, bt int32
	var bu, bv, bw, bx, by, bz, h, bA, H, bB, aE, aF, bC, aG, bD, bE int32
	var I, y, bF, aH, bG, bH, J, bI, aI, bJ, bK, K, L, bL, bM, aJ int32
	var bN, aj, bO, aK, d, c, N, k, bP, bQ, O, bR, bS, bT, ak, bU int32
	var P, bV, aL, Q, bW, aM, bX, R, al, bY, am, bZ, b0, b1, b2, b3 int32
	var aN, b4, b5, an, aO, b6, b7, b8, b9, ca, cb, cc, aP, cd, l, aQ int32
	var ce, cf, cg, u, S, aR, ch, v, aS, ci, cj, ao, ap, ck, aT, aU int32
	var cl, cm, aV, cn, aW, aq, co, cp, cq, cr, cs, ct, cu, aX, cv, cw int32
	var cx, z, cy, T, cz, aY, U, cA, cB, V, cC, aZ, cD, cE, W, cF int32
	var a0, X, cG, cH, cI, ar, cJ, a1, n, A, cK, cL, g, Y, cM, cN int32
	var cO, as, cP, a2, at, f, cQ, au, cR, cS, cT, a3, Z, cU, a4, cV int32
	var av, aw, B, cW, aa, cX, cY, cZ, c0, c1, C, c2, c3, c4, c5, c6 int32
	var w, ab, a5, a6, a7, c7, c8, c9, da, db, dc, dd, ax, de, df, t int32
	var a8, D, ac, ad, dg, a9, dh, di, E, dj, ay, dk, az, ae, dl, dm int32
	var ba, af, bb, dn, aA, do, dp, aB, dq, bc, bd, be, dr, bf, bg, bh int32
	var ds, dt, du, dv, dw, dx, F, dy, dz, dA, bi, dB, bj, dC, aC, dD int32
	var ag, dE, i, dF, o, p, q, r, s, dG, dH, dI, dJ, dK, dL, ah int32
	var dM, dN, dO int32
	var dP, dQ float64
	ai = 0
	bk = m.G1
	if bk == 2 {
		goto s
	}
	j = l0
	e = l1
	aD = ai
	x = ai
t:
	bt = m.G1
	if bt == 2 {
		goto u
	}
	h = ai
v:
	bA = m.G1
	if bA != 0 {
		goto w
	}
	H = base.B2i32(e == 0)
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	I = H
	y = x
z:
	bF = m.G1
	aH = 0
	if base.B2i32(bF == aH)|base.B2i32(h == aH) != 0 {
		goto A
	}
	J = I
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	K = j
	L = e
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aj = K
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	d = aj
	c = L
	N = J
	k = y
f:
	bP = m.G1
	if bP == 0 {
		goto H
	}
	O = N
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	ak = O
K:
	bU = m.G1
	if bU != 0 {
		goto L
	}
	P = base.B2i32(ak == 0)
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	Q = P
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	al = Q
Q:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	T = al
S:
	cz = m.G1
	if cz == 0 {
		goto T
	}
	U = T
g:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	V = U
V:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
	W = V
X:
	cF = m.G1
	if W != 0 {
		goto Y
	}
	a0 = 1
Z:
	if a0 == 0 {
		n = d
		A = W
		goto d
	}
	X = W
i:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
	ar = d
ab:
	cJ = m.G1
	if cJ == 0 {
		goto ac
	}
	n = ar
	A = X
d:
	cK = m.G1
	if cK == 0 {
		goto ad
	}
	g = A
	Y = k
ae:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
	as = c
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	at = n
	f = as
ai:
	cQ = m.G1
	if cQ == 0 {
		goto aj
	}
	aw = at
	B = g
ak:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
	bj = aw
am:
	dC = m.G1
	if dC == 0 {
		goto an
	}
	aC = B
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
aq:
	ag = aC
h:
	dE = m.G1
	if dE == 0 {
		goto ar
	}
	i = ag
a:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	br = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = bp
	e = bs
	aD = bq
	x = br
	goto t
b:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = s
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = r
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	m.StepsLeft = b
	return 0
u:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto v
w:
	H = aD
	goto x
y:
	if H != 0 {
		d = j
		c = e
		N = H
		k = x
		goto f
	}
	aE = e & 3
	if aE != 0 {
		d = j
		c = e
		N = aE
		k = x
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = base.B2i32(aF&31 != 14)
	if aF&31 != 14 {
		d = j
		c = e
		N = bC
		k = x
		goto f
	}
	aG = 12
	bD = *(*int32)(unsafe.Add(a, uint32(e+aG)))
	bE = *(*int32)(unsafe.Add(a, uint32(j+aG)))
	I = bE
	y = bD
	goto z
A:
	m.StepsLeft = b - 1
	bG = Fn4521(m, I, y)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = j
		p = e
		q = I
		r = y
		s = 0
		goto b
	}
	J = bG
	goto B
C:
	if J != 0 {
		aI = 16
		bJ = *(*int32)(unsafe.Add(a, uint32(e+aI)))
		bK = *(*int32)(unsafe.Add(a, uint32(j+aI)))
		K = bK
		L = bJ
		goto D
	}
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b - 1
	bM = Fn4521(m, K, L)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bN = m.G1
	if bN == aJ {
		o = K
		p = L
		q = J
		r = y
		s = aJ
		goto b
	}
	aj = bM
	goto F
G:
	if aj != 0 {
		goto at
	}
	aK = 0
au:
	m.StepsLeft = b
	return aK
at:
	aK = 6
	goto au
H:
	bQ = *(*int32)(unsafe.Add(a, _consts[57]))
	O = bQ
	goto I
J:
	m.StepsLeft = b - 1
	bS = Fn7630(m, c, O)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = d
		p = c
		q = O
		r = k
		s = 2
		goto b
	}
	ak = bS
	goto K
L:
	P = ak
	goto M
N:
	if P != 0 {
		X = P
		goto i
	}
	aL = c & 1
	if aL != 0 {
		n = d
		A = aL
		goto d
	}
	Q = base.B2i32(c == 0)
	goto O
P:
	if Q != 0 {
		U = Q
		goto g
	}
	aM = c & 2
	if aM != 0 {
		U = aM
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bX&31 - 4
	switch R {
	case 0, 6, 11:
		n = d
		A = R
		goto d
	default:
		U = R
		goto g
	case 10:
	}
	al = R
	goto Q
R:
	am = 0
	bZ = m.G1
	if bZ == 2 {
		goto av
	}
	an = c
	aO = am
aw:
	b6 = m.G1
	if b6 == 2 {
		goto ax
	}
	aP = am
ay:
	cd = m.G1
	if cd == 0 {
		goto az
	}
	u = an
	S = aO
	aR = am
aA:
	ch = m.G1
	if ch == 0 {
		goto aB
	}
	ap = S
aC:
	ck = m.G1
	aT = 0
	if base.B2i32(ck == aT)|base.B2i32(aP == aT) != 0 {
		goto aD
	}
	aV = u
aE:
	cn = m.G1
	if cn != 0 {
		goto aF
	}
	aW = base.B2i32(aV != 0)
aG:
	aq = aW
j:
	co = m.G1
	if co == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cy = m.G1
	if cy == 1 {
		o = d
		p = c
		q = al
		r = k
		s = 3
		goto b
	}
	T = z
	goto S
av:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	an = b4
	aO = b5
	goto aw
aI:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = u
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ap
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	z = 0
	goto c
ax:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aP = cc
	goto ay
az:
	l = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if l&1 != 0 {
		goto k
	}
	aQ = l & 2
	if l == 0 {
		goto l
	}
	if aQ != 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	switch ce&31 - 4 {
	case 0:
		goto aJ
	default:
	case 6:
		goto k
	case 11:
		goto aK
	}
l:
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	u = l
	S = cg & 32
	aR = aQ
	goto aA
aK:
	cf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	z = base.B2i32(cf == 1)
	goto c
aJ:
	dP = *(*float64)(unsafe.Add(a, uint32(l+12)))
	z = base.F64_eq(dP, float64(0))
	goto c
k:
	z = base.B2i32(l == 1)
	goto c
aB:
	if S != 0 {
		ao = S
		goto m
	}
	v = 0
	if base.B2i32(aR == v) == base.B2i32(u == v) {
		aq = v
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	if aS == ci {
		ao = v
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, _consts[59]))
	if cj == aS {
		aq = v
		goto j
	}
	ao = v
m:
	ap = ao
	goto aC
aD:
	aU = 1
	m.StepsLeft = b - 1
	cl = Fn10866(m, u, aU)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aU {
		goto aI
	}
	aV = cl
	goto aE
aF:
	aW = ap
	goto aG
aH:
	z = aq
	goto c
T:
	aY = base.B2i32(T == 0)
	if T == 0 {
		X = aY
		goto i
	}
	n = d
	A = aY
	goto d
U:
	cB = *(*int32)(unsafe.Add(a, _consts[60]))
	V = cB
	goto V
W:
	aZ = 0
	m.StepsLeft = b - 1
	cD = Fn10868(m, c, V, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		o = d
		p = c
		q = V
		r = k
		s = 4
		goto b
	}
	W = cD
	goto X
Y:
	a0 = cF
	goto Z
aa:
	m.StepsLeft = b - 1
	cH = Fn4521(m, c, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		o = d
		p = c
		q = X
		r = k
		s = 5
		goto b
	}
	ar = cH
	goto ab
ac:
	if ar != 0 {
		goto aL
	}
	a1 = 0
aM:
	i = a1
	goto a
aL:
	a1 = 6
	goto aM
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = 0
	Y = cL
	goto ae
af:
	m.StepsLeft = b - 1
	cN = Fn4521(m, Y, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		o = n
		p = c
		q = g
		r = Y
		s = 6
		goto b
	}
	as = cN
	goto ag
ah:
	if as == 0 {
		i = g
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	at = a2 & 1
	f = a2
	goto ai
aj:
	if at != 0 {
		goto n
	}
	au = f & 2
	if f == 0 {
		goto o
	}
	if au != 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cR&31 - 4 {
	case 0:
		aC = g
		goto ao
	default:
	case 6:
		goto n
	case 11:
		goto aN
	}
o:
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cT&32 != 0 {
		av = au
		goto p
	}
	a3 = 0
	if base.B2i32(au == a3) == base.B2i32(f == a3) {
		i = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cU = *(*int32)(unsafe.Add(a, _consts[12]))
	if Z == cU {
		av = Z
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[59]))
	cV = base.B2i32(a4 == Z)
	if a4 == Z {
		i = 0
		goto a
	}
	av = cV
p:
	aw = av
	B = 0
	goto ak
aN:
	cS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cS == 1 {
		ag = g
		goto h
	}
	i = g
	goto a
n:
	if f == 1 {
		ag = g
		goto h
	}
	i = g
	goto a
al:
	aa = 0
	cX = m.G1
	if cX == 2 {
		goto aO
	}
	w = f
	ab = 1
	a5 = aa
	a6 = aa
	a7 = aa
aP:
	c7 = m.G1
	if c7 == 2 {
		goto aQ
	}
	ax = aa
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	D = a5
	ac = a6
	ad = a7
aT:
	dg = m.G1
	a9 = 0
	if base.B2i32(dg == a9)|base.B2i32(ax == a9) != 0 {
		goto aU
	}
	E = ac
aV:
	dj = m.G1
	if dj != 0 {
		goto aW
	}
	ay = base.B2i32(E == 0)
aX:
	dk = m.G1
	if dk == 0 {
		goto aY
	}
	bb = E
aZ:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ax == 1) != 0 {
		goto a0
	}
	aB = w
a1:
	dq = m.G1
	if dq != 0 {
		goto a2
	}
	if aB&-3 != 0 {
		goto a3
	}
	bc = 0
a4:
	bd = bc
a5:
	be = bd
a6:
	dr = m.G1
	if dr == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dB = m.G1
	if dB == 1 {
		o = aw
		p = f
		q = B
		r = Y
		s = 7
		goto b
	}
	bj = bi
	goto am
aO:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 20
	c1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	w = c2
	ab = c6
	a5 = c3
	a6 = c4
	a7 = c5
	goto aP
r:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(F))) = w
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bg
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	bi = 0
	goto q
aQ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ax = dd
	goto aR
aS:
	df = m.G0
	t = df - 32
	m.G0 = t
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 303130
	D = t
	ac = a8
	ad = t + 8
	goto aT
aU:
	m.StepsLeft = b - 1
	dh = Fn10867(m, ac, w, 140, ad)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bf = ac
		bg = ad
		bh = 0
		goto r
	}
	E = dh
	goto aV
aW:
	ay = ad
	goto aX
aY:
	if ay != 0 {
		af = E
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if az == 0 {
		af = az
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(az+8)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dl&15 != 1 {
		af = ae
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if dm != 3703 {
		af = ae
		goto e
	}
	if w == ab {
		goto a8
	}
	ba = 0
a9:
	be = ba
	goto a6
e:
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	bb = af
	goto aZ
a8:
	ba = 6
	goto a9
a0:
	aA = 1
	m.StepsLeft = b - 1
	do = Fn10868(m, w, 140, aA, D)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == aA {
		bf = bb
		bg = ay
		bh = aA
		goto r
	}
	aB = do
	goto a1
a2:
	bd = aB
	goto a5
a3:
	bc = 6
	goto a4
a7:
	m.G0 = D + 32
	bi = be
	goto q
an:
	if bj != 0 {
		ag = B
		goto h
	}
	i = B
	goto a
ap:
	dQ = *(*float64)(unsafe.Add(a, uint32(f+12)))
	if base.F64_ne(dQ, float64(0)) != 0 {
		i = aC
		goto a
	}
	goto aq
ar:
	m.StepsLeft = b
	return 6
as:
	m.StepsLeft = b
	return i
}
func Fn4580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, H, p, c, q, r, ak, al, am, I, J, s, an, g, K, t int32
	var ao, ap, aq, L, ar, N, O, P, d, u, v, as, at, au, Q, R int32
	var w, av, h, S, e, aw, ax, T, ay, x, U, y, az, V, aA, W int32
	var X, aB, z, Y, Z, f, A, B, aC, aD, aE, aa, ab, C, aF, i int32
	var ac, D, aG, aH, aI, ad, aJ, ae, af, ag, E, j, F, aK, aL, aM int32
	var ah, ai, G, aN, k, aO, aj, aP, l, n int32
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p != 46 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = 46
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + L
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = ar + L
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((P-58)&255) < 246 {
		l = N
		goto a
	}
	d = P
	u = O
	v = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((d-58)&255) <= 245 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(d)
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = au
	R = 0
o:
	w = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = av
	u = w
	v = R
	goto m
b:
	m.StepsLeft = b
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - 1
	n = o
	goto b
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = aP
	goto a
d:
	if e&223 != 69 {
		D = e
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(e)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax + T
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = ay + T
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch y - 43 {
	case 0, 2:
		goto p
	default:
		z = y
		Y = U
		Z = x
	}
q:
	if uint32((z-58)&255) < 246 {
		l = Z
		goto a
	}
	f = z
	A = Y
	B = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((f-58)&255) <= 245 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(f)
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = aE
	ab = 0
t:
	C = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	f = aF
	A = C
	B = ab
	goto r
k:
	if uint32((p-58)&255) < 246 {
		n = o
		goto b
	}
	c = p
	q = H
	r = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((c-58)&255) <= 245 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c)
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = am
	J = 0
w:
	s = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c = an
	q = s
	r = J
	goto u
f:
	if t&255 != 46 {
		e = t
		goto d
	}
	goto l
g:
	g = q - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 95 {
		g = g - 1
		goto x
	}
	t = K
	goto f
y:
	if r == 0 {
		t = c
		goto f
	}
	goto g
v:
	if c&255 != 95 {
		goto y
	}
	if r == 0 {
		I = q
		J = 1
		goto w
	}
	if l1 == 0 {
		goto g
	}
	n = o
	goto b
h:
	h = u - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 95 {
		h = h - 1
		goto z
	}
	e = S
	goto d
A:
	if l1 != 0 {
		goto c
	}
	goto h
B:
	if v == 0 {
		e = d
		goto d
	}
	goto h
n:
	if d&255 != 95 {
		goto B
	}
	if v != 0 {
		goto A
	}
	Q = u
	R = 1
	goto o
e:
	if D&255 != 47 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = 47
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + ad
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((ag-58)&255) < 246 {
		l = ae
		goto a
	}
	E = af
	j = ag
	F = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((j-58)&255) <= 245 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(j)
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = aM
	ai = 0
F:
	G = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	E = G
	j = aN
	F = ai
	goto D
p:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + V
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = aA + V
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = aB
	Y = X
	Z = W
	goto q
i:
	i = A - 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 95 {
		i = i - 1
		goto G
	}
	D = ac
	goto e
H:
	if B == 0 {
		D = f
		goto e
	}
	goto i
s:
	if f&255 != 95 {
		goto H
	}
	if B == 0 {
		aa = A
		ab = 1
		goto t
	}
	if l1 == 0 {
		goto i
	}
	goto c
C:
	m.StepsLeft = b
	return 1
j:
	k = E - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = 1
	if aO == 95 {
		k = k - aj
		goto I
	}
	n = aj
	goto b
J:
	if l1 != 0 {
		goto c
	}
	goto j
K:
	if F != 0 {
		goto j
	}
	m.StepsLeft = b
	return 1
E:
	if j&255 != 95 {
		goto K
	}
	if F != 0 {
		goto J
	}
	ah = E
	ai = 1
	goto F
}
func Fn4615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b5, b6, b7, b8, b9, k, ca, cb, cc, cd, ce, cf, cg, c, d int32
	var aO, K, aP, w, B, ch, ci, cj, ck, cl, cm, cn, h, co, cp, aQ int32
	var cq, L, e, cr, N, cs, aR, C, ct, cu, cv, cw, cx, O, cy, cz int32
	var cA, cB, P, aS, aT, aU, cC, cD, cE, cF, cG, cH, cI, aV, cJ, cK int32
	var an, aW, aX, aY, aZ, a0, cL, Q, cM, a1, R, a2, S, cN, a3, cO int32
	var a4, a5, a6, a7, a8, cP, ao, ap, cQ, a9, aq, cR, cS, cT, cU, cV int32
	var cW, cX, cY, T, cZ, c0, c1, c2, ba, c3, bb, U, c4, bc, D, V int32
	var c5, E, c6, c7, bd, c8, W, c9, da, X, be, bf, bg, ar, Y, db int32
	var dc, Z, dd, aa, de, bh, ab, df, as, x, bi, bj, bk, bl, at, bm int32
	var bn, bo, au, bp, bq, dg, F, av, br, bs, bt, bu, dh, bv, bw, bx int32
	var di, aw, by, y, bz, ax, ay, ac, ad, dj, dk, dl, l, dm, bA, bB int32
	var bC, bD, z, bE, bF, dn, bG, G, do, dp, ae, dq, af, dr, bH, ag int32
	var ds, az, A, bI, bJ, bK, bL, aA, bM, bN, bO, aB, bP, bQ, dt, H int32
	var aC, bR, du, ah, aD, aE, dv, dw, dx, aF, dy, bS, bT, aG, bU, bV int32
	var dz, bW, g, f, I, i, dA, dB, j, dC, bX, dD, dE, aH, dF, bY int32
	var dG, J, dH, ai, dI, bZ, aj, dJ, dK, aI, aJ, ak, aK, dL, dM, b0 int32
	var b1, dN, aL, aM, dO, dP, al, am, dQ, dR, dS, b2, b3, b4, dT, dU int32
	var aN, dV, dW, dX, n, o, p, q, r, s, t, dY, dZ, d0, d1, d2 int32
	var d3, u, d4, d5, d6 int32
	v = 0
	b5 = m.G1
	if b5 == 2 {
		goto n
	}
	c = l0
	d = l1
	aO = v
	K = v
	aP = v
	w = v
	B = v
o:
	ch = m.G1
	if ch == 2 {
		goto p
	}
	h = v
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	L = aO
	e = aP
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	N = L
u:
	cs = m.G1
	aR = 0
	if base.B2i32(cs == aR)|base.B2i32(h == aR) != 0 {
		goto v
	}
w:
	ba = N
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
	U = ba
z:
	c4 = m.G1
	if c4 == 0 {
		goto A
	}
	D = U
	V = K
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	E = V
D:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	W = D
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	bf = W
	bg = E
H:
	ar = bf
	Y = bg
g:
	db = m.G1
	if db == 0 {
		goto I
	}
	bs = ar
J:
	bt = bs
	bu = Y
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	bw = bt
	bx = bu
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	ax = bw
	ay = bx
	ac = w
	ad = B
O:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	l = ay
Q:
	dm = m.G1
	if dm == 0 {
		goto R
	}
	bB = ax
	bC = ac
S:
	bD = bB
	z = l
	bE = bC
	bF = ad
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	ah = bD
	aD = bE
	aE = bF
V:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	aF = ah
X:
	dy = m.G1
	if dy != 0 {
		goto Y
	}
	bS = base.B2i32(aF == 0)
Z:
	bT = aF
	aG = z
	bU = aD
	bV = bS
aa:
	dz = m.G1
	if dz != 0 {
		goto ab
	}
	bW = aG
ac:
	g = bW
	f = aG
	I = bU
	i = bV
b:
	dA = m.G1
	if dA == 0 {
		goto ad
	}
	J = I
ae:
	dH = m.G1
	if dH == 0 {
		goto af
	}
	ai = d
ag:
	dI = m.G1
	if dI == 0 {
		goto ah
	}
	ak = ai
	aK = f
ai:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
ak:
	b0 = ak
	b1 = aK
al:
	dN = m.G1
	if dN == 0 {
		goto am
	}
	aL = b0
	aM = b1
an:
	dO = m.G1
	if dO == 0 {
		goto ao
	}
	al = c
	am = aL
ap:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 5) != 0 {
		goto aq
	}
ar:
	dS = m.G1
	if dS == 0 {
		goto as
	}
	b2 = al
	b3 = am
	b4 = aM
at:
	dT = m.G1
	if dT == 0 {
		goto au
	}
	aN = b2
av:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
ax:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 28
	b9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = ca
	d = cg
	aO = cb
	K = cc
	aP = cd
	w = ce
	B = cf
	goto o
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = t
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 28
	m.StepsLeft = b
	return 0
p:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	h = cn
	goto q
r:
	cp = m.G0
	aQ = cp - 32
	m.G0 = aQ
	cq = *(*int32)(unsafe.Add(a, _consts[61]))
	L = cq
	e = aQ
	goto s
t:
	if L != 0 {
		ba = L
		goto x
	}
	N = e + 24
	goto u
v:
	C = 0
	ct = m.G1
	if ct == 2 {
		goto az
	}
	P = N
	aS = C
	aT = C
	aU = C
aA:
	cC = m.G1
	if cC == 2 {
		goto aB
	}
	aV = C
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	a1 = C
	R = aS
	a2 = aT
	S = aU
aE:
	cN = m.G1
	if cN == 0 {
		goto aF
	}
	ap = a2
aG:
	cQ = m.G1
	a9 = 0
	if base.B2i32(cQ == a9)|base.B2i32(aV == a9) != 0 {
		goto aH
	}
h:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
i:
	c2 = m.G1
	if c2 == 1 {
		n = c
		o = d
		p = N
		q = K
		r = w
		s = B
		t = 0
		goto a
	}
	goto w
az:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	cz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cy
	aS = cB
	aT = cz
	aU = cA
	goto aA
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	goto i
aB:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aV = cI
	goto aC
aD:
	cK = m.G0
	an = cK - 16
	m.G0 = an
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	if aX != 0 {
		Q = aX
		goto j
	}
	m.StepsLeft = b - 1
	aY = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		Q = aZ
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	Q = cL
j:
	cM = *(*int32)(unsafe.Add(a, uint32(aW+44)))
	a1 = base.B2i32(Q != cM)
	R = an
	a2 = Q
	S = aW
	goto aE
aF:
	if a1 == 0 {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if a5 != 0 {
		ao = a5
		goto k
	}
	m.StepsLeft = b - 1
	a6 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	if a8 == a7 {
		ao = a7
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	ao = cP
k:
	ap = ao
	goto aG
aK:
	a3 = S + 48
	cO = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cO + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	goto h
aH:
	aq = 0
	m.StepsLeft = b - 1
	Fn11471(m, ap, S, aq, aq, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	goto h
aI:
	m.G0 = R + 16
	goto i
y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bb
	U = base.B2i32(d == bb)
	goto z
A:
	if U != 0 {
		bt = U
		bu = K
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, _consts[64]))
	D = bc
	V = base.B2i32(bc == 0)
	goto B
C:
	if V != 0 {
		ar = D
		Y = V
		goto g
	}
	E = e + 28
	goto D
E:
	m.StepsLeft = b - 1
	c7 = Fn9417(m, D, d, E)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c8 = m.G1
	if c8 == bd {
		n = c
		o = d
		p = D
		q = E
		r = w
		s = B
		t = bd
		goto a
	}
	W = c7
	goto F
G:
	da = base.B2i32(W == 0)
	if W == 0 {
		ar = da
		Y = E
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = base.B2i32(0 <= X)
	if 0 <= X {
		bD = be
		z = X
		bE = w
		bF = B
		goto T
	}
	bf = be
	bg = X
	goto H
I:
	if d&3 == 0 {
		x = d
		goto c
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dc == 0 {
		goto aL
	}
	Z = d + 1
	if Z&3 == 0 {
		x = Z
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dd == 0 {
		F = Z
		goto d
	}
	aa = d + 2
	if aa&3 == 0 {
		x = aa
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if de == 0 {
		F = aa
		goto d
	}
	bh = 3
	ab = d + bh
	if ab&bh == 0 {
		x = ab
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if df == 0 {
		F = ab
		goto d
	}
	as = d + 4
	if as&3 != 0 {
		F = as
		goto d
	}
	x = as
c:
	bi = x - 5
	bj = x - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 4
	bl = bi + bk
	at = bj + bk
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = at
		goto aM
	}
	bo = bl
	au = at
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	bq = bo + bp
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dg != 0 {
		bo = bq
		au = au + bp
		goto aN
	}
	F = bq
d:
	av = F - d
aO:
	br = base.B2i32(uint32(av) <= 63)
	if uint32(av) <= 63 {
		bw = br
		bx = Y
		goto M
	}
	bs = br
	goto J
aL:
	av = 0
	goto aO
L:
	bv = -1
	g = bv
	f = bv
	I = w
	i = 0
	goto b
N:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	by = aw + 1
	if 256 < by {
		goto aP
	}
	y = by
aQ:
	bz = base.B2i32(y < 0)
	if y < 0 {
		bT = bz
		aG = y
		bU = aw
		bV = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = y
	ax = bz
	ay = y
	ac = aw
	ad = 0
	goto O
aP:
	y = -2
	goto aQ
P:
	m.StepsLeft = b - 1
	dk = Fn4602(m, 28498764, ac, d, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		n = c
		o = d
		p = ax
		q = ay
		r = ac
		s = ad
		t = 2
		goto a
	}
	l = dk
	goto Q
R:
	bA = base.B2i32(l < 0)
	if l < 0 {
		g = l
		f = l
		I = bA
		i = ad
		goto b
	}
	bB = l
	bC = bA
	goto S
U:
	bG = -1
	G = 0
	do = base.B2i32(c == G)
	if c == G {
		g = bG
		f = z
		I = do
		i = G
		goto b
	}
	if c&3 == 0 {
		A = c
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dp == 0 {
		goto aR
	}
	ae = c + 1
	if ae&3 == 0 {
		A = ae
		goto e
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dq == 0 {
		H = ae
		goto f
	}
	af = c + 2
	if af&3 == 0 {
		A = af
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dr == 0 {
		H = af
		goto f
	}
	bH = 3
	ag = c + bH
	if ag&bH == 0 {
		A = ag
		goto e
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ds == 0 {
		H = ag
		goto f
	}
	az = c + 4
	if az&3 != 0 {
		H = az
		goto f
	}
	A = az
e:
	bI = A - 5
	bJ = A - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 4
	bL = bI + bK
	aA = bJ + bK
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aA
		goto aS
	}
	bO = bL
	aB = aA
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = bO + bP
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dt != 0 {
		bO = bQ
		aB = aB + bP
		goto aT
	}
	H = bQ
f:
	aC = H - c
aU:
	bR = base.B2i32(63 < uint32(aC))
	if 63 < uint32(aC) {
		g = bG
		f = z
		I = bR
		i = G
		goto b
	}
	du = *(*int32)(unsafe.Add(a, _consts[64]))
	ah = du
	aD = bR
	aE = G
	goto V
aR:
	aC = 0
	goto aU
W:
	m.StepsLeft = b - 1
	dw = Fn9427(m, ah, c, z, 2194)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		n = c
		o = d
		p = ah
		q = z
		r = aD
		s = aE
		t = 3
		goto a
	}
	aF = dw
	goto X
Y:
	bS = aE
	goto Z
ab:
	bW = bT
	goto ac
ad:
	dB = *(*int32)(unsafe.Add(a, _consts[61]))
	if dB == 0 {
		goto aV
	}
aW:
	J = g + 3
	goto ae
aV:
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	dC = *(*int32)(unsafe.Add(a, uint32(j+184)))
	bX = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if dC != bX {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(j+188)))
	dE = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if dD != dE {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10086(m, j, bX)
	a = m.M
	b = m.StepsLeft
l:
	aH = j + 48
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	bY = dF - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bY
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bY
	dG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dG == 0 {
		goto aX
	}
aY:
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10068(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto aY
af:
	switch J {
	case 0:
		aL = d
		aM = f
		goto an
	case 1:
		b2 = c
		b3 = d
		b4 = f
		goto at
	default:
	}
	ai = base.B2i32(i == 0)
	goto ag
ah:
	if ai != 0 {
		b0 = ai
		b1 = f
		goto al
	}
	bZ = 0
	if f < bZ {
		aI = f
		aJ = bZ
		goto m
	}
	aj = f & 16777215
	dJ = *(*int32)(unsafe.Add(a, _consts[9]))
	if dJ <= aj {
		aI = aj
		aJ = 0
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[10])))
	aI = aj
	aJ = dK
m:
	ak = aJ
	aK = aI
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4603(m, c, ak)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		n = c
		o = ak
		p = g
		q = aK
		r = J
		s = i
		t = 4
		goto a
	}
	goto ak
am:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aL
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	al = e + 16
	am = dP
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5068(m, am, 25289901, al)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		n = al
		o = am
		p = g
		q = aM
		r = J
		s = i
		t = 5
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(e))) = 256
	dU = *(*int32)(unsafe.Add(a, _consts[63]))
	aN = dU
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5068(m, aN, 25360705, e)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		n = aN
		o = b3
		p = g
		q = b4
		r = J
		s = i
		t = 6
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5357(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cv, cw, cx, cy, cz, v, cA, cB, cC, cD, cE, cF, c, bh, T int32
	var bi, r, s, cG, cH, cI, cJ, cK, cL, cM, h, cN, cO, bj, U, d int32
	var cP, bk, V, bl, E, W, cQ, bm, aw, cR, bn, cS, cT, X, cU, cV int32
	var cW, cX, cY, Y, cZ, c0, c1, c2, t, w, F, bo, c3, c4, c5, c6 int32
	var c7, c8, c9, ax, da, x, db, dc, bp, bq, br, Z, aa, dd, ay, bs int32
	var de, bt, df, dg, dh, bu, di, bv, ab, ac, dj, dk, az, dl, bw, dm int32
	var dn, bx, by, bz, bA, do, dp, dq, dr, ds, dt, ad, du, dv, dw, bB int32
	var bC, dx, i, dy, bD, dz, dA, bE, aA, bF, dB, bG, aB, aC, bH, e int32
	var f, aD, dC, dD, aE, ae, dE, dF, dG, bI, dH, aF, bJ, aG, bK, aH int32
	var af, aI, dI, dJ, dK, G, H, I, J, dL, dM, dN, aJ, aK, aL, aM int32
	var dO, bL, dP, dQ, dR, dS, dT, dU, dV, bM, dW, dX, dY, dZ, d0, d1 int32
	var d2, bN, d3, d4, aN, d5, bO, bP, d6, d7, d8, d9, ea, eb, ec, bQ int32
	var ed, ee, ef, eg, eh, ei, ej, ag, K, ah, aO, ek, ai, el, aP, L int32
	var em, aQ, bR, en, eo, aR, bS, ep, eq, aS, bT, er, es, bU, aj, et int32
	var aT, aU, ak, aV, eu, ev, ew, y, z, g, N, O, ex, ey, aW, bV int32
	var ez, bW, eA, eB, aX, bX, eC, al, am, an, ao, eD, aY, eE, eF, eG int32
	var eH, eI, A, eJ, eK, eL, eM, eN, eO, aZ, a0, a1, ap, bY, bZ, eP int32
	var eQ, eR, eS, eT, eU, eV, b0, eW, eX, a2, b1, a3, a4, eY, b2, eZ int32
	var e0, b3, e1, e2, e3, e4, e5, e6, e7, B, e8, e9, fa, b4, fb, q int32
	var fc, aq, fd, P, fe, ar, ff, as, fg, at, fh, a5, C, b5, b6, b7 int32
	var b8, a6, b9, ca, cb, a7, cc, cd, fi, Q, ce, fj, au, R, S, fk int32
	var fl, fm, a8, fn, cf, a9, ba, fo, cg, bb, ch, ci, bc, cj, ck, cl int32
	var fp, cm, cn, bd, co, fq, fr, fs, ft, fu, fv, cp, fw, fx, av, be int32
	var fy, fz, fA, fB, fC, fD, fE, bf, fF, cq, fG, fH, bg, fI, cr, fJ int32
	var fK, cs, ct, fL, fM, fN, fO, fP, fQ, cu, fR, fS, fT, fU, fV, j int32
	var k, l, n, o, p, fW, fX, fY, fZ, f0, f1, D, f2, f3, f4 int32
	u = 0
	cv = m.G1
	if cv == 2 {
		goto m
	}
	c = l0
	bh = u
	T = u
	bi = u
	r = u
	s = u
n:
	cG = m.G1
	if cG == 2 {
		goto o
	}
	h = u
p:
	cN = m.G1
	if cN == 0 {
		goto q
	}
	U = bh
	d = bi
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	E = U
	W = T
t:
	cQ = m.G1
	if E != 0 {
		goto u
	}
	bm = 1
v:
	aw = 0
	cR = m.G1
	if base.B2i32(cR == aw)|base.B2i32(h == aw) != 0 {
		goto w
	}
	bn = aw
x:
	if bn != 0 {
		goto y
	}
z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	i = W
B:
	dy = m.G1
	if dy == 0 {
		goto C
	}
	e = E
	f = r
	aD = s
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	ae = aD
F:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	dG = m.G1
	if dG == 0 {
		y = c
		z = e
		g = i
		N = f
		O = ae
		goto b
	}
	bI = ae
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	aH = i
	af = f
	aI = bI
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	G = e
	H = aH
	I = af
	J = aI
e:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	aJ = G
	aK = H
	aL = I
	aM = J
R:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	ej = m.G1
	if ej == 0 {
		goto U
	}
	ag = aJ
	K = aK
	ah = aL
	aO = aM
V:
	ek = m.G1
	if ek == 0 {
		goto W
	}
	ak = c
	aV = K
X:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	ew = m.G1
	if ew == 0 {
		goto aa
	}
	y = ak
	z = ag
	g = aV
	N = ah
	O = aO
b:
	ex = m.G1
	if ex == 0 {
		goto ab
	}
	al = y
	am = z
	an = N
	ao = O
ac:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
	q = al
ae:
	fc = m.G1
	if fc != 0 {
		goto af
	}
	aq = base.B2i32(q == 0)
ag:
	fd = m.G1
	if fd == 0 {
		goto ah
	}
	au = q
	R = aq
	S = ao
ai:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
	a8 = au
ak:
	fn = m.G1
	if fn == 0 {
		bc = a8
		cj = R
		ck = g
		cl = S
		goto al
	}
	cf = a8
	a9 = R
	ba = S
am:
	fo = m.G1
	if fo == 0 {
		goto an
	}
	ch = cf
	ci = g
ao:
	bc = ch
	cj = a9
	ck = ci
	cl = ba
al:
	fp = m.G1
	if fp == 0 {
		goto ap
	}
	cm = bc
	cn = cj
	bd = ck
	co = cl
aq:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 9) != 0 {
		goto ar
	}
as:
	fV = m.G1
	if fV == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cA
	bh = cF
	T = cE
	bi = cB
	r = cC
	s = cD
	goto n
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = p
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 24
	m.StepsLeft = b
	return 0
o:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	h = cM
	goto p
q:
	cO = m.G0
	bj = cO - 48
	m.G0 = bj
	U = base.B2i32(c == 0)
	d = bj
	goto r
s:
	if U != 0 {
		G = U
		H = T
		I = r
		J = s
		goto e
	}
	bk = c & 3
	if bk != 0 {
		G = bk
		H = T
		I = r
		J = s
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = V & 2048
	if bl != 0 {
		G = bl
		H = V
		I = r
		J = s
		goto e
	}
	E = base.B2i32(V&16415 != 16389)
	W = V
	goto t
u:
	bm = cQ
	goto v
w:
	bn = bm
	goto x
y:
	m.StepsLeft = b - 1
	Fn9551(m, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = c
		k = E
		l = W
		n = r
		o = s
		p = 0
		goto a
	}
	goto z
A:
	X = 0
	cU = m.G1
	if cU == 2 {
		goto au
	}
	t = c
	w = 27752976
	F = X
	bo = X
av:
	c3 = m.G1
	if c3 == 2 {
		goto aw
	}
	ax = X
ax:
	da = m.G1
	if da != 0 {
		goto ay
	}
	x = base.B2i32(t == 0)
az:
	db = m.G1
	if db == 0 {
		goto aA
	}
	br = X
	Z = F
	aa = x
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
aD:
	de = m.G1
	bt = 0
	if base.B2i32(de == bt)|base.B2i32(ax == bt) != 0 {
		goto aE
	}
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
aH:
	dh = m.G1
	if dh == 0 {
		goto aI
	}
	ab = Z
	ac = aa
f:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
	az = w
aK:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ax == 1) != 0 {
		goto aL
	}
aM:
	dn = m.G1
	if dn == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = 1
	dx = m.G1
	if dx == bC {
		j = c
		k = E
		l = W
		n = r
		o = s
		p = bC
		goto a
	}
	i = bB
	goto B
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = cZ
	w = c0
	F = c2
	bo = c1
	goto av
h:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bA
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = by
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	bB = 0
	goto g
aw:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ax = c9
	goto ax
ay:
	x = bo
	goto az
aA:
	if x != 0 {
		ab = F
		ac = x
		goto f
	}
	if t&3 != 0 {
		ab = F
		ac = x
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if dc&31 != 12 {
		ab = F
		ac = x
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bq = bp & -2
	br = bq
	Z = bp
	aa = bq
	goto aB
aC:
	ay = br
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == ay {
		goto aH
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if bs != 0 {
		ay = bs
		goto aO
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5108(m, aa, w)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bx = w
		by = Z
		bz = aa
		bA = 0
		goto h
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bu = t + 20
	if Z&1 != 0 {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = di
aQ:
	bB = bv
	goto g
aP:
	bv = bu
	goto aQ
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	az = dk
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5109(m, t, az)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dm = m.G1
	if dm == bw {
		bx = az
		by = ab
		bz = ac
		bA = bw
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	dz = base.B2i32(bD == 0)
	if bD == 0 {
		aJ = dz
		aK = i
		aL = r
		aM = s
		goto R
	}
	dA = m.G0
	bE = 16
	aA = dA - bE
	m.G0 = aA
	m.StepsLeft = b - 1
	bF = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bF
	dB = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(dB+8)))
	m.G0 = aA + bE
	aB = i + 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 0 {
		goto aR
	}
	bH = bG
aS:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	e = aC
	f = bG
	aD = aB
	goto D
aR:
	bH = aC
	goto aS
E:
	if e != 0 {
		bI = aD
		goto I
	}
	dD = base.B2i32(f == 0)
	if f == 0 {
		y = c
		z = e
		g = i
		N = f
		O = dD
		goto b
	}
	aE = f & 3
	if aE != 0 {
		y = c
		z = e
		g = i
		N = f
		O = aE
		goto b
	}
	ae = aE
	goto F
G:
	m.StepsLeft = b - 1
	Fn5638(m, c, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = c
		k = e
		l = i
		n = f
		o = ae
		p = 2
		goto a
	}
	goto H
J:
	aF = base.B2i32(e == f)
	if e == f {
		y = c
		z = e
		g = i
		N = f
		O = aF
		goto b
	}
	bJ = i + 16
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[65]))
	if aG != 0 {
		ag = e
		K = aG
		ah = bK
		aO = aF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	aH = aG
	af = bK
	aI = aF
	goto K
L:
	m.StepsLeft = b - 1
	Fn5068(m, af, 25385636, d)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		j = c
		k = e
		l = aH
		n = af
		o = aI
		p = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5212(m, c)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		j = c
		k = G
		l = H
		n = I
		o = J
		p = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bL = 0
	dP = m.G1
	if dP == 2 {
		goto aT
	}
	bM = bL
aU:
	dW = m.G1
	if dW == 2 {
		goto aV
	}
	bN = bL
aW:
	d3 = m.G1
	if d3 == 0 {
		goto aX
	}
	aN = bM
aY:
	d5 = m.G1
	bO = 0
	if base.B2i32(d5 == bO)|base.B2i32(bN == bO) != 0 {
		goto aZ
	}
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
a2:
	ei = m.G1
	if ei == 1 {
		j = c
		k = aJ
		l = aK
		n = aL
		o = aM
		p = 5
		goto a
	}
	goto T
aT:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bM = dV
	goto aU
a3:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bP
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bQ
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aN
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bQ
	goto a2
aV:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bN = d2
	goto aW
aX:
	d4 = *(*int32)(unsafe.Add(a, _consts[65]))
	aN = d4
	goto aY
aZ:
	bP = 0
	m.StepsLeft = b - 1
	Fn5068(m, aN, 25167197, bP)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ai = 0
	el = m.G0
	aP = el - 16
	if 174 < uint32(K) {
		goto a4
	}
	L = K
a5:
	if L == 0 {
		aT = ai
		goto i
	}
	em = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(em) <= uint32(L) {
		aT = ai
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	bR = aQ + 20
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if en&1 == 0 {
		goto a6
	}
	aR = bR
a7:
	bS = int32(uint32(L) >> 9)
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ep) <= uint32(bS) {
		aj = ai
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(eq+bS<<2)))
	if aS == 0 {
		aj = ai
		goto j
	}
	bT = aS + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if er&1 == 0 {
		goto a8
	}
	bU = bT
a9:
	aj = bU + L&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aP + 12
	if aj == 0 {
		goto ba
	}
	et = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aT = et
i:
	aU = aT
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	ak = d + 16
	aV = aU
	goto X
a4:
	L = int32(uint32(K) >> 4)
	goto a5
a6:
	eo = *(*int32)(unsafe.Add(a, uint32(bR)))
	aR = eo
	goto a7
a8:
	es = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = es
	goto a9
ba:
	aU = 0
	goto bb
Y:
	m.StepsLeft = b - 1
	Fn5068(m, ah, 25385784, ak)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		j = ak
		k = ag
		l = aV
		n = ah
		o = aO
		p = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ey = m.G0
	aW = ey - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	bV = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bV
	ez = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	bW = Fn10839(m, ez)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto bc
	}
	aX = 0
bd:
	m.G0 = aW + 16
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	bX = g + 16
	*(*int32)(unsafe.Add(a, uint32(bX))) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eC
	al = d + 28
	am = d + 36
	an = aX
	ao = bX
	goto ac
bc:
	eA = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+32)))
	aX = eB
	goto bd
ad:
	aY = 0
	eE = m.G1
	if eE == 2 {
		goto be
	}
	aZ = 2656
	a0 = al
	a1 = 2657
	ap = am
	bY = aY
	bZ = aY
bf:
	eP = m.G1
	if eP == 2 {
		goto bg
	}
	b0 = aY
bh:
	eW = m.G1
	if eW == 0 {
		goto bi
	}
	a3 = bY
	a4 = bZ
bj:
	eY = m.G1
	b2 = 0
	if base.B2i32(eY == b2)|base.B2i32(b0 == b2) != 0 {
		goto bk
	}
	b3 = ap
bl:
	e1 = m.G1
	if e1 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		j = al
		k = am
		l = g
		n = an
		o = ao
		p = 7
		goto a
	}
	q = b4
	goto ae
be:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 24
	eI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	eK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aZ = eJ
	a0 = eK
	a1 = eL
	ap = eM
	bY = eO
	bZ = eN
	goto bf
bn:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a3
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	b4 = 0
	goto k
bg:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	b0 = eV
	goto bh
bi:
	eX = m.G0
	a2 = eX - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	b1 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b1
	a3 = b1
	a4 = a2
	goto bj
bk:
	m.StepsLeft = b - 1
	eZ = Fn5285(m, a3, aZ, a0, a1, ap)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bn
	}
	b3 = eZ
	goto bl
bm:
	m.G0 = a4 + 16
	b4 = b3
	goto k
af:
	aq = am
	goto ag
ah:
	if aq != 0 {
		cf = q
		a9 = aq
		ba = ao
		goto am
	}
	P = q + 9
	if P&3 == 0 {
		C = P
		goto c
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if fe == 0 {
		goto bo
	}
	ar = q + 10
	if ar&3 == 0 {
		C = ar
		goto c
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ff == 0 {
		Q = ar
		goto d
	}
	as = q + 11
	if as&3 == 0 {
		C = as
		goto c
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fg == 0 {
		Q = as
		goto d
	}
	at = q + 12
	if at&3 == 0 {
		C = at
		goto c
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if fh == 0 {
		Q = at
		goto d
	}
	a5 = q + 13
	if a5&3 != 0 {
		Q = a5
		goto d
	}
	C = a5
c:
	b5 = C - 5
	b6 = C - 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	b8 = b5 + b7
	a6 = b6 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ca = -2139062144
	if (16843008-b9|b9)&ca == ca {
		b5 = b8
		b6 = a6
		goto bp
	}
	cb = b8
	a7 = a6
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 1
	cd = cb + cc
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if fi != 0 {
		cb = cd
		a7 = a7 + cc
		goto bq
	}
	Q = cd
d:
	ce = Q - P
br:
	fj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	au = P
	R = ce
	S = fj
	goto ai
bo:
	ce = 0
	goto br
aj:
	m.StepsLeft = b - 1
	fl = Fn9554(m, au, R, S)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		j = au
		k = R
		l = g
		n = an
		o = S
		p = 8
		goto a
	}
	a8 = fl
	goto ak
an:
	cg = 2
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bb != 0 {
		cm = cg
		cn = a9
		bd = bb
		co = ba
		goto aq
	}
	ch = cg
	ci = bb
	goto ao
ap:
	m.G0 = d + 48
	m.StepsLeft = b
	return bc
ar:
	fr = m.G1
	if fr == 2 {
		goto bs
	}
	av = bd
	be = 25214848
bt:
	fy = m.G1
	if fy == 2 {
		goto bu
	}
	bf = 0
bv:
	fF = m.G1
	cq = 0
	if base.B2i32(fF == cq)|base.B2i32(bf == cq) != 0 {
		goto bw
	}
	bg = av
bx:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(bf == 1) != 0 {
		goto by
	}
bz:
	fK = m.G1
	if fK == 0 {
		goto bA
	}
bB:
	fU = m.G1
	if fU == 1 {
		j = cm
		k = cn
		l = bd
		n = an
		o = co
		p = 9
		goto a
	}
	goto as
bs:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(cp)))
	fx = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	av = fw
	be = fx
	goto bt
l:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ct
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cs
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = be
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	goto bB
bu:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bf = fE
	goto bv
bw:
	m.StepsLeft = b - 1
	fG = Fn5194(m, av, be)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		cs = av
		ct = 0
		goto l
	}
	bg = fG
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5242(m, bg)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fJ = m.G1
	if fJ == cr {
		cs = bg
		ct = cr
		goto l
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cM, cN, cO, cP, cQ, y, cR, cS, cT, cU, cV, c, d, bB, bC int32
	var ab, cW, cX, cY, cZ, c0, c1, c2, f, c3, c4, aT, s, g, c5, ac int32
	var ad, ae, c6, bD, aU, c7, bE, c8, c9, af, da, bF, bG, bH, aV, db int32
	var z, A, dc, bI, dd, de, bJ, df, aW, dg, B, dh, aX, di, dj, dk int32
	var dl, dm, C, dn, do, dp, dq, dr, ag, aY, aZ, a0, a1, ds, dt, du int32
	var dv, dw, dx, dy, dz, bK, bL, dA, dB, bM, dC, dD, dE, dF, dG, dH int32
	var dI, D, dJ, dK, dL, bN, dM, a2, dN, ah, dO, a3, dP, dQ, dR, dS int32
	var dT, bO, dU, dV, ai, bP, dW, dX, dY, dZ, d0, d1, d2, bQ, d3, bR int32
	var o, bS, d4, d5, d6, bT, d7, d8, a4, d9, bU, ea, eb, ec, ed, ee int32
	var ef, eg, bV, eh, ei, ej, bW, ek, bX, el, em, bY, aj, a5, p, en int32
	var ak, eo, ep, eq, er, es, al, et, eu, ev, ew, e, bZ, b0, E, ex int32
	var ey, ez, eA, eB, eC, eD, t, eE, eF, b1, b2, am, a6, eG, b3, a7 int32
	var eH, b4, eI, eJ, n, eK, an, eL, ao, b5, b6, F, a8, eM, eN, b7 int32
	var eO, G, eP, eQ, eR, ap, aq, eS, eT, eU, b8, q, u, v, w, eV int32
	var eW, eX, ar, eY, eZ, e0, b9, e1, H, I, J, K, L, e2, e3, e4 int32
	var e5, e6, e7, as, e8, e9, fa, ca, fb, a9, fc, at, au, ba, fd, av int32
	var fe, ff, fg, fh, fi, bb, fj, fk, fl, N, cb, cc, fm, fn, fo, fp int32
	var fq, fr, fs, O, ft, fu, cd, ce, r, cf, P, fv, fw, fx, cg, fy int32
	var fz, bc, fA, aw, fB, Q, fC, fD, ch, fE, ax, fF, ci, fG, ay, fH int32
	var fI, fJ, bd, fK, be, fL, fM, fN, az, aA, aB, fO, fP, fQ, fR, fS int32
	var fT, bf, fU, fV, fW, cj, fX, aC, fY, x, fZ, aD, f0, f1, f2, f3 int32
	var f4, R, f5, f6, f7, f8, f9, S, bg, ck, cl, aE, ga, gb, gc, gd int32
	var ge, gf, gg, aF, gh, gi, cm, aG, T, gj, U, gk, cn, co, gl, gm int32
	var bh, gn, aH, cp, gp, gq, aI, aJ, gr, gs, cq, gt, cr, aK, cs, ct int32
	var gu, cu, bi, bj, gv, gw, aL, gx, gy, gz, cv, cw, gA, bk, bl, bm int32
	var bn, gB, gC, gD, gE, gF, gG, V, gH, gI, gJ, cx, gK, aM, gL, cy int32
	var gM, cz, cA, bo, aN, aO, gN, aP, bp, bq, gO, gP, gQ, cB, gR, cC int32
	var gS, br, cD, gT, W, X, Y, gU, gV, gW, cE, bs, bt, gX, gY, gZ int32
	var aQ, aR, g0, g1, g2, g3, g4, g5, bu, g6, g7, g8, aS, bv, bw, g9 int32
	var ha, hb, hc, hd, he, hf, bx, hg, cF, hh, hi, by, hj, cG, hk, hl int32
	var cH, cI, hm, hn, ho, hp, hq, hr, bz, hs, ht, hu, hv, hw, bA, cJ int32
	var cK, cL, hx, hy, hz, h, i, j, k, l, hA, hB, hC, hD, hE, hF int32
	var Z, hG, hH, hI int32
	aa = 0
	cM = m.G1
	if cM == 2 {
		goto p
	}
	c = l0
	d = l1
	bB = aa
	bC = aa
	ab = aa
q:
	cW = m.G1
	if cW == 2 {
		goto r
	}
	f = aa
s:
	c3 = m.G1
	if c3 == 0 {
		goto t
	}
	s = bB
	g = bC
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	ad = s
	ae = ab
w:
	c6 = m.G1
	if ad != 0 {
		goto x
	}
	bD = 1
y:
	aU = 0
	c7 = m.G1
	if base.B2i32(c7 == aU)|base.B2i32(f == aU) != 0 {
		goto z
	}
	bE = aU
A:
	if bE != 0 {
		goto B
	}
C:
	c9 = m.G1
	if c9 != 0 {
		goto D
	}
	af = base.B2i32(d == 0)
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	z = af
	A = ae
G:
	dc = m.G1
	if A != 0 {
		goto H
	}
	bI = 1
I:
	if bI != 0 {
		goto J
	}
	B = A
K:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	a2 = d
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	ah = a2
O:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	bX = ah
Q:
	el = m.G1
	if el == 0 {
		goto R
	}
	bY = bX
S:
	aj = bY
	a5 = z
	p = B
T:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	a9 = aj
V:
	fc = m.G1
	if fc == 0 {
		goto W
	}
	au = a9
	ba = a5
X:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	aC = au
Z:
	fY = m.G1
	if fY != 0 {
		goto aa
	}
	x = g + 8
ab:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	aM = aC
ad:
	gL = m.G1
	if gL == 0 {
		goto ae
	}
	bo = aM
	aN = x
	aO = p
af:
	gN = m.G1
	if gN == 0 {
		goto ag
	}
	bq = bo
ah:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	cB = bq
al:
	gR = m.G1
	if gR == 0 {
		goto am
	}
	W = cB
	X = aN
	Y = aO
e:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	gW = m.G1
	if gW == 0 {
		goto ap
	}
	cE = W
	bs = X
	bt = Y
aq:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
	aQ = c
	aR = cE
as:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	hw = m.G1
	if hw == 0 {
		goto av
	}
	bA = aQ
	cJ = aR
	cK = bs
	cL = bt
aw:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	hz = m.G1
	if hz == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = cR
	d = cV
	bB = cS
	bC = cT
	ab = cU
	goto q
a:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = l
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = k
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 20
	m.StepsLeft = b
	return 0
r:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	f = c2
	goto s
t:
	c4 = m.G0
	aT = c4 - 160
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+156)) = d
	s = base.B2i32(c == 0)
	g = aT
	goto u
v:
	if s != 0 {
		W = d
		X = s
		Y = ab
		goto e
	}
	if c&3 != 0 {
		W = d
		X = s
		Y = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&2048 != 0 {
		W = d
		X = s
		Y = ac
		goto e
	}
	ad = base.B2i32(ac&16415 != 16389)
	ae = ac
	goto w
x:
	bD = c6
	goto y
z:
	bE = bD
	goto A
B:
	m.StepsLeft = b - 1
	Fn9551(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = c
		i = d
		j = ad
		k = ae
		l = 0
		goto a
	}
	goto C
D:
	af = ad
	goto E
F:
	if af != 0 {
		aV = af
		goto g
	}
	bF = d & 3
	if bF != 0 {
		aV = bF
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = base.B2i32(bG&31 == 5)
	if bG&31 == 5 {
		aj = d
		a5 = bH
		p = ae
		goto T
	}
	aV = bH
g:
	db = *(*int32)(unsafe.Add(a, _consts[66]))
	z = aV
	A = db
	goto G
H:
	bI = dc
	goto I
J:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 1) != 0 {
		goto aA
	}
	aW = A
aB:
	dg = m.G1
	if dg == 0 {
		goto aC
	}
aD:
	B = aW
	goto K
aA:
	m.StepsLeft = b - 1
	de = Fn9980(m, 25246577, 7)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	df = m.G1
	if df == bJ {
		h = c
		i = d
		j = z
		k = A
		l = bJ
		goto a
	}
	aW = de
	goto aB
aC:
	*(*int32)(unsafe.Add(a, _consts[66])) = aW
	goto aD
L:
	aX = 0
	di = m.G1
	if di == 2 {
		goto aE
	}
	ag = d
	aY = B
	aZ = aX
	a0 = aX
	a1 = d
aF:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	bK = aX
aH:
	if base.B2i32(ds == 0)|base.B2i32(bK == 0) != 0 {
		goto aI
	}
	bM = ag
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		h = c
		i = d
		j = z
		k = B
		l = 2
		goto a
	}
	a2 = bN
	goto M
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	do = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ag = dn
	aY = do
	aZ = dp
	a0 = dq
	a1 = dr
	goto aF
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bL
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a1
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	bN = 0
	goto h
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bK = dz
	goto aH
aI:
	bL = 0
	m.StepsLeft = b - 1
	dA = Fn10883(m, ag, aY, aZ, a0, a1, bL)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bM = dA
	goto aJ
aK:
	bN = bM
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2
	ah = g + 8
	goto O
P:
	a3 = 0
	dP = m.G1
	if dP == 2 {
		goto aM
	}
	ai = ah
	bP = a3
aN:
	dW = m.G1
	if dW == 2 {
		goto aO
	}
	bQ = a3
aP:
	d3 = m.G1
	if d3 == 0 {
		goto aQ
	}
	o = bP
	bS = a3
aR:
	d4 = m.G1
	if d4 == 0 {
		goto aS
	}
aT:
	d6 = m.G1
	bT = 0
	if base.B2i32(d6 == bT)|base.B2i32(bQ == bT) != 0 {
		goto aU
	}
	a4 = o
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
aX:
	bU = a4
aY:
	ea = m.G1
	if ea == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ek = m.G1
	if ek == 1 {
		h = c
		i = ah
		j = z
		k = B
		l = 3
		goto a
	}
	bX = bW
	goto Q
aM:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bO)))
	dV = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ai = dU
	bP = dV
	goto aN
a0:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ai
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = o
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bW = 0
	goto i
aO:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bQ = d2
	goto aP
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = bR
	bS = base.B2i32(bR == 0)
	goto aR
aS:
	if bS != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d5&31 == 5 {
		bU = o
		goto aY
	}
j:
	goto aT
aU:
	m.StepsLeft = b - 1
	d7 = Fn7654(m, o, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a0
	}
	a4 = d7
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4
	goto aX
aZ:
	bW = bU
	goto i
R:
	em = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = em
	goto S
U:
	ak = 0
	eo = m.G1
	if eo == 2 {
		goto a1
	}
	e = aj
	bZ = ak
	b0 = ak
	E = ak
a2:
	ex = m.G1
	if ex == 2 {
		goto a3
	}
	t = ak
a4:
	eE = m.G1
	if eE == 0 {
		goto a5
	}
	am = bZ
	a6 = b0
a6:
	eG = m.G1
	if am != 0 {
		goto a7
	}
	b3 = 1
a8:
	a7 = 0
	eH = m.G1
	if base.B2i32(eH == a7)|base.B2i32(t == a7) != 0 {
		goto a9
	}
	b4 = a7
ba:
	if b4 != 0 {
		goto bb
	}
	n = a6
bc:
	eK = m.G1
	if eK != 0 {
		goto bd
	}
	an = base.B2i32(n&-3 == 0)
be:
	eL = m.G1
	if eL == 0 {
		goto bf
	}
	F = an
	a8 = E
bg:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(t == 1) != 0 {
		goto bh
	}
	G = a8
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	ap = F
	aq = n
bk:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(t == 2) != 0 {
		goto bl
	}
	b8 = e
bm:
	q = b8
	u = ap
	v = aq
	w = G
c:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(t == 3) != 0 {
		goto bn
	}
	ar = q
bo:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(t == 4) != 0 {
		goto bp
	}
	b9 = ar
bq:
	e1 = m.G1
	if e1 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		h = c
		i = aj
		j = a5
		k = p
		l = 4
		goto a
	}
	a9 = ca
	goto V
a1:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e = et
	bZ = ew
	b0 = ev
	E = eu
	goto a2
b:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = L
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = K
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	ca = 0
	goto k
a3:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	t = eD
	goto a4
a5:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = 127
	b2 = int32(uint32(eF)>>22) & b1
	am = base.B2i32(b2 != b1)
	a6 = b2
	goto a6
a7:
	b3 = eG
	goto a8
a9:
	b4 = b3
	goto ba
bb:
	m.StepsLeft = b - 1
	eI = Fn4593(m, e)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		H = e
		I = am
		J = a6
		K = E
		L = 0
		goto b
	}
	n = eI
	goto bc
bd:
	an = am
	goto be
bf:
	if an != 0 {
		q = e
		u = an
		v = n
		w = E
		goto c
	}
	m.StepsLeft = b - 1
	ao = Fn4649(m)
	a = m.M
	b = m.StepsLeft
	if ao == n {
		q = e
		u = ao
		v = n
		w = E
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn4655(m)
	a = m.M
	b = m.StepsLeft
	b6 = base.B2i32(b5 == 0)
	if b5 == 0 {
		q = e
		u = ao
		v = n
		w = b6
		goto c
	}
	F = ao
	a8 = b6
	goto bg
bh:
	m.StepsLeft = b - 1
	eN = Fn9528(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eO = m.G1
	if eO == b7 {
		H = e
		I = F
		J = n
		K = a8
		L = b7
		goto b
	}
	G = eN
	goto bi
bj:
	if G != 0 {
		q = e
		u = F
		v = n
		w = G
		goto c
	}
	m.StepsLeft = b - 1
	eQ = Fn4600(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn4600(m, F)
	a = m.M
	b = m.StepsLeft
	ap = eR
	aq = eQ
	goto bk
bl:
	m.StepsLeft = b - 1
	eT = Fn9553(m, e, aq, ap)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		H = e
		I = ap
		J = aq
		K = G
		L = 2
		goto b
	}
	b8 = eT
	goto bm
bn:
	m.StepsLeft = b - 1
	eW = Fn5430(m, q)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		H = q
		I = u
		J = v
		K = w
		L = 3
		goto b
	}
	ar = eW
	goto bo
bp:
	m.StepsLeft = b - 1
	eZ = Fn9561(m, ar)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		H = ar
		I = u
		J = v
		K = w
		L = 4
		goto b
	}
	b9 = eZ
	goto bq
br:
	ca = b9
	goto k
W:
	at = g + 156
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = a9
	au = at
	ba = at
	goto X
Y:
	av = 0
	fe = m.G1
	if fe == 2 {
		goto bs
	}
	N = au
	cb = av
	cc = av
bt:
	fm = m.G1
	if fm == 2 {
		goto bu
	}
	O = av
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	r = cb
	cf = av
	P = cc
bx:
	fv = m.G1
	if fv == 0 {
		goto by
	}
bz:
	fx = m.G1
	cg = 0
	if base.B2i32(fx == cg)|base.B2i32(O == cg) != 0 {
		goto bA
	}
	bc = r
bB:
	fA = m.G1
	if fA == 0 {
		goto bC
	}
bD:
	aw = bc
bE:
	fB = m.G1
	if fB != 0 {
		goto bF
	}
	Q = P + 12
bG:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(O == 1) != 0 {
		goto bH
	}
	ax = aw
bI:
	fF = m.G1
	if fF == 0 {
		goto bJ
	}
	ay = ax
bK:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(O == 2) != 0 {
		goto bL
	}
bM:
	fJ = m.G1
	if fJ == 0 {
		goto bN
	}
	bd = ay
bO:
	fK = m.G1
	if fK == 0 {
		goto bP
	}
	be = bd
bQ:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(O == 3) != 0 {
		goto bR
	}
bS:
	fN = m.G1
	if fN == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fX = m.G1
	if fX == 1 {
		h = c
		i = au
		j = ba
		k = p
		l = 5
		goto a
	}
	aC = cj
	goto Z
bs:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	fk = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	N = fj
	cb = fk
	cc = fl
	goto bt
d:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aB
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = az
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = P
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cj = 0
	goto l
bu:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	O = fs
	goto bv
bw:
	fu = m.G0
	cd = fu - 16
	m.G0 = cd
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	r = ce
	cf = base.B2i32(ce == 0)
	P = cd
	goto bx
by:
	if cf != 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(r)))
	if fw&31 == 5 {
		aw = r
		goto bE
	}
m:
	goto bz
bA:
	m.StepsLeft = b - 1
	fy = Fn7654(m, r, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		az = N
		aA = r
		aB = 0
		goto d
	}
	bc = fy
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	goto bD
bF:
	Q = N
	goto bG
bH:
	m.StepsLeft = b - 1
	fD = Fn9612(m, aw, Q)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fE = m.G1
	if fE == ch {
		az = Q
		aA = aw
		aB = ch
		goto d
	}
	ax = fD
	goto bI
bJ:
	if ax != 0 {
		bd = ax
		goto bO
	}
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if fG != 0 {
		be = ci
		goto bQ
	}
	ay = ci
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5068(m, ay, 25258078, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		az = Q
		aA = ay
		aB = 2
		goto d
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.G0 = P + 16
	cj = bd
	goto l
bR:
	m.StepsLeft = b - 1
	Fn5068(m, be, 25221048, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		az = Q
		aA = be
		aB = 3
		goto d
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	x = ba
	goto ab
ac:
	aD = 0
	f0 = m.G1
	if f0 == 2 {
		goto bU
	}
	S = aC
	bg = x
	ck = aD
	cl = aD
	aE = aD
bV:
	ga = m.G1
	if ga == 2 {
		goto bW
	}
	aF = aD
bX:
	gh = m.G1
	if gh == 0 {
		goto bY
	}
	aG = ck
	T = cl
bZ:
	gj = m.G1
	if gj == 0 {
		goto b0
	}
	U = aG
b1:
	gk = m.G1
	cn = 0
	if base.B2i32(gk == cn)|base.B2i32(aF == cn) != 0 {
		goto b2
	}
	bh = S
b3:
	gn = m.G1
	if gn == 0 {
		aK = bh
		cs = U
		ct = aE
		goto b4
	}
	aH = bh
	cp = U
b5:
	gp = m.G1
	if gp == 0 {
		goto b6
	}
	aI = cp
	aJ = aE
b7:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aF == 1) != 0 {
		goto b8
	}
	cr = aH
b9:
	aK = cr
	cs = aI
	ct = aJ
b4:
	gu = m.G1
	if gu == 0 {
		goto ca
	}
	bi = cs
	bj = ct
cb:
	gv = m.G1
	if gv == 0 {
		goto cc
	}
	aL = bi
cd:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aF == 2) != 0 {
		goto ce
	}
	cv = aL
cf:
	cw = cv
cg:
	gA = m.G1
	if gA == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gK = m.G1
	if gK == 1 {
		h = c
		i = aC
		j = x
		k = p
		l = 6
		goto a
	}
	aM = cx
	goto ad
bU:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 20
	f4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	f6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = f5
	bg = f9
	ck = f6
	cl = f7
	aE = f8
	goto bV
f:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bn
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bm
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 20
	cx = 0
	goto n
bW:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	aF = gg
	goto bX
bY:
	gi = m.G0
	cm = gi - 16
	m.G0 = cm
	aG = 0
	T = cm
	goto bZ
b0:
	if aG != 0 {
		aH = S
		cp = aG
		goto b5
	}
	U = T + 12
	goto b1
b2:
	co = 1
	m.StepsLeft = b - 1
	gl = Fn12536(m, S, U, 28749460, 28749464, co)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == co {
		bk = S
		bl = U
		bm = aE
		bn = 0
		goto f
	}
	bh = gl
	goto b3
b6:
	gq = *(*int32)(unsafe.Add(a, _consts[67]))
	aI = T + 12
	aJ = gq
	goto b7
b8:
	m.StepsLeft = b - 1
	gs = Fn12563(m, aH, aI, 28749460, aJ)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gt = m.G1
	if gt == cq {
		bk = aH
		bl = aI
		bm = aJ
		bn = cq
		goto f
	}
	cr = gs
	goto b9
ca:
	cu = -1
	bi = cu
	bj = base.B2i32(aK != cu)
	goto cb
cc:
	if bj != 0 {
		gw = *(*int32)(unsafe.Add(a, _consts[68]))
		aL = gw
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 44
	cw = bi
	goto cg
ce:
	m.StepsLeft = b - 1
	gy = Fn12523(m, aK, aL, bg, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bk = aK
		bl = aL
		bm = bj
		bn = 2
		goto f
	}
	cv = gy
	goto cf
ch:
	m.G0 = T + 16
	cx = cw
	goto n
ae:
	cy = base.B2i32(aM == -1)
	if aM == -1 {
		cE = cy
		bs = x
		bt = p
		goto aq
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if gM&31 != 12 {
		bA = c
		cJ = cy
		cK = x
		cL = p
		goto aw
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = cz & -2
	bo = cA
	aN = cA
	aO = cz
	goto af
ag:
	aP = bo
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 27753064 {
		cB = aP
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	if bp != 0 {
		aP = bp
		goto ci
	}
	bq = bp
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5108(m, aN, 27753064)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		h = c
		i = bq
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cC = c + 20
	if aO&1 == 0 {
		goto cj
	}
	br = cC
ck:
	cD = 144
	base.MemoryCopy(m, br, g+8, cD)
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(br+cD))) = uint8(gT)
	m.G0 = g + 160
	m.StepsLeft = b
	return 2
cj:
	gS = *(*int32)(unsafe.Add(a, uint32(cC)))
	br = gS
	goto ck
an:
	m.StepsLeft = b - 1
	Fn5212(m, c)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		h = c
		i = W
		j = X
		k = Y
		l = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	gY = *(*int32)(unsafe.Add(a, _consts[30]))
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+156))
	aQ = gY
	aR = gZ
	goto as
at:
	g1 = m.G1
	if g1 == 2 {
		goto cl
	}
	aS = 25183020
	bv = aQ
	bw = aR
cm:
	g9 = m.G1
	if g9 == 2 {
		goto cn
	}
	bx = 0
co:
	hg = m.G1
	cF = 0
	if base.B2i32(hg == cF)|base.B2i32(bx == cF) != 0 {
		goto cp
	}
	by = aS
cq:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bx == 1) != 0 {
		goto cr
	}
cs:
	hl = m.G1
	if hl == 0 {
		goto ct
	}
cu:
	hv = m.G1
	if hv == 1 {
		h = aQ
		i = aR
		j = bs
		k = bt
		l = 9
		goto a
	}
	goto au
cl:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 12
	g5 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	aS = g6
	bv = g7
	bw = g8
	goto cm
o:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = cI
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cH
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bw
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 12
	goto cu
cn:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	bx = hf
	goto co
cp:
	m.StepsLeft = b - 1
	hh = Fn5204(m, aS, bv, bw)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		cH = aS
		cI = 0
		goto o
	}
	by = hh
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn5242(m, by)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hk = m.G1
	if hk == cG {
		cH = by
		cI = cG
		goto o
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5109(m, bA, 25187639)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		h = bA
		i = cJ
		j = cK
		k = cL
		l = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5665(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var aw, B, C, ax, D, E, i, h, F, G, ay, az, aA, j, k, H int32
	var aB, I, aC, aD, J, aE, K, l, L, n, N, aF, aG, O, o, P int32
	var p, Q, aH, aI, R, q, S, r, T, aJ, aK, U, s, V, t, W int32
	var aL, aM, X, u, Y, v, Z, aN, aO, aa, w, ab, c, ac, ad, aP int32
	var aQ, ae, x, af, d, ag, ah, aR, aS, ai, y, aj, e, ak, al, aT int32
	var aU, am, z, an, f, ao, ap, aV, aW, aq, A, ar, g, as, at, aX int32
	var aY, au, av, aZ, a0 int32
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1400))))
	if aw == 1 {
		B = l0 + 480
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		if C != 0 {
			ax = *(*int32)(unsafe.Add(a, uint32(l0+488)))
			D = l0 + 484
			E = l0 + 496
			i = ax
			h = C
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if i == 1 {
					F = h + 2000
					G = *(*int32)(unsafe.Add(a, uint32(F)))
					ay = *(*int32)(unsafe.Add(a, uint32(D)))
					*(*int32)(unsafe.Add(a, uint32(F))) = ay
					*(*int32)(unsafe.Add(a, uint32(D))) = h
					*(*int32)(unsafe.Add(a, uint32(B))) = G
					az = *(*int32)(unsafe.Add(a, uint32(E)))
					*(*int32)(unsafe.Add(a, uint32(E))) = az + 1
					aA = *(*int32)(unsafe.Add(a, uint32(l0+492)))
					j = G
					k = aA
				} else {
					j = h
					k = i - 1
				}
				if j != 0 {
					i = k
					h = j
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l0+488))) = k
		} else {
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0+1328)))
		if H != 0 {
			*(*int32)(unsafe.Add(a, uint32(H))) = 0
		} else {
		}
		aB = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+1400))) = uint8(aB)
		I = l0 + 16
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
		aD = aC & 65532
		*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(aD)
	} else {
	}
	J = l0 + 1340
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if aE == 0 {
	} else {
		K = 0
		*(*int32)(unsafe.Add(a, uint32(l0+88))) = K
		*(*int32)(unsafe.Add(a, uint32(J))) = K
		l = l0 + 80
		L = *(*int32)(unsafe.Add(a, uint32(l)))
		if L != l {
			n = L
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				N = n - 24
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
				aG = aF & 254
				*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aG)
				O = *(*int32)(unsafe.Add(a, uint32(n)))
				if O != l {
					n = O
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+176))) = 0
		o = l0 + 168
		P = *(*int32)(unsafe.Add(a, uint32(o)))
		if P != o {
			p = P
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Q = p - 24
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
				aI = aH & 254
				*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aI)
				R = *(*int32)(unsafe.Add(a, uint32(p)))
				if R != o {
					p = R
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+264))) = 0
		q = l0 + 256
		S = *(*int32)(unsafe.Add(a, uint32(q)))
		if S != q {
			r = S
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				T = r - 24
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
				aK = aJ & 254
				*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aK)
				U = *(*int32)(unsafe.Add(a, uint32(r)))
				if U != q {
					r = U
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 0
		s = l0 + 344
		V = *(*int32)(unsafe.Add(a, uint32(s)))
		if V != s {
			t = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				W = t - 24
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
				aM = aL & 254
				*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aM)
				X = *(*int32)(unsafe.Add(a, uint32(t)))
				if X != s {
					t = X
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+440))) = 0
		u = l0 + 432
		Y = *(*int32)(unsafe.Add(a, uint32(u)))
		if Y == u {
		} else {
			v = Y
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Z = v - 24
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
				aO = aN & 254
				*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aO)
				aa = *(*int32)(unsafe.Add(a, uint32(v)))
				if aa != u {
					v = aa
					continue
				}
				break
				break
			}
		}
	}
	w = l0 + 80
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab != w {
		c = ab
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ac = 0
			base.MemoryFill(m, c+1800, ac, int32(256))
			base.MemoryFill(m, c+264, ac, int32(1024))
			ad = c - 24
			aP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
			aQ = aP & 249
			*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aQ)
			ae = *(*int32)(unsafe.Add(a, uint32(c)))
			if ae != w {
				c = ae
				continue
			}
			break
			break
		}
	} else {
	}
	x = l0 + 168
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if af != x {
		d = af
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ag = 0
			base.MemoryFill(m, d+1800, ag, int32(256))
			base.MemoryFill(m, d+264, ag, int32(1024))
			ah = d - 24
			aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
			aS = aR & 249
			*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aS)
			ai = *(*int32)(unsafe.Add(a, uint32(d)))
			if ai != x {
				d = ai
				continue
			}
			break
			break
		}
	} else {
	}
	y = l0 + 256
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if aj != y {
		e = aj
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ak = 0
			base.MemoryFill(m, e+1800, ak, int32(256))
			base.MemoryFill(m, e+264, ak, int32(1024))
			al = e - 24
			aT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
			aU = aT & 249
			*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aU)
			am = *(*int32)(unsafe.Add(a, uint32(e)))
			if am != y {
				e = am
				continue
			}
			break
			break
		}
	} else {
	}
	z = l0 + 344
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if an != z {
		f = an
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ao = 0
			base.MemoryFill(m, f+1800, ao, int32(256))
			base.MemoryFill(m, f+264, ao, int32(1024))
			ap = f - 24
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
			aW = aV & 249
			*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aW)
			aq = *(*int32)(unsafe.Add(a, uint32(f)))
			if aq != z {
				f = aq
				continue
			}
			break
			break
		}
	} else {
	}
	A = l0 + 432
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if ar != A {
		g = ar
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			as = 0
			base.MemoryFill(m, g+1800, as, int32(256))
			base.MemoryFill(m, g+264, as, int32(1024))
			at = g - 24
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
			aY = aX & 249
			*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(aY)
			au = *(*int32)(unsafe.Add(a, uint32(g)))
			if au != A {
				g = au
				continue
			}
			break
			break
		}
	} else {
	}
	av = l0 + 16
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	a0 = aZ & 65532
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(a0)
	m.StepsLeft = b
	return
}
func Fn5879(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, a7, ax, a8, ay, X, k, l, n, o, p, q, r, cq int32
	var cr, cs, ct, cu, cv, cw, j, cx, cy, a9, L, f, cz, ba, E, cA int32
	var cB, cC, cD, cE, N, cF, cG, cH, cI, cJ, Y, bb, bc, bd, be, cK int32
	var cL, cM, cN, cO, cP, cQ, Z, cR, cS, bf, bg, bh, az, cT, cU, O int32
	var P, Q, aa, cV, bi, ab, cW, bj, cX, cY, R, cZ, bk, F, bl, c0 int32
	var bm, ac, c1, c2, bn, c3, G, c4, aA, c5, ad, c6, c7, aB, c8, c9 int32
	var bo, da, aC, aD, aE, aF, db, dc, dd, de, df, dg, S, dh, di, dj int32
	var bp, dk, h, dl, bq, ae, dm, aG, br, dn, af, aH, do, ag, aI, dp int32
	var dq, bs, dr, ds, dt, du, bt, dv, bu, dw, bv, aJ, dx, c, aK, bw int32
	var dy, bx, dz, ah, i, dA, ai, dB, dC, dD, dE, dF, T, dG, dH, dI int32
	var dJ, dK, aL, aj, by, aM, bz, dL, dM, dN, dO, dP, dQ, dR, aN, dS int32
	var bA, aO, aP, aQ, dT, bB, dU, dV, H, dW, bC, dX, dY, bD, aR, dZ int32
	var bE, d0, d1, bF, bG, bH, d2, d3, d4, d5, d6, d7, U, d8, d9, ea int32
	var bI, bJ, eb, ak, ec, ed, ee, aS, ef, bK, eg, eh, ei, ej, ek, aT int32
	var el, em, en, al, aU, bL, eo, ep, eq, er, es, et, eu, bM, ev, ew int32
	var aV, ex, bN, bO, ey, ez, bP, eA, eB, eC, eD, eE, eF, eG, aW, eH int32
	var eI, eJ, bQ, eK, am, eL, eM, eN, bR, eO, bS, an, ao, ap, aq, ar int32
	var as, at, bT, I, eP, eQ, eR, bU, eS, eT, eU, aX, au, bV, eV, bW int32
	var bX, aY, J, eW, av, eX, eY, eZ, e0, e1, V, e2, e3, e4, e5, e6 int32
	var aZ, aw, bY, a0, bZ, e7, e8, e9, fa, fb, fc, fd, a1, fe, b0, a2 int32
	var a3, a4, ff, b1, fg, fh, K, fi, b2, fj, fk, b3, a5, fl, b4, fm int32
	var fn, b5, b6, b7, fo, fp, fq, fr, fs, ft, W, fu, fv, fw, b8, fx int32
	var a6, fy, fz, fA, fB, fC, fD, s, t, u, v, w, x, y, z, A int32
	var B, C, D, fE, fF, fG, fH, fI, fJ, g, fK, fL, fM int32
	var fN, fO float64
	var fP int64
	_ = fz
	d = 0
	b9 = m.G1
	if b9 == 2 {
		goto l
	}
	a7 = l0
	ax = d
	a8 = d
	ay = d
	X = d
	k = d
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
m:
	cq = m.G1
	if cq == 2 {
		goto n
	}
	j = d
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	L = a7
	f = a8
q:
	cz = m.G1
	ba = 0
	if base.B2i32(cz == ba)|base.B2i32(j == ba) != 0 {
		goto r
	}
	h = ay
s:
	dl = m.G1
	if dl == 0 {
		goto t
	}
	c = L
	aK = ax
	bw = X
u:
	dy = m.G1
	if dy == 0 {
		goto v
	}
	ah = aK
	i = bw
w:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	ak = ah
y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aS = ak
A:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	am = aS
C:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
	bR = am
E:
	eO = m.G1
	if eO == 0 {
		goto F
	}
	bS = bR
	an = k
	ao = l
	ap = n
	aq = o
	ar = p
	as = q
	at = r
G:
	bT = c
	I = bS
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto I
	}
	aY = bT
	J = I
J:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(j == 5) != 0 {
		goto K
	}
	a6 = aY
L:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(j == 6) != 0 {
		goto M
	}
N:
	fB = m.G1
	if fB == 0 {
		goto O
	}
b:
	fD = m.G1
	if fD == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 48
	cd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	co = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = ce
	ax = cp
	a8 = cf
	ay = cg
	X = ch
	k = ci
	l = cj
	n = ck
	o = cl
	p = cm
	q = cn
	r = co
	goto m
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = D
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = C
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 48
	m.StepsLeft = b
	return 0
n:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	j = cw
	goto o
p:
	cy = m.G0
	a9 = cy + -64
	m.G0 = a9
	L = 0
	f = a9
	goto q
r:
	E = 0
	cA = m.G1
	if cA == 2 {
		goto Q
	}
	Y = E
	bb = E
	bc = E
	bd = E
	be = E
R:
	cK = m.G1
	if cK == 2 {
		goto S
	}
	Z = E
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	O = bb
	P = bc
	Q = bd
	aa = be
V:
	cV = m.G1
	if cV == 0 {
		goto W
	}
	ab = Y
X:
	cW = m.G1
	bj = 0
	if base.B2i32(cW == bj)|base.B2i32(Z == bj) != 0 {
		goto Y
	}
	R = O
Z:
	cZ = m.G1
	if cZ == 0 {
		goto aa
	}
	F = ab
	bl = R
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ac = bl
ad:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(Z == 1) != 0 {
		goto ae
	}
	G = ac
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	aA = P
ah:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(Z == 2) != 0 {
		goto ai
	}
	aB = F
aj:
	c8 = m.G1
	if c8 == 0 {
		goto ak
	}
al:
	bo = G
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		s = L
		t = ax
		u = ay
		v = X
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
	h = bp
	goto s
Q:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	cG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Y = cF
	bb = cJ
	bc = cG
	bd = cH
	be = cI
	goto R
c:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aa
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bp = 0
	goto d
S:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	Z = cQ
	goto T
U:
	cS = m.G0
	bf = cS - 16
	m.G0 = bf
	bg = Y + 17
	bh = 24
	if uint32(bh) < uint32(bg) {
		goto ao
	}
	az = bh
ap:
	m.StepsLeft = b - 1
	cT = Fn5787(m, az)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[12]))
	O = base.B2i32(cT == 0)
	P = az
	Q = bf
	aa = cU
	goto V
ao:
	az = bg
	goto ap
W:
	if O != 0 {
		F = Y
		bl = O
		goto ab
	}
	m.StepsLeft = b - 1
	bi = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bi
	ab = bi
	goto X
Y:
	m.StepsLeft = b - 1
	cX = Fn5633(m, ab, aa, 5, P)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		aC = ab
		aD = O
		aE = P
		aF = 0
		goto c
	}
	R = cX
	goto Z
aa:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(R+16))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bk
	bo = R
	goto am
ac:
	m.StepsLeft = b - 1
	bm = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bm
	ac = bm
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn5633(m, ac, aa, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c3 = m.G1
	if c3 == bn {
		aC = F
		aD = ac
		aE = P
		aF = bn
		goto c
	}
	G = c2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(G+20))) = F
	*(*int64)(unsafe.Add(a, uint32(G+12))) = 0
	aA = G + 16
	goto ah
ai:
	ad = 1
	m.StepsLeft = b - 1
	c6 = Fn5835(m, ad, F, ad, ad)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == ad {
		aC = F
		aD = G
		aE = aA
		aF = 2
		goto c
	}
	aB = c6
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(c9)
	goto al
an:
	m.G0 = Q + 16
	bp = bo
	goto d
t:
	bq = *(*int32)(unsafe.Add(a, _consts[61]))
	if bq == 0 {
		goto aq
	}
	af = bq
	aH = X
ar:
	if af != 0 {
		goto as
	}
at:
	ag = af
	aI = aH
e:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if dp == 1 {
		goto au
	}
av:
	if ag == 0 {
		goto aw
	}
	bt = ag + 328
ax:
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dv
ay:
	bv = aI
	aJ = bu
az:
	dx = *(*int32)(unsafe.Add(a, uint32(aJ+560)))
	c = aJ
	aK = base.B2i32(dx == 0)
	bw = bv
	goto u
aA:
	dw = *(*int32)(unsafe.Add(a, uint32(af+328)))
	bv = aH
	aJ = dw
	goto az
aq:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ae
	dm = base.B2i32(ae == 0)
	if ae == 0 {
		ag = L
		aI = dm
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	br = base.B2i32(aG == 0)
	if aG == 0 {
		ag = L
		aI = br
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	af = dn
	aH = br
	goto ar
as:
	do = *(*int32)(unsafe.Add(a, _consts[70]))
	if do == 0 {
		goto aA
	}
	goto at
au:
	dq = *(*int32)(unsafe.Add(a, _consts[62]))
	bs = dq + 616
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dr != 0 {
		bt = bs
		goto ax
	}
	goto av
aw:
	ds = *(*int32)(unsafe.Add(a, _consts[62]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+32)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+328)))
	bu = du
	goto ay
v:
	if aK != 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if bx == 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+712)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dz
	ah = f + 48
	i = bx
	goto w
x:
	ai = 0
	dB = m.G1
	if dB == 2 {
		goto aB
	}
	aL = 25399761
	aj = ah
	by = ai
	aM = ai
	bz = ai
aC:
	dL = m.G1
	if dL == 2 {
		goto aD
	}
	aN = ai
aE:
	dS = m.G1
	if dS == 0 {
		goto aF
	}
	aP = by
	aQ = bz
aG:
	dT = m.G1
	bB = 0
	if base.B2i32(dT == bB)|base.B2i32(aN == bB) != 0 {
		goto aH
	}
	H = aP
aI:
	dW = m.G1
	if dW == 0 {
		goto aJ
	}
	aR = aM
aK:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aN == 1) != 0 {
		goto aL
	}
aM:
	d1 = m.G1
	if d1 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = 1
	eb = m.G1
	if eb == bJ {
		s = c
		t = ah
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bJ
		goto a
	}
	ak = bI
	goto y
aB:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	dH = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aL = dG
	aj = dK
	by = dH
	aM = dI
	bz = dJ
	goto aC
g:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bH
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aQ
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	bI = 0
	goto f
aD:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aN = dR
	goto aE
aF:
	bA = m.G0
	aO = bA - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aj
	aP = bA
	aQ = aO
	goto aG
aH:
	m.StepsLeft = b - 1
	dU = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bF = aP
		bG = aM
		bH = 0
		goto g
	}
	H = dU
	goto aI
aJ:
	bC = H + 16
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if dX&32 != 0 {
		goto aO
	}
	bD = bC
aP:
	aR = bD
	goto aK
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dY
	goto aP
aL:
	m.StepsLeft = b - 1
	Fn9396(m, H, aR, aL, aj)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d0 = m.G1
	if d0 == bE {
		bF = H
		bG = aR
		bH = bE
		goto g
	}
	goto aM
aN:
	m.G0 = aQ + 16
	bI = H
	goto f
z:
	m.StepsLeft = b - 1
	ed = Fn9641(m, h, ak)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = c
		t = ak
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
	aS = ed
	goto A
B:
	bK = 0
	eg = m.G1
	if eg == 2 {
		goto aQ
	}
	al = 25401279
	aU = 120
	bL = bK
aR:
	eo = m.G1
	if eo == 2 {
		goto aS
	}
	bM = bK
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	aV = bL
aV:
	ex = m.G1
	bN = 0
	if base.B2i32(ex == bN)|base.B2i32(bM == bN) != 0 {
		goto aW
	}
	bP = al
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eK = m.G1
	if eK == 1 {
		s = c
		t = aS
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
	am = bQ
	goto C
aQ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aT)))
	em = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	al = el
	aU = em
	bL = en
	goto aR
aZ:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bO
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = al
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	bQ = 0
	goto h
aS:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bM = eu
	goto aT
aU:
	ew = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = ew
	goto aV
aW:
	bO = 0
	m.StepsLeft = b - 1
	ey = Fn9538(m, aV, al, aU, bO)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aZ
	}
	bP = ey
	goto aX
aY:
	bQ = bP
	goto h
D:
	m.StepsLeft = b - 1
	eM = Fn9641(m, h, am)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = c
		t = am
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
	bR = eM
	goto E
F:
	bS = 0
	an = c + 568
	ao = c + 588
	ap = f + 24
	aq = f + 32
	ar = c + 580
	as = c + 584
	at = c + 576
	goto G
I:
	eQ = *(*int32)(unsafe.Add(a, uint32(an)))
	eR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if eR == 0 {
		aX = I
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	eS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bU != eS {
		aX = I
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(at)))
	eU = base.I32_rem_u_s(eT+I, bU)
	aX = eU
i:
	au = eQ + aX*104
	bV = 16
	fN = *(*float64)(unsafe.Add(a, uint32(au+bV)))
	fO = *(*float64)(unsafe.Add(a, uint32(au+8)))
	fP = *(*int64)(unsafe.Add(a, uint32(au+92)))
	eV = *(*int32)(unsafe.Add(a, uint32(au+88)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	bW = f + bV
	*(*int64)(unsafe.Add(a, uint32(bW))) = fP
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_mul(fO, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = fN
	bX = I + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	aY = bW
	J = bX
	goto J
K:
	av = 0
	eX = m.G1
	if eX == 2 {
		goto a0
	}
	aZ = 25393718
	aw = f
	bY = av
	a0 = av
	bZ = av
a1:
	e7 = m.G1
	if e7 == 2 {
		goto a2
	}
	a1 = av
a3:
	fe = m.G1
	if fe == 0 {
		goto a4
	}
	a3 = bY
	a4 = bZ
a5:
	ff = m.G1
	b1 = 0
	if base.B2i32(ff == b1)|base.B2i32(a1 == b1) != 0 {
		goto a6
	}
	K = a3
a7:
	fi = m.G1
	if fi == 0 {
		goto a8
	}
	a5 = a0
a9:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(a1 == 1) != 0 {
		goto ba
	}
bb:
	fn = m.G1
	if fn == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fx = m.G1
	if fx == 1 {
		s = aY
		t = J
		u = h
		v = i
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = 5
		goto a
	}
	a6 = b8
	goto L
a0:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 20
	e1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(V)))
	e3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aZ = e2
	aw = e6
	bY = e3
	a0 = e4
	bZ = e5
	goto a1
k:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = b7
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a4
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	b8 = 0
	goto j
a2:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	a1 = fd
	goto a3
a4:
	b0 = m.G0
	a2 = b0 - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aw
	a3 = b0
	a4 = a2
	goto a5
a6:
	m.StepsLeft = b - 1
	fg = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		b5 = a3
		b6 = a0
		b7 = 0
		goto k
	}
	K = fg
	goto a7
a8:
	b2 = K + 16
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fj&32 != 0 {
		goto bd
	}
	b3 = b2
be:
	a5 = b3
	goto a9
bd:
	fk = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fk
	goto be
ba:
	m.StepsLeft = b - 1
	Fn9396(m, K, a5, aZ, aw)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fm = m.G1
	if fm == b4 {
		b5 = K
		b6 = a5
		b7 = b4
		goto k
	}
	goto bb
bc:
	m.G0 = a4 + 16
	b8 = K
	goto j
M:
	m.StepsLeft = b - 1
	fz = Fn9641(m, h, a6)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		s = a6
		t = J
		u = h
		v = i
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = 6
		goto a
	}
	goto N
O:
	fC = base.B2i32(J != i)
	if J != i {
		bT = fC
		I = J
		goto H
	}
	goto b
P:
	m.G0 = f - -64
	m.StepsLeft = b
	return h
}
func Fn5994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cv, cw, cx, cy, cz, l, cA, cB, cC, cD, cE, cF, cG, cH, c int32
	var s, x, be, aw, ax, bf, y, cI, cJ, cK, cL, cM, cN, cO, e, cP int32
	var cQ, bg, cR, U, E, cS, bh, cT, bi, cU, cV, ay, cW, d, cX, az int32
	var F, cY, V, cZ, bj, aA, bk, c0, bl, c1, bm, aB, bn, c2, bo, aC int32
	var aD, W, X, c3, Y, c4, c5, c6, c7, c8, G, c9, da, db, dc, dd int32
	var t, H, bp, bq, br, de, df, dg, dh, di, dj, dk, I, dl, dm, dn int32
	var do, bs, Z, n, aa, aE, dp, bt, dq, dr, o, ds, J, dt, du, bu int32
	var dv, dw, bv, aF, dx, dy, dz, ab, dA, dB, dC, ac, ad, ae, af, dD int32
	var dE, dF, dG, dH, dI, K, dJ, dK, dL, bw, bx, dM, by, aG, ag, L int32
	var u, dN, aH, bz, bA, aI, aJ, aK, dO, bB, bC, bD, bE, bF, bG, dP int32
	var bH, ah, aL, aM, aN, dQ, bI, dR, dS, dT, dU, dV, aO, dW, dX, dY int32
	var ai, aP, aQ, dZ, d0, d1, d2, d3, d4, d5, aR, d6, bJ, d7, d8, aS int32
	var d9, bK, ea, eb, bL, bM, ec, ed, ee, ef, eg, eh, aT, ei, ej, ek int32
	var el, em, aU, bN, p, v, en, eo, N, ep, bO, eq, er, es, aV, et int32
	var aj, eu, ak, ev, bP, ew, ex, bQ, ey, bR, al, am, ez, bS, eA, eB int32
	var eC, aW, eD, an, eE, O, eF, eG, bT, bU, bV, bW, aX, P, eH, ao int32
	var eI, eJ, eK, eL, eM, z, eN, eO, eP, eQ, eR, eS, A, ap, aq, bX int32
	var bY, bZ, eT, eU, eV, eW, eX, eY, eZ, aY, e0, e1, ar, b0, b1, e2 int32
	var e3, e4, as, Q, aZ, e5, b2, b3, e6, e7, q, e8, e9, b4, B, a0 int32
	var at, a1, fa, b5, b6, b7, b8, fb, b9, ca, cb, cc, cd, fc, ce, fd int32
	var fe, cf, cg, ch, ci, cj, ff, fg, fh, fi, fj, fk, C, fl, fm, fn int32
	var ck, fo, D, fp, fq, cl, a2, cm, fr, fs, au, ft, cn, fu, fv, fw int32
	var fx, fy, R, fz, fA, fB, fC, fD, a3, a4, a5, a6, co, fE, fF, fG int32
	var fH, fI, fJ, fK, cp, fL, fM, cq, a7, a8, cr, fN, fO, fP, cs, fQ int32
	var a9, fR, ct, fS, fT, fU, fV, fW, fX, fY, fZ, f0, S, f1, f2, f3 int32
	var f4, f5, T, ba, bb, bc, bd, f6, f7, f8, cu, av, f9, f, g, h int32
	var i, j, k, ga, gb, gc, gd, ge, gf, r, gg, gh, gi int32
	_ = fS
	w = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	c = l0
	s = l1
	x = l2
	be = w
	aw = w
	ax = w
	bf = w
	y = w
p:
	cI = m.G1
	if cI == 2 {
		goto q
	}
	e = w
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	U = be
	E = bf
t:
	cS = m.G1
	if U != 0 {
		goto u
	}
	bh = 1
v:
	if bh != 0 {
		goto w
	}
	d = x
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	az = U
	F = aw
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	aC = az
	aD = F
	W = ax
	X = y
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	by = W
D:
	aG = aC
	ag = aD
	L = X
	u = by
E:
	dN = m.G1
	if dN == 0 {
		goto F
	}
	bA = aG
	aI = ag
	aJ = u
	aK = L
G:
	dO = m.G1
	if dO == 0 {
		goto H
	}
	bC = bA
I:
	bD = bC
	bE = aI
	bF = aJ
	bG = aK
J:
	dP = m.G1
	if dP != 0 {
		goto K
	}
	bH = c
L:
	ah = bH
	aL = bE
	aM = bF
	aN = bG
M:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	em = m.G1
	if em == 0 {
		goto P
	}
	aU = ah
	bN = aL
	p = aM
	v = aN
Q:
	en = m.G1
	if en == 0 {
		goto R
	}
	N = bN
S:
	ep = m.G1
	if N != 0 {
		goto T
	}
	bO = 1
U:
	if bO != 0 {
		goto V
	}
	aj = N
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	ak = aU
Y:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
	bQ = ak
aa:
	ey = m.G1
	if ey == 0 {
		goto ab
	}
	al = bQ
	am = aj
ac:
	ez = m.G1
	if al != 0 {
		goto ad
	}
	bS = 1
ae:
	if bS != 0 {
		goto af
	}
	an = d
ag:
	eE = m.G1
	if eE == 0 {
		goto ah
	}
	aX = al
	P = am
ai:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	D = an
ak:
	fp = m.G1
	if fp == 0 {
		goto al
	}
	au = aX
am:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
ao:
	f5 = m.G1
	if f5 == 0 {
		av = D
		goto c
	}
	T = D
	ba = au
	bb = P
	bc = p
	bd = v
f:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	cu = T
aq:
	av = cu
c:
	f9 = m.G1
	if f9 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 32
	cz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cA
	s = cH
	x = cB
	be = cC
	aw = cD
	ax = cE
	bf = cF
	y = cG
	goto p
a:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = k
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = j
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 32
	m.StepsLeft = b
	return 0
q:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	e = cO
	goto r
s:
	cQ = m.G0
	bg = cQ - 16
	m.G0 = bg
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	U = base.B2i32(cR == x)
	E = bg
	goto t
u:
	bh = cS
	goto v
w:
	cT = m.G1
	bi = 0
	if base.B2i32(cT == bi)|base.B2i32(e == bi) != 0 {
		goto as
	}
	ay = x
at:
	cW = m.G1
	if cW == 0 {
		av = ay
		goto c
	}
	d = ay
	goto x
as:
	m.StepsLeft = b - 1
	cU = Fn7643(m, c, s, x)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		f = x
		g = U
		h = aw
		i = ax
		j = y
		k = 0
		goto a
	}
	ay = cU
	goto at
y:
	az = base.B2i32(c <= 0)
	F = 1
	goto z
A:
	if az == 0 {
		goto au
	}
	aB = 0
	bn = 2
	if aB <= c {
		aG = aB
		ag = F
		L = y
		u = bn
		goto E
	}
	bD = aB
	bE = F
	bF = bn
	bG = y
	goto J
g:
	aC = c - 1
	aD = base.B2i32(uint32(c) < 3)
	W = V
	X = bo
	goto B
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bo = c2
	goto g
au:
	V = *(*int32)(unsafe.Add(a, uint32(c<<2+s-4)))
	cZ = m.G0
	bj = 16
	aA = cZ - bj
	m.G0 = aA
	m.StepsLeft = b - 1
	bk = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bk
	c0 = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	bl = Fn10814(m, c0)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + bj
	c1 = base.B2i32(bl == 0)
	if bl == 0 {
		bA = c1
		aI = F
		aJ = V
		aK = y
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	if bm&32768 != 0 {
		goto av
	}
	bo = int32(uint32(bm)>>16) & 15
	goto g
C:
	Y = 0
	c4 = m.G1
	if c4 == 2 {
		goto aw
	}
	t = W
	H = X
	bp = Y
	bq = Y
	br = Y
ax:
	de = m.G1
	if de == 2 {
		goto ay
	}
	I = Y
az:
	dl = m.G1
	if dl == 0 {
		goto aA
	}
	Z = H
	n = bp
	aa = bq
	aE = br
aB:
	dp = m.G1
	bt = 0
	if base.B2i32(dp == bt)|base.B2i32(I == bt) != 0 {
		goto aC
	}
	o = Z
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	J = aa
aF:
	dt = m.G1
	if dt == 0 {
		goto aG
	}
aH:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(I == 1) != 0 {
		goto aI
	}
d:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	aF = n
aK:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(I == 2) != 0 {
		goto aL
	}
	ab = aF
aM:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(I == 3) != 0 {
		goto aN
	}
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = 1
	dM = m.G1
	if dM == bx {
		f = d
		g = aC
		h = aD
		i = W
		j = X
		k = bx
		goto a
	}
	by = bw
	goto D
aw:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	da = *(*int32)(unsafe.Add(a, uint32(G)+8))
	db = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	t = c9
	H = dd
	bp = da
	bq = db
	br = dc
	goto ax
b:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = af
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aE
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	bw = 0
	goto h
ay:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	I = dk
	goto az
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	dn = Fn7611(m, t)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if 4 < uint32(H) {
		goto i
	}
	if uint32(H) <= 2 {
		goto i
	}
	bs = H<<3 + 20
aQ:
	Z = bs
	n = do
	aa = dm&16384 | 8
	aE = dn
	goto aB
i:
	bs = 40
	goto aQ
aC:
	m.StepsLeft = b - 1
	dq = Fn5634(m, aE, aa, Z)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ac = Z
		ad = n
		ae = aa
		af = 0
		goto b
	}
	o = dq
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = n
	J = base.B2i32(n == 0)
	goto aF
aG:
	if J != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5638(m, o, n)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dv = m.G1
	if dv == bu {
		ac = o
		ad = n
		ae = J
		af = bu
		goto b
	}
	goto d
aJ:
	bv = o + 16
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	aF = bv
	goto aK
aL:
	m.StepsLeft = b - 1
	dy = Fn5989(m, o, t)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		ac = o
		ad = aF
		ae = J
		af = 2
		goto b
	}
	ab = dy
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn10709(m, ab, t)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		ac = o
		ad = ab
		ae = J
		af = 3
		goto b
	}
	goto aO
aP:
	bw = ab
	goto h
F:
	aH = base.B2i32(ag == 0)
	if ag == 0 {
		ah = aG
		aL = aH
		aM = u
		aN = L
		goto M
	}
	bz = base.B2i32(u != 2)
	if u != 2 {
		aU = bz
		bN = aH
		p = u
		v = L
		goto Q
	}
	T = d
	ba = bz
	bb = aH
	bc = u
	bd = L
	goto f
H:
	bB = base.B2i32(c == 1)
	if c == 1 {
		T = d
		ba = bB
		bb = aI
		bc = aJ
		bd = aK
		goto f
	}
	bC = bB
	goto I
K:
	bH = bD
	goto L
N:
	bI = 0
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	ai = ah
	aP = bI
	aQ = 1
aS:
	dZ = m.G1
	if dZ == 2 {
		goto aT
	}
	aR = bI
aU:
	d6 = m.G1
	bJ = 0
	if base.B2i32(d6 == bJ)|base.B2i32(aR == bJ) != 0 {
		goto aV
	}
	aS = ai
aW:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aR == 1) != 0 {
		goto aX
	}
aY:
	eb = m.G1
	if eb == 0 {
		goto aZ
	}
a0:
	el = m.G1
	if el == 1 {
		f = d
		g = ah
		h = aL
		i = aM
		j = aN
		k = 2
		goto a
	}
	goto O
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	dX = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ai = dW
	aP = dX
	aQ = dY
	goto aS
j:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bM
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aQ
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	goto a0
aT:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aR = d5
	goto aU
aV:
	m.StepsLeft = b - 1
	d7 = Fn10834(m, ai, aP, aQ)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bL = ai
		bM = 0
		goto j
	}
	aS = d7
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5242(m, aS)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ea = m.G1
	if ea == bK {
		bL = aS
		bM = bK
		goto j
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eo = *(*int32)(unsafe.Add(a, _consts[71]))
	N = eo
	goto S
T:
	bO = ep
	goto U
V:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto a1
	}
	aV = N
a2:
	et = m.G1
	if et == 0 {
		goto a3
	}
a4:
	aj = aV
	goto W
a1:
	m.StepsLeft = b - 1
	er = Fn9980(m, 25166811, 8)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = d
		g = aU
		h = N
		i = p
		j = v
		k = 3
		goto a
	}
	aV = er
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[71])) = aV
	goto a4
X:
	*(*int32)(unsafe.Add(a, _consts[72])) = aj
	ak = E + 8
	goto Y
Z:
	bP = 1
	m.StepsLeft = b - 1
	ew = Fn4484(m, p, 28506752, 0, bP, ak)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bP {
		f = d
		g = ak
		h = aj
		i = p
		j = v
		k = 4
		goto a
	}
	bQ = ew
	goto aa
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	al = bR & 1
	am = bR
	goto ac
ad:
	bS = ez
	goto ae
af:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 5) != 0 {
		goto a5
	}
	aW = d
a6:
	eD = m.G1
	if eD == 0 {
		av = aW
		goto c
	}
	an = aW
	goto ag
a5:
	m.StepsLeft = b - 1
	eB = Fn7643(m, c, s, d)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = d
		g = al
		h = am
		i = p
		j = v
		k = 5
		goto a
	}
	aW = eB
	goto a6
ah:
	O = am >> 1
	eF = base.B2i32(4 < uint32(O))
	if 4 < uint32(O) {
		bU = eF
		goto k
	}
	eG = base.B2i32(uint32(O) <= 2)
	if uint32(O) <= 2 {
		bU = eG
		goto k
	}
	bT = O << 3
	bV = bT
	bW = bT + 20
a7:
	aX = bV
	P = bW
	goto ai
k:
	bV = bU
	bW = 40
	goto a7
aj:
	ao = 0
	eI = m.G1
	if eI == 2 {
		goto a8
	}
	A = an
	ap = 8
	aq = P
	bX = ao
	bY = ao
	bZ = ao
a9:
	eT = m.G1
	if eT == 2 {
		goto ba
	}
	aY = ao
bb:
	e0 = m.G1
	if e0 == 0 {
		goto bc
	}
	as = bX
	Q = bY
	aZ = bZ
bd:
	e5 = m.G1
	b2 = 0
	if base.B2i32(e5 == b2)|base.B2i32(aY == b2) != 0 {
		goto be
	}
	q = aq
bf:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto bg
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if q&3 != 0 {
		a0 = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&31 != 26 {
		a0 = B
		goto e
	}
	if B&127002 == 53274 {
		a0 = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B & -131078
	b6 = B
	b7 = b4
	b8 = Q
bh:
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	b9 = b6
	ca = b7
	cb = b8
	cc = base.B2i32(fb&64 == 0)
bi:
	if cc != 0 {
		goto bj
	}
	cd = 1
bk:
	if cd != 0 {
		goto bl
	}
bm:
	fe = m.G1
	if fe == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fo = m.G1
	if fo == 1 {
		f = an
		g = aX
		h = P
		i = p
		j = v
		k = 6
		goto a
	}
	D = ck
	goto ak
a8:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 24
	eM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(z)))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = eN
	ap = eS
	aq = eO
	bX = eP
	bY = eQ
	bZ = eR
	goto a9
m:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = cj
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aZ
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 24
	ck = 0
	goto l
ba:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aY = eZ
	goto bb
bc:
	e1 = m.G0
	ar = e1 - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	b0 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b0
	b1 = 12
	e2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+b1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+328)))
	as = ar
	Q = e4
	aZ = ar + b1
	goto bd
be:
	b3 = 1
	m.StepsLeft = b - 1
	e6 = Fn5631(m, Q, A, ap, b3, aq, aZ)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == b3 {
		cf = A
		cg = ap
		ch = aq
		ci = Q
		cj = 0
		goto m
	}
	q = e6
	goto bf
bg:
	b9 = A
	ca = ap
	cb = Q
	cc = A
	goto bi
e:
	at = int32(uint32(b4-12) >> 2)
	a1 = 127
	fa = base.B2i32(uint32(at) < uint32(a1))
	if uint32(at) < uint32(a1) {
		goto bo
	}
	b5 = a1
bp:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = b5<<19 | 1610612736
	b6 = a0
	b7 = at
	b8 = fa
	goto bh
bo:
	b5 = at
	goto bp
bj:
	cd = e8
	goto bk
bl:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aY == 1) != 0 {
		goto bq
	}
br:
	goto bm
bq:
	m.StepsLeft = b - 1
	Fn5632(m, q)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fd = m.G1
	if fd == ce {
		cf = b9
		cg = ca
		ch = q
		ci = cb
		cj = ce
		goto m
	}
	goto br
bn:
	m.G0 = as + 16
	ck = q
	goto l
al:
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 2
	fq = m.G0
	cl = 16
	a2 = fq - cl
	m.G0 = a2
	m.StepsLeft = b - 1
	cm = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cm
	fr = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	fs = Fn10814(m, fr)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + cl
	au = base.B2i32(fs != 0)
	goto am
an:
	cn = 0
	fu = m.G1
	if fu == 2 {
		goto bs
	}
	a3 = D
	a4 = c
	a5 = s
	a6 = au
	co = cn
bt:
	fE = m.G1
	if fE == 2 {
		goto bu
	}
	cp = cn
bv:
	fL = m.G1
	if fL == 0 {
		goto bw
	}
	a9 = co
bx:
	fR = m.G1
	ct = 0
	if base.B2i32(fR == ct)|base.B2i32(cp == ct) != 0 {
		goto by
	}
bz:
	fU = m.G1
	if fU == 0 {
		goto bA
	}
n:
	f4 = m.G1
	if f4 == 1 {
		f = D
		g = au
		h = P
		i = p
		j = v
		k = 7
		goto a
	}
	goto ao
bs:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 20
	fy = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(R)))
	fA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(R)+16))
	a3 = fz
	a4 = fA
	a5 = fB
	a6 = fC
	co = fD
	goto bt
bB:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a9
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	goto n
bu:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cp = fK
	goto bv
bw:
	fM = m.G0
	cq = 16
	a7 = fM - cq
	m.G0 = a7
	m.StepsLeft = b - 1
	a8 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	cr = a8 + 8
	fN = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.StepsLeft = b - 1
	fO = Fn10815(m, fN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8+80))) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(fP+cq)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fQ | 2048
	a9 = a7
	goto bx
by:
	m.StepsLeft = b - 1
	fS = Fn11056(m, a3, 3281, a4, a5, a6)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bB
	}
	goto bz
bA:
	m.G0 = a9 + 16
	goto n
ap:
	m.StepsLeft = b - 1
	f7 = Fn7643(m, c, s, T)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = T
		g = ba
		h = bb
		i = bc
		j = bd
		k = 8
		goto a
	}
	cu = f7
	goto aq
ar:
	m.G0 = E + 16
	m.StepsLeft = b
	return av
}
func Fn6192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bx, by, bz, bA, bB, u, bC, bD, bE, bF, bG, aD, c, d, f int32
	var aE, bH, bI, bJ, bK, bL, bM, bN, h, bO, bP, aF, F, v, bQ, aG int32
	var W, G, bR, aH, X, bS, aI, bT, bU, H, bV, I, bW, bX, bY, aJ int32
	var bZ, aK, g, b0, b1, Y, aL, aM, b2, b3, Z, aN, aO, aa, b4, aP int32
	var aQ, ab, b5, ac, b6, b7, b8, b9, ca, J, cb, cc, cd, ce, q, ad int32
	var aR, aS, cf, cg, ch, ci, cj, ck, cl, aT, cm, cn, aU, ae, af, co int32
	var aV, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, K, cz, cA, cB, cC int32
	var r, i, cD, cE, aW, ag, aX, cF, cG, L, cH, aY, aZ, ah, cI, a0 int32
	var cJ, cK, cL, cM, cN, cO, cP, a1, cQ, cR, cS, cT, cU, cV, cW, a2 int32
	var cX, cY, N, cZ, a3, a4, c0, c1, a5, c2, c3, c4, c5, c6, c7, a6 int32
	var c8, c9, da, db, dc, a7, dd, e, de, a8, df, dg, a9, dh, w, di int32
	var ba, dj, ai, dk, dl, dm, dn, do, aj, dp, dq, dr, O, bb, bc, ds int32
	var dt, du, dv, dw, dx, dy, bd, dz, dA, be, ak, bf, dB, dC, bg, P int32
	var Q, R, dD, bh, dE, dF, x, dG, bi, dH, al, dI, dJ, dK, dL, dM int32
	var dN, am, dO, dP, dQ, bj, dR, o, dS, S, dT, bk, bl, an, s, dU int32
	var dV, dW, bm, bn, t, bo, dX, dY, dZ, p, d0, ao, bp, bq, ap, aq int32
	var T, d1, d2, y, z, A, d3, B, C, D, d4, d5, d6, ar, as, at int32
	var d7, au, d8, d9, ea, eb, ec, av, ed, ee, ef, U, aw, ax, eg, eh int32
	var ei, ej, ek, el, em, ay, en, br, eo, ep, az, eq, bs, er, es, bt int32
	var bu, et, eu, ev, ew, ex, ey, aA, ez, eA, eB, eC, eD, bv, V, bw int32
	var eE, eF, aB, eG, eH, eI, j, k, l, n, eJ, eK, eL, eM, eN, eO int32
	var E, eP, eQ, eR int32
	_ = cp
	aC = 0
	bx = m.G1
	if bx == 2 {
		goto l
	}
	aD = l0
	c = l1
	d = l2
	f = l3
	aE = aC
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	h = aC
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	F = aD
	v = aE
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	G = F
s:
	bR = m.G1
	if G != 0 {
		goto t
	}
	aH = 1
u:
	X = 0
	bS = m.G1
	if base.B2i32(bS == X)|base.B2i32(h == X) != 0 {
		goto v
	}
	aI = X
w:
	if aI != 0 {
		goto x
	}
y:
	bU = m.G1
	if bU != 0 {
		goto z
	}
	H = base.B2i32(f == 1)
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	I = H
C:
	bW = m.G1
	if bW|I != 0 {
		goto D
	}
	g = f >> 1
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	ab = I
G:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
I:
	r = ab
	i = g
b:
	cD = m.G1
	if cD == 0 {
		goto J
	}
	L = r
K:
	cH = m.G1
	if cH == 0 {
		goto L
	}
	ah = L
M:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	e = i
O:
	de = m.G1
	if de == 0 {
		goto P
	}
	w = ah
Q:
	di = m.G1
	if w != 0 {
		goto R
	}
	ba = 1
S:
	if ba == 0 {
		an = w
		s = d
		goto e
	}
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	o = d
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	bl = w
W:
	an = bl
	s = o
e:
	dU = m.G1
	if dU == 0 {
		goto X
	}
	bn = an
	t = s
	bo = e
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	bp = bn
	bq = bo
aa:
	ap = bp
	aq = t
	T = bq
ab:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
ad:
	y = ap
	z = aq
	A = T
c:
	d3 = m.G1
	if d3 == 0 {
		goto ae
	}
	B = y
	C = z
	D = A
d:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
ag:
	d6 = m.G1
	if d6 == 0 {
		goto ah
	}
	ar = B
	as = C
	at = D
ai:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 7) != 0 {
		goto aj
	}
ak:
	eD = m.G1
	if eD == 0 {
		goto al
	}
	bv = ar
	V = as
	bw = at
am:
	eE = m.G1
	if eE == 0 {
		goto an
	}
	aB = bv
ao:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	eI = m.G1
	if eI == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	aD = bC
	c = bG
	d = bD
	f = bE
	aE = bF
	goto m
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = n
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = v
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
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
	h = bN
	goto o
p:
	bP = m.G0
	aF = bP - 16
	m.G0 = aF
	F = base.B2i32(c == 0)
	v = aF
	goto q
r:
	if F != 0 {
		B = F
		C = d
		D = f
		goto d
	}
	aG = c & 3
	if aG != 0 {
		B = aG
		C = d
		D = f
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		B = W
		C = d
		D = f
		goto d
	}
	G = base.B2i32(W&16415 != 16389)
	goto s
t:
	aH = bR
	goto u
v:
	aI = aH
	goto w
x:
	m.StepsLeft = b - 1
	Fn9551(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = G
		k = d
		l = f
		n = 0
		goto a
	}
	goto y
z:
	H = G
	goto A
B:
	if H != 0 {
		r = H
		i = f
		goto b
	}
	I = base.B2i32(f&1 == 0)
	goto C
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 1) != 0 {
		goto as
	}
	aK = f
at:
	g = aK
	goto E
as:
	m.StepsLeft = b - 1
	bY = Fn7439(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bZ = m.G1
	if bZ == aJ {
		j = I
		k = d
		l = f
		n = aJ
		goto a
	}
	aK = bY
	goto at
F:
	b1 = base.B2i32(g <= 0)
	if g <= 0 {
		r = b1
		i = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&1015808 != 0 {
		r = Y
		i = g
		goto b
	}
	if Y&31 == 26 {
		Z = 12
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aM = 66584576
	if aL&aM != aM {
		goto au
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+16))))
	Z = b3
f:
	aN = Z - 20
	aO = 39
	if uint32(aN) < uint32(aO) {
		goto av
	}
	aa = aO
aw:
	b4 = base.B2i32(uint32(g) <= uint32(int32(uint32(aa)>>3)))
	if uint32(g) <= uint32(int32(uint32(aa)>>3)) {
		r = b4
		i = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(33554431 < uint32(aP))
	if 33554431 < uint32(aP) {
		r = aQ
		i = g
		goto b
	}
	ab = aQ
	goto G
au:
	Z = int32(uint32(aL)>>17)&508 + 12
	goto f
av:
	aa = aN
	goto aw
H:
	ac = 0
	b6 = m.G1
	if b6 == 2 {
		goto ax
	}
	q = c
	ad = g
	aR = ac
	aS = ac
ay:
	cf = m.G1
	if cf == 2 {
		goto az
	}
	aT = ac
aA:
	cm = m.G1
	if cm == 0 {
		goto aB
	}
	ae = aR
	af = aS
aC:
	co = m.G1
	aV = 0
	if base.B2i32(co == aV)|base.B2i32(aT == aV) != 0 {
		goto aD
	}
aE:
	cr = m.G1
	if cr == 0 {
		goto aF
	}
g:
	cC = m.G1
	if cC == 1 {
		j = ab
		k = d
		l = g
		n = 2
		goto a
	}
	goto I
ax:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	cc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = cb
	ad = cc
	aR = ce
	aS = cd
	goto ay
aG:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	goto g
az:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aT = cl
	goto aA
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if cn&16777216 != 0 {
		goto aH
	}
	aU = 27753824
aI:
	ae = q + 16
	af = aU
	goto aC
aH:
	aU = 27753712
	goto aI
aD:
	m.StepsLeft = b - 1
	cp = Fn9401(m, ae, af, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aG
	}
	goto aE
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cs | 32768
	goto g
J:
	cE = m.G0
	aW = 16
	ag = cE - aW
	m.G0 = ag
	m.StepsLeft = b - 1
	aX = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aX
	cF = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cG = Fn10815(m, cF)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aW
	L = base.B2i32(base.B2i32(cG != 0) == 0)
	goto K
L:
	if L != 0 {
		bn = L
		t = d
		bo = i
		goto Y
	}
	aY = *(*int32)(unsafe.Add(a, _consts[74]))
	aZ = base.B2i32(d != aY)
	if d != aY {
		ar = aZ
		as = d
		at = i
		goto ai
	}
	ah = aZ
	goto M
N:
	a0 = 0
	cJ = m.G1
	if cJ == 2 {
		goto aJ
	}
	a1 = a0
aK:
	cQ = m.G1
	if cQ == 2 {
		goto aL
	}
	a2 = a0
aM:
	cX = m.G1
	if cX == 0 {
		goto aN
	}
	N = a1
aO:
	cZ = m.G1
	a3 = 0
	if base.B2i32(cZ == a3)|base.B2i32(a2 == a3) != 0 {
		goto aP
	}
	a5 = N
aQ:
	c2 = m.G1
	if c2 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		j = ah
		k = d
		l = i
		n = 3
		goto a
	}
	e = a7
	goto O
aJ:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a1 = cP
	goto aK
aS:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = a4
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a6
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = N
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + a6
	a7 = 0
	goto h
aL:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a2 = cW
	goto aM
aN:
	cY = *(*int32)(unsafe.Add(a, _consts[75]))
	N = cY
	goto aO
aP:
	a4 = 0
	m.StepsLeft = b - 1
	c0 = Fn8085(m, N, a4)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aS
	}
	a5 = c0
	goto aQ
aR:
	a7 = a5
	goto h
P:
	a8 = e + 20
	df = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if df&1 == 0 {
		goto aT
	}
	a9 = a8
aU:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	w = base.B2i32(dh<<30>>31&6 == 0)
	goto Q
aT:
	dg = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dg
	goto aU
R:
	ba = di
	goto S
T:
	ai = 0
	dk = m.G1
	if dk == 2 {
		goto aV
	}
	O = e
	bb = ai
	bc = ai
aW:
	ds = m.G1
	if ds == 2 {
		goto aX
	}
	bd = ai
aY:
	dz = m.G1
	if dz == 0 {
		goto aZ
	}
	P = O
	Q = bb
	R = bc
a0:
	dD = m.G1
	bh = 0
	if base.B2i32(dD == bh)|base.B2i32(bd == bh) != 0 {
		goto a1
	}
	x = P
a2:
	dG = m.G1
	if dG == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		j = w
		k = d
		l = e
		n = 4
		goto a
	}
	o = bj
	goto U
aV:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	dq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	O = dp
	bb = dr
	bc = dq
	goto aW
a4:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(am))) = P
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = Q
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	bj = 0
	goto i
aX:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bd = dy
	goto aY
aZ:
	dA = m.G0
	be = 16
	ak = dA - be
	m.G0 = ak
	bf = O + 20
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(O+be))))
	if dB&1 == 0 {
		goto a5
	}
	bg = bf
a6:
	P = ak + 12
	Q = ak
	R = bg
	goto a0
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dC
	goto a6
a1:
	m.StepsLeft = b - 1
	dE = Fn8093(m, R, P)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a4
	}
	x = dE
	goto a2
a3:
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if dH&2 != 0 {
		goto a7
	}
	if bi != -1 {
		al = x
		goto j
	}
a8:
	al = x ^ -1
j:
	m.G0 = Q + 16
	bj = al
	goto i
a7:
	if x != bi {
		goto a8
	}
	al = x
	goto j
V:
	S = 3
	dT = base.B2i32(uint32(o+S) < uint32(S))
	if uint32(o+S) < uint32(S) {
		an = dT
		s = o
		goto e
	}
	bk = base.B2i32(o != 2)
	if o != 2 {
		bv = bk
		V = o
		bw = e
		goto am
	}
	bl = bk
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dV | 16384
	dW = base.B2i32(e == 0)
	if e == 0 {
		y = dW
		z = s
		A = e
		goto c
	}
	bm = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		ap = bm
		aq = s
		T = e
		goto ab
	}
	y = bm
	z = s
	A = e
	goto c
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dY & -16385
	dZ = *(*int32)(unsafe.Add(a, _consts[74]))
	if dZ == t {
		goto a9
	}
	p = t
ba:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	d0 = base.B2i32(p == 0)
	if p == 0 {
		y = d0
		z = t
		A = p
		goto c
	}
	ao = p & 3
	if ao != 0 {
		y = ao
		z = t
		A = p
		goto c
	}
	bp = ao
	bq = p
	goto aa
a9:
	p = 2
	goto ba
ac:
	m.StepsLeft = b - 1
	Fn5638(m, c, T)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = ap
		k = aq
		l = T
		n = 5
		goto a
	}
	goto ad
ae:
	m.G0 = v + 16
	m.StepsLeft = b
	return c
af:
	m.StepsLeft = b - 1
	Fn5212(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = B
		k = C
		l = D
		n = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	au = 0
	d8 = m.G1
	if d8 == 2 {
		goto bb
	}
	U = 1
	aw = au
	ax = au
bc:
	eg = m.G1
	if eg == 2 {
		goto bd
	}
	ay = au
be:
	en = m.G1
	br = 0
	if base.B2i32(en == br)|base.B2i32(ay == br) != 0 {
		goto bf
	}
	az = U
bg:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(ay == 1) != 0 {
		goto bh
	}
bi:
	es = m.G1
	if es == 0 {
		goto bj
	}
bk:
	eC = m.G1
	if eC == 1 {
		j = ar
		k = as
		l = at
		n = 7
		goto a
	}
	goto ak
bb:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(av)))
	ee = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(av)+8))
	U = ed
	aw = ee
	ax = ef
	goto bc
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bu
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	goto bk
bd:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ay = em
	goto be
bf:
	m.StepsLeft = b - 1
	eo = Fn10834(m, U, aw, ax)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bt = U
		bu = 0
		goto k
	}
	az = eo
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5242(m, az)
	a = m.M
	b = m.StepsLeft
	bs = 1
	er = m.G1
	if er == bs {
		bt = az
		bu = bs
		goto k
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = V ^ V>>31
	eF = *(*int32)(unsafe.Add(a, _consts[76]))
	aB = eF
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5068(m, aB, 25360488, v)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = aB
		k = V
		l = bw
		n = 8
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6219(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, bl, d, at int32
	var au, av, F, aw, r, bm, bn, bo, bp, bq, br, bs, k, bt, bu, ax int32
	var Z, ay, bv, az, G, aA, l, s, bw, H, f, t, u, bx, aB, I int32
	var by, aC, aD, aE, bz, bA, c, bB, aF, aG, aH, J, n, K, bC, aa int32
	var bD, bE, bF, bG, bH, L, bI, bJ, bK, bL, e, i, aI, aJ, bM, bN int32
	var bO, bP, bQ, bR, bS, aK, bT, ab, bU, ac, ad, o, bV, aL, bW, bX int32
	var ae, bY, bZ, b0, b1, b2, b3, b4, b5, b6, N, b7, b8, b9, aM, aN int32
	var ca, af, cb, aO, cc, cd, ce, cf, cg, O, ch, ci, cj, ck, ag, ah int32
	var P, aP, cl, cm, cn, co, cp, cq, cr, aQ, cs, ct, v, ai, aj, cu int32
	var aR, ak, cv, cw, aS, cx, cy, cz, cA, cB, cC, cD, Q, cE, cF, cG int32
	var aT, cH, aU, cI, R, p, aV, S, aW, cJ, aX, cK, cL, aY, T, U int32
	var V, W, cM, aZ, cN, cO, q, cP, cQ, al, a0, am, an, a1, a2, a3 int32
	var a4, a5, a6, X, ao, a7, cR, a8, w, Y, cS, ap, aq, cT, cU, ar int32
	var cV, a9, x, cW, y, z, A, B, C, D, E, cX, cY, cZ, c0, c1 int32
	var c2, j, c3, c4, c5 int32
	var as, c6, c7 int64
	g = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	d = l0
	at = g
	au = g
	av = g
	F = g
	aw = g
	r = g
l:
	bm = m.G1
	if bm == 2 {
		goto m
	}
	k = g
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	H = at
	f = au
	t = av
	u = aw
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	I = H
r:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(k == aC) != 0 {
		goto s
	}
	c = I
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	J = d
	n = t
	K = F
v:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	af = J
x:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	aU = af
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	p = aU
	aV = c
	S = n
	aW = K
B:
	cJ = m.G1
	if cJ == 0 {
		goto C
	}
	T = aV
	U = f
	V = aW
	W = r
D:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	q = T
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	a2 = p
	a3 = U
	a4 = S
	a5 = V
H:
	a6 = a2
	X = a3
	ao = a4
	a7 = a5
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = m.G1
	if cR == 0 {
		goto J
	}
	w = a6
	Y = a7
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	aq = Y
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 4) != 0 {
		goto N
	}
O:
	ar = aq
e:
	cV = m.G1
	if cV == 0 {
		goto P
	}
Q:
	x = q
b:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bf
	at = bl
	au = bg
	av = bh
	F = bi
	aw = bj
	r = bk
	goto l
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = E
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = D
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 28
	m.StepsLeft = b
	return 0
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	k = bs
	goto n
o:
	bu = m.G0
	ax = bu - 16
	m.G0 = ax
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z&31 != 26 {
		goto g
	}
	if Z&127002 == 53274 {
		goto g
	}
	if Z&131072 != 0 {
		goto S
	}
	ay = 1610612736
T:
	az = ay
U:
	l = az
	s = d + 4
c:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(l&67108864 == 0)
	f = l
	t = bw
	u = ax
	goto p
f:
	G = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch d {
	case 0:
		l = G
		s = 28510356
		goto c
	default:
	case 2:
		goto V
	case 6:
		goto W
	}
	if d&1 != 0 {
		goto X
	}
	aA = 28511836
Y:
	l = G
	s = aA
	goto c
g:
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	az = bv
	goto U
S:
	ay = 1879048193
	goto T
W:
	l = G
	s = 28510352
	goto c
V:
	l = G
	s = 28510348
	goto c
X:
	aA = 28510284
	goto Y
q:
	if H != 0 {
		p = d
		aV = H
		S = t
		aW = F
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aB
	I = aB
	goto r
s:
	aD = 0
	aE = 1
	m.StepsLeft = b - 1
	bz = Fn5630(m, I, t, 53274, aD, aE, 36)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == aE {
		y = d
		z = I
		A = f
		B = t
		C = F
		D = r
		E = aD
		goto a
	}
	c = bz
	goto t
u:
	if c != 0 {
		goto Z
	}
	aF = 0
aa:
	aG = d + 12
	if d != 0 {
		goto ab
	}
	aH = 0
ac:
	J = aH
	n = aF
	K = aG
	goto v
Z:
	aF = c + 12
	goto aa
ab:
	aH = aG
	goto ac
w:
	aa = 0
	bD = m.G1
	if bD == 2 {
		goto ad
	}
	e = n
	i = J
	aI = aa
	aJ = aa
ae:
	bM = m.G1
	if bM == 2 {
		goto af
	}
	aK = aa
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	ad = aI
	o = aJ
ai:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(aK == aL) != 0 {
		goto aj
	}
	ae = ad
ak:
	bY = m.G1
	if bY == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = 1
	ca = m.G1
	if ca == aN {
		y = J
		z = c
		A = f
		B = n
		C = K
		D = r
		E = aN
		goto a
	}
	af = aM
	goto x
ad:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e = bI
	i = bJ
	aI = bL
	aJ = bK
	goto ae
am:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ad
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aM = 0
	goto h
af:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aK = bS
	goto ag
ah:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 5 <= uint32(ab) {
		goto an
	}
	ac = 0
ao:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(e))) = as
	ad = ac
	o = int32(int64(ac) + int64(int32(12)<<(uint(ab)%32)))
	goto ai
an:
	bU = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[77])))
	ac = bU << 2
	goto ao
aj:
	m.StepsLeft = b - 1
	bW = Fn5807(m, o)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto am
	}
	ae = bW
	goto ak
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bZ
	c6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e))) = c7
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ae
	if o == 0 {
		goto i
	}
	if o == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	base.MemoryCopy(m, ae, b0, o)
i:
	aM = e
	goto h
y:
	aO = 0
	cc = m.G1
	if cc == 2 {
		goto ap
	}
	ag = n
	ah = 3085
	P = c
	aP = aO
aq:
	cl = m.G1
	if cl == 2 {
		goto ar
	}
	aQ = aO
as:
	cs = m.G1
	if cs == 0 {
		goto at
	}
	ai = ah
	aj = aP
au:
	cu = m.G1
	aR = 0
	if base.B2i32(cu == aR)|base.B2i32(aQ == aR) != 0 {
		goto av
	}
	aS = P
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cH = m.G1
	if cH == 1 {
		y = af
		z = c
		A = f
		B = n
		C = K
		D = r
		E = 2
		goto a
	}
	aU = aT
	goto z
ap:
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
	ag = ch
	ah = ci
	P = cj
	aP = ck
	goto aq
ay:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ak
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aj
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	aT = 0
	goto j
ar:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aQ = cr
	goto as
at:
	ct = m.G0
	v = ct - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ah
	ai = v + 8
	aj = v
	goto au
av:
	ak = 0
	m.StepsLeft = b - 1
	cv = Fn9437(m, ag, 4455, ak, ai, ak)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ay
	}
	aS = cv
	goto aw
ax:
	m.G0 = aj + 16
	aT = aS
	goto j
A:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&31 != 26 {
		goto d
	}
	if R&127002 == 53274 {
		goto d
	}
	if f&268435456 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R & -131078
	x = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	x = c
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = R | 131072
	x = c
	goto b
C:
	aX = f & 524287 * 20
	cK = *(*int32)(unsafe.Add(a, _consts[78]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cK+17))))
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aY
	T = cL<<2 + 12
	U = f & -1677721601
	V = aX
	W = aY
	goto D
E:
	aZ = 1
	m.StepsLeft = b - 1
	cN = Fn5630(m, W, S, 53274, U, aZ, T)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aZ {
		y = p
		z = T
		A = U
		B = S
		C = V
		D = W
		E = 3
		goto a
	}
	q = cN
	goto F
G:
	cQ = *(*int32)(unsafe.Add(a, _consts[78]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(V+cQ+16))))
	if al == 0 {
		x = q
		goto b
	}
	a0 = q + 12
	am = al << 2
	if am != 0 {
		goto aA
	}
	a1 = p
aB:
	a2 = a1
	a3 = a0
	a4 = al
	a5 = am
	goto H
aA:
	if p != 0 {
		goto aC
	}
	an = 0
aD:
	base.MemoryCopy(m, a0, an, am)
	a1 = an
	goto aB
aC:
	an = p + 12
	goto aD
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	w = a8
	Y = base.B2i32(a8 == 0)
	goto K
L:
	if Y != 0 {
		ar = Y
		goto e
	}
	ap = w & 3
	if ap != 0 {
		ar = ap
		goto e
	}
	aq = ap
	goto M
N:
	m.StepsLeft = b - 1
	Fn5638(m, q, w)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		y = w
		z = q
		A = X
		B = ao
		C = aq
		D = W
		E = 4
		goto a
	}
	goto O
P:
	a9 = ao - 1
	if a9 != 0 {
		a6 = w
		X = X + 4
		ao = a9
		a7 = ar
		goto I
	}
	goto Q
R:
	m.G0 = u + 16
	m.StepsLeft = b
	return x
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bX, bY, bZ, b0, b1, r, b2, b3, b4, b5, b6, b7, b8, e, d int32
	var c, g, aT, w, aU, b9, ca, cb, cc, cd, ce, cf, f, cg, ch, aV int32
	var L, h, ci, aW, cj, aX, al, ck, cl, cm, cn, co, aY, cp, cq, aZ int32
	var a0, cr, cs, ct, cu, cv, cw, cx, a1, cy, cz, am, a2, an, ao, cA int32
	var a3, cB, cC, cD, cE, cF, cG, cH, cI, a4, cJ, cK, cL, cM, cN, cO int32
	var N, cP, cQ, a5, O, cR, ap, cS, cT, aq, cU, ar, as, cV, a6, cW int32
	var s, A, cX, a7, cY, at, cZ, c0, c1, c2, c3, a8, c4, c5, a9, au int32
	var c6, c7, c8, c9, da, db, dc, ba, dd, de, av, df, bb, dg, dh, P int32
	var di, bc, dj, dk, aw, ax, dl, dm, dn, do, dp, dq, bd, dr, ds, dt int32
	var be, du, B, dv, dw, dx, dy, dz, dA, dB, bf, dC, dD, C, ay, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bg, dM, dN, dO, dP, bh, dQ, dR, dS int32
	var dT, dU, dV, bi, dW, dX, dY, dZ, D, d0, d1, d2, bj, bk, d3, d4 int32
	var Q, bl, bm, bn, bo, d5, R, S, az, aA, d6, d7, d8, aB, d9, t int32
	var u, aC, aD, ea, bp, eb, T, U, ec, V, ed, ee, ef, eg, eh, aE int32
	var ei, ej, ek, i, E, bq, el, em, en, eo, ep, eq, er, aF, es, x int32
	var et, eu, br, bs, bt, W, X, ev, aG, bu, ew, bv, ex, ey, ez, bw int32
	var eA, bx, by, Y, Z, eB, bz, eC, eD, bA, bB, bC, eE, eF, eG, eH int32
	var eI, eJ, aH, eK, eL, eM, bD, eN, aI, eO, aa, eP, eQ, ab, eR, F int32
	var eS, eT, eU, eV, eW, G, eX, eY, eZ, e0, j, H, bE, bF, e1, e2 int32
	var e3, e4, e5, e6, e7, aJ, e8, e9, aK, bG, aL, y, aM, fa, fb, bH int32
	var bI, bJ, ac, ad, fc, aN, bK, fd, bL, fe, ff, fg, bM, fh, bN, bO int32
	var ae, af, fi, bP, fj, fk, bQ, bR, bS, fl, fm, fn, fo, fp, fq, I int32
	var fr, fs, ft, bT, fu, aO, fv, fw, ag, ah, fx, fy, fz, aP, fA, aQ int32
	var z, fB, bU, aR, bV, aS, fC, fD, fE, ai, fF, k, l, n, o, p int32
	var q, fG, fH, fI, fJ, fK, fL, v, fM, fN, fO int32
	var fP, fQ, J, fR, aj, fS, ak, bW int64
	_ = dM
	K = 0
	bX = m.G1
	if bX == 2 {
		goto p
	}
	e = l0
	d = l1
	c = l2
	g = l3
	aT = K
	w = K
	aU = K
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	f = K
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	L = aT
	h = aU
u:
	ci = m.G1
	if L != 0 {
		goto v
	}
	aW = 1
w:
	if aW == 0 {
		ai = d
		goto b
	}
	cj = m.G1
	aX = 0
	if base.B2i32(cj == aX)|base.B2i32(f == aX) != 0 {
		goto x
	}
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	N = L
A:
	cP = m.G1
	if cP == 0 {
		goto B
	}
	O = N
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	aq = w
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
G:
	ar = O
	as = aq
e:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	s = ar
	A = as
I:
	cX = m.G1
	if A != 0 {
		goto J
	}
	a7 = 1
K:
	if a7 != 0 {
		goto L
	}
	D = A
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
	R = e
	S = d
	az = g
	aA = s
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	aB = S
S:
	d9 = m.G1
	if d9 == 0 {
		ai = aB
		goto b
	}
	t = R
	u = aB
	aC = az
	aD = aA
f:
	ea = m.G1
	if ea == 0 {
		goto T
	}
	T = aC
	U = aD
U:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	aI = U
W:
	eO = m.G1
	if eO != 0 {
		goto X
	}
	aa = base.B2i32(aI == 0)
Y:
	eP = m.G1
	if eP == 0 {
		goto Z
	}
	ab = T
aa:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	aO = ab
ac:
	fv = m.G1
	if fv == 0 {
		goto ad
	}
	ag = t
	ah = u
ae:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	aP = ah
ag:
	fA = m.G1
	if fA == 0 {
		ai = aP
		goto b
	}
	aQ = ag
	z = aP
g:
	fB = m.G1
	if fB == 0 {
		goto ah
	}
ai:
	ai = z
b:
	fF = m.G1
	if fF == 0 {
		goto aj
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
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = b2
	d = b8
	c = b3
	g = b4
	aT = b5
	w = b6
	aU = b7
	goto q
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = h
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 28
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
	f = cf
	goto s
t:
	ch = m.G0
	aV = ch - 16
	m.G0 = aV
	L = base.B2i32(d <= 0)
	h = aV
	goto u
v:
	aW = ci
	goto w
x:
	al = 0
	ck = m.G1
	if ck == 2 {
		goto ak
	}
	aZ = al
	a0 = al
al:
	cr = m.G1
	if cr == 2 {
		goto am
	}
	a1 = al
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	an = aZ
	ao = a0
ap:
	cA = m.G1
	a3 = 0
	if base.B2i32(cA == a3)|base.B2i32(a1 == a3) != 0 {
		goto aq
	}
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
h:
	cM = m.G1
	if cM == 1 {
		k = e
		l = d
		n = g
		o = L
		p = w
		q = 0
		goto a
	}
	goto y
ak:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aY)))
	cq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = cq
	a0 = cp
	goto al
at:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ao
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = an
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
am:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a1 = cx
	goto an
ao:
	cz = m.G0
	am = cz - 16
	m.G0 = am
	m.StepsLeft = b - 1
	a2 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	an = a2
	ao = am
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10179(m, an)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto at
	}
	goto ar
as:
	m.G0 = ao + 16
	goto h
z:
	cO = *(*int32)(unsafe.Add(a, uint32(c+32)))
	N = cO
	goto A
B:
	if N != 0 {
		ar = N
		as = w
		goto e
	}
	if g == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 8192
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	O = c + 32
	goto C
au:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	a5 = cQ & 8
	if a5 != 0 {
		ar = a5
		as = w
		goto e
	}
	goto av
D:
	ap = 1
	m.StepsLeft = b - 1
	cS = Fn5731(m, 8192, ap)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == ap {
		k = e
		l = d
		n = g
		o = O
		p = w
		q = ap
		goto a
	}
	aq = cS
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	goto G
H:
	a6 = c + 124
	cW = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a6
	A = base.B2i32(cW != 2)
	goto I
J:
	a7 = cX
	goto K
L:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	B = A
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
az:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
aB:
	D = B
	goto M
aw:
	at = 0
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	a9 = at
	au = at
aD:
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	ba = at
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	av = a9
aH:
	df = m.G1
	bb = 0
	if base.B2i32(df == bb)|base.B2i32(ba == bb) != 0 {
		goto aI
	}
	P = au
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	du = m.G1
	if du == 1 {
		k = e
		l = d
		n = g
		o = s
		p = A
		q = 2
		goto a
	}
	B = be
	goto ax
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = c4
	au = c5
	goto aD
aL:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = av
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = au
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	be = 0
	goto i
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ba = dc
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, _consts[79]))
	av = de
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn5644(m, av, 24, 27869632)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aL
	}
	P = dg
	goto aJ
aK:
	bc = P + 20
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if dj&1 == 0 {
		goto aM
	}
	aw = bc
aN:
	ax = aw + 16
	*(*int32)(unsafe.Add(a, uint32(aw+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = ax
	be = P
	goto i
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	aw = dk
	goto aN
ay:
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	goto az
aA:
	dx = m.G1
	if dx == 2 {
		goto aO
	}
	C = B
	ay = 1
aP:
	dE = m.G1
	dF = m.G1
	if dF == 2 {
		goto aQ
	}
	bg = 0
aR:
	if base.B2i32(dE == 0)|base.B2i32(bg == 0) != 0 {
		goto aS
	}
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
j:
	dZ = m.G1
	if dZ == 1 {
		k = e
		l = d
		n = g
		o = s
		p = B
		q = 3
		goto a
	}
	goto aB
aO:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	C = dC
	ay = dD
	goto aP
aV:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = C
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ay
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto j
aQ:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bg = dL
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn5113(m, C, 27869632)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aV
	}
	goto aT
aU:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if ay != 0 {
		goto aW
	}
	bh = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(C))) = dP&-8193 | bh
	goto j
aW:
	bh = 8192
	goto aX
N:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto O
P:
	if g == 0 {
		goto aY
	}
aZ:
	bk = *(*int32)(unsafe.Add(a, uint32(c+32)))
	d3 = base.B2i32(bk == 0)
	if bk == 0 {
		t = e
		u = d
		aC = d3
		aD = s
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	Q = d4 + d
	bl = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bm = base.B2i32(Q < bl)
	if Q < bl {
		t = e
		u = d
		aC = bm
		aD = Q
		goto f
	}
	bn = bm
	bo = Q
a0:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+124)))
	R = d5
	S = h + 4
	az = bn
	aA = bo
	goto Q
aY:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	bj = d2 & 24
	if bj != 0 {
		bn = bj
		bo = s
		goto a0
	}
	goto aZ
R:
	m.StepsLeft = b - 1
	d7 = Fn10113(m, R, 3117, S)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = R
		l = S
		n = az
		o = aA
		p = D
		q = 4
		goto a
	}
	aB = d7
	goto S
T:
	bp = c + 124
	eb = *(*int32)(unsafe.Add(a, uint32(bp)))
	T = bp
	U = eb
	goto U
V:
	V = 0
	ed = m.G1
	if ed == 2 {
		goto a1
	}
	i = U
	E = V
	bq = V
a2:
	el = m.G1
	if el == 2 {
		goto a3
	}
	aF = V
a4:
	es = m.G1
	if es != 0 {
		goto a5
	}
	x = base.B2i32(i == 0)
a6:
	et = m.G1
	if et == 0 {
		goto a7
	}
	bt = V
	W = E
	X = x
a8:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
ba:
	ew = m.G1
	bv = 0
	if base.B2i32(ew == bv)|base.B2i32(aF == bv) != 0 {
		goto bb
	}
bc:
	ey = m.G1
	if ey == 0 {
		goto bd
	}
be:
	ez = m.G1
	if ez == 0 {
		goto bf
	}
	Y = W
	Z = X
c:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aF == 1) != 0 {
		goto bg
	}
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eN = m.G1
	if eN == 1 {
		k = t
		l = u
		n = T
		o = U
		p = D
		q = 5
		goto a
	}
	aI = bD
	goto W
a1:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	ej = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	i = ei
	E = ek
	bq = ej
	goto a2
l:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bC
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = i
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bA
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	bD = 0
	goto k
a3:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aF = er
	goto a4
a5:
	x = bq
	goto a6
a7:
	if x != 0 {
		Y = E
		Z = x
		goto c
	}
	if i&3 != 0 {
		Y = E
		Z = x
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if eu&31 != 12 {
		Y = E
		Z = x
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bs = br & -2
	bt = bs
	W = br
	X = bs
	goto a8
a9:
	aG = bt
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 27869632 {
		goto be
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aG+52)))
	if bu != 0 {
		aG = bu
		goto bj
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5108(m, X, 27869632)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bA = W
		bB = X
		bC = 0
		goto l
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bw = i + 20
	if W&1 != 0 {
		goto bk
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = eA
bl:
	fP = *(*int64)(unsafe.Add(a, uint32(bx)))
	if fP == 0 {
		goto bm
	}
	by = 6
bn:
	bD = by
	goto k
bk:
	bx = bw
	goto bl
bm:
	by = 0
	goto bn
bg:
	m.StepsLeft = b - 1
	Fn5109(m, i, 25171224)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eC = m.G1
	if eC == bz {
		bA = Y
		bB = Z
		bC = bz
		goto l
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aa = aI
	goto Y
Z:
	if aa != 0 {
		aQ = t
		z = u
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	ab = eQ
	goto aa
ab:
	F = 0
	eS = m.G1
	if eS == 2 {
		goto bo
	}
	j = ab
	H = F
	bE = F
	bF = F
	J = 0
bp:
	e1 = m.G1
	if e1 == 2 {
		goto bq
	}
	aJ = F
br:
	e8 = m.G1
	if e8 == 0 {
		goto bs
	}
	aL = F
	y = bE
	aM = bF
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	bJ = aL
	ac = H
	ad = y
	aj = J
bv:
	fc = m.G1
	if fc == 0 {
		goto bw
	}
bx:
	fd = m.G1
	bL = 0
	if base.B2i32(fd == bL)|base.B2i32(aJ == bL) != 0 {
		goto by
	}
bz:
	ff = m.G1
	if ff == 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	ae = ac
	af = ad
	ak = aj
d:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aJ == 1) != 0 {
		goto bD
	}
bE:
	fk = m.G1
	if fk == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fu = m.G1
	if fu == 1 {
		k = t
		l = u
		n = ab
		o = aa
		p = D
		q = 6
		goto a
	}
	aO = bT
	goto ac
bo:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(G)))
	eY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(G)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	j = eX
	H = e0
	bE = eY
	bF = eZ
	J = fQ
	goto bp
n:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bS
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bQ
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	bT = 0
	goto m
bq:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aJ = e7
	goto br
bs:
	e9 = m.G0
	aK = e9 - 16
	m.G0 = aK
	m.StepsLeft = b - 1
	bG = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bG
	aL = bG
	y = base.B2i32(j == 0)
	aM = aK
	goto bt
bu:
	if y != 0 {
		ae = H
		af = y
		ak = J
		goto d
	}
	if j&3 != 0 {
		ae = H
		af = y
		ak = J
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb&31 != 12 {
		ae = H
		af = y
		ak = J
		goto d
	}
	fR = *(*int64)(unsafe.Add(a, uint32(aL+32)))
	bH = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bI = bH & -2
	bJ = bI
	ac = bH
	ad = bI
	aj = fR
	goto bv
bw:
	aN = bJ
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 27869632 {
		goto bB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bK != 0 {
		aN = bK
		goto bG
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5108(m, ad, 27869632)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bQ = ac
		bR = ad
		bW = aj
		bS = 0
		goto n
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	bM = j + 20
	if ac&1 != 0 {
		goto bH
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = fh
bI:
	fS = *(*int64)(unsafe.Add(a, uint32(bN)))
	m.G0 = aM + 16
	if aj == fS {
		goto bJ
	}
	bO = 0
bK:
	bT = bO
	goto m
bH:
	bN = bM
	goto bI
bJ:
	bO = 6
	goto bK
bD:
	m.StepsLeft = b - 1
	Fn5109(m, j, 25171224)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fj = m.G1
	if fj == bP {
		bQ = ae
		bR = af
		bW = ak
		bS = bP
		goto n
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if aO != 0 {
		aQ = t
		z = u
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c+124)))
	ag = fw
	ah = h + 4
	goto ae
af:
	m.StepsLeft = b - 1
	fy = Fn10113(m, ag, 3118, ah)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = ag
		l = ah
		n = aO
		o = aa
		p = D
		q = 7
		goto a
	}
	aP = fy
	goto ag
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bU != 0 {
		goto bL
	}
bM:
	aS = c + 40
	if z != 0 {
		goto bN
	}
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = z + fE
	goto ai
bL:
	aR = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if aR == 0 {
		goto o
	}
	if aR == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+32)))
	base.MemoryCopy(m, bV, bV+bU, aR)
o:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 0
	goto bM
bN:
	fC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fD = *(*int32)(unsafe.Add(a, uint32(aS)))
	base.MemoryCopy(m, fC+fD, aQ, z)
	goto bO
aj:
	m.G0 = h + 16
	m.StepsLeft = b
	return ai
}
func Fn6305(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bN, bO, bP, bQ, bR, n, bS, bT, bU, bV, bW, bX, bY, bZ, F int32
	var aQ, al, am, aR, aS, an, ao, b0, b1, b2, b3, b4, b5, b6, i, b7 int32
	var b8, aT, aU, b9, aV, K, o, ca, aW, aX, cb, aY, aZ, h, L, N int32
	var O, c, e, P, cc, a0, a1, a2, z, Q, R, d, cd, ce, a3, cf int32
	var a4, A, ap, cg, a5, ch, ci, j, cj, ck, aq, a6, cl, a7, a8, ar int32
	var S, as, at, cm, cn, a9, co, ba, g, au, f, cp, cq, bb, cr, cs int32
	var ct, T, U, cu, bc, av, cv, cw, cx, cy, cz, V, cA, cB, cC, cD int32
	var p, D, W, aw, cE, cF, cG, cH, cI, cJ, cK, E, cL, bd, ax, be int32
	var cM, cN, bf, cO, bg, bh, ay, az, cP, bi, cQ, cR, aA, X, cS, cT int32
	var bj, cU, bk, cV, bl, bm, bn, aB, cW, bo, aC, cX, cY, Y, cZ, c0 int32
	var c1, aD, aE, c2, c3, c4, c5, aF, c6, c7, c8, G, H, I, c9, da int32
	var db, dc, dd, de, Z, df, dg, dh, aG, di, k, dj, B, dk, bp, bq int32
	var dl, aa, dm, dn, do, aH, dp, dq, dr, br, C, aI, ds, ab, aJ, bs int32
	var bt, ac, ad, dt, aK, du, dv, dw, dx, dy, bu, dz, dA, bv, bw, dB int32
	var dC, dD, dE, dF, dG, dH, bx, dI, dJ, aL, by, aM, aN, dK, bz, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, bA, dT, dU, dV, dW, dX, dY, ae, dZ int32
	var d0, d1, aO, bB, bC, d2, bD, d3, bE, bF, af, ag, ah, ai, aj, ak int32
	var J, d4, bG, bH, bI, bJ, bK, bL, bM, d5, d6, aP, d7, d8, d9, q int32
	var r, s, t, u, v, w, x, ea, eb, ec, ed, ee, ef, y, eg, eh int32
	var ei int32
	l = 0
	bN = m.G1
	if bN == 2 {
		goto h
	}
	F = l0
	aQ = l
	al = l
	am = l
	aR = l
	aS = l
	an = l
	ao = l
i:
	b0 = m.G1
	if b0 == 2 {
		goto j
	}
	i = l
k:
	b7 = m.G1
	if b7 == 0 {
		goto l
	}
	aV = aQ
	K = aR
	o = aS
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	aY = aV
	aZ = an
o:
	h = F
	L = aY
	N = al
	O = am
	c = K
	e = aZ
	P = ao
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc == 0 {
		goto p
	}
	z = L
	Q = N
	R = O
	d = P
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	A = Q
	ap = R
s:
	cg = m.G1
	a5 = 0
	if base.B2i32(cg == a5)|base.B2i32(i == a5) != 0 {
		goto t
	}
	j = z
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	S = j
	as = A
	at = ap
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	ba = S
y:
	g = ba
	au = as
	f = at
f:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	T = g
	U = au
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	k = T
C:
	dj = m.G1
	if dj != 0 {
		goto D
	}
	B = base.B2i32(k&-3 == 0)
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	aa = h
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	do = m.G1
	if do == 0 {
		goto J
	}
	aH = aa
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	br = k
M:
	C = aH
	aI = br
N:
	ds = m.G1
	if ds == 0 {
		goto O
	}
	ac = aI
	ad = B
P:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	dX = m.G1
	if dX == 0 {
		goto S
	}
	ae = C
T:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	d1 = m.G1
	if d1 == 0 {
		goto W
	}
	aO = ae
	bB = ac
	bC = ad
X:
	d2 = m.G1
	if d2 != 0 {
		goto Y
	}
	bD = aO + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = bD
	bF = d3
Z:
	af = bE
	ag = bC
	ah = f
	ai = c
	aj = e
	ak = d
	J = bF
d:
	d4 = m.G1
	if d4 == 0 {
		goto aa
	}
	bG = af
	bH = J
	bI = ag
	bJ = ah
	bK = ai
	bL = aj
	bM = ak
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	aP = bG
ad:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	d9 = m.G1
	if d9 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 32
	bR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = bS
	aQ = bZ
	al = bT
	am = bU
	aR = bV
	aS = bW
	an = bX
	ao = bY
	goto i
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = x
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = w
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 32
	m.StepsLeft = b
	return 0
j:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i = b6
	goto k
l:
	b8 = m.G0
	aT = b8 - 16
	m.G0 = aT
	aU = F + 8
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aU
	K = b9
	o = aT
	goto m
n:
	aW = 0
	if K == aW {
		af = F
		ag = al
		ah = am
		ai = K
		aj = an
		ak = ao
		J = aW
		goto d
	}
	aX = F + 4
	cb = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = cb
	goto o
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = a0 + 40
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	z = a0
	Q = a2
	R = base.B2i32(a2 == 0)
	d = a1
	goto q
r:
	if R != 0 {
		S = z
		as = Q
		at = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	ce = *(*int32)(unsafe.Add(a, uint32(z+32)))
	a3 = z + 36
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = ce + cf
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	A = a3
	ap = a4
	goto s
t:
	m.StepsLeft = b - 1
	ch = Fn6579(m, z, o, 2)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = h
		r = z
		s = A
		t = ap
		u = c
		v = e
		w = d
		x = 0
		goto a
	}
	j = ch
	goto u
v:
	ck = base.B2i32(j < 0)
	if j < 0 {
		g = j
		au = A
		f = ck
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq <= j {
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = 0
	a8 = aq - j
	ar = cl + j
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	g = a7
	au = A
	f = ar
	goto f
ah:
	a6 = 0
	a7 = j - aq
	a8 = a6
	ar = a6
	goto ai
x:
	m.StepsLeft = b - 1
	cn = Fn6556(m, S, e, c)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	co = m.G1
	if co == a9 {
		q = h
		r = S
		s = as
		t = at
		u = c
		v = e
		w = d
		x = a9
		goto a
	}
	ba = cn
	goto y
z:
	cq = base.B2i32(g == 0)
	if g == 0 {
		L = g
		N = cq
		O = f
		P = d
		goto c
	}
	if !(0 < g) {
		cr = *(*int32)(unsafe.Add(a, _consts[30]))
		cs = *(*int32)(unsafe.Add(a, uint32(h)))
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		T = cr
		U = ct
		goto A
	}
	bb = base.B2i32(g == c)
	if g == c {
		aO = h
		bB = g
		bC = bb
		goto X
	}
	L = g
	N = bb
	O = f
	c = c - g
	e = g + e
	P = d
	goto c
B:
	bc = 2
	av = 0
	cv = m.G1
	if cv == bc {
		goto aj
	}
	p = T
	D = U
	W = 5
	aw = bc
ak:
	cE = m.G1
	if cE == 2 {
		goto al
	}
	E = av
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	ax = av
	be = av
ao:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
	bf = ax
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	ay = p
	az = D
as:
	cP = m.G1
	bi = 0
	if base.B2i32(cP == bi)|base.B2i32(E == bi) != 0 {
		goto at
	}
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	aA = ay
	X = az
aw:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(E == 1) != 0 {
		goto ax
	}
	bk = X
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
	bm = aA
aA:
	bn = bm
	aB = bk
aB:
	cW = m.G1
	if cW == 0 {
		goto aC
	}
	bo = bn
	aC = aB
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	Y = bo
aF:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(E == 2) != 0 {
		goto aG
	}
aH:
	c1 = m.G1
	if c1 == 0 {
		goto aI
	}
	aD = Y
	aE = aC
aJ:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(E == 3) != 0 {
		goto aK
	}
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
	aF = aD
aN:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(E == 4) != 0 {
		goto aO
	}
aP:
	c8 = m.G1
	if c8 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	di = m.G1
	if di == 1 {
		q = h
		r = T
		s = U
		t = f
		u = c
		v = e
		w = d
		x = 2
		goto a
	}
	k = aG
	goto C
aj:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	cB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	p = cA
	D = cB
	W = cC
	aw = cD
	goto ak
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aw
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	aG = 0
	goto e
al:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	E = cK
	goto am
an:
	bd = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ax = bd
	be = base.B2i32(bd == 0)
	goto ao
ap:
	if be != 0 {
		bo = p
		aC = D
		goto aD
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if cN < 0 {
		aD = p
		aE = D
		goto aJ
	}
	bf = base.B2i32(p == 6)
	goto aq
ar:
	if bf != 0 {
		aA = p
		X = D
		goto aw
	}
	bg = 2
	bh = base.B2i32(p != 27)
	if p != 27 {
		bn = bh
		aB = bg
		goto aB
	}
	ay = bh
	az = bg
	goto as
at:
	m.StepsLeft = b - 1
	Fn10180(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		G = ay
		H = az
		I = 0
		goto b
	}
	goto au
av:
	aG = W
	goto e
ax:
	m.StepsLeft = b - 1
	cT = Fn6300(m, X, W, aw)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cU = m.G1
	if cU == bj {
		G = aA
		H = X
		I = bj
		goto b
	}
	bk = cT
	goto ay
az:
	m.StepsLeft = b - 1
	bl = Fn5334(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl))) = 6
	bm = bl
	goto aA
aC:
	aG = aB
	goto e
aE:
	cY = *(*int32)(unsafe.Add(a, _consts[65]))
	Y = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5068(m, Y, 25238387, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		G = Y
		H = aC
		I = 2
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn10180(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		G = aD
		H = aE
		I = 3
		goto b
	}
	goto aL
aM:
	c5 = *(*int32)(unsafe.Add(a, _consts[65]))
	aF = c5
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5068(m, aF, 27754448, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		G = aF
		H = aE
		I = 4
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	B = U
	goto E
F:
	if B == 0 {
		goto aR
	}
	bp = 0
	bq = base.B2i32(k == bp)
	if bq == bp {
		af = bq
		ag = B
		ah = f
		ai = c
		aj = e
		ak = d
		J = -1
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, _consts[80]))
	aa = dl
	goto G
aR:
	if k&1 == 0 {
		aH = h
		goto K
	}
	C = h
	aI = k >> 1
	goto N
H:
	m.StepsLeft = b - 1
	Fn5068(m, aa, 25376810, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		q = aa
		r = k
		s = B
		t = f
		u = c
		v = e
		w = d
		x = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	dq = Fn7439(m, k)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = aH
		r = k
		s = B
		t = f
		u = c
		v = e
		w = d
		x = 4
		goto a
	}
	br = dq
	goto M
O:
	if aI == 0 {
		af = C
		ag = B
		ah = f
		ai = c
		aj = e
		ak = d
		J = -1
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	aJ = base.B2i32(ab == 0)
	if ab == 0 {
		bG = C
		bH = ab
		bI = aJ
		bJ = f
		bK = c
		bL = e
		bM = d
		goto ab
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	bt = base.B2i32(0 <= bs)
	if 0 <= bs {
		h = C
		L = bt
		N = aJ
		O = f
		P = d
		goto c
	}
	ac = bt
	ad = aJ
	goto P
Q:
	aK = 0
	du = m.G1
	if du == 2 {
		goto aS
	}
	bv = aK
	bw = aK
aT:
	dB = m.G1
	if dB == 2 {
		goto aU
	}
	bx = aK
aV:
	dI = m.G1
	if dI == 0 {
		goto aW
	}
	aM = bv
	aN = bw
aX:
	dK = m.G1
	bz = 0
	if base.B2i32(dK == bz)|base.B2i32(bx == bz) != 0 {
		goto aY
	}
aZ:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
g:
	dW = m.G1
	if dW == 1 {
		q = C
		r = ac
		s = ad
		t = f
		u = c
		v = e
		w = d
		x = 5
		goto a
	}
	goto R
aS:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bu)))
	dA = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = dA
	bw = dz
	goto aT
a1:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aN
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aM
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto g
aU:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bx = dH
	goto aV
aW:
	dJ = m.G0
	aL = dJ - 16
	m.G0 = aL
	m.StepsLeft = b - 1
	by = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = by
	aM = by
	aN = aL
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn10179(m, aM)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto a1
	}
	goto aZ
a0:
	m.G0 = aN + 16
	goto g
S:
	dY = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = dY
	goto T
U:
	m.StepsLeft = b - 1
	Fn5068(m, ae, 27754448, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		q = ae
		r = ac
		s = ad
		t = f
		u = c
		v = e
		w = d
		x = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bE = aO
	bF = bB
	goto Z
aa:
	m.G0 = o + 16
	m.StepsLeft = b
	return J
ac:
	d6 = *(*int32)(unsafe.Add(a, _consts[65]))
	aP = d6
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5068(m, aP, 25238387, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		q = aP
		r = bH
		s = bI
		t = bJ
		u = bK
		v = bL
		w = bM
		x = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cd, ce, cf, cg, ch, t, ci, cj, ck, cl, cm, cn, co, e, d int32
	var v, bc, bd, at, au, cp, cq, cr, cs, ct, cu, cv, g, cw, cx, P int32
	var Q, c, cy, be, bf, C, cz, av, D, cA, cB, R, aw, f, cC, bg int32
	var ax, cD, cE, cF, cG, cH, ay, cI, cJ, cK, h, bh, bi, cL, cM, cN int32
	var cO, cP, cQ, cR, E, cS, cT, bj, S, y, cU, cV, cW, F, cX, bk int32
	var cY, bl, cZ, c0, az, c1, G, c2, bm, c3, bn, c4, aA, c5, T, c6 int32
	var c7, c8, bo, c9, da, bp, U, bq, db, dc, dd, br, de, V, W, X int32
	var df, dg, dh, di, dj, dk, aB, dl, dm, dn, bs, do, aC, dp, dq, dr int32
	var bt, H, Y, ds, dt, bu, du, I, dv, Z, dw, dx, dy, i, dz, bv int32
	var w, x, dA, aa, dB, bw, ab, dC, bx, dD, dE, by, dF, ac, J, dG int32
	var dH, dI, bz, dJ, aD, bA, bB, aE, dK, ad, dL, aF, dM, dN, dO, dP int32
	var dQ, z, dR, dS, dT, dU, dV, dW, aG, aH, aI, ae, bC, bD, dX, dY int32
	var dZ, d0, d1, d2, d3, bE, d4, d5, aJ, bF, aK, aL, d6, bG, d7, d8 int32
	var bH, d9, ea, eb, ec, ed, ee, ef, A, eg, eh, ei, bI, ej, bJ, bK int32
	var bL, aM, ek, K, af, ag, ah, ai, aj, el, em, en, eo, ep, eq, aN int32
	var er, es, et, ak, aO, aP, eu, ev, ew, ex, ey, ez, eA, aQ, eB, bM int32
	var eC, eD, aR, eE, bN, eF, eG, bO, bP, eH, eI, eJ, eK, eL, eM, aS int32
	var eN, eO, eP, eQ, eR, aT, aU, aV, al, aW, aX, eS, am, eT, eU, eV int32
	var eW, eX, an, eY, eZ, e0, e1, ao, aY, bQ, aZ, e2, e3, e4, e5, e6 int32
	var e7, e8, a0, e9, fa, bR, ap, fb, bS, fc, fd, aq, fe, a1, ff, a2 int32
	var fg, fh, a3, a4, a5, fi, fj, bT, fk, fl, fm, bU, bV, bW, bX, fn int32
	var fo, fp, fq, fr, fs, ar, ft, fu, fv, bY, fw, bZ, fx, fy, a6, fz int32
	var a7, fA, fB, fC, fD, fE, b0, fF, fG, L, b1, fH, fI, fJ, fK, fL int32
	var fM, fN, a8, fO, fP, b2, N, b3, fQ, fR, b4, fS, fT, fU, fV, a9 int32
	var fW, b5, fX, fY, b6, b7, fZ, f0, f1, f2, f3, f4, b8, f5, f6, f7 int32
	var f8, f9, k, l, n, o, p, q, r, ga, gb, gc, gd, ge, gf, u int32
	var gg, gh, gi int32
	var gj, b9, gk, ca, j, gl, cb, O, ba, cc, as, bb, s int64
	_ = fj
	B = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	e = l0
	d = l1
	v = l2
	bc = B
	bd = B
	at = B
	au = B
	b9 = 0
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	g = B
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	Q = bc
	c = bd
	j = b9
q:
	cy = m.G1
	if cy == 0 {
		goto r
	}
	R = Q
	aw = at
	f = au
s:
	cC = m.G1
	bg = 0
	if base.B2i32(cC == bg)|base.B2i32(g == bg) != 0 {
		goto t
	}
	aC = R
u:
	dp = m.G1
	if dp == 0 {
		goto v
	}
	H = aC
	Y = aw
w:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	I = v
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	Z = Y
A:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	i = H
C:
	dz = m.G1
	if dz == 0 {
		goto D
	}
	w = I
	x = Z
E:
	dA = m.G1
	if dA == 0 {
		goto F
	}
	aa = e
G:
	dB = m.G1
	if dB == 0 {
		goto H
	}
	ab = aa
I:
	dC = m.G1
	if dC|ab == 0 {
		goto J
	}
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	cb = j
L:
	by = ab
	O = cb
M:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	ac = by
	J = d
O:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	bz = ac
Q:
	dJ = m.G1
	if dJ == 0 {
		goto R
	}
	bA = bz
S:
	bB = bA
	aE = J
	ba = O
T:
	dK = m.G1
	if dK != 0 {
		goto U
	}
	ad = c + 52
V:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	bJ = w
X:
	bK = ad
	bL = aE
	aM = bJ
	cc = ba
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	K = bK
	af = bL
	ag = aM
	ah = i
	ai = x
	aj = f
	as = cc
d:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
ab:
	eR = m.G1
	if eR == 0 {
		goto ac
	}
	aT = K
	aU = af
	aV = ag
	al = ah
	aW = ai
	aX = aj
	bb = as
ad:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	bZ = aT
af:
	fx = m.G1
	if fx == 0 {
		goto ag
	}
	a6 = bZ
ah:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 8) != 0 {
		goto ai
	}
aj:
	f9 = m.G1
	if f9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 36
	ch = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	gj = *(*int64)(unsafe.Add(a, uint32(t)+28))
	co = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = ci
	d = co
	v = cj
	bc = cl
	bd = ck
	at = cm
	au = cn
	b9 = gj
	goto m
a:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = r
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = s
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 36
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto o
p:
	cx = m.G0
	P = cx + -64
	m.G0 = P
	gk = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = gk
	ca = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = ca
	Q = base.B2i32(e <= 0)
	c = P
	j = ca
	goto q
r:
	if Q != 0 {
		K = e
		af = d
		ag = v
		ah = Q
		ai = at
		aj = au
		as = j
		goto d
	}
	be = 2
	bf = 1
	if e == bf {
		goto al
	}
	C = be
am:
	if uint32(e) <= uint32(C) {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C<<2+d)))
	av = cz
	D = C + 1
ao:
	cA = base.B2i32(D != e)
	if D != e {
		K = e
		af = d
		ag = v
		ah = cA
		ai = D
		aj = av
		as = j
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	R = cB
	aw = D
	f = av
	goto s
al:
	C = bf
	goto am
an:
	av = be
	D = C
	goto ao
t:
	ax = 0
	cD = m.G1
	if cD == 2 {
		goto ap
	}
	h = R
	bh = ax
	bi = ax
aq:
	cL = m.G1
	if cL == 2 {
		goto ar
	}
	E = ax
as:
	cS = m.G1
	if cS == 0 {
		goto at
	}
	S = bh
	y = bi
au:
	cU = m.G1
	if cU == 0 {
		goto av
	}
	F = S
aw:
	cX = m.G1
	if F != 0 {
		goto ax
	}
	bk = 1
ay:
	if bk != 0 {
		goto az
	}
	G = F
aA:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(E == 1) != 0 {
		goto aB
	}
	aA = h
aC:
	c5 = m.G1
	if c5 == 0 {
		goto aD
	}
	T = aA
aE:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(E == 2) != 0 {
		goto aF
	}
	bo = T
aG:
	c9 = m.G1
	if c9 == 0 {
		goto aH
	}
	bp = bo
aI:
	U = bp
	bq = G
aJ:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(E == 3) != 0 {
		goto aK
	}
	br = U
aL:
	de = m.G1
	if de == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		k = e
		l = d
		n = v
		o = R
		p = aw
		q = f
		s = j
		r = 0
		goto a
	}
	aC = bs
	goto u
ap:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	h = cI
	bh = cK
	bi = cJ
	goto aq
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = X
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = y
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	bs = 0
	goto e
ar:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	E = cR
	goto as
at:
	cT = m.G0
	bj = cT - 16
	m.G0 = bj
	S = base.B2i32(h == 0)
	y = bj
	goto au
av:
	if S != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if cV&31 == 5 {
		U = h
		bq = S
		goto aJ
	}
f:
	cW = *(*int32)(unsafe.Add(a, _consts[66]))
	F = cW
	goto aw
ax:
	bk = cX
	goto ay
az:
	cY = m.G1
	bl = 0
	if base.B2i32(cY == bl)|base.B2i32(E == bl) != 0 {
		goto aN
	}
	az = F
aO:
	c1 = m.G1
	if c1 == 0 {
		goto aP
	}
aQ:
	G = az
	goto aA
aN:
	m.StepsLeft = b - 1
	cZ = Fn9980(m, 25246577, 7)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		V = h
		W = F
		X = 0
		goto b
	}
	az = cZ
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[66])) = az
	goto aQ
aB:
	bm = 0
	m.StepsLeft = b - 1
	c3 = Fn11049(m, h, G, bm, bm, h)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c4 = m.G1
	if c4 == bn {
		V = h
		W = G
		X = bn
		goto b
	}
	aA = c3
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	T = y + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	c7 = Fn9602(m, T)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		V = T
		W = G
		X = 2
		goto b
	}
	bo = c7
	goto aG
aH:
	da = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bp = da
	goto aI
aK:
	m.StepsLeft = b - 1
	dc = Fn5429(m, U)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		V = U
		W = bq
		X = 3
		goto b
	}
	br = dc
	goto aL
aM:
	m.G0 = y + 16
	bs = br
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	dq = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	H = dr
	Y = bt
	goto w
x:
	m.StepsLeft = b - 1
	dt = Fn5630(m, Y, v, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	bu = 1
	du = m.G1
	if du == bu {
		k = e
		l = d
		n = v
		o = H
		p = Y
		q = f
		s = j
		r = bu
		goto a
	}
	I = dt
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = 0
	Z = c + 32
	goto A
B:
	m.StepsLeft = b - 1
	dx = Fn6355(m, I, H, 67108864, 5, Z, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		k = e
		l = d
		n = I
		o = H
		p = Z
		q = f
		s = j
		r = 2
		goto a
	}
	i = dx
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	bv = 2
	w = bv
	x = base.B2i32(i == bv)
	goto E
F:
	if x != 0 {
		bK = e
		bL = d
		aM = w
		cc = j
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = base.B2i32(e != 1)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d + 4
	aa = base.B2i32(f == 2)
	goto G
H:
	if aa != 0 {
		bB = aa
		aE = d
		ba = j
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	ab = base.B2i32(f&1 == bw)
	goto I
J:
	bx = f >> 1
	by = bx
	O = base.I64_extend_i32_s(bx)
	goto M
K:
	m.StepsLeft = b - 1
	gl = Fn7467(m, f)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = ab
		l = d
		n = w
		o = i
		p = x
		q = f
		s = j
		r = 3
		goto a
	}
	cb = gl
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	ac = c + 8
	J = c + 4
	goto O
P:
	m.StepsLeft = b - 1
	dH = Fn5284(m, 3290, ac, J)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		k = ac
		l = J
		n = w
		o = i
		p = x
		q = f
		s = O
		r = 4
		goto a
	}
	bz = dH
	goto Q
R:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		aT = aD
		aU = J
		aV = w
		al = i
		aW = x
		aX = f
		bb = O
		goto ad
	}
	bA = aD
	goto S
U:
	ad = bB
	goto V
W:
	aF = 0
	dM = m.G1
	if dM == 2 {
		goto aR
	}
	aG = 3291
	aH = ad
	aI = 3288
	ae = i
	bC = aF
	bD = aF
aS:
	dX = m.G1
	if dX == 2 {
		goto aT
	}
	bE = aF
aU:
	d4 = m.G1
	if d4 == 0 {
		goto aV
	}
	aK = bC
	aL = bD
aW:
	d6 = m.G1
	bG = 0
	if base.B2i32(d6 == bG)|base.B2i32(bE == bG) != 0 {
		goto aX
	}
	bH = ae
aY:
	d9 = m.G1
	if d9 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ej = m.G1
	if ej == 1 {
		k = ad
		l = aE
		n = w
		o = i
		p = x
		q = f
		s = ba
		r = 5
		goto a
	}
	bJ = bI
	goto X
aR:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aG = dR
	aH = dS
	aI = dT
	ae = dU
	bC = dW
	bD = dV
	goto aS
a0:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aK
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	bI = 0
	goto g
aT:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bE = d3
	goto aU
aV:
	d5 = m.G0
	aJ = d5 - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	bF = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bF
	aK = bF
	aL = aJ
	goto aW
aX:
	m.StepsLeft = b - 1
	d7 = Fn5285(m, aK, aG, aH, aI, ae)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a0
	}
	bH = d7
	goto aY
aZ:
	m.G0 = aL + 16
	bI = bH
	goto g
Z:
	m.G0 = c - -64
	m.StepsLeft = b
	return aM
aa:
	em = m.G1
	if em == 2 {
		goto a1
	}
	ak = K
	aO = 1
	aP = 3
a2:
	eu = m.G1
	if eu == 2 {
		goto a3
	}
	aQ = 0
a4:
	eB = m.G1
	bM = 0
	if base.B2i32(eB == bM)|base.B2i32(aQ == bM) != 0 {
		goto a5
	}
	aR = ak
a6:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aQ == 1) != 0 {
		goto a7
	}
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
ba:
	eQ = m.G1
	if eQ == 1 {
		k = K
		l = af
		n = ag
		o = ah
		p = ai
		q = aj
		s = as
		r = 6
		goto a
	}
	goto ab
a1:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(aN)))
	es = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	et = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ak = er
	aO = es
	aP = et
	goto a2
h:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bP
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	goto ba
a3:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aQ = eA
	goto a4
a5:
	m.StepsLeft = b - 1
	eC = Fn10834(m, ak, aO, aP)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bO = ak
		bP = 0
		goto h
	}
	aR = eC
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5242(m, aR)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eF = m.G1
	if eF == bN {
		bO = aR
		bP = bN
		goto h
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	am = 0
	eT = m.G1
	if eT == 2 {
		goto bb
	}
	ao = al
	aY = am
	bQ = am
	aZ = am
bc:
	e2 = m.G1
	if e2 == 2 {
		goto bd
	}
	a0 = am
be:
	e9 = m.G1
	if e9 == 0 {
		goto bf
	}
	ap = bQ
bg:
	fb = m.G1
	bS = 0
	if base.B2i32(fb == bS)|base.B2i32(a0 == bS) != 0 {
		goto bh
	}
	aq = ao
bi:
	fe = m.G1
	if fe != 0 {
		goto bj
	}
	a1 = base.B2i32(aq == 0)
bk:
	ff = m.G1
	if ff == 0 {
		goto bl
	}
	a3 = aq
	a4 = a1
	a5 = aZ
bm:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a0 == 1) != 0 {
		goto bn
	}
bo:
	fl = m.G1
	if fl == 0 {
		goto bp
	}
c:
	fm = m.G1
	if fm == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fw = m.G1
	if fw == 1 {
		k = aT
		l = aU
		n = aV
		o = al
		p = aW
		q = aX
		s = bb
		r = 7
		goto a
	}
	bZ = bY
	goto af
bb:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(an)))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = eY
	aY = e1
	bQ = eZ
	aZ = e0
	goto bc
j:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bX
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bU
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bW
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	bY = 0
	goto i
bd:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a0 = e8
	goto be
bf:
	fa = m.G0
	bR = fa - 16
	m.G0 = bR
	ap = bR
	goto bg
bh:
	m.StepsLeft = b - 1
	fc = Fn6340(m, ao)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bU = ao
		bV = aY
		bW = aZ
		bX = 0
		goto j
	}
	aq = fc
	goto bi
bj:
	a1 = aY
	goto bk
bl:
	if a1 != 0 {
		goto c
	}
	a2 = aq + 16
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fg == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8222(m)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = a2
	a4 = fh
	a5 = ap + 12
	goto bm
bn:
	m.StepsLeft = b - 1
	fj = Fn8225(m, a4, a5, 0)
	a = m.M
	b = m.StepsLeft
	bT = 1
	fk = m.G1
	if fk == bT {
		bU = a3
		bV = a4
		bW = a5
		bX = bT
		goto j
	}
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	goto c
bq:
	m.G0 = ap + 16
	bY = 2
	goto i
ag:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = fy
	goto ah
ai:
	a7 = 0
	fA = m.G1
	if fA == 2 {
		goto br
	}
	L = a6
	b1 = a7
bs:
	fH = m.G1
	if fH == 2 {
		goto bt
	}
	a8 = a7
bu:
	fO = m.G1
	if fO == 0 {
		goto bv
	}
	N = b1
	b3 = a7
bw:
	fQ = m.G1
	if fQ == 0 {
		goto bx
	}
by:
	fR = m.G1
	b4 = 0
	if base.B2i32(fR == b4)|base.B2i32(a8 == b4) != 0 {
		goto bz
	}
bA:
	fT = m.G1
	if fT == 0 {
		goto bB
	}
bC:
	fU = m.G1
	if fU == 0 {
		goto bD
	}
	a9 = N
bE:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(a8 == 1) != 0 {
		goto bF
	}
bG:
	fY = m.G1
	if fY == 0 {
		goto bH
	}
bI:
	f8 = m.G1
	if f8 == 1 {
		k = a6
		l = aU
		n = aV
		o = al
		p = aW
		q = aX
		s = bb
		r = 8
		goto a
	}
	goto aj
br:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(b0)))
	fG = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	L = fF
	b1 = fG
	goto bs
k:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = b7
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = L
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 8
	goto bI
bt:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	a8 = fN
	goto bu
bv:
	fP = m.G0
	b2 = fP - 16
	m.G0 = b2
	N = b2
	b3 = base.B2i32(4294967287 < uint32(L-9))
	goto bw
bx:
	if b3 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5098(m, 25295674, N)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		b6 = N
		b7 = 0
		goto k
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.StepsLeft = b - 1
	fV = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	a9 = fV
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5277(m, a9, L)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fX = m.G1
	if fX == b5 {
		b6 = a9
		b7 = b5
		goto k
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bp, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, h, c, aI, n, o, p, aJ, aK, aL, aM, bE, bF, bG, bH, bI int32
	var bJ, bK, i, bL, aN, aO, aP, A, j, af, ag, ah, bM, aQ, aR, w int32
	var x, k, bN, B, aS, aT, bO, bP, Q, C, bQ, aU, aV, bR, bS, R int32
	var bT, aW, ai, aX, aY, bU, D, aZ, a0, bV, E, a1, bW, S, bX, bY int32
	var aj, ak, a2, a3, al, am, an, bZ, ao, b0, b1, ap, b2, F, a4, G int32
	var T, b3, b4, U, b5, b6, b7, V, b8, b9, ca, H, a5, I, W, cb int32
	var cc, X, cd, ce, cf, Y, cg, ch, ci, Z, aq, cj, ck, cl, ar, cm int32
	var as, J, K, at, cn, au, co, cp, cq, cr, cs, a6, ct, cu, a7, a8 int32
	var cv, cw, cx, cy, cz, cA, cB, a9, cC, cD, ba, cE, aa, L, cF, cG int32
	var bb, cH, cI, cJ, cK, cL, cM, cN, cO, cP, bc, cQ, cR, cS, bd, cT int32
	var av, cU, aw, cV, y, cW, cX, cY, cZ, c0, f, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, N, ab, ax, O, be, bf, bg, bh, bi, da, db, dc int32
	var dd, de, df, dg, ac, dh, di, ay, bj, dj, az, dk, bk, aA, aB, ad int32
	var aC, aD, dl, bl, bm, dm, dn, l, do, dp, ae, dq, dr, bn, ds, dt int32
	var du, dv, dw, dx, dy, aE, aF, aG, dz, dA, dB, dC, dD, dE, g, dF int32
	var dG, dH, dI, aH, dJ, bo, P, dK, q, r, s, t, u, v, dL, dM int32
	var dN, dO, dP, dQ, e, dR, dS, dT int32
	z = 0
	bp = m.G1
	if bp == 2 {
		goto j
	}
	h = l0
	c = l1
	aI = l2
	n = l3
	o = l4
	p = l5
	aJ = z
	aK = z
	aL = z
	aM = z
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	i = z
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	aP = aJ
	A = aL
o:
	j = aI
	af = aP
	ag = aK
	ah = aM
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = m.G1
	if bM == 0 {
		goto p
	}
	w = af
	x = ag
	k = ah
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
s:
	B = j
	aS = w
	aT = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto u
	}
	Q = aS
	C = aT
v:
	bQ = m.G1
	aU = 0
	if base.B2i32(bQ == aU)|base.B2i32(i == aU) != 0 {
		goto w
	}
	R = Q
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	aX = B
	aY = R
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	D = aX
	aZ = aY
	a0 = C
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	al = aZ
	am = a0
	an = k
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	ap = am
F:
	b2 = m.G1
	if b2 == 0 {
		P = ap
		goto b
	}
	F = D
	a4 = al
	G = ap
	T = an
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	U = a4
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	V = U
K:
	b8 = m.G1
	if b8 == 0 {
		goto L
	}
	H = F
	a5 = V
	I = G
	W = T
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	X = a5
O:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	Y = X
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	Z = H
	aq = Y
S:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	ar = I
U:
	cm = m.G1
	if cm == 0 {
		P = ar
		goto b
	}
	as = Z
	J = aq
	K = ar
	at = W
V:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	av = c
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
	aw = av
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	aH = K
g:
	dJ = m.G1
	if dJ != 0 {
		goto ac
	}
	bo = 0
ad:
	P = bo
b:
	dK = m.G1
	if dK == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 40
	bt = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bu
	c = bD
	aI = bv
	n = bw
	o = bx
	p = by
	aJ = bz
	aK = bA
	aL = bB
	aM = bC
	goto k
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = v
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 40
	m.StepsLeft = b
	return 0
l:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	i = bK
	goto m
n:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	aP = aN
	A = aO
	goto o
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = int32(uint32(aQ)>>8) & 127
	w = aR
	x = aQ
	k = aR - 43
	goto q
r:
	switch k {
	case 0:
	default:
		as = j
		J = w
		K = x
		at = k
		goto V
	case 33:
		F = j
		a4 = w
		G = x
		T = k
		goto G
	case 34:
		H = j
		a5 = w
		I = x
		W = k
		goto M
	case 35:
		D = j
		aZ = w
		a0 = x
		goto B
	}
	goto s
u:
	bP = *(*int32)(unsafe.Add(a, uint32(B+24)))
	Q = bP
	C = 0
	goto v
w:
	aV = 0
	m.StepsLeft = b - 1
	bR = Fn6992(m, h, c, Q, n, o, p, aV)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = c
		r = B
		s = Q
		t = C
		u = k
		v = aV
		goto a
	}
	R = bR
	goto x
y:
	aW = base.B2i32(R == 0)
	if R == 0 {
		P = C
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if ai != 0 {
		B = ai
		aS = aW
		aT = C
		goto t
	}
	aX = ai
	aY = aW
	goto z
A:
	P = 1
	goto b
C:
	E = *(*int32)(unsafe.Add(a, uint32(D+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	bW = base.B2i32(a1&32512 != 11008)
	if a1&32512 != 11008 {
		a2 = bW
		a3 = k
		goto af
	}
	S = E
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+24)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aj = int32(uint32(bY)>>8)&127 - 59
	switch aj {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 52:
		goto ah
	default:
		a2 = S
		a3 = aj
	}
af:
	al = E
	am = a2
	an = a3
	goto D
ai:
	j = E
	af = E
	ag = ak
	ah = aj
	goto f
ah:
	ak = *(*int32)(unsafe.Add(a, uint32(S+32)))
	if ak != 0 {
		S = ak
		goto ag
	}
	goto ai
E:
	ao = 1
	m.StepsLeft = b - 1
	b0 = Fn6992(m, h, c, D, n, o, p, ao)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == ao {
		q = c
		r = D
		s = al
		t = am
		u = an
		v = ao
		goto a
	}
	ap = b0
	goto F
H:
	b4 = *(*int32)(unsafe.Add(a, uint32(F+24)))
	U = b4
	goto I
J:
	m.StepsLeft = b - 1
	b6 = Fn6967(m, h, c, U, n, o, p)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = c
		r = F
		s = U
		t = G
		u = T
		v = 2
		goto a
	}
	V = b6
	goto K
L:
	b9 = base.B2i32(V == 0)
	if V == 0 {
		aH = G
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F+28)))
	j = ca
	af = b9
	ag = G
	ah = T
	goto f
N:
	cc = *(*int32)(unsafe.Add(a, uint32(H+24)))
	X = cc
	goto O
P:
	m.StepsLeft = b - 1
	ce = Fn6967(m, h, c, X, n, o, p)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		q = c
		r = H
		s = X
		t = I
		u = W
		v = 3
		goto a
	}
	Y = ce
	goto Q
R:
	ch = base.B2i32(Y == 0)
	if Y == 0 {
		aH = I
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H+28)))
	Z = ci
	aq = ch
	goto S
T:
	m.StepsLeft = b - 1
	ck = Fn6992(m, h, c, Z, n, o, p, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = c
		r = Z
		s = aq
		t = I
		u = W
		v = 4
		goto a
	}
	ar = ck
	goto U
W:
	au = 0
	co = m.G1
	if co == 2 {
		goto aj
	}
	a7 = au
	a8 = au
ak:
	cv = m.G1
	if cv == 2 {
		goto al
	}
	a9 = au
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	aa = a7
	L = a8
ao:
	cF = m.G1
	if cF == 0 {
		goto ap
	}
aq:
	cG = m.G1
	bb = 0
	if base.B2i32(cG == bb)|base.B2i32(a9 == bb) != 0 {
		goto ar
	}
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		q = c
		r = as
		s = J
		t = K
		u = at
		v = 5
		goto a
	}
	av = bd
	goto X
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)))
	cu = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = cu
	a8 = ct
	goto ak
aw:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = L
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = aa
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	bd = 0
	goto h
al:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a9 = cB
	goto am
an:
	cD = m.G0
	ba = cD - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	cE = Fn7396(m, J)
	a = m.M
	b = m.StepsLeft
	aa = cE
	L = ba
	goto ao
ap:
	if aa != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5098(m, 25297376, L)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aw
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = L + 16
	bd = aa
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	aw = K >> 15
	goto Z
aa:
	y = 0
	cW = m.G1
	if cW == 2 {
		goto ax
	}
	N = h
	ab = aw
	ax = 25353301
	O = A
	be = y
	bf = y
	bg = y
	bh = y
	bi = y
ay:
	da = m.G1
	if da == 2 {
		goto az
	}
	ac = y
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
	aA = be
	aB = bf
	ad = bg
	aC = bh
	aD = bi
aC:
	dl = m.G1
	bl = 0
	if base.B2i32(dl == bl)|base.B2i32(ac == bl) != 0 {
		goto aD
	}
	l = O
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	ae = ab
aG:
	dq = m.G1
	if dq == 0 {
		goto aH
	}
aI:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ac == 1) != 0 {
		goto aJ
	}
c:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ac == 2) != 0 {
		goto aK
	}
aL:
	dv = m.G1
	if dv == 0 {
		goto d
	}
aM:
	dw = m.G1
	if dw == 0 {
		goto aN
	}
d:
	dy = m.G1
	if dy == 0 {
		goto aO
	}
i:
	dI = m.G1
	if dI == 1 {
		q = aw
		r = as
		s = J
		t = K
		u = at
		v = 6
		goto a
	}
	goto ab
ax:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 36
	c0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = c1
	ab = c9
	ax = c2
	O = c3
	be = c4
	bf = c5
	bg = c6
	bh = c7
	bi = c8
	goto ay
e:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aG
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aD
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 36
	goto i
az:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ac = dg
	goto aA
aB:
	di = m.G0
	ay = di - 16
	m.G0 = ay
	bj = N + 8
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	az = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.StepsLeft = b - 1
	dk = Fn7141(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = O
	if az != 6 {
		goto aP
	}
	bk = 0
aQ:
	aA = az
	aB = ay
	ad = bj
	aC = bk
	aD = dk
	goto aC
aP:
	bk = az
	goto aQ
aD:
	bm = 0
	m.StepsLeft = b - 1
	dm = Fn5067(m, aC, aD, ab, -1, bm, ax, O)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		aE = ab
		aF = O
		aG = bm
		goto e
	}
	l = dm
	goto aE
aF:
	switch aA {
	case 0:
		goto aM
	default:
		goto d
	case 2:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = l
	ae = base.B2i32(l == 0)
	goto aG
aH:
	if ae != 0 {
		goto c
	}
	if l&3 != 0 {
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5638(m, N, l)
	a = m.M
	b = m.StepsLeft
	bn = 1
	ds = m.G1
	if ds == bn {
		aE = ae
		aF = l
		aG = bn
		goto e
	}
	goto c
aK:
	m.StepsLeft = b - 1
	Fn5300(m, l)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aE = ae
		aF = l
		aG = 2
		goto e
	}
	goto aL
aN:
	dx = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 6
	goto d
aO:
	m.G0 = aB + 16
	goto i
ac:
	bo = aH
	goto ad
ae:
	m.G0 = A + 16
	m.StepsLeft = b
	return P
}
func Fn7447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cw, cx, cy, cz, cA, C, cB, cC, cD, cE, cF, cG, o, X, a6 int32
	var aw, ax, ay, cH, cI, cJ, cK, cL, cM, cN, k, cO, Y, cP, a7, a8 int32
	var a9, az, cQ, ba, aA, cR, cS, cT, cU, cV, aB, cW, cX, cY, L, bb int32
	var bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, be, c7, Z, aa, c8, bf int32
	var aC, c9, da, p, db, aD, bg, dc, bh, bi, dd, de, df, dg, dh, di int32
	var aE, dj, dk, dl, bj, dm, aF, dn, N, ab, do, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, h, bx, D, ac, c, by, dp, aG int32
	var dq, O, P, bz, bA, aH, l, d, e, bB, bC, bD, bE, bF, E, bG int32
	var bH, bI, bJ, bK, bL, F, G, H, I, aI, ad, ae, f, dr, aJ, ds int32
	var dt, du, dv, dw, aK, dx, dy, dz, Q, bM, bN, dA, dB, dC, dD, dE int32
	var dF, dG, bO, dH, bP, dI, af, ag, dJ, bQ, aL, dK, dL, q, dM, aM int32
	var bR, dN, bS, bT, dO, dP, dQ, dR, dS, dT, aN, dU, dV, dW, bU, bV int32
	var dX, R, dY, ah, dZ, d0, aO, d1, d2, d3, d4, d5, aP, d6, d7, d8 int32
	var S, bW, bX, d9, ea, eb, ec, ed, ee, ef, bY, eg, bZ, eh, ai, aj int32
	var ei, b0, aQ, ej, ek, r, el, aR, b1, em, b2, b3, en, eo, ep, eq int32
	var er, es, aS, et, eu, ev, b4, ew, b5, b6, ak, ex, T, ey, ez, eA int32
	var g, eB, eC, al, b7, am, an, eD, aT, eE, eF, eG, eH, eI, aU, eJ int32
	var eK, eL, U, b8, b9, eM, eN, eO, eP, eQ, eR, eS, ca, eT, cb, eU int32
	var ao, ap, eV, cc, aV, eW, eX, s, eY, aW, cd, eZ, ce, cf, e0, e1 int32
	var e2, e3, e4, e5, aX, e6, e7, e8, cg, e9, aq, fa, fb, fc, aY, fd int32
	var n, t, i, j, fe, ch, aZ, ci, ar, ff, as, cj, ck, cl, a0, at int32
	var fg, a1, fh, fi, fj, fk, fl, a2, fm, fn, fo, V, cm, cn, fp, fq int32
	var fr, fs, ft, fu, fv, co, fw, cp, fx, au, av, fy, cq, a3, fz, fA int32
	var u, fB, a4, cr, fC, cs, ct, fD, fE, fF, fG, fH, fI, a5, fJ, fK int32
	var fL, cu, fM, cv, fN, W, fO, v, w, x, y, z, A, B, fP, fQ int32
	var fR, fS, fT, fU, J, fV, fW, fX int32
	K = 0
	cw = m.G1
	if cw == 2 {
		goto k
	}
	o = l0
	X = l1
	a6 = K
	aw = K
	ax = K
	ay = K
l:
	cH = m.G1
	if cH == 2 {
		goto m
	}
	k = K
n:
	cO = m.G1
	if cO != 0 {
		goto o
	}
	Y = 3
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	az = X
r:
	cQ = m.G1
	ba = 0
	if base.B2i32(cQ == ba)|base.B2i32(k == ba) != 0 {
		goto s
	}
	aF = o
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	N = aF
	ab = az
v:
	do = m.G1
	if do == 0 {
		goto w
	}
	bs = N
	bt = ab
	bu = Y
	bv = aw
	bw = ax
	h = ay
x:
	bx = bs
	D = bt
	ac = bu
	c = bv
	by = bw
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp != 0 {
		goto z
	}
	aG = base.B2i32(D&1 == 0)
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	aI = aG
	ad = D
	ae = ac
	f = by
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	R = ae
E:
	dY = m.G1
	if dY != 0 {
		goto F
	}
	ah = base.B2i32(f+1073741824 < 0)
G:
	dZ = m.G1
	if ah|dZ != 0 {
		goto H
	}
	b6 = 1
	ak = f<<(uint(b6)%32) | b6
I:
	ex = m.G1
	if ex != 0 {
		goto J
	}
	T = 0
K:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	g = R
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	am = ak
	an = T
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
	aq = am
Q:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	aY = g
S:
	fd = m.G1
	if fd == 0 {
		W = aY
		goto d
	}
	n = aq
	t = an
	i = aY
	j = f
b:
	fe = m.G1
	if fe == 0 {
		goto T
	}
	ci = t
	ar = c
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	a0 = n
	at = i
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 6) != 0 {
		goto X
	}
	cv = a0
Y:
	fN = m.G1
	if fN == 0 {
		goto Z
	}
	W = at
d:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = cB
	X = cG
	a6 = cC
	aw = cD
	ax = cE
	ay = cF
	goto l
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = B
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = A
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	m.StepsLeft = b
	return 0
m:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	k = cN
	goto n
o:
	Y = a6
	goto p
q:
	switch X {
	case 0:
		W = Y
		goto d
	case 1:
	default:
		N = o
		ab = X
		goto v
	}
	a7 = 0
	a8 = base.B2i32(o+1073741824 < a7)
	if a8 != a7 {
		az = a8
		goto r
	}
	a9 = 1
	m.StepsLeft = b
	return o<<(uint(a9)%32) | a9
s:
	aA = 0
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	L = o
	bb = aA
	bc = aA
ac:
	cZ = m.G1
	if cZ == 2 {
		goto ad
	}
	bd = aA
ae:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
	Z = bb
	aa = bc
ag:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(bd == bf) != 0 {
		goto ah
	}
	p = Z
ai:
	db = m.G1
	if db == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dm = m.G1
	if dm == 1 {
		v = o
		w = az
		x = Y
		y = aw
		z = ax
		A = ay
		B = 0
		goto a
	}
	aF = bj
	goto t
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	cX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = cW
	bb = cX
	bc = cY
	goto ac
ak:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aa
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	bj = 0
	goto e
ad:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto ae
af:
	be = L >> 31
	c7 = *(*int32)(unsafe.Add(a, _consts[54]))
	Z = c7
	aa = be ^ L - be
	goto ag
ah:
	aC = 1
	m.StepsLeft = b - 1
	c9 = Fn4206(m, Z, aC, aC)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aC {
		goto ak
	}
	p = c9
	goto ai
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD&16384 != 0 {
		goto al
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aa
	bh = aD
	bi = 1
am:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bi
	if L < 0 {
		goto an
	}
ao:
	bj = p
	goto e
al:
	bg = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	bh = bg
	bi = aa
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = bh & -8193
	goto ao
u:
	m.StepsLeft = b
	return aF
w:
	bk = N >> 31
	bl = bk ^ N - bk
	bm = 1
	bn = ab & bm
	if bn != 0 {
		goto ap
	}
	bo = bm
aq:
	bp = 0
	bq = base.B2i32(bp <= N)
	br = base.B2i32(bn == bp)
	bs = bq
	bt = ab & -2
	bu = bl
	bv = bo
	bw = br
	h = bq | br
	goto x
ap:
	bo = bl
	goto aq
z:
	aG = bx
	goto A
B:
	if aG == 0 {
		goto ar
	}
	O = D
	P = ac
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(uint32(P+32768) <= 65535)
	if bz == 0 {
		goto at
	}
	bA = P * P
	aH = int32(uint32(O) >> 1)
	if O&2 == 0 {
		O = aH
		P = bA
		goto as
	}
	l = aH
	d = bA
	e = aH
au:
	bB = d + 1
	switch bB {
	case 0:
		goto av
	case 1:
		n = bB
		t = l
		i = d
		j = e
		goto b
	default:
	}
	if 0 < d {
		goto aw
	}
	bF = 0
	E = bF - d
	if bF < c {
		goto ax
	}
	bI = base.I32_div_u_s(int32(1073741823), E)
	bJ = base.B2i32(c < 0-bI)
	if c < 0-bI {
		F = bJ
		G = E
		H = d
		I = e
		goto c
	}
	n = bJ
	t = E
	i = d
	j = e
	goto b
c:
	aI = F
	ad = G
	ae = H
	f = I
	goto C
ar:
	l = D
	d = ac
	e = D
	goto au
at:
	F = bz
	G = O
	H = P
	I = O
	goto c
av:
	bC = base.B2i32(-1073741823 <= c)
	if -1073741823 <= c {
		n = bC
		t = l
		i = d
		j = e
		goto b
	}
	F = bC
	G = l
	H = -1
	I = e
	goto c
ay:
	bK = base.I32_div_u_s(int32(1073741824), d)
	bL = base.B2i32(0-bK <= c)
	if 0-bK <= c {
		n = bL
		t = l
		i = d
		j = e
		goto b
	}
	F = bL
	G = l
	H = d
	I = e
	goto c
aw:
	if c <= 0 {
		goto ay
	}
	bD = base.I32_div_u_s(int32(1073741823), d)
	bE = base.B2i32(uint32(c) <= uint32(bD))
	if uint32(c) <= uint32(bD) {
		n = bE
		t = l
		i = d
		j = e
		goto b
	}
	F = bE
	G = l
	H = d
	I = e
	goto c
ax:
	bG = base.I32_div_u_s(int32(1073741824), E)
	bH = base.B2i32(uint32(c) <= uint32(bG))
	if uint32(c) <= uint32(bG) {
		n = bH
		t = E
		i = d
		j = e
		goto b
	}
	F = bH
	G = E
	H = d
	I = e
	goto c
D:
	aJ = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	Q = ae
	bM = aJ
	bN = aJ
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	bO = aJ
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	af = bM
	ag = bN
aE:
	dJ = m.G1
	bQ = 0
	if base.B2i32(dJ == bQ)|base.B2i32(bO == bQ) != 0 {
		goto aF
	}
	q = af
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = 1
	dX = m.G1
	if dX == bV {
		v = aI
		w = ad
		x = ae
		y = c
		z = f
		A = h
		B = bV
		goto a
	}
	R = bU
	goto E
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aK)))
	dy = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	Q = dx
	bM = dy
	bN = dz
	goto aA
aI:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Q
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = ag
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	bU = 0
	goto f
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bO = dG
	goto aC
aD:
	bP = Q >> 31
	dI = *(*int32)(unsafe.Add(a, _consts[54]))
	af = dI
	ag = bP ^ Q - bP
	goto aE
aF:
	aL = 1
	m.StepsLeft = b - 1
	dK = Fn4206(m, af, aL, aL)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aL {
		goto aI
	}
	q = dK
	goto aG
aH:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM&16384 != 0 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ag
	bS = aM
	bT = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bT
	if Q < 0 {
		goto aL
	}
aM:
	bU = q
	goto f
aJ:
	bR = aM&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	bS = bR
	bT = ag
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(q))) = bS & -8193
	goto aM
F:
	ah = aI
	goto G
H:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(k == 2) != 0 {
		goto aN
	}
	b5 = ah
aO:
	ak = b5
	goto I
aN:
	aO = 0
	d1 = m.G1
	if d1 == 2 {
		goto aP
	}
	S = f
	bW = aO
	bX = aO
aQ:
	d9 = m.G1
	if d9 == 2 {
		goto aR
	}
	bY = aO
aS:
	eg = m.G1
	if eg == 0 {
		goto aT
	}
	ai = bW
	aj = bX
aU:
	ei = m.G1
	b0 = 0
	if base.B2i32(ei == b0)|base.B2i32(bY == b0) != 0 {
		goto aV
	}
	r = ai
aW:
	el = m.G1
	if el == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ew = m.G1
	if ew == 1 {
		v = ah
		w = ad
		x = R
		y = c
		z = f
		A = h
		B = 2
		goto a
	}
	b5 = b4
	goto aO
aP:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 12
	d5 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	S = d6
	bW = d7
	bX = d8
	goto aQ
aY:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = S
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aj
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	b4 = 0
	goto g
aR:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bY = ef
	goto aS
aT:
	bZ = S >> 31
	eh = *(*int32)(unsafe.Add(a, _consts[54]))
	ai = eh
	aj = bZ ^ S - bZ
	goto aU
aV:
	aQ = 1
	m.StepsLeft = b - 1
	ej = Fn4206(m, ai, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == aQ {
		goto aY
	}
	r = ej
	goto aW
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if aR&16384 != 0 {
		goto aZ
	}
	em = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aj
	b2 = aR
	b3 = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = b3
	if S < 0 {
		goto a1
	}
a2:
	b4 = r
	goto g
aZ:
	b1 = aR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	b2 = b1
	b3 = aj
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(r))) = b2 & -8193
	goto a2
J:
	T = ad
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn4301(m, R, ak)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		v = ak
		w = T
		x = R
		y = c
		z = f
		A = h
		B = 3
		goto a
	}
	g = ez
	goto M
N:
	if g == 0 {
		al = T
		goto h
	}
	if g&3 != 0 {
		al = T
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	al = base.B2i32(eC&31 == 4)
h:
	if al != 0 {
		W = g
		goto d
	}
	if c == 1 {
		W = g
		goto d
	}
	if h != 0 {
		goto a3
	}
	b7 = 0 - c
a4:
	am = b7
	an = al
	goto O
a3:
	b7 = c
	goto a4
P:
	aT = 0
	eE = m.G1
	if eE == 2 {
		goto a5
	}
	U = am
	b8 = aT
	b9 = aT
a6:
	eM = m.G1
	if eM == 2 {
		goto a7
	}
	ca = aT
a8:
	eT = m.G1
	if eT == 0 {
		goto a9
	}
	ao = b8
	ap = b9
ba:
	eV = m.G1
	cc = 0
	if base.B2i32(eV == cc)|base.B2i32(ca == cc) != 0 {
		goto bb
	}
	s = ao
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e9 = m.G1
	if e9 == 1 {
		v = am
		w = an
		x = g
		y = c
		z = f
		A = h
		B = 4
		goto a
	}
	aq = cg
	goto Q
a5:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 12
	eI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	eK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	U = eJ
	b8 = eK
	b9 = eL
	goto a6
be:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ap
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	cg = 0
	goto i
a7:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ca = eS
	goto a8
a9:
	cb = U >> 31
	eU = *(*int32)(unsafe.Add(a, _consts[54]))
	ao = eU
	ap = cb ^ U - cb
	goto ba
bb:
	aV = 1
	m.StepsLeft = b - 1
	eW = Fn4206(m, ao, aV, aV)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == aV {
		goto be
	}
	s = eW
	goto bc
bd:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if aW&16384 != 0 {
		goto bf
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ap
	ce = aW
	cf = 1
bg:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = cf
	if U < 0 {
		goto bh
	}
bi:
	cg = s
	goto i
bf:
	cd = aW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	ce = cd
	cf = ap
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(s))) = ce & -8193
	goto bi
R:
	m.StepsLeft = b - 1
	fb = Fn4286(m, aq, g)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		v = aq
		w = an
		x = g
		y = c
		z = f
		A = h
		B = 5
		goto a
	}
	aY = fb
	goto S
T:
	ch = i * c
	aZ = j - 1
	if aZ != 0 {
		bx = n
		D = aZ
		ac = i
		c = ch
		by = j
		goto y
	}
	ci = aZ
	ar = ch
	goto U
V:
	if h != 0 {
		goto bj
	}
	as = 0 - ar
bk:
	cj = 0
	ck = base.B2i32(as+1073741824 < cj)
	if ck == cj {
		goto bl
	}
	a0 = ck
	at = as
	goto W
bj:
	as = ar
	goto bk
bl:
	cl = 1
	m.StepsLeft = b
	return as<<(uint(cl)%32) | cl
X:
	a1 = 0
	fh = m.G1
	if fh == 2 {
		goto bm
	}
	V = at
	cm = a1
	cn = a1
bn:
	fp = m.G1
	if fp == 2 {
		goto bo
	}
	co = a1
bp:
	fw = m.G1
	if fw == 0 {
		goto bq
	}
	au = cm
	av = cn
br:
	fy = m.G1
	cq = 0
	if base.B2i32(fy == cq)|base.B2i32(co == cq) != 0 {
		goto bs
	}
	u = au
bt:
	fB = m.G1
	if fB == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fM = m.G1
	if fM == 1 {
		v = a0
		w = ci
		x = at
		y = ar
		z = j
		A = h
		B = 6
		goto a
	}
	cv = cu
	goto Y
bm:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	fn = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	V = fm
	cm = fn
	cn = fo
	goto bn
bv:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = av
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	cu = 0
	goto j
bo:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	co = fv
	goto bp
bq:
	cp = V >> 31
	fx = *(*int32)(unsafe.Add(a, _consts[54]))
	au = fx
	av = cp ^ V - cp
	goto br
bs:
	a3 = 1
	m.StepsLeft = b - 1
	fz = Fn4206(m, au, a3, a3)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == a3 {
		goto bv
	}
	u = fz
	goto bt
bu:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a4&16384 != 0 {
		goto bw
	}
	fC = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = av
	cs = a4
	ct = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ct
	if V < 0 {
		goto by
	}
bz:
	cu = u
	goto j
bw:
	cr = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	cs = cr
	ct = av
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(u))) = cs & -8193
	goto bz
Z:
	m.StepsLeft = b
	return cv
aa:
	m.StepsLeft = b
	return W
}
func Fn7693(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cw, cx, cy, cz, cA, t, cB, cC, cD, cE, cF, cG, f, a8, a9 int32
	var ba, ar, A, cH, cI, cJ, cK, cL, cM, cN, g, cO, cP, bb, cQ, I int32
	var B, d, cR, bc, as, cS, cT, cU, cV, cW, J, cX, cY, cZ, c0, K int32
	var at, au, av, c1, c2, c3, c4, c5, c6, c7, c8, bd, be, c9, da, bf int32
	var db, dc, dd, de, df, dg, dh, L, di, dj, dk, bg, dl, c, dm, dn int32
	var p, bh, do, dp, bi, dq, aw, dr, ax, ds, ay, dt, u, du, bj, bk int32
	var az, dv, bl, C, N, dw, bm, aA, dx, bn, bo, O, P, aB, dy, dz int32
	var dA, bp, bq, br, dB, bs, dC, bt, bu, bv, bw, bx, by, dD, bz, e int32
	var v, bA, q, dE, aC, Q, r, dF, bB, D, dG, R, dH, S, dI, dJ int32
	var dK, dL, dM, T, dN, dO, dP, dQ, aD, bC, bD, bE, dR, dS, dT, dU int32
	var dV, dW, dX, aE, dY, dZ, aF, d0, U, V, aG, W, d1, bF, d2, d3 int32
	var X, d4, d5, bG, bH, d6, d7, bI, d8, bJ, bK, d9, bL, bM, ea, eb int32
	var ec, ed, ee, ef, Y, eg, eh, ei, bN, ej, aH, ek, Z, el, aa, em int32
	var en, eo, ep, eq, E, er, es, et, eu, ev, aI, ab, bO, aJ, bP, ew int32
	var ex, ey, ez, eA, eB, eC, aK, eD, bQ, aL, aM, aN, eE, bR, eF, eG int32
	var w, eH, bS, eI, eJ, bT, aO, eK, bU, eL, eM, bV, bW, bX, eN, eO int32
	var eP, eQ, eR, eS, F, eT, eU, eV, bY, eW, ac, eX, ad, eY, bZ, eZ int32
	var e0, e1, e2, e3, ae, e4, e5, e6, e7, af, aP, aQ, b0, e8, e9, fa int32
	var fb, fc, fd, fe, b1, ff, fg, aR, fh, b2, aS, fi, fj, b3, fk, fl int32
	var fm, fn, fo, fp, fq, ag, fr, fs, ft, b4, fu, aT, fv, h, aU, b5 int32
	var fw, b6, x, fx, aV, ah, fy, ai, fz, fA, fB, fC, fD, aj, fE, fF int32
	var fG, fH, aW, b7, b8, b9, fI, fJ, fK, fL, fM, fN, fO, aX, fP, fQ int32
	var aY, fR, ak, al, aZ, am, fS, ca, fT, fU, an, fV, fW, cb, cc, fX int32
	var fY, cd, fZ, ce, cf, f0, cg, ch, f1, f2, f3, f4, f5, f6, ao, f7 int32
	var f8, f9, ci, ga, a0, gb, gc, ap, gd, ge, gf, gg, gh, G, gi, gj int32
	var gk, gl, gm, a1, aq, cj, a2, ck, gn, gp, gq, gr, gs, gt, gu, a3 int32
	var gv, cl, a4, a5, a6, gw, cm, gx, gy, y, gz, cn, gA, gB, co, a7 int32
	var gC, cp, gD, gE, cq, cr, cs, gF, gG, gH, gI, gJ, gK, H, gL, gM int32
	var gN, ct, gO, cu, cv, gP, i, j, k, l, n, o, gQ, gR, gS, gT int32
	var gU, gV, z, gW, gX, gY int32
	s = 0
	cw = m.G1
	if cw == 2 {
		goto q
	}
	f = l0
	a8 = s
	a9 = s
	ba = s
	ar = s
	A = s
r:
	cH = m.G1
	if cH == 2 {
		goto s
	}
	g = s
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	I = a8
	B = a9
	d = ba
v:
	cR = m.G1
	bc = 0
	if base.B2i32(cR == bc)|base.B2i32(g == bc) != 0 {
		goto w
	}
	c = I
x:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto y
	}
	p = base.B2i32(c&-9 != 2)
z:
	if p != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	ax = A
D:
	ds = m.G1
	if ds != 0 {
		goto E
	}
	ay = base.B2i32(c == 0)
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	O = f
	P = ay
	aB = p
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	bp = O
	bq = P
	br = aB
L:
	dB = m.G1
	if dB != 0 {
		goto M
	}
	bs = c + 12
	dC = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = bs
	bu = dC
N:
	bv = bp
	bw = bt
	bx = br
	by = bu
O:
	dD = m.G1
	if dD != 0 {
		goto P
	}
	bz = c
Q:
	e = bv
	v = bz
	bA = bx
	q = by
R:
	dE = m.G1
	if dE == 0 {
		goto S
	}
	Q = c
	r = bA
T:
	dF = m.G1
	if dF == 0 {
		goto U
	}
	R = Q
V:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
	aH = R
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	Z = aH
Z:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
	ac = Z
ab:
	eX = m.G1
	if eX == 0 {
		goto ac
	}
	ad = v
ad:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	aT = e
af:
	fv = m.G1
	if fv == 0 {
		cv = aT
		goto ag
	}
	h = aT
	aU = ac
	b5 = ad
ah:
	fw = m.G1
	if fw == 0 {
		goto ai
	}
	aV = aU
	ah = b5
aj:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	a0 = aV
al:
	gb = m.G1
	if gb == 0 {
		goto am
	}
an:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
	cu = h
ap:
	cv = cu
ag:
	gP = m.G1
	if gP == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = cB
	a8 = cG
	a9 = cC
	ba = cD
	ar = cE
	A = cF
	goto r
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = o
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 24
	m.StepsLeft = b
	return 0
s:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	g = cN
	goto t
u:
	cP = m.G0
	bb = cP - 48
	m.G0 = bb
	cQ = *(*int32)(unsafe.Add(a, _consts[84]))
	I = cQ
	B = 2
	d = bb
	goto v
w:
	as = 0
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	K = f
	at = I
	au = as
	av = as
as:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto at
	}
	bd = as
au:
	if base.B2i32(c1 == 0)|base.B2i32(bd == 0) != 0 {
		goto av
	}
	bf = K
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		i = f
		j = I
		k = B
		l = ar
		n = A
		o = 0
		goto a
	}
	c = bg
	goto x
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cX
	at = cY
	au = cZ
	av = c0
	goto as
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = be
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bg = 0
	goto f
at:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bd = c8
	goto au
av:
	be = 0
	m.StepsLeft = b - 1
	c9 = Fn10883(m, K, at, au, av, 10, be)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ay
	}
	bf = c9
	goto aw
ax:
	bg = bf
	goto f
y:
	p = ar
	goto z
A:
	bh = dm
	goto B
C:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 1) != 0 {
		goto az
	}
	aw = A
aA:
	dr = m.G1
	if dr == 0 {
		e = f
		v = B
		bA = p
		q = aw
		goto R
	}
	ax = aw
	goto D
az:
	m.StepsLeft = b - 1
	dp = Fn10710(m, f)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dq = m.G1
	if dq == bi {
		i = f
		j = c
		k = B
		l = p
		n = A
		o = bi
		goto a
	}
	aw = dp
	goto aA
E:
	ay = B
	goto F
G:
	if ay != 0 {
		az = p
		goto e
	}
	if c&3 != 0 {
		az = p
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	du = base.B2i32(u&31 != 7)
	if u&31 != 7 {
		az = du
		goto e
	}
	bj = base.B2i32(u&8192 == 0)
	if u&8192 == 0 {
		bp = f
		bq = u
		br = bj
		goto L
	}
	bk = int32(uint32(u) >> 15)
	bv = f
	bw = bk
	bx = bj
	by = bk & 127
	goto O
e:
	dv = *(*int32)(unsafe.Add(a, _consts[76]))
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	C = c + 4
b:
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if N == 0 {
		goto aB
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if dw&8220 != 0 {
		goto aC
	}
	bn = N
aD:
	bo = bn
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bo
	O = dv
	P = d + 32
	aB = az
	goto H
g:
	switch c {
	case 0:
		C = 28510356
		goto b
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if c&1 != 0 {
		goto aH
	}
	bl = 28511836
aI:
	C = bl
	goto b
aG:
	C = 28510352
	goto b
aF:
	C = 28510348
	goto b
aH:
	bl = 28510284
	goto aI
aB:
	bo = 0
	goto aE
aC:
	bm = N
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bm+20)))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if dx&8220 != 0 {
		bm = aA
		goto aJ
	}
	bn = aA
	goto aD
I:
	m.StepsLeft = b - 1
	Fn5068(m, O, 25386778, P)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = O
		j = c
		k = P
		l = aB
		n = ax
		o = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bt = bq
	bu = ax
	goto N
P:
	bz = bw
	goto Q
S:
	aC = 0
	Q = base.B2i32(e == aC) | base.B2i32(e&3 != aC)
	r = base.B2i32(q == aC)
	goto T
U:
	if r != 0 {
		h = e
		aU = Q
		b5 = v
		goto ah
	}
	if Q == 0 {
		goto aK
	}
	switch e {
	case 0:
		D = 28510356
		goto c
	default:
	case 2:
		goto aL
	case 6:
		goto aM
	}
	if e&1 != 0 {
		goto aN
	}
	bB = 28511836
aO:
	D = bB
c:
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	R = dG
	goto V
aK:
	D = e + 4
	goto c
aM:
	D = 28510352
	goto c
aL:
	D = 28510348
	goto c
aN:
	bB = 28510284
	goto aO
W:
	S = 0
	dI = m.G1
	if dI == 2 {
		goto aP
	}
	aD = R
	bC = S
	bD = S
	bE = S
aQ:
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	aE = S
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	U = aD
	V = bC
	aG = bD
	W = bE
aU:
	d1 = m.G1
	bF = 0
	if base.B2i32(d1 == bF)|base.B2i32(aE == bF) != 0 {
		goto aV
	}
	X = U
aW:
	d4 = m.G1
	d5 = m.G1
	if d5 != 0 {
		goto aX
	}
	bG = base.B2i32(X == 2)
aY:
	if bG != 0 {
		goto aZ
	}
	bH = 1
a0:
	if bH != 0 {
		goto a1
	}
	bK = V
a2:
	d9 = m.G1
	if d9 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ej = m.G1
	if ej == 1 {
		i = e
		j = R
		k = v
		l = r
		n = q
		o = 3
		goto a
	}
	aH = bN
	goto X
aP:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aD = dN
	bC = dP
	bD = dQ
	bE = dO
	goto aQ
i:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bM
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	bN = 0
	goto h
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aE = dX
	goto aS
aT:
	dZ = m.G0
	aF = dZ - 16
	m.G0 = aF
	m.StepsLeft = b - 1
	d0 = Fn7610(m, aD)
	a = m.M
	b = m.StepsLeft
	U = d0
	V = 2
	aG = aF
	W = aF + 15
	goto aU
aV:
	m.StepsLeft = b - 1
	d2 = Fn10593(m, U, W, 4945)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bL = U
		bM = 0
		goto i
	}
	X = d2
	goto aW
aX:
	bG = W
	goto aY
aZ:
	bH = d4
	goto a0
a1:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aE == 1) != 0 {
		goto a4
	}
	bJ = V
a5:
	bK = bJ
	goto a2
a4:
	m.StepsLeft = b - 1
	d7 = Fn9547(m, X)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d8 = m.G1
	if d8 == bI {
		bL = X
		bM = bI
		goto i
	}
	bJ = d7
	goto a5
a3:
	m.G0 = aG + 16
	bN = bK
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	Z = d + 16
	goto Z
aa:
	aa = 0
	em = m.G1
	if em == 2 {
		goto a6
	}
	aI = 25224233
	ab = Z
	bO = aa
	aJ = aa
	bP = aa
a7:
	ew = m.G1
	if ew == 2 {
		goto a8
	}
	aK = aa
a9:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	aM = bO
	aN = bP
bb:
	eE = m.G1
	bR = 0
	if base.B2i32(eE == bR)|base.B2i32(aK == bR) != 0 {
		goto bc
	}
	w = aM
bd:
	eH = m.G1
	if eH == 0 {
		goto be
	}
	aO = aJ
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aK == 1) != 0 {
		goto bg
	}
bh:
	eM = m.G1
	if eM == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eW = m.G1
	if eW == 1 {
		i = e
		j = Z
		k = v
		l = r
		n = q
		o = 4
		goto a
	}
	ac = bY
	goto ab
a6:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 20
	eq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	es = *(*int32)(unsafe.Add(a, uint32(E)+8))
	et = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aI = er
	ab = ev
	bO = es
	aJ = et
	bP = eu
	goto a7
k:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bX
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aN
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	bY = 0
	goto j
a8:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aK = eC
	goto a9
ba:
	bQ = m.G0
	aL = bQ - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ab
	aM = bQ
	aN = aL
	goto bb
bc:
	m.StepsLeft = b - 1
	eF = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bV = aM
		bW = aJ
		bX = 0
		goto k
	}
	w = eF
	goto bd
be:
	bS = w + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if eI&32 != 0 {
		goto bj
	}
	bT = bS
bk:
	aO = bT
	goto bf
bj:
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eJ
	goto bk
bg:
	m.StepsLeft = b - 1
	Fn9396(m, w, aO, aI, ab)
	a = m.M
	b = m.StepsLeft
	bU = 1
	eL = m.G1
	if eL == bU {
		bV = w
		bW = aO
		bX = bU
		goto k
	}
	goto bh
bi:
	m.G0 = aN + 16
	bY = w
	goto j
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	ad = d + 40
	goto ad
ae:
	bZ = 0
	eZ = m.G1
	if eZ == 2 {
		goto bl
	}
	af = 3799
	aP = e
	aQ = ad
	b0 = bZ
bm:
	e8 = m.G1
	if e8 == 2 {
		goto bn
	}
	b1 = bZ
bo:
	ff = m.G1
	if ff == 0 {
		goto bp
	}
	aR = b0
bq:
	fh = m.G1
	b2 = 0
	if base.B2i32(fh == b2)|base.B2i32(b1 == b2) != 0 {
		goto br
	}
	b3 = af
bs:
	fk = m.G1
	if fk == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		i = e
		j = ac
		k = ad
		l = r
		n = q
		o = 5
		goto a
	}
	aT = b4
	goto af
bl:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = e4
	aP = e5
	aQ = e6
	b0 = e7
	goto bm
bu:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = aS
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aR
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	b4 = 0
	goto l
bn:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	b1 = fe
	goto bo
bp:
	m.StepsLeft = b - 1
	fg = Fn5289(m)
	a = m.M
	b = m.StepsLeft
	aR = fg
	goto bq
br:
	aS = 0
	m.StepsLeft = b - 1
	fi = Fn10240(m, af, aP, aS, aQ, aS, aR)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bu
	}
	b3 = fi
	goto bs
bt:
	b4 = b3
	goto l
ai:
	if aU == 0 {
		goto bv
	}
	switch h {
	case 0:
		x = 28510356
		goto d
	default:
	case 2:
		goto bw
	case 6:
		goto bx
	}
	if h&1 != 0 {
		goto by
	}
	b6 = 28511836
bz:
	x = b6
d:
	fx = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = x
	ah = fx
	goto aj
bv:
	x = h + 4
	goto d
bx:
	x = 28510352
	goto d
bw:
	x = 28510348
	goto d
by:
	b6 = 28510284
	goto bz
ak:
	ai = 0
	fz = m.G1
	if fz == 2 {
		goto bA
	}
	aW = ah
	b7 = ai
	b8 = ai
	b9 = ai
bB:
	fI = m.G1
	if fI == 2 {
		goto bC
	}
	aX = ai
bD:
	fP = m.G1
	if fP == 0 {
		goto bE
	}
	ak = aW
	al = b7
	aZ = b8
	am = b9
bF:
	fS = m.G1
	ca = 0
	if base.B2i32(fS == ca)|base.B2i32(aX == ca) != 0 {
		goto bG
	}
	an = ak
bH:
	fV = m.G1
	fW = m.G1
	if fW != 0 {
		goto bI
	}
	cb = base.B2i32(an == 2)
bJ:
	if cb != 0 {
		goto bK
	}
	cc = 1
bL:
	if cc != 0 {
		goto bM
	}
	cf = al
bN:
	f0 = m.G1
	if f0 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ga = m.G1
	if ga == 1 {
		i = h
		j = aV
		k = ah
		l = r
		n = q
		o = 6
		goto a
	}
	a0 = ci
	goto al
bA:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aj)))
	fF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aW = fE
	b7 = fG
	b8 = fH
	b9 = fF
	goto bB
n:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = ch
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = cg
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 16
	ci = 0
	goto m
bC:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aX = fO
	goto bD
bE:
	fQ = m.G0
	aY = fQ - 16
	m.G0 = aY
	m.StepsLeft = b - 1
	fR = Fn7610(m, aW)
	a = m.M
	b = m.StepsLeft
	ak = fR
	al = 2
	aZ = aY
	am = aY + 15
	goto bF
bG:
	m.StepsLeft = b - 1
	fT = Fn10593(m, ak, am, 4945)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cg = ak
		ch = 0
		goto n
	}
	an = fT
	goto bH
bI:
	cb = am
	goto bJ
bK:
	cc = fV
	goto bL
bM:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aX == 1) != 0 {
		goto bP
	}
	ce = al
bQ:
	cf = ce
	goto bN
bP:
	m.StepsLeft = b - 1
	fY = Fn9547(m, an)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fZ = m.G1
	if fZ == cd {
		cg = an
		ch = cd
		goto n
	}
	ce = fY
	goto bQ
bO:
	m.G0 = aZ + 16
	ci = cf
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	goto an
ao:
	ap = 0
	gd = m.G1
	if gd == 2 {
		goto bR
	}
	a1 = 25331579
	aq = d
	cj = ap
	a2 = ap
	ck = ap
bS:
	gn = m.G1
	if gn == 2 {
		goto bT
	}
	a3 = ap
bU:
	gv = m.G1
	if gv == 0 {
		goto bV
	}
	a5 = cj
	a6 = ck
bW:
	gw = m.G1
	cm = 0
	if base.B2i32(gw == cm)|base.B2i32(a3 == cm) != 0 {
		goto bX
	}
	y = a5
bY:
	gz = m.G1
	if gz == 0 {
		goto bZ
	}
	a7 = a2
b0:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(a3 == 1) != 0 {
		goto b1
	}
b2:
	gE = m.G1
	if gE == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gO = m.G1
	if gO == 1 {
		i = h
		j = a0
		k = ah
		l = r
		n = q
		o = 7
		goto a
	}
	cu = ct
	goto ap
bR:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 20
	gh = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(G)))
	gj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a1 = gi
	aq = gm
	cj = gj
	a2 = gk
	ck = gl
	goto bS
p:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = cs
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a6
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 20
	ct = 0
	goto o
bT:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	a3 = gu
	goto bU
bV:
	cl = m.G0
	a4 = cl - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aq
	a5 = cl
	a6 = a4
	goto bW
bX:
	m.StepsLeft = b - 1
	gx = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		cq = a5
		cr = a2
		cs = 0
		goto p
	}
	y = gx
	goto bY
bZ:
	cn = y + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gA&32 != 0 {
		goto b4
	}
	co = cn
b5:
	a7 = co
	goto b0
b4:
	gB = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = gB
	goto b5
b1:
	m.StepsLeft = b - 1
	Fn9396(m, y, a7, a1, aq)
	a = m.M
	b = m.StepsLeft
	cp = 1
	gD = m.G1
	if gD == cp {
		cq = y
		cr = a7
		cs = cp
		goto p
	}
	goto b2
b3:
	m.G0 = a6 + 16
	ct = y
	goto o
aq:
	m.G0 = d + 48
	m.StepsLeft = b
	return cv
}
func Fn7944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, Y, Z, aa, ab, ac, l, ad, ae, af, ag, ah, h, t, d, u int32
	var E, ai, aj, ak, al, am, an, ao, j, ap, H, aq, v, k, ar, I int32
	var J, as, at, i, au, w, av, aw, x, ax, F, ay, y, az, aA, aB int32
	var g, aC, K, L, aD, aE, b, N, O, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, P, aN, z, A, aO, aP, aQ, e, aR, G, Q, R, aS, aT, aU int32
	var B, C, aV, S, aW, aX, f, aY, T, U, aZ, a0, n, o, p, q int32
	var r, a1, a2, a3, a4, a5, a6, s, a7, a8, a9 int32
	var V, ba, bb, bc, bd, be, bf, W, bg, bh, X, bi, bj int64
	D = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	h = l0
	t = l1
	d = l2
	u = D
	E = D
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	j = D
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	v = t
	k = E
g:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(j == I) != 0 {
		goto h
	}
	i = u
i:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
	x = v
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	y = x
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 2) != 0 {
		goto n
	}
	g = y
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	b = g
	N = i
	O = k
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	z = N
	A = O
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 3) != 0 {
		goto t
	}
	e = z
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	B = h
	C = b
w:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 4) != 0 {
		goto x
	}
	f = C
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = ad
	t = ah
	d = ae
	u = af
	E = ag
	goto c
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = r
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = c
	return 0
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	j = ao
	goto e
f:
	if t != 0 {
		b = t
		N = u
		O = E
		goto q
	}
	H = h + 156
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	v = H
	k = aq
	goto g
h:
	J = 1
	m.StepsLeft = c - 1
	as = Fn5646(m, J, 16)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == J {
		n = h
		o = v
		p = u
		q = k
		r = 0
		goto a
	}
	i = as
	goto i
j:
	w = 1
	m.StepsLeft = c - 1
	av = Fn5646(m, w, w)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == w {
		n = h
		o = v
		p = i
		q = k
		r = w
		goto a
	}
	x = av
	goto k
l:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	ay = *(*int32)(unsafe.Add(a, uint32(h+204)))
	y = ay
	goto m
n:
	m.StepsLeft = c - 1
	aA = Fn7398(m, y, 65, 28, 4)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		n = h
		o = y
		p = i
		q = k
		r = 2
		goto a
	}
	g = aA
	goto o
p:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = V
	*(*int64)(unsafe.Add(a, uint32(g+12))) = V
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 16640
	ba = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = bb
	*(*int32)(unsafe.Add(a, uint32(g+24))) = i
	K = h + 208
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = L
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD&32767 | aE<<15
	m.StepsLeft = c
	return g
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	switch int32(uint32(aG)>>8)&127 - 63 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	P = h + 204
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	z = aN
	A = P
	goto s
B:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK&-32513 | 16896
	be = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bf
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL&32767 | aM<<15
	m.StepsLeft = c
	return b
A:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH&-32513 | 16640
	bc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bd
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI&32767 | aJ<<15
	m.StepsLeft = c
	return b
t:
	m.StepsLeft = c - 1
	aP = Fn7398(m, z, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		n = h
		o = b
		p = z
		q = A
		r = 3
		goto a
	}
	e = aP
	goto u
v:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = W
	*(*int64)(unsafe.Add(a, uint32(e+12))) = W
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	bg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bh
	G = h + 208
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + R
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = R
	*(*int32)(unsafe.Add(a, uint32(e+24))) = b
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = Q
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aT&32767 | aS<<15
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	B = G
	C = aU
	goto w
x:
	S = 4
	m.StepsLeft = c - 1
	aW = Fn7398(m, C, 66, 36, S)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = B
		o = C
		p = e
		q = A
		r = S
		goto a
	}
	f = aW
	goto y
z:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = X
	*(*int64)(unsafe.Add(a, uint32(f+12))) = X
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 16896
	bi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bj
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = T + U
	*(*int32)(unsafe.Add(a, uint32(f+32))) = e
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+20))) = T
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ&32767 | a0<<15
	*(*int32)(unsafe.Add(a, uint32(f+28))) = U
	m.StepsLeft = c
	return f
}
func Fn8086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, am, o, an int32
	var p, bd, be, bf, bg, bh, bi, bj, e, bk, bl, ao, bm, O, f, bn int32
	var bo, P, Q, ap, aq, ar, bp, as, bq, br, u, bs, at, bt, au, bu int32
	var bv, bw, bx, by, bz, bA, E, bB, bC, bD, bE, bF, bG, bH, bI, av int32
	var aw, bJ, bK, ax, bL, bM, bN, bO, bP, bQ, ay, bR, bS, bT, bU, bV int32
	var az, bW, v, bX, bY, aA, bZ, R, b0, b1, b2, S, b3, aB, T, b4 int32
	var b5, aC, F, aD, aE, aF, b6, b7, aG, aH, b8, aI, b9, G, U, q int32
	var ca, V, cb, cc, cd, ce, cf, w, cg, ch, ci, cj, ck, W, X, H int32
	var aJ, aK, cl, cm, cn, co, cp, cq, cr, aL, cs, ct, Y, aM, cu, cv int32
	var cw, Z, aa, cx, aN, cy, cz, aO, cA, cB, cC, cD, cE, cF, cG, x int32
	var cH, cI, cJ, aP, cK, d, cL, aQ, cM, cN, y, cO, cP, cQ, I, cR int32
	var ab, ac, cS, cT, ad, cU, z, cV, cW, aR, J, K, cX, cY, cZ, c0 int32
	var aS, c1, n, aT, ae, af, c2, c3, L, c4, ag, c5, c6, c7, c8, c9 int32
	var A, da, db, dc, dd, de, ah, ai, N, aU, aV, df, dg, dh, di, dj int32
	var dk, dl, aW, dm, dn, aj, aX, do, dp, dq, ak, al, dr, aY, ds, dt int32
	var aZ, du, dv, dw, dx, dy, dz, dA, B, dB, dC, dD, a0, dE, g, dF int32
	var a1, dG, dH, r, dI, dJ, dK, a2, dL, dM, C, dN, h, i, j, k int32
	var l, dO, dP, dQ, dR, dS, dT, D, dU, dV, dW int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	c = l0
	am = s
	o = s
	an = s
	p = s
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	e = s
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	O = am
	f = an
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	u = O
o:
	bs = m.G1
	if u != 0 {
		goto p
	}
	at = 1
q:
	if at != 0 {
		goto r
	}
	R = u
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	S = R
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	G = S
	U = o
	q = p
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	d = G
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	I = U
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	ac = I
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	ad = ac
d:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	J = c
	K = ad
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
c:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	n = J
	aT = d
	ae = K
	af = q
L:
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	L = aT
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
	g = L
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	a2 = ae
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
T:
	C = g
b:
	dN = m.G1
	if dN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	am = bc
	o = a9
	an = ba
	p = bb
	goto i
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = l
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	e = bj
	goto k
l:
	bl = m.G0
	ao = bl - 16
	m.G0 = ao
	bm = *(*int32)(unsafe.Add(a, _consts[61]))
	O = bm
	f = ao
	goto m
n:
	if O == 0 {
		goto V
	}
W:
	br = *(*int32)(unsafe.Add(a, _consts[85]))
	u = br
	goto o
V:
	bo = m.G0
	P = 16
	Q = bo - P
	m.G0 = Q
	m.StepsLeft = b - 1
	ap = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq+P)))
	as = *(*int32)(unsafe.Add(a, uint32(bp+32)))
	m.G0 = Q + P
	bq = base.B2i32(base.B2i32(as == ar) == 0)
	if base.B2i32(as == ar) == 0 {
		n = c
		aT = bq
		ae = o
		af = p
		goto L
	}
	goto W
p:
	at = bs
	goto q
r:
	bt = m.G1
	au = 0
	if base.B2i32(bt == au)|base.B2i32(e == au) != 0 {
		goto X
	}
	v = u
Y:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
aa:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 1) != 0 {
		goto ab
	}
ac:
	R = v
	goto s
X:
	bu = m.G1
	if bu == 2 {
		goto ad
	}
	E = 67
ae:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto af
	}
	av = 0
ag:
	if base.B2i32(bB == 0)|base.B2i32(av == 0) != 0 {
		goto ah
	}
	ax = E
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = m.G1
	if bW == 1 {
		h = c
		i = u
		j = o
		k = p
		l = 0
		goto a
	}
	v = az
	goto Y
ad:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	E = bA
	goto ae
ak:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ay
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = E
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ay
	az = 0
	goto e
af:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	av = bI
	goto ag
ah:
	aw = 0
	m.StepsLeft = b - 1
	bJ = Fn3996(m, aw, E)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ak
	}
	ax = bJ
	goto ai
aj:
	az = ax
	goto e
Z:
	*(*int32)(unsafe.Add(a, _consts[85])) = v
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4013(m, v, 66, 2)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		h = c
		i = v
		j = o
		k = p
		l = aA
		goto a
	}
	goto ac
t:
	m.StepsLeft = b - 1
	b1 = Fn9970(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = c
		i = R
		j = o
		k = p
		l = 2
		goto a
	}
	S = b1
	goto u
v:
	aB = base.I32_rem_u_s(S, int32(67))
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if b4&32 != 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T+20)))
	aC = b5
am:
	F = *(*int32)(unsafe.Add(a, uint32(aB<<2+aC)))
	aD = 0
	aE = base.B2i32(F&-3 == aD)
	if aE == aD {
		goto an
	}
	aI = aE
ao:
	b9 = *(*int32)(unsafe.Add(a, _consts[75]))
	G = b9
	U = aI
	q = aB
	goto w
al:
	aC = T + 12
	goto am
an:
	aF = F + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if b6&1 != 0 {
		goto ap
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b7
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	b8 = base.B2i32(aH == c)
	if aH == c {
		C = F
		goto b
	}
	aI = b8
	goto ao
ap:
	aG = aF
	goto aq
x:
	V = 0
	cb = m.G1
	if cb == 2 {
		goto ar
	}
	W = G
	X = 8
	H = 27859616
	aJ = V
	aK = V
as:
	cl = m.G1
	if cl == 2 {
		goto at
	}
	aL = V
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	Z = aJ
	aa = aK
aw:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)|base.B2i32(aL == aN) != 0 {
		goto ax
	}
	aO = H
ay:
	cA = m.G1
	if cA == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		h = c
		i = G
		j = U
		k = q
		l = 3
		goto a
	}
	d = aP
	goto y
ar:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+16))
	W = cg
	X = ch
	H = ci
	aJ = ck
	aK = cj
	goto as
aA:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	aP = 0
	goto f
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aL = cr
	goto au
av:
	ct = m.G0
	Y = ct - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aM = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aM
	cu = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	Z = cw
	aa = Y
	goto aw
ax:
	m.StepsLeft = b - 1
	cy = Fn5645(m, Z, W, X, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aA
	}
	aO = cy
	goto ay
az:
	m.G0 = aa + 16
	aP = aO
	goto f
z:
	aQ = d + 20
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cM&1 == 0 {
		goto aB
	}
	y = aQ
aC:
	cO = 2
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(y+4))) = c
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cQ = cP | 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cQ)
	I = base.B2i32(c == 0)
	goto A
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = cN
	goto aC
B:
	if I != 0 {
		ad = I
		goto d
	}
	ab = c & 3
	if ab != 0 {
		ad = ab
		goto d
	}
	ac = ab
	goto C
D:
	m.StepsLeft = b - 1
	Fn5638(m, d, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		h = c
		i = d
		j = ac
		k = q
		l = 4
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if cV&32 != 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aR = cW
aE:
	*(*int32)(unsafe.Add(a, uint32(aR+q<<2))) = d
	J = z
	K = base.B2i32(d == 0)
	goto G
aD:
	aR = z + 12
	goto aE
H:
	if K != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5638(m, J, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = J
		i = d
		j = K
		k = q
		l = 5
		goto a
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	aS = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aS
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	C = c1
	goto b
M:
	c3 = *(*int32)(unsafe.Add(a, _consts[75]))
	L = c3
	goto N
O:
	ag = 0
	c5 = m.G1
	if c5 == 2 {
		goto aF
	}
	ah = L
	ai = 8
	N = 27859616
	aU = ag
	aV = ag
aG:
	df = m.G1
	if df == 2 {
		goto aH
	}
	aW = ag
aI:
	dm = m.G1
	if dm == 0 {
		goto aJ
	}
	ak = aU
	al = aV
aK:
	dr = m.G1
	aY = 0
	if base.B2i32(dr == aY)|base.B2i32(aW == aY) != 0 {
		goto aL
	}
	aZ = N
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		h = n
		i = L
		j = ae
		k = af
		l = 6
		goto a
	}
	g = a0
	goto P
aF:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	db = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	de = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = da
	ai = db
	N = dc
	aU = de
	aV = dd
	goto aG
aO:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	a0 = 0
	goto g
aH:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aW = dl
	goto aI
aJ:
	dn = m.G0
	aj = dn - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	aX = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	do = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+328)))
	ak = dq
	al = aj
	goto aK
aL:
	m.StepsLeft = b - 1
	ds = Fn5645(m, ak, ah, ai, N)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aO
	}
	aZ = ds
	goto aM
aN:
	m.G0 = al + 16
	a0 = aZ
	goto g
Q:
	a1 = g + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if dG&1 == 0 {
		goto aP
	}
	r = a1
aQ:
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(r+4))) = n
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	dK = dJ | 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dK)
	if n == 0 {
		C = g
		goto b
	}
	if n&3 != 0 {
		C = g
		goto b
	}
	a2 = r
	goto R
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	r = dH
	goto aQ
S:
	m.StepsLeft = b - 1
	Fn5638(m, g, n)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = n
		i = g
		j = a2
		k = af
		l = 7
		goto a
	}
	goto T
U:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bQ, bR, bS, bT, bU, c, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, p, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, b9, ca, cb, cc, cd, ce, cf, S, cg, aP, aQ, ch, aR int32
	var aS, y, T, U, aT, h, z, aU, V, aV, W, aW, aX, aY, ci, aZ int32
	var X, a0, a1, a2, a3, Y, A, j, B, n, q, cj, ck, a4, a5, a6 int32
	var a7, C, D, i, k, f, r, a8, cl, cm, E, cn, co, Z, cp, a9 int32
	var cq, aa, ab, ba, bb, cr, cs, o, bc, ct, cu, bd, be, cv, s, cw int32
	var cx, bf, cy, ac, ad, F, ae, G, af, H, cz, bg, ag, cA, cB, cC int32
	var cD, cE, ah, cF, cG, cH, ai, g, bh, cI, cJ, cK, cL, cM, cN, cO int32
	var aj, cP, bi, bj, I, cQ, J, cR, bk, bl, ak, cS, bm, cT, cU, bn int32
	var al, K, cV, L, am, cW, cX, an, ao, cY, cZ, bo, c0, bp, c1, bq int32
	var br, bs, bt, c2, c3, c4, c5, c6, c7, ap, c8, c9, da, N, db, l int32
	var dc, O, dd, aq, ar, de, bu, df, as, dg, dh, bv, bw, t, u, v int32
	var w, x, di, dj, bx, dk, by, at, au, bz, av, aw, dl, bA, ax, bB int32
	var bC, bD, bE, P, Q, bF, bG, bH, dm, dn, bI, bJ, do, bK, dp, dq int32
	var ay, az, dr, bL, bM, aA, ds, bN, bO, bP, dt, du, dv, dw, dx, dy int32
	var d, dz, dA, dB int32
	var R, aB int64
	e = 0
	bQ = m.G1
	if bQ == 2 {
		goto k
	}
	p = l0
	aC = l1
	aD = l2
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	aN = e
	aO = e
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	S = e
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	aR = aE
	aS = aF
	y = aK
p:
	T = aC
	U = aD
	aT = aR
	h = aS
	z = aG
	aU = aH
	V = aI
	aV = aJ
	W = aL
	aW = aM
	aX = aN
	aY = aO
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto r
	}
	Y = aT
	A = aU
	j = aV
	B = aW
	n = aX
	q = aY
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	a5 = Y
	a6 = z
	a7 = V
u:
	C = T
	D = U
	i = a5
	k = a6
	f = A
	r = a7
	a8 = W
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl == 0 {
		goto w
	}
	E = a8
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	Z = C
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	F = Z
	ae = D
	G = i
	af = f
	H = r
B:
	cz = m.G1
	bg = 0
	if base.B2i32(cz == bg)|base.B2i32(S == bg) != 0 {
		goto C
	}
	l = G
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	O = F
F:
	dd = m.G1
	if dd == 0 {
		goto G
	}
	ar = O
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(S == 1) != 0 {
		goto I
	}
J:
	as = ar
c:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	bw = as
L:
	t = bw
	u = ae
	v = l
	w = af
	x = H
a:
	di = m.G1
	if di == 0 {
		goto M
	}
	at = t
	au = u
	bz = v
	av = w
	aw = x
N:
	dl = m.G1
	if dl == 0 {
		goto O
	}
	bC = k
	bD = E
P:
	bE = at
	P = au
	Q = bC
	bF = av
	bG = aw
	bH = bD
Q:
	dm = m.G1
	if dm == 0 {
		goto R
	}
S:
	az = Q
d:
	dr = m.G1
	if dr != 0 {
		goto T
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	bM = bL
U:
	aA = bM
e:
	ds = m.G1
	if ds == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 56
	bU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = bV
	aC = b8
	aD = bW
	aE = bX
	aF = bY
	aG = bZ
	aH = b0
	aI = b1
	aJ = b2
	aK = b3
	aL = b4
	aM = b5
	aN = b6
	aO = b7
	goto l
f:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bP
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = q
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 56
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
	S = cf
	goto n
o:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = aP
	aS = ch
	y = aQ
	goto p
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	X = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if X&128 != 0 {
		az = z
		goto d
	}
	if X&16 != 0 {
		aA = 0
		goto e
	}
	a0 = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(h+a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+a0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	Y = base.B2i32(a3 == 0)
	A = a2
	j = aZ
	B = X
	n = a3
	q = a1
	goto s
t:
	if Y != 0 {
		bE = T
		P = U
		Q = z
		bF = A
		bG = V
		bH = W
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(A+24)))
	a4 = 0
	a5 = a4
	a6 = a4
	a7 = ck
	goto u
w:
	cm = *(*int32)(unsafe.Add(a, uint32(k+r)))
	E = base.B2i32(cm != C)
	goto x
y:
	if E != 0 {
		at = C
		au = D
		bz = i
		av = f
		aw = r
		goto N
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f+86))))
	Z = base.B2i32(co&32 == 0)
	goto z
A:
	if Z == 0 {
		goto W
	}
X:
	R = *(*int64)(unsafe.Add(a, uint32(f+16)))
	aa = base.I32_wrap_i64(R)
	aB = R & 1
	ab = base.B2i32(aB == 0)
	if aB == 0 {
		goto Y
	}
	ba = f + 17
Z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cr = base.B2i32(bb&64 == 0)
	if bb&64 == 0 {
		t = cr
		u = ab
		v = i
		w = f
		x = aa
		goto a
	}
	if aB == 0 {
		goto aa
	}
	if R&16384 == 0 {
		o = 0
		goto g
	}
	o = base.I32_wrap_i64(int64(uint64(R)>>40))&255 - 1
g:
	bc = B & 512
	if bc != 0 {
		t = bc
		u = ab
		v = i
		w = f
		x = o
		goto a
	}
	ct = base.B2i32(i != o)
	if i != o {
		t = ct
		u = ab
		v = i
		w = f
		x = o
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bd
	be = 0
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	s = cv & 2147418113
	cw = base.B2i32(s == 858980353)
	if s == 858980353 {
		ac = cw
		ad = be
		goto h
	}
	cx = base.B2i32(s == 1145307137)
	if s == 1145307137 {
		ac = cx
		ad = be
		goto h
	}
	bf = j - 4
	cy = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bf
	ad = cy
h:
	F = bd
	ae = ac
	G = ad
	af = s
	H = cu + k
	goto B
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+108)))
	cq = base.B2i32(q != a9)
	if q != a9 {
		t = cq
		u = D
		v = i
		w = f
		x = r
		goto a
	}
	goto X
Y:
	ba = aa
	goto Z
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	o = cs
	goto g
C:
	ag = 0
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	ai = F
	g = G
	bh = ag
ac:
	cI = m.G1
	if cI == 2 {
		goto ad
	}
	aj = ag
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	bj = ag
	I = bh
ag:
	cQ = m.G1
	if cQ == 0 {
		goto ah
	}
	J = ai
ai:
	cR = m.G1
	if cR|J == 0 {
		goto aj
	}
	ak = J
ak:
	cS = m.G1
	bm = 0
	if base.B2i32(cS == bm)|base.B2i32(aj == bm) != 0 {
		goto al
	}
	bn = g
am:
	al = ak
	K = bn
i:
	cV = m.G1
	if cV == 0 {
		goto an
	}
	L = al
	am = K
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	an = am
	ao = I
aq:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(aj == 1) != 0 {
		goto ar
	}
	bp = L
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	db = m.G1
	if db == 1 {
		bN = F
		bO = G
		bP = 0
		goto f
	}
	l = N
	goto D
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	cG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cF
	g = cG
	bh = cH
	goto ac
j:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bt
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bs
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	N = 0
	goto b
ad:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aj = cO
	goto ae
af:
	if g != 0 {
		bi = g & 3
		bj = bi - 1
		I = bi
		goto ag
	}
	N = 2
	goto b
ah:
	switch bj {
	case 0, 2:
		L = ai
		am = g
		goto ao
	default:
	}
	J = base.B2i32(g&255 == 14)
	goto ai
aj:
	if I != 0 {
		al = J
		K = g
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = base.B2i32(bk&31 != 20)
	if bk&31 != 20 {
		al = bl
		K = g
		goto i
	}
	ak = bl
	goto ak
al:
	m.StepsLeft = b - 1
	cT = Fn8086(m, g)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		bq = ak
		br = g
		bs = I
		bt = 0
		goto j
	}
	bn = cT
	goto am
an:
	N = K
	goto b
ap:
	cX = *(*int32)(unsafe.Add(a, _consts[75]))
	an = am & -4
	ao = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	cZ = Fn10837(m, L, an, ao, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	c0 = m.G1
	if c0 == bo {
		bq = L
		br = an
		bs = ao
		bt = bo
		goto j
	}
	bp = cZ
	goto as
at:
	N = bp
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	O = base.B2i32(l == 0)
	goto F
G:
	if O != 0 {
		as = O
		goto c
	}
	aq = l & 3
	if aq != 0 {
		as = aq
		goto c
	}
	ar = aq
	goto H
I:
	m.StepsLeft = b - 1
	Fn5638(m, h, l)
	a = m.M
	b = m.StepsLeft
	bu = 1
	df = m.G1
	if df == bu {
		bN = ar
		bO = l
		bP = bu
		goto f
	}
	goto J
K:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = dh | 512
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	bw = bv
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	dj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bx = 16
	dk = *(*int32)(unsafe.Add(a, uint32(h+bx)))
	by = 2
	aA = k + (dj + dk<<(uint(by)%32) - n<<(uint(by)%32)) - bx
	goto e
O:
	bA = k + 4
	ax = bz + 1
	bB = base.B2i32(n != ax)
	if n != ax {
		C = at
		D = au
		i = ax
		k = bA
		f = av
		r = aw
		a8 = bB
		goto v
	}
	bC = bA
	bD = bB
	goto P
R:
	dn = base.B2i32(P == 0)
	if P == 0 {
		az = Q
		goto d
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if do&2 == bI {
		goto au
	}
	ay = bI
av:
	if ay != 0 {
		T = bE
		U = P
		aT = dn
		h = ay
		z = Q
		aU = bF
		V = bG
		aV = j
		W = bH
		aW = B
		aX = n
		aY = q
		goto q
	}
	goto S
au:
	bK = 4
	dp = *(*int32)(unsafe.Add(a, uint32(bJ-bK)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp&-4+bK)))
	ay = dq
	goto av
T:
	bM = az
	goto U
V:
	m.G0 = y + 16
	m.StepsLeft = b
	return aA
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, C, u, k, D, E, c, al, am, an, ao, ap, aq, ba int32
	var bb, bc, bd, be, bf, bg, p, bh, bi, v, bj, F, T, ar, as, U int32
	var V, g, h, G, q, bk, W, H, bl, at, r, X, au, bm, l, bn int32
	var av, bo, bp, I, bq, br, aw, ax, J, ay, az, aA, bs, aB, i, Y int32
	var K, bt, L, n, bu, bv, aC, bw, Z, bx, by, aa, bz, N, aD, ab int32
	var ac, bA, bB, bC, aE, bD, aF, bE, aG, O, bF, P, bG, ad, bH, bI int32
	var bJ, bK, bL, s, bM, bN, bO, bP, bQ, bR, o, Q, ae, R, aH, aI int32
	var bS, bT, bU, bV, bW, bX, bY, aJ, bZ, b0, aK, S, d, b1, aL, aM int32
	var b2, aN, af, ag, ah, b3, aO, b4, b5, ai, b6, b7, b8, aj, b9, ca int32
	var cb, cc, cd, ce, cf, t, cg, ch, ci, aP, cj, aQ, ck, ak, cl, aR int32
	var cm, cn, co, cp, aS, w, cq, x, y, z, A, B, cr, cs, ct, cu int32
	var cv, cw, f, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH int64
	_ = cm
	j = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	C = l0
	u = l1
	k = l2
	D = l3
	E = l4
	c = l5
	al = j
	am = j
	an = j
	ao = j
	ap = j
	aq = j
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	p = j
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	U = al
	V = am
	g = an
	h = ao
	G = ap
	q = aq
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	W = U
	H = V
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	at = W
p:
	r = at
	X = H
	au = G
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = m.G1
	if bm != 0 {
		goto r
	}
	l = r + h
s:
	bn = m.G1
	av = 0
	if base.B2i32(bn == av)|base.B2i32(p == av) != 0 {
		goto t
	}
	I = X
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	az = r
	aA = I
w:
	bs = m.G1
	if bs != 0 {
		goto x
	}
	aB = q
y:
	i = aB
	Y = aA
	K = l
d:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	L = u
	n = Y
A:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
	Z = L
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	aa = Z
E:
	bz = m.G1
	if bz|aa == 0 {
		goto F
	}
	ab = aa
	ac = K
G:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	aE = ab
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	aG = aE
	O = ac
K:
	bF = m.G1
	if bF == 0 {
		goto L
	}
	P = aG
M:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(p == 3) != 0 {
		goto N
	}
	aQ = P
O:
	ck = m.G1
	if ck != 0 {
		goto P
	}
	ak = g + 7
Q:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(p == 4) != 0 {
		goto R
	}
c:
	co = m.G1
	if co == 0 {
		goto S
	}
	aS = n
T:
	w = aS
b:
	cq = m.G1
	if cq == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 48
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = aY
	u = a9
	k = aZ
	D = a0
	E = a1
	c = a2
	al = a3
	am = a4
	an = a5
	ao = a6
	ap = a7
	aq = a8
	goto h
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = B
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 48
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
	p = bg
	goto j
k:
	bi = m.G0
	v = bi - 16
	m.G0 = v
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bj
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	T = v - (F+15)&-16
	m.G0 = T
	if F != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	ar = Fn8883(m, v+12, u, c)
	a = m.M
	b = m.StepsLeft
	as = -1
	U = ar
	V = as
	g = v
	h = T
	G = base.B2i32(ar == as)
	q = F
	goto l
V:
	base.MemoryFill(m, T, int32(0), F)
	goto W
m:
	if G != 0 {
		w = V
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(U)
	W = 1
	H = base.B2i32(q < 2)
	goto n
o:
	if H != 0 {
		i = W
		Y = H
		K = G
		goto d
	}
	at = 1
	goto p
r:
	l = au
	goto s
t:
	m.StepsLeft = b - 1
	bo = Fn4637(m, h, l, k)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = u
		y = r
		z = X
		A = l
		B = 0
		goto a
	}
	I = bo
	goto u
v:
	br = base.B2i32(-2 < I)
	if -2 < I {
		i = r
		Y = br
		K = l
		goto d
	}
	aw = -1
	m.StepsLeft = b - 1
	ax = Fn8883(m, g+12, u, c)
	a = m.M
	b = m.StepsLeft
	if ax == aw {
		w = aw
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ax)
	J = r + 1
	ay = base.B2i32(q != J)
	if q != J {
		r = J
		X = ay
		au = l
		goto q
	}
	az = J
	aA = ay
	goto w
x:
	aB = az
	goto y
z:
	L = i + h
	n = -1
	goto A
B:
	m.StepsLeft = b - 1
	bv = Fn4637(m, h, L, k)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bw = m.G1
	if bw == aC {
		x = L
		y = i
		z = n
		A = K
		B = aC
		goto a
	}
	Z = bv
	goto C
D:
	if Z != -1 {
		aa = base.B2i32(1 < uint32(i))
		goto E
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(by)
	cA = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c))) = cC
	w = n
	goto b
F:
	N = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aD = base.B2i32(0 <= N)
	if 0 <= N {
		aG = aD
		O = N
		goto K
	}
	ab = aD
	ac = N
	goto G
H:
	m.StepsLeft = b - 1
	bB = Fn9552(m, D, h, i)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		x = ab
		y = i
		z = n
		A = ac
		B = 2
		goto a
	}
	aE = bB
	goto I
J:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if aF == 0 {
		goto X
	}
	if k == aF {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bE
	cD = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(c))) = cH
	w = -1
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	P = g + 7
	goto M
N:
	ad = 0
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	o = P
	Q = 5
	ae = 25305988
	R = g
	aH = ad
	aI = ad
Z:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	aJ = ad
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	S = aH
	d = aI
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
	ag = Q
	ah = S
af:
	b3 = m.G1
	aO = 0
	if base.B2i32(b3 == aO)|base.B2i32(aJ == aO) != 0 {
		goto ag
	}
	ai = ah
ah:
	b6 = m.G1
	if b6 == 0 {
		goto ai
	}
aj:
	aj = ai
e:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		x = P
		y = i
		z = n
		A = O
		B = 3
		goto a
	}
	aQ = aP
	goto O
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	o = bM
	Q = bN
	ae = bO
	R = bP
	aH = bR
	aI = bQ
	goto Z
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
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ah
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aP = 0
	goto f
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aJ = bY
	goto ab
ac:
	b0 = m.G0
	aK = b0 - 32
	m.G0 = aK
	S = base.B2i32(o == 0)
	d = aK
	goto ad
ae:
	if S == 0 {
		goto am
	}
	aM = S
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	b2 = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4452
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN
	if o != 0 {
		goto ao
	}
	af = aN
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	ag = d + 4
	ah = aM
	goto af
am:
	aL = -1
	if Q <= 0 {
		aj = aL
		goto e
	}
	aM = aL
	goto an
ao:
	af = Q - 1
	goto ap
ag:
	m.StepsLeft = b - 1
	b4 = Fn9394(m, ag, ae, R)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto al
	}
	ai = b4
	goto ah
ai:
	if o == 0 {
		aj = ai
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b8)
	goto aj
ak:
	m.G0 = d + 32
	aP = aj
	goto f
P:
	ak = aQ
	goto Q
R:
	aR = 4
	m.StepsLeft = b - 1
	cm = Fn9552(m, D, ak, aR)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		x = ak
		y = i
		z = n
		A = O
		B = aR
		goto a
	}
	goto c
S:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	aS = 0
	goto T
U:
	m.G0 = g + 16
	m.StepsLeft = b
	return w
}
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, H, I, J, K, f, g, t, aA, L, N, O, l, aB, u, aC int32
	var P, Q, R, S, T, d, U, h, v, aD, V, W, X, n, aE, Y int32
	var w, x, aF, Z, aa, ab, ac, o, aG, ad, j, y, aH, ae, k, z int32
	var aI, af, ag, ah, p, aJ, ai, A, B, aK, aj, ak, al, am, an, ao int32
	var q, aL, ap, C, D, aM, aq, ar, as, E, e, F, r, aN, at, au int32
	var av, s, aO, G, aP, aw, ax, ay, az, aQ, c int32
	i = base.I32_div_u_s(l1+l2-1, l1)
	if l4 != 0 {
		goto g
	}
	switch l1 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		f = 12
		goto b
	default:
	}
	f = 13
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if 536870910 < uint32(g) {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(g) < uint32(t) {
		goto k
	}
	L = 1
	if uint32(t) <= uint32(L) {
		goto l
	}
	N = t
m:
	O = N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = O << 1
	if uint32(l) <= uint32(g) {
		O = l
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	u = Fn12730(m, aB, l)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = l
	aC = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	P = u
	Q = aC
p:
	*(*uint8)(unsafe.Add(a, uint32(Q+P))) = uint8(f)
	R = l3 + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(g) {
		goto q
	}
	d = S
r:
	switch f - 7 {
	case 0, 4, 5:
		o = d
		goto c
	default:
		e = d
	case 6:
		goto s
	case 8:
		goto t
	}
d:
	if 536870911 < uint32(e) {
		goto u
	}
	if uint32(536870911-e) < uint32(l2) {
		c = -226
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	r = l2 + e
	if uint32(r) <= uint32(F) {
		goto v
	}
	at = 1
	if uint32(F) <= uint32(at) {
		goto w
	}
	au = F
x:
	av = au
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = av << 1
	if uint32(s) < uint32(r) {
		av = s
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	G = Fn12730(m, aO, s)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = s
	aP = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aw = G
	ax = aP
A:
	if l2 != 0 {
		goto B
	}
C:
	ay = 0
	az = l3 + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(r) <= uint32(aQ) {
		c = ay
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = r
	c = ay
a:
	m.StepsLeft = b
	return c
g:
	if i == 1 {
		goto D
	}
	H = 15
E:
	f = H
	goto b
D:
	H = 14
	goto E
i:
	if 3 <= uint32(i-1) {
		goto F
	}
	K = i + 7
G:
	f = K
	goto b
h:
	I = 1
	if 5 <= uint32(i-I) {
		goto H
	}
	J = i + I
I:
	f = J
	goto b
H:
	J = 7
	goto I
F:
	K = 11
	goto G
j:
	m.StepsLeft = b
	return -226
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = aA
	Q = g
	goto p
l:
	N = L
	goto m
o:
	m.StepsLeft = b
	return -5
q:
	T = g + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	d = T
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = E
	e = E
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(aq+ar))) = aG
	as = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if uint32(j) <= uint32(as) {
		e = as
		goto d
	}
	E = j
	goto e
J:
	am = 1
	if uint32(y) <= uint32(am) {
		goto K
	}
	an = y
L:
	ao = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = ao << 1
	if uint32(q) < uint32(j) {
		ao = q
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = 2147483647
	if uint32(ap) <= uint32(q) {
		goto N
	}
	C = q
O:
	m.StepsLeft = b - 1
	D = Fn12730(m, aL, C)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		c = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = C
	aM = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aq = aM
	ar = D
	goto f
t:
	ae = -5
	k = d + 4
	if k < 0 {
		c = ae
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(k) <= uint32(z) {
		goto P
	}
	af = 1
	if uint32(z) <= uint32(af) {
		goto Q
	}
	ag = z
R:
	ah = ag
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ah << 1
	if uint32(p) < uint32(k) {
		ah = p
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 2147483647
	if uint32(ai) <= uint32(p) {
		goto T
	}
	A = p
U:
	m.StepsLeft = b - 1
	B = Fn12730(m, aJ, A)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = A
	aK = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aj = B
	ak = aK
V:
	*(*int32)(unsafe.Add(a, uint32(aj+ak))) = l2
	al = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if uint32(al) < uint32(k) {
		E = k
		goto e
	}
	e = al
	goto d
c:
	aG = base.I32_div_u_s(l2, l1)
	ad = -5
	j = o + 4
	if j < 0 {
		c = ad
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(y) < uint32(j) {
		goto J
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = o
	ar = aH
	goto f
s:
	U = -5
	h = d + 4
	if h < 0 {
		c = U
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(h) <= uint32(v) {
		goto W
	}
	V = 1
	if uint32(v) <= uint32(V) {
		goto X
	}
	W = v
Y:
	X = W
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = X << 1
	if uint32(n) < uint32(h) {
		X = n
		goto Z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = 2147483647
	if uint32(Y) <= uint32(n) {
		goto aa
	}
	w = n
ab:
	m.StepsLeft = b - 1
	x = Fn12730(m, aE, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		c = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w
	aF = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Z = aF
	aa = x
ac:
	*(*int32)(unsafe.Add(a, uint32(Z+aa))) = l1
	ab = l3 + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(h) <= uint32(ac) {
		o = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = h
	o = h
	goto c
W:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = d
	aa = aD
	goto ac
X:
	W = V
	goto Y
aa:
	w = Y
	goto ab
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = aI
	ak = d
	goto V
Q:
	ag = af
	goto R
T:
	A = ai
	goto U
K:
	an = am
	goto L
N:
	C = ap
	goto O
u:
	m.StepsLeft = b
	return -226
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = aN
	ax = e
	goto A
w:
	au = at
	goto x
z:
	m.StepsLeft = b
	return -5
B:
	base.MemoryCopy(m, aw+ax, l0, l2)
	goto C
}
func Fn9073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, Y, E, e, g, Z, at, au, av, aw, ax, ay, az int32
	var aA, bf, bg, bh, bi, bj, bk, bl, l, bm, aa, bn, aB, u, v, A int32
	var ab, ac, h, c, aC, F, B, k, bo, G, bp, aD, bq, H, ad, br int32
	var aE, ae, bs, aF, bt, bu, af, bv, aG, ag, bw, bx, I, by, bz, aH int32
	var bA, w, bB, aI, bC, J, K, bD, aJ, bE, bF, bG, aK, ah, bH, bI int32
	var i, L, bJ, bK, bL, bM, N, bN, bO, bP, O, bQ, P, Q, aL, aM int32
	var aN, bR, ai, aj, ak, al, am, bS, bT, bU, aO, bV, R, S, aP, T int32
	var U, bW, bX, V, bY, bZ, b0, C, b1, b2, W, x, y, D, X, b3 int32
	var b4, aQ, aR, b5, b6, b7, aS, an, b8, aT, aU, ao, z, ap, aq, ar int32
	var b9, ca, as, cb, aV, aW, cc, n, o, p, q, r, s, t, cd, ce int32
	var cf, cg, ch, ci, f, cj, ck, cl int32
	j = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	Y = l0
	E = l1
	e = l2
	g = l3
	Z = l4
	at = j
	au = j
	av = j
	aw = j
	ax = j
	ay = j
	az = j
	aA = j
f:
	bf = m.G1
	if bf == 2 {
		goto g
	}
	l = j
h:
	bm = m.G1
	if bm != 0 {
		goto i
	}
	aa = base.B2i32(uint32(e) <= uint32(E))
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	aB = aa
	u = av
	v = aw
	A = ax
	ab = az
	ac = aA
l:
	h = Y
	c = E
	aC = Z
	F = aB
	B = au
	k = ay
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo != 0 {
		goto n
	}
	G = base.B2i32(F == 0)
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	H = G
	ad = F
q:
	br = m.G1
	if H != 0 {
		goto r
	}
	aE = 1
s:
	ae = 0
	bs = m.G1
	if base.B2i32(bs == ae)|base.B2i32(l == ae) != 0 {
		goto t
	}
	aF = ae
u:
	if aF != 0 {
		goto v
	}
	af = ad
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	aG = H
	ag = af
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	I = aG
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	w = B
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	J = I
	K = ag
E:
	bD = m.G1
	if J != 0 {
		goto F
	}
	aJ = 1
G:
	if aJ != 0 {
		goto H
	}
	ah = K
I:
	bH = m.G1
	if bH == 0 {
		goto J
	}
	i = J
	L = ah
K:
	bJ = m.G1
	if bJ == 0 {
		goto L
	}
	N = L
M:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	O = k
O:
	bQ = m.G1
	if bQ == 0 {
		goto P
	}
	ai = h
	aj = c
	ak = N
	al = w
	am = O
Q:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 4) != 0 {
		goto R
	}
	aO = ai
S:
	bV = m.G1
	if bV == 0 {
		goto T
	}
	R = aO
	S = aj
	aP = ak
	T = al
	U = am
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	V = aP
W:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
	C = S
Y:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	W = R
	x = C
	y = V
	D = T
	X = U
b:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto aa
	}
	aQ = base.B2i32(y == D)
ab:
	if aQ != 0 {
		goto ac
	}
	aR = 1
ad:
	if aR != 0 {
		goto ae
	}
	an = y
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	aT = x
	aU = an
ah:
	ao = W
	z = aT
	ap = aU
	aq = D
	ar = X
c:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
aj:
	as = z
d:
	cb = m.G1
	if cb != 0 {
		goto ak
	}
	aV = 0
al:
	aW = aV
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 52
	a1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = a2
	E = be
	e = a3
	g = a4
	Z = a5
	at = a6
	au = a7
	av = a8
	aw = a9
	ax = ba
	ay = bb
	az = bc
	aA = bd
	goto f
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = t
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ac
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 52
	m.StepsLeft = b
	return 0
g:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	l = bl
	goto h
i:
	aa = at
	goto j
k:
	if aa != 0 {
		as = E
		goto d
	}
	aB = 0
	u = g + 12
	v = g + 8
	A = g + 20
	ab = Y + 4
	ac = Z + 16
	goto l
n:
	G = aC
	goto o
p:
	if G != 0 {
		aG = G
		ag = F
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	H = base.B2i32(aD == bq)
	ad = aD
	goto q
r:
	aE = br
	goto s
t:
	aF = aE
	goto u
v:
	m.StepsLeft = b - 1
	bt = Fn8941(m, c, e, g)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = h
		o = c
		p = H
		q = ad
		r = B
		s = k
		t = 0
		goto a
	}
	af = bt
	goto w
x:
	ao = h
	z = c + af
	ap = 0
	aq = B
	ar = k
	goto c
z:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	I = bx
	goto A
B:
	m.StepsLeft = b - 1
	bz = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, e, g)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bA = m.G1
	if bA == aH {
		n = h
		o = c
		p = I
		q = ag
		r = B
		s = k
		t = aH
		goto a
	}
	w = bz
	goto C
D:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(aI == bC)
	K = aI
	goto E
F:
	aJ = bD
	goto G
H:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 2) != 0 {
		goto ao
	}
	aK = K
ap:
	ah = aK
	goto I
ao:
	m.StepsLeft = b - 1
	bF = Fn8941(m, c, e, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = h
		o = c
		p = J
		q = K
		r = w
		s = k
		t = 2
		goto a
	}
	aK = bF
	goto ap
J:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	i = c + ah
	L = base.B2i32(w != bI)
	goto K
L:
	if L != 0 {
		R = h
		S = c
		aP = L
		T = w
		U = k
		goto U
	}
	if !(uint32(e) <= uint32(i)) {
		bM = *(*int32)(unsafe.Add(a, uint32(A)))
		N = bM
		goto M
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	W = h
	x = c
	y = bK
	D = bL
	X = k
	goto b
N:
	m.StepsLeft = b - 1
	bO = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, i, e, g)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		n = h
		o = c
		p = i
		q = N
		r = w
		s = k
		t = 3
		goto a
	}
	O = bO
	goto O
P:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = base.B2i32(aL != O)
	if aL != O {
		W = h
		x = c
		y = P
		D = Q
		X = aM
		goto b
	}
	aN = 1
	bR = base.B2i32(P == Q)
	if P == Q {
		aW = aN
		goto am
	}
	ai = bR
	aj = aN
	ak = P
	al = Q
	am = aM
	goto Q
R:
	m.StepsLeft = b - 1
	bT = Fn8941(m, i, e, g)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = ai
		o = aj
		p = i
		q = ak
		r = al
		s = am
		t = 4
		goto a
	}
	aO = bT
	goto S
T:
	m.StepsLeft = b
	return 1
V:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	V = bX
	goto W
X:
	m.StepsLeft = b - 1
	bZ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, S, e, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = R
		o = S
		p = i
		q = V
		r = T
		s = U
		t = 5
		goto a
	}
	C = bZ
	goto Y
Z:
	if C == 93 {
		as = C
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ao = R
	z = i
	ap = base.B2i32(b2 == C)
	aq = T
	ar = U
	goto c
aa:
	aQ = i
	goto ab
ac:
	aR = b3
	goto ad
ae:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(l == 6) != 0 {
		goto aq
	}
	aS = y
ar:
	an = aS
	goto af
aq:
	m.StepsLeft = b - 1
	b6 = Fn8941(m, x, e, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = W
		o = x
		p = i
		q = y
		r = D
		s = X
		t = 6
		goto a
	}
	aS = b6
	goto ar
ag:
	aT = x + an
	aU = 0
	goto ah
ai:
	ca = base.B2i32(uint32(z) < uint32(e))
	if uint32(z) < uint32(e) {
		h = ao
		c = z
		aC = ca
		F = ap
		B = aq
		k = ar
		goto m
	}
	goto aj
ak:
	aV = as
	goto al
an:
	m.StepsLeft = b
	return aW
}
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, co, cp, cq, cr, cs, j, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, ag, W, P, Q, ah, ba, bb, h, i, d, e, f, cF int32
	var cG, cH, cI, cJ, cK, cL, o, cM, bc, bd, A, X, cN, be, cO, cP int32
	var k, cQ, ai, cR, aj, bf, cS, c, aI, Y, cT, bg, cU, cV, bh, cW int32
	var aJ, cX, l, cY, cZ, ak, c0, al, c1, c2, c3, c4, c5, Z, c6, c7 int32
	var c8, c9, da, N, aa, bi, bj, bk, db, dc, dd, de, df, dg, dh, am int32
	var di, dj, bl, bm, ab, an, ac, dk, bn, dl, bo, dm, dn, ao, do, dp int32
	var dq, ap, aK, dr, R, ds, dt, bp, du, aL, dv, bq, dw, dx, dy, br int32
	var dz, aM, dA, bs, aq, dB, aN, aO, aP, dC, dD, dE, dF, dG, dH, ad int32
	var dI, dJ, dK, bt, dL, ar, dM, dN, S, dO, dP, dQ, dR, dS, dT, bu int32
	var dU, dV, as, aQ, dW, dX, dY, dZ, d0, d1, d2, d3, bv, bw, aR, d4 int32
	var d5, bx, d6, d7, d8, d9, ea, eb, ec, by, ed, ee, ef, bz, eg, g int32
	var eh, bA, bB, aS, ei, aT, ej, ek, el, em, en, at, eo, ep, eq, er int32
	var aU, au, bC, bD, es, et, eu, ev, ew, ex, ey, bE, ez, eA, aV, aW int32
	var av, eB, bF, eC, eD, bG, eE, eF, bH, eG, eH, eI, eJ, eK, eL, aw int32
	var eM, eN, eO, bI, eP, ae, eQ, aX, bJ, eR, ax, ay, C, eS, bK, eT int32
	var eU, eV, eW, eX, bL, eY, eZ, az, bM, e0, e1, e2, e3, e4, e5, e6 int32
	var bN, e7, e8, aY, e9, bO, fa, fb, bP, fc, fd, fe, ff, fg, fh, fi int32
	var bQ, fj, fk, fl, bR, fm, O, fn, fo, aA, fp, bS, bT, bU, bV, T int32
	var af, bW, bX, fq, bY, fr, aZ, fs, ft, fu, aB, U, V, fv, bZ, fw int32
	var fx, fy, fz, fA, aC, fB, fC, fD, fE, aD, a0, a1, b0, fF, fG, fH int32
	var fI, fJ, fK, fL, b1, fM, fN, a2, fO, b2, fP, fQ, b3, fR, fS, fT int32
	var fU, fV, fW, fX, aE, fY, fZ, f0, b4, f1, aF, f2, f3, f4, f5, b5 int32
	var aG, b6, b7, b8, b9, ca, a3, a4, a5, a6, a7, f6, f7, f8, D, E int32
	var F, G, H, I, J, K, L, f9, cb, cc, a8, cd, ce, cf, cg, ch int32
	var ci, ga, gb, gc, gd, ge, gf, gg, cj, gh, gi, a9, aH, gj, gk, gl int32
	var gm, gn, gp, gq, ck, gr, gs, cl, gt, cm, gu, gv, gw, gx, gy, gz int32
	var gA, gB, cn, gC, gD, gE, gF, gG, p, q, r, s, t, u, v, w int32
	var x, y, z, gH, gI, gJ, gK, gL, gM, n, gN, gO, gP int32
	_, _ = f3, f7
	B = 0
	co = m.G1
	if co == 2 {
		goto k
	}
	ag = l0
	W = l1
	P = l2
	Q = l3
	ah = l4
	ba = B
	bb = B
	h = B
	i = B
	d = B
	e = B
	f = B
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	o = B
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	A = ba
	X = bb
p:
	cN = m.G1
	be = 0
	if base.B2i32(cN == be)|base.B2i32(o == be) != 0 {
		goto q
	}
	k = ah
r:
	cQ = m.G1
	if cQ != 0 {
		goto s
	}
	ai = base.B2i32(P == 2)
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	c = ai
	aI = W
	Y = Q
v:
	cT = m.G1
	if Y != 0 {
		goto w
	}
	bg = 1
x:
	if bg != 0 {
		goto y
	}
	l = Y
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	ak = aI
B:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	ar = ak
D:
	dM = m.G1
	if dM == 0 {
		goto E
	}
	S = ar
F:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	g = A
H:
	eh = m.G1
	if eh == 0 {
		goto I
	}
	aS = S
J:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(o == 4) != 0 {
		goto K
	}
	ae = aS
L:
	eQ = m.G1
	if eQ == 0 {
		goto M
	}
	ax = ae
	ay = l
	C = i
N:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(o == 5) != 0 {
		goto O
	}
	O = h
P:
	fn = m.G1
	if fn == 0 {
		goto Q
	}
	aA = ax
R:
	fp = m.G1
	if fp == 0 {
		goto S
	}
	bT = ay
	bU = d
T:
	bV = aA
	T = bT
	af = bU
	bW = e
	bX = f
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = m.G1
	if fq == 0 {
		goto V
	}
	aB = bV
	U = bW
	V = bX
W:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(o == 6) != 0 {
		goto X
	}
	aF = aB
Y:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(o == 7) != 0 {
		goto Z
	}
aa:
	f5 = m.G1
	if f5 == 0 {
		goto ab
	}
	b8 = aF
	b9 = T
	ca = af
ac:
	a3 = b8
	a4 = b9
	a5 = ca
	a6 = U
	a7 = V
ad:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(o == 8) != 0 {
		goto ae
	}
af:
	D = c
	E = a3
	F = a4
	G = g
	H = O
	I = C
	J = a5
	K = a6
	L = a7
b:
	f9 = m.G1
	if f9 == 0 {
		goto ag
	}
	cb = D
	cc = E
	a8 = F
	cd = G
	ce = H
	cf = I
	cg = J
	ch = K
	ci = L
ah:
	ga = m.G1
	if ga == 0 {
		goto ai
	}
aj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(o == 9) != 0 {
		goto ak
	}
al:
	gG = m.G1
	if gG == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 48
	cs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = ct
	W = cE
	P = cu
	Q = cv
	ah = cw
	ba = cx
	bb = cy
	h = cA
	i = cz
	d = cB
	e = cC
	f = cD
	goto l
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = z
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = y
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 48
	m.StepsLeft = b
	return 0
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	o = cL
	goto n
o:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	A = bc
	X = bd
	goto p
q:
	m.StepsLeft = b - 1
	cO = Fn7989(m, ag, W, P, Q, ah)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = ag
		q = W
		r = Q
		s = ah
		t = A
		u = h
		v = i
		w = d
		x = e
		y = f
		z = 0
		goto a
	}
	k = cO
	goto r
s:
	ai = ag
	goto t
u:
	if ai != 0 {
		D = ai
		E = W
		F = Q
		G = A
		H = h
		I = i
		J = d
		K = e
		L = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bf = base.B2i32(aj == 0)
	if aj == 0 {
		D = aj
		E = bf
		F = Q
		G = A
		H = h
		I = i
		J = d
		K = e
		L = f
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, _consts[96]))
	c = aj
	aI = bf
	Y = cS
	goto v
w:
	bg = cT
	goto x
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 1) != 0 {
		goto an
	}
	aJ = Y
ao:
	cX = m.G1
	if cX == 0 {
		goto ap
	}
aq:
	l = aJ
	goto z
an:
	m.StepsLeft = b - 1
	cV = Fn9980(m, 25303003, 14)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cW = m.G1
	if cW == bh {
		p = c
		q = aI
		r = Y
		s = k
		t = A
		u = h
		v = i
		w = d
		x = e
		y = f
		z = bh
		goto a
	}
	aJ = cV
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[96])) = aJ
	goto aq
A:
	cZ = *(*int32)(unsafe.Add(a, _consts[97]))
	ak = cZ
	goto B
C:
	al = 0
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	N = ak
	aa = l
	bi = al
	bj = al
	bk = al
as:
	db = m.G1
	if db == 2 {
		goto at
	}
	am = al
au:
	di = m.G1
	if di == 0 {
		goto av
	}
	ab = bi
	an = bj
	ac = bk
aw:
	dk = m.G1
	if an != 0 {
		goto ax
	}
	bn = 1
ay:
	if bn == 0 {
		aq = ab
		goto c
	}
	dl = m.G1
	bo = 0
	if base.B2i32(dl == bo)|base.B2i32(am == bo) != 0 {
		goto az
	}
	ao = an
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	ap = ab
	aK = ao
aC:
	dr = m.G1
	if dr == 0 {
		goto aD
	}
	R = ap
aE:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(am == 1) != 0 {
		goto aF
	}
	aL = aK
aG:
	dv = m.G1
	if aL != 0 {
		goto aH
	}
	bq = 1
aI:
	if bq == 0 {
		aM = R
		goto e
	}
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(am == 2) != 0 {
		goto aJ
	}
	br = N
aK:
	dz = m.G1
	if br|dz == 0 {
		aq = R
		goto c
	}
	aM = R
e:
	dA = m.G1
	if dA != 0 {
		goto aL
	}
	bs = 6
aM:
	aq = bs
c:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		p = c
		q = ak
		r = l
		s = k
		t = A
		u = h
		v = i
		w = d
		x = e
		y = f
		z = 2
		goto a
	}
	ar = bt
	goto D
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 20
	c5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	N = c6
	aa = da
	bi = c7
	bj = c8
	bk = c9
	goto as
d:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aP
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bt = 0
	goto f
at:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	am = dh
	goto au
av:
	dj = m.G0
	bl = dj - 16
	m.G0 = bl
	bm = 0
	ab = bm
	an = base.B2i32(N == bm)
	ac = bl
	goto aw
ax:
	bn = dk
	goto ay
az:
	m.StepsLeft = b - 1
	dm = Fn10756(m, N, aa, ac)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		aN = ab
		aO = an
		aP = 0
		goto d
	}
	ao = dm
	goto aA
aB:
	dp = base.B2i32(ao == 0)
	if ao == 0 {
		aq = ab
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ap = base.B2i32(dq != 10)
	aK = dp
	goto aC
aD:
	if ap != 0 {
		aM = ap
		goto e
	}
	R = 0
	goto aE
aF:
	m.StepsLeft = b - 1
	dt = Fn10736(m, N, aa, 0)
	a = m.M
	b = m.StepsLeft
	bp = 1
	du = m.G1
	if du == bp {
		aN = R
		aO = aK
		aP = bp
		goto d
	}
	aL = dt
	goto aG
aH:
	bq = dv
	goto aI
aJ:
	m.StepsLeft = b - 1
	dx = Fn10734(m, N, aa)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		aN = R
		aO = aL
		aP = 2
		goto d
	}
	br = dx
	goto aK
aL:
	bs = aM
	goto aM
aN:
	m.G0 = ac + 16
	bt = aq
	goto f
E:
	if ar == 0 {
		D = c
		E = ar
		F = l
		G = A
		H = h
		I = i
		J = d
		K = e
		L = f
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, _consts[97]))
	S = dN
	goto F
G:
	dP = m.G1
	if dP == 2 {
		goto aO
	}
	as = S
	aQ = l
aP:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto aQ
	}
	bv = 0
aR:
	if base.B2i32(dW == 0)|base.B2i32(bv == 0) != 0 {
		goto aS
	}
	bx = as
aT:
	d6 = m.G1
	if d6 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eg = m.G1
	if eg == 1 {
		p = c
		q = S
		r = l
		s = k
		t = A
		u = h
		v = i
		w = d
		x = e
		y = f
		z = 3
		goto a
	}
	g = bz
	goto H
aO:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bu)))
	dV = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	as = dU
	aQ = dV
	goto aP
aV:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aR
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(by))) = as
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aQ
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	bz = 0
	goto g
aQ:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bv = d3
	goto aR
aS:
	bw = 1
	aR = 0
	m.StepsLeft = b - 1
	d4 = Fn10745(m, as, aQ, bw, aR, aR)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bw {
		goto aV
	}
	bx = d4
	goto aT
aU:
	bz = bx
	goto g
I:
	if g == 0 {
		D = c
		E = S
		F = l
		G = g
		H = h
		I = i
		J = d
		K = e
		L = f
		goto b
	}
	if g&3 != 0 {
		D = c
		E = S
		F = l
		G = g
		H = h
		I = i
		J = d
		K = e
		L = f
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = base.B2i32(bA&31 != 8)
	if bA&31 != 8 {
		D = c
		E = bB
		F = l
		G = g
		H = h
		I = i
		J = d
		K = e
		L = f
		goto b
	}
	aS = bB
	goto J
K:
	aT = 0
	ej = m.G1
	if ej == 2 {
		goto aW
	}
	aU = g
	au = P
	bC = aT
	bD = aT
aX:
	es = m.G1
	if es == 2 {
		goto aY
	}
	bE = aT
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	aW = bC
	av = bD
a1:
	eB = m.G1
	bF = 0
	if base.B2i32(eB == bF)|base.B2i32(bE == bF) != 0 {
		goto a2
	}
	bG = au
a3:
	eE = m.G1
	if eE == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eP = m.G1
	if eP == 1 {
		p = c
		q = aS
		r = l
		s = k
		t = g
		u = h
		v = i
		w = d
		x = e
		y = f
		z = 4
		goto a
	}
	ae = bI
	goto L
aW:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(at)))
	ep = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(at)+8))
	er = *(*int32)(unsafe.Add(a, uint32(at)+12))
	aU = eo
	au = ep
	bC = er
	bD = eq
	goto aX
a5:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = aU
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = aW
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	bI = 0
	goto h
aY:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bE = ey
	goto aZ
a0:
	eA = m.G0
	aV = eA - 16
	m.G0 = aV
	aW = aV + 12
	av = aV
	goto a1
a2:
	m.StepsLeft = b - 1
	eC = Fn6005(m, aU, au, aW)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto a5
	}
	bG = eC
	goto a3
a4:
	eF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.G0 = av + 16
	if bG != 0 {
		goto a6
	}
	bH = 2
a7:
	bI = bH
	goto h
a6:
	bH = eF
	goto a7
M:
	if ae == 2 {
		D = c
		E = ae
		F = l
		G = g
		H = h
		I = i
		J = d
		K = e
		L = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX != 2 {
		cb = c
		cc = ae
		a8 = aX
		cd = g
		ce = h
		cf = i
		cg = d
		ch = e
		ci = f
		goto ah
	}
	bJ = c + 8
	eR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ax = eR
	ay = aX
	C = bJ
	goto N
O:
	bK = 0
	eT = m.G1
	if eT == 2 {
		goto a8
	}
	az = ax
	bM = bK
a9:
	e0 = m.G1
	if e0 == 2 {
		goto ba
	}
	bN = bK
bb:
	e7 = m.G1
	if e7 == 0 {
		goto bc
	}
	aY = bM
bd:
	e9 = m.G1
	bO = 0
	if base.B2i32(e9 == bO)|base.B2i32(bN == bO) != 0 {
		goto be
	}
	bP = az
bf:
	fc = m.G1
	if fc == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fm = m.G1
	if fm == 1 {
		p = c
		q = ax
		r = ay
		s = k
		t = g
		u = h
		v = C
		w = d
		x = e
		y = f
		z = 5
		goto a
	}
	O = bR
	goto P
a8:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 8
	eX = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bL)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	az = eY
	bM = eZ
	goto a9
bh:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = az
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aY
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	bR = 0
	goto i
ba:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bN = e6
	goto bb
bc:
	e8 = *(*int32)(unsafe.Add(a, _consts[98]))
	aY = e8
	goto bd
be:
	m.StepsLeft = b - 1
	fa = Fn3996(m, aY, az)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bh
	}
	bP = fa
	goto bf
bg:
	bR = bP
	goto i
Q:
	fo = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = base.B2i32(fo <= 0)
	goto R
S:
	if aA != 0 {
		a3 = aA
		a4 = ay
		a5 = d
		a6 = e
		a7 = f
		goto ad
	}
	bS = 0
	bT = bS
	bU = bS
	goto T
V:
	bY = 4
	fr = *(*int32)(unsafe.Add(a, uint32(c+bY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(T+fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	ft = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	fu = *(*int32)(unsafe.Add(a, uint32(aZ+bY)))
	aB = fu
	U = fs
	V = ft
	goto W
X:
	bZ = 0
	fw = m.G1
	if fw == 2 {
		goto bi
	}
	aD = U
	a0 = V
	a1 = aB
	b0 = bZ
bj:
	fF = m.G1
	if fF == 2 {
		goto bk
	}
	b1 = bZ
bl:
	fM = m.G1
	if fM == 0 {
		goto bm
	}
	a2 = b0
bn:
	fO = m.G1
	b2 = 0
	if base.B2i32(fO == b2)|base.B2i32(b1 == b2) != 0 {
		goto bo
	}
	b3 = aD
bp:
	fR = m.G1
	if fR == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f1 = m.G1
	if f1 == 1 {
		p = c
		q = aB
		r = T
		s = k
		t = g
		u = O
		v = C
		w = af
		x = U
		y = V
		z = 6
		goto a
	}
	aF = b4
	goto Y
bi:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 16
	fA = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	fC = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = fB
	a0 = fC
	a1 = fD
	b0 = fE
	goto bj
br:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = a2
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 16
	b4 = 0
	goto j
bk:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b1 = fL
	goto bl
bm:
	fN = *(*int32)(unsafe.Add(a, _consts[12]))
	a2 = fN
	goto bn
bo:
	m.StepsLeft = b - 1
	fP = Fn9507(m, a2, aD, a0, a1)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto br
	}
	b3 = fP
	goto bp
bq:
	b4 = b3
	goto j
Z:
	m.StepsLeft = b - 1
	f3 = Fn4016(m, O, aF)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		p = c
		q = aF
		r = T
		s = k
		t = g
		u = O
		v = C
		w = af
		x = U
		y = V
		z = 7
		goto a
	}
	goto aa
ab:
	b5 = T + 4
	aG = af + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	b7 = base.B2i32(aG < b6)
	if aG < b6 {
		bV = b7
		T = b5
		af = aG
		bW = U
		bX = V
		goto U
	}
	b8 = b7
	b9 = b5
	ca = aG
	goto ac
ae:
	m.StepsLeft = b - 1
	f7 = Fn6022(m, g, P, O)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		p = c
		q = a3
		r = a4
		s = k
		t = g
		u = O
		v = C
		w = a5
		x = a6
		y = a7
		z = 8
		goto a
	}
	goto af
ag:
	m.G0 = X + 16
	m.StepsLeft = b
	return k
ai:
	*(*int32)(unsafe.Add(a, uint32(X))) = a8
	goto aj
ak:
	gc = m.G1
	if gc == 2 {
		goto bs
	}
	a9 = 25198133
	aH = X
bt:
	gj = m.G1
	if gj == 2 {
		goto bu
	}
	ck = 0
bv:
	gr = m.G1
	if gr == 0 {
		goto bw
	}
bx:
	gt = m.G1
	cm = 0
	if base.B2i32(gt == cm)|base.B2i32(ck == cm) != 0 {
		goto by
	}
bz:
	gv = m.G1
	if gv == 0 {
		goto bA
	}
bB:
	gF = m.G1
	if gF == 1 {
		p = cb
		q = cc
		r = a8
		s = k
		t = cd
		u = ce
		v = cf
		w = cg
		x = ch
		y = ci
		z = 9
		goto a
	}
	goto al
bs:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	a9 = gh
	aH = gi
	goto bt
bC:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = a9
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aH
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	goto bB
bu:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ck = gq
	goto bv
bw:
	gs = m.G0
	cl = gs - 16
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = aH
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5096(m, a9, aH)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bC
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5099(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, d, c int32
	var av, o, p, aw, q, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ax int32
	var bh, R, r, bi, ay, bj, bk, aa, bl, s, bm, bn, az, aA, ab, t int32
	var u, bo, B, aB, ac, ad, ae, bp, aC, bq, br, aD, aE, bs, C, bt int32
	var aF, S, bu, aG, aH, af, T, U, v, bv, V, ag, ah, bw, bx, by int32
	var aI, bz, ai, bA, aJ, bB, w, W, D, bC, bD, aK, aL, aj, E, F int32
	var bE, X, ak, al, bF, bG, bH, aM, bI, bJ, am, Y, an, bK, bL, bM int32
	var bN, aN, aO, aP, ao, aQ, bO, ap, aq, ar, as, at, bP, bQ, Z, bR int32
	var bS, bT, z, G, H, I, J, K, bU, bV, bW, L, A, N, O, P int32
	var Q, bX, bY, bZ, aR, au, aS, aT, aU, aV, b0, b1, b2, f, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, x, b9, ca, cb int32
	y = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	d = l0
	c = l1
	av = y
	o = y
	p = y
	aw = y
	q = y
e:
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	e = y
g:
	bf = m.G1
	if bf == 0 {
		goto h
	}
	R = av
	r = aw
i:
	bi = m.G1
	ay = 0
	if base.B2i32(bi == ay)|base.B2i32(e == ay) != 0 {
		goto j
	}
	aa = R
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	s = base.B2i32(aa == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ab = s
	t = o
	u = p
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	ad = ab
	ae = q
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	aD = ad
	aE = ae
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	af = aD
	T = t
	U = u
	v = aE
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ah = af
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	aI = ah
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	w = aI
	W = T
	D = U
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	aj = c
	E = W
	F = D
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	al = aj
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	aM = al
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	Y = aM
	an = w
O:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	aN = E
S:
	aO = Y
	aP = an
	ao = aN
	aQ = F
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	ap = aO
	aq = aP
	ar = ao
	as = aQ
	at = v
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	Z = d
X:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	z = Z
	G = ap
	H = aq
	I = ar
	J = as
	K = at
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	L = z
	A = G
	N = H
	O = I
	P = J
	Q = K
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	aR = L
	au = A
	aS = N
	aT = O
	aU = P
	aV = Q
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a1
	c = a7
	av = a2
	o = a4
	p = a3
	aw = a5
	q = a6
	goto e
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto g
h:
	bg = m.G0
	ax = bg - 16
	m.G0 = ax
	bh = *(*int32)(unsafe.Add(a, _consts[99]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn7630(m, c, R)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = d
		g = c
		h = R
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aa = bj
	goto k
l:
	s = aa
	goto m
n:
	if s != 0 {
		ap = c
		aq = s
		ar = o
		as = p
		at = q
		goto V
	}
	if d == 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	if d&3 != 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&31 != 12 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aA = az & -2
	ab = aA
	t = aA
	u = az
	goto o
p:
	B = ab
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(B == 27866300)
	if B == 27866300 {
		aD = B
		aE = aB
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ac != 0 {
		B = ac
		goto al
	}
	ad = ac
	ae = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn5108(m, t, 27866300)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bq = m.G1
	if bq == aC {
		f = d
		g = c
		h = ad
		i = t
		j = u
		k = ae
		l = aC
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = d + 20
	if u&1 != 0 {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bt
an:
	S = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if c == 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	if c&3 != 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	af = aH
	T = aG
	U = aH
	v = S
	goto w
am:
	aF = C
	goto an
x:
	V = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27866300 {
		aI = V
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ag != 0 {
		V = ag
		goto ao
	}
	ah = ag
	goto y
z:
	m.StepsLeft = b - 1
	Fn5108(m, U, 27866300)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		f = d
		g = c
		h = ah
		i = T
		j = U
		k = v
		l = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = c + 20
	if T&1 != 0 {
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = bA
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	w = ai
	W = 0
	D = base.B2i32(uint32(bB) <= uint32(v))
	goto E
ap:
	aJ = ai
	goto aq
F:
	if D != 0 {
		aO = c
		aP = w
		ao = W
		aQ = D
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		aR = d
		au = c
		aS = w
		aT = W
		aU = D
		aV = v
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aj = aL
	E = aL
	F = aK
	goto G
H:
	X = aj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27866300 {
		aM = X
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ak != 0 {
		X = ak
		goto ar
	}
	al = ak
	goto I
J:
	m.StepsLeft = b - 1
	Fn5108(m, E, 27866300)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = al
		h = w
		i = E
		j = F
		k = v
		l = 3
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
	am = w
at:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	Y = r + 8
	an = am
	goto O
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	am = bJ
	goto at
P:
	m.StepsLeft = b - 1
	Fn9223(m, d, 4406, Y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = d
		g = Y
		h = an
		i = E
		j = F
		k = v
		l = 4
		goto a
	}
	goto Q
R:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = bN
	goto S
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return ao
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5068(m, Z, 25185275, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ap
		h = aq
		i = ar
		j = as
		k = at
		l = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5109(m, z, 25185291)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = z
		g = G
		h = H
		i = I
		j = J
		k = K
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5109(m, A, 25185291)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = L
		g = A
		h = N
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5109(m, au, 25185291)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = aR
		g = au
		h = aS
		i = aT
		j = aU
		k = aV
		l = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, d, c int32
	var av, o, p, aw, q, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ax int32
	var bh, R, r, bi, ay, bj, bk, aa, bl, s, bm, bn, az, aA, ab, t int32
	var u, bo, B, aB, ac, ad, ae, bp, aC, bq, br, aD, aE, bs, C, bt int32
	var aF, S, bu, aG, aH, af, T, U, v, bv, V, ag, ah, bw, bx, by int32
	var aI, bz, ai, bA, aJ, bB, w, W, D, bC, bD, aK, aL, aj, E, F int32
	var bE, X, ak, al, bF, bG, bH, aM, bI, bJ, am, Y, an, bK, bL, bM int32
	var bN, aN, aO, aP, ao, aQ, bO, ap, aq, ar, as, at, bP, bQ, Z, bR int32
	var bS, bT, z, G, H, I, J, K, bU, bV, bW, L, A, N, O, P int32
	var Q, bX, bY, bZ, aR, au, aS, aT, aU, aV, b0, b1, b2, f, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, x, b9, ca, cb int32
	y = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	d = l0
	c = l1
	av = y
	o = y
	p = y
	aw = y
	q = y
e:
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	e = y
g:
	bf = m.G1
	if bf == 0 {
		goto h
	}
	R = av
	r = aw
i:
	bi = m.G1
	ay = 0
	if base.B2i32(bi == ay)|base.B2i32(e == ay) != 0 {
		goto j
	}
	aa = R
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	s = base.B2i32(aa == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ab = s
	t = o
	u = p
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	ad = ab
	ae = q
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	aD = ad
	aE = ae
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	af = aD
	T = t
	U = u
	v = aE
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ah = af
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	aI = ah
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	w = aI
	W = T
	D = U
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	aj = c
	E = W
	F = D
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	al = aj
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	aM = al
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	Y = aM
	an = w
O:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	aN = E
S:
	aO = Y
	aP = an
	ao = aN
	aQ = F
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	ap = aO
	aq = aP
	ar = ao
	as = aQ
	at = v
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	Z = d
X:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	z = Z
	G = ap
	H = aq
	I = ar
	J = as
	K = at
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	L = z
	A = G
	N = H
	O = I
	P = J
	Q = K
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	aR = L
	au = A
	aS = N
	aT = O
	aU = P
	aV = Q
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a1
	c = a7
	av = a2
	o = a4
	p = a3
	aw = a5
	q = a6
	goto e
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto g
h:
	bg = m.G0
	ax = bg - 16
	m.G0 = ax
	bh = *(*int32)(unsafe.Add(a, _consts[99]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn7630(m, c, R)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = d
		g = c
		h = R
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aa = bj
	goto k
l:
	s = aa
	goto m
n:
	if s != 0 {
		ap = c
		aq = s
		ar = o
		as = p
		at = q
		goto V
	}
	if d == 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	if d&3 != 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&31 != 12 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aA = az & -2
	ab = aA
	t = aA
	u = az
	goto o
p:
	B = ab
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(B == 27866300)
	if B == 27866300 {
		aD = B
		aE = aB
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ac != 0 {
		B = ac
		goto al
	}
	ad = ac
	ae = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn5108(m, t, 27866300)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bq = m.G1
	if bq == aC {
		f = d
		g = c
		h = ad
		i = t
		j = u
		k = ae
		l = aC
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = d + 20
	if u&1 != 0 {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bt
an:
	S = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if c == 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	if c&3 != 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	af = aH
	T = aG
	U = aH
	v = S
	goto w
am:
	aF = C
	goto an
x:
	V = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27866300 {
		aI = V
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ag != 0 {
		V = ag
		goto ao
	}
	ah = ag
	goto y
z:
	m.StepsLeft = b - 1
	Fn5108(m, U, 27866300)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		f = d
		g = c
		h = ah
		i = T
		j = U
		k = v
		l = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = c + 20
	if T&1 != 0 {
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = bA
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	w = ai
	W = 0
	D = base.B2i32(uint32(bB) < uint32(v))
	goto E
ap:
	aJ = ai
	goto aq
F:
	if D != 0 {
		aO = c
		aP = w
		ao = W
		aQ = D
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		aR = d
		au = c
		aS = w
		aT = W
		aU = D
		aV = v
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aj = aL
	E = aL
	F = aK
	goto G
H:
	X = aj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27866300 {
		aM = X
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ak != 0 {
		X = ak
		goto ar
	}
	al = ak
	goto I
J:
	m.StepsLeft = b - 1
	Fn5108(m, E, 27866300)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = al
		h = w
		i = E
		j = F
		k = v
		l = 3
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
	am = w
at:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	Y = r + 8
	an = am
	goto O
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	am = bJ
	goto at
P:
	m.StepsLeft = b - 1
	Fn9223(m, d, 4406, Y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = d
		g = Y
		h = an
		i = E
		j = F
		k = v
		l = 4
		goto a
	}
	goto Q
R:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = bN
	goto S
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return ao
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5068(m, Z, 25185275, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ap
		h = aq
		i = ar
		j = as
		k = at
		l = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5109(m, z, 25185291)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = z
		g = G
		h = H
		i = I
		j = J
		k = K
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5109(m, A, 25185291)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = L
		g = A
		h = N
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5109(m, au, 25185291)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = aR
		g = au
		h = aS
		i = aT
		j = aU
		k = aV
		l = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9328(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, c, B, p int32
	var C, q, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, ba, R, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, bk, Y, Z, aa, ab, ac, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	c = l0
	B = d
	p = d
	C = d
	q = d
	r = d
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	s = d
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = B
	i = C
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	u = t
n:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(s == F) != 0 {
		goto o
	}
	f = u
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	g = p
	x = q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	o = f
	y = x
	z = r
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	U = o
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	V = g
x:
	j = V
a:
	if j != 0 {
		goto y
	}
	W = c + 16
z:
	bi = m.G1
	if bi != 0 {
		goto A
	}
	X = W
B:
	A = X
b:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ai
	B = an
	p = aj
	C = ak
	q = al
	r = am
	goto h
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	m.StepsLeft = b
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = c + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if E != 0 {
		goto F
	}
	goto E
o:
	v = 0
	aA = m.G1
	if aA == 2 {
		goto G
	}
	H = v
	I = v
H:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	J = v
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	k = H
	l = I
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	n = k
N:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(J == N) != 0 {
		goto O
	}
	O = n
P:
	w = O
d:
	aW = m.G1
	if aW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G1
	if a6 == 1 {
		Y = u
		Z = p
		aa = q
		ab = r
		ac = 0
		goto c
	}
	f = Q
	goto p
G:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aG
	goto H
R:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Q = 0
	goto e
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = aN
	goto J
K:
	aP = m.G0
	K = aP - 16
	m.G0 = K
	aQ = *(*int32)(unsafe.Add(a, _consts[100]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[101]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28494480
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11181(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto R
	}
	O = aU
	goto P
Q:
	m.G0 = l + 16
	Q = w
	goto e
q:
	if f == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if a8 != 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if a9 == 0 {
		A = c + 16
		goto b
	}
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = 0
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if S == 0 {
		j = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	o = bc
	y = S
	z = i + 12
	goto t
u:
	m.StepsLeft = b - 1
	be = Fn9417(m, y, o, z)
	a = m.M
	b = m.StepsLeft
	T = 1
	bf = m.G1
	if bf == T {
		Y = o
		Z = g
		aa = y
		ab = z
		ac = T
		goto c
	}
	U = be
	goto v
w:
	if U == 0 {
		j = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = bh
	goto x
y:
	W = j
	goto z
A:
	X = c
	goto B
C:
	bk = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.G0 = i + 16
	m.StepsLeft = b
	return bk
}
func Fn9770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cH, cI, cJ, cK, cL, y, cM, cN, cO, cP, cQ, l, L, ay, bo int32
	var N, cR, cS, cT, cU, cV, cW, cX, d, cY, cZ, O, e, c0, bp, z int32
	var c1, c2, c3, c4, c5, q, c6, c7, c8, c9, da, db, dc, az, A, aA int32
	var P, bq, br, aB, dd, de, df, dg, dh, di, dj, Q, dk, dl, bs, dm int32
	var dn, aC, v, do, R, dp, bt, dq, dr, S, ds, dt, T, du, dv, bu int32
	var dw, aD, dx, bv, dy, dz, aE, aF, aG, aH, dA, dB, dC, dD, dE, dF int32
	var r, dG, dH, dI, dJ, dK, bw, s, U, dL, bx, by, bz, aI, aJ, dM int32
	var dN, bA, dO, aK, dP, n, bB, dQ, dR, bC, bD, V, W, dS, bE, dT int32
	var dU, dV, bF, o, dW, bG, bH, dX, dY, aL, dZ, X, d0, d1, bI, bJ int32
	var Y, f, d2, bK, d3, d4, d5, bL, Z, d6, bM, bN, d7, d8, aM, bO int32
	var d9, aa, ea, ab, eb, ec, ed, ee, ef, aN, eg, eh, ei, B, bP, bQ int32
	var ej, ek, el, em, en, eo, ep, C, eq, er, bR, bS, t, bT, D, es int32
	var et, eu, bU, ev, ew, aO, ex, ac, ey, E, ez, eA, bV, eB, ad, eC int32
	var bW, eD, ae, eE, eF, eG, aP, eH, aQ, eI, eJ, eK, af, ag, ah, eL int32
	var eM, eN, eO, eP, eQ, aR, eR, eS, eT, bX, eU, u, eV, aS, bY, eW int32
	var eX, p, bZ, eY, b0, eZ, b1, e0, aT, w, b2, e1, b3, c, e2, e3 int32
	var ai, e4, aj, e5, b4, ak, e6, aU, x, b5, b6, b7, b8, aV, b9, ca int32
	var cb, aW, cc, cd, e7, F, ce, e8, al, am, an, ao, e9, fa, fb, aX int32
	var fc, aY, fd, aZ, cf, fe, cg, ff, ap, a0, a1, a2, fg, a3, fh, fi int32
	var fj, fk, fl, a4, fm, fn, fo, aq, ch, ci, fp, fq, fr, fs, ft, fu int32
	var fv, a5, fw, fx, cj, fy, ar, a6, fz, ck, fA, fB, a7, fC, fD, fE int32
	var cl, fF, fG, cm, cn, fH, fI, fJ, fK, fL, fM, a8, fN, fO, fP, fQ int32
	var fR, a9, as, ba, bb, fS, bc, fT, fU, fV, fW, fX, bd, fY, fZ, f0 int32
	var at, co, cp, f1, f2, f3, f4, f5, f6, f7, be, f8, f9, cq, ga, au int32
	var bf, gb, cr, gc, gd, bg, ge, gf, gg, cs, gh, gi, ct, cu, gj, gk int32
	var gl, gm, gn, gp, bh, gq, gr, gs, gt, gu, av, G, H, I, gv, gw int32
	var aw, gx, gy, gz, cv, cw, cx, cy, gA, gB, bi, gC, bj, cz, gD, cA int32
	var gE, bk, gF, gG, gH, gI, gJ, gK, cB, gL, gM, ax, bl, gN, gO, gP int32
	var gQ, gR, gS, gT, bm, gU, cC, gV, gW, bn, gX, cD, gY, gZ, cE, cF int32
	var g0, g1, g2, g3, g4, g5, cG, g6, g7, g8, g9, ha, g, h, i, j int32
	var k, hb, hc, hd, he, hf, hg, J, hh, hi, hj int32
	K = 0
	cH = m.G1
	if cH == 2 {
		goto s
	}
	l = l0
	L = l1
	ay = K
	bo = K
	N = K
t:
	cR = m.G1
	if cR == 2 {
		goto u
	}
	d = K
v:
	cY = m.G1
	if cY == 0 {
		goto w
	}
	e = bo
x:
	c0 = m.G1
	bp = 0
	if base.B2i32(c0 == bp)|base.B2i32(d == bp) != 0 {
		goto y
	}
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	s = L
	U = ay
B:
	dL = m.G1
	if dL == 0 {
		goto C
	}
	aJ = U
D:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	aK = s
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
H:
	n = aK
	bB = aJ
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	V = bB
	W = N
K:
	dS = m.G1
	if V != 0 {
		goto L
	}
	bE = 1
M:
	if bE != 0 {
		goto N
	}
	o = W
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	X = V
Q:
	d0 = m.G1
	if d0 == 0 {
		goto R
	}
	Y = l
	f = X
S:
	d2 = m.G1
	if f != 0 {
		goto T
	}
	bK = 1
U:
	if bK != 0 {
		goto V
	}
	Z = Y
W:
	d6 = m.G1
	if d6 == 0 {
		goto X
	}
	aa = Z
Y:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
	u = o
aa:
	eV = m.G1
	if eV == 0 {
		goto ab
	}
	al = aa
	am = n
	an = f
	ao = u
ac:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	aX = am
ae:
	fc = m.G1
	if fc == 0 {
		goto af
	}
	ap = al
	a0 = aX
	a1 = an
	a2 = ao
ag:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
ai:
	fR = m.G1
	if fR == 0 {
		goto aj
	}
	a9 = ap
	as = a0
	ba = a1
	bb = a2
ak:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 7) != 0 {
		goto al
	}
am:
	gu = m.G1
	if gu == 0 {
		goto an
	}
	av = a9
	G = as
	H = ba
	I = bb
e:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	aw = av
ap:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 8) != 0 {
		goto aq
	}
ar:
	gz = m.G1
	if gz == 0 {
		goto as
	}
	cv = aw
	cw = G
	cx = H
	cy = I
at:
	gA = m.G1
	if gA == 0 {
		goto au
	}
	bk = cw
av:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 9) != 0 {
		goto aw
	}
ax:
	ha = m.G1
	if ha == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = cM
	L = cQ
	ay = cN
	bo = cO
	N = cP
	goto t
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = k
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 20
	m.StepsLeft = b
	return 0
u:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	d = cX
	goto v
w:
	cZ = m.G0
	O = cZ - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l
	e = O
	goto x
y:
	z = 0
	c1 = m.G1
	if c1 == 2 {
		goto az
	}
	az = 25339793
	A = 25176902
	aA = 25238014
	P = z
	bq = z
	br = z
	aB = z
aA:
	dd = m.G1
	if dd == 2 {
		goto aB
	}
	Q = z
aC:
	dk = m.G1
	if dk == 0 {
		goto aD
	}
	aC = bq
	v = br
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	R = aC
aG:
	dp = m.G1
	bt = 0
	if base.B2i32(dp == bt)|base.B2i32(Q == bt) != 0 {
		goto aH
	}
	S = R
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	T = aB
aK:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(Q == 1) != 0 {
		goto aL
	}
	aD = A
aM:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(Q == 2) != 0 {
		goto aN
	}
g:
	dz = m.G1
	if dz == 0 {
		goto aO
	}
h:
	dJ = m.G1
	if dJ == 1 {
		g = l
		h = L
		i = ay
		j = N
		k = 0
		goto a
	}
	goto z
az:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 28
	c5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	da = *(*int32)(unsafe.Add(a, uint32(q)+20))
	db = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	az = c6
	A = dc
	aA = c7
	P = c8
	bq = c9
	br = da
	aB = db
	goto aA
f:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aH
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aG
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	goto h
aB:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	Q = dj
	goto aC
aD:
	dl = m.G0
	bs = dl - 16
	m.G0 = bs
	m.StepsLeft = b - 1
	dm = Fn11010(m)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aC = base.B2i32(dn == 2)
	v = bs
	goto aE
aF:
	if aC != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	R = v + 12
	goto aG
aH:
	m.StepsLeft = b - 1
	dq = Fn11132(m, R)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aE = A
		aF = R
		aG = aB
		aH = 0
		goto f
	}
	S = dq
	goto aI
aJ:
	dt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = dt
	goto aK
aL:
	m.StepsLeft = b - 1
	dv = Fn5076(m, 0, S, T, A, P)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dw = m.G1
	if dw == bu {
		aE = A
		aF = S
		aG = T
		aH = bu
		goto f
	}
	aD = dv
	goto aM
aN:
	bv = 2
	m.StepsLeft = b - 1
	Fn5090(m, aD, az, aA, bv)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		aE = aD
		aF = S
		aG = T
		aH = bv
		goto f
	}
	goto g
aO:
	m.G0 = v + 16
	goto h
A:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = bw
	U = base.B2i32(bw == 0)
	goto B
C:
	if U != 0 {
		aI = U
		goto i
	}
	bx = s & 3
	if bx != 0 {
		aI = bx
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = base.B2i32(by&31 == 5)
	if by&31 == 5 {
		n = s
		bB = bz
		goto I
	}
	aI = bz
i:
	aJ = aI
	goto D
E:
	m.StepsLeft = b - 1
	dN = Fn7654(m, s, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dO = m.G1
	if dO == bA {
		g = l
		h = s
		i = aJ
		j = N
		k = bA
		goto a
	}
	aK = dN
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	goto H
J:
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = 127
	bD = int32(uint32(dR)>>22) & bC
	V = base.B2i32(bD != bC)
	W = bD
	goto K
L:
	bE = dS
	goto M
N:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 2) != 0 {
		goto aP
	}
	bF = W
aQ:
	o = bF
	goto O
aP:
	m.StepsLeft = b - 1
	dU = Fn4593(m, l)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = l
		h = n
		i = V
		j = W
		k = 2
		goto a
	}
	bF = dU
	goto aQ
P:
	bG = 0
	if o < bG {
		aL = bG
		goto j
	}
	bH = o & 16777215
	dX = *(*int32)(unsafe.Add(a, _consts[9]))
	if dX <= bH {
		aL = 0
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bH<<4)+uint32(_consts[10])))
	aL = dY
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	X = base.B2i32(2 <= dZ)
	goto Q
R:
	if X != 0 {
		ap = l
		a0 = n
		a1 = X
		a2 = o
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = 127
	bJ = int32(uint32(d1)>>22) & bI
	Y = bJ
	f = base.B2i32(bJ != bI)
	goto S
T:
	bK = d2
	goto U
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 3) != 0 {
		goto aR
	}
	bL = Y
aS:
	Z = bL
	goto W
aR:
	m.StepsLeft = b - 1
	d4 = Fn4593(m, n)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = Y
		h = n
		i = f
		j = o
		k = 3
		goto a
	}
	bL = d4
	goto aS
X:
	bM = 0
	if Z < bM {
		aM = bM
		goto k
	}
	bN = Z & 16777215
	d7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if d7 <= bN {
		aM = 0
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[10])))
	aM = d8
k:
	bO = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	d9 = base.B2i32(2 <= bO)
	if 2 <= bO {
		a9 = d9
		as = n
		ba = f
		bb = o
		goto ak
	}
	aa = e + 12
	goto Y
Z:
	ab = 0
	eb = m.G1
	if eb == 2 {
		goto aT
	}
	B = aa
	bP = ab
	bQ = ab
aU:
	ej = m.G1
	if ej == 2 {
		goto aV
	}
	C = ab
aW:
	eq = m.G1
	if eq == 0 {
		goto aX
	}
	t = bP
	bT = ab
	D = bQ
aY:
	es = m.G1
	if es == 0 {
		goto aZ
	}
a0:
	eu = m.G1
	bU = 0
	if base.B2i32(eu == bU)|base.B2i32(C == bU) != 0 {
		goto a1
	}
	aO = t
a2:
	ex = m.G1
	if ex == 0 {
		goto a3
	}
a4:
	ac = aO
a5:
	ey = m.G1
	if ey != 0 {
		goto a6
	}
	E = D + 12
a7:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(C == 1) != 0 {
		goto a8
	}
	ad = ac
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	ae = ad
bb:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(C == 2) != 0 {
		goto bc
	}
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	aP = ae
bf:
	eH = m.G1
	if eH == 0 {
		goto bg
	}
	aQ = aP
bh:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(C == 3) != 0 {
		goto bi
	}
bj:
	eK = m.G1
	if eK == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eU = m.G1
	if eU == 1 {
		g = aa
		h = n
		i = f
		j = o
		k = 4
		goto a
	}
	u = bX
	goto aa
aT:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)))
	eh = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	B = eg
	bP = eh
	bQ = ei
	goto aU
b:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = ah
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = af
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = D
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	bX = 0
	goto l
aV:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	C = ep
	goto aW
aX:
	er = m.G0
	bR = er - 16
	m.G0 = bR
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	t = bS
	bT = base.B2i32(bS == 0)
	D = bR
	goto aY
aZ:
	if bT != 0 {
		goto m
	}
	if t&3 != 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if et&31 == 5 {
		ac = t
		goto a5
	}
m:
	goto a0
a1:
	m.StepsLeft = b - 1
	ev = Fn7654(m, t, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		af = B
		ag = t
		ah = 0
		goto b
	}
	aO = ev
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	goto a4
a6:
	E = B
	goto a7
a8:
	m.StepsLeft = b - 1
	eA = Fn9612(m, ac, E)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eB = m.G1
	if eB == bV {
		af = E
		ag = ac
		ah = bV
		goto b
	}
	ad = eA
	goto a9
ba:
	if ad != 0 {
		aP = ad
		goto bf
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if eD != 0 {
		aQ = bW
		goto bh
	}
	ae = bW
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5068(m, ae, 25258078, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		af = E
		ag = ae
		ah = 2
		goto b
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = D + 16
	bX = aP
	goto l
bi:
	m.StepsLeft = b - 1
	Fn5068(m, aQ, 25221048, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		af = E
		ag = aQ
		ah = 3
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = aS + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if eW&32 != 0 {
		goto bl
	}
	p = bY
bm:
	bZ = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	eY = base.B2i32(bZ < 2)
	if bZ < 2 {
		av = eY
		G = p
		H = f
		I = u
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	eZ = base.B2i32(b0 == 0)
	if b0 == 0 {
		av = eZ
		G = p
		H = f
		I = u
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	e0 = base.B2i32(b1 == 0)
	if b1 == 0 {
		av = e0
		G = p
		H = f
		I = u
		goto e
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	w = e - 272
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	m.StepsLeft = b - 1
	b2 = Fn3959(m, u, p, w, 61)
	a = m.M
	b = m.StepsLeft
	if b2 == aT {
		goto bn
	}
	c = b2
bo:
	if c == 0 {
		cv = w
		cw = c
		cx = f
		cy = u
		goto at
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c&3 == 0 {
		x = c
		goto c
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e3 == 0 {
		goto bp
	}
	ai = c + 1
	if ai&3 == 0 {
		x = ai
		goto c
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if e4 == 0 {
		F = ai
		goto d
	}
	aj = c + 2
	if aj&3 == 0 {
		x = aj
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if e5 == 0 {
		F = aj
		goto d
	}
	b4 = 3
	ak = c + b4
	if ak&b4 == 0 {
		x = ak
		goto c
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if e6 == 0 {
		F = ak
		goto d
	}
	aU = c + 4
	if aU&3 != 0 {
		F = aU
		goto d
	}
	x = aU
c:
	b5 = x - 5
	b6 = x - 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	b8 = b5 + b7
	aV = b6 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ca = -2139062144
	if (16843008-b9|b9)&ca == ca {
		b5 = b8
		b6 = aV
		goto bq
	}
	cb = b8
	aW = aV
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 1
	cd = cb + cc
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if e7 != 0 {
		cb = cd
		aW = aW + cc
		goto br
	}
	F = cd
d:
	ce = F - c
bs:
	e8 = *(*int32)(unsafe.Add(a, _consts[83]))
	al = e8
	am = c
	an = ce
	ao = e2
	goto ac
bl:
	eX = *(*int32)(unsafe.Add(a, uint32(bY)))
	p = eX
	goto bm
bn:
	m.StepsLeft = b - 1
	e1 = Fn3958(m, p, w, 61)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto bt
	}
	b3 = w
bu:
	c = b3
	goto bo
bt:
	b3 = 0
	goto bu
bp:
	ce = 0
	goto bs
ad:
	m.StepsLeft = b - 1
	fa = Fn9507(m, ao, am, an, al)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = al
		h = am
		i = an
		j = ao
		k = 5
		goto a
	}
	aX = fa
	goto ae
af:
	aY = e + 4
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fd == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = cf
	if aZ == cf {
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	cg = aZ + 4
	ff = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(cg))) = 0
	m.StepsLeft = b - 1
	Fn5832(m, ff, fe)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return aX
ah:
	a3 = 0
	fh = m.G1
	if fh == 2 {
		goto bv
	}
	aq = ap
	ch = a3
	ci = a3
bw:
	fp = m.G1
	if fp == 2 {
		goto bx
	}
	a5 = a3
by:
	fw = m.G1
	if fw == 0 {
		goto bz
	}
	ar = ch
	a6 = ci
bA:
	fz = m.G1
	ck = 0
	if base.B2i32(fz == ck)|base.B2i32(a5 == ck) != 0 {
		goto bB
	}
	a7 = aq
bC:
	fC = m.G1
	if fC == 0 {
		goto bD
	}
bE:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a5 == 1) != 0 {
		goto bF
	}
bG:
	fG = m.G1
	if fG == 0 {
		goto bH
	}
bI:
	fQ = m.G1
	if fQ == 1 {
		g = ap
		h = a0
		i = a1
		j = a2
		k = 6
		goto a
	}
	goto ai
bv:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a4)))
	fn = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aq = fm
	ch = fo
	ci = fn
	goto bw
o:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cn
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cm
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bI
bx:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	a5 = fv
	goto by
bz:
	fx = m.G0
	cj = fx - 16
	m.G0 = cj
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = cj
	a6 = fy
	goto bA
bB:
	m.StepsLeft = b - 1
	fA = Fn9504(m, aq)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cm = aq
		cn = 0
		goto o
	}
	a7 = fA
	goto bC
bD:
	fD = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = fD
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5068(m, a6, 25205987, ar)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fF = m.G1
	if fF == cl {
		cm = a7
		cn = cl
		goto o
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bc = 0
	fT = m.G1
	if fT == 2 {
		goto bJ
	}
	at = as
	co = bc
	cp = bc
bK:
	f1 = m.G1
	if f1 == 2 {
		goto bL
	}
	be = bc
bM:
	f8 = m.G1
	if f8 == 0 {
		goto bN
	}
	au = co
	bf = cp
bO:
	gb = m.G1
	cr = 0
	if base.B2i32(gb == cr)|base.B2i32(be == cr) != 0 {
		goto bP
	}
	bg = at
bQ:
	ge = m.G1
	if ge == 0 {
		goto bR
	}
bS:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(be == 1) != 0 {
		goto bT
	}
bU:
	gi = m.G1
	if gi == 0 {
		goto bV
	}
bW:
	gt = m.G1
	if gt == 1 {
		g = a9
		h = as
		i = ba
		j = bb
		k = 7
		goto a
	}
	goto am
bJ:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	at = fY
	co = f0
	cp = fZ
	goto bK
p:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cu
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ct
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bf
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	goto bW
bL:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	be = f7
	goto bM
bN:
	f9 = m.G0
	cq = f9 - 16
	m.G0 = cq
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cq
	bf = ga
	goto bO
bP:
	m.StepsLeft = b - 1
	gc = Fn9504(m, at)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		ct = at
		cu = 0
		goto p
	}
	bg = gc
	goto bQ
bR:
	gf = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5068(m, bf, 25205987, au)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gh = m.G1
	if gh == cs {
		ct = bg
		cu = cs
		goto p
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = gw
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5068(m, aw, 25352768, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = aw
		h = G
		i = H
		j = I
		k = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gB = *(*int32)(unsafe.Add(a, _consts[30]))
	bi = e + 4
	gC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gC == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = cz
	if bj == cz {
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	cA = bj + 4
	gE = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cA))) = 0
	m.StepsLeft = b - 1
	Fn5832(m, gE, gD)
	a = m.M
	b = m.StepsLeft
q:
	bk = gB
	goto av
aw:
	gG = m.G1
	if gG == 2 {
		goto bX
	}
	ax = bk
	bl = 25176909
bY:
	gN = m.G1
	if gN == 2 {
		goto bZ
	}
	bm = 0
b0:
	gU = m.G1
	cC = 0
	if base.B2i32(gU == cC)|base.B2i32(bm == cC) != 0 {
		goto b1
	}
	bn = ax
b2:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bm == 1) != 0 {
		goto b3
	}
b4:
	gZ = m.G1
	if gZ == 0 {
		goto b5
	}
b6:
	g9 = m.G1
	if g9 == 1 {
		g = cv
		h = bk
		i = cx
		j = cy
		k = 9
		goto a
	}
	goto ax
bX:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(cB)))
	gM = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ax = gL
	bl = gM
	goto bY
r:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = cF
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bl
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	goto b6
bZ:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bm = gT
	goto b0
b1:
	m.StepsLeft = b - 1
	gV = Fn5194(m, ax, bl)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cE = ax
		cF = 0
		goto r
	}
	bn = gV
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5242(m, bn)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gY = m.G1
	if gY == cD {
		cE = bn
		cF = cD
		goto r
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, c, O int32
	var t, C, D, aN, u, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, aj int32
	var n, bV, aO, ak, bW, bX, bY, bZ, b0, P, b1, b2, b3, b4, Q, al int32
	var am, an, b5, b6, b7, b8, b9, ca, cb, cc, aP, aQ, aR, cd, ce, aS int32
	var cf, cg, ch, ci, cj, ck, cl, R, cm, cn, co, aT, cp, ao, cq, E int32
	var cr, cs, z, ct, v, cu, cv, cw, cx, aU, cy, cz, ap, cA, aV, cB int32
	var aq, cC, cD, aW, A, cE, cF, aX, cG, cH, aY, aZ, ar, cI, cJ, as int32
	var d, cK, cL, cM, cN, cO, cP, a0, cQ, cR, S, at, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, a1, c0, c1, a2, c2, c3, c4, c5, c6, c7, c8, a3 int32
	var c9, da, db, a4, a5, dc, o, dd, w, au, a6, B, de, av, T, a7 int32
	var df, aw, dg, a8, a9, ba, dh, bb, r, p, x, U, F, di, bc, bd int32
	var be, ax, ay, dj, dk, dl, az, dm, q, bf, dn, bg, bh, aA, do, dp int32
	var dq, G, dr, ds, H, I, dt, du, dv, dw, dx, dy, dz, dA, bi, dB int32
	var dC, J, K, dD, dE, dF, dG, dH, dI, dJ, aB, dK, bj, dL, bk, bl int32
	var dM, dN, aC, dO, V, dP, dQ, aD, dR, dS, bm, dT, bn, dU, bo, bp int32
	var bq, dV, dW, dX, dY, dZ, d0, br, d1, d2, d3, aE, d4, bs, d5, bt int32
	var aF, aG, aH, aI, aJ, d6, d7, W, d8, d9, ea, aK, L, X, Y, Z int32
	var aa, eb, ec, ab, ed, ee, ef, aL, ac, ad, ae, af, ag, eg, eh, ah int32
	var ai, ei, ej, ek, bu, bv, bw, bx, by, bz, el, em, aM, en, eo, ep int32
	var f, g, h, i, j, k, l, eq, er, es, et, eu, ev, y, ew, ex int32
	var ey int32
	N = 0
	bA = m.G1
	if bA == 2 {
		goto m
	}
	c = l0
	O = l1
	t = l2
	C = l3
	D = N
	aN = N
	u = N
n:
	bM = m.G1
	if bM == 2 {
		goto o
	}
	e = N
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	n = aN
r:
	bV = m.G1
	aO = 0
	if base.B2i32(bV == aO)|base.B2i32(e == aO) != 0 {
		goto s
	}
	ao = O
t:
	cq = m.G1
	if cq != 0 {
		goto u
	}
	E = base.B2i32(ao < 0)
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	d = C
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	o = E
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	r = o
	p = t
	x = d
	U = D
	F = u
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	ay = U
D:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	az = x
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
H:
	q = az
	bf = ay
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
	aA = bf
K:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	G = aA
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	H = r
	I = F
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	bs = c
S:
	d5 = m.G1
	if d5 == 0 {
		goto T
	}
	bt = bs
	aF = H
	aG = p
	aH = q
	aI = G
	aJ = I
U:
	d6 = m.G1
	if d6 == 0 {
		goto V
	}
	W = bt
W:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
	aK = W
	L = aF
	X = aG
	Y = aH
	Z = aI
	aa = aJ
e:
	eb = m.G1
	if eb == 0 {
		goto aa
	}
	ab = aK
ab:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	ef = m.G1
	if ef == 0 {
		goto ae
	}
	aL = ab
	ac = L
	ad = X
	ae = Y
	af = Z
	ag = aa
f:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	ah = aL
	ai = ac
ag:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	ek = m.G1
	if ek == 0 {
		goto aj
	}
	bu = ah
	bv = ai
	bw = ad
	bx = ae
	by = af
	bz = ag
ak:
	el = m.G1
	if el == 0 {
		goto al
	}
	aM = bu
am:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	ep = m.G1
	if ep == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 28
	bE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bF
	O = bL
	t = bG
	C = bH
	D = bI
	aN = bJ
	u = bK
	goto n
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = l
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 28
	m.StepsLeft = b
	return
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto p
q:
	bU = m.G0
	aj = bU - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = C
	n = aj
	goto r
s:
	ak = 0
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	Q = O
	al = c
	am = ak
	an = ak
ar:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto as
	}
	aP = ak
at:
	if base.B2i32(b5 == 0)|base.B2i32(aP == 0) != 0 {
		goto au
	}
	aS = Q
av:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cp = m.G1
	if cp == 1 {
		f = c
		g = O
		h = t
		i = C
		j = D
		k = u
		l = 0
		goto a
	}
	ao = aT
	goto t
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = b1
	al = b2
	am = b3
	an = b4
	goto ar
ax:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aR
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = an
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aT = 0
	goto g
as:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aP = cc
	goto at
au:
	aQ = 1
	aR = 0
	m.StepsLeft = b - 1
	cd = Fn8775(m, Q, al, am, an, aQ, aR)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aQ {
		goto ax
	}
	aS = cd
	goto av
aw:
	aT = aS
	goto g
u:
	E = ao
	goto v
w:
	if E != 0 {
		bt = c
		aF = E
		aG = t
		aH = C
		aI = D
		aJ = u
		goto U
	}
	cs = m.G0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cs-16)+12)) = z
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	v = ct
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if cu != 0 {
		goto az
	}
aA:
	cw = *(*int32)(unsafe.Add(a, uint32(v+16)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx&2147418113 == 1717960705 {
		goto aB
	}
	aU = v + 28
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	cz = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(aU) < uint32(cy+cz<<2) {
		v = aU
		goto ay
	}
b:
	aY = z + 68
aC:
	aZ = 2
	ar = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ar == 0 {
		as = aZ
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cI&126976 != 8192 {
		as = aZ
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = cJ
h:
	d = as
	goto x
i:
	aY = A - 8
	goto aC
c:
	cE = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	if cE == A {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = 5
	if cF&aX != aX {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	if cH&1 == 0 {
		goto i
	}
	goto b
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if aW == 0 {
		goto b
	}
	A = aW
	goto c
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(v+16)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cA&2 != 0 {
		A = ap
		goto c
	}
	aV = ap
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aV-4)))
	aq = cB & -4
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cC&2 == 0 {
		aV = aq
		goto aE
	}
	A = aq
	goto c
az:
	cv = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cv != 0 {
		goto aD
	}
	goto aA
y:
	cL = m.G1
	if cL == 2 {
		goto aF
	}
	S = d
	at = t
aG:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aH
	}
	a1 = 0
aI:
	if base.B2i32(cS == 0)|base.B2i32(a1 == 0) != 0 {
		goto aJ
	}
	a2 = S
aK:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	dc = m.G1
	if dc == a5 {
		f = c
		g = E
		h = t
		i = d
		j = D
		k = u
		l = a5
		goto a
	}
	o = a4
	goto z
aF:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	cR = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	S = cQ
	at = cR
	goto aG
aM:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = at
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	a4 = 0
	goto j
aH:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	c0 = Fn8756(m, S, at)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aM
	}
	a2 = c0
	goto aK
aL:
	a4 = a2
	goto j
A:
	w = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if w <= o {
		aK = c
		L = o
		X = t
		Y = d
		Z = w
		aa = u
		goto e
	}
	au = o + w
	if au <= 0 {
		aK = c
		L = o
		X = au
		Y = d
		Z = w
		aa = u
		goto e
	}
	a6 = base.B2i32(o < 0)
	if o < 0 {
		goto aN
	}
	B = o
aO:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if de&32 == 0 {
		goto aP
	}
	df = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aw = *(*int32)(unsafe.Add(a, uint32(df+B<<2)))
	if aw == -1 {
		aL = c
		ac = B
		ad = aw
		ae = d
		af = w
		ag = a6
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a8 = aw
	a9 = a6
	ba = dg
aQ:
	dh = *(*int32)(unsafe.Add(a, uint32(B<<2+ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+28))
	r = dh
	p = a8
	x = bb
	U = base.B2i32(bb == 0)
	F = a9
	goto B
aN:
	B = au
	goto aO
aP:
	av = d + 36
	T = *(*int32)(unsafe.Add(a, uint32(av+B<<2)))
	a7 = base.B2i32(T == -1)
	if T == -1 {
		aL = c
		ac = B
		ad = T
		ae = av
		af = w
		ag = a7
		goto f
	}
	a8 = T
	a9 = a7
	ba = w<<2 + av
	goto aQ
C:
	if U != 0 {
		ax = U
		goto k
	}
	bc = x & 3
	if bc != 0 {
		ax = bc
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = base.B2i32(bd&31 == 5)
	if bd&31 == 5 {
		q = x
		bf = be
		goto I
	}
	ax = be
k:
	ay = ax
	goto D
E:
	m.StepsLeft = b - 1
	dk = Fn7654(m, x, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		f = c
		g = r
		h = p
		i = x
		j = ay
		k = F
		l = 2
		goto a
	}
	az = dk
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = az
	goto H
J:
	bg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bh = base.B2i32(bg < r)
	if bg < r {
		bu = c
		bv = r
		bw = p
		bx = q
		by = bh
		bz = F
		goto ak
	}
	aA = bh
	goto K
L:
	m.StepsLeft = b - 1
	dp = Fn4628(m, c, q)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = c
		g = r
		h = p
		i = q
		j = aA
		k = F
		l = 3
		goto a
	}
	G = dp
	goto M
N:
	ds = *(*int32)(unsafe.Add(a, uint32(q+12)))
	H = r - p
	I = ds
	goto O
P:
	m.StepsLeft = b - 1
	Fn9666(m, c, p, H, q, 0, I)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = c
		g = H
		h = p
		i = q
		j = G
		k = I
		l = 4
		goto a
	}
	goto Q
R:
	dw = m.G1
	if dw == 2 {
		goto aR
	}
	J = c
	K = G
aS:
	dD = m.G1
	if dD == 2 {
		goto aT
	}
	aB = 0
aU:
	dK = m.G1
	if K != 0 {
		goto aV
	}
	bj = 1
aW:
	if bj != 0 {
		goto aX
	}
	V = J
aY:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	aD = K
a0:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aB == 1) != 0 {
		goto a1
	}
	bn = V
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d4 = m.G1
	if d4 == 1 {
		f = c
		g = H
		h = p
		i = q
		j = G
		k = I
		l = 5
		goto a
	}
	bs = aE
	goto S
aR:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bi)))
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = dB
	K = dC
	goto aS
l:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bq
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	aE = 0
	goto d
aT:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aB = dJ
	goto aU
aV:
	bj = dK
	goto aW
aX:
	dL = m.G1
	bk = 0
	if base.B2i32(dL == bk)|base.B2i32(aB == bk) != 0 {
		goto a4
	}
	aC = J
a5:
	dO = m.G1
	if dO == 0 {
		goto a6
	}
	V = aC
	goto aY
a4:
	bl = 0
	m.StepsLeft = b - 1
	dM = Fn4625(m, J, bl)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bo = J
		bp = K
		bq = bl
		goto l
	}
	aC = dM
	goto a5
a6:
	aE = aC
	goto d
aZ:
	dQ = *(*int32)(unsafe.Add(a, uint32(K+68)))
	aD = dQ & 16777215
	goto a0
a1:
	m.StepsLeft = b - 1
	dS = Fn4625(m, V, aD)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dT = m.G1
	if dT == bm {
		bo = V
		bp = aD
		bq = bm
		goto l
	}
	bn = dS
	goto a2
a3:
	aE = bn
	goto d
T:
	m.G0 = n + 32
	m.StepsLeft = b
	return
V:
	d7 = *(*int32)(unsafe.Add(a, _consts[102]))
	W = d7
	goto W
X:
	m.StepsLeft = b - 1
	Fn5068(m, W, 25292733, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = W
		g = aF
		h = aG
		i = aH
		j = aI
		k = aJ
		l = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	ec = *(*int32)(unsafe.Add(a, _consts[102]))
	ab = ec
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5068(m, ab, 25221441, n)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		f = ab
		g = L
		h = X
		i = Y
		j = Z
		k = aa
		l = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	eh = *(*int32)(unsafe.Add(a, _consts[102]))
	ah = eh
	ai = n + 16
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5068(m, ah, 25292771, ai)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = ah
		g = ai
		h = ad
		i = ae
		j = af
		k = ag
		l = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = em
	goto am
an:
	m.StepsLeft = b - 1
	Fn5068(m, aM, 25292012, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = aM
		g = bv
		h = bw
		i = bx
		j = by
		k = bz
		l = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, d int32
	var e, f, c, ar, aa, as, B, bc, bd, be, bf, bg, bh, bi, g, bj int32
	var bk, at, bl, J, s, bm, au, K, L, bn, av, aw, N, ab, bo, ax int32
	var ac, bp, ay, bq, br, O, bs, az, aA, aB, bt, bu, ad, bv, bw, bx int32
	var aC, P, Q, R, by, bz, aD, bA, ae, bB, bC, aE, aF, S, af, t int32
	var bD, aG, u, T, bE, aH, C, bF, bG, bH, U, bI, v, bJ, bK, bL int32
	var D, bM, bN, aI, aJ, ag, E, bO, V, i, bP, bQ, bR, w, bS, x int32
	var bT, bU, bV, F, bW, aK, bX, aL, aM, ah, bY, ai, y, aN, aO, bZ int32
	var b0, aP, aQ, aR, z, G, H, I, b1, aS, aj, ak, W, al, b2, aT int32
	var X, am, an, ao, b3, b4, b5, Y, Z, b6, b7, b8, aU, aV, ap, aW int32
	var aX, aY, b9, ca, cb, aq, cc, cd, ce, j, k, l, n, o, p, q int32
	var cf, cg, ch, ci, cj, ck, r, cl, cm, cn int32
	A = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	d = l0
	e = l1
	f = l2
	c = l3
	ar = A
	aa = A
	as = A
	B = A
g:
	bc = m.G1
	if bc == 2 {
		goto h
	}
	g = A
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	J = ar
	s = as
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	K = J
	L = aa
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	N = K
	ab = L
o:
	bo = m.G1
	if N != 0 {
		goto p
	}
	ax = 1
q:
	ac = 0
	bp = m.G1
	if base.B2i32(bp == ac)|base.B2i32(g == ac) != 0 {
		goto r
	}
	ay = ac
s:
	if ay != 0 {
		goto t
	}
	O = ab
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	P = N
	Q = O
	R = B
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	ae = P
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	aF = Q
A:
	S = ae
	af = aF
	t = R
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	u = S
	T = af
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	C = T
F:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	U = d
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	v = U
J:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	D = C
L:
	bM = m.G1
	if bM == 0 {
		goto M
	}
	aI = u
N:
	aJ = v
	ag = aI
	E = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto P
	}
	V = aJ
	i = ag
Q:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	w = E
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	x = V
U:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	F = w
W:
	bW = m.G1
	if F != 0 {
		goto X
	}
	aK = 1
Y:
	if aK == 0 {
		aJ = x
		ag = i
		E = F
		goto O
	}
	bX = m.G1
	if bX == 0 {
		z = x
		G = c
		H = i
		I = F
		goto b
	}
	aL = x
	aM = i
	ah = F
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	aP = aL
	aQ = c
	aR = aM
ab:
	z = aP
	G = aQ
	H = aR
	I = ah
b:
	b1 = m.G1
	if b1 != 0 {
		goto ac
	}
	aS = f - z
ad:
	aj = z
	ak = G
	W = aS
	al = I
c:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	aT = aj
	X = ak
	am = W
	an = al
	ao = t
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	Y = aT
	Z = e
ah:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	aU = Y
	aV = Z
	ap = X
	aW = am
	aX = an
	aY = ao
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	aq = aU
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = a4
	e = bb
	f = a5
	c = a6
	ar = a7
	aa = a8
	as = a9
	B = ba
	goto g
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 32
	m.StepsLeft = b
	return 0
h:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto i
j:
	bk = m.G0
	at = bk - 32
	m.G0 = at
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	J = bl & 1
	s = at
	goto k
l:
	if J != 0 {
		aT = d
		X = c
		am = J
		an = aa
		ao = B
		goto af
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	K = au & 3145728
	L = au
	goto m
n:
	if K != 0 {
		S = K
		af = L
		t = B
		goto B
	}
	av = 127
	aw = int32(uint32(L)>>22) & av
	N = base.B2i32(aw != av)
	ab = aw
	goto o
p:
	ax = bo
	goto q
r:
	ay = ax
	goto s
t:
	m.StepsLeft = b - 1
	bq = Fn4593(m, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = d
		k = e
		l = c
		n = N
		o = ab
		p = B
		q = 0
		goto a
	}
	O = bq
	goto u
v:
	az = d + 16
	aA = 0
	if O < aA {
		ad = aA
		goto d
	}
	aB = O & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	if bt <= aB {
		ad = 0
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[10])))
	ad = bu
d:
	bv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bw&32 != 0 {
		goto ar
	}
	aC = az
as:
	P = aC
	Q = ad
	R = bv
	goto w
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = bx
	goto as
x:
	m.StepsLeft = b - 1
	bz = Fn9526(m, P, R, Q)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bA = m.G1
	if bA == aD {
		j = d
		k = e
		l = c
		n = P
		o = Q
		p = R
		q = aD
		goto a
	}
	ae = bz
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bC&-3145729 | ae
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = aE
	goto A
C:
	if S == 3145728 {
		aU = d
		aV = e
		ap = c
		aW = S
		aX = af
		aY = t
		goto al
	}
	aG = 0
	u = aG
	T = base.B2i32(e == aG)
	goto D
E:
	if T != 0 {
		aj = d
		ak = c
		W = u
		al = T
		goto c
	}
	aH = base.B2i32(uint32(f) <= uint32(e))
	if uint32(f) <= uint32(e) {
		aj = d
		ak = c
		W = u
		al = aH
		goto c
	}
	C = aH
	goto F
G:
	m.StepsLeft = b - 1
	bG = Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = d
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 2
		goto a
	}
	U = bG
	goto H
I:
	if U != 0 {
		aL = U
		aM = u
		ah = C
		goto Z
	}
	v = f
	goto J
K:
	m.StepsLeft = b - 1
	bK = Fn8945(m, c, e, v, v)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = v
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 3
		goto a
	}
	D = bK
	goto L
M:
	bN = base.B2i32(D == 0)
	if D == 0 {
		z = v
		G = c
		H = bN
		I = D
		goto b
	}
	aI = v
	goto N
P:
	V = ag
	i = E
	goto Q
R:
	m.StepsLeft = b - 1
	bQ = Fn4639(m, E, f, 0, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = V
		k = e
		l = c
		n = i
		o = E
		p = t
		q = 4
		goto a
	}
	w = bQ
	goto S
T:
	if uint32(w-9) < 5 {
		goto e
	}
	if w == 32 {
		goto e
	}
	if w != 0 {
		z = V
		G = c
		H = i
		I = w
		goto b
	}
e:
	x = i
	goto U
V:
	m.StepsLeft = b - 1
	bU = Fn8945(m, c, e, x, f)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = x
		k = e
		l = c
		n = i
		o = w
		p = t
		q = 5
		goto a
	}
	F = bU
	goto W
X:
	aK = bW
	goto Y
aa:
	ai = f
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = ai - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aN != 0 {
		goto au
	}
av:
	b0 = base.B2i32(uint32(e) < uint32(y))
	if uint32(e) < uint32(y) {
		ai = y
		goto at
	}
	aP = e
	aQ = b0
	aR = y
	goto ab
au:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[103]))))
	bZ = base.B2i32(aO == 0)
	if aO == 0 {
		z = ai
		G = bZ
		H = y
		I = ah
		goto b
	}
	goto av
ac:
	aS = H
	goto ad
ae:
	m.G0 = s + 32
	m.StepsLeft = b
	return W
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[104]))
	Y = b5
	Z = s + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5068(m, Y, 25205401, Z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = Y
		k = Z
		l = X
		n = am
		o = an
		p = ao
		q = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ca = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	cb = *(*int32)(unsafe.Add(a, _consts[104]))
	aq = cb
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5068(m, aq, 25202863, s)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = aq
		k = aV
		l = ap
		n = aW
		o = aX
		p = aY
		q = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cM, cN, cO, cP, cQ, t, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, r, w, z, A, aM, B, C, D, E, F, G, c2, c3, c4 int32
	var c5, c6, c7, c8, d, c9, bI, da, db, c, dc, bJ, dd, de, df, dg int32
	var dh, bK, di, dj, q, ae, dk, dl, dm, dn, do, dp, dq, af, dr, bL int32
	var ds, bM, bN, dt, Q, bO, ag, bP, du, bQ, dv, dw, dx, bR, dy, dz int32
	var dA, dB, aN, dC, dD, dE, aO, aP, dF, dG, dH, dI, dJ, dK, bS, dL int32
	var dM, dN, bT, dO, dP, dQ, dR, dS, dT, dU, ah, dV, dW, dX, dY, ai int32
	var R, aQ, aR, dZ, d0, d1, d2, d3, d4, d5, aj, d6, bU, bV, d7, d8 int32
	var ak, d9, ea, bW, eb, aS, ec, bX, ed, aT, aU, aV, ee, ef, eg, eh int32
	var ei, ej, al, ek, el, em, en, eo, ep, eq, er, es, et, am, eu, ev int32
	var ew, ex, an, S, aW, aX, ey, ez, eA, eB, eC, eD, eE, ao, eF, bY int32
	var bZ, eG, eH, ap, eI, eJ, b0, eK, aY, eL, b1, eM, aZ, a0, a1, eN int32
	var eO, eP, eQ, eR, eS, aq, eT, eU, eV, eW, eX, b2, eY, eZ, e0, e1 int32
	var e2, ar, e3, e4, e5, e6, as, T, a2, a3, e7, e8, e9, fa, fb, fc int32
	var fd, at, fe, b3, b4, ff, fg, au, fh, fi, b5, fj, a4, fk, b6, fl int32
	var a5, a6, a7, fm, fn, fo, fp, fq, fr, av, fs, ft, fu, fv, fw, b7 int32
	var fx, fy, fz, fA, fB, aw, fC, fD, fE, fF, ax, U, a8, a9, fG, fH int32
	var fI, fJ, fK, fL, fM, ay, fN, b8, b9, fO, fP, az, fQ, fR, ca, fS int32
	var ba, fT, cb, fU, bb, bc, bd, fV, fW, fX, fY, fZ, f0, aA, f1, f2 int32
	var f3, f4, f5, cc, f6, f7, f8, f9, ga, aB, gb, gc, gd, ge, aC, V int32
	var be, bf, gf, gg, gh, gi, gj, gk, gl, aD, gm, cd, ce, gn, gp, aE int32
	var gq, gr, cf, gs, bg, gt, cg, gu, bh, bi, bj, gv, gw, gx, gy, gz int32
	var gA, aF, gB, gC, gD, gE, gF, ch, ci, cj, gG, bk, bl, ck, x, gH int32
	var cl, cm, cn, H, I, s, co, cp, y, bm, bn, gI, gJ, gK, cq, cr int32
	var gL, L, bo, gM, gN, gO, N, gP, aG, J, gQ, cs, gR, bp, gS, gT int32
	var gU, gV, gW, bq, gX, gY, gZ, W, ct, cu, g0, g1, g2, g3, g4, g5 int32
	var g6, cv, g7, cw, g8, aH, aI, g9, cx, br, ha, hb, O, hc, bs, cy int32
	var hd, cz, cA, he, hf, hg, hh, hi, hj, bt, hk, hl, hm, cB, hn, bu int32
	var ho, cC, K, hp, hq, hr, X, hs, cD, ht, hu, hv, hw, hx, Y, hy int32
	var hz, hA, hB, hC, bv, bw, bx, by, cE, hD, hE, hF, hG, hH, hI, hJ int32
	var cF, hK, hL, Z, bz, bA, hM, cG, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var aa, hV, hW, hX, hY, hZ, h0, h1, P, h2, h3, h4, cH, aJ, aK, h5 int32
	var h6, h7, aL, h8, cI, h9, ia, ib, ic, id, ab, ie, ig, ih, ii, ij int32
	var bB, bC, bD, bE, cJ, ik, il, im, in, io, ip, iq, cK, ir, is, ac int32
	var bF, bG, it, cL, iu, iv, iw, ix, iy, iz, iA, iB, ad, iC, iD, iE int32
	var iF, iG, bH, iH, iI, e, f, g, h, i, j, k, l, n, o, p int32
	var iJ, iK, iL, iM, iN, iO, u, iP, iQ, iR int32
	v = 0
	cM = m.G1
	if cM == 2 {
		goto s
	}
	r = l0
	w = l1
	z = v
	A = v
	aM = v
	B = v
	C = v
	D = v
	E = v
	F = v
	G = v
t:
	c2 = m.G1
	if c2 == 2 {
		goto u
	}
	d = v
v:
	c9 = m.G1
	bI = 0
	if base.B2i32(c9 == bI)|base.B2i32(d == bI) != 0 {
		goto w
	}
	c = aM
x:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
J:
	gF = m.G1
	if gF == 0 {
		goto K
	}
	bl = w
	ck = A
	x = D
L:
	gH = m.G1
	if gH == 0 {
		goto M
	}
	cm = bl
	cn = B
	H = E
	I = F
N:
	s = cm
	co = z
	cp = ck
	y = cn
	bm = C
	bn = G
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto P
	}
	L = co
	bo = cp
Q:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
	N = bm
S:
	gP = m.G1
	if gP == 0 {
		goto T
	}
	aG = bo
	J = bn
U:
	gQ = m.G1
	cs = 0
	if J&base.B2i32(gQ == cs) == cs {
		goto V
	}
	K = aG
W:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 9) != 0 {
		goto X
	}
	X = L
Y:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 10) != 0 {
		goto Z
	}
aa:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(d == 11) != 0 {
		goto ab
	}
	P = X
ac:
	h2 = m.G1
	if h2 == 0 {
		goto ad
	}
	aJ = P
	aK = N
ae:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(d == 12) != 0 {
		goto af
	}
	aL = aJ
ag:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 13) != 0 {
		goto ah
	}
ai:
	iG = m.G1
	if iG == 0 {
		goto aj
	}
i:
	iI = m.G1
	if iI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 44
	cQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = cR
	w = c1
	z = cS
	A = cT
	aM = cU
	B = cV
	C = cW
	D = cX
	E = cY
	F = cZ
	G = c0
	goto t
a:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = p
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 44
	m.StepsLeft = b
	return 0
u:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	d = c8
	goto v
w:
	m.StepsLeft = b - 1
	da = Fn9908(m, r, w)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		e = w
		f = z
		g = A
		h = aM
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 0
		goto a
	}
	c = da
	goto x
y:
	bJ = 0
	dd = m.G1
	if dd == 2 {
		goto al
	}
	q = r
	ae = 4639
am:
	dk = m.G1
	if dk == 2 {
		goto an
	}
	af = bJ
ao:
	dr = m.G1
	if dr != 0 {
		goto ap
	}
	bL = base.B2i32(q == 0)
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
as:
	du = m.G1
	bQ = 0
	if base.B2i32(du == bQ)|base.B2i32(af == bQ) != 0 {
		goto at
	}
au:
	dw = m.G1
	if dw == 0 {
		goto j
	}
b:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(af == 1) != 0 {
		goto av
	}
aw:
	dz = m.G1
	if dz == 0 {
		goto ax
	}
ay:
	dA = m.G1
	if dA == 0 {
		goto az
	}
	aN = q
aA:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(af == 2) != 0 {
		goto aB
	}
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
j:
	bT = 1
	dO = m.G1
	if dO == bT {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = bT
		goto a
	}
	goto z
al:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bK)))
	dj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	q = di
	ae = dj
	goto am
c:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aP
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ae
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	goto j
an:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	af = dq
	goto ao
ap:
	bL = bJ
	goto aq
ar:
	if bL != 0 {
		goto b
	}
	if q&3 != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bM&31 != 2 {
		goto b
	}
	bN = 8194
	if bM&bN == bN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q+68))) = ae
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = dt
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = Q | 131072
	if Q != bO {
		goto aF
	}
aG:
	goto as
aF:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if Q == ag {
		goto aH
	}
	bP = ag
aI:
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if ag != Q {
		Q = ag
		goto aE
	}
	goto aG
aH:
	bP = bO
	goto aI
at:
	m.StepsLeft = b - 1
	Fn4392(m, q, 5022, ae)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aO = q
		aP = 0
		goto c
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5071(m, q, 2)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dy = m.G1
	if dy == bR {
		aO = q
		aP = bR
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dB = *(*int32)(unsafe.Add(a, _consts[76]))
	aN = dB
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5068(m, aN, 25192859, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aO = aN
		aP = 2
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dQ = m.G1
	if dQ == 2 {
		goto aJ
	}
	ai = r
	R = 25172468
	aQ = 3788
	aR = -1
aK:
	dZ = m.G1
	if dZ == 2 {
		goto aL
	}
	aj = 0
aM:
	d6 = m.G1
	bU = 0
	if base.B2i32(d6 == bU)|base.B2i32(aj == bU) != 0 {
		goto aN
	}
	ak = ai
aO:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aj == 1) != 0 {
		goto aP
	}
	aS = R
aQ:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aj == 2) != 0 {
		goto aR
	}
k:
	en = m.G1
	if en == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 2
		goto a
	}
	goto B
aJ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = dV
	R = dW
	aQ = dX
	aR = dY
	goto aK
d:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aV
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aT
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aR
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	goto k
aL:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aj = d5
	goto aM
aN:
	bV = 0
	m.StepsLeft = b - 1
	d7 = Fn4434(m, ai, bV, 10)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aT = ai
		aU = R
		aV = bV
		goto d
	}
	ak = d7
	goto aO
aP:
	m.StepsLeft = b - 1
	ea = Fn9981(m, R)
	a = m.M
	b = m.StepsLeft
	bW = 1
	eb = m.G1
	if eb == bW {
		aT = ak
		aU = R
		aV = bW
		goto d
	}
	aS = ea
	goto aQ
aR:
	bX = 1
	m.StepsLeft = b - 1
	Fn10948(m, ak, aS, aQ, aR, bX)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == bX {
		aT = ak
		aU = aS
		aV = 2
		goto d
	}
	goto k
C:
	ep = m.G1
	if ep == 2 {
		goto aS
	}
	an = r
	S = 25303537
	aW = 3788
	aX = -1
aT:
	ey = m.G1
	if ey == 2 {
		goto aU
	}
	ao = 0
aV:
	eF = m.G1
	bY = 0
	if base.B2i32(eF == bY)|base.B2i32(ao == bY) != 0 {
		goto aW
	}
	ap = an
aX:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ao == 1) != 0 {
		goto aY
	}
	aY = S
aZ:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ao == 2) != 0 {
		goto a0
	}
l:
	eW = m.G1
	if eW == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 3
		goto a
	}
	goto D
aS:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	ev = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eu
	S = ev
	aW = ew
	aX = ex
	goto aT
e:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = a1
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aX
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	goto l
aU:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ao = eE
	goto aV
aW:
	bZ = 0
	m.StepsLeft = b - 1
	eG = Fn4434(m, an, bZ, 10)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aZ = an
		a0 = S
		a1 = bZ
		goto e
	}
	ap = eG
	goto aX
aY:
	m.StepsLeft = b - 1
	eJ = Fn9981(m, S)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eK = m.G1
	if eK == b0 {
		aZ = ap
		a0 = S
		a1 = b0
		goto e
	}
	aY = eJ
	goto aZ
a0:
	b1 = 1
	m.StepsLeft = b - 1
	Fn10948(m, ap, aY, aW, aX, b1)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == b1 {
		aZ = ap
		a0 = aY
		a1 = 2
		goto e
	}
	goto l
E:
	b2 = 0
	eY = m.G1
	if eY == 2 {
		goto a1
	}
	as = r
	T = 25194401
	a2 = 4640
	a3 = b2
a2:
	e7 = m.G1
	if e7 == 2 {
		goto a3
	}
	at = b2
a4:
	fe = m.G1
	b3 = 0
	if base.B2i32(fe == b3)|base.B2i32(at == b3) != 0 {
		goto a5
	}
	au = as
a6:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(at == 1) != 0 {
		goto a7
	}
	a4 = T
a8:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(at == 2) != 0 {
		goto a9
	}
m:
	fv = m.G1
	if fv == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 4
		goto a
	}
	goto F
a1:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 16
	e2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = e3
	T = e4
	a2 = e5
	a3 = e6
	goto a2
f:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = a7
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a5
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a3
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	goto m
a3:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	at = fd
	goto a4
a5:
	b4 = 0
	m.StepsLeft = b - 1
	ff = Fn4434(m, as, b4, 10)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		a5 = as
		a6 = T
		a7 = b4
		goto f
	}
	au = ff
	goto a6
a7:
	m.StepsLeft = b - 1
	fi = Fn9981(m, T)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fj = m.G1
	if fj == b5 {
		a5 = au
		a6 = T
		a7 = b5
		goto f
	}
	a4 = fi
	goto a8
a9:
	b6 = 1
	m.StepsLeft = b - 1
	Fn10948(m, au, a4, a2, a3, b6)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == b6 {
		a5 = au
		a6 = a4
		a7 = 2
		goto f
	}
	goto m
G:
	b7 = 0
	fx = m.G1
	if fx == 2 {
		goto ba
	}
	ax = r
	U = 25186288
	a8 = 4641
	a9 = b7
bb:
	fG = m.G1
	if fG == 2 {
		goto bc
	}
	ay = b7
bd:
	fN = m.G1
	b8 = 0
	if base.B2i32(fN == b8)|base.B2i32(ay == b8) != 0 {
		goto be
	}
	az = ax
bf:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(ay == 1) != 0 {
		goto bg
	}
	ba = U
bh:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(ay == 2) != 0 {
		goto bi
	}
n:
	f4 = m.G1
	if f4 == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 5
		goto a
	}
	goto H
ba:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	fD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = fC
	U = fD
	a8 = fE
	a9 = fF
	goto bb
g:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = bd
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bb
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a9
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	goto n
bc:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	ay = fM
	goto bd
be:
	b9 = 0
	m.StepsLeft = b - 1
	fO = Fn4434(m, ax, b9, 10)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		bb = ax
		bc = U
		bd = b9
		goto g
	}
	az = fO
	goto bf
bg:
	m.StepsLeft = b - 1
	fR = Fn9981(m, U)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fS = m.G1
	if fS == ca {
		bb = az
		bc = U
		bd = ca
		goto g
	}
	ba = fR
	goto bh
bi:
	cb = 1
	m.StepsLeft = b - 1
	Fn10948(m, az, ba, a8, a9, cb)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cb {
		bb = az
		bc = ba
		bd = 2
		goto g
	}
	goto n
I:
	cc = 0
	f6 = m.G1
	if f6 == 2 {
		goto bj
	}
	aC = r
	V = 25328927
	be = 4642
	bf = cc
bk:
	gf = m.G1
	if gf == 2 {
		goto bl
	}
	aD = cc
bm:
	gm = m.G1
	cd = 0
	if base.B2i32(gm == cd)|base.B2i32(aD == cd) != 0 {
		goto bn
	}
	aE = aC
bo:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aD == 1) != 0 {
		goto bp
	}
	bg = V
bq:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aD == 2) != 0 {
		goto br
	}
o:
	gE = m.G1
	if gE == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 6
		goto a
	}
	goto J
bj:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aB)))
	gc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = gb
	V = gc
	be = gd
	bf = ge
	goto bk
h:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = bj
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bf
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 16
	goto o
bl:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aD = gl
	goto bm
bn:
	ce = 0
	m.StepsLeft = b - 1
	gn = Fn4434(m, aC, ce, 10)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		bh = aC
		bi = V
		bj = ce
		goto h
	}
	aE = gn
	goto bo
bp:
	m.StepsLeft = b - 1
	gr = Fn9981(m, V)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gs = m.G1
	if gs == cf {
		bh = aE
		bi = V
		bj = cf
		goto h
	}
	bg = gr
	goto bq
br:
	cg = 1
	m.StepsLeft = b - 1
	Fn10948(m, aE, bg, be, bf, cg)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cg {
		bh = aE
		bi = bg
		bj = 2
		goto h
	}
	goto o
K:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = 0
	cj = base.B2i32(ch&8192 == ci)
	if cj == ci {
		goto bs
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bk = gG
bt:
	bl = base.B2i32(bk <= 0)
	ck = cj
	x = bk
	goto L
bs:
	bk = int32(uint32(ch)>>15) & 127
	goto bt
M:
	if bl != 0 {
		goto i
	}
	cl = 0
	cm = cl
	cn = cl
	H = c + 12
	I = c + 20
	goto N
P:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gJ&32 != 0 {
		goto bu
	}
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	cq = gK
bv:
	cr = cq + y
	gL = *(*int32)(unsafe.Add(a, uint32(cr)))
	L = gL
	bo = cr
	goto Q
bu:
	cq = H
	goto bv
R:
	m.StepsLeft = b - 1
	gN = Fn9970(m, L)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e = s
		f = L
		g = bo
		h = c
		i = y
		j = bm
		k = x
		l = H
		n = I
		o = bn
		p = 7
		goto a
	}
	N = gN
	goto S
T:
	aG = s
	J = base.B2i32(0 <= s+1073741824)
	goto U
V:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 8) != 0 {
		goto bw
	}
	bu = aG
bx:
	ho = m.G1
	if ho != 0 {
		goto by
	}
	cC = bu >> 1
bz:
	K = cC
	goto W
bw:
	bp = 0
	gS = m.G1
	if gS == 2 {
		goto bA
	}
	W = s
	ct = bp
	cu = bp
bB:
	g0 = m.G1
	if g0 == 2 {
		goto bC
	}
	cv = bp
bD:
	g7 = m.G1
	if g7 == 0 {
		goto bE
	}
	aH = ct
	aI = cu
bF:
	g9 = m.G1
	cx = 0
	if base.B2i32(g9 == cx)|base.B2i32(cv == cx) != 0 {
		goto bG
	}
	O = aH
bH:
	hc = m.G1
	if hc == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hn = m.G1
	if hn == 1 {
		e = s
		f = L
		g = aG
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 8
		goto a
	}
	bu = cB
	goto bx
bA:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 12
	gW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bq)))
	gY = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	W = gX
	ct = gY
	cu = gZ
	goto bB
bJ:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = W
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aI
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	cB = 0
	goto p
bC:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	cv = g6
	goto bD
bE:
	cw = W >> 31
	g8 = *(*int32)(unsafe.Add(a, _consts[54]))
	aH = g8
	aI = cw ^ W - cw
	goto bF
bG:
	br = 1
	m.StepsLeft = b - 1
	ha = Fn4206(m, aH, br, br)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == br {
		goto bJ
	}
	O = ha
	goto bH
bI:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs&16384 != 0 {
		goto bK
	}
	hd = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = aI
	cz = bs
	cA = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = cA
	if W < 0 {
		goto bM
	}
bN:
	cB = O
	goto p
bK:
	cy = bs&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	cz = cy
	cA = aI
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(O))) = cz & -8193
	goto bN
by:
	cC = bu
	goto bz
X:
	m.StepsLeft = b - 1
	hq = Fn9970(m, L)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		e = s
		f = L
		g = K
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 9
		goto a
	}
	X = hq
	goto Y
Z:
	cD = 0
	ht = m.G1
	if ht == 2 {
		goto bO
	}
	bv = r
	bw = X
	bx = 3
	by = 1
	cE = cD
bP:
	hD = m.G1
	if hD == 2 {
		goto bQ
	}
	cF = cD
bR:
	hK = m.G1
	if hK == 0 {
		goto bS
	}
	bz = bx
	bA = cE
bT:
	hM = m.G1
	cG = 0
	if base.B2i32(hM == cG)|base.B2i32(cF == cG) != 0 {
		goto bU
	}
bV:
	hO = m.G1
	if hO == 0 {
		goto bW
	}
q:
	hY = m.G1
	if hY == 1 {
		e = s
		f = X
		g = K
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 10
		goto a
	}
	goto aa
bO:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 20
	hx = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(Y)))
	hz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bv = hy
	bw = hz
	bx = hA
	by = hB
	cE = hC
	goto bP
bX:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bA
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 20
	goto q
bQ:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	cF = hJ
	goto bR
bS:
	hL = m.G0
	Z = hL - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bx
	bz = Z + 8
	bA = Z
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn10949(m, bv, bw, 9, bz, by)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto bX
	}
	goto bV
bW:
	m.G0 = bA + 16
	goto q
ab:
	m.StepsLeft = b - 1
	h0 = Fn9966(m, N)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		e = s
		f = X
		g = K
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 11
		goto a
	}
	P = h0
	goto ac
ad:
	h3 = base.B2i32(P&1 == 0)
	if P&1 == 0 {
		goto bY
	}
	cH = P<<8 | 14
bZ:
	aJ = cH
	aK = h3
	goto ae
bY:
	m.StepsLeft = b - 1
	h4 = Fn9988(m, P)
	a = m.M
	b = m.StepsLeft
	cH = h4
	goto bZ
af:
	m.StepsLeft = b - 1
	h6 = Fn9970(m, aJ)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		e = s
		f = aJ
		g = K
		h = c
		i = y
		j = aK
		k = x
		l = H
		n = I
		o = J
		p = 12
		goto a
	}
	aL = h6
	goto ag
ah:
	cI = 0
	h9 = m.G1
	if h9 == 2 {
		goto b0
	}
	bB = r
	bC = aL
	bD = 4
	bE = 1
	cJ = cI
b1:
	ik = m.G1
	if ik == 2 {
		goto b2
	}
	cK = cI
b3:
	ir = m.G1
	if ir == 0 {
		goto b4
	}
	bF = bD
	bG = cJ
b5:
	it = m.G1
	cL = 0
	if base.B2i32(it == cL)|base.B2i32(cK == cL) != 0 {
		goto b6
	}
b7:
	iv = m.G1
	if iv == 0 {
		goto b8
	}
r:
	iF = m.G1
	if iF == 1 {
		e = s
		f = aL
		g = K
		h = c
		i = y
		j = aK
		k = x
		l = H
		n = I
		o = J
		p = 13
		goto a
	}
	goto ai
b0:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(ab)))
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bB = ie
	bC = ig
	bD = ih
	bE = ii
	cJ = ij
	goto b1
b9:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bG
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 20
	goto r
b2:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cK = iq
	goto b3
b4:
	is = m.G0
	ac = is - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bD
	bF = ac + 8
	bG = ac
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn10949(m, bB, bC, 9, bF, bE)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto b9
	}
	goto b7
b8:
	m.G0 = bG + 16
	goto r
aj:
	bH = s + 1
	iH = base.B2i32(x != bH)
	if x != bH {
		s = bH
		co = aL
		cp = iH
		y = y + 4
		bm = aK
		bn = J
		goto O
	}
	goto i
ak:
	m.StepsLeft = b
	return r
}
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, c, ad, ae, aH, aI, L, aJ, aK, o, p, bT, bU, bV, bW, bX int32
	var bY, bZ, k, b0, aL, af, aM, q, l, r, b1, b2, N, b3, b4, ag int32
	var aN, aO, b5, b6, aP, b7, b8, ah, ai, aQ, aR, aS, b9, aT, ca, aU int32
	var aV, aj, ak, cb, aW, cc, cd, aX, ce, aY, f, e, cf, cg, aZ, ch int32
	var d, ci, al, cj, O, ck, a0, P, Q, cl, E, cm, cn, co, cp, cq int32
	var s, cr, cs, ct, cu, cv, cw, cx, am, F, an, a1, a2, R, S, cy int32
	var cz, cA, cB, cC, cD, cE, T, cF, cG, a3, U, V, cH, cI, W, cJ int32
	var a4, a5, cK, cL, G, cM, a6, X, cN, a7, cO, a8, cP, t, cQ, a9 int32
	var cR, ba, ao, ap, cS, cT, cU, aq, cV, ar, as, at, au, av, cW, cX int32
	var cY, cZ, c0, c1, u, c2, c3, c4, bb, c5, bc, Y, bd, c6, Z, c7 int32
	var be, c8, c9, bf, bg, n, bh, i, bi, H, da, db, D, aa, dc, bj int32
	var dd, ab, aw, de, df, dg, I, dh, bk, bl, J, ax, di, dj, K, dk int32
	var dl, dm, ay, dn, do, bm, bn, dp, dq, bo, az, aA, dr, bp, bq, br int32
	var bs, bt, bu, ds, bv, dt, du, dv, dw, dx, bw, dy, dz, aB, bx, dA int32
	var dB, dC, dD, dE, dF, dG, by, dH, dI, ac, dJ, aC, aD, dK, bz, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, bA, dT, dU, dV, dW, dX, dY, aE, dZ int32
	var aF, bB, d0, bC, d1, d2, v, w, x, y, z, A, B, C, d3, d4 int32
	var d5, d6, d7, d8, h, d9, ea, eb int32
	var aG, bD int64
	j = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	c = l0
	ad = l1
	ae = l2
	aH = j
	aI = j
	L = j
	aJ = j
	aK = j
	o = j
	p = j
k:
	bT = m.G1
	if bT == 2 {
		goto l
	}
	k = j
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	aM = aH
	q = aI
	l = aJ
	r = aK
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	aj = aM
	ak = r
q:
	cb = m.G1
	aW = 0
	if base.B2i32(cb == aW)|base.B2i32(k == aW) != 0 {
		goto r
	}
	aX = aj
s:
	ce = m.G1
	if ce != 0 {
		goto t
	}
	aY = c
u:
	f = aX
	e = aY
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	d = L
w:
	ci = m.G1
	if ci != 0 {
		goto x
	}
	al = base.B2i32(d == 0)
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	O = al
A:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	P = O
	Q = q
C:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	bc = P
E:
	Y = bc
	bd = Q
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	Z = bd
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	bf = Z
	bg = p
L:
	n = Y
	bh = f
	i = bf
	bi = o
	H = bg
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto N
	}
	D = bh
	aa = bi
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	ab = D
	aw = aa
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	I = ab
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bl = aw
U:
	J = I
	ax = bl
e:
	di = m.G1
	if di == 0 {
		goto V
	}
	K = ax
W:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
	ay = J
Y:
	dn = m.G1
	if dn == 0 {
		goto Z
	}
	bm = ay
	bn = K
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bo = bm
ac:
	az = bo
	aA = bn
ad:
	dr = m.G1
	if dr == 0 {
		goto ae
	}
	bq = n
	br = az
	bs = i
	bt = aA
	bu = H
af:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(k == 6) != 0 {
		goto ag
	}
ah:
	dX = m.G1
	if dX == 0 {
		goto ai
	}
c:
	dY = m.G1
	if dY == 0 {
		goto aj
	}
f:
	d2 = m.G1
	if d2 == 0 {
		goto ak
	}
al:
	m.StepsLeft = b
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bJ
	ad = bS
	ae = bK
	aH = bL
	aI = bM
	L = bN
	aJ = bO
	aK = bP
	o = bQ
	p = bR
	goto k
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = C
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = B
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 40
	m.StepsLeft = b
	return
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	k = bZ
	goto m
n:
	aL = m.G0
	af = aL - 16
	m.G0 = af
	aM = aL
	q = af
	l = af
	r = 0
	goto o
p:
	if c == 0 {
		goto am
	}
	if c&3 != 0 {
		goto an
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&30 != 2 {
		goto ao
	}
	aG = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if aG == 0 {
		goto ap
	}
	b4 = m.G0
	ag = b4 - 16
	m.G0 = ag
	aN = *(*int32)(unsafe.Add(a, _consts[61]))
	if aN == 0 {
		goto aq
	}
	aP = aN
ar:
	bD = *(*int64)(unsafe.Add(a, uint32(aP+8)))
	m.G0 = ag + 16
	b7 = base.B2i32(base.B2i32(aG == bD) == 0)
	if base.B2i32(aG == bD) == 0 {
		aU = b7
		aV = r
		goto g
	}
	f = c
	e = r
	goto b
am:
	f = c
	e = r
	goto b
an:
	f = c
	e = r
	goto b
ao:
	f = c
	e = r
	goto b
g:
	aj = aU
	ak = aV
	goto q
as:
	b8 = m.G0
	ah = 16
	ai = b8 - ah
	m.G0 = ai
	m.StepsLeft = b - 1
	aQ = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR+ah)))
	aT = *(*int32)(unsafe.Add(a, uint32(b9+32)))
	m.G0 = ai + ah
	ca = base.B2i32(base.B2i32(aT == aS) == 0)
	if base.B2i32(aT == aS) == 0 {
		aU = ca
		aV = N
		goto g
	}
	f = c
	e = N
	goto b
ap:
	N = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if b3 == N {
		goto as
	}
	f = c
	e = N
	goto b
aq:
	m.StepsLeft = b - 1
	aO = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aO
	b5 = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	aP = b6
	goto ar
r:
	m.StepsLeft = b - 1
	cc = Fn10664(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		v = c
		w = aj
		x = q
		y = L
		z = ak
		A = o
		B = p
		C = 0
		goto a
	}
	aX = cc
	goto s
t:
	aY = ak
	goto u
v:
	m.StepsLeft = b - 1
	cg = Fn10710(m, f)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	ch = m.G1
	if ch == aZ {
		v = c
		w = f
		x = q
		y = L
		z = e
		A = o
		B = p
		C = aZ
		goto a
	}
	d = cg
	goto w
x:
	al = c
	goto y
z:
	if al != 0 {
		goto f
	}
	O = base.B2i32(127 < uint32(d))
	goto A
B:
	if O == 0 {
		goto at
	}
	if 536870912 <= uint32(d) {
		bq = O
		br = f
		bs = q
		bt = o
		bu = p
		goto af
	}
	P = d << 3
	Q = l + 12
	goto C
at:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	a0 = q - (d<<3+15)&-16
	m.G0 = a0
	Y = a0
	bd = q
	goto F
D:
	E = 0
	cm = m.G1
	if cm == 2 {
		goto au
	}
	am = Q
	F = P
	an = 1
	a1 = E
	a2 = E
	R = E
	S = E
av:
	cy = m.G1
	if cy == 2 {
		goto aw
	}
	T = E
ax:
	cF = m.G1
	if cF == 0 {
		goto ay
	}
	U = a1
	V = a2
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	W = am
aB:
	cJ = m.G1
	a4 = 0
	if base.B2i32(cJ == a4)|base.B2i32(T == a4) != 0 {
		goto aC
	}
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	G = W
aF:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	X = U
aH:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	t = X
aJ:
	cQ = m.G1
	if cQ == 0 {
		goto aK
	}
	ao = R
	ap = S
aL:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
	aq = G
aN:
	cV = m.G1
	if cV == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c5 = m.G1
	if c5 == 1 {
		v = P
		w = f
		x = Q
		y = d
		z = e
		A = o
		B = p
		C = 2
		goto a
	}
	bc = bb
	goto E
au:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 28
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = cr
	F = cx
	an = cs
	a1 = ct
	a2 = cu
	R = cv
	S = cw
	goto av
d:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = av
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = au
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 28
	bb = 0
	goto h
aw:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	T = cE
	goto ax
ay:
	cG = m.G0
	a3 = cG - 16
	m.G0 = a3
	U = base.B2i32(0 <= F)
	V = a3
	goto az
aA:
	if U != 0 {
		G = am
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	W = cI
	goto aB
aC:
	a5 = 0
	m.StepsLeft = b - 1
	Fn5068(m, W, 25357078, a5)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ar = W
		as = U
		at = R
		au = S
		av = a5
		goto d
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	a6 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a6
	X = a6
	goto aH
aI:
	a7 = 0
	m.StepsLeft = b - 1
	cO = Fn5630(m, X, a7, 32794, 1610612736, a7, 16)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cP = m.G1
	if cP == a8 {
		ar = G
		as = X
		at = R
		au = S
		av = a8
		goto d
	}
	t = cO
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5640(m, t)
	a = m.M
	b = m.StepsLeft
	a9 = t + 12
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cR)
	ba = t + 4
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	ao = a9
	ap = ba
	goto aL
aM:
	m.StepsLeft = b - 1
	cT = Fn5807(m, F)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ar = G
		as = t
		at = ao
		au = ap
		av = 2
		goto d
	}
	aq = cT
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = F
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(an)
	m.G0 = V + 16
	bb = aq
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Y
	Z = l + 8
	goto H
I:
	be = 1
	m.StepsLeft = b - 1
	Fn10687(m, f, 4974, Z, be)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == be {
		v = Y
		w = f
		x = Z
		y = d
		z = e
		A = o
		B = p
		C = 3
		goto a
	}
	goto J
K:
	bf = 1
	bg = 0
	goto L
N:
	db = *(*int32)(unsafe.Add(a, uint32(n+4)))
	D = db
	aa = base.B2i32(e == 0)
	goto O
P:
	if aa != 0 {
		J = D
		ax = aa
		goto e
	}
	bj = base.B2i32(D != 18)
	if D != 18 {
		J = D
		ax = bj
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = dd
	aw = bj
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn10678(m, e, ab, 10)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		v = n
		w = ab
		x = i
		y = d
		z = e
		A = aw
		B = H
		C = 4
		goto a
	}
	I = df
	goto S
T:
	bk = base.B2i32(I == 10)
	if I == 10 {
		bm = I
		bn = bk
		goto aa
	}
	bl = bk
	goto U
V:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	K = dj
	goto W
X:
	m.StepsLeft = b - 1
	dl = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, K, J, ae)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		v = n
		w = J
		x = i
		y = d
		z = e
		A = K
		B = H
		C = 5
		goto a
	}
	ay = dl
	goto Y
Z:
	if ay == 1 {
		goto c
	}
	do = base.B2i32(uint32(i) < uint32(d))
	if uint32(i) < uint32(d) {
		az = do
		aA = K
		goto ad
	}
	goto c
ab:
	dq = base.B2i32(uint32(d) <= uint32(i))
	if uint32(d) <= uint32(i) {
		goto c
	}
	bo = dq
	goto ac
ae:
	bp = 1
	n = n + 8
	bh = az
	i = i + bp
	bi = aA
	H = H + bp
	goto M
ag:
	bv = 0
	dt = m.G1
	if dt == 2 {
		goto aP
	}
	aB = d
	bx = bv
aQ:
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	by = bv
aS:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	aC = aB
	aD = bx
aU:
	dK = m.G1
	bz = 0
	if base.B2i32(dK == bz)|base.B2i32(by == bz) != 0 {
		goto aV
	}
aW:
	dM = m.G1
	if dM == 0 {
		goto aX
	}
aY:
	dW = m.G1
	if dW == 1 {
		v = bq
		w = br
		x = bs
		y = d
		z = e
		A = bt
		B = bu
		C = 6
		goto a
	}
	goto ah
aP:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(bw)))
	dz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aB = dy
	bx = dz
	goto aQ
aZ:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aC
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aD
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto aY
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	by = dG
	goto aS
aT:
	dI = m.G0
	ac = dI - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 8
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = dJ
	aD = ac
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5068(m, aC, 25350251, aD)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aE = l + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dZ == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB
	if aF == bB {
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bC = aF + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = 0
	m.StepsLeft = b - 1
	Fn5832(m, d1, d0)
	a = m.M
	b = m.StepsLeft
i:
	goto f
ak:
	m.G0 = l + 16
	goto al
}
func Fn10763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cG, cH, cI, cJ, cK, w, cL, cM, cN, cO, cP, cQ, E, s, t int32
	var a3, a4, c, cR, cS, cT, cU, cV, cW, cX, g, cY, cZ, a5, d, v int32
	var c0, ar, c1, a6, a7, as, c2, a8, a9, c3, c4, e, c5, ba, c6, at int32
	var c7, c8, c9, da, db, bb, dc, dd, S, bc, de, df, dg, dh, di, dj int32
	var dk, bd, dl, dm, au, dn, be, do, dp, bf, dq, dr, ds, dt, du, dv int32
	var dw, bg, dx, dy, dz, bh, bi, dA, av, dB, aw, dC, dD, x, dE, bj int32
	var dF, dG, dH, dI, dJ, bk, dK, dL, T, bl, dM, dN, dO, dP, dQ, dR int32
	var dS, bm, dT, dU, ax, dV, bn, dW, dX, bo, dY, dZ, d0, d1, d2, d3 int32
	var d4, bp, d5, d6, d7, bq, d8, F, d9, br, ea, eb, ec, ed, ee, ay int32
	var ef, eg, eh, G, az, bs, ei, ej, ek, el, em, en, eo, aA, ep, eq int32
	var y, aB, aC, er, bt, bu, es, et, aD, eu, aE, ev, ew, aF, ex, bv int32
	var ey, ez, eA, bw, bx, eB, eC, eD, eE, eF, eG, aG, eH, eI, eJ, eK int32
	var eL, eM, aH, eN, by, bz, U, f, eO, eP, aI, eQ, bA, aJ, eR, aK int32
	var eS, eT, eU, eV, eW, bB, eX, eY, bC, bD, eZ, e0, e1, e2, e3, e4 int32
	var e5, bE, e6, e7, bF, e8, V, W, e9, fa, bG, X, fb, bH, fc, fd int32
	var bI, aL, fe, ff, fg, fh, fi, fj, fk, bJ, fl, fm, fn, bK, fo, p int32
	var fp, fq, fr, fs, bL, z, Y, ft, aM, fu, Z, H, I, fv, fw, fx int32
	var aa, fy, bM, fz, bN, bO, A, ab, ac, ad, fA, bP, bQ, bR, bS, J int32
	var q, r, ae, fB, fC, o, fD, bT, fE, aN, fF, fG, fH, fI, fJ, bU int32
	var fK, fL, af, bV, fM, fN, fO, fP, fQ, fR, fS, bW, fT, fU, aO, fV int32
	var bX, fW, fX, bY, fY, fZ, f0, f1, f2, f3, f4, bZ, f5, f6, f7, b0 int32
	var f8, aP, f9, ag, ga, gb, ah, gc, ai, gd, K, ge, gf, gg, gh, gi int32
	var aj, gj, gk, gl, gm, ak, b1, b2, b3, gn, gp, gq, gr, gs, gt, gu int32
	var b4, gv, gw, aQ, b5, b6, b7, b8, b9, gx, al, gy, ca, am, cb, an int32
	var gz, cc, gA, cd, ce, cf, cg, ch, gB, aR, aS, gC, ci, aT, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, ao, gL, gM, gN, gO, cj, gP, gQ, B, gR int32
	var ck, gS, gT, gU, gV, gW, cl, gX, gY, ap, cm, gZ, g0, g1, g2, g3 int32
	var g4, g5, cn, g6, g7, aU, g8, co, g9, ha, cp, hb, hc, hd, he, hf int32
	var hg, hh, cq, hi, hj, hk, cr, hl, L, hm, hn, ho, cs, ct, u, hp int32
	var cu, hq, hr, aV, hs, cv, ht, cw, N, O, C, P, Q, hu, aW, cx int32
	var cy, cz, cA, hv, cB, hw, hx, hy, hz, hA, aX, hB, hC, hD, aq, aY int32
	var aZ, hE, hF, hG, hH, hI, hJ, hK, a0, hL, cC, hM, hN, a1, hO, cD int32
	var hP, hQ, cE, cF, hR, hS, hT, hU, hV, hW, a2, hX, hY, hZ, h0, h1 int32
	var h, i, j, k, l, n, h2, h3, h4, h5, h6, h7, D, h8, h9, ia int32
	R = 0
	cG = m.G1
	if cG == 2 {
		goto t
	}
	E = l0
	s = l1
	t = l2
	a3 = R
	a4 = R
	c = R
u:
	cR = m.G1
	if cR == 2 {
		goto v
	}
	g = R
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
	d = a3
	v = a4
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	ar = E
A:
	c1 = m.G1
	if c1|ar == 0 {
		goto B
	}
	as = ar
C:
	c2 = m.G1
	a8 = 0
	if base.B2i32(c2 == a8)|base.B2i32(g == a8) != 0 {
		goto D
	}
	e = as
E:
	c5 = m.G1
	if e != 0 {
		goto F
	}
	ba = 1
G:
	if ba != 0 {
		goto H
	}
	aw = t
I:
	dC = m.G1
	if dC == 0 {
		goto J
	}
	x = s
K:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	F = aw
M:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	eL = m.G1
	if eL == 0 {
		goto P
	}
	bz = e
	U = x
	f = F
Q:
	eO = m.G1
	if eO == 0 {
		goto R
	}
	aI = bz
S:
	eQ = m.G1
	if eQ == 0 {
		goto T
	}
	aJ = aI
U:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	p = U
W:
	fp = m.G1
	if fp == 0 {
		goto X
	}
	z = aJ
	Y = d
Y:
	ft = m.G1
	if ft == 0 {
		goto Z
	}
	Z = p
	H = Y
	I = c
aa:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	aa = Z
ac:
	fy = m.G1
	if fy == 0 {
		goto ad
	}
	bN = z
	bO = aa
ae:
	A = bN
	ab = bO
	ac = H
	ad = I
c:
	fA = m.G1
	if fA != 0 {
		goto af
	}
	bP = f + 16
	if A != 0 {
		goto ag
	}
	bQ = bP
ah:
	bR = bP
	bS = bQ
ai:
	J = bR
	q = ac
	r = ad
	ae = bS
d:
	fB = m.G1
	if fB == 0 {
		goto aj
	}
	o = ae
ak:
	fD = m.G1
	if o != 0 {
		goto al
	}
	bT = 1
am:
	if bT != 0 {
		goto an
	}
	ag = f
ao:
	ga = m.G1
	if ga == 0 {
		goto ap
	}
	ah = J
aq:
	gc = m.G1
	if gc == 0 {
		goto ar
	}
	ai = ah
as:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
au:
	cj = ai
av:
	gP = m.G1
	if gP == 0 {
		goto aw
	}
	B = cj
ax:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 8) != 0 {
		goto ay
	}
	L = ag
az:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
aB:
	ho = m.G1
	if ho == 0 {
		goto aC
	}
	cw = o
aD:
	N = cw
	O = B
	C = L
	P = q
	Q = r
b:
	hu = m.G1
	if hu == 0 {
		goto aE
	}
	aW = N
	cx = O
	cy = C
	cz = P
	cA = Q
aF:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
aH:
	h1 = m.G1
	if h1 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	E = cL
	s = cQ
	t = cM
	a3 = cN
	a4 = cO
	c = cP
	goto u
a:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = n
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = l
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 24
	m.StepsLeft = b
	return 0
v:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	g = cX
	goto w
x:
	cZ = m.G0
	a5 = cZ - 16
	m.G0 = a5
	d = base.B2i32(2 <= uint32(E))
	v = a5
	goto y
z:
	if d != 0 {
		aW = E
		cx = s
		cy = t
		cz = d
		cA = c
		goto aF
	}
	ar = base.B2i32(E == 0)
	goto A
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = base.B2i32(a6&-3 == 0)
	if a6&-3 == 0 {
		bz = a7
		U = s
		f = t
		goto Q
	}
	as = a7
	goto C
D:
	a9 = 0
	m.StepsLeft = b - 1
	c3 = Fn10760(m, t, a9)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = as
		i = s
		j = t
		k = d
		l = c
		n = a9
		goto a
	}
	e = c3
	goto E
F:
	ba = c5
	goto G
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 1) != 0 {
		goto aJ
	}
	av = t
aK:
	dB = m.G1
	if dB == 0 {
		N = e
		O = s
		C = av
		P = d
		Q = c
		goto b
	}
	aw = av
	goto I
aJ:
	at = 0
	c7 = m.G1
	if c7 == 2 {
		goto aL
	}
	S = at
	bc = at
aM:
	de = m.G1
	if de == 2 {
		goto aN
	}
	bd = at
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	au = bc
aQ:
	dn = m.G1
	be = 0
	if base.B2i32(dn == be)|base.B2i32(bd == be) != 0 {
		goto aR
	}
	bf = S
aS:
	dq = m.G1
	if dq == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bi = 1
	dA = m.G1
	if dA == bi {
		h = e
		i = s
		j = t
		k = d
		l = c
		n = bi
		goto a
	}
	av = bh
	goto aK
aL:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bb)))
	dd = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	S = dc
	bc = dd
	goto aM
aU:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = au
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 8
	bh = 0
	goto e
aN:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bd = dk
	goto aO
aP:
	dm = *(*int32)(unsafe.Add(a, _consts[98]))
	au = dm
	goto aQ
aR:
	m.StepsLeft = b - 1
	do = Fn3996(m, au, S)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aU
	}
	bf = do
	goto aS
aT:
	bh = bf
	goto e
J:
	dD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	x = dD
	goto K
L:
	bj = 0
	dF = m.G1
	if dF == 2 {
		goto aV
	}
	T = x
	bl = bj
aW:
	dM = m.G1
	if dM == 2 {
		goto aX
	}
	bm = bj
aY:
	dT = m.G1
	if dT == 0 {
		goto aZ
	}
	ax = bl
a0:
	dV = m.G1
	bn = 0
	if base.B2i32(dV == bn)|base.B2i32(bm == bn) != 0 {
		goto a1
	}
	bo = T
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d8 = m.G1
	if d8 == 1 {
		h = e
		i = x
		j = aw
		k = d
		l = c
		n = 2
		goto a
	}
	F = bq
	goto M
aV:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	dL = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	T = dK
	bl = dL
	goto aW
a4:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = T
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ax
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	bq = 0
	goto f
aX:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bm = dS
	goto aY
aZ:
	dU = *(*int32)(unsafe.Add(a, _consts[98]))
	ax = dU
	goto a0
a1:
	m.StepsLeft = b - 1
	dW = Fn3996(m, ax, T)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto a4
	}
	bo = dW
	goto a2
a3:
	bq = bo
	goto f
N:
	br = 0
	ea = m.G1
	if ea == 2 {
		goto a5
	}
	G = e
	az = 4981
	bs = br
a6:
	ei = m.G1
	if ei == 2 {
		goto a7
	}
	aA = br
a8:
	ep = m.G1
	if ep == 0 {
		goto a9
	}
	aB = az
	aC = bs
ba:
	er = m.G1
	bt = 0
	if base.B2i32(er == bt)|base.B2i32(aA == bt) != 0 {
		goto bb
	}
	aD = G
bc:
	eu = m.G1
	if eu != 0 {
		goto bd
	}
	aE = base.B2i32(aD == 0)
be:
	ev = m.G1
	if ev == 0 {
		goto bf
	}
	aF = aE
bg:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aA == 1) != 0 {
		goto bh
	}
bi:
	ez = m.G1
	if ez == 0 {
		goto bj
	}
bk:
	eA = m.G1
	if eA == 0 {
		goto bl
	}
g:
	eK = m.G1
	if eK == 1 {
		h = e
		i = x
		j = F
		k = d
		l = c
		n = 3
		goto a
	}
	goto O
a5:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	eg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	G = ef
	az = eg
	bs = eh
	goto a6
h:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bx
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bw
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aC
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	goto g
a7:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aA = eo
	goto a8
a9:
	eq = m.G0
	y = eq - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = G
	aB = y + 4
	aC = y
	goto ba
bb:
	bu = 0
	m.StepsLeft = b - 1
	es = Fn9440(m, G, 2912, aB, bu)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		bw = G
		bx = bu
		goto h
	}
	aD = es
	goto bc
bd:
	aE = aD
	goto be
bf:
	if aE != 0 {
		goto bk
	}
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = ew
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5068(m, aF, 25231731, 0)
	a = m.M
	b = m.StepsLeft
	bv = 1
	ey = m.G1
	if ey == bv {
		bw = aF
		bx = bv
		goto h
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.G0 = aC + 16
	goto g
P:
	eM = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(aH) {
		goto bm
	}
	by = 0
bn:
	m.StepsLeft = b - 1
	Fn5832(m, eM, int32(int64(by)+int64(int32(12)<<(uint(aH)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5832(m, e, 24)
	a = m.M
	b = m.StepsLeft
	N = e
	O = x
	C = F
	P = d
	Q = c
	goto b
bm:
	eN = *(*int32)(unsafe.Add(a, uint32(aH<<3)+uint32(_consts[77])))
	by = eN << 2
	goto bn
R:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aI = base.B2i32(eP&1 == 0)
	goto S
T:
	if aI == 0 {
		goto bo
	}
bp:
	J = U
	q = d
	r = c
	ae = f + 16
	goto d
bq:
	aJ = bA
	goto U
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if bA != 0 {
		goto bq
	}
	goto bp
V:
	aK = 0
	eS = m.G1
	if eS == 2 {
		goto br
	}
	bC = aK
	bD = aK
bs:
	eZ = m.G1
	if eZ == 2 {
		goto bt
	}
	bE = aK
bu:
	e6 = m.G1
	if e6 == 0 {
		goto bv
	}
	V = bC
	W = bD
bw:
	e9 = m.G1
	if e9 == 0 {
		goto bx
	}
	X = V
by:
	fb = m.G1
	bH = 0
	if base.B2i32(fb == bH)|base.B2i32(bE == bH) != 0 {
		goto bz
	}
	bI = X
bA:
	aL = bI
i:
	fe = m.G1
	if fe == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fo = m.G1
	if fo == 1 {
		h = aJ
		i = U
		j = f
		k = d
		l = c
		n = 4
		goto a
	}
	p = bK
	goto W
br:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bB)))
	eY = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = eX
	bD = eY
	goto bs
bC:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = X
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = W
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 8
	bK = 0
	goto j
bt:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bE = e5
	goto bu
bv:
	e7 = m.G0
	bF = e7 - 16
	m.G0 = bF
	e8 = *(*int32)(unsafe.Add(a, _consts[100]))
	V = e8
	W = bF
	goto bw
bx:
	if V == 0 {
		goto bD
	}
	fa = *(*int32)(unsafe.Add(a, _consts[101]))
	if fa == 0 {
		aL = V
		goto i
	}
	m.StepsLeft = b - 1
	bG = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bG
	X = bG
	goto by
bD:
	aL = 28494480
	goto i
bz:
	m.StepsLeft = b - 1
	fc = Fn11181(m, X)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bC
	}
	bI = fc
	goto bA
bB:
	m.G0 = W + 16
	bK = aL
	goto j
X:
	if p == 0 {
		goto k
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if fq != 0 {
		goto k
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if fr == 0 {
		J = p
		q = d
		r = c
		ae = f + 16
		goto d
	}
k:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bL = 0
	z = bL
	Y = base.B2i32(fs&1 == bL)
	goto Y
Z:
	if Y != 0 {
		A = z
		ab = p
		ac = Y
		ad = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aM == 0 {
		A = z
		ab = p
		ac = aM
		ad = c
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = fu
	H = aM
	I = v + 12
	goto aa
ab:
	m.StepsLeft = b - 1
	fw = Fn9417(m, H, Z, I)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		h = z
		i = Z
		j = f
		k = H
		l = I
		n = 5
		goto a
	}
	aa = fw
	goto ac
ad:
	bM = base.B2i32(aa == 0)
	if aa == 0 {
		A = z
		ab = bM
		ac = H
		ad = I
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bN = fz
	bO = bM
	goto ae
af:
	bR = ab
	bS = A
	goto ai
ag:
	bQ = A
	goto ah
aj:
	fC = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	o = fC
	goto ak
al:
	bT = fD
	goto am
an:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 6) != 0 {
		goto bE
	}
	aP = f
bF:
	f9 = m.G1
	if f9 == 0 {
		N = o
		O = J
		C = aP
		P = q
		Q = r
		goto b
	}
	ag = aP
	goto ao
bE:
	aN = 0
	fF = m.G1
	if fF == 2 {
		goto bG
	}
	af = aN
	bV = aN
bH:
	fM = m.G1
	if fM == 2 {
		goto bI
	}
	bW = aN
bJ:
	fT = m.G1
	if fT == 0 {
		goto bK
	}
	aO = bV
bL:
	fV = m.G1
	bX = 0
	if base.B2i32(fV == bX)|base.B2i32(bW == bX) != 0 {
		goto bM
	}
	bY = af
bN:
	fY = m.G1
	if fY == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f8 = m.G1
	if f8 == 1 {
		h = o
		i = J
		j = f
		k = q
		l = r
		n = 6
		goto a
	}
	aP = b0
	goto bF
bG:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(bU)))
	fL = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	af = fK
	bV = fL
	goto bH
bP:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aO
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 8
	b0 = 0
	goto l
bI:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bW = fS
	goto bJ
bK:
	fU = *(*int32)(unsafe.Add(a, _consts[98]))
	aO = fU
	goto bL
bM:
	m.StepsLeft = b - 1
	fW = Fn3996(m, aO, af)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto bP
	}
	bY = fW
	goto bN
bO:
	b0 = bY
	goto l
ap:
	gb = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = gb
	goto aq
ar:
	if ah != 0 {
		cj = ah
		goto av
	}
	ai = v + 8
	goto as
at:
	K = 0
	ge = m.G1
	if ge == 2 {
		goto bQ
	}
	ak = ai
	b1 = K
	b2 = K
	b3 = K
bR:
	gn = m.G1
	if gn == 2 {
		goto bS
	}
	b4 = K
bT:
	gv = m.G1
	if gv == 0 {
		goto bU
	}
	ca = K
	am = b1
	cb = b2
	an = b3
bV:
	gz = m.G1
	if gz == 0 {
		goto bW
	}
	aS = cb
bX:
	gC = m.G1
	ci = 0
	if base.B2i32(gC == ci)|base.B2i32(b4 == ci) != 0 {
		goto bY
	}
m:
	gE = m.G1
	if gE == 0 {
		goto bZ
	}
n:
	gO = m.G1
	if gO == 1 {
		h = o
		i = ai
		j = ag
		k = q
		l = r
		n = 7
		goto a
	}
	goto au
bQ:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = gj
	b1 = gm
	b2 = gk
	b3 = gl
	goto bR
b0:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = aT
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 16
	goto n
bS:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	b4 = gu
	goto bT
bU:
	gw = m.G0
	aQ = gw - 16
	m.G0 = aQ
	b5 = *(*int32)(unsafe.Add(a, _consts[62]))
	b6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if b6 != 0 {
		al = b6
		goto o
	}
	m.StepsLeft = b - 1
	b7 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = b7
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if b9 == b8 {
		al = b8
		goto o
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	al = gx
o:
	gy = *(*int32)(unsafe.Add(a, uint32(b5+44)))
	ca = base.B2i32(al != gy)
	am = aQ
	cb = al
	an = b5
	goto bV
bW:
	if ca == 0 {
		goto b1
	}
	ce = *(*int32)(unsafe.Add(a, _consts[61]))
	if ce != 0 {
		aR = ce
		goto p
	}
	m.StepsLeft = b - 1
	cf = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cf
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	if ch == cg {
		aR = cg
		goto p
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	aR = gB
p:
	aS = aR
	goto bX
b1:
	cc = an + 48
	gA = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = gA + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd
	goto m
bY:
	aT = 0
	m.StepsLeft = b - 1
	Fn11471(m, aS, an, aT, aT, ak)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto b0
	}
	goto m
bZ:
	m.G0 = am + 16
	goto n
aw:
	gQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	B = gQ
	goto ax
ay:
	ck = 0
	gS = m.G1
	if gS == 2 {
		goto b2
	}
	ap = B
	cm = ck
b3:
	gZ = m.G1
	if gZ == 2 {
		goto b4
	}
	cn = ck
b5:
	g6 = m.G1
	if g6 == 0 {
		goto b6
	}
	aU = cm
b7:
	g8 = m.G1
	co = 0
	if base.B2i32(g8 == co)|base.B2i32(cn == co) != 0 {
		goto b8
	}
	cp = ap
b9:
	hb = m.G1
	if hb == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hl = m.G1
	if hl == 1 {
		h = o
		i = B
		j = ag
		k = q
		l = r
		n = 8
		goto a
	}
	L = cr
	goto az
b2:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 8
	gW = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(cl)))
	gY = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ap = gX
	cm = gY
	goto b3
cb:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ap
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = aU
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 8
	cr = 0
	goto q
b4:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cn = g5
	goto b5
b6:
	g7 = *(*int32)(unsafe.Add(a, _consts[98]))
	aU = g7
	goto b7
b8:
	m.StepsLeft = b - 1
	g9 = Fn3996(m, aU, ap)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto cb
	}
	cp = g9
	goto b9
ca:
	cr = cp
	goto q
aA:
	m.StepsLeft = b - 1
	Fn10026(m, o, 4982, L)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		h = o
		i = B
		j = L
		k = q
		l = r
		n = 9
		goto a
	}
	goto aB
aC:
	cs = *(*int32)(unsafe.Add(a, _consts[61]))
	if cs != 0 {
		N = cs
		O = B
		C = L
		P = q
		Q = r
		goto b
	}
	ct = v + 8
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	hp = *(*int32)(unsafe.Add(a, uint32(u+184)))
	cu = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if hp != cu {
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(u+188)))
	hr = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if hq != hr {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10086(m, u, cu)
	a = m.M
	b = m.StepsLeft
r:
	aV = u + 48
	hs = *(*int32)(unsafe.Add(a, uint32(aV)))
	cv = hs - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv
	ht = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ht == 0 {
		goto cc
	}
cd:
	cw = ct
	goto aD
cc:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	m.StepsLeft = b - 1
	Fn10068(m, u+40)
	a = m.M
	b = m.StepsLeft
	goto cd
aE:
	m.G0 = v + 16
	m.StepsLeft = b
	return C
aG:
	cB = 0
	hw = m.G1
	if hw == 2 {
		goto ce
	}
	aq = aW
	aY = cB
	aZ = 1
cf:
	hE = m.G1
	if hE == 2 {
		goto cg
	}
	a0 = cB
ch:
	hL = m.G1
	cC = 0
	if base.B2i32(hL == cC)|base.B2i32(a0 == cC) != 0 {
		goto ci
	}
	a1 = aq
cj:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(a0 == 1) != 0 {
		goto ck
	}
cl:
	hQ = m.G1
	if hQ == 0 {
		goto cm
	}
cn:
	h0 = m.G1
	if h0 == 1 {
		h = aW
		i = cx
		j = cy
		k = cz
		l = cA
		n = 10
		goto a
	}
	goto aH
ce:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 12
	hA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(aX)))
	hC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aq = hB
	aY = hC
	aZ = hD
	goto cf
s:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = cF
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cE
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 12
	goto cn
cg:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	a0 = hK
	goto ch
ci:
	m.StepsLeft = b - 1
	hM = Fn10834(m, aq, aY, aZ)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		cE = aq
		cF = 0
		goto s
	}
	a1 = hM
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn5242(m, a1)
	a = m.M
	b = m.StepsLeft
	cD = 1
	hP = m.G1
	if hP == cD {
		cE = a1
		cF = cD
		goto s
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, a7, a8, a9, ba, bb, n, bc, bd, be, bf, bg, bh, bi, bj, c int32
	var u, o, ar, F, as, p, d, bk, bl, bm, bn, bo, bp, bq, e, br int32
	var bs, at, bt, G, A, bu, bv, au, aa, bw, bx, by, bz, bA, av, bB int32
	var bC, aw, ax, bD, bE, bF, bG, bH, bI, bJ, ay, bK, bL, az, bM, H int32
	var I, bN, bO, aA, J, bP, aB, bQ, bR, aC, ab, bS, bT, bU, bV, bW int32
	var bX, bY, aD, bZ, b0, b1, aE, b2, q, b3, b4, aF, ac, ad, ae, b5 int32
	var b6, aG, b7, aH, af, v, b8, K, b9, ag, ah, ca, cb, ai, cc, aI int32
	var cd, aJ, ce, L, N, cf, aj, aK, ak, cg, al, ch, ci, cj, ck, cl int32
	var aL, cm, cn, aM, aN, co, cp, cq, cr, cs, ct, cu, aO, cv, cw, aP int32
	var cx, O, P, cy, cz, aQ, Q, cA, aR, cB, cC, aS, am, cD, cE, cF int32
	var cG, cH, cI, cJ, aT, cK, cL, cM, aU, cN, f, cO, cP, aV, cQ, aW int32
	var w, R, cR, an, cS, S, B, C, cT, cU, cV, T, cW, aX, cX, aY int32
	var aZ, x, U, V, W, a0, cY, a1, ao, X, y, z, Y, cZ, a2, s int32
	var Z, c0, a3, c1, a4, c2, c3, c4, c5, ap, a5, c6, a6, D, E, c7 int32
	var c8, c9, da, db, dc, dd, aq, de, df, dg, g, h, i, j, k, l int32
	var dh, di, dj, dk, dl, dm, r, dn, do, dp int32
	_ = c8
	t = 0
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	c = l0
	u = l1
	o = l2
	ar = t
	F = t
	as = t
	p = t
	d = t
n:
	bk = m.G1
	if bk == 2 {
		goto o
	}
	e = t
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	G = ar
	A = as
r:
	bu = m.G1
	if bu|G == 0 {
		af = F
		v = c + 16
		goto e
	}
	bv = m.G1
	au = 0
	if base.B2i32(bv == au)|base.B2i32(e == au) != 0 {
		goto s
	}
	q = G
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	ae = F
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	aH = q
x:
	af = ae
	v = aH
e:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	K = af
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	ah = K
B:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	ai = ah
f:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	L = v
	N = ai
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	ak = L
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	f = N
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	w = ak
	R = p
L:
	cR = m.G1
	if cR == 0 {
		goto M
	}
	S = f
	B = R
	C = d
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	T = S
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	aY = w
	aZ = T
R:
	x = aY
	U = aZ
	V = B
	W = C
b:
	if x != 0 {
		goto S
	}
	a0 = c + 16
T:
	cY = m.G1
	if cY != 0 {
		goto U
	}
	a1 = a0
V:
	ao = x
	X = U
	y = V
	z = W
	Y = a1
g:
	cZ = m.G1
	if cZ == 0 {
		goto W
	}
	s = Y
	Z = ao
X:
	c0 = m.G1
	if Z != 0 {
		goto Y
	}
	a3 = 1
Z:
	if a3 == 0 {
		goto c
	}
	c1 = m.G1
	if o != 0 {
		goto aa
	}
	a4 = 1
ab:
	if a4 != 0 {
		goto ac
	}
ad:
	c5 = m.G1
	if c5 == 0 {
		goto ae
	}
	D = Z
	E = X
af:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
ah:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	aq = s
al:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
c:
	dg = m.G1
	if dg == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 32
	bb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bc
	u = bj
	o = bd
	ar = be
	F = bf
	as = bg
	p = bh
	d = bi
	goto n
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 32
	m.StepsLeft = b
	return
o:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto p
q:
	bs = m.G0
	at = bs - 16
	m.G0 = at
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	G = base.B2i32(bt&64 == 0)
	A = at
	goto r
s:
	aa = 0
	bw = m.G1
	if bw == 2 {
		goto ap
	}
	aw = aa
	ax = aa
aq:
	bD = m.G1
	if bD == 2 {
		goto ar
	}
	ay = aa
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
	H = aw
	I = ax
au:
	bN = m.G1
	if bN == 0 {
		goto av
	}
	J = H
aw:
	bP = m.G1
	aB = 0
	if base.B2i32(bP == aB)|base.B2i32(ay == aB) != 0 {
		goto ax
	}
	aC = J
ay:
	ab = aC
h:
	bS = m.G1
	if bS == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b2 = m.G1
	if b2 == 1 {
		g = c
		h = G
		i = F
		j = p
		k = d
		l = 0
		goto a
	}
	q = aE
	goto t
ap:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bB
	ax = bC
	goto aq
aA:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = I
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	aE = 0
	goto i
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
	az = bL - 16
	m.G0 = az
	bM = *(*int32)(unsafe.Add(a, _consts[100]))
	H = bM
	I = az
	goto au
av:
	if H == 0 {
		goto aB
	}
	bO = *(*int32)(unsafe.Add(a, _consts[101]))
	if bO == 0 {
		ab = H
		goto h
	}
	m.StepsLeft = b - 1
	aA = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	J = aA
	goto aw
aB:
	ab = 28494480
	goto h
ax:
	m.StepsLeft = b - 1
	bQ = Fn11181(m, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto aA
	}
	aC = bQ
	goto ay
az:
	m.G0 = I + 16
	aE = ab
	goto i
u:
	b4 = base.B2i32(q == 0)
	if q == 0 {
		ad = b4
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if aF != 0 {
		ad = aF
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if ac != 0 {
		ad = ac
		goto d
	}
	af = ac
	v = c + 16
	goto e
d:
	ae = ad
	goto v
w:
	m.StepsLeft = b - 1
	b6 = Fn10660(m, c, q)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b7 = m.G1
	if b7 == aG {
		g = c
		h = q
		i = ae
		j = p
		k = d
		l = aG
		goto a
	}
	aH = b6
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(v+56))) = o
	K = base.B2i32(o == 0)
	goto z
A:
	if K != 0 {
		ai = K
		goto f
	}
	ag = o & 3
	if ag != 0 {
		ai = ag
		goto f
	}
	ah = ag
	goto B
C:
	m.StepsLeft = b - 1
	Fn5638(m, c, o)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = c
		h = v
		i = ah
		j = p
		k = d
		l = 2
		goto a
	}
	goto D
E:
	aI = v + 78
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = cd & 254
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	L = base.B2i32(ce&1 == 0)
	N = aJ
	goto F
G:
	if L == 0 {
		goto aC
	}
	aK = L
aD:
	ao = aK
	X = N
	y = p
	z = d
	Y = c + 16
	goto g
aE:
	ak = aj
	goto H
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj != 0 {
		goto aE
	}
	aK = aj
	goto aD
I:
	al = 0
	ch = m.G1
	if ch == 2 {
		goto aF
	}
	aM = al
	aN = al
aG:
	co = m.G1
	if co == 2 {
		goto aH
	}
	aO = al
aI:
	cv = m.G1
	if cv == 0 {
		goto aJ
	}
	O = aM
	P = aN
aK:
	cy = m.G1
	if cy == 0 {
		goto aL
	}
	Q = O
aM:
	cA = m.G1
	aR = 0
	if base.B2i32(cA == aR)|base.B2i32(aO == aR) != 0 {
		goto aN
	}
	aS = Q
aO:
	am = aS
j:
	cD = m.G1
	if cD == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cN = m.G1
	if cN == 1 {
		g = c
		h = ak
		i = N
		j = p
		k = d
		l = 3
		goto a
	}
	f = aU
	goto J
aF:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aL)))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = cm
	aN = cn
	goto aG
aQ:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = P
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aU = 0
	goto k
aH:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aO = cu
	goto aI
aJ:
	cw = m.G0
	aP = cw - 16
	m.G0 = aP
	cx = *(*int32)(unsafe.Add(a, _consts[100]))
	O = cx
	P = aP
	goto aK
aL:
	if O == 0 {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, _consts[101]))
	if cz == 0 {
		am = O
		goto j
	}
	m.StepsLeft = b - 1
	aQ = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aQ
	Q = aQ
	goto aM
aR:
	am = 28494480
	goto j
aN:
	m.StepsLeft = b - 1
	cB = Fn11181(m, Q)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aQ
	}
	aS = cB
	goto aO
aP:
	m.G0 = P + 16
	aU = am
	goto k
K:
	if f == 0 {
		goto l
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cP != 0 {
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if aV == 0 {
		ao = aV
		X = f
		y = p
		z = d
		Y = c + 16
		goto g
	}
l:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aW = 0
	w = aW
	R = base.B2i32(cQ&1 == aW)
	goto L
M:
	if R != 0 {
		x = w
		U = f
		V = R
		W = d
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if an == 0 {
		x = w
		U = f
		V = an
		W = d
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	S = cS
	B = an
	C = A + 12
	goto N
O:
	m.StepsLeft = b - 1
	cU = Fn9417(m, B, S, C)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = c
		h = w
		i = S
		j = B
		k = C
		l = 4
		goto a
	}
	T = cU
	goto P
Q:
	aX = base.B2i32(T == 0)
	if T == 0 {
		x = w
		U = aX
		V = B
		W = C
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aY = cX
	aZ = aX
	goto R
S:
	a0 = x
	goto T
U:
	a1 = c
	goto V
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	s = a2
	Z = base.B2i32(a2 == 0)
	goto X
Y:
	a3 = c0
	goto Z
aa:
	a4 = c1
	goto ab
ac:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto aS
	}
aT:
	c4 = m.G1
	if c4 == 0 {
		goto c
	}
	goto ad
aS:
	m.StepsLeft = b - 1
	Fn10026(m, s, 4986, u)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = s
		h = Z
		i = X
		j = y
		k = z
		l = 5
		goto a
	}
	goto aT
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a5&8192 != 0 {
		goto aU
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	a6 = c6
aV:
	D = ap
	E = a6
	goto af
aU:
	a6 = int32(uint32(a5)>>15) & 127
	goto aV
ag:
	m.StepsLeft = b - 1
	c8 = Fn4016(m, D, o)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = s
		h = D
		i = E
		j = y
		k = z
		l = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn10026(m, s, 4986, u)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = s
		h = D
		i = E
		j = y
		k = z
		l = 7
		goto a
	}
	goto aj
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = dd
	goto al
am:
	m.StepsLeft = b - 1
	Fn4034(m, aq, E)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aq
		h = D
		i = E
		j = y
		k = z
		l = 8
		goto a
	}
	goto c
an:
	m.G0 = A + 16
	goto ao
}
func Fn10870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, bP, bQ, bR, c int32
	var ao, aK, aL, G, e, aM, H, bS, bT, bU, bV, bW, bX, bY, x, bZ int32
	var b0, aN, I, n, o, b1, aO, y, aP, ap, J, z, b2, aq, aQ, ar int32
	var b3, aR, as, b4, b5, b6, b7, b8, aS, b9, ca, aT, aU, cb, cc, cd int32
	var ce, cf, cg, ch, aV, ci, cj, aW, ck, K, L, cl, cm, aX, N, cn int32
	var aY, co, cp, aZ, at, cq, cr, cs, ct, cu, cv, cw, a0, cx, cy, cz int32
	var a1, cA, h, cB, cC, a2, cD, a3, s, O, cE, P, cF, cG, Q, A int32
	var B, cH, cI, a4, cJ, R, cK, a5, cL, a6, a7, S, t, T, U, a8 int32
	var cM, a9, au, V, u, W, cN, ba, cO, i, cP, av, cQ, bb, bc, bd int32
	var be, p, j, q, r, cR, cS, aw, bf, bg, d, bh, ax, C, cT, bi int32
	var bj, bk, cU, ay, az, cV, aA, X, cW, aB, bl, bm, aC, v, cX, aD int32
	var cY, cZ, c0, c1, c2, bn, c3, c4, bo, bp, c5, c6, c7, c8, c9, da int32
	var db, bq, dc, dd, br, de, Y, Z, df, dg, bs, aa, dh, bt, di, dj int32
	var bu, aE, dk, dl, dm, dn, do, dp, dq, bv, dr, ds, dt, bw, du, f int32
	var dv, dw, dx, dy, bx, w, ab, dz, ac, dA, dB, ad, D, E, dC, dD int32
	var dE, ae, dF, by, dG, bz, bA, F, af, ag, ah, bB, dH, bC, aF, aG int32
	var aH, aI, dI, bD, bE, aJ, dJ, ai, aj, ak, al, am, an, dK, dL, dM int32
	var dN, dO, dP, k, dQ, dR, dS int32
	l = 0
	bF = m.G1
	if bF == 2 {
		goto o
	}
	c = l0
	ao = l1
	aK = l
	aL = l
	G = l
	e = l
	aM = l
	H = l
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	x = l
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	I = aK
	n = aL
	o = aM
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	ap = I
	J = n
	z = G
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	ar = J
x:
	b3 = m.G1
	aR = 0
	if base.B2i32(b3 == aR)|base.B2i32(x == aR) != 0 {
		goto y
	}
	h = ap
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	s = ar
	O = z
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	Q = h
	A = O
	B = e
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(x == 1) != 0 {
		goto E
	}
	R = Q
F:
	cK = m.G1
	if cK == 0 {
		goto G
	}
	a6 = R
	a7 = s
H:
	S = a6
	t = a7
	T = A
	U = B
c:
	if t != 0 {
		goto I
	}
	a8 = c + 16
J:
	cM = m.G1
	if cM != 0 {
		goto K
	}
	a9 = a8
L:
	au = t
	V = T
	u = U
	W = a9
e:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	bc = W
	bd = au
	be = V
N:
	p = bc
	j = bd
	q = be
	r = u
a:
	cR = m.G1
	cS = m.G1
	if cS != 0 {
		goto O
	}
	aw = base.B2i32(j&-3 == 0)
P:
	if aw != 0 {
		goto Q
	}
	bf = 1
R:
	if bf == 0 {
		aJ = c
		goto f
	}
	bg = aw
	d = j
	bh = q
	ax = r
	C = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto T
	}
	aA = bg
	X = bh
U:
	cW = m.G1
	if cW == 0 {
		goto V
	}
	aC = aA
	v = ax
W:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	f = X
Y:
	dv = m.G1
	if dv == 0 {
		goto Z
	}
	w = aC
	ab = C
aa:
	dz = m.G1
	if dz == 0 {
		goto ab
	}
	ad = f
	D = v
	E = ab
ac:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
	ae = ad
ae:
	dF = m.G1
	if dF == 0 {
		goto af
	}
	bz = w
	bA = ae
ag:
	F = bz
	af = bA
	ag = D
	ah = E
d:
	if F != 0 {
		goto ah
	}
	bB = d + 16
ai:
	dH = m.G1
	if dH != 0 {
		goto aj
	}
	bC = bB
ak:
	aF = af
	aG = ag
	aH = ah
	aI = bC
g:
	dI = m.G1
	if dI == 0 {
		goto al
	}
am:
	aJ = c
f:
	dJ = m.G1
	if dJ == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 32
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bK
	ao = bR
	aK = bL
	aL = bM
	G = bN
	e = bO
	aM = bP
	H = bQ
	goto p
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = an
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = am
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 32
	m.StepsLeft = b
	return 0
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	x = bY
	goto r
s:
	b0 = m.G0
	aN = b0 - 16
	m.G0 = aN
	I = base.B2i32(c == 0)
	n = c
	o = aN
	goto t
u:
	if I != 0 {
		p = I
		j = n
		q = G
		r = e
		goto a
	}
	aO = n & 3
	if aO != 0 {
		p = aO
		j = n
		q = G
		r = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = base.B2i32(y&31 != 28)
	if y&31 != 28 {
		p = y
		j = n
		q = aP
		r = e
		goto a
	}
	ap = y
	J = base.B2i32(y&65536 == 0)
	z = aP
	goto v
w:
	if J == 0 {
		goto ao
	}
	aQ = J
ap:
	au = aQ
	V = z
	u = e
	W = c + 16
	goto e
aq:
	ar = aq
	goto x
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aq != 0 {
		goto aq
	}
	aQ = aq
	goto ap
y:
	as = 0
	b4 = m.G1
	if b4 == 2 {
		goto ar
	}
	aT = as
	aU = as
as:
	cb = m.G1
	if cb == 2 {
		goto at
	}
	aV = as
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	K = aT
	L = aU
aw:
	cl = m.G1
	if cl == 0 {
		goto ax
	}
	N = K
ay:
	cn = m.G1
	aY = 0
	if base.B2i32(cn == aY)|base.B2i32(aV == aY) != 0 {
		goto az
	}
	aZ = N
aA:
	at = aZ
h:
	cq = m.G1
	if cq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cA = m.G1
	if cA == 1 {
		ai = ap
		aj = ar
		ak = z
		al = e
		am = H
		an = 0
		goto b
	}
	h = a1
	goto z
ar:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = b9
	aU = ca
	goto as
aC:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = N
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = L
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	a1 = 0
	goto i
at:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aV = ch
	goto au
av:
	cj = m.G0
	aW = cj - 16
	m.G0 = aW
	ck = *(*int32)(unsafe.Add(a, _consts[100]))
	K = ck
	L = aW
	goto aw
ax:
	if K == 0 {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, _consts[101]))
	if cm == 0 {
		at = K
		goto h
	}
	m.StepsLeft = b - 1
	aX = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	N = aX
	goto ay
aD:
	at = 28494480
	goto h
az:
	m.StepsLeft = b - 1
	co = Fn11181(m, N)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aC
	}
	aZ = co
	goto aA
aB:
	m.G0 = L + 16
	a1 = at
	goto i
A:
	if h == 0 {
		goto j
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if cC != 0 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if a2 == 0 {
		au = a2
		V = z
		u = e
		W = c + 16
		goto e
	}
j:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a3 = 0
	s = a3
	O = base.B2i32(cD&1 == a3)
	goto B
C:
	if O != 0 {
		S = h
		t = s
		T = O
		U = e
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+96)))
	cF = base.B2i32(P == 0)
	if P == 0 {
		S = h
		t = s
		T = P
		U = cF
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = cG
	A = P
	B = o + 8
	goto D
E:
	m.StepsLeft = b - 1
	cI = Fn9417(m, A, Q, B)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cJ = m.G1
	if cJ == a4 {
		ai = Q
		aj = s
		ak = A
		al = B
		am = H
		an = a4
		goto b
	}
	R = cI
	goto F
G:
	a5 = base.B2i32(R == 0)
	if R == 0 {
		S = a5
		t = s
		T = A
		U = B
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = a5
	a7 = cL
	goto H
I:
	a8 = t
	goto J
K:
	a9 = S
	goto L
M:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W+78))))
	cO = base.B2i32(ba&4 == 0)
	if ba&4 == 0 {
		p = cO
		j = c
		q = V
		r = u
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cP = base.B2i32(i == 0)
	if i == 0 {
		p = i
		j = c
		q = cP
		r = u
		goto a
	}
	av = i & 3
	if av != 0 {
		p = i
		j = c
		q = av
		r = u
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if cQ&31 == 2 {
		goto aE
	}
	bb = c
aF:
	bc = i
	bd = bb
	be = av
	goto N
aE:
	bb = i
	goto aF
O:
	aw = p
	goto P
Q:
	bf = cR
	goto R
T:
	bi = d & 3
	if bi != 0 {
		ay = bi
		az = d
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = base.B2i32(bj&31 != 28)
	if bj&31 != 28 {
		ay = bk
		az = d
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = bk
	az = cU
k:
	if az != ao {
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		aA = base.B2i32(cV&1 == 0)
		X = ay
		goto U
	}
	aJ = d
	goto f
V:
	if aA == 0 {
		goto aG
	}
	bm = ax
aH:
	aF = X
	aG = bm
	aH = C
	aI = d + 16
	goto g
aI:
	aC = bl
	v = aB
	goto W
aG:
	aB = d + 96
	bl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bl != 0 {
		goto aI
	}
	bm = aB
	goto aH
X:
	aD = 0
	cY = m.G1
	if cY == 2 {
		goto aJ
	}
	bo = aD
	bp = aD
aK:
	c5 = m.G1
	if c5 == 2 {
		goto aL
	}
	bq = aD
aM:
	dc = m.G1
	if dc == 0 {
		goto aN
	}
	Y = bo
	Z = bp
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
	aa = Y
aQ:
	dh = m.G1
	bt = 0
	if base.B2i32(dh == bt)|base.B2i32(bq == bt) != 0 {
		goto aR
	}
	bu = aa
aS:
	aE = bu
l:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	du = m.G1
	if du == 1 {
		ai = aC
		aj = d
		ak = X
		al = v
		am = C
		an = 2
		goto b
	}
	f = bw
	goto Y
aJ:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = c3
	bp = c4
	goto aK
aU:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = Z
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bw = 0
	goto m
aL:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bq = db
	goto aM
aN:
	dd = m.G0
	br = dd - 16
	m.G0 = br
	de = *(*int32)(unsafe.Add(a, _consts[100]))
	Y = de
	Z = br
	goto aO
aP:
	if Y == 0 {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, _consts[101]))
	if dg == 0 {
		aE = Y
		goto l
	}
	m.StepsLeft = b - 1
	bs = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bs
	aa = bs
	goto aQ
aV:
	aE = 28494480
	goto l
aR:
	m.StepsLeft = b - 1
	di = Fn11181(m, aa)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aU
	}
	bu = di
	goto aS
aT:
	m.G0 = Z + 16
	bw = aE
	goto m
Z:
	if f == 0 {
		goto n
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if dw != 0 {
		goto n
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if dx == 0 {
		aF = f
		aG = v
		aH = C
		aI = d + 16
		goto g
	}
n:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bx = 0
	w = bx
	ab = base.B2i32(dy&1 == bx)
	goto aa
ab:
	if ab != 0 {
		F = w
		af = f
		ag = v
		ah = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	dA = base.B2i32(ac == 0)
	if ac == 0 {
		F = w
		af = f
		ag = ac
		ah = dA
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = dB
	D = ac
	E = o + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	dD = Fn9417(m, D, ad, E)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ai = w
		aj = d
		ak = ad
		al = D
		am = E
		an = 3
		goto b
	}
	ae = dD
	goto ae
af:
	by = base.B2i32(ae == 0)
	if ae == 0 {
		F = w
		af = by
		ag = D
		ah = E
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = dG
	bA = by
	goto ag
ah:
	bB = F
	goto ai
aj:
	bC = d
	goto ak
al:
	bD = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bE = bD & -3
	if bE != 0 {
		bg = bE
		d = bD
		bh = aF
		ax = aG
		C = aH
		goto S
	}
	goto am
an:
	m.G0 = o + 16
	m.StepsLeft = b
	return aJ
}
func Fn10886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cE, cF, cG, cH, cI, e, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, f, d, c, Y, Z, bv, aa, bw, bx, aI, ab, cU, cV, cW int32
	var cX, cY, cZ, c0, h, c1, by, bz, ac, F, ad, ae, c2, bA, c3, af int32
	var bB, bC, bD, bE, i, bF, j, bG, bH, k, q, c4, c5, bI, c6, bJ int32
	var c7, l, P, c8, c9, ag, da, bK, db, dc, ah, dd, bL, bM, bN, de int32
	var ai, df, aj, dg, dh, di, dj, dk, r, dl, dm, dn, do, dp, dq, dr int32
	var ds, G, n, Q, ak, al, aJ, bO, aK, dt, du, dv, dw, dx, dy, dz int32
	var am, dA, bP, R, dB, an, dC, bQ, bR, bS, dD, dE, S, dF, dG, bT int32
	var bU, dH, dI, bV, dJ, aL, dK, aM, dL, bW, dM, dN, bX, dO, aN, aO int32
	var aP, dP, dQ, dR, dS, dT, dU, s, dV, dW, dX, aQ, bY, dY, bZ, T int32
	var b0, dZ, ao, b1, aR, aS, aT, aU, d0, H, I, J, K, L, N, d1 int32
	var d2, d3, ap, d4, d5, d6, aq, d7, b2, b3, b4, d8, ar, d9, as, ea int32
	var eb, ec, ed, ee, t, ef, eg, eh, ei, ej, ek, el, em, O, o, U int32
	var at, au, aV, b5, aW, en, eo, ep, eq, er, es, et, av, eu, b6, V int32
	var ev, aw, ew, b7, b8, b9, ex, ey, W, ez, eA, ca, cb, eB, eC, cc int32
	var eD, aX, eE, aY, eF, cd, eG, eH, ce, eI, aZ, a0, a1, eJ, eK, eL int32
	var eM, eN, eO, u, eP, eQ, eR, a2, eS, cf, cg, a3, eT, ch, ax, ay int32
	var X, az, aA, aB, aC, aD, eU, a4, a5, a6, a7, a8, a9, ba, bb, eV int32
	var eW, aE, eX, eY, eZ, bc, bd, be, bf, bg, bh, bi, bj, bk, e0, ci int32
	var e1, e2, e3, e4, e5, cj, e6, e7, bl, aF, e8, e9, fa, fb, fc, fd int32
	var fe, ck, ff, fg, cl, fh, cm, fi, fj, fk, fl, fm, fn, fo, fp, cn int32
	var fq, fr, fs, ft, fu, co, bm, bn, bo, bp, bq, br, bs, bt, fv, fw int32
	var aG, fx, fy, fz, cp, cq, cr, cs, ct, cu, cv, cw, cx, fA, cy, fB int32
	var fC, fD, fE, fF, cz, fG, fH, bu, aH, fI, fJ, fK, fL, fM, fN, fO int32
	var cA, fP, fQ, cB, fR, cC, fS, fT, fU, fV, fW, fX, fY, fZ, cD, f0 int32
	var f1, f2, f3, f4, v, w, x, y, z, A, B, C, D, E, f5, f6 int32
	var f7, f8, f9, ga, g, gb, gc, gd int32
	p = 0
	cE = m.G1
	if cE == 2 {
		goto k
	}
	f = l0
	d = l1
	c = l2
	Y = l3
	Z = p
	bv = p
	aa = p
	bw = p
	bx = p
	aI = p
	ab = p
l:
	cU = m.G1
	if cU == 2 {
		goto m
	}
	h = p
n:
	c1 = m.G1
	if c1 == 0 {
		goto o
	}
	ac = Y
	F = bv
	ad = bw
	ae = bx
p:
	c2 = m.G1
	if c2 == 0 {
		goto q
	}
	bD = ac
	bE = aa
	i = ad
	bF = aI
	j = ab
r:
	bG = bD
	bH = Z
	k = bE
	q = bF
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	l = bG
	P = bH
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	ag = P
w:
	da = m.G1
	bK = 0
	if base.B2i32(da == bK)|base.B2i32(h == bK) != 0 {
		goto x
	}
	ah = ag
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	bM = ah
A:
	bN = bM
B:
	de = m.G1
	if de != 0 {
		goto C
	}
	ai = F + 8
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bZ = l
F:
	T = bZ
	b0 = ai
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	aS = b0
	aT = k
	aU = q
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	H = T
	I = aS
	J = aT
	K = i
	L = aU
	N = j
K:
	d1 = m.G1
	if d1 == 0 {
		goto L
	}
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	ap = d
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	aq = ap
Q:
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	b3 = aq
S:
	b4 = b3
T:
	d8 = m.G1
	if d8 != 0 {
		goto U
	}
	ar = F + 12
V:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	cf = c
X:
	cg = ar
	a3 = cf
Y:
	eT = m.G1
	if eT != 0 {
		goto Z
	}
	ch = a3
aa:
	ax = cg
	ay = a3
	X = ch
	az = I
	aA = J
	aB = K
	aC = L
	aD = N
d:
	eU = m.G1
	if eU == 0 {
		goto ab
	}
	a4 = ax
	a5 = ay
	a6 = X
	a7 = az
	a8 = aA
	a9 = aB
	ba = aC
	bb = aD
ac:
	eV = m.G1
	if eV == 0 {
		goto ad
	}
	aE = f
ae:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
ag:
	eZ = m.G1
	if eZ == 0 {
		goto ah
	}
	bc = aE
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
ai:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	fu = m.G1
	if fu == 0 {
		goto al
	}
	co = bc
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
am:
	fv = m.G1
	if fv == 0 {
		goto an
	}
	aG = co
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
aq:
	fz = m.G1
	if fz == 0 {
		goto ar
	}
	cp = aG
	cq = bm
	cr = bn
	cs = bo
	ct = bp
	cu = bq
	cv = br
	cw = bs
	cx = bt
as:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 7) != 0 {
		goto at
	}
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = cJ
	d = cT
	c = cK
	Y = cL
	Z = cM
	bv = cN
	aa = cP
	bw = cO
	bx = cQ
	aI = cR
	ab = cS
	goto l
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = E
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = D
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 44
	m.StepsLeft = b
	return 0
m:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	h = c0
	goto n
o:
	by = m.G0
	bz = by - 16
	m.G0 = bz
	ac = base.B2i32(Y&4 == 0)
	F = bz
	ad = by
	ae = Y & 3
	goto p
q:
	if ac != 0 {
		H = ac
		I = Z
		J = aa
		K = ad
		L = aI
		N = ab
		goto K
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA&8192 != 0 {
		goto aw
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = c3
ax:
	bB = 0
	bC = base.B2i32(bB < af)
	if bC == bB {
		goto ay
	}
	bD = bC
	bE = 0
	i = c + 12
	bF = af
	j = c + 20
	goto r
aw:
	af = int32(uint32(bA)>>15) & 127
	goto ax
ay:
	ax = d
	ay = c
	X = 0
	az = Z
	aA = aa
	aB = ad
	aC = af
	aD = ab
	goto d
t:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bI = c5 & 32
	if bI != 0 {
		goto az
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = c6
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(bJ+k)))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d
	l = c7
	P = bI
	goto u
az:
	bJ = i
	goto aA
v:
	switch ae - 1 {
	case 0:
		T = l
		b0 = P
		goto G
	case 1:
		bN = P
		goto B
	case 2:
	default:
		bc = f
		bd = d
		be = c
		bf = l
		bg = P
		bh = k
		bi = i
		bj = q
		bk = j
		goto ai
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[105]))
	ag = c9
	goto w
x:
	m.StepsLeft = b - 1
	db = Fn7630(m, l, ag)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		v = f
		w = d
		x = c
		y = l
		z = ag
		A = k
		B = i
		C = q
		D = j
		E = 0
		goto a
	}
	ah = db
	goto y
z:
	bL = base.B2i32(ah == 0)
	if ah == 0 {
		a4 = d
		a5 = c
		a6 = l
		a7 = bL
		a8 = k
		a9 = i
		ba = q
		bb = j
		goto ac
	}
	bM = bL
	goto A
C:
	ai = bN
	goto D
E:
	aj = 0
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	G = f
	n = l
	Q = 141
	ak = 1
	al = ai
	aJ = aj
	bO = aj
	aK = aj
aC:
	dt = m.G1
	if dt == 2 {
		goto aD
	}
	am = aj
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	an = bO
aG:
	dC = m.G1
	bQ = 0
	if base.B2i32(dC == bQ)|base.B2i32(am == bQ) != 0 {
		goto aH
	}
	S = an
aI:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto aJ
	}
	bT = base.B2i32(S == 0)
aK:
	if bT != 0 {
		goto aL
	}
	bU = 1
aM:
	if bU != 0 {
		goto aN
	}
	aM = G
aO:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(am == 2) != 0 {
		goto aP
	}
	bX = aM
aQ:
	dO = m.G1
	if dO == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = 1
	dY = m.G1
	if dY == bY {
		v = f
		w = d
		x = c
		y = l
		z = ai
		A = k
		B = i
		C = q
		D = j
		E = bY
		goto a
	}
	bZ = aQ
	goto F
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 32
	dk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	do = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = dl
	n = ds
	Q = dm
	ak = dn
	al = do
	aJ = dp
	bO = dq
	aK = dr
	goto aC
f:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aP
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aK
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 32
	aQ = 0
	goto e
aD:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	am = dz
	goto aE
aF:
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	R = n + 4
b:
	dB = *(*int32)(unsafe.Add(a, uint32(R)))
	an = dB
	goto aG
i:
	switch n {
	case 0:
		R = 28510356
		goto b
	default:
	case 2:
		goto aS
	case 6:
		goto aT
	}
	if n&1 != 0 {
		goto aU
	}
	bP = 28511836
aV:
	R = bP
	goto b
aT:
	R = 28510352
	goto b
aS:
	R = 28510348
	goto b
aU:
	bP = 28510284
	goto aV
aH:
	bR = 0
	bS = 1
	m.StepsLeft = b - 1
	dD = Fn10882(m, an, Q, bR, bS)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bS {
		aN = G
		aO = an
		aP = bR
		goto f
	}
	S = dD
	goto aI
aJ:
	bT = aK
	goto aK
aL:
	bU = dF
	goto aM
aN:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(am == 1) != 0 {
		goto aW
	}
	aL = G
aX:
	dK = m.G1
	if dK == 0 {
		goto aY
	}
	aM = aL
	goto aO
aW:
	m.StepsLeft = b - 1
	dI = Fn10892(m, G, n, Q, ak, al, S, aJ)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dJ = m.G1
	if dJ == bV {
		aN = G
		aO = S
		aP = bV
		goto f
	}
	aL = dI
	goto aX
aY:
	aQ = aL
	goto e
aP:
	bW = 1
	m.StepsLeft = b - 1
	dM = Fn10901(m, n, Q, ak, al, bW)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bW {
		aN = aM
		aO = S
		aP = 2
		goto f
	}
	bX = dM
	goto aQ
aR:
	aQ = bX
	goto e
H:
	ao = T & -3
	if ao != 0 {
		ax = d
		ay = c
		X = T
		az = ao
		aA = k
		aB = i
		aC = q
		aD = j
		goto d
	}
	b1 = k + 4
	aR = q - 1
	if aR != 0 {
		bG = T
		bH = ao
		k = b1
		q = aR
		goto s
	}
	aS = ao
	aT = b1
	aU = aR
	goto I
J:
	ax = d
	ay = c
	X = 0
	az = aS
	aA = aT
	aB = i
	aC = aU
	aD = j
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = d
	goto M
N:
	switch ae - 1 {
	case 0:
		cg = d
		a3 = c
		goto Y
	case 1:
		b4 = d
		goto T
	case 2:
	default:
		cp = f
		cq = d
		cr = c
		cs = H
		ct = I
		cu = J
		cv = K
		cw = L
		cx = N
		goto as
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[105]))
	ap = d3
	goto O
P:
	m.StepsLeft = b - 1
	d5 = Fn7630(m, c, ap)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		v = f
		w = ap
		x = c
		y = H
		z = I
		A = J
		B = K
		C = L
		D = N
		E = 2
		goto a
	}
	aq = d5
	goto Q
R:
	b2 = base.B2i32(aq == 0)
	if aq == 0 {
		co = f
		bm = b2
		bn = c
		bo = H
		bp = I
		bq = J
		br = K
		bs = L
		bt = N
		goto am
	}
	b3 = b2
	goto S
U:
	ar = b4
	goto V
W:
	as = 0
	ea = m.G1
	if ea == 2 {
		goto aZ
	}
	O = f
	o = c
	U = 141
	at = 1
	au = ar
	aV = as
	b5 = as
	aW = as
a0:
	en = m.G1
	if en == 2 {
		goto a1
	}
	av = as
a2:
	eu = m.G1
	if eu == 0 {
		goto a3
	}
	aw = b5
a4:
	ew = m.G1
	b7 = 0
	if base.B2i32(ew == b7)|base.B2i32(av == b7) != 0 {
		goto a5
	}
	W = aw
a6:
	ez = m.G1
	eA = m.G1
	if eA != 0 {
		goto a7
	}
	ca = base.B2i32(W == 0)
a8:
	if ca != 0 {
		goto a9
	}
	cb = 1
ba:
	if cb != 0 {
		goto bb
	}
	aY = O
bc:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(av == 2) != 0 {
		goto bd
	}
	ce = aY
be:
	eI = m.G1
	if eI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eS = m.G1
	if eS == 1 {
		v = f
		w = ar
		x = c
		y = H
		z = I
		A = J
		B = K
		C = L
		D = N
		E = 3
		goto a
	}
	cf = a2
	goto X
aZ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 32
	ee = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	eg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+24))
	el = *(*int32)(unsafe.Add(a, uint32(t)+28))
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = ef
	o = em
	U = eg
	at = eh
	au = ei
	aV = ej
	b5 = ek
	aW = el
	goto a0
h:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = a1
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aW
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 32
	a2 = 0
	goto g
a1:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	av = et
	goto a2
a3:
	if o == 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	V = o + 4
c:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	aw = ev
	goto a4
j:
	switch o {
	case 0:
		V = 28510356
		goto c
	default:
	case 2:
		goto bg
	case 6:
		goto bh
	}
	if o&1 != 0 {
		goto bi
	}
	b6 = 28511836
bj:
	V = b6
	goto c
bh:
	V = 28510352
	goto c
bg:
	V = 28510348
	goto c
bi:
	b6 = 28510284
	goto bj
a5:
	b8 = 0
	b9 = 1
	m.StepsLeft = b - 1
	ex = Fn10882(m, aw, U, b8, b9)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == b9 {
		aZ = O
		a0 = aw
		a1 = b8
		goto h
	}
	W = ex
	goto a6
a7:
	ca = aW
	goto a8
a9:
	cb = ez
	goto ba
bb:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(av == 1) != 0 {
		goto bk
	}
	aX = O
bl:
	eE = m.G1
	if eE == 0 {
		goto bm
	}
	aY = aX
	goto bc
bk:
	m.StepsLeft = b - 1
	eC = Fn10892(m, O, o, U, at, au, W, aV)
	a = m.M
	b = m.StepsLeft
	cc = 1
	eD = m.G1
	if eD == cc {
		aZ = O
		a0 = W
		a1 = cc
		goto h
	}
	aX = eC
	goto bl
bm:
	a2 = aX
	goto g
bd:
	cd = 1
	m.StepsLeft = b - 1
	eG = Fn10901(m, o, U, at, au, cd)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == cd {
		aZ = aY
		a0 = W
		a1 = 2
		goto h
	}
	ce = eG
	goto be
bf:
	a2 = ce
	goto g
Z:
	ch = H
	goto aa
ab:
	m.G0 = F + 16
	m.StepsLeft = b
	return X
ad:
	eW = *(*int32)(unsafe.Add(a, _consts[76]))
	aE = eW
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5068(m, aE, 25261660, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		v = aE
		w = a4
		x = a5
		y = a6
		z = a7
		A = a8
		B = a9
		C = ba
		D = bb
		E = 4
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ci = 0
	e1 = m.G1
	if e1 == 2 {
		goto bn
	}
	bl = 25272634
	aF = ci
bo:
	e8 = m.G1
	if e8 == 2 {
		goto bp
	}
	ck = ci
bq:
	ff = m.G1
	if ff == 0 {
		goto br
	}
bs:
	fh = m.G1
	cm = 0
	if base.B2i32(fh == cm)|base.B2i32(ck == cm) != 0 {
		goto bt
	}
bu:
	fj = m.G1
	if fj == 0 {
		goto bv
	}
bw:
	ft = m.G1
	if ft == 1 {
		v = bc
		w = bd
		x = be
		y = bf
		z = bg
		A = bh
		B = bi
		C = bj
		D = bk
		E = 5
		goto a
	}
	goto ak
bn:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	bl = e6
	aF = e7
	goto bo
bx:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = bl
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aF
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	goto bw
bp:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ck = fe
	goto bq
br:
	fg = m.G0
	cl = fg - 16
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = aF
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5096(m, bl, aF)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bx
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5099(m)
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
	fw = *(*int32)(unsafe.Add(a, _consts[76]))
	aG = fw
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5068(m, aG, 25261660, 0)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		v = aG
		w = bm
		x = bn
		y = bo
		z = bp
		A = bq
		B = br
		C = bs
		D = bt
		E = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cy = 0
	fB = m.G1
	if fB == 2 {
		goto by
	}
	bu = 25272634
	aH = cy
bz:
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	cA = cy
bB:
	fP = m.G1
	if fP == 0 {
		goto bC
	}
bD:
	fR = m.G1
	cC = 0
	if base.B2i32(fR == cC)|base.B2i32(cA == cC) != 0 {
		goto bE
	}
bF:
	fT = m.G1
	if fT == 0 {
		goto bG
	}
bH:
	f3 = m.G1
	if f3 == 1 {
		v = cp
		w = cq
		x = cr
		y = cs
		z = ct
		A = cu
		B = cv
		C = cw
		D = cx
		E = 7
		goto a
	}
	goto au
by:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(cz)))
	fH = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	bu = fG
	aH = fH
	goto bz
bI:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bu
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = aH
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	goto bH
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cA = fO
	goto bB
bC:
	fQ = m.G0
	cB = fQ - 16
	m.G0 = cB
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = aH
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5096(m, bu, aH)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bI
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5099(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bI, bJ, bK, bL, bM, f, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, c, l, n, i, j, P, ah, aW, aX, aY, ai, aZ, bZ int32
	var b0, b1, b2, b3, b4, b5, o, b6, b7, aj, a0, b8, I, Q, u, ak int32
	var b9, a1, d, J, ca, a2, cb, R, S, cc, a3, K, cd, ce, cf, cg int32
	var ch, p, ci, cj, ck, cl, cm, cn, co, al, L, am, a4, a5, T, U int32
	var cp, cq, cr, cs, ct, cu, cv, V, cw, cx, a6, W, X, cy, cz, Y int32
	var cA, a7, a8, cB, cC, N, cD, a9, Z, cE, ba, cF, bb, cG, q, cH int32
	var bc, cI, bd, an, ao, cJ, cK, cL, ap, cM, aq, ar, as, at, au, cN int32
	var cO, cP, cQ, cR, cS, r, cT, cU, cV, be, cW, bf, e, k, cX, cY int32
	var bg, cZ, bh, bi, O, aa, bj, av, ab, c0, c1, bk, c2, g, c3, c4 int32
	var ac, ad, bl, c5, c6, bm, bn, aw, ax, c7, c8, c9, ay, da, db, az int32
	var dc, aA, bo, dd, bp, de, aB, aC, aD, aE, aF, aG, df, bq, dg, dh int32
	var di, dj, dk, br, dl, dm, aH, bs, dn, do, dp, dq, dr, ds, dt, bt int32
	var du, dv, ae, dw, aI, aJ, dx, bu, dy, dz, dA, dB, dC, dD, dE, dF int32
	var bv, dG, dH, dI, dJ, dK, aK, aL, af, aM, aN, aO, dL, bw, dM, dN int32
	var dO, dP, dQ, bx, dR, dS, aP, by, dT, dU, dV, dW, dX, dY, dZ, bz int32
	var d0, d1, ag, d2, aQ, aR, d3, bA, d4, d5, d6, d7, d8, d9, ea, eb int32
	var bB, ec, ed, ee, ef, eg, v, w, x, y, s, z, eh, bC, bD, aS int32
	var bE, aT, aU, bF, bG, bH, ei, aV, ej, ek, el, A, B, C, D, E int32
	var F, G, H, em, en, eo, ep, eq, er, h, es, et, eu int32
	t = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	c = l0
	l = l1
	n = l2
	i = l3
	j = l4
	P = l5
	ah = l6
	aW = t
	aX = t
	aY = t
	ai = t
	aZ = t
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	o = t
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	I = aW
	Q = aX
	u = aY
	ak = aZ
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	d = Q
	J = ai
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	R = I
	S = J
r:
	cc = m.G1
	a3 = 0
	if base.B2i32(cc == a3)|base.B2i32(o == a3) != 0 {
		goto s
	}
	bf = R
t:
	e = bf
	k = S
u:
	cX = m.G1
	if cX == 0 {
		goto v
	}
	av = n
	ab = i
w:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	g = ab
y:
	c3 = m.G1
	if c3 == 0 {
		goto z
	}
	aw = av
	ax = j
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	ay = c
C:
	da = m.G1
	if da == 0 {
		goto D
	}
	aB = ay
	aC = aw
	aD = g
	aE = ax
	aF = e
	aG = k
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	dK = m.G1
	if dK == 0 {
		goto H
	}
	aK = aB
	aL = aC
	af = aD
	aM = aE
	aN = aF
	aO = aG
I:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	v = aK
	w = aL
	x = af
	y = aM
	s = aN
	z = aO
b:
	eh = m.G1
	if eh == 0 {
		goto M
	}
	bC = x
	bD = y
N:
	aS = v
	bE = w
	aT = bC
	aU = bD
	bF = s
	bG = d
	bH = z
O:
	ei = m.G1
	if ei != 0 {
		goto P
	}
	aV = P | 32
Q:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
S:
	el = m.G1
	if el == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 48
	bM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bN
	l = bY
	n = bO
	i = bP
	j = bQ
	P = bR
	ah = bS
	aW = bT
	aX = bU
	aY = bV
	ai = bW
	aZ = bX
	goto j
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = H
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ak
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 48
	m.StepsLeft = b
	return 0
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	o = b5
	goto l
m:
	b7 = m.G0
	aj = b7 - 16
	m.G0 = aj
	*(*uint8)(unsafe.Add(a, uint32(c+85))) = uint8(P)
	a0 = c + 80
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	I = aj
	Q = base.B2i32(n == 2961)
	u = aj
	ak = b8
	goto n
o:
	if Q != 0 {
		aS = c
		bE = n
		aT = i
		aU = j
		bF = I
		bG = Q
		bH = ai
		goto O
	}
	a1 = i + 1
	d = a1
	J = base.B2i32(255 < uint32(a1))
	goto p
q:
	if J == 0 {
		goto U
	}
	cb = base.B2i32(1073741824 <= uint32(d))
	if 1073741824 <= uint32(d) {
		aB = c
		aC = n
		aD = i
		aE = j
		aF = cb
		aG = J
		goto E
	}
	R = u + 12
	S = d << 2
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	a2 = I - (d<<2+15)&-16
	m.G0 = a2
	e = a2
	k = J
	goto u
s:
	K = 0
	cd = m.G1
	if cd == 2 {
		goto V
	}
	al = R
	L = S
	am = 1
	a4 = K
	a5 = K
	T = K
	U = K
W:
	cp = m.G1
	if cp == 2 {
		goto X
	}
	V = K
Y:
	cw = m.G1
	if cw == 0 {
		goto Z
	}
	W = a4
	X = a5
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	Y = al
ac:
	cA = m.G1
	a7 = 0
	if base.B2i32(cA == a7)|base.B2i32(V == a7) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	N = Y
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	Z = W
ai:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(V == 1) != 0 {
		goto aj
	}
	q = Z
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	an = T
	ao = U
am:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(V == 2) != 0 {
		goto an
	}
	ap = N
ao:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = m.G1
	if cW == 1 {
		A = c
		B = n
		C = i
		D = j
		E = R
		F = d
		G = S
		H = 0
		goto a
	}
	bf = be
	goto t
V:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	cj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+24))
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = ci
	L = co
	am = cj
	a4 = ck
	a5 = cl
	T = cm
	U = cn
	goto W
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = au
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = at
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	be = 0
	goto e
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	V = cv
	goto Y
Z:
	cx = m.G0
	a6 = cx - 16
	m.G0 = a6
	W = base.B2i32(0 <= L)
	X = a6
	goto aa
ab:
	if W != 0 {
		N = al
		goto ag
	}
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = cz
	goto ac
ad:
	a8 = 0
	m.StepsLeft = b - 1
	Fn5068(m, Y, 25357078, a8)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aq = Y
		ar = W
		as = T
		at = U
		au = a8
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	a9 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a9
	Z = a9
	goto ai
aj:
	ba = 0
	m.StepsLeft = b - 1
	cF = Fn5630(m, Z, ba, 32794, 1610612736, ba, 16)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cG = m.G1
	if cG == bb {
		aq = N
		ar = Z
		as = T
		at = U
		au = bb
		goto d
	}
	q = cF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5640(m, q)
	a = m.M
	b = m.StepsLeft
	bc = q + 12
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cI)
	bd = q + 4
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	an = bc
	ao = bd
	goto am
an:
	m.StepsLeft = b - 1
	cK = Fn5807(m, L)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = N
		ar = q
		as = an
		at = ao
		au = 2
		goto d
	}
	ap = cK
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = L
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	m.G0 = X + 16
	be = ap
	goto e
v:
	if n&1 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cY = Fn9988(m, n)
	a = m.M
	b = m.StepsLeft
	bg = cY
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	cZ = base.B2i32(1073741824 <= uint32(i))
	if 1073741824 <= uint32(i) {
		aK = c
		aL = cZ
		af = i
		aM = j
		aN = e
		aO = k
		goto I
	}
	if i == 0 {
		goto f
	}
	bh = i << 2
	if bh == 0 {
		goto f
	}
	base.MemoryCopy(m, e+4, j, bh)
f:
	if l == 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	O = l + 4
c:
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = base.B2i32(aa == 0)
	if aa == 0 {
		v = c
		w = bj
		x = aa
		y = j
		s = e
		z = k
		goto b
	}
	av = bj
	ab = aa
	goto w
aq:
	bg = n<<8 | 14
	goto ar
g:
	switch l {
	case 0:
		O = 28510356
		goto c
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if l&1 != 0 {
		goto au
	}
	bi = 28511836
av:
	O = bi
	goto c
at:
	O = 28510352
	goto c
as:
	O = 28510348
	goto c
au:
	bi = 28510284
	goto av
x:
	m.StepsLeft = b - 1
	c1 = Fn10859(m, ab, 2961, 0)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c2 = m.G1
	if c2 == bk {
		A = c
		B = av
		C = ab
		D = j
		E = e
		F = d
		G = k
		H = bk
		goto a
	}
	g = c1
	goto y
z:
	c4 = base.B2i32(g == 0)
	if g == 0 {
		v = c
		w = c4
		x = g
		y = j
		s = e
		z = k
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ad = base.B2i32(ac == 0)
	if ac == 0 {
		v = c
		w = ac
		x = g
		y = ad
		s = e
		z = k
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c5 = base.B2i32(bl&15 == 7)
	if bl&15 == 7 {
		v = c
		w = c5
		x = g
		y = ad
		s = e
		z = k
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bm = c6 & 16
	if bm != 0 {
		v = c
		w = bm
		x = g
		y = ad
		s = e
		z = k
		goto b
	}
	bn = c + 80
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	aw = bn
	ax = ad
	goto A
B:
	m.StepsLeft = b - 1
	c8 = Fn10892(m, c, l, 2961, d, e, g, ah)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		A = c
		B = aw
		C = g
		D = ax
		E = e
		F = d
		G = k
		H = 2
		goto a
	}
	ay = c8
	goto C
D:
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if db != 0 {
		goto aw
	}
ax:
	m.G0 = u + 16
	m.StepsLeft = b
	return ay
aw:
	az = u + 12
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if dc == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = bo
	if aA == bo {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	bp = aA + 4
	de = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = 0
	m.StepsLeft = b - 1
	Fn5832(m, de, dd)
	a = m.M
	b = m.StepsLeft
h:
	goto ax
F:
	bq = 0
	dg = m.G1
	if dg == 2 {
		goto ay
	}
	aH = d
	bs = bq
az:
	dn = m.G1
	if dn == 2 {
		goto aA
	}
	bt = bq
aB:
	du = m.G1
	if du == 0 {
		goto aC
	}
	aI = aH
	aJ = bs
aD:
	dx = m.G1
	bu = 0
	if base.B2i32(dx == bu)|base.B2i32(bt == bu) != 0 {
		goto aE
	}
aF:
	dz = m.G1
	if dz == 0 {
		goto aG
	}
aH:
	dJ = m.G1
	if dJ == 1 {
		A = aB
		B = aC
		C = aD
		D = aE
		E = aF
		F = d
		G = aG
		H = 3
		goto a
	}
	goto G
ay:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	dm = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aH = dl
	bs = dm
	goto az
aI:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aI
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aJ
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	goto aH
aA:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bt = dt
	goto aB
aC:
	dv = m.G0
	ae = dv - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 4
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = dw
	aJ = ae
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5068(m, aI, 25350251, aJ)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bw = 0
	dM = m.G1
	if dM == 2 {
		goto aJ
	}
	aP = 4
	by = bw
aK:
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	bz = bw
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	aQ = aP
	aR = by
aO:
	d3 = m.G1
	bA = 0
	if base.B2i32(d3 == bA)|base.B2i32(bz == bA) != 0 {
		goto aP
	}
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
aS:
	ef = m.G1
	if ef == 1 {
		A = aK
		B = aL
		C = af
		D = aM
		E = aN
		F = d
		G = aO
		H = 4
		goto a
	}
	goto K
aJ:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aP = dR
	by = dS
	goto aK
aT:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aR
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	goto aS
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bz = dZ
	goto aM
aN:
	d1 = m.G0
	ag = d1 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = d2
	aR = ag
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5068(m, aQ, 25350251, aR)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bC = d
	bD = s
	goto N
P:
	aV = bE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn11124(m, aS, aT, aU, l, aV)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		A = aS
		B = aV
		C = aT
		D = aU
		E = bF
		F = bG
		G = bH
		H = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bc, bd, be, bf, bg, c, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, h, T, U, V, y, W, av, G, aw, ax, ay int32
	var z, A, X, bv, bw, bx, by, bz, bA, bB, j, bC, bD, Y, Z, az int32
	var bE, aa, o, k, ab, bF, aA, ac, ad, bG, bH, bI, bJ, bK, B, bL int32
	var bM, bN, bO, bP, bQ, H, ae, af, ag, ah, ai, bR, bS, bT, bU, bV int32
	var bW, bX, bY, aB, aj, bZ, b0, aC, b1, b2, b3, b4, b5, b6, b7, C int32
	var b8, b9, ca, aD, cb, l, cc, cd, f, ce, aE, cf, cg, ch, ci, cj int32
	var ak, ck, cl, cm, al, am, an, cn, co, cp, cq, cr, cs, ct, aF, cu int32
	var I, cv, aG, cw, cx, aH, cy, cz, cA, cB, cC, cD, cE, ao, cF, cG int32
	var cH, aI, aJ, cI, e, cJ, J, cK, ap, K, cL, cM, cN, aK, cO, aL int32
	var aM, aq, ar, cP, cQ, aN, cR, aO, L, N, cS, aP, cT, as, cU, cV int32
	var aQ, O, cW, aR, aS, aT, aU, aV, i, D, n, E, F, cX, aW, aX int32
	var aY, aZ, at, cY, cZ, c0, P, c1, c2, c3, c4, Q, R, c5, c6, S int32
	var c7, c8, c9, a0, da, a1, a2, a3, db, a4, dc, dd, de, df, dg, dh int32
	var di, a5, dj, dk, dl, dm, dn, do, dp, a6, dq, dr, a7, a8, au, ds int32
	var a9, ba, dt, du, dv, dw, dx, dy, dz, bb, dA, dB, dC, dD, dE, dF int32
	var dG, p, q, r, s, t, u, v, w, x, dH, dI, dJ, dK, dL, dM int32
	var d, dN, dO, dP int32
	_ = c8
	g = 0
	bc = m.G1
	if bc == 2 {
		goto e
	}
	h = l0
	T = l1
	U = l2
	V = l3
	y = l4
	W = l5
	av = g
	G = g
	aw = g
	ax = g
	ay = g
	z = g
	A = g
	X = g
f:
	bv = m.G1
	if bv == 2 {
		goto g
	}
	j = g
h:
	bC = m.G1
	if bC == 0 {
		goto i
	}
	aa = av
	o = aw
	k = ax
	ab = ay
j:
	bF = m.G1
	aA = 0
	if base.B2i32(bF == aA)|base.B2i32(j == aA) != 0 {
		goto k
	}
	l = X
l:
	cc = m.G1
	if cc == 0 {
		goto m
	}
	f = aa
n:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	e = y
p:
	cJ = m.G1
	if cJ != 0 {
		goto q
	}
	J = base.B2i32(f == 0)
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	K = J
t:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	cN = m.G1
	if cN == 0 {
		aq = f
		ar = K
		goto b
	}
	aK = K
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	aM = f
y:
	aq = aM
	ar = aK
b:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	L = aq
	N = ar
A:
	cS = m.G1
	if N != 0 {
		goto B
	}
	aP = 1
C:
	if aP != 0 {
		goto D
	}
	O = e
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	i = L
	D = N
	n = o
	E = z
	F = A
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	at = O
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	P = at
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	Q = h
	R = D
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	S = Q
O:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	a0 = S
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	a1 = a0
	a2 = P
	a3 = R
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	dG = m.G1
	if dG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 56
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bh
	T = bu
	U = bi
	V = bj
	y = bk
	W = bl
	av = bm
	G = bn
	aw = bo
	ax = bp
	ay = bq
	z = br
	A = bs
	X = bt
	goto f
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = x
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 56
	m.StepsLeft = b
	return 0
g:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = bB
	goto h
i:
	bD = m.G0
	Y = bD - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	az = Z + 8
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = az
	o = bE
	k = Z
	ab = Y
	goto j
k:
	ac = 2
	ad = 0
	bG = m.G1
	if bG == ac {
		goto X
	}
	H = ac
	ae = y
	af = y
	ag = ac
	ah = ad
	ai = ad
Y:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	aB = ad
aa:
	if base.B2i32(bR == 0)|base.B2i32(aB == 0) != 0 {
		goto ab
	}
	aC = H
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		p = h
		q = y
		r = aa
		s = G
		t = o
		u = z
		v = A
		w = X
		x = 0
		goto a
	}
	l = aD
	goto l
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	H = bL
	ae = bM
	af = bN
	ag = bO
	ah = bP
	ai = bQ
	goto Y
ae:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aj
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	aD = 0
	goto c
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto aa
ab:
	aj = 0
	m.StepsLeft = b - 1
	bZ = Fn7121(m, H, ae, af, ag, aj, ah, aj, ai, 28476432, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ae
	}
	aC = bZ
	goto ac
ad:
	aD = aC
	goto c
m:
	cd = *(*int32)(unsafe.Add(a, _consts[97]))
	f = cd
	goto n
o:
	aE = 2
	cf = m.G1
	if cf == aE {
		goto af
	}
	al = 1
	am = aE
	an = 20
ag:
	cn = m.G1
	if cn == 2 {
		goto ah
	}
	aF = 0
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
	I = al
ak:
	cv = m.G1
	aG = 0
	if base.B2i32(cv == aG)|base.B2i32(aF == aG) != 0 {
		goto al
	}
	aH = I
am:
	cy = m.G1
	if cy == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = 1
	cI = m.G1
	if cI == aJ {
		p = h
		q = y
		r = f
		s = G
		t = o
		u = z
		v = A
		w = l
		x = aJ
		goto a
	}
	e = aI
	goto p
af:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = ck
	am = cl
	an = cm
	goto ag
ao:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = I
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aI = 0
	goto d
ah:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aF = ct
	goto ai
aj:
	I = al<<12 | 0 | 26
	goto ak
al:
	m.StepsLeft = b - 1
	cw = Fn5634(m, am, I, an)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ao
	}
	aH = cw
	goto am
an:
	aI = aH
	goto d
q:
	J = G
	goto r
s:
	if J != 0 {
		aK = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	ap = f & 3
	if ap != 0 {
		aq = f
		ar = ap
		goto b
	}
	K = ap
	goto t
u:
	m.StepsLeft = b - 1
	Fn5638(m, e, f)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = h
		q = e
		r = f
		s = K
		t = o
		u = z
		v = A
		w = l
		x = 2
		goto a
	}
	goto v
x:
	aL = e + 8
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto y
z:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(e+16))) = uint8(cQ)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aN
	cR = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(cR+156)))
	L = aO
	N = base.B2i32(aO == aN)
	goto A
B:
	aP = cS
	goto C
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 3) != 0 {
		goto ap
	}
	aQ = e
aq:
	O = aQ
	goto E
ap:
	as = 0
	m.StepsLeft = b - 1
	cU = Fn10817(m, L, 2, as, e, as, as)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = h
		q = e
		r = L
		s = N
		t = o
		u = z
		v = A
		w = l
		x = 3
		goto a
	}
	aQ = cU
	goto aq
F:
	aR = k + 8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = 28
	aU = aS - aT
	aV = *(*int32)(unsafe.Add(a, uint32(o+4)))
	i = aS
	D = aR
	n = aV
	E = aU
	F = base.B2i32(uint32(aU) <= uint32(aV+aT))
	goto G
H:
	if F != 0 {
		a1 = h
		a2 = O
		a3 = D
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	aW = 8
	aX = n + aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1145307171
	*(*int32)(unsafe.Add(a, uint32(n+4))) = W | 1
	*(*int64)(unsafe.Add(a, uint32(i-aW))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	aY = 12
	*(*int32)(unsafe.Add(a, uint32(i-aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(i-20))) = l
	*(*int32)(unsafe.Add(a, uint32(i-24))) = n + aY
	aZ = i - 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	at = aZ
	goto I
J:
	m.StepsLeft = b - 1
	cZ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, U, V)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = h
		q = at
		r = i
		s = D
		t = n
		u = E
		v = F
		w = l
		x = 4
		goto a
	}
	P = cZ
	goto K
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	c3 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	Q = base.B2i32(c3&(c4^-1) == 0)
	R = c2
	goto M
N:
	if Q != 0 {
		a0 = Q
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	S = c6
	goto O
P:
	m.StepsLeft = b - 1
	c8 = Fn10064(m, S, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = S
		q = P
		r = i
		s = R
		t = n
		u = E
		v = F
		w = l
		x = 5
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = R + 28
	m.G0 = ab + 16
	m.StepsLeft = b
	return P
U:
	a4 = 0
	dc = m.G1
	if dc == 2 {
		goto ar
	}
	a5 = a4
as:
	dj = m.G1
	if dj == 2 {
		goto at
	}
	a6 = a4
au:
	dq = m.G1
	if dq == 0 {
		goto av
	}
	au = a5
aw:
	ds = m.G1
	a9 = 0
	if base.B2i32(ds == a9)|base.B2i32(a6 == a9) != 0 {
		goto ax
	}
ay:
	du = m.G1
	if du == 0 {
		goto az
	}
aA:
	dF = m.G1
	if dF == 1 {
		p = a1
		q = a2
		r = i
		s = a3
		t = n
		u = E
		v = F
		w = l
		x = 6
		goto a
	}
	goto V
ar:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a5 = di
	goto as
aB:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bb
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = au
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bb
	goto aA
at:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a6 = dp
	goto au
av:
	dr = m.G0
	a7 = dr - 16
	m.G0 = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	au = a8
	goto aw
ax:
	ba = 1
	m.StepsLeft = b - 1
	Fn10826(m, au, ba)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == ba {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, k int32
	var g, c, Q, w, R, S, T, aR, aS, aT, aU, aV, aW, aX, r, aY int32
	var aZ, x, a0, U, a1, V, W, X, a2, Y, a3, a4, a5, n, h, o int32
	var e, a6, Z, a7, a8, p, a9, ba, s, bb, aa, y, ab, bc, t, bd int32
	var u, ac, ad, be, ae, z, A, af, ag, B, C, i, ah, D, q, bf int32
	var bg, bh, bi, E, ai, aj, l, ak, al, F, am, G, an, H, ao, I int32
	var ap, aq, bj, ar, bk, bl, as, at, au, bm, av, bn, bo, bp, bq, br int32
	var bs, bt, aw, bu, bv, bw, bx, by, bz, bA, ax, bB, bC, ay, az, J int32
	var bD, aA, aB, bE, bF, bG, bH, bI, bJ, bK, aC, bL, bM, bN, bO, bP int32
	var bQ, bR, K, L, N, O, P, bS, bT, bU, bV, bW, bX, f, bY, bZ int32
	var b0 int32
	var aD, v int64
	j = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	k = l0
	g = l1
	c = l2
	Q = j
	w = j
	R = j
	S = j
	T = j
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	r = j
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	n = Q
	h = R
	o = S
	e = T
h:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(r == Z) != 0 {
		goto i
	}
	p = w
j:
	a9 = m.G1
	if a9 != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	if s&1 != 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aa = bb
m:
	y = s
	ab = aa & 128
n:
	bc = m.G1
	if ab|bc == 0 {
		goto o
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	as = g
	at = y
	au = o
s:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 2) != 0 {
		goto t
	}
u:
	bR = m.G1
	if bR == 0 {
		goto v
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
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = aJ
	g = aK
	c = aL
	Q = aM
	w = aQ
	R = aN
	S = aO
	T = aP
	goto d
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 32
	m.StepsLeft = b
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	r = aX
	goto f
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	x = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+x)))
	U = *(*int32)(unsafe.Add(a, uint32(a0+x)))
	a1 = *(*int32)(unsafe.Add(a, uint32(U+x)))
	V = 16
	W = *(*int32)(unsafe.Add(a, uint32(U+V)))
	aD = *(*int64)(unsafe.Add(a, uint32(W+V)))
	X = base.I32_wrap_i64(aD)
	if X&1 == 0 {
		goto w
	}
	Y = base.I32_wrap_i64(int64(uint64(aD)>>40)) & 255
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	n = a1
	h = a5
	o = a3 - a4<<2
	e = Y
	goto h
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a2
	goto x
i:
	m.StepsLeft = b - 1
	a7 = Fn11258(m, k, c, n, o, e, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		K = g
		L = n
		N = w
		O = o
		P = 0
		goto a
	}
	p = a7
	goto j
k:
	y = n
	ab = n
	goto n
l:
	aa = int32(uint32(s) >> 4)
	goto m
o:
	t = 4
	bd = *(*int32)(unsafe.Add(a, uint32(c+t)))
	u = 8
	ac = *(*int32)(unsafe.Add(a, uint32(bd+u)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+u)))
	be = *(*int32)(unsafe.Add(a, uint32(ad+u)))
	ae = 16
	z = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	A = g + t
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	B = 2
	C = af - ag<<(uint(B)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = C - t
	i = *(*int32)(unsafe.Add(a, uint32(k+u)))
	ah = 28
	D = i - ah
	q = C + h<<(uint(B)%32)
	bf = *(*int32)(unsafe.Add(a, uint32(z+t)))
	if uint32(D) <= uint32(q+bf<<(uint(B)%32)+ah) {
		as = A
		at = z
		au = i
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	E = h - e
	if E <= 0 {
		goto b
	}
	ai = E & 7
	if uint32(e-h) <= 4294967288 {
		goto y
	}
	am = 0
z:
	G = 2
	an = ai
	H = af + (am<<(uint(G)%32) + e<<(uint(G)%32) - ag<<(uint(G)%32))
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	ao = an - 1
	if ao != 0 {
		an = ao
		H = H + 4
		goto A
	}
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	I = 8
	ap = q + I
	*(*int32)(unsafe.Add(a, uint32(ap))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bh
	*(*int64)(unsafe.Add(a, uint32(i-I))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bg + p<<2
	aq = 12
	*(*int32)(unsafe.Add(a, uint32(i-aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(i-20))) = be
	*(*int32)(unsafe.Add(a, uint32(i-24))) = q + aq
	*(*int32)(unsafe.Add(a, uint32(i-16))) = bi
	*(*int32)(unsafe.Add(a, uint32(k+I))) = D
	m.StepsLeft = b
	return 10
y:
	aj = 0
	l = C + e<<2
	ak = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = v
	*(*int64)(unsafe.Add(a, uint32(l+24))) = v
	*(*int64)(unsafe.Add(a, uint32(l+16))) = v
	al = 8
	*(*int64)(unsafe.Add(a, uint32(l+al))) = v
	F = ak - al
	if F != aj-E&2147483640 {
		l = l + 32
		ak = F
		goto B
	}
	if ai == 0 {
		goto b
	}
	am = 0 - F
	goto z
p:
	m.StepsLeft = b - 1
	Fn11259(m, k, g, c, p, e, h)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bk = m.G1
	if bk == ar {
		K = g
		L = y
		N = p
		O = o
		P = ar
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 10
t:
	av = 0
	bn = m.G1
	if bn == 2 {
		goto C
	}
	aw = av
D:
	bu = m.G1
	if bu == 2 {
		goto E
	}
	ax = av
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
	J = aw
H:
	bD = m.G1
	aA = 0
	if base.B2i32(bD == aA)|base.B2i32(ax == aA) != 0 {
		goto I
	}
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 1 {
		K = as
		L = at
		N = p
		O = au
		P = 2
		goto a
	}
	goto u
C:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aw = bt
	goto D
M:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + aC
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + aC
	goto L
E:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ax = bA
	goto F
G:
	bC = m.G0
	ay = bC - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	J = az
	goto H
I:
	aB = 1
	m.StepsLeft = b - 1
	Fn10826(m, J, aB)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aB {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cb, cc, cd, ce, cf, f, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, u, k, i, v, aR, ae, af, aS, ag, aT, cq, cr, cs, ct, cu int32
	var cv, cw, A, cx, cy, ah, K, B, q, cz, aU, cA, cB, aV, ai, aW int32
	var r, C, l, c, g, cC, aX, cD, L, n, w, cE, aY, cF, cG, cH int32
	var cI, cJ, cK, cL, N, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, a0, cU int32
	var cV, a1, cW, cX, cY, cZ, c0, c1, a2, c2, c3, c4, c5, c6, a3, c7 int32
	var j, c8, O, c9, aj, da, db, dc, dd, de, D, df, dg, dh, di, dj int32
	var d, ak, E, a4, a5, dk, dl, dm, dn, do, dp, dq, al, dr, a6, a7 int32
	var a8, ds, a9, am, P, dt, ba, du, dv, an, dw, bb, dx, dy, bc, bd int32
	var be, bf, dz, dA, dB, dC, dD, dE, F, dF, dG, dH, ao, bg, dI, ap int32
	var dJ, aq, dK, dL, dM, dN, dO, G, dP, dQ, dR, dS, dT, e, ar, H int32
	var bh, bi, dU, dV, dW, dX, dY, dZ, d0, as, d1, bj, bk, bl, d2, bm int32
	var at, Q, d3, bn, d4, d5, au, d6, bo, d7, d8, bp, bq, br, bs, d9 int32
	var ea, eb, ec, ed, ee, I, ef, eg, eh, av, ei, aw, ej, ek, bt, ax int32
	var s, J, t, x, el, ay, az, bu, aA, bv, aB, o, R, y, bw, bx int32
	var S, by, z, T, em, aC, en, bz, eo, bA, ep, aD, aE, bB, bC, bD int32
	var bE, aF, aG, bF, eq, bG, bH, bI, bJ, aH, bK, bL, bM, bN, bO, aI int32
	var bP, bQ, bR, bS, bT, bU, aJ, aK, aL, aM, aN, aO, aP, U, er, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, es, b3, et, eu, ev, ew, ex, ey, ez int32
	var b4, eA, eB, eC, eD, eE, eF, eG, b5, eH, eI, b6, b7, aQ, eJ, b8 int32
	var b9, eK, eL, eM, eN, eO, eP, eQ, ca, eR, eS, eT, eU, eV, eW, eX int32
	var V, W, X, Y, Z, aa, ab, ac, ad, eY, eZ, e0, e1, e2, e3, h int32
	var e4, e5, e6 int32
	p = 0
	cb = m.G1
	if cb == 2 {
		goto i
	}
	u = l0
	k = l1
	i = l2
	v = l3
	aR = p
	ae = p
	af = p
	aS = p
	ag = p
	aT = p
j:
	cq = m.G1
	if cq == 2 {
		goto k
	}
	A = p
l:
	cx = m.G1
	if cx == 0 {
		goto m
	}
	K = aR
	B = aS
	q = aT
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	r = i
	C = K
	l = ae
	c = af
	g = ag
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	L = u
	n = v
	w = C
r:
	cE = m.G1
	aY = 0
	if base.B2i32(cE == aY)|base.B2i32(A == aY) != 0 {
		goto s
	}
	j = r
t:
	c8 = m.G1
	if c8 != 0 {
		goto u
	}
	O = w - c<<2
v:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(A == 1) != 0 {
		goto w
	}
	ap = O
x:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(A == 2) != 0 {
		goto y
	}
	aw = ap
z:
	ej = m.G1
	if ej == 0 {
		goto A
	}
	s = aw
	J = j
	t = n
	x = w
d:
	el = m.G1
	if el == 0 {
		goto B
	}
	bP = J
	bQ = t
	bR = x
	bS = l
	bT = c
	bU = q
C:
	aJ = s
	aK = bP
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = g
	U = bU
e:
	er = m.G1
	if er == 0 {
		goto D
	}
	bV = aJ
	bW = aK
	bX = aL
	bY = aM
	bZ = aN
	b0 = aO
	b1 = aP
	b2 = U
E:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(A == 3) != 0 {
		goto F
	}
G:
	eX = m.G1
	if eX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	co = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = cg
	k = cp
	i = ch
	v = ci
	aR = cj
	ae = ck
	af = cl
	aS = cm
	ag = cn
	aT = co
	goto j
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ad
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 40
	m.StepsLeft = b
	return 0
k:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	A = cw
	goto l
m:
	cy = m.G0
	ah = cy - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = i
	K = base.B2i32(i == 2)
	B = ah
	q = 0
	goto n
o:
	if K != 0 {
		aJ = u
		aK = i
		aL = v
		aM = K
		aN = ae
		aO = af
		aP = ag
		U = q
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU&8192 != 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aV = cA
	ai = cB
J:
	aW = *(*int32)(unsafe.Add(a, uint32(k+16)))
	r = ai + aW
	C = base.B2i32(-2 < v)
	l = ai
	c = aW
	g = aV
	goto p
I:
	aV = i + 12
	ai = int32(uint32(aU)>>15) & 127
	goto J
q:
	if C != 0 {
		s = u
		J = r
		t = v
		x = C
		goto d
	}
	if r < 129 {
		s = u
		J = r
		t = v
		x = C
		goto d
	}
	aX = u + 4
	cD = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = r + 1
	n = aX
	w = cD
	goto r
s:
	cF = m.G1
	if cF == 2 {
		goto K
	}
	N = L
L:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto M
	}
	aZ = 0
N:
	if base.B2i32(cM == 0)|base.B2i32(aZ == 0) != 0 {
		goto O
	}
	a1 = N
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c7 = m.G1
	if c7 == 1 {
		V = L
		W = r
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = 0
		goto a
	}
	j = a3
	goto t
K:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	N = cL
	goto L
R:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + a2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = N
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + a2
	a3 = 0
	goto f
M:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aZ = cT
	goto N
O:
	a0 = 0
	m.StepsLeft = b - 1
	cU = Fn3996(m, a0, N)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto R
	}
	a1 = cU
	goto P
Q:
	a3 = a1
	goto f
u:
	O = L
	goto v
w:
	aj = 0
	da = m.G1
	if da == 2 {
		goto S
	}
	d = j
	ak = O
	E = c
	a4 = aj
	a5 = aj
T:
	dk = m.G1
	if dk == 2 {
		goto U
	}
	al = aj
V:
	dr = m.G1
	if dr == 0 {
		goto W
	}
	am = a4
	P = a5
X:
	dt = m.G1
	ba = 0
	if base.B2i32(dt == ba)|base.B2i32(al == ba) != 0 {
		goto Y
	}
	an = am
Z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(al == 1) != 0 {
		goto aa
	}
ab:
	dy = m.G1
	if dy == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = 1
	dI = m.G1
	if dI == bg {
		V = O
		W = j
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = bg
		goto a
	}
	ap = ao
	goto x
S:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	dg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	di = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = df
	ak = dg
	E = dh
	a4 = dj
	a5 = di
	goto T
g:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bf
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = be
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	ao = 0
	goto b
U:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	al = dq
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = 0
	a8 = base.B2i32(a6&8192 == a7)
	if a8 == a7 {
		goto ad
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a9 = ds
ae:
	am = a8
	P = a9
	goto X
ad:
	a9 = int32(uint32(a6)>>15) & 127
	goto ae
Y:
	m.StepsLeft = b - 1
	du = Fn4017(m, d, E)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		be = am
		bf = 0
		goto g
	}
	an = du
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4000(m, d, P, E, ak, an)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dx = m.G1
	if dx == bb {
		be = an
		bf = bb
		goto g
	}
	goto ab
ac:
	bc = E + P
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = bc
		ao = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd&-4161537 | bc<<15
	ao = d
	goto b
y:
	aq = 0
	dK = m.G1
	if dK == 2 {
		goto af
	}
	e = j
	ar = g
	H = l
	bh = aq
	bi = aq
ag:
	dU = m.G1
	if dU == 2 {
		goto ah
	}
	as = aq
ai:
	d1 = m.G1
	if d1 == 0 {
		goto aj
	}
	at = bh
	Q = bi
ak:
	d3 = m.G1
	bn = 0
	if base.B2i32(d3 == bn)|base.B2i32(as == bn) != 0 {
		goto al
	}
	au = at
am:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(as == 1) != 0 {
		goto an
	}
ao:
	d8 = m.G1
	if d8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ei = m.G1
	if ei == 1 {
		V = ap
		W = j
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = 2
		goto a
	}
	aw = av
	goto z
af:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = dP
	ar = dQ
	H = dR
	bh = dT
	bi = dS
	goto ag
h:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bs
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = br
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	av = 0
	goto c
ah:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	as = d0
	goto ai
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = 0
	bl = base.B2i32(bj&8192 == bk)
	if bl == bk {
		goto aq
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bm = d2
ar:
	at = bl
	Q = bm
	goto ak
aq:
	bm = int32(uint32(bj)>>15) & 127
	goto ar
al:
	m.StepsLeft = b - 1
	d4 = Fn4017(m, e, H)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		br = at
		bs = 0
		goto h
	}
	au = d4
	goto am
an:
	m.StepsLeft = b - 1
	Fn4000(m, e, Q, H, ar, au)
	a = m.M
	b = m.StepsLeft
	bo = 1
	d7 = m.G1
	if d7 == bo {
		br = au
		bs = bo
		goto h
	}
	goto ao
ap:
	bp = H + Q
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = bp
		av = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq&-4161537 | bp<<15
	av = e
	goto c
A:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = 1
	ax = ek + (bt-c)<<2
	*(*int32)(unsafe.Add(a, uint32(ax-4))) = j
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(k+24))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	aJ = aw
	aK = j
	aL = n
	aM = ax
	aN = l
	aO = c
	aP = g
	U = q
	goto e
B:
	ay = base.B2i32(t < J) & base.B2i32(0 <= t)
	if ay != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 0
	aB = t
	o = l
	R = c
at:
	y = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(s) <= uint32(y+o<<2+28) {
		bV = s
		bW = y
		bX = aB
		bY = x
		bZ = o
		b0 = R
		b1 = g
		b2 = ay
		goto E
	}
	if o <= 0 {
		goto au
	}
	bw = o & 3
	bx = 0
	if 4 <= uint32(o) {
		goto av
	}
	bC = y
	bD = bx
	bE = x
aw:
	aF = bC
	aG = g + bD<<2
	bF = bw
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = eq
	bG = 4
	bH = aG + bG
	bI = aF + bG
	bJ = bF - 1
	if bJ != 0 {
		aF = bI
		aG = bH
		bF = bJ
		goto ax
	}
	aH = bI
	bK = bH
	bL = bE
ay:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = aH
	bM = aH
	bN = bK
	bO = bL
	aI = o
az:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = aI + R
	bP = bM
	bQ = bN
	bR = bO
	bS = aI
	bT = R
	bU = ay
	goto C
as:
	az = t - c + 1
	bu = 0
	if bu < az {
		goto aA
	}
	aA = bu
aB:
	bv = J - aA
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bv
	aB = az
	o = aA
	R = bv
	goto at
aA:
	aA = az
	goto aB
au:
	bM = y
	bN = aB
	bO = x
	aI = 0
	goto az
av:
	S = 0
	by = bx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y + S
	T = S + g
	em = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	aC = 4
	en = *(*int32)(unsafe.Add(a, uint32(T+aC)))
	*(*int32)(unsafe.Add(a, uint32(z+aC))) = en
	bz = 8
	eo = *(*int32)(unsafe.Add(a, uint32(T+bz)))
	*(*int32)(unsafe.Add(a, uint32(z+bz))) = eo
	bA = 12
	ep = *(*int32)(unsafe.Add(a, uint32(T+bA)))
	*(*int32)(unsafe.Add(a, uint32(z+bA))) = ep
	aD = S + 16
	aE = by + aC
	if o&2147483644 != aE {
		S = aD
		by = aE
		goto aC
	}
	bB = y + aD
	if bw == 0 {
		aH = bB
		bK = aD
		bL = z
		goto ay
	}
	bC = bB
	bD = aE
	bE = z
	goto aw
D:
	m.G0 = B + 16
	m.StepsLeft = b
	return U
F:
	b3 = 0
	et = m.G1
	if et == 2 {
		goto aD
	}
	b4 = b3
aE:
	eA = m.G1
	if eA == 2 {
		goto aF
	}
	b5 = b3
aG:
	eH = m.G1
	if eH == 0 {
		goto aH
	}
	aQ = b4
aI:
	eJ = m.G1
	b8 = 0
	if base.B2i32(eJ == b8)|base.B2i32(b5 == b8) != 0 {
		goto aJ
	}
aK:
	eL = m.G1
	if eL == 0 {
		goto aL
	}
aM:
	eW = m.G1
	if eW == 1 {
		V = bV
		W = bW
		X = bX
		Y = bY
		Z = bZ
		aa = b0
		ab = b1
		ac = b2
		ad = 3
		goto a
	}
	goto G
aD:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b4 = ez
	goto aE
aN:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + ca
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aQ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + ca
	goto aM
aF:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b5 = eG
	goto aG
aH:
	eI = m.G0
	b6 = eI - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b7
	aQ = b7
	goto aI
aJ:
	b9 = 1
	m.StepsLeft = b - 1
	Fn10826(m, aQ, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == b9 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bu, bv, bw, bx, by, h, bz, bA, bB, bC, bD, bE, bF, e, c int32
	var d, ay, o, R, S, bG, bH, bI, bJ, bK, bL, bM, i, bN, H, bO int32
	var az, aA, p, j, g, bP, u, aB, f, v, I, k, bQ, bR, w, aC int32
	var aD, J, T, U, bS, aE, bT, bU, aF, q, bV, aG, aH, bW, V, W int32
	var X, x, Y, aI, aJ, aK, aL, Z, aM, aa, aN, aO, ab, ac, aP, aQ int32
	var aR, aS, aT, ad, ae, af, y, bX, ag, aU, aV, aW, bY, aX, aY, aZ int32
	var K, ah, ai, aj, ak, al, bZ, a0, b0, b1, b2, b3, b4, b5, b6, a1 int32
	var b7, b8, b9, ca, cb, cc, cd, a2, ce, cf, r, am, cg, a3, ch, ci int32
	var cj, ck, cl, cm, cn, co, a4, cp, cq, cr, cs, ct, a5, cu, cv, L int32
	var N, O, P, Q, cw, a6, cx, cy, cz, cA, cB, cC, cD, a7, cE, cF int32
	var cG, cH, cI, cJ, cK, a8, cL, cM, an, cN, a9, ba, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, bb, cW, cX, cY, cZ, c0, c1, c2, ao, ap, aq, ar int32
	var as, at, au, av, c3, bc, c4, c5, c6, c7, c8, c9, da, bd, db, dc int32
	var dd, de, df, dg, dh, be, di, dj, s, aw, dk, bf, dl, dm, dn, do int32
	var dp, dq, dr, ds, bg, dt, du, dv, dw, dx, dy, dz, bh, bi, bj, bk int32
	var bl, bm, bn, bo, dA, bp, dB, dC, dD, dE, dF, dG, dH, bq, dI, dJ int32
	var dK, dL, dM, dN, dO, br, dP, dQ, t, ax, dR, bs, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, bt, d0, d1, d2, d3, d4, d5, d6, z, A, B, C int32
	var D, E, F, G, d7, d8, d9, ea, eb, ec, l, ed, ee, ef int32
	_, _, _, _ = ch, cO, dl, dS
	n = 0
	bu = m.G1
	if bu == 2 {
		goto d
	}
	e = l0
	c = l1
	d = l2
	ay = n
	o = n
	R = n
	S = n
e:
	bG = m.G1
	if bG == 2 {
		goto f
	}
	i = n
g:
	bN = m.G1
	if bN != 0 {
		goto h
	}
	H = base.B2i32(d == 0)
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	p = H
	j = R
	g = S
k:
	bP = m.G1
	if bP == 0 {
		goto l
	}
	f = p
	v = n
	I = o
	k = j
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	U = I
o:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)|base.B2i32(i == aE) != 0 {
		goto p
	}
	aF = U
q:
	q = aF
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	aS = e
	aT = f
t:
	ad = aS
	ae = aT
	af = q
	y = k
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	ah = ad
	ai = ae
	aj = af
	ak = y
	al = g
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	L = ah
	N = ai
	O = aj
	P = ak
	Q = al
c:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	ao = L
	ap = c
	aq = d
	ar = N
	as = O
	at = P
	au = i
	av = Q
D:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(au == 3) != 0 {
		goto E
	}
F:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	bl = as
	bm = at
	bn = au
	bo = av
H:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(bn == 4) != 0 {
		goto I
	}
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bz
	c = bF
	d = bA
	ay = bB
	o = bC
	R = bD
	S = bE
	goto e
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = G
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
f:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	i = bM
	goto g
h:
	H = ay
	goto i
j:
	if H != 0 {
		ah = e
		ai = H
		aj = o
		ak = R
		al = S
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = base.B2i32(uint32(az) < uint32(int32(uint32(aA)>>2)*3))
	j = aA
	g = az
	goto k
l:
	if p != 0 {
		ad = e
		ae = p
		af = o
		y = j
		goto u
	}
	if j < 0 {
		L = e
		N = p
		O = o
		P = j
		Q = g
		goto c
	}
	if j != 0 {
		goto L
	}
	u = 8
M:
	if 1073741824 <= uint32(u) {
		L = e
		N = p
		O = o
		P = u
		Q = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	f = u << 2
	v = aB
	I = base.B2i32(aB == 0)
	k = u
	goto m
L:
	u = j << 1
	goto M
n:
	if I != 0 {
		T = I
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aC = bR - w
	aD = v + w
	J = (-12 - aD) & 3
	if uint32(aC) < uint32(J) {
		T = w
		goto b
	}
	if uint32(aC-J) < uint32(f) {
		T = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v+8))) = J + (f + w)
	q = J + (aD + 12)
	goto r
b:
	U = T
	goto o
p:
	m.StepsLeft = b - 1
	bT = Fn11599(m, e, f, 4)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		z = e
		A = c
		B = d
		C = f
		D = U
		E = k
		F = g
		G = 0
		goto a
	}
	aF = bT
	goto q
s:
	if f != 0 {
		goto N
	}
O:
	aG = c + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		goto P
	}
	aQ = e
	aR = f
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	aS = aQ
	aT = aR
	goto t
N:
	base.MemoryFill(m, q, int32(0), f)
	goto O
P:
	bW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	V = e
	W = f
	X = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(bW+X<<2)))
	if x != 0 {
		goto S
	}
	ab = V
	ac = W
T:
	aP = X + 1
	if aH != aP {
		V = ab
		W = ac
		X = aP
		goto R
	}
	aQ = ab
	aR = ac
	goto Q
S:
	if k == 0 {
		ao = V
		ap = c
		aq = d
		ar = W
		as = q
		at = k
		au = i
		av = g
		goto D
	}
	Y = 16
	aI = 73244475
	aJ = (x ^ int32(uint32(x)>>(uint(Y)%32))) * aI
	aK = (int32(uint32(aJ)>>(uint(Y)%32)) ^ aJ) * aI
	aL = int32(uint32(aK)>>(uint(Y)%32)) ^ aK
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aL & (k - 1)
	aM = q + Z<<2
	aa = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aa != 0 {
		goto V
	}
	aO = Z
W:
	*(*int32)(unsafe.Add(a, uint32(aM))) = x
	ab = aa
	ac = aO
	goto T
V:
	aN = Z + 1
	if aa != x {
		aL = aN
		goto U
	}
	aO = aN
	goto W
v:
	if y == 0 {
		bh = ad
		bi = c
		bj = d
		bk = ae
		bl = af
		bm = y
		bn = i
		bo = g
		goto H
	}
	ag = 16
	aU = 73244475
	aV = (d ^ int32(uint32(d)>>(uint(ag)%32))) * aU
	aW = (int32(uint32(aV)>>(uint(ag)%32)) ^ aV) * aU
	bY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aX = int32(uint32(aW)>>(uint(ag)%32)) ^ aW
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX & (y - 1)
	aZ = bY + aY<<2
	K = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if K != 0 {
		goto Y
	}
Z:
	if d != K {
		goto aa
	}
ab:
	m.StepsLeft = b
	return base.B2i32(d != K)
Y:
	if d != K {
		aX = aY + 1
		goto X
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	goto ab
x:
	a0 = 0
	b0 = m.G1
	if b0 == 2 {
		goto ac
	}
	a1 = a0
ad:
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	a2 = a0
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	am = a1
ah:
	cg = m.G1
	a3 = 0
	if base.B2i32(cg == a3)|base.B2i32(a2 == a3) != 0 {
		goto ai
	}
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
al:
	a5 = 1
	cu = m.G1
	if cu == a5 {
		z = ah
		A = c
		B = d
		C = ai
		D = aj
		E = ak
		F = al
		G = a5
		goto a
	}
	goto y
ac:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	a1 = b6
	goto ad
am:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + a4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = am
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + a4
	goto al
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	a2 = cd
	goto af
ag:
	cf = m.G0
	r = cf - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 83
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 25176602
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 25299150
	*(*int32)(unsafe.Add(a, uint32(r))) = 25343123
	am = r
	goto ah
ai:
	m.StepsLeft = b - 1
	ch = Fn12663(m, 28479184, 25402502, am)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto am
	}
	goto aj
ak:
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
	a6 = 0
	cx = m.G1
	if cx == 2 {
		goto an
	}
	a7 = a6
ao:
	cE = m.G1
	if cE == 2 {
		goto ap
	}
	a8 = a6
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	an = a7
as:
	cN = m.G1
	a9 = 0
	if base.B2i32(cN == a9)|base.B2i32(a8 == a9) != 0 {
		goto at
	}
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
aw:
	c1 = m.G1
	if c1 == 1 {
		z = L
		A = c
		B = d
		C = N
		D = O
		E = P
		F = Q
		G = 2
		goto a
	}
	goto B
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a7 = cD
	goto ao
ax:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + bb
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = an
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + bb
	goto aw
ap:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a8 = cK
	goto aq
ar:
	cM = *(*int32)(unsafe.Add(a, _consts[106]))
	an = cM
	goto as
at:
	ba = 1
	m.StepsLeft = b - 1
	cO = Fn12669(m, 25393623, 33, ba, an)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == ba {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn12516(m)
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
	bc = 0
	c4 = m.G1
	if c4 == 2 {
		goto ay
	}
	bd = bc
az:
	db = m.G1
	if db == 2 {
		goto aA
	}
	be = bc
aB:
	di = m.G1
	if di == 0 {
		goto aC
	}
	aw = bd
aD:
	dk = m.G1
	bf = 0
	if base.B2i32(dk == bf)|base.B2i32(be == bf) != 0 {
		goto aE
	}
aF:
	dn = m.G1
	if dn == 0 {
		goto aG
	}
aH:
	dy = m.G1
	if dy == 1 {
		z = ao
		A = ap
		B = aq
		C = ar
		D = as
		E = at
		F = av
		G = 3
		goto a
	}
	goto F
ay:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bd = da
	goto az
aI:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bg
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aw
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + bg
	goto aH
aA:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	be = dh
	goto aB
aC:
	dj = m.G0
	s = dj - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 65
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25177259
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25299150
	*(*int32)(unsafe.Add(a, uint32(s))) = 25343068
	aw = s
	goto aD
aE:
	m.StepsLeft = b - 1
	dl = Fn12663(m, 28479184, 25402502, aw)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aI
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn12516(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bp = 0
	dB = m.G1
	if dB == 2 {
		goto aJ
	}
	bq = bp
aK:
	dI = m.G1
	if dI == 2 {
		goto aL
	}
	br = bp
aM:
	dP = m.G1
	if dP == 0 {
		goto aN
	}
	ax = bq
aO:
	dR = m.G1
	bs = 0
	if base.B2i32(dR == bs)|base.B2i32(br == bs) != 0 {
		goto aP
	}
aQ:
	dU = m.G1
	if dU == 0 {
		goto aR
	}
aS:
	d5 = m.G1
	if d5 == 1 {
		z = bh
		A = bi
		B = bj
		C = bk
		D = bl
		E = bm
		F = bo
		G = 4
		goto a
	}
	goto J
aJ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bq = dH
	goto aK
aT:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bt
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ax
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bt
	goto aS
aL:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	br = dO
	goto aM
aN:
	dQ = m.G0
	t = dQ - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 65
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25177259
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25299150
	*(*int32)(unsafe.Add(a, uint32(t))) = 25343068
	ax = t
	goto aO
aP:
	m.StepsLeft = b - 1
	dS = Fn12663(m, 28479184, 25402502, ax)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn12516(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var c, U, w, ag, ah, ai, aj, ak, al, a5, a6, a7, a8, a9, ba, bb int32
	var r, bc, bd, o, V, be, bf, am, an, I, e, J, ao, i, ap, bg int32
	var K, aq, L, s, bh, ar, as, bi, bj, f, bk, at, bl, p, bm, x int32
	var bn, N, bo, au, av, O, W, P, aw, ax, ay, j, X, bp, bq, Q int32
	var br, bs, y, R, t, bt, bu, bv, bw, az, z, A, B, bx, aA, by int32
	var bz, C, Y, Z, bA, bB, q, d, k, l, bC, S, bD, bE, bF, aB int32
	var bG, bH, bI, aC, T, aa, ab, ac, ad, bJ, aD, bK, bL, bM, bN, bO int32
	var bP, bQ, aE, bR, bS, bT, bU, bV, bW, bX, aF, bY, bZ, u, ae, b0 int32
	var aG, b1, b2, b3, b4, b5, b6, b7, b8, aH, b9, ca, cb, cc, cd, ce int32
	var cf, aI, aJ, aK, aL, cg, aM, ch, ci, cj, ck, cl, cm, cn, aN, co int32
	var cp, cq, cr, cs, ct, cu, aO, cv, cw, v, af, cx, aP, cy, cz, cA int32
	var cB, cC, cD, cE, cF, aQ, cG, cH, cI, cJ, cK, cL, cM, D, E, F int32
	var G, H, cN, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	_, _, _ = bo, b1, cy
	n = 0
	aR = m.G1
	if aR == 2 {
		goto e
	}
	c = l0
	U = l1
	w = l2
	ag = n
	ah = n
	ai = n
	aj = n
	ak = n
	al = n
f:
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	r = n
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	am = ag
	an = ah
	I = ai
	e = aj
	J = al
j:
	ao = am
	i = an
	ap = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto l
	}
	L = ao
	s = ap
m:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(r == ar) != 0 {
		goto n
	}
	f = i
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	ay = L
	j = f
	X = s
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	Q = ay
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	z = Q
	A = e
	B = X
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
w:
	bz = m.G1
	if bz == 0 {
		q = z
		d = j
		k = A
		l = B
		goto a
	}
	C = z
	Y = A
	Z = B
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	q = C
	d = j
	k = Y
	l = Z
a:
	bC = m.G1
	if bC != 0 {
		goto A
	}
	S = d - J
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(r == 2) != 0 {
		goto C
	}
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	aa = S
	ab = d
	ac = k
	ad = l
F:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	aI = aa
	aJ = ab
	aK = ac
	aL = ad
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(r == 4) != 0 {
		goto K
	}
L:
	cM = m.G1
	if cM == 0 {
		goto M
	}
	m.StepsLeft = b
	return
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 36
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aW
	U = a4
	w = aX
	ag = aY
	ah = aZ
	ai = a0
	aj = a1
	ak = a2
	al = a3
	goto f
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = H
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = J
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 36
	m.StepsLeft = b
	return
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = bb
	goto h
i:
	bd = m.G0
	o = bd - 16
	m.G0 = o
	V = *(*int32)(unsafe.Add(a, uint32(c+204)))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(w)
	be = 10
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(be)
	bf = 23677
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	am = V
	an = V + 2
	I = o
	e = c + 176
	J = V - 1
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = base.B2i32(uint32(K) <= uint32(i))
	if uint32(K) <= uint32(i) {
		q = K
		d = i
		k = e
		l = aq
		goto a
	}
	L = K - i
	s = aq
	goto m
n:
	as = 1
	m.StepsLeft = b - 1
	bi = Fn12277(m, c, i, I, L, as)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == as {
		D = L
		E = i
		F = e
		G = s
		H = 0
		goto b
	}
	f = bi
	goto o
p:
	if f == 0 {
		goto N
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p == 125 {
		goto O
	}
	if w == p {
		q = p
		d = f
		k = e
		l = s
		goto a
	}
	bm = base.B2i32(p != 92)
	if p != 92 {
		O = p
		W = f
		P = bm
		goto d
	}
	x = f + 1
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bn) <= uint32(x) {
		O = 92
		W = f
		P = x
		goto d
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bo = base.B2i32(N < 0)
	if N < 0 {
		goto P
	}
	au = N
Q:
	if N < 0 {
		goto R
	}
	av = x
S:
	O = au
	W = av
	P = x
d:
	aw = W + 1
	ax = base.B2i32(O&255 != 10)
	if O&255 != 10 {
		ao = ax
		i = aw
		ap = P
		goto k
	}
	ay = ax
	j = aw
	X = P
	goto q
N:
	at = c + 176
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	q = at
	d = bl
	k = e
	l = s
	goto a
O:
	q = p
	d = f + 1
	k = e
	l = s
	goto a
P:
	au = 92
	goto Q
R:
	av = f
	goto S
r:
	bq = *(*int32)(unsafe.Add(a, uint32(c+212)))
	Q = bq
	goto s
t:
	if Q != 0 {
		C = Q
		Y = e
		Z = X
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+172)))
	y = j - bs
	R = c + 380
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	if t != 0 {
		goto T
	}
U:
	bv = *(*int32)(unsafe.Add(a, uint32(c+384)))
	if uint32(t) < uint32(bv) {
		goto V
	}
	z = c + 4
	A = y
	B = R
	goto u
T:
	bt = *(*int32)(unsafe.Add(a, uint32(c+388)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+t<<2-4)))
	if uint32(y) <= uint32(bu) {
		aa = t
		ab = j
		ac = y
		ad = R
		goto F
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c+380))) = t + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c+388)))
	az = bw + t<<2
	*(*int32)(unsafe.Add(a, uint32(az))) = y
	q = az
	d = j
	k = y
	l = R
	goto a
v:
	m.StepsLeft = b - 1
	Fn11694(m, z, B, A)
	a = m.M
	b = m.StepsLeft
	aA = 1
	by = m.G1
	if by == aA {
		D = z
		E = j
		F = A
		G = B
		H = aA
		goto b
	}
	goto w
y:
	bB = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if uint32(bB) < uint32(C) {
		aI = C
		aJ = j
		aK = Y
		aL = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c+212))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+208))) = C
	goto z
A:
	S = q
	goto B
C:
	m.StepsLeft = b - 1
	Fn11618(m, U, J, S)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		D = S
		E = d
		F = k
		G = l
		H = 2
		goto b
	}
	goto D
E:
	if w != 10 {
		T = d
		goto c
	}
	aB = d - 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bG != 13 {
		T = d
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if uint32(bH) <= uint32(d) {
		T = d
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bI == 10 {
		goto W
	}
	aC = d
X:
	T = aC
c:
	*(*int32)(unsafe.Add(a, uint32(c+204))) = T
	m.G0 = I + 16
	m.StepsLeft = b
	return
W:
	aC = aB
	goto X
G:
	aD = 0
	bK = m.G1
	if bK == 2 {
		goto Y
	}
	aE = aD
Z:
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	aF = aD
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	ae = aE
ad:
	b0 = m.G1
	aG = 0
	if base.B2i32(b0 == aG)|base.B2i32(aF == aG) != 0 {
		goto ae
	}
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
ah:
	ce = m.G1
	if ce == 1 {
		D = aa
		E = ab
		F = ac
		G = ad
		H = 3
		goto b
	}
	goto H
Y:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aE = bQ
	goto Z
ai:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aH
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aH
	goto ah
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aF = bX
	goto ab
ac:
	bZ = m.G0
	u = bZ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25282963
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25248171
	*(*int32)(unsafe.Add(a, uint32(u))) = 25303588
	ae = u
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn12663(m, 28479184, 25402502, ae)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn12516(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aM = 0
	ch = m.G1
	if ch == 2 {
		goto aj
	}
	aN = aM
ak:
	co = m.G1
	if co == 2 {
		goto al
	}
	aO = aM
am:
	cv = m.G1
	if cv == 0 {
		goto an
	}
	af = aN
ao:
	cx = m.G1
	aP = 0
	if base.B2i32(cx == aP)|base.B2i32(aO == aP) != 0 {
		goto ap
	}
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
as:
	cL = m.G1
	if cL == 1 {
		D = aI
		E = aJ
		F = aK
		G = aL
		H = 4
		goto b
	}
	goto L
aj:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aN = cn
	goto ak
at:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aQ
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = af
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aQ
	goto as
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aO = cu
	goto am
an:
	cw = m.G0
	v = cw - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 9156
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 25283259
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 25299136
	*(*int32)(unsafe.Add(a, uint32(v))) = 25283298
	af = v
	goto ao
ap:
	m.StepsLeft = b - 1
	cy = Fn12663(m, 28479184, 25402502, af)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto at
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn12516(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, k, e, ag, ah, ai, l, aj, ak, f, al, n, o, p, q int32
	var am, an, g, ao, r, s, t, u, ap, aq, h, ar, v, w, x, i int32
	var as, y, z, A, B, at, au, c, av, C, D, E, aw, F, G, H int32
	var I, ax, ay, j, az, J, K, L, d, aA, N, O, P, aB, Q, R int32
	var S, T, aC, aD, b, aE, U, V, W, aF, X, Y, Z, aG, aa, ab int32
	var ac, ad, aH, aI int32
	if uint32(l1) <= 999999 {
		if uint32(l1) <= 9999 {
			if uint32(l1) <= 99 {
				if uint32(l1) <= 9 {
					ae = l1 | 48
					*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
					return l0 + 1
				}
				af = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[107]))))
				*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(af)
				return l0 + 2
			}
			k = l1 & 65535
			e = base.I32_div_u_s(k, int32(100))
			if uint32(l1) <= 999 {
				ag = e | 48
				*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
				ah = base.I32_rem_u_s(k, int32(100))
				ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[107]))))
				*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(ai)
				return l0 + 3
			}
			l = 1
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(l)%32))+uint32(_consts[107]))))
			*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32((l1-e*100)&65535<<(uint(l)%32))+uint32(_consts[107]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ak)
			return l0 + 4
		}
		f = base.I32_div_u_s(l1, int32(10000))
		if uint32(l1) <= 99999 {
			al = f | 48
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
			n = base.I32_rem_u_s(l1, int32(10000))
			o = 100
			p = base.I32_div_u_s(n, o)
			q = 1
			am = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(q)%32))+uint32(_consts[107]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(am)
			an = int32(*(*uint16)(unsafe.Add(a, uint32((n-p*o)&65535<<(uint(q)%32))+uint32(_consts[107]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(an)
			return l0 + 5
		}
		g = 1
		ao = int32(*(*uint16)(unsafe.Add(a, uint32(f<<(uint(g)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ao)
		r = l1 - f*10000
		s = 65535
		t = 100
		u = base.I32_div_u_s(r&s, t)
		ap = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(g)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ap)
		aq = int32(*(*uint16)(unsafe.Add(a, uint32((r-u*t)&s<<(uint(g)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aq)
		return l0 + 6
	}
	if uint32(l1) <= 99999999 {
		h = base.I32_div_u_s(l1, int32(1000000))
		if uint32(l1) <= 9999999 {
			ar = h + 48
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
			v = base.I32_rem_u_s(l1, int32(1000000))
			w = 10000
			x = base.I32_div_u_s(v, w)
			i = 1
			as = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(i)%32))+uint32(_consts[107]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(as)
			y = v - x*w
			z = 65535
			A = 100
			B = base.I32_div_u_s(y&z, A)
			at = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(i)%32))+uint32(_consts[107]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(at)
			au = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(i)%32))+uint32(_consts[107]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(au)
			return l0 + 7
		}
		c = 1
		av = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(c)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(av)
		C = l1 - h*1000000
		D = 10000
		E = base.I32_div_u_s(C, D)
		aw = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(c)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aw)
		F = C - E*D
		G = 65535
		H = 100
		I = base.I32_div_u_s(F&G, H)
		ax = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(c)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ax)
		ay = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<(uint(c)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(ay)
		return l0 + 8
	}
	j = base.I32_div_u_s(l1, int32(100000000))
	if uint32(l1) <= 999999999 {
		az = j | 48
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(az)
		J = base.I32_rem_u_s(l1, int32(100000000))
		K = 1000000
		L = base.I32_div_u_s(J, K)
		d = 1
		aA = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(d)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(aA)
		N = J - L*K
		O = 10000
		P = base.I32_div_u_s(N, O)
		aB = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(d)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(aB)
		Q = N - P*O
		R = 65535
		S = 100
		T = base.I32_div_u_s(Q&R, S)
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(d)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aC)
		aD = int32(*(*uint16)(unsafe.Add(a, uint32((Q-T*S)&R<<(uint(d)%32))+uint32(_consts[107]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(aD)
		return l0 + 9
	}
	b = 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(b)%32))+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aE)
	U = l1 - j*100000000
	V = 1000000
	W = base.I32_div_u_s(U, V)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(b)%32))+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aF)
	X = U - W*V
	Y = 10000
	Z = base.I32_div_u_s(X, Y)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(b)%32))+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aG)
	aa = X - Z*Y
	ab = 65535
	ac = 100
	ad = base.I32_div_u_s(aa&ab, ac)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(b)%32))+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ad*ac)&ab<<(uint(b)%32))+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aI)
	return l0 + 10
}
