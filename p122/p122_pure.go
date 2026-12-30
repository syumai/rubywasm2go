package p122

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p112"
	"math"
	"unsafe"
)

func Fn53(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a2, a3, a4, a5, a6, k, a7, a8, a9, ba, bb, bc, bd, az, c int32
	var e, J, f, g, h, be, bf, bg, bh, bi, bj, bk, l, bl, K, bm int32
	var aA, L, bn, N, p, bo, aB, bp, O, af, ag, bq, aC, br, bs, aD int32
	var bt, bu, P, ah, ai, aj, bv, ak, bw, bx, by, bz, bA, al, bB, bC int32
	var bD, d, aE, z, bE, bF, bG, bH, bI, bJ, bK, A, bL, B, bM, Q int32
	var R, S, bN, aF, bO, aG, bP, bQ, bR, aH, q, bS, bT, T, aI, bU int32
	var aJ, bV, bW, bX, aK, bY, U, V, bZ, aL, b0, b1, b2, W, X, b3 int32
	var b4, b5, Y, Z, aa, b6, b7, b8, b9, ca, cb, am, cc, cd, ce, ab int32
	var aM, cf, aN, cg, aO, aP, j, aQ, i, n, aR, ch, ac, aS, ci, cj int32
	var aT, aU, ck, cl, ad, C, cm, cn, co, an, cp, ao, ap, aq, ar, as int32
	var cq, cr, cs, aV, at, ae, au, av, aw, ax, ct, D, E, F, G, H int32
	var I, cu, cv, cw, aW, aX, aY, aZ, a0, a1, cx, cy, ay, cz, cA, cB int32
	var r, s, t, u, v, w, x, cC, cD, cE, cF, cG, cH, o, cI, cJ int32
	var cK int32
	y = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	az = l0
	c = l1
	e = l2
	J = y
	f = y
	g = y
	h = y
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	l = y
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	K = base.B2i32(e == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	N = K
	p = J
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	ag = N
q:
	bq = m.G1
	aC = 0
	if base.B2i32(bq == aC)|base.B2i32(l == aC) != 0 {
		goto r
	}
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	aD = ag
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	ai = aD
	aj = p
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aN = ai
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	aO = aj
	aP = f
	j = g
A:
	aQ = aN
	i = aO
	n = aP
	aR = h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = m.G1
	if ch == 0 {
		goto C
	}
	ad = aQ
	C = aR
D:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	an = ad
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	ao = an
	ap = i
	aq = n
	ar = j
	as = C
H:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	aV = c
J:
	at = ao
	ae = aV
	au = ap
	av = aq
	aw = ar
	ax = as
f:
	ct = m.G1
	if ct == 0 {
		goto K
	}
	D = at
	E = ae
	F = au
	G = av
	H = aw
	I = ax
d:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 4) != 0 {
		goto L
	}
M:
	cw = m.G1
	if cw == 0 {
		goto N
	}
	aW = D
	aX = E
	aY = F
	aZ = G
	a0 = H
	a1 = I
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	ay = aW
Q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 5) != 0 {
		goto R
	}
S:
	cB = m.G1
	if cB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = a7
	c = bd
	e = a8
	J = a9
	f = ba
	g = bb
	h = bc
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = x
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = bk
	goto k
l:
	K = az
	goto m
n:
	if K != 0 {
		D = K
		E = c
		F = J
		G = f
		H = g
		I = h
		goto d
	}
	aA = e & 3
	if aA != 0 {
		D = aA
		E = c
		F = J
		G = f
		H = g
		I = h
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = base.B2i32(L&31 != 7)
	if L&31 != 7 {
		D = bn
		E = c
		F = L
		G = f
		H = g
		I = h
		goto d
	}
	N = base.B2i32(c == 0)
	p = L
	goto o
p:
	if N != 0 {
		af = N
		goto g
	}
	aB = c & 3
	if aB != 0 {
		af = aB
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bp&31 - 7
	switch O {
	case 0:
		ao = O
		ap = p
		aq = f
		ar = g
		as = h
		goto H
	case 1:
		aD = O
		goto u
	default:
		af = O
	}
g:
	ag = af
	goto q
r:
	m.StepsLeft = b - 1
	Fn3996(m, c, 8)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		r = ag
		s = c
		t = p
		u = f
		v = g
		w = h
		x = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if p&8192 != 0 {
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = bu
V:
	ah = P & 1
	if ah != 0 {
		aW = ah
		aX = c
		aY = P
		aZ = f
		a0 = g
		a1 = h
		goto O
	}
	ai = ah
	aj = P
	goto w
U:
	P = int32(uint32(p) >> 15)
	goto V
x:
	ak = 0
	bw = m.G1
	if bw == 2 {
		goto W
	}
	d = c
	aE = ak
	z = ak
X:
	bE = m.G1
	if bE == 2 {
		goto Y
	}
	A = ak
Z:
	bL = m.G1
	if bL != 0 {
		goto aa
	}
	B = base.B2i32(d == 0)
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
	R = B
	S = z
ad:
	bN = m.G1
	if S != 0 {
		goto ae
	}
	aF = 1
af:
	if aF != 0 {
		goto ag
	}
	q = R
ah:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto ai
	}
	T = base.B2i32(uint32(q) < 33554432)
aj:
	if T != 0 {
		goto ak
	}
	aI = 1
al:
	if aI != 0 {
		goto am
	}
an:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
	U = q
	V = T
ap:
	bZ = m.G1
	if V != 0 {
		goto aq
	}
	aL = 1
ar:
	if aL != 0 {
		goto as
	}
at:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	W = U
	X = V
e:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(A == 3) != 0 {
		goto av
	}
aw:
	b5 = m.G1
	if b5 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = 1
	cf = m.G1
	if cf == aM {
		r = ai
		s = c
		t = aj
		u = f
		v = g
		w = h
		x = aM
		goto a
	}
	aN = ab
	goto y
W:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d = bB
	aE = bC
	z = bD
	goto X
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	ab = 0
	goto b
Y:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	A = bK
	goto Z
aa:
	B = aE
	goto ab
ac:
	if B != 0 {
		W = B
		X = z
		goto e
	}
	if d&3 != 0 {
		W = B
		X = z
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&2048 != 0 {
		W = Q
		X = z
		goto e
	}
	R = Q
	S = base.B2i32(Q&16415 != 16389)
	goto ad
ae:
	aF = bN
	goto af
ag:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(A == aG) != 0 {
		goto ay
	}
az:
	bQ = m.G1
	if bQ != 0 {
		goto aA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = bR
aB:
	q = aH
	goto ah
ay:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		Y = R
		Z = S
		aa = 0
		goto c
	}
	goto az
aA:
	aH = R
	goto aB
ai:
	T = S
	goto aj
ak:
	aI = bS
	goto al
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(A == 1) != 0 {
		goto aC
	}
aD:
	bW = m.G1
	if bW == 0 {
		goto aE
	}
	goto an
aC:
	m.StepsLeft = b - 1
	Fn4734(m, d, 2624, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bV = m.G1
	if bV == aJ {
		Y = q
		Z = T
		aa = aJ
		goto c
	}
	goto aD
aE:
	ab = d
	goto b
ao:
	if q&32768 != 0 {
		aK = d + 16
		m.StepsLeft = b - 1
		Fn7459(m, aK)
		a = m.M
		b = m.StepsLeft
		bY = *(*int32)(unsafe.Add(a, uint32(d)))
		U = aK
		V = base.B2i32(bY&-33521664 != 32768)
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q & 16809983
	ab = d
	goto b
aq:
	aL = bZ
	goto ar
as:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto aF
	}
aG:
	goto at
aF:
	m.StepsLeft = b - 1
	Fn7491(m, U)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		Y = U
		Z = V
		aa = 2
		goto c
	}
	goto aG
au:
	ab = d
	goto b
av:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		Y = W
		Z = X
		aa = 3
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aO = 0
	aP = 4
	j = e + 12
	goto A
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&8192 == 0 {
		goto aH
	}
	if uint32(int32(uint32(ac)>>15)&127) <= uint32(i) {
		at = j
		ae = c
		au = i
		av = n
		aw = j
		ax = ac
		goto f
	}
	aT = j
aI:
	aU = aT + n
	ck = *(*int32)(unsafe.Add(a, uint32(aU-4)))
	cl = *(*int32)(unsafe.Add(a, uint32(aU)))
	ad = cl
	C = ck
	goto D
aH:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	ci = base.B2i32(aS <= i)
	if aS <= i {
		at = ci
		ae = c
		au = i
		av = n
		aw = j
		ax = ac
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = cj
	goto aI
E:
	m.StepsLeft = b - 1
	cn = Fn4775(m, c, C, ad)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = ad
		s = c
		t = i
		u = n
		v = j
		w = C
		x = 2
		goto a
	}
	an = cn
	goto F
G:
	aQ = an
	i = i + 2
	n = n + 8
	aR = C
	goto B
I:
	m.StepsLeft = b - 1
	cr = Fn3125(m, c, e)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		r = ao
		s = c
		t = ap
		u = aq
		v = ar
		w = as
		x = 3
		goto a
	}
	aV = cr
	goto J
K:
	m.StepsLeft = b
	return ae
L:
	m.StepsLeft = b - 1
	Fn3996(m, e, 7)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		r = D
		s = E
		t = F
		u = G
		v = H
		w = I
		x = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = cy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ay, 16800443, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		r = ay
		s = aX
		t = aY
		u = aZ
		v = a0
		w = a1
		x = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a1, a2, a3, a4, a5, c, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, i, v, ao, H, I, J, K, L, N, O, P, Q int32
	var R, bj, bk, bl, bm, bn, bo, bp, w, bq, br, x, bs, ap, aq, bt int32
	var bu, bv, bw, bx, ar, by, bz, y, as, bA, bB, bC, bD, bE, bF, bG int32
	var at, bH, bI, S, bJ, au, bK, bL, av, bM, bN, bO, bP, bQ, bR, bS int32
	var aw, bT, bU, bV, ax, bW, o, bX, ay, az, aA, T, p, bY, aB, aC int32
	var aD, q, z, A, aE, U, g, r, aF, aG, aH, bZ, b0, B, aI, aJ int32
	var aK, b1, b2, C, D, h, f, j, b3, b4, E, aL, aM, s, V, b5 int32
	var aN, b6, b7, b8, b9, ca, aO, cb, cc, F, aP, cd, ce, cf, cg, ch int32
	var ci, cj, aQ, ck, cl, G, cm, aR, W, cn, co, k, cp, aS, cq, aT int32
	var cr, cs, ct, cu, cv, cw, aU, cx, cy, cz, aV, aW, cA, X, cB, t int32
	var aX, cC, aY, Y, cD, cE, cF, cG, cH, aZ, a0, u, l, n, cI, cJ int32
	var cK, cL, Z, aa, cM, cN, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, cO, cP, cQ, cR, cS, cT, d, cU, cV, cW int32
	_ = cJ
	e = 0
	a1 = m.G1
	if a1 == 2 {
		goto f
	}
	i = l0
	v = l1
	ao = e
	H = e
	I = e
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	R = e
g:
	bj = m.G1
	if bj == 2 {
		goto h
	}
	w = e
i:
	bq = m.G1
	if bq == 0 {
		goto j
	}
	x = ao
k:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(w == ap) != 0 {
		goto l
	}
	o = K
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	aA = x
	T = H
	p = L
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	aC = T
	aD = I
	q = N
	z = Q
	A = R
q:
	aE = i
	U = aA
	g = aC
	r = aD
	aF = J
	aG = O
	aH = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	C = aE
	D = U
	h = aF
	f = aG
	j = aH
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	s = C
	V = D
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(w == 1) != 0 {
		goto w
	}
	X = V
x:
	cB = m.G1
	if cB == 0 {
		u = s
		l = X
		n = f
		goto a
	}
	t = s
	aX = X
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	aZ = aX
	a0 = f
A:
	u = t
	l = aZ
	n = a0
a:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
b:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 52
	a5 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = a6
	v = bi
	ao = a7
	H = a8
	I = a9
	J = ba
	K = bb
	L = bc
	N = bd
	O = be
	P = bf
	Q = bh
	R = bg
	goto g
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = an
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 52
	m.StepsLeft = b
	return 0
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	w = bp
	goto i
j:
	br = *(*int32)(unsafe.Add(a, uint32(i)+288))
	x = br
	goto k
l:
	aq = 0
	bt = m.G1
	if bt == 2 {
		goto F
	}
	y = x
	as = aq
G:
	bA = m.G1
	if bA == 2 {
		goto H
	}
	at = aq
I:
	bH = m.G1
	if bH == 0 {
		goto J
	}
	S = as
K:
	bJ = m.G1
	au = 0
	if base.B2i32(bJ == au)|base.B2i32(at == au) != 0 {
		goto L
	}
	av = y
M:
	bM = m.G1
	if bM == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bW = m.G1
	if bW == 1 {
		ab = i
		ac = x
		ad = H
		ae = I
		af = J
		ag = K
		ah = L
		ai = N
		aj = O
		ak = P
		al = Q
		am = R
		an = 0
		goto c
	}
	o = ax
	goto m
F:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	y = by
	as = bz
	goto G
O:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = y
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = S
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	ax = 0
	goto d
H:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	at = bG
	goto I
J:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bI
	goto K
L:
	m.StepsLeft = b - 1
	bK = Fn3063(m, S, y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto O
	}
	av = bK
	goto M
N:
	ax = av
	goto d
n:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+24))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = az
	T = base.B2i32(uint32(az) < 2)
	p = ay
	goto o
p:
	if T != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = 1
	aD = 40
	q = aB
	z = base.B2i32(v == 10)
	A = aB + 8
	goto q
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = r + b0
	aI = U - 1
	if aI != g {
		goto P
	}
	aJ = A
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(B-16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B-24)))
	C = B
	D = base.B2i32(b2 != 1)
	h = aK - b1
	f = aI
	j = aK
	goto t
P:
	aJ = B
	goto Q
u:
	if D != 0 {
		t = C
		aX = D
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C-20)))
	E = h - base.B2i32(b4 == 1)
	aL = base.B2i32(1073741823 < uint32(E))
	if aL != 0 {
		s = E
		V = aL
		goto v
	}
	aM = 1
	u = E
	l = E<<(uint(aM)%32) | aM
	n = f
	goto a
w:
	aN = 0
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	F = s
	aP = aN
S:
	cd = m.G1
	if cd == 2 {
		goto T
	}
	aQ = aN
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	G = aP
W:
	cm = m.G1
	aR = 0
	if base.B2i32(cm == aR)|base.B2i32(aQ == aR) != 0 {
		goto X
	}
	k = G
Y:
	cp = m.G1
	if cp == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = 1
	cA = m.G1
	if cA == aW {
		ab = s
		ac = V
		ad = g
		ae = r
		af = h
		ag = o
		ah = p
		ai = q
		aj = f
		ak = j
		al = z
		am = A
		an = aW
		goto c
	}
	X = aV
	goto x
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	cc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	F = cb
	aP = cc
	goto S
aa:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = F
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = G
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	aV = 0
	goto e
T:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aQ = cj
	goto U
V:
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	G = cl
	goto W
X:
	W = 1
	m.StepsLeft = b - 1
	cn = Fn3252(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == W {
		goto aa
	}
	k = cn
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS&16384 != 0 {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = F
	aT = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aT
	aV = k
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(k))) = aS&-16744449 | 32768
	aT = F
	goto ac
z:
	if z == 0 {
		goto ad
	}
	Y = f
ae:
	if h&1 != 0 {
		goto af
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t-20)))
	if cF != 2 {
		goto b
	}
	if uint32(h) < 2 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+j<<2-8)))
	aZ = cH
	a0 = Y
	goto A
ad:
	aY = base.B2i32(g == f)
	if g == f {
		u = t
		l = v
		n = aY
		goto a
	}
	Y = aY
	goto ae
af:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+j<<2-4)))
	u = t
	l = cE
	n = Y
	goto a
B:
	m.StepsLeft = b - 1
	cJ = Fn3077(m, o, l)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ab = u
		ac = l
		ad = g
		ae = r
		af = h
		ag = o
		ah = p
		ai = q
		aj = n
		ak = j
		al = z
		am = A
		an = 2
		goto c
	}
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = g + 1
	cM = base.B2i32(uint32(aa) < uint32(Z))
	if uint32(aa) < uint32(Z) {
		aE = cM
		U = Z
		g = aa
		r = r + 16
		aF = h
		aG = n
		aH = j
		goto r
	}
	goto b
E:
	m.StepsLeft = b
	return o
}
func Fn413(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ag, ah, ai, aj, ak, j, al, am, an, ao, ap, f, C, D, N int32
	var v, aq, ar, as, at, au, av, aw, h, ax, ay, O, d, az, P, aA int32
	var aB, g, aC, E, aD, k, Q, w, aE, aF, R, S, F, x, G, aG int32
	var H, aH, aI, T, U, l, e, aJ, aK, I, aL, V, c, J, aM, aN int32
	var W, X, Y, Z, aO, aa, aP, aQ, y, z, aR, ab, aS, aT, K, aU int32
	var ac, A, n, aV, B, aW, ad, aX, aY, L, aZ, a0, ae, a1, a2, af int32
	var o, a3, p, q, r, s, t, a4, a5, a6, a7, a8, a9, u, ba, bb int32
	var bc int32
	i = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	f = l0
	C = i
	D = i
	N = i
	v = i
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	h = i
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	d = N
k:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	g = D
m:
	aC = m.G1
	if aC != 0 {
		goto n
	}
	E = base.B2i32(g&1 == 0)
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	x = E
	G = v
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	T = g
s:
	U = x
	l = G
	e = T
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	I = U
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	c = f
	J = I
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	y = J
	z = l
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	K = y
B:
	aU = m.G1
	if K != 0 {
		goto C
	}
	ac = 1
D:
	if ac == 0 {
		o = e
		goto b
	}
	A = K
	n = z
c:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	B = A
F:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	L = c
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
J:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	af = e
L:
	o = af
b:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = al
	C = am
	D = ap
	N = an
	v = ao
	goto g
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = b
	return 0
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	h = aw
	goto i
j:
	ay = m.G0
	O = ay + -64
	m.G0 = O
	d = O
	goto k
l:
	m.StepsLeft = b - 1
	aA = Fn412(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = f
		q = C
		r = D
		s = v
		t = 0
		goto a
	}
	g = aA
	goto m
n:
	E = C
	goto o
p:
	if E != 0 {
		F = v
		goto d
	}
	k = g >> 1
	Q = 0
	w = base.B2i32(Q <= k)
	if w == Q {
		goto N
	}
	aF = base.B2i32(1073740 < uint32(k))
	if 1073740 < uint32(k) {
		F = w
		goto d
	}
	R = aF
O:
	S = 1
	U = R
	l = w
	e = int32(uint32(g)>>(uint(S)%32))*2000 | S
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2001
	x = d + 48
	G = F
	goto q
N:
	aE = base.B2i32(4293893555 < uint32(k))
	if 4293893555 < uint32(k) {
		R = aE
		goto O
	}
	F = w
	goto d
r:
	H = 1
	m.StepsLeft = b - 1
	aH = Fn8625(m, g, 42, H, x)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == H {
		p = f
		q = x
		r = g
		s = G
		t = H
		goto a
	}
	T = aH
	goto s
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	I = base.B2i32(aK&128 == 0)
	goto v
w:
	if I != 0 {
		o = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = V
	J = base.B2i32(V == 0)
	goto x
y:
	if J != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aN & 31
P:
	Z = Y - 10
	switch Z {
	case 0:
		A = Z
		n = l
		goto c
	default:
	case 5:
		goto Q
	case 11:
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	y = aQ
	z = d + 32
	goto z
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = base.B2i32(aa != 1)
	if aa != 1 {
		A = aP
		n = l
		goto c
	}
	o = e
	goto b
R:
	aO = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		A = aO
		n = l
		goto c
	}
	o = e
	goto b
e:
	W = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(W)%32)&43 != 0 {
		goto T
	}
	X = 0
U:
	if X != 0 {
		goto S
	}
	Y = c&1 | 20
	goto P
T:
	X = base.B2i32(uint32(W) <= 5)
	goto U
A:
	ab = 1
	m.StepsLeft = b - 1
	aS = Fn8625(m, c, y, ab, z)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == ab {
		p = c
		q = y
		r = e
		s = z
		t = 2
		goto a
	}
	K = aS
	goto B
C:
	ac = aU
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2000001
	B = d + 16
	goto F
G:
	ad = 1
	m.StepsLeft = b - 1
	aX = Fn8625(m, c, 47, ad, B)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == ad {
		p = c
		q = B
		r = e
		s = n
		t = 3
		goto a
	}
	L = aX
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	goto J
K:
	ae = 1
	m.StepsLeft = b - 1
	a1 = Fn8625(m, e, 43, ae, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == ae {
		p = L
		q = B
		r = e
		s = n
		t = 4
		goto a
	}
	af = a1
	goto L
M:
	m.G0 = d - -64
	m.StepsLeft = b
	return o
}
func Fn586(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, aN, aO, aP, aQ, v, aR, aS, aT, aU, aV, j, L, ad, ae int32
	var w, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4, af, A, c, a5, ag int32
	var ah, d, a6, a7, B, a8, ai, N, a9, ba, bb, bc, bd, O, be, bf int32
	var bg, e, P, aj, bh, bi, bj, bk, bl, bm, bn, Q, bo, ak, R, k int32
	var bp, bq, br, al, am, bs, an, bt, bu, S, bv, T, bw, bx, ao, by int32
	var ap, C, bz, aq, ar, bA, bB, bC, bD, bE, bF, U, bG, bH, bI, as int32
	var bJ, D, bK, at, bL, au, bM, bN, l, av, aw, ax, V, W, bO, bP int32
	var E, bQ, ay, bR, bS, h, az, f, bT, bU, F, bV, bW, bX, bY, bZ int32
	var b0, aA, b1, b2, G, X, b3, b4, b5, b6, b7, b8, b9, ca, aB, cb int32
	var cc, aC, cd, ce, cf, cg, ch, ci, cj, aD, ck, cl, cm, aE, cn, i int32
	var co, n, cp, cq, cr, x, Y, aF, o, aG, H, I, Z, cs, ct, cu int32
	var aH, y, aa, cv, aI, cw, J, K, ab, cx, cy, cz, cA, aJ, aK, aL int32
	var cB, cC, ac, cD, cE, cF, p, q, r, s, t, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	u = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	j = l0
	L = u
	ad = u
	ae = u
	w = u
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	g = u
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	A = ad
	c = ae
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	ag = A
o:
	ah = L
	d = ag
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	B = ah
r:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(g == ai) != 0 {
		goto s
	}
	D = B
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	aw = D
	ax = d
v:
	V = aw
	W = ax
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	E = j
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	h = E
	az = V
	f = W
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	F = az
E:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	i = F
G:
	co = m.G1
	if co != 0 {
		goto H
	}
	n = base.B2i32(i == 0)
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	H = h
	I = i
	Z = n
K:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	cu = m.G1
	if cu == 0 {
		goto N
	}
	aH = H
	y = I
	aa = Z
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	J = aH
	K = y
	ab = aa
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
S:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	aJ = J
	aK = K
	aL = ab
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	ac = aJ
Y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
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
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = aR
	L = aV
	ad = aS
	ae = aT
	w = aU
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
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
	g = a2
	goto k
l:
	a4 = m.G0
	af = a4 - 32
	m.G0 = af
	A = base.B2i32(j == 2)
	c = af
	goto m
n:
	if A != 0 {
		V = L
		W = A
		goto w
	}
	ag = j
	goto o
q:
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	B = a7
	goto r
s:
	N = 0
	a9 = m.G1
	if a9 == 2 {
		goto ac
	}
	e = d
	P = B
	aj = N
ad:
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	Q = N
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	R = N
	k = aj
ah:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto ai
	}
	if R != 0 {
		C = k
		goto c
	}
	if e&3 != 0 {
		C = k
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	al = base.B2i32(br&30 != 2)
aj:
	if al != 0 {
		goto ak
	}
	am = 1
al:
	if am != 0 {
		goto am
	}
	T = e
an:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(Q == 1) != 0 {
		goto ao
	}
	ap = k
ap:
	C = ap
c:
	bz = m.G1
	if bz == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		p = j
		q = B
		r = d
		s = w
		t = 0
		goto a
	}
	D = as
	goto t
ac:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = be
	P = bf
	aj = bg
	goto ad
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	as = 0
	goto d
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Q = bn
	goto af
ag:
	ak = 0
	R = base.B2i32(e == ak)
	k = ak
	goto ah
ai:
	al = R
	goto aj
ak:
	am = bp
	goto al
am:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(Q == an) != 0 {
		goto ar
	}
	S = e
as:
	bv = m.G1
	if bv|S == 0 {
		C = k
		goto c
	}
	T = S
	goto an
ar:
	m.StepsLeft = b - 1
	bt = Fn8478(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aq = e
		ar = 0
		goto e
	}
	S = bt
	goto as
ao:
	m.StepsLeft = b - 1
	bx = Fn8508(m, T, P)
	a = m.M
	b = m.StepsLeft
	ao = 1
	by = m.G1
	if by == ao {
		aq = T
		ar = ao
		goto e
	}
	ap = bx
	goto ap
aq:
	as = C
	goto d
u:
	if D != 0 {
		h = j
		az = D
		f = d
		goto C
	}
	at = 2
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == bL {
		l = at
		goto f
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	if au == 0 {
		l = at
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+52)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+au<<2-4)))
	l = bN
f:
	av = base.B2i32(l != 2)
	if l != 2 {
		ah = av
		d = l
		goto p
	}
	aw = av
	ax = l
	goto v
x:
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	E = bP
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16780983, 0)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bR = m.G1
	if bR == ay {
		p = E
		q = V
		r = W
		s = w
		t = ay
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	F = bU
	goto E
F:
	bW = m.G1
	if bW == 2 {
		goto at
	}
	G = f
	X = F
au:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto av
	}
	aB = 0
aw:
	if base.B2i32(b3 == 0)|base.B2i32(aB == 0) != 0 {
		goto ax
	}
	aC = G
ay:
	cd = m.G1
	if cd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cn = m.G1
	if cn == 1 {
		p = h
		q = F
		r = f
		s = w
		t = 2
		goto a
	}
	i = aE
	goto G
at:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	G = b1
	X = b2
	goto au
aA:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aE = 0
	goto g
av:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aB = ca
	goto aw
ax:
	m.StepsLeft = b - 1
	cb = Fn8485(m, G, X, 2)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto aA
	}
	aC = cb
	goto ay
az:
	aE = aC
	goto g
H:
	n = w
	goto I
J:
	if n != 0 {
		o = n
		goto b
	}
	if i&3 != 0 {
		o = n
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq&31 != 12 {
		o = n
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = cr & -2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17213192 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if Y != 0 {
		x = Y
		goto aB
	}
	o = Y
b:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	if h == f {
		J = h
		K = aG
		ab = o
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	H = c + 16
	I = aG
	Z = o
	goto K
aC:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aF != 0 {
		aH = h
		y = aF
		aa = x
		goto O
	}
	o = x
	goto b
L:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16779874, H)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		p = H
		q = I
		r = f
		s = Z
		t = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	cw = base.B2i32(aI != 3)
	if aI != 3 {
		aJ = cw
		aK = y
		aL = aa
		goto W
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return y
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16779923, c)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		p = J
		q = K
		r = f
		s = ab
		t = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cC = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = cC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16843882, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		p = ac
		q = aK
		r = f
		s = aL
		t = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var B, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, k, g, l, n, b, o, O, P, aK, aL, aM, aN, aO, aP, aQ int32
	var C, aR, aS, Q, aT, p, h, aU, D, R, S, T, q, aV, aW, aX int32
	var E, aY, aZ, a0, F, G, H, a1, r, s, I, i, a2, U, V, a3 int32
	var a4, a5, a6, a7, t, a8, a9, ba, bb, u, J, K, W, bc, bd, be int32
	var bf, bg, bh, bi, X, bj, bk, L, bl, Y, bm, bn, Z, bo, bp, bq int32
	var br, bs, bt, bu, v, bv, bw, bx, aa, by, w, bz, bA, bB, x, y int32
	var bC, N, bD, bE, ab, bF, bG, bH, ac, z, ad, ae, af, ag, bI, bJ int32
	var bK, ah, ai, aj, ak, al, j, A, am, an, bL, ao, bM, bN, bO, ap int32
	var aq, ar, bP, bQ, bR, as, at, au, av, bS, bT, bU, bV, bW, bX, e int32
	var bY, bZ, b0 int32
	var b1, b2 int64
	B = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	k = l1
	g = l2
	l = l3
	n = l4
	b = l5
	o = l6
	O = B
	P = B
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	C = B
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	p = O
	h = P
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	r = k
	s = l
	I = n
	i = o
l:
	a2 = m.G1
	U = 0
	if base.B2i32(a2 == U)|base.B2i32(C == U) != 0 {
		goto m
	}
	w = I
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	x = r
	y = g
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(C == 1) != 0 {
		goto q
	}
	ab = x
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	ac = c
	z = ab
	ad = y
	ae = s
	af = w
	ag = i
t:
	bI = m.G1
	if bI != 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ah = bJ
	ai = bK
v:
	aj = ac
	ak = ad
	al = ae
	j = af
	A = ag
	am = ah
	an = ai
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
a:
	bR = m.G1
	if bR == 0 {
		goto y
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
	k = aJ
	g = aC
	l = aD
	n = aE
	b = aF
	o = aG
	O = aH
	P = aI
	goto f
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = av
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = h
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 36
	m.StepsLeft = f
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	C = aQ
	goto h
i:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	p = base.B2i32(aT&4 == 0)
	h = Q
	goto j
k:
	if p == 0 {
		goto z
	}
	D = l
A:
	R = 0
	if k != 0 {
		ac = R
		z = k
		ad = g
		ae = D
		af = n
		ag = o
		goto t
	}
	S = 0
	aj = R
	ak = g
	al = D
	j = n
	A = o
	am = S
	an = S
	goto w
B:
	T = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != aV {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != aW {
		F = 0
		G = q
		H = T
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E + a0
	F = aX
	G = E
	H = aZ
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	r = a1
	s = F
	I = G
	i = H
	goto l
z:
	if l != 0 {
		goto B
	}
	D = 42
	goto A
C:
	F = 0
	G = q
	H = T
	goto c
m:
	V = 0
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	u = 16790301
	J = 23
	K = r
	W = V
E:
	bc = m.G1
	if bc == 2 {
		goto F
	}
	X = V
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	L = W
I:
	bl = m.G1
	Y = 0
	if base.B2i32(bl == Y)|base.B2i32(X == Y) != 0 {
		goto J
	}
	Z = u
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		as = r
		at = g
		au = I
		av = 0
		goto b
	}
	w = aa
	goto n
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = a8
	J = a9
	K = ba
	W = bb
	goto E
M:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	aa = 0
	goto d
F:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	X = bi
	goto G
H:
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	L = bk
	goto I
J:
	m.StepsLeft = f - 1
	bm = Fn7527(m, L, u, J, K)
	a = m.M
	f = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto M
	}
	Z = bm
	goto K
L:
	aa = Z
	goto d
o:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bA
	y = bB
	goto p
q:
	N = 1
	m.StepsLeft = f - 1
	bD = Fn8625(m, x, y, N, h)
	a = m.M
	f = m.StepsLeft
	bE = m.G1
	if bE == N {
		as = x
		at = y
		au = w
		av = N
		goto b
	}
	ab = bD
	goto r
s:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	bH = bG | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(bH)
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	goto a
u:
	ah = p
	ai = z
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	if j == 0 {
		goto N
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ap = bN
	aq = bM
	ar = bO
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	b1 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b2
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP&32767 | bQ<<15
	goto a
N:
	ao = 0
	ap = aj
	aq = ao
	ar = ao
	goto O
y:
	m.G0 = h + 16
	m.StepsLeft = f
	return b
}
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aU, aV, aW, aX, aY, q, aZ, a0, a1, a2, a3, ad, K, d, x int32
	var g, a4, a5, a6, a7, a8, a9, ba, e, bb, bc, y, z, A, bd, ae int32
	var L, be, bf, bg, bh, bi, af, bj, bk, B, ag, bl, bm, bn, bo, bp int32
	var bq, br, ah, bs, ai, h, aj, bt, bu, bv, ak, bw, bx, N, by, al int32
	var bz, bA, bB, bC, bD, bE, bF, am, bG, bH, bI, an, bJ, ao, bK, C int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, D, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, ap, aq, b2, b3, ar, b4, b5, b6, b7, b8, b9, as, ca, cb int32
	var cc, cd, ce, at, au, cf, av, r, cg, ch, f, ci, cj, ck, c, cl int32
	var cm, cn, co, cp, cq, O, cr, cs, ct, P, Q, R, cu, cv, cw, cx int32
	var cy, cz, cA, cB, aw, cC, cD, ax, cE, cF, cG, cH, cI, cJ, cK, S int32
	var cL, cM, cN, ay, cO, i, cP, T, cQ, cR, cS, cT, cU, U, cV, cW int32
	var cX, s, az, aA, cY, cZ, c0, c1, c2, c3, c4, V, c5, c6, c7, c8 int32
	var E, F, W, c9, aB, da, db, t, dc, dd, de, aC, aD, df, dg, aE int32
	var dh, di, aF, aG, dj, dk, dl, dm, dn, do, X, dp, dq, dr, aH, ds int32
	var G, dt, du, dv, dw, dx, H, dy, dz, Y, dA, dB, dC, dD, dE, Z int32
	var dF, dG, dH, u, aI, aJ, dI, dJ, dK, dL, dM, dN, dO, aK, dP, aL int32
	var dQ, I, J, dR, aM, aa, dS, dT, j, dU, ab, aN, dV, aO, aP, dW int32
	var dX, dY, dZ, d0, d1, ac, d2, d3, d4, aQ, d5, aR, aS, aT, d6, k int32
	var l, n, o, p, d7, d8, d9, ea, eb, ec, v, ed, ee, ef int32
	_, _ = dg, du
	w = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	ad = l0
	K = l1
	d = l2
	x = w
	g = w
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	e = w
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	z = ad
	A = K
n:
	bd = m.G1
	ae = 0
	if base.B2i32(bd == ae)|base.B2i32(e == ae) != 0 {
		goto o
	}
	ao = A
p:
	bK = m.G1
	if bK != 0 {
		goto q
	}
	C = base.B2i32(d&1 == 0)
r:
	bL = m.G1
	if C|bL != 0 {
		goto s
	}
	r = d >> 1
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	f = x
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	c = d
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	i = r
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
	G = g
B:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 5) != 0 {
		goto C
	}
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	H = c
F:
	dy = m.G1
	if dy|H != 0 {
		goto G
	}
	aS = 1
	aT = i<<(uint(aS)%32) | aS
H:
	d6 = m.G1
	if d6 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = aZ
	K = a3
	d = a0
	x = a1
	g = a2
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
	v = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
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
	e = ba
	goto l
m:
	bc = m.G0
	y = bc - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = K
	z = y
	A = y + 12
	goto n
o:
	L = 0
	be = m.G1
	if be == 2 {
		goto J
	}
	B = A
	ag = L
K:
	bl = m.G1
	if bl == 2 {
		goto L
	}
	ah = L
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	h = ag
	aj = L
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
Q:
	bv = m.G1
	ak = 0
	if base.B2i32(bv == ak)|base.B2i32(ah == ak) != 0 {
		goto R
	}
	N = h
S:
	by = m.G1
	if by == 0 {
		goto T
	}
U:
	al = N
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bJ = m.G1
	if bJ == 1 {
		k = A
		l = d
		n = x
		o = g
		p = 0
		goto a
	}
	ao = an
	goto p
J:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	bk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	B = bj
	ag = bk
	goto K
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	an = 0
	goto b
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ah = br
	goto M
N:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	h = ai
	aj = base.B2i32(ai == 0)
	goto O
P:
	if aj != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu&31 == 5 {
		al = h
		goto V
	}
c:
	goto Q
R:
	m.StepsLeft = b - 1
	bw = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto X
	}
	N = bw
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	goto U
W:
	an = al
	goto b
q:
	C = ao
	goto r
s:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	av = C
Z:
	r = av
	goto t
Y:
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	D = d
ab:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto ac
	}
	ap = 0
ad:
	if base.B2i32(bU == 0)|base.B2i32(ap == 0) != 0 {
		goto ae
	}
	ar = D
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = 1
	cf = m.G1
	if cf == au {
		k = C
		l = d
		n = x
		o = g
		p = au
		goto a
	}
	av = at
	goto Z
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	D = bT
	goto ab
ah:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + as
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = D
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + as
	at = 0
	goto d
ac:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ap = b1
	goto ad
ae:
	aq = 0
	m.StepsLeft = b - 1
	b2 = Fn5926(m, D, aq)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ah
	}
	ar = b2
	goto af
ag:
	at = ar
	goto d
u:
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = ch
	goto v
w:
	m.StepsLeft = b - 1
	cj = Fn6202(m, 0, f)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = r
		l = d
		n = f
		o = g
		p = 2
		goto a
	}
	c = cj
	goto x
y:
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	P = r
	Q = c
	R = w
aj:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto ak
	}
	aw = 0
al:
	if base.B2i32(cu == 0)|base.B2i32(aw == 0) != 0 {
		goto am
	}
	ax = R
an:
	cE = m.G1
	if cE == 0 {
		ay = ax
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		k = r
		l = c
		n = f
		o = g
		p = 3
		goto a
	}
	i = ay
	goto z
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 12
	cq = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	cs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ct
	Q = cs
	R = cr
	goto aj
ao:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	ay = 0
	goto e
ak:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aw = cB
	goto al
am:
	m.StepsLeft = b - 1
	cC = Fn902(m, Q, P)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ao
	}
	ax = cC
	goto an
A:
	T = 0
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	s = c
	az = T
	aA = T
aq:
	cY = m.G1
	if cY == 2 {
		goto ar
	}
	V = T
as:
	c5 = m.G1
	if c5 == 0 {
		goto at
	}
	E = s
	F = az
	W = aA
au:
	c9 = m.G1
	aB = 0
	if base.B2i32(c9 == aB)|base.B2i32(V == aB) != 0 {
		goto av
	}
	t = E
aw:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto ax
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	aC = de & 48
ay:
	if aC != 0 {
		goto az
	}
	aD = 1
aA:
	if aD != 0 {
		goto aB
	}
aC:
	di = m.G1
	if di == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		k = i
		l = c
		n = f
		o = g
		p = 4
		goto a
	}
	G = aH
	goto B
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	cW = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = cV
	az = cX
	aA = cW
	goto aq
g:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aG
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	aH = 0
	goto f
ar:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	V = c4
	goto as
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	E = c8
	F = c6
	W = c7
	goto au
av:
	m.StepsLeft = b - 1
	da = Fn7682(m, F, W, E)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aF = E
		aG = 0
		goto g
	}
	t = da
	goto aw
ax:
	aC = F
	goto ay
az:
	aD = dc
	goto aA
aB:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(V == 1) != 0 {
		goto aE
	}
aF:
	goto aC
aE:
	m.StepsLeft = b - 1
	dg = Fn7541(m, t)
	a = m.M
	b = m.StepsLeft
	aE = 1
	dh = m.G1
	if dh == aE {
		aF = t
		aG = aE
		goto g
	}
	goto aF
aD:
	aH = t
	goto f
C:
	m.StepsLeft = b - 1
	du = Fn7598(m, f, G)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = i
		l = c
		n = f
		o = G
		p = 5
		goto a
	}
	goto D
E:
	if c != 0 {
		goto aG
	}
aH:
	H = base.B2i32(i+1073741824 < 0)
	goto F
aG:
	dx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	Fn4541(m, dx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4541(m, c)
	a = m.M
	b = m.StepsLeft
	goto aH
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 6) != 0 {
		goto aI
	}
	aR = H
aJ:
	aT = aR
	goto H
aI:
	Y = 0
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	u = i
	aI = Y
	aJ = Y
aL:
	dI = m.G1
	if dI == 2 {
		goto aM
	}
	aK = Y
aN:
	dP = m.G1
	if dP == 0 {
		goto aO
	}
	I = aI
	J = aJ
aP:
	dR = m.G1
	aM = 0
	if base.B2i32(dR == aM)|base.B2i32(aK == aM) != 0 {
		goto aQ
	}
	j = I
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d5 = m.G1
	if d5 == 1 {
		k = i
		l = H
		n = f
		o = G
		p = 6
		goto a
	}
	aR = aQ
	goto aJ
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	dG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	u = dF
	aI = dG
	aJ = dH
	goto aL
aT:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = J
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	aQ = 0
	goto h
aM:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aK = dO
	goto aN
aO:
	aL = u >> 31
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	I = dQ
	J = aL ^ u - aL
	goto aP
aQ:
	aa = 1
	m.StepsLeft = b - 1
	dS = Fn3252(m, I, aa, aa)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == aa {
		goto aT
	}
	j = dS
	goto aR
aS:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab&16384 != 0 {
		goto aU
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = J
	aO = ab
	aP = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aP
	if u < 0 {
		goto aW
	}
aX:
	aQ = j
	goto h
aU:
	aN = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	aO = aN
	aP = J
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(j))) = aO & -8193
	goto aX
I:
	m.G0 = z + 16
	m.StepsLeft = b
	return aT
}
func Fn971(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, L, N, O, w, P, Q, h, x, R, S, T, U, V int32
	var W, X, s, Y, y, t, Z, z, aa, ab, ac, ad, ae, A, af, ag int32
	var B, c, ah, ai, aj, ak, al, am, an, d, ao, ap, j, aq, C, ar int32
	var as, at, k, au, D, av, aw, ax, l, ay, az, aA, aB, n, aC, aD int32
	var aE, aF, o, aG, aH, aI, aJ, p, aK, aL, aM, aN, q, aO, aP, aQ int32
	var aR, r, aS, aT, aU, aV, u, aW, aX, e, f, g, aY, aZ, a0, a1 int32
	var a2, a3, E, a4, a5, a6, a7, a8, a9, ba, v, bb, F, bc, G, H int32
	var bd, be, bf, bg, bh, bi, I, bj, bk, bl int32
	i = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	h = l0
	x = i
f:
	R = m.G1
	if R == 2 {
		goto g
	}
	s = i
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	t = x
j:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(s == z) != 0 {
		goto k
	}
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = h
n:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = P
	x = Q
	goto f
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	s = X
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto b
	}
	t = y
	goto j
k:
	aa = m.G1
	if aa == 2 {
		goto p
	}
	B = i
	c = t
q:
	ah = m.G1
	if ah == 2 {
		goto r
	}
	d = i
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	j = B
u:
	aq = m.G1
	C = 0
	if base.B2i32(aq == C)|base.B2i32(d == C) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	k = j
y:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
A:
	aw = m.G1
	if aw == 0 {
		goto B
	}
	l = k
C:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
E:
	aA = m.G1
	if aA == 0 {
		goto F
	}
	n = l
G:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	aE = m.G1
	if aE == 0 {
		goto J
	}
	o = n
K:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	aI = m.G1
	if aI == 0 {
		goto N
	}
	p = o
O:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	aM = m.G1
	if aM == 0 {
		goto R
	}
	q = p
S:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	aQ = m.G1
	if aQ == 0 {
		goto V
	}
	r = q
W:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	aU = m.G1
	if aU == 0 {
		goto Z
	}
	u = c
aa:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
d:
	a7 = m.G1
	if a7 == 1 {
		G = h
		H = 0
		goto c
	}
	goto l
p:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = ag
	c = af
	goto q
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	goto d
r:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	d = an
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+152))
	j = ap
	goto u
v:
	m.StepsLeft = b - 1
	Fn4514(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		e = j
		f = c
		g = 0
		goto a
	}
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(c)+256))
	k = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn4514(m, k)
	a = m.M
	b = m.StepsLeft
	D = 1
	av = m.G1
	if av == D {
		e = k
		f = c
		g = D
		goto a
	}
	goto A
B:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+260))
	l = ax
	goto C
D:
	m.StepsLeft = b - 1
	Fn4514(m, l)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		e = l
		f = c
		g = 2
		goto a
	}
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+264))
	n = aB
	goto G
H:
	m.StepsLeft = b - 1
	Fn4514(m, n)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		e = n
		f = c
		g = 3
		goto a
	}
	goto I
J:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+268))
	o = aF
	goto K
L:
	m.StepsLeft = b - 1
	Fn4514(m, o)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		e = o
		f = c
		g = 4
		goto a
	}
	goto M
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+272))
	p = aJ
	goto O
P:
	m.StepsLeft = b - 1
	Fn4514(m, p)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		e = p
		f = c
		g = 5
		goto a
	}
	goto Q
R:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+276))
	q = aN
	goto S
T:
	m.StepsLeft = b - 1
	Fn4514(m, q)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		e = q
		f = c
		g = 6
		goto a
	}
	goto U
V:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+176))
	r = aR
	goto W
X:
	m.StepsLeft = b - 1
	Fn4514(m, r)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		e = r
		f = c
		g = 7
		goto a
	}
	goto Y
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+180))
	u = aV
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4514(m, u)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		e = r
		f = u
		g = 8
		goto a
	}
	goto d
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 2 < uint32(a9) {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = ba
	goto n
o:
	m.StepsLeft = b - 1
	Fn4514(m, v)
	a = m.M
	b = m.StepsLeft
	F = 1
	bc = m.G1
	if bc == F {
		G = v
		H = F
		goto c
	}
	goto b
	goto b
}
func Fn1126(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bz, bA, bB, bC, bD, h, bE, bF, bG, bH, bI, bJ, bK, H, p int32
	var ah, i, j, aD, k, bL, q, bM, bN, bO, bP, bQ, bR, bS, l, bT int32
	var aE, I, bU, bV, bW, bX, bY, J, bZ, b0, b1, b2, e, r, E, aF int32
	var b3, b4, b5, b6, b7, b8, b9, ai, ca, s, cb, cc, aG, aH, aI, K int32
	var L, cd, aj, aJ, ce, aK, cf, cg, ch, aL, ci, aM, N, O, cj, ck int32
	var ak, cl, aN, cm, cn, aO, aP, aQ, aR, co, cp, cq, cr, cs, ct, P int32
	var cu, cv, cw, aS, cx, c, cy, cz, Q, cA, cB, R, cC, cD, f, cE int32
	var aT, cF, cG, cH, cI, cJ, aU, cK, cL, S, aV, cM, cN, cO, cP, cQ int32
	var cR, cS, aW, cT, cU, al, cV, aX, cW, cX, aY, cY, cZ, c0, c1, c2 int32
	var c3, c4, aZ, c5, c6, c7, a0, a1, c8, n, c9, a2, a3, a4, a5, a6 int32
	var d, a7, a8, t, da, db, a9, T, U, F, dc, dd, de, df, ba, dg int32
	var dh, u, V, am, an, bb, bc, di, dj, bd, W, X, Y, dk, ao, dl int32
	var dm, dn, do, dp, Z, dq, dr, ds, dt, aa, ap, be, bf, du, dv, dw int32
	var dx, dy, dz, dA, bg, dB, dC, dD, aq, ar, dE, bh, dF, dG, bi, dH int32
	var dI, dJ, dK, dL, dM, dN, ab, dO, dP, dQ, bj, dR, ac, dS, dT, ad int32
	var dU, dV, dW, dX, dY, dZ, bk, d0, d1, as, ae, d2, d3, d4, d5, d6 int32
	var d7, d8, at, d9, bl, ea, eb, au, ec, ed, bm, ee, bn, bo, ef, eg int32
	var eh, ei, ej, ek, bp, el, em, en, eo, af, v, G, ep, eq, er, av int32
	var es, bq, aw, br, bs, ax, ay, az, aA, ag, aB, et, bt, bu, bv, bw int32
	var bx, by, eu, ev, aC, ew, ex, ey, w, x, y, z, A, B, C, D int32
	var ez, eA, eB, eC, eD, eE, o, eF, eG, eH int32
	_ = ed
	g = 0
	bz = m.G1
	if bz == 2 {
		goto k
	}
	H = l0
	p = g
	ah = g
	i = g
	j = g
	aD = g
	k = g
l:
	bL = m.G1
	if bL != 0 {
		goto m
	}
	q = 2
n:
	bM = m.G1
	if bM == 2 {
		goto o
	}
	l = g
p:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(l == aE) != 0 {
		goto q
	}
	c = H
r:
	cy = m.G1
	if cy == 0 {
		goto s
	}
	Q = ah
t:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	R = Q
v:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	f = R
x:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	n = q
z:
	c9 = m.G1
	if c9 == 0 {
		goto A
	}
	a3 = p
	a4 = f
	a5 = k
B:
	a6 = a3
	d = a4
	a7 = i
	a8 = j
	t = a5
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto D
	}
	T = a6
	U = a7
	F = a8
E:
	dc = m.G1
	if dc == 0 {
		goto F
	}
	W = T
	X = U
	Y = F
G:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	ac = X
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	ad = W
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
M:
	af = ad
	v = ac
	G = Y
c:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	av = af
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	br = d
	bs = t
Q:
	ax = av
	ay = br
	az = v
	aA = G
	ag = n
	aB = bs
d:
	et = m.G1
	if et == 0 {
		goto R
	}
	bt = ax
	bu = ay
	bv = az
	bw = aA
	bx = ag
	by = aB
S:
	eu = m.G1
	if eu == 0 {
		goto T
	}
	aC = c
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(l == 5) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 28
	bD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = bE
	p = bK
	ah = bF
	i = bG
	j = bH
	aD = bI
	k = bJ
	goto l
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = D
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = C
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return 0
m:
	q = aD
	goto n
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	l = bS
	goto p
q:
	I = 0
	bU = m.G1
	if bU == 2 {
		goto Y
	}
	e = H
	r = 17317340
	E = I
	aF = I
Z:
	b3 = m.G1
	if b3 == 2 {
		goto aa
	}
	ai = I
ab:
	ca = m.G1
	if ca != 0 {
		goto ac
	}
	s = base.B2i32(e == 0)
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	aI = I
	K = E
	L = s
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
ah:
	ce = m.G1
	aK = 0
	if base.B2i32(ce == aK)|base.B2i32(ai == aK) != 0 {
		goto ai
	}
aj:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	N = K
	O = L
b:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	ak = r
ao:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ai == 1) != 0 {
		goto ap
	}
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		w = H
		x = p
		y = ah
		z = i
		A = j
		B = q
		C = k
		D = 0
		goto a
	}
	c = aS
	goto r
Y:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e = bZ
	r = b0
	E = b2
	aF = b1
	goto Z
f:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aR
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aP
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aS = 0
	goto e
aa:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ai = b9
	goto ab
ac:
	s = aF
	goto ad
ae:
	if s != 0 {
		N = E
		O = s
		goto b
	}
	if e&3 != 0 {
		N = E
		O = s
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc&31 != 12 {
		N = E
		O = s
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aH = aG & -2
	aI = aH
	K = aG
	L = aH
	goto af
ag:
	aj = aI
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == aj {
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aJ != 0 {
		aj = aJ
		goto as
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4019(m, L, r)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aO = r
		aP = K
		aQ = L
		aR = 0
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aL = e + 20
	if K&1 != 0 {
		goto at
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = ci
au:
	aS = aM
	goto e
at:
	aM = aL
	goto au
an:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = ck
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4020(m, e, ak)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cm = m.G1
	if cm == aN {
		aO = ak
		aP = N
		aQ = O
		aR = aN
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = base.B2i32(cz == 2)
	goto t
u:
	if Q != 0 {
		bt = p
		bu = Q
		bv = i
		bw = j
		bx = q
		by = k
		goto S
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = base.B2i32(cB&1 == 0)
	goto v
w:
	if R != 0 {
		ax = p
		ay = R
		az = i
		aA = j
		ag = q
		aB = k
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = cD
	goto x
y:
	aT = 0
	cF = m.G1
	if cF == 2 {
		goto av
	}
	S = f
	aV = aT
aw:
	cM = m.G1
	if cM == 2 {
		goto ax
	}
	aW = aT
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
	al = aV
aA:
	cV = m.G1
	aX = 0
	if base.B2i32(cV == aX)|base.B2i32(aW == aX) != 0 {
		goto aB
	}
	aY = S
aC:
	cY = m.G1
	if cY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	c8 = m.G1
	if c8 == a1 {
		w = c
		x = p
		y = f
		z = i
		A = j
		B = q
		C = k
		D = a1
		goto a
	}
	n = a0
	goto z
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	cL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	S = cK
	aV = cL
	goto aw
aE:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	a0 = 0
	goto g
ax:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aW = cS
	goto ay
az:
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	al = cU
	goto aA
aB:
	m.StepsLeft = b - 1
	cW = Fn3063(m, al, S)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aE
	}
	aY = cW
	goto aC
aD:
	a0 = aY
	goto g
A:
	a2 = base.B2i32(f < 2)
	if f < 2 {
		ax = a2
		ay = f
		az = i
		aA = j
		ag = n
		aB = k
		goto d
	}
	a3 = a2
	a4 = 4
	a5 = f - 1
	goto B
D:
	db = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+db)))
	T = base.B2i32(a9 == -1)
	U = 2
	F = a9
	goto E
F:
	if T != 0 {
		af = T
		v = U
		G = F
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dd == 1 {
		goto aF
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+d)))
	u = F + ba
	V = dh + ba
aG:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if an < u {
		af = V
		v = U
		G = u
		goto c
	}
	if V < an {
		goto aH
	}
	bb = an
aI:
	bc = am + 16
	di = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if di&32 != 0 {
		goto aJ
	}
	bd = bc
aK:
	W = bb - u
	X = bd + u
	Y = u
	goto G
aF:
	de = *(*int32)(unsafe.Add(a, uint32(c)+28))
	df = *(*int32)(unsafe.Add(a, uint32(d+de)))
	u = F
	V = df
	goto aG
aH:
	bb = V
	goto aI
aJ:
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dj
	goto aK
H:
	ao = 0
	dl = m.G1
	if dl == 2 {
		goto aL
	}
	aa = X
	ap = W
	be = ao
	bf = ao
aM:
	du = m.G1
	if du == 2 {
		goto aN
	}
	bg = ao
aO:
	dB = m.G1
	if dB == 0 {
		goto aP
	}
	aq = be
	ar = bf
aQ:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(bg == bh) != 0 {
		goto aR
	}
	bi = aa
aS:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dR = m.G1
	if dR == 1 {
		w = c
		x = W
		y = d
		z = X
		A = Y
		B = n
		C = t
		D = 2
		goto a
	}
	ac = bj
	goto I
aL:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	dr = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = dq
	ap = dr
	be = dt
	bf = ds
	goto aM
aU:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aq
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bj = 0
	goto h
aN:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bg = dA
	goto aO
aP:
	dC = *(*int32)(unsafe.Add(a, _consts[10]))
	dD = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = dD
	ar = dC
	goto aQ
aR:
	m.StepsLeft = b - 1
	dF = Fn7527(m, aq, aa, ap, ar)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aU
	}
	bi = dF
	goto aS
aT:
	bj = bi
	goto h
J:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = dT
	goto K
L:
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	as = ac
	ae = ad
aW:
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	at = 0
aY:
	d9 = m.G1
	bl = 0
	if base.B2i32(d9 == bl)|base.B2i32(at == bl) != 0 {
		goto aZ
	}
	au = ae
a0:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(at == 1) != 0 {
		goto a1
	}
i:
	eo = m.G1
	if eo == 1 {
		w = c
		x = ad
		y = d
		z = ac
		A = Y
		B = n
		C = t
		D = 3
		goto a
	}
	goto M
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	as = d0
	ae = d1
	goto aW
j:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bo
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = as
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	goto i
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	at = d8
	goto aY
aZ:
	m.StepsLeft = b - 1
	ea = Fn3568(m, ae)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bn = ae
		bo = 0
		goto j
	}
	au = ea
	goto a0
a1:
	m.StepsLeft = b - 1
	ed = Fn3597(m, as, au)
	a = m.M
	b = m.StepsLeft
	bm = 1
	ee = m.G1
	if ee == bm {
		bn = au
		bo = bm
		goto j
	}
	goto i
N:
	m.StepsLeft = b - 1
	eq = Fn3077(m, n, v)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		w = c
		x = af
		y = d
		z = v
		A = G
		B = n
		C = t
		D = 4
		goto a
	}
	av = eq
	goto O
P:
	bq = d + 4
	aw = t - 1
	if aw != 0 {
		a6 = av
		d = bq
		a7 = v
		a8 = G
		t = aw
		goto C
	}
	br = bq
	bs = aw
	goto Q
R:
	m.StepsLeft = b
	return ag
T:
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = ev
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, aC, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		w = aC
		x = bt
		y = bu
		z = bv
		A = bw
		B = bx
		C = by
		D = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aP, aQ, aR, aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var N, af, O, b, ag, ah, ai, aj, n, a3, a4, a5, a6, a7, a8, a9 int32
	var o, ba, P, ak, al, am, bb, an, t, e, j, u, k, bc, ao, ap int32
	var v, p, bd, aq, be, ar, bf, bg, as, bh, bi, at, w, g, bj, au int32
	var bk, av, bl, bm, aw, bn, q, x, h, r, bo, ax, bp, bq, br, bs int32
	var bt, ay, bu, bv, y, az, bw, Q, bx, by, bz, bA, bB, bC, bD, bE int32
	var aA, bF, bG, R, bH, aB, bI, bJ, S, bK, bL, bM, bN, bO, bP, aC int32
	var bQ, bR, bS, aD, aE, bT, z, bU, A, bV, bW, bX, B, bY, bZ, b0 int32
	var aF, aG, T, U, l, V, W, X, b1, s, b2, aH, b3, aI, aJ, b4 int32
	var b5, b6, Y, Z, aa, C, ab, aK, aL, D, ac, ad, aM, ae, b7, b8 int32
	var b9, aN, aO, ca, E, F, G, H, I, J, K, L, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	i = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	N = l0
	af = l1
	O = l2
	b = l3
	ag = i
	ah = i
	ai = i
	aj = i
	n = i
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	o = i
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	t = af
	e = ag
	j = ah
	u = ai
	k = aj
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	v = t
	p = u
m:
	bd = m.G1
	if p != 0 {
		goto n
	}
	aq = 1
o:
	if aq != 0 {
		goto p
	}
	w = v
	g = j
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	q = w
	x = p
	h = k
	r = n
s:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	z = g
u:
	bU = m.G1
	if bU != 0 {
		goto v
	}
	A = x + r
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	B = e
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	aF = B
	aG = z
A:
	T = q
	U = aF
	l = aG
	V = A
	W = h
	X = r
b:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	D = T
	ac = b
	ad = U
	aM = l
	ae = W
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
	aN = D
E:
	aO = aN
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = aU
	af = a2
	O = aV
	b = aW
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	n = a1
	goto g
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = L
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 36
	m.StepsLeft = c
	return 0
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	o = a9
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = P + 16
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if am&8192 != 0 {
		goto H
	}
	an = ak
I:
	t = am
	e = an
	j = P
	u = base.B2i32(al == 0)
	k = al
	goto k
H:
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = bb
	goto I
l:
	if u != 0 {
		T = t
		U = e
		l = j
		V = u
		W = k
		X = n
		goto b
	}
	ao = 127
	ap = int32(uint32(t)>>22) & ao
	v = ap
	p = base.B2i32(ap != ao)
	goto m
n:
	aq = bd
	goto o
p:
	be = m.G1
	ar = 0
	if base.B2i32(be == ar)|base.B2i32(o == ar) != 0 {
		goto J
	}
	as = v
K:
	bh = m.G1
	if bh != 0 {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = bi
M:
	w = as
	g = at
	goto q
J:
	m.StepsLeft = c - 1
	bf = Fn3568(m, j)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		E = v
		F = b
		G = e
		H = j
		I = p
		J = k
		K = n
		L = 0
		goto a
	}
	as = bf
	goto K
L:
	at = j
	goto M
r:
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	bk = base.B2i32(au == w)
	if au == w {
		T = bk
		U = e
		l = g
		V = p
		W = k
		X = n
		goto b
	}
	av = g + 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bl&32 != 0 {
		goto N
	}
	aw = av
O:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = -1
	x = aw
	h = e + k
	r = bn
	goto s
N:
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bm
	goto O
t:
	ax = 0
	bp = m.G1
	if bp == 2 {
		goto P
	}
	y = g
	az = ax
Q:
	bw = m.G1
	if bw != 0 {
		goto R
	}
	Q = 0
S:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto T
	}
	aA = ax
U:
	if base.B2i32(bx == 0)|base.B2i32(aA == 0) != 0 {
		goto V
	}
	R = y
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	bT = m.G1
	if bT == aE {
		E = q
		F = b
		G = e
		H = g
		I = x
		J = h
		K = r
		L = aE
		goto a
	}
	z = aD
	goto u
Y:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = y
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = Q
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	aD = 0
	goto c
P:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	y = bu
	az = bv
	goto Q
R:
	Q = az
	goto S
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aA = bE
	goto U
V:
	m.StepsLeft = c - 1
	bF = Fn3568(m, y)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Y
	}
	R = bF
	goto W
X:
	if R < 0 {
		S = Q
		goto d
	}
	aB = R & 16777215
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	if bI <= aB {
		S = 0
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[13])))
	S = bJ
d:
	aD = S
	goto c
v:
	A = x
	goto w
x:
	m.StepsLeft = c - 1
	bW = Fn7109(m, z, e, h, A)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		E = q
		F = b
		G = e
		H = z
		I = A
		J = h
		K = r
		L = 2
		goto a
	}
	B = bW
	goto y
z:
	bZ = base.B2i32(B != h)
	if B != h {
		aO = q
		goto F
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = bZ
	aG = b0
	goto A
B:
	s = l + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = b2 & 8192
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if b3 == 1 {
		goto Z
	}
	if aH == 0 {
		goto aa
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = b5
	Z = b6
ab:
	aa = Z
	C = Y
	ab = Z + Y
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = aK + C
	D = ab
	ac = aa + C
	ad = aL
	aM = aK
	ae = aL
	goto C
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aH == 0 {
		aa = aI
		C = s
		ab = s
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = aI
	C = aJ
	ab = aJ
	goto e
aa:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = s
	Z = b4
	goto ab
D:
	m.StepsLeft = c - 1
	b8 = Fn7144(m, N, D, ae, ac, ad, O)
	a = m.M
	c = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		E = D
		F = ac
		G = ad
		H = aM
		I = V
		J = ae
		K = X
		L = 3
		goto a
	}
	aN = b8
	goto E
G:
	m.StepsLeft = c
	return aO
}
func Fn1276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aj, ak, al, am, an, y, ao, ap, aq, ar, c, q, V, r, as int32
	var at, au, av, aw, ax, ay, f, az, n, aA, aB, W, X, I, o, e int32
	var aC, z, J, K, aD, Y, aE, aF, Z, aG, aa, aH, g, A, aI, aJ int32
	var d, B, s, aK, aL, ab, aM, C, aN, ac, t, D, aO, aP, aQ, aR int32
	var aS, ad, aT, E, aU, ae, p, u, v, w, aV, aW, aX, af, L, N int32
	var O, aY, aZ, F, a0, a1, a2, ag, P, Q, R, a3, a4, G, a5, a6 int32
	var a7, S, T, ah, ai, a8, a9, U, ba, bb, bc, h, i, j, k, l int32
	var bd, be, bf, bg, bh, bi, H, bj, bk, bl int32
	x = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	q = x
	V = x
	r = x
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	f = x
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	n = base.B2i32(c == 0)
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	I = q
	o = n
	e = r
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	K = I
m:
	aD = m.G1
	Y = 0
	if base.B2i32(aD == Y)|base.B2i32(f == Y) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	Z = K
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	d = c
	B = Z
	s = o
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	t = C
	D = s
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	ad = d
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	E = ad
c:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	p = E
	u = t
	v = D
	w = e
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	af = p
	L = u
	N = v
	O = w
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	F = af
I:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ag = F
	P = L
	Q = N
	R = O
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	G = ag
O:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	S = G
	T = P
	ah = Q
	ai = R
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	U = S
U:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	bc = m.G1
	if bc == 0 {
		goto X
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
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = ao
	q = ar
	V = ap
	r = aq
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = l
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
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
	f = ay
	goto g
h:
	n = V
	goto i
j:
	if n != 0 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	if c&3 != 0 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	I = X
	o = X
	e = W
	goto k
l:
	z = I
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17924504 {
		Z = z
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if J != 0 {
		z = J
		goto Y
	}
	K = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, o, 17924504)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = c
		i = K
		j = o
		k = e
		l = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aa = c + 20
	if e&1 == 0 {
		goto Z
	}
	g = aa
aa:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A&1 == 0 {
		af = g
		L = A
		N = o
		O = e
		goto G
	}
	if A&64 != 0 {
		ag = g
		P = A
		Q = o
		R = e
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d = g
	B = g + 20
	s = aJ
	goto s
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = aH
	goto aa
t:
	m.StepsLeft = b - 1
	aL = m.T0[s].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aM = m.G1
	if aM == ab {
		h = d
		i = B
		j = s
		k = e
		l = ab
		goto a
	}
	C = aL
	goto u
v:
	if C != 0 {
		S = d
		T = C
		ah = s
		ai = e
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934593
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = ac
	D = base.B2i32(ac == 2)
	goto w
x:
	if D != 0 {
		E = d
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aP != 0 {
		E = d
		goto c
	}
	goto y
z:
	m.StepsLeft = b - 1
	aR = Fn7528(m, t, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = d
		i = t
		j = D
		k = e
		l = 2
		goto a
	}
	ad = aR
	goto A
B:
	m.StepsLeft = b
	return 2
C:
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	m.StepsLeft = b
	return ae
D:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16848381)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		h = p
		i = u
		j = v
		k = w
		l = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	F = aZ
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = F
		i = L
		j = N
		k = O
		l = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	G = a4
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = G
		i = P
		j = Q
		k = R
		l = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+44))
	U = a9
	goto U
V:
	m.StepsLeft = b - 1
	Fn1350(m, T, U)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		h = U
		i = T
		j = ah
		k = ai
		l = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aQ, aR, aS, aT, aU, t, aV, aW, aX, aY, aZ, d, u, am, an int32
	var v, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, ao, c, n, a9, ba int32
	var ap, aq, K, e, w, bb, E, L, N, bc, ar, bd, be, as, bf, at int32
	var bg, g, F, O, bh, au, P, av, bi, bj, bk, G, H, o, Q, x int32
	var bl, R, bm, bn, bo, bp, bq, p, br, bs, bt, bu, bv, bw, S, T int32
	var U, V, aw, ax, bx, by, bz, bA, bB, bC, bD, ay, bE, bF, W, az int32
	var X, Y, bG, aA, bH, bI, bJ, bK, bL, bM, bN, bO, bP, q, bQ, bR int32
	var bS, aB, bT, bU, Z, aa, bV, bW, bX, ab, bY, r, y, z, A, bZ int32
	var b0, b1, aC, ac, ad, ae, b2, b3, I, b4, b5, b6, aD, af, ag, ah int32
	var b7, b8, J, b9, ca, cb, aE, ai, aF, aG, cc, aj, cd, ce, cf, cg int32
	var ch, aH, ci, cj, B, aI, ck, cl, cm, cn, co, cp, cq, ak, cr, cs int32
	var aJ, C, aK, ct, cu, aL, cv, cw, cx, cy, al, cz, aM, cA, cB, aN int32
	var aO, cC, cD, cE, cF, cG, cH, aP, cI, cJ, cK, cL, cM, h, i, j int32
	var k, l, cN, cO, cP, cQ, cR, cS, D, cT, cU, cV int32
	_ = bH
	s = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	d = l0
	u = s
	am = s
	an = s
	v = s
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	f = s
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	c = am
	n = an
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	K = u
	e = n
	w = v
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	N = K
n:
	bc = m.G1
	ar = 0
	if base.B2i32(bc == ar)|base.B2i32(f == ar) != 0 {
		goto o
	}
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	as = N
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	o = d
	Q = as
	x = w
t:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	aa = Q
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ab = o
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	r = ab
	y = aa
	z = e
	A = x
b:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	aC = r
	ac = y
	ad = z
	ae = A
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	I = aC
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	aD = I
	af = ac
	ag = ad
	ah = ae
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	J = aD
M:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	aE = J
	ai = af
	aF = ag
	aG = ah
Q:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	cM = m.G1
	if cM == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = aV
	u = aW
	am = aZ
	an = aX
	v = aY
	goto f
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = l
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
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
	f = a6
	goto h
i:
	a8 = m.G0
	ao = a8 - 32
	m.G0 = ao
	c = ao
	n = base.B2i32(d == 0)
	goto j
k:
	if n != 0 {
		r = d
		y = u
		z = n
		A = v
		goto b
	}
	if d&3 != 0 {
		r = d
		y = u
		z = n
		A = v
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&31 != 12 {
		r = d
		y = u
		z = n
		A = v
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = ap & -2
	K = aq
	e = aq
	w = ap
	goto l
m:
	E = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17924504 {
		as = E
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if L != 0 {
		E = L
		goto U
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924504)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = d
		i = N
		j = e
		k = w
		l = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	at = d + 20
	if w&1 == 0 {
		goto V
	}
	g = at
W:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F&1 == 0 {
		aC = g
		ac = F
		ad = e
		ae = w
		goto E
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17013876
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if F&16 == O {
		goto X
	}
	G = F
	H = O
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	if G&64 != 0 {
		aD = g
		af = G
		ag = e
		ah = H
		goto K
	}
	o = g
	Q = G
	x = H
	goto t
V:
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	g = bg
	goto W
X:
	bh = m.G0
	au = 16
	P = bh - au
	m.G0 = P
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
	bi = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bj = Fn8588(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + au
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	G = bk
	H = base.B2i32(base.B2i32(bj != 0) != 0)
	goto Y
u:
	R = 0
	bm = m.G1
	if bm == 2 {
		goto Z
	}
	S = 917
	T = c
	U = 918
	V = c
	aw = R
	ax = R
aa:
	bx = m.G1
	if bx == 2 {
		goto ab
	}
	ay = R
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	X = aw
	Y = ax
ae:
	bG = m.G1
	aA = 0
	if base.B2i32(bG == aA)|base.B2i32(ay == aA) != 0 {
		goto af
	}
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = 1
	bT = m.G1
	if bT == aB {
		h = o
		i = Q
		j = e
		k = x
		l = aB
		goto a
	}
	goto v
Z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = br
	T = bs
	U = bt
	V = bu
	aw = bw
	ax = bv
	goto aa
ai:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = X
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	goto c
ab:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ay = bD
	goto ac
ad:
	bF = m.G0
	W = bF - 16
	m.G0 = W
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	X = az
	Y = W
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn4149(m, X, S, T, U, V)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ai
	}
	goto ag
ah:
	m.G0 = Y + 16
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Z != 0 {
		aE = o
		ai = Z
		aF = e
		aG = x
		goto Q
	}
	aa = Z
	goto x
y:
	m.StepsLeft = b - 1
	bW = Fn1353(m, o)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		h = o
		i = aa
		j = e
		k = x
		l = 2
		goto a
	}
	ab = bW
	goto z
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
B:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16848381)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		h = r
		i = y
		j = z
		k = A
		l = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
	I = b3
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = I
		i = ac
		j = ad
		k = ae
		l = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b8 = *(*int32)(unsafe.Add(a, _consts[15]))
	J = b8
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = J
		i = af
		j = ag
		k = ah
		l = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aj = 0
	cd = m.G1
	if cd == 2 {
		goto aj
	}
	B = ai
	aI = aj
ak:
	ck = m.G1
	if ck == 2 {
		goto al
	}
	ak = aj
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	C = aI
	aK = aj
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
aq:
	cu = m.G1
	aL = 0
	if base.B2i32(cu == aL)|base.B2i32(ak == aL) != 0 {
		goto ar
	}
as:
	cw = m.G1
	if cw == 0 {
		goto at
	}
au:
	cx = m.G1
	if cx == 0 {
		goto av
	}
	al = C
aw:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ak == 1) != 0 {
		goto ax
	}
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
aA:
	cL = m.G1
	if cL == 1 {
		h = aE
		i = ai
		j = aF
		k = aG
		l = 6
		goto a
	}
	goto S
aj:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aH)))
	cj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	B = ci
	aI = cj
	goto ak
d:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aO
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = B
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto aA
al:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ak = cq
	goto am
an:
	cs = m.G0
	aJ = cs - 16
	m.G0 = aJ
	C = aJ
	aK = base.B2i32(4294967287 < uint32(B-9))
	goto ao
ap:
	if aK != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, C)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aN = C
		aO = 0
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	cy = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	al = cy
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4142(m, al, B)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cA = m.G1
	if cA == aM {
		aN = al
		aO = aM
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1349(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, a6, a7, a8, a9, ba, W, bb, bc, bd, c, aI, aJ, be, bf, bg int32
	var bh, bi, bj, bk, d, bl, aK, B, n, bm, aL, bn, aM, q, bo, bp int32
	var bq, br, bs, r, bt, bu, bv, bw, bx, s, o, aN, aO, X, by, bz int32
	var bA, bB, bC, bD, bE, C, bF, bG, aP, bH, bI, Y, e, bJ, D, bK int32
	var aQ, bL, bM, E, bN, bO, F, bP, bQ, aR, bR, Z, bS, bT, bU, aa int32
	var ab, ac, bV, aS, bW, bX, bY, ad, ae, af, ag, ah, bZ, b0, b1, b2 int32
	var b3, b4, t, b5, b6, b7, b8, b9, ca, cb, u, aT, cc, v, cd, ce int32
	var cf, cg, ch, w, ci, cj, ck, cl, cm, x, p, aU, aV, ai, cn, co int32
	var cp, cq, cr, cs, ct, G, cu, cv, aW, cw, cx, aj, f, cy, H, cz int32
	var aX, cA, cB, I, cC, cD, J, cE, cF, aY, cG, ak, cH, cI, cJ, al int32
	var am, an, cK, aZ, cL, cM, cN, ao, ap, aq, ar, as, cO, cP, cQ, cR int32
	var cS, cT, y, cU, cV, cW, a0, cX, cY, cZ, c0, K, z, c1, c2, c3 int32
	var L, c4, a1, k, N, c5, at, O, c6, c7, c8, au, c9, av, aw, da int32
	var ax, ay, db, a2, l, P, dc, az, Q, dd, de, df, aA, dg, aB, aC int32
	var dh, a3, a4, di, dj, dk, R, A, dl, dm, dn, S, do, T, aD, dp int32
	var dq, U, dr, ds, dt, aE, aF, a5, du, dv, aG, dw, dx, dy, g, h int32
	var i, j, dz, dA, dB, dC, dD, dE, aH, dF, dG, dH int32
	_, _ = bW, cL
	V = 0
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	c = l0
	aI = V
	aJ = V
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	d = V
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	B = aI
	n = aJ
p:
	bm = m.G1
	if n != 0 {
		goto q
	}
	aL = 1
r:
	if aL != 0 {
		goto s
	}
t:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto u
	}
	u = base.B2i32(B&2 == 0)
v:
	if u != 0 {
		goto w
	}
	aT = 1
x:
	if aT == 0 {
		ax = u
		ay = n
		goto d
	}
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	K = u
	z = n
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	L = K
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	k = L
	N = z
F:
	c5 = m.G1
	if c5 == 0 {
		goto G
	}
	O = N
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	au = k
J:
	c9 = m.G1
	if c9 == 0 {
		ax = au
		ay = O
		goto d
	}
	av = au
	aw = O
e:
	da = m.G1
	if da == 0 {
		goto K
	}
L:
	ax = av
	ay = aw
d:
	db = m.G1
	if db == 0 {
		goto M
	}
	l = ax
	P = ay
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	Q = P
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	aA = l
R:
	dg = m.G1
	if dg == 0 {
		a3 = aA
		a4 = Q
		goto S
	}
	aB = aA
	aC = Q
f:
	dh = m.G1
	if dh == 0 {
		goto T
	}
U:
	a3 = aB
	a4 = aC
S:
	di = m.G1
	if di == 0 {
		goto V
	}
	R = a3
	A = a4
W:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
	S = R
Y:
	do = m.G1
	if do == 0 {
		goto Z
	}
	T = S
	aD = A
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	U = c
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
ae:
	dt = m.G1
	if dt == 0 {
		goto af
	}
	aE = U
	aF = T
	a5 = aD
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aG = aE
ai:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
ak:
	dy = m.G1
	if dy == 0 {
		goto al
	}
	m.StepsLeft = b
	return
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	bc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = bb
	aI = bd
	aJ = bc
	goto l
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = g
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = i
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = bk
	goto n
o:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aK
	n = aK & 1
	goto p
q:
	aL = bm
	goto r
s:
	bn = m.G1
	aM = 0
	if base.B2i32(bn == aM)|base.B2i32(d == aM) != 0 {
		goto am
	}
an:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
	goto t
am:
	q = 0
	bo = m.G1
	if bo == 2 {
		goto ap
	}
	s = 16956694
	o = q
	aN = q
	aO = q
	X = q
aq:
	by = m.G1
	if by == 2 {
		goto ar
	}
	C = q
as:
	bF = m.G1
	if bF == 0 {
		goto at
	}
	Y = aN
	e = aO
au:
	bJ = m.G1
	if bJ == 0 {
		goto av
	}
	D = Y
aw:
	bK = m.G1
	aQ = 0
	if base.B2i32(bK == aQ)|base.B2i32(C == aQ) != 0 {
		goto ax
	}
	E = D
ay:
	bN = m.G1
	if bN == 0 {
		goto az
	}
	F = X
aA:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(C == 1) != 0 {
		goto aB
	}
	Z = o
aC:
	bS = m.G1
	if bS == 0 {
		goto aD
	}
	aa = s
	ab = Z
	ac = E
aE:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 2) != 0 {
		goto aF
	}
g:
	bY = m.G1
	if bY == 0 {
		goto aG
	}
h:
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = B
		i = n
		j = 0
		goto a
	}
	goto an
ap:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bt
	o = bx
	aN = bu
	aO = bv
	X = bw
	goto aq
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ah
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	goto h
ar:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	C = bE
	goto as
at:
	bG = m.G0
	aP = bG - 16
	m.G0 = aP
	m.StepsLeft = b - 1
	bH = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = base.B2i32(bI&-3 == 0)
	e = aP
	goto au
av:
	if Y != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	D = e + 8
	goto aw
ax:
	m.StepsLeft = b - 1
	bL = Fn8830(m, D)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ad = s
		ae = o
		af = D
		ag = X
		ah = 0
		goto b
	}
	E = bL
	goto ay
az:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = bO
	goto aA
aB:
	m.StepsLeft = b - 1
	bQ = Fn4000(m, 0, E, F, s, o)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bR = m.G1
	if bR == aR {
		ad = s
		ae = o
		af = E
		ag = F
		ah = aR
		goto b
	}
	Z = bQ
	goto aC
aD:
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
	aa = bT
	ab = bU
	ac = e + 12
	goto aE
aF:
	aS = 1
	m.StepsLeft = b - 1
	bW = Fn8712(m, aa, ab, aS, ac)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aS {
		ad = aa
		ae = ab
		af = ac
		ag = F
		ah = 2
		goto b
	}
	goto g
aG:
	m.G0 = e + 16
	goto h
ao:
	m.StepsLeft = b
	return
u:
	u = B
	goto v
w:
	aT = ca
	goto x
y:
	v = 0
	cd = m.G1
	if cd == 2 {
		goto aH
	}
	x = 16957051
	p = v
	aU = v
	aV = v
	ai = v
aI:
	cn = m.G1
	if cn == 2 {
		goto aJ
	}
	G = v
aK:
	cu = m.G1
	if cu == 0 {
		goto aL
	}
	aj = aU
	f = aV
aM:
	cy = m.G1
	if cy == 0 {
		goto aN
	}
	H = aj
aO:
	cz = m.G1
	aX = 0
	if base.B2i32(cz == aX)|base.B2i32(G == aX) != 0 {
		goto aP
	}
	I = H
aQ:
	cC = m.G1
	if cC == 0 {
		goto aR
	}
	J = ai
aS:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(G == 1) != 0 {
		goto aT
	}
	ak = p
aU:
	cH = m.G1
	if cH == 0 {
		goto aV
	}
	al = x
	am = ak
	an = I
aW:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(G == 2) != 0 {
		goto aX
	}
i:
	cN = m.G1
	if cN == 0 {
		goto aY
	}
j:
	a0 = 1
	cX = m.G1
	if cX == a0 {
		g = c
		h = u
		i = n
		j = a0
		goto a
	}
	goto z
aH:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = ci
	p = cm
	aU = cj
	aV = ck
	ai = cl
	goto aI
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = as
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ar
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto j
aJ:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = ct
	goto aK
aL:
	cv = m.G0
	aW = cv - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	cw = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aj = base.B2i32(cx&-3 == 0)
	f = aW
	goto aM
aN:
	if aj != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	H = f + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	cA = Fn8830(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ao = x
		ap = p
		aq = H
		ar = ai
		as = 0
		goto c
	}
	I = cA
	goto aQ
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = cD
	goto aS
aT:
	m.StepsLeft = b - 1
	cF = Fn4000(m, 0, I, J, x, p)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cG = m.G1
	if cG == aY {
		ao = x
		ap = p
		aq = I
		ar = J
		as = aY
		goto c
	}
	ak = cF
	goto aU
aV:
	cI = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	cJ = *(*int32)(unsafe.Add(a, _consts[18]))
	al = cI
	am = cJ
	an = f + 12
	goto aW
aX:
	aZ = 1
	m.StepsLeft = b - 1
	cL = Fn8712(m, al, am, aZ, an)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aZ {
		ao = al
		ap = am
		aq = an
		ar = J
		as = 2
		goto c
	}
	goto i
aY:
	m.G0 = f + 16
	goto j
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	K = c + 20
	z = c0
	goto B
C:
	m.StepsLeft = b - 1
	c2 = m.T0[z].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = K
		i = z
		j = 2
		goto a
	}
	L = c2
	goto D
E:
	if L != 0 {
		T = L
		aD = z
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934593
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = a1
	N = base.B2i32(a1 == 2)
	goto F
G:
	if N != 0 {
		av = k
		aw = N
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at != 0 {
		av = k
		aw = at
		goto e
	}
	O = at
	goto H
I:
	m.StepsLeft = b - 1
	c7 = Fn7528(m, k, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = c
		h = k
		i = O
		j = 3
		goto a
	}
	au = c7
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = a2
	P = base.B2i32(a2 == 2)
	goto N
O:
	if P != 0 {
		aB = l
		aC = P
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if az != 0 {
		aB = l
		aC = az
		goto f
	}
	Q = az
	goto P
Q:
	m.StepsLeft = b - 1
	de = Fn7528(m, l, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = c
		h = l
		i = Q
		j = 4
		goto a
	}
	aA = de
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto U
V:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	R = c + 20
	A = dk
	goto W
X:
	m.StepsLeft = b - 1
	dm = m.T0[A].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		g = c
		h = R
		i = A
		j = 5
		goto a
	}
	S = dm
	goto Y
Z:
	if S != 0 {
		aE = c
		aF = S
		a5 = A
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return
ab:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = dq
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1350(m, T, U)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = U
		h = T
		i = aD
		j = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	aG = dv
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1350(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = aG
		h = aF
		i = a5
		j = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, aS, c, A, h, ag int32
	var i, aT, aU, aV, aW, aX, aY, aZ, g, a0, a1, J, a2, ah, a3, a4 int32
	var O, a5, j, a6, a7, ai, aj, P, k, l, a8, K, Q, R, a9, ak int32
	var ba, bb, al, bc, am, S, an, e, bd, ao, be, bf, bg, bh, bi, T int32
	var bj, bk, d, ap, bl, bm, bn, bo, bp, bq, br, v, bs, U, bt, bu int32
	var aq, ar, V, bv, as, bw, bx, at, by, bz, w, bA, bB, au, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, av, bL, bM, aw, bN, B, C, bO, bP int32
	var bQ, bR, bS, bT, W, bU, bV, bW, bX, bY, bZ, b0, b1, ax, ay, b2 int32
	var az, b3, b4, aA, b5, b6, aB, aC, b7, X, Y, Z, b8, b9, L, ca int32
	var cb, cc, x, D, E, F, cd, ce, cf, aD, aE, aF, aG, cg, ch, aa int32
	var ci, cj, ck, n, o, p, q, r, cl, cm, cn, co, cp, cq, y, cr int32
	var cs, ct int32
	var cu, f, cv, s, cw, cx, ab, ac, cy, ad, ae, aH, cz, G, z, N float64
	var af, H, aI, t float64
	I = 0
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	c = l0
	A = l1
	h = I
	ag = I
	i = I
	f = float64(0)
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	g = I
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	J = ag
j:
	a2 = m.G1
	ah = 0
	if base.B2i32(a2 == ah)|base.B2i32(g == ah) != 0 {
		goto k
	}
	O = J
l:
	a5 = m.G1
	if a5 != 0 {
		goto m
	}
	j = base.B2i32(O == 0)
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	P = h
	k = j
	l = i
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	R = P
r:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	al = R
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	e = al
x:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	N = f
z:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = base.B2i32(4 < uint32(b0-b1))
B:
	if ax != 0 {
		goto C
	}
	ay = 1
D:
	if ay != 0 {
		goto E
	}
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	X = e
	Y = k
	Z = l
	af = N
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	L = c
J:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cc = m.G1
	if cc == 0 {
		goto M
	}
	x = L
	D = X
	E = Y
	F = Z
	H = af
d:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	cf = m.G1
	if cf == 0 {
		goto P
	}
	aD = x
	aE = D
	aF = E
	aG = F
	aI = H
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	aa = aD
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cu = *(*float64)(unsafe.Add(a, uint32(u)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aO
	A = aS
	h = aP
	ag = aQ
	i = aR
	f = cu
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = r
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(y)+20)) = t
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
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
	a1 = *(*int32)(unsafe.Add(a, _consts[19]))
	J = a1
	goto j
k:
	m.StepsLeft = b - 1
	a3 = Fn6075(m, A, J)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		n = c
		o = h
		p = J
		q = i
		t = f
		r = 0
		goto a
	}
	O = a3
	goto l
m:
	j = O
	goto n
o:
	if j != 0 {
		X = h
		Y = j
		Z = i
		af = f
		goto H
	}
	if c == 0 {
		x = c
		D = h
		E = j
		F = i
		H = f
		goto d
	}
	if c&3 != 0 {
		x = c
		D = h
		E = j
		F = i
		H = f
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		x = c
		D = h
		E = j
		F = i
		H = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = ai & -2
	P = aj
	k = aj
	l = ai
	goto p
q:
	K = P
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17924852 {
		al = K
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if Q != 0 {
		K = Q
		goto W
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, k, 17924852)
	a = m.M
	b = m.StepsLeft
	ak = 1
	ba = m.G1
	if ba == ak {
		n = c
		o = R
		p = k
		q = l
		t = f
		r = ak
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	am = c + 20
	if l&1 == 0 {
		goto X
	}
	an = am
Y:
	e = an
	goto x
X:
	S = *(*int32)(unsafe.Add(a, uint32(am)))
	if S == 0 {
		aD = c
		aE = S
		aF = k
		aG = l
		aI = f
		goto Q
	}
	an = S
	goto Y
y:
	ao = 0
	be = m.G1
	if be == 2 {
		goto Z
	}
	d = A
	ap = ao
	s = float64(0)
aa:
	bl = m.G1
	if bl == 2 {
		goto ab
	}
	v = ao
ac:
	bs = m.G1
	if bs != 0 {
		goto ad
	}
	U = base.B2i32(d == 0)
ae:
	bt = m.G1
	if bt == 0 {
		goto af
	}
	V = U
ag:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(v == as) != 0 {
		goto ah
	}
ai:
	bx = m.G1
	if bx == 0 {
		goto aj
	}
	at = V
ak:
	by = m.G1
	if by == 0 {
		goto al
	}
	w = at
am:
	bA = m.G1
	if bA == 0 {
		goto an
	}
ao:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(v == 1) != 0 {
		goto ap
	}
	ab = s
aq:
	bD = m.G1
	if bD == 0 {
		goto ar
	}
	ac = ab
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(v == 2) != 0 {
		goto at
	}
	ad = ac
au:
	bG = m.G1
	if bG == 0 {
		goto av
	}
	ae = ad
aw:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 3) != 0 {
		goto ax
	}
ay:
	bJ = m.G1
	if bJ == 0 {
		goto az
	}
	aH = ae
aA:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(v == 4) != 0 {
		goto aB
	}
	aw = d
aC:
	bN = m.G1
	if bN == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		n = c
		o = e
		p = k
		q = l
		t = f
		r = 2
		goto a
	}
	N = z
	goto z
Z:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cv = *(*float64)(unsafe.Add(a, uint32(T)+8))
	d = bj
	ap = bk
	s = cv
	goto aa
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = C
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	z = float64(0)
	goto b
ab:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto ac
ad:
	U = ap
	goto ae
af:
	if U == 0 {
		goto aE
	}
aF:
	aq = 0
	ar = base.B2i32(d&1 == aq)
	if ar == aq {
		goto aG
	}
	V = ar
	goto ag
aE:
	bu = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		at = bu
		goto ak
	}
	goto aF
aG:
	z = base.F64_convert_i32_s(d >> 1)
	goto b
ah:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		B = V
		G = s
		C = 0
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bz&31 - 4
	goto am
an:
	switch w {
	case 0:
		goto aH
	case 1:
		ae = s
		goto aw
	default:
		aH = s
		goto aA
	case 6:
	case 11:
		ac = s
		goto as
	}
	goto ao
aH:
	cw = *(*float64)(unsafe.Add(a, uint32(d+12)))
	z = cw
	goto b
ap:
	m.StepsLeft = b - 1
	cx = Fn3300(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		B = w
		G = s
		C = au
		goto c
	}
	ab = cx
	goto aq
ar:
	z = ab
	goto b
at:
	m.StepsLeft = b - 1
	cy = Fn6115(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = w
		G = ac
		C = 2
		goto c
	}
	ad = cy
	goto au
av:
	z = ad
	goto b
ax:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		B = w
		G = ae
		C = 3
		goto c
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	av = 4
	m.StepsLeft = b - 1
	bL = Fn6094(m, d, av, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		B = w
		G = aH
		C = av
		goto c
	}
	aw = bL
	goto aC
aD:
	cz = *(*float64)(unsafe.Add(a, uint32(aw+12)))
	z = cz
	goto b
A:
	ax = A
	goto B
C:
	ay = bY
	goto D
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 3) != 0 {
		goto aI
	}
aJ:
	goto F
aI:
	az = 1
	m.StepsLeft = b - 1
	Fn1428(m, e, 0, 5, az)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == az {
		n = c
		o = e
		p = k
		q = l
		t = N
		r = 3
		goto a
	}
	goto aJ
G:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA + 1
	b5 = 202
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = base.I32_reinterpret_f32(base.F32_demote_f64(N))
	aC = 16711935
	*(*int32)(unsafe.Add(a, uint32(b6))) = base.I32_rotr(aB, int32(24))&aC | base.I32_rotr(aB&aC, int32(8))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b7 + 4
	m.StepsLeft = b
	return c
I:
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = b9
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16908189, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = L
		o = X
		p = Y
		q = Z
		t = af
		r = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16828834)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = x
		o = D
		p = E
		q = F
		t = H
		r = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = ch
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = aa
		o = aE
		p = aF
		q = aG
		t = aI
		r = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1556(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, as, at, au, av, aw, D, ax, ay, az, e, n, T, aA, aB, aC int32
	var aD, aE, aF, aG, d, aH, o, U, aI, b, p, aJ, V, aK, aL, aM int32
	var aN, aO, aP, aQ, q, aR, aS, aT, aU, aV, aW, aX, E, aY, W, aZ int32
	var a0, r, a1, a2, X, a3, Y, a4, Z, aa, a5, a6, a7, a8, a9, ab int32
	var ba, bb, bc, bd, be, ac, bf, s, bg, ad, bh, f, bi, bj, ae, bk int32
	var t, bl, F, bm, bn, bo, bp, bq, u, br, bs, bt, bu, G, g, af int32
	var ag, bv, bw, bx, by, bz, bA, bB, H, bC, bD, ah, bE, h, I, bF int32
	var ai, bG, bH, J, bI, v, bJ, K, bK, bL, aj, bM, ak, al, bN, bO int32
	var bP, bQ, bR, bS, w, bT, bU, bV, am, bW, i, an, bX, x, bY, bZ int32
	var b0, b1, b2, b3, L, b4, b5, b6, y, z, N, b7, b8, b9, ca, cb int32
	var cc, cd, A, ce, ao, cf, cg, B, ch, ap, ci, cj, ck, cl, cm, O int32
	var P, cn, co, cp, cq, cr, cs, Q, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, R, cF, cG, cH, cI, cJ, cK, cL, cM, aq, cN, cO int32
	var cP, cQ, cR, cS, cT, ar, cU, cV, cW, cX, cY, cZ, c0, j, k, l int32
	var c1, c2, c3, c4, c5, c6, S, c7, c8, c9 int32
	_ = ck
	C = 0
	as = m.G1
	if as == 2 {
		goto i
	}
	e = l0
	n = l1
	T = C
j:
	aA = m.G1
	if aA == 2 {
		goto k
	}
	d = C
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	o = T
	U = C
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	p = o
p:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(d == V) != 0 {
		goto q
	}
	s = p
r:
	bg = m.G1
	if base.B2i32(bg == 0)&base.B2i32(s != 2) != 0 {
		f = s
		goto s
	}
	ad = s
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	f = ad
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	t = e
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	i = f
y:
	an = 1
	bX = m.G1
	if bX != 0 {
		goto z
	}
	x = n<<(uint(an)%32) | an
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	m.StepsLeft = c
	return
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)+4))
	az = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e = ax
	n = ay
	T = az
	goto j
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = l
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	m.StepsLeft = c
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	d = aG
	goto l
m:
	o = 16839256
	U = n & 255
	goto n
o:
	switch U {
	case 0:
		ad = o
		goto t
	case 1:
		b = o
		goto a
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 9:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	case 18:
		goto W
	case 19:
		goto X
	case 20:
		goto Y
	case 21:
		goto Z
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	default:
	}
	b = 16839278
a:
	p = b
	goto p
ae:
	b = 16839066
	goto a
ad:
	b = 16839097
	goto a
ac:
	b = 16838783
	goto a
ab:
	b = 16838808
	goto a
aa:
	b = 16839148
	goto a
Z:
	b = 16839041
	goto a
Y:
	b = 16838989
	goto a
X:
	b = 16838754
	goto a
W:
	b = 16839016
	goto a
V:
	b = 16839203
	goto a
U:
	b = 16838577
	goto a
T:
	b = 16838896
	goto a
S:
	b = 16838869
	goto a
R:
	b = 16838923
	goto a
Q:
	b = 16839121
	goto a
P:
	b = 16838700
	goto a
O:
	b = 16839235
	goto a
N:
	b = 16838726
	goto a
M:
	b = 16838649
	goto a
L:
	b = 16838624
	goto a
K:
	b = 16839178
	goto a
J:
	b = 16838601
	goto a
I:
	b = 16838676
	goto a
H:
	b = 16838840
	goto a
G:
	b = 16838946
	goto a
q:
	aK = m.G1
	if aK == 2 {
		goto af
	}
	q = p
ag:
	aR = m.G1
	if aR == 2 {
		goto ah
	}
	E = 0
ai:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(E == W) != 0 {
		goto aj
	}
	r = q
ak:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
	Y = r
am:
	a4 = m.G1
	if a4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G1
	if bf == 1 {
		j = e
		k = p
		l = 0
		goto b
	}
	s = ac
	goto r
af:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = aQ
	goto ag
e:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + ab
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + ab
	ac = 0
	goto d
ah:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto ai
aj:
	m.StepsLeft = c - 1
	aZ = Fn7547(m, q)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		Z = q
		aa = 0
		goto e
	}
	r = aZ
	goto ak
al:
	m.StepsLeft = c - 1
	a2 = Fn8435(m, r)
	a = m.M
	c = m.StepsLeft
	X = 1
	a3 = m.G1
	if a3 == X {
		Z = r
		aa = X
		goto e
	}
	Y = a2
	goto am
an:
	ac = Y
	goto d
u:
	m.StepsLeft = c
	return
v:
	m.StepsLeft = c - 1
	bj = Fn1735(m, e)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bk = m.G1
	if bk == ae {
		j = e
		k = f
		l = ae
		goto b
	}
	t = bj
	goto w
x:
	F = 0
	bm = m.G1
	if bm == 2 {
		goto ao
	}
	G = f
	g = t
	af = F
	ag = F
ap:
	bv = m.G1
	if bv == 2 {
		goto aq
	}
	H = F
ar:
	bC = m.G1
	if bC == 0 {
		goto as
	}
	h = af
	I = ag
at:
	bF = m.G1
	ai = 0
	if base.B2i32(bF == ai)|base.B2i32(H == ai) != 0 {
		goto au
	}
	J = g
av:
	bI = m.G1
	if bI == 0 {
		goto aw
	}
	v = J
ax:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(H == 1) != 0 {
		goto ay
	}
	aj = v
az:
	bM = m.G1
	if bM == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		j = t
		k = f
		l = 2
		goto b
	}
	i = am
	goto y
ao:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = br
	g = bu
	af = bs
	ag = bt
	goto ap
g:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = al
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	am = 0
	goto f
aq:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	H = bB
	goto ar
as:
	bD = m.G0
	ah = bD - 16
	m.G0 = ah
	m.StepsLeft = c - 1
	bE = Fn9840(m, g)
	a = m.M
	c = m.StepsLeft
	h = ah
	I = bE
	goto at
au:
	m.StepsLeft = c - 1
	bG = Fn7543(m, g, I)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ak = g
		al = 0
		goto g
	}
	J = bG
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	v = h + 12
	goto ax
ay:
	K = 1
	m.StepsLeft = c - 1
	bK = Fn6087(m, K, v, G)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == K {
		ak = v
		al = K
		goto g
	}
	aj = bK
	goto az
aA:
	m.G0 = h + 16
	am = aj
	goto f
z:
	x = t
	goto A
B:
	bZ = m.G1
	if bZ == 2 {
		goto aB
	}
	y = i
	z = 16885911
	N = x
aC:
	b7 = m.G1
	if b7 == 2 {
		goto aD
	}
	A = 0
aE:
	ce = m.G1
	ao = 0
	if base.B2i32(ce == ao)|base.B2i32(A == ao) != 0 {
		goto aF
	}
	B = z
aG:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(A == 1) != 0 {
		goto aH
	}
aI:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(A == 2) != 0 {
		goto aJ
	}
aK:
	cm = m.G1
	if cm == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cw = m.G1
	if cw == 1 {
		j = x
		k = i
		l = 3
		goto b
	}
	goto C
aB:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	y = b4
	z = b5
	N = b6
	goto aC
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	goto h
aD:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	A = cd
	goto aE
aF:
	m.StepsLeft = c - 1
	cf = Fn7940(m, z)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		O = z
		P = 0
		goto c
	}
	B = cf
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn8498(m, y)
	a = m.M
	c = m.StepsLeft
	ap = 1
	ci = m.G1
	if ci == ap {
		O = B
		P = ap
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = c - 1
	ck = Fn8501(m, y, B, N)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		O = B
		P = 2
		goto c
	}
	goto aK
D:
	cy = m.G1
	if cy == 2 {
		goto aL
	}
	R = i
aM:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aN
	}
	aq = 0
aO:
	if base.B2i32(cF == 0)|base.B2i32(aq == 0) != 0 {
		goto aP
	}
aQ:
	cO = m.G1
	if cO == 0 {
		goto aR
	}
aS:
	cZ = m.G1
	if cZ == 1 {
		j = x
		k = i
		l = 4
		goto b
	}
	goto E
aL:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	R = cE
	goto aM
aT:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + ar
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = R
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + ar
	goto aS
aN:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aq = cM
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn4134(m, R, 6, 10)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, ar, as, at, au, av, B, aw, ax, ay, S, d, n, az, aA, aB int32
	var aC, aD, aE, aF, e, aG, o, T, aH, b, p, aI, U, aJ, aK, aL int32
	var aM, aN, aO, aP, q, aQ, aR, aS, aT, aU, aV, aW, C, aX, V, aY int32
	var aZ, r, a0, a1, W, a2, X, a3, Y, Z, a4, a5, a6, a7, a8, aa int32
	var a9, ba, bb, bc, bd, ab, be, s, bf, ac, bg, t, bh, D, bi, bj int32
	var bk, bl, bm, u, bn, bo, bp, bq, E, g, ad, ae, br, bs, bt, bu int32
	var bv, bw, bx, F, by, bz, af, bA, h, G, bB, ag, bC, bD, H, bE int32
	var v, bF, I, bG, bH, ah, bI, ai, aj, bJ, bK, bL, bM, bN, bO, w int32
	var bP, bQ, bR, ak, al, bS, f, am, bT, i, bU, bV, bW, bX, bY, bZ int32
	var J, b0, b1, b2, x, y, K, b3, b4, b5, b6, b7, b8, b9, z, ca int32
	var an, cb, cc, A, cd, ao, ce, cf, cg, ch, ci, L, N, cj, ck, cl int32
	var cm, cn, co, O, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, P, cD, cE, cF, cG, cH, cI, cJ, cK, ap, cL, cM, cN, cO int32
	var cP, cQ, cR, aq, cS, cT, cU, cV, cW, cX, cY, j, k, l, cZ, c0 int32
	var c1, c2, c3, c4, Q, c5, c6, c7 int32
	_ = cg
	R = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	S = l0
	d = l1
	n = l2
j:
	az = m.G1
	if az == 2 {
		goto k
	}
	e = R
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	o = S
	T = R
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	p = o
p:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto q
	}
	s = p
r:
	bf = m.G1
	if base.B2i32(bf == 0)&base.B2i32(s != 2) != 0 {
		t = s
		goto s
	}
	ac = s
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	t = ac
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	f = t
w:
	am = 1
	bT = m.G1
	if bT != 0 {
		goto x
	}
	i = d<<(uint(am)%32) | am
y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	m.StepsLeft = c
	return
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+8))
	S = aw
	d = ax
	n = ay
	goto j
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = l
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	m.StepsLeft = c
	return
k:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto l
m:
	o = 16839256
	T = d & 255
	goto n
o:
	switch T {
	case 0:
		ac = o
		goto t
	case 1:
		b = o
		goto a
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 9:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	case 18:
		goto W
	case 19:
		goto X
	case 20:
		goto Y
	case 21:
		goto Z
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	default:
	}
	b = 16839278
a:
	p = b
	goto p
ae:
	b = 16839066
	goto a
ad:
	b = 16839097
	goto a
ac:
	b = 16838783
	goto a
ab:
	b = 16838808
	goto a
aa:
	b = 16839148
	goto a
Z:
	b = 16839041
	goto a
Y:
	b = 16838989
	goto a
X:
	b = 16838754
	goto a
W:
	b = 16839016
	goto a
V:
	b = 16839203
	goto a
U:
	b = 16838577
	goto a
T:
	b = 16838896
	goto a
S:
	b = 16838869
	goto a
R:
	b = 16838923
	goto a
Q:
	b = 16839121
	goto a
P:
	b = 16838700
	goto a
O:
	b = 16839235
	goto a
N:
	b = 16838726
	goto a
M:
	b = 16838649
	goto a
L:
	b = 16838624
	goto a
K:
	b = 16839178
	goto a
J:
	b = 16838601
	goto a
I:
	b = 16838676
	goto a
H:
	b = 16838840
	goto a
G:
	b = 16838946
	goto a
q:
	aJ = m.G1
	if aJ == 2 {
		goto af
	}
	q = p
ag:
	aQ = m.G1
	if aQ == 2 {
		goto ah
	}
	C = 0
ai:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(C == V) != 0 {
		goto aj
	}
	r = q
ak:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(C == 1) != 0 {
		goto al
	}
	X = r
am:
	a3 = m.G1
	if a3 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	be = m.G1
	if be == 1 {
		j = p
		k = d
		l = 0
		goto b
	}
	s = ab
	goto r
af:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	q = aP
	goto ag
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + aa
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + aa
	ab = 0
	goto d
ah:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	C = aW
	goto ai
aj:
	m.StepsLeft = c - 1
	aY = Fn7547(m, q)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = q
		Z = 0
		goto e
	}
	r = aY
	goto ak
al:
	m.StepsLeft = c - 1
	a1 = Fn8435(m, r)
	a = m.M
	c = m.StepsLeft
	W = 1
	a2 = m.G1
	if a2 == W {
		Y = r
		Z = W
		goto e
	}
	X = a1
	goto am
an:
	ab = X
	goto d
u:
	m.StepsLeft = c
	return
v:
	D = 0
	bi = m.G1
	if bi == 2 {
		goto ao
	}
	E = t
	g = n
	ad = D
	ae = D
ap:
	br = m.G1
	if br == 2 {
		goto aq
	}
	F = D
ar:
	by = m.G1
	if by == 0 {
		goto as
	}
	h = ad
	G = ae
at:
	bB = m.G1
	ag = 0
	if base.B2i32(bB == ag)|base.B2i32(F == ag) != 0 {
		goto au
	}
	H = g
av:
	bE = m.G1
	if bE == 0 {
		goto aw
	}
	v = H
ax:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(F == 1) != 0 {
		goto ay
	}
	ah = v
az:
	bI = m.G1
	if bI == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = 1
	bS = m.G1
	if bS == al {
		j = t
		k = d
		l = al
		goto b
	}
	f = ak
	goto w
ao:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	E = bn
	g = bq
	ad = bo
	ae = bp
	goto ap
g:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = E
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ak = 0
	goto f
aq:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	F = bx
	goto ar
as:
	bz = m.G0
	af = bz - 16
	m.G0 = af
	m.StepsLeft = c - 1
	bA = Fn9840(m, g)
	a = m.M
	c = m.StepsLeft
	h = af
	G = bA
	goto at
au:
	m.StepsLeft = c - 1
	bC = Fn7543(m, g, G)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ai = g
		aj = 0
		goto g
	}
	H = bC
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	v = h + 12
	goto ax
ay:
	I = 1
	m.StepsLeft = c - 1
	bG = Fn6087(m, I, v, E)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == I {
		ai = v
		aj = I
		goto g
	}
	ah = bG
	goto az
aA:
	m.G0 = h + 16
	ak = ah
	goto f
x:
	i = d
	goto y
z:
	bV = m.G1
	if bV == 2 {
		goto aB
	}
	x = f
	y = 16885911
	K = i
aC:
	b3 = m.G1
	if b3 == 2 {
		goto aD
	}
	z = 0
aE:
	ca = m.G1
	an = 0
	if base.B2i32(ca == an)|base.B2i32(z == an) != 0 {
		goto aF
	}
	A = y
aG:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(z == 1) != 0 {
		goto aH
	}
aI:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(z == 2) != 0 {
		goto aJ
	}
aK:
	ci = m.G1
	if ci == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cs = m.G1
	if cs == 1 {
		j = f
		k = i
		l = 2
		goto b
	}
	goto A
aB:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	x = b0
	y = b1
	K = b2
	goto aC
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = N
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto h
aD:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	z = b9
	goto aE
aF:
	m.StepsLeft = c - 1
	cb = Fn7940(m, y)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		L = y
		N = 0
		goto c
	}
	A = cb
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn8498(m, x)
	a = m.M
	c = m.StepsLeft
	ao = 1
	ce = m.G1
	if ce == ao {
		L = A
		N = ao
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = c - 1
	cg = Fn8501(m, x, A, K)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		L = A
		N = 2
		goto c
	}
	goto aK
B:
	m.StepsLeft = c - 1
	Fn1671(m, n)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = f
		k = i
		l = 3
		goto b
	}
	goto C
D:
	cw = m.G1
	if cw == 2 {
		goto aL
	}
	P = f
aM:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto aN
	}
	ap = 0
aO:
	if base.B2i32(cD == 0)|base.B2i32(ap == 0) != 0 {
		goto aP
	}
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
aS:
	cX = m.G1
	if cX == 1 {
		j = f
		k = i
		l = 4
		goto b
	}
	goto E
aL:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	P = cC
	goto aM
aT:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aq
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = P
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aq
	goto aS
aN:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ap = cK
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn4134(m, P, 6, 10)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1723(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, V, W, X, Y, Z, k, aa, ab, ac, ad, e, D, l, E, ae int32
	var af, ag, ah, ai, aj, ak, f, al, am, an, n, b, ao, F, t, ap int32
	var G, aq, ar, H, as, at, o, au, av, u, aw, I, J, v, ax, ay int32
	var K, az, w, aA, L, aB, N, O, x, aC, P, d, y, aD, p, aE int32
	var aF, aG, aH, aI, aJ, Q, R, z, aK, aL, aM, A, aN, aO, q, aP int32
	var aQ, r, aR, aS, aT, B, aU, aV, aW, aX, aY, S, T, U, aZ, a0 int32
	var C, a1, a2, a3, a4, a5, a6, g, h, i, a7, a8, a9, ba, bb, bc int32
	var s, bd, be, bf int32
	_, _ = aV, aX
	j = 0
	V = m.G1
	if V == 2 {
		goto f
	}
	e = l0
	D = j
	l = j
	E = j
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	f = j
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	n = D
	b = E
k:
	ao = m.G1
	if n != 0 {
		goto l
	}
	F = 1
m:
	t = 0
	ap = m.G1
	if base.B2i32(ap == t)|base.B2i32(f == t) != 0 {
		goto n
	}
	G = t
o:
	if G != 0 {
		goto p
	}
	H = n
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	o = H
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	u = o
u:
	aw = m.G1
	if aw|u == 0 {
		goto v
	}
	v = u
w:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	w = v
y:
	aA = m.G1
	if aA == 0 {
		x = w
		goto c
	}
	L = w
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	O = L
B:
	x = O
c:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	d = x
	y = l
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	p = y
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	z = p
H:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	aM = m.G1
	if aM == 0 {
		goto b
	}
	A = z
d:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	q = A
L:
	aP = m.G1
	if aP == 0 {
		goto M
	}
	r = q
N:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	B = r
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	T = B
R:
	U = T
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	C = U
U:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto W
	}
e:
	a4 = m.G1
	if a4 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aa
	D = ad
	l = ab
	E = ac
	goto g
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = i
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = c
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+151)))
	n = base.B2i32(an != 2)
	b = am
	goto k
l:
	F = ao
	goto m
n:
	G = F
	goto o
p:
	m.StepsLeft = c - 1
	aq = Fn1788(m, e)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		g = n
		h = l
		i = 0
		goto a
	}
	H = aq
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(e)+32))
	o = base.B2i32(at < 0)
	goto s
t:
	if o != 0 {
		x = o
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+312))
	u = av
	goto u
v:
	I = *(*int32)(unsafe.Add(a, uint32(e)+124))
	J = base.B2i32(I == 0)
	if I == 0 {
		L = J
		goto z
	}
	v = J
	goto w
x:
	m.StepsLeft = c - 1
	ay = Fn1721(m, e)
	a = m.M
	c = m.StepsLeft
	K = 1
	az = m.G1
	if az == K {
		g = v
		h = l
		i = K
		goto a
	}
	w = ay
	goto y
A:
	N = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = N
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(e)+124))
	d = P
	y = base.B2i32(P == 0)
	goto D
E:
	if y != 0 {
		goto e
	}
	p = base.B2i32(b == 0)
	goto F
G:
	if p != 0 {
		A = p
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aF) <= uint32(d) {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aG) <= uint32(d) {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(aI)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		goto b
	}
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+552))
	R = base.B2i32(Q == 0)
	if Q == 0 {
		A = R
		goto d
	}
	z = R
	goto H
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	goto b
I:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = d
		h = z
		i = 2
		goto a
	}
	goto J
K:
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	q = base.B2i32(aO == 0)
	goto L
M:
	if q != 0 {
		U = q
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	r = aQ
	goto N
O:
	m.StepsLeft = c - 1
	aS = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = d
		h = r
		i = 3
		goto a
	}
	B = aS
	goto P
Q:
	aV = 18699368
	aW = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aW - B
	aX = 18699404
	aY = *(*int32)(unsafe.Add(a, _consts[24]))
	S = aY - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = S
	T = S
	goto R
T:
	a0 = *(*int32)(unsafe.Add(a, _consts[21]))
	C = a0
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = d
		h = C
		i = 4
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 0
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c
	return a5 & a6
}
func Fn1769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, az, aA, aB, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, e, q int32
	var aa, ab, ac, ad, ae, aL, aM, aN, aO, aP, aQ, aR, l, aS, aT, af int32
	var ag, ah, ai, r, P, Q, f, n, aU, aj, aV, aW, s, t, u, aX int32
	var ak, aY, aZ, v, a0, a1, w, R, a2, al, a3, a4, x, y, a5, a6 int32
	var am, a7, S, a8, an, ao, a9, ba, ap, T, aq, bb, bc, o, z, A int32
	var B, bd, be, bf, ar, bg, as, bh, bi, U, V, bj, bk, bl, at, C int32
	var bm, au, av, bn, aw, j, bo, D, E, F, G, H, bp, bq, br, bs int32
	var bt, bu, d, bv, bw, bx int32
	var I, by, bz, bA, bB, W, ax, X, Y, bC, J, ay, p, K, g, h int64
	var k, bD, Z, L, N, O int64
	i = 0
	I = 0
	az = m.G1
	if az == 2 {
		goto c
	}
	e = l0
	q = l1
	aa = i
	ab = i
	ac = i
	ad = i
	ae = i
	W = I
	ax = I
	X = I
	Y = I
d:
	aL = m.G1
	if aL == 2 {
		goto e
	}
	l = i
f:
	aS = m.G1
	if aS == 0 {
		goto g
	}
	r = aa
	P = ab
	Q = ac
	f = ad
	n = ae
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	s = r
	t = P
	u = Q
	J = ax
j:
	aX = m.G1
	ak = 0
	if base.B2i32(aX == ak)|base.B2i32(l == ak) != 0 {
		goto k
	}
	v = s
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	w = v
	R = t
	g = W
	h = X
	k = Y
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	x = w
	y = R
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	S = x
r:
	a8 = m.G1
	if a8 == 0 {
		C = S
		goto s
	}
	an = S
	ao = y
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	o = an
	z = ao
	A = u
	B = n
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	ar = z
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	U = ar
	V = A
	Z = g
z:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
	at = o
B:
	C = at
s:
	bm = m.G1
	if C != 0 {
		goto C
	}
	au = 1
D:
	if au == 0 {
		j = C
		goto a
	}
	av = C
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	aw = av
G:
	j = aw
a:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 60
	aD = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int64)(unsafe.Add(a, uint32(c)+36))
	bA = *(*int64)(unsafe.Add(a, uint32(c)+44))
	bB = *(*int64)(unsafe.Add(a, uint32(c)+52))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aE
	q = aK
	aa = aF
	ab = aG
	ac = aH
	ad = aI
	ae = aJ
	W = by
	ax = bz
	X = bA
	Y = bB
	goto d
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = H
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = O
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 60
	m.StepsLeft = b
	return 0
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto f
g:
	aT = m.G0
	af = aT - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 0
	r = ai
	P = ah
	Q = base.B2i32(ah == ai)
	f = af
	n = ag
	goto h
i:
	if Q != 0 {
		j = r
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	aV = base.B2i32(252 < uint32((aj-4)&255))
	if 252 < uint32((aj-4)&255) {
		j = r
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(e)+168))
	aW = *(*int32)(unsafe.Add(a, uint32(P)+24))
	s = f + 8
	t = aW
	u = aV
	J = bC
	goto j
k:
	m.StepsLeft = b - 1
	aY = m.T0[t].(func(*base.Module, int32, int32) int32)(m, n, s)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		D = s
		E = t
		F = u
		G = n
		L = W
		N = X
		O = Y
		H = 0
		goto b
	}
	v = aY
	goto l
m:
	ay = base.I64_extend32_s(J)
	p = ay * base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	if v != 0 {
		j = v
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	a1 = base.B2i32(K == p)
	if K == p {
		j = 0
		goto a
	}
	w = base.B2i32(K <= p)
	R = a1
	g = p
	h = ay
	k = K
	goto n
o:
	if w != 0 {
		an = w
		ao = R
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	x = al
	y = a4
	goto p
q:
	m.StepsLeft = b - 1
	a6 = m.T0[y].(func(*base.Module, int32, int64) int32)(m, x, g)
	a = m.M
	b = m.StepsLeft
	am = 1
	a7 = m.G1
	if a7 == am {
		D = x
		E = y
		F = u
		G = n
		L = g
		N = h
		O = k
		H = am
		goto b
	}
	S = a6
	goto r
u:
	ba = base.B2i32(g < h+k)
	if g < h+k {
		av = ba
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+224))
	T = base.I32_wrap_i64(J)
	if T != 0 {
		goto I
	}
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	o = ap
	z = aq
	A = bc
	B = T
	goto v
I:
	base.MemoryFill(m, ap, int32(0), T)
	goto J
w:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, 5, f)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		D = o
		E = z
		F = A
		G = B
		L = g
		N = h
		O = k
		H = 2
		goto b
	}
	ar = be
	goto x
y:
	bD = *(*int64)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	U = as
	V = bi
	Z = bD - h
	goto z
A:
	m.StepsLeft = b - 1
	bk = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, U, o, B, Z)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		D = o
		E = U
		F = V
		G = B
		L = Z
		N = h
		O = k
		H = 3
		goto b
	}
	at = bk
	goto B
C:
	au = bm
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	aw = 0
	goto G
H:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ae, af, ag, ah, ai, e, aj, ak, al, am, an, f, d, j, g int32
	var L, ao, ap, aq, ar, as, at, au, k, av, N, O, z, l, aw, n int32
	var ax, P, A, ay, Q, az, aA, aB, p, aC, B, aD, aE, R, aF, o int32
	var q, aG, r, aH, aI, aJ, S, T, C, D, c, aK, U, aL, E, V int32
	var aM, W, F, G, aN, aO, h, aP, aQ, H, aR, aS, aT, I, aU, X int32
	var aV, Y, aW, aX, aY, Z, aa, aZ, a0, ab, a1, a2, a3, a4, a5, a6 int32
	var s, t, u, v, w, a7, a8, a9, ba, bb, bc, i, bd, be, bf int32
	var bg, x, J, y, ac, ad int64
	K = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	f = l0
	d = l1
	x = l2
	j = l3
	g = l4
	L = K
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	k = K
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	y = x
	z = g
	l = L
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	n = z
k:
	ax = m.G1
	if n != 0 {
		goto l
	}
	P = 1
m:
	A = 0
	ay = m.G1
	if base.B2i32(ay == A)|base.B2i32(k == A) != 0 {
		goto n
	}
	Q = A
o:
	if Q != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	p = f
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	R = p
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	o = R
	q = n
w:
	aG = m.G1
	if aG != 0 {
		goto x
	}
	r = base.I32_wrap_i64(y)
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	C = o
	D = d
	c = q
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	E = C
	V = D
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	F = E
	G = V
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	h = F
I:
	aP = m.G1
	if aP == 0 {
		goto J
	}
	H = G
K:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	I = h
M:
	aU = m.G1
	if aU != 0 {
		goto N
	}
	ac = base.I64_extend_i32_s(I)
O:
	X = I
	ad = ac
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
	Z = X
R:
	aa = Z
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
U:
	a0 = m.G1
	if a0 == 0 {
		goto V
	}
c:
	a4 = m.G1
	if a4 == 0 {
		goto W
	}
a:
	m.StepsLeft = b
	return
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	d = an
	x = bg
	j = ak
	g = al
	L = am
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 28
	m.StepsLeft = b
	return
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
	switch g - 1 {
	case 0, 15:
		J = x
		O = g
		goto X
	default:
	}
	if g == 4 {
		goto Y
	}
	N = g
Z:
	J = x & -2
	O = N
X:
	y = J
	z = O
	l = base.B2i32(uint64(J) < 2147483648)
	goto i
Y:
	N = 2
	goto Z
j:
	if l != 0 {
		o = f
		q = z
		goto w
	}
	n = base.B2i32(4294967293 < uint32(j-1))
	goto k
l:
	P = ax
	goto m
n:
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = f
		t = d
		u = n
		v = l
		w = 0
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 18
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aB
	goto s
t:
	B = 1
	m.StepsLeft = b - 1
	aD = Fn1729(m, p, 16862758, -1, B, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == B {
		s = p
		t = d
		u = n
		v = l
		w = B
		goto b
	}
	R = aD
	goto u
v:
	m.StepsLeft = b
	return
x:
	r = l
	goto y
z:
	m.StepsLeft = b - 1
	Fn1800(m, o, d, r, q, j)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = o
		t = d
		u = q
		v = r
		w = 2
		goto b
	}
	goto A
B:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S)+16)))
	C = T
	D = base.B2i32(T&25090 != 2)
	c = S
	goto C
D:
	if D != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	aL = base.B2i32(U != 1)
	if U != 1 {
		goto a
	}
	E = base.B2i32(C&4096 == 0)
	V = aL
	goto E
F:
	if E != 0 {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = W
	G = base.B2i32(W != 1147)
	goto G
H:
	if G != 0 {
		aa = F
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = aO
	goto I
J:
	if h == 0 {
		X = h
		ad = 0
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	H = aQ
	goto K
L:
	m.StepsLeft = b - 1
	aS = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		s = h
		t = H
		u = c
		v = r
		w = 3
		goto b
	}
	I = aS
	goto M
N:
	ac = y
	goto O
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(uint64(base.I64_extend_i32_s(Y+1)) <= uint64(ad)) {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
		Z = aY
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+Y))) = uint8(aX)
	goto c
T:
	if aa == 1148 {
		goto c
	}
	goto a
V:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 <= ab {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+ab))) = uint8(a3)
	goto c
W:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a6 = a5 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a6)
	goto a
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, e, b, s, t, u, v, w, x int32
	var y, z, c, A, B, C, D, h, W, X, Y, Z, E, aa, i, ab int32
	var ac int32
	var F, G, H, I, J, K, L, N, ad, f, g, O, P, Q, R, S int64
	var T, U, V, ae, d, af int64
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	F = base.I64_extend_i32_u(j) & 255
	if 0 <= j {
		b = l1
		g = F
	} else {
		k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		G = base.I64_extend_i32_u(k&127) | F<<7&16256
		if 0 <= k {
			f = G
			e = l1 + 1
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			H = base.I64_extend_i32_u(l&127) | G<<7
			if 0 <= l {
				f = H
				e = l1 + 2
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				I = base.I64_extend_i32_u(n&127) | H<<7
				if 0 <= n {
					f = I
					e = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					J = base.I64_extend_i32_u(o&127) | I<<7
					if 0 <= o {
						f = J
						e = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						K = base.I64_extend_i32_u(p&127) | J<<7
						if 0 <= p {
							f = K
							e = l1 + 5
						} else {
							q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							L = base.I64_extend_i32_u(q&127) | K<<7
							if 0 <= q {
								f = L
								e = l1 + 6
							} else {
								r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								N = base.I64_extend_i32_u(r&127) | L<<7
								if 0 <= r {
									f = N
									e = l1 + 7
								} else {
									ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									f = ad&127 | N<<7
									e = l1 + 8
								}
							}
						}
					}
				}
			}
		}
		b = e
		g = f & 4294967295
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	O = base.I64_extend_i32_u(s) & 255
	if 0 <= s {
		d = O
		c = b + 1
	} else {
		t = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
		P = base.I64_extend_i32_u(t)&255 ^ O<<7
		if t < 0 {
			u = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
			Q = base.I64_extend_i32_u(u)&255 ^ P<<7
			if u < 0 {
				v = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
				R = base.I64_extend_i32_u(v)&255 ^ Q<<7 ^ 270548992
				if 0 <= v {
					d = R
					c = b + 4
				} else {
					w = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
					S = base.I64_extend_i32_u(w)&255 ^ R<<7 ^ 16384
					if 0 <= w {
						d = S
						c = b + 5
					} else {
						x = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
						T = base.I64_extend_i32_u(x)&255 ^ S<<7 ^ 16384
						if 0 <= x {
							d = T
							c = b + 6
						} else {
							y = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
							U = base.I64_extend_i32_u(y)&255 ^ T<<7 ^ 16384
							if 0 <= y {
								d = U
								c = b + 7
							} else {
								z = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
								V = base.I64_extend_i32_u(z)&255 ^ U<<7 ^ 16384
								if 0 <= z {
									d = V
									c = b + 8
								} else {
									ae = int64(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
									d = ae | V<<8 ^ 32768
									c = b + 9
								}
							}
						}
					}
				}
			} else {
				d = Q ^ 2113536
				c = b + 3
			}
		} else {
			d = P & 16383
			c = b + 2
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	A = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = A
	B = c + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	af = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint64(g) <= uint64(af) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(g)
		C = B - l1 + A
		if C&65532 != 0 {
			D = C
		} else {
			D = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(D)
		return
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Z = base.I32_rem_u_s(W-h, Y-4)
	E = h + Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aa < E {
		i = h
	} else {
		i = E
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = ab + i - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(ac)
	return
}
func Fn1985(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, e int32
	var aa, ab, ac, C, ad, h, i, aP, aQ, aR, aS, aT, aU, aV, r, aW int32
	var aX, D, ae, af, ag, j, s, c, k, aY, aZ, t, l, a0, ah, a1 int32
	var a2, n, a3, E, a4, ai, aj, ak, o, F, al, am, an, ao, ap, aq int32
	var ar, as, at, a5, a6, u, v, G, w, x, a7, a8, au, a9, H, ba int32
	var I, J, K, L, N, bb, bc, bd, av, be, bf, y, O, P, Q, bg int32
	var bh, bi, z, aw, bj, ax, p, bk, bl, ay, az, A, bm, R, S, T int32
	var U, V, W, bn, bo, bp, bq, br, bs, f, bt, bu, bv int32
	var bw, q, B, X, aA, Y, aB, bx, by, Z int64
	g = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	e = l0
	aa = g
	ab = g
	ac = g
	C = g
	ad = g
	h = g
	i = g
	q = 0
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	r = g
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	j = aa
	s = ab
	c = ac
	k = ad
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	t = s
	l = C
k:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(r == ah) != 0 {
		goto l
	}
	n = j
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	u = n
	v = t
	G = l
	w = h
	x = i
	B = q
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
	H = u
q:
	ba = m.G1
	if ba == 0 {
		p = H
		goto r
	}
	I = H
	J = v
	K = G
	L = w
	N = x
	X = B
c:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	y = I
	O = J
	P = K
	Q = L
	Y = X
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(r == 2) != 0 {
		goto u
	}
	z = y
v:
	if z != 522 {
		goto w
	}
	aw = 0
x:
	bj = m.G1
	if bj != 0 {
		goto y
	}
	ax = aw
z:
	p = ax
r:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	az = p
B:
	A = az
a:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 40
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aH
	aa = aO
	ab = aI
	ac = aJ
	C = aK
	ad = aL
	h = aM
	i = aN
	q = bw
	goto e
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = W
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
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
	r = aV
	goto g
h:
	aX = m.G0
	D = aX - 16
	m.G0 = D
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+232))
	j = ag
	s = base.B2i32(ag == af)
	c = ae
	k = D
	goto i
j:
	if s != 0 {
		I = j
		J = s
		K = C
		L = h
		N = i
		X = q
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = k + 12
	l = aZ
	goto k
l:
	m.StepsLeft = b - 1
	a1 = Fn1986(m, j, l, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		R = j
		S = t
		T = l
		U = h
		V = i
		Z = q
		W = 0
		goto b
	}
	n = a1
	goto m
n:
	if n != 0 {
		A = n
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = base.B2i32(E == 0)
	if E == 0 {
		I = n
		J = a4
		K = l
		L = h
		N = i
		X = q
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+66)))
	o = (ak | ak<<16) & 130560
	F = *(*int32)(unsafe.Add(a, uint32(c)+168))
	al = base.B2i32(F <= o)
	if al == 0 {
		goto D
	}
	ar = F
	as = al
E:
	at = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	u = a6
	v = ar
	G = as
	w = ai
	x = at
	B = base.I64_extend_i32_u(E-1)*base.I64_extend_i32_u(o|24) + 56
	goto o
D:
	am = F - o
	an = 0
	ao = base.B2i32(am == an)
	if ao == an {
		goto F
	}
	aq = ao
G:
	ar = o
	as = aq
	goto E
F:
	ap = o + ai
	base.MemoryFill(m, ap, int32(0), am)
	aq = ap
	goto G
p:
	m.StepsLeft = b - 1
	a8 = m.T0[u].(func(*base.Module, int32, int32, int32, int64) int32)(m, x, w, v, B)
	a = m.M
	b = m.StepsLeft
	au = 1
	a9 = m.G1
	if a9 == au {
		R = u
		S = v
		T = G
		U = w
		V = x
		Z = B
		W = au
		goto b
	}
	H = a8
	goto q
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int64)(unsafe.Add(a, uint32(c)+168))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+64))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	y = av
	O = bf
	P = base.I32_wrap_i64(aA)
	Q = bc
	Y = aA * base.I64_extend_i32_u(bd-1)
	goto t
u:
	m.StepsLeft = b - 1
	bh = m.T0[O].(func(*base.Module, int32, int32, int32, int64) int32)(m, y, Q, P, Y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		R = y
		S = O
		T = P
		U = Q
		V = N
		Z = Y
		W = 2
		goto b
	}
	z = bh
	goto v
w:
	aw = z
	goto x
y:
	ax = z
	goto z
A:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bl != 1 {
		A = p
		goto a
	}
	if p == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bx = *(*int64)(unsafe.Add(a, uint32(ay)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+120)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(ay)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+112)) = by
		az = 0
		goto B
	}
	aB = -1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aB
	A = p
	goto a
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return A
}
func Fn2015(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, az, b int32
	var K, H, o, L, N, O, p, aA, aB, aC, aD, aE, aF, aG, k, aH int32
	var aI, P, aJ, aK, aL, l, d, q, r, aM, aN, Q, aO, aP, n, aQ int32
	var R, aR, S, s, t, aS, T, h, i, U, V, aT, aU, W, aV, aW int32
	var aX, aY, j, u, aZ, X, a0, a1, a2, v, a3, Y, Z, w, x, a4 int32
	var a5, aa, I, a6, y, ab, ac, ad, ae, af, ag, ah, a7, a8, z, a9 int32
	var ba, bb, ai, aj, J, A, bc, bd, ak, be, bf, al, am, bg, B, C int32
	var D, E, F, G, bh, bi, bj, bk, bl, bm, g, bn, bo, bp int32
	e = 0
	an = m.G1
	if an == 2 {
		goto b
	}
	b = l0
	K = e
	H = e
	o = e
	L = e
	N = e
	O = e
	p = e
c:
	aA = m.G1
	if aA == 2 {
		goto d
	}
	k = e
e:
	aH = m.G1
	if aH == 0 {
		goto f
	}
	l = K
	d = L
	q = N
	r = O
g:
	aM = m.G1
	if aM|l == 0 {
		goto h
	}
	aN = m.G1
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(k == Q) != 0 {
		goto i
	}
	n = l
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
l:
	R = n
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	s = R
	t = H
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	T = s
	h = p
q:
	i = T
	U = t
	V = o
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = m.G1
	if aT == 0 {
		goto s
	}
	j = U
	u = V
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	v = u
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	w = j
	x = v
z:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aa = w
	I = x
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	ac = i
	ad = aa
E:
	ae = ac
	af = ad
	ag = I
	ah = h
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	z = ae
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	J = b
	A = z
J:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
L:
	ak = A
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	al = ak
O:
	am = al
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+28))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = as
	K = az
	H = at
	o = au
	L = av
	N = aw
	O = ax
	p = ay
	goto c
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = G
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	m.StepsLeft = c
	return 0
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	k = aG
	goto e
f:
	aI = m.G0
	P = aI - 16
	m.G0 = P
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = base.B2i32(aL == 0)
	d = P
	q = aJ
	r = aK
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	R = l
	goto m
i:
	m.StepsLeft = c - 1
	aO = Fn2017(m, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		B = b
		C = l
		D = H
		E = o
		F = p
		G = 0
		goto a
	}
	n = aO
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n != 0 {
		am = n
		goto P
	}
	goto l
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	s = S
	t = base.B2i32(S == 0)
	goto o
p:
	if t != 0 {
		ae = s
		af = t
		ag = o
		ah = p
		goto F
	}
	T = 0
	h = s << 1
	goto q
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = aU + i
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	j = aW + aX&(aV<<8|aY)
	u = d + 12
	goto t
u:
	m.StepsLeft = c - 1
	Fn2018(m, b, b, j, u)
	a = m.M
	c = m.StepsLeft
	X = 1
	a0 = m.G1
	if a0 == X {
		B = b
		C = i
		D = j
		E = u
		F = h
		G = X
		goto a
	}
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	v = a2
	goto x
y:
	if v != 0 {
		aa = j
		I = v
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = 16711935
	w = base.I32_rotr(Y&Z, int32(8)) | base.I32_rotr(Y, int32(24))&Z
	x = d + 12
	goto z
A:
	m.StepsLeft = c - 1
	Fn2016(m, r, w, 5, q, x)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = b
		C = i
		D = w
		E = x
		F = h
		G = 2
		goto a
	}
	goto B
D:
	y = i + 2
	ab = base.B2i32(h != y)
	if h != y {
		i = y
		U = ab
		V = I
		goto r
	}
	ac = y
	ad = ab
	goto E
G:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = a8
	goto H
I:
	if z != 0 {
		ak = z
		goto M
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ba+bb)+8))
	aj = 16711935
	J = base.I32_rotr(ai&aj, int32(8)) | base.I32_rotr(ai, int32(24))&aj
	A = d + 12
	goto J
K:
	m.StepsLeft = c - 1
	Fn2016(m, r, J, 5, q, A)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		B = J
		C = A
		D = af
		E = ag
		F = ah
		G = 3
		goto a
	}
	goto L
N:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = bf
	goto O
Q:
	m.G0 = d + 16
	m.StepsLeft = c
	return am
}
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aj, ak, al, am, an, e, ao, ap, aq, ar, as, at, au, av, d int32
	var E, l, F, L, N, O, P, aw, ax, ay, az, aA, aB, aC, n, aD int32
	var G, aE, Q, R, H, f, S, b, I, aF, T, aG, i, aH, aI, U int32
	var V, r, s, aJ, aK, t, aL, W, aM, g, aN, aO, u, aP, aQ, aR int32
	var X, aS, Y, Z, aa, v, aT, ab, aU, aV, J, aW, aX, w, aY, aZ int32
	var x, a0, a1, a2, K, a3, a4, ac, a5, a6, ad, ae, af, ag, y, a7 int32
	var a8, o, a9, ba, bb, z, A, bc, ah, j, p, q, bd, ai, B, C int32
	var D, be, bf, bg, bh, bi, bj, h, bk, bl, bm int32
	_, _ = a4, a5
	k = 0
	aj = m.G1
	if aj == 2 {
		goto g
	}
	d = l0
	E = l1
	l = l2
	F = l3
	L = k
	N = k
	O = k
	P = k
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	n = k
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	Q = L
	R = N
	H = P
l:
	f = E
	S = Q
	b = R
	I = O
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = m.G1
	if aF == 0 {
		goto n
	}
	r = S
	s = I
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	t = s
q:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(n == W) != 0 {
		goto r
	}
s:
	g = t
t:
	aN = m.G1
	if aN == 0 {
		goto u
	}
	u = r
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	v = u
x:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	aV = m.G1
	if aV == 0 {
		j = f
		p = v
		q = g
		goto a
	}
	J = v
e:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	w = J
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	x = w
D:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	K = x
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	ae = K
	af = g
H:
	ag = ae
	y = af
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	o = ag
K:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
M:
	bb = m.G1
	if bb == 0 {
		j = f
		p = o
		q = y
		goto a
	}
	z = o
	A = y
c:
	bc = m.G1
	if bc != 0 {
		goto N
	}
	ah = b + 16
O:
	j = ah
	p = z
	q = A
a:
	bd = m.G1
	if bd == 0 {
		goto P
	}
d:
	m.StepsLeft = c
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ao
	E = av
	l = ap
	F = aq
	L = ar
	N = as
	O = at
	P = au
	goto h
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = H
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 32
	m.StepsLeft = c
	return
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	n = aC
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = base.B2i32(G == 0)
	if G == 0 {
		goto d
	}
	Q = aE
	R = G
	H = base.B2i32(l < 0)
	goto l
n:
	if H != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = base.B2i32(T != l)
	if T != l {
		z = aG
		A = I
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = base.B2i32(i < 0)
	if i < 0 {
		z = i
		A = aH
		goto c
	}
	aI = base.B2i32(31 < uint32(i))
	if 31 < uint32(i) {
		goto f
	}
	U = int32(uint32(F)>>(uint(i)%32)) & 1
	if U != 0 {
		z = U
		A = aI
		goto c
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = V
	s = base.B2i32(V == 0)
	goto o
p:
	if s != 0 {
		g = s
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = aK
	goto q
r:
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, t)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = r
		C = t
		D = 0
		goto b
	}
	goto s
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	u = base.B2i32(d == 0)
	goto v
w:
	if u != 0 {
		J = u
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(aQ) <= uint32(b) {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aR) <= uint32(b) {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(aS)) {
		Y = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = Y
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		j = f
		p = Y
		q = g
		goto a
	}
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aa = base.B2i32(Z == 0)
	if Z == 0 {
		J = aa
		goto e
	}
	v = aa
	goto x
R:
	X = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	j = f
	p = X
	q = g
	goto a
y:
	m.StepsLeft = c - 1
	Fn1663(m, d, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aU = m.G1
	if aU == ab {
		B = v
		C = g
		D = ab
		goto b
	}
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, _consts[20]))
	w = base.B2i32(aX == 0)
	goto B
C:
	if w != 0 {
		ag = w
		y = g
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[22]))
	x = aZ
	goto D
E:
	m.StepsLeft = c - 1
	a1 = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		B = x
		C = g
		D = 2
		goto b
	}
	K = a1
	goto F
G:
	a4 = 18699368
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ac - K
	a5 = 18699404
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ad
	ae = ad
	af = ac
	goto H
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[21]))
	o = a8
	goto K
L:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		B = o
		C = y
		D = 3
		goto b
	}
	goto M
N:
	ah = f
	goto O
P:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai != 0 {
		f = j
		S = p
		b = ai
		I = q
		goto m
	}
	goto d
	goto d
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, h, c, d int32
	var V, W, J, aE, aF, aG, aH, aI, aJ, aK, l, aL, X, D, n, aM int32
	var aN, E, aO, F, aP, Y, G, aQ, K, o, Z, aa, ab, ac, L, ad int32
	var ae, af, N, ag, ah, aR, q, ai, aj, r, i, aS, ak, aT, al, aU int32
	var aV, O, aW, P, aX, aY, am, aZ, an, p, a0, ao, Q, f, s, a1 int32
	var ap, e, R, a2, t, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, H, bf, bg, I, bh, bi, bj, S, bk, bl, bm, bn, bo, aq, ar int32
	var as, bp, bq, T, br, bs, bt, u, v, w, x, y, z, bu, bv, bw int32
	var bx, by, bz, j, bA, bB, bC int32
	var bD, U, k, A, B int64
	_, _ = bl, bn
	C = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	h = l0
	c = l1
	d = l2
	V = C
	W = C
	J = C
	U = 0
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	l = C
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	D = V
	n = W
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	r = D
	i = J
	k = U
n:
	aS = m.G1
	if r != 0 {
		goto o
	}
	ak = 1
p:
	if ak != 0 {
		goto q
	}
	P = r
r:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	an = P
t:
	p = an
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	ao = n
w:
	Q = p
	f = ao
	s = i
	A = k
d:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	e = d
	R = Q
y:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	t = R
A:
	a3 = m.G1
	if a3 == 0 {
		goto B
	}
C:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
e:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	H = c
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	I = H
J:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	S = I
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	ar = S
N:
	as = ar
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	T = as
Q:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 4) != 0 {
		goto R
	}
f:
	bt = m.G1
	if bt == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 32
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bD = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ay
	c = aD
	d = az
	V = aA
	W = aB
	J = aC
	U = bD
	goto h
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = B
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 32
	m.StepsLeft = b
	return
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto j
k:
	X = 0
	D = base.B2i32(d == X)
	n = X
	goto l
m:
	if D != 0 {
		Q = D
		f = n
		s = J
		A = U
		goto d
	}
	if d&3 == 0 {
		o = d
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN == 0 {
		goto U
	}
	E = d + 1
	if E&3 == 0 {
		o = E
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO == 0 {
		q = E
		goto c
	}
	F = d + 2
	if F&3 == 0 {
		o = F
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aP == 0 {
		q = F
		goto c
	}
	Y = 3
	G = d + Y
	if G&Y == 0 {
		o = G
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aQ == 0 {
		q = G
		goto c
	}
	K = d + 4
	if K&3 != 0 {
		q = K
		goto c
	}
	o = K
b:
	Z = o - 5
	aa = o - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 4
	ac = Z + ab
	L = aa + ab
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	ae = -2139062144
	if (16843008-ad|ad)&ae == ae {
		Z = ac
		aa = L
		goto V
	}
	af = ac
	N = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	ah = af + ag
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aR != 0 {
		af = ah
		N = N + ag
		goto W
	}
	q = ah
c:
	ai = q - d
X:
	aj = ai + 1
	r = base.B2i32(c == 0)
	i = aj
	k = base.I64_extend_i32_u(aj)
	goto n
U:
	ai = 0
	goto X
o:
	ak = aS
	goto p
q:
	aT = m.G1
	al = 0
	if base.B2i32(aT == al)|base.B2i32(l == al) != 0 {
		goto Y
	}
	O = r
Z:
	aW = m.G1
	if aW == 0 {
		p = O
		goto u
	}
	P = O
	goto r
Y:
	m.StepsLeft = b - 1
	aU = Fn1684(m, c, k)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		u = c
		v = d
		w = r
		x = n
		y = i
		B = k
		z = 0
		goto a
	}
	O = aU
	goto Z
s:
	m.StepsLeft = b - 1
	aY = Fn1669(m, k)
	a = m.M
	b = m.StepsLeft
	am = 1
	aZ = m.G1
	if aZ == am {
		u = c
		v = d
		w = P
		x = n
		y = i
		B = k
		z = am
		goto a
	}
	an = aY
	goto t
v:
	if p == 0 {
		Q = p
		f = n
		s = i
		A = k
		goto d
	}
	if i != 0 {
		goto aa
	}
ab:
	ao = p
	goto w
aa:
	base.MemoryCopy(m, p, d, i)
	goto ab
x:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	e = ap
	R = base.B2i32(ap == 0)
	goto y
z:
	if R != 0 {
		goto f
	}
	t = base.B2i32(c == 0)
	goto A
B:
	if t != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(a4) <= uint32(e) {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(a5) <= uint32(e) {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(a7)) {
		a8 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = a8
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		m.StepsLeft = b
		return
	}
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if a9 == 0 {
		goto e
	}
	goto C
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b
	return
D:
	m.StepsLeft = b - 1
	Fn1663(m, c, e)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		u = c
		v = e
		w = t
		x = f
		y = s
		B = A
		z = 2
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b
	return
G:
	be = *(*int32)(unsafe.Add(a, _consts[20]))
	H = base.B2i32(be == 0)
	goto H
I:
	if H != 0 {
		as = H
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, _consts[22]))
	I = bg
	goto J
K:
	m.StepsLeft = b - 1
	bi = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		u = I
		v = e
		w = t
		x = f
		y = s
		B = A
		z = 3
		goto a
	}
	S = bi
	goto L
M:
	bl = 18699368
	bm = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bm - S
	bn = 18699404
	bo = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = bo - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aq
	ar = aq
	goto N
P:
	bq = *(*int32)(unsafe.Add(a, _consts[21]))
	T = bq
	goto Q
R:
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = T
		v = e
		w = t
		x = f
		y = s
		B = A
		z = 4
		goto a
	}
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto T
}
func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ae, af, ag, ah, ai, f, aj, ak, al, am, an, b, n, x, N int32
	var y, ao, ap, aq, ar, as, at, au, o, av, O, p, z, aw, q, ax int32
	var ay, az, aA, A, aB, B, aC, r, i, C, aD, P, Q, aE, aF, R int32
	var S, j, aG, T, s, U, g, aH, V, W, D, k, aI, aJ, X, aK int32
	var d, aL, aM, Y, t, aN, aO, aP, aQ, Z, aR, aa, E, u, aS, aT int32
	var aU, ab, ac, l, aV, ad, e, aW, F, G, H, I, J, aX, aY, aZ int32
	var a0, a1, a2, h, a3, a4, a5 int32
	var a6, K, v, L int64
	w = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	b = l0
	n = l1
	x = l2
	N = w
	y = w
	K = 0
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	o = w
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	p = x
	z = N
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	r = n
	i = p
	C = z
j:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(o == P) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	s = r
	U = i
	g = C
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	D = U
	k = y
	v = K
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	d = D
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	E = s
	u = d
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
x:
	e = u
a:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aj
	n = an
	x = ak
	N = al
	y = am
	K = a6
	goto d
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = J
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = L
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = c
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	o = au
	goto f
g:
	O = n + x
	p = base.B2i32(O < 65536)
	z = O
	goto h
i:
	if p != 0 {
		s = n
		U = p
		g = z
		goto n
	}
	q = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if ax != 0 {
		e = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if ay != 0 {
		e = q
		goto a
	}
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aA {
		goto z
	}
A:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(A)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aB + 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aC = base.B2i32(B == A)
	if B == A {
		e = q
		goto a
	}
	r = B
	i = q
	C = aC
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto A
k:
	Q = 0
	m.StepsLeft = c - 1
	Fn1725(m, r, 16779118, Q)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		F = r
		G = i
		H = C
		I = y
		L = K
		J = Q
		goto b
	}
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 7
	S = *(*int32)(unsafe.Add(a, uint32(R)+164))
	if S == 0 {
		e = i
		goto a
	}
	j = S
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	aG = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aG + 1
	T = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if T != 0 {
		j = T
		goto B
	}
	e = i
	goto a
o:
	V = g * 5
	W = V + 20
	D = W
	k = V
	v = base.I64_extend_i32_u(W)
	goto p
q:
	m.StepsLeft = c - 1
	aJ = Fn1684(m, b, v)
	a = m.M
	c = m.StepsLeft
	X = 1
	aK = m.G1
	if aK == X {
		F = s
		G = D
		H = g
		I = k
		L = v
		J = X
		goto b
	}
	d = aJ
	goto r
s:
	if d != 0 {
		goto C
	}
	t = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if aN != 0 {
		e = t
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aO != 0 {
		e = t
		goto a
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aQ {
		goto D
	}
E:
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(Z)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aa == Z {
		e = t
		goto a
	}
	E = aa
	u = t
	goto t
C:
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aM)
	Y = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y + g<<2
	if k == 0 {
		e = d
		goto a
	}
	base.MemoryFill(m, Y, int32(0), k)
	m.StepsLeft = c
	return d
D:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto E
u:
	m.StepsLeft = c - 1
	Fn1725(m, E, 16779118, 0)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		F = E
		G = u
		H = g
		I = k
		L = v
		J = 2
		goto b
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		e = u
		goto a
	}
	l = ac
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	aV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = aV + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ad != 0 {
		l = ad
		goto F
	}
	goto x
y:
	m.StepsLeft = c
	return e
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, r, aK, aL, aM, d, J, K, aN, aO, aP int32
	var aQ, aR, aS, aT, L, aU, aV, aW, c, aX, s, aY, j, aZ, k, a0 int32
	var N, l, a1, t, e, O, P, Q, R, u, S, T, U, v, V, W int32
	var a2, g, X, h, Y, Z, n, w, aa, ab, ac, a3, ad, o, ae, a4 int32
	var a5, af, ag, ah, ai, x, aj, a6, a7, y, ak, al, am, z, an, ao int32
	var A, ap, a8, a9, aq, ar, as, at, au, av, aw, p, ba, bb, B, C int32
	var D, ax, bc, bd, ay, az, E, i, aA, aB, be, aC, F, G, H, bf int32
	var aD, bg, bh, aE, f, bi, bj, bk, bl, bm, bn, bo, I, bp, bq, br int32
	q = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	J = q
	K = q
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	L = q
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	c = J
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	F = d
	G = c
	H = K
n:
	bf = m.G1
	aD = 0
	if base.B2i32(bf == aD)|base.B2i32(L == aD) != 0 {
		goto o
	}
	aE = H
p:
	f = aE
a:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = aK
	J = aL
	K = aM
	goto h
r:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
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
	L = aT
	goto j
k:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aV == 1 {
		aW = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = aW
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	if c == 0 {
		goto s
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 0 {
		goto t
	}
	j = c + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aZ == 0 {
		g = j
		goto c
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a0 == 0 {
		g = k
		goto c
	}
	N = 3
	l = c + N
	if l&N == 0 {
		e = l
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 == 0 {
		g = l
		goto c
	}
	t = c + 4
	if t&3 != 0 {
		g = t
		goto c
	}
	e = t
b:
	O = e - 5
	P = e - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	u = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = u
		goto u
	}
	U = R
	v = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a2 != 0 {
		U = W
		v = v + V
		goto v
	}
	g = W
c:
	X = g - c
w:
	h = X & 1073741823
	if l2 != 0 {
		goto x
	}
	Y = h
y:
	if c != 0 {
		goto z
	}
	Z = 0
A:
	ah = Y
	ai = Z
B:
	if ai == 0 {
		x = ah
		goto d
	}
	m.StepsLeft = b
	return 0
d:
	aj = l2 + x
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a6 != 95 {
		f = 0
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ak == 0 {
		goto C
	}
	al = 0
	am = ak
	z = y + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = (am&223 + al) * -1640531535
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ao != 0 {
		al = an
		am = ao
		z = z + 1
		goto D
	}
	A = an
E:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if ap != 0 {
		goto F
	}
	ar = d + 416
	as = d + 420
G:
	at = 18699764
	au = *(*int32)(unsafe.Add(a, uint32(ar)))
	if au == 0 {
		E = at
		goto e
	}
	av = as
	aw = au
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ba != A {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = bb
	C = y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == ax {
		goto J
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[25]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[25]))))
	if bc != bd {
		goto f
	}
K:
	ay = 1
	B = B + ay
	C = C + ay
	goto I
x:
	if h == 0 {
		goto L
	}
	n = c
	w = l2
	aa = h + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ab != 0 {
		goto N
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[25]))))
	af = 0
	ag = a5
O:
	ah = h
	ai = af - ag&255
	goto B
s:
	s = 0
	if l2 == s {
		Y = s
		goto y
	}
	f = s
	goto a
t:
	X = 0
	goto w
z:
	Z = -1
	goto A
L:
	x = 0
	goto d
N:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[25]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[25]))))
	if ac != ad {
		af = ac
		ag = ad
		goto O
	}
	o = 1
	ae = aa - o
	if uint32(o) < uint32(ae) {
		n = n + o
		w = w + o
		aa = ae
		goto M
	}
	x = h
	goto d
C:
	A = 0
	goto E
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+412))
	a9 = base.I32_rem_u_s(A, a8)
	aq = ap + a9<<3
	ar = aq
	as = aq + 4
	goto G
e:
	i = 0
	aA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aA == i {
		f = i
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	if be < 3 {
		f = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	if aC == 0 {
		f = i
		goto a
	}
	F = aj + 1
	G = aC
	H = i
	goto n
P:
	E = at
	goto e
f:
	az = aw - 1
	if az != 0 {
		av = p
		aw = az
		goto H
	}
	goto P
J:
	if D != 0 {
		goto K
	}
	E = p
	goto e
o:
	m.StepsLeft = b - 1
	bg = m.T0[G].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto r
	}
	aE = bg
	goto p
q:
	m.StepsLeft = b
	return f
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, o int32
	var h, p, q, u, C, D, E, an, ao, ap, aq, ar, as, at, v, au int32
	var F, f, i, av, j, G, aw, ax, H, ay, I, az, J, aA, K, r int32
	var w, aB, x, s, g, y, aC, L, aD, aE, k, aF, N, t, O, aG int32
	var c, z, aH, aI, aJ, aK, P, aL, Q, A, aM, R, aN, aO, S, T int32
	var l, aP, U, V, W, X, Y, aQ, aR, aS, aT, aU, aV, e, aW, aX int32
	var aY int32
	var aZ, Z, B int64
	n = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	o = l0
	h = l1
	p = l2
	q = l3
	u = l4
	C = n
	D = n
	E = n
	Z = 0
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	v = n
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	x = o
	s = C
	g = D
	y = E
	B = Z
j:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(v == L) != 0 {
		goto k
	}
	k = x
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	c = k
	z = h
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	A = s
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 40
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = af
	h = am
	p = ag
	q = ah
	u = ai
	C = aj
	D = ak
	E = al
	Z = aZ
	goto f
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = B
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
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
	v = at
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if F != 0 {
		goto t
	}
	f = o
u:
	i = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < i {
		goto v
	}
	J = i<<4 + 16
	if i != 0 {
		goto w
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = K
	r = J
	w = K
c:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	x = r
	s = w
	g = f
	y = aB
	B = base.I64_extend_i32_s(r)
	goto j
t:
	f = F
	goto u
v:
	av = *(*int32)(unsafe.Add(a, uint32(f)+200))
	j = av
	G = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if aw != h {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ax != p {
		goto d
	}
	H = j + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(base.B2i32(q|ay != 0))
	m.StepsLeft = b
	return
y:
	az = *(*int32)(unsafe.Add(a, uint32(f)+200))
	r = i<<4 + 16
	w = az
	goto c
d:
	I = G - 1
	if I != 0 {
		j = j + 16
		G = I
		goto x
	}
	goto y
w:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+200))
	r = J
	w = aA
	goto c
k:
	m.StepsLeft = b - 1
	aD = Fn2036(m, y, s, B)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		V = x
		W = h
		X = s
		Y = 0
		goto b
	}
	k = aD
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = k
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+108)) = 0
		O = *(*int32)(unsafe.Add(a, uint32(g)))
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+83)))
		c = O
		z = aG
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = N + 1
	t = N<<4 + k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	m.StepsLeft = b
	return
o:
	if z != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if aI != 0 {
		goto a
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < aK {
		goto z
	}
A:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(P)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aL + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if Q == P {
		goto a
	}
	A = Q
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto A
q:
	m.StepsLeft = b - 1
	Fn1725(m, A, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	aN = m.G1
	if aN == R {
		V = c
		W = z
		X = A
		Y = R
		goto b
	}
	goto r
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(S)+164))
	if T == 0 {
		goto a
	}
	l = T
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	aP = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = aP + 1
	U = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if U != 0 {
		l = U
		goto B
	}
	goto a
	goto a
}
func Fn2700(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bu, bv, bw, bx, by, d, bz, bA, bB, f, ay, az, bC, bD, bE int32
	var bF, bG, bH, bI, o, bJ, aA, bK, x, y, bL, aB, bM, aC, ac, bN int32
	var bO, bP, bQ, bR, z, bS, bT, bU, bV, A, g, aD, aE, bW, bX, bY int32
	var bZ, b0, b1, b2, ad, b3, b4, B, c, b5, b6, C, b7, aF, b8, aG int32
	var b9, ca, cb, cc, cd, aH, ae, ce, cf, p, cg, aI, ch, ci, aJ, cj int32
	var aK, ck, cl, aL, cm, aM, aN, af, cn, co, cp, cq, aO, aP, aQ, cr int32
	var cs, ct, cu, cv, cw, D, cx, cy, cz, E, cA, ag, cB, ah, cC, cD int32
	var aR, h, cE, ai, cF, q, cG, aS, cH, F, i, cI, aT, cJ, aU, cK int32
	var cL, cM, cN, cO, aV, cP, j, cQ, cR, cS, cT, cU, cV, cW, aW, cX int32
	var cY, cZ, aX, aY, aj, c0, aZ, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var a0, da, db, dc, a1, dd, de, df, dg, G, ak, dh, H, di, a2, dj int32
	var I, k, dk, a3, dl, a4, dm, dn, do, dp, dq, a5, dr, l, ds, dt int32
	var du, dv, dw, dx, dy, a6, dz, dA, dB, a7, a8, al, dC, a9, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, ba, dM, dN, dO, dP, dQ, dR, dS, J int32
	var bb, dT, dU, bc, dV, r, bd, be, dW, bf, dX, dY, dZ, d0, d1, bg int32
	var d2, n, d3, d4, d5, d6, d7, d8, d9, bh, ea, eb, ec, bi, bj, am int32
	var ed, bk, ee, ef, eg, eh, ei, ej, ek, el, em, bl, en, eo, ep, eq int32
	var er, es, et, K, L, N, O, eu, ev, ew, ex, ey, ez, e, eA, eB int32
	var eC int32
	var s, eD, eE, eF, eG, eH, an, ao, ap, P, Q, aq, bm, bn, ar, t int64
	var R, eI, u, eJ, as, at, bo, bp, bq, br, bs, bt, au, S, T, v int64
	var U, eK, w, eL, av, aw, eM, V, eN, ax, W, X, Y, Z, aa int64
	ab = 0
	s = 0
	bu = m.G1
	if bu == 2 {
		goto i
	}
	f = l0
	ay = ab
	az = ab
	an = s
	ao = s
	ap = s
	P = s
	Q = s
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	o = ab
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	x = ay
	y = az
n:
	bL = m.G1
	if y != 0 {
		goto o
	}
	aB = 1
p:
	if aB != 0 {
		goto q
	}
	ah = x
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	aR = ah
t:
	h = aR
u:
	cE = m.G1
	if cE != 0 {
		goto v
	}
	ai = base.B2i32(h == 0)
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	q = ai
	ar = an
	t = ao
	R = ap
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	F = f
	i = h
	u = ar
A:
	cI = m.G1
	if F != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	G = F
	ak = i
	at = u
G:
	dh = m.G1
	if dh == 0 {
		goto H
	}
	H = ak
	au = at
	S = t
	T = R
	v = P
	U = Q
I:
	di = m.G1
	if di == 0 {
		goto J
	}
	I = G
	k = H
	w = au
K:
	dk = m.G1
	if I != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	J = I
	bb = k
	aw = w
Q:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto R
	}
	eM = base.I64_div_s(v-T, U)
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+17)))
	r = bc
	V = eM + aw + 1
	bd = base.B2i32(dV&144 == 0)
S:
	if bd != 0 {
		goto T
	}
	be = 1
U:
	if be != 0 {
		goto V
	}
W:
	es = m.G1
	if es == 0 {
		goto X
	}
c:
	m.StepsLeft = b
	return
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 52
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eE = *(*int64)(unsafe.Add(a, uint32(d)+20))
	eF = *(*int64)(unsafe.Add(a, uint32(d)+28))
	eG = *(*int64)(unsafe.Add(a, uint32(d)+36))
	eH = *(*int64)(unsafe.Add(a, uint32(d)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bz
	ay = bB
	az = bA
	an = eD
	ao = eE
	ap = eF
	P = eG
	Q = eH
	goto j
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = O
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = aa
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 52
	m.StepsLeft = b
	return
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	o = bI
	goto l
m:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(aA)+16)))
	x = aA
	y = base.B2i32(bK < 0)
	goto n
o:
	aB = bL
	goto p
q:
	bM = m.G1
	aC = 0
	if base.B2i32(bM == aC)|base.B2i32(o == aC) != 0 {
		goto Y
	}
	ag = x
Z:
	cB = m.G1
	if cB == 0 {
		h = ag
		goto u
	}
	ah = ag
	goto r
Y:
	ac = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	A = f
	g = 24
	aD = ac
	aE = ac
ab:
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ad = ac
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	B = aD
	c = aE
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	C = A
ah:
	b7 = m.G1
	if C != 0 {
		goto ai
	}
	aF = 1
aj:
	if aF != 0 {
		goto ak
	}
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
d:
	cd = m.G1
	if cd == 0 {
		goto an
	}
	ae = C
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	p = B
aq:
	cg = m.G1
	if p != 0 {
		goto ar
	}
	aI = 1
as:
	if aI != 0 {
		goto at
	}
	aL = p
au:
	cm = m.G1
	if cm == 0 {
		goto av
	}
	aN = aL
aw:
	af = aN
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cA = m.G1
	if cA == 1 {
		K = f
		L = x
		N = y
		W = an
		X = ao
		Y = ap
		Z = P
		aa = Q
		O = 0
		goto a
	}
	ag = E
	goto Z
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bS
	g = bT
	aD = bV
	aE = bU
	goto ab
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aQ
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aP
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	E = 0
	goto b
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ad = b2
	goto ad
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(0 < g)
	c = b4
	goto af
ag:
	if B != 0 {
		ae = A
		goto ao
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	C = base.B2i32(b6&144 == 0)
	goto ah
ai:
	aF = b7
	goto aj
ak:
	b8 = m.G1
	aG = 0
	if base.B2i32(b8 == aG)|base.B2i32(ad == aG) != 0 {
		goto az
	}
aA:
	ca = m.G1
	if ca == 0 {
		goto d
	}
	goto al
az:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aO = C
		aP = B
		aQ = 0
		goto e
	}
	goto aA
am:
	cc = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cc)
	goto d
an:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	E = aH
	goto b
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = base.B2i32(g <= cf)
	goto aq
ar:
	aI = cg
	goto as
at:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ad == 1) != 0 {
		goto aB
	}
	aK = p
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	aL = aK
	goto au
aB:
	m.StepsLeft = b - 1
	ci = Fn1726(m, c, g, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cj = m.G1
	if cj == aJ {
		aO = ae
		aP = p
		aQ = aJ
		goto e
	}
	aK = ci
	goto aC
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = cl
	goto ax
av:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = aM
	goto aw
ay:
	co = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if af == 0 {
		goto aE
	}
	if g != 0 {
		goto aF
	}
aG:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = cq
	goto b
aE:
	E = 0
	goto b
aF:
	base.MemoryFill(m, af, int32(0), g)
	goto aG
s:
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aR = cD
	goto t
v:
	ai = y
	goto w
x:
	if ai != 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if aq <= 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(h)))
	bn = base.I64_div_s(bm, aq)
	q = base.I32_wrap_i64(bn)
	ar = aq
	t = bn
	R = bm
	goto y
z:
	if q != 0 {
		G = f
		ak = h
		at = ar
		goto G
	}
	eI = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	F = base.B2i32(cH&144 == 0)
	i = aS
	u = eI + 1
	goto A
B:
	aT = cI
	goto C
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 1) != 0 {
		goto aH
	}
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	goto E
aH:
	aU = 0
	cK = m.G1
	if cK == 2 {
		goto aK
	}
	j = i
	as = u
aL:
	cQ = m.G1
	if cQ == 2 {
		goto aM
	}
	aW = aU
aN:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto aO
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	aX = base.B2i32(cZ&144 == 0)
aP:
	if aX != 0 {
		goto aQ
	}
	aY = 1
aR:
	aj = 0
	c0 = m.G1
	if base.B2i32(c0 == aj)|base.B2i32(aW == aj) != 0 {
		goto aS
	}
	aZ = aj
aT:
	if aZ != 0 {
		goto aU
	}
aV:
	c2 = m.G1
	if c2 == 0 {
		goto aW
	}
f:
	a1 = 1
	dd = m.G1
	if dd == a1 {
		K = F
		L = i
		N = q
		W = u
		X = t
		Y = R
		Z = P
		aa = Q
		O = a1
		goto a
	}
	goto aI
aK:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	eJ = *(*int64)(unsafe.Add(a, uint32(aV)+4))
	j = cP
	as = eJ
	goto aL
aX:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = j
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = as
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto f
aM:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aW = cW
	goto aN
aO:
	aX = aU
	goto aP
aQ:
	aY = cX
	goto aR
aS:
	aZ = aY
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1730(m, j)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aX
	}
	goto aV
aW:
	c3 = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(j))) = as
	goto f
aJ:
	m.StepsLeft = b
	return
F:
	dg = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	m.StepsLeft = b
	return
H:
	bo = base.I64_extend32_s(t)
	bp = R - bo*at
	bq = 32
	br = (t<<(uint(bq)%64) + 4294967296) >> (uint(bq) % 64)
	bs = bp * br
	bt = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	H = base.B2i32(bs <= bt)
	au = bp
	S = br
	T = bs
	v = bt
	U = bo
	goto I
J:
	if H != 0 {
		J = G
		bb = H
		aw = au
		goto Q
	}
	eK = base.I64_div_s(v, S)
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	I = base.B2i32(dj&144 == 0)
	k = a2
	w = eK + 1
	goto K
L:
	a3 = dk
	goto M
N:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(o == 2) != 0 {
		goto aY
	}
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	goto O
aY:
	a4 = 0
	dm = m.G1
	if dm == 2 {
		goto a1
	}
	l = k
	av = w
a2:
	ds = m.G1
	if ds == 2 {
		goto a3
	}
	a6 = a4
a4:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto a5
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	a7 = base.B2i32(dB&144 == 0)
a6:
	if a7 != 0 {
		goto a7
	}
	a8 = 1
a8:
	al = 0
	dC = m.G1
	if base.B2i32(dC == al)|base.B2i32(a6 == al) != 0 {
		goto a9
	}
	a9 = al
ba:
	if a9 != 0 {
		goto bb
	}
bc:
	dE = m.G1
	if dE == 0 {
		goto bd
	}
g:
	dP = m.G1
	if dP == 1 {
		K = I
		L = k
		N = q
		W = w
		X = S
		Y = T
		Z = v
		aa = U
		O = 2
		goto a
	}
	goto aZ
a1:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a5)))
	eL = *(*int64)(unsafe.Add(a, uint32(a5)+4))
	l = dr
	av = eL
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
	ba = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = l
	*(*int64)(unsafe.Add(a, uint32(ba)+4)) = av
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto g
a3:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a6 = dy
	goto a4
a5:
	a7 = a4
	goto a6
a7:
	a8 = dz
	goto a8
a9:
	a9 = a8
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1730(m, l)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto be
	}
	goto bc
bd:
	dF = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(l))) = av
	goto g
a0:
	m.StepsLeft = b
	return
P:
	dS = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(dS)
	*(*int64)(unsafe.Add(a, uint32(k))) = w
	m.StepsLeft = b
	return
R:
	r = bb
	V = aw
	bd = J
	goto S
T:
	be = dT
	goto U
V:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(o == 3) != 0 {
		goto bf
	}
bg:
	er = m.G1
	if er == 0 {
		goto bh
	}
	goto W
bf:
	bf = 0
	dX = m.G1
	if dX == 2 {
		goto bi
	}
	n = r
	ax = V
bj:
	d3 = m.G1
	if d3 == 2 {
		goto bk
	}
	bh = bf
bl:
	ea = m.G1
	eb = m.G1
	if eb != 0 {
		goto bm
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	bi = base.B2i32(ec&144 == 0)
bn:
	if bi != 0 {
		goto bo
	}
	bj = 1
bp:
	am = 0
	ed = m.G1
	if base.B2i32(ed == am)|base.B2i32(bh == am) != 0 {
		goto bq
	}
	bk = am
br:
	if bk != 0 {
		goto bs
	}
bt:
	ef = m.G1
	if ef == 0 {
		goto bu
	}
h:
	eq = m.G1
	if eq == 1 {
		K = J
		L = r
		N = q
		W = V
		X = S
		Y = T
		Z = v
		aa = U
		O = 3
		goto a
	}
	goto bg
bi:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	eN = *(*int64)(unsafe.Add(a, uint32(bg)+4))
	n = d2
	ax = eN
	goto bj
bv:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = n
	*(*int64)(unsafe.Add(a, uint32(bl)+4)) = ax
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	goto h
bk:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bh = d9
	goto bl
bm:
	bi = bf
	goto bn
bo:
	bj = ea
	goto bp
bq:
	bk = bj
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1730(m, n)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bv
	}
	goto bt
bu:
	eg = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(eg)
	*(*int64)(unsafe.Add(a, uint32(n))) = ax
	goto h
bh:
	m.StepsLeft = b
	return
X:
	et = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(r))) = V
	goto c
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi, e, V, u int32
	var aw, ax, ad, bj, bk, bl, bm, bn, bo, bp, l, bq, br, O, W, bs int32
	var ay, az, bt, bu, c, bv, ae, bw, P, n, bx, X, aA, aB, af, o int32
	var v, by, aC, bz, bA, ag, ah, bB, ai, bC, bD, aD, aj, f, bE, aE int32
	var bF, aF, Y, Q, Z, bG, aG, bH, bI, g, bJ, aH, ak, bK, bL, bM int32
	var aI, aJ, aK, p, R, d, i, bN, bO, bP, S, bQ, q, r, aL, aM int32
	var al, aN, bR, aa, am, aO, bS, bT, bU, ab, an, ao, aP, aQ, w, ac int32
	var aR, ap, aS, bV, aq, ar, bW, aT, bX, bY, as, aU, aV, aW, j, aX int32
	var bZ, T, s, b0, aY, b1, aZ, b2, b3, b4, b5, b6, a0, b7, x, b8 int32
	var b9, ca, cb, cc, cd, ce, a1, cf, cg, ch, a2, a3, at, ci, a4, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, a5, cs, ct, cu, cv, cw, cx, cy int32
	var y, z, A, B, C, cz, cA, D, E, F, G, H, I, J, cB, cC int32
	var cD, cE, cF, cG, t, cH, cI, cJ int32
	var cK, h, a6, a7, au, K, cL, av, L, N int64
	U = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	e = l0
	V = l1
	u = l2
	aw = U
	ax = U
	ad = U
	h = 0
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	l = U
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	O = aw
	W = ax
m:
	bs = m.G1
	ay = 0
	if base.B2i32(bs == ay)|base.B2i32(l == ay) != 0 {
		goto n
	}
	c = W
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	ae = base.B2i32(c == 0)
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	P = V
	n = ae
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	af = P
	o = u
	v = O
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	ah = af
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aD = o
y:
	aj = ah
	f = aD
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	Y = aj
	Q = v
	Z = n
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	g = Y
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	ak = Z
F:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	aJ = Q
	aK = ak
J:
	p = g
	R = f
	d = aJ
	i = aK
d:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	T = e
	s = R
	K = h
L:
	b0 = m.G1
	if T != 0 {
		goto M
	}
	aY = 1
N:
	if aY != 0 {
		goto O
	}
P:
	cx = m.G1
	if cx == 0 {
		goto Q
	}
R:
	y = T
	z = p
	A = s
	B = d
	C = i
	L = K
c:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
e:
	m.StepsLeft = b
	return
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cK = *(*int64)(unsafe.Add(a, uint32(k)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = bd
	V = bi
	u = be
	aw = bf
	ax = bg
	ad = bh
	h = cK
	goto i
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = I
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = N
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 32
	m.StepsLeft = b
	return
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto k
l:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	O = 0
	W = br
	goto m
n:
	az = 0
	m.StepsLeft = b - 1
	bt = Fn2729(m, e, W, az)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		D = e
		E = V
		F = u
		G = O
		H = W
		I = ad
		N = h
		J = az
		goto b
	}
	c = bt
	goto o
p:
	ae = ad
	goto q
r:
	if ae != 0 {
		goto e
	}
	P = base.B2i32(V != 2)
	n = 1
	goto s
t:
	if P != 0 {
		p = P
		R = u
		d = O
		i = n
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if X == 0 {
		y = e
		z = P
		A = X
		B = O
		C = n
		L = h
		goto c
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	aB = 514
	af = base.B2i32(aA&aB != aB)
	o = X
	v = aA
	goto u
v:
	if af != 0 {
		goto T
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	bz = base.B2i32(aC != 1)
	if aC == 1 {
		bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aj = bz
		f = bA
		goto z
	}
T:
	ag = v & 1
	if ag != 0 {
		y = e
		z = ag
		A = o
		B = v
		C = n
		L = h
		goto c
	}
	ah = ag
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	bC = Fn1677(m, o, ai)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ai {
		D = e
		E = ah
		F = o
		G = v
		H = c
		I = n
		N = h
		J = ai
		goto b
	}
	aD = bC
	goto y
A:
	if f == 0 {
		y = e
		z = aj
		A = f
		B = v
		C = n
		L = h
		goto c
	}
	aE = 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bF != 36 {
		goto U
	}
	aF = f + aE
V:
	Y = aF
	Q = 0
	Z = aE
	goto B
U:
	aF = 16938133
	goto V
C:
	aG = 0
	m.StepsLeft = b - 1
	bH = Fn2186(m, c, aG, Y, aG)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		D = e
		E = Y
		F = f
		G = Q
		H = c
		I = Z
		N = h
		J = 2
		goto b
	}
	g = bH
	goto D
E:
	if uint32(g) < 4294967291 {
		goto W
	}
	aH = 0
	if g == -2 {
		p = g
		R = f
		d = Q
		i = aH
		goto d
	}
	ak = aH
	goto F
W:
	p = g
	R = f
	d = g
	i = Z
	goto d
G:
	m.StepsLeft = b - 1
	Fn2197(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = e
		E = g
		F = f
		G = Q
		H = c
		I = ak
		N = h
		J = 3
		goto b
	}
	goto H
I:
	aI = 0
	aJ = aI
	aK = aI
	goto J
K:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+bO))))
	if bP&15 == 11 {
		goto X
	}
	au = 0
Y:
	if i == 0 {
		y = e
		z = p
		A = R
		B = d
		C = i
		L = au
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	T = base.B2i32(bZ&144 == 0)
	s = aX
	K = au
	goto L
X:
	S = 0
	bQ = m.G0
	q = bQ - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) <= uint32(d) {
		j = S
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+d))))
	al = int32(uint32(aM) >> 4)
	if 192 <= uint32(aM) {
		goto Z
	}
	aa = 1
	am = al
aa:
	aO = am & 255
	a6 = base.I64_extend_i32_u(aa) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(am)&255)
	if uint64(a6) <= uint64(base.I64_extend_i32_u(r)) {
		ab = aa
		an = aO
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(a6) <= uint64(base.I64_extend_i32_u(r-bS)) {
		ab = aa
		an = aO
		goto f
	}
	j = S
a:
	m.G0 = q + 16
	au = base.I64_extend_i32_u(j)
	goto Y
f:
	if ab == 0 {
		j = S
		goto a
	}
	ao = d + ab
	aP = ao + an
	if uint32(aP) <= uint32(ao) {
		j = S
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ao
	ac = 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w+aQ))))
	ap = int32(uint32(aR) >> 4)
	if uint32(aR) < 192 {
		goto ac
	}
	if ap != 12 {
		goto ad
	}
	aS = w + 1
	if uint32(r) <= uint32(aS) {
		j = ac
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aQ))))
	aq = bV
	ar = 2
ae:
	a7 = base.I64_extend_i32_u(ar) + (base.I64_extend_i32_u(w) + base.I64_extend_i32_u(aq)&255)
	if uint64(base.I64_extend_i32_u(r)) < uint64(a7) {
		goto af
	}
ag:
	aT = aq & 255
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aT
	as = ar
	aU = aT
ah:
	aV = ac + 1
	if as != 0 {
		goto ai
	}
aj:
	j = aV - 1
	goto a
ak:
	m.StepsLeft = b - 1
	bT = Fn2188(m, c, d, q+12, al)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ab = bT
	an = bU
	goto f
Z:
	if al != 12 {
		goto ak
	}
	aN = d + 1
	if uint32(r) <= uint32(aN) {
		j = S
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aL))))
	aa = 2
	am = bR
	goto aa
ad:
	m.StepsLeft = b - 1
	bX = Fn2188(m, c, w, q+12, ap)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = bX
	aU = bY
	goto ah
ac:
	aq = ap
	ar = 1
	goto ae
af:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(r-bW)) < uint64(a7) {
		j = ac
		goto a
	}
	goto ag
ai:
	aW = w + as + aU
	if uint32(aW) < uint32(aP) {
		w = aW
		ac = aV
		goto ab
	}
	goto aj
M:
	aY = b0
	goto N
O:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 4) != 0 {
		goto al
	}
am:
	cw = m.G1
	if cw == 0 {
		y = T
		z = p
		A = s
		B = d
		C = i
		L = K
		goto c
	}
	goto P
al:
	aZ = 0
	b2 = m.G1
	if b2 == 2 {
		goto an
	}
	x = s
	av = K
ao:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	a1 = aZ
aq:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto ar
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	a2 = base.B2i32(ch&144 == 0)
as:
	if a2 != 0 {
		goto at
	}
	a3 = 1
au:
	at = 0
	ci = m.G1
	if base.B2i32(ci == at)|base.B2i32(a1 == at) != 0 {
		goto av
	}
	a4 = at
aw:
	if a4 != 0 {
		goto ax
	}
ay:
	ck = m.G1
	if ck == 0 {
		goto az
	}
g:
	cv = m.G1
	if cv == 1 {
		D = T
		E = p
		F = s
		G = d
		H = c
		I = i
		N = K
		J = 4
		goto b
	}
	goto am
an:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	cL = *(*int64)(unsafe.Add(a, uint32(a0)+4))
	x = b7
	av = cL
	goto ao
aA:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = x
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = av
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	goto g
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	a1 = ce
	goto aq
ar:
	a2 = aZ
	goto as
at:
	a3 = cf
	goto au
av:
	a4 = a3
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1730(m, x)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aA
	}
	goto ay
az:
	cl = 4
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(x))) = av
	goto g
Q:
	cy = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cy)
	*(*int64)(unsafe.Add(a, uint32(s))) = K
	goto R
S:
	m.StepsLeft = b - 1
	Fn2222(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		D = y
		E = z
		F = A
		G = B
		H = c
		I = C
		N = L
		J = 5
		goto b
	}
	goto e
	goto e
}
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, ai, aj, ak, al, am, g, an, ao, ap, aq, ar, as, at, au, k int32
	var e, t, T, f, J, U, K, av, aw, ax, ay, az, aA, aB, o, aC int32
	var aD, V, aE, aF, u, d, aG, W, X, aH, aI, h, aJ, aK, p, b int32
	var aL, q, aM, aN, aO, Y, aP, v, aQ, Z, l, aR, aa, ab, aS, j int32
	var n, w, x, y, aT, aU, aV, z, aW, L, A, N, r, aX, aY, ac int32
	var ad, ae, O, B, P, Q, aZ, af, ag, R, C, S, a0, a1, a2, a3 int32
	var a4, ah, a5, D, E, F, G, H, I, a6, a7, a8, a9, ba, bb, i int32
	var bc, bd, be int32
	_ = a2
	s = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	k = l0
	e = l1
	t = l2
	T = l3
	f = l4
	J = s
	U = s
	K = s
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	o = s
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	u = T
	d = U
k:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	h = u
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	p = J
	b = K
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	q = p
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	v = h
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	l = v
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	w = e
	x = q
	y = b
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	z = w
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	L = z
	A = l
	N = x
	r = y
c:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	ad = L
	ae = A
D:
	O = ad
	B = ae
	P = N
	Q = r
d:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	R = O
	C = f
	S = Q
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
e:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 32
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	as = *(*int32)(unsafe.Add(a, uint32(g)+24))
	at = *(*int32)(unsafe.Add(a, uint32(g)+28))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = an
	e = au
	t = ao
	T = ap
	f = aq
	J = ar
	U = as
	K = at
	goto g
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = I
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 32
	m.StepsLeft = c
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
	V = aD - 32
	m.G0 = V
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(aE)+164)) = f
	aF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	u = aF
	d = V
	goto k
l:
	X = 0
	m.StepsLeft = c - 1
	aH = Fn2829(m, u, X)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		D = e
		E = u
		F = f
		G = J
		H = K
		I = X
		goto b
	}
	h = aH
	goto m
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aK
	b = h & 255
	goto o
p:
	if p != 0 {
		L = e
		A = h
		N = p
		r = b
		goto c
	}
	if h == 0 {
		L = e
		A = h
		N = p
		r = b
		goto c
	}
	q = base.B2i32(b != 11)
	goto q
r:
	if q != 0 {
		l = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto s
t:
	m.StepsLeft = c - 1
	aO = Fn1689(m, 16812209, d)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aP = m.G1
	if aP == Y {
		D = e
		E = h
		F = f
		G = q
		H = b
		I = Y
		goto b
	}
	v = aO
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto K
	}
	Z = 7
L:
	O = e
	B = Z
	P = q
	Q = b
	goto d
K:
	Z = 0
	goto L
x:
	switch l - 100 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	if l == 516 {
		j = 16927128
		n = b
		goto a
	}
	aa = 16824291
	if 28 < uint32(b) {
		j = aa
		n = b
		goto a
	}
	if int32(1)<<(uint(b)%32)&21037060 != 0 {
		j = aa
		n = b
		goto a
	}
	ab = b << 2
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	j = aS
	n = ab
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	w = d + 16
	x = j
	y = n
	goto y
N:
	j = 16881505
	n = b
	goto a
M:
	j = 16881483
	n = b
	goto a
z:
	m.StepsLeft = c - 1
	aU = Fn1689(m, 16815908, w)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		D = w
		E = l
		F = f
		G = x
		H = y
		I = 2
		goto b
	}
	z = aU
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	O = z
	B = l
	P = x
	Q = y
	goto d
C:
	aY = base.B2i32(r == 11)
	if r == 11 {
		goto O
	}
	ac = A
P:
	ad = aY
	ae = ac
	goto D
O:
	ac = 0
	goto P
E:
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	R = base.B2i32(ag == 0)
	C = af
	S = ag
	goto F
G:
	if R != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = 0
	goto H
I:
	m.StepsLeft = c - 1
	a2 = Fn1865(m, S)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		D = R
		E = B
		F = C
		G = P
		H = S
		I = 3
		goto b
	}
	goto e
J:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = ah
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(a5)+164)) = ah
	m.G0 = d + 32
	m.StepsLeft = c
	return B
}
func Fn2880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, am, an, ao, ap, aq, g, ar, as, at, au, av, d, e, S, T int32
	var U, aw, ax, ay, az, aA, aB, aC, k, aD, aE, aF, V, aG, I, u int32
	var l, W, aH, aI, n, c, aJ, X, aK, Y, aL, aM, v, aN, Z, J int32
	var aO, aP, aQ, aa, aR, w, aS, ab, ac, aT, K, f, aU, aV, ad, ae int32
	var x, o, aW, aX, af, L, N, p, h, q, aY, aZ, ag, ah, y, O int32
	var a0, a1, z, a2, a3, A, a4, a5, a6, P, a7, a8, a9, ba, bb, ai int32
	var aj, ak, bc, bd, Q, be, bf, al, bg, B, C, D, E, bh, bi, bj int32
	var bk, bl, bm, i, bn, bo, bp int32
	var bq, r, s, F, G, t, R, H int64
	_, _ = a8, ba
	j = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	d = l0
	e = l1
	S = j
	T = j
	U = j
	r = 0
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	k = j
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	I = S
	u = T
	l = U
	W = j
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	n = I
	c = u
j:
	aJ = m.G1
	if n != 0 {
		goto k
	}
	X = 1
l:
	if X != 0 {
		goto m
	}
	J = n
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	s = base.I64_extend_i32_u(c)
p:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	w = J
r:
	aS = m.G1
	if w != 0 {
		goto s
	}
	ab = 1
t:
	if ab == 0 {
		f = w
		G = s
		goto u
	}
	ac = w
	F = s
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	f = ac
	G = F
u:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	p = d
	h = f
	q = c
	t = G
a:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	ag = p
z:
	ah = ag
	y = h
	O = q
	R = t
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	z = ah
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	A = z
E:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	P = A
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	aj = P
I:
	ak = aj
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	Q = ak
L:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
N:
	al = y
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	e = av
	S = at
	T = as
	U = au
	r = bq
	goto d
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 28
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = aC
	goto f
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aG = base.I32_div_s(V+3, int32(2))
	I = 0
	u = aG
	l = V
	W = aE
	goto h
i:
	if W != 0 {
		p = d
		h = I
		q = u
		t = r
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[27]))
	n = aI
	c = u << 3
	goto j
k:
	X = aJ
	goto l
m:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(k == Y) != 0 {
		goto Q
	}
	v = n
R:
	aN = m.G1
	if v != 0 {
		goto S
	}
	Z = 1
T:
	if Z == 0 {
		ac = v
		F = r
		goto v
	}
	J = v
	goto n
Q:
	m.StepsLeft = b - 1
	aL = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = d
		C = n
		D = c
		H = r
		E = 0
		goto b
	}
	v = aL
	goto R
S:
	Z = aN
	goto T
o:
	s = r
	goto p
q:
	m.StepsLeft = b - 1
	aQ = Fn1669(m, s)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aR = m.G1
	if aR == aa {
		B = d
		C = J
		D = c
		H = s
		E = aa
		goto b
	}
	w = aQ
	goto r
s:
	ab = aS
	goto t
w:
	K = 0
	if c == K {
		p = d
		h = K
		q = c
		t = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	p = d
	h = K
	q = c
	t = F
	goto a
x:
	if c != 0 {
		goto U
	}
V:
	aV = base.B2i32(l <= 0)
	if l <= 0 {
		p = aV
		h = f
		q = c
		t = G
		goto a
	}
	ad = 4
	ae = 0
	x = ae
	o = ae
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < aW {
		goto X
	}
Y:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(f+ad+af<<2))) = x
	L = o
Z:
	N = x + 1
	if l != N {
		x = N
		o = L
		goto W
	}
	ah = N
	y = f
	O = L
	R = G
	goto A
U:
	base.MemoryFill(m, f, int32(0), c)
	goto V
aa:
	L = o + 1
	goto Z
X:
	aX = *(*int32)(unsafe.Add(a, uint32(e+ad+o<<2)))
	if aX == x {
		goto aa
	}
	goto Y
y:
	aZ = base.B2i32(e == 0)
	if e == 0 {
		al = h
		goto O
	}
	ag = aZ
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	z = base.B2i32(a1 == 0)
	goto C
D:
	if z != 0 {
		ak = z
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	A = a3
	goto E
F:
	m.StepsLeft = b - 1
	a5 = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		B = A
		C = y
		D = O
		H = R
		E = 2
		goto b
	}
	P = a5
	goto G
H:
	a8 = 18699368
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = a9 - P
	ba = 18699404
	bb = *(*int32)(unsafe.Add(a, _consts[24]))
	ai = bb - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ai
	aj = ai
	goto I
K:
	bd = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = bd
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		B = Q
		C = y
		D = O
		H = R
		E = 3
		goto b
	}
	goto N
P:
	m.StepsLeft = b
	return al
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a5, a6, a7, a8, a9, f, ba, bb, bc, bd, be, bf, e, c, j int32
	var k, av, aw, bg, bh, bi, bj, bk, bl, bm, q, bn, bo, ax, r, d int32
	var bp, bq, ay, az, br, bs, bt, bu, bv, C, bw, bx, by, s, D, aA int32
	var bz, bA, bB, bC, bD, bE, bF, aB, bG, bH, E, bI, aC, aD, bJ, bK int32
	var aE, bL, bM, bN, bO, bP, bQ, bR, F, bS, bT, bU, aF, bV, G, bW int32
	var H, bX, I, bY, aG, bZ, b0, J, t, b1, K, l, b2, L, aH, b3 int32
	var b4, N, aI, b5, b6, O, aJ, b7, b8, aK, u, P, Q, aL, b9, ca int32
	var g, cb, aM, R, S, aN, n, v, cc, aO, T, cd, aP, U, V, w int32
	var W, X, ce, aQ, cf, cg, o, Y, Z, x, ch, ci, aR, aa, cj, ck int32
	var cl, ab, y, cm, ac, p, cn, ad, aS, co, cp, ae, aT, cq, cr, af int32
	var aU, cs, ct, aV, z, ag, ah, aW, cu, cv, h, cw, aX, ai, aj, aY int32
	var cx, aZ, ak, A, al, a0, cy, cz, cA, am, an, cB, cC, a1, cD, a2 int32
	var a3, cE, a4, ao, ap, cF, aq, ar, as, at, au, cG, cH, cI, cJ, cK int32
	var cL, i, cM, cN, cO int32
	B = 0
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	e = l0
	c = l1
	j = l2
	k = l3
	av = B
	aw = B
l:
	bg = m.G1
	if bg == 2 {
		goto m
	}
	q = B
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	r = av
	d = aw
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
r:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(q == ay) != 0 {
		goto s
	}
	G = j
t:
	bW = m.G1
	if bW == 0 {
		ao = G
		ap = k
		goto e
	}
	H = G
u:
	bX = m.G1
	if bX != 0 {
		goto v
	}
	I = base.B2i32(c == 0)
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	V = e
	w = H
	W = k
	X = I
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
A:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	o = V
	Y = w
	Z = W
	x = X
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	aa = x
E:
	cj = m.G1
	if cj == 0 {
		goto F
	}
	ak = o
	A = Y
	al = Z
	a0 = aa
G:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 2) != 0 {
		goto H
	}
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	am = A
	an = al
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	a4 = am
M:
	ao = a4
	ap = an
e:
	cF = m.G1
	if cF == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ba
	c = bf
	j = bb
	k = bc
	av = bd
	aw = be
	goto l
d:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = au
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	m.StepsLeft = b
	return
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	q = bm
	goto n
o:
	bo = m.G0
	ax = bo - 32
	m.G0 = ax
	r = base.B2i32(c != 2)
	d = ax
	goto p
q:
	if r != 0 {
		H = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto r
s:
	az = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	s = 16981007
	D = 1
	aA = az
Q:
	bz = m.G1
	if bz == 2 {
		goto R
	}
	aB = az
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	E = aA
U:
	bI = m.G1
	aC = 0
	if base.B2i32(bI == aC)|base.B2i32(aB == aC) != 0 {
		goto V
	}
	aE = s
W:
	bL = m.G1
	if bL == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G1
	if bV == 1 {
		aq = e
		ar = j
		as = k
		at = r
		au = 0
		goto d
	}
	G = aF
	goto t
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	by = *(*int32)(unsafe.Add(a, uint32(C)+8))
	s = bw
	D = bx
	aA = by
	goto Q
Y:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aD
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	aF = 0
	goto f
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aB = bF
	goto S
T:
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	E = bH
	goto U
V:
	aD = 0
	m.StepsLeft = b - 1
	bJ = Fn7552(m, E, s, D, aD)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Y
	}
	aE = bJ
	goto W
X:
	aF = aE
	goto f
v:
	I = r
	goto w
x:
	if I != 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 == 7 {
		o = e
		Y = H
		Z = k
		x = aG
		goto C
	}
g:
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b0 == 0 {
		goto Z
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = 0
	b1 = m.G0
	K = b1 - 16
	if 174 < uint32(J) {
		goto aa
	}
	l = J
ab:
	if l == 0 {
		g = t
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(b2) <= uint32(l) {
		g = t
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	aH = L + 20
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if b3&1 == 0 {
		goto ac
	}
	N = aH
ad:
	aI = int32(uint32(l) >> 9)
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(b5) <= uint32(aI) {
		u = t
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = *(*int32)(unsafe.Add(a, uint32(b6+aI<<2)))
	if O == 0 {
		u = t
		goto h
	}
	aJ = O + 20
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if b7&1 != 0 {
		goto ae
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = b8
af:
	u = aK + l&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = K + 12
	P = 0
	if u == P {
		g = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if Q == 0 {
		g = P
		goto a
	}
	aL = Q + 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if b9&32 == 0 {
		g = aL
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	g = ca
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cb != 0 {
		goto ag
	}
	aM = 16900503
ah:
	R = g
	S = aM
ai:
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	n = c + 4
c:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
		goto aj
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if cc&8220 != 0 {
		goto ak
	}
	aP = v
al:
	U = aP
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	V = U
	w = bZ
	W = R
	X = S
	goto y
Z:
	R = 16846596
	S = 16900503
	goto ai
aa:
	l = int32(uint32(J) >> 4)
	goto ab
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	N = b4
	goto ad
ae:
	aK = aJ
	goto af
ag:
	aM = 16902814
	goto ah
i:
	switch c {
	case 0:
		n = 18725124
		goto c
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if c&1 != 0 {
		goto ap
	}
	aN = 18726620
aq:
	n = aN
	goto c
ao:
	n = 18725120
	goto c
an:
	n = 18725116
	goto c
ap:
	aN = 18725052
	goto aq
aj:
	U = 0
	goto am
ak:
	aO = v
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(aO+20)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cd&8220 != 0 {
		aO = T
		goto ar
	}
	aP = T
	goto al
z:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16970489, d)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cf = m.G1
	if cf == aQ {
		aq = V
		ar = w
		as = W
		at = X
		au = aQ
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if x&8192 != 0 {
		goto as
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = ci
at:
	aa = base.B2i32(aR == 2)
	goto E
as:
	aR = int32(uint32(x)>>15) & 127
	goto at
F:
	if aa != 0 {
		am = Y
		an = Z
		goto K
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cl == 0 {
		goto au
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = 0
	cm = m.G0
	ac = cm - 16
	if 174 < uint32(ab) {
		goto av
	}
	p = ab
aw:
	if p == 0 {
		h = y
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(cn) <= uint32(p) {
		h = y
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ad
	aS = ad + 20
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if co&1 == 0 {
		goto ax
	}
	ae = aS
ay:
	aT = int32(uint32(p) >> 9)
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(cq) <= uint32(aT) {
		z = y
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = *(*int32)(unsafe.Add(a, uint32(cr+aT<<2)))
	if af == 0 {
		z = y
		goto j
	}
	aU = af + 20
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if cs&1 != 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ct
aA:
	z = aV + p&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ac + 12
	ag = 0
	if z == ag {
		h = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ah == 0 {
		h = ag
		goto b
	}
	aW = ah + 16
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if cu&32 == 0 {
		h = aW
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aW)))
	h = cv
b:
	cw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cw != 0 {
		goto aB
	}
	aX = 16900503
aC:
	ai = h
	aj = aX
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&8192 != 0 {
		goto aE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = cx
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	ak = d + 16
	A = ck
	al = ai
	a0 = aj
	goto G
au:
	ai = 16846596
	aj = 16900503
	goto aD
av:
	p = int32(uint32(ab) >> 4)
	goto aw
ax:
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	ae = cp
	goto ay
az:
	aV = aU
	goto aA
aB:
	aX = 16902814
	goto aC
aE:
	aZ = int32(uint32(aY)>>15) & 127
	goto aF
H:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16971931, ak)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aq = ak
		ar = A
		as = al
		at = a0
		au = 2
		goto d
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	cC = Fn3087(m, c, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am))) = cC
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&8192 != 0 {
		goto aG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cD
aH:
	a3 = 2
	if a2 < a3 {
		ao = a3
		ap = an
		goto e
	}
	m.StepsLeft = b - 1
	cE = Fn3087(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a4 = cE
	goto M
aG:
	a2 = int32(uint32(a1)>>15) & 127
	goto aH
N:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	m.G0 = d + 32
	goto O
}
func Fn3122(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var H, ad, ae, af, ag, ah, p, ai, aj, ak, al, b, c, R, q, am int32
	var an, ao, ap, aq, ar, as, h, at, i, au, I, J, j, r, av, S int32
	var K, aw, T, ax, ay, U, az, aA, V, e, k, aB, W, s, aC, f int32
	var t, X, aD, u, Y, aE, aF, Z, aG, aH, L, N, v, g, aa, aI int32
	var w, ab, aJ, aK, ac, aL, aM, x, O, y, P, Q, aN, aO, l, n int32
	var o, aP, z, A, B, aQ, aR, aS, C, D, E, F, aT, aU, aV, aW int32
	var aX, aY, G, aZ, a0, a1 int32
	H = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	b = l0
	c = l1
	R = H
	q = H
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	h = H
i:
	at = m.G1
	if at != 0 {
		goto j
	}
	i = base.B2i32(b == 0)
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	j = i
	r = q
m:
	av = m.G1
	if j != 0 {
		goto n
	}
	S = 1
o:
	K = 0
	aw = m.G1
	if base.B2i32(aw == K)|base.B2i32(h == K) != 0 {
		goto p
	}
	T = K
q:
	if T != 0 {
		goto r
	}
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	e = j
	k = r
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	y = c
	P = e
	Q = k
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	l = y
	n = P
	o = Q
a:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	z = l
	A = n
	B = o
c:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	m.StepsLeft = d
	return
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = ai
	c = aj
	R = ak
	q = al
	goto g
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	m.StepsLeft = d
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto i
j:
	i = R
	goto k
l:
	if i != 0 {
		z = c
		A = i
		B = q
		goto c
	}
	if b&3 != 0 {
		z = c
		A = i
		B = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = I & 2048
	if J != 0 {
		z = c
		A = I
		B = J
		goto c
	}
	j = base.B2i32(I&16415 != 16389)
	r = J
	goto m
n:
	S = av
	goto o
p:
	T = S
	goto q
r:
	m.StepsLeft = d - 1
	Fn7564(m, b)
	a = m.M
	d = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		C = c
		D = j
		E = r
		F = 0
		goto b
	}
	goto s
t:
	m.StepsLeft = d - 1
	Fn3058(m, b)
	a = m.M
	d = m.StepsLeft
	U = 1
	az = m.G1
	if az == U {
		C = c
		D = j
		E = r
		F = U
		goto b
	}
	goto u
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	e = V
	k = base.B2i32(V&8192 == 0)
	goto w
x:
	if k == 0 {
		goto F
	}
	s = b + 12
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if aC <= c {
		l = c
		n = e
		o = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	f = e
	t = s
G:
	if f&8192 != 0 {
		goto H
	}
	if f&16777216 != 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = f
	N = aH
d:
	v = c << 1
	if N <= v {
		l = v
		n = L
		o = t
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&8192 != 0 {
		goto J
	}
	if g&16777216 != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = g
	O = aM
e:
	if O < 17 {
		l = v
		n = x
		o = t
		goto a
	}
	y = v
	P = x
	Q = t
	goto y
F:
	if int32(uint32(e)>>15)&127 <= c {
		l = c
		n = e
		o = k
		goto a
	}
	W = e&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	f = W
	t = k
	goto G
H:
	if f&31 == 26 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	u = aD
M:
	Y = 66584576
	if u&Y != Y {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE+16))))
	Z = aF - 12
O:
	L = u
	N = int32(uint32(Z) >> 2)
	goto d
L:
	if f&131072 != 0 {
		goto P
	}
	X = 1610612736
Q:
	u = X
	goto M
P:
	X = 1879048193
	goto Q
N:
	Z = int32(uint32(u)>>17) & 508
	goto O
I:
	aG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = f
	N = aG
	goto d
J:
	if g&31 == 26 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	w = aI
S:
	ab = 66584576
	if w&ab != ab {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+16))))
	ac = aK - 12
U:
	x = w
	O = int32(uint32(ac) >> 2)
	goto e
R:
	if g&131072 != 0 {
		goto V
	}
	aa = 1610612736
W:
	w = aa
	goto S
V:
	aa = 1879048193
	goto W
T:
	ac = int32(uint32(w)>>17) & 508
	goto U
K:
	aL = *(*int32)(unsafe.Add(a, uint32(b+12)))
	x = g
	O = aL
	goto e
z:
	m.StepsLeft = d - 1
	Fn3076(m, b, y)
	a = m.M
	d = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = y
		D = P
		E = Q
		F = 2
		goto b
	}
	goto A
B:
	m.StepsLeft = d
	return
C:
	m.StepsLeft = d - 1
	Fn4103(m, b)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		C = z
		D = A
		E = B
		F = 3
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aq, ar, as, at, au, h, av, aw, ax, ay, az, aA, d, e, c int32
	var V, q, W, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, X, x, i int32
	var aK, aL, Y, H, I, y, J, aM, Z, K, aN, aa, aO, aP, ab, r int32
	var z, aQ, aR, aS, ac, aT, ad, f, aU, A, aV, ae, af, L, aW, aX int32
	var ag, aY, ah, N, B, C, D, E, F, O, aZ, ai, a0, aj, ak, al int32
	var am, a1, G, P, Q, R, a2, an, a3, a4, s, t, u, v, a5, a6 int32
	var a7, ao, ap, S, T, a8, a9, U, ba, bb, bc, j, k, l, n, o int32
	var bd, be, bf, bg, bh, bi, p, bj, bk, bl int32
	w = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	d = l0
	e = l1
	c = l2
	V = w
	q = w
	W = w
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	g = w
g:
	aI = m.G1
	if aI == 0 {
		goto h
	}
	x = V
	i = W
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	y = x
	J = q
k:
	aM = m.G1
	if y != 0 {
		goto l
	}
	Z = 1
m:
	K = 0
	aN = m.G1
	if base.B2i32(aN == K)|base.B2i32(g == K) != 0 {
		goto n
	}
	aa = K
o:
	if aa != 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	r = y
	z = J
s:
	aQ = m.G1
	if aQ|z == 0 {
		f = r >> 1
		goto t
	}
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	ad = r
v:
	f = ad
t:
	aU = m.G1
	if aU != 0 {
		goto w
	}
	A = base.B2i32(d == 1)
x:
	aV = m.G1
	if aV == 0 {
		goto y
	}
	D = d
	E = e
	F = f
	O = A
z:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	aj = D
	ak = E
	al = F
	am = O
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	G = aj
	P = ak
	Q = al
	R = am
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	s = G
	t = P
	u = Q
	v = R
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	ao = s
	ap = t
	S = u
	T = v
L:
	a8 = m.G1
	if a8 == 0 {
		goto M
	}
	U = ao
N:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	bc = m.G1
	if bc == 0 {
		goto Q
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
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = av
	e = aA
	c = aw
	V = ax
	q = ay
	W = az
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = o
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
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
	g = aH
	goto g
h:
	aJ = m.G0
	X = aJ - 16
	m.G0 = X
	x = base.B2i32(d <= 0)
	i = X
	goto i
j:
	if x != 0 {
		G = d
		P = e
		Q = x
		R = q
		goto E
	}
	aL = base.B2i32(c == 0)
	if c == 0 {
		s = d
		t = e
		u = aL
		v = q
		goto b
	}
	Y = c & 3
	if Y != 0 {
		s = d
		t = e
		u = Y
		v = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H & 2048
	if I != 0 {
		s = d
		t = e
		u = H
		v = I
		goto b
	}
	y = base.B2i32(H&16415 != 16389)
	J = I
	goto k
l:
	Z = aM
	goto m
n:
	aa = Z
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		j = d
		k = e
		l = y
		n = J
		o = 0
		goto a
	}
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	r = ab
	z = base.B2i32(ab&1 == 0)
	goto s
u:
	m.StepsLeft = b - 1
	aS = Fn5901(m, r)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		j = d
		k = e
		l = r
		n = z
		o = ac
		goto a
	}
	ad = aS
	goto v
w:
	A = z
	goto x
y:
	if A != 0 {
		aj = d
		ak = e
		al = f
		am = A
		goto C
	}
	if f == -1 {
		goto R
	}
	aX = base.B2i32(0 <= f)
	if 0 <= f {
		B = f
		C = aX
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&8192 != 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ah = aY
T:
	N = ah ^ -1
	if f < N {
		ao = d
		ap = e
		S = f
		T = N
		goto L
	}
	B = f + 1
	C = N
c:
	D = d - 1
	E = e + 4
	F = B
	O = C
	goto z
R:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 0
	L = base.B2i32(ae&8192 == af)
	if L != af {
		aW = *(*int32)(unsafe.Add(a, uint32(c+12)))
		B = aW
		C = L
		goto c
	}
	B = int32(uint32(ae)>>15) & 127
	C = L
	goto c
S:
	ah = int32(uint32(ag)>>15) & 127
	goto T
A:
	ai = 0
	m.StepsLeft = b - 1
	Fn3129(m, c, F, ai, E, D, ai)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = D
		k = E
		l = F
		n = O
		o = 2
		goto a
	}
	goto B
D:
	m.G0 = i + 16
	m.StepsLeft = b
	return c
F:
	an = 1
	m.StepsLeft = b - 1
	Fn8601(m, G, an, -1)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == an {
		j = G
		k = P
		l = Q
		n = R
		o = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = s
		k = t
		l = u
		n = v
		o = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	a9 = *(*int32)(unsafe.Add(a, _consts[30]))
	U = a9
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16894625, i)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = U
		k = ap
		l = S
		n = T
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3207(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aZ, a0, a1, a2, a3, j, a4, a5, a6, a7, a8, a9, ba, c, P int32
	var aj, Q, R, S, T, bb, bc, bd, be, bf, bg, bh, k, bi, bj, ak int32
	var U, al, bk, bl, E, bm, am, an, p, ao, ap, f, d, V, q, e int32
	var bn, aq, bo, bp, ar, bq, F, br, as, bs, bt, G, bu, at, g, bv int32
	var bw, H, au, bx, W, by, bz, bA, bB, bC, X, bD, bE, bF, C, av int32
	var aw, bG, bH, bI, bJ, bK, bL, bM, ax, bN, ay, bO, I, J, bP, az int32
	var Y, bQ, bR, l, bS, Z, aA, bT, aB, aC, bU, bV, bW, bX, bY, bZ int32
	var aa, b0, b1, b2, aD, aE, b3, aF, h, b4, n, b5, b6, b7, b8, aG int32
	var r, b9, ca, aH, aI, cb, cc, cd, ab, ce, aJ, cf, cg, K, ch, ci int32
	var cj, L, aK, aL, aM, aN, aO, aP, ck, cl, ac, aQ, cm, aR, cn, co int32
	var N, cp, aS, ad, cq, D, cr, cs, ct, cu, cv, s, cw, cx, cy, cz int32
	var cA, cB, O, ae, af, ag, ah, aT, cC, cD, cE, cF, cG, cH, cI, aU int32
	var cJ, cK, ai, cL, aV, cM, cN, aW, cO, cP, cQ, cR, cS, cT, cU, t int32
	var cV, cW, cX, aX, cY, aY, cZ, u, v, w, x, y, z, A, B, c0 int32
	var c1, c2, c3, c4, c5, o, c6, c7, c8 int32
	i = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	c = l0
	P = i
	aj = i
	Q = i
	R = i
	S = i
	T = i
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	k = i
h:
	bi = m.G1
	if bi == 0 {
		goto i
	}
	E = aj
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	an = P
	p = E
	ao = R
	ap = S
	f = T
l:
	d = an
	V = Q
	q = ao
	e = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto n
	}
	F = V
o:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(k == as) != 0 {
		goto p
	}
	G = F
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	g = G
b:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto s
	}
	H = base.B2i32(0 <= d+1073741824)
t:
	if H != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
	h = q
x:
	b4 = m.G1
	if b4 != 0 {
		goto y
	}
	n = base.B2i32(h&1 == 0)
z:
	b5 = m.G1
	if n|b5 != 0 {
		goto A
	}
	r = h >> 1
B:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto C
	}
	aH = base.B2i32(r < 0)
D:
	if aH != 0 {
		goto E
	}
	aI = 1
F:
	if aI != 0 {
		goto G
	}
	aJ = c
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	K = aJ
J:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	L = K
	aK = r
	aL = n
	aM = g
	aN = h
	aO = e
	aP = f
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	ad = aK
P:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
	aY = L
R:
	cZ = m.G1
	if cZ == 0 {
		goto S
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
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = a4
	P = a5
	aj = a6
	Q = ba
	R = a7
	S = a8
	T = a9
	goto f
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = B
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = A
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 28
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
	k = bh
	goto h
i:
	bj = m.G0
	ak = 16
	U = bj - ak
	m.G0 = U
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	bk = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bl = Fn8588(m, bk)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + ak
	E = base.B2i32(base.B2i32(bl != 0) == 0)
	goto j
k:
	if E != 0 {
		L = c
		aK = P
		aL = E
		aM = Q
		aN = R
		aO = S
		aP = T
		goto N
	}
	am = 0
	an = am
	p = c + 12
	ao = 1
	ap = am
	f = c + 20
	goto l
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&8192 == 0 {
		goto T
	}
	if uint32(int32(uint32(aq)>>15)&127) <= uint32(d) {
		g = p
		goto b
	}
	ar = p
U:
	bq = *(*int32)(unsafe.Add(a, uint32(ar+e)))
	F = bq
	goto o
T:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bo <= d {
		g = V
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = bp
	goto U
p:
	m.StepsLeft = b - 1
	bs = Fn8777(m, F)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		u = c
		v = d
		w = p
		x = F
		y = q
		z = e
		A = f
		B = 0
		goto a
	}
	G = bs
	goto q
r:
	at = base.B2i32(G&-3 == 0)
	if G&-3 == 0 {
		g = at
		goto b
	}
	d = d + 1
	V = at
	q = q + 2
	e = e + 4
	goto m
s:
	H = p
	goto t
u:
	au = bv
	goto v
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 1) != 0 {
		goto V
	}
	aF = q
W:
	h = aF
	goto x
V:
	W = 0
	by = m.G1
	if by == 2 {
		goto X
	}
	C = d
	av = W
	aw = W
Y:
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	ax = W
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	I = av
	J = aw
ac:
	bP = m.G1
	az = 0
	if base.B2i32(bP == az)|base.B2i32(ax == az) != 0 {
		goto ad
	}
	l = I
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b3 = m.G1
	if b3 == aE {
		u = c
		v = d
		w = H
		x = g
		y = q
		z = e
		A = f
		B = aE
		goto a
	}
	aF = aD
	goto W
X:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	C = bD
	av = bE
	aw = bF
	goto Y
ag:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = J
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aD = 0
	goto c
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ax = bM
	goto aa
ab:
	ay = C >> 31
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	I = bO
	J = ay ^ C - ay
	goto ac
ad:
	Y = 1
	m.StepsLeft = b - 1
	bQ = Fn3252(m, I, Y, Y)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == Y {
		goto ag
	}
	l = bQ
	goto ae
af:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z&16384 != 0 {
		goto ah
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = J
	aB = Z
	aC = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aC
	if C < 0 {
		goto aj
	}
ak:
	aD = l
	goto c
ah:
	aA = Z&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	aB = aA
	aC = J
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l))) = aB & -8193
	goto ak
y:
	n = H
	goto z
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 2) != 0 {
		goto al
	}
	aG = d
am:
	r = aG
	goto B
al:
	m.StepsLeft = b - 1
	b7 = Fn5901(m, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		u = c
		v = d
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 2
		goto a
	}
	aG = b7
	goto am
C:
	aH = n
	goto D
E:
	aI = b9
	goto F
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 3) != 0 {
		goto an
	}
	ab = c
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	aJ = ab
	goto H
an:
	m.StepsLeft = b - 1
	cc = Fn3088(m, c, 0, r)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		u = c
		v = r
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 3
		goto a
	}
	ab = cc
	goto ao
ap:
	m.StepsLeft = b
	return ab
I:
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	K = cg
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16864607, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		u = K
		v = r
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cl = m.G0
	ac = cl - 16
	m.G0 = ac
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cm = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn8605(m, cm)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto aq
	}
	N = 0
ar:
	m.G0 = ac + 16
	if N&1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	cp = Fn7945(m, N)
	a = m.M
	b = m.StepsLeft
	aS = cp
at:
	ad = aS
	goto P
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+32)))
	N = co
	goto ar
as:
	aS = N<<8 | 14
	goto at
Q:
	D = 0
	cr = m.G1
	if cr == 2 {
		goto au
	}
	O = L
	ae = ad
	af = D
	ag = D
	ah = D
	aT = D
av:
	cC = m.G1
	if cC == 2 {
		goto aw
	}
	aU = D
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	ai = aT
az:
	cL = m.G1
	aV = 0
	if base.B2i32(cL == aV)|base.B2i32(aU == aV) != 0 {
		goto aA
	}
	aW = O
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		u = L
		v = ad
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = 5
		goto a
	}
	aY = aX
	goto R
au:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	O = cw
	ae = cx
	af = cy
	ag = cz
	ah = cA
	aT = cB
	goto av
aD:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ai
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	aX = 0
	goto d
aw:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aU = cI
	goto ax
ay:
	m.StepsLeft = b - 1
	cK = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ai = cK
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn3843(m, O, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aD
	}
	aW = cM
	goto aB
aC:
	aX = aW
	goto d
S:
	m.StepsLeft = b
	return aY
}
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, v, d, ar int32
	var as, V, w, bp, bq, br, bs, bt, bu, bv, l, bw, at, bx, W, x int32
	var c, y, by, X, z, au, av, bz, aw, ax, ay, az, n, A, Y, Z int32
	var bA, bB, aA, bC, bD, aB, B, bE, aC, bF, aD, aE, e, C, i, o int32
	var bG, aa, bH, D, bI, aF, aG, bJ, ab, bK, bL, bM, bN, bO, ac, bP int32
	var bQ, bR, p, aH, aI, bS, bT, bU, bV, bW, bX, bY, aJ, bZ, aK, b0 int32
	var E, F, b1, aL, ad, b2, b3, f, b4, ae, aM, b5, aN, aO, b6, b7 int32
	var b8, b9, ca, cb, af, cc, cd, ce, aP, aQ, cf, aR, aS, ag, cg, ah int32
	var aT, aU, aV, aW, aX, j, aY, q, r, G, aZ, ch, ai, s, ci, H int32
	var cj, aj, ck, cl, cm, cn, co, ak, cp, cq, cr, t, a0, a1, cs, ct int32
	var cu, cv, cw, cx, cy, a2, cz, a3, cA, I, J, cB, a4, al, cC, cD int32
	var g, cE, am, a5, cF, a6, a7, cG, cH, cI, cJ, cK, cL, an, cM, cN int32
	var cO, a8, cP, a9, ao, cQ, K, ap, cR, cS, cT, L, cU, aq, cV, cW int32
	var ba, bb, bc, cX, bd, N, cY, O, P, Q, R, S, T, U, cZ, c0 int32
	var c1, c2, c3, c4, k, c5, c6, c7 int32
	u = 0
	be = m.G1
	if be == 2 {
		goto f
	}
	v = l0
	d = l1
	ar = l2
	as = u
	V = u
	w = u
g:
	bp = m.G1
	if bp == 2 {
		goto h
	}
	l = u
i:
	bw = m.G1
	if bw == 0 {
		goto j
	}
	x = v
	c = ar
	y = as
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	n = x
	A = d
	Y = y
	Z = V
m:
	bA = m.G1
	if bA|A == 0 {
		B = n >> 1
		goto n
	}
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(l == aA) != 0 {
		goto o
	}
	aB = n
p:
	B = aB
n:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	aD = A
	aE = Y
r:
	e = B
	C = aD
	i = aE
	o = Z
b:
	bG = m.G1
	if bG != 0 {
		goto s
	}
	aa = base.B2i32(e <= 0)
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	D = aa
v:
	bI = m.G1
	if bI|D == 0 {
		goto w
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aR = i
y:
	aS = D
	ag = aR
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	aU = e
	aV = aS
	aW = c
	aX = o
B:
	j = aU
	aY = aV
	q = aW
	r = ag
	G = aX
	aZ = w
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = m.G1
	if ch == 0 {
		goto D
	}
	ai = aY
	s = aZ
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	H = ai
G:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a9 = H
I:
	ao = a9
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	K = j
	ap = q
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
	L = r
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
P:
	cW = m.G1
	if cW == 0 {
		N = L
		goto c
	}
	ba = K
	bb = L
Q:
	if ba != 0 {
		goto R
	}
	bc = 3
S:
	cX = m.G1
	if cX != 0 {
		goto T
	}
	bd = bc
U:
	N = bd
c:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	v = bj
	d = bo
	ar = bk
	as = bl
	V = bm
	w = bn
	goto g
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = U
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 24
	m.StepsLeft = b
	return 0
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	l = bv
	goto i
j:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if at&8192 != 0 {
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v+12)))
	W = bx
X:
	x = W
	c = W
	y = base.B2i32(d == 0)
	goto k
W:
	W = int32(uint32(at)>>15) & 127
	goto X
l:
	if y != 0 {
		e = x
		C = d
		i = y
		o = V
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	z = X & 8192
	if z == 0 {
		goto Y
	}
	aw = base.B2i32(X&4161536 == 0)
	if X&4161536 == 0 {
		e = c
		C = d
		i = aw
		o = z
		goto b
	}
	ax = aw
	ay = d + 12
Z:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	n = az
	A = base.B2i32(az&1 == 0)
	Y = ax
	Z = z
	goto m
Y:
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	av = base.B2i32(au <= 0)
	if au <= 0 {
		e = x
		C = d
		i = av
		o = z
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ax = av
	ay = bz
	goto Z
o:
	m.StepsLeft = b - 1
	bC = Fn5901(m, n)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = n
		P = A
		Q = c
		R = Y
		S = Z
		T = w
		U = 0
		goto a
	}
	aB = bC
	goto p
q:
	aC = 1
	bF = base.B2i32(c < B)
	if c < B {
		N = aC
		goto c
	}
	aD = bF
	aE = aC
	goto r
s:
	aa = C
	goto t
u:
	if aa != 0 {
		ba = e
		bb = i
		goto Q
	}
	D = base.B2i32(c+1073741824 < 0)
	goto v
w:
	aF = 1
	aG = c << (uint(aF) % 32)
	aS = aG
	ag = aG | aF
	goto z
x:
	ab = 0
	bK = m.G1
	if bK == 2 {
		goto aa
	}
	p = c
	aH = ab
	aI = ab
ab:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aJ = ab
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	E = aH
	F = aI
af:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(aJ == aL) != 0 {
		goto ag
	}
	f = E
ah:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cf = m.G1
	if cf == aQ {
		O = e
		P = D
		Q = c
		R = i
		S = o
		T = w
		U = aQ
		goto a
	}
	aR = aP
	goto y
aa:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	p = bP
	aH = bQ
	aI = bR
	goto ab
aj:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(af))) = p
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aP = 0
	goto d
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aJ = bY
	goto ad
ae:
	aK = p >> 31
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	E = b0
	F = aK ^ p - aK
	goto af
ag:
	ad = 1
	m.StepsLeft = b - 1
	b2 = Fn3252(m, E, ad, ad)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == ad {
		goto aj
	}
	f = b2
	goto ah
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae&16384 != 0 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = F
	aN = ae
	aO = 1
al:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aO
	if p < 0 {
		goto am
	}
an:
	aP = f
	goto d
ak:
	aM = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
	aO = F
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(f))) = aN & -8193
	goto an
A:
	if e == 1 {
		N = ag
		goto c
	}
	ah = 1
	aT = c << (uint(ah) % 32)
	aU = c + 1073741823
	aV = aT
	aW = aT - ah
	aX = e + ah
	goto B
D:
	ai = q
	s = base.B2i32(0 <= j)
	goto E
F:
	if s != 0 {
		ao = ai
		goto J
	}
	H = j - 1073741824
	goto G
H:
	aj = 0
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	t = H
	a0 = aj
	a1 = aj
ap:
	cs = m.G1
	if cs == 2 {
		goto aq
	}
	a2 = aj
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
	I = a0
	J = a1
at:
	cB = m.G1
	a4 = 0
	if base.B2i32(cB == a4)|base.B2i32(a2 == a4) != 0 {
		goto au
	}
	g = I
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		O = j
		P = H
		Q = q
		R = r
		S = G
		T = s
		U = 2
		goto a
	}
	a9 = a8
	goto I
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	t = cp
	a0 = cq
	a1 = cr
	goto ap
ax:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = J
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	a8 = 0
	goto e
aq:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a2 = cy
	goto ar
as:
	a3 = t >> 31
	cA = *(*int32)(unsafe.Add(a, _consts[2]))
	I = cA
	J = a3 ^ t - a3
	goto at
au:
	al = 1
	m.StepsLeft = b - 1
	cC = Fn3252(m, I, al, al)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == al {
		goto ax
	}
	g = cC
	goto av
aw:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am&16384 != 0 {
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = J
	a6 = am
	a7 = 1
az:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a7
	if t < 0 {
		goto aA
	}
aB:
	a8 = g
	goto e
ay:
	a5 = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	a6 = a5
	a7 = J
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 & -8193
	goto aB
K:
	K = j - 1
	ap = q - 2
	goto L
M:
	m.StepsLeft = b - 1
	cS = Fn5913(m, r, ao)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		O = K
		P = ao
		Q = ap
		R = r
		S = G
		T = s
		U = 3
		goto a
	}
	L = cS
	goto N
O:
	aq = G - 1
	cV = base.B2i32(2 < uint32(aq))
	if 2 < uint32(aq) {
		j = K
		aY = cV
		q = ap
		r = L
		G = aq
		aZ = s
		goto C
	}
	goto P
R:
	bc = 1
	goto S
T:
	bd = bb
	goto U
V:
	m.StepsLeft = b
	return N
}
func Fn3309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bh, bi, bj, bk, bl, E, bm, bn, bo, p, r, aE, bp, bq, br int32
	var bs, bt, bu, bv, e, bw, F, bx, aF, aG, by, s, x, bz, aH, bA int32
	var aI, bB, bC, ab, bD, G, bE, bF, aJ, bG, ac, bH, g, c, aK, bI int32
	var y, bJ, bK, f, bL, bM, aL, bN, bO, H, bP, bQ, bR, ad, bS, I int32
	var bT, bU, bV, bW, z, aM, bX, A, bY, bZ, b0, b1, b2, B, b3, b4 int32
	var b5, b6, b7, C, t, aN, aO, ae, b8, b9, ca, cb, cc, cd, ce, J int32
	var cf, cg, aP, ch, ci, af, h, cj, K, ck, aQ, cl, cm, L, cn, co int32
	var N, cp, cq, aR, cr, ag, cs, ct, cu, ah, ai, aj, cv, aS, cw, cx int32
	var cy, ak, al, am, an, ao, cz, cA, cB, cC, cD, cE, D, cF, cG, cH int32
	var cI, cJ, aT, aU, aV, cK, aW, ap, cL, O, cM, cN, cO, cP, cQ, P int32
	var cR, cS, cT, aX, aY, aZ, cU, cV, cW, cX, cY, cZ, c0, aq, c1, c2 int32
	var ar, a0, c3, Q, R, as, c4, a1, c5, c6, i, c7, at, c8, c9, da int32
	var a2, db, dc, a3, a4, a5, dd, de, df, dg, dh, di, S, dj, dk, dl int32
	var a6, dm, au, dn, u, T, do, a7, dp, dq, dr, ds, dt, U, du, dv int32
	var dw, dx, av, aw, ax, a8, dy, dz, dA, dB, dC, dD, dE, ay, dF, dG int32
	var v, V, W, q, dH, a9, dI, dJ, dK, dL, az, dM, aA, dN, dO, ba int32
	var dP, bb, bc, dQ, dR, dS, dT, dU, dV, X, dW, dX, dY, bd, dZ, be int32
	var d0, j, k, l, n, d1, d2, d3, d4, d5, d6, Y, d7, d8, d9 int32
	var ea, d, eb, w, bf, bg, aB, ec, Z, ed, aC, aa, o float64
	_ = cw
	aD = 0
	bh = m.G1
	if bh == 2 {
		goto k
	}
	p = l0
	r = l1
	aE = aD
	d = float64(0)
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	e = aD
n:
	bw = m.G1
	if bw != 0 {
		goto o
	}
	F = base.B2i32(r&1 == 0)
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	s = r
	x = F
r:
	bz = m.G1
	if x != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
	G = p
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ac = G
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	g = ac
	c = s
	aK = x
z:
	bI = m.G1
	if bI != 0 {
		goto A
	}
	y = base.B2i32(c == 0)
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	f = y
D:
	bL = m.G1
	if bL == 0 {
		goto E
	}
F:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	H = g
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	ad = H
J:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	I = ad
L:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	w = d
N:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto O
	}
	z = base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000)))
P:
	if z != 0 {
		goto Q
	}
	aM = 1
R:
	if aM != 0 {
		goto S
	}
	aV = z
	aB = w
T:
	cK = m.G1
	if cK == 0 {
		goto U
	}
	ap = aV
	Z = aB
V:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	au = ap
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	u = au
	T = f
	aa = Z
c:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
	be = u
aa:
	d0 = m.G1
	if d0 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ea = *(*float64)(unsafe.Add(a, uint32(E)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = bm
	r = bo
	aE = bn
	d = ea
	goto l
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = n
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(Y)+12)) = o
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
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
	e = bv
	goto n
o:
	F = aE
	goto p
q:
	if F != 0 {
		g = p
		c = r
		aK = F
		goto z
	}
	aF = r >> 1
	aG = r >> 31
	by = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	s = aF ^ aG - aG
	x = int32(uint32(by&32)>>5) ^ base.B2i32(aF <= 0)
	goto r
s:
	aH = bz
	goto t
u:
	bA = m.G1
	aI = 0
	if base.B2i32(bA == aI)|base.B2i32(e == aI) != 0 {
		goto ac
	}
	ab = p
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
	G = ab
	goto v
ac:
	m.StepsLeft = b - 1
	bB = Fn3310(m, p, s)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = p
		k = s
		l = x
		o = d
		n = 0
		goto a
	}
	ab = bB
	goto ad
ae:
	m.StepsLeft = b
	return ab
w:
	m.StepsLeft = b - 1
	bF = Fn3311(m, G, s)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bG = m.G1
	if bG == aJ {
		j = G
		k = s
		l = x
		o = d
		n = aJ
		goto a
	}
	ac = bF
	goto x
y:
	m.StepsLeft = b
	return ac
A:
	y = aK
	goto B
C:
	if y != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	if c&2 != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	f = bK&31 - 4
	goto D
E:
	switch f {
	case 0:
		I = g
		goto L
	default:
		u = g
		T = f
		aa = d
		goto c
	case 6:
	}
	goto F
G:
	aL = 1
	m.StepsLeft = b - 1
	bN = Fn3312(m, g, c, aL)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aL {
		j = g
		k = c
		l = f
		o = d
		n = 2
		goto a
	}
	H = bN
	goto H
I:
	m.StepsLeft = b - 1
	bQ = Fn3267(m, H)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = H
		k = c
		l = f
		o = d
		n = 3
		goto a
	}
	ad = bQ
	goto J
K:
	m.StepsLeft = b
	return ad
M:
	m.StepsLeft = b - 1
	eb = Fn3301(m, I)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = I
		k = c
		l = f
		o = d
		n = 4
		goto a
	}
	w = eb
	goto N
O:
	z = I
	goto P
Q:
	aM = bV
	goto R
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
ag:
	cJ = m.G1
	if cJ != 0 {
		goto ah
	}
	aT = base.F64_lt(w, float64(0))
	if aT != 0 {
		goto ai
	}
	bf = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	aU = aT
	bg = bf
ak:
	aV = aU
	aB = bg
	goto T
af:
	A = 0
	bY = m.G1
	if bY == 2 {
		goto al
	}
	C = 16883574
	t = A
	aN = A
	aO = A
	ae = A
am:
	b8 = m.G1
	if b8 == 2 {
		goto an
	}
	J = A
ao:
	cf = m.G1
	if cf == 0 {
		goto ap
	}
	af = aN
	h = aO
aq:
	cj = m.G1
	if cj == 0 {
		goto ar
	}
	K = af
as:
	ck = m.G1
	aQ = 0
	if base.B2i32(ck == aQ)|base.B2i32(J == aQ) != 0 {
		goto at
	}
	L = K
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	N = ae
aw:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(J == 1) != 0 {
		goto ax
	}
	ag = t
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	ah = C
	ai = ag
	aj = L
aA:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(J == 2) != 0 {
		goto aB
	}
e:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
f:
	cI = m.G1
	if cI == 1 {
		j = z
		k = c
		l = f
		o = w
		n = 5
		goto a
	}
	goto ag
al:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = b3
	t = b7
	aN = b4
	aO = b5
	ae = b6
	goto am
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ao
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	goto f
an:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	J = ce
	goto ao
ap:
	cg = m.G0
	aP = cg - 16
	m.G0 = aP
	m.StepsLeft = b - 1
	ch = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	af = base.B2i32(ci&-3 == 0)
	h = aP
	goto aq
ar:
	if af != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	K = h + 8
	goto as
at:
	m.StepsLeft = b - 1
	cl = Fn8830(m, K)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ak = C
		al = t
		am = K
		an = ae
		ao = 0
		goto d
	}
	L = cl
	goto au
av:
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = co
	goto aw
ax:
	m.StepsLeft = b - 1
	cq = Fn4000(m, 0, L, N, C, t)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cr = m.G1
	if cr == aR {
		ak = C
		al = t
		am = L
		an = N
		ao = aR
		goto d
	}
	ag = cq
	goto ay
az:
	ct = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = ct
	ai = cu
	aj = h + 12
	goto aA
aB:
	aS = 1
	m.StepsLeft = b - 1
	cw = Fn8712(m, ah, ai, aS, aj)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aS {
		ak = ah
		al = ai
		am = aj
		an = N
		ao = 2
		goto d
	}
	goto e
aC:
	m.G0 = h + 16
	goto f
ah:
	aU = z
	bg = w
	goto ak
ai:
	bf = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
U:
	aW = c + 12
	ec = *(*float64)(unsafe.Add(a, uint32(aW)))
	ap = aW
	Z = base.F64_add(aB, ec)
	goto V
W:
	O = 0
	cM = m.G1
	if cM == 2 {
		goto aD
	}
	aC = Z
	aX = O
	aY = O
	aZ = O
aE:
	cU = m.G1
	if cU == 2 {
		goto aF
	}
	aq = O
aG:
	c1 = m.G1
	if c1 == 0 {
		goto aH
	}
	Q = aX
	R = aY
	as = aZ
aI:
	c4 = m.G1
	a1 = 0
	if base.B2i32(c4 == a1)|base.B2i32(aq == a1) != 0 {
		goto aJ
	}
	i = Q
aK:
	c7 = m.G1
	if c7 == 0 {
		goto aL
	}
	at = R
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
aO:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aq == 1) != 0 {
		goto aP
	}
b:
	dc = m.G1
	if dc == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		j = ap
		k = c
		l = f
		o = Z
		n = 6
		goto a
	}
	au = a6
	goto X
aD:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ed = *(*float64)(unsafe.Add(a, uint32(P)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aC = ed
	aX = cT
	aY = cR
	aZ = cS
	goto aE
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a5
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = as
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	a6 = 0
	goto g
aF:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aq = c0
	goto aG
aH:
	c2 = m.G0
	ar = c2 - 16
	m.G0 = ar
	a0 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a0
	c3 = *(*int32)(unsafe.Add(a, _consts[31]))
	Q = a0
	R = c3
	as = ar
	goto aI
aJ:
	m.StepsLeft = b - 1
	c5 = Fn4462(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		a3 = Q
		a4 = R
		a5 = 0
		goto h
	}
	i = c5
	goto aK
aL:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aC
	at = base.B2i32(i == 0)
	goto aM
aN:
	if at != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if c9&8 != 0 {
		goto b
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn8431(m, i)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	db = m.G1
	if db == a2 {
		a3 = i
		a4 = at
		a5 = a2
		goto h
	}
	goto b
aQ:
	m.G0 = as + 16
	a6 = i
	goto g
Y:
	m.StepsLeft = b
	return au
Z:
	a7 = 0
	dp = m.G1
	if dp == 2 {
		goto aR
	}
	av = u
	aw = c
	ax = 43
	a8 = a7
aS:
	dy = m.G1
	if dy == 2 {
		goto aT
	}
	ay = a7
aU:
	dF = m.G1
	if dF == 0 {
		goto aV
	}
	V = av
	W = aw
	q = a8
aW:
	dH = m.G1
	a9 = 0
	if base.B2i32(dH == a9)|base.B2i32(ay == a9) != 0 {
		goto aX
	}
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	az = V
a0:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
	ba = W
a2:
	dP = m.G1
	if dP == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		j = u
		k = c
		l = T
		o = aa
		n = 7
		goto a
	}
	be = bd
	goto aa
aR:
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
	av = du
	aw = dv
	ax = dw
	a8 = dx
	goto aS
j:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bc
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	bd = 0
	goto i
aT:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ay = dE
	goto aU
aV:
	dG = m.G0
	v = dG - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	V = v + 12
	W = v + 8
	q = v
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5883(m, V, W)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bb = V
		bc = 0
		goto j
	}
	goto aY
aZ:
	dK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = dL
	goto a0
a1:
	aA = 1
	m.StepsLeft = b - 1
	dN = Fn8625(m, az, ax, aA, q)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == aA {
		bb = az
		bc = aA
		goto j
	}
	ba = dN
	goto a2
a3:
	m.G0 = q + 16
	bd = ba
	goto i
ab:
	m.StepsLeft = b
	return be
}
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a9, ba, bb, bc, bd, i, be, bf, bg, bh, bi, bj, bk, j, c int32
	var q, an, ao, ap, aq, bl, bm, bn, bo, bp, bq, br, v, bs, ar, as int32
	var at, au, av, aw, w, r, s, J, bt, t, bu, ax, bv, ay, bw, bx int32
	var K, by, x, bz, bA, az, bB, L, bC, h, aA, bD, aB, bE, N, aC int32
	var aD, bF, y, bG, z, O, bH, bI, bJ, o, bK, aE, bL, bM, e, p int32
	var aF, bN, bO, A, P, aG, bP, bQ, B, Q, R, d, S, f, k, C int32
	var D, E, aH, T, U, V, aI, W, aJ, X, Y, Z, aK, aL, u, aM int32
	var aN, g, aa, aO, aP, ab, ac, bR, aQ, aR, ad, aS, ae, aT, af, F int32
	var G, bS, ag, bT, aU, bU, aV, bV, aW, aX, H, aY, ah, ai, aj, ak int32
	var bW, bX, bY, bZ, b0, b1, l, b2, b3, b4 int32
	var al, aZ, b5, b6, a0, b7, b8, a1, a2, am, a3, b9, ca, a4, I, a5 int64
	var cb, a6, a7, a8 int64
	n = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	j = l0
	c = l1
	q = l2
	an = n
	ao = n
	ap = n
	aq = n
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	v = n
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	aw = n
	w = an
	r = ao
	s = ap
	J = aq
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	t = q
n:
	bu = m.G1
	if t != 0 {
		goto o
	}
	ax = 1
p:
	if ax != 0 {
		goto q
	}
	x = j
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
	L = x
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	h = L
	aA = t
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	z = aA
	O = r
x:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 2) != 0 {
		goto y
	}
	o = z
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = be
	c = bf
	q = bg
	an = bk
	ao = bh
	ap = bi
	aq = bj
	goto h
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ak
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 28
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto j
k:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = 13
	at = int32(uint32(ar)>>(uint(as)%32)) & 1
	au = base.B2i32(at == q)
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = base.B2i32(au == int32(uint32(av&8192)>>(uint(as)%32)))
	w = ar
	r = at
	s = av
	J = au
	goto l
m:
	if aw != 0 {
		h = j
		aA = q
		goto v
	}
	t = base.B2i32(q != r)
	goto n
o:
	ax = bu
	goto p
q:
	bv = m.G1
	ay = 0
	if base.B2i32(bv == ay)|base.B2i32(v == ay) != 0 {
		goto B
	}
	K = j
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	x = K
	goto r
B:
	m.StepsLeft = b - 1
	bw = Fn3313(m, c, j)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ah = j
		ai = t
		aj = r
		ak = 0
		goto b
	}
	K = bw
	goto C
D:
	m.StepsLeft = b
	return K
s:
	m.StepsLeft = b - 1
	bA = Fn3313(m, x, c)
	a = m.M
	b = m.StepsLeft
	az = 1
	bB = m.G1
	if bB == az {
		ah = x
		ai = t
		aj = r
		ak = az
		goto b
	}
	L = bA
	goto t
u:
	m.StepsLeft = b
	return L
w:
	aB = s & 16384
	if aB == 0 {
		goto E
	}
	N = int32(uint32(s)>>15) & 511
F:
	if w&16384 == 0 {
		goto G
	}
	aD = int32(uint32(w)>>15) & 511
	if uint32(N) <= uint32(aD) {
		y = aD
		goto c
	}
H:
	if aB == 0 {
		goto I
	}
	y = int32(uint32(s)>>15) & 511
c:
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	z = y + 1
	O = bG
	goto x
E:
	bE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	N = bE
	goto F
G:
	aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(aC) < uint32(N) {
		goto H
	}
	y = aC
	goto c
I:
	bF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	y = bF
	goto c
y:
	m.StepsLeft = b - 1
	bI = Fn3252(m, O, z, J)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		ah = h
		ai = z
		aj = O
		ak = 2
		goto b
	}
	o = bI
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE&16384 == 0 {
		goto J
	}
	e = o + 12
	p = int32(uint32(aE)>>15) & 511
K:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if aF&16384 == 0 {
		goto L
	}
	A = int32(uint32(aF)>>15) & 511
	P = h + 12
M:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&16384 == 0 {
		goto N
	}
	B = int32(uint32(aG)>>15) & 511
	Q = c + 12
O:
	R = 0
	if uint32(A) <= uint32(B) {
		goto P
	}
	d = A
	S = Q
	f = B
	k = P
Q:
	al = base.I64_extend_i32_u(R)
	if f == 0 {
		I = al
		goto e
	}
	if f != 1 {
		goto R
	}
	aI = R
	a3 = al
S:
	W = aI << 2
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(W+k))))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(S+W))))
	a4 = b9 + (a3 + ca)
	*(*uint32)(unsafe.Add(a, uint32(e+W))) = uint32(a4)
	I = int64(uint64(a4) >> 32)
e:
	if uint32(f) < uint32(d) {
		goto T
	}
	u = f
	a8 = I
U:
	if uint32(u) < uint32(p) {
		goto V
	}
a:
	m.StepsLeft = b
	return o
J:
	bL = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(o+12)))
	e = bL
	p = bM
	goto K
L:
	bN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(h+16)))
	A = bN
	P = bO
	goto M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = bP
	Q = bQ
	goto O
P:
	d = B
	S = P
	f = A
	k = Q
	goto Q
R:
	C = S
	D = e
	E = k
	aH = R
	aZ = al
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	a0 = b5 + (aZ + b6)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(a0)
	T = 4
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(E+T))))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(C+T))))
	a1 = 32
	a2 = b7 + (b8 + int64(uint64(a0)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(D+T))) = uint32(a2)
	am = int64(uint64(a2) >> (uint(a1) % 64))
	U = 8
	V = aH + 2
	if f&-2 != V {
		C = C + U
		D = D + U
		E = E + U
		aH = V
		aZ = am
		goto W
	}
	if f&1 == 0 {
		I = am
		goto e
	}
	aI = V
	a3 = am
	goto S
d:
	if base.B2i32(e == k)&base.B2i32(p == d) != 0 {
		goto a
	}
	if uint32(g) < uint32(d) {
		goto X
	}
	H = g
Y:
	if uint32(p) <= uint32(H) {
		goto a
	}
	aY = (p - H) << 2
	if aY == 0 {
		goto a
	}
	base.MemoryFill(m, e+H<<2, int32(0), aY)
	goto a
T:
	aJ = f << 2
	X = k + aJ
	Y = e + aJ
	Z = f
	a5 = I
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		g = Z
		goto d
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	a6 = cb + 1
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(a6)
	aK = 4
	a7 = int64(uint64(a6) >> 32)
	aL = Z + 1
	if d != aL {
		X = X + aK
		Y = Y + aK
		Z = aL
		a5 = a7
		goto Z
	}
	u = d
	a8 = a7
	goto U
V:
	if a8 == 0 {
		g = u
		goto d
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(e+u<<2))) = aM
	aN = u + aM
	if aN != p {
		g = aN
		goto d
	}
	goto a
X:
	aa = (d - g) & 3
	if aa != 0 {
		goto aa
	}
	ad = g
ab:
	if uint32(g-d) <= 4294967292 {
		goto ac
	}
f:
	H = d
	goto Y
aa:
	aO = g << 2
	aP = aa
	ab = k + aO
	ac = e + aO
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	aQ = 4
	aR = aP - 1
	if aR != 0 {
		aP = aR
		ab = ab + aQ
		ac = ac + aQ
		goto ad
	}
	ad = aa + g
	goto ab
ac:
	aS = ad << 2
	ae = e
	aT = d - ad
	af = k
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = ae + aS
	G = aS + af
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	ag = 4
	bT = *(*int32)(unsafe.Add(a, uint32(G+ag)))
	*(*int32)(unsafe.Add(a, uint32(F+ag))) = bT
	aU = 8
	bU = *(*int32)(unsafe.Add(a, uint32(G+aU)))
	*(*int32)(unsafe.Add(a, uint32(F+aU))) = bU
	aV = 12
	bV = *(*int32)(unsafe.Add(a, uint32(G+aV)))
	*(*int32)(unsafe.Add(a, uint32(F+aV))) = bV
	aW = 16
	aX = aT - ag
	if aX != 0 {
		ae = ae + aW
		aT = aX
		af = af + aW
		goto ae
	}
	goto f
	goto f
}
func Fn3314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bg, bh, bi, bj, bk, E, bl, bm, bn, p, r, aE, bo, bp, bq int32
	var br, bs, bt, bu, e, bv, F, bw, aF, aG, bx, s, x, by, aH, bz int32
	var aI, bA, bB, ab, bC, G, bD, bE, aJ, bF, ac, bG, g, c, aK, bH int32
	var y, bI, bJ, f, bK, bL, bM, bN, H, bO, bP, bQ, ad, bR, I, bS int32
	var bT, bU, bV, z, aL, bW, A, bX, bY, bZ, b0, b1, B, b2, b3, b4 int32
	var b5, b6, C, t, aM, aN, ae, b7, b8, b9, ca, cb, cc, cd, J, ce int32
	var cf, aO, cg, ch, af, h, ci, K, cj, aP, ck, cl, L, cm, cn, N int32
	var co, cp, aQ, cq, ag, cr, cs, ct, ah, ai, aj, cu, aR, cv, cw, cx int32
	var ak, al, am, an, ao, cy, cz, cA, cB, cC, cD, D, cE, cF, cG, cH int32
	var cI, aS, aT, aU, cJ, aV, ap, cK, O, cL, cM, cN, cO, cP, P, cQ int32
	var cR, cS, aW, aX, aY, cT, cU, cV, cW, cX, cY, cZ, aq, c0, c1, ar int32
	var aZ, c2, Q, R, as, c3, a0, c4, c5, i, c6, at, c7, c8, c9, a1 int32
	var da, db, a2, a3, a4, dc, dd, de, df, dg, dh, S, di, dj, dk, a5 int32
	var dl, au, dm, u, T, dn, a6, do, dp, dq, dr, ds, U, dt, du, dv int32
	var dw, av, aw, ax, a7, dx, dy, dz, dA, dB, dC, dD, ay, dE, dF, v int32
	var V, W, q, dG, a8, dH, dI, dJ, dK, az, dL, aA, dM, dN, a9, dO int32
	var ba, bb, dP, dQ, dR, dS, dT, dU, X, dV, dW, dX, bc, dY, bd, dZ int32
	var j, k, l, n, d0, d1, d2, d3, d4, d5, Y, d6, d7, d8 int32
	var d9, d, ea, w, be, bf, aB, eb, Z, ec, aC, aa, o float64
	_ = cv
	aD = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	p = l0
	r = l1
	aE = aD
	d = float64(0)
l:
	bo = m.G1
	if bo == 2 {
		goto m
	}
	e = aD
n:
	bv = m.G1
	if bv != 0 {
		goto o
	}
	F = base.B2i32(r&1 == 0)
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	s = r
	x = F
r:
	by = m.G1
	if x != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
	G = p
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ac = G
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	g = ac
	c = s
	aK = x
z:
	bH = m.G1
	if bH != 0 {
		goto A
	}
	y = base.B2i32(c == 0)
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	f = y
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
F:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	H = g
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	ad = H
J:
	bR = m.G1
	if bR == 0 {
		goto K
	}
	I = ad
L:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	w = d
N:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto O
	}
	z = base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000)))
P:
	if z != 0 {
		goto Q
	}
	aL = 1
R:
	if aL != 0 {
		goto S
	}
	aU = z
	aB = w
T:
	cJ = m.G1
	if cJ == 0 {
		goto U
	}
	ap = aU
	Z = aB
V:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	au = ap
X:
	dm = m.G1
	if dm == 0 {
		goto Y
	}
	u = au
	T = f
	aa = Z
c:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
	bd = u
aa:
	dZ = m.G1
	if dZ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d9 = *(*float64)(unsafe.Add(a, uint32(E)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = bl
	r = bn
	aE = bm
	d = d9
	goto l
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = n
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(Y)+12)) = o
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 20
	m.StepsLeft = b
	return 0
m:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto n
o:
	F = aE
	goto p
q:
	if F != 0 {
		g = p
		c = r
		aK = F
		goto z
	}
	aF = r >> 1
	aG = r >> 31
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	s = aF ^ aG - aG
	x = int32(uint32(bx&32)>>5) ^ base.B2i32(aF <= 0)
	goto r
s:
	aH = by
	goto t
u:
	bz = m.G1
	aI = 0
	if base.B2i32(bz == aI)|base.B2i32(e == aI) != 0 {
		goto ac
	}
	ab = p
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
	G = ab
	goto v
ac:
	m.StepsLeft = b - 1
	bA = Fn3311(m, p, s)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = p
		k = s
		l = x
		o = d
		n = 0
		goto a
	}
	ab = bA
	goto ad
ae:
	m.StepsLeft = b
	return ab
w:
	m.StepsLeft = b - 1
	bE = Fn3310(m, G, s)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bF = m.G1
	if bF == aJ {
		j = G
		k = s
		l = x
		o = d
		n = aJ
		goto a
	}
	ac = bE
	goto x
y:
	m.StepsLeft = b
	return ac
A:
	y = aK
	goto B
C:
	if y != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	if c&2 != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	f = bJ&31 - 4
	goto D
E:
	switch f {
	case 0:
		I = g
		goto L
	default:
		u = g
		T = f
		aa = d
		goto c
	case 6:
	}
	goto F
G:
	m.StepsLeft = b - 1
	bM = Fn3312(m, g, c, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = g
		k = c
		l = f
		o = d
		n = 2
		goto a
	}
	H = bM
	goto H
I:
	m.StepsLeft = b - 1
	bP = Fn3267(m, H)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = H
		k = c
		l = f
		o = d
		n = 3
		goto a
	}
	ad = bP
	goto J
K:
	m.StepsLeft = b
	return ad
M:
	m.StepsLeft = b - 1
	ea = Fn3301(m, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = I
		k = c
		l = f
		o = d
		n = 4
		goto a
	}
	w = ea
	goto N
O:
	z = I
	goto P
Q:
	aL = bU
	goto R
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
ag:
	cI = m.G1
	if cI != 0 {
		goto ah
	}
	aS = base.F64_lt(w, float64(0))
	if aS != 0 {
		goto ai
	}
	be = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	aT = aS
	bf = be
ak:
	aU = aT
	aB = bf
	goto T
af:
	A = 0
	bX = m.G1
	if bX == 2 {
		goto al
	}
	C = 16883574
	t = A
	aM = A
	aN = A
	ae = A
am:
	b7 = m.G1
	if b7 == 2 {
		goto an
	}
	J = A
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	af = aM
	h = aN
aq:
	ci = m.G1
	if ci == 0 {
		goto ar
	}
	K = af
as:
	cj = m.G1
	aP = 0
	if base.B2i32(cj == aP)|base.B2i32(J == aP) != 0 {
		goto at
	}
	L = K
au:
	cm = m.G1
	if cm == 0 {
		goto av
	}
	N = ae
aw:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(J == 1) != 0 {
		goto ax
	}
	ag = t
ay:
	cr = m.G1
	if cr == 0 {
		goto az
	}
	ah = C
	ai = ag
	aj = L
aA:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(J == 2) != 0 {
		goto aB
	}
e:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
f:
	cH = m.G1
	if cH == 1 {
		j = z
		k = c
		l = f
		o = w
		n = 5
		goto a
	}
	goto ag
al:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = b2
	t = b6
	aM = b3
	aN = b4
	ae = b5
	goto am
d:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ao
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	goto f
an:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	J = cd
	goto ao
ap:
	cf = m.G0
	aO = cf - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	cg = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	af = base.B2i32(ch&-3 == 0)
	h = aO
	goto aq
ar:
	if af != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	K = h + 8
	goto as
at:
	m.StepsLeft = b - 1
	ck = Fn8830(m, K)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ak = C
		al = t
		am = K
		an = ae
		ao = 0
		goto d
	}
	L = ck
	goto au
av:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = cn
	goto aw
ax:
	m.StepsLeft = b - 1
	cp = Fn4000(m, 0, L, N, C, t)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cq = m.G1
	if cq == aQ {
		ak = C
		al = t
		am = L
		an = N
		ao = aQ
		goto d
	}
	ag = cp
	goto ay
az:
	cs = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	ct = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = cs
	ai = ct
	aj = h + 12
	goto aA
aB:
	aR = 1
	m.StepsLeft = b - 1
	cv = Fn8712(m, ah, ai, aR, aj)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == aR {
		ak = ah
		al = ai
		am = aj
		an = N
		ao = 2
		goto d
	}
	goto e
aC:
	m.G0 = h + 16
	goto f
ah:
	aT = z
	bf = w
	goto ak
ai:
	be = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
U:
	aV = c + 12
	eb = *(*float64)(unsafe.Add(a, uint32(aV)))
	ap = aV
	Z = base.F64_sub(aB, eb)
	goto V
W:
	O = 0
	cL = m.G1
	if cL == 2 {
		goto aD
	}
	aC = Z
	aW = O
	aX = O
	aY = O
aE:
	cT = m.G1
	if cT == 2 {
		goto aF
	}
	aq = O
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	Q = aW
	R = aX
	as = aY
aI:
	c3 = m.G1
	a0 = 0
	if base.B2i32(c3 == a0)|base.B2i32(aq == a0) != 0 {
		goto aJ
	}
	i = Q
aK:
	c6 = m.G1
	if c6 == 0 {
		goto aL
	}
	at = R
aM:
	c7 = m.G1
	if c7 == 0 {
		goto aN
	}
aO:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aq == 1) != 0 {
		goto aP
	}
b:
	db = m.G1
	if db == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		j = ap
		k = c
		l = f
		o = Z
		n = 6
		goto a
	}
	au = a5
	goto X
aD:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cP)))
	ec = *(*float64)(unsafe.Add(a, uint32(P)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aC = ec
	aW = cS
	aX = cQ
	aY = cR
	goto aE
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = a4
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	a5 = 0
	goto g
aF:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aq = cZ
	goto aG
aH:
	c1 = m.G0
	ar = c1 - 16
	m.G0 = ar
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aZ
	c2 = *(*int32)(unsafe.Add(a, _consts[31]))
	Q = aZ
	R = c2
	as = ar
	goto aI
aJ:
	m.StepsLeft = b - 1
	c4 = Fn4462(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		a2 = Q
		a3 = R
		a4 = 0
		goto h
	}
	i = c4
	goto aK
aL:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aC
	at = base.B2i32(i == 0)
	goto aM
aN:
	if at != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if c8&8 != 0 {
		goto b
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn8431(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	da = m.G1
	if da == a1 {
		a2 = i
		a3 = at
		a4 = a1
		goto h
	}
	goto b
aQ:
	m.G0 = as + 16
	a5 = i
	goto g
Y:
	m.StepsLeft = b
	return au
Z:
	a6 = 0
	do = m.G1
	if do == 2 {
		goto aR
	}
	av = u
	aw = c
	ax = 45
	a7 = a6
aS:
	dx = m.G1
	if dx == 2 {
		goto aT
	}
	ay = a6
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	V = av
	W = aw
	q = a7
aW:
	dG = m.G1
	a8 = 0
	if base.B2i32(dG == a8)|base.B2i32(ay == a8) != 0 {
		goto aX
	}
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	az = V
a0:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
	a9 = W
a2:
	dO = m.G1
	if dO == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		j = u
		k = c
		l = T
		o = aa
		n = 7
		goto a
	}
	bd = bc
	goto aa
aR:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	du = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = dt
	aw = du
	ax = dv
	a7 = dw
	goto aS
j:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bb
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ba
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bc = 0
	goto i
aT:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ay = dD
	goto aU
aV:
	dF = m.G0
	v = dF - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	V = v + 12
	W = v + 8
	q = v
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5883(m, V, W)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		ba = V
		bb = 0
		goto j
	}
	goto aY
aZ:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = dK
	goto a0
a1:
	aA = 1
	m.StepsLeft = b - 1
	dM = Fn8625(m, az, ax, aA, q)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == aA {
		ba = az
		bb = aA
		goto j
	}
	a9 = dM
	goto a2
a3:
	m.G0 = q + 16
	bc = a9
	goto i
ab:
	m.StepsLeft = b
	return bd
}
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var c, d, ad, ae, C, D, E, F, t, aW, aX, aY, aZ, a0, a1, a2 int32
	var u, a3, a4, G, v, j, a5, af, a6, ag, a7, a8, X, a9, ah, ba int32
	var H, bb, w, x, bc, y, Y, bd, I, Z, z, A, l, B, be, bf int32
	var ai, bg, n, bh, bi, bj, aj, bk, bl, ak, bm, bn, al, J, K, L int32
	var bo, am, bp, bq, br, bs, bt, o, bu, bv, bw, bx, by, bz, p, q int32
	var k, f, r, i, bA, bB, bC, bD, bE, bF, bG, N, bH, an, bI, bJ int32
	var ao, bK, bL, bM, bN, ap, bO, bP, bQ, aq, bR, aa, bS, bT, bU, bV int32
	var bW, bX, s, bY, bZ, b0, b1, b2, ar, b3, as, at, au, ab, av, aw int32
	var ax, ay, az, b4, aA, aB, aC, aD, aE, aF, aG, aH, b5, b6, ac, b7 int32
	var b8, b9, O, P, Q, R, S, T, U, V, W, ca, cb, cc, cd, ce int32
	var cf, g, cg, ch, ci int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	c = l0
	d = l1
	ad = h
	ae = h
	C = h
	D = h
	E = h
	F = h
	t = h
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	u = h
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	v = ad
	j = ae
j:
	a5 = m.G1
	if v != 0 {
		goto k
	}
	af = 1
l:
	if af != 0 {
		goto m
	}
	ah = v
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	I = ah
	Z = C
	z = D
	A = E
	l = F
	B = t
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
	n = I
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	J = c
	K = d
	L = Z
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 2) != 0 {
		goto u
	}
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	as = J
x:
	at = as
	au = K
	ab = n
	av = L
	aw = z
	ax = A
	ay = l
	az = B
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	aA = at
	aB = au
	aC = ab
	aD = av
	aE = aw
	aF = ax
	aG = ay
	aH = az
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	ac = aA
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(u == 3) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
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
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aN
	d = aV
	ad = aO
	ae = aP
	C = aQ
	D = aR
	E = aS
	F = aT
	t = aU
	goto f
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = V
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 36
	m.StepsLeft = b
	return 0
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	u = a2
	goto h
i:
	a4 = m.G0
	G = a4 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	v = base.B2i32(c != d)
	j = G
	goto j
k:
	af = a5
	goto l
m:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(u == ag) != 0 {
		goto G
	}
	X = v
H:
	a9 = m.G1
	if a9 == 0 {
		at = c
		au = d
		ab = X
		av = C
		aw = D
		ax = E
		ay = F
		az = t
		goto y
	}
	ah = X
	goto n
G:
	m.StepsLeft = b - 1
	a7 = Fn3317(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		O = c
		P = d
		Q = v
		R = C
		S = D
		T = E
		U = F
		V = t
		W = 0
		goto b
	}
	X = a7
	goto H
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&16384 == 0 {
		goto I
	}
	w = int32(uint32(H)>>15) & 511
J:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&16384 == 0 {
		goto K
	}
	y = int32(uint32(x)>>15) & 511
L:
	Y = w + y
	if base.B2i32(y < 0) != base.B2i32(Y < w) {
		aA = c
		aB = d
		aC = H
		aD = x
		aE = w
		aF = y
		aG = Y
		aH = t
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	I = int32(uint32(H^x^-1)>>13) & 1
	Z = x
	z = w
	A = y
	l = Y
	B = bd
	goto p
I:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = bb
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = bc
	goto L
q:
	m.StepsLeft = b - 1
	bf = Fn3252(m, B, l, I)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bg = m.G1
	if bg == ai {
		O = c
		P = d
		Q = I
		R = Z
		S = z
		T = A
		U = l
		V = B
		W = ai
		goto b
	}
	n = bf
	goto r
s:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bi&64 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = bj
N:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&64 != 0 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = bl
P:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bm&64 != 0 {
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n+16)))
	al = bn
R:
	J = aj
	K = ak
	L = al
	goto t
M:
	aj = c + 12
	goto N
O:
	ak = d + 12
	goto P
Q:
	al = n + 12
	goto R
u:
	am = 0
	bp = m.G1
	if bp == 2 {
		goto S
	}
	p = L
	q = l
	k = J
	f = z
	r = K
	i = A
T:
	bA = m.G1
	if bA == 2 {
		goto U
	}
	N = am
V:
	bH = m.G1
	if bH != 0 {
		goto W
	}
	an = base.B2i32(uint32(i) < uint32(f))
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
Z:
	bJ = m.G1
	ao = 0
	if base.B2i32(bJ == ao)|base.B2i32(N == ao) != 0 {
		goto aa
	}
ab:
	bL = m.G1
	if bL == 0 {
		goto a
	}
ac:
	bM = m.G1
	if base.B2i32(bM == 0)&base.B2i32(69 < uint32(i)) != 0 {
		goto d
	}
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(N == 1) != 0 {
		goto ad
	}
ae:
	bP = m.G1
	if bP == 0 {
		goto a
	}
d:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(N == 2) != 0 {
		goto af
	}
a:
	b1 = m.G1
	if b1 == 1 {
		O = J
		P = K
		Q = n
		R = L
		S = z
		T = A
		U = l
		V = B
		W = 2
		goto b
	}
	goto v
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	p = bu
	q = bv
	k = bw
	f = bx
	r = by
	i = bz
	goto T
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aa
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = i
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	goto a
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = bG
	goto V
W:
	an = am
	goto X
Y:
	if an != 0 {
		goto ac
	}
	if 69 < uint32(f) {
		goto d
	}
	if k != r {
		goto ag
	}
	if f == i {
		m.StepsLeft = b - 1
		Fn3253(m, p, q, k, f)
		a = m.M
		b = m.StepsLeft
		goto a
	}
ag:
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3343(m, p, q, k, f, r, i)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aa = 0
		goto c
	}
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn3343(m, p, q, r, i, k, f)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bO = m.G1
	if bO == ap {
		aa = ap
		goto c
	}
	goto ae
af:
	aq = 0
	m.StepsLeft = b - 1
	Fn3254(m, p, q, k, f, r, i, aq, aq)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aa = 2
		goto c
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 12
	ar = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = b3
	goto x
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return ab
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = b6
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16783328, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		O = ac
		P = aB
		Q = aC
		R = aD
		S = aE
		T = aF
		U = aG
		V = aH
		W = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, j, c, g int32
	var k, J, K, am, an, ao, ap, aq, ar, as, l, at, au, z, o, h int32
	var av, L, aw, ax, N, ay, A, O, az, p, q, r, P, aA, Q, R int32
	var aB, S, T, B, C, D, aC, U, E, s, F, aD, aE, aF, t, n int32
	var aG, u, aH, aI, d, aJ, V, aK, aL, aM, aN, G, aO, W, X, aP int32
	var aQ, H, aR, Y, aS, aT, I, aU, e, aV, aW, Z, aa, aX, aY, v int32
	var w, x, aZ, a0, a1, a2, a3, a4, i, a5, a6, a7 int32
	y = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	j = l0
	c = l1
	g = l2
	k = l3
	J = y
	K = y
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	l = y
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	o = J
	h = K
j:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(l == L) != 0 {
		goto k
	}
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	A = j
	O = o
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	s = A
	F = O
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	t = s
	n = F
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	d = t
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	G = d
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
z:
	W = G
	X = n
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	H = W
C:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	I = c
E:
	aU = m.G1
	if aU == 0 {
		aa = I
		goto F
	}
	e = I
a:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	Z = e
H:
	aa = Z
F:
	aX = m.G1
	if aX == 0 {
		goto I
	}
c:
	aY = m.G1
	if aY == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ag
	c = al
	g = ah
	k = ai
	J = aj
	K = ak
	goto f
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	m.StepsLeft = b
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
	z = au - 16
	m.G0 = z
	o = z + 12
	h = z
	goto j
k:
	m.StepsLeft = b - 1
	Fn3323(m, j, c, g, o)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		v = j
		w = o
		x = 0
		goto b
	}
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	A = base.B2i32((N^ay)&8192 == 0)
	O = N
	goto n
o:
	if A != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q&16384 == 0 {
		goto L
	}
	Q = q & 16744448
	if Q == 0 {
		e = c
		goto a
	}
	R = p + 12
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if aB != 0 {
		E = q
		goto d
	}
	if Q == 32768 {
		e = c
		goto a
	}
	S = int32(uint32(q)>>15) & 511
	if S == 0 {
		e = c
		goto a
	}
	T = R
	B = S
M:
	C = B<<2 + T - 4
	D = B
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aC != 0 {
		E = D
		goto d
	}
	U = D - 1
	if U != 0 {
		C = C - 4
		D = U
		goto N
	}
	e = c
	goto a
d:
	s = base.B2i32(g == 0)
	F = E
	goto p
L:
	r = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if r == 0 {
		e = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if aA != 0 {
		E = r
		goto d
	}
	if r != 1 {
		T = P
		B = r
		goto M
	}
	e = c
	goto a
q:
	if s != 0 {
		W = s
		X = F
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	t = aF
	n = aE
	goto r
s:
	u = 1
	m.StepsLeft = b - 1
	aH = Fn3252(m, t, u, u)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == u {
		v = t
		w = n
		x = u
		goto b
	}
	d = aH
	goto t
u:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&16384 != 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
P:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
	goto v
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = V&-16744449 | 32768
	goto P
w:
	m.StepsLeft = b - 1
	aM = Fn3312(m, n, d, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		v = d
		w = n
		x = 2
		goto b
	}
	G = aM
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	goto z
B:
	if k == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = aQ
	goto C
D:
	Y = 1
	m.StepsLeft = b - 1
	aS = Fn3312(m, H, c, Y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == Y {
		v = H
		w = X
		x = 3
		goto b
	}
	I = aS
	goto E
G:
	if k == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = aW
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	goto c
J:
	m.G0 = h + 16
	goto K
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aG, aH, aI, aJ, aK, y, aL, aM, aN, aO, c, e, X, o, aP int32
	var aQ, aR, aS, aT, aU, aV, f, aW, q, aX, r, Y, I, aY, Z, aa int32
	var ab, J, z, s, aZ, ac, ad, a0, a1, d, a2, t, a3, A, a4, a5 int32
	var a6, a7, a8, K, a9, ba, bb, g, L, N, bc, bd, be, bf, bg, bh int32
	var bi, O, bj, ae, bk, bl, h, bm, P, bn, Q, af, ag, ah, ai, aj int32
	var ak, al, am, B, an, bo, R, bp, bq, ao, br, bs, ap, aq, ar, as int32
	var bt, bu, bv, bw, bx, by, S, bz, bA, bB, at, au, bC, u, bD, bE int32
	var av, bF, bG, aw, bH, ax, bI, bJ, C, bK, bL, ay, bM, az, p, D int32
	var bN, bO, E, bP, aA, bQ, v, w, x, bR, bS, bT, T, U, V, bU int32
	var bV, F, bW, bX, bY, aB, aC, aD, aE, bZ, b0, W, b1, b2, b3, i int32
	var j, k, l, n, b4, b5, b6, b7, b8, b9, G, ca, cb, cc int32
	var aF int64
	H = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	c = l0
	e = l1
	X = H
	o = H
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	f = H
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	q = base.B2i32(c == 0)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	J = e
	z = q
	s = o
n:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(f == ac) != 0 {
		goto o
	}
	d = z
p:
	a2 = m.G1
	if a2 != 0 {
		goto q
	}
	t = d + 32
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	u = s
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	aw = t
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	C = aw
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	D = C
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	E = D
b:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	v = E
	w = d
	x = u
c:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	T = v
	U = w
	V = x
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	F = c
K:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bY = m.G1
	if bY == 0 {
		goto N
	}
	aB = F
	aC = T
	aD = U
	aE = V
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	W = aB
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	b3 = m.G1
	if b3 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	aM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aL
	e = aO
	X = aM
	o = aN
	goto h
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = n
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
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
	f = aV
	goto j
k:
	q = X
	goto l
m:
	if q != 0 {
		v = e
		w = q
		x = o
		goto c
	}
	if c&3 != 0 {
		v = e
		w = q
		x = o
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 2 {
		v = e
		w = r
		x = o
		goto c
	}
	Y = 8194
	if r&Y == Y {
		T = e
		U = r
		V = o
		goto I
	}
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	if I == c {
		aB = c
		aC = e
		aD = r
		aE = I
		goto O
	}
	if e != 0 {
		goto U
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	Z = aY & 32
	aa = Z
	ab = int32(uint32(Z) >> 5)
V:
	J = aa
	z = ab
	s = I
	goto n
U:
	aa = e
	ab = 1
	goto V
o:
	ad = 0
	m.StepsLeft = b - 1
	a0 = Fn3405(m, 2, s, ad, z)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		i = c
		j = J
		k = z
		l = s
		n = ad
		goto a
	}
	d = a0
	goto p
q:
	t = J
	goto r
s:
	A = 0
	a4 = m.G1
	if a4 == 2 {
		goto W
	}
	g = A
	L = A
	N = A
X:
	bc = m.G1
	if bc == 2 {
		goto Y
	}
	O = A
Z:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(O == ae) != 0 {
		goto aa
	}
	h = N
ab:
	bm = m.G1
	if bm == 0 {
		goto ac
	}
	P = L
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
	B = g
	an = P
af:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(O == 1) != 0 {
		goto ag
	}
	ao = B
ah:
	br = m.G1
	if br == 0 {
		goto ai
	}
d:
	bs = m.G1
	if bs == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = 1
	bC = m.G1
	if bC == au {
		i = c
		j = t
		k = d
		l = s
		n = au
		goto a
	}
	u = at
	goto t
W:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g = a9
	L = ba
	N = bb
	goto X
f:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = as
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ar
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	at = 0
	goto e
Y:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	O = bi
	goto Z
aa:
	m.StepsLeft = b - 1
	bk = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ap = g
		aq = L
		ar = N
		as = 0
		goto f
	}
	h = bk
	goto ab
ac:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(h))) = aF
	P = base.B2i32(g <= 0)
	goto ad
ae:
	if P != 0 {
		goto d
	}
	Q = 2
	af = 3
	ag = int32(uint32(g) >> (uint(af) % 32))
	ah = ag | int32(uint32(int32(uint32(g)>>(uint(Q)%32))|g|ag)>>(uint(Q)%32))
	ai = 4
	aj = ah | int32(uint32(ah)>>(uint(ai)%32))
	ak = aj | int32(uint32(aj)>>8)
	al = int32(uint32(ak) >> 16)
	am = (ak|al)<<(uint(Q)%32) + ai
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	B = am << (uint(af) % 32)
	an = al
	goto af
ag:
	R = 1
	m.StepsLeft = b - 1
	bp = Fn4475(m, R, B)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == R {
		ap = B
		aq = an
		ar = h
		as = R
		goto f
	}
	ao = bp
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ao
	goto d
aj:
	at = h
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	goto v
w:
	av = 1
	m.StepsLeft = b - 1
	bF = Fn3403(m, d, c, av)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == av {
		i = c
		j = t
		k = d
		l = u
		n = 2
		goto a
	}
	aw = bF
	goto x
y:
	ax = 68
	bI = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	*(*int32)(unsafe.Add(a, uint32(d+ax))) = bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	C = base.B2i32(bJ&32 == 0)
	goto z
A:
	if C != 0 {
		E = C
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if bL&65536 != 0 {
		goto ak
	}
	ay = 96
al:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM&65536 != 0 {
		goto am
	}
	az = 96
an:
	p = *(*int32)(unsafe.Add(a, uint32(az+c)))
	*(*int32)(unsafe.Add(a, uint32(d+ay))) = p
	if p == 0 {
		E = p
		goto b
	}
	if p&3 != 0 {
		E = p
		goto b
	}
	D = p
	goto B
ak:
	ay = 104
	goto al
am:
	az = 104
	goto an
C:
	m.StepsLeft = b - 1
	Fn4467(m, d, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = D
		k = d
		l = u
		n = 3
		goto a
	}
	goto D
E:
	aA = 90
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+aA))))
	*(*uint8)(unsafe.Add(a, uint32(d+aA))) = uint8(bQ)
	m.StepsLeft = b
	return d
F:
	m.StepsLeft = b - 1
	Fn3996(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = c
		j = v
		k = w
		l = x
		n = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bV
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16803687, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = F
		j = T
		k = U
		l = V
		n = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b0 = *(*int32)(unsafe.Add(a, _consts[7]))
	W = b0
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16804030, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		i = W
		j = aC
		k = aD
		l = aE
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3420(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, l, aY, aZ, a0, a1, a2, a3, d, ad, I int32
	var ae, af, x, a4, a5, a6, a7, a8, a9, ba, f, bb, ag, bc, bd, y int32
	var g, z, be, ah, ai, bf, bg, c, bh, bi, aj, ak, J, e, bj, al int32
	var K, am, an, ao, L, N, A, bk, bl, bm, bn, bo, bp, bq, br, B int32
	var bs, bt, bu, bv, bw, bx, by, bz, ap, O, bA, bB, aq, bC, bD, bE int32
	var bF, bG, bH, ar, bI, bJ, bK, bL, bM, as, at, bN, C, bO, au, av int32
	var P, Q, bP, aw, ax, R, D, bQ, v, bR, E, bS, bT, bU, bV, bW int32
	var S, bX, bY, bZ, h, T, U, b0, b1, b2, b3, b4, b5, b6, V, b7 int32
	var ay, b8, b9, i, ca, W, cb, X, az, aA, aB, aC, aD, aE, aF, aG int32
	var F, aH, cc, Y, cd, ce, aI, cf, cg, aJ, aK, aL, aM, ch, ci, cj int32
	var ck, cl, cm, Z, cn, co, cp, aN, cq, w, cr, cs, aO, ct, cu, j int32
	var cv, cw, G, cx, cy, cz, cA, cB, aP, aa, cC, aQ, aR, ab, H, ac int32
	var cD, cE, cF, cG, n, o, p, q, r, s, t, cH, cI, cJ, cK, cL int32
	var cM, u, cN, cO, cP int32
	var cQ, aS int64
	k = 0
	aT = m.G1
	if aT == 2 {
		goto k
	}
	d = l0
	ad = k
	I = k
	ae = k
	af = k
	x = k
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	f = k
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	y = ad
	g = ae
	z = af
p:
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(f == ah) != 0 {
		goto q
	}
	c = y
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	J = I
	e = z
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	N = J
	A = x
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	C = N
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	av = C
z:
	P = av
	Q = A
d:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ax = P
B:
	R = ax
	D = Q
e:
	bQ = m.G1
	if bQ != 0 {
		goto C
	}
	v = c + 32
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	w = D
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	j = g
J:
	cv = m.G1
	if cv == 0 {
		goto K
	}
	G = v
L:
	cx = m.G1
	if cx == 0 {
		goto M
	}
N:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
b:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	H = d
	ac = j
Q:
	cD = m.G1
	if cD == 0 {
		goto R
	}
S:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
c:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aY
	ad = a3
	I = aZ
	ae = a0
	af = a1
	x = a2
	goto l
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
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
	y = bd
	g = ag
	z = int32(uint32(bc&65536) >> 16)
	goto p
q:
	ai = 0
	m.StepsLeft = b - 1
	bf = Fn3405(m, 2, y, z, ai)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		n = d
		o = y
		p = I
		q = g
		r = z
		s = x
		t = ai
		goto a
	}
	c = bf
	goto r
s:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi | 8192
f:
	aj = 0
	ak = base.B2i32(d&3 != aj)
	J = ak
	e = ak | base.B2i32(d == aj)
	goto t
u:
	if e != 0 {
		P = J
		Q = x
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	K = base.B2i32(al&31 != 3)
	if K == 0 {
		goto V
	}
	L = al & 256
	if L != 0 {
		P = L
		Q = K
		goto d
	}
	N = L
	A = K
	goto v
V:
	am = 80
	an = c + am
	ao = d + am
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(an))) = cQ
	R = an
	D = ao
	goto e
w:
	bl = m.G1
	if bl == 2 {
		goto W
	}
	B = d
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
	aq = B
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = 1
	bN = m.G1
	if bN == at {
		n = d
		o = c
		p = N
		q = g
		r = e
		s = A
		t = at
		goto a
	}
	C = as
	goto x
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	B = br
	goto X
ad:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ar
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ar
	as = 0
	goto g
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
	O = 0
	m.StepsLeft = b - 1
	bA = Fn6660(m, B, 3716, O, O)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ad
	}
	aq = bA
	goto ab
ac:
	as = base.B2i32(aq == 0)
	goto g
y:
	au = base.B2i32(C == 0)
	if C == 0 {
		R = au
		D = A
		goto e
	}
	av = au
	goto z
A:
	aw = c + 80
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	ax = aw
	goto B
C:
	v = R
	goto D
E:
	E = 0
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	h = E
	T = E
	U = E
af:
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	V = E
ah:
	b7 = m.G1
	ay = 0
	if base.B2i32(b7 == ay)|base.B2i32(V == ay) != 0 {
		goto ai
	}
	i = U
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	W = T
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	F = h
	aH = W
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(V == 1) != 0 {
		goto ao
	}
	aI = F
ap:
	cf = m.G1
	if cf == 0 {
		goto aq
	}
h:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cq = m.G1
	if cq == 1 {
		n = d
		o = c
		p = v
		q = g
		r = e
		s = D
		t = 2
		goto a
	}
	w = aN
	goto F
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	h = bX
	T = bY
	U = bZ
	goto af
j:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aM
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aL
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	aN = 0
	goto i
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	V = b6
	goto ah
ai:
	m.StepsLeft = b - 1
	b8 = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aJ = h
		aK = T
		aL = U
		aM = 0
		goto j
	}
	i = b8
	goto aj
ak:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(i))) = aS
	W = base.B2i32(h <= 0)
	goto al
am:
	if W != 0 {
		goto h
	}
	X = 2
	az = 3
	aA = int32(uint32(h) >> (uint(az) % 32))
	aB = aA | int32(uint32(int32(uint32(h)>>(uint(X)%32))|h|aA)>>(uint(X)%32))
	aC = 4
	aD = aB | int32(uint32(aB)>>(uint(aC)%32))
	aE = aD | int32(uint32(aD)>>8)
	aF = int32(uint32(aE) >> 16)
	aG = (aE|aF)<<(uint(X)%32) + aC
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	F = aG << (uint(az) % 32)
	aH = aF
	goto an
ao:
	Y = 1
	m.StepsLeft = b - 1
	cd = Fn4475(m, Y, F)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == Y {
		aJ = F
		aK = aH
		aL = i
		aM = Y
		goto j
	}
	aI = cd
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	goto h
ar:
	aN = i
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto H
I:
	aO = 1
	m.StepsLeft = b - 1
	ct = Fn3403(m, c, g, aO)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aO {
		n = d
		o = c
		p = v
		q = g
		r = e
		s = w
		t = 3
		goto a
	}
	j = ct
	goto J
K:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	G = base.B2i32(cw&8223 != 8194)
	goto L
M:
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	if e != 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = d
		o = c
		p = G
		q = j
		r = e
		s = w
		t = 4
		goto a
	}
	goto b
P:
	if j == 0 {
		goto as
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if cB&8220 != 0 {
		goto at
	}
	aQ = j
au:
	aR = aQ
av:
	ab = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ab
	H = ab
	ac = base.B2i32(ab == 0)
	goto Q
as:
	aR = 0
	goto av
at:
	aP = j
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cC&8220 != 0 {
		aP = aa
		goto aw
	}
	aQ = aa
	goto au
R:
	if ac != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4467(m, c, H)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = H
		o = c
		p = G
		q = ac
		r = e
		s = w
		t = 5
		goto a
	}
	goto c
U:
	m.StepsLeft = b
	return c
}
func Fn3547(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, bk, bl, bm, bn, bo, F, bp, bq, br, d, au, av, bs, bt, bu int32
	var bv, bw, bx, by, n, bz, bA, aw, ax, ay, b, W, r, bB, bC, X int32
	var bD, az, Y, bE, bF, aA, aB, bG, aC, aD, bH, bI, bJ, aE, G, bK int32
	var bL, bM, bN, bO, s, bP, bQ, bR, bS, bT, o, H, aF, aG, aH, bU int32
	var bV, bW, bX, bY, bZ, b0, Z, b1, b2, l, aI, t, I, J, b3, aJ int32
	var b4, b5, u, b6, aa, b7, ab, K, b8, b9, aK, L, aL, ca, ac, cb int32
	var cc, ad, cd, aM, aN, aO, ce, aP, aQ, aR, cf, cg, ch, ci, cj, ck int32
	var v, cl, cm, cn, aS, co, N, cp, aT, ae, cq, af, w, cr, aU, aV int32
	var O, cs, aW, P, f, ct, aX, aY, aZ, x, cu, cv, cw, cx, cy, cz int32
	var ag, cA, cB, ah, ai, cC, cD, cE, cF, cG, cH, cI, cJ, a0, a1, a2 int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, aj, cS, cT, cU, a3, cV, cW, Q int32
	var cX, cY, cZ, c0, c1, R, c2, c3, c4, a4, a5, a6, c5, c6, c7, c8 int32
	var c9, da, db, ak, dc, dd, al, a7, de, S, T, am, df, a8, dg, dh int32
	var h, di, an, dj, dk, dl, a9, dm, dn, ba, bb, bc, do, dp, dq, dr int32
	var ds, dt, U, du, dv, dw, bd, dx, ao, dy, y, p, dz, be, dA, dB int32
	var bf, bg, ap, dC, g, i, dD, dE, aq, dF, dG, dH, z, A, B, dI int32
	var dJ, dK, dL, dM, dN, V, dO, dP, dQ int32
	var dR, e, ar, j, dS, as, dT, bh, bi, C, dU, at, D, bj, k, E float64
	q = 0
	bk = m.G1
	if bk == 2 {
		goto p
	}
	d = l0
	au = q
	av = q
	e = float64(0)
q:
	bs = m.G1
	if bs == 2 {
		goto r
	}
	n = q
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	b = au
	W = q
	r = av
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	X = W
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	az = q
	Y = X
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
A:
	bJ = m.G1
	aE = 0
	if base.B2i32(bJ == aE)|base.B2i32(n == aE) != 0 {
		goto B
	}
	N = b
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	ae = N
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	w = ae
g:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	aV = w
H:
	O = aV
	j = e
e:
	cs = m.G1
	if cs == 0 {
		goto I
	}
	P = d
	f = O
J:
	ct = m.G1
	if ct == 0 {
		goto K
	}
	x = P
L:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	C = j
N:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
	ao = f
P:
	dy = m.G1
	if dy == 0 {
		bg = x
		ap = ao
		bj = C
		goto Q
	}
	y = x
	p = ao
	D = C
f:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(n == 3) != 0 {
		goto R
	}
	bf = p
S:
	bg = y
	ap = bf
	bj = D
Q:
	dC = m.G1
	if dC == 0 {
		goto T
	}
	g = bg
	i = ap
	k = bj
a:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	aq = g
V:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 4) != 0 {
		goto W
	}
X:
	dH = m.G1
	if dH == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dR = *(*float64)(unsafe.Add(a, uint32(F)+12))
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = bp
	au = br
	av = bq
	e = dR
	goto q
b:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = B
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(V)+12)) = E
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 20
	m.StepsLeft = c
	return 0
r:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	n = by
	goto s
t:
	bA = m.G0
	aw = 16
	ax = bA - aw
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d+aw)))
	b = ay
	W = base.B2i32(ay == 0)
	r = ax
	goto u
v:
	if W != 0 {
		goto h
	}
	if b&3 != 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if bC&31 == 4 {
		g = d
		i = b
		k = e
		goto a
	}
h:
	X = b & 1
	goto w
x:
	if X != 0 {
		w = b
		goto g
	}
	az = base.B2i32(b == 0)
	Y = b & 2
	goto y
z:
	if az != 0 {
		goto i
	}
	if Y != 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bF&31 - 4 {
	case 0:
		ae = b
		goto E
	default:
	case 6:
		w = b
		goto g
	case 11:
		goto Z
	}
i:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bG&32 != 0 {
		goto j
	}
	aC = 0
	if base.B2i32(Y == aC) == base.B2i32(b == aC) {
		g = d
		i = b
		k = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	if aD == bH {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, _consts[35]))
	if bI == aD {
		g = d
		i = b
		k = e
		goto a
	}
j:
	goto A
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aB = base.B2i32(aA != 1)
	if aA != 1 {
		g = d
		i = aB
		k = e
		goto a
	}
	O = aB
	j = e
	goto e
B:
	G = 0
	bK = m.G1
	if bK == 2 {
		goto aa
	}
	o = b
	H = 1
	aF = G
	aG = G
	aH = G
ab:
	bU = m.G1
	if bU == 2 {
		goto ac
	}
	Z = G
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
	t = aF
	I = aG
	J = aH
af:
	b3 = m.G1
	aJ = 0
	if base.B2i32(b3 == aJ)|base.B2i32(Z == aJ) != 0 {
		goto ag
	}
	u = I
ah:
	b6 = m.G1
	if b6 != 0 {
		goto ai
	}
	aa = base.B2i32(u == 0)
aj:
	b7 = m.G1
	if b7 == 0 {
		goto ak
	}
	aL = u
al:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(Z == 1) != 0 {
		goto am
	}
	ad = o
an:
	cd = m.G1
	if cd != 0 {
		goto ao
	}
	if ad&-3 != 0 {
		goto ap
	}
	aM = 0
aq:
	aN = aM
ar:
	aO = aN
as:
	ce = m.G1
	if ce == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = m.G1
	if co == 1 {
		z = d
		A = b
		E = e
		B = 0
		goto b
	}
	N = aS
	goto C
aa:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bP
	H = bT
	aF = bQ
	aG = bR
	aH = bS
	goto ab
l:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aR
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aQ
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	aS = 0
	goto k
ac:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Z = b0
	goto ad
ae:
	b2 = m.G0
	l = b2 - 32
	m.G0 = l
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 303130
	t = l
	I = aI
	J = l + 8
	goto af
ag:
	m.StepsLeft = c - 1
	b4 = Fn8624(m, I, o, 140, J)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aP = I
		aQ = J
		aR = 0
		goto l
	}
	u = b4
	goto ah
ai:
	aa = J
	goto aj
ak:
	if aa != 0 {
		L = u
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ab == 0 {
		L = ab
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b8&15 != 1 {
		L = K
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if b9 != 3406 {
		L = K
		goto c
	}
	if o == H {
		goto au
	}
	aK = 0
av:
	aO = aK
	goto as
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	aL = L
	goto al
au:
	aK = 6
	goto av
am:
	ac = 1
	m.StepsLeft = c - 1
	cb = Fn8625(m, o, 140, ac, t)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == ac {
		aP = aL
		aQ = aa
		aR = ac
		goto l
	}
	ad = cb
	goto an
ao:
	aN = ad
	goto ar
ap:
	aM = 6
	goto aq
at:
	m.G0 = t + 32
	aS = aO
	goto k
D:
	aT = base.B2i32(N == 0)
	if N == 0 {
		g = d
		i = aT
		k = e
		goto a
	}
	O = aT
	j = e
	goto e
F:
	ar = *(*float64)(unsafe.Add(a, uint32(ae+12)))
	af = base.F64_eq(ar, float64(0))
	if af != 0 {
		O = af
		j = ar
		goto e
	}
	g = d
	i = af
	k = ar
	goto a
G:
	aU = base.B2i32(w != 1)
	if w != 1 {
		g = d
		i = aU
		k = e
		goto a
	}
	aV = aU
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	P = base.B2i32(aW == 0)
	f = aW
	goto J
K:
	if P != 0 {
		y = P
		p = f
		D = j
		goto f
	}
	aX = f & 3
	if aX != 0 {
		y = aX
		p = f
		D = j
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = base.B2i32(aY&31 != 5)
	if aY&31 != 5 {
		y = aZ
		p = f
		D = j
		goto f
	}
	x = aZ
	goto L
M:
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	ah = f
	ai = 0
	as = float64(0)
ax:
	cC = m.G1
	cD = m.G1
	if cD == 2 {
		goto ay
	}
	a0 = 0
az:
	if base.B2i32(cC == 0)|base.B2i32(a0 == 0) != 0 {
		goto aA
	}
	bh = as
aB:
	cL = m.G1
	if cL == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a3 = 1
	cV = m.G1
	if cV == a3 {
		z = x
		A = f
		E = j
		B = a3
		goto b
	}
	C = bi
	goto N
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	dS = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = cA
	ai = cB
	as = dS
	goto ax
aD:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = a2
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*float64)(unsafe.Add(a, uint32(aj)+8)) = as
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	bi = float64(0)
	goto m
ay:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a0 = cJ
	goto az
aA:
	a1 = 1
	a2 = 0
	m.StepsLeft = c - 1
	dT = Fn6109(m, ah, ai, a1, a2)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == a1 {
		goto aD
	}
	bh = dT
	goto aB
aC:
	bi = bh
	goto m
O:
	Q = 0
	cX = m.G1
	if cX == 2 {
		goto aE
	}
	at = C
	a4 = Q
	a5 = Q
	a6 = Q
aF:
	c5 = m.G1
	if c5 == 2 {
		goto aG
	}
	ak = Q
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	S = a4
	T = a5
	am = a6
aJ:
	df = m.G1
	a8 = 0
	if base.B2i32(df == a8)|base.B2i32(ak == a8) != 0 {
		goto aK
	}
	h = S
aL:
	di = m.G1
	if di == 0 {
		goto aM
	}
	an = T
aN:
	dj = m.G1
	if dj == 0 {
		goto aO
	}
aP:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ak == 1) != 0 {
		goto aQ
	}
d:
	dn = m.G1
	if dn == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dx = m.G1
	if dx == 1 {
		z = x
		A = f
		E = C
		B = 2
		goto b
	}
	ao = bd
	goto P
aE:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 20
	c1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c1)))
	dU = *(*float64)(unsafe.Add(a, uint32(R)))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	at = dU
	a4 = c4
	a5 = c2
	a6 = c3
	goto aF
o:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bc
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*float64)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = am
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
	bd = 0
	goto n
aG:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ak = db
	goto aH
aI:
	dd = m.G0
	al = dd - 16
	m.G0 = al
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a7
	de = *(*int32)(unsafe.Add(a, _consts[31]))
	S = a7
	T = de
	am = al
	goto aJ
aK:
	m.StepsLeft = c - 1
	dg = Fn4462(m, S, T, 4, 20)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		ba = S
		bb = T
		bc = 0
		goto o
	}
	h = dg
	goto aL
aM:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = at
	an = base.B2i32(h == 0)
	goto aN
aO:
	if an != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dk&8 != 0 {
		goto d
	}
	goto aP
aQ:
	m.StepsLeft = c - 1
	Fn8431(m, h)
	a = m.M
	c = m.StepsLeft
	a9 = 1
	dm = m.G1
	if dm == a9 {
		ba = h
		bb = an
		bc = a9
		goto o
	}
	goto d
aR:
	m.G0 = am + 16
	bd = h
	goto n
R:
	be = 0
	m.StepsLeft = c - 1
	dA = Fn8625(m, p, 3505, be, be)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		z = y
		A = p
		E = D
		B = 3
		goto b
	}
	bf = dA
	goto S
T:
	m.G0 = r + 16
	m.StepsLeft = c
	return ap
U:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	dE = *(*int32)(unsafe.Add(a, _consts[33]))
	aq = dE
	goto V
W:
	m.StepsLeft = c - 1
	Fn3993(m, aq, 16798855, r)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		z = aq
		A = i
		E = k
		B = 4
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, am, an, ao, ap, aq, h, ar, as, at, au, av, aw, ax, d, b int32
	var r, F, G, g, H, ay, az, aA, aB, aC, aD, aE, I, aF, aG, J int32
	var l, e, w, aH, aI, s, aJ, t, aK, K, u, aL, x, j, L, N int32
	var O, P, y, Q, R, S, z, T, U, aM, n, V, W, X, o, A int32
	var B, C, aN, Y, aO, aP, p, aQ, D, Z, aR, E, aS, aT, aa, f int32
	var aU, aV, ab, aW, aX, ac, v, aY, ad, aZ, a0, ae, a1, k, a2, a3 int32
	var a4, a5, a6, a7, a8, i, a9, ba, bb int32
	var af, ag, ah, ai, aj, ak, al int64
	q = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	b = l1
	r = l2
	F = q
	G = q
	g = 18713532
	H = q
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	I = q
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	l = F
	e = G
	w = H
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	A = r
	B = l
	C = w
k:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(I == Y) != 0 {
		goto l
	}
	p = B
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	D = A
	Z = p
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	ac = Z
q:
	v = ac
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
t:
	k = v
a:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ax
	b = as
	r = at
	F = au
	G = av
	g = ar
	H = aw
	goto e
v:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 28
	m.StepsLeft = c
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = aE
	goto g
h:
	aG = m.G0
	J = aG + -64
	m.G0 = J
	l = -1
	e = J
	w = base.B2i32(0 <= r)
	goto i
j:
	if w != 0 {
		D = r
		Z = l
		goto o
	}
	if d == 0 {
		k = l
		goto a
	}
	if d&3 == 0 {
		j = d
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI == 0 {
		goto w
	}
	s = d + 1
	if s&3 == 0 {
		j = s
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 0 {
		n = s
		goto c
	}
	t = d + 2
	if t&3 == 0 {
		j = t
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		n = t
		goto c
	}
	K = 3
	u = d + K
	if u&K == 0 {
		j = u
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aL == 0 {
		n = u
		goto c
	}
	x = d + 4
	if x&3 != 0 {
		n = x
		goto c
	}
	j = x
b:
	L = j - 5
	N = j - 4
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = 4
	P = L + O
	y = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = y
		goto x
	}
	S = P
	z = y
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = 1
	U = S + T
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aM != 0 {
		S = U
		z = z + T
		goto y
	}
	n = U
c:
	V = n - d
z:
	if 63 < uint32(V) {
		k = l
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	X = W + 1
	if 256 < X {
		goto A
	}
	o = X
B:
	if o < 0 {
		k = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = o
	A = g + 4096
	B = o
	C = W
	goto k
w:
	V = 0
	goto z
A:
	o = -2
	goto B
l:
	m.StepsLeft = c - 1
	aO = Fn3577(m, g, C, d, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto v
	}
	p = aO
	goto m
n:
	if 0 <= p {
		v = p
		goto r
	}
	k = p
	goto a
p:
	E = D<<4 + g
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS == 0 {
		goto C
	}
D:
	ac = D
	goto q
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	al = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aa = 8
	f = *(*int32)(unsafe.Add(a, uint32(E+aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f+56))) = al
	*(*int64)(unsafe.Add(a, uint32(f+48))) = ak
	*(*int64)(unsafe.Add(a, uint32(f+40))) = aj
	*(*int64)(unsafe.Add(a, uint32(f+32))) = ai
	*(*int64)(unsafe.Add(a, uint32(f+24))) = ah
	*(*int64)(unsafe.Add(a, uint32(f+16))) = ag
	ab = f + aa
	*(*int64)(unsafe.Add(a, uint32(ab))) = af
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	goto D
s:
	ad = v<<4 + g
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+71))))
	if aZ&1 == 0 {
		k = v
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	ae = a0 + 68
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1 | 16777216
	goto t
u:
	m.G0 = e - -64
	m.StepsLeft = c
	return k
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aO, aP, aQ, aR, aS, j, aT, aU, aV, aW, aX, I, J, s, ak int32
	var al, aY, aZ, a0, a1, a2, a3, a4, h, a5, a6, K, am, an, e, c int32
	var L, k, a7, ao, a8, ap, t, a9, aq, ba, l, bb, f, bc, bd, ar int32
	var be, bf, N, O, bg, as, bh, bi, P, bj, at, bk, bl, au, av, bm int32
	var bn, Q, R, bo, S, bp, bq, br, bs, bt, u, bu, bv, bw, bx, n int32
	var v, T, U, by, bz, bA, bB, bC, bD, bE, w, bF, aw, bG, bH, g int32
	var bI, x, bJ, ax, ay, V, bK, bL, az, bM, W, bN, X, bO, bP, bQ int32
	var Y, Z, aa, ab, bR, bS, bT, bU, bV, bW, y, bX, bY, bZ, ac, aA int32
	var b0, ad, b1, d, b2, z, b3, b4, b5, b6, b7, b8, A, b9, ca, cb int32
	var cc, B, ae, af, ag, cd, ce, cf, cg, ch, ci, cj, ck, aB, aC, cl int32
	var cm, aD, cn, co, cp, cq, cr, cs, ct, C, cu, cv, cw, aE, cx, D int32
	var cy, cz, E, cA, cB, cC, F, cD, cE, cF, cG, aF, cH, cI, cJ, cK int32
	var cL, aG, cM, cN, ah, aH, cO, cP, cQ, cR, cS, cT, cU, aI, cV, cW int32
	var G, aJ, aK, aL, cX, ai, aj, cY, aM, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, aN, c7, c8, c9, da, db, i, dc, o, p, q, dd, de, df, dg int32
	var dh, di, r, dj, dk, dl int32
	H = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	I = l0
	J = l1
	s = l2
	ak = H
	al = H
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	h = H
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	e = I
	c = J
	L = ak
	k = al
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	t = L
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	l = t
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	O = l
s:
	bg = m.G1
	as = 0
	if base.B2i32(bg == as)|base.B2i32(h == as) != 0 {
		goto t
	}
	P = O
u:
	bj = m.G1
	if bj == 0 {
		i = P
		goto b
	}
	at = P
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	R = at
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ad = R
z:
	b1 = m.G1
	if b1 == 0 {
		i = ad
		goto b
	}
	d = ad
a:
	b2 = m.G1
	if b2 != 0 {
		goto A
	}
	z = k + 12
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	D = z
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	E = d
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	F = E
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
J:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	i = F
b:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = aT
	J = aX
	s = aU
	ak = aV
	al = aW
	goto i
c:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = q
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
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
	h = a4
	goto k
l:
	a6 = m.G0
	K = a6 - 16
	m.G0 = K
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = an
	e = am
	c = an
	L = base.B2i32(am&1 == 0)
	k = K
	goto m
n:
	if L != 0 {
		goto d
	}
	if c&1 == 0 {
		goto d
	}
	ao = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if a8&ao != 0 {
		goto d
	}
	if c < e {
		i = ao
		goto b
	}
	if e < c {
		goto O
	}
	ap = 0
P:
	i = ap
	goto b
d:
	t = base.B2i32(e == 0)
	goto o
O:
	ap = -1
	goto P
p:
	if t != 0 {
		d = t
		goto a
	}
	aq = e & 3
	if aq != 0 {
		d = aq
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ba&31 - 4
	goto q
r:
	switch l {
	case 0:
		at = l
		goto v
	case 1:
	default:
		d = l
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	if f != bc {
		d = f
		goto a
	}
	if c == 0 {
		d = f
		goto a
	}
	if c&3 != 0 {
		d = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 5 {
		d = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = base.B2i32(ar != f)
	if ar != f {
		d = be
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	N = bf & 4
	if N != 0 {
		d = N
		goto a
	}
	O = N
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn7640(m, e, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		o = c
		p = O
		q = 0
		goto c
	}
	P = bh
	goto u
w:
	bl = base.B2i32(c == 0)
	if c == 0 {
		d = bl
		goto a
	}
	au = c & 3
	if au != 0 {
		d = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = base.B2i32(av&31 != 4)
	if av&31 != 4 {
		d = bm
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	Q = bn & 2
	if Q != 0 {
		d = Q
		goto a
	}
	R = Q
	goto x
y:
	S = 0
	bp = m.G1
	if bp == 2 {
		goto Q
	}
	n = e
	v = c
	T = S
	U = S
R:
	by = m.G1
	if by == 2 {
		goto S
	}
	w = S
T:
	bF = m.G1
	aw = 0
	if base.B2i32(bF == aw)|base.B2i32(w == aw) != 0 {
		goto U
	}
	g = T
V:
	bI = m.G1
	if bI != 0 {
		goto W
	}
	x = base.B2i32(g == 2)
X:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	V = n
Z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(w == 1) != 0 {
		goto aa
	}
	W = V
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	X = W
ad:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(w == 2) != 0 {
		goto ae
	}
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	b0 = m.G1
	if b0 == aA {
		o = c
		p = R
		q = aA
		goto c
	}
	ad = ac
	goto z
Q:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = bu
	v = bx
	T = bv
	U = bw
	goto R
f:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aa
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	ac = 0
	goto e
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	w = bE
	goto T
U:
	m.StepsLeft = b - 1
	bG = Fn5900(m, n, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Y = n
		Z = T
		aa = U
		ab = 0
		goto f
	}
	g = bG
	goto V
W:
	x = U
	goto X
Y:
	if x != 0 {
		X = n
		goto ad
	}
	ax = 0
	ay = base.B2i32(g&1 == ax)
	if ay != ax {
		V = ay
		goto Z
	}
	ac = g >> 1
	goto e
aa:
	m.StepsLeft = b - 1
	bL = Fn5901(m, g)
	a = m.M
	b = m.StepsLeft
	az = 1
	bM = m.G1
	if bM == az {
		Y = V
		Z = g
		aa = x
		ab = az
		goto f
	}
	W = bL
	goto ab
ac:
	ac = W
	goto e
ae:
	m.StepsLeft = b - 1
	Fn3479(m, X, v, 16850235)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		Y = X
		Z = g
		aa = x
		ab = 2
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	z = c
	goto B
C:
	b4 = m.G1
	if b4 == 2 {
		goto ah
	}
	B = e
	ae = 135
	af = 1
	ag = z
ai:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto aj
	}
	aB = 0
ak:
	if base.B2i32(cd == 0)|base.B2i32(aB == 0) != 0 {
		goto al
	}
	aD = B
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		o = z
		p = d
		q = 2
		goto c
	}
	D = aE
	goto D
ah:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = b9
	ae = ca
	af = cb
	ag = cc
	goto ai
ao:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aE = 0
	goto g
aj:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aB = ck
	goto ak
al:
	aC = 1
	m.StepsLeft = b - 1
	cl = Fn8649(m, B, ae, af, ag, aC)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aC {
		goto ao
	}
	aD = cl
	goto am
an:
	aE = aD
	goto g
E:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = cz
	goto F
G:
	m.StepsLeft = b - 1
	cB = Fn3263(m, D, e, E)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		o = D
		p = E
		q = 3
		goto c
	}
	F = cB
	goto H
I:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if cF == 0 {
		i = F
		goto b
	}
	goto J
K:
	aF = 0
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	ah = s
	aH = aF
aq:
	cO = m.G1
	if cO == 2 {
		goto ar
	}
	aI = aF
as:
	cV = m.G1
	if cV == 0 {
		goto at
	}
	ai = ah
	aj = aH
au:
	cY = m.G1
	aM = 0
	if base.B2i32(cY == aM)|base.B2i32(aI == aM) != 0 {
		goto av
	}
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
ay:
	da = m.G1
	if da == 1 {
		o = D
		p = F
		q = 4
		goto c
	}
	goto L
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aG)))
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ah = cM
	aH = cN
	goto aq
az:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ai
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto ay
ar:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aI = cU
	goto as
at:
	cW = m.G0
	G = cW - 16
	m.G0 = G
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+28))))
	if aJ&1 != 0 {
		goto aA
	}
	aK = 16844650
aB:
	*(*int32)(unsafe.Add(a, uint32(G))) = aK
	if aJ&2 != 0 {
		goto aC
	}
	aL = 17013876
aD:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aL
	cX = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = cX
	aj = G
	goto au
aA:
	aK = 16782965
	goto aB
aC:
	aL = 16781083
	goto aD
av:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16899838, aj)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = k + 16
	m.StepsLeft = b
	return i
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, af, l, q int32
	var r, K, s, a4, a5, a6, a7, a8, a9, ba, n, bb, bc, ag, h, bd int32
	var ah, be, bf, bg, bh, bi, ai, bj, bk, aj, ak, bl, bm, bn, bo, bp int32
	var bq, br, al, bs, bt, L, am, an, bu, ao, o, N, ap, bv, bw, bx int32
	var aq, by, bz, bA, bB, bC, bD, bE, bF, bG, ar, bH, bI, bJ, as, bK int32
	var O, bL, t, bM, P, bN, bO, bP, bQ, bR, Q, bS, bT, bU, p, at int32
	var au, bV, bW, bX, bY, bZ, b0, b1, u, b2, b3, av, v, i, b4, aw int32
	var ax, ay, az, aA, R, w, b5, aB, b6, b7, S, b8, c, aC, b9, x int32
	var ca, aD, aE, aF, T, cb, cc, aG, cd, U, ce, e, y, cf, V, cg int32
	var ch, ci, aH, z, cj, W, X, Y, ck, cl, cm, cn, co, cp, Z, cq int32
	var cr, cs, aI, aJ, ct, A, cu, B, cv, cw, cx, aa, cy, cz, cA, cB int32
	var cC, C, cD, cE, cF, cG, f, D, aK, ab, cH, cI, cJ, cK, cL, cM int32
	var cN, ac, cO, cP, E, cQ, aL, cR, cS, d, cT, ad, cU, cV, aM, cW int32
	var cX, aN, cY, aO, aP, aQ, cZ, c0, c1, c2, c3, c4, F, c5, c6, c7 int32
	var ae, c8, aR, G, c9, da, db, dc, aS, dd, H, I, J, de, df, dg int32
	var dh, di, dj, j, dk, dl, dm int32
	k = 0
	aT = m.G1
	if aT == 2 {
		goto l
	}
	af = l0
	l = l1
	q = l2
	r = l3
	K = l4
	s = k
m:
	a4 = m.G1
	if a4 == 2 {
		goto n
	}
	n = k
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	h = af
q:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(n == ah) != 0 {
		goto r
	}
	O = K
s:
	bL = m.G1
	if bL != 0 {
		goto t
	}
	t = O + 12
u:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	A = s
w:
	cu = m.G1
	if cu == 0 {
		goto x
	}
	B = t
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
A:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
	aR = B
C:
	G = aR
g:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
E:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	aS = l
G:
	dd = m.G1
	if dd == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = aY
	l = a3
	q = aZ
	r = a0
	K = a1
	s = a2
	goto m
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = J
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
n:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	n = ba
	goto o
p:
	bc = m.G0
	ag = bc - 16
	m.G0 = ag
	h = ag
	goto q
r:
	be = m.G1
	if be == 2 {
		goto I
	}
	aj = 0
	ak = k
J:
	bl = m.G1
	if bl == 2 {
		goto K
	}
	al = k
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	o = aj
	N = ak
	ap = k
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
P:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(al == aq) != 0 {
		goto Q
	}
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bK = m.G1
	if bK == 1 {
		H = K
		I = s
		J = 0
		goto a
	}
	O = as
	goto s
I:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = bk
	ak = bj
	goto J
V:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = N
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = o
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	as = 0
	goto h
K:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	al = br
	goto L
M:
	bt = m.G0
	L = bt - 16
	m.G0 = L
	am = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	an = 8
	bu = *(*int32)(unsafe.Add(a, uint32(am+an)))
	ao = *(*int32)(unsafe.Add(a, uint32(bu+an)))
	o = ao
	N = L
	ap = base.B2i32(ao == 0)
	goto N
O:
	if ap != 0 {
		goto i
	}
	if o&3 != 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw&127007 == 16410 {
		goto T
	}
i:
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4017(m, 16908859, 3025, 16907936, 16970385)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto V
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = N + 16
	as = o
	goto h
t:
	t = O
	goto u
v:
	P = 0
	bN = m.G1
	if bN == 2 {
		goto W
	}
	p = l
	at = P
	au = P
X:
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	u = P
Z:
	b2 = m.G1
	if b2 == 0 {
		goto aa
	}
	v = at
	i = au
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	R = p
	w = v
ad:
	b5 = m.G1
	aB = 0
	if base.B2i32(b5 == aB)|base.B2i32(u == aB) != 0 {
		goto ae
	}
	S = R
af:
	b8 = m.G1
	if b8 == 0 {
		z = S
		goto b
	}
	c = S
	aC = w
ag:
	b9 = m.G1
	if b9 != 0 {
		goto ah
	}
	x = base.B2i32(c == 0)
ai:
	ca = m.G1
	if ca == 0 {
		goto aj
	}
	T = x
ak:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(u == 1) != 0 {
		goto al
	}
	U = c
am:
	ce = m.G1
	if ce == 0 {
		z = U
		goto b
	}
	e = U
	y = T
c:
	cf = m.G1
	if cf == 0 {
		goto an
	}
	V = y
ao:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(u == 2) != 0 {
		goto ap
	}
	aH = e
aq:
	z = aH
b:
	cj = m.G1
	if cj == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aJ = 1
	ct = m.G1
	if ct == aJ {
		H = t
		I = s
		J = aJ
		goto a
	}
	A = aI
	goto w
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = bS
	at = bU
	au = bT
	goto X
d:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = Y
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = i
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aI = 0
	goto j
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	u = b1
	goto Z
aa:
	b3 = m.G0
	av = b3 - 16
	m.G0 = av
	v = base.B2i32(p&1 == 0)
	i = av
	goto ab
ac:
	if v != 0 {
		c = p
		aC = v
		goto ag
	}
	aw = 1
	ax = p >> (uint(aw) % 32)
	ay = ax + aw
	az = base.B2i32(ax == 1073741823)
	if az != 0 {
		R = az
		w = ay
		goto ad
	}
	aA = 1
	z = ay<<(uint(aA)%32) | aA
	goto b
ae:
	m.StepsLeft = b - 1
	b6 = Fn3269(m, w)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		W = R
		X = w
		Y = 0
		goto d
	}
	S = b6
	goto af
ah:
	x = aC
	goto ai
aj:
	if x != 0 {
		e = c
		y = x
		goto c
	}
	aD = c & 2
	if aD != 0 {
		e = c
		y = aD
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		e = c
		y = aF
		goto c
	}
	T = aF
	goto ak
al:
	m.StepsLeft = b - 1
	cc = Fn3309(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cd = m.G1
	if cd == aG {
		W = c
		X = T
		Y = aG
		goto d
	}
	U = cc
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 43
	V = i + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	ch = Fn8130(m, 3284, 3, e, V)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		W = e
		X = V
		Y = 2
		goto d
	}
	aH = ch
	goto aq
ar:
	m.G0 = i + 16
	aI = z
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	B = 2
	goto y
z:
	switch q {
	case 0:
		G = B
		goto g
	case 1:
		goto as
	default:
	}
	goto A
as:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	G = cw
	goto g
B:
	aa = 0
	cy = m.G1
	if cy == 2 {
		goto at
	}
	f = q
	D = r
	aK = aa
	ab = aa
au:
	cH = m.G1
	if cH == 2 {
		goto av
	}
	ac = aa
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	E = aK
ay:
	cQ = m.G1
	aL = 0
	if base.B2i32(cQ == aL)|base.B2i32(ac == aL) != 0 {
		goto az
	}
	d = E
aA:
	cT = m.G1
	if cT != 0 {
		goto aB
	}
	ad = base.B2i32(f <= 0)
aC:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
aE:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ac == 1) != 0 {
		goto aF
	}
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
e:
	cY = m.G1
	if cY == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		H = B
		I = A
		J = 2
		goto a
	}
	aR = ae
	goto C
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = cD
	D = cG
	aK = cE
	ab = cF
	goto au
k:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aQ
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aP
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	ae = 0
	goto f
av:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ac = cN
	goto aw
ax:
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	E = cP
	goto ay
az:
	m.StepsLeft = b - 1
	cR = Fn3063(m, E, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aO = E
		aP = ab
		aQ = 0
		goto k
	}
	d = cR
	goto aA
aB:
	ad = ab
	goto aC
aD:
	if ad != 0 {
		goto e
	}
	if D == 0 {
		goto e
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, f, D, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cW = m.G1
	if cW == aM {
		aO = d
		aP = ad
		aQ = aM
		goto k
	}
	goto aG
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN&-4161537 | f<<15
	ae = d
	goto f
aI:
	ae = d
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	goto E
F:
	m.StepsLeft = b - 1
	db = Fn8779(m, 2, h)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		H = G
		I = A
		J = 3
		goto a
	}
	aS = db
	goto G
H:
	m.G0 = h + 16
	m.StepsLeft = b
	return aS
}
func Fn3825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ab, ac, ad, ae, af, p, ag, ah, ai, aj, q, y, z, I, ak int32
	var al, am, an, ao, ap, aq, J, ar, as, K, A, L, at, au, B, av int32
	var N, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, c, k, O int32
	var C, D, E, aH, aI, aJ, aK, aL, aM, aN, l, aO, f, aP, aQ, P int32
	var Q, R, g, h, aR, F, S, aS, T, aT, aU, aV, U, aW, r, s int32
	var aX, aY, V, aZ, G, a0, i, n, o, a1, a2, a3, W, X, Y, a4 int32
	var a5, H, a6, a7, a8, t, u, v, w, a9, ba, bb, bc, bd, be, j int32
	var bf, bg, bh, Z, bi, aa, bj, bk, bl, bm, bn, bo, bp, x, bq, br int32
	var bs int32
	d = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	q = l0
	y = l1
	z = l2
	I = d
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	J = d
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	B = I
i:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(J == N) != 0 {
		goto j
	}
	aa = q
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ag
	y = ah
	z = ai
	I = aj
	goto e
m:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	J = aq
	goto g
h:
	as = m.G0
	K = 16
	A = as - K
	m.G0 = A
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = L
	at = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	au = Fn8587(m, at)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + K
	B = au
	goto i
j:
	aw = m.G1
	if aw == 2 {
		goto n
	}
	c = z
	k = d
	O = d
	C = q
	D = y
	E = B
o:
	aH = m.G1
	if aH == 2 {
		goto p
	}
	l = d
q:
	aO = m.G1
	if aO != 0 {
		goto r
	}
	f = base.B2i32(c == 0)
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	R = d
	g = k
	h = f
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
w:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(l == T) != 0 {
		goto x
	}
y:
	aU = m.G1
	if aU == 0 {
		goto z
	}
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	s = c
C:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	G = s
E:
	a0 = m.G1
	if a0 == 0 {
		Z = G
		goto c
	}
	i = G
	n = g
	o = h
b:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
	W = i
	X = n
	Y = o
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	H = W
K:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		goto m
	}
	aa = Z
	goto k
n:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aB
	k = aG
	O = aF
	C = aC
	D = aD
	E = aE
	goto o
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = w
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 24
	Z = 0
	goto c
p:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	l = aN
	goto q
r:
	f = O
	goto s
t:
	if f != 0 {
		i = c
		n = k
		o = f
		goto b
	}
	if c&3 != 0 {
		i = c
		n = k
		o = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		i = c
		n = k
		o = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	R = Q
	g = P
	h = Q
	goto u
v:
	F = R
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17965940 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if S != 0 {
		F = S
		goto O
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17965940)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		t = c
		u = g
		v = h
		w = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	U = c + 20
	if g&1 == 0 {
		goto P
	}
	r = U
Q:
	if r == 0 {
		W = r
		X = g
		Y = h
		goto I
	}
	s = r
	goto C
P:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	r = aW
	goto Q
D:
	m.StepsLeft = b - 1
	aY = Fn3813(m, s, C, D, E)
	a = m.M
	b = m.StepsLeft
	V = 1
	aZ = m.G1
	if aZ == V {
		t = s
		u = g
		v = h
		w = V
		goto a
	}
	G = aY
	goto E
F:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16831287)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		t = i
		u = n
		v = o
		w = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a5 = *(*int32)(unsafe.Add(a, _consts[38]))
	H = a5
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		t = H
		u = X
		v = Y
		w = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return aa
}
func Fn3996(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aL, aM, aN, aO, aP, G, aQ, aR, aS, c, H, ad, aT, aU, aV int32
	var aW, aX, aY, aZ, I, a0, a1, r, ae, a2, af, ag, a3, a4, a5, a6 int32
	var ah, J, a7, K, L, a8, a9, ba, bb, bc, bd, h, be, bf, bg, bh int32
	var bi, s, i, ai, d, aj, bj, bk, bl, bm, bn, bo, bp, j, bq, br int32
	var ak, t, k, bs, u, v, bt, al, bu, bv, e, bw, bx, l, by, w int32
	var bz, bA, bB, bC, bD, n, bE, bF, bG, bH, bI, N, x, am, O, an int32
	var bJ, bK, bL, bM, bN, bO, bP, P, bQ, ao, Q, R, S, bR, ap, bS int32
	var bT, f, bU, aq, bV, bW, ar, T, bX, as, bY, bZ, at, au, av, b0 int32
	var b1, b2, b3, b4, b5, o, b6, b7, b8, aw, ax, b9, y, ca, ay, cb int32
	var cc, cd, ce, cf, U, cg, ch, ci, V, W, az, cj, ck, cl, cm, cn int32
	var co, cp, X, cq, cr, p, cs, z, A, ct, aA, cu, cv, aB, cw, B int32
	var cx, Y, cy, cz, aC, cA, aD, aE, cB, cC, cD, cE, cF, cG, Z, cH int32
	var cI, cJ, aF, cK, aa, cL, cM, cN, cO, cP, cQ, cR, cS, ab, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, aG, c1, c2, c3, c4, c5, c6, c7, aH, c8 int32
	var c9, da, db, dc, dd, de, C, D, E, F, df, dg, dh, di, dj, dk int32
	var q, dl, dm, dn, aI, do, dp, aJ, aK, dq, dr, ds, dt, du, dv, ac int32
	var dw, dx, dy int32
	g = 0
	aL = m.G1
	if aL == 2 {
		goto j
	}
	c = l0
	H = l1
	ad = g
k:
	aT = m.G1
	if aT == 2 {
		goto l
	}
	I = g
m:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto n
	}
	r = base.B2i32(c != 10)
o:
	if r != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	L = r
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(I == 1) != 0 {
		goto v
	}
w:
	dp = m.G1
	if dp == 0 {
		goto x
	}
	m.StepsLeft = b
	return
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = aQ
	H = aR
	ad = aS
	goto k
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aK
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = c
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aJ
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	m.StepsLeft = b
	return
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	I = aZ
	goto m
n:
	r = ad
	goto o
p:
	ae = a0
	goto q
r:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(I == af) != 0 {
		goto y
	}
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	goto s
y:
	ag = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16890812, ag)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		aJ = r
		aK = ag
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = a6 & 31
e:
	L = K
	goto u
d:
	ah = 1
	J = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(J) <= 5)&(int32(base.Ui32(int32(43))>>(uint(J)%32))&ah) == 0 {
		K = c&ah | 20
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[39])))
	K = a7
	goto e
v:
	a9 = m.G1
	if a9 == 2 {
		goto B
	}
	s = c
	i = L
	ai = g
	d = H
	aj = g
C:
	bj = m.G1
	if bj == 2 {
		goto D
	}
	j = g
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	t = ai
	k = aj
G:
	bs = m.G1
	if bs == 0 {
		goto H
	}
	v = t
I:
	bt = m.G1
	al = 0
	if base.B2i32(bt == al)|base.B2i32(j == al) != 0 {
		goto J
	}
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	e = v
b:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	l = s
N:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	y = i
P:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 2) != 0 {
		goto Q
	}
	aa = l
R:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
T:
	de = m.G1
	if de == 0 {
		goto U
	}
V:
	aI = 1
	do = m.G1
	if do == aI {
		aJ = L
		aK = aI
		goto c
	}
	goto w
B:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = be
	i = bi
	ai = bg
	d = bf
	aj = bh
	goto C
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = F
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	goto V
D:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	j = bp
	goto E
F:
	br = m.G0
	ak = br - 16
	m.G0 = ak
	t = base.B2i32(28 < uint32(d))
	k = ak
	goto G
H:
	if t != 0 {
		e = t
		goto b
	}
	u = d*10 + 17966912
	if u == 0 {
		e = u
		goto b
	}
	if int32(1)<<(uint(d)%32)&58785793 != 0 {
		e = u
		goto b
	}
	v = u
	goto I
J:
	m.StepsLeft = b - 1
	Fn4020(m, s, v)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		C = s
		D = i
		E = v
		F = 0
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	bx = *(*int32)(unsafe.Add(a, _consts[40]))
	l = bx
	goto N
O:
	w = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	N = 16964979
	x = k
	am = w
	O = w
	an = w
X:
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	P = w
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	R = am
	S = an
ab:
	bR = m.G1
	ap = 0
	if base.B2i32(bR == ap)|base.B2i32(P == ap) != 0 {
		goto ac
	}
	f = R
ad:
	bU = m.G1
	if bU == 0 {
		goto ae
	}
	T = O
af:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(P == 1) != 0 {
		goto ag
	}
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	b9 = m.G1
	if b9 == ax {
		C = l
		D = i
		E = e
		F = ax
		goto a
	}
	y = aw
	goto P
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = bE
	x = bI
	am = bF
	O = bG
	an = bH
	goto X
g:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = av
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	aw = 0
	goto f
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = bP
	goto Z
aa:
	ao = m.G0
	Q = ao - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	R = ao
	S = Q
	goto ab
ac:
	m.StepsLeft = b - 1
	bS = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		at = R
		au = O
		av = 0
		goto g
	}
	f = bS
	goto ad
ae:
	aq = f + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bV&32 != 0 {
		goto aj
	}
	ar = aq
ak:
	T = ar
	goto af
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bW
	goto ak
ag:
	m.StepsLeft = b - 1
	Fn7445(m, f, T, N, x)
	a = m.M
	b = m.StepsLeft
	as = 1
	bY = m.G1
	if bY == as {
		at = f
		au = T
		av = as
		goto g
	}
	goto ah
ai:
	m.G0 = S + 16
	aw = f
	goto f
Q:
	ay = 0
	cb = m.G1
	if cb == 2 {
		goto al
	}
	V = l
	W = y
	az = ay
am:
	cj = m.G1
	if cj == 2 {
		goto an
	}
	X = ay
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	z = W
	A = az
aq:
	ct = m.G1
	aA = 0
	if base.B2i32(ct == aA)|base.B2i32(X == aA) != 0 {
		goto ar
	}
	aB = z
as:
	cw = m.G1
	if cw != 0 {
		goto at
	}
	B = A + 8
au:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(X == 1) != 0 {
		goto av
	}
	aC = B
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cK = m.G1
	if cK == 1 {
		C = l
		D = y
		E = e
		F = 2
		goto a
	}
	aa = aF
	goto R
al:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	ch = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = cg
	W = ci
	az = ch
	goto am
i:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aE
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = A
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	aF = 0
	goto h
an:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto ao
ap:
	cr = m.G0
	p = cr - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = W
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cs
	z = p + 8
	A = p
	goto aq
ar:
	m.StepsLeft = b - 1
	cu = Fn7606(m, z)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aD = z
		aE = 0
		goto i
	}
	aB = cu
	goto as
at:
	B = aB
	goto au
av:
	Y = 1
	m.StepsLeft = b - 1
	cy = Fn6087(m, Y, B, V)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == Y {
		aD = B
		aE = Y
		goto i
	}
	aC = cy
	goto aw
ax:
	m.G0 = A + 16
	aF = aC
	goto h
S:
	cM = m.G1
	if cM == 2 {
		goto ay
	}
	ab = aa
az:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto aA
	}
	aG = 0
aB:
	if base.B2i32(cT == 0)|base.B2i32(aG == 0) != 0 {
		goto aC
	}
aD:
	c2 = m.G1
	if c2 == 0 {
		goto aE
	}
aF:
	dd = m.G1
	if dd == 1 {
		C = aa
		D = y
		E = e
		F = 3
		goto a
	}
	goto T
ay:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ab = cS
	goto az
aG:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aH
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ab
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + aH
	goto aF
aA:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aG = c0
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4134(m, ab, 6, 10)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bj, bk, bl, bm, bn, f, bo, bp, bq, br, bs, bt, bu, g, h int32
	var S, ap, aq, ar, as, bv, bw, bx, by, bz, bA, bB, n, bC, bD, e int32
	var i, bE, T, at, au, av, aw, bF, bG, ax, bH, U, j, c, V, G int32
	var W, bI, ay, bJ, bK, k, bL, bM, bN, bO, bP, bQ, bR, az, bS, bT int32
	var d, aA, bU, bV, X, bW, bX, bY, bZ, b0, b1, b2, b3, aB, b4, aC int32
	var b5, Y, b6, aD, b7, b8, b9, ca, cb, cc, cd, aE, ce, cf, cg, aF int32
	var aG, ch, s, ci, aH, Z, cj, ck, cl, aa, cm, cn, co, ab, H, cp int32
	var cq, t, cr, u, cs, ct, cu, cv, cw, I, cx, cy, cz, cA, J, aI int32
	var aJ, aK, cB, cC, cD, cE, cF, cG, cH, aL, cI, cJ, aM, aN, aO, aP int32
	var cK, aQ, aR, aS, cL, cM, cN, ac, aT, ad, ae, af, aU, aV, ag, cO int32
	var aW, cP, cQ, cR, cS, cT, cU, cV, cW, K, cX, cY, cZ, aX, c0, ah int32
	var c1, c2, c3, ai, aj, c4, v, c5, c6, c7, c8, c9, o, da, db, dc int32
	var dd, de, df, p, w, aY, aZ, a0, a1, dg, dh, di, dj, dk, dl, dm int32
	var ak, dn, a2, a3, al, a4, L, a5, x, do, dp, dq, N, dr, ds, dt int32
	var O, du, dv, P, dw, a6, a7, dx, dy, a8, dz, a9, ba, dA, bb, dB int32
	var dC, dD, bc, Q, dE, dF, bd, be, dG, dH, dI, dJ, dK, dL, q, dM int32
	var dN, dO, dP, bf, y, bg, dQ, dR, am, dS, bh, an, ao, bi, dT, z int32
	var dU, dV, R, dW, dX, dY, dZ, d0, A, B, C, D, E, F, d1, d2 int32
	var d3, d4, d5, d6, l, d7, d8, d9 int32
	_ = dx
	r = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	g = l0
	h = l1
	S = l2
	ap = r
	aq = r
	ar = r
	as = r
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	n = r
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	j = S
	c = ap
	V = aq
	G = ar
	W = as
n:
	bI = m.G1
	ay = 0
	if base.B2i32(bI == ay)|base.B2i32(n == ay) != 0 {
		goto o
	}
	k = V
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
r:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	s = G
t:
	ci = m.G1
	if ci == 0 {
		goto u
	}
	Z = k
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	aa = g
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	ab = aa
	H = Z
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	t = j
B:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
	ah = ab
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	ai = ah
	aj = h
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
H:
	bf = t
	y = H
	bg = W
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bo
	h = bu
	S = bp
	ap = bq
	aq = br
	ar = bs
	as = bt
	goto j
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = F
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = W
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = bB
	goto l
m:
	bD = m.G0
	e = bD - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = i
	bE = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = 10
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(i+at)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	bG = *(*int32)(unsafe.Add(a, uint32(av+at)))
	ax = base.B2i32(bF != bG)
	if ax == T {
		goto K
	}
	U = T
L:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	j = i
	c = e
	V = U
	G = ax
	W = au
	goto n
K:
	bH = *(*int32)(unsafe.Add(a, uint32(aw+48)))
	U = bH
	goto L
o:
	m.StepsLeft = b - 1
	bJ = Fn4592(m, 24600)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		A = g
		B = h
		C = j
		D = V
		E = G
		F = 0
		goto a
	}
	k = bJ
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto r
s:
	bN = m.G1
	if bN == 2 {
		goto M
	}
	d = k
	aA = 0
N:
	bU = m.G0
	bV = m.G1
	if bV != 0 {
		goto O
	}
	X = bU
P:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto Q
	}
	aB = 0
R:
	if base.B2i32(bW == 0)|base.B2i32(aB == 0) != 0 {
		goto S
	}
	aD = d
T:
	b7 = m.G1
	if b7 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	ch = m.G1
	if ch == aG {
		A = g
		B = h
		C = j
		D = k
		E = G
		F = aG
		goto a
	}
	s = aF
	goto t
V:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = d
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = X
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aF = 0
	goto f
M:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	bT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	d = bS
	aA = bT
	goto N
O:
	X = aA
	goto P
Q:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aB = b3
	goto R
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	switch b4 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	case 3:
		goto Y
	}
	m.StepsLeft = b - 1
	Fn9753(m, 16982940, 16908789, 108, 16851700)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = m.G1
	if b6 == 1 {
		goto V
	}
	aD = Y
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[45])) = d
	m.StepsLeft = b - 1
	Fn9862(m, d)
	a = m.M
	b = m.StepsLeft
	Y = -1
	goto c
Y:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = 2
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	Y = b5
	goto c
X:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = 2
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = aC
	Y = aC
	goto c
U:
	m.G0 = X
	aF = aD
	goto f
u:
	if s != 0 {
		ab = g
		H = k
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aH = j + 12
	*(*int32)(unsafe.Add(a, uint32(aH))) = c
	Z = aH
	goto v
w:
	m.StepsLeft = b - 1
	ck = m.T0[g].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		A = g
		B = h
		C = j
		D = Z
		E = s
		F = 2
		goto a
	}
	aa = ck
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aa
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = j
	y = cn
	bg = co
	goto I
A:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = cq
	goto B
C:
	u = 0
	cs = m.G1
	if cs == 2 {
		goto Z
	}
	J = t
	aI = u
	aJ = u
	aK = u
aa:
	cB = m.G1
	if cB == 2 {
		goto ab
	}
	aL = u
ac:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto ad
	}
	aM = 12
	aN = *(*int32)(unsafe.Add(a, uint32(J+aM)))
	aO = 16
	aP = aN + aO
	cK = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+aO)))
	cL = *(*int32)(unsafe.Add(a, uint32(aS+44)))
	cM = *(*int32)(unsafe.Add(a, uint32(aR+aM)))
	if cL == cM {
		goto ae
	}
	ac = aQ
af:
	aT = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	ad = cK
	ae = aT
	af = ac
	aU = base.B2i32(ac == aT)
ag:
	if aU != 0 {
		goto ah
	}
	aV = 1
ai:
	ag = 0
	cO = m.G1
	if base.B2i32(cO == ag)|base.B2i32(aL == ag) != 0 {
		goto aj
	}
	aW = ag
ak:
	if aW != 0 {
		goto al
	}
am:
	cQ = m.G1
	if cQ == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c0 = m.G1
	if c0 == 1 {
		A = ab
		B = h
		C = t
		D = H
		E = s
		F = 3
		goto a
	}
	ah = aX
	goto D
Z:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cx
	aI = cA
	aJ = cy
	aK = cz
	goto aa
ao:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ad
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	aX = 0
	goto g
ab:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aL = cH
	goto ac
ad:
	ad = aI
	ae = aJ
	af = aK
	aU = u
	goto ag
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(aS+48)))
	ac = cN
	goto af
ah:
	aV = cI
	goto ai
aj:
	aW = aV
	goto ak
al:
	m.StepsLeft = b - 1
	Fn9092(m, ae, af)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto ao
	}
	goto am
an:
	aX = ad
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = c3
	aj = c2
	goto F
G:
	v = 0
	c5 = m.G1
	if c5 == 2 {
		goto ap
	}
	p = ai
	w = aj
	aY = v
	aZ = v
	a0 = v
	a1 = v
aq:
	dg = m.G1
	if dg == 2 {
		goto ar
	}
	ak = v
as:
	dn = m.G1
	if dn == 0 {
		goto at
	}
	al = aY
	a4 = a0
	L = a1
au:
	a5 = aZ
	x = a4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = m.G1
	if do == 0 {
		goto aw
	}
	N = a5
ax:
	dr = m.G1
	if dr == 0 {
		goto ay
	}
	O = N
az:
	du = m.G1
	if du == 0 {
		goto aA
	}
	P = O
aB:
	dw = m.G1
	a6 = 0
	if base.B2i32(dw == a6)|base.B2i32(ak == a6) != 0 {
		goto aC
	}
aD:
	a8 = P
aE:
	dz = m.G1
	if dz == 0 {
		goto aF
	}
	ba = a8
aG:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ak == 1) != 0 {
		goto aH
	}
aI:
	dC = m.G1
	if dC == 0 {
		goto aJ
	}
	bc = x
aK:
	Q = bc
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
d:
	dP = m.G1
	if dP == 1 {
		A = ai
		B = aj
		C = t
		D = H
		E = s
		F = 4
		goto a
	}
	goto H
ap:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 24
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	db = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	de = *(*int32)(unsafe.Add(a, uint32(o)+16))
	df = *(*int32)(unsafe.Add(a, uint32(o)+20))
	p = da
	w = db
	aY = df
	aZ = dc
	a0 = dd
	a1 = de
	goto aq
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = be
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = al
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	goto d
ar:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ak = dm
	goto as
at:
	a2 = p + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == w {
		goto d
	}
	al = p + 20
	a4 = a3
	L = a2
	goto au
aw:
	dp = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	N = base.B2i32(dq&2147418113 == 1431633921)
	goto ax
ay:
	if N != 0 {
		ba = N
		goto aG
	}
	ds = *(*int32)(unsafe.Add(a, uint32(p+16)))
	dt = *(*int32)(unsafe.Add(a, uint32(al)))
	O = base.B2i32(ds&(dt^-1) == 0)
	goto az
aA:
	if O != 0 {
		a8 = O
		goto aE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p+28)))
	P = dv
	goto aB
aC:
	a7 = 0
	m.StepsLeft = b - 1
	dx = Fn8013(m, P, a7)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bd = P
		be = a7
		goto h
	}
	goto aD
aF:
	a9 = x + 28
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	Q = a9
	goto aL
aH:
	m.StepsLeft = b - 1
	Fn8787(m)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dB = m.G1
	if dB == bb {
		bd = ba
		be = bb
		goto h
	}
	goto aI
aJ:
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	bc = dD
	goto aK
aM:
	dF = base.B2i32(w != Q)
	if w != Q {
		a5 = dF
		x = Q
		goto av
	}
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(bf+12))) = bg
	dR = m.G0
	am = dR - 16
	m.G0 = am
	if y == 0 {
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, _consts[46]))
	if dS != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn9849(m, y)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = am + 16
	dX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dX != 0 {
		goto aO
	}
aP:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.G0 = c + 48
	m.StepsLeft = b
	return d0
aN:
	bh = *(*int32)(unsafe.Add(a, _consts[47]))
	if bh == 0 {
		goto aQ
	}
	z = bh
aR:
	if z == 0 {
		R = z
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[48]))
	if dU != 0 {
		R = z
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dV, y)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	dW = Fn4448(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dW, y)
	a = m.M
	b = m.StepsLeft
	goto e
aQ:
	an = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	ao = 0
	if an == ao {
		R = ao
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if bi == 0 {
		R = ao
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	z = dT
	goto aR
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	goto aP
}
func Fn4318(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, e, Z, aa int32
	var ab, ac, s, aY, aZ, a0, a1, a2, a3, a4, t, a5, ad, ae, a6, af int32
	var ag, D, d, E, F, a7, a8, ah, ai, a9, G, aj, ak, H, c, u int32
	var I, ba, al, J, bb, am, bc, bd, l, be, an, ao, bf, bg, n, bh int32
	var ap, v, o, p, bi, q, aq, f, bj, ar, bk, w, bl, as, bm, bn int32
	var at, bo, au, K, bp, x, av, aw, ax, L, y, z, bq, N, br, O int32
	var ay, j, bs, bt, az, bu, aA, A, P, bv, aB, aC, g, bw, aD, bx int32
	var B, by, aE, bz, bA, bB, aF, Q, bC, C, aG, aH, aI, R, r, bD int32
	var aJ, aK, aL, bE, aM, S, bF, T, U, V, W, X, Y, bG, bH, bI int32
	var bJ, bK, bL, k, bM, bN, bO int32
	h = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	e = l0
	Z = h
	aa = h
	ab = h
	ac = h
	s = h
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	t = h
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	D = Z
	d = aa
	E = ab
	F = ac
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	H = D
	c = E
	u = F
	I = s
o:
	ba = m.G1
	if u != 0 {
		goto p
	}
	al = 1
q:
	J = 0
	bb = m.G1
	if base.B2i32(bb == J)|base.B2i32(t == J) != 0 {
		goto r
	}
	am = J
s:
	if am != 0 {
		goto t
	}
	l = H
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	v = e
	o = u
	p = I
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	q = v
y:
	aq = l
	f = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto A
	}
	w = aq
B:
	bl = m.G1
	if q != 0 {
		goto C
	}
	as = 1
D:
	if as != 0 {
		goto E
	}
	K = w
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	aw = K
	ax = f
H:
	L = q
	y = aw
	z = ax
b:
	bq = m.G1
	if bq != 0 {
		goto I
	}
	N = base.B2i32(uint32(c) <= uint32(z))
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	O = N
L:
	ay = y
	j = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto N
	}
	A = ay
	P = j
O:
	bv = m.G1
	if A != 0 {
		goto P
	}
	aB = 1
Q:
	if aB == 0 {
		R = A
		r = P
		goto c
	}
	aC = A
	g = P
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto S
	}
	B = aC
T:
	by = m.G1
	if O != 0 {
		goto U
	}
	aE = 1
V:
	if aE != 0 {
		goto W
	}
	Q = B
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	aH = Q
	aI = g
Z:
	R = aH
	r = aI
c:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	aK = R
ab:
	aL = aK
ac:
	bE = m.G1
	if bE != 0 {
		goto ad
	}
	aM = 0
ae:
	S = aM
d:
	bF = m.G1
	if bF == 0 {
		goto af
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
	e = aS
	Z = aX
	aa = aT
	ab = aU
	ac = aV
	s = aW
	goto i
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Y
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = X
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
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
	t = a4
	goto k
l:
	ad = e + 16
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae&8192 != 0 {
		goto ag
	}
	af = ad
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	D = base.B2i32(ag < 2)
	d = af
	E = ag
	F = ae
	goto m
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = a6
	goto ah
n:
	if D != 0 {
		G = s
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 != 46 {
		G = s
		goto e
	}
	ah = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+ah))))
	a9 = base.B2i32(ai&254 == 46)
	if ai&254 == 46 {
		S = ah
		goto d
	}
	G = a9
e:
	aj = 127
	ak = int32(uint32(F)>>22) & aj
	H = ak
	c = d + E
	u = base.B2i32(ak != aj)
	I = G
	goto o
p:
	al = ba
	goto q
r:
	am = al
	goto s
t:
	m.StepsLeft = b - 1
	bc = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		T = e
		U = H
		V = d
		W = u
		X = I
		Y = 0
		goto a
	}
	l = bc
	goto u
v:
	an = 0
	if l < an {
		n = an
		goto f
	}
	ao = l & 16777215
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	if bf <= ao {
		n = 0
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[13])))
	n = bg
f:
	if n == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n+68)))
	ap = bh & 16777215
aj:
	v = base.B2i32(uint32(c) <= uint32(d))
	o = n
	p = ap
	goto w
ai:
	ap = 0
	goto aj
x:
	if v != 0 {
		L = v
		y = l
		z = d
		goto b
	}
	q = base.B2i32(uint32(p) < 3)
	goto y
A:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bk = base.B2i32(ar == 47)
	if ar == 47 {
		L = q
		y = bk
		z = f
		goto b
	}
	w = 1
	goto B
C:
	as = bl
	goto D
E:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(t == 1) != 0 {
		goto ak
	}
	au = w
al:
	K = au
	goto F
ak:
	m.StepsLeft = b - 1
	bn = Fn3608(m, f, c, o)
	a = m.M
	b = m.StepsLeft
	at = 1
	bo = m.G1
	if bo == at {
		T = q
		U = w
		V = f
		W = o
		X = p
		Y = at
		goto a
	}
	au = bn
	goto al
G:
	x = K + f
	av = base.B2i32(uint32(x) < uint32(c))
	if uint32(x) < uint32(c) {
		aq = av
		f = x
		goto z
	}
	aw = av
	ax = x
	goto H
I:
	N = L
	goto J
K:
	if N != 0 {
		aL = y
		goto ac
	}
	O = base.B2i32(uint32(p) < 3)
	goto L
N:
	if c-j < 2 {
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bt != 46 {
		goto g
	}
	az = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j+az))))
	if bu&254 == 46 {
		S = az
		goto d
	}
g:
	aA = j + 1
	A = base.B2i32(uint32(c) <= uint32(aA))
	P = aA
	goto O
P:
	aB = bv
	goto Q
S:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bx = base.B2i32(aD == 47)
	if aD == 47 {
		R = bx
		r = g
		goto c
	}
	B = 1
	goto T
U:
	aE = by
	goto V
W:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(t == 2) != 0 {
		goto am
	}
	aF = B
an:
	Q = aF
	goto X
am:
	m.StepsLeft = b - 1
	bA = Fn3608(m, g, c, o)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		T = O
		U = B
		V = g
		W = o
		X = p
		Y = 2
		goto a
	}
	aF = bA
	goto an
Y:
	C = Q + g
	aG = base.B2i32(uint32(C) < uint32(c))
	if uint32(C) < uint32(c) {
		aC = aG
		g = C
		goto R
	}
	aH = aG
	aI = C
	goto Z
aa:
	aJ = base.B2i32(uint32(r) < uint32(c))
	if uint32(r) < uint32(c) {
		ay = aJ
		j = r
		goto M
	}
	aK = aJ
	goto ab
ad:
	aM = aL
	goto ae
af:
	m.StepsLeft = b
	return S
}
func Fn5077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bd, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, d, y, i int32
	var U, at, V, bo, bp, bq, br, bs, bt, bu, j, bv, bw, au, c, bx int32
	var by, k, bz, e, bA, bB, bC, bD, av, bE, bF, W, bG, aw, bH, X int32
	var bI, bJ, ax, l, bK, bL, ay, bM, bN, az, aA, Y, bO, bP, Z, z int32
	var bQ, aB, aC, A, bR, aD, aE, aF, bS, bT, aa, bU, bV, aG, f, g int32
	var ab, bW, bX, bY, B, p, bZ, b0, b1, b2, b3, b4, C, b5, b6, b7 int32
	var b8, D, ac, ad, ae, b9, ca, cb, cc, cd, ce, cf, cg, aH, aI, ch int32
	var ci, aJ, cj, ck, cl, cm, cn, co, cp, E, cq, cr, cs, aK, aL, ct int32
	var aM, cu, F, cv, aN, aO, q, n, aP, aQ, cw, aR, G, H, cx, cy int32
	var I, J, cz, cA, cB, cC, cD, cE, K, cF, cG, cH, cI, L, af, ag int32
	var ah, cJ, cK, cL, cM, cN, cO, cP, cQ, aS, aT, cR, cS, aU, cT, cU int32
	var cV, cW, cX, cY, cZ, N, c0, c1, c2, aV, c3, aW, aX, aY, c4, c5 int32
	var c6, O, r, c7, c8, c9, da, db, dc, P, dd, de, df, dg, Q, ai int32
	var aj, ak, dh, di, dj, dk, dl, dm, dn, do, aZ, a0, dp, dq, a1, dr int32
	var ds, dt, du, dv, dw, dx, R, dy, dz, dA, a2, dB, al, dC, a3, am int32
	var a4, a5, a6, a7, a8, a9, dD, ba, dE, an, ao, dF, dG, dH, dI, dJ int32
	var dK, S, dL, dM, dN, dO, ap, aq, ar, as, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, bb, bc, dX, dY, dZ, d0, d1, d2, d3, d4, d5, T, d6, d7 int32
	var d8, d9, ea, s, t, u, v, w, eb, ec, ed, ee, ef, eg, o, eh int32
	var ei, ej int32
	_ = dX
	x = 0
	bd = m.G1
	if bd == 2 {
		goto m
	}
	d = l0
	y = l1
	i = l2
	U = x
	at = x
	V = x
n:
	bo = m.G1
	if bo == 2 {
		goto o
	}
	j = x
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	c = at
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	z = U
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	A = z
v:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(j == aD) != 0 {
		goto w
	}
x:
	bT = m.G1
	if bT == 0 {
		f = d
		g = y
		ab = A
		goto e
	}
	aa = A
f:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	aG = aa
z:
	f = d
	g = y
	ab = aG
e:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	B = ab
	p = V
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	aM = B
D:
	cu = m.G1
	if cu != 0 {
		goto E
	}
	F = base.B2i32(f == 1)
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	aN = f
	aO = g
H:
	q = aN
	n = aO
	aP = F
	aQ = p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto J
	}
	G = aP
	H = aQ
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	I = G
	J = H
M:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	aW = I
O:
	aX = aW
	aY = J
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	O = aX
	r = aY
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
	al = O
T:
	dC = m.G1
	if dC == 0 {
		goto U
	}
	a4 = q
	a5 = n
V:
	a6 = a4
	a7 = a5
	a8 = al
	a9 = r
W:
	dD = m.G1
	if dD == 0 {
		goto X
	}
	an = a6
	ao = a7
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 4) != 0 {
		goto Z
	}
b:
	ea = m.G1
	if ea == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bi
	y = bn
	i = bj
	U = bk
	at = bl
	V = bm
	goto n
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = w
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 24
	m.StepsLeft = b
	return 0
o:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	j = bu
	goto p
q:
	bw = m.G0
	au = bw - 16
	m.G0 = au
	c = au
	goto r
s:
	if d != 0 {
		z = base.B2i32(d < 2)
		goto t
	}
	by = m.G0
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(by-16)+12)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = bz
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA != 0 {
		goto ac
	}
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD&2147418113 == 1717960705 {
		goto ae
	}
	av = e + 28
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if uint32(av) < uint32(bE+bF<<2) {
		e = av
		goto ab
	}
c:
	az = k + 68
af:
	aA = 2
	Y = *(*int32)(unsafe.Add(a, uint32(az)))
	if Y == 0 {
		Z = aA
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO&126976 != 8192 {
		Z = aA
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	Z = bP
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	f = 1
	g = c + 8
	ab = U
	goto e
h:
	az = l - 8
	goto af
d:
	bK = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	if bK == l {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = 5
	if bL&ay != ay {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+1)))
	if bN&1 == 0 {
		goto h
	}
	goto c
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if ax == 0 {
		goto c
	}
	l = ax
	goto d
ag:
	W = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bG&2 != 0 {
		l = W
		goto d
	}
	aw = W
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	X = bH & -4
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bI&2 == 0 {
		aw = X
		goto ah
	}
	l = X
	goto d
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bB != 0 {
		goto ag
	}
	goto ad
u:
	if z != 0 {
		aa = z
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, _consts[49]))
	aC = base.B2i32(aB == 2)
	if aB == 2 {
		aa = aC
		goto f
	}
	A = aC
	goto v
w:
	aE = 1
	aF = 0
	m.StepsLeft = b - 1
	Fn4004(m, aE, 16867542, aF)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aE {
		s = d
		t = y
		u = A
		v = V
		w = aF
		goto a
	}
	goto x
y:
	bV = base.B2i32(d <= 0)
	if d <= 0 {
		goto b
	}
	aG = bV
	goto z
A:
	bX = *(*int32)(unsafe.Add(a, _consts[50]))
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	B = bX
	p = c + 12
	goto B
C:
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	D = i
	ac = B
	ad = 1
	ae = p
aj:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ak
	}
	aH = 0
al:
	if base.B2i32(b9 == 0)|base.B2i32(aH == 0) != 0 {
		goto am
	}
	aJ = D
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = 1
	ct = m.G1
	if ct == aL {
		s = f
		t = g
		u = B
		v = p
		w = aL
		goto a
	}
	aM = aK
	goto D
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = b5
	ac = b6
	ad = b7
	ae = b8
	goto aj
ap:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	aK = 0
	goto i
ak:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aH = cg
	goto al
am:
	aI = 1
	m.StepsLeft = b - 1
	ch = Fn8649(m, D, ac, ad, ae, aI)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aI {
		goto ap
	}
	aJ = ch
	goto an
ao:
	aK = aJ
	goto i
E:
	F = aM
	goto F
G:
	if F != 0 {
		a6 = f
		a7 = g
		a8 = F
		a9 = p
		goto W
	}
	aN = f - 1
	aO = g + 4
	goto H
J:
	aR = *(*int32)(unsafe.Add(a, _consts[49]))
	G = aR
	H = base.B2i32(aR == 2)
	goto K
L:
	if H != 0 {
		aX = G
		aY = H
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	cy = *(*int32)(unsafe.Add(a, _consts[50]))
	I = cy
	J = c + 12
	goto M
N:
	cA = m.G1
	if cA == 2 {
		goto aq
	}
	L = i
	af = I
	ag = 1
	ah = J
ar:
	cJ = m.G1
	cK = m.G1
	if cK == 2 {
		goto as
	}
	aS = 0
at:
	if base.B2i32(cJ == 0)|base.B2i32(aS == 0) != 0 {
		goto au
	}
	aU = L
av:
	cT = m.G1
	if cT == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c3 = m.G1
	if c3 == 1 {
		s = q
		t = n
		u = I
		v = J
		w = 2
		goto a
	}
	aW = aV
	goto O
aq:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	cG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = cF
	af = cG
	ag = cH
	ah = cI
	goto ar
ax:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	aV = 0
	goto j
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aS = cQ
	goto at
au:
	aT = 1
	m.StepsLeft = b - 1
	cR = Fn8649(m, L, af, ag, ah, aT)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == aT {
		goto ax
	}
	aU = cR
	goto av
aw:
	aV = aU
	goto j
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c5
	c6 = *(*int32)(unsafe.Add(a, _consts[50]))
	O = c6
	r = c + 12
	goto R
S:
	c8 = m.G1
	if c8 == 2 {
		goto ay
	}
	Q = i
	ai = O
	aj = 1
	ak = r
az:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aA
	}
	aZ = 0
aB:
	if base.B2i32(dh == 0)|base.B2i32(aZ == 0) != 0 {
		goto aC
	}
	a1 = Q
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dB = m.G1
	if dB == 1 {
		s = q
		t = n
		u = O
		v = r
		w = 3
		goto a
	}
	al = a2
	goto T
ay:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	de = *(*int32)(unsafe.Add(a, uint32(P)+4))
	df = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = dd
	ai = de
	aj = df
	ak = dg
	goto az
aF:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ak
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	a2 = 0
	goto k
aA:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aZ = do
	goto aB
aC:
	a0 = 1
	m.StepsLeft = b - 1
	dp = Fn8649(m, Q, ai, aj, ak, a0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == a0 {
		goto aF
	}
	a1 = dp
	goto aD
aE:
	a2 = a1
	goto k
U:
	a3 = n + 4
	am = q - 1
	if am != 0 {
		q = am
		n = a3
		aP = al
		aQ = r
		goto I
	}
	a4 = am
	a5 = a3
	goto V
X:
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	if ba == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	dE = *(*int32)(unsafe.Add(a, _consts[50]))
	an = dE
	ao = c + 12
	goto Y
Z:
	dG = m.G1
	if dG == 2 {
		goto aG
	}
	ap = i
	aq = an
	ar = 1
	as = ao
aH:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aI
	}
	bb = 0
aJ:
	if base.B2i32(dP == 0)|base.B2i32(bb == 0) != 0 {
		goto aK
	}
aL:
	dZ = m.G1
	if dZ == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d9 = m.G1
	if d9 == 1 {
		s = an
		t = ao
		u = a8
		v = a9
		w = 4
		goto a
	}
	goto b
aG:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ap = dL
	aq = dM
	ar = dN
	as = dO
	goto aH
aM:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	goto l
aI:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bb = dW
	goto aJ
aK:
	bc = 1
	m.StepsLeft = b - 1
	dX = Fn8649(m, ap, aq, ar, as, bc)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bc {
		goto aM
	}
	goto aL
aa:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, cf, cg, d, c, a3 int32
	var a4, ak, i, ch, ci, cj, ck, cl, cm, cn, f, co, cp, a5, j, B int32
	var cq, cr, C, cs, a6, ct, a7, cu, cv, al, cw, k, cx, cy, N, cz int32
	var am, cA, cB, cC, cD, cE, O, cF, cG, cH, cI, an, P, a8, a9, cJ int32
	var cK, cL, cM, cN, cO, cP, ba, cQ, cR, ao, bb, ap, aq, cS, bc, bd int32
	var cT, cU, be, cV, cW, cX, cY, cZ, c0, c1, Q, c2, c3, c4, bf, bg int32
	var c5, R, c6, bh, S, c7, ar, c8, c9, da, db, dc, as, dd, de, df int32
	var e, bi, bj, dg, dh, di, dj, dk, dl, dm, D, dn, do, bk, T, t int32
	var dp, dq, dr, E, ds, bl, dt, bm, du, dv, at, dw, F, dx, bn, dy int32
	var bo, dz, au, dA, U, dB, dC, dD, bp, dE, dF, bq, V, br, dG, dH int32
	var dI, bs, dJ, W, X, Y, dK, dL, dM, dN, dO, dP, av, dQ, dR, dS int32
	var bt, dT, aw, dU, bu, G, bv, bw, bx, by, bz, Z, dV, dW, dX, bA int32
	var ax, bB, dY, dZ, H, I, d0, d1, d2, u, d3, d4, bC, ay, bD, d5 int32
	var bE, d6, az, d7, aA, d8, d9, ea, eb, ec, v, ed, ee, ef, eg, eh int32
	var ei, aB, aC, aD, aa, bF, bG, ej, ek, el, em, en, eo, ep, bH, eq int32
	var er, aE, bI, aF, aG, es, bJ, et, eu, bK, ev, ew, ex, ey, ez, eA int32
	var eB, w, eC, eD, eE, bL, eF, aH, eG, ab, J, aI, K, aJ, eH, eI int32
	var eJ, bM, aK, bN, eK, eL, ac, ad, ae, af, eM, ag, eN, eO, eP, eQ int32
	var eR, g, eS, eT, eU, eV, eW, eX, eY, eZ, aL, aM, aN, aO, aP, bO int32
	var bP, bQ, e0, e1, e2, e3, e4, e5, e6, bR, e7, e8, aQ, aR, e9, fa int32
	var bS, ah, aS, aT, aU, fb, bT, fc, fd, bU, fe, ff, fg, fh, fi, fj int32
	var fk, h, fl, fm, fn, bV, fo, x, fp, fq, bW, aV, bX, fr, fs, ft int32
	var aW, fu, fv, fw, fx, fy, y, fz, fA, fB, fC, fD, fE, aX, aY, aZ int32
	var ai, bY, bZ, fF, fG, fH, fI, fJ, fK, fL, b0, fM, fN, a0, b1, a1 int32
	var a2, fO, b2, fP, fQ, b3, fR, fS, fT, fU, fV, fW, fX, z, fY, fZ int32
	var f0, b4, f1, b5, aj, f2, l, n, o, p, q, r, f3, f4, f5, f6 int32
	var f7, f8, A, f9, ga, gb int32
	L = 0
	b6 = m.G1
	if b6 == 2 {
		goto k
	}
	d = l0
	c = l1
	a3 = l2
	a4 = L
	ak = L
	i = L
l:
	ch = m.G1
	if ch == 2 {
		goto m
	}
	f = L
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	j = a3
	B = a4
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	C = ak
r:
	cs = m.G1
	if C != 0 {
		goto s
	}
	a6 = 1
t:
	if a6 != 0 {
		goto u
	}
	k = C
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	N = B
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	R = N
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	S = R
B:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	aw = S
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	bw = aw
	bx = i
F:
	by = bw
	bz = k
	Z = bx
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	H = by
	I = bz
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	u = c
K:
	d3 = m.G1
	if d3 == 0 {
		goto L
	}
	az = d
M:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	aH = u
O:
	eG = m.G1
	if eG == 0 {
		aj = aH
		goto c
	}
	ab = az
	J = aH
	aI = H
	K = I
	aJ = Z
d:
	eH = m.G1
	if eH == 0 {
		goto P
	}
	ac = ab
	ad = J
	ae = aI
	af = aJ
Q:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	x = ad
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
U:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	b5 = x
W:
	aj = b5
c:
	f2 = m.G1
	if f2 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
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
	d = cb
	c = cg
	a3 = cc
	a4 = cd
	ak = ce
	i = cf
	goto l
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = r
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 24
	m.StepsLeft = b
	return 0
m:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	f = cn
	goto n
o:
	cp = m.G0
	a5 = cp - 16
	m.G0 = a5
	j = a5
	B = base.B2i32(d <= 0)
	goto p
q:
	if B != 0 {
		by = B
		bz = ak
		Z = i
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, _consts[53]))
	C = cr
	goto r
s:
	a6 = cs
	goto t
u:
	ct = m.G1
	a7 = 0
	if base.B2i32(ct == a7)|base.B2i32(f == a7) != 0 {
		goto Y
	}
	al = C
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
ab:
	k = al
	goto v
Y:
	m.StepsLeft = b - 1
	cu = Fn7939(m, 16846479, 7)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = d
		n = c
		o = B
		p = C
		q = i
		r = 0
		goto a
	}
	al = cu
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[53])) = al
	goto ab
w:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	N = cy
	goto x
y:
	am = 0
	cA = m.G1
	if cA == 2 {
		goto ac
	}
	an = N
	P = k
	a8 = am
	a9 = am
ad:
	cJ = m.G1
	if cJ == 2 {
		goto ae
	}
	ba = am
af:
	cQ = m.G1
	if cQ == 0 {
		goto ag
	}
	ap = a8
	aq = a9
ah:
	cS = m.G1
	bc = 0
	if base.B2i32(cS == bc)|base.B2i32(ba == bc) != 0 {
		goto ai
	}
	be = P
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = 1
	c5 = m.G1
	if c5 == bg {
		l = d
		n = c
		o = N
		p = k
		q = i
		r = bg
		goto a
	}
	R = bf
	goto z
ac:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	an = cF
	P = cG
	a8 = cI
	a9 = cH
	goto ad
al:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bd
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	bf = 0
	goto e
ae:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ba = cP
	goto af
ag:
	cR = m.G0
	ao = cR - 16
	m.G0 = ao
	bb = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	ap = bb
	aq = ao
	goto ah
ai:
	bd = 0
	m.StepsLeft = b - 1
	cT = Fn8635(m, ap, an, P, bd)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto al
	}
	be = cT
	goto aj
ak:
	m.G0 = aq + 16
	bf = be
	goto e
A:
	if R != 0 {
		ab = d
		J = c
		aI = R
		K = k
		aJ = i
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bh
	S = bh
	goto B
C:
	ar = 0
	c8 = m.G1
	if c8 == 2 {
		goto am
	}
	e = S
	bi = ar
	bj = ar
an:
	dg = m.G1
	if dg == 2 {
		goto ao
	}
	D = ar
ap:
	dn = m.G1
	if dn == 0 {
		goto aq
	}
	T = bi
	t = bj
ar:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	E = T
at:
	ds = m.G1
	if E != 0 {
		goto au
	}
	bl = 1
av:
	if bl != 0 {
		goto aw
	}
	F = E
ax:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(D == 1) != 0 {
		goto ay
	}
	au = e
az:
	dA = m.G1
	if dA == 0 {
		goto aA
	}
	U = au
aB:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(D == 2) != 0 {
		goto aC
	}
	bp = U
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	bq = bp
aF:
	V = bq
	br = F
aG:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(D == 3) != 0 {
		goto aH
	}
	bs = V
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G1
	if dT == 1 {
		l = d
		n = c
		o = S
		p = k
		q = i
		r = 2
		goto a
	}
	aw = bt
	goto D
am:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	de = *(*int32)(unsafe.Add(a, uint32(as)+8))
	df = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e = dd
	bi = df
	bj = de
	goto an
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = Y
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = t
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	bt = 0
	goto f
ao:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	D = dm
	goto ap
aq:
	do = m.G0
	bk = do - 16
	m.G0 = bk
	T = base.B2i32(e == 0)
	t = bk
	goto ar
as:
	if T != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if dq&31 == 5 {
		V = e
		br = T
		goto aG
	}
g:
	dr = *(*int32)(unsafe.Add(a, _consts[54]))
	E = dr
	goto at
au:
	bl = ds
	goto av
aw:
	dt = m.G1
	bm = 0
	if base.B2i32(dt == bm)|base.B2i32(D == bm) != 0 {
		goto aK
	}
	at = E
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
aN:
	F = at
	goto ax
aK:
	m.StepsLeft = b - 1
	du = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		W = e
		X = E
		Y = 0
		goto b
	}
	at = du
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[54])) = at
	goto aN
ay:
	bn = 0
	m.StepsLeft = b - 1
	dy = Fn8763(m, e, F, bn, bn, e)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dz = m.G1
	if dz == bo {
		W = e
		X = F
		Y = bo
		goto b
	}
	au = dy
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
	U = t + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	dC = Fn7606(m, U)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		W = U
		X = F
		Y = 2
		goto b
	}
	bp = dC
	goto aD
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = dF
	goto aF
aH:
	m.StepsLeft = b - 1
	dH = Fn4283(m, V)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		W = V
		X = br
		Y = 3
		goto b
	}
	bs = dH
	goto aI
aJ:
	m.G0 = t + 16
	bt = bs
	goto f
E:
	bu = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aw
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = base.B2i32(G == 2)
	if G == 2 {
		ab = d
		J = c
		aI = G
		K = k
		aJ = bv
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	bw = G
	bx = bv
	goto F
H:
	dW = *(*int32)(unsafe.Add(a, _consts[52]))
	dX = m.G0
	bA = 16
	ax = dX - bA
	m.G0 = ax
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bB
	dY = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	m.StepsLeft = b - 1
	dZ = Fn8587(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + bA
	H = dW
	I = base.B2i32(dZ != 0)
	goto I
J:
	m.StepsLeft = b - 1
	d1 = Fn6086(m, d, c, H, I)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		l = d
		n = c
		o = H
		p = I
		q = Z
		r = 3
		goto a
	}
	u = d1
	goto K
L:
	d4 = m.G0
	bC = 16
	ay = d4 - bC
	m.G0 = ay
	bD = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bD
	d5 = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	m.StepsLeft = b - 1
	bE = Fn8588(m, d5)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + bC
	d6 = base.B2i32(base.B2i32(bE != 0) == 0)
	if base.B2i32(bE != 0) == 0 {
		aj = u
		goto c
	}
	az = d6
	goto M
N:
	aA = 0
	d8 = m.G1
	if d8 == 2 {
		goto aO
	}
	aB = 380
	aC = u
	aD = 2986
	aa = u
	bF = aA
	bG = aA
aP:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	bH = aA
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	aF = bF
	aG = bG
aT:
	es = m.G1
	bJ = 0
	if base.B2i32(es == bJ)|base.B2i32(bH == bJ) != 0 {
		goto aU
	}
	bK = aa
aV:
	ev = m.G1
	if ev == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eF = m.G1
	if eF == 1 {
		l = az
		n = u
		o = H
		p = I
		q = Z
		r = 4
		goto a
	}
	aH = bL
	goto O
aO:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	ee = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aB = ed
	aC = ee
	aD = ef
	aa = eg
	bF = ei
	bG = eh
	goto aP
aX:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aF
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	bL = 0
	goto h
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bH = ep
	goto aR
aS:
	er = m.G0
	aE = er - 16
	m.G0 = aE
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bI
	aF = bI
	aG = aE
	goto aT
aU:
	m.StepsLeft = b - 1
	et = Fn4149(m, aF, aB, aC, aD, aa)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto aX
	}
	bK = et
	goto aV
aW:
	m.G0 = aG + 16
	bL = bK
	goto h
P:
	eI = *(*int32)(unsafe.Add(a, uint32(J)))
	eJ = m.G0
	bM = 16
	aK = eJ - bM
	m.G0 = aK
	bN = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bN
	eK = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	m.StepsLeft = b - 1
	eL = Fn8587(m, eK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + bM
	ac = ab - 1
	ad = J + 4
	ae = eI
	af = base.B2i32(eL != 0)
	goto Q
R:
	ag = 0
	eN = m.G1
	if eN == 2 {
		goto aY
	}
	aL = ae
	aM = K
	aN = ac
	aO = ad
	aP = af
	bO = ag
	bP = ag
	bQ = ag
aZ:
	e0 = m.G1
	if e0 == 2 {
		goto a0
	}
	bR = ag
a1:
	e7 = m.G1
	if e7 == 0 {
		goto a2
	}
	ah = aP
	aS = bO
	aT = bP
	aU = bQ
a3:
	fb = m.G1
	bT = 0
	if base.B2i32(fb == bT)|base.B2i32(bR == bT) != 0 {
		goto a4
	}
	bU = ah
a5:
	fe = m.G1
	if fe == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fo = m.G1
	if fo == 1 {
		l = ac
		n = ad
		o = ae
		p = K
		q = af
		r = 5
		goto a
	}
	x = bV
	goto S
aY:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 32
	eR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aL = eS
	aM = eT
	aN = eU
	aO = eV
	aP = eW
	bO = eZ
	bP = eX
	bQ = eY
	goto aZ
a7:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aS
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 32
	bV = 0
	goto i
a0:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bR = e6
	goto a1
a2:
	e8 = m.G0
	aQ = e8 - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	e9 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+12)))
	if aP != 0 {
		goto a8
	}
	bS = 1
a9:
	ah = bS
	aS = fa
	aT = aQ
	aU = aR
	goto a3
a8:
	bS = 4
	goto a9
a4:
	m.StepsLeft = b - 1
	fc = Fn8768(m, aU, aL, aM, aN, aO, ah, aS)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto a7
	}
	bU = fc
	goto a5
a6:
	m.G0 = aT + 16
	bV = bU
	goto i
T:
	fq = m.G0
	bW = 16
	aV = fq - bW
	m.G0 = aV
	bX = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bX
	fr = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	fs = Fn8588(m, fr)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + bW
	if base.B2i32(fs != 0) == 0 {
		aj = x
		goto c
	}
	goto U
V:
	aW = 0
	fu = m.G1
	if fu == 2 {
		goto ba
	}
	aX = 380
	aY = x
	aZ = 2986
	ai = x
	bY = aW
	bZ = aW
bb:
	fF = m.G1
	if fF == 2 {
		goto bc
	}
	b0 = aW
bd:
	fM = m.G1
	if fM == 0 {
		goto be
	}
	a1 = bY
	a2 = bZ
bf:
	fO = m.G1
	b2 = 0
	if base.B2i32(fO == b2)|base.B2i32(b0 == b2) != 0 {
		goto bg
	}
	b3 = ai
bh:
	fR = m.G1
	if fR == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f1 = m.G1
	if f1 == 1 {
		l = ac
		n = x
		o = ae
		p = K
		q = af
		r = 6
		goto a
	}
	b5 = b4
	goto W
ba:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 24
	fy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aX = fz
	aY = fA
	aZ = fB
	ai = fC
	bY = fE
	bZ = fD
	goto bb
bj:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = a1
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	b4 = 0
	goto j
bc:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b0 = fL
	goto bd
be:
	fN = m.G0
	a0 = fN - 16
	m.G0 = a0
	b1 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b1
	a1 = b1
	a2 = a0
	goto bf
bg:
	m.StepsLeft = b - 1
	fP = Fn4149(m, a1, aX, aY, aZ, ai)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bj
	}
	b3 = fP
	goto bh
bi:
	m.G0 = a2 + 16
	b4 = b3
	goto j
X:
	m.G0 = j + 16
	m.StepsLeft = b
	return aj
}
func Fn5143(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aM, aN, aO, aP, aQ, J, aR, aS, aT, p, aj, ak, aU, aV, aW int32
	var aX, aY, aZ, a0, d, a1, al, w, l, a2, am, i, a3, an, K, L int32
	var x, c, y, a4, ao, N, a5, ap, a6, a7, q, aq, ar, j, O, a8 int32
	var a9, as, ba, n, bb, at, bc, bd, be, P, bf, bg, r, au, bh, bi int32
	var bj, av, aw, bk, ax, Q, R, bl, bm, z, bn, bo, bp, s, o, t int32
	var bq, br, bs, ay, S, T, bt, bu, A, bv, bw, bx, U, B, C, by int32
	var V, bz, bA, bB, bC, bD, az, bE, bF, aA, aB, bG, bH, bI, bJ, bK int32
	var bL, bM, aC, bN, bO, W, aD, X, Y, bP, aE, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, aF, bY, bZ, b0, b1, b2, b3, D, b4, b5, b6, Z, aG int32
	var aH, b7, aa, b8, b9, ca, cb, cc, ab, cd, ce, cf, k, aI, aJ, cg int32
	var ch, ci, cj, ck, cl, cm, E, cn, co, cp, F, u, cq, aK, cr, cs int32
	var v, ct, G, cu, cv, cw, H, cx, cy, aL, cz, ac, cA, cB, cC, ad int32
	var ae, af, ag, cD, cE, cF, cG, cH, cI, ah, cJ, cK, cL, cM, cN, e int32
	var f, g, h, cO, cP, cQ, cR, cS, cT, ai, cU, cV, cW int32
	_ = cy
	I = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	p = l0
	aj = I
	ak = I
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	d = I
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	w = aj
	l = ak
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	x = p
	c = w
	y = l
m:
	a4 = m.G1
	if x != 0 {
		goto n
	}
	ao = 1
o:
	N = 0
	a5 = m.G1
	if base.B2i32(a5 == N)|base.B2i32(d == N) != 0 {
		goto p
	}
	ap = N
q:
	if ap != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	j = x
	O = y
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	n = O
w:
	bb = m.G1
	at = 0
	if base.B2i32(bb == at)&base.B2i32(n < at) != 0 {
		Z = j
		aG = c
		aH = n
		goto x
	}
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	P = j
z:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto A
	}
	r = base.B2i32(P == 0)
B:
	if r != 0 {
		goto C
	}
	au = 1
D:
	if au != 0 {
		goto E
	}
	aw = r
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	ax = aw
	Q = c
	R = n
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	z = ax
J:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	s = z
	o = Q
	t = R
b:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	ay = s
	S = o
	T = t
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	A = ay
S:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	U = A
	B = S
	C = T
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	D = U
aa:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	Z = D
	aG = B
	aH = C
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 9) != 0 {
		goto ae
	}
af:
	cN = m.G1
	if cN == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	aS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	p = aR
	aj = aS
	ak = aT
	goto g
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = h
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = g
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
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
	d = a0
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(p+12)))
	w = al
	l = base.B2i32(al == 0)
	goto k
l:
	if l != 0 {
		ax = p
		Q = w
		R = l
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(w - -64)))
	if am != 0 {
		goto ah
	}
	i = p
ai:
	a3 = base.B2i32(i == 0)
	if i == 0 {
		s = a3
		o = i
		t = l
		goto b
	}
	an = i & 3
	if an != 0 {
		s = an
		o = i
		t = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = K & 2048
	if L != 0 {
		s = K
		o = i
		t = L
		goto b
	}
	x = base.B2i32(K&16415 != 16389)
	c = i
	y = L
	goto m
ah:
	i = am
	goto ai
n:
	ao = a4
	goto o
p:
	ap = ao
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = x
		f = c
		g = y
		h = 0
		goto a
	}
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if q == 0 {
		ay = q
		S = c
		T = y
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ar = base.B2i32(aq < 0)
	if aq < 0 {
		U = q
		B = c
		C = ar
		goto W
	}
	j = q
	O = ar
	goto u
v:
	m.StepsLeft = b - 1
	a9 = Fn5017(m, j)
	a = m.M
	b = m.StepsLeft
	as = 1
	ba = m.G1
	if ba == as {
		e = j
		f = c
		g = O
		h = as
		goto a
	}
	n = a9
	goto w
y:
	m.StepsLeft = b - 1
	bd = Fn8102(m, j, 3006, j, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = j
		f = c
		g = n
		h = 2
		goto a
	}
	P = bd
	goto z
A:
	r = P
	goto B
C:
	au = bf
	goto D
E:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 3) != 0 {
		goto aj
	}
	av = r
ak:
	aw = av
	goto F
aj:
	m.StepsLeft = b - 1
	bi = Fn5142(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		e = r
		f = c
		g = n
		h = 3
		goto a
	}
	av = bi
	goto ak
G:
	m.StepsLeft = b
	return 1
I:
	bm = *(*int32)(unsafe.Add(a, _consts[55]))
	z = bm
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = z
		f = Q
		g = R
		h = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4103(m, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		e = s
		f = o
		g = t
		h = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bu = *(*int32)(unsafe.Add(a, _consts[55]))
	A = bu
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		e = A
		f = S
		g = T
		h = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = 0
	bz = m.G1
	if bz == 2 {
		goto al
	}
	aA = V
	aB = V
am:
	bG = m.G1
	if bG == 2 {
		goto an
	}
	aC = V
ao:
	bN = m.G1
	if bN == 0 {
		goto ap
	}
	X = aA
	Y = aB
aq:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(aC == aE) != 0 {
		goto ar
	}
as:
	bR = m.G1
	if bR == 0 {
		goto at
	}
d:
	b1 = m.G1
	if b1 == 1 {
		e = U
		f = B
		g = C
		h = 7
		goto a
	}
	goto Y
al:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bF
	aB = bE
	goto am
au:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Y
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = X
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	goto d
an:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aC = bM
	goto ao
ap:
	bO = m.G0
	W = bO - 16
	m.G0 = W
	aD = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	X = aD
	Y = W
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn8087(m, X)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto au
	}
	goto as
at:
	m.G0 = Y + 16
	goto d
Z:
	b3 = *(*int32)(unsafe.Add(a, _consts[55]))
	D = b3
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, D, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		e = D
		f = B
		g = C
		h = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aa = 0
	b8 = m.G1
	if b8 == 2 {
		goto av
	}
	k = Z
	aI = aa
	aJ = aa
aw:
	cg = m.G1
	if cg == 2 {
		goto ax
	}
	E = aa
ay:
	cn = m.G1
	if cn == 0 {
		goto az
	}
	F = aI
	u = aJ
aA:
	cq = m.G1
	aK = 0
	if base.B2i32(cq == aK)|base.B2i32(E == aK) != 0 {
		goto aB
	}
	v = F
aC:
	ct = m.G1
	if ct != 0 {
		goto aD
	}
	G = base.B2i32(u != 64)
aE:
	cu = m.G1
	if cu == 0 {
		goto aF
	}
	H = k
aG:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(E == 1) != 0 {
		goto aH
	}
aI:
	ac = H
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(E == 2) != 0 {
		goto aJ
	}
aK:
	cC = m.G1
	if cC == 0 {
		goto aL
	}
aM:
	cM = m.G1
	if cM == 1 {
		e = Z
		f = aG
		g = aH
		h = 9
		goto a
	}
	goto af
av:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	k = cd
	aI = cf
	aJ = ce
	goto aw
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ag
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	goto aM
ax:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto ay
az:
	co = *(*int32)(unsafe.Add(a, _consts[56]))
	cp = *(*int32)(unsafe.Add(a, uint32(k+24)))
	F = cp
	u = co
	goto aA
aB:
	m.StepsLeft = b - 1
	cr = Fn4099(m, 16868302, u, F)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		ad = k
		ae = F
		af = u
		ag = 0
		goto c
	}
	v = cr
	goto aC
aD:
	G = u
	goto aE
aF:
	if G != 0 {
		ac = k
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if cv&131072 == 0 {
		ac = k
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, _consts[57]))
	H = cw
	goto aG
aH:
	m.StepsLeft = b - 1
	cy = Fn8500(m, v, H, 27)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cz = m.G1
	if cz == aL {
		ad = H
		ae = v
		af = G
		ag = aL
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4122(m, v)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ad = ac
		ae = v
		af = G
		ag = 2
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5212(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aY, aZ, a0, a1, a2, u, a3, a4, a5, a6, n, H, v, o, a7 int32
	var a8, a9, ba, bb, bc, bd, c, be, at, bf, bg, I, bh, w, bi, bj int32
	var au, d, J, bk, K, av, L, bl, N, aw, bm, ax, bn, bo, ay, bp int32
	var az, O, aA, bq, br, x, y, P, bs, p, bt, bu, bv, bw, bx, e int32
	var by, bz, bA, bB, bC, bD, bE, bF, Q, R, S, T, U, aB, aC, aD int32
	var bG, bH, bI, bJ, bK, bL, bM, aE, bN, bO, V, W, bP, bQ, aF, z int32
	var X, Y, Z, bR, aG, bS, bT, aH, bU, bV, bW, bX, bY, bZ, b0, f int32
	var b1, b2, b3, aI, aJ, b4, aa, b5, g, q, r, b6, s, b7, aK, aL int32
	var b8, b9, ca, A, B, C, cb, cc, cd, ce, cf, aM, aN, cg, aO, aP int32
	var ab, ac, ad, ch, ci, D, cj, ck, cl, ae, E, af, ag, cm, cn, co int32
	var aQ, ah, ai, aj, cp, cq, F, cr, cs, ct, ak, al, am, an, cu, ao int32
	var cv, cw, cx, cy, cz, aR, cA, cB, aS, aT, cC, cD, cE, cF, cG, cH int32
	var cI, aU, cJ, cK, ap, aV, aq, ar, cL, aW, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, aX, cU, cV, cW, cX, cY, cZ, as, c0, c1, c2, h, i, j int32
	var k, l, c3, c4, c5, c6, c7, c8, G, c9, da, db int32
	_ = cc
	t = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	n = l0
	H = t
	v = t
	o = t
f:
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	c = t
h:
	be = m.G1
	at = 0
	if base.B2i32(be == at)|base.B2i32(c == at) != 0 {
		goto i
	}
	I = H
j:
	bh = m.G1
	if bh != 0 {
		goto k
	}
	w = base.B2i32(I == 0)
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	d = w
	J = v
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	x = n
	y = J
	P = o
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(c == 1) != 0 {
		goto q
	}
	aa = x
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	g = aa
	q = y
	r = P
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	A = d
	B = q
	C = r
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(c == 2) != 0 {
		goto w
	}
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	aP = g
	ab = A
	ac = B
	ad = C
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	D = aP
B:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(c == 3) != 0 {
		goto C
	}
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	ae = D
	E = ab
	af = ac
	ag = ad
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 4) != 0 {
		goto G
	}
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	aQ = ae
	ah = E
	ai = af
	aj = ag
J:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	F = aQ
L:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(c == 5) != 0 {
		goto M
	}
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	ak = F
	al = ah
	am = ai
	an = aj
P:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	as = ak
T:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 7) != 0 {
		goto U
	}
V:
	c2 = m.G1
	if c2 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = a3
	H = a6
	v = a4
	o = a5
	goto f
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = l
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	m.StepsLeft = b
	return 0
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	c = bd
	goto h
i:
	m.StepsLeft = b - 1
	bf = Fn5093(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = n
		i = H
		j = v
		k = o
		l = 0
		goto a
	}
	I = bf
	goto j
k:
	w = I
	goto l
m:
	if w != 0 {
		aP = n
		ab = w
		ac = v
		ad = o
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n+20)))
	au = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	d = au
	J = base.B2i32(au == 0)
	goto n
o:
	if J != 0 {
		L = o
		goto b
	}
	if d&3 != 0 {
		L = o
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	av = base.B2i32(K&31 == 11)
	if K&31 == 11 {
		g = n
		q = K
		r = av
		goto t
	}
	L = av
b:
	bl = m.G0
	N = bl - 16
	m.G0 = N
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aw
	bm = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn8605(m, bm)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto X
	}
	ay = 0
Y:
	m.G0 = N + 16
	bp = m.G0
	az = 16
	O = bp - az
	m.G0 = O
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	bq = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	br = Fn8587(m, bq)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + az
	x = ay
	y = base.B2i32(br != 0)
	P = L
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	ay = bo
	goto Y
q:
	p = 0
	bt = m.G1
	if bt == 2 {
		goto Z
	}
	Q = d
	R = x
	S = p
	T = p
	U = y
	aB = p
	aC = p
	aD = p
aa:
	bG = m.G1
	if bG == 2 {
		goto ab
	}
	aE = p
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	z = U
	X = aB
	Y = aC
	Z = aD
ae:
	bR = m.G1
	aG = 0
	if base.B2i32(bR == aG)|base.B2i32(aE == aG) != 0 {
		goto af
	}
	aH = z
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = 1
	b4 = m.G1
	if b4 == aJ {
		h = x
		i = d
		j = y
		k = P
		l = aJ
		goto a
	}
	aa = aI
	goto r
Z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Q = by
	R = bz
	S = bA
	T = bB
	U = bC
	aB = bF
	aC = bD
	aD = bE
	goto aa
ai:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
	aI = 0
	goto c
ab:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aE = bM
	goto ac
ad:
	bO = m.G0
	V = bO - 16
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	bP = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	if U != 0 {
		goto aj
	}
	aF = 0
ak:
	z = aF
	X = bQ
	Y = V
	Z = W
	goto ae
aj:
	aF = 3
	goto ak
af:
	m.StepsLeft = b - 1
	bS = Fn8768(m, Z, Q, R, S, T, z, X)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ai
	}
	aH = bS
	goto ag
ah:
	m.G0 = Y + 16
	aI = aH
	goto c
s:
	m.StepsLeft = b
	return aa
u:
	if q&2048 != 0 {
		ae = g
		E = d
		af = q
		ag = r
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		aQ = g
		ah = s
		ai = q
		aj = r
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if b7 < 0 {
		ak = g
		al = s
		am = q
		an = r
		goto P
	}
	aK = 20
	aL = g + aK
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(s+aK)))
	A = ca
	B = aL
	C = b9
	goto v
w:
	m.StepsLeft = b - 1
	cc = Fn5158(m, C)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = g
		i = A
		j = B
		k = C
		l = 2
		goto a
	}
	goto x
y:
	cf = *(*int32)(unsafe.Add(a, _consts[58]))
	if g != cf {
		goto al
	}
am:
	m.StepsLeft = b
	return 1
al:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	aN = aM + 12
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cg - A
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = aO
	goto am
A:
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ci
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16892559, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		h = D
		i = ab
		j = ac
		k = ad
		l = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn4103(m, E)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = ae
		i = E
		j = af
		k = ag
		l = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cq = *(*int32)(unsafe.Add(a, _consts[55]))
	F = cq
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = F
		i = ah
		j = ai
		k = aj
		l = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ao = 0
	cv = m.G1
	if cv == 2 {
		goto an
	}
	aS = ao
	aT = ao
ao:
	cC = m.G1
	if cC == 2 {
		goto ap
	}
	aU = ao
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	aq = aS
	ar = aT
as:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(aU == aW) != 0 {
		goto at
	}
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
d:
	cX = m.G1
	if cX == 1 {
		h = ak
		i = al
		j = am
		k = an
		l = 6
		goto a
	}
	goto R
an:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aR)))
	cB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = cB
	aT = cA
	goto ao
aw:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ar
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aq
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto d
ap:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aU = cI
	goto aq
ar:
	cK = m.G0
	ap = cK - 16
	m.G0 = ap
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aV
	aq = aV
	ar = ap
	goto as
at:
	m.StepsLeft = b - 1
	Fn8087(m, aq)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aw
	}
	goto au
av:
	m.G0 = ar + 16
	goto d
S:
	cZ = *(*int32)(unsafe.Add(a, _consts[55]))
	as = cZ
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, as, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		h = as
		i = al
		j = am
		k = an
		l = 7
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aw, ax, ay, az, aA, u, aB, aC, aD, aE, aF, o, p, l, F int32
	var x, aG, aH, aI, aJ, aK, aL, aM, d, aN, ae, aO, aP, G, aQ, y int32
	var aR, af, aS, aT, c, f, aU, aV, ag, aW, ah, aX, aY, ai, z, e int32
	var aZ, aj, H, ak, n, a0, al, a1, am, v, a2, q, a3, I, J, A int32
	var K, a4, a5, r, s, t, a6, an, L, N, O, a7, a8, B, a9, ba int32
	var bb, P, C, Q, R, bc, bd, be, ao, S, T, U, bf, bg, D, bh int32
	var bi, bj, V, W, X, Y, bk, Z, bl, bm, bn, bo, bp, ap, bq, br int32
	var aq, ar, bs, bt, bu, bv, bw, bx, by, as, bz, bA, aa, at, ab, ac int32
	var bB, au, bC, bD, bE, bF, bG, bH, bI, bJ, av, bK, bL, bM, bN, bO int32
	var bP, ad, bQ, bR, bS, g, h, i, j, k, bT, bU, bV, bW, bX, bY int32
	var w, bZ, b0, b1 int32
	var b2, b3 int64
	E = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	o = l0
	p = l1
	l = l2
	F = E
	x = E
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	d = E
g:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(d == ae) != 0 {
		goto h
	}
	G = F
i:
	aQ = m.G1
	if aQ != 0 {
		goto j
	}
	y = base.B2i32(G == 0)
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	c = y
	f = x
m:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	ah = o
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	z = ah
	e = p
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	J = z
	A = e
	K = c
s:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	r = J
	s = A
	t = K
b:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	an = r
	L = s
	N = t
	O = f
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	B = an
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	P = B
	C = L
	Q = N
	R = O
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	ao = P
	S = C
	T = Q
	U = R
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	D = ao
I:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	V = D
	W = S
	X = T
	Y = U
M:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	ad = V
Q:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	bS = m.G1
	if bS == 0 {
		goto T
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
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = aB
	p = aF
	l = aC
	F = aD
	x = aE
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = k
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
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
	d = aM
	goto g
h:
	m.StepsLeft = b - 1
	aO = Fn5093(m, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		g = o
		h = p
		i = F
		j = x
		k = 0
		goto a
	}
	G = aO
	goto i
j:
	y = G
	goto k
l:
	if y != 0 {
		an = o
		L = p
		N = y
		O = x
		goto w
	}
	af = l + 20
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	c = af
	f = aT
	goto m
n:
	m.StepsLeft = b - 1
	aV = Fn5098(m, o, p, f)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aW = m.G1
	if aW == ag {
		g = o
		h = p
		i = c
		j = f
		k = ag
		goto a
	}
	ah = aV
	goto o
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	z = base.B2i32(ai == 0)
	e = ai
	goto q
r:
	if z != 0 {
		r = z
		s = e
		t = c
		goto b
	}
	aj = e & 3
	if aj != 0 {
		r = aj
		s = e
		t = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H&31 != 11 {
		r = H
		s = e
		t = c
		goto b
	}
	ak = H & 2048
	if ak != 0 {
		P = ak
		C = e
		Q = c
		R = f
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a0 = base.B2i32(n == 0)
	if n == 0 {
		ao = a0
		S = n
		T = c
		U = f
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a1 = base.B2i32(al < 0)
	if al < 0 {
		V = a1
		W = n
		X = c
		Y = f
		goto M
	}
	am = l + 20
	v = *(*int32)(unsafe.Add(a, uint32(am)))
	b2 = *(*int64)(unsafe.Add(a, uint32(n+76)))
	*(*int64)(unsafe.Add(a, uint32(v+32))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(n+68)))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = b3
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	q = *(*int32)(unsafe.Add(a, uint32(a2+36)))
	a3 = base.B2i32(q == 0)
	if q == 0 {
		r = a3
		s = q
		t = v
		goto b
	}
	I = q & 3
	if I != 0 {
		r = I
		s = q
		t = v
		goto b
	}
	J = I
	A = q
	K = v
	goto s
t:
	m.StepsLeft = b - 1
	Fn4467(m, l, A)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = J
		h = A
		i = K
		j = f
		k = 2
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return l
x:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = a8
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16861889, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = B
		h = L
		i = N
		j = O
		k = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn4103(m, C)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = P
		h = C
		i = Q
		j = R
		k = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	D = bg
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = D
		h = S
		i = T
		j = U
		k = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Z = 0
	bl = m.G1
	if bl == 2 {
		goto U
	}
	aq = Z
	ar = Z
V:
	bs = m.G1
	if bs == 2 {
		goto W
	}
	as = Z
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	ab = aq
	ac = ar
Z:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(as == au) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
c:
	bN = m.G1
	if bN == 1 {
		g = V
		h = W
		i = X
		j = Y
		k = 6
		goto a
	}
	goto O
U:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	br = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = br
	ar = bq
	goto V
ad:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ac
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ab
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto c
W:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	as = by
	goto X
Y:
	bA = m.G0
	aa = bA - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = at
	ab = at
	ac = aa
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn8087(m, ab)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ad
	}
	goto ab
ac:
	m.G0 = ac + 16
	goto c
P:
	bP = *(*int32)(unsafe.Add(a, _consts[55]))
	ad = bP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = ad
		h = W
		i = X
		j = Y
		k = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, D, d int32
	var E, N, O, P, g, aL, aM, aN, aO, aP, aQ, aR, h, aS, ag, Q int32
	var aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, a2, R, S, F, ah, ai int32
	var a3, a4, a5, a6, a7, a8, a9, aj, ba, bb, T, ak, bc, bd, be, U int32
	var V, bf, al, bg, bh, am, bi, bj, bk, bl, bm, bn, bo, y, bp, bq int32
	var br, an, bs, c, bt, W, bu, bv, G, X, ao, bw, Y, bx, ap, Z int32
	var aa, aq, i, H, e, k, by, ar, bz, as, bA, bB, l, bC, bD, at int32
	var au, ab, n, o, bE, I, ac, ad, bF, bG, bH, ae, bI, bJ, J, bK int32
	var bL, K, L, bM, bN, bO, z, A, B, C, bP, bQ, bR, av, aw, ax int32
	var ay, bS, bT, af, bU, bV, bW, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, j, b3, b4, b5 int32
	w = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	D = l0
	d = l1
	E = l2
	N = w
	O = w
	P = w
	g = w
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	h = w
h:
	aS = m.G1
	ag = 0
	if base.B2i32(aS == ag)|base.B2i32(h == ag) != 0 {
		goto i
	}
	c = D
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	i = E
	H = N
	e = O
	k = P
l:
	by = m.G1
	if H != 0 {
		goto m
	}
	ar = 1
n:
	if ar != 0 {
		goto o
	}
p:
	bB = m.G1
	if bB != 0 {
		goto q
	}
	l = base.B2i32(c == 0)
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	ab = l
	n = k
	o = g
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	ad = ab
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	ae = ad
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	K = ae
	L = e
B:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
	z = K
	A = L
	B = n
	C = o
b:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	av = z
	aw = A
	ax = B
	ay = C
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	af = c
K:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	bW = m.G1
	if bW == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = aE
	d = aK
	E = aF
	N = aG
	O = aH
	P = aI
	g = aJ
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 28
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto h
i:
	Q = 0
	aT = m.G1
	if aT == 2 {
		goto O
	}
	R = D
	S = 20
	F = 17969552
	ah = Q
	ai = Q
P:
	a3 = m.G1
	if a3 == 2 {
		goto Q
	}
	aj = Q
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	U = ah
	V = ai
T:
	bf = m.G1
	al = 0
	if base.B2i32(bf == al)|base.B2i32(aj == al) != 0 {
		goto U
	}
	am = F
V:
	bi = m.G1
	if bi == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		p = D
		q = E
		r = N
		s = O
		t = P
		u = g
		v = 0
		goto a
	}
	c = an
	goto j
O:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = aY
	S = aZ
	F = a0
	ah = a2
	ai = a1
	goto P
X:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = U
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	an = 0
	goto c
Q:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aj = a9
	goto R
S:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+328)))
	U = be
	V = T
	goto T
U:
	m.StepsLeft = b - 1
	bg = Fn4474(m, U, R, S, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto X
	}
	am = bg
	goto V
W:
	m.G0 = V + 16
	an = am
	goto c
k:
	W = c + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bu&1 == 0 {
		goto Y
	}
	G = W
Z:
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	X = 0
	*(*int32)(unsafe.Add(a, uint32(G+16))) = X
	*(*int64)(unsafe.Add(a, uint32(G+8))) = 8589934592
	ao = 129
	bw = base.B2i32(d == X)
	if d == X {
		Z = ao
		aa = bw
		goto d
	}
	Y = d & 3
	if Y != 0 {
		Z = ao
		aa = Y
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&2048 != 0 {
		goto aa
	}
	ap = 1
ab:
	Z = ap
	aa = Y
d:
	aq = E | Z
	i = aq
	H = aq & 128
	e = W
	k = aa
	goto l
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	G = bv
	goto Z
aa:
	ap = 129
	goto ab
m:
	ar = by
	goto n
o:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto ac
	}
ad:
	goto p
ac:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	as = 1
	bA = m.G1
	if bA == as {
		p = c
		q = i
		r = H
		s = e
		t = k
		u = g
		v = as
		goto a
	}
	goto ad
q:
	l = H
	goto r
s:
	if l != 0 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	if c&3 != 0 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	ab = au
	n = au
	o = at
	goto t
u:
	I = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 17969552 {
		ae = I
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ac != 0 {
		I = ac
		goto ae
	}
	ad = ac
	goto v
w:
	m.StepsLeft = b - 1
	Fn4019(m, n, 17969552)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = c
		q = i
		r = ad
		s = e
		t = n
		u = o
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if o&1 == 0 {
		goto af
	}
	J = e
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(J+9))))
	if bK&2 != 0 {
		av = ae
		aw = J
		ax = n
		ay = o
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	K = bL
	L = J
	goto B
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bJ
	goto ag
C:
	m.StepsLeft = b - 1
	Fn5317(m, c, L, 0, K, i, d)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = c
		q = i
		r = K
		s = L
		t = n
		u = o
		v = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16829911)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		p = c
		q = i
		r = z
		s = A
		t = B
		u = C
		v = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bT = *(*int32)(unsafe.Add(a, _consts[59]))
	af = bT
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16985367, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		p = af
		q = i
		r = av
		s = aw
		t = ax
		u = ay
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5316(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aL, aM, aN, aO, aP, T, aQ, aR, C, U, aS, aT, aU, aV, aW int32
	var aX, aY, V, aZ, a0, a1, I, J, a2, W, a3, a4, a5, a6, a7, o int32
	var a8, a9, ba, bb, bc, c, j, X, D, k, bd, be, bf, bg, bh, bi int32
	var bj, l, bk, e, bl, bm, Y, Z, K, f, g, bn, E, L, N, bo int32
	var aa, bp, bq, ab, br, bs, ac, bt, F, bu, p, ad, ae, bv, G, bw int32
	var bx, by, bz, bA, af, bB, bC, d, ag, bD, bE, bF, bG, bH, bI, bJ int32
	var O, bK, ah, ai, P, q, aj, bL, ak, al, bM, h, bN, am, an, ao int32
	var bO, ap, bP, bQ, aq, Q, H, bR, ar, bS, bT, as, r, s, bU, at int32
	var au, bV, bW, R, bX, av, bY, bZ, aw, ax, ay, b0, b1, b2, b3, b4 int32
	var b5, az, b6, b7, b8, aA, b9, ca, cb, cc, aB, aC, aD, aE, aF, cd int32
	var n, t, u, v, ce, cf, cg, aG, aH, aI, aJ, ch, ci, S, cj, ck int32
	var cl, w, x, y, z, A, cm, cn, co, cp, cq, cr, B, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, aK, cD, cE, cF int32
	i = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	C = l0
	U = i
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	V = i
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	I = C
	J = U
m:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(V == W) != 0 {
		goto n
	}
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C = aQ
	U = aR
	goto i
q:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = I
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	V = aY
	goto k
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	I = a1
	J = a0
	goto m
n:
	a3 = m.G1
	if a3 == 2 {
		goto r
	}
	c = J
	j = i
	X = i
	D = I
	k = i
s:
	bd = m.G1
	if bd == 2 {
		goto t
	}
	l = i
u:
	bk = m.G1
	if bk != 0 {
		goto v
	}
	e = base.B2i32(c == 2)
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	K = j
	f = e
	g = k
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	N = K
A:
	bo = m.G1
	aa = 0
	if base.B2i32(bo == aa)|base.B2i32(l == aa) != 0 {
		goto B
	}
C:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	ab = N
E:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto F
	}
	ac = c + 20
	if g&1 == 0 {
		goto G
	}
	F = ac
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	if bu&2 != 0 {
		aG = c
		aH = F
		aI = f
		aJ = g
		goto I
	}
	p = F
	ad = base.B2i32(D == 0)
J:
	if ad != 0 {
		goto K
	}
	ae = 1
L:
	if ae != 0 {
		goto M
	}
N:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
	aB = c
P:
	aC = aB
	aD = p
	aE = f
	aF = g
Q:
	cd = m.G1
	if cd == 0 {
		goto d
	}
	n = aC
	t = aD
	u = aE
	v = aF
c:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
S:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	aG = n
	aH = t
	aI = u
	aJ = v
I:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	S = aG
V:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 4) != 0 {
		goto W
	}
X:
	cl = m.G1
	if cl == 0 {
		goto Y
	}
d:
	cv = m.G1
	if cv == 1 {
		goto q
	}
	goto o
r:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a8
	j = a9
	X = ba
	D = bc
	k = bb
	goto s
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	goto d
t:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = bj
	goto u
v:
	e = X
	goto w
x:
	if e != 0 {
		aC = c
		aD = j
		aE = e
		aF = k
		goto Q
	}
	if c == 0 {
		n = c
		t = j
		u = e
		v = k
		goto c
	}
	if c&3 != 0 {
		n = c
		t = j
		u = e
		v = k
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		n = c
		t = j
		u = e
		v = k
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = Y & -2
	K = Z
	f = Z
	g = Y
	goto y
z:
	E = K
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17969552 {
		ab = E
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if L != 0 {
		E = L
		goto Z
	}
	N = L
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17969552)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		w = c
		x = N
		y = f
		z = g
		A = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	p = ab
	ad = D
	goto J
G:
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	F = bt
	goto H
K:
	ae = br
	goto L
M:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 1) != 0 {
		goto aa
	}
ab:
	goto N
aa:
	G = 0
	bw = m.G1
	if bw == 2 {
		goto ac
	}
	d = p
	ag = G
ad:
	bD = m.G1
	if bD == 2 {
		goto ae
	}
	O = G
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	P = G
	q = ag
	aj = G
ah:
	bL = m.G1
	if bL == 0 {
		goto ai
	}
	al = P
aj:
	bM = m.G1
	if bM == 0 {
		goto ak
	}
	Q = d
	H = q
al:
	bR = m.G1
	ar = 0
	if base.B2i32(bR == ar)|base.B2i32(O == ar) != 0 {
		goto am
	}
	as = Q
an:
	r = as
	s = H
b:
	bU = m.G1
	if bU == 0 {
		goto e
	}
	at = r
	au = s
ao:
	bV = m.G1
	if bV == 0 {
		goto ap
	}
	R = at
aq:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(O == 1) != 0 {
		goto ar
	}
as:
	bZ = m.G1
	if bZ == 0 {
		goto at
	}
e:
	aA = 1
	b9 = m.G1
	if b9 == aA {
		w = c
		x = p
		y = f
		z = g
		A = aA
		goto a
	}
	goto ab
ac:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	bC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d = bB
	ag = bC
	goto ad
f:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ay
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	goto e
ae:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto af
ag:
	ah = d + 16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	P = ai
	q = ah
	aj = base.B2i32(ai == 0)
	goto ah
ai:
	if aj != 0 {
		at = d
		au = q
		goto ao
	}
	ak = P - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	al = ak
	goto aj
ak:
	if al != 0 {
		r = d
		s = q
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if h == 0 {
		r = d
		s = h
		goto b
	}
	if h&3 != 0 {
		r = d
		s = h
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN&2079 != 5 {
		r = d
		s = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am == 0 {
		goto g
	}
	an = d + 8
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao&2 != 0 {
		goto au
	}
	ap = ao
av:
	if ap&4 == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn9667(m, bP, bQ)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	aq = d + 8
	*(*int64)(unsafe.Add(a, uint32(aq))) = 8589934592
	Q = aq
	H = h
	goto al
au:
	m.StepsLeft = b - 1
	Fn9849(m, am)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = bO
	goto av
am:
	m.StepsLeft = b - 1
	bS = Fn7626(m, H)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aw = Q
		ax = H
		ay = 0
		goto f
	}
	as = bS
	goto an
ap:
	bW = *(*int32)(unsafe.Add(a, _consts[60]))
	R = bW
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16986648, 0)
	a = m.M
	b = m.StepsLeft
	av = 1
	bY = m.G1
	if bY == av {
		aw = R
		ax = au
		ay = av
		goto f
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	cb = Fn5336(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		w = c
		x = p
		y = f
		z = g
		A = 2
		goto a
	}
	aB = cb
	goto P
R:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16829911)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		w = n
		x = t
		y = u
		z = v
		A = 3
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ci = *(*int32)(unsafe.Add(a, _consts[59]))
	S = ci
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16985367, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		w = S
		x = aH
		y = aI
		z = aJ
		A = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b
	return 2
}
func Fn5422(m *base.Module, l0 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, J, K, L, N, O, r, P, Q, j, s, R, S, T, U, V int32
	var W, X, t, Y, Z, k, b, u, v, g, aa, ab, w, x, l, ac int32
	var y, z, ad, ae, af, ag, ah, ai, A, B, aj, ak, al, am, e, n int32
	var an, C, o, p, D, h, q, E, F, ao, G, ap, aq, H, ar, as int32
	var at, au, av, aw, ax, I, ay, az, aA int32
	var c, d int64
	i = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	j = l0
	s = i
f:
	R = m.G1
	if R == 2 {
		goto g
	}
	t = i
h:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	c = *(*int64)(unsafe.Add(a, uint32(k+16)))
	b = base.I32_wrap_i64(c)
	u = k + 17
	d = c & 1
	if d == 0 {
		goto j
	}
	v = u
k:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if g&126 != 0 {
		goto l
	}
	if d == 0 {
		goto m
	}
	o = int32(uint32(b) >> 24)
c:
	p = o
	D = base.I32_wrap_i64(int64(uint64(c)>>40)) & 255
n:
	h = k
	q = p
	E = base.B2i32(D == p)
o:
	if E != 0 {
		goto p
	}
	F = 1
q:
	if F != 0 {
		goto r
	}
s:
	m.StepsLeft = f
	return
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = P
	s = Q
	goto f
t:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 8
	m.StepsLeft = f
	return
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	t = X
	goto h
i:
	h = j
	q = s
	E = i
	goto o
u:
	if c&16384 == 0 {
		goto v
	}
	C = base.I32_wrap_i64(int64(uint64(c)>>40)) & 255
w:
	o = C
	goto c
b:
	an = *(*int32)(unsafe.Add(a, uint32(b+4)))
	p = n
	D = an
	goto n
a:
	if base.I32_wrap_i64(d) != 0 {
		o = e
		goto c
	}
	n = e
	goto b
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	e = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24) + int32(uint32(am)>>2)&1 + base.I32_wrap_i64(int64(uint64(c)>>32))&255
	goto a
j:
	v = b
	goto k
l:
	if g&64 != 0 {
		goto y
	}
	if g&32 != 0 {
		goto z
	}
	if g&16 != 0 {
		goto A
	}
	if g&8 != 0 {
		goto B
	}
	if g&4 != 0 {
		goto C
	}
	if d == 0 {
		goto D
	}
	e = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24)
	goto a
y:
	if base.I32_wrap_i64(d) != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	n = aa + 1
	goto b
z:
	if d == 0 {
		goto E
	}
	w = base.I32_wrap_i64(int64(uint64(c) >> 8))
	x = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24) + base.I32_wrap_i64(int64(uint64(c)>>32))&255 + int32(uint32(w)>>2)&1
	if w&16 == 0 {
		l = x
		goto d
	}
	l = base.I32_wrap_i64(int64(uint64(c)>>48))&255 + x + 1
d:
	e = l + 1
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(b+36)))
	l = ab
	goto d
A:
	if d == 0 {
		goto F
	}
	y = 255
	z = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24) + base.I32_wrap_i64(int64(uint64(c)>>32))&y + int32(uint32(b)>>10)&1 + base.I32_wrap_i64(int64(uint64(c)>>48))&y
G:
	e = z + 1
	goto a
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b+32)))
	z = ac
	goto G
B:
	if base.I32_wrap_i64(d) != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	e = ad + (ae + af + int32(uint32(ag)>>2)&1)
	goto a
C:
	if d == 0 {
		goto H
	}
	A = int32(uint32(b) >> 24)
	B = base.I32_wrap_i64(int64(uint64(c) >> 56))
I:
	e = B + A + 1
	goto a
H:
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+12)))
	A = ah
	B = ai
	goto I
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = aj + ak
	goto a
m:
	al = *(*int32)(unsafe.Add(a, uint32(b+8)))
	n = al
	goto b
v:
	C = 1
	goto w
p:
	F = Y
	goto q
r:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(t == G) != 0 {
		goto J
	}
	H = h
K:
	ar = m.G1
	if ar == 0 {
		goto L
	}
M:
	goto s
J:
	m.StepsLeft = f - 1
	ap = Fn5646(m, h)
	a = m.M
	f = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto t
	}
	H = ap
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(H+4))) = q
	goto M
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aj, ak, al, am, an, e, ao, ap, aq, ar, as, at, au, av, c int32
	var h, d, Q, R, S, T, U, aw, ax, ay, az, aA, aB, aC, i, aD int32
	var aE, V, aF, W, H, I, X, aG, aH, Y, A, k, t, u, v, aI int32
	var Z, aJ, aK, B, aL, aM, aa, aN, C, aO, ab, aP, aQ, f, aR, aS int32
	var ac, ad, aT, D, E, w, aU, ae, aV, aW, x, aX, J, K, aY, aZ int32
	var y, F, G, L, a0, af, a1, a2, z, a3, N, O, ag, a4, a5, a6 int32
	var a7, ah, a8, P, a9, ba, ai, bb, bc, bd, l, n, o, p, q, r int32
	var s, be, bf, bg, bh, bi, bj, g, bk, bl, bm int32
	j = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	h = l1
	d = l2
	Q = j
	R = j
	S = j
	T = j
	U = j
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	i = j
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	A = Q
	k = R
	t = S
	u = T
	v = U
j:
	aI = m.G1
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(i == Z) != 0 {
		goto k
	}
	B = A
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	C = B
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 2) != 0 {
		goto o
	}
	f = C
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	D = k
	E = t
	w = v
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	x = D
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	y = h
	F = d
	G = x
	L = E
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 4) != 0 {
		goto w
	}
	z = F
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	O = y
	ag = G
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 5) != 0 {
		goto C
	}
b:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ao
	h = av
	d = ap
	Q = aq
	R = ar
	S = as
	T = at
	U = au
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = s
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 32
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	i = aC
	goto h
i:
	aE = m.G0
	V = aE - 16
	m.G0 = V
	if d != 0 {
		goto F
	}
	W = -1
G:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I+86))))
	aG = base.B2i32(X&32 == H)
	if X&32 == H {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I+104)))
	Y = aH
I:
	A = Y
	k = W
	t = aG
	u = V
	v = I
	goto j
F:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aF >> 15
	goto G
H:
	Y = H
	goto I
k:
	m.StepsLeft = b - 1
	aJ = Fn5468(m, A)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = h
		n = d
		o = A
		p = k
		q = t
		r = v
		s = 0
		goto a
	}
	B = aJ
	goto l
m:
	m.StepsLeft = b - 1
	aM = Fn7526(m, B)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aN = m.G1
	if aN == aa {
		l = h
		n = d
		o = B
		p = k
		q = t
		r = v
		s = aa
		goto a
	}
	C = aM
	goto n
o:
	ab = 2
	m.StepsLeft = b - 1
	aP = Fn5517(m, c, d, C, c, ab, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		l = h
		n = d
		o = C
		p = k
		q = t
		r = v
		s = ab
		goto a
	}
	f = aP
	goto p
q:
	if d != 0 {
		goto J
	}
	ac = -1
K:
	ad = d + 20
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 3
	D = ac
	E = aT
	w = ad
	goto r
J:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aS >> 15
	goto K
s:
	ae = 1
	m.StepsLeft = b - 1
	aV = Fn5417(m, c, D, E, 16, ae, u)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == ae {
		l = h
		n = d
		o = f
		p = D
		q = E
		r = w
		s = 3
		goto a
	}
	x = aV
	goto t
u:
	J = h + 12
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = x
	*(*int32)(unsafe.Add(a, uint32(K+4))) = x
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	y = J
	F = aZ >> 15
	G = aY
	L = K
	goto v
w:
	af = 1
	m.StepsLeft = b - 1
	a1 = Fn5455(m, c, F, G, 167, af, f, 9, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == af {
		l = y
		n = F
		o = f
		p = G
		q = L
		r = w
		s = 4
		goto a
	}
	z = a1
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = N
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(N+4))) = z
	O = base.B2i32(f == 0)
	ag = N
	goto z
A:
	if O != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn4467(m, c, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = O
		n = z
		o = f
		p = ag
		q = L
		r = w
		s = 5
		goto a
	}
	goto b
D:
	ah = c + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(ah)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(P+84))))
	switch a9 & 31 {
	case 0, 3:
		goto L
	default:
	}
c:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd & -33554433
M:
	m.G0 = u + 16
	goto E
L:
	ba = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ba != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P+80)))
	if ai != 0 {
		goto N
	}
d:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bc | 33554432
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bb != 2 {
		goto c
	}
	goto d
	goto d
}
func Fn5538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, g, l, f, t, n, h, K, L, u, N, as, at, au, av, aw int32
	var ax, ay, o, az, aA, O, v, k, aB, aC, aD, w, x, p, aE, P int32
	var aF, aG, b, aH, aI, Q, R, S, aJ, T, aK, U, aL, q, y, r int32
	var aM, z, aN, aO, i, aP, V, A, W, B, X, aQ, Y, aR, C, D int32
	var Z, s, aS, aa, aT, aU, ab, aV, E, F, G, H, I, J, aW, aX int32
	var aY, aZ, a0, a1, e, a2, a3, a4 int32
	var ac int64
	j = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	g = l0
	l = l1
	f = l2
	t = l3
	n = l4
	h = l5
	K = j
	L = j
	u = j
	N = j
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	o = j
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	v = L
	k = N
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	x = K
	p = v
j:
	aE = m.G1
	P = 0
	if base.B2i32(aE == P)|base.B2i32(o == P) != 0 {
		goto k
	}
	b = x
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	q = h
	y = p
	r = u
n:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	i = q
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	C = f
	D = i
	Z = y
	s = r
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
b:
	aV = m.G1
	if aV == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 40
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ai
	l = ar
	f = aj
	t = ak
	n = al
	h = am
	K = an
	L = ao
	u = ap
	N = aq
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = J
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 40
	m.StepsLeft = c
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = ay
	goto f
g:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	v = base.B2i32(f == 0)
	k = O
	goto h
i:
	if v != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if aC&16 != 0 {
		goto x
	}
	w = 0
y:
	x = w
	p = w + 44
	goto j
x:
	aD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	w = aD
	goto y
k:
	m.StepsLeft = c - 1
	aF = Fn5418(m, p, 36)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		E = f
		F = h
		G = x
		H = p
		I = u
		J = 0
		goto a
	}
	b = aF
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Q = aI + 68
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	ac = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ac
	*(*int64)(unsafe.Add(a, uint32(b+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+12))) = R
	S = b + 32
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = aJ & 192
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	if h != 0 {
		goto z
	}
	U = -1
A:
	aL = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	q = aL
	y = T
	r = U
	goto n
z:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	U = aK >> 15
	goto A
o:
	z = 1
	m.StepsLeft = c - 1
	aN = Fn5417(m, g, r, q, 23, z, k)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == z {
		E = f
		F = q
		G = b
		H = y
		I = r
		J = z
		goto a
	}
	i = aN
	goto p
q:
	V = 8
	A = l + 12
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i+V))) = W
	B = 4
	*(*int32)(unsafe.Add(a, uint32(W+B))) = i
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(f+V))) = i
	X = b + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	*(*int32)(unsafe.Add(a, uint32(i+B))) = f
	aR = *(*int32)(unsafe.Add(a, uint32(n+20)))
	C = aR
	D = n + B
	Z = Y
	s = A
	goto r
s:
	aa = 1
	m.StepsLeft = c - 1
	Fn5525(m, g, l, D, C, aa, 16872702, t)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == aa {
		E = C
		F = D
		G = b
		H = Z
		I = s
		J = 2
		goto a
	}
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = b
	goto b
v:
	m.G0 = k + 16
	goto w
}
func Fn5933(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, af, ag, ah, ai, aj, q, ak, j, al, am, an, ao, ap, aq, ar int32
	var A, as, r, B, s, at, C, au, av, aw, ax, ay, e, az, aA, D int32
	var E, aB, aC, aD, aE, aF, aG, aH, F, aI, aJ, G, aK, t, u, aL int32
	var H, I, aM, aN, b, aO, v, J, aP, f, K, L, N, O, g, P int32
	var Q, aQ, aR, aS, aT, aU, aV, h, aW, aX, aY, R, aZ, S, a0, a1 int32
	var a2, a3, a4, a5, a6, w, a7, a8, a9 int32
	var x, ba, bb, T, U, k, V, W, X, Y, y, z, bc, bd, be, i int64
	var c, Z, l, aa, ab, ac, n, o, ad, ae int64
	_ = aJ
	p = 0
	x = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	j = l0
	T = x
	U = x
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	A = p
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	s = j
	y = T
	z = U
h:
	at = m.G1
	C = 0
	if base.B2i32(at == C)|base.B2i32(A == C) != 0 {
		goto i
	}
	S = s
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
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
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = *(*int64)(unsafe.Add(a, uint32(q)+12))
	bb = *(*int64)(unsafe.Add(a, uint32(q)+4))
	j = ak
	T = bb
	U = ba
	goto d
l:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = y
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = d
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = ar
	goto f
g:
	k = *(*int64)(unsafe.Add(a, uint32(j)))
	V = k + 1073741824
	W = *(*int64)(unsafe.Add(a, uint32(j)+8))
	X = W + base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(k)))
	Y = 0
	if X == Y {
		goto m
	}
	r = base.B2i32(X != Y)
n:
	if r == 0 {
		goto o
	}
	s = r
	y = k
	z = W
	goto h
m:
	r = base.B2i32(2147483647 < uint64(V))
	goto n
o:
	B = 1
	m.StepsLeft = d
	return base.I32_wrap_i64(k)<<(uint(B)%32) | B
i:
	au = m.G1
	if au == 2 {
		goto p
	}
	D = 0
	E = p
	i = y
	c = z
	Z = x
q:
	aB = m.G1
	if aB == 2 {
		goto r
	}
	F = p
s:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	t = D
	u = E
	n = i
	o = Z
u:
	aL = m.G1
	H = 0
	if base.B2i32(aL == H)|base.B2i32(F == H) != 0 {
		goto v
	}
	b = t
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		goto l
	}
	S = R
	goto j
p:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 32
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	bc = *(*int64)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	be = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	D = aA
	E = az
	i = bc
	c = be
	Z = bd
	goto q
y:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = o
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 32
	R = 0
	goto b
r:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = aH
	goto s
t:
	l = 0
	aJ = base.B2i32(c < l)
	if c < l {
		goto z
	}
	aa = i
A:
	ab = 0
	G = base.B2i32(i != ab)
	if c < l {
		goto B
	}
	ac = c
C:
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	t = G
	u = aK
	n = ac
	o = aa
	goto u
z:
	aa = l - i
	goto A
B:
	ac = ab - (c + base.I64_extend_i32_u(G))
	goto C
v:
	I = 1
	m.StepsLeft = d - 1
	aM = Fn3252(m, u, 4, I)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == I {
		goto y
	}
	b = aM
	goto w
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	J = v & 16384
	if J != 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = aP
E:
	K = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	ad = 32
	ae = int64(uint64(n) >> (uint(ad) % 64))
	*(*uint32)(unsafe.Add(a, uint32(f+12))) = uint32(ae)
	L = base.I32_wrap_i64(n)
	*(*int32)(unsafe.Add(a, uint32(f+8))) = L
	N = 4
	O = base.I32_wrap_i64(int64(uint64(o) >> (uint(ad) % 64)))
	*(*int32)(unsafe.Add(a, uint32(f+N))) = O
	if ae != 0 {
		g = N
		goto a
	}
	if L != 0 {
		g = 3
		goto a
	}
	if O != 0 {
		g = 2
		goto a
	}
	g = base.B2i32(K != 0)
a:
	if J != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	Q = v
G:
	if c < 0 {
		goto H
	}
I:
	R = b
	goto b
D:
	f = b + 12
	goto E
F:
	P = v&-16744449 | g<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = P
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q & -8193
	goto I
k:
	m.StepsLeft = d
	return S
}
func Fn6111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bi, bj, bk, bl, bm, s, bn, bo, bp, bq, ac, e, aE, q, br int32
	var bs, bt, bu, bv, bw, bx, d, by, bz, C, D, c, bA, aF, bB, bC int32
	var r, bD, bE, bF, bG, t, E, u, bH, ad, bI, bJ, aG, ae, bK, F int32
	var bL, bM, bN, bO, bP, G, bQ, bR, bS, aH, aI, aJ, bT, bU, bV, bW int32
	var bX, bY, bZ, af, b0, b1, ag, aK, b2, H, I, ah, b3, aL, b4, b5 int32
	var f, b6, ai, b7, b8, b9, aM, ca, cb, aN, aO, aP, cc, cd, ce, cf int32
	var cg, ch, J, ci, cj, ck, aQ, cl, aj, cm, aR, K, L, cn, co, v int32
	var cp, ak, cq, cr, N, cs, ct, cu, cv, cw, O, cx, cy, cz, aS, aT int32
	var aU, cA, cB, cC, cD, cE, cF, cG, al, cH, cI, am, aV, cJ, P, Q int32
	var an, cK, aW, cL, cM, g, cN, ao, cO, cP, cQ, aX, cR, cS, aY, aZ int32
	var a0, cT, cU, cV, cW, cX, cY, R, cZ, c0, c1, a1, c2, ap, c3, aq int32
	var S, ar, c4, a2, as, a3, a4, T, w, x, c5, c6, U, y, c7, c8 int32
	var c9, z, da, db, dc, a5, at, dd, de, df, dg, dh, au, di, dj, dk int32
	var o, a6, a7, dl, dm, dn, do, dp, dq, dr, av, ds, dt, a8, aw, V int32
	var du, dv, W, dw, a9, dx, dy, ax, dz, dA, X, dB, ba, dC, dD, ay int32
	var dE, bb, bc, bd, be, dF, dG, dH, dI, dJ, dK, az, dL, dM, dN, dO int32
	var dP, bf, bg, dQ, dR, Y, dS, dT, dU, bh, h, dV, i, j, k, l int32
	var dW, dX, dY, dZ, d0, d1, A, d2, d3, d4 int32
	var d5, p, d6, Z, d7, aA, aB, d8, aa, d9, aC, aD, B, n float64
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto m
	}
	ac = l0
	e = l1
	aE = ab
	q = ab
	p = float64(0)
n:
	br = m.G1
	if br == 2 {
		goto o
	}
	d = ab
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	D = ac
	c = aE
r:
	bA = m.G1
	aF = 0
	if base.B2i32(bA == aF)|base.B2i32(d == aF) != 0 {
		goto s
	}
	r = D
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	t = r
	E = e
	u = q
x:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	Z = p
z:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	ae = E
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aj = t
D:
	cm = m.G1
	if cm == 0 {
		h = aj
		goto b
	}
	aR = aj
	K = ae
	L = u
	aB = Z
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	v = aR
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	aa = aB
I:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	ap = v
K:
	c3 = m.G1
	if c3 == 0 {
		h = ap
		goto b
	}
	aq = ap
	S = K
	ar = L
	aD = aa
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	a3 = aq
	a4 = ar
N:
	T = a3
	w = S
	x = a4
	B = aD
e:
	c5 = m.G1
	if c5 == 0 {
		goto O
	}
	U = T
	y = w
P:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	z = U
R:
	da = m.G1
	if da == 0 {
		goto S
	}
T:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	dP = m.G1
	if dP == 0 {
		h = z
		goto b
	}
	bf = z
	bg = y
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	Y = bf
Y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	bh = Y
aa:
	h = bh
b:
	dV = m.G1
	if dV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d5 = *(*float64)(unsafe.Add(a, uint32(s)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = bn
	e = bq
	aE = bo
	q = bp
	p = d5
	goto n
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = l
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = n
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	m.StepsLeft = b
	return 0
o:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	d = bx
	goto p
q:
	bz = m.G0
	C = bz - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ac
	D = C + 12
	c = C
	goto r
s:
	m.StepsLeft = b - 1
	bB = Fn6112(m, D, e)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = D
		j = e
		k = q
		n = p
		l = 0
		goto a
	}
	r = bB
	goto t
u:
	switch r {
	case 0:
		aq = r
		S = e
		ar = q
		aD = p
		goto L
	default:
		T = r
		w = e
		x = q
		B = p
		goto e
	case 4:
		goto ac
	case 5:
	}
	goto v
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = bE
	goto b
w:
	if e != 0 {
		aR = r
		K = e
		L = q
		aB = p
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 2
	E = bG
	u = c + 8
	goto x
y:
	ad = 1
	m.StepsLeft = b - 1
	d6 = Fn6109(m, E, ad, 0, u)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ad {
		i = t
		j = E
		k = u
		n = p
		l = ad
		goto a
	}
	Z = d6
	goto z
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != 0 {
		h = t
		goto b
	}
	ae = aG
	goto B
C:
	F = 0
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	aA = Z
	aH = F
	aI = F
	aJ = F
ae:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	af = F
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	H = aH
	I = aI
	ah = aJ
ai:
	b3 = m.G1
	aL = 0
	if base.B2i32(b3 == aL)|base.B2i32(af == aL) != 0 {
		goto aj
	}
	f = H
ak:
	b6 = m.G1
	if b6 == 0 {
		goto al
	}
	ai = I
am:
	b7 = m.G1
	if b7 == 0 {
		goto an
	}
ao:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(af == 1) != 0 {
		goto ap
	}
c:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = m.G1
	if cl == 1 {
		i = t
		j = ae
		k = u
		n = Z
		l = 2
		goto a
	}
	aj = aQ
	goto D
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bP)))
	d7 = *(*float64)(unsafe.Add(a, uint32(G)))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aA = d7
	aH = bS
	aI = bQ
	aJ = bR
	goto ae
g:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aP
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*float64)(unsafe.Add(a, uint32(J))) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ah
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	aQ = 0
	goto f
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	af = bZ
	goto ag
ah:
	b1 = m.G0
	ag = b1 - 16
	m.G0 = ag
	aK = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aK
	b2 = *(*int32)(unsafe.Add(a, _consts[31]))
	H = aK
	I = b2
	ah = ag
	goto ai
aj:
	m.StepsLeft = b - 1
	b4 = Fn4462(m, H, I, 4, 20)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aN = H
		aO = I
		aP = 0
		goto g
	}
	f = b4
	goto ak
al:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = aA
	ai = base.B2i32(f == 0)
	goto am
an:
	if ai != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b8&8 != 0 {
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ca = m.G1
	if ca == aM {
		aN = f
		aO = ai
		aP = aM
		goto g
	}
	goto c
aq:
	m.G0 = ah + 16
	aQ = f
	goto f
F:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = co
	goto G
H:
	ak = 1
	m.StepsLeft = b - 1
	d8 = Fn6109(m, v, ak, ak, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == ak {
		i = v
		j = K
		k = L
		n = aB
		l = 3
		goto a
	}
	aa = d8
	goto I
J:
	N = 0
	cs = m.G1
	if cs == 2 {
		goto ar
	}
	aC = aa
	aS = N
	aT = N
	aU = N
as:
	cA = m.G1
	if cA == 2 {
		goto at
	}
	al = N
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	P = aS
	Q = aT
	an = aU
aw:
	cK = m.G1
	aW = 0
	if base.B2i32(cK == aW)|base.B2i32(al == aW) != 0 {
		goto ax
	}
	g = P
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
	ao = Q
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(al == 1) != 0 {
		goto aD
	}
d:
	cS = m.G1
	if cS == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		i = v
		j = K
		k = L
		n = aa
		l = 4
		goto a
	}
	ap = a1
	goto K
ar:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cw)))
	d9 = *(*float64)(unsafe.Add(a, uint32(O)))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aC = d9
	aS = cz
	aT = cx
	aU = cy
	goto as
i:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = a0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*float64)(unsafe.Add(a, uint32(R))) = aC
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = an
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	a1 = 0
	goto h
at:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	al = cG
	goto au
av:
	cI = m.G0
	am = cI - 16
	m.G0 = am
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aV
	cJ = *(*int32)(unsafe.Add(a, _consts[31]))
	P = aV
	Q = cJ
	an = am
	goto aw
ax:
	m.StepsLeft = b - 1
	cL = Fn4462(m, P, Q, 4, 20)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aY = P
		aZ = Q
		a0 = 0
		goto i
	}
	g = cL
	goto ay
az:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = aC
	ao = base.B2i32(g == 0)
	goto aA
aB:
	if ao != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cP&8 != 0 {
		goto d
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn8431(m, g)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cR = m.G1
	if cR == aX {
		aY = g
		aZ = ao
		a0 = aX
		goto i
	}
	goto d
aE:
	m.G0 = an + 16
	a1 = g
	goto h
M:
	if S != 0 {
		T = aq
		w = S
		x = ar
		B = aD
		goto e
	}
	a2 = 2
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(as == 0)|as&3 != 0 {
		h = a2
		goto b
	}
	a3 = a2
	a4 = as
	goto N
O:
	if w != 0 {
		bf = T
		bg = w
		goto W
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = c6
	y = c + 4
	goto P
Q:
	m.StepsLeft = b - 1
	c8 = Fn4148(m, 3403, U, y)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = U
		j = y
		k = x
		n = B
		l = 5
		goto a
	}
	z = c8
	goto R
S:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if db == 0 {
		h = z
		goto b
	}
	goto T
U:
	a5 = 2
	at = 0
	dd = m.G1
	if dd == a5 {
		goto aF
	}
	o = a5
	a6 = at
	a7 = at
aG:
	dl = m.G1
	if dl == 2 {
		goto aH
	}
	av = at
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	aw = a6
	V = a7
aK:
	du = m.G1
	if du == 0 {
		goto aL
	}
	W = aw
aM:
	dw = m.G1
	a9 = 0
	if base.B2i32(dw == a9)|base.B2i32(av == a9) != 0 {
		goto aN
	}
	ax = W
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	X = o
aQ:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(av == 1) != 0 {
		goto aR
	}
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	ay = X
j:
	dE = m.G1
	if dE == 0 {
		goto aU
	}
k:
	dO = m.G1
	if dO == 1 {
		i = z
		j = y
		k = x
		n = B
		l = 6
		goto a
	}
	goto V
aF:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	dj = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	o = di
	a6 = dk
	a7 = dj
	goto aG
l:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = be
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bc
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = V
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto k
aH:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	av = dr
	goto aI
aJ:
	dt = m.G0
	a8 = dt - 16
	m.G0 = a8
	aw = base.B2i32(o == 2)
	V = a8
	goto aK
aL:
	if aw != 0 {
		ay = o
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, _consts[61]))
	W = dv
	goto aM
aN:
	m.StepsLeft = b - 1
	dx = Fn6075(m, o, W)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bc = o
		bd = W
		be = 0
		goto l
	}
	ax = dx
	goto aO
aP:
	if ax != 0 {
		ay = o
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, _consts[7]))
	X = dA
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16986983, 0)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dC = m.G1
	if dC == ba {
		bc = X
		bd = ax
		be = ba
		goto l
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bb = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb+76))) = ay
	m.G0 = V + 16
	goto k
X:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = dR
	goto Y
Z:
	m.StepsLeft = b - 1
	dT = Fn6094(m, Y, 4, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = Y
		j = bg
		k = x
		n = B
		l = 7
		goto a
	}
	bh = dT
	goto aa
ab:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, d, e int32
	var S, T, av, aw, U, bi, bj, bk, bl, bm, bn, bo, h, bp, ax, x int32
	var y, z, i, bq, ay, A, br, bs, bt, bu, bv, s, bw, bx, by, bz int32
	var bA, V, B, az, W, aA, bB, bC, bD, bE, bF, bG, bH, X, bI, aB int32
	var Y, Z, aa, bJ, aC, bK, bL, k, bM, aD, bN, bO, aE, ab, bP, aF int32
	var bQ, bR, aG, aH, aI, bS, bT, bU, bV, bW, bX, t, bY, bZ, b0, aJ int32
	var b1, c, b2, C, b3, f, aK, aL, aM, u, aN, aO, b4, D, b5, ac int32
	var b6, b7, E, b8, ad, ae, b9, af, ag, ca, aP, cb, cc, aQ, F, G int32
	var H, cd, ce, aR, cf, cg, ch, ci, cj, I, ck, cl, cm, cn, ah, ai int32
	var v, aS, co, cp, cq, cr, cs, ct, cu, aT, cv, cw, aj, ak, cx, aU int32
	var cy, cz, aV, cA, cB, cC, cD, cE, cF, cG, J, cH, cI, cJ, aW, cK int32
	var aX, cL, cM, al, K, L, N, cN, aY, cO, O, cP, aZ, cQ, cR, a0 int32
	var am, cS, an, cT, cU, cV, ao, cW, ap, cX, cY, cZ, c0, c1, P, c2 int32
	var c3, c4, c5, aq, ar, a1, a2, c6, c7, c8, c9, da, db, dc, a3, dd int32
	var de, Q, df, as, at, au, dg, a4, a5, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, R, dq, dr, ds, dt, du, l, n, o, p, q, r, dv, dw int32
	var dx, dy, dz, dA, j, dB, dC, dD int32
	_ = dh
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	d = l0
	e = l1
	S = l2
	T = l3
	av = w
	aw = w
	U = w
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	h = w
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	y = S
	z = av
	i = aw
n:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(h == ay) != 0 {
		goto o
	}
	c = U
p:
	b2 = m.G1
	if b2 != 0 {
		goto q
	}
	C = base.B2i32(e == 0)
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	aL = C
	aM = z
t:
	u = aL
	aN = aM
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&u != 0 {
		goto v
	}
	aO = 16952676
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	D = aO
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	E = D
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	ae = u
C:
	b9 = m.G1
	if b9 == 0 {
		F = e
		G = ae
		H = E
		goto c
	}
	af = ae
	ag = E
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aQ = e
F:
	F = aQ
	G = af
	H = ag
c:
	cd = m.G1
	if cd == 0 {
		goto G
	}
H:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	aX = F
J:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	K = aX
	L = G
	N = H
L:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	O = K
N:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	a0 = O
P:
	am = a0
d:
	cS = m.G1
	if cS != 0 {
		goto Q
	}
	an = base.B2i32(c == 2)
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	ao = d
T:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
b:
	du = m.G1
	if du == 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return
i:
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
	d = bb
	e = bh
	S = bc
	T = bd
	av = be
	aw = bf
	U = bg
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = r
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 28
	m.StepsLeft = b
	return
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto l
m:
	ax = m.G0
	x = ax - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = S
	y = x + 16
	z = ax
	i = x
	goto n
o:
	A = 0
	br = m.G1
	if br == 2 {
		goto X
	}
	V = 16988843
	B = y
	az = A
	W = A
	aA = A
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	X = A
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	Z = az
	aa = aA
ac:
	bJ = m.G1
	aC = 0
	if base.B2i32(bJ == aC)|base.B2i32(X == aC) != 0 {
		goto ad
	}
	k = Z
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	ab = W
ag:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(X == 1) != 0 {
		goto ah
	}
ai:
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		l = d
		n = e
		o = y
		p = z
		q = U
		r = 0
		goto a
	}
	c = aJ
	goto p
X:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	by = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	V = bw
	B = bA
	az = bx
	W = by
	aA = bz
	goto Y
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aI
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aa
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	aJ = 0
	goto e
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	X = bH
	goto aa
ab:
	aB = m.G0
	Y = aB - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = B
	Z = aB
	aa = Y
	goto ac
ad:
	m.StepsLeft = b - 1
	bK = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aG = Z
		aH = W
		aI = 0
		goto f
	}
	k = bK
	goto ae
af:
	aD = k + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bN&32 != 0 {
		goto ak
	}
	aE = aD
al:
	ab = aE
	goto ag
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bO
	goto al
ah:
	m.StepsLeft = b - 1
	Fn7445(m, k, ab, V, B)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		aG = k
		aH = ab
		aI = aF
		goto f
	}
	goto ai
aj:
	m.G0 = aa + 16
	aJ = k
	goto e
q:
	C = y
	goto r
s:
	if C != 0 {
		af = C
		ag = z
		goto D
	}
	f = -2147483648
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto an
	}
ao:
	aK = base.B2i32(f == 0)
	if f == 0 {
		F = e
		G = f
		H = aK
		goto c
	}
	aL = f
	aM = aK
	goto t
an:
	if e&f == 0 {
		f = int32(uint32(f) >> 1)
		goto am
	}
	goto ao
v:
	aO = 16950358
	goto w
x:
	D = aN
	goto y
z:
	ac = 1
	m.StepsLeft = b - 1
	b6 = Fn7565(m, c, D, ac)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ac {
		l = d
		n = e
		o = u
		p = D
		q = c
		r = ac
		goto a
	}
	E = b6
	goto A
B:
	ad = int32(uint32(u) >> 1)
	if ad != 0 {
		u = ad
		aN = E
		goto u
	}
	ae = ad
	goto C
E:
	aP = 1
	m.StepsLeft = b - 1
	cb = Fn7565(m, c, 16952676, aP)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aP {
		l = d
		n = e
		o = af
		p = ag
		q = c
		r = 2
		goto a
	}
	aQ = cb
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	goto H
I:
	aR = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	ah = c
	ai = 17006302
	v = i
	aS = aR
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aT = aR
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	ak = aS
au:
	cx = m.G1
	aU = 0
	if base.B2i32(cx == aU)|base.B2i32(aT == aU) != 0 {
		goto av
	}
	aV = v
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cK = m.G1
	if cK == 1 {
		l = d
		n = F
		o = G
		p = H
		q = c
		r = 3
		goto a
	}
	aX = aW
	goto J
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = ck
	ai = cl
	v = cm
	aS = cn
	goto aq
ay:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ak
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aW = 0
	goto g
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aT = cu
	goto as
at:
	cw = m.G0
	aj = cw - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = v
	ak = aj
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn7440(m, ah, ai, v)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ay
	}
	aV = cy
	goto aw
ax:
	m.G0 = ak + 16
	aW = aV
	goto g
K:
	cM = *(*int32)(unsafe.Add(a, uint32(d+180)))
	al = *(*int32)(unsafe.Add(a, uint32(d+176)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = al
	K = base.B2i32(al == 2)
	L = al
	N = cM
	goto L
M:
	if K != 0 {
		am = K
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L+12)))
	cO = base.B2i32(aY == 0)
	if aY == 0 {
		am = cO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+176))) = 2
	O = i + 28
	goto N
O:
	aZ = 1
	m.StepsLeft = b - 1
	cQ = Fn5078(m, aZ, O, N)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aZ {
		l = d
		n = O
		o = L
		p = N
		q = c
		r = 4
		goto a
	}
	a0 = cQ
	goto P
Q:
	an = am
	goto R
S:
	if an != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cU == 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d+180)))
	ao = cV
	goto T
U:
	ap = 0
	cX = m.G1
	if cX == 2 {
		goto az
	}
	aq = ao
	ar = c
	a1 = ap
	a2 = ap
aA:
	c6 = m.G1
	if c6 == 2 {
		goto aB
	}
	a3 = ap
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	as = ar
	at = a1
	au = a2
aE:
	dg = m.G1
	a4 = 0
	if base.B2i32(dg == a4)|base.B2i32(a3 == a4) != 0 {
		goto aF
	}
aG:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		l = ao
		n = an
		o = L
		p = N
		q = c
		r = 5
		goto a
	}
	goto b
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aq = c2
	ar = c3
	a1 = c5
	a2 = c4
	goto aA
aI:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto h
aB:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a3 = dc
	goto aC
aD:
	de = m.G0
	Q = de - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ar
	df = *(*int32)(unsafe.Add(a, _consts[50]))
	as = df
	at = Q + 12
	au = Q
	goto aE
aF:
	a5 = 1
	m.StepsLeft = b - 1
	dh = Fn8712(m, aq, as, a5, at)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a5 {
		goto aI
	}
	goto aG
aH:
	m.G0 = au + 16
	goto h
V:
	m.G0 = i + 32
	goto W
}
func Fn6579(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, b4, b5, b6, b7, b8, p, b9, ca, cb, cc, cd, ce, aU, aj, aV int32
	var ak, al, am, cf, cg, ch, ci, cj, ck, cl, d, cm, aW, aX, an, q int32
	var cn, aY, r, co, cp, cq, cr, cs, v, ct, cu, cv, cw, cx, aZ, a0 int32
	var a1, ao, I, cy, cz, cA, cB, cC, cD, cE, J, cF, cG, a2, cH, cI int32
	var w, K, L, cJ, a3, cK, a4, cL, cM, ap, cN, N, cO, a5, O, cP int32
	var cQ, a6, cR, x, cS, a7, a8, aq, ar, cT, cU, cV, a9, cW, ba, cX int32
	var as, at, au, av, cY, cZ, c0, c1, c2, c3, y, c4, c5, c6, bb, c7 int32
	var c, c8, bc, c9, bd, be, bf, aw, ax, z, da, A, db, dc, bg, dd int32
	var f, de, df, B, bh, dg, P, dh, di, dj, dk, dl, Q, dm, dn, do int32
	var dp, e, s, C, bi, dq, dr, ds, dt, du, dv, dw, ay, dx, t, dy int32
	var dz, bj, bk, bl, R, S, dA, az, bm, dB, bn, dC, dD, dE, bo, dF int32
	var bp, T, U, dG, dH, aA, dI, bq, dJ, dK, br, bs, bt, bu, dL, dM int32
	var dN, dO, dP, dQ, V, dR, dS, dT, bv, dU, D, dV, bw, aB, E, dW int32
	var W, dX, X, aC, dY, bx, dZ, d0, d1, d2, d3, by, d4, d5, Y, aD int32
	var d6, d7, d8, d9, ea, eb, ec, aE, ed, bz, ee, ef, aF, eg, bA, eh int32
	var ei, bB, bC, ej, ek, el, em, en, eo, bD, ep, eq, er, es, et, F int32
	var aG, eu, bE, ev, aH, bF, bG, bH, aI, aJ, aK, aL, bI, ew, Z, aM int32
	var aN, aO, ex, aP, ey, ez, eA, eB, eC, aQ, eD, eE, eF, G, bJ, bK int32
	var eG, eH, eI, eJ, eK, eL, eM, bL, eN, bM, eO, aa, ab, eP, bN, aR int32
	var eQ, eR, g, eS, aS, bO, eT, bP, bQ, eU, eV, eW, eX, eY, eZ, aT int32
	var e0, e1, e2, bR, e3, bS, bT, ac, ad, ae, e4, bU, e5, e6, H, e7 int32
	var bV, e8, e9, fa, fb, fc, bW, fd, fe, af, bX, ff, fg, fh, fi, fj int32
	var fk, fl, bY, fm, fn, ag, ah, fo, bZ, fp, fq, b0, fr, fs, ft, fu int32
	var fv, fw, fx, b1, fy, fz, fA, b2, fB, ai, fC, fD, fE, b3, fF, fG int32
	var h, i, j, k, l, n, fH, fI, fJ, fK, fL, fM, u, fN, fO, fP int32
	o = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	aU = l0
	aj = o
	aV = o
	ak = o
	al = o
	am = o
k:
	cf = m.G1
	if cf == 2 {
		goto l
	}
	d = o
m:
	cm = m.G1
	if cm == 0 {
		goto n
	}
	an = aU
	q = aV
o:
	cn = m.G1
	aY = 0
	if base.B2i32(cn == aY)|base.B2i32(d == aY) != 0 {
		goto p
	}
	c = al
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	be = an
s:
	bf = be
	aw = aj
	ax = ak
	z = am
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da != 0 {
		goto u
	}
	A = 0
v:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	f = aw
x:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto y
	}
	B = base.B2i32(f == 2)
z:
	if B != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	aI = A
	aJ = f
	aK = B
	aL = z
D:
	bI = 1
	ew = m.G1
	if ew == 0 {
		bT = aJ
		ac = aK
		ad = aL
		ae = aI<<(uint(bI)%32) | bI
		goto E
	}
	Z = aI
	aM = aJ
	aN = aK
	aO = aL
F:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
	bS = Z
H:
	bT = aM
	ac = aN
	ad = aO
	ae = bS
E:
	e4 = m.G1
	if e4 == 0 {
		goto I
	}
	H = bT
J:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	ai = ae
L:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
	b3 = ai
N:
	fF = m.G1
	if fF == 0 {
		bf = b3
		aw = H
		ax = ac
		z = ad
		goto t
	}
O:
	fG = m.G1
	if fG == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = b9
	aj = ce
	aV = ca
	ak = cb
	al = cc
	am = cd
	goto k
a:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = n
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 24
	m.StepsLeft = b
	return 0
l:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	d = cl
	goto m
n:
	aW = m.G0
	aX = aW - 16
	m.G0 = aX
	an = aW
	q = aX
	goto o
p:
	r = 0
	co = m.G1
	if co == 2 {
		goto Q
	}
	aZ = r
	a0 = r
	a1 = r
	ao = r
	I = r
R:
	cy = m.G1
	if cy == 2 {
		goto S
	}
	J = r
T:
	cF = m.G1
	if cF == 0 {
		goto U
	}
	w = aZ
	K = a0
	L = a1
V:
	cJ = m.G1
	if K != 0 {
		goto W
	}
	a3 = 1
X:
	if a3 != 0 {
		goto Y
	}
	N = w
Z:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	O = K
ab:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(J == 1) != 0 {
		goto ac
	}
	x = N
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	aq = O
	ar = I
af:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(J == 2) != 0 {
		goto ag
	}
	a9 = ao
ah:
	cW = m.G1
	if cW == 0 {
		goto ai
	}
aj:
	ba = x
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c7 = m.G1
	if c7 == 1 {
		h = an
		i = aj
		j = ak
		k = al
		l = am
		n = 0
		goto a
	}
	c = bb
	goto q
Q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aZ = ct
	a0 = cu
	a1 = cv
	ao = cx
	I = cw
	goto R
b:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = av
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ao
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	bb = 0
	goto d
S:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	J = cE
	goto T
U:
	cG = m.G0
	a2 = cG - 16
	m.G0 = a2
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cI = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	w = cH
	K = base.B2i32(cI == 0)
	L = a2
	goto V
W:
	a3 = cJ
	goto X
Y:
	cK = m.G1
	a4 = 0
	if base.B2i32(cK == a4)|base.B2i32(J == a4) != 0 {
		goto am
	}
	ap = w
an:
	cN = m.G1
	if cN == 0 {
		ba = ap
		goto ak
	}
	N = ap
	goto Z
am:
	m.StepsLeft = b - 1
	cL = Fn4463(m, w, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		as = w
		at = K
		au = I
		av = 0
		goto b
	}
	ap = cL
	goto an
aa:
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a5
	O = a5
	goto ab
ac:
	m.StepsLeft = b - 1
	cQ = Fn4462(m, O, N, 7, 24)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cR = m.G1
	if cR == a6 {
		as = N
		at = O
		au = I
		av = a6
		goto b
	}
	x = cQ
	goto ad
ae:
	a7 = x + 20
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = x + 12
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	aq = a7
	ar = a8
	goto af
ag:
	m.StepsLeft = b - 1
	cU = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		as = x
		at = aq
		au = ar
		av = 2
		goto b
	}
	a9 = cU
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9
	goto aj
al:
	m.G0 = L + 16
	bb = ba
	goto d
r:
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bc
	c9 = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	bd = c9 + 144
	*(*int32)(unsafe.Add(a, uint32(bd))) = 2
	be = bd
	goto s
u:
	A = bf
	goto v
w:
	m.StepsLeft = b - 1
	dc = Fn6534(m, -1, 0)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dd = m.G1
	if dd == bg {
		h = A
		i = aw
		j = ax
		k = c
		l = z
		n = bg
		goto a
	}
	f = dc
	goto x
y:
	B = ax
	goto z
A:
	bh = de
	goto B
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 2) != 0 {
		goto ao
	}
	D = B
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	aB = A
	E = z
ar:
	dW = m.G1
	if dW == 0 {
		goto as
	}
	X = aB
	aC = f
at:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 3) != 0 {
		goto au
	}
av:
	et = m.G1
	if et == 0 {
		goto aw
	}
	F = X
	aG = aC
ax:
	eu = m.G1
	if eu == 0 {
		goto ay
	}
	bG = aG
	bH = D
az:
	aI = F
	aJ = bG
	aK = bH
	aL = E
	goto D
ao:
	P = 0
	dh = m.G1
	if dh == 2 {
		goto aA
	}
	e = f
	s = 18074828
	C = P
	bi = P
aB:
	dq = m.G1
	if dq == 2 {
		goto aC
	}
	ay = P
aD:
	dx = m.G1
	if dx != 0 {
		goto aE
	}
	t = base.B2i32(e == 0)
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	bl = P
	R = C
	S = t
aH:
	dA = m.G1
	if dA == 0 {
		goto aI
	}
aJ:
	dB = m.G1
	bn = 0
	if base.B2i32(dB == bn)|base.B2i32(ay == bn) != 0 {
		goto aK
	}
aL:
	dD = m.G1
	if dD == 0 {
		goto aM
	}
aN:
	dE = m.G1
	if dE == 0 {
		goto aO
	}
	T = R
	U = S
c:
	dG = m.G1
	if dG == 0 {
		goto aP
	}
	aA = s
aQ:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ay == 1) != 0 {
		goto aR
	}
aS:
	dK = m.G1
	if dK == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dU = m.G1
	if dU == 1 {
		h = A
		i = f
		j = B
		k = c
		l = z
		n = 2
		goto a
	}
	D = bv
	goto ap
aA:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e = dm
	s = dn
	C = dp
	bi = do
	goto aB
f:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bu
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bs
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bv = 0
	goto e
aC:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ay = dw
	goto aD
aE:
	t = bi
	goto aF
aG:
	if t != 0 {
		T = C
		U = t
		goto c
	}
	if e&3 != 0 {
		T = C
		U = t
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if dz&31 != 12 {
		T = C
		U = t
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bk = bj & -2
	bl = bk
	R = bj
	S = bk
	goto aH
aI:
	az = bl
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == az {
		goto aN
	}
	bm = *(*int32)(unsafe.Add(a, uint32(az+52)))
	if bm != 0 {
		az = bm
		goto aU
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4019(m, S, s)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		br = s
		bs = R
		bt = S
		bu = 0
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bo = e + 20
	if R&1 != 0 {
		goto aV
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dF
aW:
	bv = bp
	goto e
aV:
	bp = bo
	goto aW
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = dH
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4020(m, e, aA)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dJ = m.G1
	if dJ == bq {
		br = aA
		bs = T
		bt = U
		bu = bq
		goto f
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = bw
	E = base.B2i32(bw != -1)
	goto ar
as:
	if E != 0 {
		F = aB
		aG = f
		goto ax
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+8)))
	*(*int32)(unsafe.Add(a, _consts[56])) = W
	dX = base.B2i32(W == 12)
	if W == 12 {
		goto O
	}
	X = W
	aC = dX
	goto at
au:
	bx = 0
	dZ = m.G1
	if dZ == 2 {
		goto aX
	}
	Y = X
	aD = bx
aY:
	d6 = m.G1
	if d6 == 2 {
		goto aZ
	}
	aE = bx
a0:
	ed = m.G1
	bz = 0
	if base.B2i32(ed == bz)|base.B2i32(aE == bz) != 0 {
		goto a1
	}
	aF = Y
a2:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
a4:
	ei = m.G1
	if ei == 0 {
		goto a5
	}
a6:
	es = m.G1
	if es == 1 {
		h = X
		i = aC
		j = D
		k = c
		l = E
		n = 3
		goto a
	}
	goto av
aX:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(by)))
	d5 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	Y = d4
	aD = d5
	goto aY
g:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bC
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bB
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto a6
aZ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	aE = ec
	goto a0
a1:
	m.StepsLeft = b - 1
	ee = Fn4092(m, Y, aD)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bB = Y
		bC = 0
		goto g
	}
	aF = ee
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4122(m, aF)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eh = m.G1
	if eh == bA {
		bB = aF
		bC = bA
		goto g
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bE
	ev = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	aH = ev + 144
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	bF = base.B2i32(F+1073741824 < 0)
	if F+1073741824 < 0 {
		Z = F
		aM = bF
		aN = aH
		aO = E
		goto F
	}
	bG = bF
	bH = aH
	goto az
G:
	aP = 0
	ey = m.G1
	if ey == 2 {
		goto a7
	}
	G = Z
	bJ = aP
	bK = aP
a8:
	eG = m.G1
	if eG == 2 {
		goto a9
	}
	bL = aP
ba:
	eN = m.G1
	if eN == 0 {
		goto bb
	}
	aa = bJ
	ab = bK
bc:
	eP = m.G1
	bN = 0
	if base.B2i32(eP == bN)|base.B2i32(bL == bN) != 0 {
		goto bd
	}
	g = aa
be:
	eS = m.G1
	if eS == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e3 = m.G1
	if e3 == 1 {
		h = Z
		i = aM
		j = aN
		k = c
		l = aO
		n = 4
		goto a
	}
	bS = bR
	goto H
a7:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	G = eD
	bJ = eE
	bK = eF
	goto a8
bg:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = G
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = ab
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bR = 0
	goto h
a9:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bL = eM
	goto ba
bb:
	bM = G >> 31
	eO = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = eO
	ab = bM ^ G - bM
	goto bc
bd:
	aR = 1
	m.StepsLeft = b - 1
	eQ = Fn3252(m, aa, aR, aR)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == aR {
		goto bg
	}
	g = eQ
	goto be
bf:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS&16384 != 0 {
		goto bh
	}
	eT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ab
	bP = aS
	bQ = 1
bi:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bQ
	if G < 0 {
		goto bj
	}
bk:
	bR = g
	goto h
bh:
	bO = aS&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	bP = bO
	bQ = ab
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(g))) = bP & -8193
	goto bk
I:
	bU = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bU
	e5 = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+144)))
	H = e6
	goto J
K:
	bV = 0
	e8 = m.G1
	if e8 == 2 {
		goto bl
	}
	af = H
	bX = bV
bm:
	ff = m.G1
	if ff == 2 {
		goto bn
	}
	bY = bV
bo:
	fm = m.G1
	if fm == 0 {
		goto bp
	}
	ah = bX
bq:
	fo = m.G1
	bZ = 0
	if base.B2i32(fo == bZ)|base.B2i32(bY == bZ) != 0 {
		goto br
	}
	b0 = af
bs:
	fr = m.G1
	if fr == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fB = m.G1
	if fB == 1 {
		h = ae
		i = H
		j = ac
		k = c
		l = ad
		n = 5
		goto a
	}
	ai = b2
	goto L
bl:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 8
	fc = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bW)))
	fe = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	af = fd
	bX = fe
	goto bm
bu:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = af
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ah
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	b2 = 0
	goto i
bn:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bY = fl
	goto bo
bp:
	fn = m.G0
	ag = fn - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	ah = ag
	goto bq
br:
	m.StepsLeft = b - 1
	fp = Fn3065(m, 2, ah)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bu
	}
	b0 = fp
	goto bs
bt:
	m.G0 = ah + 16
	b2 = b0
	goto i
M:
	m.StepsLeft = b - 1
	fD = Fn3077(m, c, ai)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		h = ai
		i = H
		j = ac
		k = c
		l = ad
		n = 6
		goto a
	}
	b3 = fD
	goto N
P:
	m.G0 = q + 16
	m.StepsLeft = b
	return c
}
func Fn6658(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aJ, aK, aL, aM, aN, r, aO, aP, aQ, aR, e, ac, ad, ae, aS int32
	var aT, aU, aV, aW, aX, aY, f, aZ, a0, d, a1, c, s, H, a2, af int32
	var a3, a4, I, a5, J, a6, a7, h, a8, a9, i, ba, t, bb, bc, bd int32
	var be, bf, j, bg, bh, bi, bj, bk, K, u, ag, L, ah, bl, bm, bn int32
	var bo, bp, bq, br, N, bs, ai, O, P, Q, bt, aj, bu, bv, g, bw int32
	var ak, bx, by, al, R, bz, am, bA, bB, an, ao, ap, bC, bD, bE, bF int32
	var bG, bH, k, bI, bJ, bK, aq, ar, bL, v, bM, as, bN, bO, bP, bQ int32
	var bR, S, bS, bT, bU, T, U, at, bV, bW, bX, bY, bZ, b0, b1, V int32
	var b2, b3, l, b4, w, x, b5, au, b6, b7, av, b8, y, b9, W, ca int32
	var cb, aw, cc, ax, ay, cd, ce, cf, cg, ch, ci, X, cj, ck, cl, az int32
	var cm, Y, cn, aA, z, co, A, cp, cq, cr, B, cs, aB, ct, cu, cv int32
	var cw, cx, Z, cy, cz, cA, C, D, aC, cB, cC, cD, cE, cF, cG, cH int32
	var aa, cI, E, cJ, cK, F, cL, aD, cM, cN, aE, cO, aF, cP, cQ, aG int32
	var aH, cR, cS, cT, cU, cV, cW, ab, cX, cY, cZ, c0, c1, aI, c2, n int32
	var o, p, c3, c4, c5, c6, c7, c8, G, c9, da, db int32
	var dc, dd int64
	_ = cM
	q = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	e = l0
	ac = q
	ad = q
	ae = q
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	f = q
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	c = ac
	s = ad
	H = ae
l:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(f == af) != 0 {
		goto m
	}
	I = s
n:
	a5 = m.G1
	if a5 != 0 {
		goto o
	}
	J = base.B2i32(I == 0)
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	h = J
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	i = e
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	v = h
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Y = v
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
z:
	aA = i
	z = Y
A:
	co = m.G1
	if co != 0 {
		goto B
	}
	A = c + 24
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	B = A
E:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	c1 = m.G1
	if c1 == 0 {
		goto H
	}
	aI = B
I:
	c2 = m.G1
	if c2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = aO
	ac = aP
	ad = aR
	ae = aQ
	goto h
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto j
k:
	a0 = m.G0
	d = a0 - 48
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a1
	dc = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	c = d
	s = d + 24
	H = d + 20
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn6660(m, e, 3717, s, H)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		n = e
		o = s
		p = 0
		goto a
	}
	I = a3
	goto n
o:
	J = I
	goto p
q:
	if J != 0 {
		aI = e
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = a7
	goto r
s:
	if h != 0 {
		aA = e
		z = h
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	a9 = *(*int32)(unsafe.Add(a, _consts[65]))
	i = a9
	goto t
u:
	t = 0
	bb = m.G1
	if bb == 2 {
		goto K
	}
	K = 16994341
	u = c
	ag = t
	L = t
	ah = t
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	N = t
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	P = ag
	Q = ah
P:
	bt = m.G1
	aj = 0
	if base.B2i32(bt == aj)|base.B2i32(N == aj) != 0 {
		goto Q
	}
	g = P
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	R = L
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(N == 1) != 0 {
		goto U
	}
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 1
	bL = m.G1
	if bL == ar {
		n = i
		o = h
		p = ar
		goto a
	}
	v = aq
	goto v
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = bg
	u = bk
	ag = bh
	L = bi
	ah = bj
	goto L
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	aq = 0
	goto b
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	N = br
	goto N
O:
	ai = m.G0
	O = ai - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = u
	P = ai
	Q = O
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		an = P
		ao = L
		ap = 0
		goto c
	}
	g = bu
	goto R
S:
	ak = g + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bx&32 != 0 {
		goto X
	}
	al = ak
Y:
	R = al
	goto T
X:
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = by
	goto Y
U:
	m.StepsLeft = b - 1
	Fn7445(m, g, R, K, u)
	a = m.M
	b = m.StepsLeft
	am = 1
	bA = m.G1
	if bA == am {
		an = g
		ao = R
		ap = am
		goto c
	}
	goto V
W:
	m.G0 = Q + 16
	aq = g
	goto b
w:
	as = 0
	bN = m.G1
	if bN == 2 {
		goto Z
	}
	T = i
	U = v
	at = as
aa:
	bV = m.G1
	if bV == 2 {
		goto ab
	}
	V = as
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	w = U
	x = at
ae:
	b5 = m.G1
	au = 0
	if base.B2i32(b5 == au)|base.B2i32(V == au) != 0 {
		goto af
	}
	av = w
ag:
	b8 = m.G1
	if b8 != 0 {
		goto ah
	}
	y = x + 8
ai:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(V == 1) != 0 {
		goto aj
	}
	aw = y
ak:
	cc = m.G1
	if cc == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = m.G1
	if cm == 1 {
		n = i
		o = v
		p = 2
		goto a
	}
	Y = az
	goto x
Z:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = bS
	U = bU
	at = bT
	goto aa
e:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = x
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	az = 0
	goto d
ab:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	V = b1
	goto ac
ad:
	b3 = m.G0
	l = b3 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	b4 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b4
	w = l + 8
	x = l
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn7606(m, w)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = w
		ay = 0
		goto e
	}
	av = b6
	goto ag
ah:
	y = av
	goto ai
aj:
	W = 1
	m.StepsLeft = b - 1
	ca = Fn6087(m, W, y, T)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == W {
		ax = y
		ay = W
		goto e
	}
	aw = ca
	goto ak
al:
	m.G0 = x + 16
	az = aw
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	goto z
B:
	A = aA
	goto C
D:
	m.StepsLeft = b - 1
	cq = Fn6661(m, A)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = A
		o = z
		p = 3
		goto a
	}
	B = cq
	goto E
F:
	aB = 0
	ct = m.G1
	if ct == 2 {
		goto am
	}
	C = z
	D = B
	aC = aB
an:
	cB = m.G1
	if cB == 2 {
		goto ao
	}
	aa = aB
ap:
	cI = m.G1
	if cI != 0 {
		goto aq
	}
	E = base.B2i32(D == 2)
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
	F = E
at:
	cL = m.G1
	aD = 0
	if base.B2i32(cL == aD)|base.B2i32(aa == aD) != 0 {
		goto au
	}
av:
	aE = F
aw:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
aA:
	c0 = m.G1
	if c0 == 1 {
		n = B
		o = z
		p = 4
		goto a
	}
	goto G
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	C = cy
	D = cz
	aC = cA
	goto an
f:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aH
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aG
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	goto aA
ao:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aa = cH
	goto ap
aq:
	E = aC
	goto ar
as:
	if E != 0 {
		aE = E
		goto aw
	}
	cK = *(*int32)(unsafe.Add(a, _consts[66]))
	F = cK
	goto at
au:
	m.StepsLeft = b - 1
	cM = Fn8500(m, C, F, D)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aG = F
		aH = 0
		goto f
	}
	goto av
ax:
	m.StepsLeft = b - 1
	Fn4122(m, C)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cP = m.G1
	if cP == aF {
		aG = aE
		aH = aF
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 20
	m.G0 = c + 48
	m.StepsLeft = b
	return aI
}
func Fn6795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a2, a3, a4, a5, a6, l, a7, a8, a9, ba, bb, bc, d, c, aw int32
	var ax, ay, n, bd, be, bf, bg, bh, bi, bj, o, bk, az, w, T, bl int32
	var aA, ag, bm, aB, ah, aC, x, U, bn, aD, ai, bo, aE, aF, p, e int32
	var h, bp, bq, aG, aH, aj, i, j, br, V, ak, al, bs, aI, bt, bu int32
	var y, bv, aJ, bw, z, bx, aK, aL, f, am, k, W, by, X, an, ao int32
	var bz, aM, bA, bB, aN, bC, aO, bD, g, aP, q, r, ap, aq, aQ, bE int32
	var bF, aR, ar, aS, aT, aU, bG, bH, aV, bI, bJ, bK, bL, Y, as, at int32
	var Z, au, bM, bN, bO, bP, bQ, bR, aW, bS, bT, aa, av, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, aX, b2, b3, aY, b4, b5, b6, b7, b8, b9, ca int32
	var aZ, cb, cc, cd, a0, ce, a1, A, B, C, s, D, E, cf, t, F int32
	var G, H, I, J, cg, ch, ci, ab, K, ac, ad, ae, af, cj, ck, cl int32
	var L, N, O, P, Q, R, S, cm, cn, co, cp, cq, cr, u, cs, ct int32
	var cu int32
	v = 0
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	d = l0
	c = l1
	aw = v
	ax = v
	ay = v
	n = v
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	o = v
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	p = aw
	e = ax
	h = ay
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	aj = p
	i = h
	j = n
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	al = aj
s:
	bs = m.G1
	aI = 0
	if base.B2i32(bs == aI)|base.B2i32(o == aI) != 0 {
		goto t
	}
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	y = al
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	f = d
	am = y
	k = i
	W = j
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	ao = am
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	aN = ao
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	Y = f
	as = c
	at = aN
	Z = k
	au = W
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 2) != 0 {
		goto H
	}
	a1 = e
I:
	A = Y
	B = as
	C = at
	s = a1
	D = Z
	E = au
b:
	cf = m.G1
	if cf == 0 {
		goto J
	}
	t = A
	F = B
	G = C
	H = s
	I = D
	J = E
e:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
	ab = t
	K = F
	ac = G
	ad = H
	ae = I
	af = J
f:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 4) != 0 {
		goto N
	}
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d = a7
	c = a8
	aw = a9
	ax = bc
	ay = ba
	n = bb
	goto k
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = S
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = P
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	m.StepsLeft = b
	return 0
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	o = bj
	goto m
n:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	w = d + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T == 0 {
		goto Q
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if bl&8220 != 0 {
		goto R
	}
	aB = T
S:
	ah = aB
T:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	x = c + 4
d:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		goto U
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bn&8220 != 0 {
		goto V
	}
	aE = U
W:
	aF = aE
X:
	p = ah
	e = 0
	h = base.B2i32(aF != ah)
	goto o
g:
	switch d {
	case 0:
		w = 18725124
		goto c
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	az = 18726620
ab:
	w = az
	goto c
Z:
	w = 18725120
	goto c
Y:
	w = 18725116
	goto c
aa:
	az = 18725052
	goto ab
Q:
	ah = 0
	goto T
R:
	aA = T
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if bm&8220 != 0 {
		aA = ag
		goto ac
	}
	aB = ag
	goto S
h:
	switch c {
	case 0:
		x = 18725124
		goto d
	default:
	case 2:
		goto ad
	case 6:
		goto ae
	}
	if c&1 != 0 {
		goto af
	}
	aC = 18726620
ag:
	x = aC
	goto d
ae:
	x = 18725120
	goto d
ad:
	x = 18725116
	goto d
af:
	aC = 18725052
	goto ag
U:
	aF = 0
	goto X
V:
	aD = U
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bo&8220 != 0 {
		aD = ai
		goto ah
	}
	aE = ai
	goto W
p:
	if h != 0 {
		A = d
		B = c
		C = p
		s = e
		D = h
		E = n
		goto b
	}
	if d == 0 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	if d&3 != 0 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 12 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	aj = aH
	i = aH
	j = aG
	goto q
r:
	V = aj
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 18076136 {
		y = V
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ak != 0 {
		V = ak
		goto ai
	}
	al = ak
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, i, 18076136)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		L = d
		N = c
		O = al
		P = e
		Q = i
		R = j
		S = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aJ = d + 20
	if j&1 == 0 {
		goto aj
	}
	z = aJ
ak:
	if c == 0 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	if c&3 != 0 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	f = z
	am = aL
	k = aL
	W = aK
	goto y
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	z = bw
	goto ak
z:
	X = am
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18076136 {
		aN = X
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if an != 0 {
		X = an
		goto al
	}
	ao = an
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, k, 18076136)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bA = m.G1
	if bA == aM {
		L = f
		N = c
		O = ao
		P = e
		Q = k
		R = W
		S = aM
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aO = c + 20
	if W&1 == 0 {
		goto am
	}
	g = aO
an:
	aP = 4
	q = f + aP
	r = g + aP
	ap = q
	aq = r
	aQ = 2496
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	aR = bE - bF
	if aR != 0 {
		aT = aR
		goto ap
	}
	ar = 1
	aS = aQ - ar
	if aS != 0 {
		ap = ap + ar
		aq = aq + ar
		aQ = aS
		goto ao
	}
	aT = 0
ap:
	if aT != 0 {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	aU = 2500
	bG = *(*int32)(unsafe.Add(a, uint32(g+aU)))
	bH = *(*int32)(unsafe.Add(a, uint32(f+aU)))
	if bG-r != bH-q {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	aV = 2504
	bI = *(*int32)(unsafe.Add(a, uint32(g+aV)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f+aV)))
	if bI != bJ {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = bL
	as = g
	at = q
	Z = bK
	au = r
	goto G
am:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = bD
	goto an
H:
	bN = m.G1
	if bN == 2 {
		goto aq
	}
	aa = Z
	av = Y
ar:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto as
	}
	aX = 0
at:
	if base.B2i32(bU == 0)|base.B2i32(aX == 0) != 0 {
		goto au
	}
	aY = aa
av:
	b4 = m.G1
	if b4 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ce = m.G1
	if ce == 1 {
		L = Y
		N = as
		O = at
		P = e
		Q = Z
		R = au
		S = 2
		goto a
	}
	a1 = a0
	goto I
aq:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aW)))
	bT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aa = bS
	av = bT
	goto ar
ax:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = av
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	a0 = 0
	goto i
as:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aX = b1
	goto at
au:
	m.StepsLeft = b - 1
	b2 = Fn3123(m, aa, av)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ax
	}
	aY = b2
	goto av
aw:
	a0 = aY
	goto i
J:
	m.StepsLeft = b
	return s
K:
	m.StepsLeft = b - 1
	Fn4020(m, t, 16916944)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		L = t
		N = F
		O = G
		P = H
		Q = I
		R = J
		S = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4020(m, K, 16916944)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		L = ab
		N = K
		O = ac
		P = ad
		Q = ae
		R = af
		S = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, k, q, K, S, g, h, T, U, V, W, aK, aL, aM, aN, aO int32
	var aP, aQ, l, aR, aS, X, c, Y, Z, i, aa, ab, aT, ac, aU, C int32
	var j, r, aV, ad, ae, aW, aX, D, aY, E, aZ, L, a0, a1, s, a2 int32
	var N, O, a3, a4, F, af, t, f, ag, ah, ai, a5, aj, ak, a6, a7 int32
	var G, H, n, a8, al, a9, ba, I, bb, bc, bd, J, u, be, am, bf int32
	var bg, v, bh, an, P, ao, ap, aq, ar, Q, as, at, bi, R, bj, bk int32
	var bl, au, o, bm, w, x, y, z, A, B, bn, bo, bp, bq, br, bs int32
	var e, bt, bu, bv int32
	p = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	k = l0
	q = l1
	K = l2
	S = l3
	g = l4
	h = l5
	T = p
	U = p
	V = p
	W = p
d:
	aK = m.G1
	if aK == 2 {
		goto e
	}
	l = p
f:
	aR = m.G1
	if aR == 0 {
		goto g
	}
	c = S
	Y = U
h:
	Z = T
	i = Y
	aa = V
	ab = W
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto j
	}
	C = Z
	j = aa
	r = ab
k:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(l == ad) != 0 {
		goto l
	}
	D = C
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	E = D
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	s = E
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	O = i
s:
	a3 = m.G1
	a4 = m.G1
	if a4 != 0 {
		goto t
	}
	F = base.B2i32(k <= 0)
u:
	if F != 0 {
		goto v
	}
	af = 1
w:
	if af != 0 {
		goto x
	}
	aq = k
	ar = q
	Q = F
	as = O
	at = j
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	R = aq
A:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	au = Q
C:
	o = au
a:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aA
	q = aJ
	K = aB
	S = aC
	g = aD
	h = aE
	T = aF
	U = aG
	V = aH
	W = aI
	goto d
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = r
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
	m.StepsLeft = b
	return 0
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	l = aQ
	goto f
g:
	aS = m.G0
	X = aS - 16
	m.G0 = X
	c = X
	Y = -208
	goto h
j:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	C = c + 8
	j = ac
	r = aU
	goto k
l:
	ae = 1
	m.StepsLeft = b - 1
	aW = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, C, ae, h)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ae {
		w = k
		x = q
		y = C
		z = i
		A = j
		B = 0
		goto b
	}
	D = aW
	goto m
n:
	if D != 0 {
		o = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	E = c + 8
	goto o
p:
	L = 1
	m.StepsLeft = b - 1
	a0 = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, E, L, h)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == L {
		w = k
		x = q
		y = E
		z = i
		A = j
		B = L
		goto b
	}
	s = a0
	goto q
r:
	if s != 0 {
		o = s
		goto a
	}
	N = i + 8
	if N != 0 {
		Z = s
		i = N
		aa = j
		ab = r
		goto i
	}
	O = N
	goto s
t:
	F = s
	goto u
v:
	af = a3
	goto w
x:
	t = k
	f = q
	ag = F
	ah = O
	ai = j
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto F
	}
	G = ag
	H = ah
	n = ai
G:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	I = G
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	J = I
	u = H
K:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
	v = J
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	ao = t
	ap = f
O:
	aq = ao
	ar = ap
	Q = v
	as = u
	at = n
	goto y
F:
	aj = 4
	ak = f + aj
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	G = a7
	H = ak
	n = c + aj
	goto G
H:
	al = 1
	m.StepsLeft = b - 1
	a9 = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, n, al, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == al {
		w = t
		x = f
		y = G
		z = H
		A = n
		B = 2
		goto b
	}
	I = a9
	goto I
J:
	if I != 0 {
		o = I
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	J = bd
	u = c + 4
	goto K
L:
	am = 1
	m.StepsLeft = b - 1
	bf = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, u, am, h)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == am {
		w = t
		x = f
		y = J
		z = u
		A = n
		B = 3
		goto b
	}
	v = bf
	goto M
N:
	if v != 0 {
		o = v
		goto a
	}
	an = f + 8
	P = t - 1
	if P != 0 {
		t = P
		f = an
		ag = v
		ah = u
		ai = n
		goto E
	}
	ao = P
	ap = an
	goto O
z:
	if K != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 493921239155
		R = c + 8
		goto A
	}
	o = 0
	goto a
B:
	m.StepsLeft = b - 1
	bk = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, 223, R, 2, h)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		w = R
		x = ar
		y = Q
		z = as
		A = at
		B = 4
		goto b
	}
	au = bk
	goto C
D:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
}
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aY, aZ, a0, a1, a2, j, a3, a4, a5, a6, a7, a8, a9, z, e int32
	var c, al, am, A, E, ba, bb, bc, bd, be, bf, bg, k, bh, bi, an int32
	var bj, B, h, bk, ao, bl, ap, bm, bn, P, bo, d, bp, F, n, bq int32
	var Q, aq, br, ar, R, as, bs, bt, C, S, bu, T, bv, bw, bx, by int32
	var bz, at, bA, bB, o, au, bC, bD, bE, bF, bG, bH, bI, U, bJ, av int32
	var G, aw, bK, H, bL, ax, bM, bN, V, bO, D, ay, bP, bQ, W, bR int32
	var bS, az, bT, aA, bU, aB, aC, aD, bV, bW, bX, bY, bZ, b0, aE, b1 int32
	var b2, b3, X, aF, b4, I, b5, aG, Y, Z, b6, aH, J, aa, ab, b7 int32
	var b8, aI, aJ, K, ac, f, g, i, b9, aK, ad, ae, ca, L, cb, aL int32
	var cc, cd, aM, ce, aN, aO, cf, aP, aQ, p, q, cg, ch, ci, N, cj int32
	var ck, cl, aR, af, aS, aT, aU, aV, aW, cm, O, ag, ah, ai, aj, ak int32
	var cn, aX, co, cp, r, s, t, u, v, w, x, cq, cr, cs, ct, cu int32
	var cv, l, cw, cx, cy int32
	y = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	z = l0
	e = l1
	c = l2
	al = y
	am = y
	A = y
	E = y
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	k = y
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	B = al
	h = am
l:
	bk = m.G1
	if B != 0 {
		goto m
	}
	ao = 1
n:
	if ao != 0 {
		goto o
	}
	d = z
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	F = B
	n = E
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	C = F
	S = A
t:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	I = S
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	Y = C
	Z = I
x:
	b6 = m.G1
	if b6 == 0 {
		goto y
	}
	J = d
	aa = Y
	ab = Z
c:
	b7 = m.G1
	if b7 != 0 {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = base.B2i32(J == 1)
	aJ = b8
A:
	K = J
	ac = e
	f = ab
	g = aI
	i = aJ
d:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	ad = K
	ae = ac
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	L = ad
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	aM = L
G:
	ce = m.G1
	if ce != 0 {
		goto H
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aN == 10 {
		goto I
	}
	aO = aN
J:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = aO
	aQ = cf
K:
	p = aP
	q = aQ
L:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	N = c
N:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
	aR = q
P:
	af = aR
	aS = p
	aT = N
	aU = i
	aV = f
	aW = g
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	O = af
	ag = aS
	ah = aT
	ai = aU
	aj = aV
	ak = aW
e:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 5) != 0 {
		goto S
	}
T:
	cp = m.G1
	if cp == 0 {
		goto U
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
	j = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = a3
	e = a9
	c = a4
	al = a5
	am = a6
	A = a7
	E = a8
	goto h
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = x
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 28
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
	an = bi - 16
	m.G0 = an
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	B = base.B2i32(bj == c)
	h = an
	goto l
m:
	ao = bk
	goto n
o:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(k == ap) != 0 {
		goto V
	}
	P = z
W:
	bo = m.G1
	if bo == 0 {
		af = P
		aS = e
		aT = c
		aU = B
		aV = A
		aW = E
		goto Q
	}
	d = P
	goto p
V:
	m.StepsLeft = b - 1
	bm = Fn6085(m, z, e, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		r = z
		s = e
		t = c
		u = B
		v = A
		w = E
		x = 0
		goto a
	}
	P = bm
	goto W
q:
	F = base.B2i32(d <= 0)
	n = 1
	goto r
s:
	if F != 0 {
		Y = F
		Z = A
		goto x
	}
	Q = 2
	aq = *(*int32)(unsafe.Add(a, uint32(d<<(uint(Q)%32)+e-4)))
	br = m.G0
	ar = 16
	R = br - ar
	m.G0 = R
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = as
	bs = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bt = Fn8587(m, bs)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ar
	if bt == 0 {
		J = d
		aa = aq
		ab = Q
		goto c
	}
	C = aq
	S = Q
	goto t
u:
	T = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	o = C
	au = T
Y:
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	U = T
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	G = au
	aw = T
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	H = G
ae:
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(U == ax) != 0 {
		goto af
	}
	V = o
ag:
	bO = m.G1
	if bO == 0 {
		goto ah
	}
	D = V
	ay = H
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	W = ay
ak:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(U == 1) != 0 {
		goto al
	}
	aA = D
am:
	bU = m.G1
	if bU == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aF = 1
	b4 = m.G1
	if b4 == aF {
		r = d
		s = e
		t = c
		u = C
		v = S
		w = n
		x = aF
		goto a
	}
	I = X
	goto v
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	bB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	o = bA
	au = bB
	goto Y
f:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aD
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	X = 0
	goto b
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	U = bI
	goto aa
ab:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	G = av
	aw = av & 32768
	goto ac
ad:
	if aw != 0 {
		D = o
		ay = G
		goto ai
	}
	H = int32(uint32(G)>>16) & 15
	goto ae
af:
	m.StepsLeft = b - 1
	bM = Fn4745(m, o, H)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aB = o
		aC = H
		aD = 0
		goto f
	}
	V = bM
	goto ag
ah:
	X = V
	goto b
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(D+28)))
	W = bQ
	goto ak
al:
	m.StepsLeft = b - 1
	bS = Fn4745(m, D, W)
	a = m.M
	b = m.StepsLeft
	az = 1
	bT = m.G1
	if bT == az {
		aB = D
		aC = W
		aD = az
		goto f
	}
	aA = bS
	goto am
an:
	X = aA
	goto b
w:
	aG = d - 1
	if aG != 0 {
		J = aG
		aa = C
		ab = I
		goto c
	}
	K = 0
	ac = e
	f = I
	g = n
	i = 10
	goto d
y:
	aH = base.B2i32(d < 0)
	if d < 0 {
		O = d
		ag = aH
		ah = c
		ai = Y
		aj = Z
		ak = n
		goto e
	}
	K = 0
	ac = aH
	f = 2
	g = n
	i = 10
	goto d
z:
	aI = n
	aJ = aa
	goto A
B:
	aK = base.B2i32(g == 0)
	if g == 0 {
		O = K
		ag = aK
		ah = c
		ai = i
		aj = f
		ak = g
		goto e
	}
	ad = base.B2i32(f != 2)
	ae = aK
	goto C
D:
	if ad != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 13335873457953
		L = h + 8
		goto E
	}
	p = 1
	q = 10
	goto L
F:
	aL = 2
	m.StepsLeft = b - 1
	cc = Fn3477(m, f, L, aL, h)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		r = L
		s = ae
		t = c
		u = i
		v = f
		w = g
		x = aL
		goto a
	}
	aM = cc
	goto G
H:
	aP = ae
	aQ = aM
	goto K
I:
	aO = 1
	goto J
M:
	m.StepsLeft = b - 1
	ch = Fn7593(m, c, q, p)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		r = q
		s = p
		t = c
		u = i
		v = f
		w = g
		x = 3
		goto a
	}
	N = ch
	goto N
O:
	m.StepsLeft = b - 1
	ck = Fn7595(m, N, i, q, p)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		r = q
		s = p
		t = N
		u = i
		v = f
		w = g
		x = 4
		goto a
	}
	aR = ck
	goto P
R:
	m.G0 = h + 16
	m.StepsLeft = b
	return af
S:
	aX = 1
	m.StepsLeft = b - 1
	Fn8601(m, O, 0, aX)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == aX {
		r = O
		s = ag
		t = ah
		u = ai
		v = aj
		w = ak
		x = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7715(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a8, a9, ba, bb, bc, v, bd, be, bf, bg, h, al, am, w, bh int32
	var bi, bj, bk, bl, bm, bn, x, bo, an, bp, R, c, bq, ao, i, br int32
	var bs, bt, bu, bv, j, bw, bx, by, bz, bA, y, ap, aq, ar, as, bB int32
	var bC, bD, bE, bF, bG, bH, z, bI, bJ, at, au, av, S, bK, bL, k int32
	var l, n, A, bM, aw, B, bN, ax, bO, bP, o, bQ, ay, e, az, bR int32
	var aA, C, bS, bT, aB, bU, f, bV, T, bW, aC, bX, bY, U, bZ, b0 int32
	var aD, b1, V, W, X, Y, b2, b3, b4, b5, b6, b7, p, b8, b9, ca int32
	var aE, cb, D, cc, cd, aF, ce, d, cf, cg, Z, ch, ci, cj, ck, cl int32
	var cm, aG, cn, co, q, r, cp, cq, cr, cs, ct, cu, cv, aa, cw, aH int32
	var cx, aI, aJ, cy, cz, aK, cA, ab, cB, cC, ac, cD, cE, aL, cF, cG int32
	var aM, aN, aO, cH, cI, cJ, cK, cL, cM, aP, cN, cO, cP, cQ, cR, aQ int32
	var aR, cS, s, aS, cT, cU, t, aT, aU, E, F, aV, aW, aX, G, ad int32
	var H, I, ae, g, aY, J, aZ, cV, cW, a0, a1, a2, K, a3, af, ag int32
	var L, N, cX, O, cY, a4, cZ, c0, a5, c1, c2, a6, c3, c4, ah, a7 int32
	var ai, aj, ak, c5, c6, c7, c8, c9, da, P, db, dc, dd int32
	var de, df, dg, dh, Q, di int64
	_ = cE
	u = 0
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	h = l0
	al = u
	am = u
	w = u
h:
	bh = m.G1
	if bh == 2 {
		goto i
	}
	x = u
j:
	bo = m.G1
	if bo == 0 {
		goto k
	}
	R = al
	c = am
l:
	bq = m.G1
	ao = 0
	if base.B2i32(bq == ao)|base.B2i32(x == ao) != 0 {
		goto m
	}
	D = R
n:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(x == 1) != 0 {
		goto o
	}
	d = w
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	Z = D
r:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 2) != 0 {
		goto s
	}
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = bd
	al = bg
	am = be
	w = bf
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ak
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(P))) = h
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aj
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	m.StepsLeft = b
	return 0
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	x = bn
	goto j
k:
	an = h + 12
	bp = *(*int32)(unsafe.Add(a, uint32(an)))
	R = an
	c = bp
	goto l
m:
	i = 0
	br = m.G1
	if br == 2 {
		goto v
	}
	y = c
	ap = i
	aq = i
	ar = i
	as = i
w:
	bB = m.G1
	if bB == 2 {
		goto x
	}
	z = i
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	k = ap
	l = aq
	n = ar
	A = as
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	B = y
C:
	bN = m.G1
	ax = 0
	if base.B2i32(bN == ax)|base.B2i32(z == ax) != 0 {
		goto D
	}
	o = k
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	e = B
	az = o
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	C = az
I:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(z == 1) != 0 {
		goto J
	}
	f = C
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	T = l
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	U = e
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
Q:
	aD = f
R:
	b1 = m.G1
	if b1 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		ai = R
		aj = w
		ak = 0
		goto a
	}
	D = aE
	goto n
v:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	by = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = bw
	ap = bA
	aq = bx
	ar = by
	as = bz
	goto w
b:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = Y
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	aE = 0
	goto d
x:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	z = bH
	goto y
z:
	bJ = m.G0
	at = bJ - 16
	m.G0 = at
	au = y + 17
	av = 24
	if uint32(av) < uint32(au) {
		goto T
	}
	S = av
U:
	m.StepsLeft = b - 1
	bK = Fn4579(m, S)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	k = base.B2i32(bK == 0)
	l = S
	n = at
	A = bL
	goto A
T:
	S = au
	goto U
B:
	if k != 0 {
		e = y
		az = k
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	B = aw
	goto C
D:
	m.StepsLeft = b - 1
	bO = Fn4462(m, B, A, 5, l)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		V = B
		W = k
		X = l
		Y = 0
		goto b
	}
	o = bO
	goto E
F:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(o+16))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(o+12))) = ay
	aD = o
	goto R
H:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aA
	C = aA
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn4462(m, C, A, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		V = e
		W = C
		X = l
		Y = aB
		goto b
	}
	f = bT
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	T = f + 16
	goto M
N:
	aC = 1
	m.StepsLeft = b - 1
	bX = Fn4617(m, e, aC)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == aC {
		V = e
		W = f
		X = T
		Y = 2
		goto b
	}
	U = bX
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(b0)
	goto Q
S:
	m.G0 = n + 16
	aE = aD
	goto d
o:
	m.StepsLeft = b - 1
	cd = Fn7528(m, D, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ce = m.G1
	if ce == aF {
		ai = D
		aj = w
		ak = aF
		goto a
	}
	d = cd
	goto p
q:
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = cg
	goto r
s:
	ci = m.G1
	if ci == 2 {
		goto V
	}
	q = d
	r = Z
W:
	cp = m.G1
	if cp == 2 {
		goto X
	}
	aa = 0
Y:
	cw = m.G1
	if r != 0 {
		goto Z
	}
	aH = 1
aa:
	if aH != 0 {
		goto ab
	}
	ab = q
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	ac = r
ae:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(aa == 1) != 0 {
		goto af
	}
ag:
	cG = m.G1
	if cG == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cQ = m.G1
	if cQ == 1 {
		ai = Z
		aj = d
		ak = 2
		goto a
	}
	goto t
V:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aG)))
	co = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	q = cn
	r = co
	goto W
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aO
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	goto c
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aa = cv
	goto Y
Z:
	aH = cw
	goto aa
ab:
	cx = m.G1
	aI = 0
	if base.B2i32(cx == aI)|base.B2i32(aa == aI) != 0 {
		goto ah
	}
	aK = q
ai:
	cA = m.G1
	if cA == 0 {
		goto c
	}
	ab = aK
	goto ac
ah:
	aJ = 0
	m.StepsLeft = b - 1
	cy = Fn3597(m, q, aJ)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aM = q
		aN = r
		aO = aJ
		goto e
	}
	aK = cy
	goto ai
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(r+68)))
	ac = cC & 16777215
	goto ae
af:
	m.StepsLeft = b - 1
	cE = Fn3597(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cF = m.G1
	if cF == aL {
		aM = ab
		aN = ac
		aO = aL
		goto e
	}
	goto ag
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ & -3145729
	aR = d + 16
	if aQ&8192 != 0 {
		goto aj
	}
	s = aR
ak:
	aS = h + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cT&32 != 0 {
		goto al
	}
	t = aS
am:
	aT = c & -8
	aU = 0
	if 32 <= c {
		goto an
	}
	H = aU
ao:
	if H < aT {
		goto ap
	}
	g = H
aq:
	if c <= g {
		goto f
	}
	aY = (c - g) & 3
	if aY != 0 {
		goto ar
	}
	K = g
as:
	if 4294967292 < uint32(g-c) {
		goto f
	}
	a3 = c
	af = t
	ag = s
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K + ag
	N = K + af
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = -1
	cY = cX ^ O
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cY)
	a4 = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(N+a4))))
	c0 = cZ ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+a4))) = uint8(c0)
	a5 = 2
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(N+a5))))
	c2 = c1 ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+a5))) = uint8(c2)
	a6 = 3
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(N+a6))))
	c4 = c3 ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+a6))) = uint8(c4)
	ah = 4
	a7 = a3 - ah
	if a7 != K {
		a3 = a7
		af = af + ah
		ag = ag + ah
		goto at
	}
f:
	m.StepsLeft = b
	return d
aj:
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	s = cS
	goto ak
al:
	cU = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = cU
	goto am
an:
	E = aU
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E + t
	aV = 8
	de = *(*int64)(unsafe.Add(a, uint32(F+aV)))
	aW = 16
	df = *(*int64)(unsafe.Add(a, uint32(F+aW)))
	aX = 24
	dg = *(*int64)(unsafe.Add(a, uint32(F+aX)))
	G = E + s
	dh = *(*int64)(unsafe.Add(a, uint32(F)))
	Q = -1
	*(*int64)(unsafe.Add(a, uint32(G))) = dh ^ Q
	*(*int64)(unsafe.Add(a, uint32(G+aX))) = dg ^ Q
	*(*int64)(unsafe.Add(a, uint32(G+aW))) = df ^ Q
	*(*int64)(unsafe.Add(a, uint32(G+aV))) = de ^ Q
	ad = E + 32
	if ad < c&-32 {
		E = ad
		goto au
	}
	H = ad
	goto ao
ap:
	I = H
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int64)(unsafe.Add(a, uint32(I+t)))
	*(*int64)(unsafe.Add(a, uint32(I+s))) = di ^ -1
	ae = I + 8
	if ae < aT {
		I = ae
		goto av
	}
	g = ae
	goto aq
ar:
	J = g
	aZ = aY
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(J+t))))
	cW = cV ^ -1
	*(*uint8)(unsafe.Add(a, uint32(J+s))) = uint8(cW)
	a0 = 1
	a1 = J + a0
	a2 = aZ - a0
	if a2 != 0 {
		J = a1
		aZ = a2
		goto aw
	}
	K = a1
	goto as
}
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ao, ap, aq, ar, as, n, at, au, av, aw, ax, ay, s, j, o int32
	var S, T, k, az, aA, aB, aC, aD, aE, aF, c, aG, aH, U, t, d int32
	var aI, V, u, A, aJ, aK, W, aL, aM, X, v, aN, Y, w, x, aO int32
	var aP, aQ, Z, aR, aa, B, aS, ab, aT, aU, J, aV, C, K, L, aW int32
	var ac, aX, aY, ad, N, O, aZ, ae, l, P, a0, af, ag, D, p, q int32
	var a1, a2, a3, y, a4, a5, a6, E, F, a7, ah, a8, a9, Q, ba, G int32
	var R, bb, bc, bd, ai, aj, ak, al, H, be, am, bf, bg, an, I, bh int32
	var e, f, g, h, i, bi, bj, bk, bl, bm, bn, r, bo, bp, bq int32
	z = 0
	ao = m.G1
	if ao == 2 {
		goto c
	}
	s = l0
	j = l1
	o = l2
	S = z
	T = z
	k = z
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	c = z
f:
	aG = m.G1
	if aG == 0 {
		goto g
	}
	t = S
	d = T
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	u = s
	A = t
j:
	aJ = m.G1
	if aJ|A == 0 {
		v = u >> 1
		goto k
	}
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(c == W) != 0 {
		goto l
	}
	X = u
m:
	v = X
k:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	w = j
	x = A
o:
	aO = m.G1
	if aO|x == 0 {
		B = w >> 1
		goto p
	}
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(c == 1) != 0 {
		goto q
	}
	aa = w
r:
	B = aa
p:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(c == 2) != 0 {
		goto s
	}
	J = B
t:
	aV = m.G1
	if aV == 0 {
		I = J
		goto b
	}
	C = v
	K = J
	L = x
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(c == 3) != 0 {
		goto v
	}
w:
	aY = m.G1
	if aY == 0 {
		goto x
	}
	ad = C
	N = K
	O = L
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	l = ad
	P = N
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	D = P
	p = O
	q = k
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(c == 4) != 0 {
		goto D
	}
	y = D
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	E = l
	F = y
G:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(c == 5) != 0 {
		goto H
	}
	Q = F
I:
	ba = m.G1
	if ba == 0 {
		I = Q
		goto b
	}
	G = E
	R = Q
J:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(c == 6) != 0 {
		goto K
	}
	ai = R
L:
	aj = G
	ak = p
	al = q
	H = ai
M:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(c == 7) != 0 {
		goto N
	}
	an = H
O:
	I = an
b:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s = at
	j = ay
	o = au
	S = av
	T = aw
	k = ax
	goto d
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = i
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
	m.StepsLeft = b
	return 0
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	c = aF
	goto f
g:
	aH = m.G0
	U = aH - 16
	m.G0 = U
	t = s - 1
	d = U
	goto h
i:
	switch t {
	case 0:
		ad = s
		N = j
		O = t
		goto y
	case 1:
	default:
		C = s
		K = j
		L = t
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	u = V
	A = base.B2i32(V&1 == 0)
	goto j
l:
	m.StepsLeft = b - 1
	aL = Fn5901(m, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		e = u
		f = j
		g = A
		h = k
		i = 0
		goto a
	}
	X = aL
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = Y
	x = base.B2i32(Y&1 == 0)
	goto o
q:
	m.StepsLeft = b - 1
	aQ = Fn5901(m, w)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aR = m.G1
	if aR == Z {
		e = v
		f = w
		g = x
		h = k
		i = Z
		goto a
	}
	aa = aQ
	goto r
s:
	ab = 1
	m.StepsLeft = b - 1
	aT = Fn7656(m, o, v, B, ab)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == ab {
		e = v
		f = B
		g = x
		h = k
		i = 2
		goto a
	}
	J = aT
	goto t
v:
	ac = 1
	m.StepsLeft = b - 1
	Fn8601(m, C, ac, 2)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ac {
		e = C
		f = K
		g = L
		h = k
		i = 3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	l = ae
	P = base.B2i32(ae&1 == 0)
	goto A
B:
	if P == 0 {
		aj = l
		ak = O
		al = k
		H = l >> 1
		goto M
	}
	af = 12
	ag = *(*int32)(unsafe.Add(a, uint32(o+af)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	D = ag
	p = d + af
	q = d + 8
	goto C
D:
	m.StepsLeft = b - 1
	a2 = Fn6819(m, l, p, q, D, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		e = l
		f = D
		g = p
		h = q
		i = 4
		goto a
	}
	y = a2
	goto E
F:
	switch y {
	case 0:
		G = l
		R = y
		goto J
	default:
	case 2:
		I = y
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = a6
	F = a5
	goto G
H:
	ah = 1
	m.StepsLeft = b - 1
	a8 = Fn7656(m, o, E, F, ah)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == ah {
		e = E
		f = F
		g = p
		h = q
		i = 5
		goto a
	}
	Q = a8
	goto I
K:
	m.StepsLeft = b - 1
	bc = Fn5901(m, G)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		e = G
		f = R
		g = p
		h = q
		i = 6
		goto a
	}
	ai = bc
	goto L
N:
	am = 1
	m.StepsLeft = b - 1
	bf = Fn7656(m, o, H, am, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == am {
		e = aj
		f = H
		g = ak
		h = al
		i = 7
		goto a
	}
	an = bf
	goto O
P:
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, am, an, ao, ap, aq, o, ar, as, at, au, av, aw, v, w, c int32
	var K, T, q, ax, ay, az, aA, aB, aC, aD, e, aE, aF, U, f, aG int32
	var V, aH, aI, d, aJ, aK, W, X, x, y, aL, Y, aM, aN, Z, aO int32
	var aa, z, aP, ab, ac, aQ, aR, A, aS, B, C, aT, ad, D, h, aU int32
	var ae, aV, aW, E, af, aX, r, L, aY, aZ, a0, N, a1, g, ag, a2 int32
	var F, a3, a4, a5, G, H, a6, a7, a8, s, a9, t, ba, bb, bc, ah int32
	var O, bd, I, be, bf, bg, ai, P, J, Q, bh, R, aj, ak, al, bi int32
	var bj, bk, S, bl, bm, bn, i, j, k, l, n, bo, bp, bq, br, bs int32
	var bt, p, bu, bv, bw int32
	u = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	v = l0
	w = l1
	c = l2
	K = u
	T = u
	q = u
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	e = u
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	f = T
i:
	aG = m.G1
	V = 0
	if base.B2i32(aG == V)|base.B2i32(e == V) != 0 {
		goto j
	}
	d = K
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = v
	y = w
m:
	aL = m.G1
	if x != 0 {
		goto n
	}
	Y = 1
o:
	if Y != 0 {
		goto p
	}
	z = y
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	B = x
	C = z
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	D = C
	h = q
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	r = B
	L = D
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	N = L
y:
	a1 = m.G1
	if a1 == 0 {
		P = r
		J = N
		Q = d
		goto b
	}
	g = r
	ag = N
z:
	a2 = m.G1
	if a2 != 0 {
		goto A
	}
	F = base.B2i32(uint32(d) < 4194304)
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	G = F
	H = d
D:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	s = G
F:
	a9 = m.G1
	if a9 != 0 {
		goto G
	}
	t = f + 12
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bc = m.G1
	if bc == 0 {
		P = g
		J = s
		Q = t
		goto b
	}
	ah = s
	O = t
K:
	bd = m.G1
	if bd != 0 {
		goto L
	}
	I = f + 12
M:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	ai = I
O:
	P = g
	J = ai
	Q = O
b:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	R = P
	aj = J
	ak = Q
	al = h
Q:
	bi = m.G1
	if bi == 0 {
		goto R
	}
	S = R
S:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = ar
	w = aw
	c = as
	K = at
	T = au
	q = av
	goto e
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = n
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	e = aD
	goto g
h:
	aF = m.G0
	U = aF - 16
	m.G0 = U
	f = U
	goto i
j:
	m.StepsLeft = b - 1
	aH = Fn7830(m, v, w, 24576)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = v
		j = w
		k = K
		l = q
		n = 0
		goto a
	}
	d = aH
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	W = 127
	X = int32(uint32(aK)>>22) & W
	x = base.B2i32(X != W)
	y = X
	goto m
n:
	Y = aL
	goto o
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	aa = y
X:
	z = aa
	goto q
W:
	m.StepsLeft = b - 1
	aN = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aO = m.G1
	if aO == Z {
		i = x
		j = y
		k = d
		l = q
		n = Z
		goto a
	}
	aa = aN
	goto X
r:
	ab = 0
	if z < ab {
		A = ab
		goto c
	}
	ac = z & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if aQ <= ac {
		A = 0
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[13])))
	A = aR
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+71))))
	B = A
	C = aS & 1
	goto s
t:
	if C != 0 {
		R = B
		aj = C
		ak = d
		al = q
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = base.B2i32(ad == 0)
	h = ad
	goto u
v:
	if D == 0 {
		goto Y
	}
	af = D
Z:
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	r = aX
	L = af
	goto w
Y:
	ae = c + 16
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aV&32 != 0 {
		goto aa
	}
	E = ae
ab:
	if E != 0 {
		g = B
		ag = E
		goto z
	}
	af = E
	goto Z
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = aW
	goto ab
x:
	m.StepsLeft = b - 1
	aZ = Fn7557(m, r, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		i = r
		j = L
		k = d
		l = h
		n = 2
		goto a
	}
	N = aZ
	goto y
A:
	F = ag
	goto B
C:
	if F != 0 {
		ah = F
		O = d
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	G = a5
	H = a4
	goto D
E:
	m.StepsLeft = b - 1
	a7 = Fn7527(m, G, 0, h, H)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = g
		j = G
		k = H
		l = h
		n = 3
		goto a
	}
	s = a7
	goto F
G:
	t = H
	goto H
I:
	m.StepsLeft = b - 1
	Fn7831(m, c, s, t, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		i = g
		j = s
		k = t
		l = h
		n = 4
		goto a
	}
	goto J
L:
	I = ah
	goto M
N:
	m.StepsLeft = b - 1
	bf = Fn7832(m, c, I, g)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = g
		j = I
		k = O
		l = h
		n = 5
		goto a
	}
	ai = bf
	goto O
P:
	m.G0 = f + 16
	m.StepsLeft = b
	return J
R:
	bj = *(*int32)(unsafe.Add(a, uint32(R+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[69]))
	S = bk
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16816346, f)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		i = S
		j = aj
		k = ak
		l = al
		n = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7837(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bv, bw, bx, by, bz, A, bA, bB, bC, bD, c, aF, g, B, bE int32
	var bF, bG, bH, bI, bJ, bK, h, bL, C, bM, aG, bN, D, ad, ae, bO int32
	var aH, af, bP, bQ, bR, bS, bT, p, bU, bV, bW, bX, bY, bZ, E, F int32
	var ag, G, ah, aI, b0, t, b1, b2, b3, b4, b5, b6, b7, ai, b8, aJ int32
	var aj, b9, ca, e, cb, cc, aK, u, cd, ak, al, aL, ce, am, aM, cf int32
	var aN, cg, ch, aO, aP, aQ, aR, ci, cj, ck, cl, cm, cn, q, co, cp int32
	var cq, aS, cr, v, cs, ct, aT, aU, aV, H, I, cu, an, cv, cw, cx int32
	var cy, cz, r, cA, cB, cC, cD, cE, cF, J, K, ao, L, ap, aW, cG int32
	var w, cH, cI, cJ, cK, cL, cM, cN, aq, cO, aX, ar, cP, cQ, f, cR int32
	var cS, aY, x, cT, as, at, aZ, cU, au, a0, cV, a1, cW, cX, a2, a3 int32
	var a4, a5, cY, cZ, c0, c1, c2, c3, s, c4, c5, c6, a6, a7, c7, y int32
	var c8, a8, a9, d, i, c9, N, da, ba, O, P, db, bb, bc, Q, R int32
	var dc, bd, dd, de, df, be, S, dg, bf, bg, bh, dh, di, av, dj, dk int32
	var dl, bi, T, U, V, dm, dn, do, aw, dp, dq, W, ax, ay, dr, bj int32
	var bk, bl, bm, bn, ds, bo, az, bp, bq, br, dt, aA, z, X, Y, du int32
	var dv, dw, Z, dx, dy, dz, dA, dB, dC, dD, dE, aB, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, bs, dN, dO, dP, dQ, dR, dS, dT, bt, dU, dV, dW int32
	var dX, dY, dZ, d0, aa, aC, aD, aE, d1, bu, d2, d3, j, k, l, n int32
	var o, d4, d5, d6, d7, d8, d9, ab, ea, eb, ec int32
	ac = 0
	bv = m.G1
	if bv == 2 {
		goto n
	}
	c = l0
	aF = ac
	g = 1
	B = ac
o:
	bE = m.G1
	if bE == 2 {
		goto p
	}
	h = ac
q:
	bL = m.G1
	if bL != 0 {
		goto r
	}
	C = base.B2i32(c == 0)
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	ad = C
	ae = B
u:
	bO = m.G1
	aH = 0
	if base.B2i32(bO == aH)|base.B2i32(h == aH) != 0 {
		goto v
	}
	v = ad
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	H = v
	I = ae
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	y = H
z:
	c8 = m.G1
	if c8 == 0 {
		goto A
	}
	a9 = I
B:
	d = y
	i = a9
b:
	c9 = m.G1
	if c9 != 0 {
		goto C
	}
	N = base.B2i32(g == 0)
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	O = N
	P = g
F:
	db = m.G1
	if db == 0 {
		goto G
	}
	Q = O
	R = P
H:
	dc = m.G1
	if Q != 0 {
		goto I
	}
	bd = 1
J:
	if bd != 0 {
		goto K
	}
	S = R
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	T = Q
	U = S
	V = i
N:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	aw = T
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
R:
	W = aw
	ax = U
	ay = V
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
	bk = W
U:
	bl = bk
	bm = ax
	bn = ay
V:
	ds = m.G1
	if ds != 0 {
		goto W
	}
	bo = d
X:
	az = bo
	bp = d
	bq = bm
	br = bn
Y:
	dt = m.G1
	if dt == 0 {
		goto Z
	}
	aA = az
	z = bp
	X = bq
	Y = br
aa:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	Z = aA
ac:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
ae:
	d0 = m.G1
	if d0 == 0 {
		goto af
	}
	aa = Z
	aC = z
	aD = X
	aE = Y
d:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
ah:
	d3 = m.G1
	if d3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = bA
	aF = bD
	g = bC
	B = bB
	goto o
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = o
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = n
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	m.StepsLeft = b
	return 0
p:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto q
r:
	C = aF
	goto s
t:
	if C != 0 {
		H = C
		I = B
		goto c
	}
	aG = c & 3
	if aG != 0 {
		H = aG
		I = B
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	D = bN&31 - 5
	switch D {
	case 0:
		d = c
		i = D
		goto b
	case 1:
		az = c
		bp = c
		bq = g
		br = D
		goto Y
	default:
	}
	ad = c
	ae = D
	goto u
v:
	af = 0
	bP = m.G1
	if bP == 2 {
		goto aj
	}
	E = c
	F = 5
	ag = 16860765
	G = 3377
	ah = af
	aI = af
ak:
	b0 = m.G1
	if b0 != 0 {
		goto al
	}
	t = 2
am:
	b1 = m.G1
	if b1 == 2 {
		goto an
	}
	ai = af
ao:
	b8 = m.G1
	aJ = 0
	if base.B2i32(b8 == aJ)|base.B2i32(ai == aJ) != 0 {
		goto ap
	}
	e = ah
aq:
	cb = m.G1
	if cb == 0 {
		goto ar
	}
	am = F
	aM = t
as:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(ai == 1) != 0 {
		goto at
	}
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cr = m.G1
	if cr == 1 {
		j = c
		k = ad
		l = g
		n = ae
		o = 0
		goto a
	}
	v = aS
	goto w
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aR
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aP
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	aS = 0
	goto e
aj:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	E = bU
	F = bV
	ag = bW
	G = bX
	ah = bY
	aI = bZ
	goto ak
al:
	t = aI
	goto am
an:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ai = b7
	goto ao
ap:
	aj = 0
	m.StepsLeft = b - 1
	b9 = Fn8762(m, E, G, aj, aj)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aO = F
		aP = t
		aQ = ah
		aR = aj
		goto f
	}
	e = b9
	goto aq
ar:
	switch e - 2 {
	case 0, 8:
		aL = t
		goto aw
	default:
	}
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = t
	al = cc & 31
h:
	if al != F {
		goto ax
	}
	aL = e
aw:
	aS = aL
	goto e
ax:
	m.StepsLeft = b - 1
	ce = Fn7947(m, G)
	a = m.M
	b = m.StepsLeft
	am = ce
	aM = ak
	goto as
g:
	aK = 1
	u = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&aK) == 0 {
		ak = u
		al = e&aK | 20
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[70])))
	ak = u
	al = cd
	goto h
at:
	m.StepsLeft = b - 1
	Fn4040(m, E, ag, am, e)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cg = m.G1
	if cg == aN {
		aO = am
		aP = aM
		aQ = e
		aR = aN
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ct = base.B2i32(v != 2)
	if v != 2 {
		d = v
		i = ct
		goto b
	}
	aT = 2
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = base.B2i32(aU&31 == 6)
	if aU&31 == 6 {
		d = aT
		i = aV
		goto b
	}
	aa = c
	aC = aT
	aD = g
	aE = aV
	goto d
y:
	an = 0
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	J = c
	K = 5
	ao = 16860765
	L = 3377
	ap = an
	aW = an
az:
	cG = m.G1
	if cG != 0 {
		goto aA
	}
	w = 2
aB:
	cH = m.G1
	if cH == 2 {
		goto aC
	}
	aq = an
aD:
	cO = m.G1
	aX = 0
	if base.B2i32(cO == aX)|base.B2i32(aq == aX) != 0 {
		goto aE
	}
	f = ap
aF:
	cR = m.G1
	if cR == 0 {
		goto aG
	}
	au = K
	a0 = w
aH:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aq == 1) != 0 {
		goto aI
	}
aJ:
	cX = m.G1
	if cX == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = 1
	c7 = m.G1
	if c7 == a7 {
		j = c
		k = H
		l = g
		n = I
		o = a7
		goto a
	}
	y = a6
	goto z
j:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a5
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a3
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 24
	a6 = 0
	goto i
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	J = cA
	K = cB
	ao = cC
	L = cD
	ap = cE
	aW = cF
	goto az
aA:
	w = aW
	goto aB
aC:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aq = cN
	goto aD
aE:
	ar = 0
	m.StepsLeft = b - 1
	cP = Fn8762(m, J, L, ar, ar)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a2 = K
		a3 = w
		a4 = ap
		a5 = ar
		goto j
	}
	f = cP
	goto aF
aG:
	switch f - 2 {
	case 0, 8:
		aZ = w
		goto aL
	default:
	}
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	as = w
	at = cS & 31
l:
	if at != K {
		goto aM
	}
	aZ = f
aL:
	a6 = aZ
	goto i
aM:
	m.StepsLeft = b - 1
	cU = Fn7947(m, L)
	a = m.M
	b = m.StepsLeft
	au = cU
	a0 = as
	goto aH
k:
	aY = 1
	x = base.I32_rotl(f, int32(31))
	if base.B2i32(uint32(x) <= 5)&(int32(base.Ui32(int32(43))>>(uint(x)%32))&aY) == 0 {
		as = x
		at = f&aY | 20
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[70])))
	as = x
	at = cT
	goto l
aI:
	m.StepsLeft = b - 1
	Fn4040(m, J, ao, au, f)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cW = m.G1
	if cW == a1 {
		a2 = au
		a3 = a0
		a4 = f
		a5 = a1
		goto j
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a8 = base.B2i32(y == 2)
	if y == 2 {
		aa = c
		aC = y
		aD = g
		aE = a8
		goto d
	}
	a9 = a8
	goto B
C:
	N = c
	goto D
E:
	if N != 0 {
		bl = N
		bm = g
		bn = i
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	O = ba & 3145728
	P = ba
	goto F
G:
	if O != 0 {
		W = O
		ax = P
		ay = i
		goto S
	}
	bb = 127
	bc = int32(uint32(P)>>22) & bb
	Q = base.B2i32(bc != bb)
	R = bc
	goto H
I:
	bd = dc
	goto J
K:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(h == 2) != 0 {
		goto aN
	}
	be = R
aO:
	S = be
	goto L
aN:
	m.StepsLeft = b - 1
	de = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = Q
		k = d
		l = R
		n = i
		o = 2
		goto a
	}
	be = de
	goto aO
M:
	bf = d + 16
	bg = 0
	if S < bg {
		av = bg
		goto m
	}
	bh = S & 16777215
	dh = *(*int32)(unsafe.Add(a, _consts[12]))
	if dh <= bh {
		av = 0
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(bh<<4)+uint32(_consts[13])))
	av = di
m:
	dj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dk&32 != 0 {
		goto aP
	}
	bi = bf
aQ:
	T = bi
	U = av
	V = dj
	goto N
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(bf)))
	bi = dl
	goto aQ
O:
	m.StepsLeft = b - 1
	dn = Fn7540(m, T, V, U)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = T
		k = d
		l = U
		n = V
		o = 3
		goto a
	}
	aw = dn
	goto P
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dq&-3145729 | aw
	goto R
T:
	bj = base.B2i32(W == 3145728)
	if W == 3145728 {
		aA = bj
		z = d
		X = ax
		Y = ay
		goto aa
	}
	bk = bj
	goto U
W:
	bo = bl
	goto X
Z:
	m.StepsLeft = b
	return az
ab:
	m.StepsLeft = b - 1
	dv = Fn6965(m, z)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		j = aA
		k = z
		l = X
		n = Y
		o = 4
		goto a
	}
	Z = dv
	goto ac
ad:
	dy = m.G1
	if dy == 2 {
		goto aR
	}
	aB = Z
aS:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto aT
	}
	bs = 0
aU:
	if base.B2i32(dF == 0)|base.B2i32(bs == 0) != 0 {
		goto aV
	}
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
aY:
	dZ = m.G1
	if dZ == 1 {
		j = Z
		k = z
		l = X
		n = Y
		o = 5
		goto a
	}
	goto ae
aR:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aB = dE
	goto aS
aZ:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bt
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aB
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bt
	goto aY
aT:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bs = dM
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4134(m, aB, 6, 10)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bu = 6
	m.StepsLeft = b - 1
	Fn3996(m, aa, bu)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = aa
		k = aC
		l = aD
		n = aE
		o = bu
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, be, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, bo, bp, j, k int32
	var n, ai, aj, D, p, bq, br, bs, bt, bu, bv, bw, q, bx, ak, al int32
	var g, c, by, am, bz, bA, bB, bC, bD, bE, bF, an, bG, bH, E, bI int32
	var F, bJ, G, bK, ao, H, ap, bL, bM, I, r, J, bN, bO, aq, ar int32
	var bP, bQ, bR, bS, bT, bU, bV, K, bW, d, bX, bY, as, at, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, s, b7, b8, b9, ca, cb, cc, cd, ce, au int32
	var av, cf, cg, aw, ch, ci, cj, ck, cl, cm, ax, cn, co, cp, cq, cr int32
	var ay, az, cs, e, ct, t, aA, L, cu, N, aB, O, aC, cv, u, cw int32
	var P, cx, cy, aD, cz, aE, v, cA, aF, aG, Q, aH, aI, cB, cC, aJ int32
	var aK, aL, aM, cD, aN, aO, aP, o, cE, aQ, aR, aS, w, aT, x, l int32
	var R, aU, y, cF, aV, aW, cG, aX, aY, cH, aZ, cI, S, T, a0, a1 int32
	var U, V, a2, a3, z, cJ, a4, a5, a6, a7, a8, A, W, X, B, cK int32
	var cL, cM, cN, cO, cP, Y, cQ, cR, cS, C, Z, aa, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, a9, ba, c1, c2, bb, c3, c4, c5, c6, c7, c8, c9 int32
	var ab, da, db, dc, bc, dd, bd, de, ac, ad, ae, af, ag, ah, df, dg int32
	var dh, di, dj, dk, h, dl, dm, dn int32
	i = 0
	be = m.G1
	if be == 2 {
		goto h
	}
	j = l0
	k = l1
	n = i
	ai = i
	aj = i
	D = i
	p = i
i:
	bq = m.G1
	if bq == 2 {
		goto j
	}
	q = i
k:
	bx = m.G1
	if bx == 0 {
		goto l
	}
	g = ai
	c = aj
m:
	by = m.G1
	am = 0
	if base.B2i32(by == am)|base.B2i32(q == am) != 0 {
		goto n
	}
	d = D
o:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto p
	}
	as = base.B2i32(d < 17)
q:
	if as != 0 {
		goto r
	}
	at = 1
s:
	if at != 0 {
		goto t
	}
	v = n
u:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	Q = v
	aH = g
	aI = p
w:
	cB = m.G1
	if cB != 0 {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	aJ = cC
y:
	aK = Q
	aL = aH
	aM = aJ
z:
	cD = m.G1
	if cD == 0 {
		goto A
	}
B:
	aN = k
	aO = aK
	aP = aL
	o = aM
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	a6 = aN
	a7 = aO
	a8 = aP
E:
	A = a6
	W = a7
	X = a8
	B = o
d:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 2) != 0 {
		goto F
	}
	bd = A
G:
	de = m.G1
	if de == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = bj
	k = bp
	n = bk
	ai = bl
	aj = bm
	D = bn
	p = bo
	goto i
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ah
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	m.StepsLeft = b
	return 0
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = bw
	goto k
l:
	ak = m.G0
	al = ak - 80
	m.G0 = al
	g = ak
	c = al
	goto m
n:
	bz = m.G1
	if bz == 2 {
		goto I
	}
	an = 0
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
L:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(an == aq) != 0 {
		goto M
	}
N:
	bQ = m.G1
	if bQ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		ac = k
		ad = n
		ae = g
		af = D
		ag = p
		ah = 0
		goto b
	}
	d = K
	goto o
P:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ar
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	K = 0
	goto c
I:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	an = bF
	goto J
K:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j+94))))
	if bH&32 == 0 {
		goto Q
	}
	G = j
R:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bK&1 != 0 {
		goto S
	}
	ao = 96
T:
	H = *(*int32)(unsafe.Add(a, uint32(ao+G)))
	if H == 2 {
		goto a
	}
	ap = H + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if bL&1 == 0 {
		goto U
	}
	I = ap
V:
	if I == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	if r == 0 {
		goto a
	}
	if r&3 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J&31 != 7 {
		goto a
	}
	if J&8192 != 0 {
		goto W
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r+12)))
	K = bN
	goto c
a:
	goto L
Q:
	E = j
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if bI&8223 != 8194 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn6056(m, E)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F+94))))
	if bJ&32 == 0 {
		E = F
		goto X
	}
	G = F
	goto R
S:
	ao = 104
	goto T
U:
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = bM
	goto V
W:
	K = int32(uint32(J)>>15) & 127
	goto c
M:
	ar = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16805401, ar)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto P
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	as = g
	goto q
r:
	at = bX
	goto s
t:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 1) != 0 {
		goto Y
	}
	e = n
Z:
	ct = m.G1
	if ct == 0 {
		goto aa
	}
	v = e
	goto u
Y:
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	s = d
ac:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	au = 0
ae:
	if base.B2i32(b7 == 0)|base.B2i32(au == 0) != 0 {
		goto af
	}
	aw = s
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	cs = m.G1
	if cs == az {
		ac = k
		ad = n
		ae = g
		af = d
		ag = p
		ah = az
		goto b
	}
	e = ay
	goto Z
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	s = b6
	goto ac
ai:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = av
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + ax
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = s
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + ax
	ay = 0
	goto e
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	au = ce
	goto ae
af:
	av = 0
	m.StepsLeft = b - 1
	cf = Fn3063(m, av, s)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ai
	}
	aw = cf
	goto ag
ah:
	ay = aw
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = t & 2048
	if aA != 0 {
		goto aj
	}
	L = 0
	cu = m.G0
	N = cu - 16
	m.G0 = N
	aB = *(*int32)(unsafe.Add(a, _consts[47]))
	if aB == L {
		goto ak
	}
	u = aB
al:
	if u != 0 {
		goto am
	}
an:
	P = u
f:
	m.StepsLeft = b - 1
	cx = Fn4448(m, P)
	a = m.M
	b = m.StepsLeft
	aD = cx
ao:
	m.StepsLeft = b - 1
	Fn4543(m, aD, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + 16
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = cz
ap:
	if aE&8192 == 0 {
		Q = e
		aH = t
		aI = aA
		goto w
	}
	aK = e
	aL = t
	aM = e + 12
	goto z
aj:
	aE = t
	goto ap
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(u+328)))
	aD = cy
	goto ao
ak:
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	if O == 0 {
		P = L
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if aC == 0 {
		P = L
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	u = cv
	goto al
am:
	cw = *(*int32)(unsafe.Add(a, _consts[48]))
	if cw == 0 {
		goto aq
	}
	goto an
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	aF = c + 16
	aG = base.B2i32(0 < d)
	if 0 < d {
		aN = aG
		aO = v
		aP = g
		o = aF
		goto C
	}
	A = aG
	W = v
	X = g
	B = aF
	goto d
x:
	aJ = aI
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	goto B
D:
	aQ = 3
	aR = d & aQ
	aS = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aQ) <= uint32(d-1) {
		goto ar
	}
	a0 = w
	a1 = aS
as:
	U = a0
	V = o + a1<<2
	a2 = aR
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	z = U + a3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ
	a4 = V + a3
	a5 = a2 - 1
	if a5 != 0 {
		U = z
		V = a4
		a2 = a5
		goto at
	}
	a6 = z
	a7 = a4
	a8 = z
	goto E
ar:
	aT = aS
	x = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = w + x
	R = 4
	aU = l + R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	y = x + o
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	aV = 8
	aW = l + aV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(y+R))) = cG
	aX = 12
	aY = l + aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(y+aV))) = cH
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + aZ
	cI = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(y+aX))) = cI
	S = x + aZ
	T = aT + R
	if d&-4 != T {
		aT = T
		x = S
		goto au
	}
	if aR == 0 {
		A = w
		W = l
		X = S
		B = o
		goto d
	}
	a0 = w + S
	a1 = T
	goto as
F:
	cL = m.G1
	if cL == 2 {
		goto av
	}
	C = d
	Z = B
	aa = j
aw:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto ax
	}
	a9 = 0
ay:
	if base.B2i32(cT == 0)|base.B2i32(a9 == 0) != 0 {
		goto az
	}
	bb = C
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		ac = A
		ad = W
		ae = X
		af = d
		ag = B
		ah = 2
		goto b
	}
	bd = bc
	goto G
av:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	C = cQ
	Z = cR
	aa = cS
	goto aw
aC:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ba
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	bc = 0
	goto g
ax:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a9 = c0
	goto ay
az:
	ba = 0
	m.StepsLeft = b - 1
	c1 = Fn6086(m, C, Z, aa, ba)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aC
	}
	bb = c1
	goto aA
aB:
	bc = bb
	goto g
H:
	m.G0 = c + 80
	m.StepsLeft = b
	return bd
}
func Fn7932(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, be, bf, bg, bh, bi, k, bj, bk, bl, bm, bn, bo, b, at, q int32
	var r, au, g, bp, bq, br, bs, bt, bu, bv, l, bw, bx, av, ab, h int32
	var by, F, bz, aw, ax, bA, ac, bB, ad, G, H, bC, I, bD, ay, s int32
	var bE, bF, bG, bH, bI, J, bJ, bK, bL, bM, K, az, aA, aB, bN, bO int32
	var bP, bQ, bR, bS, bT, aC, bU, bV, ae, aD, aE, aF, aG, aH, bW, L int32
	var bX, aI, N, aJ, O, bY, aK, bZ, aL, aM, aN, aO, aP, b0, af, ag int32
	var b1, aQ, b2, b3, b4, b5, b6, b7, b8, b9, P, ca, cb, cc, cd, ce int32
	var cf, aR, e, cg, Q, ch, ah, ai, ci, f, aS, aT, R, S, T, cj int32
	var aU, ck, cl, aV, aW, aX, aY, aZ, U, n, t, i, u, cm, cn, V int32
	var co, cp, aj, cq, a0, cr, cs, ak, ct, al, cu, cv, cw, cx, cy, a1 int32
	var cz, cA, a2, a3, cB, cC, cD, cE, cF, cG, cH, a4, cI, cJ, am, cK int32
	var an, ao, cL, a5, cM, cN, cO, cP, cQ, cR, cS, cT, a6, cU, cV, cW int32
	var cX, cY, o, W, v, w, x, cZ, c0, y, c1, ap, c2, c3, c4, c5 int32
	var c6, a7, c7, c8, d, a8, c9, da, db, dc, dd, de, df, a9, dg, X int32
	var ba, dh, di, aq, ar, dj, bb, dk, dl, bc, Y, dm, dn, do, dp, dq int32
	var dr, ds, bd, dt, du, dv, Z, dw, as, dx, dy, dz, dA, aa, dB, z int32
	var A, B, C, D, E, dC, dD, dE, dF, dG, dH, p, dI, dJ, dK int32
	_ = ci
	j = 0
	be = m.G1
	if be == 2 {
		goto l
	}
	b = l0
	at = j
	q = j
	r = j
	au = j
	g = j
m:
	bp = m.G1
	if bp == 2 {
		goto n
	}
	l = j
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	ab = at
	h = au
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	F = ab
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	ad = F
	G = q
	H = r
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	I = ad
w:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(l == ay) != 0 {
		goto x
	}
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	aR = I
A:
	e = aR
B:
	cg = m.G1
	if cg != 0 {
		goto C
	}
	Q = e & -15
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	R = Q
	S = H
	T = g
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
H:
	cl = m.G1
	if cl == 0 {
		goto I
	}
	aX = b
	aY = e
	aZ = S
J:
	U = aX
	n = aY
	t = R
	i = aZ
	u = T
c:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	ak = U
L:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	o = ak
	W = n
	v = t
	w = i
	x = u
d:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	y = W
Q:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	as = o
S:
	dx = m.G1
	if dx == 0 {
		goto T
	}
U:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
W:
	dA = m.G1
	if dA == 0 {
		goto X
	}
	aa = y
e:
	dB = m.G1
	if dB == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = bj
	at = bo
	q = bk
	r = bl
	au = bm
	g = bn
	goto m
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = E
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = D
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = c
	return 0
n:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	l = bv
	goto o
p:
	bx = m.G0
	av = bx - 16
	m.G0 = av
	ab = base.B2i32(b&255 != 14)
	h = av
	goto q
r:
	if ab != 0 {
		F = base.B2i32(b == 0)
		goto s
	}
	aa = int32(uint32(b) >> 8)
	goto e
t:
	if F != 0 {
		o = b
		W = F
		v = q
		w = r
		x = g
		goto d
	}
	aw = b & 3
	if aw != 0 {
		o = b
		W = aw
		v = q
		w = r
		x = g
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = base.B2i32(ax&31 != 20)
	if ax&31 != 20 {
		o = b
		W = bA
		v = q
		w = r
		x = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ac&-15 != 0 {
		aa = ac
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, _consts[47]))
	ad = ac
	G = bB
	H = 0
	goto u
v:
	if G != 0 {
		e = ad
		goto B
	}
	I = h + 12
	goto w
x:
	s = 0
	bE = m.G1
	if bE == 2 {
		goto Z
	}
	K = I
	az = s
	aA = s
	aB = s
aa:
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	aC = s
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	aI = s
	N = az
	aJ = aA
	O = aB
ae:
	bY = m.G1
	if bY == 0 {
		goto af
	}
	ag = aJ
ag:
	b1 = m.G1
	aQ = 0
	if base.B2i32(b1 == aQ)|base.B2i32(aC == aQ) != 0 {
		goto ah
	}
g:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
h:
	cd = m.G1
	if cd == 1 {
		z = b
		A = I
		B = G
		C = H
		D = g
		E = 0
		goto a
	}
	goto y
Z:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bJ
	az = bM
	aA = bK
	aB = bL
	goto aa
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	goto h
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aC = bT
	goto ac
ad:
	bV = m.G0
	ae = bV - 16
	m.G0 = ae
	aD = *(*int32)(unsafe.Add(a, _consts[46]))
	aE = *(*int32)(unsafe.Add(a, _consts[47]))
	if aE != 0 {
		L = aE
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aF
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if aH == aG {
		L = aG
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	L = bW
i:
	bX = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	aI = base.B2i32(L != bX)
	N = ae
	aJ = L
	O = aD
	goto ae
af:
	if aI == 0 {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, _consts[47]))
	if aM != 0 {
		af = aM
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aN
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if aP == aO {
		af = aO
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	af = b0
j:
	ag = af
	goto ag
ak:
	aK = O + 48
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	*(*int32)(unsafe.Add(a, uint32(K))) = aL
	goto g
ah:
	m.StepsLeft = c - 1
	Fn9086(m, ag, O, K)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aj
	}
	goto g
ai:
	m.G0 = N + 16
	goto h
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aR = cf
	goto A
C:
	Q = G
	goto D
E:
	if Q != 0 {
		U = b
		n = e
		t = Q
		i = H
		u = g
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ai = 1
	ci = 18691684
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = f + ai
	if 268435456 <= uint32(f) {
		goto al
	}
	if f == 0 {
		U = b
		n = e
		t = f
		i = ai
		u = ah
		goto c
	}
	aS = f << 4
	if 10 < uint32(f) {
		goto am
	}
	aT = aS
an:
	R = aT
	S = aS
	T = ah
	goto F
al:
	*(*int32)(unsafe.Add(a, _consts[28])) = 268435456
	U = b
	n = e
	t = f
	i = ai
	u = ah
	goto c
am:
	aT = f
	goto an
G:
	m.StepsLeft = c - 1
	Fn7933(m, R, T, b)
	a = m.M
	c = m.StepsLeft
	aU = 1
	ck = m.G1
	if ck == aU {
		z = b
		A = e
		B = R
		C = S
		D = T
		E = aU
		goto a
	}
	goto H
I:
	aV = b + 20
	aW = e | S
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = aV
	aY = aW
	aZ = 0
	goto J
K:
	cn = *(*int32)(unsafe.Add(a, _consts[47]))
	if cn == 0 {
		goto ao
	}
ap:
	cs = base.B2i32(i == 0)
	if i == 0 {
		aa = n
		goto e
	}
	ak = cs
	goto L
ao:
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	co = *(*int32)(unsafe.Add(a, uint32(V+184)))
	cp = *(*int32)(unsafe.Add(a, uint32(V+44)))
	if co == cp {
	}
	aj = V + 48
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	a0 = cq - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a0
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cr == 0 {
		goto aq
	}
ar:
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(V+44))) = 0
	goto ar
M:
	al = 0
	cu = m.G1
	if cu == 2 {
		goto as
	}
	a2 = al
	a3 = al
at:
	cB = m.G1
	if cB == 2 {
		goto au
	}
	a4 = al
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	an = a2
	ao = a3
ax:
	cL = m.G1
	a5 = 0
	if base.B2i32(cL == a5)|base.B2i32(a4 == a5) != 0 {
		goto ay
	}
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
aB:
	cX = m.G1
	if cX == 1 {
		z = ak
		A = n
		B = t
		C = i
		D = u
		E = 2
		goto a
	}
	goto N
as:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(a1)))
	cA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = cA
	a3 = cz
	goto at
aC:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ao
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = an
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto aB
au:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a4 = cH
	goto av
aw:
	cJ = m.G0
	am = cJ - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am))) = 268435455
	cK = *(*int32)(unsafe.Add(a, _consts[6]))
	an = cK
	ao = am
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn3993(m, an, 16960063, ao)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	c0 = *(*int32)(unsafe.Add(a, _consts[7]))
	y = c0
	goto Q
R:
	ap = 0
	c2 = m.G1
	if c2 == 2 {
		goto aD
	}
	d = o
	a8 = ap
aE:
	c9 = m.G1
	if c9 == 2 {
		goto aF
	}
	a9 = ap
aG:
	dg = m.G1
	if dg == 0 {
		goto aH
	}
	X = a8
	ba = ap
aI:
	dh = m.G1
	if dh == 0 {
		goto aJ
	}
	ar = X
aK:
	dj = m.G1
	bb = 0
	if base.B2i32(dj == bb)|base.B2i32(a9 == bb) != 0 {
		goto aL
	}
	bc = ar
aM:
	Y = bc
f:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dw = m.G1
	if dw == 1 {
		z = o
		A = y
		B = v
		C = w
		D = x
		E = 3
		goto a
	}
	as = Z
	goto S
aD:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 8
	c6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d = c7
	a8 = c8
	goto aE
aO:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = d
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ar
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	Z = 0
	goto b
aF:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a9 = df
	goto aG
aH:
	if d == 2 {
		goto aP
	}
	if d&1 != 0 {
		goto aQ
	}
	X = 16849216
	ba = base.B2i32(d&254 == 14)
	goto aI
aP:
	Z = 16850255
	goto b
aQ:
	Z = 16829761
	goto b
aJ:
	if ba != 0 {
		Y = X
		goto f
	}
	if d == 0 {
		goto k
	}
	if d&2 != 0 {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if di&31 == 20 {
		Y = X
		goto f
	}
k:
	if d == 6 {
		goto aR
	}
	aq = 16872869
aS:
	switch d {
	case 0, 6:
		Y = aq
		goto f
	default:
	}
	ar = aq
	goto aK
aR:
	aq = 16866700
	goto aS
aL:
	m.StepsLeft = c - 1
	dk = Fn8440(m, d)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aO
	}
	bc = dk
	goto aM
aN:
	Z = Y
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	goto U
V:
	m.StepsLeft = c - 1
	Fn3993(m, y, 16965236, h)
	a = m.M
	c = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		z = as
		A = y
		B = v
		C = w
		D = x
		E = 4
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = h + 16
	m.StepsLeft = c
	return aa
}
func Fn8051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at, au, av, e int32
	var c, I, J, o, p, S, T, aw, ax, ay, az, aA, aB, aC, j, aD int32
	var aE, U, k, q, aF, aG, V, W, K, B, i, aH, C, L, N, aI int32
	var X, aJ, aK, Y, aL, Z, aM, d, aN, O, D, aa, P, aO, g, E int32
	var aP, aQ, ab, aR, F, aS, aT, aU, G, aV, H, aW, ac, aX, ad, aY int32
	var r, l, s, t, u, aZ, a0, a1, ae, Q, af, ag, ah, a2, a3, R int32
	var a4, a5, a6, v, w, x, y, z, A, a7, a8, a9, ba, bb, bc, h int32
	var bd, be, bf int32
	var ai, bg int64
	n = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	e = l0
	c = l1
	I = l2
	J = l3
	o = n
	p = n
	S = n
	T = n
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	j = n
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	k = S
	q = T
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	K = o
	B = p
	i = k
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	N = K
l:
	aI = m.G1
	X = 0
	if base.B2i32(aI == X)|base.B2i32(j == X) != 0 {
		goto m
	}
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	Y = N
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	g = Y
	E = B
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	F = c
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	G = e
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	H = G
x:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	ad = H
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	r = ad
	l = F
	s = g
	t = E
	u = i
b:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	ae = r
	Q = l
	af = s
	ag = t
	ah = u
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
	R = ae
H:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	au = *(*int32)(unsafe.Add(a, uint32(f)+28))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ao
	c = av
	I = ap
	J = aq
	o = ar
	p = as
	S = at
	T = au
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = A
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 32
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	j = aC
	goto f
g:
	aE = m.G0
	U = aE - 16
	m.G0 = U
	k = base.B2i32(c == 0)
	q = U
	goto h
i:
	if k != 0 {
		r = e
		l = c
		s = o
		t = p
		u = k
		goto b
	}
	if c&3 != 0 {
		r = e
		l = c
		s = o
		t = p
		u = k
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		r = e
		l = c
		s = o
		t = p
		u = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	K = W
	B = V
	i = W
	goto j
k:
	C = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 18085280 {
		Y = C
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if L != 0 {
		C = L
		goto L
	}
	N = L
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, i, 18085280)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = e
		w = c
		x = N
		y = B
		z = i
		A = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = c + 20
	if B&1 == 0 {
		goto M
	}
	d = Z
N:
	aN = *(*int32)(unsafe.Add(a, _consts[46]))
	ai = *(*int64)(unsafe.Add(a, uint32(aN+192)))
	O = d + 8
	bg = *(*int64)(unsafe.Add(a, uint32(O)))
	if ai != bg {
		goto O
	}
	P = O
P:
	aO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aO == 0 {
		ae = e
		Q = c
		af = d
		ag = P
		ah = i
		goto F
	}
	g = d
	E = P
	goto r
M:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = aM
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(O))) = ai
	D = d + 44
	*(*int32)(unsafe.Add(a, uint32(d+48))) = D
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = aa
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	P = D
	goto P
s:
	m.StepsLeft = b - 1
	aQ = Fn8040(m, e, c, g, I, J)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aR = m.G1
	if aR == ab {
		v = e
		w = c
		x = g
		y = E
		z = i
		A = ab
		goto a
	}
	F = aQ
	goto t
u:
	aT = *(*int32)(unsafe.Add(a, uint32(g+52)))
	aU = *(*int32)(unsafe.Add(a, uint32(g+20)))
	G = base.B2i32(aT <= aU)
	goto v
w:
	if G != 0 {
		ad = G
		goto A
	}
	H = g + 44
	goto x
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn8044(m, H, ac)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ac {
		v = H
		w = F
		x = g
		y = E
		z = i
		A = 2
		goto a
	}
	goto z
B:
	m.G0 = q + 16
	m.StepsLeft = b
	return F
C:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16867768)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		v = r
		w = l
		x = s
		y = t
		z = u
		A = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	R = a3
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16895963, q)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		v = R
		w = Q
		x = af
		y = ag
		z = ah
		A = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX, aY, aZ, a0, h, i int32
	var C, ag, Y, ah, D, a1, a2, a3, a4, a5, a6, a7, j, a8, ai, aj int32
	var Z, E, a9, ak, F, ba, bb, bc, bd, be, G, bf, bg, bh, bi, e int32
	var o, y, al, bj, bk, bl, bm, bn, bo, bp, aa, bq, p, br, bs, am int32
	var an, ao, H, I, bt, ab, ap, bu, aq, bv, bw, bx, ar, by, as, J int32
	var K, bz, bA, ac, bB, at, bC, bD, au, av, aw, ax, bE, bF, bG, bH int32
	var bI, bJ, L, bK, bL, bM, ay, bN, c, bO, az, bP, N, z, bQ, aA int32
	var bR, aB, k, l, bS, bT, d, bU, bV, aC, bW, f, bX, bY, O, bZ int32
	var b0, b1, aD, b2, b3, b4, b5, aE, b6, aF, P, A, b7, b8, Q, b9 int32
	var ca, aG, cb, cc, B, R, aH, cd, ce, S, ad, ae, cf, cg, ch, aI int32
	var T, U, V, W, X, ci, aJ, aK, aL, aM, aN, aO, cj, ck, af, cl int32
	var cm, cn, q, r, s, t, u, v, w, co, cp, cq, cr, cs, ct, n int32
	var cu, cv, cw int32
	x = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	h = l0
	i = l1
	C = l2
	ag = x
	Y = x
	ah = x
	D = x
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	j = x
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	Z = ag
	E = ah
k:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(j == ak) != 0 {
		goto l
	}
	c = C
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	N = Z
	z = Y
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	k = N
	l = D
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	d = z
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	f = i
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	O = h
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	aD = O
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	P = aD
	A = k
A:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	Q = P
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	aG = Q
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	S = aG
	ad = c
	ae = A
H:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	aI = S
J:
	T = aI
	U = f
	V = ad
	W = ae
	X = d
b:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	aJ = T
	aK = U
	aL = V
	aM = W
	aN = X
	aO = l
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	af = aJ
N:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	cn = m.G1
	if cn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aU
	i = a0
	C = aV
	ag = aW
	Y = aX
	ah = aY
	D = aZ
	goto g
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = w
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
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
	j = a7
	goto i
j:
	ai = m.G0
	aj = ai - 16
	m.G0 = aj
	Z = ai
	E = aj
	goto k
l:
	F = 0
	ba = m.G1
	if ba == 2 {
		goto R
	}
	e = C
	o = 18089328
	y = F
	al = F
S:
	bj = m.G1
	if bj == 2 {
		goto T
	}
	aa = F
U:
	bq = m.G1
	if bq != 0 {
		goto V
	}
	p = base.B2i32(e == 0)
W:
	br = m.G1
	if br == 0 {
		goto X
	}
	ao = F
	H = y
	I = p
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
aa:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(aa == aq) != 0 {
		goto ab
	}
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	J = H
	K = I
c:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	ac = o
ah:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(aa == 1) != 0 {
		goto ai
	}
aj:
	bD = m.G1
	if bD == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		q = h
		r = i
		s = C
		t = Z
		u = Y
		v = D
		w = 0
		goto a
	}
	c = ay
	goto m
R:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e = bf
	o = bg
	y = bi
	al = bh
	goto S
e:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ax
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	ay = 0
	goto d
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aa = bp
	goto U
V:
	p = al
	goto W
X:
	if p != 0 {
		J = y
		K = p
		goto c
	}
	if e&3 != 0 {
		J = y
		K = p
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs&31 != 12 {
		J = y
		K = p
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+16)))
	an = am & -2
	ao = an
	H = am
	I = an
	goto Y
Z:
	ab = ao
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == ab {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if ap != 0 {
		ab = ap
		goto al
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4019(m, I, o)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		au = o
		av = H
		aw = I
		ax = 0
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ar = e + 20
	if H&1 != 0 {
		goto am
	}
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = by
an:
	ay = as
	goto d
am:
	as = ar
	goto an
ag:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = bA
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4020(m, e, ac)
	a = m.M
	b = m.StepsLeft
	at = 1
	bC = m.G1
	if bC == at {
		au = ac
		av = J
		aw = K
		ax = at
		goto e
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	bP = *(*int32)(unsafe.Add(a, uint32(c+180)))
	N = base.B2i32(bP == 0)
	z = az
	goto o
p:
	if N != 0 {
		aJ = h
		aK = i
		aL = c
		aM = N
		aN = z
		aO = D
		goto L
	}
	aA = c + 160
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = 3
	k = aA
	l = base.B2i32(bR&aB == aB)
	goto q
r:
	if l != 0 {
		T = h
		U = i
		V = c
		W = k
		X = z
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z+28)))
	d = bT
	goto s
t:
	m.StepsLeft = b - 1
	bV = Fn4136(m, h, i)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bW = m.G1
	if bW == aC {
		q = h
		r = i
		s = c
		t = k
		u = d
		v = l
		w = aC
		goto a
	}
	f = bV
	goto u
v:
	bY = *(*int32)(unsafe.Add(a, uint32(c+180)))
	O = bY
	goto w
x:
	m.StepsLeft = b - 1
	b0 = Fn3077(m, O, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		q = O
		r = f
		s = c
		t = k
		u = d
		v = l
		w = 2
		goto a
	}
	aD = b0
	goto y
z:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	b4 = b3 & 127
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aE = b5 + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b6 | 2
	aF = *(*int32)(unsafe.Add(a, uint32(c+192)))
	P = base.B2i32(aF == 0)
	A = aF
	goto A
B:
	if P != 0 {
		aG = P
		goto F
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	Q = b8
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = Q
		r = f
		s = c
		t = A
		u = d
		v = l
		w = 3
		goto a
	}
	goto E
G:
	cc = base.B2i32(c != d)
	if c != d {
		T = cc
		U = f
		V = c
		W = A
		X = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+24)))
	R = *(*int32)(unsafe.Add(a, uint32(B+20)))
	aH = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cd = base.B2i32(aH&(R^-1) == 0)
	if aH&(R^-1) == 0 {
		T = cd
		U = f
		V = B
		W = R
		X = d
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B+28)))
	S = ce
	ad = B
	ae = R
	goto H
I:
	m.StepsLeft = b - 1
	cg = Fn8013(m, S, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = S
		r = f
		s = ad
		t = ae
		u = d
		v = l
		w = 4
		goto a
	}
	aI = cg
	goto J
K:
	m.G0 = E + 16
	m.StepsLeft = b
	return 2
M:
	ck = *(*int32)(unsafe.Add(a, _consts[71]))
	af = ck
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16903735, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		q = af
		r = aK
		s = aL
		t = aM
		u = aN
		v = aO
		w = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8264(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, c, R, S, T int32
	var U, aS, aT, aU, aV, aW, aX, aY, e, aZ, ak, x, a0, a1, a2, a3 int32
	var a4, y, a5, a6, a7, a8, a9, f, z, A, al, am, ba, bb, bc, bd int32
	var be, bf, bg, K, bh, bi, an, o, B, bj, bk, ao, ap, V, C, D int32
	var bl, L, W, X, bm, aq, bn, bo, ar, bp, as, bq, N, br, E, F int32
	var G, bs, at, bt, bu, au, av, aw, bv, bw, bx, Y, by, bz, bA, Z int32
	var aa, ab, ac, bB, bC, bD, bE, bF, bG, H, bH, bI, bJ, ax, bK, d int32
	var bL, ay, az, O, p, q, bM, r, bN, bO, bP, aA, bQ, ad, bR, ae int32
	var bS, bT, bU, af, bV, ag, bW, bX, bY, aB, P, bZ, aC, aD, ah, s int32
	var b0, aE, g, t, b1, b2, b3, b4, b5, b6, ai, b7, b8, aF, u, b9 int32
	var ca, I, cb, cc, cd, ce, aG, cf, Q, cg, ch, ci, aH, cj, aj, ck int32
	var cl, cm, cn, co, h, i, j, k, l, n, cp, cq, cr, cs, ct, cu int32
	var J, cv, cw, cx int32
	_ = cl
	v = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	c = l0
	R = v
	S = v
	T = v
	U = v
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	e = v
k:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(e == ak) != 0 {
		goto l
	}
	d = T
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	O = R
	p = S
	q = U
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	r = O
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
s:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ad = r
u:
	bR = m.G1
	if bR == 0 {
		P = ad
		goto c
	}
	ae = ad
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	af = ae
x:
	bV = m.G1
	if bV == 0 {
		P = af
		goto c
	}
	ag = af
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aB = ag
A:
	P = aB
c:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	ah = P
	s = p
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	g = ah
	t = q
E:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	ai = s
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	aF = ai
K:
	u = aF
d:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	I = u
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aG = c
Q:
	cf = m.G1
	if cf == 0 {
		goto b
	}
	Q = aG
R:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aH = Q
T:
	cj = m.G1
	if cj == 0 {
		goto b
	}
	aj = aH
U:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
b:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aN
	R = aR
	S = aO
	T = aP
	U = aQ
	goto i
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = n
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e = aY
	goto k
l:
	x = 0
	a0 = m.G1
	if a0 == 2 {
		goto X
	}
	f = c
	z = x
	A = x
	al = x
	am = x
Y:
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	K = x
aa:
	bh = m.G1
	if bh == 0 {
		goto ab
	}
	o = al
	B = am
ac:
	bj = m.G1
	if bj == 0 {
		goto ad
	}
	V = z
	C = A
	D = o
ae:
	bl = m.G1
	if bl == 0 {
		goto af
	}
	X = V
ag:
	bm = m.G1
	aq = 0
	if base.B2i32(bm == aq)|base.B2i32(K == aq) != 0 {
		goto ah
	}
ai:
	bo = m.G1
	if bo == 0 {
		goto aj
	}
	ar = X
ak:
	bp = m.G1
	if bp == 0 {
		goto al
	}
	E = ar
	F = C
	G = D
e:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(K == 1) != 0 {
		goto am
	}
an:
	bu = m.G1
	if bu == 0 {
		goto ao
	}
	au = E
	av = F
	aw = G
ap:
	bv = m.G1
	if bv == 0 {
		goto aq
	}
	Y = au
ar:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(K == 2) != 0 {
		goto as
	}
at:
	bA = m.G1
	if bA == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bK = m.G1
	if bK == 1 {
		h = c
		i = R
		j = S
		k = T
		l = U
		n = 0
		goto a
	}
	d = ax
	goto m
X:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f = a5
	z = a6
	A = a9
	al = a7
	am = a8
	goto Y
f:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aa
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ax = 0
	goto g
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = bg
	goto aa
ab:
	bi = m.G0
	an = bi - 16
	m.G0 = an
	o = base.B2i32(f == 0)
	B = an
	goto ac
ad:
	if o != 0 {
		E = z
		F = A
		G = o
		goto e
	}
	if f&3 != 0 {
		E = z
		F = A
		G = o
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk&31 != 12 {
		E = z
		F = A
		G = o
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ap = ao & -2
	V = ap
	C = ao
	D = ap
	goto ae
af:
	L = V
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 18085776 {
		ar = L
		goto ak
	}
	W = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if W != 0 {
		L = W
		goto av
	}
	X = W
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4019(m, D, 18085776)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		Z = X
		aa = C
		ab = D
		ac = 0
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	as = f + 20
	if C&1 == 0 {
		goto aw
	}
	N = as
ax:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(N+28))))
	if br&14336 == 6144 {
		au = N
		av = C
		aw = D
		goto ap
	}
	m.G0 = B + 16
	ax = N
	goto g
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	N = bq
	goto ax
am:
	m.StepsLeft = b - 1
	Fn4020(m, f, 16877298)
	a = m.M
	b = m.StepsLeft
	at = 1
	bt = m.G1
	if bt == at {
		Z = E
		aa = F
		ab = G
		ac = at
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bx = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	Y = bw
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16996176, B)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		Z = Y
		aa = av
		ab = aw
		ac = 2
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ay = d + 28
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	O = az
	p = ay
	q = az & 16384
	goto o
p:
	if q != 0 {
		P = O
		goto c
	}
	r = int32(uint32(O)>>11)&7 - 1
	goto q
r:
	switch r {
	case 0:
	case 1:
		ae = r
		goto v
	default:
		ag = r
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	bP = Fn8215(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bQ = m.G1
	if bQ == aA {
		h = c
		i = r
		j = p
		k = d
		l = q
		n = aA
		goto a
	}
	ad = bP
	goto u
w:
	m.StepsLeft = b - 1
	bT = Fn8232(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = c
		i = ae
		j = p
		k = d
		l = q
		n = 2
		goto a
	}
	af = bT
	goto x
z:
	m.StepsLeft = b - 1
	bX = Fn8233(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = c
		i = ag
		j = p
		k = d
		l = q
		n = 3
		goto a
	}
	aB = bX
	goto A
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aD = 448
	ah = base.B2i32(aC&aD != aD)
	s = aC
	goto C
D:
	if ah != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	g = aE
	t = base.B2i32(aE == 2)
	goto E
F:
	if t != 0 {
		u = s
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if b2 == g {
		u = s
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[73]))
	if b3 == g {
		u = s
		goto d
	}
	goto G
H:
	m.StepsLeft = b - 1
	b5 = Fn8294(m, g, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		h = c
		i = g
		j = s
		k = d
		l = t
		n = 4
		goto a
	}
	ai = b5
	goto I
J:
	if ai != 0 {
		goto b
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	aF = b8
	goto K
L:
	ca = u & 49151
	*(*uint16)(unsafe.Add(a, uint32(d+28))) = uint16(ca)
	I = int32(uint32(u)>>11)&7 - 1
	goto M
N:
	switch I {
	case 0:
	case 1:
		Q = c
		goto R
	default:
		aj = c
		goto U
	}
	goto O
P:
	m.StepsLeft = b - 1
	cd = Fn8215(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = c
		i = g
		j = I
		k = d
		l = t
		n = 5
		goto a
	}
	aG = cd
	goto Q
S:
	m.StepsLeft = b - 1
	ch = Fn8232(m, Q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = Q
		i = g
		j = I
		k = d
		l = t
		n = 6
		goto a
	}
	aH = ch
	goto T
V:
	m.StepsLeft = b - 1
	cl = Fn8233(m, aj)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = aj
		i = g
		j = I
		k = d
		l = t
		n = 7
		goto a
	}
	goto b
W:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	m.StepsLeft = b
	return int32(uint32(co)>>5)&14 | 1
}
func Fn8265(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, aY, c, T, U, o int32
	var V, aZ, a0, a1, a2, a3, a4, a5, e, a6, an, v, a7, a8, a9, ba int32
	var bb, w, bc, bd, be, bf, bg, f, x, y, ao, ap, bh, bi, bj, bk int32
	var bl, bm, bn, I, bo, bp, aq, p, z, bq, br, ar, as, W, A, B int32
	var bs, J, X, Y, bt, at, bu, bv, au, bw, av, bx, K, by, C, D int32
	var E, bz, aw, bA, bB, ax, ay, az, bC, bD, bE, Z, bF, bG, bH, aa int32
	var ab, ac, ad, bI, bJ, bK, bL, bM, bN, F, bO, bP, bQ, aA, bR, d int32
	var bS, aB, L, q, bT, r, bU, bV, bW, aC, bX, ae, bY, af, bZ, b0 int32
	var b1, ag, b2, ah, b3, b4, b5, aD, N, b6, aE, b7, ai, s, b8, aF int32
	var O, g, b9, aG, ca, aH, aI, aj, cb, cc, cd, ak, ce, aJ, P, cf int32
	var aK, al, aL, G, Q, R, cg, ch, ci, cj, aM, ck, S, cl, cm, cn int32
	var aN, co, am, cp, cq, cr, cs, ct, aO, h, i, j, k, l, n, cu int32
	var cv, cw, cx, cy, cz, H, cA, cB, cC int32
	_ = cq
	t = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	c = l0
	T = t
	U = t
	o = t
	V = t
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	e = t
k:
	a6 = m.G1
	an = 0
	if base.B2i32(a6 == an)|base.B2i32(e == an) != 0 {
		goto l
	}
	d = U
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	L = T
	q = V
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	r = L
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
s:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ae = r
u:
	bY = m.G1
	if bY == 0 {
		N = ae
		goto c
	}
	af = ae
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	ag = af
x:
	b2 = m.G1
	if b2 == 0 {
		N = ag
		goto c
	}
	ah = ag
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aD = ah
A:
	N = aD
c:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	ai = N
	s = q
C:
	b8 = m.G1
	if b8 == 0 {
		goto D
	}
	O = ai
	g = o
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	aj = O
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	ak = aj
I:
	ce = m.G1
	if ak != 0 {
		goto J
	}
	aJ = 1
K:
	if aJ == 0 {
		goto b
	}
	P = ak
d:
	cf = m.G1
	if cf == 0 {
		goto L
	}
	G = P
	Q = d
	R = g
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
O:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aM = c
Q:
	ck = m.G1
	if ck == 0 {
		goto b
	}
	S = aM
R:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aN = S
T:
	co = m.G1
	if co == 0 {
		goto b
	}
	am = aN
U:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
b:
	cs = m.G1
	if cs == 0 {
		goto W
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
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aU
	T = aY
	U = aV
	o = aW
	V = aX
	goto i
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = n
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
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
	e = a5
	goto k
l:
	v = 0
	a7 = m.G1
	if a7 == 2 {
		goto X
	}
	f = c
	x = v
	y = v
	ao = v
	ap = v
Y:
	bh = m.G1
	if bh == 2 {
		goto Z
	}
	I = v
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	p = ao
	z = ap
ac:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	W = x
	A = y
	B = p
ae:
	bs = m.G1
	if bs == 0 {
		goto af
	}
	Y = W
ag:
	bt = m.G1
	at = 0
	if base.B2i32(bt == at)|base.B2i32(I == at) != 0 {
		goto ah
	}
ai:
	bv = m.G1
	if bv == 0 {
		goto aj
	}
	au = Y
ak:
	bw = m.G1
	if bw == 0 {
		goto al
	}
	C = au
	D = A
	E = B
e:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(I == 1) != 0 {
		goto am
	}
an:
	bB = m.G1
	if bB == 0 {
		goto ao
	}
	ax = C
	ay = D
	az = E
ap:
	bC = m.G1
	if bC == 0 {
		goto aq
	}
	Z = ax
ar:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(I == 2) != 0 {
		goto as
	}
at:
	bH = m.G1
	if bH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G1
	if bR == 1 {
		h = c
		i = T
		j = U
		k = o
		l = V
		n = 0
		goto a
	}
	d = aA
	goto m
X:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f = bc
	x = bd
	y = bg
	ao = be
	ap = bf
	goto Y
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ab
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aA = 0
	goto g
Z:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	I = bn
	goto aa
ab:
	bp = m.G0
	aq = bp - 16
	m.G0 = aq
	p = base.B2i32(f == 0)
	z = aq
	goto ac
ad:
	if p != 0 {
		C = x
		D = y
		E = p
		goto e
	}
	if f&3 != 0 {
		C = x
		D = y
		E = p
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br&31 != 12 {
		C = x
		D = y
		E = p
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	as = ar & -2
	W = as
	A = ar
	B = as
	goto ae
af:
	J = W
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 18085776 {
		au = J
		goto ak
	}
	X = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if X != 0 {
		J = X
		goto av
	}
	Y = X
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4019(m, B, 18085776)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aa = Y
		ab = A
		ac = B
		ad = 0
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	av = f + 20
	if A&1 == 0 {
		goto aw
	}
	K = av
ax:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(K+28))))
	if by&14336 == 6144 {
		ax = K
		ay = A
		az = B
		goto ap
	}
	m.G0 = z + 16
	aA = K
	goto g
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	K = bx
	goto ax
am:
	m.StepsLeft = b - 1
	Fn4020(m, f, 16877298)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bA = m.G1
	if bA == aw {
		aa = C
		ab = D
		ac = E
		ad = aw
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bE = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	Z = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16996176, z)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aa = Z
		ab = ay
		ac = az
		ad = 2
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	L = aB & 16384
	q = aB
	goto o
p:
	if L != 0 {
		N = L
		goto c
	}
	r = int32(uint32(q)>>11)&7 - 1
	goto q
r:
	switch r {
	case 0:
	case 1:
		af = r
		goto v
	default:
		ah = r
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	bW = Fn8215(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		h = c
		i = r
		j = d
		k = o
		l = q
		n = aC
		goto a
	}
	ae = bW
	goto u
w:
	m.StepsLeft = b - 1
	b0 = Fn8232(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = af
		j = d
		k = o
		l = q
		n = 2
		goto a
	}
	ag = b0
	goto x
z:
	m.StepsLeft = b - 1
	b4 = Fn8233(m, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = ah
		j = d
		k = o
		l = q
		n = 3
		goto a
	}
	aD = b4
	goto A
B:
	aE = d + 24
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	ai = b7 & 511
	s = aE
	goto C
D:
	if ai != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	O = base.B2i32(aF == 2)
	g = aF
	goto E
F:
	if O != 0 {
		P = O
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[72]))
	ca = base.B2i32(g == aG)
	if g == aG {
		P = ca
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[73]))
	aI = base.B2i32(g == aH)
	if g == aH {
		P = aI
		goto d
	}
	aj = aI
	goto G
H:
	m.StepsLeft = b - 1
	cc = Fn8294(m, g, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = c
		i = aj
		j = d
		k = g
		l = s
		n = 4
		goto a
	}
	ak = cc
	goto I
J:
	aJ = ce
	goto K
L:
	aK = d + 28
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = al & 49151
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aL)
	G = int32(uint32(al)>>11)&7 - 1
	Q = al
	R = aL
	goto M
N:
	switch G {
	case 0:
	case 1:
		S = c
		goto R
	default:
		am = c
		goto U
	}
	goto O
P:
	m.StepsLeft = b - 1
	ci = Fn8215(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = c
		i = G
		j = Q
		k = R
		l = s
		n = 5
		goto a
	}
	aM = ci
	goto Q
S:
	m.StepsLeft = b - 1
	cm = Fn8232(m, S)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = S
		i = G
		j = Q
		k = R
		l = s
		n = 6
		goto a
	}
	aN = cm
	goto T
V:
	m.StepsLeft = b - 1
	cq = Fn8233(m, am)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = am
		i = G
		j = Q
		k = R
		l = s
		n = 7
		goto a
	}
	goto b
W:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = 1
	m.StepsLeft = b
	return ct<<(uint(aO)%32)&1022 | aO
}
func Fn8291(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, a8, a9, ba, bb, bc, l, bd, be, bf, bg, S, s, ai, aj, bh int32
	var bi, bj, bk, bl, bm, bn, n, bo, ak, al, F, G, t, bp, am, an int32
	var T, bq, ao, ap, br, bs, bt, bu, bv, U, bw, aq, bx, by, bz, bA int32
	var bB, bC, bD, ar, bE, as, bF, H, bG, at, au, bH, bI, e, bJ, av int32
	var aw, ax, bK, ay, bL, bM, bN, bO, bP, bQ, bR, V, bS, bT, bU, W int32
	var bV, X, bW, az, bX, aA, b, bY, I, bZ, aB, aC, Y, b0, aD, b1 int32
	var b2, b3, b4, b5, Z, b6, aE, b7, b8, b9, ca, cb, cc, cd, aF, ce int32
	var aG, cf, J, cg, aH, aI, ch, ci, f, cj, aJ, aK, aL, ck, aM, cl int32
	var cm, cn, co, cp, cq, cr, aa, cs, ct, cu, ab, aN, cv, ac, cw, aO int32
	var cx, aP, d, cy, K, cz, aQ, aR, aS, ad, cA, cB, cC, ae, cD, i int32
	var u, cE, cF, aT, cG, cH, L, cI, cJ, cK, aU, v, cL, w, x, y int32
	var z, cM, cN, cO, cP, cQ, cR, o, cS, cT, cU int32
	var aV, cV, cW, aW, aX, aY, aZ, af, N, a0, p, O, a1, P, A, cX int64
	var cY, j, a2, a3, g, a4, ag, cZ, a5, q, r, Q, B, c0, c1, k int64
	var a6, a7, h, ah, C, D, E int64
	R = 0
	aV = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	S = l0
	s = l1
	ai = R
	aj = R
	aW = aV
	aX = aV
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	n = R
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	F = S
	G = ai
	t = aj
	af = aW
	N = aX
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	T = F
	P = af
	A = N
o:
	bq = m.G1
	ao = 0
	if base.B2i32(bq == ao)|base.B2i32(n == ao) != 0 {
		goto p
	}
	X = T
q:
	bW = m.G1
	if bW == 0 {
		b = X
		q = P
		r = A
		goto f
	}
	az = X
	a4 = P
	ag = A
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	aA = az
	a5 = a4
t:
	b = aA
	q = a5
	r = ag
f:
	bY = m.G1
	if bY != 0 {
		goto u
	}
	I = base.B2i32(q&1 == 0)
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	Y = I
	B = q
x:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	ac = Y
z:
	cw = m.G1
	if cw == 0 {
		d = ac
		C = B
		goto g
	}
	aO = ac
	ah = B
A:
	cx = m.G1
	if cx != 0 {
		goto B
	}
	aP = base.I32_wrap_i64(ah)
C:
	d = aP
	C = ah
g:
	cy = m.G1
	if cy == 0 {
		goto D
	}
	K = G
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	ad = K
G:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	ae = b
I:
	cD = m.G1
	if cD == 0 {
		v = ae >> 1
		goto b
	}
	i = ae
	u = ad
c:
	cE = m.G1
	if cE == 0 {
		goto J
	}
K:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
	L = u
M:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	aU = L
O:
	v = aU
b:
	cL = m.G1
	if cL == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l)+12))
	cW = *(*int64)(unsafe.Add(a, uint32(l)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bd
	s = bg
	ai = be
	aj = bf
	aW = cV
	aX = cW
	goto i
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = z
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = t
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 32
	m.StepsLeft = c
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	n = bn
	goto k
l:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	aY = *(*int64)(unsafe.Add(a, uint32(S)))
	aZ = aY & 1
	F = base.B2i32(aZ == 0)
	G = ak
	t = al
	af = aZ
	N = aY
	goto m
n:
	if F != 0 {
		az = F
		a4 = af
		ag = N
		goto r
	}
	a0 = 1
	p = N >> (uint(a0) % 64)
	O = *(*int64)(unsafe.Add(a, uint32(s)))
	if base.I32_wrap_i64(O&a0) != 0 {
		goto Q
	}
	am = base.B2i32(2147483647 < uint64(p+1073741824))
	if am == 0 {
		goto R
	}
	T = am
	P = O
	A = p
	goto o
Q:
	a1 = O >> 1
	v = base.B2i32(a1 < p) - base.B2i32(p < a1)
	goto b
R:
	an = 1
	b = base.I32_wrap_i64(p)<<(uint(an)%32) | an
	q = O
	r = p
	goto f
p:
	ap = 0
	br = m.G1
	if br == 2 {
		goto S
	}
	j = A
	aq = ap
	a2 = 0
T:
	bx = m.G1
	if bx == 2 {
		goto U
	}
	ar = ap
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	H = aq
	g = a2
X:
	bG = m.G1
	at = 0
	if base.B2i32(bG == at)|base.B2i32(ar == at) != 0 {
		goto Y
	}
	e = H
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		w = T
		x = s
		y = G
		D = P
		E = A
		z = 0
		goto a
	}
	X = W
	goto q
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bv)))
	cX = *(*int64)(unsafe.Add(a, uint32(U)))
	cY = *(*int64)(unsafe.Add(a, uint32(U)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	j = cX
	aq = bw
	a2 = cY
	goto T
ab:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = g
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	W = 0
	goto d
U:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ar = bD
	goto V
W:
	if !(uint64(j+1073741824) <= 2147483647) {
		a3 = j >> 63
		bF = *(*int32)(unsafe.Add(a, _consts[2]))
		H = bF
		g = a3 ^ j - a3
		goto X
	}
	as = 1
	W = base.I32_wrap_i64(j)<<(uint(as)%32) | as
	goto d
Y:
	au = 1
	m.StepsLeft = c - 1
	bH = Fn3252(m, H, 2, au)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == au {
		goto ab
	}
	e = bH
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av&16384 != 0 {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = g
	if 4294967296 <= uint64(g) {
		goto ad
	}
	ay = base.B2i32(base.I32_wrap_i64(g) != 0)
ae:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ay
af:
	if j < 0 {
		goto ag
	}
ah:
	W = e
	goto d
ac:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = g
	if base.I32_wrap_i64(g) != 0 {
		goto ai
	}
	aw = 0
aj:
	if 4294967296 <= uint64(g) {
		goto ak
	}
	ax = aw
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = av&-16744449 | ax
	goto af
ai:
	aw = 32768
	goto aj
ak:
	ax = 65536
	goto al
ad:
	ay = 2
	goto ae
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bL & -8193
	goto ah
s:
	cZ = *(*int64)(unsafe.Add(a, uint32(s)))
	aA = base.I32_wrap_i64(ag)
	a5 = cZ
	goto t
u:
	I = s
	goto v
w:
	if I != 0 {
		aO = I
		ah = q
		goto A
	}
	Q = q >> 1
	aB = base.B2i32(2147483647 < uint64(Q+1073741824))
	if aB != 0 {
		Y = aB
		B = Q
		goto x
	}
	aC = 1
	d = base.I32_wrap_i64(Q)<<(uint(aC)%32) | aC
	C = Q
	goto g
y:
	aD = 0
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	k = B
	aE = aD
	a6 = 0
an:
	b7 = m.G1
	if b7 == 2 {
		goto ao
	}
	aF = aD
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	J = aE
	h = a6
ar:
	cg = m.G1
	aH = 0
	if base.B2i32(cg == aH)|base.B2i32(aF == aH) != 0 {
		goto as
	}
	f = J
at:
	cj = m.G1
	if cj == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cv = m.G1
	if cv == aN {
		w = b
		x = Y
		y = G
		D = B
		E = r
		z = aN
		goto a
	}
	ac = ab
	goto z
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	c0 = *(*int64)(unsafe.Add(a, uint32(Z)))
	c1 = *(*int64)(unsafe.Add(a, uint32(Z)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	k = c0
	aE = b6
	a6 = c1
	goto an
av:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = h
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	ab = 0
	goto e
ao:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aF = cd
	goto ap
aq:
	if !(uint64(k+1073741824) <= 2147483647) {
		a7 = k >> 63
		cf = *(*int32)(unsafe.Add(a, _consts[2]))
		J = cf
		h = a7 ^ k - a7
		goto ar
	}
	aG = 1
	ab = base.I32_wrap_i64(k)<<(uint(aG)%32) | aG
	goto e
as:
	aI = 1
	m.StepsLeft = c - 1
	ch = Fn3252(m, J, 2, aI)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == aI {
		goto av
	}
	f = ch
	goto at
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ&16384 != 0 {
		goto aw
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(ck))) = h
	if 4294967296 <= uint64(h) {
		goto ax
	}
	aM = base.B2i32(base.I32_wrap_i64(h) != 0)
ay:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aM
az:
	if k < 0 {
		goto aA
	}
aB:
	ab = f
	goto e
aw:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto aC
	}
	aK = 0
aD:
	if 4294967296 <= uint64(h) {
		goto aE
	}
	aL = aK
aF:
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ&-16744449 | aL
	goto az
aC:
	aK = 32768
	goto aD
aE:
	aL = 65536
	goto aF
ax:
	aM = 2
	goto ay
aA:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cl & -8193
	goto aB
B:
	aP = aO
	goto C
D:
	if b&d&1 == 0 {
		K = base.B2i32(b == 0)
		goto E
	}
	if b < d {
		v = -1
		goto b
	}
	v = base.B2i32(d < b)
	goto b
F:
	if K != 0 {
		i = b
		u = K
		goto c
	}
	aQ = b & 3
	if aQ != 0 {
		i = b
		u = aQ
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = base.B2i32(aR&31 != 10)
	if aR&31 != 10 {
		i = b
		u = aS
		goto c
	}
	ad = aS
	goto G
H:
	m.StepsLeft = c - 1
	cB = Fn3303(m, b, d)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		w = b
		x = d
		y = ad
		D = C
		E = r
		z = 2
		goto a
	}
	ae = cB
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	goto K
L:
	aT = 1
	m.StepsLeft = c - 1
	cG = Fn8625(m, i, 135, aT, t)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == aT {
		w = i
		x = d
		y = u
		D = C
		E = r
		z = 3
		goto a
	}
	L = cG
	goto M
N:
	m.StepsLeft = c - 1
	cJ = Fn3263(m, L, i, d)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		w = i
		x = d
		y = L
		D = C
		E = r
		z = 4
		goto a
	}
	aU = cJ
	goto O
P:
	m.G0 = t + 16
	m.StepsLeft = c
	return v
}
func Fn8390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP, aQ, aR, c, D, ab int32
	var t, u, ac, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ad, o, e int32
	var a1, a2, ae, af, v, N, f, a3, E, O, P, a4, ag, a5, a6, w int32
	var a7, ah, a8, F, p, G, a9, Q, ba, bb, bc, bd, be, ai, bf, bg int32
	var H, aj, bh, bi, bj, bk, bl, bm, bn, ak, bo, al, g, am, bp, bq int32
	var br, an, bs, bt, R, bu, ao, bv, bw, bx, by, bz, bA, bB, ap, bC int32
	var bD, bE, aq, ar, bF, as, bG, bH, I, bI, at, bJ, bK, bL, bM, bN int32
	var au, bO, bP, J, av, bQ, S, bR, bS, bT, bU, bV, bW, bX, bY, aw int32
	var bZ, b0, T, b1, ax, b2, b3, U, b4, b5, b6, b7, b8, b9, ay, ca int32
	var cb, cc, az, cd, V, ce, W, aA, cf, cg, aB, ch, ci, x, y, z int32
	var cj, ck, cl, K, cm, cn, q, A, B, C, co, cp, cq, aC, X, Y int32
	var Z, cr, cs, L, ct, cu, cv, aD, aE, aF, aG, cw, cx, aa, cy, cz int32
	var cA, h, i, j, k, l, cB, cC, cD, cE, cF, cG, r, cH, cI, cJ int32
	s = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	c = l0
	D = l1
	ab = s
	t = s
	u = s
	ac = s
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	d = s
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	o = ab
	e = ac
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	v = o
	N = t
	f = u
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	P = N
p:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(d == ag) != 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	w = P
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	p = c
	G = v
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	as = G
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	I = as
z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	V = I
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	x = V
	y = w
	z = f
D:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	K = p
F:
	cm = m.G1
	if cm == 0 {
		goto G
	}
	q = K
	A = x
	B = y
	C = z
b:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	aC = q
	X = A
	Y = B
	Z = C
K:
	cr = m.G1
	if cr == 0 {
		goto L
	}
	L = aC
M:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	aD = L
	aE = X
	aF = Y
	aG = Z
Q:
	cw = m.G1
	if cw == 0 {
		goto R
	}
	aa = aD
S:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aM
	D = aR
	ab = aN
	t = aO
	u = aP
	ac = aQ
	goto h
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = l
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = aY
	goto j
k:
	a0 = m.G0
	ad = a0 - 16
	m.G0 = ad
	o = base.B2i32(c == 0)
	e = ad
	goto l
m:
	if o != 0 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	if c&3 != 0 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 12 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = ae & -2
	v = af
	N = af
	f = ae
	goto n
o:
	E = N
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 18087952 {
		w = E
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if O != 0 {
		E = O
		goto W
	}
	P = O
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, v, 18087952)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		h = c
		i = v
		j = P
		k = f
		l = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = c + 20
	if f&1 == 0 {
		goto X
	}
	F = ah
Y:
	if F == 0 {
		aC = F
		X = v
		Y = w
		Z = f
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	p = F
	G = e + 12
	goto v
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = a8
	goto Y
w:
	Q = 0
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	H = G
	aj = Q
aa:
	bh = m.G1
	if bh == 2 {
		goto ab
	}
	ak = Q
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
	g = aj
	am = Q
ae:
	bp = m.G1
	if bp == 0 {
		goto af
	}
ag:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(ak == an) != 0 {
		goto ah
	}
	R = g
ai:
	bu = m.G1
	if bu == 0 {
		goto aj
	}
ak:
	ao = R
al:
	bv = m.G1
	if bv == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bF = m.G1
	if bF == ar {
		h = p
		i = G
		j = w
		k = f
		l = ar
		goto a
	}
	as = aq
	goto x
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	H = bf
	aj = bg
	goto aa
an:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = g
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	aq = 0
	goto c
ab:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = bn
	goto ac
ad:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	g = al
	am = base.B2i32(al == 0)
	goto ae
af:
	if am != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bq&31 == 5 {
		ao = g
		goto al
	}
d:
	goto ag
ah:
	m.StepsLeft = b - 1
	bs = Fn6094(m, g, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto an
	}
	R = bs
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(H))) = R
	goto ak
am:
	aq = ao
	goto c
y:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = bH
	goto z
A:
	at = 0
	bJ = m.G1
	if bJ == 2 {
		goto ao
	}
	J = I
	av = at
ap:
	bQ = m.G1
	if bQ != 0 {
		goto aq
	}
	S = 0
ar:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto as
	}
	aw = at
at:
	if base.B2i32(bR == 0)|base.B2i32(aw == 0) != 0 {
		goto au
	}
	T = J
av:
	b1 = m.G1
	if b1 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		h = p
		i = I
		j = w
		k = f
		l = 2
		goto a
	}
	V = az
	goto B
ax:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	az = 0
	goto e
ao:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	bP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	J = bO
	av = bP
	goto ap
aq:
	S = av
	goto ar
as:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aw = bY
	goto at
au:
	m.StepsLeft = b - 1
	bZ = Fn3568(m, J)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ax
	}
	T = bZ
	goto av
aw:
	if T < 0 {
		U = S
		goto f
	}
	ax = T & 16777215
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	if b2 <= ax {
		U = 0
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[13])))
	U = b3
f:
	az = U
	goto e
C:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = W + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if cf&32 != 0 {
		goto ay
	}
	aB = aA
az:
	ch = *(*int32)(unsafe.Add(a, uint32(W+12)))
	ci = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = ci
	y = ch
	z = aB
	goto D
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cg
	goto az
E:
	m.StepsLeft = b - 1
	ck = Fn8357(m, p, z, y, x)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = p
		i = x
		j = y
		k = z
		l = 3
		goto a
	}
	K = ck
	goto F
G:
	cn = base.B2i32(K == -1)
	if K == -1 {
		aD = cn
		aE = x
		aF = y
		aG = z
		goto Q
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return D
H:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16783904)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = q
		i = A
		j = B
		k = C
		l = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	L = cs
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16826287, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = L
		i = X
		j = Y
		k = Z
		l = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cx = *(*int32)(unsafe.Add(a, _consts[74]))
	aa = cx
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16901110, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = aa
		i = aE
		j = aF
		k = aG
		l = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8641(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, V, W, X, Y, j, Z, aa, ab, ac, e, w, x, y, ad int32
	var ae, af, ag, ah, ai, aj, p, ak, al, f, z, A, B, am, C, D int32
	var an, ao, ap, q, c, r, k, aq, E, ar, as, s, at, F, G, au int32
	var d, g, av, H, aw, ax, ay, az, I, J, aA, aB, aC, aD, aE, aF int32
	var aG, aH, K, L, aI, aJ, N, aK, O, aL, aM, aN, aO, l, aP, t int32
	var aQ, P, u, v, Q, aR, h, aS, aT, n, aU, R, S, T, aV, aW int32
	var aX, aY, aZ, a0, o, a1, a2, a3 int32
	i = 0
	U = m.G1
	if U == 2 {
		goto g
	}
	e = l0
	w = i
	x = i
	y = i
h:
	ad = m.G1
	if ad == 2 {
		goto i
	}
	p = i
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	c = w
	r = x
	k = y
l:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(p == E) != 0 {
		goto m
	}
	s = r
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	d = e
	g = s
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = Z
	w = aa
	x = ac
	y = ab
	goto h
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = T
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	m.StepsLeft = b
	return 0
i:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	p = aj
	goto j
k:
	al = m.G0
	f = al + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 10
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = z
	A = 12
	B = e + A
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = am
	C = *(*int32)(unsafe.Add(a, uint32(e+28)))
	D = *(*int32)(unsafe.Add(a, uint32(C+16)))
	an = *(*int32)(unsafe.Add(a, uint32(D+44)))
	ao = *(*int32)(unsafe.Add(a, uint32(C+A)))
	if an == ao {
		goto t
	}
	q = z
u:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = q
	c = f
	r = q
	k = B
	goto l
t:
	ap = *(*int32)(unsafe.Add(a, uint32(D+48)))
	q = ap
	goto u
m:
	m.StepsLeft = b - 1
	ar = Fn4592(m, 24600)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		R = e
		S = r
		T = 0
		goto d
	}
	s = ar
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	F = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	G = c + 8
	*(*int32)(unsafe.Add(a, uint32(G))) = 4702
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 4703
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d = G
	g = au
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = 2
	H = d + 12
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if aw == 0 {
		goto v
	}
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	switch ay {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
e:
	aB = *(*int32)(unsafe.Add(a, _consts[45]))
	if aB == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[43]))
	if aC != g {
		goto b
	}
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.G1 = 0
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if uint32(aG) < uint32(aE) {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = 2
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 1
	K = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = K
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if L != 0 {
		goto B
	}
	N = K
C:
	aK = *(*int32)(unsafe.Add(a, _consts[45]))
	if aK == 0 {
		goto b
	}
	if N == g {
		goto z
	}
b:
	O = 1
	aL = m.G1
	if aL == O {
		R = d
		S = g
		T = O
		goto d
	}
	goto r
v:
	ax = m.G0
	*(*int32)(unsafe.Add(a, uint32(H))) = ax
	goto w
f:
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	goto e
y:
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if I == 0 {
		goto e
	}
	J = I
	goto f
x:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	J = az
	goto f
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, _consts[43]))
	N = aJ
	goto C
s:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = m.G0
	t = aP - 16
	m.G0 = t
	if l == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aQ != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn9849(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = t + 16
	m.G0 = c - -64
	m.StepsLeft = b
	return aO
D:
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	if P == 0 {
		goto E
	}
	h = P
F:
	if h == 0 {
		n = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	if aS != 0 {
		n = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aT, l)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	aU = Fn4448(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aU, l)
	a = m.M
	b = m.StepsLeft
	goto c
E:
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	v = 0
	if u == v {
		n = v
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if Q == 0 {
		n = v
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	h = aR
	goto F
}
func Fn8777(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aO, aP, aQ, aR, aS, w, aT, aU, aV, aW, x, al, am, Q, aX int32
	var aY, aZ, a0, a1, a2, a3, o, a4, an, R, y, S, i, a5, c, a6 int32
	var p, ao, q, ap, a7, T, aq, z, r, A, ar, B, C, s, a8, as int32
	var e, a9, ba, U, bb, at, au, av, bc, d, bd, t, aw, u, ax, be int32
	var V, ay, D, j, W, E, F, G, bf, X, H, bg, bh, az, Y, aA int32
	var aB, bi, f, g, h, bj, aC, aD, bk, bl, bm, bn, bo, Z, bp, bq int32
	var br, I, aa, ab, bs, bt, bu, bv, bw, bx, by, ac, bz, aE, bA, bB int32
	var ad, bC, aF, bD, bE, aG, aH, bF, bG, bH, bI, bJ, bK, ae, bL, bM int32
	var bN, bO, bP, k, l, n, bQ, aI, aJ, bR, bS, bT, bU, bV, af, bW int32
	var bX, bY, J, ag, ah, bZ, b0, b1, b2, b3, b4, b5, ai, b6, aK, b7 int32
	var b8, aj, b9, aL, ca, cb, aM, aN, cc, cd, ce, cf, cg, ch, ak, ci int32
	var cj, ck, cl, cm, K, L, N, O, cn, co, cp, cq, cr, cs, P, ct int32
	var cu, cv int32
	v = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	x = l0
	al = v
	am = v
	Q = v
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	o = v
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	y = x
	S = al
	i = am
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	B = y
	C = S
	s = Q
m:
	a8 = m.G1
	as = 0
	if base.B2i32(a8 == as)|base.B2i32(o == as) != 0 {
		goto n
	}
	U = B
o:
	bb = m.G1
	if bb == 0 {
		Y = U
		aA = C
		aB = s
		goto p
	}
	at = U
	au = C
	av = s
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	E = at
	F = au
	G = av
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	az = E
u:
	Y = az
	aA = F
	aB = G
p:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	f = Y
	g = aA
	h = aB
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	k = f
	l = g
	n = h
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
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
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = aT
	al = aW
	am = aU
	Q = aV
	goto g
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = O
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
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
	o = a3
	goto i
j:
	an = m.G0
	R = an - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = x
	y = base.B2i32(x != 10)
	S = an
	i = R
	goto k
l:
	if y != 0 {
		at = y
		au = S
		av = Q
		goto q
	}
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ao & 2147418113
	if q == 858980353 {
		f = p
		g = q
		h = c
		goto a
	}
	if q == 1145307137 {
		f = p
		g = q
		h = c
		goto a
	}
	if ao&2 == 0 {
		goto C
	}
	z = p
	r = q
D:
	if r == 858980353 {
		f = z
		g = r
		h = c
		goto a
	}
	if r == 1145307137 {
		f = z
		g = r
		h = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z-4)))
	ar = base.B2i32(A == 0)
	if A == 0 {
		f = A
		g = ar
		h = c
		goto a
	}
	B = A
	C = ar
	s = c
	goto m
C:
	ap = p
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	T = a7 & -4
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq&2 == 0 {
		ap = T
		goto E
	}
	z = T
	r = aq & 2147418113
	goto D
n:
	e = 0
	m.StepsLeft = b - 1
	a9 = Fn8776(m, s, B, e, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		K = B
		L = C
		N = s
		O = e
		goto c
	}
	U = a9
	goto o
r:
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	bd = *(*int32)(unsafe.Add(a, uint32(d+8)))
	t = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aw & 2147418113
	if u == 858980353 {
		k = t
		l = u
		n = d
		goto b
	}
	if u == 1145307137 {
		k = t
		l = u
		n = d
		goto b
	}
	if aw&2 == 0 {
		goto F
	}
	D = t
	j = u
G:
	if j == 858980353 {
		k = D
		l = j
		n = d
		goto b
	}
	if j == 1145307137 {
		k = D
		l = j
		n = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if W == 0 {
		k = W
		l = j
		n = d
		goto b
	}
	E = W
	F = i + 4
	G = d
	goto s
F:
	ax = t
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	V = be & -4
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if ay&2 == 0 {
		ax = V
		goto H
	}
	D = V
	j = ay & 2147418113
	goto G
t:
	X = 1
	H = 0
	m.StepsLeft = b - 1
	bg = Fn8776(m, G, E, X, F, H, H, H, H)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == X {
		K = E
		L = F
		N = G
		O = X
		goto c
	}
	az = bg
	goto u
v:
	m.G0 = i + 16
	m.StepsLeft = b
	return Y
w:
	aC = 2
	aD = 0
	bk = m.G1
	if bk == aC {
		goto I
	}
	I = 16845497
	aa = aC
	ab = aD
J:
	bs = m.G1
	if bs == 2 {
		goto K
	}
	ac = aD
L:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(ac == aE) != 0 {
		goto M
	}
	ad = I
N:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(ac == 1) != 0 {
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
		K = f
		L = g
		N = h
		O = 2
		goto c
	}
	goto x
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	br = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	I = bp
	aa = bq
	ab = br
	goto J
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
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
	ac = by
	goto L
M:
	m.StepsLeft = b - 1
	bA = Fn8854(m, I, aa, ab)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aG = I
		aH = 0
		goto d
	}
	ad = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn4122(m, ad)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bD = m.G1
	if bD == aF {
		aG = ad
		aH = aF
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
	aI = 2
	aJ = 0
	bR = m.G1
	if bR == aI {
		goto S
	}
	J = 16845497
	ag = aI
	ah = aJ
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	ai = aJ
V:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(ai == aK) != 0 {
		goto W
	}
	aj = J
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ai == 1) != 0 {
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
		K = k
		L = l
		N = n
		O = 3
		goto c
	}
	goto A
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	bX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	J = bW
	ag = bX
	ah = bY
	goto T
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aN
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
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
	ai = b5
	goto V
W:
	m.StepsLeft = b - 1
	b7 = Fn8854(m, J, ag, ah)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aM = J
		aN = 0
		goto e
	}
	aj = b7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4122(m, aj)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ca = m.G1
	if ca == aL {
		aM = aj
		aN = aL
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
func Fn8851(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aO, aP, aQ, aR, aS, n, aT, aU, aV, aW, aX, ad, ae, af, ag int32
	var ah, aY, aZ, a0, a1, a2, a3, a4, s, a5, a6, ai, E, aj, ak, al int32
	var am, an, ao, F, ap, aq, ar, G, as, H, t, c, I, J, K, d int32
	var a7, u, o, at, au, L, a8, N, a9, av, O, e, P, v, p, w int32
	var aw, ax, Q, R, S, T, ba, ay, az, k, aA, q, bb, bc, aB, x int32
	var l, bd, aC, aD, be, bf, y, bg, bh, U, z, aE, aF, aG, aH, aI int32
	var A, V, B, bi, bj, aJ, C, D, bk, W, bl, bm, aK, X, aL, aM int32
	var aN, bn, f, g, h, i, bo, bp, bq, Y, Z, aa, ab, ac, br, bs int32
	var bt, bu, bv, bw, r, bx, by, bz int32
	j = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	ad = j
	ae = j
	af = j
	ag = j
	ah = j
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	s = j
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	t = ad
	c = ae
	I = af
	J = j
	K = ag
	d = ah
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	S = t
	T = I
l:
	ba = m.G1
	if J != 0 {
		goto m
	}
	ay = 1
n:
	if ay != 0 {
		goto o
	}
	aI = S
	A = c
	V = T
	B = d
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	C = aI
	D = A
r:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	aK = C
t:
	X = aK
	aL = D
	aM = V
	aN = B
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	f = X
	g = aL
	h = aM
	i = aN
a:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
x:
	bq = m.G1
	if bq == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ad = aT
	ae = aU
	af = aV
	ag = aX
	ah = aW
	goto f
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ac
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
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
	s = a4
	goto h
i:
	a6 = m.G0
	ai = 16
	E = a6 - ai
	m.G0 = E
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+ai)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = 0
	ao = base.B2i32(am&128 == an)
	if ao == an {
		goto z
	}
	G = al
	as = ao
	H = am
A:
	t = G
	c = G
	I = as
	J = H & 2
	K = E
	d = H
	goto j
z:
	F = ak + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = aq & 128
	if ar != 0 {
		F = F + 28
		goto B
	}
	G = ap
	as = ar
	H = aq
	goto A
k:
	if J == 0 {
		goto C
	}
	av = t
	O = I
D:
	e = *(*int32)(unsafe.Add(a, uint32(av-8)))
	if e == 0 {
		f = e
		g = c
		h = O
		i = d
		goto a
	}
	if e&3 != 0 {
		f = e
		g = c
		h = O
		i = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P&31 != 26 {
		f = e
		g = c
		h = P
		i = d
		goto a
	}
	v = int32(uint32(P)>>12)&31 - 1
	switch v {
	case 0:
		Q = e
		R = v
	case 1:
		goto E
	default:
		f = e
		g = c
		h = v
		i = d
		goto a
	}
c:
	S = Q
	T = R
	goto l
C:
	u = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if o == 0 {
		L = o
		goto d
	}
	if o&3 != 0 {
		L = o
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	au = base.B2i32(at&127007 == 4122)
	if at&127007 == 4122 {
		Q = u
		R = au
		goto c
	}
	L = au
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(u-4)))
	N = a8 & -4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a9&2 == 0 {
		u = N
		goto F
	}
	av = N
	O = L
	goto D
E:
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if p == 0 {
		f = p
		g = c
		h = v
		i = d
		goto a
	}
	w = p & 3
	if w != 0 {
		f = p
		g = c
		h = w
		i = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = base.B2i32(aw&127007 != 4122)
	if aw&127007 != 4122 {
		f = ax
		g = c
		h = w
		i = d
		goto a
	}
	Q = ax
	R = w
	goto c
m:
	ay = ba
	goto n
o:
	az = S
	k = c
	aA = T
	q = d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto H
	}
	x = az
	l = aA
I:
	bd = m.G1
	aC = 0
	if base.B2i32(bd == aC)|base.B2i32(s == aC) != 0 {
		goto J
	}
	y = x
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
	aF = y
	aG = k
	aH = q
M:
	aI = aF
	A = aG
	V = l
	B = aH
	goto p
H:
	if q&4 != 0 {
		goto N
	}
	aB = 0
O:
	x = aB
	l = k - 8
	goto I
N:
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aB = bc
	goto O
J:
	aD = 0
	m.StepsLeft = b - 1
	be = Fn8852(m, l, aD, x)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		Y = x
		Z = k
		aa = l
		ab = q
		ac = aD
		goto b
	}
	y = be
	goto K
L:
	if y != 0 {
		X = y
		aL = k
		aM = l
		aN = q
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k-4)))
	U = bh & -4
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	aE = base.B2i32(z&2 == 0)
	if z&2 == 0 {
		az = aE
		k = U
		aA = l
		q = z
		goto G
	}
	aF = aE
	aG = U
	aH = z
	goto M
q:
	if B&4 != 0 {
		goto P
	}
	aJ = 0
Q:
	C = aJ
	D = A - 8
	goto r
P:
	bj = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aJ = bj
	goto Q
s:
	W = 1
	m.StepsLeft = b - 1
	bl = Fn8852(m, D, W, C)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == W {
		Y = C
		Z = D
		aa = V
		ab = B
		ac = W
		goto b
	}
	aK = bl
	goto t
v:
	m.G0 = K + 16
	m.StepsLeft = b
	return X
w:
	m.StepsLeft = b - 1
	Fn4013(m, 16882433, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		Y = f
		Z = g
		aa = h
		ab = i
		ac = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, ap, aq, ar, as, at, au, B, av, aw, C, D, E, F, e, f int32
	var G, H, I, J, ax, K, ay, L, N, O, P, Q, i, R, j, k int32
	var S, l, n, az, o, T, U, p, q, c, V, r, s, g, aA, aB int32
	var aC, aD, t, u, W, X, d, Y, Z, v, aa, w, x, ab, ac, y int32
	var ad, ae, aE, af, ag, aF, aG, aH, aI, aJ, aK, aL, ah, aM, aN, aO int32
	var aP, aQ, aR, aS, ai, aT, aU, aj, ak, z, aV, al, am, aW, aX, aY int32
	var aZ, a0, a1, a2, an, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be int32
	var A, h int64
	ao = m.G1
	if ao == 2 {
		goto b
	}
	B = 0
c:
	av = m.G1
	if av == 0 {
		goto d
	}
e:
	aE = m.G1
	af = 0
	if base.B2i32(aE == af)|base.B2i32(B == af) != 0 {
		goto f
	}
g:
	a9 = m.G1
	if a9 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	m.StepsLeft = b
	return 0
b:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	B = au
	goto c
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = 8
	D = *(*int32)(unsafe.Add(a, uint32(aw+C)))
	E = *(*int32)(unsafe.Add(a, uint32(D+C)))
	F = 16
	e = *(*int32)(unsafe.Add(a, uint32(E+F)))
	A = *(*int64)(unsafe.Add(a, uint32(e+F)))
	f = base.I32_wrap_i64(A)
	if f&1 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = base.I32_wrap_i64(int64(uint64(A) >> 56))
	O = 2
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	Q = P - int32(uint32(f)>>24)
	i = N
	R = L + (N^-1)<<(uint(O)%32) + Q<<(uint(O)%32)
	j = P
	k = Q
	S = L
	l = base.I32_wrap_i64(int64(uint64(A)>>40)) & 255
k:
	n = 8
	az = *(*int32)(unsafe.Add(a, uint32(E+n)))
	o = 4
	T = l1 + o
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = 2
	q = U - j<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(T))) = q - o
	c = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	V = 28
	r = c - V
	s = *(*int32)(unsafe.Add(a, uint32(e+n)))
	g = q + s<<(uint(p)%32)
	aA = *(*int32)(unsafe.Add(a, uint32(e+o)))
	if uint32(g+aA<<(uint(p)%32)+V) < uint32(r) {
		goto l
	}
	goto e
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	I = 2
	J = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	K = J - ax
	ay = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = H
	R = G + (H^-1)<<(uint(I)%32) + K<<(uint(I)%32)
	j = J
	k = K
	S = G
	l = ay
	goto k
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	t = l + (k - i)
	u = s - t
	if u <= 0 {
		goto a
	}
	W = u & 7
	if uint32(k+(l-(i+s))) <= 4294967288 {
		goto m
	}
	aa = 0
n:
	w = 2
	x = U + (aa<<(uint(w)%32) + t<<(uint(w)%32) - j<<(uint(w)%32))
	ab = W
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	ac = ab - 1
	if ac != 0 {
		x = x + 4
		ab = ac
		goto o
	}
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	y = 8
	ad = g + y
	*(*int32)(unsafe.Add(a, uint32(ad))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(g+4))) = aB
	*(*int64)(unsafe.Add(a, uint32(c-y))) = 0
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(c-ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(c-20))) = az
	*(*int32)(unsafe.Add(a, uint32(c-24))) = g + ae
	*(*int32)(unsafe.Add(a, uint32(r))) = S + aD<<2
	*(*int32)(unsafe.Add(a, uint32(c-16))) = aC
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = r
	m.StepsLeft = b
	return 10
m:
	X = 0
	d = q + t<<2
	Y = X
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	*(*int64)(unsafe.Add(a, uint32(d+16))) = h
	Z = 8
	*(*int64)(unsafe.Add(a, uint32(d+Z))) = h
	v = Y - Z
	if X-u&2147483640 != v {
		d = d + 32
		Y = v
		goto p
	}
	if W == 0 {
		goto a
	}
	aa = 0 - v
	goto n
f:
	ag = 0
	aF = m.G1
	if aF == 2 {
		goto q
	}
	ah = ag
r:
	aM = m.G1
	if aM == 2 {
		goto s
	}
	ai = ag
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	z = ah
v:
	aV = m.G1
	al = 0
	if base.B2i32(aV == al)|base.B2i32(ai == al) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
z:
	a8 = m.G1
	if a8 == 1 {
		goto i
	}
	goto g
q:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	ah = aL
	goto r
A:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + an
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + an
	goto z
s:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	ai = aS
	goto t
u:
	aU = m.G0
	aj = aU - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	z = ak
	goto v
w:
	am = 1
	m.StepsLeft = b - 1
	Fn8597(m, z, am)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == am {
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
func Fn9232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var f, i, G, H, p, q, r, Y, Z, aP, aQ, aR, aS, aT, aU, aV int32
	var k, aW, aX, aa, A, g, aY, I, aZ, B, C, s, a0, ab, a1, a2 int32
	var ac, D, h, a3, a4, l, ad, ae, j, J, K, L, N, a5, a6, af int32
	var a7, ag, O, P, c, a8, a9, ba, bb, bc, bd, be, bf, bg, ah, bh int32
	var ai, aj, bi, bj, bk, ak, bl, bm, bn, bo, bp, bq, br, bs, bt, Q int32
	var R, S, T, bu, al, bv, bw, bx, by, bz, bA, bB, am, bC, bD, bE int32
	var bF, bG, bH, bI, an, bJ, bK, n, U, bL, ao, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, ap, bU, bV, bW, bX, bY, bZ, b0, aq, ar, as, at, b1 int32
	var au, b2, b3, b4, b5, b6, b7, b8, av, b9, ca, cb, cc, cd, ce, cf int32
	var aw, cg, ch, o, V, ci, ax, cj, ck, cl, cm, cn, co, cp, cq, ay int32
	var cr, cs, ct, cu, cv, cw, cx, t, u, v, w, x, cy, cz, cA, cB int32
	var cC, cD, e, cE, cF, cG int32
	var cH, E, cI, az, W, cJ, y, X, aA, z int64
	_, _ = bM, cj
	F = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	f = l0
	i = l1
	G = l2
	H = l3
	p = l4
	q = l5
	r = l6
	Y = F
	Z = F
	E = 0
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	k = F
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	A = Y
	g = Z
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	B = q
	C = r
	s = A
	W = E
k:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(k == ab) != 0 {
		goto l
	}
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	D = B
	h = C
	y = W
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	L = D
	N = s
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ag = f
s:
	O = L
	P = N
	c = ag
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	Q = c
	R = O
	S = h
	T = P
	X = y
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	aq = Q
	ar = R
	as = S
	at = T
	aA = X
D:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cx = m.G1
	if cx == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 44
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cH = *(*int64)(unsafe.Add(a, uint32(d)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aG
	i = aO
	G = aH
	H = aI
	p = aJ
	q = aK
	r = aL
	Y = aM
	Z = aN
	E = cH
	goto e
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = x
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 44
	m.StepsLeft = b
	return
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	k = aV
	goto g
h:
	aX = m.G0
	aa = aX - 32
	m.G0 = aa
	A = base.B2i32(331 <= uint32(p))
	g = aa
	goto i
j:
	if A != 0 {
		Q = f
		R = q
		S = r
		T = A
		X = E
		goto z
	}
	I = p * 12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[75]))))
	if aZ != 7 {
		aq = f
		ar = q
		as = r
		at = I
		aA = E
		goto D
	}
	cI = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cI
	az = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = az
	B = g + 8
	C = I + 18092304
	s = g + 16
	W = az
	goto k
l:
	m.StepsLeft = b - 1
	Fn9229(m, B, f, C, s, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = f
		u = B
		v = C
		w = s
		z = W
		x = 0
		goto a
	}
	goto m
n:
	cJ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	D = base.B2i32(ac == 0)
	h = ac
	y = cJ
	goto o
p:
	if D != 0 {
		J = D
		K = s
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	l = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ad = a4 - l
	ae = h + l
	j = (-12 - ae) & 3
	if uint32(ad) < uint32(j) {
		J = j
		K = l
		goto b
	}
	if uint32(ad-j) < 24 {
		J = j
		K = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j + l + 24
	O = j
	P = l
	c = j + (ae + 12)
	goto t
b:
	L = J
	N = K
	goto q
r:
	m.StepsLeft = b - 1
	a6 = Fn9182(m, f, 24, 4)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		t = f
		u = L
		v = h
		w = N
		z = y
		x = af
		goto a
	}
	ag = a6
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	ba = m.G1
	if ba == 2 {
		goto H
	}
	ah = 0
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
K:
	bk = m.G1
	ak = 0
	if base.B2i32(bk == ak)|base.B2i32(ah == ak) != 0 {
		goto L
	}
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
c:
	bs = m.G1
	if bs == 1 {
		t = c
		u = O
		v = h
		w = P
		z = y
		x = 2
		goto a
	}
	goto x
O:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	goto c
H:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = bg
	goto I
J:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == -1 {
		goto K
	}
	aj = i + 4
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bi == 0 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(aj))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn9181(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = g + 32
	m.StepsLeft = b
	return
A:
	al = 0
	bv = m.G1
	if bv == 2 {
		goto R
	}
	am = al
S:
	bC = m.G1
	if bC == 2 {
		goto T
	}
	an = al
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	U = am
W:
	bL = m.G1
	ao = 0
	if base.B2i32(bL == ao)|base.B2i32(an == ao) != 0 {
		goto X
	}
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ == 1 {
		t = Q
		u = R
		v = S
		w = T
		z = X
		x = 3
		goto a
	}
	goto B
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = bB
	goto S
ab:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ap
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = U
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ap
	goto aa
T:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = bI
	goto U
V:
	bK = m.G0
	n = bK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(n))) = 16949801
	U = n
	goto W
X:
	m.StepsLeft = b - 1
	bM = Fn9809(m, 18694048, 17011899, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	au = 0
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	av = au
ad:
	b9 = m.G1
	if b9 == 2 {
		goto ae
	}
	aw = au
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	V = av
ah:
	ci = m.G1
	ax = 0
	if base.B2i32(ci == ax)|base.B2i32(aw == ax) != 0 {
		goto ai
	}
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
al:
	cw = m.G1
	if cw == 1 {
		t = aq
		u = ar
		v = as
		w = at
		z = aA
		x = 4
		goto a
	}
	goto F
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	av = b8
	goto ad
am:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + ay
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = V
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + ay
	goto al
ae:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aw = cf
	goto af
ag:
	ch = m.G0
	o = ch - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(o))) = 16873996
	V = o
	goto ah
ai:
	m.StepsLeft = b - 1
	cj = Fn9809(m, 18694048, 17011899, V)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var s, L, N, O, P, Q, k, R, S, T, U, i, l, b, x, V int32
	var W, X, Y, Z, aa, ab, y, ac, ad, c, f, d, ae, af, ag, n int32
	var z, ah, A, B, C, D, t, o, g, E, ai, aj, F, j, ak, u int32
	var G, H, p, v, w, al, I, am, an, J, e, ao, K, ap, aq, ar int32
	var as, at, au, av, q, aw, ax, ay int32
	var r, az, aA, aB, aC int64
	s = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	i = l0
	l = l1
	b = l2
	x = s
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	y = s
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	t = l
	o = b
	g = x
	E = s
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	v = t
	w = o
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(y == I) != 0 {
		goto m
	}
	J = w
n:
	e = J
d:
	ao = m.G1
	if ao == 0 {
		goto o
	}
p:
	m.StepsLeft = h
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i = R
	l = S
	b = T
	x = U
	goto f
q:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = h
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto h
i:
	ad = m.G0
	c = ad - 48
	m.G0 = c
	if b <= 90 {
		goto r
	}
	if b == 91 {
		f = b
		goto b
	}
	if b == 123 {
		f = b
		goto b
	}
s:
	f = 0
b:
	if b <= 90 {
		goto t
	}
	if b != 123 {
		goto u
	}
	d = 125
a:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+25)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	if d != 0 {
		goto v
	}
	n = 7
w:
	z = c + 25
	if l != 0 {
		goto x
	}
	A = n
y:
	if f != 0 {
		goto z
	}
A:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i+456))) = B
	C = i + 152
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	t = base.B2i32(D == B)
	o = D
	g = c
	E = C
	goto j
r:
	if b == 40 {
		f = b
		goto b
	}
	if b != 60 {
		goto s
	}
	f = b
	goto b
B:
	if b != 60 {
		d = b
		goto a
	}
	d = 62
	goto a
t:
	if b != 40 {
		goto B
	}
	d = 41
	goto a
u:
	if b != 91 {
		d = b
		goto a
	}
	d = 93
	goto a
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(d)
	n = 8
	goto w
x:
	ah = 35
	*(*uint8)(unsafe.Add(a, uint32(n+z))) = uint8(ah)
	A = n + 1
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(f)
	goto A
k:
	if t == 0 {
		goto C
	}
	F = i + 16
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if j == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	u = *(*int32)(unsafe.Add(a, uint32(j+8)))
	G = ak - u
	H = j + u
	p = (-12 - H) & 3
	if uint32(G) < uint32(p) {
		goto c
	}
	if uint32(G-p) < 36 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+8))) = p + u + 36
	e = p + (H + 12)
	goto d
C:
	aj = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	e = o
	goto d
c:
	v = F
	w = j
	goto l
m:
	m.StepsLeft = h - 1
	am = Fn9182(m, v, 36, 4)
	a = m.M
	h = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto q
	}
	J = am
	goto n
o:
	K = i + 112
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	az = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	m.G0 = g + 48
	goto p
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, e, k, J, f, L, i, ab, ac, Y, l, n, o, aA int32
	var aB, aC, aD, aE, aF, aG, j, aH, aI, ad, N, g, aJ, ae, af, O int32
	var Z, K, aK, p, aL, aM, aN, P, Q, R, S, aO, ag, aP, T, U int32
	var V, W, aQ, X, q, r, s, t, u, aR, ah, aS, aT, ai, aU, aa int32
	var aV, aW, v, w, x, y, aX, aY, aZ, a0, a1, a2, a3, a4, a5, z int32
	var A, B, C, D, E, F, G, H, I, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	var bf int64
	h = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	e = l0
	k = l1
	J = l2
	f = l3
	L = l4
	i = l5
	ab = h
	ac = h
	Y = h
	l = h
	n = h
	o = h
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	j = h
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	N = ab
	g = ac
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	O = J
	Z = N
	K = Y
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	P = Z
	Q = l
	R = n
	S = o
n:
	aO = m.G1
	ag = 0
	if base.B2i32(aO == ag)|base.B2i32(j == ag) != 0 {
		goto o
	}
p:
	T = P
	U = Q
	V = R
	W = S
b:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
r:
	X = O
	q = T
	r = K
	s = U
	t = V
	u = W
s:
	aR = m.G1
	if X != 0 {
		goto t
	}
	ah = 1
u:
	if ah == 0 {
		goto c
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	aa = X
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	v = e
	w = aa
	x = f
	y = i
y:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 5) != 0 {
		goto F
	}
c:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 48
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ao
	k = az
	J = ap
	f = aq
	L = ar
	i = as
	ab = at
	ac = au
	Y = av
	l = aw
	n = ax
	o = ay
	goto f
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = I
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 48
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	j = aG
	goto h
i:
	aI = m.G0
	ad = aI - 16
	m.G0 = ad
	N = J & 4
	g = ad
	goto j
k:
	if N != 0 {
		af = N
		goto d
	}
	ae = base.B2i32(127 < uint32(i))
	if 127 < uint32(i) {
		af = ae
		goto d
	}
	X = J & 8
	q = ae
	r = Y
	s = l
	t = n
	u = o
	goto s
d:
	O = J & 8
	Z = af
	K = e + 456
	goto l
m:
	if O != 0 {
		T = Z
		U = l
		V = n
		W = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	if p == 0 {
		T = p
		U = l
		V = n
		W = o
		goto b
	}
	if p == 18098544 {
		T = p
		U = l
		V = n
		W = o
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e+172)))
	bf = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = bf
	P = f - aN
	Q = e + 4
	R = e + 276
	S = L - f
	goto n
o:
	m.StepsLeft = b - 1
	Fn9231(m, Q, R, P, S, 187, g)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		z = e
		A = O
		B = f
		C = i
		D = P
		E = K
		F = Q
		G = R
		H = S
		I = 0
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(K))) = 18098544
	goto r
t:
	ah = aR
	goto u
v:
	m.StepsLeft = b - 1
	aT = Fn9200(m, k, i)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aU = m.G1
	if aU == ai {
		z = e
		A = X
		B = f
		C = i
		D = q
		E = r
		F = s
		G = t
		H = u
		I = ai
		goto a
	}
	aa = aT
	goto w
x:
	if aa != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+172)))
	v = f - aW
	w = e + 4
	x = L - f
	y = e + 276
	goto y
z:
	m.StepsLeft = b - 1
	Fn9227(m, w, y, v, x, 83)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 2
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn9198(m, k, 239)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn9198(m, k, 191)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn9198(m, k, 189)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 5
		goto a
	}
	goto c
G:
	m.G0 = g + 16
	goto H
}
func Fn9549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bD, bE, bF, bG, bH, e, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var c, g, k, h, a2, a3, w, a4, a5, bR, bS, bT, bU, bV, bW, bX int32
	var s, bY, bZ, x, b0, a6, b1, d, O, P, t, b2, a7, b3, b4, Q int32
	var R, b5, a8, b6, b7, b8, b9, S, T, U, ca, cb, cc, am, an, a9 int32
	var V, y, ba, ao, bb, cd, bc, bd, ce, ap, be, bf, aq, cf, cg, l int32
	var ar, as, at, au, W, av, bg, aw, ax, ch, u, ay, bh, ci, cj, X int32
	var z, bi, bj, i, ck, A, az, Y, aA, bk, aB, aC, cl, j, aD, bl int32
	var Z, cm, aE, bm, cn, aF, aa, bn, bo, aG, aH, co, cp, cq, n, aI int32
	var aJ, aK, aL, ab, aM, bp, aN, aO, cr, v, aP, bq, cs, ct, ac, B int32
	var br, bs, o, cu, ad, aQ, ae, aR, bt, aS, aT, cv, p, aU, cw, cx int32
	var aV, af, bu, bv, bw, bx, by, bz, ag, aW, q, C, ah, D, ai, cy int32
	var bA, aj, ak, al, cz, cA, cB, aX, aY, aZ, cC, cD, cE, a0, a1, cF int32
	var cG, cH, cI, E, F, G, H, I, J, K, L, N, cJ, cK, cL, cM int32
	var cN, cO, f, cP, cQ, cR int32
	var cS, bB, bC, cT int64
	_, _, _, _ = ch, cl, cr, cv
	r = 0
	bD = m.G1
	if bD == 2 {
		goto j
	}
	c = l0
	g = l1
	k = l2
	h = l3
	a2 = r
	a3 = r
	w = r
	a4 = r
	a5 = r
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	s = r
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	d = a2
	O = a3
	P = a4
	t = a5
o:
	b2 = m.G1
	a7 = 0
	if base.B2i32(b2 == a7)|base.B2i32(s == a7) != 0 {
		goto p
	}
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	Q = O
	R = P
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	S = h
	T = Q
	U = R
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	ag = g
	aW = k
	q = S
	C = T
	ah = w
	D = U
	ai = t
A:
	cy = m.G1
	if cy == 0 {
		goto B
	}
	aj = c
	ak = ag
	al = aW
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(s == 3) != 0 {
		goto D
	}
E:
	cB = m.G1
	if cB == 0 {
		goto b
	}
	aX = aj
	aY = ak
	aZ = al
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	a0 = aX
	a1 = aY
H:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(s == 4) != 0 {
		goto I
	}
b:
	cH = m.G1
	if cH == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 36
	bH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = bI
	g = bJ
	k = bK
	h = bL
	a2 = bM
	a3 = bN
	w = bQ
	a4 = bO
	a5 = bP
	goto k
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = N
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 36
	m.StepsLeft = b
	return
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	s = bX
	goto m
n:
	bZ = m.G0
	x = bZ - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = 8
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+a6))))
	d = x
	O = x + a6
	P = b0
	t = b1
	goto o
p:
	m.StepsLeft = b - 1
	Fn9192(m, O, P, t)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		E = c
		F = g
		G = k
		H = h
		I = O
		J = w
		K = P
		L = t
		N = 0
		goto a
	}
	goto q
r:
	Q = d + 8
	R = k - g
	goto s
t:
	m.StepsLeft = b - 1
	Fn9192(m, Q, g, R)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	b6 = m.G1
	if b6 == a8 {
		E = c
		F = g
		G = k
		H = h
		I = Q
		J = w
		K = R
		L = t
		N = a8
		goto a
	}
	goto u
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	S = b9
	T = d + 8
	U = b8
	goto w
x:
	m.StepsLeft = b - 1
	Fn9192(m, T, U, S)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		E = c
		F = g
		G = k
		H = S
		I = T
		J = w
		K = U
		L = t
		N = 2
		goto a
	}
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto L
	}
	ap = 0
	be = am
M:
	if ap != 0 {
		goto N
	}
	bf = an
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aq == 0 {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = g - cg
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ar == 0 {
		i = l
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if au == at {
		X = at
		z = l
		goto d
	}
	W = at
	av = au
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	aw = int32(uint32(av-W)>>(uint(bg)%32)) + W
	ax = *(*int32)(unsafe.Add(a, uint32(as+aw<<3)))
	ch = base.B2i32(uint32(l) < uint32(ax))
	if uint32(l) < uint32(ax) {
		goto R
	}
	u = aw + bg
S:
	if uint32(l) < uint32(ax) {
		goto T
	}
	ay = av
U:
	if uint32(u) < uint32(ay) {
		W = u
		av = ay
		goto Q
	}
	if u == 0 {
		goto V
	}
	bh = as + u<<3
	ci = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	cj = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	X = u
	z = l - ci + cj
d:
	if uint32(au) <= uint32(X) {
		i = z
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(as+X<<3+4)))
	if uint32(z) < uint32(bi) {
		goto W
	}
	bj = bi
X:
	i = bj
c:
	ck = *(*int32)(unsafe.Add(a, uint32(c+28)))
	A = *(*int32)(unsafe.Add(a, uint32(aq)))
	az = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if az == 0 {
		goto e
	}
	Y = 0
	aA = az
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	aB = int32(uint32(aA-Y)>>(uint(bk)%32)) + Y
	aC = *(*int32)(unsafe.Add(a, uint32(A+aB<<3)))
	cl = base.B2i32(uint32(i) < uint32(aC))
	if uint32(i) < uint32(aC) {
		goto Z
	}
	j = aB + bk
aa:
	if uint32(i) < uint32(aC) {
		goto ab
	}
	aD = aA
ac:
	if uint32(j) < uint32(aD) {
		Y = j
		aA = aD
		goto Y
	}
	if j == 0 {
		Z = j
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A+j<<3-8)))
	if bl != i {
		aE = j
		bm = bl
		goto ae
	}
	Z = j - 1
ad:
	if Z == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A+Z<<3-8)))
	aE = Z
	bm = cm
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(A+aE<<3-4)))
	aF = aE
	aa = cn + (i - bm)
af:
	if uint32(az) <= uint32(aF) {
		aG = aa
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A+aF<<3+4)))
	if uint32(aa) < uint32(bn) {
		goto ag
	}
	bo = bn
ah:
	aG = bo
f:
	aH = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aH == 0 {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = k - cq
	aI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aI == 0 {
		o = n
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if aL == aK {
		ac = aK
		B = n
		goto h
	}
	ab = aK
	aM = aL
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	aN = int32(uint32(aM-ab)>>(uint(bp)%32)) + ab
	aO = *(*int32)(unsafe.Add(a, uint32(aJ+aN<<3)))
	cr = base.B2i32(uint32(n) < uint32(aO))
	if uint32(n) < uint32(aO) {
		goto ak
	}
	v = aN + bp
al:
	if uint32(n) < uint32(aO) {
		goto am
	}
	aP = aM
an:
	if uint32(v) < uint32(aP) {
		ab = v
		aM = aP
		goto aj
	}
	if v == 0 {
		goto ao
	}
	bq = aJ + v<<3
	cs = *(*int32)(unsafe.Add(a, uint32(bq-8)))
	ct = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	ac = v
	B = n - cs + ct
h:
	if uint32(aL) <= uint32(ac) {
		o = B
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(aJ+ac<<3+4)))
	if uint32(B) < uint32(br) {
		goto ap
	}
	bs = br
aq:
	o = bs
g:
	cu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(aH)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if aQ == 0 {
		goto i
	}
	ae = 0
	aR = aQ
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	aS = int32(uint32(aR-ae)>>(uint(bt)%32)) + ae
	aT = *(*int32)(unsafe.Add(a, uint32(ad+aS<<3)))
	cv = base.B2i32(uint32(o) < uint32(aT))
	if uint32(o) < uint32(aT) {
		goto as
	}
	p = aS + bt
at:
	if uint32(o) < uint32(aT) {
		goto au
	}
	aU = aR
av:
	if uint32(p) < uint32(aU) {
		ae = p
		aR = aU
		goto ar
	}
	if p == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad+p<<3-8)))
	cx = *(*int32)(unsafe.Add(a, uint32(ad+p<<3-4)))
	aV = p
	af = cx + (o - cw)
aw:
	if uint32(aQ) <= uint32(aV) {
		bw = af
		goto ax
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad+aV<<3+4)))
	if uint32(af) < uint32(bu) {
		goto ay
	}
	bv = bu
az:
	bw = bv
ax:
	bx = bw
aA:
	by = c + 62
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ag = bx
	aW = by
	q = aG
	C = bf
	ah = base.B2i32(bz != 8)
	D = be
	ai = bz
	goto A
L:
	a9 = 0
	V = am
	y = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < 8 {
		goto aC
	}
	ba = 8
	cS = *(*int64)(unsafe.Add(a, uint32(V)))
	bB = cS ^ base.I64_extend_i32_u(a9)*72340172838076673
	bC = -9187201950435737472
	if (72340172838076672-bB|bB)&bC == bC {
		V = V + ba
		y = y - ba
		goto aB
	}
aD:
	ao = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = ao + V
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cd == a9 {
		bd = bb
		goto aF
	}
	bc = ao + 1
	if y != bc {
		ao = bc
		goto aE
	}
aG:
	bd = 0
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = bd
	be = ce
	goto M
aC:
	if y == 0 {
		goto aG
	}
	goto aD
N:
	bf = ap - am
	goto O
P:
	cf = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aG = cf
	goto f
R:
	u = W
	goto S
T:
	ay = aw
	goto U
V:
	X = 0
	z = l
	goto d
W:
	bj = z
	goto X
e:
	aF = 0
	aa = i + ck
	goto af
Z:
	j = Y
	goto aa
ab:
	aD = aB
	goto ac
ag:
	bo = aa
	goto ah
ai:
	co = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cp = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bx = cp + co
	goto aA
ak:
	v = ab
	goto al
am:
	aP = aN
	goto an
ao:
	ac = 0
	B = n
	goto h
ap:
	bs = B
	goto aq
i:
	aV = 0
	af = o + cu
	goto aw
as:
	p = ae
	goto at
au:
	aU = aS
	goto av
ay:
	bv = af
	goto az
B:
	if ah != 0 {
		aX = c
		aY = ag
		aZ = aW
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cT
	aj = bA + 276
	ak = ag - q
	al = bA + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn9231(m, al, aj, q, ak, 253, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		E = aj
		F = ak
		G = al
		H = q
		I = C
		J = ah
		K = D
		L = ai
		N = 3
		goto a
	}
	goto E
G:
	cD = ai + 1
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	a0 = cE
	a1 = aY - q
	goto H
I:
	m.StepsLeft = b - 1
	Fn9548(m, a0, q, a1, D, C)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		E = a0
		F = a1
		G = aZ
		H = q
		I = C
		J = ah
		K = D
		L = ai
		N = 4
		goto a
	}
	goto b
J:
	cI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	Fn4615(m, cI)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 32
	goto K
}
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, az, b int32
	var i, l, P, Q, R, n, o, aA, aB, aC, aD, aE, aF, aG, p, aH int32
	var aI, c, q, g, r, s, aJ, S, T, aK, aL, y, aM, z, aN, U int32
	var aO, A, t, aP, aQ, V, aR, B, W, X, C, aS, Y, Z, u, D int32
	var v, w, aT, aU, aa, aV, ab, x, ac, ad, j, aW, E, F, aX, aY int32
	var G, aZ, ae, a0, a1, a2, af, a3, ag, ah, ai, a4, aj, ak, al, am int32
	var a5, H, I, J, K, L, N, O, a6, a7, a8, a9, ba, bb, f, bc int32
	var bd, be int32
	var k int64
	_ = a0
	h = 0
	an = m.G1
	if an == 2 {
		goto b
	}
	b = l0
	i = l1
	l = l2
	P = h
	Q = h
	R = h
	n = h
	o = h
c:
	aA = m.G1
	if aA == 2 {
		goto d
	}
	p = h
e:
	aH = m.G1
	if aH == 0 {
		goto f
	}
	q = l
	g = P
	r = Q
	s = R
g:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(p == S) != 0 {
		goto h
	}
	y = q
i:
	aM = m.G1
	if aM != 0 {
		goto j
	}
	z = base.B2i32(0 <= y)
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	A = z
	t = s
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	u = A
	D = r
	v = n
	w = o
o:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	ab = u
q:
	x = D
	ac = v
	ad = w
	j = ab
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	E = i
	F = t
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	G = F
v:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ah = j
z:
	ai = ah
A:
	a4 = m.G1
	if a4 != 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj | E
	if aj&32 != 0 {
		goto C
	}
	ak = ai
D:
	al = ak
E:
	am = al
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = as
	i = az
	l = at
	P = au
	Q = av
	R = aw
	n = ax
	o = ay
	goto c
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = O
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 32
	m.StepsLeft = d
	return 0
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	p = aG
	goto e
f:
	aI = m.G0
	c = aI - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = l
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = l
	q = c + 280
	g = c
	r = c + 80
	s = c + 240
	goto g
h:
	T = 0
	m.StepsLeft = d - 1
	aK = Fn9678(m, T, i, q, r, s)
	a = m.M
	d = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		H = i
		I = q
		J = r
		K = s
		L = n
		N = o
		O = T
		goto a
	}
	y = aK
	goto i
j:
	z = y
	goto k
l:
	if z == 0 {
		am = -1
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U & -33
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = aO
	t = U
	goto m
n:
	if A == 0 {
		goto H
	}
	V = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aR != 0 {
		Z = V
		goto I
	}
	B = V
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W - 1 | W
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&8 != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + aS
	Y = 0
L:
	if Y != 0 {
		x = B
		ac = n
		ad = o
		j = -1
		goto r
	}
	Z = B
I:
	u = g + 280
	D = Z
	v = g + 80
	w = g + 240
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	B = aQ
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = X | 32
	Y = -1
	goto L
p:
	m.StepsLeft = d - 1
	aU = Fn9678(m, b, i, u, v, w)
	a = m.M
	d = m.StepsLeft
	aa = 1
	aV = m.G1
	if aV == aa {
		H = i
		I = u
		J = D
		K = t
		L = v
		N = w
		O = aa
		goto a
	}
	ab = aU
	goto q
s:
	E = t & 32
	F = base.B2i32(x == 0)
	goto t
u:
	if F != 0 {
		ai = j
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = aY
	goto v
w:
	ae = 0
	m.StepsLeft = d - 1
	a0 = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, b, ae, ae)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		H = E
		I = j
		J = x
		K = G
		L = ac
		N = ad
		O = 2
		goto a
	}
	goto x
y:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if a3 != 0 {
		goto M
	}
	ag = -1
N:
	ah = ag
	goto z
M:
	ag = j
	goto N
B:
	al = b
	goto E
C:
	ak = -1
	goto D
G:
	m.G0 = g + 288
	m.StepsLeft = d
	return am
}
func Fn9744(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, f, aj, ak, p, a5 int32
	var a6, a7, a8, a9, ba, bb, q, bc, bd, al, r, g, be, h, bf, am int32
	var an, bg, bh, N, bi, s, ao, bj, bk, t, u, bl, ap, bm, bn, bo int32
	var bp, bq, i, br, bs, bt, bu, bv, v, w, x, O, aq, bw, bx, by int32
	var bz, bA, bB, bC, P, bD, bE, Q, y, z, bF, A, bG, ar, as, bH int32
	var bI, R, bJ, S, bK, bL, at, bM, au, av, bN, aw, ax, bO, bP, bQ int32
	var bR, bS, bT, j, bU, bV, bW, ay, az, bX, aA, k, aB, aC, bY, T int32
	var bZ, b0, U, b1, b2, b3, b4, b5, b6, V, b7, b8, b9, B, aD, C int32
	var ca, l, cb, cc, cd, ce, cf, cg, ch, D, ci, aE, cj, ck, e, cl int32
	var cm, aF, aG, cn, E, co, cp, cq, cr, cs, F, ct, cu, cv, cw, G int32
	var aH, aI, aJ, cx, cy, cz, cA, cB, cC, cD, aK, cE, aL, aM, W, c int32
	var X, cF, Y, H, Z, cG, aN, cH, cI, I, cJ, cK, aO, aP, cL, cM int32
	var cN, cO, cP, cQ, cR, J, cS, cT, cU, K, aQ, cV, n, cW, aR, cX int32
	var cY, cZ, c0, aS, aa, c1, ab, ac, ad, c2, c3, c4, c5, c6, c7, ae int32
	var c8, c9, da, aT, db, aU, aV, dc, af, ag, ah, ai, dd, de, df, dg int32
	var dh, di, L, dj, dk, dl int32
	_ = cY
	d = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	f = l0
	aj = d
	ak = d
	p = d
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	q = d
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	r = aj
	g = ak
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	h = r
o:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(q == am) != 0 {
		goto p
	}
	N = f
q:
	bi = m.G1
	if bi == 0 {
		k = N
		aB = h
		aC = p
		goto r
	}
	s = N
	ao = h
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	t = ao
	u = p
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	aA = s
w:
	k = aA
	aB = t
	aC = u
r:
	bY = m.G1
	if bY != 0 {
		goto x
	}
	T = base.B2i32(k != -1)
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	U = T
A:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	aU = k
C:
	aV = aU
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = a1
	aj = a4
	ak = a2
	p = a3
	goto i
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ai
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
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
	q = bb
	goto k
l:
	bd = m.G0
	al = bd - 16
	m.G0 = al
	r = 0
	g = al
	goto m
n:
	if r != 0 {
		s = f
		ao = r
		goto s
	}
	h = g + 12
	goto o
p:
	an = 1
	m.StepsLeft = b - 1
	bg = Fn9729(m, f, h, 18890516, 18890520, an)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == an {
		af = f
		ag = h
		ah = p
		ai = 0
		goto b
	}
	N = bg
	goto q
t:
	bk = *(*int32)(unsafe.Add(a, _consts[78]))
	t = g + 12
	u = bk
	goto u
v:
	ap = 0
	bm = m.G1
	if bm == 2 {
		goto F
	}
	v = s
	w = t
	x = 18890516
	O = u
	aq = ap
G:
	bw = m.G1
	if bw == 2 {
		goto H
	}
	P = ap
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	y = O
	z = aq
K:
	bF = m.G1
	if bF == 0 {
		goto L
	}
	A = y
M:
	bG = m.G1
	ar = 0
	if base.B2i32(bG == ar)|base.B2i32(P == ar) != 0 {
		goto N
	}
	R = A
O:
	bJ = m.G1
	if bJ == 0 {
		av = R
		goto P
	}
	S = R
Q:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(P == 1) != 0 {
		goto R
	}
	au = S
S:
	av = au
P:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = 1
	bX = m.G1
	if bX == az {
		af = s
		ag = t
		ah = u
		ai = az
		goto b
	}
	aA = ay
	goto w
F:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = br
	w = bv
	x = bs
	O = bt
	aq = bu
	goto G
e:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	ay = 0
	goto d
H:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	P = bC
	goto I
J:
	bE = m.G0
	Q = bE - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	y = 0
	z = Q
	goto K
L:
	if y != 0 {
		S = y
		goto Q
	}
	A = z + 12
	goto M
N:
	as = 0
	m.StepsLeft = b - 1
	bH = Fn9729(m, v, w, x, A, as)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aw = A
		ax = as
		goto e
	}
	R = bH
	goto O
R:
	m.StepsLeft = b - 1
	bL = Fn9749(m, v, w, x)
	a = m.M
	b = m.StepsLeft
	at = 1
	bM = m.G1
	if bM == at {
		aw = S
		ax = at
		goto e
	}
	au = bL
	goto S
T:
	m.G0 = z + 16
	ay = av
	goto d
x:
	T = aB
	goto y
z:
	if T != 0 {
		b0 = *(*int32)(unsafe.Add(a, _consts[79]))
		U = b0
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 44
	aV = 0
	goto D
B:
	b2 = m.G1
	if b2 == 2 {
		goto U
	}
	B = U
	aD = d
	C = k
V:
	ca = m.G1
	if ca != 0 {
		goto W
	}
	l = 0
X:
	cb = m.G1
	if cb == 2 {
		goto Y
	}
	D = d
Z:
	ci = m.G1
	aE = 0
	if base.B2i32(ci == aE)|base.B2i32(D == aE) != 0 {
		goto aa
	}
	e = B
ab:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto ac
	}
	aF = base.B2i32(e == -1)
ad:
	if aF != 0 {
		goto ae
	}
	aG = 1
af:
	if aG == 0 {
		aa = l
		goto f
	}
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(D == 1) != 0 {
		goto ag
	}
	n = l
ah:
	cW = m.G1
	if n != 0 {
		goto ai
	}
	aR = 1
aj:
	if aR == 0 {
		aa = n
		goto f
	}
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(D == 2) != 0 {
		goto ak
	}
al:
	c0 = m.G1
	if c0 != 0 {
		goto am
	}
	aS = 0
an:
	aa = aS
f:
	c1 = m.G1
	if c1 == 0 {
		aT = aa
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		af = k
		ag = U
		ah = aC
		ai = 2
		goto b
	}
	aU = aT
	goto C
U:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	B = b9
	aD = b8
	C = b7
	goto V
c:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ad
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	aT = 0
	goto g
W:
	l = aD
	goto X
Y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	D = ch
	goto Z
aa:
	m.StepsLeft = b - 1
	cj = Fn9719(m, C, B, 67117060)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		ab = B
		ac = l
		ad = 0
		goto c
	}
	e = cj
	goto ab
ac:
	aF = C
	goto ad
ae:
	aG = cl
	goto af
ag:
	E = 0
	co = m.G1
	if co == 2 {
		goto ao
	}
	G = e
	aH = E
	aI = E
	aJ = E
ap:
	cx = m.G1
	if cx == 2 {
		goto aq
	}
	aK = E
ar:
	cE = m.G1
	if cE == 0 {
		goto as
	}
	W = aH
	c = aI
	X = aJ
at:
	cF = m.G1
	if cF == 0 {
		goto au
	}
	H = W
	Z = X
av:
	cG = m.G1
	aN = 0
	if base.B2i32(cG == aN)|base.B2i32(aK == aN) != 0 {
		goto aw
	}
	I = H
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	aO = I
az:
	aP = aO
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = 1
	cV = m.G1
	if cV == aQ {
		ab = e
		ac = l
		ad = aQ
		goto c
	}
	n = K
	goto ah
ao:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = ct
	aH = cv
	aI = cu
	aJ = cw
	goto ap
aC:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Z
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	K = 0
	goto a
aq:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aK = cD
	goto ar
as:
	m.StepsLeft = b - 1
	aL = Fn9848(m, 40)
	a = m.M
	b = m.StepsLeft
	aM = 0
	W = aM
	c = aL
	X = base.B2i32(aL == aM)
	goto at
au:
	if X != 0 {
		aP = W
		goto aA
	}
	m.StepsLeft = b - 1
	Y = Fn9848(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if Y != 0 {
		H = Y
		Z = c + 28
		goto av
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	K = 0
	goto a
aw:
	m.StepsLeft = b - 1
	cH = Fn9714(m, G, H, 4096, 0, Z)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aC
	}
	I = cH
	goto ax
ay:
	if I == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = G
		aO = c
		goto az
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn9849(m, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[56])) = I
	K = 0
	goto a
aB:
	K = aP
	goto a
ai:
	aR = cW
	goto aj
ak:
	m.StepsLeft = b - 1
	cY = Fn9709(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ab = e
		ac = n
		ad = 2
		goto c
	}
	goto al
am:
	aS = n
	goto an
E:
	m.G0 = g + 16
	m.StepsLeft = b
	return aV
}
