package p135

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p125"
	"math"
	"unsafe"
)

func Fn95(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, j, as, at, au, av, aw, c, k, Q, R int32
	var l, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, g, n, aG, aH int32
	var T, U, F, o, e, aI, B, G, H, aJ, V, aK, aL, W, aM, X int32
	var aN, d, aO, aP, C, p, aQ, aR, Y, aS, D, aT, aU, Z, h, q int32
	var r, s, aV, aW, aX, aa, I, J, K, aY, aZ, E, a0, a1, a2, ab int32
	var L, ac, ad, a3, N, a4, a5, a6, a7, a8, ae, a9, ba, t, af, bb int32
	var bc, bd, be, bf, bg, bh, O, bi, bj, ag, u, ah, bk, bl, ai, bm int32
	var bn, bo, bp, P, bq, aj, br, bs, ak, al, bt, bu, bv, bw, bx, by int32
	var am, bz, bA, bB, bC, bD, v, w, x, y, z, bE, bF, bG, bH, bI int32
	var bJ, A, bK, bL, bM int32
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	k = i
	Q = i
	R = i
	l = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	g = Q
	n = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	F = k
	o = g
	e = l
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	H = F
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = H
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	C = W
	p = o
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	D = c
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	h = D
	q = C
	r = p
	s = e
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	aa = h
	I = q
	J = r
	K = s
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	E = aa
B:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	ab = E
	L = I
	ac = J
	ad = K
F:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = as
	k = aw
	Q = at
	R = au
	l = av
	goto e
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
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
	f = aD
	goto g
h:
	aF = m.G0
	S = aF - 16
	m.G0 = S
	g = base.B2i32(c == 0)
	n = S
	goto i
j:
	if g != 0 {
		h = c
		q = k
		r = g
		s = l
		goto b
	}
	if c&3 != 0 {
		h = c
		q = k
		r = g
		s = l
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		h = c
		q = k
		r = g
		s = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	F = U
	o = U
	e = T
	goto k
l:
	B = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 25588672 {
		W = B
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if G != 0 {
		B = G
		goto J
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, o, 25588672)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		v = c
		w = H
		x = o
		y = e
		z = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto K
	}
	d = X
L:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+381)))
	if aO == 1 {
		aa = c
		I = d
		J = o
		K = e
		goto z
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+381)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 328
	C = d
	p = n + 12
	goto s
K:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	d = aN
	goto L
t:
	m.StepsLeft = b - 1
	aR = Fn5252(m, 120, c, p)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aS = m.G1
	if aS == Y {
		v = c
		w = C
		x = p
		y = e
		z = Y
		goto a
	}
	D = aR
	goto u
v:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+381)) = uint8(aU)
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Z != 0 {
		ab = D
		L = Z
		ac = p
		ad = e
		goto F
	}
	m.G0 = n + 16
	m.StepsLeft = b
	return D
w:
	m.StepsLeft = b - 1
	Fn5077(m, h, 25217170)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = h
		w = q
		x = r
		y = s
		z = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aZ
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25168854, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		v = E
		w = I
		x = J
		y = K
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	t = L
	af = N
N:
	bb = m.G1
	if bb == 2 {
		goto O
	}
	O = N
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	u = af
	ah = N
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
T:
	bl = m.G1
	ai = 0
	if base.B2i32(bl == ai)|base.B2i32(O == ai) != 0 {
		goto U
	}
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
	P = u
Z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(O == 1) != 0 {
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
		v = ab
		w = L
		x = ac
		y = ad
		z = 4
		goto a
	}
	goto H
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	t = a9
	af = ba
	goto N
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = al
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto ad
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	O = bh
	goto P
Q:
	bj = m.G0
	ag = bj - 16
	m.G0 = ag
	u = ag
	ah = base.B2i32(4294967287 < uint32(t-9))
	goto R
S:
	if ah != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	goto T
U:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ak = u
		al = 0
		goto c
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	bp = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	P = bp
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5245(m, P, t)
	a = m.M
	b = m.StepsLeft
	aj = 1
	br = m.G1
	if br == aj {
		ak = P
		al = aj
		goto c
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, d, i, e int32
	var ax, H, ay, bl, bm, bn, bo, bp, bq, br, t, bs, az, aA, I, aB int32
	var J, bt, K, u, L, f, o, bu, N, bv, bw, aC, v, bx, O, aD int32
	var by, bz, P, aE, bA, bB, Q, aF, bC, bD, aG, w, bE, R, p, aH int32
	var bF, bG, aI, aJ, aK, S, T, aL, bH, bI, aM, U, aN, x, y, bJ int32
	var z, aO, V, aP, aQ, bK, j, A, c, bL, aR, bM, bN, k, bO, W int32
	var bP, bQ, bR, bS, bT, X, bU, bV, bW, Y, aS, Z, bX, bY, bZ, b0 int32
	var b1, b2, b3, B, b4, b5, q, C, aa, b6, aT, aU, b7, b8, r, b9 int32
	var D, ca, ab, ac, cb, aV, cc, cd, g, ce, cf, cg, ch, ci, ad, cj int32
	var ae, af, ag, ck, cl, cm, cn, co, cp, ah, cq, cr, cs, aW, aX, ct int32
	var s, cu, ai, aj, aY, E, ak, aZ, a0, al, am, F, an, cv, a1, ao int32
	var a2, a3, cw, a4, cx, cy, cz, cA, cB, a5, cC, cD, ap, a6, cE, cF int32
	var cG, cH, cI, cJ, cK, a7, cL, cM, G, cN, aq, ar, cO, a8, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, a9, cX, cY, cZ, c0, c1, as, at, au, av int32
	var aw, c2, c3, c4, c5, c6, c7, l, c8, c9, da int32
	_ = bJ
	n = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	d = l0
	i = l1
	e = l2
	ax = n
	H = n
	ay = n
l:
	bl = m.G1
	if bl == 2 {
		goto m
	}
	t = n
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	I = ax
	aB = n
	J = ay
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	j = I
	A = H
	c = J
r:
	bL = m.G1
	aR = 0
	if base.B2i32(bL == aR)|base.B2i32(t == aR) != 0 {
		goto s
	}
	k = i
t:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	s = A
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	aZ = j
	a0 = c
x:
	al = k
	am = aZ
	F = s
	an = a0
d:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	a1 = al
	ao = am
	a2 = F
	a3 = an
z:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
B:
	c1 = m.G1
	if c1 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d = bf
	i = bg
	e = bh
	ax = bi
	H = bk
	ay = bj
	goto l
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aw
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = au
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 24
	m.StepsLeft = b
	return 0
m:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	t = br
	goto n
o:
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = base.B2i32(aA <= az)
	aB = aA
	J = az
	goto p
q:
	if I == 0 {
		goto D
	}
	aP = H
	aQ = J
E:
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	j = bK
	A = aP
	c = aQ
	goto r
D:
	K = aB - 1
	u = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(uint32(K+u) >> 1)
	f = *(*int32)(unsafe.Add(a, uint32(d+4+L<<2)))
	o = 0
	bu = m.G0
	N = bu - 16
	if f == o {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if bv&31 != 20 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+16)))
	p = bw
e:
	aH = p + 16
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bF&32 != 0 {
		goto G
	}
	aI = aH
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if e != aJ {
		goto I
	}
	if e != 0 {
		goto J
	}
K:
	x = 0
L:
	if x == 0 {
		al = i
		am = x
		F = f
		an = u
		goto d
	}
	y = x
M:
	bJ = base.B2i32(0 < y)
	if 0 < y {
		goto N
	}
	z = u
O:
	aO = L - 1
	if 0 < y {
		goto P
	}
	V = aO
Q:
	if z <= V {
		K = V
		u = z
		goto F
	}
	aP = aO
	aQ = z
	goto E
b:
	if 44799 < uint32(f) {
		goto R
	}
	aC = 8
S:
	v = int32(uint32(f) >> (uint(aC) % 32))
	if v == 0 {
		R = o
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bx) <= uint32(v) {
		R = o
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	aD = O + 20
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if by&1 == 0 {
		goto T
	}
	P = aD
U:
	aE = int32(uint32(v) >> 9)
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bA) <= uint32(aE) {
		w = o
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(bB+aE<<2)))
	if Q == 0 {
		w = o
		goto g
	}
	aF = Q + 20
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bC&1 == 0 {
		goto V
	}
	aG = aF
W:
	w = aG + v&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = N + 12
	if w == 0 {
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w+4)))
	R = bE
f:
	p = R
	goto e
R:
	aC = 12
	goto S
T:
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	P = bz
	goto U
V:
	bD = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bD
	goto W
X:
	p = 0
	goto e
G:
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bG
	goto H
I:
	if uint32(e) < uint32(aJ) {
		goto Y
	}
	aK = 1
Z:
	y = aK
	goto M
Y:
	aK = -1
	goto Z
J:
	S = i
	T = aI
	aL = e
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aM = bH - bI
	if aM != 0 {
		x = aM
		goto L
	}
	U = 1
	aN = aL - U
	if aN != 0 {
		S = S + U
		T = T + U
		aL = aN
		goto aa
	}
	goto K
N:
	z = L + 1
	goto O
P:
	V = K
	goto Q
s:
	m.StepsLeft = b - 1
	bM = Fn9664(m, i, e, j)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		as = i
		at = j
		au = A
		av = c
		aw = 0
		goto a
	}
	k = bM
	goto t
u:
	W = 0
	bP = m.G1
	if bP == 2 {
		goto ab
	}
	Y = k
	aS = W
	Z = W
ac:
	bX = m.G1
	if bX == 2 {
		goto ad
	}
	B = W
ae:
	b4 = m.G1
	if b4 == 0 {
		goto af
	}
	C = Y
	aa = aS
ag:
	b6 = m.G1
	aT = 0
	if base.B2i32(b6 == aT)|base.B2i32(B == aT) != 0 {
		goto ah
	}
	r = C
ai:
	b9 = m.G1
	if b9 != 0 {
		goto aj
	}
	D = base.B2i32(r&1 == 0)
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	ac = r
am:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(B == 1) != 0 {
		goto an
	}
ao:
	cd = m.G1
	if cd == 0 {
		goto ap
	}
	g = ac
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
as:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(B == 2) != 0 {
		goto at
	}
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	ad = g
h:
	cj = m.G1
	if cj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = 1
	ct = m.G1
	if ct == aX {
		as = k
		at = j
		au = A
		av = c
		aw = aX
		goto a
	}
	s = aW
	goto v
ab:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	bV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bU
	aS = bW
	Z = bV
	goto ac
c:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ag
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = af
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aW = 0
	goto i
ad:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	B = b3
	goto ae
af:
	b5 = m.G0
	q = b5 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	C = q + 8 | 1
	aa = q
	goto ag
ah:
	aU = 1
	m.StepsLeft = b - 1
	b7 = Fn9451(m, 28472744, C, aU)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aU {
		ae = C
		af = Z
		ag = 0
		goto c
	}
	r = b7
	goto ai
aj:
	D = Z
	goto ak
al:
	if D != 0 {
		g = r
		goto aq
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r&-2)))
	if ab&255 == 14 {
		ad = ab
		goto h
	}
	ac = ab
	goto am
an:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cc = m.G1
	if cc == aV {
		ae = ac
		af = D
		ag = aV
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if g == 0 {
		goto j
	}
	if g&2 != 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if cf&31 == 20 {
		ad = g
		goto h
	}
j:
	goto as
at:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		ae = g
		af = D
		ag = 2
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.G0 = aa + 16
	aW = ad
	goto i
w:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 62 < ai {
		al = k
		am = j
		F = s
		an = c
		goto d
	}
	aj = ai - c
	if 1073741824 <= uint32(aj) {
		a1 = k
		ao = aj
		a2 = s
		a3 = c
		goto z
	}
	aY = 2
	E = c<<(uint(aY)%32) + d
	ak = aj << (uint(aY) % 32)
	if ak != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	aZ = ak
	a0 = E
	goto x
ax:
	base.MemoryCopy(m, E+8, E+4, ak)
	goto ay
y:
	m.StepsLeft = b
	return F
A:
	a4 = 0
	cx = m.G1
	if cx == 2 {
		goto az
	}
	ap = 4
	a6 = a4
aA:
	cE = m.G1
	if cE == 2 {
		goto aB
	}
	a7 = a4
aC:
	cL = m.G1
	if cL == 0 {
		goto aD
	}
	aq = ap
	ar = a6
aE:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(a7 == a8) != 0 {
		goto aF
	}
aG:
	cQ = m.G1
	if cQ == 0 {
		goto aH
	}
aI:
	c0 = m.G1
	if c0 == 1 {
		as = a1
		at = ao
		au = a2
		av = a3
		aw = 2
		goto a
	}
	goto B
az:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	cD = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ap = cC
	a6 = cD
	goto aA
aJ:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aq
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ar
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	goto aI
aB:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a7 = cK
	goto aC
aD:
	cM = m.G0
	G = cM - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ao
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = cN
	ar = G
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25349837, ar)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aJ
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aU, aV, aW, aX, aY, i, aZ, a0, a1, a2, a3, a4, d, r, K int32
	var ac, j, L, a5, a6, a7, a8, a9, ba, bb, n, bc, bd, ad, f, be int32
	var ae, af, bf, bg, bh, bi, bj, N, bk, bl, bm, g, O, ag, bn, bo int32
	var bp, bq, br, bs, bt, P, bu, bv, s, t, u, bw, ah, ai, bx, by int32
	var v, bz, bA, bB, aj, bC, bD, Q, bE, ak, bF, bG, al, am, bH, bI int32
	var bJ, bK, bL, bM, R, bN, bO, bP, an, bQ, c, bR, o, bS, S, bT int32
	var w, x, bU, ao, bV, ap, bW, bX, bY, bZ, b0, aq, b1, b2, h, ar int32
	var b3, b4, b5, b6, b7, b8, b9, as, ca, cb, T, cc, cd, U, ce, at int32
	var au, cf, cg, av, aw, ch, ci, cj, ck, cl, cm, cn, ax, co, cp, cq int32
	var ay, az, cr, y, cs, ct, aA, z, V, cu, aB, cv, aC, aD, e, A int32
	var B, cw, cx, cy, aE, C, aF, aG, cz, cA, cB, cC, aH, W, cD, cE int32
	var cF, aI, aJ, aK, aL, cG, p, D, E, cH, aM, cI, cJ, cK, cL, cM int32
	var X, cN, cO, cP, q, Y, aN, cQ, cR, cS, cT, cU, cV, cW, Z, cX int32
	var cY, F, aO, cZ, aP, aQ, c0, c1, c2, c3, aa, c4, aR, c5, c6, aS int32
	var aT, c7, c8, c9, da, db, dc, ab, dd, de, df, dg, dh, G, H, I int32
	var J, di, dj, dk, dl, dm, dn, k, do, dp, dq int32
	l = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	d = l0
	r = l1
	K = l
	ac = l
	j = l
	L = l
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	n = l
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	f = ac
l:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(n == ae) != 0 {
		goto m
	}
	c = r
n:
	bR = m.G1
	if bR != 0 {
		goto o
	}
	o = base.B2i32(c == 0)
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	w = o
	x = j
r:
	bU = m.G1
	if x != 0 {
		goto s
	}
	ao = 1
t:
	if ao != 0 {
		goto u
	}
	z = c
	V = w
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	e = z
	A = V
	B = x
x:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto y
	}
	if A != 0 {
		aK = e
		aL = A
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = aE
	aF = base.B2i32(uint32(e) <= uint32(cy-aE))
A:
	if aF != 0 {
		goto B
	}
	aG = 1
C:
	if aG != 0 {
		goto D
	}
	W = C
E:
	cD = m.G1
	if cD == 0 {
		goto F
	}
	aJ = e
G:
	aK = aJ
	aL = W
z:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	p = aK
	D = aL
	E = B
b:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	dh = m.G1
	if dh == 0 {
		goto K
	}
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aZ
	r = a4
	K = a0
	ac = a1
	j = a2
	L = a3
	goto h
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = J
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = L
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	m.StepsLeft = b
	return
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	n = bb
	goto j
k:
	bd = m.G0
	ad = bd - 16
	m.G0 = ad
	f = ad
	goto l
m:
	af = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	g = r
	O = 1
	ag = af
M:
	bn = m.G1
	if bn == 2 {
		goto N
	}
	P = af
O:
	bu = m.G1
	if bu == 0 {
		goto P
	}
	t = O
	u = ag
Q:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)|base.B2i32(P == ah) != 0 {
		goto R
	}
	v = t
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	Q = v
U:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(P == 1) != 0 {
		goto V
	}
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		G = r
		H = K
		I = j
		J = 0
		goto a
	}
	c = an
	goto n
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	bl = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = bk
	O = bm
	ag = bl
	goto M
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = am
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = u
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	an = 0
	goto c
N:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	P = bt
	goto O
P:
	bv = m.G0
	s = bv - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	t = s + 12
	u = s
	goto Q
R:
	ai = 0
	m.StepsLeft = b - 1
	bx = Fn9889(m, g, t, ai)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		al = t
		am = ai
		goto d
	}
	v = bx
	goto S
T:
	if !(0 <= v) {
		bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
		Q = bD
		goto U
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	if bA&4064 != 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aj = bB
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(aj+v<<2)))
	m.G0 = u + 16
	an = bC
	goto c
Y:
	aj = g + 16
	goto Z
V:
	m.StepsLeft = b - 1
	Fn9890(m, g, Q)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bF = m.G1
	if bF == ak {
		al = Q
		am = ak
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	o = K
	goto p
q:
	if o != 0 {
		p = c
		D = o
		E = j
		goto b
	}
	if c&3 != 0 {
		p = c
		D = o
		E = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&31 != 5 {
		p = c
		D = S
		E = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = S
	x = base.B2i32(bT == 0)
	goto r
s:
	ao = bU
	goto t
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(n == 1) != 0 {
		goto aa
	}
	y = c
ab:
	cs = m.G1
	if cs != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = ct
ad:
	z = y
	V = aA
	goto v
aa:
	ap = 0
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	h = c
	ar = ap
af:
	b3 = m.G1
	if b3 == 2 {
		goto ag
	}
	as = ap
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
	T = ar
aj:
	cc = m.G1
	if cc == 0 {
		goto ak
	}
	U = T
al:
	ce = m.G1
	at = 0
	if base.B2i32(ce == at)|base.B2i32(as == at) != 0 {
		goto am
	}
	av = h
an:
	aw = av
ao:
	ch = m.G1
	if ch == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	cr = m.G1
	if cr == az {
		G = c
		H = w
		I = x
		J = az
		goto a
	}
	y = ay
	goto ab
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h = b1
	ar = b2
	goto af
aq:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = h
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = U
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	ay = 0
	goto e
ag:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = b9
	goto ah
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	T = base.B2i32(cb&18432 == 2048)
	goto aj
ak:
	if T != 0 {
		aw = h
		goto ao
	}
	m.StepsLeft = b - 1
	cd = Fn7579(m, h)
	a = m.M
	b = m.StepsLeft
	U = cd
	goto al
am:
	au = 1
	m.StepsLeft = b - 1
	cf = Fn9480(m, U, h, au)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == au {
		goto aq
	}
	av = cf
	goto an
ap:
	ay = aw
	goto e
ac:
	aA = w
	goto ad
w:
	aB = z + 16
	if V&8192 != 0 {
		goto ar
	}
	aC = aB
as:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = aD
	A = base.B2i32(aD == 0)
	B = aC
	goto x
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cv
	goto as
y:
	C = A
	aF = L
	goto A
B:
	aG = cw
	goto C
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 2) != 0 {
		goto at
	}
au:
	cB = m.G1
	if cB != 0 {
		goto av
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = cC
aw:
	W = aH
	goto E
at:
	m.StepsLeft = b - 1
	Fn214(m, d, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		G = e
		H = C
		I = B
		J = 2
		goto a
	}
	goto au
av:
	aH = C
	goto aw
F:
	if e != 0 {
		goto ax
	}
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = cF + e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	aJ = aI
	goto G
ax:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, cE+W, B, e)
	goto ay
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return
I:
	aM = 0
	cI = m.G1
	if cI == 2 {
		goto az
	}
	q = p
	Y = 5
	aN = aM
aA:
	cQ = m.G1
	if cQ == 2 {
		goto aB
	}
	Z = aM
aC:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto aD
	}
	F = base.B2i32(q != 10)
aE:
	if F != 0 {
		goto aF
	}
	aO = 1
aG:
	if aO != 0 {
		goto aH
	}
aI:
	c2 = m.G1
	if c2 == 0 {
		goto aJ
	}
	aa = F
aK:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(Z == 1) != 0 {
		goto aL
	}
aM:
	c6 = m.G1
	if c6 == 0 {
		goto aN
	}
aO:
	dg = m.G1
	if dg == 1 {
		G = p
		H = D
		I = E
		J = 3
		goto a
	}
	goto J
az:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	cO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	q = cN
	Y = cO
	aN = cP
	goto aA
f:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aT
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aS
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto aO
aB:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	Z = cW
	goto aC
aD:
	F = aN
	goto aE
aF:
	aO = cX
	goto aG
aH:
	cZ = m.G1
	aP = 0
	if base.B2i32(cZ == aP)|base.B2i32(Z == aP) != 0 {
		goto aP
	}
aQ:
	c1 = m.G1
	if c1 == 0 {
		goto aR
	}
	goto aI
aP:
	aQ = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, aQ)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		aS = F
		aT = aQ
		goto f
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	c3 = Fn5080(m, q)
	a = m.M
	b = m.StepsLeft
	aa = c3
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5079(m, q, aa, Y)
	a = m.M
	b = m.StepsLeft
	aR = 1
	c5 = m.G1
	if c5 == aR {
		aS = aa
		aT = aR
		goto f
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, ah, b, g, e int32
	var w, n, x, ai, aj, ak, al, am, an, ao, o, ap, aq, y, p, z int32
	var ar, as, A, B, c, j, q, k, at, au, C, av, aw, l, D, E int32
	var r, ax, F, ay, az, s, aA, aB, G, H, I, J, K, t, aC, aD int32
	var L, u, aE, aF, N, O, P, Q, aG, aH, v, aI, R, aJ, aK, S int32
	var T, U, aL, aM, aN, aO, aP, aQ, h, aR, aS, aT int32
	var V, W int64
	i = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	b = l0
	g = l1
	e = l2
	w = i
	n = i
	x = i
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	o = i
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	c = g
	j = w
	q = i
	k = x
	W = 0
h:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto i
	}
	if q != 0 {
		Q = n
		goto j
	}
	C = base.I32_wrap_i64(W)
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = C
	D = base.B2i32(uint32(C) <= uint32(av-aw))
k:
	if D != 0 {
		goto l
	}
	E = 1
m:
	r = 0
	ax = m.G1
	if base.B2i32(ax == r)|base.B2i32(o == r) != 0 {
		goto n
	}
	F = r
o:
	if F != 0 {
		goto p
	}
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	Q = l
j:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	v = b
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	m.StepsLeft = d
	return
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b = ac
	g = ad
	e = ae
	w = ah
	n = af
	x = ag
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	m.StepsLeft = d
	return
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto f
g:
	aq = m.G0
	y = 16
	p = aq - y
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	z = g + y
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ar&32 != 0 {
		goto x
	}
	A = z
y:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = base.I64_extend_i32_u(e) * base.I64_extend_i32_u(B)
	c = B
	j = p
	q = base.I32_wrap_i64(int64(uint64(V) >> 32))
	k = A
	W = V
	goto h
x:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	A = as
	goto y
i:
	l = n
	D = q
	goto k
l:
	E = at
	goto m
n:
	F = E
	goto o
p:
	m.StepsLeft = d - 1
	Fn214(m, b, l)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		S = b
		T = l
		U = 0
		goto a
	}
	goto q
r:
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e&1 != 0 {
		goto z
	}
	I = s
	J = e
A:
	if e == 1 {
		goto b
	}
	K = J
	t = I
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c != 0 {
		goto C
	}
	L = t
D:
	u = L + c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if c != 0 {
		goto E
	}
	N = u
F:
	O = N + c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = K - 2
	if P != 0 {
		K = P
		t = O
		goto B
	}
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	m.StepsLeft = d
	return
z:
	if c != 0 {
		goto G
	}
	G = s
H:
	H = G + c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = H
	J = e - 1
	goto A
G:
	if c != 0 {
		goto I
	}
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = aB
	goto H
I:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, s+aA, k, c)
	goto J
C:
	if c != 0 {
		goto K
	}
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = aD
	goto D
K:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, t+aC, k, c)
	goto L
E:
	if c != 0 {
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = aF
	goto F
M:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, u+aE, k, c)
	goto N
s:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aH
	goto t
u:
	m.StepsLeft = d - 1
	Fn5036(m, v, 25287895, 0)
	a = m.M
	d = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		S = v
		T = Q
		U = R
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn266(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ap, aq, ar, as, at, t, au, av, c, u, aw, ax, ay, az, aA int32
	var aB, aC, k, aD, g, aE, v, w, x, y, aF, l, z, aG, A, d int32
	var aH, aI, B, aJ, aK, aL, aM, aN, aO, aP, C, aQ, D, aR, E, n int32
	var aS, h, F, G, H, aT, aU, o, I, J, K, L, N, O, P, i int32
	var aV, Q, aW, aX, aY, aZ, a0, a1, a2, a3, a4, p, a5, R, S, a6 int32
	var T, U, V, W, X, q, Y, Z, aa, ab, ac, r, ad, ae, a7, af int32
	var a8, a9, ba, bb, bc, bd, be, ag, bf, bg, bh, bi, bj, bk, bl, ah int32
	var bm, bn, f, s, bo, ai, bp, bq, br, bs, bt, bu, bv, bw, aj, bx int32
	var by, bz, bA, bB, ak, bC, bD, al, am, bE, bF, bG, bH, bI, bJ, an int32
	var bK, bL, bM int32
	var e, ao int64
	_ = bp
	j = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	u = j
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	k = j
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	g = base.B2i32(c == 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	l = g
	z = j
m:
	aG = m.G1
	if z != 0 {
		goto n
	}
	A = 1
o:
	if A != 0 {
		goto p
	}
	S = l
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	ae = S
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	m.StepsLeft = b
	return
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = au
	u = av
	goto g
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = am
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	m.StepsLeft = b
	return
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = aC
	goto i
j:
	g = u
	goto k
l:
	if g != 0 {
		ae = g
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if w != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if x != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	l = y
	z = base.B2i32(y == aF)
	goto m
w:
	m.StepsLeft = b - 1
	Fn12693(m, v)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn12693(m, w)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn12693(m, x)
	a = m.M
	b = m.StepsLeft
	goto B
n:
	A = aG
	goto o
p:
	d = l
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = m.G1
	if aH == 0 {
		goto D
	}
E:
	aI = m.G1
	B = 0
	if base.B2i32(aI == B)|base.B2i32(k == B) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	R = d
I:
	S = R
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d + 56
	goto E
F:
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	C = 0
K:
	aQ = m.G1
	if d != 0 {
		goto L
	}
	D = 1
M:
	if D == 0 {
		goto N
	}
	aV = m.G1
	Q = 0
	if base.B2i32(aV == Q)|base.B2i32(C == Q) != 0 {
		goto O
	}
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
e:
	a3 = m.G1
	if a3 == 1 {
		al = d
		am = 0
		goto d
	}
	goto G
R:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	goto e
J:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	goto K
L:
	D = aQ
	goto M
N:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aR - 3 {
	case 0:
		goto S
	default:
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 6:
		goto W
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	goto e
b:
	m.StepsLeft = b - 1
	Fn12692(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto a
	}
	i = P
	goto b
W:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12692(m, O)
	a = m.M
	b = m.StepsLeft
	goto c
V:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12692(m, N)
	a = m.M
	b = m.StepsLeft
	goto c
U:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J != 0 {
		goto X
	}
Y:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != 0 {
		goto Z
	}
aa:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != 0 {
		i = L
		goto b
	}
	goto a
T:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I != 0 {
		i = I
		goto b
	}
	goto a
S:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E != 0 {
		goto ab
	}
ac:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != aS {
		goto ad
	}
	o = n
ae:
	if o != 0 {
		i = o
		goto b
	}
	goto a
ab:
	m.StepsLeft = b - 1
	Fn12692(m, E)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	h = n
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != 0 {
		goto ag
	}
ah:
	G = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if G != 0 {
		goto ai
	}
aj:
	H = h + 8
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != aT {
		h = H
		goto af
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = aU
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn12692(m, F)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn12692(m, G)
	a = m.M
	b = m.StepsLeft
	goto aj
X:
	m.StepsLeft = b - 1
	Fn12692(m, J)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12692(m, K)
	a = m.M
	b = m.StepsLeft
	goto aa
O:
	m.StepsLeft = b - 1
	Fn12541(m, 25178575, 25298794, 989, 25258223)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto R
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	p = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if p != a5 {
		d = p
		goto C
	}
	R = p
	goto I
r:
	T = c + 100
	U = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if U != 0 {
		goto ak
	}
al:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(T))) = ao
	V = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if V != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+136))
	X = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if W != X {
		goto ao
	}
	r = X
ap:
	if r != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if ad != 0 {
		goto as
	}
at:
	base.MemoryFill(m, c, int32(0), int32(264))
	m.StepsLeft = b
	return
ak:
	m.StepsLeft = b - 1
	Fn12693(m, U)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn12693(m, V)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	q = W
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = q - 8
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(q-4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aa != 0 {
		goto av
	}
aw:
	if Z != 0 {
		goto ax
	}
ay:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ab != ac {
		q = ab
		goto au
	}
	r = ac
	goto ap
av:
	m.StepsLeft = b - 1
	Fn12693(m, aa)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn12693(m, Z)
	a = m.M
	b = m.StepsLeft
	goto ay
aq:
	m.StepsLeft = b - 1
	Fn12693(m, r)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	Fn12693(m, ad)
	a = m.M
	b = m.StepsLeft
	goto at
t:
	af = 0
	a8 = m.G1
	if a8 == 2 {
		goto az
	}
	ag = af
aA:
	bf = m.G1
	if bf == 2 {
		goto aB
	}
	ah = af
aC:
	bm = m.G1
	if bm == 0 {
		goto aD
	}
	s = ag
aE:
	bo = m.G1
	ai = 0
	if base.B2i32(bo == ai)|base.B2i32(ah == ai) != 0 {
		goto aF
	}
aG:
	br = m.G1
	if br == 0 {
		goto aH
	}
aI:
	ak = 1
	bC = m.G1
	if bC == ak {
		al = ae
		am = ak
		goto d
	}
	goto u
az:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = be
	goto aA
aJ:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + aj
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = s
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + aj
	goto aI
aB:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ah = bl
	goto aC
aD:
	bn = m.G0
	f = bn - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 394
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25258260
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(f))) = 25215004
	s = f
	goto aE
aF:
	m.StepsLeft = b - 1
	bp = Fn12631(m, 28475104, 25402088, s)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aJ
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn294(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bF, bG, bH, bI, bJ, ac, bK, bL, bM, ad, j, o, bN, bO, bP int32
	var bQ, bR, bS, bT, c, bU, aL, F, bV, bW, bX, bY, bZ, G, b0, b1 int32
	var b2, b3, t, aM, aN, aO, b4, b5, b6, b7, b8, b9, ca, ae, cb, cc int32
	var p, cd, af, ag, ah, ce, aP, aQ, cf, cg, H, ch, ai, ci, cj, aR int32
	var ck, aS, aT, cl, cm, cn, co, cp, cq, I, cr, cs, ct, aU, cu, aj int32
	var cv, J, cw, cx, cy, cz, cA, K, cB, cC, cD, cE, u, aV, aW, aX int32
	var cF, cG, cH, cI, cJ, cK, cL, ak, cM, cN, q, cO, al, am, an, cP int32
	var aY, aZ, cQ, cR, L, cS, ao, cT, cU, a0, cV, a1, a2, cW, cX, cY int32
	var cZ, c0, c1, N, c2, c3, c4, a3, a4, c5, ap, c6, c7, c8, c9, da int32
	var db, dc, dd, O, de, df, dg, dh, di, dj, dk, aq, dl, a5, dm, dn int32
	var P, do, dp, a6, dq, a7, dr, a8, a9, ds, dt, du, dv, dw, ba, dx int32
	var dy, dz, dA, dB, bb, dC, d, dD, dE, dF, Q, dG, dH, dI, dJ, dK int32
	var dL, bc, dM, dN, R, ar, dO, dP, dQ, dR, dS, dT, dU, dV, bd, as int32
	var be, dW, dX, bf, dY, dZ, d0, d1, d2, d3, d4, bg, d5, d6, d7, bh int32
	var d8, i, d9, bi, ea, eb, S, ec, ed, ee, ef, eg, eh, bj, ei, ej int32
	var T, at, ek, el, em, en, eo, ep, eq, er, bk, au, bl, es, et, bm int32
	var eu, ev, ew, ex, ey, ez, eA, bn, eB, eC, eD, bo, eE, l, eF, bp int32
	var eG, eH, eI, eJ, eK, v, eL, eM, eN, eO, eP, n, k, U, V, av int32
	var eQ, eR, eS, eT, eU, eV, eW, r, eX, bq, eY, eZ, s, e0, br, e1 int32
	var e2, e3, e4, W, e5, e6, e7, aw, e8, bs, e9, w, x, y, z, fa int32
	var fb, fc, fd, fe, ff, A, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var X, fq, fr, fs, ft, Y, B, ax, ay, fu, fv, fw, fx, fy, fz, fA int32
	var Z, fB, bt, bu, fC, fD, aa, fE, fF, bv, fG, az, fH, bw, fI, aA int32
	var aB, aC, fJ, fK, fL, fM, fN, fO, ab, fP, fQ, fR, fS, fT, fU, fV int32
	var C, fW, fX, fY, aD, fZ, f0, f1, f2, f3, aE, f4, f5, f6, D, bx int32
	var by, f7, f8, f9, ga, gb, gc, gd, bz, ge, gf, gg, aF, aG, gh, bA int32
	var bB, gi, gj, bC, gk, gl, gm, gn, gp, gq, gr, aH, gs, gt, gu, bD int32
	var gv, bE, gw, e, f, g, h, gx, gy, gz, gA, gB, gC, aI, gD, gE int32
	var gF int32
	var aJ, aK int64
	E = 0
	bF = m.G1
	if bF == 2 {
		goto o
	}
	ad = E
	j = E
	o = E
p:
	bN = m.G1
	if bN == 2 {
		goto q
	}
	c = E
r:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(c == aL) != 0 {
		goto s
	}
	aj = ad
t:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(c == 1) != 0 {
		goto u
	}
	ap = aj
v:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(c == 2) != 0 {
		goto w
	}
	d = ap
x:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(c == 3) != 0 {
		goto y
	}
	Q = o
z:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(c == 4) != 0 {
		goto A
	}
	i = Q
B:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(c == 5) != 0 {
		goto C
	}
	S = j
D:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(c == 6) != 0 {
		goto E
	}
	l = S
F:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(c == 7) != 0 {
		goto G
	}
H:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 8) != 0 {
		goto I
	}
J:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 9) != 0 {
		goto K
	}
	C = d
L:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(c == 10) != 0 {
		goto M
	}
N:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(c == 11) != 0 {
		goto O
	}
	bE = C
P:
	gw = m.G1
	if gw == 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = bK
	j = bM
	o = bL
	goto p
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = h
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = e
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = f
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	m.StepsLeft = b
	return
q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	c = bT
	goto r
s:
	F = 0
	bV = m.G1
	if bV == 2 {
		goto S
	}
	t = 25175997
	aM = F
	aN = F
	aO = F
T:
	b4 = m.G1
	if b4 == 2 {
		goto U
	}
	ae = F
V:
	cb = m.G1
	if cb == 0 {
		goto W
	}
	af = aM
	ag = aN
	ah = aO
X:
	ce = m.G1
	aP = 0
	if base.B2i32(ce == aP)|base.B2i32(ae == aP) != 0 {
		goto Y
	}
	H = t
Z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ae == 1) != 0 {
		goto aa
	}
	aR = H
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		e = ad
		f = j
		g = o
		h = 0
		goto a
	}
	aj = aU
	goto t
S:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	t = b0
	aM = b3
	aN = b1
	aO = b2
	goto T
e:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aT
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ah
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aU = 0
	goto d
U:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ae = ca
	goto V
W:
	cc = m.G0
	p = cc - 32
	m.G0 = p
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aJ
	m.StepsLeft = b - 1
	cd = Fn12676(m, t)
	a = m.M
	b = m.StepsLeft
	af = p
	ag = p + 8
	ah = cd
	goto X
Y:
	aQ = 0
	m.StepsLeft = b - 1
	cf = Fn9486(m, ag, t, ah, aQ)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aS = t
		aT = aQ
		goto e
	}
	H = cf
	goto Z
aa:
	ai = 1
	m.StepsLeft = b - 1
	ci = Fn7213(m, H, ai)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == ai {
		aS = H
		aT = ai
		goto e
	}
	aR = ci
	goto ab
ac:
	m.G0 = af + 32
	aU = aR
	goto d
u:
	J = 0
	cw = m.G1
	if cw == 2 {
		goto ad
	}
	u = 25175997
	aV = J
	aW = J
	aX = J
ae:
	cF = m.G1
	if cF == 2 {
		goto af
	}
	ak = J
ag:
	cM = m.G1
	if cM == 0 {
		goto ah
	}
	al = aV
	am = aW
	an = aX
ai:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(ak == aY) != 0 {
		goto aj
	}
	L = u
ak:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(ak == 1) != 0 {
		goto al
	}
	a0 = L
am:
	cV = m.G1
	if cV == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	c5 = m.G1
	if c5 == a4 {
		e = aj
		f = j
		g = o
		h = a4
		goto a
	}
	ap = a3
	goto v
ad:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	cC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	u = cB
	aV = cE
	aW = cC
	aX = cD
	goto ae
g:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a2
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = an
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	a3 = 0
	goto f
af:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ak = cL
	goto ag
ah:
	cN = m.G0
	q = cN - 32
	m.G0 = q
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aK
	m.StepsLeft = b - 1
	cO = Fn12676(m, u)
	a = m.M
	b = m.StepsLeft
	al = q
	am = q + 8
	an = cO
	goto ai
aj:
	aZ = 0
	m.StepsLeft = b - 1
	cQ = Fn9486(m, am, u, an, aZ)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a1 = u
		a2 = aZ
		goto g
	}
	L = cQ
	goto ak
al:
	ao = 1
	m.StepsLeft = b - 1
	cT = Fn7213(m, L, ao)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == ao {
		a1 = L
		a2 = ao
		goto g
	}
	a0 = cT
	goto am
an:
	m.G0 = al + 32
	a3 = a0
	goto f
w:
	c7 = m.G1
	if c7 == 2 {
		goto ao
	}
	O = 25176004
ap:
	de = m.G1
	if de == 2 {
		goto aq
	}
	aq = 0
ar:
	dl = m.G1
	a5 = 0
	if base.B2i32(dl == a5)|base.B2i32(aq == a5) != 0 {
		goto as
	}
	P = O
at:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aq == 1) != 0 {
		goto au
	}
	a7 = P
av:
	dr = m.G1
	if dr == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dC = m.G1
	if dC == 1 {
		e = ap
		f = j
		g = o
		h = 2
		goto a
	}
	d = bb
	goto x
ao:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	O = dd
	goto ap
i:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = a9
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + ba
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a8
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + ba
	bb = 0
	goto h
aq:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aq = dk
	goto ar
as:
	m.StepsLeft = b - 1
	dm = Fn9499(m, O)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		a8 = O
		a9 = 0
		goto i
	}
	P = dm
	goto at
au:
	m.StepsLeft = b - 1
	dp = Fn10566(m, P)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dq = m.G1
	if dq == a6 {
		a8 = P
		a9 = a6
		goto i
	}
	a7 = dp
	goto av
aw:
	bb = a7
	goto h
y:
	m.StepsLeft = b - 1
	dE = Fn9946(m, 25279855, 8)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		e = d
		f = j
		g = o
		h = 3
		goto a
	}
	Q = dE
	goto z
A:
	dH = m.G1
	if dH == 2 {
		goto ax
	}
	R = d
	ar = Q
ay:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto az
	}
	bd = 0
aA:
	if base.B2i32(dO == 0)|base.B2i32(bd == 0) != 0 {
		goto aB
	}
	bf = R
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d8 = m.G1
	if d8 == 1 {
		e = d
		f = j
		g = Q
		h = 4
		goto a
	}
	i = bh
	goto B
ax:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bc)))
	dN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	R = dM
	ar = dN
	goto ay
aE:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = as
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = R
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ar
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	bh = 0
	goto j
az:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bd = dV
	goto aA
aB:
	as = 0
	be = 1
	m.StepsLeft = b - 1
	dW = Fn10711(m, R, ar, as, be, as)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == be {
		goto aE
	}
	bf = dW
	goto aC
aD:
	bh = bf
	goto j
C:
	bi = 5
	m.StepsLeft = b - 1
	ea = Fn9946(m, 25192875, bi)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		e = d
		f = j
		g = i
		h = bi
		goto a
	}
	S = ea
	goto D
E:
	ed = m.G1
	if ed == 2 {
		goto aF
	}
	T = d
	at = S
aG:
	ek = m.G1
	el = m.G1
	if el == 2 {
		goto aH
	}
	bk = 0
aI:
	if base.B2i32(ek == 0)|base.B2i32(bk == 0) != 0 {
		goto aJ
	}
	bm = T
aK:
	eu = m.G1
	if eu == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eE = m.G1
	if eE == 1 {
		e = d
		f = S
		g = i
		h = 6
		goto a
	}
	l = bo
	goto F
aF:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bj)))
	ej = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	T = ei
	at = ej
	goto aG
aM:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = au
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = T
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = at
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	bo = 0
	goto k
aH:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bk = er
	goto aI
aJ:
	au = 0
	bl = 1
	m.StepsLeft = b - 1
	es = Fn10711(m, T, at, au, bl, au)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bl {
		goto aM
	}
	bm = es
	goto aK
aL:
	bo = bm
	goto k
G:
	bp = 0
	eG = m.G1
	if eG == 2 {
		goto aN
	}
	n = d
	k = 25269999
	U = 208
	V = 1
	av = bp
aO:
	eQ = m.G1
	if eQ == 2 {
		goto aP
	}
	r = bp
aQ:
	eX = m.G1
	bq = 0
	if base.B2i32(eX == bq)|base.B2i32(r == bq) != 0 {
		goto aR
	}
	s = av
aS:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(r == 1) != 0 {
		goto aT
	}
aU:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(r == 2) != 0 {
		goto aV
	}
	W = n
aW:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(r == 3) != 0 {
		goto aX
	}
	aw = k
aY:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(r == 4) != 0 {
		goto aZ
	}
l:
	fj = m.G1
	if fj == 1 {
		e = d
		f = l
		g = i
		h = 7
		goto a
	}
	goto H
aN:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	eM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n = eL
	k = eP
	U = eM
	V = eN
	av = eO
	goto aO
b:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = z
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 20
	goto l
aP:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	r = eW
	goto aQ
aR:
	m.StepsLeft = b - 1
	eY = Fn9947(m, k)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		w = n
		x = k
		y = av
		z = 0
		goto b
	}
	s = eY
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10914(m, n, s, U, V, 2)
	a = m.M
	b = m.StepsLeft
	br = 1
	e1 = m.G1
	if e1 == br {
		w = n
		x = k
		y = s
		z = br
		goto b
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	e3 = Fn4402(m, n, 0, 10)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		w = n
		x = k
		y = s
		z = 2
		goto b
	}
	W = e3
	goto aW
aX:
	m.StepsLeft = b - 1
	e6 = Fn9947(m, k)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		w = W
		x = k
		y = s
		z = 3
		goto b
	}
	aw = e6
	goto aY
aZ:
	bs = 1
	m.StepsLeft = b - 1
	Fn10914(m, W, aw, U, V, bs)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bs {
		w = W
		x = aw
		y = s
		z = 4
		goto b
	}
	goto l
I:
	fl = m.G1
	if fl == 2 {
		goto a0
	}
	Y = l
	B = 25269999
	ax = 209
	ay = -1
a1:
	fu = m.G1
	if fu == 2 {
		goto a2
	}
	Z = 0
a3:
	fB = m.G1
	bt = 0
	if base.B2i32(fB == bt)|base.B2i32(Z == bt) != 0 {
		goto a4
	}
	aa = Y
a5:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(Z == 1) != 0 {
		goto a6
	}
	az = B
a7:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(Z == 2) != 0 {
		goto a8
	}
m:
	fS = m.G1
	if fS == 1 {
		e = d
		f = l
		g = i
		h = 8
		goto a
	}
	goto J
a0:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(X)))
	fr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = fq
	B = fr
	ax = fs
	ay = ft
	goto a1
c:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = aC
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ay
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	goto m
a2:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	Z = fA
	goto a3
a4:
	bu = 0
	m.StepsLeft = b - 1
	fC = Fn4402(m, Y, bu, 10)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		aA = Y
		aB = B
		aC = bu
		goto c
	}
	aa = fC
	goto a5
a6:
	m.StepsLeft = b - 1
	fF = Fn9947(m, B)
	a = m.M
	b = m.StepsLeft
	bv = 1
	fG = m.G1
	if fG == bv {
		aA = aa
		aB = B
		aC = bv
		goto c
	}
	az = fF
	goto a7
a8:
	bw = 1
	m.StepsLeft = b - 1
	Fn10914(m, aa, az, ax, ay, bw)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == bw {
		aA = aa
		aB = az
		aC = 2
		goto c
	}
	goto m
K:
	m.StepsLeft = b - 1
	fU = Fn9946(m, 25269999, 12)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		e = d
		f = l
		g = i
		h = 9
		goto a
	}
	C = fU
	goto L
M:
	m.StepsLeft = b - 1
	Fn4438(m, i, C, 210, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = C
		f = l
		g = i
		h = 10
		goto a
	}
	goto N
O:
	aD = 0
	fZ = m.G1
	if fZ == 2 {
		goto a9
	}
	D = 25175997
	bx = aD
	by = aD
ba:
	f7 = m.G1
	if f7 == 2 {
		goto bb
	}
	bz = aD
bc:
	ge = m.G1
	if ge == 0 {
		goto bd
	}
	aF = bx
	aG = by
be:
	gh = m.G1
	bA = 0
	if base.B2i32(gh == bA)|base.B2i32(bz == bA) != 0 {
		goto bf
	}
	bC = D
bg:
	gk = m.G1
	if gk == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gv = m.G1
	if gv == 1 {
		e = C
		f = l
		g = i
		h = 11
		goto a
	}
	bE = bD
	goto P
a9:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 12
	f3 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	D = f4
	bx = f6
	by = f5
	goto ba
bi:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = bB
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = D
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	bD = 0
	goto n
bb:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bz = gd
	goto bc
bd:
	m.StepsLeft = b - 1
	gf = Fn12676(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gg = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	aF = gf
	aG = gg
	goto be
bf:
	bB = 0
	m.StepsLeft = b - 1
	gi = Fn9945(m, D, aF, aG, bB)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto bi
	}
	bC = gi
	goto bg
bh:
	bD = bC
	goto n
Q:
	*(*int32)(unsafe.Add(a, _consts[4])) = bE
	goto R
}
func Fn370(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ax, ay, az, aA, aB, t, aC, aD, aE, aF, aG, d, V, W, u int32
	var v, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, X, j, h, aQ, aR int32
	var Y, Z, L, k, f, aS, A, N, O, aT, aa, aU, aV, ab, aW, ac int32
	var aX, P, aY, i, B, aZ, ad, a0, C, a1, a2, a3, a4, a5, D, a6 int32
	var a7, a8, c, ae, af, a9, ba, bb, bc, bd, be, bf, ag, bg, bh, ah int32
	var ai, E, aj, e, bi, bj, bk, Q, ak, al, w, am, an, R, ao, ap int32
	var bl, aq, ar, S, bm, as, bn, bo, at, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, F, bB, bC, bD, au, bE, bF, bG, l, bH, bI int32
	var bJ, G, bK, x, bL, bM, bN, bO, H, bP, av, bQ, bR, T, bS, y int32
	var I, J, K, bT, bU, bV, n, o, p, q, r, bW, bX, bY, bZ, b0 int32
	var b1, z, b2, b3, b4 int32
	var b5, U, b6, aw float64
	s = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = l0
	V = s
	W = s
	u = s
	v = s
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	g = s
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	j = V
	h = W
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	L = j
	k = u
	f = v
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	O = L
n:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	ab = O
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	i = d
	B = ab
t:
	aZ = m.G1
	if B != 0 {
		goto u
	}
	ad = 1
v:
	if ad != 0 {
		goto w
	}
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	l = B
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	G = i
B:
	bK = m.G1
	if bK != 0 {
		goto C
	}
	x = h + 12
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
	H = G
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	T = H
J:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	y = T
	I = l
	J = x
	K = f
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = aC
	V = aG
	W = aD
	u = aE
	v = aF
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = r
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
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
	g = aN
	goto h
i:
	aP = m.G0
	X = aP - 16
	m.G0 = X
	j = base.B2i32(d == 0)
	h = X
	goto j
k:
	if j != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	if d&3 != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = Y & -2
	L = Z
	k = Z
	f = Y
	goto l
m:
	A = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 25600628 {
		ab = A
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if N != 0 {
		A = N
		goto O
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, k, 25600628)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = d
		o = O
		p = k
		q = f
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = d + 20
	if f&1 == 0 {
		goto P
	}
	P = ac
Q:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	i = P
	B = base.B2i32(aY&128 == 0)
	goto t
P:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	P = aX
	goto Q
u:
	ad = aZ
	goto v
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
S:
	goto x
R:
	C = 0
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	c = i
	ae = C
	af = C
	U = float64(0)
U:
	a9 = m.G1
	if a9 == 2 {
		goto V
	}
	ag = C
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	E = ae
	aj = C
	e = af
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	S = E
aa:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(ag == as) != 0 {
		goto ab
	}
	aw = U
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
c:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
d:
	au = 1
	bE = m.G1
	if bE == au {
		n = i
		o = B
		p = k
		q = f
		r = au
		goto a
	}
	goto S
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = *(*float64)(unsafe.Add(a, uint32(D)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = a6
	ae = a8
	af = a7
	U = b5
	goto U
af:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	goto d
V:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = bf
	goto W
X:
	bh = m.G0
	ah = bh - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ai
	aj = ai & 4
	e = ah
	goto Y
Z:
	if aj != 0 {
		goto c
	}
	if E&2 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E | 2
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = 63
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = Q&ak - al + int32(uint32(Q)>>12)&31*3600 + int32(uint32(Q)>>6)&ak*60
	am = 86400
	if 86399 < uint32(w) {
		goto ah
	}
	an = w
ai:
	if w < 0 {
		goto aj
	}
	R = an
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	ao = R
	ap = al
al:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = ao + ap
	if aq < 0 {
		goto am
	}
	ar = base.B2i32(86399 < uint32(aq))
an:
	S = bl + ar
	goto aa
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = bk
	ap = bj
	goto al
ah:
	an = w - am
	goto ai
aj:
	R = w + am
	goto ak
am:
	ar = -1
	goto an
ab:
	m.StepsLeft = b - 1
	b6 = Fn486(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto af
	}
	aw = b6
	goto ac
ad:
	at = 4
	m.StepsLeft = b - 1
	Fn484(m, S, aw, e+12, e+8, e+at)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq | at
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br&131071 | bs<<22 | bt<<17
	goto c
ae:
	m.G0 = e + 16
	goto d
y:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = bG
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn479(m, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = i
		o = l
		p = k
		q = f
		r = 2
		goto a
	}
	G = bI
	goto B
C:
	x = k
	goto D
E:
	m.StepsLeft = b - 1
	Fn480(m, l, G, x)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		n = G
		o = l
		p = x
		q = f
		r = 3
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = 4800003
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = bO
	goto H
I:
	av = 1
	m.StepsLeft = b - 1
	bQ = Fn10834(m, H, 45, av, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == av {
		n = H
		o = l
		p = x
		q = f
		r = 4
		goto a
	}
	T = bQ
	goto J
K:
	m.G0 = h + 16
	m.StepsLeft = b
	return T
L:
	m.StepsLeft = b - 1
	Fn5077(m, y, 25261270)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = y
		o = I
		p = J
		q = K
		r = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn371(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ax, ay, az, aA, aB, t, aC, aD, aE, aF, aG, d, V, W, u int32
	var v, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, X, j, h, aQ, aR int32
	var Y, Z, L, k, f, aS, A, N, O, aT, aa, aU, aV, ab, aW, ac int32
	var aX, P, aY, i, B, aZ, ad, a0, C, a1, a2, a3, a4, a5, D, a6 int32
	var a7, a8, c, ae, af, a9, ba, bb, bc, bd, be, bf, ag, bg, bh, ah int32
	var ai, E, aj, e, bi, bj, bk, Q, ak, al, w, am, an, R, ao, ap int32
	var bl, aq, ar, S, bm, as, bn, bo, at, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, F, bB, bC, bD, au, bE, bF, bG, l, bH, bI int32
	var bJ, G, bK, x, bL, bM, bN, bO, H, bP, av, bQ, bR, T, bS, y int32
	var I, J, K, bT, bU, bV, n, o, p, q, r, bW, bX, bY, bZ, b0 int32
	var b1, z, b2, b3, b4 int32
	var b5, U, b6, aw float64
	s = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = l0
	V = s
	W = s
	u = s
	v = s
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	g = s
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	j = V
	h = W
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	L = j
	k = u
	f = v
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	O = L
n:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	ab = O
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	i = d
	B = ab
t:
	aZ = m.G1
	if B != 0 {
		goto u
	}
	ad = 1
v:
	if ad != 0 {
		goto w
	}
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	l = B
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	G = i
B:
	bK = m.G1
	if bK != 0 {
		goto C
	}
	x = h + 12
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
	H = G
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	T = H
J:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	y = T
	I = l
	J = x
	K = f
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = aC
	V = aG
	W = aD
	u = aE
	v = aF
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = r
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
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
	g = aN
	goto h
i:
	aP = m.G0
	X = aP - 16
	m.G0 = X
	j = base.B2i32(d == 0)
	h = X
	goto j
k:
	if j != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	if d&3 != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = Y & -2
	L = Z
	k = Z
	f = Y
	goto l
m:
	A = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 25600628 {
		ab = A
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if N != 0 {
		A = N
		goto O
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, k, 25600628)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = d
		o = O
		p = k
		q = f
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = d + 20
	if f&1 == 0 {
		goto P
	}
	P = ac
Q:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	i = P
	B = base.B2i32(aY&128 == 0)
	goto t
P:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	P = aX
	goto Q
u:
	ad = aZ
	goto v
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
S:
	goto x
R:
	C = 0
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	c = i
	ae = C
	af = C
	U = float64(0)
U:
	a9 = m.G1
	if a9 == 2 {
		goto V
	}
	ag = C
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	E = ae
	aj = C
	e = af
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	S = E
aa:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(ag == as) != 0 {
		goto ab
	}
	aw = U
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
c:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
d:
	au = 1
	bE = m.G1
	if bE == au {
		n = i
		o = B
		p = k
		q = f
		r = au
		goto a
	}
	goto S
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = *(*float64)(unsafe.Add(a, uint32(D)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = a6
	ae = a8
	af = a7
	U = b5
	goto U
af:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	goto d
V:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = bf
	goto W
X:
	bh = m.G0
	ah = bh - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ai
	aj = ai & 4
	e = ah
	goto Y
Z:
	if aj != 0 {
		goto c
	}
	if E&2 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E | 2
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = 63
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = Q&ak - al + int32(uint32(Q)>>12)&31*3600 + int32(uint32(Q)>>6)&ak*60
	am = 86400
	if 86399 < uint32(w) {
		goto ah
	}
	an = w
ai:
	if w < 0 {
		goto aj
	}
	R = an
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	ao = R
	ap = al
al:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = ao + ap
	if aq < 0 {
		goto am
	}
	ar = base.B2i32(86399 < uint32(aq))
an:
	S = bl + ar
	goto aa
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = bk
	ap = bj
	goto al
ah:
	an = w - am
	goto ai
aj:
	R = w + am
	goto ak
am:
	ar = -1
	goto an
ab:
	m.StepsLeft = b - 1
	b6 = Fn486(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto af
	}
	aw = b6
	goto ac
ad:
	at = 4
	m.StepsLeft = b - 1
	Fn484(m, S, aw, e+12, e+8, e+at)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq | at
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br&131071 | bs<<22 | bt<<17
	goto c
ae:
	m.G0 = e + 16
	goto d
y:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = bG
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn479(m, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = i
		o = l
		p = k
		q = f
		r = 2
		goto a
	}
	G = bI
	goto B
C:
	x = k
	goto D
E:
	m.StepsLeft = b - 1
	Fn480(m, l, G, x)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		n = G
		o = l
		p = x
		q = f
		r = 3
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = 4598321
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = bO
	goto H
I:
	av = 1
	m.StepsLeft = b - 1
	bQ = Fn10834(m, H, 45, av, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == av {
		n = H
		o = l
		p = x
		q = f
		r = 4
		goto a
	}
	T = bQ
	goto J
K:
	m.G0 = h + 16
	m.StepsLeft = b
	return T
L:
	m.StepsLeft = b - 1
	Fn5077(m, y, 25261270)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = y
		o = I
		p = J
		q = K
		r = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn472(m *base.Module, l0 int32, l1 float64) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, b, F, G, s int32
	var H, aJ, aK, aL, aM, aN, aO, aP, t, aQ, aR, I, J, k, p, h int32
	var aS, u, q, aT, K, aU, i, l, c, aV, L, aW, aX, N, O, aY int32
	var d, P, aZ, Q, R, S, T, a0, a1, v, w, a2, U, V, W, X int32
	var a3, a4, x, Y, Z, aa, ab, ac, a5, ad, ae, af, ag, y, z, ah int32
	var a6, A, ai, aj, a7, ak, a8, a9, B, C, al, ba, n, am, an, ao int32
	var D, ap, aq, ar, bb, as, at, au, av, bc, bd, be, bf, bg, bh, g int32
	var bi, bj, bk int32
	var bl, bm, E, o, bn, r, aw, ax, ay float64
	j = 0
	az = m.G1
	if az == 2 {
		goto b
	}
	b = l0
	E = l1
	F = j
	G = j
	s = j
	H = j
	o = float64(0)
c:
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	t = j
e:
	aQ = m.G1
	if aQ == 0 {
		goto f
	}
	k = F
	p = G
	h = H
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	u = p
	q = s
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	i = k
	l = u
	c = q
k:
	aV = m.G1
	L = 0
	if base.B2i32(aV == L)|base.B2i32(t == L) != 0 {
		goto l
	}
	r = o
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	af = i
	ag = l
o:
	y = af
	z = ag
	ah = c
	aw = r
p:
	a6 = m.G1
	if a6 == 0 {
		ar = y & z
		goto q
	}
	A = y
	ai = z
	aj = ah
	ax = aw
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9 != 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B&2 == 0 {
		goto v
	}
	D = B
w:
	if D&128 != 0 {
		goto x
	}
	ap = -133
y:
	aq = D & ap
z:
	ar = aq
q:
	bb = m.G1
	if bb == 0 {
		goto A
	}
B:
	m.StepsLeft = e
	return
b:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 36
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*float64)(unsafe.Add(a, uint32(f)+28))
	bm = *(*float64)(unsafe.Add(a, uint32(f)+4))
	b = aE
	E = bm
	F = aF
	G = aG
	s = aH
	H = aI
	o = bl
	goto c
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = av
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*float64)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(g)+28)) = ay
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 36
	m.StepsLeft = e
	return
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	t = aP
	goto e
f:
	aR = m.G0
	I = aR - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	k = J
	p = J & 128
	h = I
	goto g
h:
	if p != 0 {
		A = k
		ai = p
		aj = s
		ax = o
		goto r
	}
	u = -133
	q = k & 1
	goto i
j:
	if q != 0 {
		y = k
		z = u
		ah = q
		aw = o
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = int32(uint32(K)>>17) & 31
	l = aU
	c = int32(uint32(K)>>22) & 15
	goto k
l:
	m.StepsLeft = e - 1
	bn = Fn483(m, b)
	a = m.M
	e = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		as = i
		at = l
		au = c
		ay = o
		av = 0
		goto a
	}
	r = bn
	goto m
n:
	N = h + 12
	O = h + 8
	aY = base.B2i32(c < 3)
	d = l - aY
	if base.F64_eq(r, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto C
	}
	if c < 3 {
		goto D
	}
	w = c
E:
	a2 = base.I32_div_s(w*979-2919, int32(32))
	U = d * 1461
	V = 2
	if d < 0 {
		goto F
	}
	W = int32(uint32(U) >> (uint(V) % 32))
G:
	if d < 0 {
		goto H
	}
	a4 = base.I32_div_u_s(d, int32(100))
	x = a4
I:
	Y = i + a2 + W - x + x>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(Y), r) != 0 {
		goto J
	}
	ab = Y
	ac = 1
K:
	*(*int32)(unsafe.Add(a, uint32(O))) = ac
	*(*int32)(unsafe.Add(a, uint32(N))) = ab
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad&128 != 0 {
		goto M
	}
	ae = -133
N:
	af = ad | 1
	ag = ae
	goto o
C:
	if c < 3 {
		goto O
	}
	P = c
P:
	aZ = base.I32_div_s(P*979-2919, int32(32))
	Q = d * 1461
	R = 2
	if d < 0 {
		goto Q
	}
	S = int32(uint32(Q) >> (uint(R) % 32))
R:
	if d < 0 {
		goto S
	}
	a1 = base.I32_div_u_s(d, int32(100))
	v = a1
T:
	*(*int32)(unsafe.Add(a, uint32(N))) = i + aZ + S - v + v>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto L
O:
	P = c + 12
	goto P
Q:
	S = Q >> (uint(R) % 32)
	goto R
S:
	T = -1
	a0 = base.I32_div_u_s(d^T, int32(100))
	v = a0 ^ T
	goto T
D:
	w = c + 12
	goto E
F:
	W = U >> (uint(V) % 32)
	goto G
H:
	X = -1
	a3 = base.I32_div_u_s(d^X, int32(100))
	x = a3 ^ X
	goto I
J:
	Z = 0
	if c < 3 {
		goto U
	}
	aa = Z
V:
	ab = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l+aa+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(w+1), float64(30.6001)))), base.F64_convert_i32_s(i)), float64(-1524)))
	ac = Z
	goto K
U:
	aa = -1
	goto V
M:
	ae = -13
	goto N
s:
	m.StepsLeft = e - 1
	Fn489(m, b)
	a = m.M
	e = m.StepsLeft
	ak = 1
	a8 = m.G1
	if a8 == ak {
		as = A
		at = ai
		au = aj
		ay = ax
		av = ak
		goto a
	}
	goto t
u:
	aq = A
	goto z
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = 63
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = C&al - ba + int32(uint32(C)>>12)&31*3600 + int32(uint32(C)>>6)&al*60
	am = 86400
	if 86399 < uint32(n) {
		goto W
	}
	an = n
X:
	if n < 0 {
		goto Y
	}
	ao = an
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	D = B | 2
	goto w
W:
	an = n - am
	goto X
Y:
	ao = n + am
	goto Z
x:
	ap = -13
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = base.F32_demote_f64(E)
	m.G0 = h + 16
	goto B
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bf, c, ae, d, i, t, u, v, n, af, F, o, bg, g, bh, bi int32
	var bj, ag, ah, bk, p, ai, bl, bm, G, aj, ak, al, H, bn, am, bo int32
	var bp, bq, br, I, bs, bt, bu, bv, j, bw, an, ao, ap, aq, bx, by int32
	var J, ar, as, K, bz, bA, at, au, av, bB, e, L, w, bC, bD, x int32
	var bE, bF, N, aw, ax, ay, az, aA, O, bG, bH, aB, P, aC, aD, aE int32
	var Q, aF, aG, aH, aI, bI, bJ, R, k, y, z, A, q, aJ, S, r int32
	var bK, h, bL, bM, bN, aK, aL, bO, s, aM, bP, bQ, T, aN, aO, aP int32
	var U, bR, aQ, bS, bT, bU, bV, V, bW, bX, bY, bZ, l, b0, B, b1 int32
	var b2, W, aR, aS, aT, aU, X, aV, Y, b3, b4, aW, aX, aY, aZ, a0 int32
	var b5, f, Z, C, b6, b7, D, b8, b9, aa, a1, a2, a3, a4, a5, ab int32
	var ca, cb, a6, ac, a7, a8, a9, ad, ba, bb, bc, bd, be, cc, cd, ce int32
	var E int32
	bf = m.G0
	c = bf - 32
	m.G0 = c
	if l1 < 0 {
		goto d
	}
	R = l1
e:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	B = l0 - 1
	if B < 0 {
		goto g
	}
	b2 = base.I32_div_u_s(B, int32(100))
	W = b2
h:
	aR = B * 1461
	aS = 2
	if B < 0 {
		goto i
	}
	aT = int32(uint32(aR) >> (uint(aS) % 32))
j:
	aU = aT - W + W>>2 + 1721426
k:
	if l2 < 0 {
		goto l
	}
	X = l2
m:
	aV = aU + 6
	Y = aV - l3
	if Y <= -2 {
		goto n
	}
	b4 = base.I32_rem_u_s(Y+1, int32(7))
	aW = b4
o:
	aX = 7
	aY = X + R*aX + aV - aW - aX
	*(*int32)(unsafe.Add(b, uint32(l7))) = aY
	*(*int32)(unsafe.Add(b, uint32(l8))) = base.B2i32(base.F64_gt(l4, base.F64_convert_i32_s(aY)) == 0)
	aZ = *(*int32)(unsafe.Add(b, uint32(l7)))
	a0 = c + 12
	b5 = m.G0
	f = b5 - 32
	m.G0 = f
	m.StepsLeft = a - 1
	Fn484(m, aZ, l4, a0, f+20, f+16)
	b = m.M
	a = m.StepsLeft
	Z = *(*int32)(unsafe.Add(b, uint32(a0)))
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto p
	}
	D = Z - 1
	if D < 0 {
		goto q
	}
	b9 = base.I32_div_u_s(D, int32(100))
	aa = b9
r:
	a1 = D * 1461
	a2 = 2
	if D < 0 {
		goto s
	}
	a3 = int32(uint32(a1) >> (uint(a2) % 32))
t:
	a4 = a3 - aa + aa>>2 + 1721426
u:
	a5 = a4 + 6
	ab = a5 - l3
	if ab <= -2 {
		goto v
	}
	cb = base.I32_rem_u_s(ab+1, int32(7))
	a6 = cb
w:
	ac = a6 - a5 + aZ
	if ac <= -8 {
		goto x
	}
	ad = 7
	ba = ac + ad
	bb = base.I32_div_u_s(ba, ad)
	bc = ba - bb*ad
	bd = bb
y:
	*(*int32)(unsafe.Add(b, uint32(l5))) = bd
	*(*int32)(unsafe.Add(b, uint32(l6))) = bc
	m.G0 = f + 32
	be = 0
	cc = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l0 != cc {
		E = be
		goto c
	}
	cd = *(*int32)(unsafe.Add(b, uint32(l5)))
	if R != cd {
		E = be
		goto c
	}
	ce = *(*int32)(unsafe.Add(b, uint32(l6)))
	E = base.B2i32(X == ce)
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return E
d:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto z
	}
	an = l0 * 1461
	ao = 2
	if l0 < 0 {
		goto A
	}
	ap = int32(uint32(an) >> (uint(ao) % 32))
B:
	if l0 < 0 {
		goto C
	}
	by = base.I32_div_u_s(l0, int32(100))
	J = by
D:
	ar = ap - J + J>>2 + 1721426
E:
	as = ar + 6
	K = as - l3
	if K <= -2 {
		goto F
	}
	bA = base.I32_rem_u_s(K+1, int32(7))
	at = bA
G:
	au = l3 + l1*7 + as - at
	av = c + 12
	bB = m.G0
	e = bB - 32
	m.G0 = e
	m.StepsLeft = a - 1
	Fn484(m, au, l4, av, e+20, e+16)
	b = m.M
	a = m.StepsLeft
	L = *(*int32)(unsafe.Add(b, uint32(av)))
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto H
	}
	x = L - 1
	if x < 0 {
		goto I
	}
	bF = base.I32_div_u_s(x, int32(100))
	N = bF
J:
	aw = x * 1461
	ax = 2
	if x < 0 {
		goto K
	}
	ay = int32(uint32(aw) >> (uint(ax) % 32))
L:
	az = ay - N + N>>2 + 1721426
M:
	aA = az + 6
	O = aA - l3
	if O <= -2 {
		goto N
	}
	bH = base.I32_rem_u_s(O+1, int32(7))
	aB = bH
O:
	P = aB - aA + au
	if P <= -8 {
		goto P
	}
	Q = 7
	aF = P + Q
	aG = base.I32_div_u_s(aF, Q)
	aH = aF - aG*Q
	aI = aG
Q:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = aI
	*(*int32)(unsafe.Add(b, uint32(c+4))) = aH
	m.G0 = e + 32
	bI = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bI != l0 {
		E = 0
		goto c
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = bJ
	goto e
z:
	ae = 1
	d = l0 + ae
	i = ae
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = c + 28
	v = c + 24
	n = c + 20
	af = 16
	F = c + af
	o = 0
	bg = m.G0
	g = bg - af
	m.G0 = g
	if i < 0 {
		goto S
	}
	I = i
T:
	m.StepsLeft = a - 1
	Fn491(m, d, t, I, l4, n, F)
	b = m.M
	a = m.StepsLeft
	bs = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn484(m, bs, l4, g+4, u, v)
	b = m.M
	a = m.StepsLeft
	bt = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bt != d {
		j = o
		goto a
	}
	bu = *(*int32)(unsafe.Add(b, uint32(u)))
	if bu != t {
		j = o
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(v)))
	j = base.B2i32(bv == I)
a:
	m.G0 = g + 16
	if j == 0 {
		goto U
	}
V:
	bw = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ar = bw
	goto E
W:
	j = o
	goto a
S:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto X
	}
	bh = base.I32_rem_s(d, int32(100))
	if d&3 == 0 {
		goto Y
	}
Z:
	if d < 0 {
		goto aa
	}
	bj = base.I32_rem_u_s(d, int32(400))
	ag = bj
ab:
	ah = base.B2i32(ag == 0)
ac:
	bk = *(*int32)(unsafe.Add(b, uint32(ah*52)+uint32(_consts[5])))
	p = d - 1
	if p < 0 {
		goto ad
	}
	bm = base.I32_div_u_s(p, int32(100))
	G = bm
ae:
	aj = p * 1461
	ak = 2
	if p < 0 {
		goto af
	}
	al = int32(uint32(aj) >> (uint(ak) % 32))
ag:
	*(*int32)(unsafe.Add(b, uint32(n))) = 306 + al + bk - G + G>>2 + 1721119
	*(*int32)(unsafe.Add(b, uint32(F))) = 1
ah:
	bo = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn484(m, i+bo+1, l4, g+4, u, v)
	b = m.M
	a = m.StepsLeft
	bp = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bp != d {
		j = o
		goto a
	}
	bq = *(*int32)(unsafe.Add(b, uint32(u)))
	if bq != t {
		j = o
		goto a
	}
	br = *(*int32)(unsafe.Add(b, uint32(v)))
	I = br
	goto T
X:
	H = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bn = Fn508(m, d, t, H^31, l4, g+12, g+8, n, F)
	b = m.M
	a = m.StepsLeft
	if bn != 0 {
		goto ah
	}
	am = H + 1
	if am != 30 {
		H = am
		goto ai
	}
	goto W
Y:
	if bh != 0 {
		ah = 1
		goto ac
	}
	goto Z
aa:
	bi = base.I32_rem_u_s(d^-1, int32(400))
	ag = 399 - bi
	goto ab
ad:
	ai = -1
	bl = base.I32_div_u_s(p^ai, int32(100))
	G = bl ^ ai
	goto ae
af:
	al = aj >> (uint(ak) % 32)
	goto ag
U:
	if i != 30 {
		i = i + 1
		goto R
	}
	goto V
A:
	ap = an >> (uint(ao) % 32)
	goto B
C:
	aq = -1
	bx = base.I32_div_u_s(l0^aq, int32(100))
	J = bx ^ aq
	goto D
F:
	bz = base.I32_rem_u_s(-2-K, int32(7))
	at = 6 - bz
	goto G
H:
	w = 1
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bC = Fn508(m, L, 1, w, l4, e+28, e+24, e+12, e+8)
	b = m.M
	a = m.StepsLeft
	if bC == 0 {
		goto ak
	}
al:
	bD = *(*int32)(unsafe.Add(b, uint32(e)+12))
	az = bD
	goto M
ak:
	if w != 30 {
		w = w + 1
		goto aj
	}
	goto al
I:
	bE = base.I32_div_u_s(0-L, int32(100))
	N = bE ^ -1
	goto J
K:
	ay = aw >> (uint(ax) % 32)
	goto L
N:
	bG = base.I32_rem_u_s(-2-O, int32(7))
	aB = 6 - bG
	goto O
P:
	aC = -8 - P
	aD = 7
	aE = base.I32_div_u_s(aC, aD)
	aH = aE*aD - aC + 6
	aI = aE ^ -1
	goto Q
f:
	k = 1
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = c + 28
	A = c + 24
	q = c + 20
	aJ = 16
	S = c + aJ
	r = 0
	bK = m.G0
	h = bK - aJ
	m.G0 = h
	if k < 0 {
		goto an
	}
	V = k
ao:
	m.StepsLeft = a - 1
	Fn491(m, l0, y, V, l4, q, S)
	b = m.M
	a = m.StepsLeft
	bW = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	Fn484(m, bW, l4, h+4, z, A)
	b = m.M
	a = m.StepsLeft
	bX = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if bX != l0 {
		l = r
		goto b
	}
	bY = *(*int32)(unsafe.Add(b, uint32(z)))
	if bY != y {
		l = r
		goto b
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(A)))
	l = base.B2i32(bZ == V)
b:
	m.G0 = h + 16
	if l == 0 {
		goto ap
	}
aq:
	b0 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aU = b0
	goto k
ar:
	l = r
	goto b
an:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto as
	}
	bL = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto at
	}
au:
	if l0 < 0 {
		goto av
	}
	bN = base.I32_rem_u_s(l0, int32(400))
	aK = bN
aw:
	aL = base.B2i32(aK == 0)
ax:
	bO = *(*int32)(unsafe.Add(b, uint32(aL*52)+uint32(_consts[5])))
	s = l0 - 1
	if s < 0 {
		goto ay
	}
	bQ = base.I32_div_u_s(s, int32(100))
	T = bQ
az:
	aN = s * 1461
	aO = 2
	if s < 0 {
		goto aA
	}
	aP = int32(uint32(aN) >> (uint(aO) % 32))
aB:
	*(*int32)(unsafe.Add(b, uint32(q))) = 306 + aP + bO - T + T>>2 + 1721119
	*(*int32)(unsafe.Add(b, uint32(S))) = 1
aC:
	bS = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	Fn484(m, k+bS+1, l4, h+4, z, A)
	b = m.M
	a = m.StepsLeft
	bT = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if bT != l0 {
		l = r
		goto b
	}
	bU = *(*int32)(unsafe.Add(b, uint32(z)))
	if bU != y {
		l = r
		goto b
	}
	bV = *(*int32)(unsafe.Add(b, uint32(A)))
	V = bV
	goto ao
as:
	U = 0
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bR = Fn508(m, l0, y, U^31, l4, h+12, h+8, q, S)
	b = m.M
	a = m.StepsLeft
	if bR != 0 {
		goto aC
	}
	aQ = U + 1
	if aQ != 30 {
		U = aQ
		goto aD
	}
	goto ar
at:
	if bL != 0 {
		aL = 1
		goto ax
	}
	goto au
av:
	bM = base.I32_rem_u_s(l0^-1, int32(400))
	aK = 399 - bM
	goto aw
ay:
	aM = -1
	bP = base.I32_div_u_s(s^aM, int32(100))
	T = bP ^ aM
	goto az
aA:
	aP = aN >> (uint(aO) % 32)
	goto aB
ap:
	if k != 30 {
		k = k + 1
		goto am
	}
	goto aq
g:
	b1 = base.I32_div_u_s(0-l0, int32(100))
	W = b1 ^ -1
	goto h
i:
	aT = aR >> (uint(aS) % 32)
	goto j
l:
	X = l2 + 7
	goto m
n:
	b3 = base.I32_rem_u_s(-2-Y, int32(7))
	aW = 6 - b3
	goto o
p:
	C = 1
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b6 = Fn508(m, Z, 1, C, l4, f+28, f+24, f+12, f+8)
	b = m.M
	a = m.StepsLeft
	if b6 == 0 {
		goto aF
	}
aG:
	b7 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	a4 = b7
	goto u
aF:
	if C != 30 {
		C = C + 1
		goto aE
	}
	goto aG
q:
	b8 = base.I32_div_u_s(0-Z, int32(100))
	aa = b8 ^ -1
	goto r
s:
	a3 = a1 >> (uint(a2) % 32)
	goto t
v:
	ca = base.I32_rem_u_s(-2-ab, int32(7))
	a6 = 6 - ca
	goto w
x:
	a7 = -8 - ac
	a8 = 7
	a9 = base.I32_div_u_s(a7, a8)
	bc = a9*a8 - a7 + 6
	bd = a9 ^ -1
	goto y
}
func Fn682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, au, av, aw, ax, ay, n, az, aA, aB, aC, aD, o, e, T, U int32
	var V, aE, aF, aG, aH, aI, aJ, aK, d, aL, aM, v, w, c, H, aN int32
	var W, X, aO, aP, I, aQ, f, aR, x, aS, aT, Y, aU, p, aV, aW int32
	var aX, q, aY, aZ, a0, a1, y, a2, Z, a3, a4, a5, a6, a7, aa, a8 int32
	var a9, z, ab, ba, bb, bc, bd, be, bf, bg, ac, bh, bi, A, B, bj int32
	var ad, bk, bl, ae, bm, bn, bo, bp, bq, br, bs, af, bt, bu, bv, ag int32
	var bw, J, bx, C, r, by, bz, s, bA, ah, bB, bC, bD, K, bE, L int32
	var bF, ai, bG, bH, bI, bJ, bK, D, bL, bM, bN, bO, N, O, P, aj int32
	var bP, bQ, bR, bS, bT, bU, bV, Q, bW, bX, l, E, F, g, bY, ak int32
	var al, bZ, b0, b1, b2, R, b3, S, b4, b5, am, b6, an, ao, b7, b8 int32
	var b9, ca, cb, cc, G, cd, ce, cf, ap, cg, aq, ar, ch, h, i, j int32
	var k, ci, cj, ck, cl, cm, cn, t, co, cp, cq int32
	var as, at int64
	u = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	o = l0
	e = l1
	T = u
	U = u
	V = u
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	d = u
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	w = T
	c = U
	H = V
j:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(d == W) != 0 {
		goto k
	}
	I = w
l:
	aQ = m.G1
	if aQ != 0 {
		goto m
	}
	f = base.B2i32(I == 0)
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	x = o
p:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	p = x
r:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	q = e
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
v:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	y = p
x:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
	J = q
z:
	bx = m.G1
	if bx == 0 {
		ar = J
		goto A
	}
	C = y
	r = J
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	s = f
D:
	bA = m.G1
	if s != 0 {
		goto E
	}
	ah = 1
F:
	if ah != 0 {
		goto G
	}
	L = s
H:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
	aq = r
J:
	ar = aq
A:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = az
	e = aD
	T = aA
	U = aB
	V = aC
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = k
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = H
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto h
i:
	aM = m.G0
	v = aM - 48
	m.G0 = v
	w = v + 40
	c = v
	H = v + 32
	goto j
k:
	X = 0
	m.StepsLeft = b - 1
	aO = Fn726(m, o, e, w, H, X)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		h = o
		i = e
		j = w
		k = X
		goto a
	}
	I = aO
	goto l
m:
	f = I
	goto n
o:
	if f != 0 {
		C = o
		r = e
		goto B
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as
	x = c + 8
	goto p
q:
	m.StepsLeft = b - 1
	aT = Fn717(m, x)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aU = m.G1
	if aU == Y {
		h = x
		i = e
		j = f
		k = Y
		goto a
	}
	p = aT
	goto r
s:
	m.StepsLeft = b - 1
	aW = Fn671(m, p)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = p
		i = e
		j = f
		k = 2
		goto a
	}
	q = aW
	goto t
u:
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	goto v
w:
	m.StepsLeft = b - 1
	a0 = Fn717(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = p
		i = q
		j = f
		k = 3
		goto a
	}
	y = a0
	goto x
y:
	Z = 0
	a3 = m.G1
	if a3 == 2 {
		goto L
	}
	z = y
	ab = Z
M:
	ba = m.G1
	if ba == 2 {
		goto N
	}
	ac = Z
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	B = ab
Q:
	bj = m.G1
	ad = 0
	if base.B2i32(bj == ad)|base.B2i32(ac == ad) != 0 {
		goto R
	}
	ae = z
S:
	bm = m.G1
	if bm == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		h = y
		i = q
		j = f
		k = 4
		goto a
	}
	J = ag
	goto z
L:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = a8
	ab = a9
	goto M
U:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = B
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	ag = 0
	goto b
N:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bg
	goto O
P:
	bi = m.G0
	A = bi - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	B = A
	goto Q
R:
	m.StepsLeft = b - 1
	bk = Fn3966(m, 2, B)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto U
	}
	ae = bk
	goto S
T:
	m.G0 = B + 16
	ag = ae
	goto b
C:
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	s = bz
	goto D
E:
	ah = bA
	goto F
G:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
	K = s
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
Y:
	L = K
	goto H
V:
	m.StepsLeft = b - 1
	bC = Fn9946(m, 25281402, 6)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = C
		i = r
		j = s
		k = 5
		goto a
	}
	K = bC
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[6])) = K
	goto Y
I:
	ai = 0
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	N = C
	O = r
	P = L
	aj = ai
aa:
	bP = m.G1
	if bP == 2 {
		goto ab
	}
	Q = ai
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	E = N
	F = O
	g = aj
ae:
	bY = m.G1
	ak = 0
	if base.B2i32(bY == ak)|base.B2i32(Q == ak) != 0 {
		goto af
	}
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	R = E
ai:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(Q == 1) != 0 {
		goto aj
	}
	am = F
ak:
	b6 = m.G1
	if b6 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cg = m.G1
	if cg == 1 {
		h = C
		i = r
		j = L
		k = 6
		goto a
	}
	aq = ap
	goto J
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	N = bL
	O = bM
	P = bN
	aj = bO
	goto aa
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ao
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	ap = 0
	goto c
ab:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	Q = bV
	goto ac
ad:
	bX = m.G0
	l = bX - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	E = l + 12
	F = l + 8
	g = l
	goto ae
af:
	al = 1
	m.StepsLeft = b - 1
	Fn7386(m, E, F, al)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == al {
		an = E
		ao = 0
		goto d
	}
	goto ag
ah:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = b2
	goto ai
aj:
	S = 1
	m.StepsLeft = b - 1
	b4 = Fn10834(m, R, P, S, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == S {
		an = R
		ao = S
		goto d
	}
	am = b4
	goto ak
al:
	m.G0 = g + 16
	ap = am
	goto c
K:
	m.G0 = c + 48
	m.StepsLeft = b
	return ar
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, c, f, n, P, o, t, u, v, w, Q, x, y, z, R, S int32
	var A, g, h, B, C, T, p, d, U, D, E, V, F, W, q, G int32
	var H, I, X, Y, Z, J, i, b, K, j, r, L, k, l, N, O int32
	s = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	if s <= f {
		goto g
	}
	if 0 <= base.I32_extend8_s(c) {
		goto e
	}
	y = -1
	if f == y {
		goto h
	}
	z = y
i:
	b = c
	K = z
j:
	if uint32(b-41921) <= 25 {
		goto k
	}
	if uint32(b-42657) <= 23 {
		goto l
	}
	if uint32(b-42913) < 33 {
		goto m
	}
	j = b
n:
	if uint32(b-41953) <= 25 {
		k = j
		l = b - 32
		goto f
	}
	if 23 < uint32(b-42689) {
		r = j
		goto c
	}
	k = j
	l = b - 32
f:
	if b != k {
		goto o
	}
	if b == l {
		O = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
q:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	O = N
p:
	m.StepsLeft = e
	return O
b:
	b = d
	K = i
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(W|f<<8)+uint32(_consts[7]))))
	if q < 0 {
		goto s
	}
	I = l1 + 2
	if l2 == I {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y|q<<8)+uint32(_consts[7]))))
	if Z == 255 {
		goto u
	}
	J = -1
v:
	i = J
	goto b
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((D-65)&255) < 26 {
		goto w
	}
	if 25 < uint32((D-97)&255) {
		F = 0
		goto x
	}
	E = -32
y:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = E + V
	F = 1
x:
	m.StepsLeft = e
	return F
a:
	if uint32(d) < 128 {
		goto e
	}
	if l2 != n {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[8])))
	i = 0 - U
	goto b
d:
	if g < 2 {
		d = c
		goto a
	}
	if uint32(l2) <= uint32(n) {
		d = c
		goto a
	}
	h = 0
	B = c
z:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	C = l1 + h
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	p = T | B<<8
	if g <= h+2 {
		d = p
		goto a
	}
	if uint32(C+2) < uint32(l2) {
		h = h + 1
		B = p
		goto z
	}
	d = p
	goto a
A:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R|o<<8)+uint32(_consts[7]))))
	if S == 255 {
		goto B
	}
	A = -1
C:
	g = A
	goto d
g:
	n = l1 + 1
	if l2 != n {
		goto D
	}
	w = s
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[8])))
	x = w - Q
	if x == 1 {
		d = c
		goto a
	}
	g = x
	goto d
D:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(P|f<<8)+uint32(_consts[7]))))
	if o < 0 {
		goto F
	}
	v = l1 + 2
	if v != l2 {
		goto A
	}
	w = 1
	goto E
F:
	t = -1
	if o == t {
		goto G
	}
	u = t
H:
	g = u
	goto d
G:
	u = 2
	goto H
h:
	z = 1
	goto i
B:
	A = 3
	goto C
w:
	E = 32
	goto y
s:
	G = -1
	if q == G {
		goto I
	}
	H = G
J:
	i = H
	goto b
I:
	H = 2
	goto J
t:
	X = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[8])))
	i = 1 - X
	goto b
u:
	J = 3
	goto v
c:
	if uint32(b-42961) < 33 {
		goto K
	}
	L = b
L:
	k = r
	l = L
	goto f
k:
	r = b | 32
	goto c
l:
	r = b + 32
	goto c
m:
	j = b + 48
	goto n
K:
	L = b - 48
	goto L
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k
	goto q
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, aA, b, A int32
	var h, V, B, C, j, aB, aC, aD, aE, aF, aG, aH, s, aI, t, aJ int32
	var W, X, D, d, u, aK, aL, Y, v, n, aM, e, aN, Z, aa, aO int32
	var aP, f, aQ, o, w, ab, E, aR, F, G, H, x, y, aS, aT, ac int32
	var aU, k, p, q, r, aV, z, I, ad, J, aW, K, ae, L, af, N int32
	var ag, aX, ah, ai, aj, ak, aY, al, am, an, ao, aZ, a0, O, a1, a2 int32
	var a3, P, Q, R, S, T, U, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	_ = aT
	l = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	b = l0
	A = l1
	h = l2
	V = l
	B = l
	C = l
	j = l
d:
	aB = m.G1
	if aB == 2 {
		goto e
	}
	s = l
f:
	aI = m.G1
	if aI != 0 {
		goto g
	}
	t = base.B2i32(h == 0)
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	D = t
	d = B
	u = C
j:
	aK = m.G1
	if aK|D == 0 {
		goto k
	}
	aL = m.G1
	if aL == 0 {
		goto l
	}
	v = D
	n = u
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	e = j
o:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(s == Z) != 0 {
		goto p
	}
	f = n
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	ab = f
	E = e
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	H = v
	x = ab
	y = E
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	k = H
	p = d
	q = x
	r = y
a:
	aV = m.G1
	if aV == 0 {
		goto x
	}
y:
	z = k
	I = p
	ad = q
	J = r
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	ae = ad
B:
	L = z
	af = I
	N = ae
	ag = J
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
E:
	ah = L
	ai = af
	aj = N
	ak = ag
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	al = ah
	am = ai
	an = aj
	ao = ak
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	O = b
J:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(s == 2) != 0 {
		goto K
	}
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	m.StepsLeft = c
	return
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b = au
	A = av
	h = aw
	V = ax
	B = aA
	C = ay
	j = az
	goto d
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = R
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
	m.StepsLeft = c
	return
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	s = aH
	goto f
g:
	t = V
	goto h
i:
	if t != 0 {
		ah = t
		ai = B
		aj = C
		ak = j
		goto F
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = W + h
	D = base.B2i32(4096 <= uint32(X))
	d = W
	u = X
	goto j
k:
	L = d
	af = d
	N = u
	ag = j
	goto C
l:
	if d != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		v = base.B2i32(Y == 0)
		n = Y
		goto m
	}
	z = 0
	I = d
	ad = u
	J = j
	goto z
n:
	if v != 0 {
		ab = n
		E = j
		goto s
	}
	e = b + 56
	goto o
p:
	aa = 1
	m.StepsLeft = c - 1
	aO = Fn12637(m, e, aa, d, n)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == aa {
		P = b
		Q = v
		R = d
		S = n
		T = e
		U = 0
		goto b
	}
	f = aO
	goto q
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(o) <= uint32(f) {
		k = 0
		p = o
		q = f
		r = e
		goto a
	}
	w = o - f
	if w == 0 {
		k = w
		p = o
		q = f
		r = e
		goto a
	}
	base.MemoryCopy(m, e, f+e, w)
	k = w
	p = o
	q = f
	r = e
	goto a
t:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == F {
		k = F
		p = d
		q = G
		r = E
		goto a
	}
	H = F
	x = G
	y = b + 56
	goto u
v:
	m.StepsLeft = c - 1
	aT = Fn9518(m, x, y, d)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aU = m.G1
	if aU == ac {
		P = b
		Q = H
		R = d
		S = x
		T = y
		U = ac
		goto b
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto y
A:
	K = h + z
	if 4096 <= uint32(K) {
		al = z
		am = I
		an = K
		ao = J
		goto H
	}
	ae = K
	goto B
D:
	if h != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto E
N:
	base.MemoryCopy(m, b+L+56, A, h)
	goto O
G:
	m.StepsLeft = c
	return
I:
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	O = a0
	goto J
K:
	m.StepsLeft = c - 1
	Fn5036(m, O, 25218770, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		P = O
		Q = al
		R = am
		S = an
		T = ao
		U = 2
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ap, aq, ar, as, at, k, au, av, aw, ax, ay, e, z, c, Y int32
	var J, az, aA, aB, aC, aD, aE, aF, f, aG, d, aH, aI, g, h, aJ int32
	var Z, aa, aK, ab, ac, K, l, A, i, aL, B, L, N, aM, ad, aN int32
	var aO, ae, aP, af, aQ, O, ag, j, C, n, aR, aS, ah, aT, D, aU int32
	var aV, o, E, F, G, aW, ai, aX, aY, aZ, a0, a1, P, a2, a3, a4 int32
	var H, Q, R, a5, a6, a7, a8, a9, ba, bb, S, bc, aj, bd, be, T int32
	var bf, ak, bg, bh, al, am, bi, bj, bk, bl, bm, bn, U, bo, bp, bq int32
	var br, bs, p, q, r, s, bt, bu, bv, V, W, an, ao, bw, bx, X int32
	var by, bz, bA, t, u, v, w, x, bB, bC, bD, bE, bF, bG, y, bH int32
	var bI, bJ int32
	I = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	e = l0
	z = l1
	c = l2
	Y = I
	J = I
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	f = I
h:
	aG = m.G1
	if aG != 0 {
		goto i
	}
	d = base.B2i32(e < 0)
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	K = e
	l = z
	A = d
	i = J
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	N = K
n:
	aM = m.G1
	ad = 0
	if base.B2i32(aM == ad)|base.B2i32(f == ad) != 0 {
		goto o
	}
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	ae = N
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	j = ae
	C = l
	n = A
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	D = C
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	o = j
	E = D
	F = n
	G = i
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	bs = m.G1
	if bs == 0 {
		goto z
	}
	p = o
	q = E
	r = F
	s = G
b:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	V = p
	W = q
	an = r
	ao = s
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	X = V
F:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bA = m.G1
	if bA == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = au
	z = ay
	c = av
	Y = aw
	J = ax
	goto f
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = x
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	f = aF
	goto h
i:
	d = Y
	goto j
k:
	if d != 0 {
		o = e
		E = z
		F = d
		G = J
		goto c
	}
	if e == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	g = base.B2i32(e == 1)
	h = aI
K:
	if g == 0 {
		o = e
		E = h
		F = d
		G = g
		goto c
	}
	aJ = base.B2i32(c == 0)
	if c == 0 {
		p = aJ
		q = h
		r = d
		s = g
		goto b
	}
	Z = c & 3
	if Z != 0 {
		p = Z
		q = h
		r = d
		s = g
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = base.B2i32(aa&31 != 12)
	if aa&31 != 12 {
		p = aK
		q = h
		r = d
		s = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = ab & -2
	K = ac
	l = h
	A = ac
	i = ab
	goto l
J:
	g = 1
	h = 2
	goto K
m:
	B = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27705544 {
		ae = B
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if L != 0 {
		B = L
		goto L
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, A, 27705544)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		t = N
		u = l
		v = A
		w = i
		x = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = c + 20
	if i&1 == 0 {
		goto M
	}
	O = af
N:
	if l == 2 {
		goto O
	}
	ag = l >> 1
P:
	j = O
	C = ag
	n = O + 20
	goto t
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	O = aQ
	goto N
O:
	ag = 15
	goto P
u:
	m.StepsLeft = b - 1
	aS = Fn1770(m, n, C, 25340022, 56)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aT = m.G1
	if aT == ah {
		t = j
		u = C
		v = n
		w = i
		x = ah
		goto a
	}
	D = aS
	goto v
w:
	if D != 0 {
		V = j
		W = D
		an = n
		ao = i
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV | 1
	m.StepsLeft = b
	return c
x:
	ai = 0
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	H = o
	Q = ai
	R = 1
R:
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	S = ai
T:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(S == aj) != 0 {
		goto U
	}
	T = H
V:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(S == 1) != 0 {
		goto W
	}
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
Z:
	br = m.G1
	if br == 1 {
		t = o
		u = E
		v = F
		w = G
		x = 2
		goto a
	}
	goto y
Q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	H = a2
	Q = a3
	R = a4
	goto R
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = am
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(U))) = al
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	goto Z
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = bb
	goto T
U:
	m.StepsLeft = b - 1
	bd = Fn10800(m, H, Q, R)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		al = H
		am = 0
		goto d
	}
	T = bd
	goto V
W:
	m.StepsLeft = b - 1
	Fn5210(m, T)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bg = m.G1
	if bg == ak {
		al = T
		am = ak
		goto d
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25238032)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		t = p
		u = q
		v = r
		w = s
		x = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bx = *(*int32)(unsafe.Add(a, uint32(V)+44))
	X = bx
	goto F
G:
	m.StepsLeft = b - 1
	Fn1883(m, W, X)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		t = X
		u = W
		v = an
		w = ao
		x = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1864(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, as, at, au, av, aw, y, ax, ay, az, aA, c, W, h, i, aB int32
	var aC, aD, aE, aF, aG, aH, e, aI, f, aJ, aK, X, Y, j, J, z int32
	var aL, A, K, L, aM, Z, aN, aO, N, aP, aa, aQ, B, C, ab, d int32
	var k, O, l, aR, aS, P, D, aT, aU, n, Q, ac, ad, aV, ae, aW int32
	var aX, R, S, E, T, aY, af, aZ, a0, a1, a2, a3, ag, a4, a5, F int32
	var ah, a6, a7, a8, a9, ba, bb, bc, ai, bd, be, U, bf, aj, bg, bh int32
	var ak, bi, bj, bk, bl, bm, bn, bo, al, bp, bq, br, am, bs, an, G int32
	var H, o, bt, g, p, q, r, bu, bv, bw, ao, ap, aq, ar, bx, by int32
	var V, bz, bA, bB, s, t, u, v, w, bC, bD, bE, bF, bG, bH, I int32
	var bI, bJ, bK int32
	x = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	W = x
	h = x
	i = x
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	e = x
h:
	aI = m.G1
	if aI != 0 {
		goto i
	}
	f = base.B2i32(c == 0)
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	j = f
	J = h
	z = i
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	L = J
n:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(e == Z) != 0 {
		goto o
	}
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	N = L
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	d = c
	k = j
	O = N
	l = z
t:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto u
	}
	if k != 0 {
		G = d
		H = k
		o = O
		goto b
	}
	P = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != P {
		goto v
	}
w:
	n = D
	Q = P
	ac = l & 512
x:
	if ac != 0 {
		goto y
	}
	ad = 1
z:
	if ad != 0 {
		goto A
	}
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	E = d
	T = Q
D:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	an = T
F:
	G = E
	H = n
	o = an
b:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	g = G
	p = H
	q = o
	r = l
c:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	ao = g
	ap = p
	aq = q
	ar = r
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	V = ao
M:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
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
	y = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(y)+12))
	az = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = ax
	W = aA
	h = az
	i = ay
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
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
	e = aH
	goto h
i:
	f = W
	goto j
k:
	if f != 0 {
		g = c
		p = f
		q = h
		r = i
		goto c
	}
	if c&3 != 0 {
		g = c
		p = f
		q = h
		r = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		g = c
		p = f
		q = h
		r = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = X & -2
	j = Y
	J = Y
	z = X
	goto l
m:
	A = J
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27705632 {
		N = A
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if K != 0 {
		A = K
		goto Q
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27705632)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		s = c
		t = j
		u = L
		v = z
		w = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = c + 20
	if z&1 == 0 {
		goto R
	}
	B = aa
S:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C&64 != 0 {
		ao = B
		ap = j
		aq = N
		ar = C
		goto K
	}
	ab = 5
	d = B
	k = base.B2i32(C&ab != ab)
	O = 2
	l = C
	goto t
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	B = aQ
	goto S
u:
	n = k
	Q = O
	ac = k
	goto x
v:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aT != aU {
		G = d
		H = D
		o = P
		goto b
	}
	goto w
y:
	ad = aR
	goto z
A:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
U:
	goto B
T:
	m.StepsLeft = b - 1
	Fn1911(m, d, 2)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aW = m.G1
	if aW == ae {
		s = d
		t = n
		u = Q
		v = l
		w = ae
		goto a
	}
	goto U
C:
	R = 2
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == R {
		G = S
		H = n
		o = R
		goto b
	}
	E = S
	T = R
	goto D
E:
	af = 0
	aZ = m.G1
	if aZ == 2 {
		goto V
	}
	F = E
	ah = af
W:
	a6 = m.G1
	if a6 == 2 {
		goto X
	}
	ai = af
Y:
	bd = m.G1
	if bd == 0 {
		goto Z
	}
	U = ah
aa:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(ai == aj) != 0 {
		goto ab
	}
	ak = F
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		s = E
		t = n
		u = T
		v = l
		w = 2
		goto a
	}
	an = am
	goto F
V:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	F = a4
	ah = a5
	goto W
ae:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = U
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	am = 0
	goto d
X:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ai = bc
	goto Y
Z:
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	U = be
	goto aa
ab:
	m.StepsLeft = b - 1
	bg = Fn9510(m, U, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto ae
	}
	ak = bg
	goto ac
ad:
	am = ak
	goto d
G:
	m.StepsLeft = b
	return o
H:
	m.StepsLeft = b - 1
	Fn5077(m, g, 25269095)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		s = g
		t = p
		u = q
		v = r
		w = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	by = *(*int32)(unsafe.Add(a, _consts[11]))
	V = by
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, V, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		s = V
		t = ap
		u = aq
		v = ar
		w = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cO, cP, cQ, cR, cS, x, cT, cU, cV, cW, cX, cY, f, g, k int32
	var be, bf, as, cZ, c0, c1, c2, c3, c4, c5, y, c6, c7, bg, c8, T int32
	var i, c9, bh, at, da, bi, db, dc, bj, au, U, dd, bk, de, df, o int32
	var V, dg, dh, av, bl, bm, bn, di, aw, dj, ax, bo, bp, dk, dl, ay int32
	var bq, br, bs, dm, dn, bt, z, u, A, az, bu, bv, v, bw, bx, by int32
	var bz, bA, do, W, E, h, dp, F, dq, G, dr, H, I, ds, bB, dt int32
	var X, du, dv, dw, dx, bC, dy, Y, dz, dA, dB, dC, bD, dD, Z, dE int32
	var dF, dG, dH, bE, dI, aa, dJ, dK, dL, dM, bF, bG, bH, bI, w, bJ int32
	var bK, bL, bM, dN, dO, dP, dQ, dR, bN, c, d, e, dS, bO, dT, bP int32
	var dU, bQ, dV, bR, dW, bS, dX, bT, dY, bU, dZ, bV, d0, bW, d1, bX int32
	var d2, bY, d3, bZ, d4, b0, d5, b1, d6, b2, d7, b3, d8, b4, d9, b5 int32
	var ea, b6, eb, aA, aB, ab, aC, l, b7, ec, q, p, ed, n, b8, ee int32
	var ef, b9, eg, eh, ca, ei, ej, cb, ek, el, cc, em, en, cd, eo, ep int32
	var ce, cf, eq, er, cg, ch, aD, ac, r, s, es, et, aE, eu, ci, ev int32
	var aF, ew, ex, aG, ey, ez, aH, eA, eB, aI, eC, eD, aJ, eE, eF, t int32
	var cj, aK, ck, eG, cl, aL, cm, eH, eI, eJ, ad, ae, aM, af, eK, aN int32
	var eL, eM, eN, eO, eP, B, eQ, eR, eS, eT, eU, eV, aO, aP, aQ, aR int32
	var cn, co, eW, eX, eY, eZ, e0, e1, e2, cp, e3, e4, aS, cq, aT, aU int32
	var e5, cr, e6, e7, e8, e9, fa, fb, fc, fd, fe, C, ff, fg, fh, cs int32
	var fi, fj, aV, ct, aW, aX, fk, ag, fl, fm, fn, fo, fp, ah, fq, fr int32
	var fs, ft, j, cu, cv, cw, fu, fv, fw, fx, fy, fz, fA, J, fB, fC int32
	var cx, cy, aY, aZ, K, fD, a0, cz, fE, a1, a2, fF, cA, fG, fH, a3 int32
	var fI, fJ, fK, ai, aj, fL, a4, fM, fN, cB, fO, fP, fQ, fR, ak, al int32
	var fS, fT, fU, a5, fV, fW, fX, a6, a7, fY, cC, fZ, f0, f1, am, an int32
	var ao, ap, f2, f3, f4, f5, f6, f7, aq, f8, f9, ga, gb, gc, a8, a9 int32
	var gd, ge, ar, gf, gg, gh, cD, ba, cE, gi, bb, gj, gk, gl, gm, gn int32
	var cF, gp, gq, L, cG, gr, gs, gt, gu, gv, gw, gx, bc, gy, gz, cH int32
	var N, cI, gA, gB, cJ, gC, gD, gE, gF, bd, gG, cK, gH, gI, cL, cM int32
	var gJ, gK, gL, gM, gN, gO, cN, gP, gQ, gR, gS, gT, O, P, Q, R int32
	var gU, gV, gW, gX, gY, gZ, D, g0, g1, g2 int32
	_, _ = e6, fZ
	S = 0
	cO = m.G1
	if cO == 2 {
		goto l
	}
	f = l0
	g = l1
	k = l2
	be = S
	bf = S
	as = S
m:
	cZ = m.G1
	if cZ == 2 {
		goto n
	}
	y = S
o:
	c6 = m.G1
	if c6 == 0 {
		goto p
	}
	T = be
	i = bf
q:
	c9 = m.G1
	if T != 0 {
		goto r
	}
	bh = 1
s:
	at = 0
	da = m.G1
	if base.B2i32(da == at)|base.B2i32(y == at) != 0 {
		goto t
	}
	bi = at
u:
	if bi != 0 {
		goto v
	}
w:
	dc = m.G1
	if dc == 0 {
		goto x
	}
	au = T
	U = as
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	aM = au
	af = U
A:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(y == 1) != 0 {
		goto B
	}
C:
	fj = m.G1
	if fj == 0 {
		goto D
	}
	ct = aM
E:
	aW = ct
	aX = af
F:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(y == 2) != 0 {
		goto G
	}
H:
	gc = m.G1
	if gc == 0 {
		goto I
	}
	a8 = aW
	a9 = aX
J:
	gd = m.G1
	if gd == 0 {
		goto K
	}
	ar = f
L:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(y == 3) != 0 {
		goto M
	}
N:
	gh = m.G1
	if gh == 0 {
		goto O
	}
	cD = ar
	ba = a8
	cE = a9
P:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(y == 4) != 0 {
		goto Q
	}
R:
	gT = m.G1
	if gT == 0 {
		goto S
	}
	m.StepsLeft = b
	return
l:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 24
	cS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	cU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f = cT
	g = cU
	k = cV
	be = cW
	bf = cX
	as = cY
	goto m
b:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = R
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = Q
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 24
	m.StepsLeft = b
	return
n:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	y = c5
	goto o
p:
	c7 = m.G0
	bg = c7 - 32
	m.G0 = bg
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	T = c8 & 1
	i = bg
	goto q
r:
	bh = c9
	goto s
t:
	bi = bh
	goto u
v:
	m.StepsLeft = b - 1
	Fn1937(m, f)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		O = f
		P = T
		Q = as
		R = 0
		goto b
	}
	goto w
x:
	bj = 0
	au = base.B2i32(bj < k)
	U = bj
	goto y
z:
	if au == 0 {
		goto T
	}
U:
	df = *(*int32)(unsafe.Add(a, uint32(f)+112))
	o = 0
	if g == o {
		goto V
	}
	V = df ^ -1
	if 23 <= uint32(k) {
		goto W
	}
	aA = V
	aB = g
	ab = k
X:
	if 8 <= uint32(ab) {
		goto Y
	}
	ac = aA
	r = aB
	s = ab
Z:
	if s == 0 {
		t = ac
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	et = *(*int32)(unsafe.Add(a, uint32((es^ac)&255<<2)+uint32(_consts[12])))
	aE = et ^ int32(uint32(ac)>>8)
	if s == 1 {
		t = aE
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ci = 2
	ev = *(*int32)(unsafe.Add(a, uint32((eu^aE)&255<<(uint(ci)%32))+uint32(_consts[12])))
	aF = ev ^ int32(uint32(aE)>>8)
	if s == ci {
		t = aF
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ex = *(*int32)(unsafe.Add(a, uint32((ew^aF)&255<<2)+uint32(_consts[12])))
	aG = ex ^ int32(uint32(aF)>>8)
	if s == 3 {
		t = aG
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	ez = *(*int32)(unsafe.Add(a, uint32((ey^aG)&255<<2)+uint32(_consts[12])))
	aH = ez ^ int32(uint32(aG)>>8)
	if s == 4 {
		t = aH
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	eB = *(*int32)(unsafe.Add(a, uint32((eA^aH)&255<<2)+uint32(_consts[12])))
	aI = eB ^ int32(uint32(aH)>>8)
	if s == 5 {
		t = aI
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	eD = *(*int32)(unsafe.Add(a, uint32((eC^aI)&255<<2)+uint32(_consts[12])))
	aJ = eD ^ int32(uint32(aI)>>8)
	if s == 6 {
		t = aJ
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	eF = *(*int32)(unsafe.Add(a, uint32((eE^aJ)&255<<2)+uint32(_consts[12])))
	t = eF ^ int32(uint32(aJ)>>8)
a:
	cj = t ^ -1
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = cj
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = 0
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = int32(uint32(aK)>>6) & 2
	if aK&16 == ck {
		goto ab
	}
	ad = aK
	ae = U
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ae
	if ad&64 != 0 {
		a8 = ad
		a9 = ae
		goto J
	}
	aM = ad
	af = ae
	goto A
T:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	de = base.B2i32(bk&128 == 0)
	if bk&128 == 0 {
		aW = de
		aX = U
		goto F
	}
	goto U
V:
	cj = 0
	goto aa
W:
	if g&3 == 0 {
		z = V
		u = g
		A = k
		goto d
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dh = *(*int32)(unsafe.Add(a, uint32((dg^V)&255<<2)+uint32(_consts[12])))
	av = dh ^ int32(uint32(V)>>8)
	bl = 1
	bm = g + bl
	bn = k - bl
	if bn == 0 {
		goto f
	}
	if bm&3 == 0 {
		goto f
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aw = 2
	dj = *(*int32)(unsafe.Add(a, uint32((di^av)&255<<(uint(aw)%32))+uint32(_consts[12])))
	ax = dj ^ int32(uint32(av)>>8)
	bo = g + aw
	bp = k - aw
	if bp == 0 {
		goto g
	}
	if bo&3 == 0 {
		goto g
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dl = *(*int32)(unsafe.Add(a, uint32((dk^ax)&255<<2)+uint32(_consts[12])))
	ay = dl ^ int32(uint32(ax)>>8)
	bq = 3
	br = g + bq
	bs = k - bq
	if bs == 0 {
		goto h
	}
	if br&3 == 0 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dn = *(*int32)(unsafe.Add(a, uint32((dm^ay)&255<<2)+uint32(_consts[12])))
	bt = 4
	z = dn ^ int32(uint32(ay)>>8)
	u = g + bt
	A = k - bt
d:
	az = base.I32_div_u_s(A, int32(20))
	bu = az - 1
	if bu == 0 {
		goto ad
	}
	bv = z
	v = u
	bw = o
	bx = o
	by = o
	bz = o
	bA = bu
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	W = do ^ bv
	E = 22
	h = 1020
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(E)%32))&h)+uint32(_consts[13])))
	F = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(F)%32))&h)+uint32(_consts[14])))
	G = 6
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(G)%32))&h)+uint32(_consts[15])))
	H = 255
	I = 2
	ds = *(*int32)(unsafe.Add(a, uint32(W&H<<(uint(I)%32))+uint32(_consts[16])))
	bB = dp ^ (dq ^ (dr ^ ds))
	dt = *(*int32)(unsafe.Add(a, uint32(v+16)))
	X = dt ^ bz
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dx = *(*int32)(unsafe.Add(a, uint32(X&H<<(uint(I)%32))+uint32(_consts[16])))
	bC = du ^ (dv ^ (dw ^ dx))
	dy = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Y = dy ^ by
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dC = *(*int32)(unsafe.Add(a, uint32(Y&H<<(uint(I)%32))+uint32(_consts[16])))
	bD = dz ^ (dA ^ (dB ^ dC))
	dD = *(*int32)(unsafe.Add(a, uint32(v+8)))
	Z = dD ^ bw
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dH = *(*int32)(unsafe.Add(a, uint32(Z&H<<(uint(I)%32))+uint32(_consts[16])))
	bE = dE ^ (dF ^ (dG ^ dH))
	dI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aa = dI ^ bx
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dM = *(*int32)(unsafe.Add(a, uint32(aa&H<<(uint(I)%32))+uint32(_consts[16])))
	bF = dJ ^ (dK ^ (dL ^ dM))
	bG = bA - 1
	if bG != 0 {
		bv = bB
		v = v + 20
		bw = bE
		bx = bF
		by = bD
		bz = bC
		bA = bG
		goto ae
	}
	bH = 20
	bI = bB
	w = u + az*bH - bH
	bJ = bE
	bK = bF
	bL = bD
	bM = bC
af:
	dN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = dR ^ bI
	c = 8
	d = 255
	e = 2
	dS = *(*int32)(unsafe.Add(a, uint32(bN&d<<(uint(e)%32))+uint32(_consts[12])))
	bO = int32(uint32(bN)>>(uint(c)%32)) ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(bO&d<<(uint(e)%32))+uint32(_consts[12])))
	bP = int32(uint32(bO)>>(uint(c)%32)) ^ dT
	dU = *(*int32)(unsafe.Add(a, uint32(bP&d<<(uint(e)%32))+uint32(_consts[12])))
	bQ = int32(uint32(bP)>>(uint(c)%32)) ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(bQ&d<<(uint(e)%32))+uint32(_consts[12])))
	bR = dQ ^ (dV ^ bK) ^ int32(uint32(bQ)>>(uint(c)%32))
	dW = *(*int32)(unsafe.Add(a, uint32(bR&d<<(uint(e)%32))+uint32(_consts[12])))
	bS = int32(uint32(bR)>>(uint(c)%32)) ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(bS&d<<(uint(e)%32))+uint32(_consts[12])))
	bT = int32(uint32(bS)>>(uint(c)%32)) ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(bT&d<<(uint(e)%32))+uint32(_consts[12])))
	bU = int32(uint32(bT)>>(uint(c)%32)) ^ dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bU&d<<(uint(e)%32))+uint32(_consts[12])))
	bV = dP ^ (dZ ^ bJ) ^ int32(uint32(bU)>>(uint(c)%32))
	d0 = *(*int32)(unsafe.Add(a, uint32(bV&d<<(uint(e)%32))+uint32(_consts[12])))
	bW = int32(uint32(bV)>>(uint(c)%32)) ^ d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bW&d<<(uint(e)%32))+uint32(_consts[12])))
	bX = int32(uint32(bW)>>(uint(c)%32)) ^ d1
	d2 = *(*int32)(unsafe.Add(a, uint32(bX&d<<(uint(e)%32))+uint32(_consts[12])))
	bY = int32(uint32(bX)>>(uint(c)%32)) ^ d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY&d<<(uint(e)%32))+uint32(_consts[12])))
	bZ = dO ^ (d3 ^ bL) ^ int32(uint32(bY)>>(uint(c)%32))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ&d<<(uint(e)%32))+uint32(_consts[12])))
	b0 = int32(uint32(bZ)>>(uint(c)%32)) ^ d4
	d5 = *(*int32)(unsafe.Add(a, uint32(b0&d<<(uint(e)%32))+uint32(_consts[12])))
	b1 = int32(uint32(b0)>>(uint(c)%32)) ^ d5
	d6 = *(*int32)(unsafe.Add(a, uint32(b1&d<<(uint(e)%32))+uint32(_consts[12])))
	b2 = int32(uint32(b1)>>(uint(c)%32)) ^ d6
	d7 = *(*int32)(unsafe.Add(a, uint32(b2&d<<(uint(e)%32))+uint32(_consts[12])))
	b3 = dN ^ (d7 ^ bM) ^ int32(uint32(b2)>>(uint(c)%32))
	d8 = *(*int32)(unsafe.Add(a, uint32(b3&d<<(uint(e)%32))+uint32(_consts[12])))
	b4 = int32(uint32(b3)>>(uint(c)%32)) ^ d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b4&d<<(uint(e)%32))+uint32(_consts[12])))
	b5 = int32(uint32(b4)>>(uint(c)%32)) ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(b5&d<<(uint(e)%32))+uint32(_consts[12])))
	b6 = int32(uint32(b5)>>(uint(c)%32)) ^ ea
	eb = *(*int32)(unsafe.Add(a, uint32(b6&d<<(uint(e)%32))+uint32(_consts[12])))
	aA = int32(uint32(b6)>>(uint(c)%32)) ^ eb
	aB = w + 20
	ab = A + az*-20
	goto X
f:
	z = av
	u = bm
	A = bn
	goto d
g:
	z = ax
	u = bo
	A = bp
	goto d
h:
	z = ay
	u = br
	A = bs
	goto d
ad:
	bI = z
	w = u
	bJ = o
	bK = o
	bL = o
	bM = o
	goto af
Y:
	aC = aA
	l = aB
	b7 = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = 255
	p = 2
	ed = *(*int32)(unsafe.Add(a, uint32((ec^aC)&q<<(uint(p)%32))+uint32(_consts[12])))
	n = 8
	b8 = ed ^ int32(uint32(aC)>>(uint(n)%32))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ef = *(*int32)(unsafe.Add(a, uint32((ee^b8)&q<<(uint(p)%32))+uint32(_consts[12])))
	b9 = int32(uint32(b8)>>(uint(n)%32)) ^ ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	eh = *(*int32)(unsafe.Add(a, uint32((eg^b9)&q<<(uint(p)%32))+uint32(_consts[12])))
	ca = int32(uint32(b9)>>(uint(n)%32)) ^ eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ej = *(*int32)(unsafe.Add(a, uint32((ei^ca)&q<<(uint(p)%32))+uint32(_consts[12])))
	cb = int32(uint32(ca)>>(uint(n)%32)) ^ ej
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	el = *(*int32)(unsafe.Add(a, uint32((ek^cb)&q<<(uint(p)%32))+uint32(_consts[12])))
	cc = int32(uint32(cb)>>(uint(n)%32)) ^ el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	en = *(*int32)(unsafe.Add(a, uint32((em^cc)&q<<(uint(p)%32))+uint32(_consts[12])))
	cd = int32(uint32(cc)>>(uint(n)%32)) ^ en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	ep = *(*int32)(unsafe.Add(a, uint32((eo^cd)&q<<(uint(p)%32))+uint32(_consts[12])))
	ce = int32(uint32(cd)>>(uint(n)%32)) ^ ep
	cf = 7
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l+cf))))
	er = *(*int32)(unsafe.Add(a, uint32((eq^ce)&q<<(uint(p)%32))+uint32(_consts[12])))
	cg = int32(uint32(ce)>>(uint(n)%32)) ^ er
	ch = l + n
	aD = b7 - n
	if uint32(cf) < uint32(aD) {
		aC = cg
		l = ch
		b7 = aD
		goto ag
	}
	ac = cg
	r = ch
	s = aD
	goto Z
ab:
	eG = m.G0
	cl = 16
	aL = eG - cl
	m.G0 = aL
	m.StepsLeft = b - 1
	cm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cm
	eH = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	eI = Fn10781(m, eH)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + cl
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = eJ
	ae = base.B2i32(base.B2i32(eI != 0) != 0)
	goto ac
B:
	aN = 0
	eL = m.G1
	if eL == 2 {
		goto ah
	}
	aO = 1188
	aP = i
	aQ = 1189
	aR = i
	cn = aN
	co = aN
ai:
	eW = m.G1
	if eW == 2 {
		goto aj
	}
	cp = aN
ak:
	e3 = m.G1
	if e3 == 0 {
		goto al
	}
	aT = cn
	aU = co
am:
	e5 = m.G1
	cr = 0
	if base.B2i32(e5 == cr)|base.B2i32(cp == cr) != 0 {
		goto an
	}
ao:
	e8 = m.G1
	if e8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cs = 1
	fi = m.G1
	if fi == cs {
		O = f
		P = aM
		Q = af
		R = cs
		goto b
	}
	goto C
ah:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(B)))
	eR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aO = eQ
	aP = eR
	aQ = eS
	aR = eT
	cn = eV
	co = eU
	goto ai
aq:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	goto i
aj:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cp = e2
	goto ak
al:
	e4 = m.G0
	aS = e4 - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	cq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cq
	aT = cq
	aU = aS
	goto am
an:
	m.StepsLeft = b - 1
	e6 = Fn5253(m, aT, aO, aP, aQ, aR)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = aU + 16
	goto i
D:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aV != 0 {
		cD = f
		ba = aV
		cE = af
		goto P
	}
	ct = aV
	goto E
G:
	ag = 0
	fl = m.G1
	if fl == 2 {
		goto ar
	}
	j = f
	cu = ag
	cv = ag
	cw = ag
as:
	fu = m.G1
	if fu == 2 {
		goto at
	}
	J = ag
au:
	fB = m.G1
	if fB == 0 {
		goto av
	}
	aY = cu
	aZ = cv
	K = cw
aw:
	fD = m.G1
	if fD == 0 {
		goto ax
	}
	a1 = aY
	a2 = aZ
ay:
	fF = m.G1
	cA = 0
	if base.B2i32(fF == cA)|base.B2i32(J == cA) != 0 {
		goto az
	}
	a3 = a1
aA:
	fI = m.G1
	if fI == 0 {
		goto aB
	}
	ai = a3
	aj = a2
aC:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(J == 1) != 0 {
		goto aD
	}
	cB = ai
aE:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	ak = cB
	al = aj
aG:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(J == 2) != 0 {
		goto aH
	}
	a5 = ak
aI:
	fV = m.G1
	if fV == 0 {
		goto aJ
	}
	a6 = j
	a7 = a5
aK:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(J == 3) != 0 {
		goto aL
	}
c:
	f1 = m.G1
	if f1 == 0 {
		goto aM
	}
j:
	gb = m.G1
	if gb == 1 {
		O = f
		P = aW
		Q = aX
		R = 2
		goto b
	}
	goto H
ar:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	fr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j = fq
	cu = ft
	cv = fr
	cw = fs
	goto as
e:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ap
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = K
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	goto j
at:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	J = fA
	goto au
av:
	fC = m.G0
	cx = fC - 16
	m.G0 = cx
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = cy
	aZ = base.B2i32(cy == 2)
	K = cx
	goto aw
ax:
	if aZ != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	fE = base.B2i32(cz <= a0)
	if cz <= a0 {
		goto c
	}
	a1 = fE
	a2 = a0
	goto ay
az:
	m.StepsLeft = b - 1
	fG = Fn1886(m, j)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		am = j
		an = a1
		ao = a2
		ap = 0
		goto e
	}
	a3 = fG
	goto aA
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+80))
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	fK = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = fK
	aj = fJ
	goto aC
aD:
	a4 = 1
	m.StepsLeft = b - 1
	fM = Fn10834(m, aj, ai, a4, K)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == a4 {
		am = j
		an = ai
		ao = aj
		ap = a4
		goto e
	}
	cB = fM
	goto aE
aF:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fP&128 == 0 {
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[18]))
	fR = *(*int32)(unsafe.Add(a, uint32(j)+80))
	ak = fR
	al = fQ
	goto aG
aH:
	m.StepsLeft = b - 1
	fT = Fn10982(m, ak, al)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		am = j
		an = ak
		ao = al
		ap = 2
		goto e
	}
	a5 = fT
	goto aI
aJ:
	if a5 == 0 {
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, _consts[18]))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+80))
	a6 = fX
	a7 = fW
	goto aK
aL:
	cC = 0
	m.StepsLeft = b - 1
	fZ = Fn10834(m, a6, a7, cC, cC)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		am = a6
		an = a7
		ao = al
		ap = 3
		goto e
	}
	goto c
aM:
	m.G0 = K + 16
	goto j
I:
	m.G0 = i + 32
	m.StepsLeft = b
	return
K:
	ge = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = ge
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, ar, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		O = ar
		P = a8
		Q = a9
		R = 3
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = 0
	gj = m.G1
	if gj == 2 {
		goto aN
	}
	L = ba
	cG = bb
aO:
	gr = m.G1
	if gr == 2 {
		goto aP
	}
	bc = bb
aQ:
	gy = m.G1
	if gy == 0 {
		goto aR
	}
	N = cG
	cI = bb
aS:
	gA = m.G1
	if gA == 0 {
		goto aT
	}
aU:
	gB = m.G1
	cJ = 0
	if base.B2i32(gB == cJ)|base.B2i32(bc == cJ) != 0 {
		goto aV
	}
aW:
	gD = m.G1
	if gD == 0 {
		goto aX
	}
aY:
	gE = m.G1
	if gE == 0 {
		goto aZ
	}
	bd = N
a0:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bc == 1) != 0 {
		goto a1
	}
a2:
	gI = m.G1
	if gI == 0 {
		goto a3
	}
a4:
	gS = m.G1
	if gS == 1 {
		O = cD
		P = ba
		Q = cE
		R = 4
		goto b
	}
	goto R
aN:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 8
	gn = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cF)))
	gq = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	L = gp
	cG = gq
	goto aO
k:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cM
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = L
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cL
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	goto a4
aP:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bc = gx
	goto aQ
aR:
	gz = m.G0
	cH = gz - 16
	m.G0 = cH
	N = cH
	cI = base.B2i32(4294967287 < uint32(L-9))
	goto aS
aT:
	if cI != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, N)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cL = N
		cM = 0
		goto k
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	gF = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	bd = gF
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5245(m, bd, L)
	a = m.M
	b = m.StepsLeft
	cK = 1
	gH = m.G1
	if gH == cK {
		cL = bd
		cM = cK
		goto k
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1984(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ar, as, at, au, av, n, aw, ax, ay, az, aA, c, S, H, e int32
	var f, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, x, aK, T, aL, aM int32
	var aN, aO, aP, U, aQ, aR, y, I, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var V, a0, a1, W, a2, a3, a4, a5, a6, a7, a8, X, a9, ba, bb, Y int32
	var bc, J, bd, Z, z, d, be, aa, ab, bf, ac, ad, K, h, i, bg int32
	var A, L, N, bh, ae, bi, bj, O, bk, af, P, ag, ah, ai, B, C int32
	var D, bl, bm, E, bn, aj, bo, bp, ak, al, Q, bq, j, F, k, o int32
	var p, br, bs, G, bt, bu, bv, am, an, ao, ap, aq, bw, bx, R, by int32
	var bz, bA, q, r, s, t, u, v, bB, bC, bD, bE, bF, bG, w, bH int32
	var bI, bJ int32
	l = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	c = l0
	S = l
	H = l
	e = l
	f = l
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	g = l
g:
	aI = m.G1
	if aI == 0 {
		goto h
	}
	x = S
i:
	aK = m.G1
	T = 0
	if base.B2i32(aK == T)|base.B2i32(g == T) != 0 {
		goto j
	}
	J = x
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	z = J
	d = H
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	K = z
	h = e
	i = f
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	N = K
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	O = N
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	B = c
	C = O
	D = d
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	E = C
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ak = D
A:
	al = E
	Q = ak
B:
	bq = m.G1
	if bq == 0 {
		goto C
	}
	j = B
	F = al
	k = Q
	o = h
	p = i
b:
	br = m.G1
	if br == 0 {
		goto D
	}
	G = F
E:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
	am = j
	an = G
	ao = k
	ap = o
	aq = p
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	R = am
K:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aw
	S = aA
	H = ax
	e = ay
	f = az
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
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
	aJ = *(*int32)(unsafe.Add(a, _consts[19]))
	x = aJ
	goto i
j:
	aL = m.G1
	if aL == 2 {
		goto O
	}
	y = c
	I = x
P:
	aS = m.G1
	aT = m.G1
	if aT == 2 {
		goto Q
	}
	V = 0
R:
	if base.B2i32(aS == 0)|base.B2i32(V == 0) != 0 {
		goto S
	}
	W = y
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		q = c
		r = x
		s = H
		t = e
		u = f
		v = 0
		goto a
	}
	J = Y
	goto k
O:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y = aQ
	I = aR
	goto P
V:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	Y = 0
	goto c
Q:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	V = aZ
	goto R
S:
	m.StepsLeft = b - 1
	a0 = Fn10642(m, y, I, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto V
	}
	W = a0
	goto T
U:
	Y = W
	goto c
l:
	if J&-3 != 0 {
		goto W
	}
	Z = 27705828
X:
	z = base.B2i32(c == 0)
	d = Z
	goto m
W:
	Z = 27705764
	goto X
n:
	if z != 0 {
		j = c
		F = z
		k = d
		o = e
		p = f
		goto b
	}
	aa = c & 3
	if aa != 0 {
		j = c
		F = aa
		k = d
		o = e
		p = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(ab&31 != 12)
	if ab&31 != 12 {
		j = c
		F = bf
		k = d
		o = e
		p = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	K = ad
	h = ac
	i = ad
	goto o
p:
	A = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == d {
		O = A
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if L != 0 {
		A = L
		goto Y
	}
	N = L
	goto q
r:
	m.StepsLeft = b - 1
	Fn5076(m, i, d)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		q = c
		r = N
		s = d
		t = h
		u = i
		v = ae
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	af = c + 20
	if h&1 == 0 {
		goto Z
	}
	ag = af
aa:
	ah = 2
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	B = ai
	C = base.B2i32(ai == ah)
	D = ah
	goto w
Z:
	P = *(*int32)(unsafe.Add(a, uint32(af)))
	if P == 0 {
		am = P
		an = O
		ao = d
		ap = h
		aq = i
		goto I
	}
	ag = P
	goto aa
x:
	if C != 0 {
		al = C
		Q = D
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, _consts[20]))
	E = bm
	goto y
z:
	aj = 0
	m.StepsLeft = b - 1
	bo = Fn10834(m, B, E, aj, aj)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		q = B
		r = E
		s = D
		t = h
		u = i
		v = 2
		goto a
	}
	ak = bo
	goto A
C:
	m.StepsLeft = b
	return Q
D:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	G = bs
	goto E
F:
	m.StepsLeft = b - 1
	Fn5077(m, j, G)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		q = j
		r = G
		s = k
		t = o
		u = p
		v = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bx
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25186681, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		q = R
		r = an
		s = ao
		t = ap
		u = aq
		v = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bw, bx, by, bz, bA, s, bB, bC, bD, bE, bF, c, aa, aJ, aK int32
	var t, bG, bH, bI, bJ, bK, bL, bM, d, bN, aL, ab, h, H, u, bO int32
	var bP, aM, aN, ac, e, f, bQ, I, ad, ae, bR, aO, bS, bT, af, bU int32
	var aP, bV, aQ, ag, i, J, bW, K, bX, bY, bZ, b0, b1, ah, b2, b3 int32
	var b4, v, aR, aS, b5, b6, b7, b8, b9, ca, cb, w, cc, cd, aT, aU int32
	var g, aV, x, ce, cf, cg, aW, ch, ci, ai, cj, L, ck, y, cl, cm int32
	var aX, cn, N, co, aY, cp, O, cq, cr, cs, aj, ct, ak, cu, cv, cw int32
	var P, Q, R, cx, cy, cz, cA, cB, cC, al, cD, cE, cF, aZ, a0, cG int32
	var j, cH, a1, cI, a2, am, a3, k, an, a4, ao, ap, aq, a5, a6, cJ int32
	var cK, a7, S, ar, a8, cL, cM, a9, as, at, ba, bb, cN, au, cO, cP int32
	var cQ, z, av, A, cR, cS, T, cT, cU, cV, cW, cX, U, cY, cZ, c0 int32
	var c1, aw, bc, bd, ax, c2, c3, c4, c5, c6, c7, c8, ay, c9, be, da int32
	var az, V, db, dc, W, dd, bf, bg, de, df, B, dg, dh, di, aA, aB int32
	var dj, dk, bh, dl, bi, dm, bj, bk, bl, bm, dn, do, dp, dq, dr, ds int32
	var X, dt, du, dv, bn, dw, bo, aC, dx, l, C, D, E, dy, dz, dA int32
	var aD, aE, aF, aG, dB, dC, dD, dE, dF, dG, dH, dI, Y, dJ, dK, dL int32
	var dM, dN, dO, dP, aH, dQ, bp, dR, dS, Z, dT, dU, bq, dV, br, dW int32
	var bs, bt, dX, dY, dZ, d0, d1, bu, d2, d3, d4, d5, d6, bv, d7, aI int32
	var d8, d9, ea, n, o, p, q, r, eb, ec, ed, ee, ef, eg, F, eh int32
	var ei, ej int32
	G = 0
	bw = m.G1
	if bw == 2 {
		goto o
	}
	c = l0
	aa = l1
	aJ = G
	aK = G
	t = G
p:
	bG = m.G1
	if bG == 2 {
		goto q
	}
	d = G
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	h = aa
	H = aJ
	u = aK
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	ac = h
	e = u
	f = t
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	ae = ac
x:
	bR = m.G1
	aO = 0
	if base.B2i32(bR == aO)|base.B2i32(d == aO) != 0 {
		goto y
	}
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	af = ae
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	i = c
	J = af
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	j = J
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	A = i
H:
	cR = m.G1
	if cR|A != 0 {
		goto I
	}
	aC = 2
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	l = aC
	C = j
	D = e
	E = f
d:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	dA = m.G1
	if dA == 0 {
		goto N
	}
	aD = l
	aE = C
	aF = D
	aG = E
O:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	aI = aD
Q:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	ea = m.G1
	if ea == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bB
	aa = bF
	aJ = bC
	aK = bD
	t = bE
	goto p
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = r
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = q
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	m.StepsLeft = b
	return 0
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	d = bM
	goto r
s:
	aL = m.G0
	ab = aL - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aa
	h = base.B2i32(c == 0)
	H = ab
	u = aL
	goto t
u:
	if h != 0 {
		l = c
		C = h
		D = u
		E = t
		goto d
	}
	if c&3 != 0 {
		l = c
		C = h
		D = u
		E = t
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP&31 != 12 {
		l = c
		C = h
		D = u
		E = t
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = aM & -2
	ac = aN
	e = aN
	f = aM
	goto v
w:
	I = ac
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 27706212 {
		af = I
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if ad != 0 {
		I = ad
		goto U
	}
	ae = ad
	goto x
y:
	m.StepsLeft = b - 1
	Fn5076(m, e, 27706212)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		n = c
		o = ae
		p = e
		q = f
		r = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aP = c + 20
	if f&1 != 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = bV
W:
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ag == 0 {
		aD = ag
		aE = af
		aF = e
		aG = f
		goto O
	}
	i = ag
	J = H + 12
	goto D
V:
	aQ = aP
	goto W
E:
	K = 0
	bX = m.G1
	if bX == 2 {
		goto X
	}
	v = J
	aR = K
	aS = K
Y:
	b5 = m.G1
	if b5 == 2 {
		goto Z
	}
	w = K
aa:
	cc = m.G1
	if cc == 0 {
		goto ab
	}
	g = aR
	aV = K
	x = aS
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
ae:
	cg = m.G1
	aW = 0
	if base.B2i32(cg == aW)|base.B2i32(w == aW) != 0 {
		goto af
	}
	ai = g
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
ai:
	L = ai
aj:
	ck = m.G1
	if ck != 0 {
		goto ak
	}
	y = x + 12
al:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(w == 1) != 0 {
		goto am
	}
	N = L
an:
	co = m.G1
	if co == 0 {
		goto ao
	}
	O = N
ap:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(w == 2) != 0 {
		goto aq
	}
ar:
	cs = m.G1
	if cs == 0 {
		goto as
	}
	aj = O
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
	ak = aj
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(w == 3) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = 1
	cG = m.G1
	if cG == a0 {
		n = i
		o = J
		p = e
		q = f
		r = a0
		goto a
	}
	j = aZ
	goto F
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	v = b2
	aR = b3
	aS = b4
	goto Y
c:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = R
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(al))) = P
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = x
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	aZ = 0
	goto g
Z:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	w = cb
	goto aa
ab:
	cd = m.G0
	aT = cd - 16
	m.G0 = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	g = aU
	aV = base.B2i32(aU == 0)
	x = aT
	goto ac
ad:
	if aV != 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if cf&31 == 5 {
		L = g
		goto aj
	}
h:
	goto ae
af:
	m.StepsLeft = b - 1
	ch = Fn7622(m, g, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		P = v
		Q = g
		R = 0
		goto c
	}
	ai = ch
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	goto ai
ak:
	y = v
	goto al
am:
	m.StepsLeft = b - 1
	cm = Fn9578(m, L, y)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cn = m.G1
	if cn == aX {
		P = y
		Q = L
		R = aX
		goto c
	}
	N = cm
	goto an
ao:
	if N != 0 {
		aj = N
		goto at
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cp != 0 {
		ak = aY
		goto av
	}
	O = aY
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, O, 25257808, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		P = y
		Q = O
		R = 2
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = x + 16
	aZ = aj
	goto g
aw:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		P = y
		Q = ak
		R = 3
		goto c
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a1 = 0
	if j == a1 {
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if a2 <= 0 {
		goto aA
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a3 = a2 - 1
	k = a3
	an = am + a3<<4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a4 == 0 {
		goto i
	}
	ao = a4
	ap = j
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq == a5 {
		goto aD
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[21]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[21]))))
	if cJ != cK {
		goto i
	}
aE:
	a7 = 1
	ao = ao + a7
	ap = ap + a7
	goto aC
e:
	A = av
	goto H
b:
	av = z
	goto e
f:
	ba = *(*int32)(unsafe.Add(a, uint32(at+as<<4)+4))
	if ba == 0 {
		goto aF
	}
	bb = 27711182
	cN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(au)+15)))
	if cO != 0 {
		z = bb
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(au)))
	if cP == 28466268 {
		z = bb
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(au)+184))
	z = cQ
	goto b
az:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = a1
	at = cI
	goto f
aA:
	av = 0
	goto e
aG:
	z = a9
	goto b
i:
	if k != 0 {
		goto j
	}
	S = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[22]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(S+j))))
	if ar == a8 {
		goto aI
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[21]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[21]))))
	if cL != cM {
		goto j
	}
aJ:
	S = S + 1
	goto aH
aD:
	if aq != 0 {
		goto aE
	}
	a6 = 0
	if k < a6 {
		z = a6
		goto b
	}
	as = k
	at = am
	goto f
j:
	a9 = 0
	if a9 < k {
		k = k - 1
		an = an - 16
		goto aB
	}
	goto aG
aI:
	if ar != 0 {
		goto aJ
	}
	as = 0
	at = am
	goto f
aF:
	av = 0
	goto e
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 2) != 0 {
		goto aK
	}
	bo = A
aL:
	aC = bo
	goto J
aK:
	T = 0
	cT = m.G1
	if cT == 2 {
		goto aM
	}
	aw = A
	bc = T
	bd = T
	ax = T
aN:
	c2 = m.G1
	if c2 == 2 {
		goto aO
	}
	ay = T
aP:
	c9 = m.G1
	if c9 == 0 {
		goto aQ
	}
	az = bc
	V = bd
aR:
	db = m.G1
	if db == 0 {
		goto aS
	}
	W = aw
aT:
	dd = m.G1
	bf = 0
	if base.B2i32(dd == bf)|base.B2i32(ay == bf) != 0 {
		goto aU
	}
aV:
	df = m.G1
	if df == 0 {
		goto aW
	}
	B = W
aX:
	dg = m.G1
	if dg == 0 {
		goto aY
	}
	aA = V
	aB = ax
aZ:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(ay == 1) != 0 {
		goto a0
	}
	bi = B
a1:
	dm = m.G1
	if dm == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dw = m.G1
	if dw == 1 {
		n = A
		o = j
		p = e
		q = f
		r = 2
		goto a
	}
	bo = bn
	goto aL
aM:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aw = cY
	bc = c1
	bd = cZ
	ax = c0
	goto aN
l:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bm
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = az
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	bn = 0
	goto k
aO:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	ay = c8
	goto aP
aQ:
	m.StepsLeft = b - 1
	be = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(be+12)))
	az = be
	V = base.B2i32(da == 1)
	goto aR
aS:
	if V != 0 {
		B = aw
		goto aX
	}
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	W = dc
	goto aT
aU:
	bg = 0
	m.StepsLeft = b - 1
	Fn5036(m, W, 25235260, bg)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bj = W
		bk = V
		bl = ax
		bm = bg
		goto l
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dh = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	di = Fn12676(m, B)
	a = m.M
	b = m.StepsLeft
	aA = dh
	aB = di
	goto aZ
a0:
	m.StepsLeft = b - 1
	dk = Fn9473(m, aA, B, aB, az)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dl = m.G1
	if dl == bh {
		bj = B
		bk = aA
		bl = aB
		bm = bh
		goto l
	}
	bi = dk
	goto a1
a2:
	bn = bi
	goto k
K:
	m.G0 = H + 16
	m.StepsLeft = b
	return aC
L:
	m.StepsLeft = b - 1
	Fn5077(m, l, 25263587)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		n = l
		o = C
		p = D
		q = E
		r = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dC = m.G1
	if dC == 2 {
		goto a3
	}
	Y = 25228925
a4:
	dJ = m.G1
	if dJ == 2 {
		goto a5
	}
	aH = 0
a6:
	dQ = m.G1
	bp = 0
	if base.B2i32(dQ == bp)|base.B2i32(aH == bp) != 0 {
		goto a7
	}
	Z = Y
a8:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aH == 1) != 0 {
		goto a9
	}
	br = Z
ba:
	dW = m.G1
	if dW == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d7 = m.G1
	if d7 == 1 {
		n = aD
		o = aE
		p = aF
		q = aG
		r = 4
		goto a
	}
	aI = bv
	goto Q
a3:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Y = dI
	goto a4
n:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bt
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bu = 4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bu
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bs
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bu
	bv = 0
	goto m
a5:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aH = dP
	goto a6
a7:
	m.StepsLeft = b - 1
	dR = Fn9499(m, Y)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bs = Y
		bt = 0
		goto n
	}
	Z = dR
	goto a8
a9:
	m.StepsLeft = b - 1
	dU = Fn10566(m, Z)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dV = m.G1
	if dV == bq {
		bs = Z
		bt = bq
		goto n
	}
	br = dU
	goto ba
bb:
	bv = br
	goto m
R:
	m.StepsLeft = b - 1
	Fn5036(m, aI, 25263475, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		n = aI
		o = aE
		p = aF
		q = aG
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2217(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, G, aI, aJ, aK, c, o, X, aL, aM, aN int32
	var aO, aP, aQ, aR, d, aS, l, aT, aU, Y, Z, aa, e, f, aV, H int32
	var ab, aW, ac, aX, aY, aZ, ad, a0, t, a1, a2, u, a3, v, ae, w int32
	var a4, I, a5, a6, a7, a8, a9, J, ba, bb, bc, p, af, ag, bd, be int32
	var bf, bg, bh, bi, bj, ah, bk, ai, bl, x, y, bm, aj, K, bn, bo int32
	var g, bp, L, ak, bq, al, am, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, an, ao, bA, O, bB, n, q, r, bC, bD, bE, P, z, A, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS, bT, Q int32
	var bU, ap, bV, bW, C, bX, bY, aq, bZ, ar, b0, as, at, b1, b2, b3 int32
	var b4, b5, au, b6, b7, b8, b9, ca, av, cb, D, cc, cd, ce, R, S int32
	var T, cf, cg, ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, cr, cs int32
	var ct, U, cu, aw, cv, cw, F, cx, cy, ax, cz, ay, cA, az, aA, cB int32
	var cC, cD, cE, cF, aB, cG, cH, cI, cJ, cK, aC, cL, V, cM, cN, cO int32
	var h, i, j, k, cP, cQ, cR, cS, cT, cU, W, cV, cW, cX int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	o = s
	X = s
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	d = s
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	aa = s
	e = o
	f = l
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	w = c
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	O = w
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	n = O
	q = e
	r = f
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	P = n
	z = q
	A = r
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	D = P
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	R = D
	S = z
	T = A
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	V = R
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = aI
	o = aK
	X = aJ
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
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
	d = aR
	goto k
l:
	l = X
	goto m
n:
	if l != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	if c&3 != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		n = c
		q = o
		r = l
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	aa = Z
	e = Y
	f = Z
	goto o
p:
	H = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27706280 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ab != 0 {
		H = ab
		goto P
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27706280)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = c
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
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	t = ad
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		P = t
		z = e
		A = f
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		R = u
		S = e
		T = f
		goto J
	}
	if u == 0 {
		goto S
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+144)))
	v = a3
T:
	if 0 <= v+1073741824 {
		goto U
	}
	w = v
	goto w
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = a0
	goto R
S:
	v = 0
	goto T
U:
	ae = 1
	m.StepsLeft = b
	return v<<(uint(ae)%32) | ae
x:
	I = 0
	a5 = m.G1
	if a5 == 2 {
		goto V
	}
	p = w
	af = I
	ag = I
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	ah = I
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	x = af
	y = ag
aa:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(ah == aj) != 0 {
		goto ab
	}
	g = x
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bA = m.G1
	if bA == ao {
		h = w
		i = e
		j = f
		k = ao
		goto a
	}
	O = an
	goto y
V:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	p = ba
	af = bb
	ag = bc
	goto W
ae:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	an = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto Y
Z:
	ai = p >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[23]))
	x = bl
	y = ai ^ p - ai
	goto aa
ab:
	K = 1
	m.StepsLeft = b - 1
	bn = Fn4174(m, x, K, K)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == K {
		goto ae
	}
	g = bn
	goto ac
ad:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L&16384 != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	al = L
	am = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = am
	if p < 0 {
		goto ah
	}
ai:
	an = g
	goto c
af:
	ak = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = ak
	am = y
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = al & -8193
	goto ai
z:
	m.StepsLeft = b
	return O
A:
	m.StepsLeft = b - 1
	Fn5077(m, n, 25181723)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = n
		i = q
		j = r
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	B = 25228925
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	Q = 0
am:
	bU = m.G1
	ap = 0
	if base.B2i32(bU == ap)|base.B2i32(Q == ap) != 0 {
		goto an
	}
	C = B
ao:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	ar = C
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		h = P
		i = z
		j = A
		k = 3
		goto a
	}
	D = av
	goto F
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	B = bM
	goto ak
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = as
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + au
	av = 0
	goto d
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	Q = bT
	goto am
an:
	m.StepsLeft = b - 1
	bV = Fn9499(m, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		as = B
		at = 0
		goto e
	}
	C = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn10566(m, C)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bZ = m.G1
	if bZ == aq {
		as = C
		at = aq
		goto e
	}
	ar = bY
	goto aq
ar:
	av = ar
	goto d
G:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25263504, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = D
		i = z
		j = A
		k = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cg = m.G1
	if cg == 2 {
		goto as
	}
	E = 25228925
at:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	U = 0
av:
	cu = m.G1
	aw = 0
	if base.B2i32(cu == aw)|base.B2i32(U == aw) != 0 {
		goto aw
	}
	F = E
ax:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto ay
	}
	ay = F
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		h = R
		i = S
		j = T
		k = 5
		goto a
	}
	V = aC
	goto L
as:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto at
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aB
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aB
	aC = 0
	goto f
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = ct
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn9499(m, E)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		az = E
		aA = 0
		goto g
	}
	F = cv
	goto ax
ay:
	m.StepsLeft = b - 1
	cy = Fn10566(m, F)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cz = m.G1
	if cz == ax {
		az = F
		aA = ax
		goto g
	}
	ay = cy
	goto az
aA:
	aC = ay
	goto f
M:
	m.StepsLeft = b - 1
	Fn5036(m, V, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = V
		i = S
		j = T
		k = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2220(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, G, aI, aJ, aK, c, o, X, aL, aM, aN int32
	var aO, aP, aQ, aR, d, aS, l, aT, aU, Y, Z, aa, e, f, aV, H int32
	var ab, aW, ac, aX, aY, aZ, ad, a0, t, a1, a2, u, a3, v, ae, w int32
	var a4, I, a5, a6, a7, a8, a9, J, ba, bb, bc, p, af, ag, bd, be int32
	var bf, bg, bh, bi, bj, ah, bk, ai, bl, x, y, bm, aj, K, bn, bo int32
	var g, bp, L, ak, bq, al, am, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, an, ao, bA, O, bB, n, q, r, bC, bD, bE, P, z, A, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS, bT, Q int32
	var bU, ap, bV, bW, C, bX, bY, aq, bZ, ar, b0, as, at, b1, b2, b3 int32
	var b4, b5, au, b6, b7, b8, b9, ca, av, cb, D, cc, cd, ce, R, S int32
	var T, cf, cg, ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, cr, cs int32
	var ct, U, cu, aw, cv, cw, F, cx, cy, ax, cz, ay, cA, az, aA, cB int32
	var cC, cD, cE, cF, aB, cG, cH, cI, cJ, cK, aC, cL, V, cM, cN, cO int32
	var h, i, j, k, cP, cQ, cR, cS, cT, cU, W, cV, cW, cX int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	o = s
	X = s
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	d = s
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	aa = s
	e = o
	f = l
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	w = c
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	O = w
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	n = O
	q = e
	r = f
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	P = n
	z = q
	A = r
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	D = P
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	R = D
	S = z
	T = A
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	V = R
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = aI
	o = aK
	X = aJ
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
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
	d = aR
	goto k
l:
	l = X
	goto m
n:
	if l != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	if c&3 != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		n = c
		q = o
		r = l
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	aa = Z
	e = Y
	f = Z
	goto o
p:
	H = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27706280 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ab != 0 {
		H = ab
		goto P
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27706280)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = c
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
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	t = ad
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		P = t
		z = e
		A = f
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		R = u
		S = e
		T = f
		goto J
	}
	if u == 0 {
		goto S
	}
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(u)+16)))
	v = a3
T:
	if 0 <= v+1073741824 {
		goto U
	}
	w = v
	goto w
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = a0
	goto R
S:
	v = 0
	goto T
U:
	ae = 1
	m.StepsLeft = b
	return v<<(uint(ae)%32) | ae
x:
	I = 0
	a5 = m.G1
	if a5 == 2 {
		goto V
	}
	p = w
	af = I
	ag = I
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	ah = I
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	x = af
	y = ag
aa:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(ah == aj) != 0 {
		goto ab
	}
	g = x
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bA = m.G1
	if bA == ao {
		h = w
		i = e
		j = f
		k = ao
		goto a
	}
	O = an
	goto y
V:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	p = ba
	af = bb
	ag = bc
	goto W
ae:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	an = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto Y
Z:
	ai = p >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[23]))
	x = bl
	y = ai ^ p - ai
	goto aa
ab:
	K = 1
	m.StepsLeft = b - 1
	bn = Fn4174(m, x, K, K)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == K {
		goto ae
	}
	g = bn
	goto ac
ad:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L&16384 != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	al = L
	am = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = am
	if p < 0 {
		goto ah
	}
ai:
	an = g
	goto c
af:
	ak = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = ak
	am = y
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = al & -8193
	goto ai
z:
	m.StepsLeft = b
	return O
A:
	m.StepsLeft = b - 1
	Fn5077(m, n, 25181723)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = n
		i = q
		j = r
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	B = 25228925
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	Q = 0
am:
	bU = m.G1
	ap = 0
	if base.B2i32(bU == ap)|base.B2i32(Q == ap) != 0 {
		goto an
	}
	C = B
ao:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	ar = C
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		h = P
		i = z
		j = A
		k = 3
		goto a
	}
	D = av
	goto F
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	B = bM
	goto ak
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = as
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + au
	av = 0
	goto d
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	Q = bT
	goto am
an:
	m.StepsLeft = b - 1
	bV = Fn9499(m, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		as = B
		at = 0
		goto e
	}
	C = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn10566(m, C)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bZ = m.G1
	if bZ == aq {
		as = C
		at = aq
		goto e
	}
	ar = bY
	goto aq
ar:
	av = ar
	goto d
G:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25263504, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = D
		i = z
		j = A
		k = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cg = m.G1
	if cg == 2 {
		goto as
	}
	E = 25228925
at:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	U = 0
av:
	cu = m.G1
	aw = 0
	if base.B2i32(cu == aw)|base.B2i32(U == aw) != 0 {
		goto aw
	}
	F = E
ax:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto ay
	}
	ay = F
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		h = R
		i = S
		j = T
		k = 5
		goto a
	}
	V = aC
	goto L
as:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto at
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aB
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aB
	aC = 0
	goto f
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = ct
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn9499(m, E)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		az = E
		aA = 0
		goto g
	}
	F = cv
	goto ax
ay:
	m.StepsLeft = b - 1
	cy = Fn10566(m, F)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cz = m.G1
	if cz == ax {
		az = F
		aA = ax
		goto g
	}
	ay = cy
	goto az
aA:
	aC = ay
	goto f
M:
	m.StepsLeft = b - 1
	Fn5036(m, V, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = V
		i = S
		j = T
		k = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aJ, aK, aL, aM, aN, I, aO, aP, aQ, c, n, aa, aR, aS, aT int32
	var aU, aV, aW, aX, d, aY, k, aZ, a0, ab, ac, ad, e, f, a1, J int32
	var ae, a2, af, a3, a4, a5, ag, a6, s, a7, a8, t, a9, ah, u, ba int32
	var v, bb, bc, bd, be, bf, w, bg, bh, bi, bj, K, ai, aj, L, bk int32
	var bl, bm, bn, bo, bp, bq, N, br, ak, bs, O, x, bt, bu, y, bv int32
	var al, am, bw, bx, o, by, bz, bA, P, Q, bB, bC, an, bD, ao, bE int32
	var ap, aq, ar, as, bF, bG, bH, bI, bJ, bK, z, bL, bM, bN, at, au int32
	var bO, A, bP, bQ, bR, R, bS, l, p, q, bT, bU, bV, S, B, C int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, D, b4, b5, b6, b7, b8, b9, ca int32
	var T, cb, av, cc, cd, E, ce, cf, aw, cg, ax, ch, ay, az, ci, cj int32
	var ck, cl, cm, aA, cn, co, cp, cq, cr, aB, cs, F, ct, cu, cv, U int32
	var V, W, cw, cx, cy, cz, cA, cB, cC, cD, G, cE, cF, cG, cH, cI int32
	var cJ, cK, X, cL, aC, cM, cN, H, cO, cP, aD, cQ, aE, cR, aF, aG int32
	var cS, cT, cU, cV, cW, aH, cX, cY, cZ, c0, c1, aI, c2, Y, c3, c4 int32
	var c5, g, h, i, j, c6, c7, c8, c9, da, db, Z, dc, dd, de int32
	r = 0
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	c = l0
	n = r
	aa = r
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	d = r
l:
	aY = m.G1
	if aY != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	ad = r
	e = n
	f = k
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
r:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(d == af) != 0 {
		goto s
	}
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	u = c
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	A = u
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	R = A
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	l = R
	p = e
	q = f
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	S = l
	B = p
	C = q
G:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	F = S
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	U = F
	V = B
	W = C
M:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
	Y = U
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
Q:
	c5 = m.G1
	if c5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = aO
	n = aQ
	aa = aP
	goto j
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = j
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = h
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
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
	d = aX
	goto l
m:
	k = aa
	goto n
o:
	if k != 0 {
		l = c
		p = n
		q = k
		goto b
	}
	if c&3 != 0 {
		l = c
		p = n
		q = k
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 12 {
		l = c
		p = n
		q = k
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = ab & -2
	ad = ac
	e = ab
	f = ac
	goto p
q:
	J = ad
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27706280 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if ae != 0 {
		J = ae
		goto S
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27706280)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		g = c
		h = e
		i = f
		j = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ag = c + 20
	if e&1 == 0 {
		goto T
	}
	s = ag
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+52)))
	if a8&2 != 0 {
		S = s
		B = e
		C = f
		goto G
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		U = t
		V = e
		W = f
		goto M
	}
	if t == 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+200))
	ah = a9
W:
	u = ah
	goto x
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = a6
	goto U
V:
	ah = 0
	goto W
y:
	v = 0
	bb = m.G1
	if bb == 2 {
		goto X
	}
	K = u
	ai = v
	aj = v
	L = v
Y:
	bk = m.G1
	if bk == 2 {
		goto Z
	}
	N = v
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	O = ai
	x = aj
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	y = K
ae:
	bv = m.G1
	al = 0
	if base.B2i32(bv == al)|base.B2i32(N == al) != 0 {
		goto af
	}
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
	o = y
ai:
	by = m.G1
	if by == 0 {
		goto aj
	}
	P = x
	Q = L
ak:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	ao = o
am:
	bE = m.G1
	if bE == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bO = m.G1
	if bO == au {
		g = u
		h = e
		i = f
		j = au
		goto a
	}
	A = at
	goto z
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	K = bg
	ai = bj
	aj = bh
	L = bi
	goto Y
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = as
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	at = 0
	goto c
Z:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	N = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	ak = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	O = ak
	x = base.B2i32(bs == 1)
	goto ac
ad:
	if x != 0 {
		o = K
		goto ai
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	y = bu
	goto ae
af:
	am = 0
	m.StepsLeft = b - 1
	Fn5036(m, y, 25235260, am)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ap = y
		aq = x
		ar = L
		as = am
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bz = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bA = Fn12676(m, o)
	a = m.M
	b = m.StepsLeft
	P = bz
	Q = bA
	goto ak
al:
	m.StepsLeft = b - 1
	bC = Fn9473(m, P, o, Q, O)
	a = m.M
	b = m.StepsLeft
	an = 1
	bD = m.G1
	if bD == an {
		ap = o
		aq = P
		ar = Q
		as = an
		goto d
	}
	ao = bC
	goto am
an:
	at = ao
	goto c
A:
	m.StepsLeft = b - 1
	bQ = Fn7602(m, A)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = A
		h = e
		i = f
		j = 2
		goto a
	}
	R = bQ
	goto B
C:
	m.StepsLeft = b
	return R
D:
	m.StepsLeft = b - 1
	Fn5077(m, l, 25181723)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = l
		h = p
		i = q
		j = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bX = m.G1
	if bX == 2 {
		goto ao
	}
	D = 25228925
ap:
	b4 = m.G1
	if b4 == 2 {
		goto aq
	}
	T = 0
ar:
	cb = m.G1
	av = 0
	if base.B2i32(cb == av)|base.B2i32(T == av) != 0 {
		goto as
	}
	E = D
at:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(T == 1) != 0 {
		goto au
	}
	ax = E
av:
	ch = m.G1
	if ch == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cs = m.G1
	if cs == 1 {
		g = S
		h = B
		i = C
		j = 4
		goto a
	}
	F = aB
	goto I
ao:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	D = b3
	goto ap
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = az
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ay
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aA
	aB = 0
	goto e
aq:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	T = ca
	goto ar
as:
	m.StepsLeft = b - 1
	cc = Fn9499(m, D)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ay = D
		az = 0
		goto f
	}
	E = cc
	goto at
au:
	m.StepsLeft = b - 1
	cf = Fn10566(m, E)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cg = m.G1
	if cg == aw {
		ay = E
		az = aw
		goto f
	}
	ax = cf
	goto av
aw:
	aB = ax
	goto e
J:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25263504, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = F
		h = B
		i = C
		j = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cx = m.G1
	if cx == 2 {
		goto ax
	}
	G = 25228925
ay:
	cE = m.G1
	if cE == 2 {
		goto az
	}
	X = 0
aA:
	cL = m.G1
	aC = 0
	if base.B2i32(cL == aC)|base.B2i32(X == aC) != 0 {
		goto aB
	}
	H = G
aC:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
	aE = H
aE:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c2 = m.G1
	if c2 == 1 {
		g = U
		h = V
		i = W
		j = 6
		goto a
	}
	Y = aI
	goto O
ax:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	G = cD
	goto ay
h:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aG
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aH
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aF
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aH
	aI = 0
	goto g
az:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	X = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn9499(m, G)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aF = G
		aG = 0
		goto h
	}
	H = cM
	goto aC
aD:
	m.StepsLeft = b - 1
	cP = Fn10566(m, H)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cQ = m.G1
	if cQ == aD {
		aF = H
		aG = aD
		goto h
	}
	aE = cP
	goto aE
aF:
	aI = aE
	goto g
P:
	m.StepsLeft = b - 1
	Fn5036(m, Y, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = Y
		h = V
		i = W
		j = 7
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2411(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, aG, aH, aI, aJ, aK, j, aL, aM, aN, aO, aP, e, f, Y, Z int32
	var F, aQ, aR, aS, aT, aU, aV, aW, k, aX, aa, aY, c, r, aZ, ab int32
	var G, a0, ac, a1, a2, H, ad, i, s, a3, a4, ae, af, I, a5, J int32
	var a6, a7, a8, a9, ba, K, bb, bc, bd, b, ag, ah, be, bf, bg, bh int32
	var bi, bj, bk, L, bl, ai, g, N, bm, t, bn, bo, bp, aj, ak, al int32
	var u, v, bq, am, an, br, bs, O, bt, ao, bu, bv, bw, bx, by, ap int32
	var aq, l, P, bz, bA, bB, bC, bD, bE, ar, bF, w, bG, bH, as, x int32
	var bI, bJ, at, Q, bK, au, av, aw, bL, bM, bN, bO, bP, bQ, R, bR int32
	var bS, bT, ax, ay, bU, az, bV, bW, aA, S, h, bX, bY, n, y, bZ int32
	var T, b0, z, b1, b2, b3, aB, b4, b5, aC, U, o, b6, V, b7, W int32
	var b8, aD, b9, ca, cb, X, aE, cc, aF, cd, ce, A, B, C, D, E int32
	var cf, cg, ch, ci, cj, ck, p, cl, cm, cn int32
	var co, cp int64
	_ = cd
	q = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	e = l0
	f = l1
	Y = q
	Z = q
	F = q
k:
	aQ = m.G1
	if aQ == 2 {
		goto l
	}
	k = q
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	c = Y
	r = Z
o:
	aZ = m.G1
	if r != 0 {
		goto p
	}
	ab = 1
q:
	G = 0
	a0 = m.G1
	if base.B2i32(a0 == G)|base.B2i32(k == G) != 0 {
		goto r
	}
	ac = G
s:
	if ac != 0 {
		goto t
	}
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	i = r
	s = F
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	I = f
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	az = I
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	aA = i
C:
	S = az
	h = aA
c:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	n = S
	y = s
E:
	bZ = m.G1
	if bZ == 0 {
		goto F
	}
	z = n
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	aB = z
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aC = h
K:
	U = aB
	o = aC
d:
	b6 = m.G1
	if b6 != 0 {
		goto L
	}
	V = base.B2i32(o&18 == 0)
M:
	b7 = m.G1
	if b7 == 0 {
		goto N
	}
	X = e
	aE = V
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
a:
	m.StepsLeft = d
	return
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aL
	f = aP
	Y = aM
	Z = aN
	F = aO
	goto k
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = E
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = D
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	m.StepsLeft = d
	return
l:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	k = aW
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	c = aa
	r = base.B2i32(aY&144 == 0)
	goto o
p:
	ab = aZ
	goto q
r:
	ac = ab
	goto s
t:
	m.StepsLeft = d - 1
	Fn2316(m, c)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		A = e
		B = f
		C = r
		D = F
		E = 0
		goto b
	}
	goto u
v:
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	co = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cp
	ad = H & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ad)
	i = ad
	s = base.B2i32(H&18 == 0)
	goto w
x:
	if s != 0 {
		S = f
		h = i
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	ae = a4 & 32
	if ae != 0 {
		S = ae
		h = i
		goto c
	}
	af = i | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(af)
	I = af
	goto y
z:
	J = 0
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	b = c
	ag = J
	ah = J
R:
	be = m.G1
	if be == 2 {
		goto S
	}
	L = J
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	g = ag
	N = ah
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	t = N
X:
	bn = m.G1
	if bn == 0 {
		goto Y
	}
	u = g
	v = t
Z:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(L == am) != 0 {
		goto aa
	}
	O = v
ab:
	bt = m.G1
	if bt == 0 {
		goto ac
	}
	aq = u
ad:
	l = aq
	P = O
e:
	bz = m.G1
	if bz == 0 {
		goto ae
	}
af:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(L == 1) != 0 {
		goto ag
	}
	w = l
ah:
	bG = m.G1
	if bG == 0 {
		goto ai
	}
	as = w
aj:
	x = as
f:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	at = x
al:
	Q = at
g:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = 1
	bU = m.G1
	if bU == ay {
		A = e
		B = I
		C = i
		D = s
		E = ay
		goto b
	}
	az = ax
	goto A
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	bc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b = bb
	ag = bd
	ah = bc
	goto R
i:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aw
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = av
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	ax = 0
	goto h
S:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	L = bk
	goto T
U:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	g = ai
	N = base.B2i32(ai&18 == 0)
	goto V
W:
	if N != 0 {
		x = g
		goto f
	}
	t = base.B2i32(g&1024 == 0)
	goto X
Y:
	if t != 0 {
		l = g
		P = t
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = bo + bp
	if aj <= 0 {
		goto an
	}
	al = aj
ao:
	u = 7
	v = al
	goto Z
an:
	ak = 1
	if g&16 == 0 {
		l = g
		P = ak
		goto e
	}
	al = ak
	goto ao
aa:
	an = 1
	m.StepsLeft = d - 1
	br = Fn2312(m, b, v, an)
	a = m.M
	d = m.StepsLeft
	bs = m.G1
	if bs == an {
		au = u
		av = v
		aw = 0
		goto i
	}
	O = br
	goto ab
ac:
	if O != 0 {
		Q = u
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao != 0 {
		goto ap
	}
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw + bx
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ap = by & -1537
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ap)
	aq = ap
	goto ad
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, bu+bv, int32(0), ao)
	goto aq
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bA != 0 {
		goto ar
	}
as:
	goto af
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bB == bC {
		x = l
		goto f
	}
	goto as
ag:
	m.StepsLeft = d - 1
	bE = Fn2398(m, b)
	a = m.M
	d = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		au = l
		av = P
		aw = ar
		goto i
	}
	w = bE
	goto ah
ai:
	if w != 0 {
		Q = w
		goto g
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	as = bH
	goto aj
ak:
	bJ = x & 49151
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bJ)
	at = 0
	goto al
am:
	ax = Q
	goto h
B:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aA = bW
	goto C
D:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	n = bY
	y = h & 2
	goto E
F:
	if y == 0 {
		goto at
	}
	T = n & 255
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if T == b0 {
		U = T
		o = h
		goto d
	}
	z = T
	goto G
at:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(n)
	U = n
	o = h
	goto d
H:
	m.StepsLeft = d - 1
	b2 = Fn2403(m, c, z)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		A = e
		B = z
		C = h
		D = y
		E = 2
		goto b
	}
	aB = b2
	goto I
J:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aC = b5
	goto K
L:
	V = U
	goto M
N:
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o&1024 != 0 {
		goto au
	}
	aD = W
av:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if aD <= ca {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	X = cb
	aE = W
	goto O
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = b8 + W
	goto av
P:
	aF = 1
	m.StepsLeft = d - 1
	cd = Fn2315(m, X, 25252510, -1, aF, 0)
	a = m.M
	d = m.StepsLeft
	ce = m.G1
	if ce == aF {
		A = X
		B = aE
		C = o
		D = y
		E = 3
		goto b
	}
	goto a
	goto a
}
func Fn2524(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at, c, x, J int32
	var k, l, K, au, av, aw, ax, ay, az, aA, L, aB, d, aC, y, N int32
	var O, z, n, P, o, aD, aE, aF, Q, A, p, aG, aH, aI, R, q int32
	var h, aJ, B, C, i, aK, S, T, aL, U, j, r, s, V, W, X int32
	var Y, D, Z, aa, ab, aM, ac, ad, ae, t, af, E, F, aN, aO, ag int32
	var G, u, aP, aQ, aR, aS, aT, aU, H, v, aV, ah, aW, aX, aY, ai int32
	var w, aZ, I, a0, a1, a2, a3, a4, a5, a6, a7, g, a8, a9, ba int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	c = l0
	x = e
	J = e
	k = e
	l = e
	K = e
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	L = e
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	Y = x
	D = J
	Z = k
	aa = l
	ab = K
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	ac = D
	ad = aa
j:
	ae = Y
	t = ac
	af = Z
	E = ad
	F = ab
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto l
	}
	G = ae
	u = af
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	H = G
	v = F
o:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(L == ah) != 0 {
		goto p
	}
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	ai = v
s:
	w = ai
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = ao
	x = ap
	J = aq
	k = at
	l = ar
	K = as
	goto d
w:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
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
	L = aA
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if aC == 0 {
		goto x
	}
	V = x
	W = k
	X = l
y:
	Y = V
	D = base.B2i32(d <= 0)
	Z = W
	aa = X
	ab = d
	goto h
x:
	y = 1
	if d <= 0 {
		j = y
		r = k
		s = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = 0
	if d != 1 {
		goto z
	}
	B = y
	C = O
A:
	i = *(*int32)(unsafe.Add(a, uint32(N+C<<4)+4))
	aK = base.B2i32(i == 0)
	if i == 0 {
		j = B
		r = C
		s = aK
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aL != 0 {
		goto B
	}
	U = B
C:
	j = U
	r = T
	s = S
a:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(j)
	V = j
	W = r
	X = s
	goto y
z:
	z = y
	n = N + 20
	P = O
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if o != 0 {
		goto E
	}
	A = z
F:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p != 0 {
		goto G
	}
	q = A
H:
	h = P + 2
	aJ = base.B2i32(d&2147483646 != h)
	if d&2147483646 != h {
		z = q
		n = n + 32
		P = h
		goto D
	}
	if d&1 == 0 {
		j = q
		r = h
		s = aJ
		goto a
	}
	B = q
	C = h
	goto A
E:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aF != 0 {
		goto I
	}
	Q = z
J:
	A = Q
	goto F
I:
	Q = 0
	goto J
G:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aI != 0 {
		goto K
	}
	R = A
L:
	q = R
	goto H
K:
	R = 0
	goto L
B:
	U = 0
	goto C
i:
	if D != 0 {
		goto b
	}
	ac = 4
	ad = 0
	goto j
l:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(aO+t)))
	G = ag
	u = base.B2i32(ag == 0)
	goto m
n:
	if u != 0 {
		w = F
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+228))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	H = aU
	v = aQ
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto w
	}
	goto q
r:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = aY
	goto s
u:
	I = E + 1
	a0 = base.B2i32(I < w)
	if I < w {
		ae = a0
		t = t + 16
		af = u
		E = I
		F = w
		goto k
	}
	goto b
v:
	m.StepsLeft = b
	return 0
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, f, am, an, ao, ap, aq, ar, as, d, i int32
	var n, u, L, v, w, at, au, av, aw, ax, ay, az, o, aA, aB, N int32
	var b, aC, O, aD, aE, P, aF, p, x, e, aG, aH, y, aI, aJ, z int32
	var Q, R, S, T, q, j, aK, aL, r, aM, aN, U, aO, k, aP, V int32
	var aQ, W, X, Y, Z, A, aR, aS, B, C, aa, aT, aU, ab, D, ac int32
	var E, ad, ae, af, ag, s, aV, aW, F, aX, aY, t, aZ, G, H, I int32
	var J, K, a0, a1, a2, a3, a4, a5, g, a6, a7, a8 int32
	var l int64
	h = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	d = l0
	i = l1
	n = l2
	u = h
	L = h
	v = h
	w = h
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	o = h
f:
	aA = m.G1
	if aA == 0 {
		goto g
	}
	b = L
h:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(o == O) != 0 {
		goto i
	}
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	p = u
	x = v
	e = w
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	q = p
	j = x
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	r = q
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	k = d
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	W = r
	X = j
t:
	Y = k
	Z = W
	A = X
u:
	aR = m.G1
	if aR != 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto w
	}
x:
	E = 0
y:
	ad = E
	ae = base.B2i32(E == 0)
z:
	af = ad
	ag = A
	s = ae
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	F = af
C:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
E:
	t = s
a:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+24))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = am
	i = as
	n = an
	u = ao
	L = ap
	v = aq
	w = ar
	goto d
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = K
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 28
	m.StepsLeft = c
	return 0
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	o = az
	goto f
g:
	aB = m.G0
	N = aB - 48
	m.G0 = N
	b = N
	goto h
i:
	m.StepsLeft = c - 1
	Fn2420(m, d)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		G = d
		H = u
		I = v
		J = w
		K = 0
		goto b
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = 0
	x = base.B2i32(P != aF)
	e = P
	goto l
m:
	if x != 0 {
		t = p
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aH&16 == 0 {
		t = p
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	y = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	aI = *(*int32)(unsafe.Add(a, uint32(d)+116))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+60))
	z = aJ - y
	Q = 0
	if Q < z {
		goto G
	}
	R = Q
H:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if z < S {
		goto I
	}
	T = S
J:
	q = base.B2i32(uint32(T) < uint32(e))
	j = y
	goto n
G:
	R = z
	goto H
I:
	T = R
	goto J
o:
	if q != 0 {
		r = b + 8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	aL = 16400
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aL)
	Y = d
	Z = q
	A = j
	goto u
q:
	m.StepsLeft = c - 1
	aN = Fn2421(m, d, 0, e, r)
	a = m.M
	c = m.StepsLeft
	U = 1
	aO = m.G1
	if aO == U {
		G = d
		H = r
		I = j
		J = e
		K = U
		goto b
	}
	k = aN
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = k
	V = 1
	if k != 0 {
		af = k
		ag = j
		s = V
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = V
	X = aQ
	goto t
v:
	ad = Y
	ae = Z
	goto z
w:
	B = aS
	C = A
	aa = e
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ab = aT - aU
	if ab != 0 {
		E = ab
		goto y
	}
	D = 1
	ac = aa - D
	if ac != 0 {
		B = B + D
		C = C + D
		aa = ac
		goto K
	}
	goto x
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aW == 0 {
		t = s
		goto a
	}
	F = b + 8
	goto C
D:
	m.StepsLeft = c - 1
	Fn2384(m, F)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		G = F
		H = s
		I = ag
		J = e
		K = 2
		goto b
	}
	goto E
F:
	m.G0 = b + 48
	m.StepsLeft = c
	return t
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, aR, aS, aT, aU, aV, p, aW, aX, aY, aZ, f, O, P, Q, a0 int32
	var a1, a2, a3, a4, a5, a6, R, a7, a8, l, S, T, a9, U, w, V int32
	var ba, x, bb, W, X, Y, Z, aa, ab, j, ac, y, z, bc, ad, A int32
	var b, q, r, n, d, ae, B, af, bd, C, be, ag, ah, ai, aj, ak int32
	var al, k, am, D, E, bf, g, an, bg, bh, ao, c, ap, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, aq, bs, ar, bt, bu, bv, bw, as, at int32
	var au, bx, F, by, bz, av, aw, bA, G, s, H, ax, I, J, t, ay int32
	var bB, bC, bD, az, aA, bE, u, aB, aC, bF, aD, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, v, bR, bS, bT int32
	var aE, K, aF, aG, aH, aI, aJ, bU, h, aK, L, aL, aM, aN, aO, aP int64
	var bV, i, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, N, aQ int64
	o = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	f = l2
	O = o
	P = o
	Q = o
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	R = o
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	ax = l1
	I = O
	J = P
	t = Q
	ay = o
m:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto n
	}
	if ax != 0 {
		goto d
	}
	if uint32(ay) <= uint32(l0) {
		goto d
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	if uint32(t&65535) < uint32(bD) {
		goto o
	}
	az = 0
p:
	aA = I + az
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aA+17))))
	u = aA
	aB = base.B2i32(bE&144 == 0)
q:
	if aB != 0 {
		goto r
	}
	aC = 1
s:
	if aC != 0 {
		goto t
	}
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
d:
	bK = m.G1
	if bK == 0 {
		goto w
	}
x:
	m.StepsLeft = e
	return
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aW
	O = aZ
	P = aX
	Q = aY
	goto i
y:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = e
	return
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	R = a6
	goto k
l:
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if S <= U {
		goto z
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	V = w & 255
	if 0 <= w {
		goto A
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= x {
		goto B
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	aE = base.I64_extend_i32_u(W) & 255
	if 0 <= W {
		h = aE
		j = l1
		goto b
	}
	K = 255
	X = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	aF = base.I64_extend_i32_u(w)&K<<14 ^ base.I64_extend_i32_u(x)&K<<7 ^ aE<<21 ^ base.I64_extend_i32_u(X)&K ^ 270548992
	if 0 <= X {
		h = aF
		j = l1 + 3
		goto b
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	aG = base.I64_extend_i32_u(Y)&255 ^ aF<<7 ^ 16384
	if 0 <= Y {
		h = aG
		j = l1 + 4
		goto b
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	aH = base.I64_extend_i32_u(Z)&255 ^ aG<<7 ^ 16384
	if 0 <= Z {
		h = aH
		j = l1 + 5
		goto b
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	aI = base.I64_extend_i32_u(aa)&255 ^ aH<<7 ^ 16384
	if 0 <= aa {
		h = aI
		j = l1 + 6
		goto b
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
	aJ = base.I64_extend_i32_u(ab)&255 ^ aI<<7 ^ 16384
	if 0 <= ab {
		h = aJ
		j = l1 + 7
		goto b
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	h = bU | aJ<<8 ^ 32768
	j = l1 + 8
b:
	if 4294967296 <= uint64(h) {
		goto C
	}
	ac = base.I32_wrap_i64(h)
D:
	y = ac
	z = j - l1 + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = y
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ad = z & 255
	A = bc
E:
	b = a9
	q = 0
	r = ad
	n = A
F:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(A) <= uint32(r) {
		s = q
		H = n
		goto f
	}
	if uint32(l0) < uint32(n) {
		s = q
		H = n
		goto f
	}
	d = l1 + r
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= ae {
		goto G
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	af = B & 255
	if 0 <= B {
		goto H
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= C {
		goto I
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aK = base.I64_extend_i32_u(ag) & 255
	if 0 <= ag {
		i = aK
		k = d
		goto c
	}
	L = 255
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aL = base.I64_extend_i32_u(B)&L<<14 ^ base.I64_extend_i32_u(C)&L<<7 ^ aK<<21 ^ base.I64_extend_i32_u(ah)&L ^ 270548992
	if 0 <= ah {
		i = aL
		k = d + 3
		goto c
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	aM = base.I64_extend_i32_u(ai)&255 ^ aL<<7 ^ 16384
	if 0 <= ai {
		i = aM
		k = d + 4
		goto c
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	aN = base.I64_extend_i32_u(aj)&255 ^ aM<<7 ^ 16384
	if 0 <= aj {
		i = aN
		k = d + 5
		goto c
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aO = base.I64_extend_i32_u(ak)&255 ^ aN<<7 ^ 16384
	if 0 <= ak {
		i = aO
		k = d + 6
		goto c
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aP = base.I64_extend_i32_u(al)&255 ^ aO<<7 ^ 16384
	if 0 <= al {
		i = aP
		k = d + 7
		goto c
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = bV | aP<<8 ^ 32768
	k = d + 8
c:
	if 4294967296 <= uint64(i) {
		goto J
	}
	am = base.I32_wrap_i64(i)
K:
	D = am
	E = k - d + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = D
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = bf
	an = E & 255
L:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bh
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ao
	c = l1 + n
	switch g {
	case 0, 11:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8, 9:
		goto U
	case 10:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(g-12) >> (uint(F) % 32))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g&F<<(uint(F)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(by)
a:
	if 128 <= uint32(g) {
		goto W
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))))
	av = bz
X:
	aw = n + av
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	G = q + 1
	if uint32(G&65535) < uint32(bA) {
		b = b + 40
		q = G
		r = r + an
		n = aw
		goto F
	}
	s = G
	H = aw
f:
	ax = base.B2i32(s&65535 == 0)
	I = b
	J = l
	t = s
	ay = H
	goto m
z:
	ad = 1
	A = U
	goto E
A:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = ba&127<<7 | V
	z = 2
	goto e
B:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = x&255 | (V<<7&16256 | bb&127<<14)
	z = 3
	goto e
C:
	ac = -1
	goto D
G:
	g = ae
	an = 1
	goto L
H:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = bd&127<<7 | af
	E = 2
	goto g
I:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = C&255 | (af<<7&16256 | be&127<<14)
	E = 3
	goto g
J:
	am = -1
	goto K
U:
	bx = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(g - 8)
	goto a
T:
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	N = b9 + (ca<<48 | cb<<56 | cc<<40 | cd<<32 | ce<<24 | cf<<16 | cg<<8)
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	as = 8
	if N&4503599627370495 != 0 {
		goto Y
	}
	at = as
Z:
	aQ = 9218868437227405312
	if N&aQ != aQ {
		goto aa
	}
	au = at
ab:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(au)
	goto a
S:
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	bw = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(b))) = b1 + (b7<<48 | b8<<56 | b6<<40 | b5<<32 | b4<<24 | b3<<16 | b2<<8)
	goto a
R:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bv = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(b))) = bX | (bZ<<16 | b0<<24 | bY<<8) | base.I64_extend_i32_u(bt|bu<<8)<<32
	goto a
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bs)
	ar = 16711935
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(base.I32_rotr(aq, int32(24))&ar | base.I32_rotr(aq&ar, int32(8)))
	goto a
P:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	br = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(bo | (bp<<8 | bq<<16))
	goto a
O:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bn = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(bl | bm<<8)
	goto a
N:
	bW = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	bk = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	goto a
M:
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bj)
	goto a
V:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bi = 1025
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	goto a
Y:
	at = 1
	goto Z
aa:
	au = as
	goto ab
W:
	av = int32(uint32(g-12) >> 1)
	goto X
n:
	u = I
	aB = l0
	goto q
o:
	az = -40
	goto p
r:
	aC = bB
	goto s
t:
	bF = m.G1
	aD = 0
	if base.B2i32(bF == aD)|base.B2i32(R == aD) != 0 {
		goto ac
	}
ad:
	bH = m.G1
	if bH == 0 {
		goto d
	}
	goto u
ac:
	m.StepsLeft = e - 1
	Fn2316(m, u)
	a = m.M
	e = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto y
	}
	goto ad
v:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(bJ)
	goto d
w:
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(t)
	m.G0 = J + 16
	goto x
}
func Fn2782(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, J, K, L, N, O, g, P, Q, R, S, c, u, v, n, T int32
	var U, V, W, X, Y, Z, o, aa, w, ab, k, d, ac, e, ad, ae int32
	var af, x, ag, ah, ai, aj, p, ak, y, z, q, r, al, A, am, an int32
	var f, ao, ap, l, aq, ar, B, as, C, at, au, av, aw, s, ax, h int32
	var ay, az, aA, D, E, aB, F, G, H, aC, aD, aE, aF, aG, aH, i int32
	var aI, aJ, aK int32
	var aL, I, t int64
	_, _, _ = af, ai, av
	j = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	u = j
	v = j
	n = j
	I = 0
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	o = j
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	k = u
	d = v
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	q = k
	r = n
	t = I
k:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(o == A) != 0 {
		goto l
	}
	f = q
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	l = r
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	C = l
q:
	at = m.G1
	if at == 0 {
		goto r
	}
s:
	h = f
a:
	ay = m.G1
	if ay == 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int64)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = P
	u = R
	v = S
	n = Q
	I = aL
	goto e
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = H
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 24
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
	o = Z
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ab = *(*int32)(unsafe.Add(a, _consts[27]))
	k = base.B2i32(ab < w)
	d = w
	goto i
j:
	if k != 0 {
		y = k
		z = n
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = base.B2i32(e == 0)
	if e == 0 {
		y = e
		z = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[29])) = ae
	af = 28480860
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = x - 1
	ag = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[32])) = base.B2i32(x <= ag)
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(ah) < uint32(d) {
		goto w
	}
x:
	ai = 28480492
	aj = *(*int32)(unsafe.Add(a, _consts[34]))
	p = aj + 1
	*(*int32)(unsafe.Add(a, _consts[34])) = p
	ak = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(p) <= uint32(ak) {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = p
	h = e
	goto a
c:
	q = y
	r = z
	t = base.I64_extend_i32_s(d)
	goto k
w:
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	goto x
l:
	m.StepsLeft = b - 1
	am = Fn2251(m, t)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		F = q
		G = r
		H = 0
		goto b
	}
	f = am
	goto m
n:
	if f == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, _consts[28]))
	l = ap
	goto o
p:
	m.StepsLeft = b - 1
	ar = m.T0[l].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	B = 1
	as = m.G1
	if as == B {
		F = f
		G = l
		H = B
		goto b
	}
	C = ar
	goto q
r:
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(au) < uint32(d) {
		goto y
	}
z:
	av = 28480496
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	s = aw + C
	*(*int32)(unsafe.Add(a, _consts[36])) = s
	ax = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(s) <= uint32(ax) {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = s
	goto s
y:
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	goto z
t:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = az + 4
	m.StepsLeft = b
	return 0
v:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	base.MemoryFill(m, E, D, int32(200))
	m.StepsLeft = b
	return 7
}
func Fn3000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, P, Q, R, S, f, T, U, V, W, X, Y, Z, g, i int32
	var d, x, C, D, E, aa, ab, ac, ad, ae, af, ag, j, ah, ai, F int32
	var aj, s, e, k, ak, al, am, t, an, y, z, ao, G, ap, u, aq int32
	var A, ar, as, l, at, H, au, av, aw, B, ax, I, ay, az, v, aA int32
	var c, aB, J, K, aC, L, N, aD, aE, aF, aG, w, aH, n, o, p int32
	var q, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ int32
	r = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	g = l0
	i = l1
	d = l2
	x = l3
	C = r
	D = r
	E = r
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	j = r
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	s = C
	e = D
	k = E
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	t = s
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	z = t
n:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(j == G) != 0 {
		goto o
	}
p:
	u = z
c:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	l = u
r:
	at = m.G1
	if l != 0 {
		goto s
	}
	H = 1
t:
	if H == 0 {
		c = l
		goto d
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	B = l
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	v = B
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	c = v
d:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	L = d
	N = e
C:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
G:
	w = c
b:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 28
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = T
	i = Z
	d = U
	x = V
	C = W
	D = X
	E = Y
	goto f
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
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
	j = ag
	goto h
i:
	ai = m.G0
	F = ai - 16
	m.G0 = F
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.B2i32(i == 0)
	e = aj
	k = F
	goto j
k:
	if s != 0 {
		B = s
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+152))
	t = base.B2i32(al <= am)
	goto l
m:
	if t != 0 {
		u = t
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if y != 0 {
		u = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	z = y
	goto n
o:
	m.StepsLeft = b - 1
	Fn2311(m, g, 25307710, k)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		n = d
		o = z
		p = e
		q = 0
		goto a
	}
	goto p
q:
	A = 1
	m.StepsLeft = b - 1
	ar = Fn2995(m, e, 172, d, A)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == A {
		n = d
		o = u
		p = e
		q = A
		goto a
	}
	l = ar
	goto r
s:
	H = at
	goto t
u:
	m.StepsLeft = b - 1
	Fn2488(m, e, i)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		n = d
		o = l
		p = e
		q = 2
		goto a
	}
	goto v
w:
	w = 0
	goto b
y:
	I = 1
	m.StepsLeft = b - 1
	ay = Fn2995(m, e, 172, d, I)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == I {
		n = d
		o = B
		p = e
		q = 3
		goto a
	}
	v = ay
	goto z
A:
	if v != 0 {
		c = v
		goto d
	}
	w = 0
	goto b
B:
	J = *(*int32)(unsafe.Add(a, uint32(g)+264))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K - J
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC | 8
	L = K
	N = J
	goto C
D:
	m.StepsLeft = b - 1
	Fn3006(m, g, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		n = L
		o = c
		p = N
		q = 4
		goto a
	}
	goto E
F:
	if x != 1 {
		w = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG | 4
	goto G
H:
	m.G0 = k + 16
	m.StepsLeft = b
	return w
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, ag, ah, b int32
	var p, q, z, A, B, C, D, ai, aj, ak, al, am, an, ao, r, ap int32
	var E, F, G, aq, ar, i, j, s, k, l, as, H, at, au, e, av int32
	var t, aw, ax, I, ay, az, u, aA, aB, J, aC, n, v, w, aD, aE int32
	var x, aF, aG, o, K, aH, aI, L, aJ, N, aK, aL, aM, aN, O, h int32
	var aO, aP, P, Q, R, S, T, aQ, aR, aS, aT, aU, aV, f, aW, aX int32
	var aY int32
	var aZ, U, y int64
	g = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	p = l1
	q = l2
	z = g
	A = g
	B = g
	C = g
	D = g
	U = 0
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	r = g
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	i = z
	j = A
	s = B
	k = C
	l = D
	y = U
i:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(r == H) != 0 {
		goto j
	}
	e = j
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	t = i
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	n = t
	v = s
	w = k
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	o = n
	K = v
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	N = o
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
b:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	O = e
v:
	h = O
a:
	aO = m.G1
	if aO == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 40
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aa
	p = ah
	q = ab
	z = ac
	A = ad
	B = ae
	C = af
	D = ag
	U = aZ
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = T
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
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
	r = ao
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = 25 - E
	G = F << 2
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	i = E
	j = ar
	s = G
	k = aq
	l = F
	y = base.I64_extend_i32_u(G)
	goto i
j:
	m.StepsLeft = c - 1
	at = Fn2721(m, j, k, y)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		P = i
		Q = j
		R = s
		S = k
		T = 0
		goto c
	}
	e = at
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e != 0 {
		t = base.B2i32(-75 < i)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	m.StepsLeft = c
	return
n:
	if t != 0 {
		h = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = 100
	ay = base.I32_div_s(ax, I)
	az = base.I32_div_u_s(l, I)
	if az <= ay {
		h = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+320))
	if aA != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(u)+396))
	if J == 0 {
		h = e
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = u
	v = base.B2i32(aC == 9)
	w = J
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB + 1
	goto z
p:
	if v != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = aE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aF = *(*int32)(unsafe.Add(a, uint32(n)+404))
	if uint32(x) < uint32(aF) {
		h = e
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+400))
	o = aG
	K = x
	goto q
r:
	m.StepsLeft = c - 1
	aI = m.T0[w].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	L = 1
	aJ = m.G1
	if aJ == L {
		P = o
		Q = e
		R = K
		S = w
		T = L
		goto c
	}
	N = aI
	goto s
t:
	if N == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL + 1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = aN
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(p)+108))
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = aP
	goto x
}
func Fn3338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, c, z, p, n, A, B, C, ae, h, D, af, E, ag, F int32
	var G, ah, ai, aj, g, e, i, H, t, I, ak, al, am, an, ao, J int32
	var K, ap, u, d, aq, ar, q, as, r, at, L, s, au, v, j, N int32
	var O, P, Q, w, R, S, T, x, U, V, av, o, W, X, aw, Y int32
	var ax, k, ay, Z, aa, az, aA, y, aB, ab, aC, ac, aD, aE, aF, aG int32
	var aH, f, aI, aJ, aK int32
	l = 0
	ad = m.G0
	c = ad - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z != 139 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	m.StepsLeft = b - 1
	aH = Fn3338(m, c, aG, c+44, c+40, c+36)
	a = m.M
	b = m.StepsLeft
	f = aH
a:
	if l2 != 0 {
		goto h
	}
i:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
g:
	if z != 168 {
		f = l
		goto a
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	n = l0
	A = l
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 < C {
		goto k
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = ag
	e = 0
	i = A
e:
	if e != 0 {
		goto m
	}
	H = g
n:
	if H != 0 {
		n = g
		A = i
		goto j
	}
	t = 0
	if e == t {
		f = t
		goto a
	}
	if i != 0 {
		goto o
	}
	if 0 <= p {
		K = p
		goto f
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if 0 <= J {
		K = J
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25284716
	k = 25311619
d:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z == 0 {
		f = k
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if aa == 0 {
		f = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	y = aA + 12
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = y + 16
	if aa != aB {
		y = ab
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ab-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aC
	f = k
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(h-36)))
	G = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h-31))))
	if ah&4 == G {
		g = n
		e = F
		i = G
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = n
	e = F
	i = aj
	goto e
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = B + 52
	D = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h-28)))
	if af == ae {
		goto q
	}
	E = D - 1
	if E != 0 {
		h = h + 48
		D = E
		goto r
	}
	goto l
m:
	H = 0
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak <= p {
		f = t
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = *(*int32)(unsafe.Add(a, uint32(I+p<<4+8)))
	m.StepsLeft = b - 1
	ao = Fn3338(m, c, an, c+44, c+40, c+36)
	a = m.M
	b = m.StepsLeft
	f = ao
	goto a
f:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = ap + K*12
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if aq&4 != 0 {
		goto s
	}
	X = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	Y = int32(uint32(aw) >> 4)
	if Y == X {
		k = X
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[38])))
	k = ax
	goto d
s:
	if d&3 == 0 {
		j = d
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ar == 0 {
		goto t
	}
	q = d + 1
	if q&3 == 0 {
		j = q
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as == 0 {
		o = q
		goto c
	}
	r = d + 2
	if r&3 == 0 {
		j = r
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		o = r
		goto c
	}
	L = 3
	s = d + L
	if s&L == 0 {
		j = s
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au == 0 {
		o = s
		goto c
	}
	v = d + 4
	if v&3 != 0 {
		o = v
		goto c
	}
	j = v
b:
	N = j - 5
	O = j - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto u
	}
	T = Q
	x = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if av != 0 {
		T = V
		x = x + U
		goto v
	}
	o = V
c:
	W = o - d
w:
	k = W + d + 1
	goto d
t:
	W = 0
	goto w
h:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	goto i
}
func Fn3359(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, K, L, N, O, P, g, Q, R, S, T, U, b, e, w, x int32
	var y, V, W, X, Y, Z, aa, ab, h, ac, z, A, l, c, u, ad int32
	var f, ae, af, ag, ah, ai, aj, B, C, n, ak, D, al, am, o, an int32
	var ao, p, ap, aq, q, ar, as, E, at, v, au, av, aw, ax, ay, F int32
	var G, H, az, aA, r, aB, aC, i, aD, aE, I, aF, aG, aH, J, s int32
	var t, aI, aJ, aK, aL, aM, aN, j, aO, aP, aQ int32
	_, _ = av, ax
	k = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	b = l0
	e = l1
	w = k
	x = k
	y = k
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	h = k
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	l = w
	c = x
	u = y
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	f = l
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	n = f
m:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(h == D) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		i = n
		goto a
	}
	o = n
c:
	an = m.G1
	if an == 0 {
		goto p
	}
	p = o
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	q = p
s:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	v = q
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	G = v
w:
	H = G
x:
	az = m.G1
	if az == 0 {
		goto y
	}
	r = H
z:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	i = r
a:
	aD = m.G1
	if aD == 0 {
		goto C
	}
D:
	I = i
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
I:
	m.StepsLeft = d
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = Q
	e = U
	w = R
	x = S
	y = T
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = t
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	m.StepsLeft = d
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	h = ab
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	A = e + 60
	l = base.B2i32(z == A)
	c = z
	u = A
	goto i
j:
	if l != 0 {
		I = l
		goto E
	}
	f = base.B2i32(b == 0)
	goto k
l:
	if f != 0 {
		o = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(af) <= uint32(c) {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ag) <= uint32(c) {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(c) < uint32(ai)) {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
		i = f
		goto a
	}
J:
	B = *(*int32)(unsafe.Add(a, uint32(b)+552))
	C = base.B2i32(B == 0)
	if B == 0 {
		o = C
		goto c
	}
	n = C
	goto m
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c
	i = f
	goto a
n:
	m.StepsLeft = d - 1
	Fn2242(m, b, c)
	a = m.M
	d = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = n
		t = 0
		goto b
	}
	goto o
p:
	if c == 0 {
		i = o
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[39]))
	p = base.B2i32(ao == 0)
	goto q
r:
	if p != 0 {
		H = p
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, _consts[28]))
	q = aq
	goto s
t:
	m.StepsLeft = d - 1
	as = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	E = 1
	at = m.G1
	if at == E {
		s = q
		t = E
		goto b
	}
	v = as
	goto u
v:
	av = 28480488
	aw = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = aw - v
	ax = 28480524
	ay = *(*int32)(unsafe.Add(a, _consts[41]))
	F = ay - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = F
	G = F
	goto w
y:
	aA = *(*int32)(unsafe.Add(a, _consts[42]))
	r = aA
	goto z
A:
	m.StepsLeft = d - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		s = r
		t = 2
		goto b
	}
	goto B
C:
	aE = 3
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = u
	goto D
F:
	m.StepsLeft = d - 1
	Fn3427(m, b, e)
	a = m.M
	d = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = I
		t = 3
		goto b
	}
	goto G
H:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(J)
	goto I
}
func Fn3396(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, d, g, B, C int32
	var D, ah, ai, aj, ak, al, am, an, h, ao, w, ap, E, F, G, c int32
	var H, aq, ar, I, k, e, as, J, x, at, K, au, av, l, aw, ax int32
	var ay, L, az, N, O, P, n, aA, Q, aB, aC, y, aD, aE, o, aF int32
	var aG, p, aH, aI, aJ, z, aK, aL, R, aM, aN, S, T, U, V, A int32
	var aO, aP, q, aQ, aR, r, s, aS, W, t, u, v, aT, aU, aV, aW int32
	var aX, aY, i, aZ, a0, a1 int32
	_, _ = aL, aM
	j = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	d = l0
	g = l1
	B = j
	C = j
	D = j
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	h = j
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	E = B
	F = C
j:
	G = E
	c = F
	H = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	if aq == 0 {
		goto l
	}
	k = G
	e = H
m:
	as = m.G1
	if e != 0 {
		goto n
	}
	J = 1
o:
	x = 0
	at = m.G1
	if base.B2i32(at == x)|base.B2i32(h == x) != 0 {
		goto p
	}
	K = x
q:
	if K != 0 {
		goto r
	}
s:
	av = m.G1
	if av != 0 {
		goto t
	}
	l = base.B2i32(d == 0)
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	n = l
w:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	aC = m.G1
	if aC == 0 {
		r = n
		s = e
		goto b
	}
	y = n
d:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	o = y
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
	p = o
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	z = p
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	T = z
	U = e
G:
	V = T
	A = U
H:
	aO = m.G1
	if aO == 0 {
		goto I
	}
	q = V
J:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	r = q
	s = A
b:
	aS = m.G1
	if aS == 0 {
		goto M
	}
c:
	m.StepsLeft = b
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ac
	g = ag
	B = ad
	C = ae
	D = af
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = v
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	h = an
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = base.B2i32(w == 0)
	if w == 0 {
		goto c
	}
	E = ap
	F = w
	goto j
l:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	k = I
	e = base.B2i32(I == 0)
	goto m
n:
	J = as
	goto o
p:
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	Fn2243(m, d, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		t = k
		u = e
		v = 0
		goto a
	}
	goto s
t:
	l = k
	goto u
v:
	if l != 0 {
		y = l
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ax) <= uint32(c) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ay) <= uint32(c) {
		goto O
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(az)) {
		N = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = N
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		r = N
		s = e
		goto b
	}
N:
	O = *(*int32)(unsafe.Add(a, uint32(d)+552))
	P = base.B2i32(O == 0)
	if O == 0 {
		y = P
		goto d
	}
	n = P
	goto w
O:
	L = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	r = L
	s = e
	goto b
x:
	m.StepsLeft = b - 1
	Fn2242(m, d, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aB = m.G1
	if aB == Q {
		t = n
		u = e
		v = Q
		goto a
	}
	goto y
z:
	aE = *(*int32)(unsafe.Add(a, _consts[39]))
	o = base.B2i32(aE == 0)
	goto A
B:
	if o != 0 {
		V = o
		A = e
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	p = aG
	goto C
D:
	m.StepsLeft = b - 1
	aI = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		t = p
		u = e
		v = 2
		goto a
	}
	z = aI
	goto E
F:
	aL = 28480488
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = R - z
	aM = 28480524
	aN = *(*int32)(unsafe.Add(a, _consts[41]))
	S = aN - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = S
	T = S
	U = R
	goto G
I:
	aP = *(*int32)(unsafe.Add(a, _consts[42]))
	q = aP
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		t = q
		u = A
		v = 3
		goto a
	}
	goto L
M:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W != 0 {
		G = r
		c = W
		H = s
		goto k
	}
	goto c
	goto c
}
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, o, p, t, D, E, u, F, v, w, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, G, H, I, aN, f, h, q, r, aO, J, aP, K int32
	var L, z, aQ, N, aR, aS, O, g, aT, P, aU, Q, R, aV, S, T int32
	var U, V, A, i, W, X, Y, Z, aW, aa, aX, s, j, k, l, aY int32
	var ab, aZ, a0, ac, a1, ad, a2, B, a3, ae, n, af, ag, a4, C, ah int32
	var a5, ai, aj, ak, al, am, an, ao, ap, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	e = 0
	aq = m.G1
	if aq == 2 {
		goto c
	}
	o = l0
	p = l1
	t = l2
	D = e
	E = e
	u = e
	F = e
	v = e
	w = e
	x = e
d:
	aF = m.G1
	if aF == 2 {
		goto e
	}
	y = e
f:
	aM = m.G1
	if aM == 0 {
		goto g
	}
	f = o
	h = D
	q = E
	r = F
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	z = q
j:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(y == N) != 0 {
		goto k
	}
	O = z
l:
	g = O
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	T = f
	U = h
	V = u
	A = x
o:
	i = T
	W = U
	X = V
	Y = v
	Z = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto q
	}
	s = W
	j = X
	k = Y
	l = Z
r:
	aY = m.G1
	if l != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	B = s
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	af = l
x:
	ag = af
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
c:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 40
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
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = av
	p = aE
	t = aw
	D = ax
	E = ay
	u = az
	F = aA
	v = aB
	w = aC
	x = aD
	goto d
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ap
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 40
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	f = I
	h = G
	q = aN
	r = H
	goto h
i:
	if q != 0 {
		g = q
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if J == 0 {
		goto A
	}
	L = J
B:
	z = L
	goto j
A:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	K = aP | 128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(K)
	L = K
	goto B
k:
	m.StepsLeft = b - 1
	aR = Fn2467(m, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ai = f
		aj = h
		ak = z
		al = u
		am = v
		an = w
		ao = x
		ap = 0
		goto b
	}
	O = aR
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P != 0 {
		goto C
	}
	Q = 0
D:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = base.B2i32(R <= 0)
	if R <= 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+76))
	T = 0
	U = S
	V = aV
	A = S + Q
	goto o
C:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aU
	goto D
q:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+112))
	s = aa
	j = i + t
	k = i + A
	l = base.B2i32(aa < aX)
	goto r
s:
	ab = aY
	goto t
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	ad = s
F:
	a2 = m.G1
	if a2 == 0 {
		ag = l
		goto y
	}
	B = ad
	goto v
E:
	m.StepsLeft = b - 1
	a0 = Fn2482(m, g, 95, p, k, j)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a1 = m.G1
	if a1 == ac {
		ai = i
		aj = s
		ak = g
		al = j
		am = k
		an = l
		ao = A
		ap = ac
		goto b
	}
	ad = a0
	goto F
w:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = B + 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)+104))
	n = ae + B*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n))) = 95
	af = ae
	goto x
z:
	C = i + 1
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = base.B2i32(C < ah)
	if C < ah {
		i = C
		W = a5
		X = j
		Y = k
		Z = ag
		goto p
	}
	goto a
	goto a
}
func Fn3449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ag, ah, ai, aj, ak, h, al, am, an, ao, ap, aq, c, t, z int32
	var A, B, C, ar, as, at, au, av, aw, ax, u, ay, az, d, v, e int32
	var aA, D, E, F, f, k, G, H, aB, I, l, o, aC, J, aD, K int32
	var aE, aF, p, aG, L, N, aH, O, P, w, aI, q, aJ, aK, Q, R int32
	var S, T, g, r, U, aL, V, n, s, aM, W, aN, aO, X, aP, x int32
	var aQ, aR, Y, aS, aT, Z, aa, aU, aV, ab, ac, ad, ae, af, aW, aX int32
	var aY, aZ, a0, a1, i, a2, a3, a4 int32
	var y int64
	j = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	t = l1
	z = j
	A = j
	B = j
	C = j
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	u = j
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	v = t
	e = z
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	E = v
	F = A
k:
	f = E
	k = F
	G = B
	H = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto m
	}
	l = G
	o = H
n:
	aC = m.G1
	J = 0
	if o&base.B2i32(aC == J) == J {
		goto o
	}
	N = l
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	P = N
r:
	w = P
s:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	q = w
b:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	R = f
	S = k
v:
	T = c
	g = R
	r = S
	U = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto x
	}
	n = T
	s = U
y:
	aM = m.G1
	if n != 0 {
		goto z
	}
	W = 1
A:
	if W != 0 {
		goto B
	}
	Y = n
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
	Z = Y
E:
	aa = Z
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
a:
	aV = m.G1
	if aV == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = al
	t = aq
	z = am
	A = an
	B = ao
	C = ap
	goto e
c:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = af
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = ax
	goto g
h:
	az = m.G0
	d = az - 32
	m.G0 = d
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1516
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1488
	v = base.B2i32(c == 0)
	e = d
	goto i
j:
	if v != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D <= 0 {
		goto a
	}
	E = D
	F = c + 8
	goto k
m:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I
	o = base.B2i32(I == 0)
	goto n
o:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(u == K) != 0 {
		goto J
	}
	p = l
K:
	aG = m.G1
	if aG == 0 {
		goto L
	}
	N = p
	goto p
J:
	m.StepsLeft = b - 1
	aE = Fn2466(m, e, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		ab = c
		ac = f
		ad = k
		ae = l
		af = 0
		goto c
	}
	p = aE
	goto K
L:
	if p != 0 {
		q = p
		goto b
	}
	L = base.B2i32(1 < f)
	if 1 < f {
		w = L
		goto s
	}
	q = L
	goto b
q:
	O = base.B2i32(f < 2)
	if f < 2 {
		q = O
		goto b
	}
	P = O
	goto r
t:
	f = f - 1
	k = k + 16
	G = w
	H = o
	goto l
u:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	if aK == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1465
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1517
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 0 {
		goto a
	}
	R = Q
	S = c + 8
	goto v
x:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	n = base.B2i32(V == 0)
	s = V
	goto y
z:
	W = aM
	goto A
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(u == 1) != 0 {
		goto M
	}
	x = n
N:
	aQ = m.G1
	if aQ == 0 {
		goto O
	}
	Y = x
	goto C
M:
	m.StepsLeft = b - 1
	aO = Fn2466(m, e, s)
	a = m.M
	b = m.StepsLeft
	X = 1
	aP = m.G1
	if aP == X {
		ab = n
		ac = g
		ad = r
		ae = s
		af = X
		goto c
	}
	x = aO
	goto N
O:
	if x != 0 {
		goto a
	}
	aR = base.B2i32(1 < g)
	if 1 < g {
		aa = aR
		goto F
	}
	goto a
D:
	aT = base.B2i32(g < 2)
	if g < 2 {
		goto a
	}
	Z = aT
	goto E
G:
	T = aa
	g = g - 1
	r = r + 16
	U = s
	goto w
H:
	m.G0 = e + 32
	goto I
}
func Fn3594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, T, U, V, W, h, X, Y, Z, aa, ab, e, i, f, F int32
	var G, ac, ad, ae, af, ag, ah, ai, g, aj, ak, H, j, w, al, am int32
	var an, I, d, ao, J, x, ap, K, aq, ar, c, as, at, s, au, y int32
	var av, aw, L, ax, ay, t, az, aA, u, aB, aC, aD, z, aE, aF, N int32
	var aG, aH, O, P, Q, R, A, aI, aJ, v, aK, aL, aM, B, C, D int32
	var aN, aO, E, aP, aQ, aR, k, l, n, o, p, aS, aT, aU, aV, aW int32
	var aX, q, aY, aZ, a0 int32
	_, _ = aF, aG
	r = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	e = l0
	i = l1
	f = l2
	F = r
	G = r
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = r
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	j = F
	w = G
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	I = r
	d = w
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	x = i
l:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(g == K) != 0 {
		goto m
	}
	c = x
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	s = e
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	L = s
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	t = L
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	u = t
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	z = u
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	P = z
	Q = f
z:
	R = P
	A = Q
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	v = R
C:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	aM = m.G1
	if aM == 0 {
		goto b
	}
	B = v
	C = c
	D = A
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
	E = d
H:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
b:
	aR = m.G1
	if aR == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = X
	i = Y
	f = Z
	F = ab
	G = aa
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = p
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto f
g:
	ak = m.G0
	H = ak - 16
	m.G0 = H
	j = H
	w = base.B2i32(i <= 0)
	goto h
i:
	if w != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	I = i & 1
	d = int32(uint32(an)>>2) & 3
	goto j
k:
	if I != 0 {
		B = e
		C = i
		D = f
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	x = J
	goto l
m:
	m.StepsLeft = b - 1
	aq = Fn2272(m, 25189629, j)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		k = e
		l = x
		n = f
		o = d
		p = 0
		goto a
	}
	c = aq
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	s = at
	goto p
q:
	y = 1
	m.StepsLeft = b - 1
	av = Fn2315(m, s, c, -1, y, -1)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == y {
		k = s
		l = c
		n = f
		o = d
		p = y
		goto a
	}
	L = av
	goto r
s:
	if c == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[39]))
	t = base.B2i32(ay == 0)
	goto t
u:
	if t != 0 {
		R = t
		A = f
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	u = aA
	goto v
w:
	m.StepsLeft = b - 1
	aC = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		k = u
		l = c
		n = f
		o = d
		p = 2
		goto a
	}
	z = aC
	goto x
y:
	aF = 28480488
	N = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = N - z
	aG = 28480524
	aH = *(*int32)(unsafe.Add(a, _consts[41]))
	O = aH - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = O
	P = O
	Q = N
	goto z
B:
	aJ = *(*int32)(unsafe.Add(a, _consts[42]))
	v = aJ
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		k = v
		l = c
		n = A
		o = d
		p = 3
		goto a
	}
	goto E
G:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))))
	E = aO
	goto H
I:
	m.StepsLeft = b - 1
	Fn3595(m, B, C, D, E)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		k = B
		l = C
		n = D
		o = E
		p = 4
		goto a
	}
	goto b
J:
	m.G0 = j + 16
	goto K
}
func Fn3600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, am, an, ao, ap, aq, u, ar, as, at, au, c, L, p, B, av int32
	var aw, ax, ay, az, aA, aB, g, aC, aD, v, aE, N, O, aF, aG, d int32
	var aH, aI, aJ, w, C, aK, aL, P, aM, e, aN, aO, q, Q, aP, D int32
	var aQ, aR, n, aS, aT, aU, aV, aW, R, aX, aY, aZ, a0, a1, S, a2 int32
	var a3, o, E, a4, a5, a6, a7, a8, a9, ba, F, bb, bc, T, bd, r int32
	var U, V, be, W, bf, bg, bh, bi, bj, G, bk, X, bl, f, H, bm int32
	var bn, bo, bp, Y, bq, Z, I, br, aa, bs, bt, ab, ac, s, bu, ad int32
	var ae, af, ag, bv, bw, bx, by, bz, bA, ah, bB, bC, bD, bE, bF, bG int32
	var bH, x, bI, ai, bJ, bK, J, bL, y, bM, bN, z, bO, aj, bP, bQ int32
	var t, bR, bS, ak, al, bT, bU, h, i, j, k, l, bV, bW, bX, bY int32
	var bZ, b0, A, b1, b2, b3 int32
	_ = bP
	K = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	c = l0
	L = l1
	p = l2
	B = K
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	g = K
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	v = L
k:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(g == N) != 0 {
		goto l
	}
	d = v
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	w = p
	C = B
o:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	e = w
q:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto r
	}
	q = base.B2i32(e == 0)
s:
	if q != 0 {
		goto t
	}
	Q = 1
u:
	if Q != 0 {
		goto v
	}
	ak = c
	al = q
w:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 8) != 0 {
		goto x
	}
c:
	m.StepsLeft = b
	return
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ar
	L = au
	p = as
	B = at
	goto g
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = l
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	m.StepsLeft = b
	return
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto i
j:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	v = aD
	goto k
l:
	O = 1
	m.StepsLeft = b - 1
	aF = Fn3590(m, c, v, O)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == O {
		h = c
		i = v
		j = p
		k = B
		l = 0
		goto a
	}
	d = aF
	goto m
n:
	aI = base.B2i32(d == 0)
	if d == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = aJ
	C = aI
	goto o
p:
	m.StepsLeft = b - 1
	aL = Fn3590(m, c, w, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aM = m.G1
	if aM == P {
		h = c
		i = d
		j = w
		k = C
		l = P
		goto a
	}
	e = aL
	goto q
r:
	q = C
	goto s
t:
	Q = aN
	goto u
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	n = q
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
B:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	aV = m.G1
	if aV == 0 {
		t = c
		goto d
	}
E:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		t = c
		goto d
	}
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	x = c
J:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
	J = x
L:
	bL = m.G1
	if bL == 0 {
		t = J
		goto d
	}
	y = J
M:
	bM = m.G1
	if bM == 0 {
		goto N
	}
	z = y
O:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
Q:
	t = z
d:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 7) != 0 {
		goto R
	}
S:
	ak = t
	al = n
	goto w
y:
	D = 0
	m.StepsLeft = b - 1
	aQ = Fn3601(m, d, D, e, D, D)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = c
		i = d
		j = e
		k = q
		l = 2
		goto a
	}
	n = aQ
	goto z
A:
	switch n {
	case 0:
	default:
		y = c
		goto M
	case 3:
		goto E
	case 4:
		goto H
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn3591(m, c, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = c
		i = d
		j = e
		k = n
		l = 3
		goto a
	}
	goto D
F:
	R = 0
	aX = m.G1
	if aX == 2 {
		goto T
	}
	o = c
	E = R
U:
	a4 = m.G1
	if a4 == 2 {
		goto V
	}
	F = R
W:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto X
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	r = T
	U = base.B2i32(bd&144 == 0)
Y:
	if U != 0 {
		goto Z
	}
	V = 1
aa:
	if V != 0 {
		goto ab
	}
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
ae:
	G = r
af:
	bk = m.G1
	if bk == 0 {
		goto ag
	}
	f = o
	H = G
ah:
	bm = m.G1
	if bm == 0 {
		goto ai
	}
	I = H
aj:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(F == 1) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
b:
	bE = m.G1
	if bE == 1 {
		h = c
		i = d
		j = e
		k = n
		l = 4
		goto a
	}
	goto G
T:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = a2
	E = a3
	goto U
e:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	goto b
V:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	F = ba
	goto W
X:
	r = E
	U = E
	goto Y
Z:
	V = bb
	goto aa
ab:
	be = m.G1
	W = 0
	if base.B2i32(be == W)|base.B2i32(F == W) != 0 {
		goto an
	}
ao:
	bg = m.G1
	if bg == 0 {
		goto ap
	}
	goto ac
an:
	m.StepsLeft = b - 1
	Fn2316(m, r)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		ae = o
		af = r
		ag = 0
		goto e
	}
	goto ao
ap:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	G = bh
	goto af
ad:
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bj)
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 7
	X = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	f = X
	H = bl
	goto ah
ai:
	if H != 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if bn != 0 {
		goto b
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if 0 < bp {
		goto aq
	}
ar:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(Y)
	bq = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bq + 1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+288))
	if Z == Y {
		goto b
	}
	I = Z
	goto aj
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = 1
	goto ar
ak:
	m.StepsLeft = b - 1
	Fn2311(m, I, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bs = m.G1
	if bs == aa {
		ae = f
		af = I
		ag = aa
		goto e
	}
	goto al
am:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		goto b
	}
	s = ac
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	bu = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bu + 1
	ad = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if ad != 0 {
		s = ad
		goto as
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bH
	goto J
K:
	ai = 1
	m.StepsLeft = b - 1
	bJ = Fn2315(m, x, 25223173, -1, ai, -1)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == ai {
		h = x
		i = d
		j = e
		k = n
		l = 5
		goto a
	}
	J = bJ
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bN
	goto O
P:
	aj = 1
	m.StepsLeft = b - 1
	bP = Fn2315(m, z, 25313886, -1, aj, -1)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aj {
		h = z
		i = d
		j = e
		k = n
		l = 6
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2944(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = t
		i = d
		j = e
		k = n
		l = 7
		goto a
	}
	goto S
x:
	m.StepsLeft = b - 1
	Fn2944(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = ak
		i = d
		j = e
		k = al
		l = 8
		goto a
	}
	goto c
	goto c
}
func Fn3735(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, p, C, q, D, E, e, f, F, G, r, s, H, g, t, u int32
	var v, c, w, x, I, k, J, l, n, h, y, z, K, A, o, L int32
	var i, B, d int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch j - 39 {
	case 0:
		goto i
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		l = l0
		goto c
	case 4, 6:
		goto j
	case 39:
		goto d
	case 49:
		goto e
	default:
	}
	switch j - 110 {
	case 0:
		goto d
	default:
		l = l0
	case 10:
		goto e
	}
c:
	n = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = n + 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if 245 < uint32((y-58)&255) {
		n = h
		goto k
	}
	z = h - 1
	if y&255 != 46 {
		i = z
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((K-58)&255) < 246 {
		i = z
		goto f
	}
	A = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = A + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if 245 < uint32((L-58)&255) {
		A = o
		goto l
	}
	i = o
f:
	if l0 != i {
		goto m
	}
	B = 0
n:
	d = B
a:
	m.StepsLeft = a
	return d
g:
	m.StepsLeft = a
	return 0
j:
	l = l0 + 1
	goto c
i:
	c = l0 + 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if w != 39 {
		goto p
	}
	x = c + 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if I != 39 {
		d = x
		goto a
	}
	k = x
q:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	if J != 0 {
		c = k + 1
		goto o
	}
	d = 0
	goto a
e:
	s = 0
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if H != 39 {
		d = s
		goto a
	}
	g = s
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = l0 + g
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t+2))))
	if uint32((u-48)&255) < 10 {
		goto h
	}
	switch u&255 - 39 {
	case 0:
		goto s
	default:
		goto g
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto h
	}
d:
	p = l0 + 4
	if j&223 != 78 {
		goto t
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if C&223 != 85 {
		goto u
	}
	q = 108
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if D&223 != 76 {
		goto v
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	if E&223 == 76 {
		d = p
		goto a
	}
	e = l0 + 3
	f = q
b:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F)+uint32(_consts[21]))))
	if f == G {
		goto w
	}
	r = 0
x:
	m.StepsLeft = a
	return r
t:
	e = l0
	f = 110
	goto b
u:
	e = l0 + 1
	f = 117
	goto b
v:
	e = l0 + 2
	f = q
	goto b
w:
	r = p
	goto x
s:
	if (g+2)&1 != 0 {
		goto y
	}
	v = t + 3
z:
	m.StepsLeft = a
	return v
h:
	g = g + 1
	goto r
y:
	v = 0
	goto z
p:
	if w != 0 {
		k = c
		goto q
	}
	goto g
m:
	B = i
	goto n
}
func Fn3776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, x, f, k int32
	var S, T, U, aN, aO, aP, aQ, aR, aS, aT, l, aU, V, d, aV, h int32
	var I, n, W, aW, o, X, aX, Y, p, Z, J, aa, ab, ac, ad, aY int32
	var aZ, q, a0, a1, ae, a2, a3, K, af, a4, L, c, y, a5, ag, a6 int32
	var a7, a8, ah, z, i, a9, ba, A, bb, bc, B, bd, be, ai, bf, N int32
	var bg, bh, bi, bj, bk, aj, ak, al, bl, bm, C, bn, bo, am, bp, bq int32
	var br, bs, O, bt, bu, j, P, r, an, bv, s, ao, bw, ap, t, aq int32
	var Q, ar, as, at, au, bx, by, u, bz, bA, av, bB, D, E, F, bC int32
	var bD, bE, bF, bG, bH, g, bI, bJ, bK int32
	var bL, v, aw, bM, ax, ay, bN, bO, G, bP, bQ, R, az, bR, aA, aB int64
	var bS, bT, H int64
	_, _ = bh, bj
	w = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	x = l0
	f = l1
	k = l2
	S = w
	T = w
	U = w
	v = 0
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	l = w
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	L = S
	c = T
	y = U
l:
	a5 = m.G1
	ag = 0
	if base.B2i32(a5 == ag)|base.B2i32(l == ag) != 0 {
		goto m
	}
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	z = L
	i = y
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	A = z
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	B = A
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	N = B
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	ak = N
x:
	al = ak
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	C = al
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
C:
	am = C
D:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	R = v
F:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	O = f
H:
	bt = m.G1
	if bt == 0 {
		goto I
	}
a:
	m.StepsLeft = b
	return
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 32
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aH
	f = aM
	k = aI
	S = aJ
	T = aK
	U = aL
	v = bL
	goto h
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = F
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 32
	m.StepsLeft = b
	return
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto j
k:
	V = k<<5 + f
	d = V + 8
	aV = m.G0
	h = aV - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	J = Z & 255
	if 0 <= Z {
		goto K
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	ab = aa & 255
	if 0 <= aa {
		goto L
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	if 0 <= ac {
		goto M
	}
	ad = 1
	m.StepsLeft = b - 1
	aY = Fn3778(m, p+ad, h+8)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ & 2147483647
	q = (aY + ad) & 255
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	m.StepsLeft = b - 1
	a0 = Fn3778(m, q+p, V+32)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = h + 16
	if a3 == 0 {
		goto a
	}
	K = k + 1
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = base.B2i32(af <= K)
	if af <= K {
		goto a
	}
	L = a4
	c = d
	y = K
	goto l
N:
	aw = 2147483393
	bM = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	ax = bM + base.I64_extend_i32_s(o+1)
	if aw <= ax {
		goto O
	}
	ay = ax
P:
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(ay)
	m.StepsLeft = b - 1
	a2 = Fn3778(m, X, h+8)
	a = m.M
	b = m.StepsLeft
	bN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bN + bO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2 + n + o
	goto e
J:
	W = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if n < W {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto e
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	o = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = o + (aW + n)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aX != 0 {
		goto N
	}
	Y = o + 1
	if n-W+Y != 0 {
		o = Y
		goto S
	}
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	q = 2
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J<<7&16256 | ab
	q = 3
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab<<7&16256 | J<<14&2080768 | ac
	q = 4
	goto c
O:
	ay = aw
	goto P
m:
	m.StepsLeft = b - 1
	Fn3776(m, x, f, y)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		D = L
		E = y
		H = v
		F = 0
		goto b
	}
	goto n
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a8 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	z = base.B2i32(ah == 0)
	i = ah
	goto p
q:
	if z != 0 {
		am = z
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, _consts[39]))
	A = base.B2i32(ba == 0)
	goto r
s:
	if A != 0 {
		al = A
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	B = bc
	goto t
u:
	m.StepsLeft = b - 1
	be = m.T0[B].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bf = m.G1
	if bf == ai {
		D = B
		E = i
		H = v
		F = ai
		goto b
	}
	N = be
	goto v
w:
	bh = 28480488
	bi = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = bi - N
	bj = 28480524
	bk = *(*int32)(unsafe.Add(a, _consts[41]))
	aj = bk - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = aj
	ak = aj
	goto x
z:
	bm = *(*int32)(unsafe.Add(a, _consts[42]))
	C = bm
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		D = C
		E = i
		H = v
		F = 2
		goto b
	}
	goto C
E:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	bP = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	R = bP + (base.I64_extend_i32_s(k)<<31 + bQ<<37) + 68719476736
	goto F
G:
	m.StepsLeft = b - 1
	br = Fn3786(m, x, R)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		D = am
		E = i
		H = R
		F = 3
		goto b
	}
	O = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		goto a
	}
	bu = m.G0
	j = bu - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	Q = aq & 255
	if 0 <= aq {
		goto U
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	as = ar & 255
	if 0 <= ar {
		goto V
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	if 0 <= at {
		goto W
	}
	au = 1
	m.StepsLeft = b - 1
	bx = Fn3778(m, t+au, j+8)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by & 2147483647
	u = (bx + au) & 255
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	m.StepsLeft = b - 1
	bz = Fn3778(m, u+t, c+24)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = bz + bA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
f:
	m.G0 = j + 16
	goto a
X:
	az = 2147483393
	bR = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	aA = bR + base.I64_extend_i32_s(s+1)
	if az <= aA {
		goto Y
	}
	aB = aA
Z:
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(aB)
	m.StepsLeft = b - 1
	bB = Fn3778(m, ao, j+8)
	a = m.M
	b = m.StepsLeft
	bS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bT = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bS + bT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB + r + s
	goto f
T:
	an = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if r < an {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto f
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	s = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = s + (bv + r)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bw != 0 {
		goto X
	}
	ap = s + 1
	if r-an+ap != 0 {
		s = ap
		goto ac
	}
	goto ab
U:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	u = 2
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q<<7&16256 | as
	u = 3
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as<<7&16256 | Q<<14&2080768 | at
	u = 4
	goto d
Y:
	aB = az
	goto Z
}
func Fn3822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, at, au, av, aw, ax, g, ay, az, aA, aB, d, h, b, O, aC int32
	var aD, aE, aF, aG, aH, aI, i, aJ, aK, P, aL, Q, aM, aN, z, R int32
	var S, A, B, aO, T, aP, aQ, aR, q, U, V, C, D, aS, aT, W int32
	var E, aU, X, aV, aW, aX, r, aY, e, aZ, a0, a1, Y, Z, aa, F int32
	var ab, a2, ac, G, a3, a4, a5, s, ad, H, ae, af, ag, a6, a7, I int32
	var J, K, ah, ai, a8, j, a9, aj, ba, bb, k, l, bc, ak, bd, be int32
	var bf, t, bg, al, am, bh, an, L, bi, bj, bk, u, bl, ao, ap, bm int32
	var n, bn, aq, v, w, x, bo, bp, bq, br, bs, bt, o, bu, bv, bw int32
	var bx, f, p, ar, as, y int64
	N = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	h = l1
	b = l2
	O = N
	f = 0
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	i = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	R = h
	S = O
k:
	A = R
	B = S
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = m.G1
	T = 0
	if base.B2i32(aO == T)|base.B2i32(i == T) != 0 {
		goto m
	}
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	C = A
	D = B
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	E = C
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
	k = E
	l = D
v:
	bc = m.G1
	if l != 0 {
		goto w
	}
	ak = 1
x:
	if ak != 0 {
		goto y
	}
	am = l
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	L = am
	p = f
B:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	u = L
D:
	bl = m.G1
	if u != 0 {
		goto E
	}
	ao = 1
F:
	if ao == 0 {
		n = u
		as = p
		goto G
	}
	ap = u
	ar = p
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	n = ap
	as = ar
G:
	bn = m.G1
	if bn == 0 {
		goto J
	}
a:
	m.StepsLeft = c
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bx = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ay
	h = aB
	b = az
	O = aA
	f = bx
	goto g
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = x
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = aI
	goto i
j:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aK == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if P != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL - Q
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	if aN == Q {
		goto K
	}
	z = 1563
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	R = z
	S = P
	goto k
K:
	z = 1562
	goto L
m:
	m.StepsLeft = c - 1
	Fn3777(m, d, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		v = A
		w = B
		y = f
		x = 0
		goto b
	}
	goto n
o:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aR != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = base.B2i32(U == 4)
	if U == 4 {
		A = q
		B = V
		goto l
	}
	C = q
	D = V
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4
	aT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	W = aT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	E = W
	goto r
s:
	m.StepsLeft = c - 1
	Fn3800(m, d, b, 0)
	a = m.M
	c = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		v = E
		w = D
		y = f
		x = X
		goto b
	}
	goto t
u:
	aX = m.G0
	r = aX - 16
	m.G0 = r
	aY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aY == 0 {
		goto M
	}
N:
	m.G0 = r + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if aj <= 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[45]))
	k = aj
	l = bb
	goto v
M:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	if a0 == 1 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5 + e
	ad = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	H = ad & 255
	if 0 <= ad {
		goto P
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	af = ae & 255
	if 0 <= ae {
		goto Q
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	if 0 <= ag {
		goto R
	}
	m.StepsLeft = c - 1
	a6 = Fn3778(m, s, r+8)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	I = a6
	J = a7 & 2147483647
d:
	K = J
	ah = I + e
S:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(K) >> (uint(ai) % 32))
	a8 = K & ai
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(a8)
	j = ah
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(j)
	goto N
O:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if Y < aa {
		goto T
	}
	F = aa
U:
	if F <= e {
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+e))))
	if a2 != 0 {
		goto W
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ac)
	G = e + ac
	if F <= G {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+ab))))
	if a3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	j = e + 2
	goto c
T:
	F = Y
	goto U
V:
	j = e
	goto c
W:
	j = e
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	j = G
	goto c
P:
	K = H
	ah = e + 1
	goto S
Q:
	I = 2
	J = H<<7&16256 | af
	goto d
R:
	I = 3
	J = af<<7&16256 | H<<14&2080768 | ag
	goto d
w:
	ak = bc
	goto x
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
	t = l
Y:
	bg = m.G1
	if t != 0 {
		goto Z
	}
	al = 1
aa:
	if al == 0 {
		ap = t
		ar = f
		goto H
	}
	am = t
	goto z
X:
	m.StepsLeft = c - 1
	be = Fn2247(m)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		v = k
		w = l
		y = f
		x = 2
		goto b
	}
	t = be
	goto Y
Z:
	al = bg
	goto aa
A:
	an = k + 1
	L = an
	p = base.I64_extend_i32_u(an)<<2 + 8
	goto B
C:
	m.StepsLeft = c - 1
	bj = Fn2251(m, p)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		v = k
		w = L
		y = p
		x = 3
		goto b
	}
	u = bj
	goto D
E:
	ao = bl
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	m.StepsLeft = c
	return
J:
	aq = base.I32_wrap_i64(as)
	if aq != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	goto a
ab:
	base.MemoryFill(m, n, int32(0), aq)
	goto ac
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bo, bp, bq, br, bs, g, bt, bu, bv, bw, bx, by, u, d, h int32
	var ap, aq, ar, bz, bA, bB, bC, bD, bE, bF, v, bG, bH, as, at, bI int32
	var au, z, c, A, av, bJ, bK, aw, ax, ay, i, j, bL, B, bM, az int32
	var bN, aA, C, bO, bP, bQ, bR, bS, k, bT, bU, bV, bW, bX, bY, l int32
	var D, E, aB, aC, aD, bZ, b0, b1, b2, b3, b4, b5, aa, b6, b7, F int32
	var aE, aF, b8, b9, ca, G, w, ab, cb, aG, aH, cc, cd, e, ce, cf int32
	var aI, n, ac, H, ad, cg, aJ, aK, aL, aM, ch, aN, aO, aP, aQ, aR int32
	var ci, aS, cj, ck, aT, aU, aV, aW, aX, cl, cm, cn, co, cp, cq, o int32
	var cr, cs, ct, aY, cu, ae, cv, I, cw, aZ, x, cx, af, cy, cz, cA int32
	var cB, cC, p, cD, cE, cF, cG, cH, cI, ag, J, K, L, a0, a1, cJ int32
	var cK, cL, cM, cN, cO, cP, ah, cQ, cR, ai, a2, cS, cT, cU, N, O int32
	var aj, cV, a3, a4, cW, cX, f, cY, cZ, a5, P, Q, ak, c0, a6, a7 int32
	var a8, c1, a9, ba, bb, bc, c2, bd, c3, c4, be, bf, bg, bh, c5, c6 int32
	var c7, c8, c9, da, q, db, dc, dd, bi, bj, de, r, df, bk, bl, R int32
	var S, dg, dh, di, al, dj, am, an, ao, T, bm, dk, dl, dm, bn, y int32
	var dn, U, V, W, X, Y, Z, do, dp, dq, dr, ds, dt, s, du, dv int32
	var dw int32
	t = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	u = l0
	d = l1
	h = l2
	ap = t
	aq = t
	ar = t
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	v = t
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	z = ap
	c = aq
	A = ar
	av = t
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	i = h
	j = z
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	B = u
r:
	bM = m.G1
	if B != 0 {
		goto s
	}
	az = 1
t:
	if az != 0 {
		goto u
	}
	I = j
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	x = B
x:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(v == 1) != 0 {
		goto y
	}
	r = I
z:
	df = m.G1
	if df == 0 {
		goto A
	}
	R = d
	S = i
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(v == 2) != 0 {
		goto C
	}
	al = c
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	am = x
	an = R
	ao = S
	T = r
	bm = al
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(v == 3) != 0 {
		goto G
	}
	bn = T
H:
	y = bn
a:
	dn = m.G1
	if dn == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = bt
	d = by
	h = bu
	ap = bv
	aq = bw
	ar = bx
	goto j
b:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = Z
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = A
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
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
	v = bF
	goto l
m:
	bH = m.G0
	as = bH - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if at&8192 != 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	au = bI
K:
	z = 2
	c = au
	A = as
	av = base.B2i32(d|h < 0)
	goto n
J:
	au = int32(uint32(at)>>15) & 127
	goto K
o:
	if av != 0 {
		y = z
		goto a
	}
	if c < d {
		y = z
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[46]))
	aw = c - d
	if c < d+h {
		goto L
	}
	ax = h
M:
	if c < h {
		goto N
	}
	ay = ax
O:
	i = ay
	j = bK
	goto p
L:
	ax = aw
	goto M
N:
	ay = aw
	goto O
q:
	if i != 0 {
		am = u
		an = d
		ao = i
		T = j
		bm = c
		goto F
	}
	B = 0
	goto r
s:
	az = bM
	goto t
u:
	bN = m.G1
	aA = 0
	if base.B2i32(bN == aA)|base.B2i32(v == aA) != 0 {
		goto P
	}
	ae = j
Q:
	cv = m.G1
	if cv == 0 {
		y = ae
		goto a
	}
	I = ae
	goto v
P:
	C = 0
	bO = m.G1
	if bO == 2 {
		goto R
	}
	l = j
	D = 8199
	E = 24
	aB = C
	aC = C
	aD = C
S:
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	aa = C
U:
	b6 = m.G1
	if b6 == 0 {
		goto V
	}
	G = aB
	w = aC
	ab = aD
W:
	cb = m.G1
	aG = 0
	if base.B2i32(cb == aG)|base.B2i32(aa == aG) != 0 {
		goto X
	}
	e = E
Y:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if e&3 != 0 {
		ac = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&31 != 26 {
		ac = n
		goto c
	}
	if n&127002 == 53274 {
		ac = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -131078
	aK = n
	aL = aI
	aM = w
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	aN = aK
	aO = aL
	aP = aM
	aQ = base.B2i32(ch&64 == 0)
ab:
	if aQ != 0 {
		goto ac
	}
	aR = 1
ad:
	if aR != 0 {
		goto ae
	}
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = m.G1
	if cu == 1 {
		U = B
		V = d
		W = i
		X = j
		Y = c
		Z = 0
		goto b
	}
	ae = aY
	goto Q
R:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = bT
	D = bY
	E = bU
	aB = bV
	aC = bW
	aD = bX
	goto S
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	aY = 0
	goto e
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aa = b5
	goto U
V:
	b7 = m.G0
	F = b7 - 16
	m.G0 = F
	m.StepsLeft = b - 1
	aE = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aE
	aF = 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+aF)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+328)))
	G = F
	w = ca
	ab = F + aF
	goto W
X:
	aH = 1
	m.StepsLeft = b - 1
	cc = Fn5599(m, w, l, D, aH, E, ab)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aH {
		aT = l
		aU = D
		aV = E
		aW = w
		aX = 0
		goto f
	}
	e = cc
	goto Y
Z:
	aN = l
	aO = D
	aP = w
	aQ = l
	goto ab
c:
	H = int32(uint32(aI-12) >> 2)
	ad = 127
	cg = base.B2i32(uint32(H) < uint32(ad))
	if uint32(H) < uint32(ad) {
		goto ah
	}
	aJ = ad
ai:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aJ<<19 | 1610612736
	aK = ac
	aL = H
	aM = cg
	goto aa
ah:
	aJ = H
	goto ai
ac:
	aR = ce
	goto ad
ae:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(aa == 1) != 0 {
		goto aj
	}
ak:
	goto af
aj:
	m.StepsLeft = b - 1
	Fn5600(m, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		aT = aN
		aU = aO
		aV = e
		aW = aP
		aX = aS
		goto f
	}
	goto ak
ag:
	m.G0 = G + 16
	aY = e
	goto e
w:
	aZ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aZ
	x = aZ
	goto x
y:
	af = 0
	cy = m.G1
	if cy == 2 {
		goto al
	}
	ag = x
	J = I
	K = 7
	L = 24
	a0 = af
	a1 = af
am:
	cJ = m.G1
	if cJ == 2 {
		goto an
	}
	ah = af
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	N = ag
	O = a0
	aj = a1
aq:
	cV = m.G1
	a3 = 0
	if base.B2i32(cV == a3)|base.B2i32(ah == a3) != 0 {
		goto ar
	}
	f = N
as:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto at
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f&3 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P&31 != 26 {
		goto d
	}
	if P&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P & -131078
	a7 = P
	a8 = a5
au:
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	a9 = a7
	ba = a8
	bb = base.B2i32(c1&64 == 0)
av:
	if bb != 0 {
		goto aw
	}
	bc = 1
ax:
	if bc != 0 {
		goto ay
	}
az:
	c4 = m.G1
	if c4 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = 1
	de = m.G1
	if de == bj {
		U = x
		V = d
		W = i
		X = I
		Y = c
		Z = bj
		goto b
	}
	r = bi
	goto z
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = cD
	J = cI
	K = cE
	L = cF
	a0 = cG
	a1 = cH
	goto am
h:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bh
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aj
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	bi = 0
	goto g
an:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ah = cP
	goto ao
ap:
	cR = m.G0
	ai = cR - 16
	m.G0 = ai
	a2 = 12
	cS = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+a2)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+328)))
	N = cU
	O = ai
	aj = ai + a2
	goto aq
ar:
	a4 = 1
	m.StepsLeft = b - 1
	cW = Fn5599(m, N, J, K, a4, L, aj)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a4 {
		be = N
		bf = K
		bg = L
		bh = 0
		goto h
	}
	f = cW
	goto as
at:
	a9 = K
	ba = L
	bb = J
	goto av
d:
	Q = int32(uint32(a5-12) >> 2)
	ak = 127
	c0 = base.B2i32(uint32(Q) < uint32(ak))
	if uint32(Q) < uint32(ak) {
		goto aB
	}
	a6 = ak
aC:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a6<<19 | 1610612736
	a7 = c0
	a8 = Q
	goto au
aB:
	a6 = Q
	goto aC
aw:
	bc = cY
	goto ax
ay:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ah == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn5600(m, f)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c3 = m.G1
	if c3 == bd {
		be = f
		bf = a9
		bg = ba
		bh = bd
		goto h
	}
	goto aE
aA:
	m.G0 = O + 16
	bi = f
	goto g
A:
	bk = r + 20
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = r + 12
	*(*int64)(unsafe.Add(a, uint32(bl))) = 0
	R = bk
	S = bl
	goto B
C:
	m.StepsLeft = b - 1
	dh = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		U = x
		V = R
		W = S
		X = r
		Y = c
		Z = 2
		goto b
	}
	al = dh
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = al
	y = r
	goto a
G:
	m.StepsLeft = b - 1
	dl = Fn3996(m, am, T, an, ao)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		U = am
		V = an
		W = ao
		X = T
		Y = bm
		Z = 3
		goto b
	}
	bn = dl
	goto H
I:
	m.G0 = A + 16
	m.StepsLeft = b
	return y
}
func Fn4038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, aQ, l int32
	var y, P, Q, R, S, T, U, aR, aS, aT, aU, aV, aW, aX, z, aY int32
	var V, W, X, n, A, Y, Z, i, q, aZ, aa, ab, a0, a1, ac, ad int32
	var r, h, a2, ae, af, ag, B, C, a3, ah, D, a4, a5, a6, a7, a8 int32
	var j, a9, ba, bb, bc, bd, be, s, t, E, u, F, ai, bf, o, bg int32
	var bh, bi, bj, bk, bl, bm, G, bn, aj, H, bo, bp, c, bq, br, ak int32
	var p, bs, I, J, al, bt, K, am, bu, an, bv, bw, ao, ap, aq, ar int32
	var bx, by, bz, bA, bB, bC, k, bD, bE, bF, as, bG, at, au, d, bH int32
	var v, bI, L, av, bJ, bK, bL, aw, bM, w, bN, bO, ax, bP, N, bQ int32
	var ay, x, bR, O, bS, az, aA, bT, aB, aC, aD, bU, bV, bW, bX, bY int32
	var bZ, f, b0, b1, b2 int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	l = l0
	y = l1
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	z = g
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	W = R
	X = S
	n = T
	A = U
n:
	Y = P
	Z = Q
	i = W
	q = X
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	r = Y
	h = Z
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	C = r
s:
	a3 = m.G1
	ah = 0
	if base.B2i32(a3 == ah)|base.B2i32(z == ah) != 0 {
		goto t
	}
	at = h
u:
	au = C
	d = at
v:
	bH = m.G1
	if bH != 0 {
		goto w
	}
	v = base.B2i32(d == 2)
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	w = v
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(z == 1) != 0 {
		goto A
	}
	N = w
B:
	bQ = m.G1
	if N != 0 {
		goto C
	}
	ay = 1
D:
	if ay == 0 {
		aA = d
		goto E
	}
	x = N
a:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	O = d
b:
	bS = m.G1
	if bS != 0 {
		goto G
	}
	az = 2
H:
	aA = az
E:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = aJ
	y = aQ
	P = aK
	Q = aL
	R = aM
	S = aN
	T = aO
	U = aP
	goto j
c:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aD
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 32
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
	z = aX
	goto l
m:
	V = 0
	W = V
	X = V
	n = l + 12
	A = l + 20
	goto n
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa&8192 == 0 {
		goto J
	}
	if uint32(int32(uint32(aa)>>15)&127) <= uint32(i) {
		O = n
		goto b
	}
	ac = n
K:
	ad = *(*int32)(unsafe.Add(a, uint32(ac+q)))
	r = base.B2i32(ad == 0)
	h = ad
	goto q
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = a1
	goto K
J:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = base.B2i32(i < ab)
	if i < ab {
		goto L
	}
	O = a0
	goto b
r:
	if r != 0 {
		B = r
		goto d
	}
	ae = h & 3
	if ae != 0 {
		B = ae
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = base.B2i32(af&31 == 7)
	if af&31 == 7 {
		au = ag
		d = h
		goto v
	}
	B = ag
d:
	C = B
	goto s
t:
	D = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	s = h
	t = 7
	E = 25170098
	u = 3361
	F = D
	ai = D
N:
	bf = m.G1
	if bf != 0 {
		goto O
	}
	o = 2
P:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	G = D
R:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(G == aj) != 0 {
		goto S
	}
	c = F
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	K = t
	am = o
V:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(G == 1) != 0 {
		goto W
	}
X:
	bw = m.G1
	if bw == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = m.G1
	if bG == 1 {
		aB = C
		aC = h
		aD = 0
		goto c
	}
	at = as
	goto u
f:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ar
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ap
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	as = 0
	goto e
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	be = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = a9
	t = ba
	E = bb
	u = bc
	F = bd
	ai = be
	goto N
O:
	o = ai
	goto P
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	G = bm
	goto R
S:
	H = 0
	m.StepsLeft = b - 1
	bo = Fn11014(m, s, u, H, H)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		ao = t
		ap = o
		aq = F
		ar = H
		goto f
	}
	c = bo
	goto T
U:
	switch c - 2 {
	case 0, 8:
		al = o
		goto Z
	default:
	}
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	I = o
	J = br & 31
h:
	if J != t {
		goto aa
	}
	al = c
Z:
	as = al
	goto e
aa:
	m.StepsLeft = b - 1
	bt = Fn9956(m, u)
	a = m.M
	b = m.StepsLeft
	K = bt
	am = I
	goto V
g:
	ak = 1
	p = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(p) <= 5)&(int32(base.Ui32(int32(43))>>(uint(p)%32))&ak) == 0 {
		I = p
		J = c&ak | 20
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[49])))
	I = p
	J = bs
	goto h
W:
	m.StepsLeft = b - 1
	Fn5102(m, s, E, K, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bv = m.G1
	if bv == an {
		ao = K
		ap = am
		aq = c
		ar = an
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = au
	goto x
y:
	if v != 0 {
		x = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L&8192 == 0 {
		goto ab
	}
	bL = base.B2i32(L&4161536 == 0)
	if L&4161536 == 0 {
		x = bL
		goto a
	}
	aw = d + 12
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	w = bM
	goto z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bJ = base.B2i32(av <= 0)
	if av <= 0 {
		x = bJ
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aw = bK
	goto ac
A:
	m.StepsLeft = b - 1
	bO = Fn4031(m, w, y)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bP = m.G1
	if bP == ax {
		aB = w
		aC = d
		aD = ax
		goto c
	}
	N = bO
	goto B
C:
	ay = bQ
	goto D
F:
	Y = x
	Z = d
	i = i + 1
	q = q + 4
	goto o
G:
	az = O
	goto H
I:
	m.StepsLeft = b
	return aA
}
func Fn4119(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aS, aT, aU, aV, aW, g, aX, aY, aZ, a0, a1, a2, a3, c, K int32
	var L, af, N, O, P, a4, a5, a6, a7, a8, a9, ba, q, bb, bc, ag int32
	var Q, ah, bd, be, t, bf, ai, aj, e, ak, al, k, d, R, l, h int32
	var bg, am, bh, bi, an, bj, u, bk, ao, bl, bm, v, bn, ap, n, bo int32
	var bp, aq, ar, bq, S, br, bs, bt, bu, bv, T, bw, bx, by, r, as int32
	var at, bz, bA, bB, bC, bD, bE, bF, au, bG, av, bH, w, x, bI, aw int32
	var U, bJ, bK, i, bL, V, ax, bM, ay, az, bN, bO, bP, bQ, bR, bS int32
	var W, bT, bU, bV, aA, aB, bW, aC, y, bX, bY, bZ, X, b0, z, aD int32
	var aE, aF, aG, aH, aI, b1, b2, Y, aJ, b3, aK, b4, b5, A, b6, aL int32
	var Z, b7, s, b8, b9, ca, cb, cc, o, cd, ce, cf, cg, ch, ci, B int32
	var aa, ab, ac, ad, aM, cj, ck, cl, cm, cn, co, cp, aN, cq, cr, ae int32
	var cs, aO, ct, cu, aP, cv, cw, cx, cy, cz, cA, cB, p, cC, cD, cE int32
	var aQ, cF, aR, cG, C, D, E, F, G, H, I, J, cH, cI, cJ, cK int32
	var cL, cM, j, cN, cO, cP int32
	f = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	c = l0
	K = f
	L = f
	af = f
	N = f
	O = f
	P = f
f:
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	q = f
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	t = af
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	aj = K
	e = t
	ak = N
	al = O
	k = P
l:
	d = aj
	R = L
	l = ak
	h = al
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto n
	}
	u = R
o:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(q == ao) != 0 {
		goto p
	}
	v = u
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	n = v
b:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto s
	}
	aq = base.B2i32(0 <= d+1073741824)
t:
	if aq != 0 {
		goto u
	}
	ar = 1
v:
	if ar != 0 {
		goto w
	}
	y = l
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
	X = c
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	z = X
	aD = d
	aE = n
	aF = e
	aG = y
	aH = h
	aI = k
B:
	b1 = m.G1
	if b1 == 0 {
		goto C
	}
	Z = aD
D:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aR = z
F:
	cG = m.G1
	if cG == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aX
	K = a3
	L = a2
	af = aY
	N = aZ
	O = a0
	P = a1
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = J
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = I
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	m.StepsLeft = b
	return 0
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	q = ba
	goto h
i:
	bc = m.G0
	ag = 16
	Q = bc - ag
	m.G0 = Q
	m.StepsLeft = b - 1
	ah = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ah
	bd = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	be = Fn10781(m, bd)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + ag
	t = base.B2i32(base.B2i32(be != 0) == 0)
	goto j
k:
	if t != 0 {
		z = c
		aD = K
		aE = L
		aF = t
		aG = N
		aH = O
		aI = P
		goto B
	}
	ai = 0
	aj = ai
	e = c + 12
	ak = 1
	al = ai
	k = c + 20
	goto l
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&8192 == 0 {
		goto H
	}
	if uint32(int32(uint32(am)>>15)&127) <= uint32(d) {
		n = e
		goto b
	}
	an = e
I:
	bj = *(*int32)(unsafe.Add(a, uint32(an+h)))
	u = bj
	goto o
H:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh <= d {
		n = R
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bi
	goto I
p:
	m.StepsLeft = b - 1
	bl = Fn11033(m, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		C = c
		D = d
		E = u
		F = e
		G = l
		H = h
		I = k
		J = 0
		goto a
	}
	v = bl
	goto q
r:
	ap = base.B2i32(v&-3 == 0)
	if v&-3 == 0 {
		n = ap
		goto b
	}
	d = d + 1
	R = ap
	l = l + 2
	h = h + 4
	goto m
s:
	aq = e
	goto t
u:
	ar = bo
	goto v
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 1) != 0 {
		goto J
	}
	aC = l
K:
	y = aC
	goto x
J:
	S = 0
	br = m.G1
	if br == 2 {
		goto L
	}
	r = d
	as = S
	at = S
M:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	au = S
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	w = as
	x = at
Q:
	bI = m.G1
	aw = 0
	if base.B2i32(bI == aw)|base.B2i32(au == aw) != 0 {
		goto R
	}
	i = w
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = 1
	bW = m.G1
	if bW == aB {
		C = c
		D = d
		E = n
		F = e
		G = l
		H = h
		I = k
		J = aB
		goto a
	}
	aC = aA
	goto K
L:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	by = *(*int32)(unsafe.Add(a, uint32(T)+8))
	r = bw
	as = bx
	at = by
	goto M
U:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	aA = 0
	goto c
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	au = bF
	goto O
P:
	av = r >> 31
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	w = bH
	x = av ^ r - av
	goto Q
R:
	U = 1
	m.StepsLeft = b - 1
	bJ = Fn4174(m, w, U, U)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == U {
		goto U
	}
	i = bJ
	goto S
T:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V&16384 != 0 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = x
	ay = V
	az = 1
W:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = az
	if r < 0 {
		goto X
	}
Y:
	aA = i
	goto c
V:
	ax = V&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = ax
	az = x
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(i))) = ay & -8193
	goto Y
y:
	m.StepsLeft = b - 1
	bY = Fn4118(m, c, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		C = c
		D = d
		E = n
		F = e
		G = y
		H = h
		I = k
		J = 2
		goto a
	}
	X = bY
	goto z
A:
	m.StepsLeft = b
	return X
C:
	b2 = m.G0
	Y = b2 - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	aK = Fn10805(m, b3)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto Z
	}
	A = 0
aa:
	m.G0 = Y + 16
	if A&1 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	b6 = Fn9954(m, A)
	a = m.M
	b = m.StepsLeft
	aL = b6
ac:
	Z = aL
	goto D
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+32)))
	A = b5
	goto aa
ab:
	aL = A<<8 | 14
	goto ac
E:
	s = 0
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	B = z
	aa = Z
	ab = s
	ac = s
	ad = s
	aM = s
ae:
	cj = m.G1
	if cj == 2 {
		goto af
	}
	aN = s
ag:
	cq = m.G1
	if cq == 0 {
		goto ah
	}
	ae = aM
ai:
	cs = m.G1
	aO = 0
	if base.B2i32(cs == aO)|base.B2i32(aN == aO) != 0 {
		goto aj
	}
	aP = B
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = m.G1
	if cF == 1 {
		C = z
		D = Z
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = 3
		goto a
	}
	aR = aQ
	goto F
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+20))
	B = cd
	aa = ce
	ab = cf
	ac = cg
	ad = ch
	aM = ci
	goto ae
am:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ae
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	aQ = 0
	goto d
af:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aN = cp
	goto ag
ah:
	m.StepsLeft = b - 1
	cr = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	ae = cr
	goto ai
aj:
	m.StepsLeft = b - 1
	ct = Fn4870(m, B, aa, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto am
	}
	aP = ct
	goto ak
al:
	aQ = aP
	goto d
G:
	m.StepsLeft = b
	return aR
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ah, ai, aj, ak, al, am, an, t, ao, u, v, w, d, i, j int32
	var x, y, z, e, c, A, B, C, k, D, E, F, G, f, l, H int32
	var I, ap, J, n, aq, ar, as, at, au, K, av, aw, L, N, ax, ay int32
	var az, aA, aB, aC, aD, O, aE, aF, o, P, p, q, aG, Q, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, R, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, r, S, T, U, a0, V, a1, W, X, a2, Y, a3, Z, g int64
	var aa, a4, ab, ac, a5, ad, h, ae, a6, af, ag int64
	s = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	t = s
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
j:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(t == J) != 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return
l:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	t = an
	goto h
i:
	if l3 != 1 {
		goto c
	}
	if l5 != 1 {
		goto c
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY * aZ
	if l1 == 2 {
		goto b
	}
	u = l1<<2 - 8
	if u == 0 {
		goto b
	}
	base.MemoryFill(m, l0+8, int32(0), u)
	m.StepsLeft = b
	return
c:
	if l1 == 0 {
		goto d
	}
	v = l1 << 2
	if v == 0 {
		goto d
	}
	base.MemoryFill(m, l0, int32(0), v)
d:
	if l3 != 0 {
		goto m
	}
n:
	goto j
m:
	w = 1
	d = s
	i = l5<<2 + l0
	j = l0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = d << 2
	y = *(*int32)(unsafe.Add(a, uint32(x+l2)))
	if y == 0 {
		goto a
	}
	r = base.I64_extend_i32_u(y)
	z = 0
	S = 0
	switch l5 {
	case 0:
		goto a
	case 1:
		aa = S
		D = z
		goto p
	default:
	}
	T = S
	e = l4
	c = j
	A = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 0
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	V = a0*r + T
	if V != U {
		goto r
	}
	X = U
s:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(e+4))))
	Y = X + r*a2
	if Y == 0 {
		goto t
	}
	B = c + 4
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	Z = a3 + Y
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(Z)
	g = int64(uint64(Z) >> 32)
u:
	C = 8
	k = A + 2
	if l5&-2 != k {
		T = g
		e = e + C
		c = c + C
		A = k
		goto q
	}
	if l5&w == 0 {
		h = g
		goto e
	}
	aa = g
	D = k
p:
	E = D << 2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(E+l4))))
	ab = r*a4 + aa
	ac = 0
	if ab == ac {
		h = ac
		goto e
	}
	F = l0 + x + E
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	ad = ab + a5
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(ad)
	h = int64(uint64(ad) >> 32)
e:
	G = l1 - d
	if uint32(G) <= uint32(l5) {
		goto a
	}
	if h == 0 {
		goto a
	}
	ae = h
	f = i
	l = l5 + w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	af = a6 + ae
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(af)
	if uint32(G) <= uint32(l) {
		goto a
	}
	ag = int64(uint64(af) >> 32)
	if ag != 0 {
		ae = ag
		f = f + 4
		l = l + 1
		goto v
	}
a:
	H = 4
	I = d + 1
	if I != l3 {
		d = I
		i = i + H
		j = j + H
		goto o
	}
	goto n
r:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	W = a1 + V
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(W)
	X = int64(uint64(W) >> 32)
	goto s
t:
	g = 0
	goto u
k:
	n = 0
	aq = m.G1
	if aq == 2 {
		goto w
	}
	L = n
	N = n
x:
	ax = m.G1
	if ax == 2 {
		goto y
	}
	O = n
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	p = L
	q = N
B:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(O == Q) != 0 {
		goto C
	}
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
f:
	aS = m.G1
	if aS == 1 {
		goto l
	}
	goto b
w:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aw
	N = av
	goto x
F:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	goto f
y:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	O = aD
	goto z
A:
	aF = m.G0
	o = aF - 16
	m.G0 = o
	m.StepsLeft = b - 1
	P = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	p = P
	q = o
	goto B
C:
	m.StepsLeft = b - 1
	Fn10145(m, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto F
	}
	goto D
E:
	m.G0 = q + 16
	goto f
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, v, g int32
	var c, L, N, w, x, az, aA, aB, aC, aD, aE, aF, h, aG, aH, aI int32
	var E, s, aJ, aK, y, aL, aM, O, F, aN, aO, aP, aQ, aR, P, aS int32
	var aT, Q, R, aU, aV, aW, aX, aY, aZ, a0, S, a1, a2, T, a3, z int32
	var A, a4, a5, U, B, a6, V, a7, a8, W, G, a9, ba, bb, bc, bd int32
	var be, bf, X, bg, bh, bi, Y, bj, d, bk, bl, Z, H, I, J, bm int32
	var bn, aa, bo, ab, K, C, bp, ac, bq, ad, ae, br, e, t, j, k int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, D, bB, bC, bD, bE, bF, bG int32
	var bH, bI, af, ag, bJ, bK, ah, bL, bM, bN, bO, bP, bQ, ai, bR, bS int32
	var bT, bU, bV, aj, bW, u, bX, bY, bZ, b0, b1, ak, b2, b3, b4, al int32
	var am, b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, i, cc, cd int32
	var ce int32
	r = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	v = l0
	g = l1
	c = l2
	L = r
	N = r
	w = r
	x = r
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	h = r
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	E = L
	s = N
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	y = E
n:
	aL = m.G1
	if aL|y == 0 {
		K = s
		C = c + 16
		goto c
	}
	aM = m.G1
	O = 0
	if base.B2i32(aM == O)|base.B2i32(h == O) != 0 {
		goto o
	}
	d = y
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	J = s
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	ab = d
t:
	K = J
	C = ab
c:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	e = C
	t = K
	j = w
	k = x
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
x:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	u = t
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
D:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	ak = u
F:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
H:
	b4 = m.G1
	if b4 != 0 {
		goto I
	}
	al = 2
J:
	am = al
K:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = as
	g = ay
	c = at
	L = au
	N = av
	w = aw
	x = ax
	goto h
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 28
	m.StepsLeft = b
	return 0
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto j
k:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	E = 0
	s = base.B2i32(aI&15 != 11)
	goto l
m:
	if s != 0 {
		am = E
		goto K
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	y = base.B2i32(aK&64 == 0)
	goto n
o:
	F = 0
	aN = m.G1
	if aN == 2 {
		goto M
	}
	Q = F
	R = F
N:
	aU = m.G1
	if aU == 2 {
		goto O
	}
	S = F
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	z = Q
	A = R
R:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	B = z
T:
	a6 = m.G1
	V = 0
	if base.B2i32(a6 == V)|base.B2i32(S == V) != 0 {
		goto U
	}
	W = B
V:
	G = W
d:
	a9 = m.G1
	if a9 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G1
	if bj == 1 {
		l = y
		n = s
		o = w
		p = x
		q = 0
		goto a
	}
	d = Y
	goto p
M:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	aT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = aS
	R = aT
	goto N
X:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	Y = 0
	goto e
O:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	S = a0
	goto P
Q:
	a2 = m.G0
	T = a2 - 16
	m.G0 = T
	a3 = *(*int32)(unsafe.Add(a, _consts[50]))
	z = a3
	A = T
	goto R
S:
	if z == 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a5 == 0 {
		G = z
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = U
	B = U
	goto T
Y:
	G = 28490368
	goto d
U:
	m.StepsLeft = b - 1
	a7 = Fn11147(m, B)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto X
	}
	W = a7
	goto V
W:
	m.G0 = A + 16
	Y = G
	goto e
q:
	bl = base.B2i32(d == 0)
	if d == 0 {
		I = bl
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if Z != 0 {
		I = Z
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if H != 0 {
		I = H
		goto b
	}
	K = H
	C = c + 16
	goto c
b:
	J = I
	goto r
s:
	m.StepsLeft = b - 1
	bn = Fn4351(m, c, d)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bo = m.G1
	if bo == aa {
		l = d
		n = J
		o = w
		p = x
		q = aa
		goto a
	}
	ab = bn
	goto t
u:
	ac = 8
	bq = *(*int32)(unsafe.Add(a, uint32(g+ac)))
	ad = bq + ac
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	br = *(*int32)(unsafe.Add(a, uint32(C+16)))
	e = br
	t = ad
	j = ae
	k = base.B2i32(ae == 0)
	goto v
w:
	if k != 0 {
		ak = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto x
y:
	bu = m.G1
	if bu == 2 {
		goto Z
	}
	D = g
aa:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto ab
	}
	af = 0
ac:
	if base.B2i32(bB == 0)|base.B2i32(af == 0) != 0 {
		goto ad
	}
	ah = D
ae:
	bL = m.G1
	if bL == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		l = e
		n = t
		o = j
		p = k
		q = 2
		goto a
	}
	u = aj
	goto z
Z:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	D = bA
	goto aa
ag:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ag
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ai
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = D
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ai
	aj = 0
	goto f
ab:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	af = bI
	goto ac
ad:
	ag = 0
	m.StepsLeft = b - 1
	bJ = Fn10898(m, D, ag)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ag
	}
	ah = bJ
	goto ae
af:
	aj = ah
	goto f
A:
	m.StepsLeft = b - 1
	Fn10910(m, c, e, v, u)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = e
		n = u
		o = j
		p = k
		q = 3
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn10931(m, g, j)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = e
		n = u
		o = j
		p = k
		q = 4
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	Fn10910(m, c, e, v, g)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		l = e
		n = ak
		o = j
		p = k
		q = 5
		goto a
	}
	goto H
I:
	al = e
	goto J
L:
	m.StepsLeft = b
	return am
}
func Fn4592(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aB, aC, aD, aE, aF, y, aG, aH, aI, aJ, c, d, ad, j, aK int32
	var aL, aM, aN, aO, aP, aQ, g, aR, z, aS, aT, h, k, aU, L, aV int32
	var aW, aX, l, N, aY, ae, aZ, af, a0, a1, O, a2, e, a3, i, a4 int32
	var ag, A, a5, a6, a7, a8, a9, ba, P, bb, bc, bd, B, Q, C, be int32
	var bf, bg, bh, bi, bj, bk, R, bl, ah, bm, bn, bo, ai, bp, bq, aj int32
	var br, bs, bt, bu, bv, bw, S, bx, by, bz, ak, al, bA, am, bB, n int32
	var D, bC, T, bD, bE, bF, bG, bH, U, bI, bJ, bK, o, an, ao, bL int32
	var bM, bN, bO, bP, bQ, bR, ap, bS, aq, bT, E, F, bU, ar, V, bV int32
	var bW, f, bX, W, as, bY, at, au, bZ, b0, b1, b2, b3, b4, X, b5 int32
	var b6, b7, av, b8, G, b9, ca, cb, cc, cd, ce, Y, cf, cg, ch, H int32
	var Z, I, ci, cj, ck, cl, cm, cn, co, aa, cp, aw, cq, cr, cs, ax int32
	var ct, cu, ay, cv, cw, cx, cy, cz, cA, ab, cB, cC, cD, az, cE, aA int32
	var cF, p, q, r, s, cG, cH, ac, cI, cJ, cK, t, u, v, w, x int32
	var cL, cM, cN, cO, cP, cQ, J, cR, cS, cT int32
	_, _ = bo, cs
	K = 0
	aB = m.G1
	if aB == 2 {
		goto j
	}
	c = l0
	d = l1
	ad = K
	j = K
k:
	aK = m.G1
	if aK == 2 {
		goto l
	}
	g = K
m:
	aR = m.G1
	if aR != 0 {
		goto n
	}
	z = base.B2i32(c == 0)
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	l = z
	N = j
q:
	aY = m.G1
	if l != 0 {
		goto r
	}
	ae = 1
s:
	if ae != 0 {
		goto t
	}
	e = l
u:
	a3 = m.G1
	if a3 != 0 {
		goto v
	}
	i = base.B2i32(1073741823 < uint32(d))
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	A = d
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	am = c
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	n = am
	D = A
C:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	G = D
E:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aA = n
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	p = aA
	q = G
	r = e
	s = i
b:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	ac = p
J:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cK = m.G1
	if cK == 0 {
		goto M
	}
	m.StepsLeft = b
	return
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aG
	d = aJ
	ad = aH
	j = aI
	goto k
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = x
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = w
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	m.StepsLeft = b
	return
l:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto m
n:
	z = ad
	goto o
p:
	if z != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aT & 31
	if 20 < uint32(h) {
		p = c
		q = d
		r = h
		s = j
		goto b
	}
	k = int32(1) << (uint(h) % 32) & 1050720
	if k != 0 {
		L = k
		goto c
	}
	if h != 12 {
		p = c
		q = d
		r = h
		s = k
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aU&-2 == 27746912 {
		L = k
		goto c
	}
	p = c
	q = d
	r = h
	s = k
	goto b
c:
	if d <= 126 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW | 532676608
	aX = *(*int32)(unsafe.Add(a, _consts[52]))
	l = aX
	N = L
	goto q
d:
	if c&255 != 14 {
		p = c
		q = d
		r = z
		s = j
		goto b
	}
	L = j
	goto c
N:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV&-532676609 | d<<22
	m.StepsLeft = b
	return
r:
	ae = aY
	goto s
t:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(g == af) != 0 {
		goto O
	}
	O = l
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
R:
	e = O
	goto u
O:
	m.StepsLeft = b - 1
	a0 = Fn9946(m, 25251912, 8)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = c
		u = d
		v = l
		w = N
		x = 0
		goto a
	}
	O = a0
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[52])) = O
	goto R
v:
	i = N
	goto w
x:
	if i != 0 {
		n = c
		D = d
		goto C
	}
	ag = 1
	A = d<<(uint(ag)%32) | ag
	goto y
z:
	a6 = m.G1
	if a6 == 2 {
		goto S
	}
	B = c
	Q = e
	C = A
T:
	be = m.G1
	if be == 2 {
		goto U
	}
	R = 0
V:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(R == ah) != 0 {
		goto W
	}
X:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(R == 1) != 0 {
		goto Y
	}
Z:
	bq = m.G1
	if bq == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bA = m.G1
	if bA == al {
		t = c
		u = A
		v = e
		w = i
		x = al
		goto a
	}
	am = ak
	goto A
S:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	B = bb
	Q = bc
	C = bd
	goto T
f:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	ak = 0
	goto e
U:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	R = bk
	goto V
W:
	m.StepsLeft = b - 1
	Fn10658(m, B)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		aj = 0
		goto f
	}
	goto X
Y:
	m.StepsLeft = b - 1
	bo = Fn10662(m, B, Q, C)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bp = m.G1
	if bp == ai {
		aj = ai
		goto f
	}
	goto Z
aa:
	ak = C
	goto e
B:
	m.StepsLeft = b
	return
D:
	T = 0
	bD = m.G1
	if bD == 2 {
		goto ab
	}
	o = D
	an = T
	ao = T
ac:
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	ap = T
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	E = an
	F = ao
ag:
	bU = m.G1
	ar = 0
	if base.B2i32(bU == ar)|base.B2i32(ap == ar) != 0 {
		goto ah
	}
	f = E
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = m.G1
	if b8 == 1 {
		t = n
		u = D
		v = e
		w = i
		x = 2
		goto a
	}
	G = av
	goto E
ab:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(U)+8))
	o = bI
	an = bJ
	ao = bK
	goto ac
ak:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	av = 0
	goto g
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = bR
	goto ae
af:
	aq = o >> 31
	bT = *(*int32)(unsafe.Add(a, _consts[23]))
	E = bT
	F = aq ^ o - aq
	goto ag
ah:
	V = 1
	m.StepsLeft = b - 1
	bV = Fn4174(m, E, V, V)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == V {
		goto ak
	}
	f = bV
	goto ai
aj:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W&16384 != 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = F
	at = W
	au = 1
am:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = au
	if o < 0 {
		goto an
	}
ao:
	av = f
	goto g
al:
	as = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	at = as
	au = F
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(f))) = at & -8193
	goto ao
F:
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	H = n
	Z = e
	I = G
aq:
	ci = m.G1
	if ci == 2 {
		goto ar
	}
	aa = 0
as:
	cp = m.G1
	aw = 0
	if base.B2i32(cp == aw)|base.B2i32(aa == aw) != 0 {
		goto at
	}
au:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cE = m.G1
	if cE == 1 {
		t = n
		u = G
		v = e
		w = i
		x = 3
		goto a
	}
	aA = az
	goto G
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	H = cf
	Z = cg
	I = ch
	goto aq
i:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ay
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	az = 0
	goto h
ar:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aa = co
	goto as
at:
	m.StepsLeft = b - 1
	Fn10658(m, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ay = 0
		goto i
	}
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn10662(m, H, Z, I)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ct = m.G1
	if ct == ax {
		ay = ax
		goto i
	}
	goto aw
ax:
	az = I
	goto h
H:
	m.StepsLeft = b
	return
I:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cH
	goto J
K:
	m.StepsLeft = b - 1
	Fn5036(m, ac, 25186860, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		t = ac
		u = q
		v = r
		w = s
		x = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4628(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, as, at, au, av, aw, o, ax, ay, az, aA, b, U, V, j, aB int32
	var aC, aD, aE, aF, aG, aH, p, aI, aJ, W, f, e, aK, aL, q, X int32
	var aM, d, aN, r, aO, aP, aQ, Y, k, s, aR, Z, A, aS, aa, ab int32
	var aT, aU, ac, ad, aV, B, C, D, E, t, aW, ae, af, aX, aY, aZ int32
	var a0, a1, u, a2, a3, a4, a5, F, G, l, ag, a6, a7, a8, a9, ba int32
	var bb, bc, ah, bd, be, H, I, bf, ai, bg, bh, aj, bi, bj, bk, bl int32
	var bm, bn, bo, v, bp, bq, br, ak, bs, J, bt, g, h, i, bu, K int32
	var bv, bw, bx, by, bz, al, bA, bB, am, an, bC, bD, bE, bF, bG, bH int32
	var bI, ao, bJ, bK, L, bL, bM, N, O, bN, ap, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, aq, bW, bX, bY, ar, bZ, b0, w, x, y, b1, b2, P int32
	var b3, b4, b5, Q, R, S, T, b6, b7, b8, b9, ca, cb, z, cc, cd int32
	var ce int32
	n = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	b = l0
	U = n
	V = n
	j = n
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	p = n
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	f = U
	e = V
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	D = b
	E = f
	t = j
n:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(p == ae) != 0 {
		goto o
	}
	J = E
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	g = D
	h = J
	i = t
a:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	w = g
	x = h
	y = i
c:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	P = w
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = ax
	U = aA
	V = ay
	j = az
	goto h
d:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = T
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	m.StepsLeft = c
	return 0
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = aH
	goto j
k:
	aJ = m.G0
	W = aJ - 16
	m.G0 = W
	f = base.B2i32(b == 0)
	e = W
	goto l
m:
	if f != 0 {
		g = b
		h = f
		i = j
		goto a
	}
	if b&3 != 0 {
		g = b
		h = f
		i = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if aL&31 != 12 {
		g = b
		h = f
		i = j
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if q&-2 != 27746912 {
		g = b
		h = f
		i = q
		goto a
	}
	X = b + 20
	if q&1 == 0 {
		goto z
	}
	d = X
A:
	if d == 0 {
		w = b
		x = d
		y = q
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+68)))
	r = aN & 16777215
	aO = *(*int32)(unsafe.Add(a, _consts[54]))
	if aO <= r {
		w = b
		x = d
		y = r
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r<<4)+uint32(_consts[55])))
	if aP != d {
		w = b
		x = d
		y = r
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	k = b + 4
b:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s == 0 {
		goto B
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aR&8220 != 0 {
		goto C
	}
	aa = s
D:
	ab = aa
E:
	aT = *(*int32)(unsafe.Add(a, _consts[57]))
	if d == aT {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = aU
G:
	ad = *(*int32)(unsafe.Add(a, uint32(d+68)))
	aV = *(*int32)(unsafe.Add(a, uint32(ad&16777215<<4)+uint32(_consts[58])))
	if ad&16777216 != 0 {
		goto H
	}
	B = 25404065
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if aV != 0 {
		goto J
	}
	C = 25359103
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	D = C
	E = B
	t = aQ
	goto n
z:
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	d = aM
	goto A
e:
	switch b {
	case 0:
		k = 28506244
		goto b
	default:
	case 2:
		goto L
	case 6:
		goto M
	}
	if b&1 != 0 {
		goto N
	}
	Y = 28507740
O:
	k = Y
	goto b
M:
	k = 28506240
	goto b
L:
	k = 28506236
	goto b
N:
	Y = 28506172
	goto O
B:
	ab = 0
	goto E
C:
	Z = s
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aS&8220 != 0 {
		Z = A
		goto P
	}
	aa = A
	goto D
F:
	ac = 25360698
	goto G
H:
	B = 25348973
	goto I
J:
	C = 25404065
	goto K
o:
	af = 0
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	F = t
	G = 25331032
	l = e
	ag = af
R:
	a6 = m.G1
	if a6 == 2 {
		goto S
	}
	ah = af
T:
	bd = m.G1
	if bd == 0 {
		goto U
	}
	I = ag
V:
	bf = m.G1
	ai = 0
	if base.B2i32(bf == ai)|base.B2i32(ah == ai) != 0 {
		goto W
	}
	aj = l
X:
	bi = m.G1
	if bi == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G1
	if bs == 1 {
		Q = D
		R = E
		S = t
		T = 0
		goto d
	}
	J = ak
	goto p
Q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = a2
	G = a3
	l = a4
	ag = a5
	goto R
Z:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ak = 0
	goto f
S:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto T
U:
	be = m.G0
	H = be - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	I = H
	goto V
W:
	m.StepsLeft = c - 1
	bg = Fn9356(m, F, G, l)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto Z
	}
	aj = bg
	goto X
Y:
	m.G0 = I + 16
	ak = aj
	goto f
q:
	m.G0 = e + 16
	m.StepsLeft = c
	return J
r:
	K = 0
	bv = m.G1
	if bv == 2 {
		goto aa
	}
	am = K
	an = K
ab:
	bC = m.G1
	if bC == 2 {
		goto ac
	}
	ao = K
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	N = am
	O = an
af:
	bN = m.G1
	ap = 0
	if base.B2i32(bN == ap)|base.B2i32(ao == ap) != 0 {
		goto ag
	}
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
aj:
	ar = 1
	bZ = m.G1
	if bZ == ar {
		Q = g
		R = h
		S = i
		T = ar
		goto d
	}
	goto s
aa:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = bB
	an = bA
	goto ab
ak:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = O
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto aj
ac:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ao = bI
	goto ad
ae:
	bK = m.G0
	L = bK - 16
	m.G0 = L
	bL = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = c - 1
	bM = Fn7579(m, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	N = bL
	O = L
	goto af
ag:
	m.StepsLeft = c - 1
	Fn5036(m, N, 25356571, O)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ak
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b2 = *(*int32)(unsafe.Add(a, _consts[53]))
	P = b2
	goto v
w:
	m.StepsLeft = c - 1
	Fn5036(m, P, 25251921, 0)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		Q = P
		R = x
		S = y
		T = 2
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, s, A, o int32
	var Y, Z, K, aQ, aR, aS, aT, aU, aV, aW, d, aX, aY, aa, ab, aZ int32
	var ac, ad, ae, af, a0, L, a1, N, e, a2, a3, B, a4, ag, p, a5 int32
	var a6, a7, a8, a9, t, ba, bb, bc, bd, be, q, ah, ai, aj, ak, bf int32
	var bg, bh, bi, bj, bk, bl, al, bm, bn, O, C, bo, bp, am, an, P int32
	var Q, u, R, ao, bq, D, br, bs, ap, aq, E, F, bt, ar, bu, as int32
	var bv, bw, at, bx, by, bz, S, au, bA, bB, av, v, bC, bD, bE, bF int32
	var bG, bH, bI, w, bJ, bK, bL, aw, bM, G, bN, bO, f, bP, bQ, ax int32
	var bR, c, bS, T, bT, ay, bU, g, x, bV, bW, bX, bY, bZ, az, b0 int32
	var y, b1, b2, aA, b3, b4, b5, b6, b7, H, b8, b9, ca, cb, U, V int32
	var I, aB, cc, cd, ce, cf, cg, ch, ci, aC, cj, ck, W, X, cl, aD int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, J, cv, cw, cx, cy, cz, aE int32
	var cA, cB, cC, cD, cE, h, i, j, k, l, cF, cG, cH, cI, cJ, cK int32
	var r, cL, cM, cN int32
	_, _ = cm, cA
	z = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	s = l0
	A = l1
	o = l2
	Y = z
	Z = z
	K = z
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	d = z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = Y
	e = Z
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	B = N
o:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(d == ag) != 0 {
		goto p
	}
	G = B
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	f = K
s:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	c = o
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	g = s
	x = G
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	az = x
A:
	b0 = m.G1
	if b0 != 0 {
		goto B
	}
	y = base.B2i32(A == 0)
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
d:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
c:
	cE = m.G1
	if cE == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s = aK
	A = aP
	o = aL
	Y = aM
	Z = aN
	K = aO
	goto i
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = l
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	m.StepsLeft = b
	return
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = aW
	goto k
l:
	aY = m.G0
	aa = 16
	ab = aY - aa
	m.G0 = ab
	aZ = m.G0
	ac = *(*int32)(unsafe.Add(a, _consts[59]))
	if ac != 0 {
		L = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(aZ-aa)+12)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if af == ae {
		L = ae
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	L = a0
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(L+312)))
	N = base.B2i32(a1 == 2)
	e = ab
	goto m
n:
	if N != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a3&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	B = e + 12
	goto o
p:
	p = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	q = B
	ah = p
	ai = p
	aj = p
	ak = p
M:
	bf = m.G1
	if bf == 2 {
		goto N
	}
	al = p
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	P = ah
	Q = ai
	u = aj
	R = ak
	ao = p
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	E = P
	F = Q
S:
	bt = m.G1
	if F != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
W:
	by = m.G1
	if by == 0 {
		goto X
	}
	av = u
Y:
	v = av
b:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		h = s
		i = o
		j = B
		k = K
		l = 0
		goto a
	}
	G = aw
	goto q
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	q = ba
	ah = be
	ai = bd
	aj = bb
	ak = bc
	goto M
aa:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = R
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	aw = 0
	goto f
N:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	al = bl
	goto O
P:
	bn = m.G0
	O = bn - 16
	m.G0 = O
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = C
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	bp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	am = bo + bp<<2
	an = *(*int32)(unsafe.Add(a, uint32(C+8)))
	P = an
	Q = am
	u = 0
	R = O
	ao = base.B2i32(uint32(am) <= uint32(an))
	goto Q
R:
	if ao == 0 {
		goto ab
	}
ac:
	if q == 0 {
		v = u
		goto b
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	v = aq
	goto b
ad:
	E = D
	F = base.B2i32(q == 0)
	goto S
ab:
	D = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs&128 == 0 {
		goto ad
	}
	ap = D + 28
	if uint32(ap) < uint32(Q) {
		D = ap
		goto ae
	}
	goto ac
T:
	ar = bt
	goto U
V:
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(al == as) != 0 {
		goto af
	}
	at = F
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
ai:
	goto W
af:
	m.StepsLeft = b - 1
	bv = Fn11376(m, E)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto aa
	}
	at = bv
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	goto ai
X:
	bz = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	S = Fn7109(m, bz)
	a = m.M
	b = m.StepsLeft
	if S == 2 {
		v = u
		goto b
	}
	au = S + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if bA&32 == 0 {
		v = au
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bB
	goto Y
Z:
	m.G0 = R + 16
	aw = v
	goto f
r:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = bO
	goto s
t:
	m.StepsLeft = b - 1
	bQ = Fn5044(m, 0, G, f, s, o)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bR = m.G1
	if bR == ax {
		h = s
		i = o
		j = G
		k = f
		l = ax
		goto a
	}
	c = bQ
	goto u
v:
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	if T&1 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bT = Fn9954(m, T)
	a = m.M
	b = m.StepsLeft
	ay = bT
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = ay
	x = bU - 1
	goto w
aj:
	ay = T<<8 | 14
	goto ak
x:
	m.StepsLeft = b - 1
	Fn9514(m, c, x)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = g
		i = c
		j = x
		k = f
		l = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	bY = Fn9518(m, c, 25288384, 14)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		h = g
		i = c
		j = x
		k = f
		l = 3
		goto a
	}
	az = bY
	goto A
B:
	y = az
	goto C
D:
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	goto E
F:
	aA = 0
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	U = c
	V = 25293206
	I = e
	aB = aA
am:
	cc = m.G1
	if cc == 2 {
		goto an
	}
	aC = aA
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	X = aB
aq:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(aC == aD) != 0 {
		goto ar
	}
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		h = g
		i = c
		j = y
		k = f
		l = 4
		goto a
	}
	goto d
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	U = b8
	V = b9
	I = ca
	aB = cb
	goto am
au:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = U
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	goto g
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aC = ci
	goto ao
ap:
	ck = m.G0
	W = ck - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = I
	X = W
	goto aq
ar:
	m.StepsLeft = b - 1
	cm = Fn9357(m, U, V, I)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto au
	}
	goto as
at:
	m.G0 = X + 16
	goto g
G:
	aE = 1
	m.StepsLeft = b - 1
	cA = Fn9518(m, c, 25404062, aE)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aE {
		h = g
		i = c
		j = y
		k = f
		l = 5
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5049(m, c, g)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = g
		i = c
		j = y
		k = f
		l = 6
		goto a
	}
	goto c
J:
	m.G0 = e + 16
	goto K
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD, bE, bF, c, d int32
	var W, az, aA, X, Y, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, aB int32
	var E, f, bP, Z, aC, bQ, aD, aa, aE, bR, bS, F, q, ab, bT, aF int32
	var ac, bU, bV, bW, bX, bY, aG, bZ, b0, l, aH, b1, b2, b3, b4, b5 int32
	var b6, b7, ad, b8, aI, G, aJ, b9, H, ca, aK, cb, cc, ae, cd, r int32
	var aL, ce, cf, af, cg, ch, aM, ci, aN, cj, aO, aP, aQ, ck, cl, cm int32
	var cn, co, cp, aR, cq, cr, cs, ag, ct, ah, cu, aS, aT, aU, cv, I int32
	var aV, aW, aX, aY, aZ, g, ai, h, cw, cx, J, n, cy, aj, cz, cA int32
	var a0, cB, a1, a2, cC, a3, a4, s, t, cD, cE, cF, cG, cH, cI, a5 int32
	var cJ, cK, K, ak, cL, cM, cN, cO, cP, cQ, cR, cS, a6, a7, cT, cU int32
	var a8, cV, cW, cX, cY, cZ, c0, c1, a9, c2, c3, c4, ba, c5, bb, c6 int32
	var c7, L, c8, al, c9, da, db, dc, dd, u, de, df, dg, dh, di, o int32
	var i, N, bc, bd, dj, dk, dl, dm, dn, do, dp, v, dq, dr, am, an int32
	var ds, dt, w, ao, du, be, dv, dw, bf, dx, O, dy, dz, P, dA, dB int32
	var bg, dC, bh, bi, bj, dD, ap, dE, dF, dG, dH, dI, Q, R, dJ, dK int32
	var dL, aq, dM, dN, dO, dP, S, T, U, dQ, dR, dS, dT, dU, dV, x int32
	var dW, dX, dY, bk, dZ, ar, d0, as, bl, bm, bn, bo, d1, bp, d2, d3 int32
	var d4, d5, d6, at, d7, d8, d9, V, au, av, ea, eb, ec, ed, ee, ef int32
	var eg, aw, eh, bq, ei, ej, ax, ek, br, el, em, bs, bt, en, eo, ep int32
	var eq, er, es, ay, et, eu, ev, ew, ex, y, z, A, B, C, D, ey int32
	var ez, eA, eB, eC, eD, j, eE, eF, eG int32
	_ = dN
	p = 0
	bu = m.G1
	if bu == 2 {
		goto j
	}
	c = l0
	d = l1
	W = l2
	az = p
	aA = p
	X = p
	Y = p
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	k = p
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	E = az
	f = aA
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	F = E
	q = X
	ab = Y
q:
	bT = m.G1
	aF = 0
	if base.B2i32(bT == aF)|base.B2i32(k == aF) != 0 {
		goto r
	}
	ah = ab
s:
	cu = m.G1
	if cu == 0 {
		g = F
		ai = q
		h = ah
		goto e
	}
	aS = F
	aT = q
	aU = ah
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	aX = aS
	aY = aT
	aZ = aU
v:
	g = aX
	ai = aY
	h = aZ
e:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	J = c
	n = ai
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	a0 = J
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	s = a0
	t = g
B:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	bb = d
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	L = bb
F:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	ar = t
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	as = s
	bl = L
	bm = ar
	bn = n
	bo = h
J:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bz
	d = bF
	W = bA
	az = bB
	aA = bC
	X = bD
	Y = bE
	goto k
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = D
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 28
	m.StepsLeft = b
	return 0
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto m
n:
	bO = m.G0
	aB = bO - 16
	m.G0 = aB
	E = base.B2i32(c <= 0)
	f = aB
	goto o
p:
	if E != 0 {
		aS = E
		aT = X
		aU = Y
		goto t
	}
	Z = 2
	aC = *(*int32)(unsafe.Add(a, uint32(c<<(uint(Z)%32)+d-4)))
	bQ = m.G0
	aD = 16
	aa = bQ - aD
	m.G0 = aa
	m.StepsLeft = b - 1
	aE = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aE
	bR = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bS = Fn10780(m, bR)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aD
	if bS != 0 {
		F = c - 1
		q = aC
		ab = Z
		goto q
	}
	g = c
	ai = aC
	h = Z
	goto e
r:
	ac = 0
	bU = m.G1
	if bU == 2 {
		goto N
	}
	l = q
	aH = ac
O:
	b1 = m.G1
	if b1 == 2 {
		goto P
	}
	ad = ac
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	G = aH
	aJ = ac
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	H = G
U:
	ca = m.G1
	aK = 0
	if base.B2i32(ca == aK)|base.B2i32(ad == aK) != 0 {
		goto V
	}
	ae = l
W:
	cd = m.G1
	if cd == 0 {
		goto X
	}
	r = ae
	aL = H
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	af = aL
aa:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(ad == 1) != 0 {
		goto ab
	}
	aN = r
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ct = m.G1
	if ct == 1 {
		y = c
		z = d
		A = F
		B = q
		C = ab
		D = 0
		goto a
	}
	ah = ag
	goto s
N:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	l = bZ
	aH = b0
	goto O
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aQ
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	ag = 0
	goto c
P:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ad = b7
	goto Q
R:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	G = aI
	aJ = aI & 32768
	goto S
T:
	if aJ != 0 {
		r = l
		aL = G
		goto Y
	}
	H = int32(uint32(G)>>16) & 15
	goto U
V:
	m.StepsLeft = b - 1
	cb = Fn5956(m, l, H)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aO = l
		aP = H
		aQ = 0
		goto f
	}
	ae = cb
	goto W
X:
	ag = ae
	goto c
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(r+28)))
	af = cf
	goto aa
ab:
	m.StepsLeft = b - 1
	ch = Fn5956(m, r, af)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		aO = r
		aP = af
		aQ = aM
		goto f
	}
	aN = ch
	goto ac
ad:
	ag = aN
	goto c
u:
	I = 0
	aV = 2
	aW = base.B2i32(c < I)
	if c < I {
		as = c
		bl = d
		bm = I
		bn = aW
		bo = aV
		goto J
	}
	aX = I
	aY = aW
	aZ = aV
	goto v
w:
	cx = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cx
	J = f + 12
	n = f + 8
	goto x
y:
	aj = 1
	m.StepsLeft = b - 1
	cz = Fn4452(m, h, J, 0, aj, n)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aj {
		y = J
		z = d
		A = g
		B = n
		C = h
		D = aj
		goto a
	}
	a0 = cz
	goto z
A:
	a1 = 2
	if uint32(a1) <= uint32(g) {
		goto ae
	}
	a3 = g
	a4 = a1
af:
	s = a4
	t = a3
	goto B
ae:
	a2 = g - 1
	cC = *(*int32)(unsafe.Add(a, uint32(d+a2<<2)))
	a3 = a2
	a4 = cC
	goto af
C:
	cE = m.G1
	if cE == 2 {
		goto ag
	}
	K = t
	ak = d
ah:
	cL = m.G1
	cM = m.G1
	if cM == 2 {
		goto ai
	}
	a6 = 0
aj:
	if base.B2i32(cL == 0)|base.B2i32(a6 == 0) != 0 {
		goto ak
	}
	a8 = K
al:
	cV = m.G1
	if cV == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c5 = m.G1
	if c5 == 1 {
		y = s
		z = d
		A = t
		B = n
		C = h
		D = 2
		goto a
	}
	bb = ba
	goto D
ag:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	cK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	K = cJ
	ak = cK
	goto ah
an:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a7
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = K
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ak
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	ba = 0
	goto g
ai:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a6 = cS
	goto aj
ak:
	a7 = 0
	m.StepsLeft = b - 1
	cT = Fn10936(m, K, ak, a7)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto an
	}
	a8 = cT
	goto al
am:
	ba = a8
	goto g
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = c7
	goto F
G:
	al = 0
	c9 = m.G1
	if c9 == 2 {
		goto ao
	}
	o = W
	i = L
	N = s
	bc = al
	bd = al
ap:
	dj = m.G1
	if dj == 2 {
		goto aq
	}
	v = al
ar:
	dq = m.G1
	if dq == 0 {
		goto as
	}
	w = bc
	ao = bd
at:
	du = m.G1
	be = 0
	if base.B2i32(du == be)|base.B2i32(v == be) != 0 {
		goto au
	}
	bf = N
av:
	dx = m.G1
	if dx != 0 {
		goto aw
	}
	O = base.B2i32(i == 10)
ax:
	dy = m.G1
	if dy == 0 {
		goto ay
	}
	P = O
az:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(v == 1) != 0 {
		goto aA
	}
	bh = i
aB:
	bi = bh
	bj = P
aC:
	dD = m.G1
	if dD != 0 {
		goto aD
	}
	ap = base.B2i32(w == 0)
aE:
	dE = m.G1
	if dE == 0 {
		goto aF
	}
	Q = ap
	R = bj
aG:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(v == 2) != 0 {
		goto aH
	}
	aq = R
aI:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(v == 3) != 0 {
		goto aJ
	}
d:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		y = s
		z = L
		A = t
		B = n
		C = h
		D = 3
		goto a
	}
	ar = bk
	goto H
ao:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 20
	dd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	df = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+16))
	di = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = de
	i = di
	N = df
	bc = dg
	bd = dh
	goto ap
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = U
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ao
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	bk = 0
	goto h
aq:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	v = dp
	goto ar
as:
	dr = m.G0
	am = dr - 16
	m.G0 = am
	m.StepsLeft = b - 1
	an = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	ds = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	dt = Fn10927(m, an, ds+28)
	a = m.M
	b = m.StepsLeft
	w = dt
	ao = am
	goto at
au:
	m.StepsLeft = b - 1
	dv = Fn10661(m, o, 3761, N)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		S = i
		T = N
		U = 0
		goto b
	}
	bf = dv
	goto av
aw:
	O = bf
	goto ax
ay:
	if O != 0 {
		bi = i
		bj = O
		goto aC
	}
	dz = *(*int32)(unsafe.Add(a, _consts[63]))
	P = dz
	goto az
aA:
	m.StepsLeft = b - 1
	dB = Fn10661(m, o, P, i)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dC = m.G1
	if dC == bg {
		S = i
		T = P
		U = bg
		goto b
	}
	bh = dB
	goto aB
aD:
	ap = bi
	goto aE
aF:
	if ap != 0 {
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG&2147418113 == 2040070145 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w+8)))
	dI = *(*int32)(unsafe.Add(a, _consts[64]))
	Q = dI
	R = dH
	goto aG
aH:
	m.StepsLeft = b - 1
	dK = Fn7120(m, R)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		S = Q
		T = R
		U = 2
		goto b
	}
	aq = dK
	goto aI
aJ:
	m.StepsLeft = b - 1
	dN = Fn10661(m, o, Q, aq)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		S = Q
		T = aq
		U = 3
		goto b
	}
	goto d
aK:
	m.G0 = ao + 16
	bk = o
	goto h
I:
	m.G0 = f + 16
	m.StepsLeft = b
	return ar
K:
	bp = 0
	d2 = m.G1
	if d2 == 2 {
		goto aL
	}
	V = as
	au = bp
	av = -1
aM:
	ea = m.G1
	if ea == 2 {
		goto aN
	}
	aw = bp
aO:
	eh = m.G1
	bq = 0
	if base.B2i32(eh == bq)|base.B2i32(aw == bq) != 0 {
		goto aP
	}
	ax = V
aQ:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	em = m.G1
	if em == 0 {
		goto aT
	}
aU:
	ew = m.G1
	if ew == 1 {
		y = as
		z = bl
		A = bm
		B = bn
		C = bo
		D = 4
		goto a
	}
	goto L
aL:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	V = d7
	au = d8
	av = d9
	goto aM
i:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bt
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = av
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	goto aU
aN:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aw = eg
	goto aO
aP:
	m.StepsLeft = b - 1
	ei = Fn10800(m, V, au, av)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bs = V
		bt = 0
		goto i
	}
	ax = ei
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5210(m, ax)
	a = m.M
	b = m.StepsLeft
	br = 1
	el = m.G1
	if el == br {
		bs = ax
		bt = br
		goto i
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, br, bs, bt, bu, bv, q, bw, bx, by, bz, bA, d, g, aO, aP int32
	var r, bB, bC, bD, bE, bF, bG, bH, k, bI, bJ, ap, bK, s, l, bL int32
	var aQ, bM, aR, bN, bO, aq, bP, j, bQ, bR, bS, ar, aS, aT, S, bT int32
	var aU, t, bU, T, bV, aV, bW, bX, bY, bZ, b0, as, b1, b2, b3, u int32
	var at, aW, b4, b5, b6, b7, b8, b9, ca, aX, cb, v, cc, aY, aZ, cd int32
	var ce, U, cf, a0, cg, ch, V, ci, cj, ck, cl, cm, cn, au, co, cp int32
	var cq, av, a1, cr, aw, cs, ct, w, n, cu, a2, cv, ax, cw, cx, cy int32
	var cz, cA, W, cB, cC, cD, cE, h, e, ay, az, cF, cG, cH, cI, cJ int32
	var cK, cL, o, cM, a3, cN, cO, i, cP, cQ, a4, a5, cR, cS, a6, cT int32
	var cU, cV, cW, a7, cX, x, cY, cZ, c0, aA, c1, c2, c3, a8, c4, y int32
	var z, A, B, c5, c6, c7, c8, c9, da, X, db, dc, dd, aB, de, a9 int32
	var df, aC, dg, Y, dh, di, dj, dk, dl, Z, dm, dn, do, dp, c, C int32
	var ba, D, dq, dr, ds, dt, du, dv, dw, E, dx, p, dy, dz, bb, bc int32
	var aD, aa, ab, dA, ac, aE, aF, dB, bd, dC, dD, be, dE, bf, dF, aG int32
	var bg, dG, F, G, H, dH, bh, dI, dJ, bi, dK, f, dL, dM, dN, dO int32
	var bj, dP, bk, bl, ad, I, dQ, J, ae, af, ag, dR, dS, dT, ah, ai int32
	var aj, ak, al, dU, dV, dW, dX, dY, dZ, am, d0, d1, d2, bm, d3, aH int32
	var d4, aI, bn, bo, d5, aJ, d6, d7, d8, d9, ea, eb, an, ec, ed, ee int32
	var ef, aK, aL, aM, aN, eg, eh, ei, ej, ek, el, em, en, bp, bq, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ao, ex, ey, ez, eA, eB, K, L int32
	var N, O, P, eC, eD, eE, eF, eG, eH, Q, eI, eJ, eK int32
	_, _ = cS, eo
	R = 0
	br = m.G1
	if br == 2 {
		goto o
	}
	d = l0
	g = l1
	aO = R
	aP = R
	r = R
p:
	bB = m.G1
	if bB == 2 {
		goto q
	}
	k = R
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	s = aO
	l = aP
t:
	bL = m.G1
	if s != 0 {
		goto u
	}
	aQ = 1
v:
	if aQ != 0 {
		goto w
	}
	j = s
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	S = g
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	T = S
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	aw = T
D:
	cs = m.G1
	if cs == 0 {
		goto E
	}
	w = aw
	n = r
F:
	cu = m.G1
	if w != 0 {
		goto G
	}
	a2 = 1
H:
	if a2 != 0 {
		goto I
	}
	aC = d
J:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
	aH = w
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
N:
	aI = aC
	bn = aH
	bo = n
O:
	d5 = m.G1
	if d5 != 0 {
		goto P
	}
	aJ = l + 12
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
k:
	eB = m.G1
	if eB == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
o:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bw
	g = bA
	aO = by
	aP = bx
	r = bz
	goto p
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = P
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = O
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 20
	m.StepsLeft = b
	return
q:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = bH
	goto r
s:
	bJ = m.G0
	ap = bJ - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = g
	bK = *(*int32)(unsafe.Add(a, _consts[65]))
	s = bK
	l = ap
	goto t
u:
	aQ = bL
	goto v
w:
	bM = m.G1
	aR = 0
	if base.B2i32(bM == aR)|base.B2i32(k == aR) != 0 {
		goto U
	}
	aq = s
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
X:
	j = aq
	goto x
U:
	m.StepsLeft = b - 1
	bN = Fn9946(m, 25280436, 13)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		K = d
		L = g
		N = s
		O = r
		P = 0
		goto a
	}
	aq = bN
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[65])) = aq
	goto X
y:
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if bR&31 != 12 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ar = bS & -2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 27872072 {
		aT = 1
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	if aS != 0 {
		ar = aS
		goto Y
	}
e:
	aT = 0
Z:
	S = base.B2i32(aT == 0)
	goto z
A:
	if S != 0 {
		aI = d
		bn = S
		bo = r
		goto O
	}
	if d == 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	t = d + 4
c:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	T = bU
	goto B
l:
	switch d {
	case 0:
		t = 28506244
		goto c
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if d&1 != 0 {
		goto ac
	}
	aU = 28507740
ad:
	t = aU
	goto c
ab:
	t = 28506240
	goto c
aa:
	t = 28506236
	goto c
ac:
	aU = 28506172
	goto ad
C:
	aV = 0
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	u = T
	at = j
	aW = aV
af:
	b4 = m.G1
	if b4 == 2 {
		goto ag
	}
	aX = aV
ah:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	v = aW
aj:
	cc = m.G1
	aY = 0
	if base.B2i32(cc == aY)|base.B2i32(aX == aY) != 0 {
		goto ak
	}
	U = u
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = 1
	cr = m.G1
	if cr == a1 {
		K = d
		L = T
		N = j
		O = r
		P = a1
		goto a
	}
	aw = av
	goto D
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(as)))
	b2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	u = b1
	at = b2
	aW = b3
	goto af
an:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aZ
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(au))) = u
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = v
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	av = 0
	goto f
ag:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aX = ca
	goto ah
ai:
	if u != 0 {
		v = 0
		goto aj
	}
	av = 1
	goto f
ak:
	aZ = 0
	m.StepsLeft = b - 1
	cd = Fn10825(m, u, at, aZ)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto an
	}
	U = cd
	goto al
am:
	if U == 0 {
		V = v
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if a0 == 0 {
		V = v
		goto g
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cg&15 == 7 {
		V = v
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	V = int32(uint32(ch)>>20) & 1
g:
	av = V
	goto f
E:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = base.B2i32(aw == 0)
	n = ct
	goto F
G:
	a2 = cu
	goto H
I:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 2) != 0 {
		goto ao
	}
	a9 = d
ap:
	df = m.G1
	if df == 0 {
		goto k
	}
	aC = a9
	goto J
ao:
	ax = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	h = d
	e = n
	ay = ax
	az = ax
ar:
	cF = m.G1
	if cF == 2 {
		goto as
	}
	o = ax
at:
	cM = m.G1
	a3 = 0
	if base.B2i32(cM == a3)|base.B2i32(o == a3) != 0 {
		goto au
	}
	i = ay
av:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto aw
	}
	a4 = base.B2i32(i&-3 == 0)
ax:
	if a4 != 0 {
		goto ay
	}
	a5 = 1
az:
	if a5 != 0 {
		goto aA
	}
	x = h
aB:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 3) != 0 {
		goto aC
	}
	aA = e
aD:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(o == 4) != 0 {
		goto aE
	}
	a8 = x
aF:
	c4 = m.G1
	if c4 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	de = m.G1
	if de == 1 {
		K = d
		L = w
		N = j
		O = n
		P = 2
		goto a
	}
	a9 = aB
	goto ap
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(W)))
	cC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h = cB
	e = cE
	ay = cC
	az = cD
	goto ar
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = B
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = az
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	aB = 0
	goto h
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	o = cL
	goto at
au:
	m.StepsLeft = b - 1
	cN = Fn11393(m, e)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		y = h
		z = e
		A = ay
		B = 0
		goto b
	}
	i = cN
	goto av
aw:
	a4 = az
	goto ax
ay:
	a5 = cP
	goto az
aA:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 1) != 0 {
		goto aH
	}
aI:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 2) != 0 {
		goto aJ
	}
	a7 = h
aK:
	cX = m.G1
	if cX == 0 {
		goto aL
	}
	x = a7
	goto aB
aH:
	m.StepsLeft = b - 1
	cS = Fn10661(m, h, 3537, i)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cT = m.G1
	if cT == a6 {
		y = h
		z = e
		A = i
		B = a6
		goto b
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	cV = Fn10661(m, h, 3553, i)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		y = h
		z = e
		A = i
		B = 2
		goto b
	}
	a7 = cV
	goto aK
aL:
	aB = e
	goto h
aC:
	m.StepsLeft = b - 1
	cZ = Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		y = x
		z = e
		A = i
		B = 3
		goto b
	}
	aA = cZ
	goto aD
aE:
	m.StepsLeft = b - 1
	c2 = Fn10661(m, x, 3537, aA)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		y = x
		z = aA
		A = i
		B = 4
		goto b
	}
	a8 = c2
	goto aF
aG:
	aB = a8
	goto h
K:
	Y = 0
	dh = m.G1
	if dh == 2 {
		goto aM
	}
	c = n
	C = Y
	ba = Y
	D = Y
aN:
	dq = m.G1
	if dq == 2 {
		goto aO
	}
	E = Y
aP:
	dx = m.G1
	if dx != 0 {
		goto aQ
	}
	p = base.B2i32(c == 0)
aR:
	dy = m.G1
	if dy == 0 {
		goto aS
	}
	aD = C
	aa = p
	ab = D
aT:
	dA = m.G1
	if dA == 0 {
		goto aU
	}
	aF = aD
aV:
	dB = m.G1
	bd = 0
	if base.B2i32(dB == bd)|base.B2i32(E == bd) != 0 {
		goto aW
	}
aX:
	dD = m.G1
	if dD == 0 {
		goto aY
	}
	be = aF
aZ:
	dE = m.G1
	if dE == 0 {
		goto a0
	}
	F = be
	G = aa
	H = ab
a1:
	dH = m.G1
	if F != 0 {
		goto a2
	}
	bh = 1
a3:
	if bh == 0 {
		ad = c
		I = F
		goto i
	}
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(E == 1) != 0 {
		goto a4
	}
	f = F
a5:
	dL = m.G1
	if dL == 0 {
		goto a6
	}
a7:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(E == 2) != 0 {
		goto a8
	}
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	bk = c
	bl = f
bb:
	ad = bk
	I = bl
i:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	J = ad
	ae = I
	af = G
	ag = H
j:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(E == 3) != 0 {
		goto bd
	}
be:
	dT = m.G1
	if dT == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d3 = m.G1
	if d3 == 1 {
		K = aC
		L = w
		N = j
		O = n
		P = 3
		goto a
	}
	aH = bm
	goto L
aM:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(Z)))
	dn = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	do = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c = dm
	C = dp
	ba = dn
	D = do
	goto aN
d:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = al
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ah
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bm = 0
	goto m
aO:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	E = dw
	goto aP
aQ:
	p = ba
	goto aR
aS:
	if p != 0 {
		J = c
		ae = C
		af = p
		ag = D
		goto j
	}
	if c&3 != 0 {
		J = c
		ae = C
		af = p
		ag = D
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if dz&31 != 12 {
		J = c
		ae = C
		af = p
		ag = D
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bc = bb & -2
	aD = bc
	aa = bc
	ab = bb
	goto aT
aU:
	ac = aD
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 27872072 {
		be = ac
		goto aZ
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aE != 0 {
		ac = aE
		goto bg
	}
	aF = aE
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5076(m, aa, 27872072)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		ah = c
		ai = aF
		aj = aa
		ak = ab
		al = 0
		goto d
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bf = c + 20
	if ab&1 == 0 {
		goto bh
	}
	aG = bf
bi:
	bg = aG + 4
	dG = *(*int32)(unsafe.Add(a, uint32(bg)))
	F = dG
	G = aG
	H = bg
	goto a1
bh:
	dF = *(*int32)(unsafe.Add(a, uint32(bf)))
	aG = dF
	goto bi
a2:
	bh = dH
	goto a3
a4:
	m.StepsLeft = b - 1
	dJ = Fn11389(m, c)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dK = m.G1
	if dK == bi {
		ah = c
		ai = F
		aj = G
		ak = H
		al = bi
		goto d
	}
	f = dJ
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	if f == 0 {
		ad = c
		I = f
		goto i
	}
	if f&3 != 0 {
		ad = c
		I = f
		goto i
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5606(m, c, f)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ah = c
		ai = f
		aj = G
		ak = H
		al = 2
		goto d
	}
	goto a9
ba:
	bj = G + 4
	dP = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = bj
	bl = dP
	goto bb
bc:
	bm = I
	goto m
bd:
	m.StepsLeft = b - 1
	Fn5077(m, J, 25280440)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		ah = J
		ai = ae
		aj = af
		ak = ag
		al = 3
		goto d
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aH
	goto N
P:
	aJ = bn
	goto Q
R:
	d7 = m.G1
	if d7 == 2 {
		goto bj
	}
	aK = aI
	aL = j
	aM = 1
	aN = aJ
bk:
	eg = m.G1
	eh = m.G1
	if eh == 2 {
		goto bl
	}
	bp = 0
bm:
	if base.B2i32(eg == 0)|base.B2i32(bp == 0) != 0 {
		goto bn
	}
bo:
	eq = m.G1
	if eq == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = m.G1
	if eA == 1 {
		K = aI
		L = aJ
		N = j
		O = bo
		P = 4
		goto a
	}
	goto k
bj:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(an)))
	ed = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aK = ec
	aL = ed
	aM = ee
	aN = ef
	goto bk
bp:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bq
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aN
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	goto n
bl:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bp = en
	goto bm
bn:
	bq = 0
	m.StepsLeft = b - 1
	eo = Fn10849(m, aK, aL, aM, aN, 10, bq)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bp
	}
	goto bo
S:
	m.G0 = l + 16
	goto T
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bd, be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, l, c int32
	var e, aw, ax, ay, E, bp, bq, br, bs, bt, bu, bv, n, bw, bx, az int32
	var aA, by, F, r, o, bz, bA, G, bB, aB, f, bC, bD, bE, bF, bG int32
	var g, bH, bI, bJ, bK, bL, bM, bN, h, aC, aD, aE, aF, aG, aH, bO int32
	var bP, bQ, bR, bS, bT, bU, aI, bV, bW, aJ, bX, aK, H, X, Y, Z int32
	var aa, ab, bY, aL, bZ, b0, s, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var i, ca, cb, cc, aM, cd, j, ce, aN, cf, ac, t, u, cg, ch, aO int32
	var ci, cj, ck, aP, cl, cm, cn, I, J, K, co, aQ, cp, cq, cr, cs int32
	var ct, v, cu, cv, cw, cx, cy, ad, ae, af, ag, aR, cz, cA, cB, cC int32
	var cD, cE, cF, aS, cG, cH, p, ah, ai, cI, aT, aU, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, w, cR, cS, cT, cU, cV, aV, aj, ak, al, am, cW int32
	var cX, cY, L, N, cZ, O, c0, c1, c2, c3, c4, P, c5, c6, c7, c8 int32
	var Q, aW, aX, aY, c9, da, db, dc, dd, de, df, an, dg, dh, ao, R int32
	var S, ap, di, aZ, dj, dk, T, dl, dm, a0, a1, dn, do, a2, dp, a3 int32
	var a4, dq, a5, a6, dr, ds, dt, du, dv, dw, U, dx, dy, dz, a7, dA int32
	var aq, dB, V, dC, ar, x, dD, as, a8, dE, dF, at, a9, dG, dH, au int32
	var ba, dI, dJ, bb, W, dK, av, bc, dL, dM, dN, y, z, A, B, C int32
	var D, dO, dP, dQ, dR, dS, dT, k, dU, dV, dW int32
	q = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	l = l0
	c = l1
	e = l2
	aw = q
	ax = q
	ay = q
	E = q
j:
	bp = m.G1
	if bp == 2 {
		goto k
	}
	n = q
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	F = aw
	r = ax
	o = ay
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	G = F
p:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(n == aB) != 0 {
		goto q
	}
	j = r
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	t = G
	u = E
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
b:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	I = c
	J = e
	K = t
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	aV = I
	aj = J
	ak = K
	al = j
	am = u
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	L = aV
	N = aj
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	aq = ak
G:
	dB = m.G1
	if dB == 0 {
		goto H
	}
I:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
K:
	dN = m.G1
	if dN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bi
	c = bo
	e = bj
	aw = bk
	ax = bl
	ay = bm
	E = bn
	goto j
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = D
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 28
	m.StepsLeft = b
	return 0
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	n = bv
	goto l
m:
	bx = m.G0
	az = bx - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	F = aA
	r = by & 15
	o = az
	goto n
o:
	if r != 0 {
		aV = c
		aj = e
		ak = F
		al = r
		am = E
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = bA
	goto p
q:
	f = 0
	bC = m.G1
	if bC == 2 {
		goto M
	}
	h = G
	aC = f
	aD = f
	aE = f
	aF = f
	aG = f
	aH = f
N:
	bO = m.G1
	if bO == 2 {
		goto O
	}
	aI = f
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	H = aC
	X = aD
	Y = aE
	Z = aF
	aa = aG
	ab = aH
R:
	bY = m.G1
	aL = 0
	if base.B2i32(bY == aL)|base.B2i32(aI == aL) != 0 {
		goto S
	}
	s = H
T:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		y = c
		z = e
		A = G
		B = r
		C = E
		D = 0
		goto a
	}
	j = aM
	goto r
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 28
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	h = bH
	aC = bI
	aD = bN
	aE = bJ
	aF = bK
	aG = bL
	aH = bM
	goto N
V:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 28
	aM = 0
	goto c
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = bU
	goto P
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	bX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aK & 2097152
	X = aK & 524288
	Y = bW
	Z = aJ & 7
	aa = int32(uint32(aJ)>>3) & 1
	ab = bX
	goto R
S:
	m.StepsLeft = b - 1
	bZ = Fn10783(m, Y, Z, aa, ab, X, H)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto V
	}
	s = bZ
	goto T
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if b2 != 2 {
		goto W
	}
X:
	aM = s
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b3 & -1048577
	goto X
s:
	aN = 4
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(cf+aN)))
	*(*int32)(unsafe.Add(a, uint32(j+aN))) = ac
	t = ac
	u = base.B2i32(ac == 0)
	goto t
u:
	if u != 0 {
		goto b
	}
	if t&3 != 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5606(m, j, t)
	a = m.M
	b = m.StepsLeft
	aO = 1
	ci = m.G1
	if ci == aO {
		y = c
		z = e
		A = t
		B = j
		C = u
		D = aO
		goto a
	}
	goto b
x:
	ck = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aP = 8
	cl = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+aP)))
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(uint32(cn)>>18) & 3
	J = ck
	K = cm
	goto y
z:
	aQ = 0
	cp = m.G1
	if cp == 2 {
		goto Y
	}
	ad = J
	ae = l
	af = K
	ag = I
	aR = aQ
Z:
	cz = m.G1
	if cz == 2 {
		goto aa
	}
	aS = aQ
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	ah = af
	ai = aR
ad:
	cI = m.G1
	aT = 0
	if base.B2i32(cI == aT)|base.B2i32(aS == aT) != 0 {
		goto ae
	}
af:
	cK = m.G1
	if cK == 0 {
		goto ag
	}
d:
	cU = m.G1
	if cU == 1 {
		y = I
		z = J
		A = K
		B = j
		C = u
		D = 2
		goto a
	}
	goto A
Y:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = cu
	ae = cv
	af = cw
	ag = cx
	aR = cy
	goto Z
ah:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aU
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ai
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	goto d
aa:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aS = cF
	goto ab
ac:
	cH = m.G0
	p = cH - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	ah = p + 4
	ai = p
	goto ad
ae:
	aU = 0
	m.StepsLeft = b - 1
	Fn10915(m, ad, ae, aU, ah, ag)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ah
	}
	goto af
ag:
	m.G0 = ai + 16
	goto d
B:
	m.G0 = o + 16
	m.StepsLeft = b
	return 0
D:
	cX = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	L = cY
	N = cX
	goto E
F:
	O = 0
	c0 = m.G1
	if c0 == 2 {
		goto ai
	}
	Q = N
	aW = O
	aX = O
	aY = O
aj:
	c9 = m.G1
	if c9 == 2 {
		goto ak
	}
	an = O
al:
	dg = m.G1
	if dg == 0 {
		goto am
	}
	R = aW
	S = aX
	ap = aY
an:
	di = m.G1
	aZ = 0
	if base.B2i32(di == aZ)|base.B2i32(an == aZ) != 0 {
		goto ao
	}
	T = Q
ap:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto aq
	}
	a0 = base.B2i32(T == 2)
ar:
	if a0 != 0 {
		goto as
	}
	a1 = 1
at:
	if a1 != 0 {
		goto au
	}
	a4 = R
av:
	dq = m.G1
	if dq == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		y = L
		z = N
		A = ak
		B = al
		C = am
		D = 3
		goto a
	}
	aq = a7
	goto G
ai:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = c5
	aW = c7
	aX = c8
	aY = c6
	goto aj
f:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = a6
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a5
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	a7 = 0
	goto e
ak:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	an = df
	goto al
am:
	dh = m.G0
	ao = dh - 16
	m.G0 = ao
	R = 2
	S = ao + 15
	ap = ao
	goto an
ao:
	m.StepsLeft = b - 1
	dj = Fn10559(m, Q, S, 4920)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a5 = Q
		a6 = 0
		goto f
	}
	T = dj
	goto ap
aq:
	a0 = S
	goto ar
as:
	a1 = dl
	goto at
au:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(an == 1) != 0 {
		goto ax
	}
	a3 = R
ay:
	a4 = a3
	goto av
ax:
	m.StepsLeft = b - 1
	do = Fn9513(m, T)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dp = m.G1
	if dp == a2 {
		a5 = T
		a6 = a2
		goto f
	}
	a3 = do
	goto ay
aw:
	m.G0 = ap + 16
	a7 = a4
	goto e
H:
	V = 0
	dC = m.G0
	ar = dC - 16
	if 174 < uint32(l) {
		goto az
	}
	x = l
aA:
	if x == 0 {
		av = V
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(dD) <= uint32(x) {
		av = V
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	a8 = as + 20
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if dE&1 == 0 {
		goto aB
	}
	at = a8
aC:
	a9 = int32(uint32(x) >> 9)
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dG) <= uint32(a9) {
		W = V
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = *(*int32)(unsafe.Add(a, uint32(dH+a9<<2)))
	if au == 0 {
		W = V
		goto h
	}
	ba = au + 20
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dI&1 == 0 {
		goto aD
	}
	bb = ba
aE:
	W = bb + x&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ar + 12
	if W == 0 {
		goto aF
	}
	dK = *(*int32)(unsafe.Add(a, uint32(W+4)))
	av = dK
g:
	bc = av
aG:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	goto I
az:
	x = int32(uint32(l) >> 4)
	goto aA
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(a8)))
	at = dF
	goto aC
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = dJ
	goto aE
aF:
	bc = 0
	goto aG
J:
	m.StepsLeft = b - 1
	Fn5036(m, L, 25385033, o)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		y = L
		z = N
		A = aq
		B = al
		C = am
		D = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bn, bo, bp, bq, br, ah, bs, bt, bu, aE, e, aF, bv, bw, bx int32
	var by, bz, bA, bB, g, bC, bD, ai, c, I, bE, bF, bG, s, bH, aG int32
	var bI, aH, bJ, bK, aj, bL, t, bM, ak, bN, bO, bP, bQ, bR, u, bS int32
	var bT, bU, bV, bW, J, al, am, an, ao, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, aI, aJ, b5, b6, aK, b7, b8, b9, ca, cb, cc, cd, v, ce, cf int32
	var cg, aL, aM, ch, K, ci, cj, ap, ck, cl, cm, cn, co, aN, cp, cq int32
	var L, aO, cr, cs, ct, cu, cv, cw, cx, aP, cy, aQ, h, aR, cz, cA int32
	var cB, aS, cC, cD, aq, cE, aT, cF, cG, cH, cI, cJ, cK, cL, aU, cM int32
	var cN, cO, aV, cP, aW, cQ, cR, aX, N, O, cS, P, cT, cU, cV, cW int32
	var cX, Q, cY, cZ, c0, c1, d, aY, aZ, w, c2, c3, c4, c5, c6, c7 int32
	var c8, k, c9, da, a0, a1, R, ar, db, a2, as, dc, a3, dd, de, f int32
	var df, S, dg, T, a4, a5, x, at, dh, di, a6, dj, y, dk, dl, dm int32
	var U, V, dn, do, dp, a7, i, l, n, o, dq, dr, ds, W, dt, du int32
	var dv, a8, dw, z, A, B, C, D, dx, dy, dz, dA, dB, dC, X, dD int32
	var dE, dF, a9, dG, au, dH, av, Y, dI, Z, dJ, dK, dL, dM, dN, aw int32
	var dO, dP, dQ, E, ba, bb, dR, dS, dT, dU, dV, dW, dX, F, dY, dZ int32
	var bc, bd, j, be, G, d0, d1, d2, bf, d3, d4, ax, d5, aa, d6, H int32
	var d7, d8, bg, d9, ab, ea, bh, eb, ac, ec, ed, ee, ay, ef, az, eg int32
	var eh, ei, ad, ae, af, ej, ek, el, em, en, eo, aA, ep, eq, er, bi int32
	var es, aB, et, ag, eu, ev, ew, bj, ex, ey, bk, bl, bm, p, q, r int32
	var ez, eA, eB, eC, eD, eE, aC, eF, eG, eH int32
	aD = 0
	bn = m.G1
	if bn == 2 {
		goto l
	}
	aE = l0
	e = l1
	aF = aD
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aD
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	c = aE
	I = aF
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = I
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aG = 1
u:
	if aG != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	K = e
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aW = K
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aX = aW
E:
	N = aX
	O = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	au = N
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Y = au
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aB = Y
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ag = aB
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bj = ag
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aE = bs
	e = bu
	aF = bt
	goto m
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = r
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = q
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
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
	g = bB
	goto o
p:
	bD = m.G0
	ai = bD - 160
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+148)) = e
	c = ai
	I = base.B2i32(e == 0)
	goto q
r:
	if I != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF&31 == 5 {
		N = e
		O = I
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[66]))
	s = bG
	goto s
t:
	aG = bH
	goto u
v:
	bI = m.G1
	aH = 0
	if base.B2i32(bI == aH)|base.B2i32(g == aH) != 0 {
		goto R
	}
	aj = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = aj
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = e
		q = s
		r = 0
		goto a
	}
	aj = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[66])) = aj
	goto U
x:
	ak = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	J = e
	al = t
	am = ak
	an = ak
	ao = e
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aI = ak
Y:
	if base.B2i32(bX == 0)|base.B2i32(aI == 0) != 0 {
		goto Z
	}
	aK = J
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = 1
	ch = m.G1
	if ch == aM {
		p = e
		q = t
		r = aM
		goto a
	}
	K = aL
	goto y
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	J = bS
	al = bT
	am = bU
	an = bV
	ao = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aJ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ao
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aL = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto Y
Z:
	aJ = 0
	m.StepsLeft = b - 1
	b5 = Fn10849(m, J, al, am, an, ao, aJ)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aK = b5
	goto aa
ab:
	aL = aK
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto A
B:
	ap = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	L = c
	aO = ap
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aP = ap
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aO
	aR = ap
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aS = 0
	if base.B2i32(cB == aS)|base.B2i32(aP == aS) != 0 {
		goto al
	}
	aq = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aT = aq
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		p = K
		q = t
		r = 2
		goto a
	}
	aW = aV
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aN)))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	L = cp
	aO = cq
	goto ae
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aV = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aP = cx
	goto ag
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	h = aQ
	aR = base.B2i32(aQ == 0)
	goto ai
aj:
	if aR != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aT = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn7622(m, h, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	aq = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	goto ao
aq:
	aV = aT
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = cR
	goto E
G:
	P = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	d = N
	aY = P
	aZ = P
	w = P
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = P
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	R = aY
	ar = aZ
ax:
	db = m.G1
	if R != 0 {
		goto ay
	}
	a2 = 1
az:
	as = 0
	dc = m.G1
	if base.B2i32(dc == as)|base.B2i32(k == as) != 0 {
		goto aA
	}
	a3 = as
aB:
	if a3 != 0 {
		goto aC
	}
	f = ar
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	S = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = S
	at = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = at
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	U = x
	V = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a7 = d
aN:
	i = a7
	l = U
	n = V
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	W = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	a8 = W
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		p = N
		q = O
		r = 3
		goto a
	}
	au = a9
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	d = cY
	aY = c1
	aZ = c0
	w = cZ
	goto at
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a9 = 0
	goto i
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto av
aw:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = 127
	a1 = int32(uint32(da)>>22) & a0
	R = base.B2i32(a1 != a0)
	ar = a1
	goto ax
ay:
	a2 = db
	goto az
aA:
	a3 = a2
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn4561(m, d)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = d
		A = R
		B = ar
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	S = R
	goto aF
aG:
	if S != 0 {
		i = d
		l = S
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4617(m)
	a = m.M
	b = m.StepsLeft
	if T == f {
		i = d
		l = T
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	a5 = base.B2i32(a4 == 0)
	if a4 == 0 {
		i = d
		l = T
		n = f
		o = a5
		goto c
	}
	x = T
	at = a5
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn9494(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dj = m.G1
	if dj == a6 {
		z = d
		A = x
		B = f
		C = at
		D = a6
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = d
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn4568(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn4568(m, x)
	a = m.M
	b = m.StepsLeft
	U = dm
	V = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn9519(m, d, V, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = d
		A = U
		B = V
		C = y
		D = 2
		goto b
	}
	a7 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn5398(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = i
		A = l
		B = n
		C = o
		D = 3
		goto b
	}
	W = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn9527(m, W)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = W
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	a8 = du
	goto aR
aS:
	a9 = a8
	goto i
I:
	av = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	Y = av
	goto J
K:
	Z = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Y
	ba = Z
	bb = Z
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = Z
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = ba
	be = Z
	G = bb
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bf = 0
	if base.B2i32(d2 == bf)|base.B2i32(F == bf) != 0 {
		goto a1
	}
	ax = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	aa = ax
a5:
	d6 = m.G1
	if d6 != 0 {
		goto a6
	}
	H = G + 12
a7:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(F == 1) != 0 {
		goto a8
	}
	ab = aa
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ac = ab
bb:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	ay = ac
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	az = ay
bh:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(F == 3) != 0 {
		goto bi
	}
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	es = m.G1
	if es == 1 {
		p = Y
		q = O
		r = 4
		goto a
	}
	aB = bi
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	dP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	E = dO
	ba = dP
	bb = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = af
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ad
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bi = 0
	goto j
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	F = dX
	goto aW
aX:
	dZ = m.G0
	bc = dZ - 16
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bd
	be = base.B2i32(bd == 0)
	G = bc
	goto aY
aZ:
	if be != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		aa = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn7622(m, j, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ad = E
		ae = j
		af = 0
		goto d
	}
	ax = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn9578(m, aa, H)
	a = m.M
	b = m.StepsLeft
	bg = 1
	d9 = m.G1
	if d9 == bg {
		ad = H
		ae = aa
		af = bg
		goto d
	}
	ab = d8
	goto a9
ba:
	if ab != 0 {
		ay = ab
		goto bf
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		az = bh
		goto bh
	}
	ac = bh
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5036(m, ac, 25257808, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ad = H
		ae = ac
		af = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bi = ay
	goto j
bi:
	m.StepsLeft = b - 1
	Fn5036(m, az, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ad = H
		ae = az
		af = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	ag = c + 152
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn10151(m, 2775, ag, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ag
		q = O
		r = 5
		goto a
	}
	bj = ev
	goto P
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 160
	if ey&61440 == 40960 {
		goto bl
	}
	bk = 0
bm:
	bl = 0
	if bl <= bj {
		goto bn
	}
	bm = bl
bo:
	m.StepsLeft = b
	return bm
bl:
	bk = 6
	goto bm
bn:
	bm = bk
	goto bo
}
func Fn5643(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, c, z, A int32
	var B, C, D, af, ag, ah, ai, aj, ak, al, E, am, an, F, G, q int32
	var j, k, ao, r, H, s, I, ap, l, aq, n, ar, as, J, at, au int32
	var av, aw, K, ax, L, ay, o, t, az, aA, p, aB, N, u, d, v int32
	var w, aC, O, aD, aE, x, aF, i, P, y, aG, aH, Q, R, S, b int32
	var aI, aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR int32
	var T int64
	f = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	z = f
	A = f
	B = f
	C = f
	D = f
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	E = f
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	q = z
	j = A
	k = B
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	u = q
	d = j
	v = C
	w = D
j:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(E == O) != 0 {
		goto k
	}
	x = u
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	S = d
n:
	b = S
a:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 24
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = Z
	z = aa
	A = ab
	B = ae
	C = ac
	D = ad
	goto d
p:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = e
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	E = al
	goto f
g:
	an = m.G0
	F = an - 16
	m.G0 = F
	G = 0
	q = base.B2i32(c == G)
	j = G
	k = F
	goto h
i:
	if q != 0 {
		b = j
		goto a
	}
	if c&3 != 0 {
		b = j
		goto a
	}
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[59]))
	if H == r {
		goto q
	}
	l = H
r:
	if l != 0 {
		goto s
	}
t:
	n = l
b:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if ar == 1 {
		goto u
	}
v:
	if n == 0 {
		goto w
	}
	K = n + 328
x:
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax
y:
	o = L
z:
	t = 0
	az = *(*int32)(unsafe.Add(a, uint32(o+536)))
	if uint32(c) < uint32(az) {
		b = t
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o+540)))
	if uint32(aA) < uint32(c) {
		b = t
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+524)))
	if p != 0 {
		goto A
	}
	N = 0
B:
	u = p
	d = t
	v = N
	w = p + 8
	goto j
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l+328)))
	o = ay
	goto z
q:
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	if s == 0 {
		n = r
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if I == 0 {
		n = r
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+12)))
	l = ap
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, _consts[68]))
	if aq == 0 {
		goto C
	}
	goto t
u:
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	J = as + 616
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if at != 0 {
		K = J
		goto x
	}
	goto v
w:
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	av = *(*int32)(unsafe.Add(a, uint32(au+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+328)))
	L = aw
	goto y
A:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	N = aB
	goto B
k:
	m.StepsLeft = e - 1
	aD = Fn12648(m, c, w, v, 4, 2799)
	a = m.M
	e = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto p
	}
	x = aD
	goto l
m:
	if x == 0 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if i == 0 {
		b = d
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i+18))))
	if P == 0 {
		b = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(c) < uint32(y) {
		b = d
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i+16))))
	if uint32(y+P*aG) <= uint32(c) {
		b = d
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(i+8)))
	if uint64(T) <= uint64(T*base.I64_extend_i32_u(c-y)&281474976710655) {
		b = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aH & 31
	if int32(1)<<(uint(Q)%32)&1610612737 != 0 {
		goto D
	}
	R = 0
E:
	if R != 0 {
		b = d
		goto a
	}
	S = 1
	goto n
D:
	R = base.B2i32(uint32(Q) <= 30)
	goto E
o:
	m.G0 = k + 16
	m.StepsLeft = e
	return b
}
func Fn5680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var y, K, L, N, O, z, P, Q, R, aE, aF, aG, aH, aI, aJ, aK int32
	var A, aL, aM, S, B, l, aN, C, T, j, U, aO, n, V, aP, g int32
	var D, W, aQ, E, o, F, G, aR, aS, X, aT, aU, aV, aW, Y, aX int32
	var Z, aY, aa, ab, ac, ad, ae, H, af, k, I, p, ag, h, ah, q int32
	var aZ, ai, i, r, a0, J, a1, s, f, a2, aj, a3, ak, a4, a5, a6 int32
	var a7, a8, t, u, a9, al, ba, bb, v, w, x, bc, am, bd, an, ao int32
	var ap, be, bf, bg, bh, bi, bj, d, bk, bl, bm int32
	e = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	y = l0
	K = l1
	L = e
	N = e
	O = e
	z = e
	P = e
	Q = e
	R = e
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	A = e
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	B = O
	l = R
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	ae = L
	H = B
	af = z
	k = P
l:
	I = y
	p = K
	ag = ae
	h = N
	ah = af
	q = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	i = ag
	r = ah
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	s = r
	f = q
q:
	a2 = m.G1
	if f != 0 {
		goto r
	}
	aj = 1
s:
	if aj != 0 {
		goto t
	}
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	t = h
	u = s
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(A == 1) != 0 {
		goto x
	}
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
A:
	v = t
	w = u
	x = f
a:
	bc = m.G1
	if bc == 0 {
		goto B
	}
b:
	bd = m.G1
	if bd == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 36
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = av
	K = aw
	L = ax
	N = aD
	O = ay
	z = az
	P = aA
	Q = aB
	R = aC
	goto f
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 36
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	A = aK
	goto h
i:
	aM = m.G0
	S = aM - 16
	m.G0 = S
	B = base.B2i32(y <= 0)
	l = S
	goto j
k:
	if B != 0 {
		goto b
	}
	C = 0
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	if T == C {
		goto E
	}
	g = T
	D = z
F:
	W = g + 156
	if g != 0 {
		goto G
	}
H:
	E = g
	o = g
	F = D
	G = W
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if aR == 1 {
		goto I
	}
J:
	if o == 0 {
		goto K
	}
	Y = o + 328
L:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aX
M:
	aa = E
	ab = F
	ac = G
	ad = Z
N:
	ae = aa
	H = ad
	af = ab
	k = ac
	goto l
O:
	aY = *(*int32)(unsafe.Add(a, uint32(g+328)))
	aa = g
	ab = D
	ac = W
	ad = aY
	goto N
E:
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	U = 156
	aO = base.B2i32(j == 0)
	if j == 0 {
		E = j
		o = C
		F = aO
		G = U
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+28)))
	V = base.B2i32(n == 0)
	if n == 0 {
		E = n
		o = C
		F = V
		G = U
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = aP
	D = V
	goto F
G:
	aQ = *(*int32)(unsafe.Add(a, _consts[68]))
	if aQ == 0 {
		goto O
	}
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, _consts[69]))
	X = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if aT != 0 {
		Y = X
		goto L
	}
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, _consts[69]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	Z = aW
	goto M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	i = ai
	r = base.B2i32(ai == 0)
	goto o
p:
	if r != 0 {
		v = h
		w = r
		x = q
		goto a
	}
	J = i & 3
	if J != 0 {
		v = h
		w = J
		x = q
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	s = J
	f = a1
	goto q
r:
	aj = a2
	goto s
t:
	a3 = m.G1
	ak = 0
	if base.B2i32(a3 == ak)|base.B2i32(A == ak) != 0 {
		goto P
	}
Q:
	a5 = m.G1
	if a5 == 0 {
		v = h
		w = s
		x = f
		goto a
	}
	goto u
P:
	m.StepsLeft = b - 1
	Fn5666(m, H, i)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		an = h
		ao = s
		ap = 0
		goto c
	}
	goto Q
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	t = a8
	u = a7
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, i, t)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		an = t
		ao = u
		ap = al
		goto c
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto A
B:
	am = I - 1
	if am != 0 {
		I = am
		p = p + 4
		ag = i
		h = v
		ah = w
		q = x
		goto m
	}
	goto b
C:
	m.G0 = l + 16
	goto D
}
func Fn5737(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, e, L, N, y, aM int32
	var aN, aO, aP, aQ, aR, aS, z, aT, aU, O, aV, l, d, aW, n, aX int32
	var P, f, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, p, Q, R, S int32
	var a7, a8, a9, ba, bb, bc, bd, T, be, bf, A, U, V, W, X, Y int32
	var bg, q, bh, Z, r, aa, s, bi, ab, bj, ac, ad, ae, af, ag, bk int32
	var B, C, bl, ah, D, bm, bn, bo, bp, bq, br, bs, bt, t, bu, bv int32
	var bw, bx, ai, by, aj, u, v, bz, ak, bA, bB, E, F, w, g, al int32
	var bC, am, an, ao, bD, G, ap, H, I, aq, bE, h, bF, bG, i, bH int32
	var bI, ar, bJ, bK, bL, bM, as, bN, at, au, J, av, bO, aw, bP, bQ int32
	var bR, bS, bT, bU, c, bV, ax, bW, bX, K, bY, ay, bZ, az, aA, aB int32
	var aC, b0, b1, b2, b3, b4, b5, x, b6, b7, b8 int32
	var b9 int64
	_, _ = bA, bR
	j = 0
	aD = m.G1
	if aD == 2 {
		goto j
	}
	e = l0
	L = j
	N = j
	y = j
k:
	aM = m.G1
	if aM == 2 {
		goto l
	}
	z = j
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	l = L
	d = N
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	n = l
q:
	aX = m.G1
	P = 0
	if base.B2i32(aX == P)|base.B2i32(z == P) != 0 {
		goto r
	}
s:
	ai = n
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	u = ai
	v = y
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	J = e
	av = u
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(z == 1) != 0 {
		goto y
	}
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
b:
	bT = m.G1
	if bT == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aI
	L = aL
	N = aJ
	y = aK
	goto k
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aC
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aB
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	m.StepsLeft = b
	return
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto m
n:
	aU = m.G0
	O = aU - 16
	m.G0 = O
	aV = *(*int32)(unsafe.Add(a, _consts[59]))
	l = aV
	d = O
	goto o
p:
	if l != 0 {
		ai = l
		goto t
	}
	n = d + 8
	goto q
r:
	f = 0
	aY = m.G1
	if aY == 2 {
		goto D
	}
	p = n
	Q = f
	R = f
	S = f
E:
	a7 = m.G1
	if a7 == 2 {
		goto F
	}
	T = f
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	Z = f
	r = Q
	aa = R
	s = S
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
	C = aa
K:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(T == ah) != 0 {
		goto L
	}
d:
	bn = m.G1
	if bn == 0 {
		goto M
	}
e:
	bx = m.G1
	if bx == 1 {
		az = e
		aA = n
		aB = y
		aC = 0
		goto c
	}
	goto s
D:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = a3
	Q = a6
	R = a4
	S = a5
	goto E
N:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = D
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	goto e
F:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	T = bd
	goto G
H:
	bf = m.G0
	A = bf - 16
	m.G0 = A
	U = *(*int32)(unsafe.Add(a, _consts[69]))
	V = *(*int32)(unsafe.Add(a, _consts[59]))
	if V != 0 {
		q = V
		goto f
	}
	m.StepsLeft = b - 1
	W = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if Y == X {
		q = X
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	q = bg
f:
	bh = *(*int32)(unsafe.Add(a, uint32(U+44)))
	Z = base.B2i32(q != bh)
	r = A
	aa = q
	s = U
	goto I
J:
	if Z == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, _consts[59]))
	if ad != 0 {
		B = ad
		goto g
	}
	m.StepsLeft = b - 1
	ae = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if ag == af {
		B = af
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	B = bk
g:
	C = B
	goto K
O:
	ab = s + 48
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bj + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	goto d
L:
	D = 0
	m.StepsLeft = b - 1
	Fn11437(m, C, s, D, D, p)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto N
	}
	goto d
M:
	m.G0 = r + 16
	goto e
u:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	u = base.B2i32(aj == 0)
	v = aj
	goto v
w:
	if u != 0 {
		goto b
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	bA = 28501648
	bB = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = bB + 1
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	F = *(*int32)(unsafe.Add(a, uint32(E+584)))
	if F == ak {
		G = u
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(E+580)))
	g = w
	al = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC != v {
		goto Q
	}
	an = F - 1
	ao = an*12 + w
	bD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bD
	b9 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b9
	*(*int32)(unsafe.Add(a, uint32(E+584))) = an
	G = w
h:
	ap = *(*int32)(unsafe.Add(a, _consts[59]))
	if ap == 0 {
		goto R
	}
	h = ap
S:
	if h == 0 {
		i = h
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[68]))
	if bF != 0 {
		i = h
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h+328)))
	au = bG
T:
	J = au
	av = G
	goto x
Q:
	am = al - 1
	if am != 0 {
		g = g + 12
		al = am
		goto P
	}
	G = w
	goto h
a:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if bH == 1 {
		goto U
	}
V:
	if i == 0 {
		goto W
	}
	as = i + 328
X:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bN
Y:
	au = at
	goto T
R:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	I = 0
	if H == I {
		i = I
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if aq == 0 {
		i = I
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	h = bE
	goto S
U:
	bI = *(*int32)(unsafe.Add(a, _consts[69]))
	ar = bI + 616
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bJ != 0 {
		as = ar
		goto X
	}
	goto V
W:
	bK = *(*int32)(unsafe.Add(a, _consts[69]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+32)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+328)))
	at = bM
	goto Y
y:
	m.StepsLeft = b - 1
	Fn5738(m, J, v)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bP = m.G1
	if bP == aw {
		az = J
		aA = av
		aB = v
		aC = aw
		goto c
	}
	goto z
A:
	bR = 28501648
	bS = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = bS - 1
	goto b
B:
	bU = *(*int32)(unsafe.Add(a, _consts[59]))
	if bU == 0 {
		goto Z
	}
aa:
	m.G0 = d + 16
	goto C
Z:
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	bV = *(*int32)(unsafe.Add(a, uint32(c+184)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bV != ax {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bX = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if bW != bX {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10052(m, c, ax)
	a = m.M
	b = m.StepsLeft
i:
	K = c + 48
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = bY - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ay
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if bZ == 0 {
		goto ab
	}
ac:
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto ac
}
func Fn5752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aT, aU, aV, aW, aX, n, aY, aZ, a0, a1, A, j, B, X, a2 int32
	var a3, a4, a5, a6, a7, a8, C, a9, ba, D, Y, c, Z, aa, bb, ab int32
	var ac, f, bc, bd, ad, o, be, bf, bg, bh, bi, p, bj, bk, bl, bm int32
	var e, ae, af, E, bn, bo, bp, bq, br, bs, bt, F, bu, bv, ag, ah int32
	var q, G, bw, ai, H, bx, aj, by, bz, I, bA, ak, bB, bC, bD, bE int32
	var al, r, J, K, bF, bG, am, bH, an, bI, bJ, ao, ap, aq, ar, bK int32
	var bL, bM, bN, bO, bP, s, bQ, bR, bS, bT, bU, bV, t, bW, bX, bY int32
	var bZ, b0, L, b1, b2, b3, d, as, at, b4, b5, b6, b7, b8, b9, ca int32
	var N, cb, au, av, g, O, u, cc, aw, ax, k, ay, l, cd, ce, az int32
	var cf, cg, P, v, aA, ch, Q, aB, R, aC, ci, aD, cj, aE, aF, aG int32
	var ck, cl, cm, cn, co, cp, S, cq, cr, cs, aH, ct, cu, cv, w, cw int32
	var x, T, cx, aI, aJ, aK, cy, aL, cz, aM, aN, aO, cA, h, U, cB int32
	var y, aP, aQ, cC, aR, i, cD, V, cE, cF, aS, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	var cP int64
	W = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	A = l0
	j = l1
	B = l2
	X = W
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	C = W
l:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto m
	}
	D = base.B2i32(A == j)
n:
	if D != 0 {
		goto o
	}
	Y = 1
p:
	if Y != 0 {
		goto q
	}
r:
	cF = m.G1
	if cF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = aY
	j = aZ
	B = a0
	X = a1
	goto j
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aS
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	C = a8
	goto l
m:
	D = l3
	goto n
o:
	Y = a9
	goto p
q:
	c = A
	Z = D
	aa = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto u
	}
	ac = Z
	f = aa
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
x:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(C == ad) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto c
	}
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 1) != 0 {
		goto B
	}
c:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	aR = f
D:
	i = aR
b:
	cD = m.G1
	if cD == 0 {
		goto E
	}
F:
	goto r
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ab
	f = ab & 31
	goto v
w:
	switch f {
	case 0, 29:
		i = f
		goto b
	default:
		goto c
	case 5:
	case 26:
		goto A
	}
	if ac&3145728 != 0 {
		goto c
	}
	goto x
y:
	o = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	e = c
	ae = o
	af = o
	E = o
H:
	bn = m.G1
	if bn == 2 {
		goto I
	}
	F = o
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	q = ae
	G = af
L:
	bw = m.G1
	if q != 0 {
		goto M
	}
	ai = 1
N:
	H = 0
	bx = m.G1
	if base.B2i32(bx == H)|base.B2i32(F == H) != 0 {
		goto O
	}
	aj = H
P:
	if aj != 0 {
		goto Q
	}
	I = G
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	r = q
	J = I
	K = E
T:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(F == 1) != 0 {
		goto U
	}
	an = r
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		aS = 0
		goto e
	}
	goto z
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = bj
	ae = bm
	af = bk
	E = bl
	goto H
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ar
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aq
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto f
I:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	F = bt
	goto J
K:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = 127
	ah = int32(uint32(bv)>>22) & ag
	q = base.B2i32(ah != ag)
	G = ah
	goto L
M:
	ai = bw
	goto N
O:
	aj = ai
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn4561(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ao = q
		ap = G
		aq = E
		ar = 0
		goto g
	}
	I = by
	goto R
S:
	ak = e + 16
	m.StepsLeft = b - 1
	bB = Fn4568(m, I)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bD&32 != 0 {
		goto X
	}
	al = ak
Y:
	r = al
	J = bB
	K = bC
	goto T
X:
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bE
	goto Y
U:
	m.StepsLeft = b - 1
	bG = Fn9492(m, r, K, J)
	a = m.M
	b = m.StepsLeft
	am = 1
	bH = m.G1
	if bH == am {
		ao = r
		ap = J
		aq = K
		ar = am
		goto g
	}
	an = bG
	goto V
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ&-3145729 | an
	goto f
B:
	t = 0
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	d = c
	as = t
	at = t
aa:
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	N = t
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
	g = as
	O = t
	u = at
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	k = g
	ay = O
	l = u
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
ai:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(N == az) != 0 {
		goto aj
	}
d:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
	v = k
	aA = l
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	aB = v
an:
	R = aB
	aC = aA
ao:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(N == 1) != 0 {
		goto ap
	}
a:
	aH = 1
	ct = m.G1
	if ct == aH {
		aS = aH
		goto e
	}
	goto c
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = b1
	as = b2
	at = b3
	goto aa
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aG
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aF
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	goto a
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	N = ca
	goto ac
ad:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = au & 127007
	g = au
	O = base.B2i32(av == 26)
	u = av
	goto ae
af:
	if O != 0 {
		v = g
		aA = u
		goto al
	}
	if u != 28698 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -33652742
	if g&512 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -33653254
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+108)))
	k = ax
	ay = base.B2i32(ax == 0)
	l = aw
	goto ag
ah:
	if ay != 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5606(m, d, k)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aE = k
		aF = l
		aG = 0
		goto h
	}
	goto d
ak:
	P = *(*int32)(unsafe.Add(a, uint32(l+104)))
	if P == 0 {
		goto a
	}
	if P&3 == 0 {
		R = P
		aC = l
		goto ao
	}
	goto a
am:
	if v&512 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v & -127494
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q == 0 {
		goto a
	}
	if Q&3 != 0 {
		goto a
	}
	aB = Q
	goto an
ap:
	m.StepsLeft = b - 1
	Fn5606(m, d, R)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cj = m.G1
	if cj == aD {
		aE = R
		aF = aC
		aG = aD
		goto h
	}
	goto a
C:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cv&32 != 0 {
		i = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cP = *(*int64)(unsafe.Add(a, uint32(w+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = base.I32_wrap_i64(int64(uint64(cP*base.I64_extend_i32_u(c-cw)) >> 48))
	T = int32(1) << (uint(x) % 32)
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>3)&8188+w+60)))
	if T&cx != 0 {
		i = x
		goto b
	}
	aI = w + 2108
	aJ = int32(uint32(x) >> 2)
	aK = aI + aJ&16376
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy & int32(int64(T)^int64(int32(-1)))
	aL = (aJ|4)&16380 + aI
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = int32(int64(T) | int64(cz))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 0
	aO = base.B2i32(aM&256 == aN)
	if aO != aN {
		*(*int32)(unsafe.Add(a, uint32(c))) = aM & -289
		aR = aO
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	h = cA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = h & -33
	cB = base.B2i32(U == h)
	if U == h {
		i = cB
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = base.B2i32(y == h)
	if y == h {
		goto ar
	}
	aQ = y
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	cC = base.B2i32(aP == 0)
	if aP == 0 {
		h = y
		goto aq
	}
	i = cC
	goto b
ar:
	aQ = U
	goto as
E:
	V = c + B
	cE = base.B2i32(j != V)
	if j != V {
		c = V
		Z = cE
		aa = i
		goto t
	}
	goto F
s:
	m.StepsLeft = b
	return 0
}
func Fn5770(m *base.Module) int32 {
	a := m.M
	var d, q, e, g, f, h, r, b, s, c, t, u, i, v, w, x int32
	var y, j, z, k, A, l, n, o, p, B int32
	d = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if t == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = z
j:
	l = k
k:
	n = 16
	o = l + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	B = p | 8
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(B)
	m.G0 = e + n
	return p << 28 >> 31 & 6
l:
	A = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = A
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = r
	goto c
d:
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	if s == 0 {
		goto l
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	i = u + 616
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		j = i
		goto i
	}
	goto g
h:
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	x = *(*int32)(unsafe.Add(a, uint32(w+32)))
	y = *(*int32)(unsafe.Add(a, uint32(x+328)))
	k = y
	goto j
}
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, au, av, aw, ax, o, ay, az, aA, aB, S, T, h, e, aC, aD int32
	var aE, aF, aG, aH, aI, i, aJ, aK, U, j, f, aL, V, aM, W, X int32
	var aN, aO, aP, aQ, aR, aS, aT, Y, aU, aV, aW, aX, aY, aZ, a0, Z int32
	var a1, a2, p, a3, aa, a4, a5, D, a6, a7, a8, a9, ba, bb, ab, bc int32
	var bd, be, bf, bg, ac, bh, E, bi, d, bj, bk, F, ad, ae, G, g int32
	var bl, q, af, H, ag, bm, r, bn, k, bo, bp, ah, bq, br, bs, bt int32
	var ai, bu, aj, I, s, bv, bw, t, bx, ak, by, bz, J, al, am, bA int32
	var bB, an, c, u, l, bC, bD, bE, v, bF, bG, n, bH, K, bI, bJ int32
	var ao, w, bK, L, ap, bL, bM, N, aq, bN, bO, O, ar, bP, bQ, as int32
	var x, bR, P, Q, R, bS, bT, bU, y, z, A, B, bV, bW, bX, bY int32
	var bZ, b0, C, b1, b2, b3 int32
	at = m.G1
	if at == 2 {
		goto l
	}
	S = l0
	T = l1
	h = l2
	e = l3
m:
	aC = m.G1
	if aC == 2 {
		goto n
	}
	i = 0
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	j = S
	f = T
q:
	aL = m.G1
	if j != 0 {
		goto r
	}
	V = 1
s:
	if V != 0 {
		goto t
	}
	d = h
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	ae = j
w:
	G = ae
	g = d
c:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	I = G
	s = g
d:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	t = I
z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	J = t
	al = s
	am = e
D:
	bA = m.G1
	if bA != 0 {
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J+328)))
	an = bB
F:
	c = al
	u = am
	l = an
e:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	v = l
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
	R = v
J:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	bU = m.G1
	if bU == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = ay
	T = az
	h = aA
	e = aB
	goto m
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	m.StepsLeft = b
	return 0
n:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = aI
	goto o
p:
	aK = m.G0
	U = aK - 16
	m.G0 = U
	j = base.B2i32(h != 2)
	f = U
	goto q
r:
	V = aL
	goto s
t:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(i == W) != 0 {
		goto N
	}
	E = h
O:
	bi = m.G1
	if bi == 0 {
		G = j
		g = E
		goto c
	}
	d = E
	goto u
N:
	X = 0
	aN = m.G1
	if aN == 2 {
		goto P
	}
	Y = X
Q:
	aU = m.G1
	if aU == 2 {
		goto R
	}
	Z = X
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	p = Y
U:
	a3 = m.G1
	aa = 0
	if base.B2i32(a3 == aa)|base.B2i32(Z == aa) != 0 {
		goto V
	}
	D = p
W:
	a6 = m.G1
	if a6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = m.G1
	if bh == 1 {
		y = j
		z = h
		A = e
		B = 0
		goto a
	}
	E = ac
	goto O
P:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Y = aT
	goto Q
Y:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + ab
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = p
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + ab
	ac = 0
	goto f
R:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[71]))
	p = a2
	goto U
V:
	m.StepsLeft = b - 1
	a4 = Fn5602(m, p, 8, 40)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto Y
	}
	D = a4
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 2
	ac = D
	goto f
v:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	F = bk&31 - 8
	switch F {
	case 0, 12:
		G = F
		g = d
		goto c
	default:
		I = F
		s = d
		goto d
	}
g:
	ad = base.B2i32(d&255 != 14)
	if d&255 != 14 {
		I = ad
		s = d
		goto d
	}
	ae = ad
	goto w
x:
	if e&-3 != 0 {
		c = g
		u = e
		l = 0
		goto e
	}
	q = 0
	af = *(*int32)(unsafe.Add(a, _consts[59]))
	if af == q {
		goto Z
	}
	r = af
aa:
	if r != 0 {
		goto ab
	}
ac:
	k = r
h:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if bo == 1 {
		goto ad
	}
ae:
	if k == 0 {
		goto af
	}
	ai = k + 328
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bu
ah:
	c = g
	u = k
	l = aj
	goto e
Z:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	if H == 0 {
		k = q
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if ag == 0 {
		k = q
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	r = bm
	goto aa
ab:
	bn = *(*int32)(unsafe.Add(a, _consts[68]))
	if bn == 0 {
		J = r
		al = g
		am = q
		goto D
	}
	goto ac
ad:
	bp = *(*int32)(unsafe.Add(a, _consts[69]))
	ah = bp + 616
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bq != 0 {
		ai = ah
		goto ag
	}
	goto ae
af:
	br = *(*int32)(unsafe.Add(a, _consts[69]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+32)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+328)))
	aj = bt
	goto ah
y:
	bw = *(*int32)(unsafe.Add(a, _consts[53]))
	t = bw
	goto z
A:
	m.StepsLeft = b - 1
	Fn5036(m, t, 25235119, 0)
	a = m.M
	b = m.StepsLeft
	ak = 1
	by = m.G1
	if by == ak {
		y = t
		z = s
		A = e
		B = ak
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	an = J
	goto F
G:
	m.StepsLeft = b - 1
	bD = Fn5763(m, l, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		y = l
		z = c
		A = u
		B = 2
		goto a
	}
	v = bD
	goto H
I:
	if v != 10 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 0
	bH = m.G0
	K = bH - 16
	if c == n {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&31 != 20 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = bJ
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = bG
	goto J
ai:
	m.G0 = f + 16
	m.StepsLeft = b
	return v
b:
	if 44799 < uint32(c) {
		goto aj
	}
	ao = 8
ak:
	w = int32(uint32(c) >> (uint(ao) % 32))
	if w == 0 {
		P = n
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bK) <= uint32(w) {
		P = n
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	ap = L + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bL&1 == 0 {
		goto al
	}
	N = ap
am:
	aq = int32(uint32(w) >> 9)
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bN) <= uint32(aq) {
		x = n
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = *(*int32)(unsafe.Add(a, uint32(bO+aq<<2)))
	if O == 0 {
		x = n
		goto k
	}
	ar = O + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bP&1 == 0 {
		goto an
	}
	as = ar
ao:
	x = as + w&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = K + 12
	if x == 0 {
		goto ap
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x+4)))
	P = bR
j:
	Q = P
	goto i
aj:
	ao = 12
	goto ak
al:
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	N = bM
	goto am
an:
	bQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bQ
	goto ao
ap:
	Q = 0
	goto i
K:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25386542, f)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = R
		z = c
		A = u
		B = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5922(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, o, af, ag, ah, d, i, z, ai, aj, ak int32
	var al, am, an, ao, A, ap, aq, B, C, ar, as, D, h, f, at, e int32
	var au, p, av, E, aw, ax, F, ay, G, q, az, H, aA, aB, I, J int32
	var K, aC, aD, aE, r, L, aF, N, O, aG, P, b, aH, s, Q, aI int32
	var R, S, aJ, T, c, aK, t, aL, U, V, aM, aN, aO, aP, aQ, k int32
	var aR, aS, aT, aU, u, v, l, W, aV, aW, aX, aY, aZ, a0, a1, X int32
	var a2, a3, w, x, a4, Y, a5, a6, a7, a8, a9, ba, bb, bc, bd, n int32
	var be, bf, bg, bh, bi, Z, bj, bk, bl, bm, bn, bo, bp, bq, y, br int32
	var bs, bt int32
	var bu, bv, bw, bx int64
	_ = a5
	j = 0
	aa = m.G1
	if aa == 2 {
		goto i
	}
	d = l0
	i = l1
	z = j
j:
	ai = m.G1
	if ai == 2 {
		goto k
	}
	A = j
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	D = j
	h = z
	f = j
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	t = d
p:
	aL = m.G1
	U = 0
	if base.B2i32(aL == U)|base.B2i32(A == U) != 0 {
		goto q
	}
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
c:
	bk = m.G1
	if bk == 0 {
		goto t
	}
u:
	m.StepsLeft = g
	return
i:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = af
	i = ag
	z = ah
	goto j
v:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	m.StepsLeft = g
	return
k:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	A = ao
	goto l
m:
	aq = m.G0
	B = aq - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ar = *(*int32)(unsafe.Add(a, uint32(C+36)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	D = base.B2i32(ar != as)
	h = B
	f = C
	goto n
o:
	if D != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if au != 0 {
		goto w
	}
x:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G&32 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bw = *(*int64)(unsafe.Add(a, uint32(q+8)))
	az = *(*int32)(unsafe.Add(a, uint32(q+4)))
	H = base.I32_wrap_i64(int64(uint64(bw*base.I64_extend_i32_u(e-az)) >> 48))
	aA = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(H)>>3)&8188+1084)))
	if int32(uint32(aA)>>(uint(H)%32))&1 != 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	I = base.I32_wrap_i64(int64(uint64(bx*base.I64_extend_i32_u(d-aB)) >> 48))
	J = int32(1) << (uint(I) % 32)
	K = f + int32(uint32(I)>>5)<<2
	aC = *(*int32)(unsafe.Add(a, uint32(K+1084)))
	if J&aC != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K+572)))
	if J&aD|G&256 != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aE & 31
y:
	switch L {
	case 0:
		P = 25320054
		goto e
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	case 12:
		goto K
	case 13:
		goto L
	case 14:
		goto M
	case 15:
		goto N
	default:
	case 17:
		goto O
	case 18:
		goto P
	case 19:
		goto Q
	case 20:
		goto R
	case 21:
		goto S
	case 22:
		goto T
	case 26:
		goto U
	case 28:
		goto V
	case 29:
		goto W
	case 30:
		goto X
	}
	b = 25226791
a:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aH & 31
Y:
	switch Q {
	case 0:
		T = 25320054
		goto g
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 7:
		goto af
	case 8:
		goto ag
	case 9:
		goto ah
	case 10:
		goto ai
	case 11:
		goto aj
	case 12:
		goto ak
	case 13:
		goto al
	case 14:
		goto am
	case 15:
		goto an
	default:
	case 17:
		goto ao
	case 18:
		goto ap
	case 19:
		goto aq
	case 20:
		goto ar
	case 21:
		goto as
	case 22:
		goto at
	case 26:
		goto au
	case 28:
		goto av
	case 29:
		goto aw
	case 30:
		goto ax
	}
	c = 25226791
b:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	aK = *(*int32)(unsafe.Add(a, _consts[73]))
	t = aK
	goto p
w:
	p = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bu = *(*int64)(unsafe.Add(a, uint32(p+8)))
	av = *(*int32)(unsafe.Add(a, uint32(p+4)))
	E = base.I32_wrap_i64(int64(uint64(bu*base.I64_extend_i32_u(e-av)) >> 48))
	aw = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(E)>>3)&8188+1340)))
	if int32(uint32(aw)>>(uint(E)%32))&1 != 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(f+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = base.I32_wrap_i64(int64(uint64(bv*base.I64_extend_i32_u(d-ax)) >> 48))
	ay = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(F)>>3)&8188+1340)))
	if int32(uint32(ay)>>(uint(F)%32))&1 != 0 {
		goto c
	}
	goto x
e:
	b = P
	goto a
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[74])))
	P = aG
	goto e
d:
	r = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(r) <= 5)&(int32(base.Ui32(int32(43))>>(uint(r)%32))&1) != 0 {
		goto ay
	}
	L = e&1 | 20
	goto y
K:
	if e == 0 {
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	N = *(*int32)(unsafe.Add(a, uint32(aF&-2)))
	if N != 0 {
		goto aA
	}
	O = 25327999
aB:
	b = O
	goto a
W:
	b = 25320900
	goto a
X:
	b = 25326554
	goto a
V:
	b = 25308439
	goto a
U:
	b = 25312927
	goto a
T:
	b = 25318768
	goto a
S:
	b = 25315441
	goto a
R:
	b = 25315671
	goto a
Q:
	b = 25319658
	goto a
P:
	b = 25319289
	goto a
O:
	b = 25316035
	goto a
N:
	b = 25316761
	goto a
M:
	b = 25304426
	goto a
L:
	b = 25317523
	goto a
J:
	b = 25320608
	goto a
I:
	b = 25315450
	goto a
H:
	b = 25307402
	goto a
G:
	b = 25317491
	goto a
F:
	b = 25304136
	goto a
E:
	b = 25312610
	goto a
D:
	b = 25317903
	goto a
C:
	b = 25307542
	goto a
B:
	b = 25320531
	goto a
A:
	b = 25308383
	goto a
z:
	b = 25307526
	goto a
az:
	b = 25327999
	goto a
aA:
	O = N
	goto aB
g:
	c = T
	goto b
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[74])))
	T = aJ
	goto g
f:
	s = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(s) <= 5)&(int32(base.Ui32(int32(43))>>(uint(s)%32))&1) != 0 {
		goto aC
	}
	Q = d&1 | 20
	goto Y
ak:
	if d == 0 {
		goto aD
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = *(*int32)(unsafe.Add(a, uint32(aI&-2)))
	if R != 0 {
		goto aE
	}
	S = 25327999
aF:
	c = S
	goto b
aw:
	c = 25320900
	goto b
ax:
	c = 25326554
	goto b
av:
	c = 25308439
	goto b
au:
	c = 25312927
	goto b
at:
	c = 25318768
	goto b
as:
	c = 25315441
	goto b
ar:
	c = 25315671
	goto b
aq:
	c = 25319658
	goto b
ap:
	c = 25319289
	goto b
ao:
	c = 25316035
	goto b
an:
	c = 25316761
	goto b
am:
	c = 25304426
	goto b
al:
	c = 25317523
	goto b
aj:
	c = 25320608
	goto b
ai:
	c = 25315450
	goto b
ah:
	c = 25307402
	goto b
ag:
	c = 25317491
	goto b
af:
	c = 25304136
	goto b
ae:
	c = 25312610
	goto b
ad:
	c = 25317903
	goto b
ac:
	c = 25307542
	goto b
ab:
	c = 25320531
	goto b
aa:
	c = 25308383
	goto b
Z:
	c = 25307526
	goto b
aD:
	c = 25327999
	goto b
aE:
	S = R
	goto aF
q:
	V = 0
	aM = m.G1
	if aM == 2 {
		goto aG
	}
	u = t
	v = 25390529
	l = h
	W = V
aH:
	aV = m.G1
	if aV == 2 {
		goto aI
	}
	X = V
aJ:
	a2 = m.G1
	if a2 == 0 {
		goto aK
	}
	x = W
aL:
	a4 = m.G1
	Y = 0
	if base.B2i32(a4 == Y)|base.B2i32(X == Y) != 0 {
		goto aM
	}
aN:
	a7 = m.G1
	if a7 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G1
	if bh == 1 {
		goto v
	}
	goto r
aG:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = aR
	v = aS
	l = aT
	W = aU
	goto aH
aP:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	goto h
aI:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	X = a1
	goto aJ
aK:
	a3 = m.G0
	w = a3 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	x = w
	goto aL
aM:
	m.StepsLeft = g - 1
	a5 = Fn12397(m, u, v, l)
	a = m.M
	g = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto aP
	}
	goto aN
aO:
	m.G0 = x + 16
	goto h
s:
	Z = i + 8
	bj = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bj + 1
	goto c
t:
	m.G0 = h + 16
	goto u
}
func Fn6117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bC, bD, bE, bF, bG, v, bH, bI, bJ, bK, ay, Y, o, p, bL int32
	var bM, bN, bO, bP, bQ, bR, c, bS, bT, w, i, x, bU, az, Z, bV int32
	var bW, bX, bY, bZ, aA, b0, b1, y, aB, b2, b3, b4, b5, b6, b7, b8 int32
	var aC, b9, aD, j, aE, ca, cb, cc, aF, cd, ce, aa, cf, aG, cg, ch int32
	var ci, cj, ck, cl, cm, aH, cn, co, cp, aI, cq, aJ, cr, cs, z, ct int32
	var cu, aK, cv, n, cw, ab, cx, cy, cz, cA, cB, aL, cC, cD, ac, aM int32
	var cE, ad, cF, cG, cH, cI, cJ, cK, cL, cM, aN, cN, cO, ae, cP, aO int32
	var cQ, cR, af, cS, cT, cU, cV, cW, cX, aP, cY, cZ, c0, aQ, c1, k int32
	var c2, c3, A, c4, B, c5, q, c6, c7, c8, c9, da, C, db, dc, dd int32
	var de, D, aR, aS, aT, df, dg, dh, di, dj, dk, dl, aU, dm, dn, ag int32
	var aV, aW, aX, aY, aZ, do, E, dp, a0, F, a1, G, dq, a2, dr, a3 int32
	var a4, a5, a6, a7, ds, ah, ai, dt, a8, aj, du, dv, dw, dx, dy, dz int32
	var dA, dB, H, dC, dD, dE, dF, I, dG, r, dH, dI, dJ, dK, dL, dM int32
	var dN, l, dO, dP, dQ, dR, dS, dT, dU, dV, a9, dW, dX, ba, ak, dY int32
	var al, bb, am, an, dZ, bc, d0, bd, s, d1, d2, d3, d4, d5, be, d6 int32
	var d7, d8, d9, ea, ao, eb, t, ec, ed, J, ee, ef, eg, eh, ei, K int32
	var ej, ek, el, em, L, ap, aq, ar, en, eo, ep, eq, er, es, et, as int32
	var eu, ev, N, ew, bf, bg, ex, ey, u, ez, eA, eB, eC, at, au, av int32
	var eD, eE, bh, eF, bi, eG, bj, bk, bl, bm, bn, eH, eI, eJ, eK, eL int32
	var eM, O, eN, eO, eP, bo, eQ, bp, P, eR, eS, d, eT, bq, eU, eV int32
	var aw, eW, br, eX, Q, eY, eZ, e0, R, e1, ax, e2, e3, S, e4, bs int32
	var e5, e6, e7, e8, e9, bt, fa, fb, T, bu, fc, fd, fe, ff, fg, fh int32
	var fi, bv, fj, fk, U, V, fl, bw, fm, fn, bx, fo, fp, fq, fr, fs int32
	var ft, fu, by, fv, fw, fx, bz, fy, bA, bB, fz, e, f, g, h, fA int32
	var fB, fC, fD, fE, fF, W, fG, fH, fI int32
	X = 0
	bC = m.G1
	if bC == 2 {
		goto p
	}
	ay = l0
	Y = l1
	o = X
	p = X
q:
	bL = m.G1
	if bL == 2 {
		goto r
	}
	c = X
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	i = ay
	x = Y
u:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(c == az) != 0 {
		goto v
	}
	aJ = x
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	z = aJ
y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
	n = z
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
	k = p
C:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	A = o
E:
	c4 = m.G1
	if c4 == 0 {
		goto F
	}
	B = A
G:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
I:
	I = B
J:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(c == 4) != 0 {
		goto K
	}
	t = n
L:
	ec = m.G1
	if ec|t != 0 {
		goto M
	}
	P = 2
N:
	eR = m.G1
	if eR == 0 {
		goto O
	}
	Q = t
P:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
	R = k
R:
	e1 = m.G1
	if e1 != 0 {
		goto S
	}
	ax = base.B2i32(R == 2)
T:
	e2 = m.G1
	if e2 == 0 {
		goto U
	}
	S = Q
V:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(c == 7) != 0 {
		goto W
	}
	bA = S
X:
	bB = bA
Y:
	fz = m.G1
	if fz == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = bH
	Y = bK
	o = bI
	p = bJ
	goto q
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = h
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = g
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	m.StepsLeft = b
	return 0
r:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c = bR
	goto s
t:
	bT = m.G0
	w = bT - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	i = w
	x = w + 8
	goto u
v:
	Z = 0
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	y = x
	aB = Z
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	aC = Z
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	j = aB
	aE = Z
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
ah:
	cc = m.G1
	aF = 0
	if base.B2i32(cc == aF)|base.B2i32(aC == aF) != 0 {
		goto ai
	}
	aa = j
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
al:
	aG = aa
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		e = x
		f = o
		g = p
		h = 0
		goto a
	}
	aJ = aI
	goto w
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	y = b0
	aB = b1
	goto ab
ao:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = j
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aI = 0
	goto d
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aC = b8
	goto ad
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	j = aD
	aE = base.B2i32(aD == 0)
	goto af
ag:
	if aE != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if cb&31 == 5 {
		aG = j
		goto am
	}
e:
	goto ah
ai:
	m.StepsLeft = b - 1
	cd = Fn7622(m, j, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ao
	}
	aa = cd
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	goto al
an:
	aI = aG
	goto d
x:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = cs
	goto y
z:
	m.StepsLeft = b - 1
	cu = Fn6151(m, z, 25268613)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cv = m.G1
	if cv == aK {
		e = z
		f = o
		g = p
		h = aK
		goto a
	}
	n = cu
	goto A
B:
	ab = 0
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	ac = ab
	aM = ab
aq:
	cE = m.G1
	if cE != 0 {
		goto ar
	}
	ad = 0
as:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto at
	}
	aN = ab
au:
	if base.B2i32(cF == 0)|base.B2i32(aN == 0) != 0 {
		goto av
	}
	ae = ac
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		e = n
		f = o
		g = p
		h = 2
		goto a
	}
	k = aQ
	goto C
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aL)))
	cD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ac = cD
	aM = cC
	goto aq
ay:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ad
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ac
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	aQ = 0
	goto f
ar:
	ad = aM
	goto as
at:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aN = cM
	goto au
av:
	m.StepsLeft = b - 1
	cN = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto ay
	}
	ae = cN
	goto aw
ax:
	if ae < 0 {
		af = ad
		goto g
	}
	aO = ae & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[54]))
	if cQ <= aO {
		af = 0
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[55])))
	af = cR
g:
	aQ = af
	goto f
D:
	c3 = *(*int32)(unsafe.Add(a, _consts[59]))
	A = c3
	goto E
F:
	if A != 0 {
		I = A
		goto J
	}
	B = i + 12
	goto G
H:
	q = 0
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	D = B
	aR = q
	aS = q
	aT = q
aA:
	df = m.G1
	if df == 2 {
		goto aB
	}
	aU = q
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	a0 = q
	F = aR
	a1 = aS
	G = aT
aE:
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	ai = a1
aG:
	dt = m.G1
	a8 = 0
	if base.B2i32(dt == a8)|base.B2i32(aU == a8) != 0 {
		goto aH
	}
h:
	dv = m.G1
	if dv == 0 {
		goto aI
	}
i:
	dF = m.G1
	if dF == 1 {
		e = n
		f = B
		g = k
		h = 3
		goto a
	}
	goto I
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	de = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = db
	aR = de
	aS = dc
	aT = dd
	goto aA
aJ:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aj
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	goto i
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aU = dl
	goto aC
aD:
	dn = m.G0
	ag = dn - 16
	m.G0 = ag
	aV = *(*int32)(unsafe.Add(a, _consts[69]))
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	if aW != 0 {
		E = aW
		goto j
	}
	m.StepsLeft = b - 1
	aX = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		E = aY
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	E = do
j:
	dp = *(*int32)(unsafe.Add(a, uint32(aV+44)))
	a0 = base.B2i32(E != dp)
	F = ag
	a1 = E
	G = aV
	goto aE
aF:
	if a0 == 0 {
		goto aK
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a4 != 0 {
		ah = a4
		goto k
	}
	m.StepsLeft = b - 1
	a5 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if a7 == a6 {
		ah = a6
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ah = ds
k:
	ai = ah
	goto aG
aK:
	a2 = G + 48
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = dr + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	goto h
aH:
	aj = 0
	m.StepsLeft = b - 1
	Fn11437(m, ai, G, aj, aj, D)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aJ
	}
	goto h
aI:
	m.G0 = F + 16
	goto i
K:
	r = 0
	dH = m.G1
	if dH == 2 {
		goto aL
	}
	l = n
aM:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aN
	}
	a9 = r
aO:
	if base.B2i32(dO == 0)|base.B2i32(a9 == 0) != 0 {
		goto aP
	}
aQ:
	dX = m.G1
	if dX == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eb = m.G1
	if eb == 1 {
		e = n
		f = I
		g = k
		h = 4
		goto a
	}
	t = ao
	goto L
aL:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	l = dN
	goto aM
aS:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + be
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = l
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + be
	ao = 0
	goto c
aN:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	a9 = dV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aS
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	ba = Fn12668(m, l, 61)
	a = m.M
	b = m.StepsLeft
	if l == ba {
		goto aT
	}
	ak = ba - l
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ak+l))))
	if dY != 0 {
		s = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[75]))
	if al == 0 {
		s = r
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	if bb == 0 {
		s = r
		goto b
	}
	am = bb
	an = al + 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dZ = Fn12678(m, l, am, ak)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto aV
	}
aW:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if bd != 0 {
		am = bd
		an = an + 4
		goto aU
	}
	s = r
b:
	ao = s
	goto c
aT:
	ao = 0
	goto c
aX:
	s = bc + 1
	goto b
aV:
	bc = am + ak
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if d0 == 61 {
		goto aX
	}
	goto aW
M:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(c == 5) != 0 {
		goto aY
	}
	bp = I
aZ:
	P = bp
	goto N
aY:
	J = 0
	ee = m.G1
	if ee == 2 {
		goto a0
	}
	L = t
	ap = J
	aq = J
	ar = J
a1:
	en = m.G1
	if en == 2 {
		goto a2
	}
	as = J
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	N = L
a5:
	ew = m.G1
	bf = 0
	if base.B2i32(ew == bf)|base.B2i32(as == bf) != 0 {
		goto a6
	}
a7:
	ey = m.G1
	if ey == 0 {
		goto a8
	}
	u = N
a9:
	ez = m.G1
	if ez == 0 {
		goto ba
	}
	at = ap
	au = aq
	av = ar
bb:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(as == 1) != 0 {
		goto bc
	}
	bi = u
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		e = t
		f = I
		g = k
		h = 5
		goto a
	}
	bp = bo
	goto aZ
a0:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	ek = *(*int32)(unsafe.Add(a, uint32(K)+4))
	el = *(*int32)(unsafe.Add(a, uint32(K)+8))
	em = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ej
	ap = em
	aq = ek
	ar = el
	goto a1
m:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bn
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bk
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bo = 0
	goto l
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	as = et
	goto a3
a4:
	if L != 0 {
		u = L
		goto a9
	}
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ev
	goto a5
a6:
	bg = 0
	m.StepsLeft = b - 1
	Fn5036(m, N, 25235067, bg)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bj = N
		bk = ap
		bl = aq
		bm = ar
		bn = bg
		goto m
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	eA = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	eB = Fn12676(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eC = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	at = eB
	au = eC
	av = eA
	goto bb
bc:
	m.StepsLeft = b - 1
	eE = Fn9473(m, av, u, at, au)
	a = m.M
	b = m.StepsLeft
	bh = 1
	eF = m.G1
	if eF == bh {
		bj = u
		bk = at
		bl = au
		bm = av
		bn = bh
		goto m
	}
	bi = eE
	goto bd
be:
	bo = bi
	goto l
O:
	eS = *(*int32)(unsafe.Add(a, _consts[59]))
	if eS == 0 {
		goto bf
	}
bg:
	Q = 2
	goto P
bf:
	d = *(*int32)(unsafe.Add(a, _consts[69]))
	eT = *(*int32)(unsafe.Add(a, uint32(d+184)))
	bq = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if eT != bq {
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d+188)))
	eV = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if eU != eV {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10052(m, d, bq)
	a = m.M
	b = m.StepsLeft
n:
	aw = d + 48
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	br = eW - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = br
	*(*int32)(unsafe.Add(a, uint32(i+12))) = br
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eX == 0 {
		goto bh
	}
bi:
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto bi
Q:
	m.StepsLeft = b - 1
	eZ = Fn6025(m, P, k)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		e = Q
		f = P
		g = k
		h = 6
		goto a
	}
	R = eZ
	goto R
S:
	ax = P
	goto T
U:
	if ax != 0 {
		bB = Q
		goto Y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = e3
	goto V
W:
	bs = 0
	e5 = m.G1
	if e5 == 2 {
		goto bj
	}
	T = R
	bu = bs
bk:
	fc = m.G1
	if fc == 2 {
		goto bl
	}
	bv = bs
bm:
	fj = m.G1
	if fj == 0 {
		goto bn
	}
	V = bu
bo:
	fl = m.G1
	bw = 0
	if base.B2i32(fl == bw)|base.B2i32(bv == bw) != 0 {
		goto bp
	}
	bx = T
bq:
	fo = m.G1
	if fo == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fy = m.G1
	if fy == 1 {
		e = S
		f = ax
		g = R
		h = 7
		goto a
	}
	bA = bz
	goto X
bj:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(bt)))
	fb = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	T = fa
	bu = fb
	goto bk
bs:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = 0
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = V
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 8
	bz = 0
	goto o
bl:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bv = fi
	goto bm
bn:
	fk = m.G0
	U = fk - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	V = U
	goto bo
bp:
	m.StepsLeft = b - 1
	fm = Fn3966(m, 2, V)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bs
	}
	bx = fm
	goto bq
br:
	m.G0 = V + 16
	bz = bx
	goto o
Z:
	m.G0 = i + 16
	m.StepsLeft = b
	return bB
}
func Fn6284(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ay, az, aA, aB, aC, q, aD, aE, aF, aG, d, X, Y, f, aH int32
	var aI, aJ, aK, aL, aM, aN, g, aO, aP, Z, r, n, aQ, aa, ab, ac int32
	var F, s, ad, G, t, aR, ae, H, aS, aT, aU, aV, aW, af, aX, aY int32
	var ag, ah, aZ, a0, a1, a2, a3, a4, a5, ai, a6, a7, I, aj, J, K int32
	var a8, ak, a9, ba, bb, bc, bd, be, bf, bg, al, bh, bi, bj, bk, bl int32
	var bm, u, bn, am, bo, bp, c, v, bq, br, w, bs, L, bt, bu, bv int32
	var bw, bx, x, by, bz, bA, bB, y, N, O, P, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, an, ao, bK, bL, ap, bM, bN, bO, bP, bQ, bR, bS, z int32
	var bT, bU, bV, aq, bW, e, bX, h, bY, bZ, b0, ar, o, A, b1, as int32
	var Q, b2, at, R, S, B, b3, b4, b5, T, C, b6, b7, b8, au, D int32
	var U, V, b9, av, aw, ax, ca, cb, W, cc, cd, ce, i, j, k, l int32
	var cf, cg, ch, ci, cj, ck, E, cl, cm, cn int32
	p = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	d = l0
	X = p
	Y = p
	f = p
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	g = p
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	r = X
	n = Y
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	G = d
	t = r
o:
	aR = m.G1
	ae = 0
	if base.B2i32(aR == ae)|base.B2i32(g == ae) != 0 {
		goto p
	}
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	u = G
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	c = u
	v = t
c:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	w = v
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	e = w
z:
	bX = m.G1
	if bX != 0 {
		goto A
	}
	h = base.B2i32(e == 10)
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	S = c
	B = e
D:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	T = S
	C = B
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	au = T
J:
	D = au
	U = C
	V = h
d:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	av = D
	aw = U
	ax = V
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	W = av
N:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	ce = m.G1
	if ce == 0 {
		goto Q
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
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = aD
	X = aG
	Y = aE
	f = aF
	goto i
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = l
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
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
	g = aN
	goto k
l:
	aP = m.G0
	Z = aP - 16
	m.G0 = Z
	r = base.B2i32(d == 0)
	n = Z
	goto m
n:
	if r != 0 {
		c = d
		v = r
		goto c
	}
	aa = d & 3
	if aa != 0 {
		c = d
		v = aa
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = base.B2i32(ab&31 != 11)
	if ab&31 != 11 {
		c = d
		v = ac
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if F == 0 {
		av = F
		aw = ac
		ax = f
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ad = base.B2i32(0 <= s)
	if 0 <= s {
		D = s
		U = ad
		V = f
		goto d
	}
	G = s
	t = ad
	goto o
p:
	H = 0
	aS = m.G1
	if aS == 2 {
		goto R
	}
	ag = H
	ah = H
S:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	ai = H
U:
	a6 = m.G1
	if a6 == 0 {
		goto V
	}
	J = ag
	K = ah
W:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(ai == ak) != 0 {
		goto X
	}
Y:
	ba = m.G1
	if ba == 0 {
		goto Z
	}
e:
	bk = m.G1
	if bk == 1 {
		i = G
		j = t
		k = f
		l = 0
		goto a
	}
	goto q
R:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = aY
	ah = aX
	goto S
aa:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	goto e
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ai = a5
	goto U
V:
	a7 = m.G0
	I = a7 - 16
	m.G0 = I
	m.StepsLeft = b - 1
	aj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	J = aj
	K = I
	goto W
X:
	m.StepsLeft = b - 1
	Fn10145(m, J)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto aa
	}
	goto Y
Z:
	m.G0 = K + 16
	goto e
r:
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	u = bm
	goto s
t:
	m.StepsLeft = b - 1
	Fn5036(m, u, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bo = m.G1
	if bo == am {
		i = u
		j = t
		k = f
		l = am
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	br = *(*int32)(unsafe.Add(a, _consts[76]))
	w = br
	goto x
y:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto ab
	}
	y = c
	N = w
	O = L
	P = L
ac:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto ad
	}
	an = L
ae:
	if base.B2i32(bC == 0)|base.B2i32(an == 0) != 0 {
		goto af
	}
	ap = y
ag:
	bM = m.G1
	if bM == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		i = c
		j = w
		k = f
		l = 2
		goto a
	}
	e = aq
	goto z
ab:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = by
	N = bz
	O = bA
	P = bB
	goto ac
ai:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ao
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	aq = 0
	goto f
ad:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	an = bJ
	goto ae
af:
	ao = 0
	m.StepsLeft = b - 1
	bK = Fn10849(m, y, N, O, P, 10, ao)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ai
	}
	ap = bK
	goto ag
ah:
	aq = ap
	goto f
A:
	h = f
	goto B
C:
	if h == 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	o = c + 4
b:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A == 0 {
		goto ak
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if b1&8220 != 0 {
		goto al
	}
	at = A
am:
	R = at
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	S = R
	B = b0
	goto D
aj:
	bZ = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		T = bZ
		C = e
		goto H
	}
	D = e >> 1
	U = e
	V = h
	goto d
g:
	switch c {
	case 0:
		o = 28506244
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
	ar = 28507740
ar:
	o = ar
	goto b
ap:
	o = 28506240
	goto b
ao:
	o = 28506236
	goto b
aq:
	ar = 28506172
	goto ar
ak:
	R = 0
	goto an
al:
	as = A
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(as+20)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if b2&8220 != 0 {
		as = Q
		goto as
	}
	at = Q
	goto am
E:
	m.StepsLeft = b - 1
	Fn5036(m, B, 25235620, n)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = S
		j = B
		k = h
		l = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	b7 = Fn7407(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = T
		j = C
		k = h
		l = 4
		goto a
	}
	au = b7
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return D
M:
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	W = cb
	goto N
O:
	m.StepsLeft = b - 1
	Fn5036(m, W, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = W
		j = aw
		k = ax
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, q int32
	var r, G, k, P, l, Q, n, aI, aJ, aK, aL, aM, aN, aO, o, aP int32
	var R, S, g, h, p, aQ, T, aR, U, V, aS, aT, aU, aV, aW, H int32
	var aX, aY, aZ, s, I, W, a0, a1, a2, a3, a4, a5, a6, X, a7, a8 int32
	var J, a9, Y, Z, ba, bb, aa, bc, bd, be, bf, bg, bh, bi, K, bj int32
	var bk, bl, ab, bm, L, bn, t, bo, N, bp, bq, ac, br, u, bs, ad int32
	var bt, bu, bv, bw, bx, by, bz, d, bA, bB, bC, bD, bE, bF, bG, ae int32
	var bH, af, bI, bJ, bK, ag, bL, bM, ah, ai, bN, bO, bP, bQ, bR, bS int32
	var aj, bT, bU, bV, bW, bX, ak, bY, j, bZ, al, am, an, v, O, w int32
	var e, ao, b0, ap, b1, b2, aq, b3, x, b4, ar, b5, b6, as, b7, y int32
	var b8, at, au, b9, z, A, B, C, D, E, F, ca, cb, cc, cd, ce int32
	var cf, f, cg, ch, ci int32
	i = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	q = l0
	r = l1
	G = l2
	k = i
	P = i
	l = i
	Q = i
	n = i
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	o = i
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	g = G
	h = P
	p = Q
k:
	aQ = m.G1
	if g != 0 {
		goto l
	}
	T = 1
m:
	if T != 0 {
		goto n
	}
	u = q
o:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 2) != 0 {
		goto p
	}
	j = l
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	am = u
	an = g
	v = p
	O = n
s:
	w = am
	e = an
	ao = k
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	x = ao
v:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(o == 3) != 0 {
		goto w
	}
	as = x
x:
	b7 = m.G1
	if b7 == 0 {
		goto y
	}
	y = e
b:
	b8 = m.G1
	if b8 != 0 {
		goto z
	}
	at = 6
A:
	au = at
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = aA
	r = aH
	G = aB
	k = aC
	P = aD
	l = aE
	Q = aF
	n = aG
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 32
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
	o = aO
	goto i
j:
	R = m.G0
	S = R - 16
	m.G0 = S
	g = base.B2i32(G == 0)
	h = S
	p = R
	goto k
l:
	T = aQ
	goto m
n:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(o == U) != 0 {
		goto D
	}
	L = q
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	t = L
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
	ac = t
I:
	br = m.G1
	if br == 0 {
		y = g
		goto b
	}
	u = ac
	goto o
D:
	V = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	s = 25303260
	I = 5
	W = V
K:
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	X = V
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	J = W
O:
	a9 = m.G1
	Y = 0
	if base.B2i32(a9 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	aa = s
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		z = q
		A = g
		B = k
		C = l
		D = p
		E = n
		F = 0
		goto a
	}
	L = ab
	goto E
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	s = aX
	I = aY
	W = aZ
	goto K
S:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Z
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ab = 0
	goto c
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	X = a6
	goto M
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	J = a8
	goto O
P:
	Z = 0
	m.StepsLeft = b - 1
	ba = Fn9504(m, J, s, I, Z)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto S
	}
	aa = ba
	goto Q
R:
	ab = aa
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	t = h + 12
	goto G
H:
	N = 1
	m.StepsLeft = b - 1
	bp = Fn6334(m, N, t, r)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == N {
		z = t
		A = g
		B = k
		C = l
		D = p
		E = n
		F = N
		goto a
	}
	ac = bp
	goto I
p:
	ad = 0
	bt = m.G1
	if bt == 2 {
		goto T
	}
	d = u
U:
	bA = m.G1
	if bA == 2 {
		goto V
	}
	ae = ad
W:
	bH = m.G1
	if bH != 0 {
		goto X
	}
	af = base.B2i32(d == 0)
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
aa:
	bK = m.G1
	ag = 0
	if base.B2i32(bK == ag)|base.B2i32(ae == ag) != 0 {
		goto ab
	}
	ah = d
ac:
	ai = ah
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		z = u
		A = g
		B = k
		C = l
		D = p
		E = n
		F = 2
		goto a
	}
	j = ak
	goto q
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	d = bz
	goto U
af:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + aj
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = d
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aj
	ak = 0
	goto d
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto W
X:
	af = ad
	goto Y
Z:
	if af != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ&31 == 7 {
		ai = d
		goto ad
	}
e:
	goto aa
ab:
	m.StepsLeft = b - 1
	bL = Fn7625(m, d, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto af
	}
	ah = bL
	goto ac
ae:
	ak = ai
	goto d
r:
	if j == 2 {
		au = 0
		goto B
	}
	al = 0
	am = al
	an = al
	v = j + 12
	O = j + 20
	goto s
u:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if ap&8192 == 0 {
		goto ag
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(e) {
		y = e
		goto b
	}
	aq = v
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(w+aq)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b3
	x = h + 12
	goto v
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 <= e {
		y = e
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	aq = b2
	goto ah
w:
	ar = 1
	m.StepsLeft = b - 1
	b5 = Fn6334(m, ar, x, r)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == ar {
		z = w
		A = e
		B = x
		C = j
		D = v
		E = O
		F = 3
		goto a
	}
	as = b5
	goto x
y:
	w = w + 4
	e = e + 1
	ao = as
	goto t
z:
	at = y
	goto A
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return au
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a1, a2, a3, a4, a5, d, a6, a7, a8, a9, ba, bb, bc, z, A int32
	var c, al, B, C, D, bd, be, bf, bg, bh, bi, bj, h, bk, bl, am int32
	var L, an, bm, bn, q, bo, ao, bp, ap, bq, br, E, bs, bt, aq, e int32
	var ar, N, O, bu, bv, r, bw, as, bx, by, at, bz, P, bA, F, bB int32
	var bC, bD, bE, au, Q, av, bF, bG, i, j, bH, aw, bI, bJ, bK, bL int32
	var bM, k, bN, bO, bP, bQ, bR, bS, R, G, s, S, T, ax, bT, bU int32
	var bV, bW, bX, bY, bZ, U, b0, b1, f, ay, H, V, t, b2, az, W int32
	var b3, aA, aB, b4, b5, X, b6, aC, Y, Z, b7, b8, aD, b9, aE, ca int32
	var aF, aG, aH, aI, cb, cc, cd, ce, cf, cg, l, ch, ci, cj, aJ, ck int32
	var aa, cl, aK, cm, aL, cn, aM, ab, co, cp, cq, I, cr, aN, cs, aO int32
	var aP, aQ, aR, ct, cu, ac, aS, cv, aT, cw, cx, J, cy, aU, ad, cz int32
	var ae, cA, cB, cC, cD, cE, n, cF, cG, cH, cI, cJ, cK, K, af, ag int32
	var ah, ai, aV, cL, cM, cN, cO, cP, cQ, cR, aW, cS, cT, aj, cU, aX int32
	var cV, cW, aY, cX, cY, cZ, c0, c1, c2, c3, o, c4, c5, c6, aZ, c7 int32
	var a0, ak, c8, u, v, w, x, y, c9, da, db, dc, dd, de, g, df int32
	var dg, dh int32
	p = 0
	a1 = m.G1
	if a1 == 2 {
		goto f
	}
	z = l0
	A = l1
	c = l2
	al = p
	B = p
	C = p
	D = p
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	h = p
i:
	bk = m.G1
	if bk == 0 {
		goto j
	}
	q = al
k:
	bo = m.G1
	if q != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	aO = q
	aP = B
	aQ = C
	aR = D
o:
	ct = m.G1
	if ct == 0 {
		goto p
	}
	ad = aO
q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 4) != 0 {
		goto r
	}
	a0 = c
s:
	ak = a0
b:
	c8 = m.G1
	if c8 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 28
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = a6
	A = bc
	c = a7
	al = a8
	B = a9
	C = ba
	D = bb
	goto g
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 28
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	h = bj
	goto i
j:
	bl = m.G0
	am = 16
	L = bl - am
	m.G0 = L
	m.StepsLeft = b - 1
	an = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	bm = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	bn = Fn10781(m, bm)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + am
	q = base.B2i32(base.B2i32(bn != 0) == 0)
	goto k
l:
	ao = bo
	goto m
n:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(h == ap) != 0 {
		goto u
	}
	E = q
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	aq = E
	e = B
x:
	ar = aq
	N = C
	O = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if bu == 0 {
		goto z
	}
	r = ar
A:
	bw = m.G1
	if r != 0 {
		goto B
	}
	as = 1
C:
	if as != 0 {
		goto D
	}
	F = r
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	i = N
	j = O
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	aa = F
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
	ab = aa
K:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	I = ab
M:
	cr = m.G1
	if I != 0 {
		goto N
	}
	aN = 1
O:
	if aN == 0 {
		ar = I
		N = i
		O = j
		goto y
	}
	cs = m.G1
	if cs == 0 {
		ak = c
		goto b
	}
	aO = I
	aP = e
	aQ = i
	aR = j
	goto o
u:
	m.StepsLeft = b - 1
	bq = Fn6354(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		u = q
		v = B
		w = C
		x = D
		y = 0
		goto a
	}
	E = bq
	goto v
w:
	bt = base.B2i32(E == 0)
	if E == 0 {
		ak = c
		goto b
	}
	aq = bt
	e = c + 20
	goto x
z:
	bv = *(*int32)(unsafe.Add(a, _consts[77]))
	r = bv
	goto A
B:
	as = bw
	goto C
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	P = r
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
S:
	F = P
	goto E
P:
	m.StepsLeft = b - 1
	by = Fn9946(m, 25266254, 9)
	a = m.M
	b = m.StepsLeft
	at = 1
	bz = m.G1
	if bz == at {
		u = r
		v = e
		w = N
		x = O
		y = at
		goto a
	}
	P = by
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[77])) = P
	goto S
F:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bE = m.G0
	au = 16
	Q = bE - au
	m.G0 = Q
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	bF = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bG = Fn10780(m, bF)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + au
	i = bG
	j = bD
	goto G
H:
	aw = 0
	bI = m.G1
	if bI == 2 {
		goto T
	}
	R = j
	G = F
	s = 3282
	S = c
	T = i
	ax = aw
U:
	bT = m.G1
	if bT == 2 {
		goto V
	}
	U = aw
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	H = R
	V = T
	t = ax
Y:
	b2 = m.G1
	if H != 0 {
		goto Z
	}
	az = 1
aa:
	W = 0
	b3 = m.G1
	if base.B2i32(b3 == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	aA = W
ac:
	if aA != 0 {
		goto ad
	}
	X = V
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aE = s
ai:
	ca = m.G1
	if ca == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		u = F
		v = e
		w = i
		x = j
		y = 2
		goto a
	}
	aa = aJ
	goto I
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	R = bN
	G = bO
	s = bP
	S = bQ
	T = bR
	ax = bS
	goto U
d:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aI
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	aJ = 0
	goto c
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	U = bZ
	goto W
X:
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	ay = 0
	H = base.B2i32(s == ay)
	V = ay
	t = f
	goto Y
Z:
	az = b2
	goto aa
ab:
	aA = az
	goto ac
ad:
	aB = 0
	m.StepsLeft = b - 1
	b4 = Fn8050(m, s, S, aB, -1)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aF = H
		aG = G
		aH = V
		aI = aB
		goto d
	}
	X = b4
	goto ae
af:
	aC = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aC
	Y = t + 8
	Z = aC
	goto ag
ah:
	m.StepsLeft = b - 1
	b8 = Fn11041(m, 5019, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b9 = m.G1
	if b9 == aD {
		aF = Y
		aG = Z
		aH = X
		aI = aD
		goto d
	}
	aE = b8
	goto ai
aj:
	m.G0 = t + 32
	aJ = aE
	goto c
J:
	aK = base.B2i32(aa == 10)
	if aK == 0 {
		goto ak
	}
	aM = aK
al:
	ab = aM
	goto K
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = cm + 41
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cn)
	aM = aL
	goto al
L:
	m.StepsLeft = b - 1
	cp = Fn6354(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		u = ab
		v = e
		w = i
		x = j
		y = 3
		goto a
	}
	I = cp
	goto M
N:
	aN = cr
	goto O
p:
	cu = m.G0
	ac = cu - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn10805(m, cv)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cy = Fn9954(m, J)
	a = m.M
	b = m.StepsLeft
	aU = cy
ap:
	ad = aU
	goto q
am:
	cw = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+32)))
	J = cx
	goto an
ao:
	aU = J<<8 | 14
	goto ap
r:
	ae = 0
	cA = m.G1
	if cA == 2 {
		goto aq
	}
	K = c
	af = ad
	ag = z
	ah = A
	ai = ae
	aV = ae
ar:
	cL = m.G1
	if cL == 2 {
		goto as
	}
	aW = ae
at:
	cS = m.G1
	if cS == 0 {
		goto au
	}
	aj = aV
av:
	cU = m.G1
	aX = 0
	if base.B2i32(cU == aX)|base.B2i32(aW == aX) != 0 {
		goto aw
	}
	aY = K
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
		u = ad
		v = aP
		w = aQ
		x = aR
		y = 4
		goto a
	}
	a0 = aZ
	goto s
aq:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	K = cF
	af = cG
	ag = cH
	ah = cI
	ai = cJ
	aV = cK
	goto ar
az:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aj
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 24
	aZ = 0
	goto e
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aW = cR
	goto at
au:
	m.StepsLeft = b - 1
	cT = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	aj = cT
	goto av
aw:
	m.StepsLeft = b - 1
	cV = Fn4870(m, K, af, ag, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto az
	}
	aY = cV
	goto ax
ay:
	aZ = aY
	goto e
t:
	m.StepsLeft = b
	return ak
}
func Fn6586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aK, aL, aM, aN, aO, A, aP, aQ, aR, g, B, U, aS, aT, aU int32
	var aV, aW, aX, aY, d, aZ, a0, C, a1, a2, h, c, V, a3, a4, W int32
	var a5, a6, s, a7, X, Y, o, Z, a8, t, a9, D, ba, bb, bc, bd int32
	var be, aa, bf, bg, u, ab, bh, bi, bj, bk, bl, bm, bn, ac, bo, ad int32
	var e, ae, bp, bq, br, af, bs, bt, E, bu, ag, bv, bw, bx, by, bz int32
	var bA, bB, ah, bC, bD, bE, ai, aj, bF, ak, bG, bH, al, F, am, bI int32
	var bJ, v, bK, bL, an, w, p, bM, G, bN, bO, bP, bQ, bR, i, bS int32
	var bT, bU, bV, bW, bX, H, I, J, x, ao, ap, bY, bZ, b0, b1, b2 int32
	var b3, b4, aq, b5, b6, K, ar, L, N, b7, as, b8, b9, at, ca, cb int32
	var cc, cd, ce, cf, cg, j, ch, ci, cj, au, ck, O, cl, q, av, cm int32
	var cn, y, co, aw, cp, cq, cr, cs, ct, ax, cu, cv, f, ay, cw, cx int32
	var cy, cz, cA, cB, cC, az, cD, cE, P, cF, cG, Q, cH, aA, aB, cI int32
	var cJ, aC, aD, cK, cL, cM, cN, cO, cP, cQ, aE, cR, cS, cT, aF, cU int32
	var r, cV, cW, cX, cY, aG, R, aH, cZ, aI, aJ, c0, c1, S, c2, c3 int32
	var c4, k, l, n, c5, c6, c7, c8, c9, da, T, db, dc, dd int32
	z = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	g = l0
	B = l1
	U = z
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = z
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	h = B
	c = U
	V = z
k:
	a3 = m.G1
	if a3|V == 0 {
		goto l
	}
	a4 = m.G1
	W = 0
	if base.B2i32(a4 == W)|base.B2i32(d == W) != 0 {
		goto m
	}
	s = h
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	Y = s
p:
	o = g
	Z = Y
q:
	a8 = m.G1
	if a8 != 0 {
		goto r
	}
	t = c + 28
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	ak = t
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	v = ak
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	w = o
	p = v
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	O = w
A:
	cl = m.G1
	if cl == 0 {
		R = O
		aH = p
		goto B
	}
	q = O
	av = p
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	y = av
E:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	r = y
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	aG = q
K:
	R = aG
	aH = r
B:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	aI = R
	aJ = aH
M:
	c0 = m.G1
	if c0 == 0 {
		goto N
	}
	S = aI
O:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	c4 = m.G1
	if c4 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	g = aP
	B = aQ
	U = aR
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = n
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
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
	C = a0 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	a1 = *(*int32)(unsafe.Add(a, _consts[78]))
	a2 = *(*int32)(unsafe.Add(a, _consts[79]))
	h = a2
	c = C
	V = base.B2i32(a1 != g)
	goto k
l:
	o = h
	Z = h
	goto q
m:
	m.StepsLeft = b - 1
	a5 = Fn7609(m, g, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = g
		l = h
		n = 0
		goto a
	}
	s = a5
	goto n
o:
	X = base.B2i32(s&-3 == 0)
	if s&-3 == 0 {
		aI = g
		aJ = X
		goto M
	}
	Y = X
	goto p
r:
	t = Z
	goto s
t:
	D = 0
	ba = m.G1
	if ba == 2 {
		goto S
	}
	u = t
	ab = D
T:
	bh = m.G1
	if bh == 2 {
		goto U
	}
	ac = D
V:
	bo = m.G1
	if bo == 0 {
		goto W
	}
	e = ab
	ae = D
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
Z:
	br = m.G1
	af = 0
	if base.B2i32(br == af)|base.B2i32(ac == af) != 0 {
		goto aa
	}
	E = e
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
ad:
	ag = E
ae:
	bv = m.G1
	if bv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = 1
	bF = m.G1
	if bF == aj {
		k = o
		l = t
		n = aj
		goto a
	}
	ak = ai
	goto u
S:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u = bf
	ab = bg
	goto T
ag:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = e
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ai = 0
	goto b
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ac = bn
	goto V
W:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ad
	ae = base.B2i32(ad == 0)
	goto X
Y:
	if ae != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&31 == 5 {
		ag = e
		goto ae
	}
c:
	goto Z
aa:
	m.StepsLeft = b - 1
	bs = Fn7622(m, e, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ag
	}
	E = bs
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	goto ad
af:
	ai = ag
	goto b
v:
	bH = m.G0
	al = 16
	F = bH - al
	m.G0 = F
	m.StepsLeft = b - 1
	am = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	bI = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bJ = Fn10781(m, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + al
	v = base.B2i32(base.B2i32(bJ != 0) == 0)
	goto w
x:
	if v != 0 {
		q = o
		av = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL
	an = c + 8
	w = an
	p = an
	goto y
z:
	G = 0
	bN = m.G1
	if bN == 2 {
		goto ah
	}
	H = 3303
	I = w
	J = 3304
	x = p
	ao = G
	ap = G
ai:
	bY = m.G1
	if bY == 2 {
		goto aj
	}
	aq = G
ak:
	b5 = m.G1
	if b5 == 0 {
		goto al
	}
	L = ao
	N = ap
am:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(aq == as) != 0 {
		goto an
	}
	at = x
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ck = m.G1
	if ck == 1 {
		k = w
		l = p
		n = 2
		goto a
	}
	O = au
	goto A
ah:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = bS
	I = bT
	J = bU
	x = bV
	ao = bX
	ap = bW
	goto ai
aq:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	au = 0
	goto d
aj:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aq = b4
	goto ak
al:
	b6 = m.G0
	K = b6 - 16
	m.G0 = K
	m.StepsLeft = b - 1
	ar = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	L = ar
	N = K
	goto am
an:
	m.StepsLeft = b - 1
	b8 = Fn5253(m, L, H, I, J, x)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	at = b8
	goto ao
ap:
	m.G0 = N + 16
	au = at
	goto d
D:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = cn
	goto E
F:
	aw = 0
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	f = y
	ay = aw
as:
	cw = m.G1
	if cw == 2 {
		goto at
	}
	az = aw
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	P = ay
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	Q = P
ay:
	cH = m.G1
	aA = 0
	if base.B2i32(cH == aA)|base.B2i32(az == aA) != 0 {
		goto az
	}
	aC = f
aA:
	aD = aC
aB:
	cK = m.G1
	if cK == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cU = m.G1
	if cU == 1 {
		k = q
		l = y
		n = 3
		goto a
	}
	r = aF
	goto G
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ax)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f = cu
	ay = cv
	goto as
aD:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = f
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Q
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aF = 0
	goto e
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	az = cC
	goto au
av:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	P = base.B2i32(cE&18432 == 2048)
	goto aw
ax:
	if P != 0 {
		aD = f
		goto aB
	}
	m.StepsLeft = b - 1
	cG = Fn7579(m, f)
	a = m.M
	b = m.StepsLeft
	Q = cG
	goto ay
az:
	aB = 1
	m.StepsLeft = b - 1
	cI = Fn9480(m, Q, f, aB)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aB {
		goto aD
	}
	aC = cI
	goto aA
aC:
	aF = aD
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	goto I
J:
	m.StepsLeft = b - 1
	cX = Fn6582(m, q, r, 128)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = q
		l = r
		n = 4
		goto a
	}
	aG = cX
	goto K
L:
	m.G0 = c + 32
	m.StepsLeft = b
	return R
N:
	c1 = *(*int32)(unsafe.Add(a, _consts[53]))
	S = c1
	goto O
P:
	m.StepsLeft = b - 1
	Fn5036(m, S, 25376520, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = S
		l = aJ
		n = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn6781(m, g, k, i, L, j)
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
	aB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	p = az
	q = 8
	r = aA
	goto q
r:
	z = 1
	m.StepsLeft = b - 1
	aD = Fn6736(m, g, r, p, 7, z, c)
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
	aK = Fn6736(m, g, u, t, 16, U, A)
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
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ, c, h int32
	var f, I, ad, J, ae, a0, a1, a2, a3, a4, a5, a6, i, a7, af, ag int32
	var K, y, a8, ah, ai, a9, ba, bb, bc, bd, aj, be, bf, z, ak, bg int32
	var L, bh, bi, bj, bk, bl, bm, bn, bo, al, bp, bq, N, br, am, bs int32
	var bt, O, bu, bv, bw, bx, by, bz, an, bA, bB, bC, ao, bD, P, bE int32
	var ap, A, Q, bF, aq, bG, bH, bI, bJ, bK, bL, bM, n, bN, bO, bP int32
	var bQ, bR, bS, bT, ar, bU, bV, bW, as, at, R, bX, au, S, bY, bZ int32
	var av, b0, b1, b2, b3, b4, b5, aw, b6, b7, b8, b9, ca, ax, ay, cb int32
	var j, cc, az, B, cd, ce, cf, aA, cg, ch, ci, aB, o, cj, aC, k int32
	var l, ck, aD, aE, T, aF, aG, C, U, D, E, cl, V, cm, cn, co int32
	var cp, cq, p, cr, cs, ct, cu, cv, W, X, Y, Z, aa, cw, cx, cy int32
	var cz, cA, cB, cC, ab, cD, aH, cE, cF, d, cG, cH, cI, aI, cJ, aJ int32
	var cK, cL, aK, aL, cM, cN, cO, cP, cQ, cR, q, cS, cT, cU, aM, cV int32
	var r, cW, cX, cY, F, G, H, cZ, c0, c1, ac, c2, c3, c4, aN, c5 int32
	var s, t, u, v, w, c6, c7, c8, c9, da, db, g, dc, dd, de int32
	_ = ci
	x = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	c = l0
	h = l1
	f = l2
	I = l3
	ad = x
	J = x
	ae = x
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	i = x
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	K = ad
	y = ae
m:
	a8 = m.G1
	ah = 0
	if base.B2i32(a8 == ah)|base.B2i32(i == ah) != 0 {
		goto n
	}
	P = K
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	A = P
	Q = J
q:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	j = f
s:
	cc = m.G1
	if cc == 0 {
		goto t
	}
	U = j
	D = A
	E = Q
u:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	r = U
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	F = h
	G = D
	H = E
y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	ac = F
A:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aN = c
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aT
	h = aZ
	f = aU
	I = aV
	ad = aW
	J = aX
	ae = aY
	goto i
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = w
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 28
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
	af = m.G0
	ag = af - 16
	m.G0 = ag
	K = af
	y = ag
	goto m
n:
	ai = 0
	a9 = m.G1
	if a9 == 2 {
		goto E
	}
	z = f
	ak = ai
F:
	bg = m.G1
	if bg != 0 {
		goto G
	}
	L = 0
H:
	bh = m.G1
	bi = m.G1
	if bi == 2 {
		goto I
	}
	al = ai
J:
	if base.B2i32(bh == 0)|base.B2i32(al == 0) != 0 {
		goto K
	}
	N = z
L:
	br = m.G1
	if br == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		s = h
		t = f
		u = K
		v = J
		w = 0
		goto a
	}
	P = ao
	goto o
N:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(an))) = z
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = L
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	ao = 0
	goto c
E:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	z = be
	ak = bf
	goto F
G:
	L = ak
	goto H
I:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	al = bo
	goto J
K:
	m.StepsLeft = b - 1
	bp = Fn4561(m, z)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto N
	}
	N = bp
	goto L
M:
	if N < 0 {
		O = L
		goto d
	}
	am = N & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[54]))
	if bs <= am {
		O = 0
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(am<<4)+uint32(_consts[55])))
	O = bt
d:
	ao = O
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	ap = c + 108
	*(*int32)(unsafe.Add(a, uint32(ap))) = P
	A = c + 28
	Q = ap
	goto q
r:
	aq = 0
	bG = m.G1
	if bG == 2 {
		goto O
	}
	n = f
P:
	bN = m.G1
	if bN == 2 {
		goto Q
	}
	ar = aq
R:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto S
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	as = bW & 8
T:
	if as != 0 {
		goto U
	}
	at = 1
V:
	R = 0
	bX = m.G1
	if base.B2i32(bX == R)|base.B2i32(ar == R) != 0 {
		goto W
	}
	au = R
X:
	if au != 0 {
		goto Y
	}
	av = n
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = 1
	cb = m.G1
	if cb == ay {
		s = h
		t = f
		u = A
		v = Q
		w = ay
		goto a
	}
	j = ax
	goto s
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto P
ab:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + aw
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aw
	ax = 0
	goto e
Q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ar = bT
	goto R
S:
	as = aq
	goto T
U:
	at = bU
	goto V
W:
	au = at
	goto X
Y:
	S = 0
	m.StepsLeft = b - 1
	bY = Fn9480(m, S, n, S)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ab
	}
	av = bY
	goto Z
aa:
	ax = av
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	az = j + 16
	B = c + 8
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ce&32 != 0 {
		goto ac
	}
	aA = az
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(j+12)))
	m.StepsLeft = b - 1
	Fn12238(m, cd+8, aA, cg)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	ci = Fn11833(m, 25340018, 3, ch+40)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	cj = *(*int32)(unsafe.Add(a, uint32(o+108)))
	if uint32(cj) < 4 {
		C = -1
		goto b
	}
	aC = o + 104
	m.StepsLeft = b - 1
	Fn10150(m, aC)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	l = *(*int32)(unsafe.Add(a, uint32(o+100)))
	ck = base.B2i32(uint32(l) <= uint32(k))
	if ck == 0 {
		goto ae
	}
	aD = (k-l)>>2 + 1
af:
	aE = *(*int32)(unsafe.Add(a, uint32(o+108)))
	T = int32(uint32(aE) >> 2)
	if T != 0 {
		goto ag
	}
ah:
	if uint32(l) <= uint32(k) {
		goto ai
	}
	aG = (l - k) >> 2
aj:
	C = (T + 1073739776 - aG) << 2
b:
	*(*int32)(unsafe.Add(a, uint32(aB+28))) = C
	U = aB
	D = B
	E = c + 12
	goto u
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cf
	goto ad
ae:
	aD = (l - k) >> 2
	goto af
ag:
	aF = 0
	if uint32(aE) < 8196 {
		C = aF
		goto b
	}
	if uint32(T-2048) < uint32(aD) {
		C = aF
		goto b
	}
	goto ah
ai:
	aG = (k-l)>>2 + 1
	goto aj
v:
	V = 0
	cm = m.G1
	if cm == 2 {
		goto ak
	}
	W = h
	X = 3397
	Y = 3398
	Z = V
	aa = V
al:
	cw = m.G1
	if cw == 2 {
		goto am
	}
	ab = V
an:
	cD = m.G1
	aH = 0
	if base.B2i32(cD == aH)|base.B2i32(ab == aH) != 0 {
		goto ao
	}
	d = Z
ap:
	cG = m.G1
	if cG == 0 {
		goto aq
	}
ar:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(ab == 1) != 0 {
		goto as
	}
	aJ = aa
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G1
	if cV == 1 {
		s = h
		t = U
		u = D
		v = E
		w = 2
		goto a
	}
	r = aM
	goto w
ak:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 20
	cq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	W = cr
	X = cv
	Y = cs
	Z = ct
	aa = cu
	goto al
g:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aL
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aa
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	aM = 0
	goto f
am:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ab = cC
	goto an
ao:
	m.StepsLeft = b - 1
	cE = Fn5775(m, 32)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aK = Z
		aL = 0
		goto g
	}
	d = cE
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto ar
as:
	m.StepsLeft = b - 1
	cI = Fn11570(m)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cJ = m.G1
	if cJ == aI {
		aK = d
		aL = aI
		goto g
	}
	aJ = cI
	goto at
au:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	aM = d
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	F = c + 4
	G = cY
	H = cX
	goto y
z:
	m.StepsLeft = b - 1
	c0 = Fn11943(m, F, H, r, G)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		s = F
		t = r
		u = G
		v = H
		w = 3
		goto a
	}
	ac = c0
	goto A
B:
	m.StepsLeft = b - 1
	c3 = Fn6853(m, c, ac, I)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		s = ac
		t = r
		u = G
		v = H
		w = 4
		goto a
	}
	aN = c3
	goto C
D:
	m.G0 = y + 16
	m.StepsLeft = b
	return aN
}
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak, al, am int32
	var h, l, d, n, I, J, K, L, N, an, ao, ap, aq, ar, as, at int32
	var o, au, av, p, aw, O, P, ax, q, i, r, s, x, ay, Q, R int32
	var az, aA, j, aB, y, S, aC, T, U, f, t, u, z, aD, A, aE int32
	var aF, k, aG, V, aH, aI, v, B, aJ, W, X, aK, aL, w, aM, Y int32
	var C, D, E, F, G, H, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto b
	}
	h = l0
	l = l1
	d = l2
	n = l3
	I = g
	J = g
	K = g
	L = g
	N = g
c:
	an = m.G1
	if an == 2 {
		goto d
	}
	o = g
e:
	au = m.G1
	if au == 0 {
		goto f
	}
	q = I
	i = J
	r = K
	s = L
	x = N
g:
	ay = m.G1
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(o == Q) != 0 {
		goto h
	}
	j = q
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	f = l
	t = n
	u = j
	z = r
k:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 1) != 0 {
		goto l
	}
	k = u
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	v = d
	B = t
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(o == 2) != 0 {
		goto p
	}
	w = v
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = ae
	l = am
	d = af
	n = ag
	I = ah
	J = ai
	K = aj
	L = ak
	N = al
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = H
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 36
	m.StepsLeft = b
	return
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	o = at
	goto e
f:
	av = m.G0
	p = av - 32
	m.G0 = p
	if d != 0 {
		goto t
	}
	O = -1
u:
	P = d + 20
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 3
	q = O
	i = p
	r = ax
	s = P
	x = p + 16
	goto g
t:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	O = aw >> 15
	goto u
h:
	R = 1
	m.StepsLeft = b - 1
	az = Fn6736(m, h, q, r, 16, R, x)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == R {
		C = l
		D = d
		E = n
		F = q
		G = r
		H = 0
		goto a
	}
	j = az
	goto i
j:
	y = l + 12
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = S
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(S+4))) = j
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = n<<(uint(U)%32) | U
	f = y
	t = T >> 15
	u = aC
	z = T
	goto k
l:
	A = 1
	m.StepsLeft = b - 1
	aE = Fn6736(m, h, t, u, 7, A, i)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == A {
		C = f
		D = d
		E = t
		F = u
		G = z
		H = A
		goto a
	}
	k = aE
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = V
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(V+4))) = k
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aI >> 15
	B = aH
	goto o
p:
	W = 0
	X = 1
	m.StepsLeft = b - 1
	aK = Fn6800(m, h, v, B, 166, 3, W, X, W)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == X {
		C = f
		D = v
		E = B
		F = k
		G = z
		H = 2
		goto a
	}
	w = aK
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = w
	m.G0 = i + 32
	goto s
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap, f, c int32
	var d, K, L, N, O, aq, ar, as, at, au, av, aw, g, ax, ay, E int32
	var P, Q, az, u, i, v, F, aA, R, aB, aC, G, aD, w, aE, aF int32
	var x, aG, aH, S, aI, j, aJ, T, aK, y, z, aL, aM, aN, k, aO int32
	var aP, U, aQ, t, A, aR, B, aS, aT, aU, aV, aW, aX, V, aY, aZ int32
	var H, I, a0, a1, a2, a3, a4, a5, a6, a7, W, a8, a9, ba, bb, bc int32
	var bd, be, bf, X, bg, bh, bi, bj, bk, bl, J, bm, C, bn, bo, bp int32
	var bq, D, Y, Z, aa, ab, br, bs, bt, ac, ad, bu, l, n, o, p int32
	var q, r, bv, bw, bx, by, bz, bA, h, bB, bC, bD int32
	_, _ = a8, bo
	s = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	f = l0
	c = l1
	d = l2
	K = s
	L = s
	N = s
	O = s
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	g = s
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	u = K
	i = L
	v = N
	F = O
h:
	aA = m.G1
	R = 0
	if base.B2i32(aA == R)|base.B2i32(g == R) != 0 {
		goto i
	}
	G = u
j:
	aD = m.G1
	if aD != 0 {
		goto k
	}
	w = base.B2i32(G == 0)
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	x = w
n:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	j = i
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	y = f
	z = x
r:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	k = y
t:
	aO = m.G1
	if aO == 0 {
		goto u
	}
	t = d
	A = z
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	B = A
x:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
B:
	J = B
C:
	bm = m.G1
	if bm != 0 {
		goto D
	}
	C = c + 100
E:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bq = m.G1
	if bq == 0 {
		ad = k
		goto H
	}
	D = k
	Y = C
	Z = t
	aa = J
	ab = j
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	ac = D
K:
	ad = ac
H:
	bu = m.G1
	if bu == 0 {
		goto L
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
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	c = ap
	d = ak
	K = al
	L = am
	N = an
	O = ao
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	g = aw
	goto f
g:
	ay = m.G0
	E = ay - 16
	m.G0 = E
	P = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if P != -1 {
		goto M
	}
	Q = 0
N:
	az = *(*int32)(unsafe.Add(a, _consts[81]))
	u = Q
	i = az
	v = E
	F = E + 12
	goto h
M:
	Q = P
	goto N
i:
	m.StepsLeft = b - 1
	aB = Fn9383(m, i, u, F)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		l = f
		n = c
		o = d
		p = u
		q = i
		r = 0
		goto a
	}
	G = aB
	goto j
k:
	w = G
	goto l
m:
	if w != 0 {
		D = f
		Y = c
		Z = d
		aa = w
		ab = i
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = aF
	goto n
o:
	m.StepsLeft = b - 1
	aH = Fn7591(m, f)
	a = m.M
	b = m.StepsLeft
	S = 1
	aI = m.G1
	if aI == S {
		l = f
		n = c
		o = d
		p = x
		q = i
		r = S
		goto a
	}
	j = aH
	goto p
q:
	T = x + 4
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	y = aK
	z = T
	goto r
s:
	m.StepsLeft = b - 1
	aM = Fn7591(m, y)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		l = y
		n = c
		o = d
		p = z
		q = j
		r = 2
		goto a
	}
	k = aM
	goto t
u:
	if d != 0 {
		goto O
	}
P:
	U = c + 127
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	t = U
	A = aQ
	goto v
O:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	goto P
w:
	if A != 0 {
		J = A
		goto C
	}
	B = c + 100
	goto x
y:
	aT = m.G1
	if aT == 2 {
		goto Q
	}
	H = B
	I = 1
R:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto S
	}
	W = 0
T:
	if base.B2i32(a0 == 0)|base.B2i32(W == 0) != 0 {
		goto U
	}
b:
	bj = m.G1
	if bj == 1 {
		l = k
		n = c
		o = t
		p = B
		q = j
		r = 3
		goto a
	}
	goto z
Q:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	H = aY
	I = aZ
	goto R
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = H
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = I
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	goto b
S:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	W = a7
	goto T
U:
	m.StepsLeft = b - 1
	a8 = Fn9367(m, H, 27749632, I)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto V
	}
	goto b
A:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bl)
	goto B
D:
	C = c
	goto E
F:
	m.StepsLeft = b - 1
	bo = Fn9386(m, C, k, j)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = k
		n = C
		o = t
		p = J
		q = j
		r = 4
		goto a
	}
	goto G
J:
	m.StepsLeft = b - 1
	bs = Fn7591(m, D)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = D
		n = Y
		o = Z
		p = aa
		q = ab
		r = 5
		goto a
	}
	ac = bs
	goto K
L:
	m.G0 = v + 16
	m.StepsLeft = b
	return ad
}
func Fn7373(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var A, l, g, B, C, n, D, am, E, F, o, p, G, H, q, an int32
	var I, J, r, s, i, K, L, N, O, P, d, Q, ao, c, ap, aq int32
	var ar, as, at, R, au, av, aw, ax, ay, az, t, u, S, T, U, v int32
	var V, aA, W, aB, aC, X, Y, e, w, j, Z, aa, ab, ac, ad, f int32
	var ae, aD, h, aE, aF, aG, af, aH, aI, aJ, aK, x, y, ag, ah, ai int32
	var z, aj, aL, aM, ak, al, k int32
	A = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if B == C {
		goto d
	}
	n = B
	D = A
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(n+12)))
	E = D + am
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != C {
		n = F
		D = E + 20
		goto e
	}
	o = E + 68
f:
	p = *(*int32)(unsafe.Add(a, uint32(g+12)))
	G = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if G != 0 {
		goto g
	}
	r = o
h:
	if p == 0 {
		e = r
		goto a
	}
	s = r + 16
	i = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if i <= 0 {
		e = s
		goto a
	}
	K = i & 3
	L = 4
	N = *(*int32)(unsafe.Add(a, uint32(p+L)))
	O = 0
	if uint32(L) <= uint32(i) {
		goto i
	}
	S = s
	T = O
j:
	U = S
	v = N + T<<2
	V = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	W = 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA+W)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+W)))
	X = U + aC + 45
	Y = V - 1
	if Y != 0 {
		U = X
		v = v + 4
		V = Y
		goto k
	}
	e = X
a:
	if l == 0 {
		k = e
		goto b
	}
	w = e + 16
	j = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if j <= 0 {
		k = w
		goto b
	}
	Z = j & 3
	aa = 4
	ab = *(*int32)(unsafe.Add(a, uint32(l+aa)))
	ac = 0
	if uint32(aa) <= uint32(j) {
		goto l
	}
	ag = w
	ah = ac
m:
	ai = ag
	z = ab + ah<<2
	aj = Z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	ak = ai + aM + 17
	al = aj - 1
	if al != 0 {
		ai = ak
		z = z + 4
		aj = al
		goto n
	}
	k = ak
b:
	m.StepsLeft = b
	return k
c:
	e = 32
	goto a
d:
	o = 48
	goto f
g:
	H = o
	q = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(q+4)))
	I = H + an<<2 + 8
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J != 0 {
		H = I
		q = J
		goto o
	}
	r = I
	goto h
i:
	P = s
	d = N
	Q = O
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c = 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao+c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+c)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+c)))
	at = *(*int32)(unsafe.Add(a, uint32(as+c)))
	R = 4
	au = *(*int32)(unsafe.Add(a, uint32(d+R)))
	av = *(*int32)(unsafe.Add(a, uint32(au+c)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+c)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+c)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+c)))
	t = aq + (at + (aw + (P + az))) + 180
	u = Q + R
	if i&2147483644 != u {
		P = t
		d = d + 16
		Q = u
		goto p
	}
	if K == 0 {
		e = t
		goto a
	}
	S = t
	T = u
	goto j
l:
	ad = w
	f = ab
	ae = ac
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	h = 8
	aE = *(*int32)(unsafe.Add(a, uint32(aD+h)))
	aF = *(*int32)(unsafe.Add(a, uint32(f+h)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+h)))
	af = 4
	aH = *(*int32)(unsafe.Add(a, uint32(f+af)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+h)))
	x = aE + (aG + (aI + (ad + aK))) + 68
	y = ae + af
	if j&2147483644 != y {
		ad = x
		f = f + 16
		ae = y
		goto q
	}
	if Z == 0 {
		k = x
		goto b
	}
	ag = x
	ah = y
	goto m
}
func Fn7468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, c, d, af int32
	var ag, x, l, aV, aW, aX, aY, aZ, a0, a1, i, a2, a3, ah, y, e int32
	var a4, z, a5, ai, aj, ak, N, a6, al, a7, a8, O, a9, A, ba, B int32
	var C, bb, P, bc, bd, be, bf, D, n, o, bg, am, bh, bi, bj, bk int32
	var bl, p, bm, bn, bo, bp, bq, E, Q, F, R, S, br, bs, bt, bu int32
	var bv, bw, bx, T, by, an, bz, bA, U, bB, bC, V, bD, bE, ao, bF int32
	var ap, bG, aq, ar, as, bH, bI, bJ, bK, bL, bM, q, bN, bO, bP, at int32
	var bQ, r, bR, bS, W, bT, bU, bV, bW, bX, G, bY, bZ, b0, b1, X int32
	var f, au, av, b2, b3, b4, b5, b6, b7, b8, Y, b9, ca, aw, H, s int32
	var cb, cc, ax, cd, Z, I, J, ce, ay, cf, cg, aa, ch, ab, az, ci int32
	var cj, aA, ac, aB, ck, cl, cm, ad, cn, aC, co, cp, aD, aE, aF, cq int32
	var cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, aG, aH, aI, cB, L int32
	var cC, ae, cD, cE, cF, aJ, g, cG, t, u, v, w, cH, cI, cJ, cK int32
	var cL, cM, j, cN, cO, cP int32
	k = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	c = l0
	d = l1
	af = k
	ag = k
	x = k
	l = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	y = af
	e = ag
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	z = y
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	N = z
q:
	a6 = m.G1
	al = 0
	if base.B2i32(a6 == al)|base.B2i32(i == al) != 0 {
		goto r
	}
	O = N
s:
	a9 = m.G1
	if a9 == 0 {
		g = O
		goto a
	}
	A = O
c:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	B = A
	C = x
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	D = B
	n = C
	o = l
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	r = D
A:
	bR = m.G1
	if base.B2i32(bR == 0)&base.B2i32(r != 10) != 0 {
		g = r
		goto a
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	aG = r
	aH = n
	aI = o
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	ae = aG
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aJ = ae
I:
	g = aJ
a:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aP
	d = aU
	af = aQ
	ag = aR
	x = aS
	l = aT
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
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
	i = a1
	goto k
l:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	y = base.B2i32(c&1 == 0)
	e = ah
	goto m
n:
	if y != 0 {
		aG = y
		aH = x
		aI = l
		goto E
	}
	if d&1 == 0 {
		z = base.B2i32(d == 0)
		goto o
	}
	g = c & d
	goto a
p:
	if z != 0 {
		A = z
		goto c
	}
	ai = d & 2
	if ai != 0 {
		A = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = base.B2i32(aj&31 != 10)
	if aj&31 != 10 {
		A = ak
		goto c
	}
	N = ak
	goto q
r:
	m.StepsLeft = b - 1
	a7 = Fn4270(m, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = N
		u = x
		v = l
		w = 0
		goto b
	}
	O = a7
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 38
	B = e + 8
	C = e + 12
	goto u
v:
	P = 1
	m.StepsLeft = b - 1
	Fn7386(m, B, C, P)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == P {
		t = B
		u = C
		v = l
		w = P
		goto b
	}
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = bf
	n = be
	o = e + 4
	goto y
z:
	am = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	E = 3557
	Q = D
	F = n
	R = o
	S = am
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	T = am
N:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(T == an) != 0 {
		goto O
	}
	U = F
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	V = S
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(T == 1) != 0 {
		goto S
	}
	ap = E
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		t = D
		u = n
		v = o
		w = 2
		goto b
	}
	r = at
	goto A
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = bm
	Q = bq
	F = bn
	R = bo
	S = bp
	goto L
f:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ar
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	at = 0
	goto e
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = bx
	goto N
O:
	m.StepsLeft = b - 1
	bz = Fn5651(m, F)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aq = F
		ar = S
		as = 0
		goto f
	}
	U = bz
	goto P
Q:
	m.StepsLeft = b - 1
	bC = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	V = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn10206(m, E, Q, U, R, 0, V)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bF = m.G1
	if bF == ao {
		aq = U
		ar = V
		as = ao
		goto f
	}
	ap = bE
	goto T
U:
	at = ap
	goto e
B:
	W = 0
	bT = m.G1
	if bT == 2 {
		goto V
	}
	X = c
	f = d
	au = W
	av = W
W:
	b2 = m.G1
	if b2 == 2 {
		goto X
	}
	Y = W
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	H = au
	s = av
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	J = H
ac:
	ce = m.G1
	ay = 0
	if base.B2i32(ce == ay)|base.B2i32(Y == ay) != 0 {
		goto ad
	}
	aa = f
ae:
	ch = m.G1
	if ch == 0 {
		ac = aa
		aB = J
		goto af
	}
	ab = aa
	az = J
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	aA = ab
ai:
	ac = aA
	aB = az
af:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ad = aB
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
ao:
	cz = m.G1
	if cz == 1 {
		t = r
		u = n
		v = o
		w = 3
		goto b
	}
	goto C
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	X = bY
	f = b1
	au = bZ
	av = b0
	goto W
g:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = X
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	goto ao
X:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	Y = b8
	goto Y
Z:
	ca = m.G0
	aw = ca - 16
	m.G0 = aw
	H = base.B2i32(f&255 == 14)
	s = aw
	goto aa
ab:
	if H != 0 {
		I = H
		goto d
	}
	cc = base.B2i32(f == 0)
	if f == 0 {
		I = cc
		goto d
	}
	ax = f & 3
	if ax != 0 {
		I = ax
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = cd&31 - 4
	switch Z {
	case 0, 16:
		I = Z
	default:
		ab = f
		az = Z
		goto ag
	}
d:
	J = I
	goto ac
ad:
	m.StepsLeft = b - 1
	cf = Fn7596(m, f)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aD = f
		aE = J
		aF = 0
		goto g
	}
	aa = cf
	goto ae
ah:
	m.StepsLeft = b - 1
	cj = Fn7579(m, ab)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	cm = Fn7579(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	ad = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25385829, s)
	a = m.M
	b = m.StepsLeft
	aC = 1
	co = m.G1
	if co == aC {
		aD = ac
		aE = ad
		aF = aC
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	L = 2
	if c == 0 {
		g = L
		goto a
	}
	if c&2 != 0 {
		g = L
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 10 {
		g = L
		goto a
	}
	ae = L
	goto G
H:
	m.StepsLeft = b - 1
	cE = Fn4270(m, c, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		t = ae
		u = aH
		v = aI
		w = 4
		goto b
	}
	aJ = cE
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn7469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, c, d, af int32
	var ag, x, l, aV, aW, aX, aY, aZ, a0, a1, i, a2, a3, ah, y, e int32
	var a4, z, a5, ai, aj, ak, N, a6, al, a7, a8, O, a9, A, ba, B int32
	var C, bb, P, bc, bd, be, bf, D, n, o, bg, am, bh, bi, bj, bk int32
	var bl, p, bm, bn, bo, bp, bq, E, Q, F, R, S, br, bs, bt, bu int32
	var bv, bw, bx, T, by, an, bz, bA, U, bB, bC, V, bD, bE, ao, bF int32
	var ap, bG, aq, ar, as, bH, bI, bJ, bK, bL, bM, q, bN, bO, bP, at int32
	var bQ, r, bR, bS, W, bT, bU, bV, bW, bX, G, bY, bZ, b0, b1, X int32
	var f, au, av, b2, b3, b4, b5, b6, b7, b8, Y, b9, ca, aw, H, s int32
	var cb, cc, ax, cd, Z, I, J, ce, ay, cf, cg, aa, ch, ab, az, ci int32
	var cj, aA, ac, aB, ck, cl, cm, ad, cn, aC, co, cp, aD, aE, aF, cq int32
	var cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, aG, aH, aI, cB, L int32
	var cC, ae, cD, cE, cF, aJ, g, cG, t, u, v, w, cH, cI, cJ, cK int32
	var cL, cM, j, cN, cO, cP int32
	k = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	c = l0
	d = l1
	af = k
	ag = k
	x = k
	l = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	y = af
	e = ag
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	z = y
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	N = z
q:
	a6 = m.G1
	al = 0
	if base.B2i32(a6 == al)|base.B2i32(i == al) != 0 {
		goto r
	}
	O = N
s:
	a9 = m.G1
	if a9 == 0 {
		g = O
		goto a
	}
	A = O
c:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	B = A
	C = x
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	D = B
	n = C
	o = l
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	r = D
A:
	bR = m.G1
	if base.B2i32(bR == 0)&base.B2i32(r != 10) != 0 {
		g = r
		goto a
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	aG = r
	aH = n
	aI = o
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	ae = aG
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aJ = ae
I:
	g = aJ
a:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aP
	d = aU
	af = aQ
	ag = aR
	x = aS
	l = aT
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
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
	i = a1
	goto k
l:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	y = base.B2i32(c&1 == 0)
	e = ah
	goto m
n:
	if y != 0 {
		aG = y
		aH = x
		aI = l
		goto E
	}
	if d&1 == 0 {
		z = base.B2i32(d == 0)
		goto o
	}
	g = c ^ d | 1
	goto a
p:
	if z != 0 {
		A = z
		goto c
	}
	ai = d & 2
	if ai != 0 {
		A = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = base.B2i32(aj&31 != 10)
	if aj&31 != 10 {
		A = ak
		goto c
	}
	N = ak
	goto q
r:
	m.StepsLeft = b - 1
	a7 = Fn4273(m, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = N
		u = x
		v = l
		w = 0
		goto b
	}
	O = a7
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 94
	B = e + 8
	C = e + 12
	goto u
v:
	P = 1
	m.StepsLeft = b - 1
	Fn7386(m, B, C, P)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == P {
		t = B
		u = C
		v = l
		w = P
		goto b
	}
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = bf
	n = be
	o = e + 4
	goto y
z:
	am = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	E = 3557
	Q = D
	F = n
	R = o
	S = am
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	T = am
N:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(T == an) != 0 {
		goto O
	}
	U = F
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	V = S
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(T == 1) != 0 {
		goto S
	}
	ap = E
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		t = D
		u = n
		v = o
		w = 2
		goto b
	}
	r = at
	goto A
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = bm
	Q = bq
	F = bn
	R = bo
	S = bp
	goto L
f:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ar
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	at = 0
	goto e
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = bx
	goto N
O:
	m.StepsLeft = b - 1
	bz = Fn5651(m, F)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aq = F
		ar = S
		as = 0
		goto f
	}
	U = bz
	goto P
Q:
	m.StepsLeft = b - 1
	bC = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	V = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn10206(m, E, Q, U, R, 0, V)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bF = m.G1
	if bF == ao {
		aq = U
		ar = V
		as = ao
		goto f
	}
	ap = bE
	goto T
U:
	at = ap
	goto e
B:
	W = 0
	bT = m.G1
	if bT == 2 {
		goto V
	}
	X = c
	f = d
	au = W
	av = W
W:
	b2 = m.G1
	if b2 == 2 {
		goto X
	}
	Y = W
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	H = au
	s = av
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	J = H
ac:
	ce = m.G1
	ay = 0
	if base.B2i32(ce == ay)|base.B2i32(Y == ay) != 0 {
		goto ad
	}
	aa = f
ae:
	ch = m.G1
	if ch == 0 {
		ac = aa
		aB = J
		goto af
	}
	ab = aa
	az = J
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	aA = ab
ai:
	ac = aA
	aB = az
af:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ad = aB
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
ao:
	cz = m.G1
	if cz == 1 {
		t = r
		u = n
		v = o
		w = 3
		goto b
	}
	goto C
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	X = bY
	f = b1
	au = bZ
	av = b0
	goto W
g:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = X
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	goto ao
X:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	Y = b8
	goto Y
Z:
	ca = m.G0
	aw = ca - 16
	m.G0 = aw
	H = base.B2i32(f&255 == 14)
	s = aw
	goto aa
ab:
	if H != 0 {
		I = H
		goto d
	}
	cc = base.B2i32(f == 0)
	if f == 0 {
		I = cc
		goto d
	}
	ax = f & 3
	if ax != 0 {
		I = ax
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = cd&31 - 4
	switch Z {
	case 0, 16:
		I = Z
	default:
		ab = f
		az = Z
		goto ag
	}
d:
	J = I
	goto ac
ad:
	m.StepsLeft = b - 1
	cf = Fn7596(m, f)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aD = f
		aE = J
		aF = 0
		goto g
	}
	aa = cf
	goto ae
ah:
	m.StepsLeft = b - 1
	cj = Fn7579(m, ab)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	cm = Fn7579(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	ad = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25385829, s)
	a = m.M
	b = m.StepsLeft
	aC = 1
	co = m.G1
	if co == aC {
		aD = ac
		aE = ad
		aF = aC
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	L = 2
	if c == 0 {
		g = L
		goto a
	}
	if c&2 != 0 {
		g = L
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 10 {
		g = L
		goto a
	}
	ae = L
	goto G
H:
	m.StepsLeft = b - 1
	cE = Fn4273(m, c, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		t = ae
		u = aH
		v = aI
		w = 4
		goto b
	}
	aJ = cE
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn7514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, c, d, af int32
	var ag, x, l, aV, aW, aX, aY, aZ, a0, a1, i, a2, a3, ah, y, e int32
	var a4, z, a5, ai, aj, ak, N, a6, al, a7, a8, O, a9, A, ba, B int32
	var C, bb, P, bc, bd, be, bf, D, n, o, bg, am, bh, bi, bj, bk int32
	var bl, p, bm, bn, bo, bp, bq, E, Q, F, R, S, br, bs, bt, bu int32
	var bv, bw, bx, T, by, an, bz, bA, U, bB, bC, V, bD, bE, ao, bF int32
	var ap, bG, aq, ar, as, bH, bI, bJ, bK, bL, bM, q, bN, bO, bP, at int32
	var bQ, r, bR, bS, W, bT, bU, bV, bW, bX, G, bY, bZ, b0, b1, X int32
	var f, au, av, b2, b3, b4, b5, b6, b7, b8, Y, b9, ca, aw, H, s int32
	var cb, cc, ax, cd, Z, I, J, ce, ay, cf, cg, aa, ch, ab, az, ci int32
	var cj, aA, ac, aB, ck, cl, cm, ad, cn, aC, co, cp, aD, aE, aF, cq int32
	var cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, aG, aH, aI, cB, L int32
	var cC, ae, cD, cE, cF, aJ, g, cG, t, u, v, w, cH, cI, cJ, cK int32
	var cL, cM, j, cN, cO, cP int32
	k = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	c = l0
	d = l1
	af = k
	ag = k
	x = k
	l = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	y = af
	e = ag
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	z = y
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	N = z
q:
	a6 = m.G1
	al = 0
	if base.B2i32(a6 == al)|base.B2i32(i == al) != 0 {
		goto r
	}
	O = N
s:
	a9 = m.G1
	if a9 == 0 {
		g = O
		goto a
	}
	A = O
c:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	B = A
	C = x
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	D = B
	n = C
	o = l
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	r = D
A:
	bR = m.G1
	if base.B2i32(bR == 0)&base.B2i32(r != 10) != 0 {
		g = r
		goto a
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	aG = r
	aH = n
	aI = o
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	ae = aG
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aJ = ae
I:
	g = aJ
a:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aP
	d = aU
	af = aQ
	ag = aR
	x = aS
	l = aT
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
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
	i = a1
	goto k
l:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	y = base.B2i32(c&1 == 0)
	e = ah
	goto m
n:
	if y != 0 {
		aG = y
		aH = x
		aI = l
		goto E
	}
	if d&1 == 0 {
		z = base.B2i32(d == 0)
		goto o
	}
	g = c | d
	goto a
p:
	if z != 0 {
		A = z
		goto c
	}
	ai = d & 2
	if ai != 0 {
		A = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = base.B2i32(aj&31 != 10)
	if aj&31 != 10 {
		A = ak
		goto c
	}
	N = ak
	goto q
r:
	m.StepsLeft = b - 1
	a7 = Fn4272(m, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = N
		u = x
		v = l
		w = 0
		goto b
	}
	O = a7
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 124
	B = e + 8
	C = e + 12
	goto u
v:
	P = 1
	m.StepsLeft = b - 1
	Fn7386(m, B, C, P)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == P {
		t = B
		u = C
		v = l
		w = P
		goto b
	}
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = bf
	n = be
	o = e + 4
	goto y
z:
	am = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	E = 3557
	Q = D
	F = n
	R = o
	S = am
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	T = am
N:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(T == an) != 0 {
		goto O
	}
	U = F
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	V = S
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(T == 1) != 0 {
		goto S
	}
	ap = E
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		t = D
		u = n
		v = o
		w = 2
		goto b
	}
	r = at
	goto A
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = bm
	Q = bq
	F = bn
	R = bo
	S = bp
	goto L
f:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ar
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	at = 0
	goto e
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = bx
	goto N
O:
	m.StepsLeft = b - 1
	bz = Fn5651(m, F)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aq = F
		ar = S
		as = 0
		goto f
	}
	U = bz
	goto P
Q:
	m.StepsLeft = b - 1
	bC = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	V = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn10206(m, E, Q, U, R, 0, V)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bF = m.G1
	if bF == ao {
		aq = U
		ar = V
		as = ao
		goto f
	}
	ap = bE
	goto T
U:
	at = ap
	goto e
B:
	W = 0
	bT = m.G1
	if bT == 2 {
		goto V
	}
	X = c
	f = d
	au = W
	av = W
W:
	b2 = m.G1
	if b2 == 2 {
		goto X
	}
	Y = W
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	H = au
	s = av
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	J = H
ac:
	ce = m.G1
	ay = 0
	if base.B2i32(ce == ay)|base.B2i32(Y == ay) != 0 {
		goto ad
	}
	aa = f
ae:
	ch = m.G1
	if ch == 0 {
		ac = aa
		aB = J
		goto af
	}
	ab = aa
	az = J
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	aA = ab
ai:
	ac = aA
	aB = az
af:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ad = aB
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
ao:
	cz = m.G1
	if cz == 1 {
		t = r
		u = n
		v = o
		w = 3
		goto b
	}
	goto C
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	X = bY
	f = b1
	au = bZ
	av = b0
	goto W
g:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = X
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	goto ao
X:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	Y = b8
	goto Y
Z:
	ca = m.G0
	aw = ca - 16
	m.G0 = aw
	H = base.B2i32(f&255 == 14)
	s = aw
	goto aa
ab:
	if H != 0 {
		I = H
		goto d
	}
	cc = base.B2i32(f == 0)
	if f == 0 {
		I = cc
		goto d
	}
	ax = f & 3
	if ax != 0 {
		I = ax
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = cd&31 - 4
	switch Z {
	case 0, 16:
		I = Z
	default:
		ab = f
		az = Z
		goto ag
	}
d:
	J = I
	goto ac
ad:
	m.StepsLeft = b - 1
	cf = Fn7596(m, f)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aD = f
		aE = J
		aF = 0
		goto g
	}
	aa = cf
	goto ae
ah:
	m.StepsLeft = b - 1
	cj = Fn7579(m, ab)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	cm = Fn7579(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	ad = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25385829, s)
	a = m.M
	b = m.StepsLeft
	aC = 1
	co = m.G1
	if co == aC {
		aD = ac
		aE = ad
		aF = aC
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	L = 2
	if c == 0 {
		g = L
		goto a
	}
	if c&2 != 0 {
		g = L
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 10 {
		g = L
		goto a
	}
	ae = L
	goto G
H:
	m.StepsLeft = b - 1
	cE = Fn4272(m, c, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		t = ae
		u = aH
		v = aI
		w = 4
		goto b
	}
	aJ = cE
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn7587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, at, au, av, aw, ax, t, ay, az, aA, aB, c, C, U, D, aC int32
	var aD, aE, aF, aG, aH, aI, f, aJ, V, j, aK, g, aL, W, X, E int32
	var Y, d, h, Z, e, u, aM, aa, v, k, aN, ab, aO, aP, w, aQ int32
	var aR, ac, aS, F, aT, ad, G, H, aU, aV, x, aW, aX, aY, I, y int32
	var J, aZ, ae, a0, a1, a2, a3, a4, af, a5, a6, K, ag, a7, a8, a9 int32
	var ba, bb, bc, bd, ah, be, bf, L, bg, N, O, bh, ai, bi, bj, bk int32
	var bl, bm, bn, bo, bp, aj, bq, br, bs, bt, bu, l, i, n, bv, ak int32
	var al, bw, bx, by, bz, bA, P, bB, bC, bD, o, Q, am, bE, bF, bG int32
	var bH, bI, bJ, bK, R, bL, bM, z, an, bN, ao, ap, bO, bP, bQ, bR int32
	var S, bS, aq, bT, bU, ar, as, bV, bW, bX, bY, bZ, b0, T, b1, b2 int32
	var b3, b4, b5, p, q, r, s, b6, b7, b8, b9, ca, cb, A, cc, cd int32
	var ce int32
	B = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	c = l0
	C = l1
	U = B
	D = B
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	f = B
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	g = U
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	e = g
	u = D
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	k = u
o:
	aN = m.G1
	ab = 0
	if base.B2i32(aN == ab)|base.B2i32(f == ab) != 0 {
		goto p
	}
	w = e
q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	F = c
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	ad = F
	G = w
	H = k
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	x = ad
w:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	I = x
	y = G
	J = H
A:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	l = I
	i = y
	n = J
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = ay
	C = aB
	U = az
	D = aA
	goto g
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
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
	f = aI
	goto i
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = c + 4
c:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	g = aK
	goto k
d:
	switch c {
	case 0:
		j = 28506244
		goto c
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if c&1 != 0 {
		goto J
	}
	V = 28507740
K:
	j = V
	goto c
I:
	j = 28506240
	goto c
H:
	j = 28506236
	goto c
J:
	V = 28506172
	goto K
l:
	if g == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W&8220 != 0 {
		goto M
	}
	d = g
	h = W
N:
	if d == 0 {
		l = c
		i = d
		n = h
		goto b
	}
	if d&3 != 0 {
		l = c
		i = d
		n = h
		goto b
	}
	if h&31 != 2 {
		l = c
		i = d
		n = h
		goto b
	}
	Z = 8194
	e = d
	u = base.B2i32(h&Z == Z)
	goto m
L:
	l = c
	i = 0
	n = D
	goto b
M:
	X = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(X+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y&8220 != 0 {
		X = E
		goto O
	}
	d = E
	h = Y
	goto N
n:
	if u != 0 {
		ad = c
		G = e
		H = u
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if aa != -1 {
		goto P
	}
	v = 0
Q:
	if v == 0 {
		I = c
		y = e
		J = v
		goto A
	}
	k = v
	goto o
P:
	v = aa
	goto Q
p:
	m.StepsLeft = b - 1
	aO = m.T0[k].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		p = c
		q = e
		r = k
		s = 0
		goto a
	}
	w = aO
	goto q
r:
	m.StepsLeft = b - 1
	aR = Fn7584(m, c, w, C)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aS = m.G1
	if aS == ac {
		p = c
		q = w
		r = k
		s = ac
		goto a
	}
	F = aR
	goto s
t:
	m.StepsLeft = b
	return F
v:
	aV = *(*int32)(unsafe.Add(a, _consts[53]))
	x = aV
	goto w
x:
	m.StepsLeft = b - 1
	Fn5036(m, x, 25192548, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		p = x
		q = G
		r = H
		s = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ae = 0
	a0 = m.G1
	if a0 == 2 {
		goto R
	}
	K = y
	ag = ae
S:
	a7 = m.G1
	if a7 == 2 {
		goto T
	}
	ah = ae
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	N = K
	O = ag
W:
	bh = m.G1
	ai = 0
	if base.B2i32(bh == ai)|base.B2i32(ah == ai) != 0 {
		goto X
	}
Y:
	bj = m.G1
	if bj == 0 {
		goto Z
	}
aa:
	bt = m.G1
	if bt == 1 {
		p = I
		q = y
		r = J
		s = 3
		goto a
	}
	goto C
R:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	K = a5
	ag = a6
	goto S
ab:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = O
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	goto aa
T:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto U
V:
	bf = m.G0
	L = bf - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	bg = *(*int32)(unsafe.Add(a, _consts[53]))
	N = bg
	O = L
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, N, 25385738, O)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = 2
	al = 0
	bw = m.G1
	if bw == ak {
		goto ac
	}
	o = i
	Q = ak
	am = al
ad:
	bE = m.G1
	if bE == 2 {
		goto ae
	}
	R = al
af:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto ag
	}
	z = base.B2i32(o != 10)
ah:
	if z != 0 {
		goto ai
	}
	an = 1
aj:
	if an != 0 {
		goto ak
	}
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	S = z
an:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(R == 1) != 0 {
		goto ao
	}
ap:
	bU = m.G1
	if bU == 0 {
		goto aq
	}
ar:
	b4 = m.G1
	if b4 == 1 {
		p = l
		q = i
		r = n
		s = 4
		goto a
	}
	goto F
ac:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	bC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	o = bB
	Q = bC
	am = bD
	goto ad
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = as
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ar
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	goto ar
ae:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	R = bK
	goto af
ag:
	z = am
	goto ah
ai:
	an = bL
	goto aj
ak:
	bN = m.G1
	ao = 0
	if base.B2i32(bN == ao)|base.B2i32(R == ao) != 0 {
		goto as
	}
at:
	bP = m.G1
	if bP == 0 {
		goto au
	}
	goto al
as:
	ap = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, ap)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ar = z
		as = ap
		goto e
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	bR = Fn5080(m, o)
	a = m.M
	b = m.StepsLeft
	S = bR
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5079(m, o, S, Q)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bT = m.G1
	if bT == aq {
		ar = S
		as = aq
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bb, bc, bd, be, bf, k, bg, bh, bi, bj, bk, bl, c, l, q int32
	var g, ay, Q, bm, bn, bo, bp, bq, br, bs, r, bt, bu, R, az, S int32
	var aA, bv, T, U, s, w, bw, aB, bx, aC, V, by, bz, bA, bB, bC int32
	var x, bD, bE, bF, bG, y, W, X, Y, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, aD, aE, bP, bQ, aF, bR, bS, bT, bU, bV, bW, bX, z, bY, bZ int32
	var b0, aG, b1, f, b2, n, b3, A, b4, Z, t, b5, aa, aH, b6, b7 int32
	var ab, aI, b8, b9, ac, aJ, ca, cb, aK, B, ad, ae, aL, cc, cd, h int32
	var j, aM, aN, ce, af, d, C, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, i, e, aO, ag, cr, cs, ct, cu, cv, cw, aP, cx, cy int32
	var ah, ai, cz, cA, cB, cC, cD, cE, cF, cG, aQ, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, aR, cP, cQ, cR, aS, cS, cT, D, cU, cV, aT, u, cW int32
	var E, F, aU, aV, aW, aX, aj, aY, aZ, a0, cX, G, ak, al, am, cY int32
	var cZ, c0, c1, c2, c3, a1, c4, c5, an, ao, c6, c7, c8, c9, da, db int32
	var dc, dd, a2, de, df, dg, dh, di, dj, dk, dl, a3, dm, dn, do, dp int32
	var dq, ap, a4, aq, a5, dr, H, ds, ar, v, dt, as, a6, du, dv, at int32
	var a7, dw, dx, au, a8, dy, dz, a9, I, av, aw, ba, dA, dB, o, ax int32
	var dC, dD, dE, J, K, L, N, O, dF, dG, dH, dI, dJ, dK, p, dL int32
	var dM, dN int32
	P = 0
	bb = m.G1
	if bb == 2 {
		goto q
	}
	c = l0
	l = l1
	q = l2
	g = l3
	ay = P
	Q = P
r:
	bm = m.G1
	if bm == 2 {
		goto s
	}
	r = P
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	s = ay
	w = Q
v:
	bw = m.G1
	if s != 0 {
		goto w
	}
	aB = 1
x:
	if aB != 0 {
		goto y
	}
	aj = c
	aY = l
	aZ = s
	a0 = w
z:
	cX = m.G1
	if cX == 0 {
		goto A
	}
	G = aj
	ak = aY
	al = aZ
	am = a0
B:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(r == 2) != 0 {
		goto C
	}
D:
	dq = m.G1
	if dq == 0 {
		goto E
	}
	ap = G
	a4 = ak
	aq = al
	a5 = am
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	ax = a4
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bg
	l = bl
	q = bh
	g = bi
	ay = bj
	Q = bk
	goto r
e:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = O
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = N
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 24
	m.StepsLeft = b
	return 0
s:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	r = bs
	goto t
u:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Q
	U = bu & 31
h:
	s = base.B2i32(U == l)
	w = T
	goto v
g:
	R = base.I32_rotl(c, int32(31))
	az = base.B2i32(5 < uint32(R))
	if az == 0 {
		goto L
	}
	aA = az
M:
	T = aA
	U = c&1 | 20
	goto h
N:
	bv = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[49])))
	T = S
	U = bv
	goto h
L:
	S = int32(base.Ui32(int32(43))>>(uint(R)%32)) & 1
	if S != 0 {
		goto N
	}
	aA = S
	goto M
w:
	aB = bw
	goto x
y:
	bx = m.G1
	aC = 0
	if base.B2i32(bx == aC)|base.B2i32(r == aC) != 0 {
		goto O
	}
	f = s
P:
	b2 = m.G1
	if b2 != 0 {
		goto Q
	}
	n = base.B2i32(f != 10)
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	ag = l
T:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(r == 1) != 0 {
		goto U
	}
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	D = ag
X:
	cU = m.G1
	if cU != 0 {
		goto Y
	}
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	E = n
	F = cV & 31
j:
	aU = base.B2i32(F != D)
	if F != D {
		ap = c
		a4 = aU
		aq = f
		a5 = E
		goto F
	}
	aV = aU
	aW = E
	aX = f
Z:
	aj = aX
	aY = aV
	aZ = f
	a0 = aW
	goto z
O:
	V = 0
	by = m.G1
	if by == 2 {
		goto aa
	}
	y = c
	W = g
	X = V
	Y = V
ab:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto ac
	}
	aD = V
ad:
	if base.B2i32(bH == 0)|base.B2i32(aD == 0) != 0 {
		goto ae
	}
	aF = y
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b1 = m.G1
	if b1 == 1 {
		J = c
		K = l
		L = s
		N = w
		O = 0
		goto e
	}
	f = aG
	goto P
aa:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bD
	W = bE
	X = bF
	Y = bG
	goto ab
ah:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aE
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Y
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aG = 0
	goto k
ac:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aD = bO
	goto ad
ae:
	aE = 0
	m.StepsLeft = b - 1
	bP = Fn10849(m, y, W, X, Y, 10, aE)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ah
	}
	aF = bP
	goto af
ag:
	aG = aF
	goto k
Q:
	n = w
	goto R
S:
	if n != 0 {
		D = l
		goto X
	}
	A = 0
	b4 = m.G0
	Z = b4 - 16
	if 174 < uint32(g) {
		goto ai
	}
	t = g
aj:
	if t == 0 {
		h = A
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b5) <= uint32(t) {
		h = A
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	aH = aa + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if b6&1 == 0 {
		goto ak
	}
	ab = aH
al:
	aI = int32(uint32(t) >> 9)
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(b8) <= uint32(aI) {
		B = A
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(b9+aI<<2)))
	if ac == 0 {
		B = A
		goto l
	}
	aJ = ac + 20
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if ca&1 == 0 {
		goto am
	}
	aK = aJ
an:
	B = aK + t&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Z + 12
	ad = 0
	if B == ad {
		h = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ae == 0 {
		h = ad
		goto c
	}
	aL = ae + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if cc&32 == 0 {
		h = aL
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	h = cd
c:
	j = 12
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aM != 116 {
		goto ao
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aN != 111 {
		goto ap
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	af = 95 - ce
m:
	if af != 0 {
		i = j
		goto b
	}
	d = h + 3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == 105 {
		goto aq
	}
	switch C - 97 {
	case 0:
		goto ar
	default:
		i = j
	case 5:
		goto n
	case 7:
		goto as
	case 15:
		goto at
	case 17:
		goto o
	case 18:
		goto au
	}
b:
	e = i
a:
	aO = base.B2i32(uint32(e) <= 6)
	if uint32(e) <= 6 {
		G = c
		ak = aO
		al = f
		am = n
		goto B
	}
	ag = aO
	goto T
ai:
	t = int32(uint32(g) >> 4)
	goto aj
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ab = b7
	goto al
am:
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cb
	goto an
ao:
	af = 116 - aM
	goto m
ap:
	af = 111 - aN
	goto m
o:
	m.StepsLeft = b - 1
	cq = Fn12669(m, 27758872, d)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		i = j
		goto b
	}
	i = 11
	goto b
n:
	m.StepsLeft = b - 1
	cp = Fn12669(m, 27758864, d)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		i = j
		goto b
	}
	e = 10
	goto a
f:
	if C == 105 {
		goto av
	}
	switch C - 102 {
	case 0:
		goto n
	default:
		i = j
		goto b
	case 12:
		goto o
	}
aw:
	m.StepsLeft = b - 1
	cn = Fn12669(m, 27758848, d)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto f
	}
	e = 8
	goto a
ax:
	m.StepsLeft = b - 1
	cm = Fn12669(m, 27758840, d)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto f
	}
	e = 7
	goto a
ay:
	m.StepsLeft = b - 1
	cl = Fn12669(m, 27758832, d)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto f
	}
	e = 6
	goto a
aq:
	m.StepsLeft = b - 1
	cf = Fn12669(m, 27758784, d)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto ay
	}
	e = 0
	goto a
at:
	m.StepsLeft = b - 1
	ck = Fn12669(m, 27758824, d)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		i = j
		goto b
	}
	e = 5
	goto a
as:
	m.StepsLeft = b - 1
	cj = Fn12669(m, 27758816, d)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		i = j
		goto b
	}
	e = 4
	goto a
au:
	m.StepsLeft = b - 1
	ch = Fn12669(m, 27758800, d)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	ci = Fn12669(m, 27758808, d)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto aw
	}
	e = 3
	goto a
ar:
	m.StepsLeft = b - 1
	cg = Fn12669(m, 27758792, d)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		goto ax
	}
	e = 1
	goto a
az:
	e = 2
	goto a
av:
	m.StepsLeft = b - 1
	co = Fn12669(m, 27758856, d)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		i = j
		goto b
	}
	e = 9
	goto a
U:
	cs = m.G1
	if cs == 2 {
		goto aA
	}
	ah = c
	ai = q
aB:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	aQ = 0
aD:
	if base.B2i32(cz == 0)|base.B2i32(aQ == 0) != 0 {
		goto aE
	}
aF:
	cI = m.G1
	if cI == 0 {
		goto aG
	}
aH:
	aS = 1
	cS = m.G1
	if cS == aS {
		J = c
		K = ag
		L = f
		N = n
		O = aS
		goto e
	}
	goto V
aA:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	cy = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ah = cx
	ai = cy
	goto aB
aI:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ah
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ai
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	goto aH
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aQ = cG
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5099(m, ah, ai, 25176511)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aV = D
	aW = n
	aX = c
	goto Z
i:
	aT = 1
	u = base.I32_rotl(f, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&aT) == 0 {
		E = u
		F = f&aT | 20
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[49])))
	E = u
	F = cW
	goto j
A:
	m.StepsLeft = b
	return aj
C:
	cZ = m.G1
	if cZ == 2 {
		goto aJ
	}
	an = G
	ao = q
aK:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aL
	}
	a2 = 0
aM:
	if base.B2i32(c6 == 0)|base.B2i32(a2 == 0) != 0 {
		goto aN
	}
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
aQ:
	dp = m.G1
	if dp == 1 {
		J = G
		K = ak
		L = al
		N = am
		O = 2
		goto e
	}
	goto D
aJ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	an = c4
	ao = c5
	goto aK
aR:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ao
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	goto aQ
aL:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a2 = dd
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5099(m, an, ao, 25253025)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = 0
	ds = m.G0
	ar = ds - 16
	if 174 < uint32(g) {
		goto aS
	}
	v = g
aT:
	if v == 0 {
		o = H
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(dt) <= uint32(v) {
		o = H
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	a6 = as + 20
	du = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if du&1 == 0 {
		goto aU
	}
	at = a6
aV:
	a7 = int32(uint32(v) >> 9)
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dw) <= uint32(a7) {
		I = H
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = *(*int32)(unsafe.Add(a, uint32(dx+a7<<2)))
	if au == 0 {
		I = H
		goto p
	}
	a8 = au + 20
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dy&1 == 0 {
		goto aW
	}
	a9 = a8
aX:
	I = a9 + v&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ar + 12
	av = 0
	if I == av {
		o = av
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if aw == 0 {
		o = av
		goto d
	}
	ba = aw + 16
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	if dA&32 == 0 {
		o = ba
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = dB
d:
	ax = o
	goto H
aS:
	v = int32(uint32(g) >> 4)
	goto aT
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(a6)))
	at = dv
	goto aV
aW:
	dz = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dz
	goto aX
I:
	m.StepsLeft = b - 1
	Fn5102(m, ap, q, ax, aq)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		J = ap
		K = ax
		L = aq
		N = a5
		O = 3
		goto e
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7725(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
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
	Fn5036(m, k, 25274046, r)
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
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ba, bb, bc, bd, be, g, bf, bg, bh, bi, bj, bk, bl, d, e int32
	var f, av, W, aw, h, bm, bn, bo, bp, bq, br, bs, i, bt, bu, ax int32
	var bv, C, x, bw, ay, bx, by, bz, bA, bB, az, bC, bD, D, X, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, aA, bM, bN, aB, bO, bP, bQ, bR, bS int32
	var bT, bU, aC, bV, bW, bX, aD, bY, c, bZ, y, b0, aE, aF, Y, b1 int32
	var b2, aG, b3, aH, b4, b5, aI, Z, aJ, b6, b7, b8, j, n, b9, aK int32
	var ca, E, cb, cc, cd, ce, cf, o, cg, ch, ci, cj, ck, cl, aa, F int32
	var ab, z, ac, aL, cm, cn, co, cp, cq, cr, cs, ad, ct, cu, k, ae int32
	var G, af, A, cv, aM, ag, cw, aN, aO, cx, cy, ah, cz, aP, ai, aj int32
	var cA, cB, aQ, cC, aR, cD, aS, aT, aU, aV, cE, cF, cG, cH, cI, cJ int32
	var p, cK, cL, cM, aW, cN, ak, cO, H, cP, cQ, cR, cS, cT, cU, I int32
	var cV, cW, cX, cY, J, al, am, an, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var aX, aY, c7, c8, aZ, c9, da, db, dc, dd, de, df, K, dg, dh, di int32
	var a0, dj, a1, L, dk, a2, B, N, dl, a3, ao, dm, a4, a5, O, P int32
	var dn, do, dp, dq, dr, ds, ap, dt, du, dv, Q, aq, ar, dw, dx, dy int32
	var dz, dA, dB, dC, dD, a6, a7, dE, dF, a8, dG, dH, dI, dJ, dK, dL int32
	var dM, as, dN, dO, dP, a9, dQ, at, dR, R, S, T, U, V, dS, dT int32
	var au, dU, dV, dW, q, r, s, t, u, v, dX, dY, dZ, d0, d1, d2 int32
	var l, d3, d4, d5 int32
	w = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	d = l0
	e = l1
	f = l2
	av = w
	W = w
	aw = w
	h = w
k:
	bm = m.G1
	if bm == 2 {
		goto l
	}
	i = w
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	C = av
	x = aw
o:
	bw = m.G1
	ay = 0
	if base.B2i32(bw == ay)|base.B2i32(i == ay) != 0 {
		goto p
	}
	c = C
q:
	bZ = m.G1
	if bZ != 0 {
		goto r
	}
	y = base.B2i32(c == 0)
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	Y = y
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aH = Y
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	j = aH
	n = h
y:
	b9 = m.G1
	aK = 0
	if n&base.B2i32(b9 == aK) == aK {
		goto z
	}
	H = c
A:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	a1 = H
C:
	L = a1
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	O = d
	P = e
F:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	at = L
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	R = O
	S = P
	T = at
	U = j
	V = n
c:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	au = R
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(i == 5) != 0 {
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
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bf
	e = bl
	f = bg
	av = bh
	W = bi
	aw = bj
	h = bk
	goto k
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = v
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = u
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 28
	m.StepsLeft = b
	return 0
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto m
n:
	bu = m.G0
	ax = bu - 16
	m.G0 = ax
	bv = *(*int32)(unsafe.Add(a, _consts[83]))
	C = bv
	x = ax
	goto o
p:
	bx = m.G1
	if bx == 2 {
		goto O
	}
	D = f
	X = C
P:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto Q
	}
	aA = 0
R:
	if base.B2i32(bE == 0)|base.B2i32(aA == 0) != 0 {
		goto S
	}
	aB = D
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		q = d
		r = e
		s = C
		t = W
		u = h
		v = 0
		goto a
	}
	c = aD
	goto q
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(az)))
	bD = *(*int32)(unsafe.Add(a, uint32(az)+4))
	D = bC
	X = bD
	goto P
V:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = D
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = X
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aD = 0
	goto d
Q:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aA = bL
	goto R
S:
	m.StepsLeft = b - 1
	bM = Fn10642(m, D, X, 2)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto V
	}
	aB = bM
	goto T
U:
	aD = aB
	goto d
r:
	y = W
	goto s
t:
	if y != 0 {
		R = d
		S = e
		T = c
		U = y
		V = h
		goto c
	}
	if c&3 != 0 {
		R = d
		S = e
		T = c
		U = y
		V = h
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(aE&31 != 5)
	if aE&31 != 5 {
		R = d
		S = e
		T = c
		U = aF
		V = h
		goto c
	}
	Y = aF
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn5398(m, c)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b3 = m.G1
	if b3 == aG {
		q = d
		r = e
		s = c
		t = Y
		u = h
		v = aG
		goto a
	}
	aH = b2
	goto w
x:
	b5 = m.G0
	aI = 16
	Z = b5 - aI
	m.G0 = Z
	m.StepsLeft = b - 1
	aJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aJ
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	b7 = Fn10781(m, b6)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aI
	b8 = *(*int32)(unsafe.Add(a, _consts[84]))
	j = b8
	n = base.B2i32(base.B2i32(b7 != 0) == 0)
	goto y
z:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto W
	}
	ak = c
X:
	cO = m.G1
	if cO == 0 {
		L = ak
		goto D
	}
	H = ak
	goto A
W:
	E = 0
	cb = m.G1
	if cb == 2 {
		goto Y
	}
	aa = c
	F = j
	ab = e
	z = E
	ac = E
	aL = E
Z:
	cm = m.G1
	if cm == 2 {
		goto aa
	}
	ad = E
ab:
	ct = m.G1
	if ct == 0 {
		goto ac
	}
	G = aa
	af = ab
	A = aL
ad:
	cv = m.G1
	if G != 0 {
		goto ae
	}
	aM = 1
af:
	ag = 0
	cw = m.G1
	if base.B2i32(cw == ag)|base.B2i32(ad == ag) != 0 {
		goto ag
	}
	aN = ag
ah:
	if aN != 0 {
		goto ai
	}
	ah = af
aj:
	cz = m.G1
	if cz == 0 {
		goto ak
	}
	ai = G
	aj = F
al:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ad == 1) != 0 {
		goto am
	}
	aR = z
an:
	cD = m.G1
	if cD == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		q = d
		r = e
		s = c
		t = j
		u = n
		v = 2
		goto a
	}
	ak = aW
	goto X
Y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aa = cg
	F = ch
	ab = ci
	z = cj
	ac = ck
	aL = cl
	goto Z
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aV
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	aW = 0
	goto e
aa:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ad = cs
	goto ab
ac:
	cu = m.G0
	k = cu - 32
	m.G0 = k
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	G = base.B2i32(z == ae)
	af = ae
	A = k
	goto ad
ae:
	aM = cv
	goto af
ag:
	aN = aM
	goto ah
ai:
	aO = 0
	m.StepsLeft = b - 1
	cx = Fn8050(m, z, ac, aO, -1)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aS = G
		aT = F
		aU = af
		aV = aO
		goto f
	}
	ah = cx
	goto aj
ak:
	aP = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = aP
	ai = A + 8
	aj = aP
	goto al
am:
	m.StepsLeft = b - 1
	cB = Fn11041(m, 5019, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cC = m.G1
	if cC == aQ {
		aS = ai
		aT = aj
		aU = ah
		aV = aQ
		goto f
	}
	aR = cB
	goto an
ao:
	m.G0 = A + 32
	aW = aR
	goto e
B:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	J = H
	al = j
	am = d
	an = e
aq:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	aX = 0
as:
	if base.B2i32(cZ == 0)|base.B2i32(aX == 0) != 0 {
		goto at
	}
	aZ = J
au:
	c9 = m.G1
	if c9 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		q = d
		r = e
		s = H
		t = j
		u = n
		v = 3
		goto a
	}
	a1 = a0
	goto C
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	cW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cV
	al = cW
	am = cX
	an = cY
	goto aq
aw:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = an
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	a0 = 0
	goto g
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aX = c6
	goto as
at:
	aY = 1
	m.StepsLeft = b - 1
	c7 = Fn10867(m, J, al, am, an, aY)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aY {
		goto aw
	}
	aZ = c7
	goto au
av:
	a0 = aZ
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	if f == 0 {
		goto h
	}
	if f&3 != 0 {
		goto h
	}
	B = f + 4
b:
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if N == 0 {
		goto ax
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if dl&8220 != 0 {
		goto ay
	}
	a4 = N
az:
	a5 = a4
aA:
	O = x + 12
	P = a5
	goto F
h:
	switch f {
	case 0:
		B = 28506244
		goto b
	default:
	case 2:
		goto aB
	case 6:
		goto aC
	}
	if f&1 != 0 {
		goto aD
	}
	a2 = 28507740
aE:
	B = a2
	goto b
aC:
	B = 28506240
	goto b
aB:
	B = 28506236
	goto b
aD:
	a2 = 28506172
	goto aE
ax:
	a5 = 0
	goto aA
ay:
	a3 = N
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(a3+20)))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if dm&8220 != 0 {
		a3 = ao
		goto aF
	}
	a4 = ao
	goto az
G:
	do = m.G1
	if do == 2 {
		goto aG
	}
	Q = 1
	aq = O
	ar = P
aH:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aI
	}
	a6 = 0
aJ:
	if base.B2i32(dw == 0)|base.B2i32(a6 == 0) != 0 {
		goto aK
	}
	a8 = Q
aL:
	dG = m.G1
	if dG == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G1
	if dQ == 1 {
		q = O
		r = P
		s = L
		t = j
		u = n
		v = 4
		goto a
	}
	at = a9
	goto H
aG:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Q = dt
	aq = du
	ar = dv
	goto aH
aN:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a7
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	a9 = 0
	goto i
aI:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a6 = dD
	goto aJ
aK:
	a7 = 0
	m.StepsLeft = b - 1
	dE = Fn7612(m, Q, aq, ar, a7)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aN
	}
	a8 = dE
	goto aL
aM:
	a9 = a8
	goto i
I:
	m.G0 = x + 16
	m.StepsLeft = b
	return at
J:
	dT = *(*int32)(unsafe.Add(a, _consts[53]))
	au = dT
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, au, 25246383, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		q = au
		r = S
		s = T
		t = U
		u = V
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, l, n, o, A, p, g, B, k, C, R, aK, aL, aM, aN, aO int32
	var aP, aQ, D, aR, r, aS, aT, S, T, E, aU, U, j, aV, aW, aX int32
	var aY, aZ, h, a0, a1, a2, a3, a4, a5, a6, a7, a8, c, q, F, s int32
	var G, V, W, X, H, a9, ba, bb, bc, bd, be, bf, I, bg, bh, Y int32
	var bi, bj, bk, Z, aa, bl, bm, t, u, J, K, bn, ab, bo, bp, ac int32
	var bq, ad, br, bs, ae, bt, bu, bv, v, L, N, O, bw, bx, af, by int32
	var ag, bz, ah, ai, aj, ak, al, bA, bB, bC, bD, bE, bF, i, bG, bH int32
	var bI, bJ, w, bK, bL, am, bM, P, Q, x, bN, bO, an, bP, b, bQ int32
	var ao, ap, bR, bS, y, bT, bU, aq, ar, as, at, bV, bW, bX, bY, bZ int32
	var b0, f, b1, b2, b3 int32
	var au, b4, b5, b6, b7 int64
	z = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	l = l0
	n = l1
	o = l2
	A = l3
	p = l4
	g = l5
	B = l6
	k = l7
	C = z
	R = z
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	D = z
h:
	aR = m.G1
	if aR != 0 {
		goto i
	}
	r = base.B2i32(p == 0)
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	E = r
l:
	aU = m.G1
	U = 0
	if base.B2i32(aU == U)|base.B2i32(D == U) != 0 {
		goto m
	}
n:
	w = E
a:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	P = n
	Q = C
	x = w
p:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(D == 1) != 0 {
		goto q
	}
	b = P
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	l = aA
	n = aB
	o = aC
	A = aD
	p = aE
	g = aF
	B = aG
	k = aH
	C = aJ
	R = aI
	goto f
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = at
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ar
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 40
	m.StepsLeft = d
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	D = aQ
	goto h
i:
	r = R
	goto j
k:
	if r != 0 {
		w = r
		goto a
	}
	aT = base.B2i32(g == 0)
	if g == 0 {
		w = aT
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = base.B2i32(S&32512 != 20224)
	if S&32512 != 20224 {
		w = T
		goto a
	}
	E = T
	goto l
m:
	j = 0
	aV = m.G1
	if aV == 2 {
		goto t
	}
	c = l
	q = j
	F = 25235159
	s = j
	G = j
	V = j
	W = j
	X = j
	H = j
u:
	a9 = m.G1
	if a9 == 2 {
		goto v
	}
	I = j
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	t = q
	u = V
	J = W
	K = X
y:
	bn = m.G1
	ab = 0
	if base.B2i32(bn == ab)|base.B2i32(I == ab) != 0 {
		goto z
	}
	ac = t
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	v = c
	L = ac
	N = G
	O = H
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
	ag = v
E:
	bz = m.G1
	if bz == 0 {
		goto F
	}
c:
	bJ = m.G1
	if bJ == 1 {
		aq = n
		ar = C
		as = E
		at = 0
		goto b
	}
	goto n
t:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a0
	q = a8
	F = a1
	s = a2
	G = a3
	V = a4
	W = a5
	X = a6
	H = a7
	goto u
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = al
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ak
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 36
	goto c
v:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	I = bf
	goto w
x:
	bh = m.G0
	Y = bh - 16
	m.G0 = Y
	if q != 0 {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Z = bj - bk
	aa = c + 144
H:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+180)))
	t = bm
	u = Y
	J = Z
	K = bl
	goto y
G:
	bi = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Z = bi
	aa = q + 8
	goto H
z:
	m.StepsLeft = d - 1
	bo = Fn6278(m, t)
	a = m.M
	d = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		ah = c
		ai = t
		aj = G
		ak = H
		al = 0
		goto d
	}
	ac = bo
	goto A
B:
	ad = c + 240
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bs = br | 4096
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	ae = c + 260
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	bu = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bv = *(*int32)(unsafe.Add(a, uint32(c+156)))
	v = bv
	L = ae
	N = bt
	O = bu
	goto C
D:
	m.StepsLeft = d - 1
	bx = Fn5035(m, N, O, K, J, v, F, s)
	a = m.M
	d = m.StepsLeft
	af = 1
	by = m.G1
	if by == af {
		ah = v
		ai = L
		aj = N
		ak = O
		al = af
		goto d
	}
	ag = bx
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	m.G0 = u + 16
	goto c
o:
	bL = base.B2i32(n == 150)
	if n == 150 {
		goto I
	}
	am = 36
J:
	bM = *(*int32)(unsafe.Add(a, uint32(l+204)))
	P = bL
	Q = bM
	x = am
	goto p
I:
	am = 40
	goto J
q:
	m.StepsLeft = d - 1
	bO = Fn7366(m, Q, x, 36, 4)
	a = m.M
	d = m.StepsLeft
	an = 1
	bP = m.G1
	if bP == an {
		aq = P
		ar = Q
		as = x
		at = an
		goto b
	}
	b = bO
	goto r
s:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = au
	*(*int64)(unsafe.Add(a, uint32(b+12))) = au
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x << 8 & 32512
	b4 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = b5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = p
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = o
	ao = l + 208
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR&32767 | bS<<15
	if g == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g+28))) = b
	b6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b7
	y = g
L:
	if o != 0 {
		goto M
	}
N:
	m.StepsLeft = d
	return y
K:
	y = b
	goto L
M:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bT&32767 | bU&-32768
	goto N
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, C, a3, a4, a5, j, ad, ae, a6, a7, a8 int32
	var a9, ba, bb, bc, af, bd, be, ag, ah, bf, bg, p, D, k, bh, ai int32
	var i, q, r, s, E, aj, F, ak, bi, al, am, G, bj, an, l, ao int32
	var ap, aq, ar, as, t, H, bk, bl, bm, I, at, bn, J, au, bo, av int32
	var u, aw, v, K, bp, bq, br, L, ax, bs, N, ay, bt, az, w, n int32
	var O, x, P, aA, Q, aB, bu, aC, R, bv, aD, aE, aF, f, S, bw int32
	var aG, g, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, c, o, T, y, U, aH, aI, aJ, V, bL, bM, bN, bO, bP, bQ int32
	var bR, W, bS, bT, aK, bU, bV, bW, aL, aM, bX, bY, z, A, X, Y int32
	var bZ, aN, b0, b1, aO, b2, aP, b3, b4, aQ, b5, b6, b7, B, Z, aa int32
	var ab, b8, b9, aR, ca, aS, cb, aT, aU, aV, aW, aX, cc, cd, ce, cf int32
	var cg, ch, e, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ac, ct int32
	var cu, cv int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	j = l0
	ad = h
	ae = h
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	af = h
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	p = ad
	D = h
	k = ae
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	S = p
q:
	bw = m.G1
	aG = 0
	if base.B2i32(bw == aG)|base.B2i32(af == aG) != 0 {
		goto r
	}
e:
	cm = m.G1
	if cm == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = a3
	ad = a5
	ae = a4
	goto k
u:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = k
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	m.StepsLeft = b
	return
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = bc
	goto m
n:
	be = m.G0
	ag = be - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j+128)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	p = bg
	D = bf
	k = ag
	goto o
p:
	if p == 0 {
		goto v
	}
	ai = p
	i = D
	q = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if uint32(r) < 2 {
		goto x
	}
	s = 0
	if uint32(i) < 2 {
		l = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if E <= 0 {
		l = s
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aj
	ak = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bi == l1 {
		goto z
	}
	al = ak - 1
	if al != 0 {
		F = F + 4
		ak = al
		goto y
	}
	l = s
b:
	ao = l | q&1
	ap = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if r != 0 {
		ai = r
		i = ap
		q = ao
		goto w
	}
	n = ap
	O = ao
f:
	x = 25215973
	if uint32(n) < 2 {
		f = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if P <= 0 {
		f = x
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = aA
	aB = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l1 == bu {
		goto B
	}
	aE = aB - 1
	if aE != 0 {
		Q = Q + 4
		aB = aE
		goto A
	}
	f = x
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	S = f
	goto q
g:
	if aF&1 == 0 {
		goto e
	}
	f = 25243543
	goto a
v:
	n = D
	O = h
	goto f
x:
	if r != 1 {
		n = i
		O = q
		goto f
	}
	aq = 25215973
	ar = j + 236
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	t = 0
	if as == t {
		u = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(as+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(H+86))))
	if bk&32 != 0 {
		goto C
	}
	I = H
D:
	at = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if at == 0 {
		u = t
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I+24)))
	J = bn
	au = at
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if l1 != bo {
		goto F
	}
	u = 1
c:
	if u == 0 {
		f = aq
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ar)))
	v = 0
	if aw == v {
		w = v
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K+86))))
	if bp&32 != 0 {
		goto G
	}
	L = K
H:
	ax = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if ax == 0 {
		w = v
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L+24)))
	N = bs
	ay = ax
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 129 != bt {
		goto J
	}
	w = 1
d:
	if w != 0 {
		f = aq
		goto a
	}
	aF = q
	goto g
z:
	am = E
	G = aj
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if bj == 129 {
		l = s
		goto b
	}
	an = am - 1
	if an != 0 {
		am = an
		G = G + 4
		goto K
	}
	l = 1
	goto b
C:
	bl = *(*int32)(unsafe.Add(a, uint32(H+108)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	I = bm
	goto D
F:
	av = au - 1
	if av != 0 {
		J = J + 4
		au = av
		goto E
	}
	u = t
	goto c
G:
	bq = *(*int32)(unsafe.Add(a, uint32(K+108)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	L = br
	goto H
J:
	az = ay - 1
	if az != 0 {
		N = N + 4
		ay = az
		goto I
	}
	w = v
	goto d
B:
	aC = P
	R = aA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	if bv == 129 {
		f = x
		goto a
	}
	aD = aC - 1
	if aD != 0 {
		aC = aD
		R = R + 4
		goto L
	}
	aF = O
	goto g
r:
	g = 0
	bx = m.G1
	if bx == 2 {
		goto M
	}
	c = j
	o = g
	T = S
	y = k
	U = g
	aH = g
	aI = g
	aJ = g
	V = g
N:
	bL = m.G1
	if bL == 2 {
		goto O
	}
	W = g
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	z = o
	A = aH
	X = aI
	Y = aJ
R:
	bZ = m.G1
	aN = 0
	if base.B2i32(bZ == aN)|base.B2i32(W == aN) != 0 {
		goto S
	}
	aO = z
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	B = c
	Z = aO
	aa = U
	ab = V
V:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(W == 1) != 0 {
		goto W
	}
	aS = B
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
h:
	cl = m.G1
	if cl == 1 {
		goto u
	}
	goto e
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bC
	o = bK
	T = bD
	y = bE
	U = bF
	aH = bG
	aI = bH
	aJ = bI
	V = bJ
	goto N
i:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aX
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aW
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 36
	goto h
O:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	W = bR
	goto P
Q:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	if o != 0 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aL = bV - bW
	aM = c + 144
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	bY = *(*int32)(unsafe.Add(a, uint32(c+180)))
	z = bY
	A = aK
	X = aL
	Y = bX
	goto R
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aL = bU
	aM = o + 8
	goto aa
S:
	m.StepsLeft = b - 1
	b0 = Fn6278(m, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aT = c
		aU = z
		aV = U
		aW = V
		aX = 0
		goto i
	}
	aO = b0
	goto T
U:
	aP = c + 240
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	b4 = b3 | 4096
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	aQ = c + 260
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c+152)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	B = b7
	Z = aQ
	aa = b5
	ab = b6
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn5035(m, aa, ab, Y, X, B, T, y)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ca = m.G1
	if ca == aR {
		aT = B
		aU = Z
		aV = aa
		aW = ab
		aX = aR
		goto i
	}
	aS = b9
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS
	m.G0 = A + 16
	goto h
s:
	m.G0 = k + 16
	goto t
}
func Fn7929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, be, bf, bg, bh, bi, d, bj, bk, bl, bm, bn, bo, bp, i, e int32
	var al, am, an, J, ao, bq, br, bs, bt, bu, bv, bw, K, bx, by, ap int32
	var aq, L, j, k, bz, bA, N, ar, as, at, bB, v, w, x, au, av int32
	var bC, aw, ax, bD, bE, ay, bF, bG, az, aA, aB, aC, O, P, bH, bI int32
	var bJ, aD, aE, Q, aF, l, aG, R, n, bK, aH, c, y, bL, bM, aI int32
	var bN, z, bO, S, o, bP, T, aJ, bQ, bR, U, aK, bS, bT, V, aL int32
	var bU, bV, aM, A, bW, W, B, aN, bX, bY, X, aO, bZ, b0, b1, Y int32
	var C, b2, Z, p, b3, aa, aP, b4, b5, ab, aQ, b6, b7, ac, aR, b8 int32
	var b9, aS, D, ca, ad, aT, E, F, cb, ae, cc, cd, ce, cf, cg, q int32
	var ch, ci, cj, ck, cl, G, H, I, r, aU, cm, cn, co, cp, cq, cr int32
	var cs, af, ct, cu, aV, cv, cw, h, aW, cx, cy, aX, aY, cz, cA, ag int32
	var cB, cC, cD, ah, ai, aj, cE, ak, cF, cG, cH, aZ, a0, a1, a2, a3 int32
	var cI, cJ, cK, cL, cM, cN, s, cO, cP, cQ, a4, cR, t, u, cS, a5 int32
	var a6, cT, a7, a8, a9, ba, bb, bc, bd, cU, cV, cW, cX, cY, cZ, f int32
	var c0, c1, c2 int32
	_ = cF
	g = 0
	be = m.G1
	if be == 2 {
		goto l
	}
	i = l0
	e = l1
	al = g
	am = g
	an = g
	J = g
	ao = g
m:
	bq = m.G1
	if bq == 2 {
		goto n
	}
	K = g
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	L = al
	j = an
	k = ao
q:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto r
	}
	if L != 0 {
		goto b
	}
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(j+N)))
	as = e + N
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	bB = *(*int32)(unsafe.Add(a, uint32(at+N)))
	v = at
	w = ar
	x = as
	au = base.B2i32(ar == bB)
s:
	if au != 0 {
		goto t
	}
	av = 1
u:
	if av != 0 {
		goto v
	}
	aC = e
	O = v
	P = j
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	aD = aC
	aE = P
	Q = x
y:
	aF = i
	l = aD
	aG = O
	R = w
	n = aE
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto A
	}
	c = aF
	y = aG
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	E = c
	F = y
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(K == 1) != 0 {
		goto E
	}
F:
	t = E
	u = F
a:
	cS = m.G1
	if cS == 0 {
		goto G
	}
b:
	cT = m.G1
	if cT == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i = bj
	e = bk
	al = bl
	am = bp
	an = bm
	J = bn
	ao = bo
	goto m
d:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bd
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ba
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 28
	m.StepsLeft = b
	return
n:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	K = bw
	goto o
p:
	by = m.G0
	ap = by - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	L = base.B2i32(aq == 0)
	j = aq
	k = ap
	goto q
r:
	v = L
	w = am
	x = J
	au = J
	goto s
t:
	av = bz
	goto u
v:
	bC = m.G1
	aw = 0
	if base.B2i32(bC == aw)|base.B2i32(K == aw) != 0 {
		goto J
	}
K:
	bE = m.G1
	if bE != 0 {
		goto L
	}
	ay = e + 8
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	az = ay
	aA = bF
	aB = bG
M:
	aC = az
	O = aB
	P = aA
	goto w
J:
	ax = 0
	m.StepsLeft = b - 1
	Fn7942(m, i, 25194474, ax)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		a7 = i
		a8 = e
		a9 = v
		ba = w
		bb = j
		bc = x
		bd = ax
		goto d
	}
	goto K
L:
	az = e
	aA = j
	aB = v
	goto M
x:
	if w <= 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = bJ
	aE = bI
	Q = i + 148
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	c = aH
	y = base.B2i32(aH == 0)
	goto B
C:
	if y != 0 {
		t = c
		u = y
		goto a
	}
	bM = base.B2i32(c == 3889)
	if c == 3889 {
		t = c
		u = bM
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	bN = base.B2i32(aI < 0)
	if aI < 0 {
		t = c
		u = bN
		goto a
	}
	if uint32(c) < 175 {
		goto c
	}
	if c&14 != 0 {
		goto c
	}
	z = 0
	bO = m.G0
	S = bO - 16
	if 174 < uint32(c) {
		goto N
	}
	o = c
O:
	if o == 0 {
		W = z
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bP) <= uint32(o) {
		W = z
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	aJ = T + 20
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if bQ&1 == 0 {
		goto P
	}
	U = aJ
Q:
	aK = int32(uint32(o) >> 9)
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bS) <= uint32(aK) {
		A = z
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bT+aK<<2)))
	if V == 0 {
		A = z
		goto f
	}
	aL = V + 20
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bU&1 == 0 {
		goto R
	}
	aM = aL
S:
	A = aM + o&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = S + 12
	if A == 0 {
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A+4)))
	W = bW
e:
	B = W
U:
	if B == 0 {
		goto c
	}
	aN = B + 16
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bX&32 != 0 {
		goto V
	}
	X = aN
W:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bZ = base.B2i32(aO == 95)
	if aO == 95 {
		t = bZ
		u = X
		goto a
	}
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	C = 0
	b2 = m.G0
	Z = b2 - 16
	if 174 < uint32(Y) {
		goto X
	}
	p = Y
Y:
	if p == 0 {
		ad = C
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b3) <= uint32(p) {
		ad = C
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	aP = aa + 20
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if b4&1 == 0 {
		goto Z
	}
	ab = aP
aa:
	aQ = int32(uint32(p) >> 9)
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(b6) <= uint32(aQ) {
		D = C
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(b7+aQ<<2)))
	if ac == 0 {
		D = C
		goto h
	}
	aR = ac + 20
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if b8&1 == 0 {
		goto ab
	}
	aS = aR
ac:
	D = aS + p&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Z + 12
	if D == 0 {
		goto ad
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ad = ca
g:
	aT = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	E = b0
	F = b1
	goto D
N:
	o = int32(uint32(c) >> 4)
	goto O
P:
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	U = bR
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bV
	goto S
T:
	B = 0
	goto U
V:
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	X = bY
	goto W
X:
	p = int32(uint32(Y) >> 4)
	goto Y
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ab = b5
	goto aa
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = b9
	goto ac
ad:
	aT = 0
	goto ae
E:
	ae = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	G = E
	H = F
	I = 25387761
	r = k
	aU = ae
ag:
	cm = m.G1
	if cm == 2 {
		goto ah
	}
	af = ae
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	h = aU
	aW = ae
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
am:
	cy = m.G1
	aX = 0
	if base.B2i32(cy == aX)|base.B2i32(af == aX) != 0 {
		goto an
	}
	ag = r
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	ah = G
	ai = H
	aj = I
aq:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(af == 1) != 0 {
		goto ar
	}
i:
	cH = m.G1
	if cH == 0 {
		goto as
	}
j:
	a4 = 1
	cR = m.G1
	if cR == a4 {
		a7 = E
		a8 = l
		a9 = F
		ba = R
		bb = n
		bc = Q
		bd = a4
		goto d
	}
	goto F
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	G = ch
	H = ci
	I = cj
	r = ck
	aU = cl
	goto ag
k:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a3
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = h
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	goto j
ah:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ai
aj:
	cu = m.G0
	aV = cu - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	cv = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	h = aV
	aW = base.B2i32(cw == 2)
	goto ak
al:
	if aW != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	goto am
an:
	aY = 0
	m.StepsLeft = b - 1
	cz = Fn5044(m, aY, G, H, I, r)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aZ = G
		a0 = H
		a1 = I
		a2 = r
		a3 = aY
		goto k
	}
	ag = cz
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	cD = *(*int32)(unsafe.Add(a, _consts[86]))
	ah = cD
	ai = h + 12
	aj = cC
	goto aq
ar:
	ak = 1
	m.StepsLeft = b - 1
	cF = Fn10953(m, aj, ah, ak, ai)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == ak {
		aZ = ah
		a0 = ai
		a1 = aj
		a2 = ag
		a3 = ak
		goto k
	}
	goto i
as:
	m.G0 = h + 16
	goto j
G:
	a5 = 4
	a6 = R - 1
	if a6 != 0 {
		aF = t
		l = l + a5
		aG = u
		R = a6
		n = n + a5
		goto z
	}
	goto b
H:
	m.G0 = k + 16
	goto I
}
func Fn7966(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, e, I, J int32
	var K, L, N, az, aA, aB, aC, aD, aE, aF, w, aG, aH, n, aI, O int32
	var P, Q, aJ, x, k, y, c, o, aK, z, R, S, aL, A, T, U int32
	var V, W, f, p, aM, aN, q, aO, l, aP, X, aQ, aR, r, aS, Y int32
	var B, aT, s, Z, C, D, aa, ab, aU, i, ac, ad, E, F, aV, ae int32
	var t, af, aW, ag, u, G, aX, aY, ah, aZ, H, a0, v, a1, ai, d int32
	var a2, aj, a3, ak, al, am, an, a4, a5, a6, a7, a8, a9, j, ba, bb int32
	var bc int32
	g = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	e = l0
	I = g
	J = g
	K = g
	L = g
	N = g
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	w = g
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	n = I
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	x = n
	k = J
	y = K
	c = L
	o = N
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	V = x
m:
	W = V
	f = k
	p = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto o
	}
	q = W
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	l = q
r:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(w == X) != 0 {
		goto s
	}
	r = p
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	Y = l
	B = r
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	D = Y
	aa = f
	ab = B
x:
	aU = m.G1
	if aU == 0 {
		d = D
		goto a
	}
	i = D
	ac = aa
	ad = ab
y:
	E = ac
	F = ad
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto A
	}
	u = E
	G = F
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
	H = G
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	v = i
b:
	a1 = m.G1
	if a1 != 0 {
		goto F
	}
	ai = 2
G:
	d = ai
a:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	aj = d
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	I = ay
	J = au
	K = ax
	L = av
	N = aw
	goto e
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = an
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	w = aF
	goto g
h:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aH
	goto i
j:
	if n != 0 {
		aj = n
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	P = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[57]))
	x = base.B2i32(aJ != Q)
	k = P
	y = O
	c = O + P
	o = Q
	goto k
l:
	if x == 0 {
		goto L
	}
	U = base.B2i32(uint32(k) < uint32(c))
	if U == 0 {
		goto M
	}
	V = U
	goto m
L:
	if uint32(c) <= uint32(k) {
		goto N
	}
	z = k
	R = y
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aL = base.B2i32(S < 0)
	if S < 0 {
		v = aL
		goto b
	}
	A = 1
	T = R - A
	if T != 0 {
		z = z + A
		R = T
		goto O
	}
	d = A
	goto a
N:
	d = 1
	goto a
M:
	d = 1
	goto a
o:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	q = base.B2i32(0 <= aN)
	goto p
q:
	if q != 0 {
		Y = q
		B = p
		goto v
	}
	l = 3
	goto r
s:
	m.StepsLeft = b - 1
	aQ = Fn4605(m, f, c, o)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ak = l
		al = f
		am = p
		an = 0
		goto c
	}
	r = aQ
	goto t
u:
	if r <= 0 {
		d = l
		goto a
	}
	i = l
	ac = f
	ad = r
	goto y
w:
	s = 1
	Z = f + s
	C = B - s
	if C != 0 {
		W = s
		f = Z
		p = C
		goto n
	}
	D = s
	aa = Z
	ab = C
	goto x
A:
	ae = E + F
	if uint32(c) <= uint32(ae) {
		v = i
		goto b
	}
	t = ae
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aW = base.B2i32(af < 0)
	if af < 0 {
		goto Q
	}
	ag = t + 1
	if c != ag {
		t = ag
		goto P
	}
	v = i
	goto b
Q:
	u = t
	G = aW
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn4605(m, u, c, o)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		ak = i
		al = u
		am = G
		an = ah
		goto c
	}
	H = aY
	goto D
E:
	if H <= 0 {
		d = i
		goto a
	}
	E = u
	F = H
	goto z
F:
	ai = v
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto I
K:
	m.StepsLeft = b
	return aj
}
func Fn8098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bd, be, bf, bg, bh, u, bi, bj, bk, bl, l, ao, ap, aq, bm int32
	var bn, bo, bp, bq, br, bs, n, bt, bu, ar, as, at, au, h, N, o int32
	var bv, O, bw, v, P, bx, av, Q, by, bz, bA, bB, bC, R, bD, bE int32
	var bF, e, aw, ax, bG, bH, bI, bJ, bK, bL, bM, S, bN, ay, bO, az int32
	var bP, w, i, bQ, aA, bR, bS, c, bT, bU, bV, aB, T, bW, aC, bX int32
	var bY, aD, aE, aF, aG, bZ, b0, b1, b2, b3, b4, U, b5, b6, b7, V int32
	var b8, W, b9, X, Y, aH, ca, Z, aI, aJ, aK, aL, cb, aM, cc, x int32
	var y, p, cd, ce, z, cf, cg, aN, ch, aa, ci, ab, cj, ck, aO, q int32
	var cl, cm, j, aP, cn, aQ, co, aR, cp, aS, r, A, aT, cq, cr, ac int32
	var cs, ct, cu, cv, cw, ad, cx, cy, cz, s, aU, aV, cA, cB, cC, cD int32
	var cE, cF, cG, aW, cH, aX, cI, B, C, cJ, aY, ae, cK, cL, f, cM int32
	var af, aZ, cN, a0, a1, cO, cP, cQ, cR, cS, cT, ag, cU, cV, cW, a2 int32
	var cX, a3, ah, cY, ai, cZ, a4, aj, c0, c1, c2, c3, c4, D, c5, c6 int32
	var c7, c8, g, E, a5, ak, c9, da, db, dc, dd, de, df, al, dg, dh int32
	var F, di, a6, dj, dk, d, dl, am, dm, dn, a7, do, dp, a8, dq, a9 int32
	var ba, bb, dr, ds, dt, du, dv, dw, G, dx, dy, dz, an, dA, bc, t int32
	var dB, H, I, J, K, dC, dD, dE, dF, dG, dH, L, dI, dJ, dK int32
	k = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	l = l0
	ao = k
	ap = k
	aq = k
k:
	bm = m.G1
	if bm == 2 {
		goto l
	}
	n = k
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	au = k
	h = ao
	N = ap
	o = aq
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	v = l
	P = N
q:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(n == av) != 0 {
		goto r
	}
	W = o
s:
	b9 = m.G1
	if b9 == 0 {
		t = W
		goto a
	}
	X = v
	Y = P
	aH = W
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	x = X
	y = Y
	p = aH
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	z = x
x:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	aa = z
z:
	ci = m.G1
	if ci == 0 {
		q = aa
		goto A
	}
	ab = aa
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	aO = ab
D:
	q = aO
A:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	r = q
	A = y
F:
	aT = 1
	cq = m.G1
	if cq|A == 0 {
		ah = r<<(uint(aT)%32) | aT
		goto G
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	a3 = r
I:
	ah = a3
G:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	ai = ah
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
	bc = p
M:
	t = bc
a:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = bi
	ao = bl
	ap = bj
	aq = bk
	goto k
b:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = K
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	m.StepsLeft = b
	return 0
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	n = bs
	goto m
n:
	bu = m.G0
	ar = bu - 16
	m.G0 = ar
	as = 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	au = base.B2i32(at&14 == as)
	h = ar
	N = at
	o = as
	goto o
p:
	if au == 0 {
		X = l
		Y = N
		aH = o
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bw = base.B2i32(O == 0)
	if O == 0 {
		t = o
		goto a
	}
	v = O
	P = bw
	goto q
r:
	Q = 0
	by = m.G1
	if by == 2 {
		goto O
	}
	e = v
	aw = Q
	ax = Q
P:
	bG = m.G1
	if bG == 2 {
		goto Q
	}
	S = Q
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	w = aw
	i = ax
T:
	bQ = m.G1
	aA = 0
	if base.B2i32(bQ == aA)|base.B2i32(S == aA) != 0 {
		goto U
	}
	c = w
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	T = e
X:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(S == 1) != 0 {
		goto Y
	}
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		H = v
		I = P
		J = o
		K = 0
		goto b
	}
	W = V
	goto s
O:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = bD
	aw = bF
	ax = bE
	goto P
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aG
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	V = 0
	goto c
Q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	S = bM
	goto R
S:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay&8192 != 0 {
		goto ab
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	az = bO
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[46]))
	w = bP
	i = az
	goto T
ab:
	az = int32(uint32(ay)>>15) & 127
	goto ac
U:
	m.StepsLeft = b - 1
	bR = Fn3964(m, w, i)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aE = e
		aF = w
		aG = 0
		goto f
	}
	c = bR
	goto V
W:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bU&32 != 0 {
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aB = bV
ae:
	T = aB
	goto X
ad:
	aB = e + 12
	goto ae
Y:
	m.StepsLeft = b - 1
	Fn3968(m, c, 0, i, T, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		aE = T
		aF = c
		aG = aC
		goto f
	}
	goto Z
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = i
		V = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD&-4161537 | i<<15
	V = c
	goto c
u:
	Z = X
	aI = Y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = aI & 15
	aK = base.B2i32(aJ != 6)
	if aK != 0 {
		x = Z
		y = aJ
		p = aK
		goto v
	}
	aL = 8
	cb = *(*int32)(unsafe.Add(a, uint32(Z+aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(cb+aL)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	Z = aM
	aI = cc
	goto af
w:
	switch y {
	case 0:
		ab = x
		goto B
	default:
	case 4:
		goto ag
	}
	t = 2
	goto a
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(x+8)))
	z = ce
	goto x
y:
	m.StepsLeft = b - 1
	cg = Fn8067(m, z, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ch = m.G1
	if ch == aN {
		H = z
		I = y
		J = p
		K = aN
		goto b
	}
	aa = cg
	goto z
C:
	ck = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aO = ck
	goto D
E:
	if q == 0 {
		goto ah
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	j = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if j == 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	if aP&31 == 5 {
		aR = j
		goto ai
	}
g:
	if aP&8192 != 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aQ = cn
ak:
	co = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = co
ai:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	cp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(cp+36)))
	r = aS
	A = base.B2i32(aS+1073741824 < 0)
	goto F
ah:
	t = 2
	goto a
aj:
	aQ = j + 12
	goto ak
H:
	ac = 0
	cs = m.G1
	if cs == 2 {
		goto al
	}
	s = r
	aU = ac
	aV = ac
am:
	cA = m.G1
	if cA == 2 {
		goto an
	}
	aW = ac
ao:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	B = aU
	C = aV
aq:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(aW == aY) != 0 {
		goto ar
	}
	f = B
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cX = m.G1
	if cX == 1 {
		H = r
		I = A
		J = p
		K = 2
		goto b
	}
	a3 = a2
	goto I
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 12
	cw = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	s = cx
	aU = cy
	aV = cz
	goto am
au:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = C
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	a2 = 0
	goto h
an:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aW = cG
	goto ao
ap:
	aX = s >> 31
	cI = *(*int32)(unsafe.Add(a, _consts[23]))
	B = cI
	C = aX ^ s - aX
	goto aq
ar:
	ae = 1
	m.StepsLeft = b - 1
	cK = Fn4174(m, B, ae, ae)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == ae {
		goto au
	}
	f = cK
	goto as
at:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af&16384 != 0 {
		goto av
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = C
	a0 = af
	a1 = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = a1
	if s < 0 {
		goto ax
	}
ay:
	a2 = f
	goto h
av:
	aZ = af&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	a0 = aZ
	a1 = C
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 & -8193
	goto ay
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	ai = h + 8
	goto K
L:
	a4 = 2
	aj = 0
	c0 = m.G1
	if c0 == a4 {
		goto az
	}
	g = a4
	E = ai
	a5 = aj
	ak = aj
aA:
	c9 = m.G1
	if c9 == 2 {
		goto aB
	}
	al = aj
aC:
	dg = m.G1
	if dg == 0 {
		goto aD
	}
	F = a5
aE:
	di = m.G1
	a6 = 0
	if base.B2i32(di == a6)|base.B2i32(al == a6) != 0 {
		goto aF
	}
	d = F
aG:
	dl = m.G1
	if dl != 0 {
		goto aH
	}
	am = base.B2i32(g <= 0)
aI:
	dm = m.G1
	if dm == 0 {
		goto aJ
	}
aK:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(al == 1) != 0 {
		goto aL
	}
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
d:
	dq = m.G1
	if dq == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		H = ai
		I = A
		J = p
		K = 3
		goto b
	}
	bc = an
	goto M
az:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = c5
	E = c8
	a5 = c6
	ak = c7
	goto aA
i:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bb
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ba
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	an = 0
	goto e
aB:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	al = df
	goto aC
aD:
	dh = *(*int32)(unsafe.Add(a, _consts[46]))
	F = dh
	goto aE
aF:
	m.StepsLeft = b - 1
	dj = Fn3964(m, F, g)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a9 = F
		ba = ak
		bb = 0
		goto i
	}
	d = dj
	goto aG
aH:
	am = ak
	goto aI
aJ:
	if am != 0 {
		goto d
	}
	if E == 0 {
		goto d
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3968(m, d, 0, g, E, d)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	do = m.G1
	if do == a7 {
		a9 = d
		ba = am
		bb = a7
		goto i
	}
	goto aM
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8&-4161537 | g<<15
	an = d
	goto e
aO:
	an = d
	goto e
N:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
}
func Fn8137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ca, cb, cc, cd, ce, j, cf, cg, ch, ci, cj, ck, v, J, K int32
	var ba, aw, L, cl, cm, cn, co, cp, cq, cr, k, cs, ct, bb, l, cu int32
	var bc, bd, cv, cw, cx, cy, cz, be, cA, cB, c, bf, cC, cD, cE, cF int32
	var cG, cH, cI, w, cJ, N, cK, bg, bh, cL, cM, ax, bi, cN, ay, az int32
	var O, aA, cO, bj, bk, cP, cQ, P, cR, bl, cS, cT, bm, cU, Q, cV int32
	var cW, R, cX, cY, cZ, S, c0, c1, c2, T, c3, U, V, W, c4, c5 int32
	var c6, c7, c8, c9, bn, da, db, dc, bo, dd, n, de, df, X, dg, Y int32
	var dh, di, dj, dk, dl, o, dm, dn, do, dp, dq, dr, aB, Z, aC, x int32
	var aD, bp, ds, dt, du, dv, dw, dx, dy, aE, dz, dA, f, aF, aa, aG int32
	var y, dB, bq, aH, dC, br, bs, dD, dE, aI, dF, bt, aJ, aK, dG, dH int32
	var bu, dI, bv, dJ, bw, bx, by, bz, dK, dL, dM, dN, dO, dP, p, dQ int32
	var dR, dS, bA, bB, dT, g, dU, aL, bC, dV, dW, ab, dX, dY, aM, q int32
	var z, dZ, bD, d0, d1, d2, d3, d4, bE, d5, d6, d, bF, d7, d8, d9 int32
	var ea, eb, ec, ed, A, ee, ac, ef, bG, bH, eg, eh, aN, bI, ei, aO int32
	var aP, ad, aQ, ej, bJ, bK, ek, el, ae, em, bL, en, eo, bM, ep, af int32
	var eq, er, ag, es, et, eu, ah, ev, ew, ex, ai, ey, aj, ak, al, ez int32
	var eA, eB, eC, eD, eE, bN, eF, eG, eH, bO, eI, aR, eJ, am, eK, aS int32
	var bP, eL, eM, eN, eO, eP, an, eQ, eR, eS, eT, ao, h, ap, aT, eU int32
	var eV, eW, eX, eY, eZ, e0, aU, e1, bQ, e2, e3, e, e4, aV, e5, e6 int32
	var bR, e7, e8, bS, e9, bT, bU, bV, fa, fb, fc, fd, fe, ff, aq, fg int32
	var fh, fi, aW, fj, ar, fk, fl, fm, bW, fn, fo, aX, aY, fp, as, fq int32
	var fr, fs, ft, fu, r, fv, fw, fx, fy, fz, fA, aZ, at, a0, B, a1 int32
	var bX, fB, fC, fD, fE, fF, fG, fH, a2, fI, fJ, i, a3, au, a4, C int32
	var fK, bY, a5, fL, bZ, b0, fM, fN, a6, fO, b1, a7, a8, fP, fQ, b2 int32
	var fR, b3, fS, b4, b5, b6, b7, fT, fU, fV, fW, fX, fY, s, fZ, f0 int32
	var f1, b8, f2, av, f3, b9, f4, f5, a9, f6, f7, D, E, F, G, H int32
	var I, f8, f9, ga, gb, gc, gd, t, ge, gf, gg int32
	u = 0
	ca = m.G1
	if ca == 2 {
		goto q
	}
	v = l0
	J = l1
	K = u
	ba = u
	aw = u
	L = u
r:
	cl = m.G1
	if cl == 2 {
		goto s
	}
	k = u
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	l = ba
v:
	cu = m.G1
	bc = 0
	if base.B2i32(cu == bc)|base.B2i32(k == bc) != 0 {
		goto w
	}
	n = aw
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	X = J
z:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	g = K
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	aM = v
	q = X
	z = L
D:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	aR = aM
F:
	eJ = m.G1
	if eJ == 0 {
		goto G
	}
	am = aR
H:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	ar = am
J:
	fk = m.G1
	if fk == 0 {
		goto K
	}
	aX = q
	aY = g
L:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	av = ar
N:
	f3 = m.G1
	if f3 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = cf
	J = ck
	K = cg
	ba = ch
	aw = ci
	L = cj
	goto r
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = I
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = H
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 24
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
	k = cr
	goto t
u:
	ct = m.G0
	bb = ct - 16
	m.G0 = bb
	l = bb
	goto v
w:
	bd = 0
	cv = m.G1
	if cv == 2 {
		goto P
	}
	c = J
	bf = bd
Q:
	cC = m.G1
	if cC == 2 {
		goto R
	}
	w = bd
S:
	cJ = m.G1
	if cJ != 0 {
		goto T
	}
	N = base.B2i32(c == 0)
U:
	cK = m.G1
	if cK == 0 {
		goto V
	}
	aA = N
W:
	cO = m.G1
	bj = 0
	if base.B2i32(cO == bj)|base.B2i32(w == bj) != 0 {
		goto X
	}
	P = aA
Y:
	cR = m.G1
	if P != 0 {
		goto Z
	}
	bl = 1
aa:
	if bl == 0 {
		T = c
		goto d
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(w == 1) != 0 {
		goto ab
	}
	Q = c
ac:
	cV = m.G1
	if cV == 0 {
		goto ad
	}
	R = P
ae:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(w == 2) != 0 {
		goto af
	}
	S = Q
ag:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(w == 3) != 0 {
		goto ah
	}
ai:
	c2 = m.G1
	if c2 == 0 {
		goto aj
	}
	T = S
d:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dd = m.G1
	if dd == 1 {
		D = v
		E = J
		F = K
		G = aw
		H = L
		I = 0
		goto a
	}
	n = bo
	goto x
P:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(be)))
	cB = *(*int32)(unsafe.Add(a, uint32(be)+4))
	c = cA
	bf = cB
	goto Q
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = W
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = U
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = V
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	bo = 0
	goto j
R:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	w = cI
	goto S
T:
	N = bf
	goto U
V:
	if N != 0 {
		O = N
		goto e
	}
	bg = c & 3
	if bg != 0 {
		O = bg
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = base.B2i32(bh&31 != 12)
	if bh&31 != 12 {
		O = cL
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = cM & -2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 27855536 {
		T = c
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if bi != 0 {
		ax = bi
		goto al
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ay = cN & -2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 27855664 {
		T = c
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if az != 0 {
		ay = az
		goto am
	}
	O = az
e:
	aA = O
	goto W
X:
	bk = 1
	m.StepsLeft = b - 1
	cP = Fn10979(m, c, 3569, bk)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bk {
		U = c
		V = aA
		W = 0
		goto b
	}
	P = cP
	goto Y
Z:
	bl = cR
	goto aa
ab:
	m.StepsLeft = b - 1
	cT = Fn9487(m, 25287709, 27)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cU = m.G1
	if cU == bm {
		U = c
		V = P
		W = bm
		goto b
	}
	Q = cT
	goto ac
ad:
	cW = *(*int32)(unsafe.Add(a, _consts[53]))
	R = cW
	goto ae
af:
	m.StepsLeft = b - 1
	cY = Fn5040(m, R, Q)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		U = Q
		V = R
		W = 2
		goto b
	}
	S = cY
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5210(m, S)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		U = S
		V = R
		W = 3
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bo = T
	goto j
y:
	df = *(*int32)(unsafe.Add(a, _consts[87]))
	X = df
	goto z
A:
	Y = 0
	dh = m.G1
	if dh == 2 {
		goto an
	}
	aB = X
	Z = 3201
	aC = Y
	x = 3817
	aD = v
	bp = Y
ao:
	ds = m.G1
	if ds == 2 {
		goto ap
	}
	aE = Y
aq:
	dz = m.G1
	if dz == 0 {
		goto ar
	}
	aa = aB
	aG = aC
	y = bp
as:
	dB = m.G1
	if aa != 0 {
		goto at
	}
	bq = 1
au:
	aH = 0
	dC = m.G1
	if base.B2i32(dC == aH)|base.B2i32(aE == aH) != 0 {
		goto av
	}
	br = aH
aw:
	if br != 0 {
		goto ax
	}
	aI = aG
ay:
	dF = m.G1
	if dF == 0 {
		goto az
	}
	aJ = aa
	aK = Z
aA:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
	bv = x
aC:
	dJ = m.G1
	if dJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = 1
	dT = m.G1
	if dT == bB {
		D = v
		E = X
		F = K
		G = n
		H = L
		I = bB
		goto a
	}
	g = bA
	goto B
an:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aB = dm
	Z = dn
	aC = do
	x = dp
	aD = dq
	bp = dr
	goto ao
l:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bz
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	bA = 0
	goto k
ap:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aE = dy
	goto aq
ar:
	dA = m.G0
	f = dA - 32
	m.G0 = f
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	aa = base.B2i32(x == aF)
	aG = aF
	y = f
	goto as
at:
	bq = dB
	goto au
av:
	br = bq
	goto aw
ax:
	bs = 0
	m.StepsLeft = b - 1
	dD = Fn8050(m, x, aD, bs, -1)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bw = aa
		bx = Z
		by = aG
		bz = bs
		goto l
	}
	aI = dD
	goto ay
az:
	bt = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bt
	aJ = y + 8
	aK = bt
	goto aA
aB:
	m.StepsLeft = b - 1
	dH = Fn11041(m, 5019, aJ, aI, aK)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dI = m.G1
	if dI == bu {
		bw = aJ
		bx = aK
		by = aI
		bz = bu
		goto l
	}
	bv = dH
	goto aC
aD:
	m.G0 = y + 32
	bA = bv
	goto k
C:
	aL = g + 20
	bC = g + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dV&1 == 0 {
		goto aE
	}
	ab = aL
aF:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	dY = dX | 256
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(dY)
	aM = ab
	q = aL
	z = bC
	goto D
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(aL)))
	ab = dW
	goto aF
E:
	bD = 0
	d0 = m.G1
	if d0 == 2 {
		goto aG
	}
	d = n
	bF = bD
aH:
	d7 = m.G1
	if d7 == 2 {
		goto aI
	}
	A = bD
aJ:
	ee = m.G1
	if ee != 0 {
		goto aK
	}
	ac = base.B2i32(d == 0)
aL:
	ef = m.G1
	if ef == 0 {
		goto aM
	}
	aQ = ac
aN:
	ej = m.G1
	bJ = 0
	if base.B2i32(ej == bJ)|base.B2i32(A == bJ) != 0 {
		goto aO
	}
	ae = aQ
aP:
	em = m.G1
	if ae != 0 {
		goto aQ
	}
	bL = 1
aR:
	if bL == 0 {
		ai = d
		goto f
	}
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(A == 1) != 0 {
		goto aS
	}
	af = d
aT:
	eq = m.G1
	if eq == 0 {
		goto aU
	}
	ag = ae
aV:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(A == 2) != 0 {
		goto aW
	}
	ah = af
aX:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(A == 3) != 0 {
		goto aY
	}
aZ:
	ex = m.G1
	if ex == 0 {
		goto a0
	}
	ai = ah
f:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eI = m.G1
	if eI == 1 {
		D = aM
		E = q
		F = g
		G = n
		H = z
		I = 2
		goto a
	}
	aR = bO
	goto F
aG:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	d = d5
	bF = d6
	goto aH
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = al
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ak
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	bO = 0
	goto m
aI:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	A = ed
	goto aJ
aK:
	ac = bF
	goto aL
aM:
	if ac != 0 {
		ad = ac
		goto g
	}
	bG = d & 3
	if bG != 0 {
		ad = bG
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	eg = base.B2i32(bH&31 != 12)
	if bH&31 != 12 {
		ad = eg
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aN = eh & -2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 27855536 {
		ai = d
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bI != 0 {
		aN = bI
		goto a2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aO = ei & -2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 27855664 {
		ai = d
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if aP != 0 {
		aO = aP
		goto a3
	}
	ad = aP
g:
	aQ = ad
	goto aN
aO:
	bK = 1
	m.StepsLeft = b - 1
	ek = Fn10979(m, d, 3569, bK)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bK {
		aj = d
		ak = aQ
		al = 0
		goto c
	}
	ae = ek
	goto aP
aQ:
	bL = em
	goto aR
aS:
	m.StepsLeft = b - 1
	eo = Fn9487(m, 25287709, 27)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ep = m.G1
	if ep == bM {
		aj = d
		ak = ae
		al = bM
		goto c
	}
	af = eo
	goto aT
aU:
	er = *(*int32)(unsafe.Add(a, _consts[53]))
	ag = er
	goto aV
aW:
	m.StepsLeft = b - 1
	et = Fn5040(m, ag, af)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aj = af
		ak = ag
		al = 2
		goto c
	}
	ah = et
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5210(m, ah)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		aj = ah
		ak = ag
		al = 3
		goto c
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bO = ai
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	am = l + 8
	goto H
I:
	aS = 0
	bP = 2
	eL = m.G1
	if eL == bP {
		goto a4
	}
	ao = aS
	h = bP
	ap = am
	aT = aS
a5:
	eU = m.G1
	if eU == 2 {
		goto a6
	}
	aU = aS
a7:
	e1 = m.G1
	bQ = 0
	if base.B2i32(e1 == bQ)|base.B2i32(aU == bQ) != 0 {
		goto a8
	}
	e = ao
a9:
	e4 = m.G1
	if e4 != 0 {
		goto ba
	}
	aV = base.B2i32(h <= 0)
bb:
	e5 = m.G1
	if e5 == 0 {
		goto bc
	}
bd:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aU == 1) != 0 {
		goto be
	}
bf:
	e8 = m.G1
	if e8 == 0 {
		goto bg
	}
h:
	e9 = m.G1
	if e9 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fj = m.G1
	if fj == 1 {
		D = am
		E = q
		F = g
		G = n
		H = z
		I = 3
		goto a
	}
	ar = aW
	goto J
a4:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = eQ
	h = eT
	ap = eR
	aT = eS
	goto a5
n:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bV
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bT
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bU
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	aW = 0
	goto i
a6:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aU = e0
	goto a7
a8:
	m.StepsLeft = b - 1
	e2 = Fn3964(m, ao, h)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bT = ao
		bU = aT
		bV = 0
		goto n
	}
	e = e2
	goto a9
ba:
	aV = aT
	goto bb
bc:
	if aV != 0 {
		goto h
	}
	if ap == 0 {
		goto h
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3968(m, e, 0, h, ap, e)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e7 = m.G1
	if e7 == bR {
		bT = e
		bU = aV
		bV = bR
		goto n
	}
	goto bf
bg:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if bS&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS&-4161537 | h<<15
	aW = e
	goto i
bh:
	aW = e
	goto i
K:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if fl&1 != 0 {
		goto bi
	}
	fm = *(*int32)(unsafe.Add(a, uint32(q)))
	bW = fm
bj:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	fo = *(*int32)(unsafe.Add(a, _consts[87]))
	aX = fo
	aY = fn
	goto L
bi:
	bW = q
	goto bj
M:
	as = 0
	fq = m.G1
	if fq == 2 {
		goto bk
	}
	aZ = aX
	at = 3185
	a0 = as
	B = 3882
	a1 = ar
	bX = as
bl:
	fB = m.G1
	if fB == 2 {
		goto bm
	}
	a2 = as
bn:
	fI = m.G1
	if fI == 0 {
		goto bo
	}
	au = aZ
	a4 = a0
	C = bX
bp:
	fK = m.G1
	if au != 0 {
		goto bq
	}
	bY = 1
br:
	a5 = 0
	fL = m.G1
	if base.B2i32(fL == a5)|base.B2i32(a2 == a5) != 0 {
		goto bs
	}
	bZ = a5
bt:
	if bZ != 0 {
		goto bu
	}
	a6 = a4
bv:
	fO = m.G1
	if fO == 0 {
		goto bw
	}
	a7 = au
	a8 = at
bx:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(a2 == 1) != 0 {
		goto by
	}
	b3 = B
bz:
	fS = m.G1
	if fS == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f2 = m.G1
	if f2 == 1 {
		D = ar
		E = aX
		F = aY
		G = n
		H = z
		I = 4
		goto a
	}
	av = b8
	goto N
bk:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 24
	fu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	fw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aZ = fv
	at = fw
	a0 = fx
	B = fy
	a1 = fz
	bX = fA
	goto bl
p:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = b7
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 24
	b8 = 0
	goto o
bm:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	a2 = fH
	goto bn
bo:
	fJ = m.G0
	i = fJ - 32
	m.G0 = i
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	au = base.B2i32(B == a3)
	a4 = a3
	C = i
	goto bp
bq:
	bY = fK
	goto br
bs:
	bZ = bY
	goto bt
bu:
	b0 = 0
	m.StepsLeft = b - 1
	fM = Fn8050(m, B, a1, b0, -1)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		b4 = au
		b5 = at
		b6 = a4
		b7 = b0
		goto p
	}
	a6 = fM
	goto bv
bw:
	b1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = b1
	a7 = C + 8
	a8 = b1
	goto bx
by:
	m.StepsLeft = b - 1
	fQ = Fn11041(m, 5019, a7, a6, a8)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fR = m.G1
	if fR == b2 {
		b4 = a7
		b5 = a8
		b6 = a6
		b7 = b2
		goto p
	}
	b3 = fQ
	goto bz
bA:
	m.G0 = C + 32
	b8 = b3
	goto o
O:
	b9 = av + 20
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(av+16))))
	if f4&1 == 0 {
		goto bB
	}
	a9 = b9
bC:
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	f7 = aY&512 | f6&65023
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(f7)
	m.G0 = l + 16
	m.StepsLeft = b
	return av
bB:
	f5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	a9 = f5
	goto bC
}
func Fn8161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, aQ, C int32
	var D, T, U, V, W, X, Y, aR, aS, aT, aU, aV, aW, aX, E, aY int32
	var aZ, Z, aa, F, k, p, a0, ab, c, ac, G, q, l, a1, a2, a3 int32
	var a4, r, a5, H, I, ad, ae, h, J, a6, af, K, a7, a8, a9, ba int32
	var bb, ag, bc, bd, ah, ai, be, bf, bg, bh, bi, bj, bk, aj, bl, bm int32
	var ak, bn, s, t, bo, bp, al, u, bq, am, br, bs, an, L, bt, bu int32
	var bv, bw, bx, by, bz, ao, bA, bB, bC, ap, bD, d, bE, bF, aq, bG int32
	var ar, i, v, bH, w, bI, bJ, x, n, o, bK, bL, as, bM, y, bN int32
	var at, bO, au, av, z, A, j, B, aw, bP, ax, N, O, P, Q, R int32
	var bQ, ay, S, bR, az, aA, aB, aC, aD, bS, bT, bU, bV, bW, bX, f int32
	var bY, bZ, b0 int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	C = l0
	D = l1
	T = g
	U = g
	V = g
	W = g
	X = g
	Y = g
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	E = g
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	F = T
	k = X
	p = Y
n:
	a0 = m.G1
	if F != 0 {
		goto o
	}
	ab = 1
p:
	if ab == 0 {
		S = p
		goto b
	}
	c = C
	ac = F
	G = U
	q = V
	l = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	r = ac
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	h = r
	J = G
u:
	a6 = m.G1
	af = 0
	if base.B2i32(a6 == af)|base.B2i32(E == af) != 0 {
		goto v
	}
	d = J
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	i = q
	v = l
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	x = h
	n = d
	o = v
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(E == 1) != 0 {
		goto B
	}
	y = x
C:
	bN = m.G1
	if bN == 0 {
		goto D
	}
	au = y
	av = i
E:
	z = au
	A = n
	j = av
	B = o
a:
	if j != 0 {
		goto F
	}
	aw = c + 16
G:
	bP = m.G1
	if bP != 0 {
		goto H
	}
	ax = aw
I:
	N = z
	O = A
	P = j
	Q = B
	R = ax
c:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
K:
	S = p
b:
	bR = m.G1
	if bR == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = aJ
	D = aQ
	T = aK
	U = aL
	V = aM
	W = aN
	X = aO
	Y = aP
	goto j
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aD
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 32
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
	E = aX
	goto l
m:
	aZ = m.G0
	Z = aZ - 16
	m.G0 = Z
	aa = 0
	F = base.B2i32(C == aa)
	k = Z
	p = aa
	goto n
o:
	ab = a0
	goto p
r:
	if c&3 != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 28 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a3 == D {
		S = c
		goto b
	}
e:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	r = base.B2i32(a4&1 == 0)
	goto s
t:
	if r == 0 {
		goto M
	}
	ad = r
	ae = G
N:
	N = ad
	O = ae
	P = q
	Q = l
	R = c + 16
	goto c
O:
	h = H
	J = I
	goto u
M:
	H = c + 96
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto O
	}
	ad = H
	ae = I
	goto N
v:
	K = 0
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	ah = K
	ai = K
Q:
	be = m.G1
	if be == 2 {
		goto R
	}
	aj = K
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	s = ah
	t = ai
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	u = s
W:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(aj == am) != 0 {
		goto X
	}
	an = u
Y:
	L = an
f:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = m.G1
	if bD == 1 {
		az = h
		aA = J
		aB = q
		aC = l
		aD = 0
		goto d
	}
	d = ap
	goto w
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bc
	ai = bd
	goto Q
aa:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = u
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = t
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	ap = 0
	goto g
R:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	aj = bk
	goto S
T:
	bm = m.G0
	ak = bm - 16
	m.G0 = ak
	bn = *(*int32)(unsafe.Add(a, _consts[50]))
	s = bn
	t = ak
	goto U
V:
	if s == 0 {
		goto ab
	}
	bp = *(*int32)(unsafe.Add(a, _consts[51]))
	if bp == 0 {
		L = s
		goto f
	}
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = al
	u = al
	goto W
ab:
	L = 28490368
	goto f
X:
	m.StepsLeft = b - 1
	br = Fn11147(m, u)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto aa
	}
	an = br
	goto Y
Z:
	m.G0 = t + 16
	ap = L
	goto g
x:
	if d == 0 {
		goto h
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bF != 0 {
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if aq == 0 {
		N = h
		O = d
		P = aq
		Q = l
		R = c + 16
		goto c
	}
h:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ar = 0
	i = ar
	v = base.B2i32(bG&1 == ar)
	goto y
z:
	if v != 0 {
		z = h
		A = d
		j = i
		B = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = base.B2i32(w == 0)
	if w == 0 {
		z = w
		A = d
		j = i
		B = bI
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w
	n = bJ
	o = k + 12
	goto A
B:
	m.StepsLeft = b - 1
	bL = Fn9383(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	as = 1
	bM = m.G1
	if bM == as {
		az = x
		aA = n
		aB = i
		aC = o
		aD = as
		goto d
	}
	y = bL
	goto C
D:
	at = base.B2i32(y == 0)
	if y == 0 {
		z = at
		A = n
		j = i
		B = o
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = at
	av = bO
	goto E
F:
	aw = j
	goto G
H:
	ax = c
	goto I
J:
	ay = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if ay != 0 {
		c = ay
		ac = N
		G = O
		q = P
		l = Q
		goto q
	}
	goto K
L:
	m.G0 = k + 16
	m.StepsLeft = b
	return S
}
func Fn8209(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, c, v, ad int32
	var ae, l, n, aN, aO, aP, aQ, aR, aS, aT, o, aU, aV, Q, f, d int32
	var aW, aX, af, ag, R, w, g, aY, x, S, T, aZ, ah, a0, a1, ai int32
	var a2, aj, a3, ak, h, y, p, a4, al, a5, i, a6, a7, a8, a9, ba int32
	var q, bb, bc, bd, be, bf, am, an, ao, U, z, bg, bh, bi, bj, bk int32
	var bl, bm, A, bn, bo, ap, bp, bq, r, B, C, br, aq, bs, ar, bt int32
	var bu, V, bv, D, bw, as, E, bx, by, at, bz, s, bA, au, av, W int32
	var X, bB, bC, bD, aw, bE, ax, bF, Y, Z, aa, ab, bG, bH, bI, bJ int32
	var bK, bL, t, bM, bN, bO, ay, az, bP, F, bQ, aA, G, bR, bS, bT int32
	var bU, bV, bW, aB, ac, bX, u, H, I, J, bY, bZ, b0, K, L, N int32
	var O, P, b1, b2, b3, b4, b5, b6, j, b7, b8, b9 int32
	_ = bS
	k = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	c = l0
	v = l1
	ad = k
	ae = k
	l = k
	n = k
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	o = k
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	f = ad
	d = ae
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	R = f
	w = l
	g = n
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	T = R
n:
	aZ = m.G1
	ah = 0
	if base.B2i32(aZ == ah)|base.B2i32(o == ah) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	ai = T
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	h = c
	y = ai
	p = w
t:
	a4 = m.G1
	if p != 0 {
		goto u
	}
	al = 1
v:
	if al != 0 {
		goto w
	}
	ac = y
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	u = h
	H = ac
	I = p
	J = g
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(o == 3) != 0 {
		goto z
	}
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aH
	v = aM
	ad = aI
	ae = aJ
	l = aK
	n = aL
	goto f
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = P
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = O
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	m.StepsLeft = b
	return
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = aT
	goto h
i:
	aV = m.G0
	Q = aV - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	f = base.B2i32(c == 0)
	d = Q
	goto j
k:
	if f != 0 {
		u = c
		H = f
		I = l
		J = n
		goto b
	}
	if c&3 != 0 {
		u = c
		H = f
		I = l
		J = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 != 12 {
		u = c
		H = f
		I = l
		J = n
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	R = ag
	w = ag
	g = af
	goto l
m:
	x = R
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27855932 {
		ai = x
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if S != 0 {
		x = S
		goto C
	}
	T = S
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, w, 27855932)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		K = c
		L = T
		N = w
		O = g
		P = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = c + 20
	if g&1 != 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a3
E:
	h = ak
	y = 0
	p = base.B2i32(v == 2)
	goto t
D:
	ak = aj
	goto E
u:
	al = a4
	goto v
w:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
	F = y
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	G = F
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(o == 2) != 0 {
		goto J
	}
K:
	bU = m.G1
	if bU != 0 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h+88))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = bW
M:
	ac = aB
	goto x
F:
	i = 0
	a6 = m.G1
	if a6 == 2 {
		goto N
	}
	am = i
	an = i
	ao = i
	U = i
	z = i
O:
	bg = m.G1
	if bg == 2 {
		goto P
	}
	A = i
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	r = am
	B = an
	C = ao
S:
	br = m.G1
	if B != 0 {
		goto T
	}
	aq = 1
U:
	if aq != 0 {
		goto V
	}
	D = r
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	E = B
Y:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
	s = D
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	W = E
	X = z
ac:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
	aw = U
ae:
	bE = m.G1
	if bE == 0 {
		goto af
	}
ag:
	ax = s
ah:
	bF = m.G1
	if bF == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = 1
	bP = m.G1
	if bP == az {
		K = h
		L = y
		N = p
		O = g
		P = az
		goto a
	}
	F = ay
	goto G
N:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = bb
	an = bf
	ao = bc
	U = be
	z = bd
	goto O
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = U
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	ay = 0
	goto d
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	A = bm
	goto Q
R:
	bo = m.G0
	ap = bo - 16
	m.G0 = ap
	bp = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	bq = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	r = bp
	B = base.B2i32(bq == 0)
	C = ap
	goto S
T:
	aq = br
	goto U
V:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(A == ar) != 0 {
		goto aj
	}
	V = r
ak:
	bv = m.G1
	if bv == 0 {
		ax = V
		goto ah
	}
	D = V
	goto W
aj:
	m.StepsLeft = b - 1
	bt = Fn5602(m, r, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		Y = r
		Z = B
		aa = z
		ab = 0
		goto c
	}
	V = bt
	goto ak
X:
	m.StepsLeft = b - 1
	as = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = as
	E = as
	goto Y
Z:
	m.StepsLeft = b - 1
	by = Fn5601(m, E, D, 7, 24)
	a = m.M
	b = m.StepsLeft
	at = 1
	bz = m.G1
	if bz == at {
		Y = D
		Z = E
		aa = z
		ab = at
		goto c
	}
	s = by
	goto aa
ab:
	au = s + 20
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = s + 12
	*(*int64)(unsafe.Add(a, uint32(av))) = 0
	W = au
	X = av
	goto ac
ad:
	m.StepsLeft = b - 1
	bC = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		Y = s
		Z = W
		aa = X
		ab = 2
		goto c
	}
	aw = bC
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	goto ag
ai:
	m.G0 = C + 16
	ay = ax
	goto d
H:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(F+4))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	G = d + 8
	goto I
J:
	m.StepsLeft = b - 1
	bS = Fn5942(m, v, 3906, G)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		K = h
		L = G
		N = p
		O = g
		P = 2
		goto a
	}
	goto K
L:
	aB = G
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(h+84))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 4
	m.G0 = d + 16
	m.StepsLeft = b
	return
z:
	m.StepsLeft = b - 1
	Fn5077(m, u, 25248387)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		K = u
		L = H
		N = I
		O = J
		P = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8498(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, l, N, O int32
	var P, n, o, am, an, ao, ap, aq, ar, as, p, at, au, Q, av, aw int32
	var G, R, c, d, h, i, ax, ay, az, S, T, H, e, s, j, aA int32
	var t, I, J, aB, U, aC, aD, V, aE, W, aF, K, X, aG, Y, Z int32
	var L, q, u, aH, aI, aa, aJ, v, aK, aL, aM, r, w, x, y, z int32
	var aN, aO, aP, A, B, C, D, E, F, aQ, aR, aS, aT, aU, aV, k int32
	var aW, aX, aY int32
	f = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	l = l0
	N = f
	O = f
	P = f
	n = f
	o = f
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	p = f
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	c = l
	d = N
	h = O
	i = P
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	H = h
	e = i
	s = n
	j = o
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	J = H
l:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(p == U) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	V = J
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	L = c
	q = V
	u = s
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	v = L
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	r = v
	w = q
	x = e
	y = u
	z = j
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 3) != 0 {
		goto x
	}
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+20))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = ag
	N = al
	O = ah
	P = ai
	n = aj
	o = ak
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto f
g:
	au = m.G0
	Q = au - 16
	m.G0 = Q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if av&32 != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l+20)))
	G = aw
B:
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	c = R
	d = Q
	h = base.B2i32(R == 0)
	i = G
	goto h
A:
	G = l + 12
	goto B
i:
	if h != 0 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	if c&3 != 0 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	H = T
	e = az
	s = S
	j = T
	goto j
k:
	t = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27856336 {
		V = t
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if I != 0 {
		t = I
		goto C
	}
	J = I
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27856336)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		A = c
		B = J
		C = e
		D = s
		E = j
		F = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = c + 20
	if s&1 == 0 {
		goto D
	}
	K = W
E:
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	Y = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	L = Z
	q = X
	u = Y
	goto r
D:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	K = aF
	goto E
s:
	m.StepsLeft = b - 1
	aI = Fn8328(m, q, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aJ = m.G1
	if aJ == aa {
		A = L
		B = q
		C = e
		D = u
		E = j
		F = aa
		goto a
	}
	v = aI
	goto t
u:
	m.StepsLeft = b - 1
	Fn8323(m, d, v, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		A = v
		B = q
		C = e
		D = u
		E = j
		F = 2
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
x:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25264135)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		A = r
		B = w
		C = x
		D = y
		E = z
		F = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8638(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, an, ao, ap, aq, ar, f, as, at, au, av, aw, C, D, E, T int32
	var s, ax, ay, az, aA, aB, aC, aD, d, aE, aF, t, U, p, V, F int32
	var aG, aH, q, G, aI, W, X, aJ, aK, aL, aM, aN, Y, aO, H, aP int32
	var aQ, aR, aS, aT, aU, aV, I, aW, Z, aX, aY, u, aZ, a0, aa, a1 int32
	var ab, a2, ac, ad, a3, a4, a5, a6, a7, a8, ae, a9, ba, bb, af, bc int32
	var e, bd, c, be, bf, v, bg, bh, ag, bi, J, bj, K, bk, g, bl int32
	var ah, w, bm, bn, bo, x, bp, bq, y, br, ai, bs, bt, L, bu, N int32
	var z, bv, A, bw, bx, by, B, bz, bA, O, bB, bC, bD, aj, P, bE int32
	var h, i, j, k, l, bF, bG, bH, bI, bJ, bK, n, bL, bM, bN int32
	var bO, ak, r, bP, al, Q, bQ, R, bR, S float64
	var am int64
	o = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	C = l0
	D = o
	E = o
	ak = float64(0)
	T = o
	s = o
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	d = o
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	q = C
	R = ak
	G = T
k:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(d == W) != 0 {
		goto l
	}
	e = E
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	c = q - 53
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	v = q
q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	J = v
s:
	bj = m.G1
	if bj == 0 {
		P = J
		goto b
	}
	K = J
t:
	bk = m.G1
	if bk != 0 {
		goto u
	}
	g = base.B2i32(c <= 0)
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	w = K
x:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	x = w
z:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	y = e
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	L = x
D:
	bu = m.G1
	if bu == 0 {
		P = L
		goto b
	}
	N = L
	z = y
E:
	bv = m.G1
	if bv != 0 {
		goto F
	}
	A = 107 - N<<1
G:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	B = A
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	O = c
K:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	aj = B
M:
	P = aj
b:
	bE = m.G1
	if bE == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*float64)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+24))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = as
	D = aw
	E = av
	ak = bO
	T = at
	s = au
	goto g
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = l
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = b
	return 0
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	d = aD
	goto i
j:
	aF = m.G0
	t = aF - 16
	m.G0 = t
	U = 12
	r = *(*float64)(unsafe.Add(a, uint32(C+U)))
	p = t + U
	am = base.I64_reinterpret_f64(r)
	V = 2047
	F = base.I32_wrap_i64(int64(uint64(am)>>52)) & V
	if F != V {
		goto O
	}
	al = r
P:
	Q = al
c:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	bQ = Fn12606(m, Q, 53)
	a = m.M
	b = m.StepsLeft
	q = aH
	R = bQ
	G = t
	goto k
O:
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = F - 1022
		al = base.F64_reinterpret_i64(am&-9218868437227405313 | 4602678819172646912)
		goto P
	}
	if base.F64_eq(r, float64(0)) == 0 {
		m.StepsLeft = b - 1
		bP = Fn12589(m, base.F64_mul(r, float64(1.8446744073709552e+19)), p)
		a = m.M
		b = m.StepsLeft
		aG = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = aG + -64
		Q = bP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	Q = r
	goto c
l:
	X = 0
	aJ = m.G1
	if aJ == 2 {
		goto Q
	}
	S = R
	H = X
R:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	I = X
T:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(I == Z) != 0 {
		goto U
	}
	u = H
V:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(I == 1) != 0 {
		goto W
	}
	ab = u
X:
	a2 = m.G1
	if a2 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = m.G1
	if bc == 1 {
		h = q
		i = D
		j = E
		k = s
		l = 0
		goto a
	}
	e = af
	goto m
Q:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aN)))
	bR = *(*float64)(unsafe.Add(a, uint32(Y)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	S = bR
	H = aO
	goto R
e:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ad
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = S
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	af = 0
	goto d
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = aV
	goto T
U:
	m.StepsLeft = b - 1
	aX = Fn4232(m, S)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ac = H
		ad = 0
		goto e
	}
	u = aX
	goto V
W:
	m.StepsLeft = b - 1
	a0 = Fn4193(m, u)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a1 = m.G1
	if a1 == aa {
		ac = u
		ad = aa
		goto e
	}
	ab = a0
	goto X
Y:
	af = ab
	goto d
n:
	c = D
	goto o
p:
	if c != 0 {
		K = q
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, _consts[88]))
	v = bf
	goto q
r:
	m.StepsLeft = b - 1
	bh = Fn8617(m, v, e, 3)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bi = m.G1
	if bi == ag {
		h = v
		i = c
		j = e
		k = s
		l = ag
		goto a
	}
	J = bh
	goto s
u:
	g = s
	goto v
w:
	if g != 0 {
		N = K
		z = e
		goto E
	}
	ah = 1
	w = c<<(uint(ah)%32) | ah
	goto x
y:
	m.StepsLeft = b - 1
	bn = Fn7470(m, e, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		h = w
		i = c
		j = e
		k = g
		l = 2
		goto a
	}
	x = bn
	goto z
A:
	bq = *(*int32)(unsafe.Add(a, _consts[88]))
	y = bq
	goto B
C:
	ai = 3
	m.StepsLeft = b - 1
	bs = Fn8617(m, y, x, ai)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = x
		i = c
		j = y
		k = g
		l = ai
		goto a
	}
	L = bs
	goto D
F:
	A = N
	goto G
H:
	m.StepsLeft = b - 1
	bx = Fn7470(m, 3, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		h = A
		i = c
		j = z
		k = g
		l = 4
		goto a
	}
	B = bx
	goto I
J:
	bA = *(*int32)(unsafe.Add(a, _consts[88]))
	O = bA
	goto K
L:
	m.StepsLeft = b - 1
	bC = Fn8617(m, O, z, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = B
		i = O
		j = z
		k = g
		l = 5
		goto a
	}
	aj = bC
	goto M
N:
	m.G0 = G + 16
	m.StepsLeft = b
	return P
}
func Fn8639(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bH, bI, bJ, bK, bL, F, bM, bN, bO, bP, G, aB, aC, aD, bQ int32
	var bR, bS, bT, bU, bV, bW, g, bX, bY, aE, e, h, af, bZ, ag, aF int32
	var b0, ah, aG, ai, aj, b1, aH, aI, b2, b3, b4, b5, b6, aJ, b7, b8 int32
	var u, aK, b9, ca, cb, cc, cd, ce, cf, ak, cg, H, ch, aL, aM, aN int32
	var aO, aP, al, I, ci, aQ, cj, ck, am, cl, J, aR, cm, cn, aS, co int32
	var aT, cp, aU, aV, aW, cq, cr, cs, ct, cu, cv, aX, cw, cx, cy, K int32
	var cz, aY, v, f, j, cA, cB, aZ, cC, L, cD, an, cE, cF, cG, cH int32
	var cI, N, cJ, cK, cL, cM, r, k, a0, a1, cN, cO, cP, cQ, cR, cS int32
	var cT, w, cU, cV, a2, c, O, cW, a3, cX, a4, cY, cZ, ao, c0, d int32
	var c1, x, c2, c3, c4, c5, a5, c6, ap, c7, y, c8, P, Q, c9, a6 int32
	var da, db, dc, dd, R, de, a7, df, dg, a8, aq, dh, S, T, U, V int32
	var di, dj, dk, dl, dm, dn, W, do, dp, dq, a9, dr, z, ds, dt, du int32
	var X, dv, dw, dx, A, dy, dz, dA, ar, dB, ba, s, i, Y, dC, bb int32
	var as, at, bc, dD, au, bd, be, dE, bf, bg, bh, av, aw, bi, dF, bj int32
	var B, C, bk, bl, ax, dG, dH, dI, bm, t, Z, dJ, dK, bn, bo, dL int32
	var bp, dM, dN, dO, dP, dQ, bq, dR, dS, D, br, dT, dU, dV, dW, dX int32
	var dY, dZ, ay, d0, aa, d1, bs, bt, bu, bv, bw, az, ab, d2, bx, d3 int32
	var d4, aA, d5, ac, by, d6, d7, bz, d8, bA, d9, bB, bC, bD, ea, eb int32
	var ec, ed, ee, ef, bE, eg, eh, ei, ad, ej, bF, bG, ek, l, n, o int32
	var p, q, el, em, en, eo, ep, eq, ae, er, es, et int32
	E = 0
	bH = m.G1
	if bH == 2 {
		goto p
	}
	G = l0
	aB = E
	aC = E
	aD = E
q:
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	g = E
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	e = G
	h = aB
	af = aC
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	ai = af
	aj = aD
w:
	b1 = m.G1
	aH = 0
	if base.B2i32(b1 == aH)|base.B2i32(g == aH) != 0 {
		goto x
	}
	aY = e
y:
	v = aY
	f = ai
	j = aj
h:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	L = v
A:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	z = L
C:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	X = h
E:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	A = z
G:
	dy = m.G1
	if dy == 0 {
		goto H
	}
	s = A
	i = X
	Y = j
I:
	dC = m.G1
	if dC == 0 {
		goto J
	}
	ax = i
K:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	bm = s
M:
	t = bm
	Z = ax
i:
	dJ = m.G1
	dK = m.G1
	if dK != 0 {
		goto N
	}
	bn = base.B2i32(f == 0)
O:
	if bn != 0 {
		goto P
	}
	bo = 1
Q:
	if bo != 0 {
		goto R
	}
	bG = t
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = bM
	aB = bP
	aC = bN
	aD = bO
	goto q
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = q
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = p
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	m.StepsLeft = b
	return 0
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto s
t:
	bY = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(G+12)))
	e = aE
	h = bY
	af = base.B2i32(aE&1 == 0)
	goto u
v:
	if af == 0 {
		goto U
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = b0 & 32
	if ah != 0 {
		v = e
		f = 0
		j = ah
		goto h
	}
	aG = ah
V:
	ai = 1
	aj = aG
	goto w
U:
	ag = 0
	aF = base.B2i32(e < ag)
	if e < ag {
		aG = aF
		goto V
	}
	v = e
	f = ag
	j = aF
	goto h
x:
	aI = 0
	b2 = m.G1
	if b2 == 2 {
		goto W
	}
	u = e
	aK = aI
X:
	b9 = m.G1
	if b9 == 2 {
		goto Y
	}
	ak = aI
Z:
	cg = m.G1
	if cg != 0 {
		goto aa
	}
	H = base.B2i32(u&1 == 0)
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	al = u
	I = H
ad:
	ci = m.G1
	aQ = 0
	if base.B2i32(ci == aQ)|base.B2i32(ak == aQ) != 0 {
		goto ae
	}
	am = al
af:
	cl = m.G1
	if cl == 0 {
		goto ag
	}
	J = am
	aR = I
ah:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ak == 1) != 0 {
		goto ai
	}
	aT = J
aj:
	cp = m.G1
	if cp == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cz = m.G1
	if cz == 1 {
		l = e
		n = h
		o = ai
		p = aj
		q = 0
		goto a
	}
	aY = K
	goto y
W:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = b7
	aK = b8
	goto X
j:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aW
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	K = 0
	goto c
Y:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ak = cf
	goto Z
aa:
	H = aK
	goto ab
ac:
	if H != 0 {
		J = u
		aR = H
		goto ah
	}
	aL = 0
	aM = u >> 1
	aN = aL - aM
	aO = base.B2i32(aM == -1073741824)
	if aO != aL {
		al = aO
		I = aN
		goto ad
	}
	aP = 1
	K = aN<<(uint(aP)%32) | aP
	goto c
ae:
	m.StepsLeft = b - 1
	cj = Fn4195(m, I)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aU = al
		aV = I
		aW = 0
		goto j
	}
	am = cj
	goto af
ag:
	K = am
	goto c
ai:
	m.StepsLeft = b - 1
	cn = Fn4246(m, J)
	a = m.M
	b = m.StepsLeft
	aS = 1
	co = m.G1
	if co == aS {
		aU = J
		aV = aR
		aW = aS
		goto j
	}
	aT = cn
	goto aj
ak:
	K = aT
	goto c
z:
	m.StepsLeft = b - 1
	cB = Fn7419(m, v, 5)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cC = m.G1
	if cC == aZ {
		l = v
		n = h
		o = f
		p = j
		q = aZ
		goto a
	}
	L = cB
	goto A
B:
	an = 0
	cE = m.G1
	if cE == 2 {
		goto al
	}
	r = L
	k = h
	a0 = an
	a1 = an
am:
	cN = m.G1
	if cN == 2 {
		goto an
	}
	w = an
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
	c = a0
	O = a1
aq:
	cW = m.G1
	if O != 0 {
		goto ar
	}
	a3 = 1
as:
	if a3 != 0 {
		goto at
	}
	d = r
au:
	c1 = m.G1
	if c1 != 0 {
		goto av
	}
	x = base.B2i32(d == 0)
aw:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
ay:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(w == 1) != 0 {
		goto az
	}
	ap = d
aA:
	c7 = m.G1
	if c7 == 0 {
		aq = ap
		goto k
	}
	y = ap
f:
	c8 = m.G1
	if c8 == 0 {
		goto aB
	}
	P = y
	Q = k
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(w == 2) != 0 {
		goto aD
	}
aE:
	db = m.G1
	if db == 0 {
		goto aF
	}
	R = P
aG:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(w == 3) != 0 {
		goto aH
	}
	a8 = R
aI:
	aq = a8
k:
	dh = m.G1
	if dh == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dr = m.G1
	if dr == 1 {
		l = L
		n = h
		o = f
		p = j
		q = 2
		goto a
	}
	z = a9
	goto C
al:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = cJ
	k = cM
	a0 = cK
	a1 = cL
	goto am
d:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = V
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	a9 = 0
	goto l
an:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	w = cT
	goto ao
ap:
	cV = m.G0
	a2 = cV - 16
	m.G0 = a2
	c = a2
	O = base.B2i32(r&1 == 0)
	goto aq
ar:
	a3 = cW
	goto as
at:
	cX = m.G1
	a4 = 0
	if base.B2i32(cX == a4)|base.B2i32(w == a4) != 0 {
		goto aK
	}
	ao = r
aL:
	c0 = m.G1
	if c0 == 0 {
		aq = ao
		goto k
	}
	d = ao
	goto au
aK:
	m.StepsLeft = b - 1
	cY = Fn7425(m, r, k)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		S = r
		T = k
		U = O
		V = 0
		goto d
	}
	ao = cY
	goto aL
av:
	x = O
	goto aw
ax:
	if x != 0 {
		y = d
		goto f
	}
	if d&2 != 0 {
		y = d
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c3&31 != 10 {
		y = d
		goto f
	}
	goto ay
az:
	m.StepsLeft = b - 1
	c5 = Fn4248(m, d, k)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c6 = m.G1
	if c6 == a5 {
		S = d
		T = k
		U = x
		V = a5
		goto d
	}
	ap = c5
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = c + 12
	Q = c + 8
	goto aC
aD:
	a6 = 1
	m.StepsLeft = b - 1
	Fn7386(m, P, Q, a6)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a6 {
		S = P
		T = Q
		U = x
		V = 2
		goto d
	}
	goto aE
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = dd
	goto aG
aH:
	a7 = 1
	m.StepsLeft = b - 1
	df = Fn10834(m, R, 43, a7, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == a7 {
		S = R
		T = Q
		U = x
		V = 3
		goto d
	}
	a8 = df
	goto aI
aJ:
	m.G0 = c + 16
	a9 = aq
	goto l
D:
	m.StepsLeft = b - 1
	dt = Fn7419(m, h, 5)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = z
		n = h
		o = f
		p = j
		q = 3
		goto a
	}
	X = dt
	goto E
F:
	m.StepsLeft = b - 1
	dw = Fn7456(m, z, X)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		l = z
		n = X
		o = f
		p = j
		q = 4
		goto a
	}
	A = dw
	goto G
H:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if dz&32 != 0 {
		goto aM
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A+20)))
	ar = dA
aN:
	dB = *(*int32)(unsafe.Add(a, uint32(ar)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	s = dB
	i = ba
	Y = base.B2i32(ba&1 == 0)
	goto I
aM:
	ar = A + 12
	goto aN
J:
	if Y == 0 {
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as&16384 == 0 {
		goto aP
	}
	au = 1
	bd = as & 16744448
	if bd == 0 {
		B = au
		goto b
	}
	be = i + 12
	dE = *(*int32)(unsafe.Add(a, uint32(be)))
	if dE == 0 {
		goto aQ
	}
	C = 0
g:
	bk = base.B2i32(C == 0)
	if C == 0 {
		t = s
		Z = bk
		goto i
	}
	bl = bk
aR:
	ax = bl
	goto K
aO:
	bb = base.B2i32(i == 1)
	if i == 1 {
		bl = bb
		goto aR
	}
	t = s
	Z = bb
	goto i
b:
	C = B
	goto g
m:
	B = 1
	goto b
n:
	aw = av<<2 + bh - 4
	bi = av
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dF != 0 {
		goto aT
	}
	bj = bi - 1
	if bj != 0 {
		aw = aw - 4
		bi = bj
		goto aS
	}
	goto m
aQ:
	if bd == 32768 {
		B = au
		goto b
	}
	bg = int32(uint32(as)>>15) & 511
	if bg == 0 {
		B = au
		goto b
	}
	bh = be
	av = bg
	goto n
aU:
	bf = 1
	if at != bf {
		bh = bc
		av = at
		goto n
	}
	B = bf
	goto b
aP:
	at = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if at == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dD == 0 {
		goto aU
	}
	C = 0
	goto g
aT:
	C = 0
	goto g
L:
	m.StepsLeft = b - 1
	dH = Fn7468(m, s, -3)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = s
		n = ax
		o = f
		p = Y
		q = 5
		goto a
	}
	bm = dH
	goto M
N:
	bn = Z
	goto O
P:
	bo = dJ
	goto Q
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 6) != 0 {
		goto aV
	}
	bF = t
aW:
	bG = bF
	goto S
aV:
	bp = 0
	dM = m.G1
	if dM == 2 {
		goto aX
	}
	D = t
	br = bp
aY:
	dT = m.G1
	if dT == 2 {
		goto aZ
	}
	ay = bp
a0:
	d0 = m.G1
	if d0 != 0 {
		goto a1
	}
	aa = base.B2i32(D&1 == 0)
a2:
	d1 = m.G1
	if d1 == 0 {
		goto a3
	}
	az = D
	ab = aa
a4:
	d2 = m.G1
	bx = 0
	if base.B2i32(d2 == bx)|base.B2i32(ay == bx) != 0 {
		goto a5
	}
	aA = az
a6:
	d5 = m.G1
	if d5 == 0 {
		goto a7
	}
	ac = aA
	by = ab
a8:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ay == 1) != 0 {
		goto a9
	}
	bA = ac
ba:
	d9 = m.G1
	if d9 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ej = m.G1
	if ej == 1 {
		l = t
		n = Z
		o = f
		p = Y
		q = 6
		goto a
	}
	bF = ad
	goto aW
aX:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bq)))
	dS = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	D = dR
	br = dS
	goto aY
o:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bD
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	ad = 0
	goto e
aZ:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ay = dZ
	goto a0
a1:
	aa = br
	goto a2
a3:
	if aa != 0 {
		ac = D
		by = aa
		goto a8
	}
	bs = 0
	bt = D >> 1
	bu = bs - bt
	bv = base.B2i32(bt == -1073741824)
	if bv != bs {
		az = bv
		ab = bu
		goto a4
	}
	bw = 1
	ad = bu<<(uint(bw)%32) | bw
	goto e
a5:
	m.StepsLeft = b - 1
	d3 = Fn4195(m, ab)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bB = az
		bC = ab
		bD = 0
		goto o
	}
	aA = d3
	goto a6
a7:
	ad = aA
	goto e
a9:
	m.StepsLeft = b - 1
	d7 = Fn4246(m, ac)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d8 = m.G1
	if d8 == bz {
		bB = ac
		bC = by
		bD = bz
		goto o
	}
	bA = d7
	goto ba
bb:
	ad = bA
	goto e
T:
	m.StepsLeft = b
	return bG
}
func Fn8686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, bM, bN, bO, bP, bQ, Y, bR, bS, bT, k, y, l, bU, bV, bW int32
	var bX, bY, bZ, b0, f, b1, b2, aK, aL, b3, g, aM, b4, Z, aN, z int32
	var aa, b5, aO, aP, b6, b7, b8, b9, ca, aQ, cb, cc, r, aR, cd, ce int32
	var cf, cg, ch, ci, cj, ab, ck, A, cl, aS, aT, aU, aV, aW, ac, B int32
	var cm, aX, cn, co, ad, cp, C, aY, cq, cr, aZ, cs, a0, ct, a1, a2 int32
	var a3, cu, cv, cw, cx, cy, cz, a4, cA, cB, cC, D, cD, E, cE, cF int32
	var s, cG, a5, cH, cI, cJ, cK, cL, ae, cM, cN, cO, n, t, a6, cP int32
	var cQ, cR, cS, cT, cU, cV, F, cW, a7, cX, G, a8, cY, a9, cZ, c0 int32
	var af, c1, c, c2, H, c3, c4, c5, c6, ba, c7, ag, c8, o, c9, da int32
	var db, bb, dc, ah, ai, aj, dd, de, df, dg, dh, di, ak, dj, dk, dl int32
	var I, bc, dm, J, dn, bd, do, dp, dq, dr, ds, be, dt, du, u, bf int32
	var dv, dw, dx, dy, dz, dA, dB, al, dC, K, dD, bg, bh, bi, bj, bk int32
	var am, L, dE, bl, dF, dG, an, dH, N, bm, dI, dJ, bn, dK, bo, dL int32
	var bp, bq, br, dM, dN, dO, dP, dQ, dR, bs, dS, dT, dU, O, dV, ao int32
	var dW, bt, ap, dX, e, bu, dY, bv, bw, bx, by, P, aq, dZ, d0, d1 int32
	var ar, d2, Q, as, d3, bz, d4, d5, d6, d7, d8, at, d9, ea, eb, R int32
	var au, av, ec, ed, ee, ef, eg, eh, ei, aw, ej, bA, ek, el, ax, em int32
	var bB, en, eo, bC, bD, ep, eq, er, es, et, eu, ay, ev, ew, ex, ey int32
	var ez, S, v, eA, eB, T, eC, eD, eE, w, az, eF, eG, aA, eH, bE int32
	var eI, eJ, eK, eL, eM, aB, eN, eO, eP, p, x, bF, eQ, eR, eS, eT int32
	var eU, eV, eW, U, eX, bG, eY, V, bH, eZ, bI, e0, e1, aC, e2, d int32
	var e3, W, e4, e5, e6, e7, bJ, e8, aD, e9, q, fa, fb, fc, bK, fd int32
	var aE, aF, aG, fe, ff, fg, fh, fi, fj, aH, fk, fl, fm, X, fn, bL int32
	var fo, h, i, j, fp, fq, fr, fs, ft, fu, aI, fv, fw, fx int32
	aJ = 0
	bM = m.G1
	if bM == 2 {
		goto o
	}
	k = l0
	y = l1
	l = l2
p:
	bU = m.G1
	if bU == 2 {
		goto q
	}
	f = aJ
r:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto s
	}
	aK = base.B2i32(2 <= uint32(k))
t:
	if aK != 0 {
		goto u
	}
	aL = 1
v:
	if aL != 0 {
		goto w
	}
	Q = k
	as = y
x:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 4) != 0 {
		goto y
	}
z:
	ez = m.G1
	if ez == 0 {
		goto A
	}
	S = Q
	v = as
f:
	eA = m.G1
	if eA == 0 {
		goto B
	}
	T = S
C:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 5) != 0 {
		goto D
	}
E:
	eE = m.G1
	if eE == 0 {
		goto F
	}
	w = T
	az = v
k:
	eF = m.G1
	if eF == 0 {
		goto G
	}
	aA = az
H:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 6) != 0 {
		goto I
	}
	bL = w
J:
	fo = m.G1
	if fo == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	k = bR
	y = bS
	l = bT
	goto p
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = j
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = h
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = l
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	m.StepsLeft = b
	return 0
q:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	f = b0
	goto r
s:
	aK = aJ
	goto t
u:
	aL = b1
	goto v
w:
	b3 = m.G1
	if b3 == 0 {
		goto L
	}
	z = k
	aa = y
M:
	b5 = m.G1
	aO = 0
	if base.B2i32(b5 == aO)|base.B2i32(f == aO) != 0 {
		goto N
	}
	E = z
O:
	cE = m.G1
	if cE == 0 {
		goto P
	}
	s = aa
Q:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 1) != 0 {
		goto R
	}
	J = E
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	ao = J
U:
	dW = m.G1
	if dW == 0 {
		goto V
	}
	bt = ao
	ap = s
W:
	dX = m.G1
	if dX == 0 {
		goto X
	}
	P = bt
	aq = ap
Y:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 3) != 0 {
		goto Z
	}
	ar = P
aa:
	d2 = m.G1
	if d2 == 0 {
		goto ab
	}
	Q = ar
	as = aq
	goto x
L:
	if k != 0 {
		bt = k
		ap = y
		goto W
	}
	g = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if g&1 != 0 {
		goto ac
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Z = b4 & 32
	if Z != 0 {
		w = g
		az = Z
		goto k
	}
	aN = Z
ad:
	z = g
	aa = aN
	goto M
ac:
	aM = base.B2i32(g < 0)
	if g < 0 {
		aN = aM
		goto ad
	}
	w = g
	az = aM
	goto k
N:
	aP = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	r = z
	aR = aP
af:
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	ab = aP
ah:
	ck = m.G1
	if ck != 0 {
		goto ai
	}
	A = base.B2i32(r&1 == 0)
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
	ac = r
	B = A
al:
	cm = m.G1
	aX = 0
	if base.B2i32(cm == aX)|base.B2i32(ab == aX) != 0 {
		goto am
	}
	ad = ac
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	C = ad
	aY = B
ap:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(ab == 1) != 0 {
		goto aq
	}
	a0 = C
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cD = m.G1
	if cD == 1 {
		h = z
		i = aa
		j = 0
		goto a
	}
	E = D
	goto O
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	r = cb
	aR = cc
	goto af
l:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = a3
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	D = 0
	goto b
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ab = cj
	goto ah
ai:
	A = aR
	goto aj
ak:
	if A != 0 {
		C = r
		aY = A
		goto ap
	}
	aS = 0
	aT = r >> 1
	aU = aS - aT
	aV = base.B2i32(aT == -1073741824)
	if aV != aS {
		ac = aV
		B = aU
		goto al
	}
	aW = 1
	D = aU<<(uint(aW)%32) | aW
	goto b
am:
	m.StepsLeft = b - 1
	cn = Fn4195(m, B)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		a1 = ac
		a2 = B
		a3 = 0
		goto l
	}
	ad = cn
	goto an
ao:
	D = ad
	goto b
aq:
	m.StepsLeft = b - 1
	cr = Fn4246(m, C)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cs = m.G1
	if cs == aZ {
		a1 = C
		a2 = aY
		a3 = aZ
		goto l
	}
	a0 = cr
	goto ar
as:
	D = a0
	goto b
P:
	cF = *(*int32)(unsafe.Add(a, uint32(l+16)))
	s = cF
	goto Q
R:
	a5 = 0
	cH = m.G1
	if cH == 2 {
		goto at
	}
	n = E
	t = s
	a6 = a5
au:
	cP = m.G1
	if cP == 2 {
		goto av
	}
	F = a5
aw:
	cW = m.G1
	a7 = 1
	cX = m.G1
	if cX != 0 {
		goto ax
	}
	G = base.B2i32(n&a7 == 0)
ay:
	if G != 0 {
		goto az
	}
	a8 = a7
aA:
	if a8 != 0 {
		goto aB
	}
	c = n
aC:
	c2 = m.G1
	if c2 != 0 {
		goto aD
	}
	H = base.B2i32(c == 0)
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
aG:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(F == 1) != 0 {
		goto aH
	}
	ag = c
aI:
	c8 = m.G1
	if c8 == 0 {
		goto aJ
	}
	o = ag
g:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(F == 2) != 0 {
		goto aK
	}
	bb = o
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = 1
	dm = m.G1
	if dm == bc {
		h = E
		i = s
		j = bc
		goto a
	}
	J = I
	goto S
at:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	cN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	n = cM
	t = cO
	a6 = cN
	goto au
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	I = 0
	goto c
av:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	F = cV
	goto aw
ax:
	G = a6
	goto ay
az:
	a8 = cW
	goto aA
aB:
	cY = m.G1
	a9 = 0
	if base.B2i32(cY == a9)|base.B2i32(F == a9) != 0 {
		goto aN
	}
	af = n
aO:
	c1 = m.G1
	if c1 == 0 {
		goto aP
	}
	c = af
	goto aC
aN:
	m.StepsLeft = b - 1
	cZ = Fn7418(m, n, t, 3697)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ah = n
		ai = G
		aj = 0
		goto h
	}
	af = cZ
	goto aO
aP:
	I = af
	goto c
aD:
	H = G
	goto aE
aF:
	if H != 0 {
		o = c
		goto g
	}
	if c&2 != 0 {
		o = c
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c4&31 != 10 {
		o = c
		goto g
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	c6 = Fn4260(m, c, t)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c7 = m.G1
	if c7 == ba {
		ah = c
		ai = H
		aj = ba
		goto h
	}
	ag = c6
	goto aI
aJ:
	I = ag
	goto c
aK:
	m.StepsLeft = b - 1
	da = Fn7451(m, o, t)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		ah = o
		ai = H
		aj = 2
		goto h
	}
	bb = da
	goto aL
aM:
	I = bb
	goto c
T:
	bd = 0
	do = m.G1
	if do == 2 {
		goto aQ
	}
	u = J
	bf = bd
aR:
	dv = m.G1
	if dv == 2 {
		goto aS
	}
	al = bd
aT:
	dC = m.G1
	if dC != 0 {
		goto aU
	}
	K = base.B2i32(u&1 == 0)
aV:
	dD = m.G1
	if dD == 0 {
		goto aW
	}
	am = u
	L = K
aX:
	dE = m.G1
	bl = 0
	if base.B2i32(dE == bl)|base.B2i32(al == bl) != 0 {
		goto aY
	}
	an = am
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	N = an
	bm = L
a1:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(al == 1) != 0 {
		goto a2
	}
	bo = N
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dV = m.G1
	if dV == 1 {
		h = J
		i = s
		j = 2
		goto a
	}
	ao = O
	goto U
aQ:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(be)))
	du = *(*int32)(unsafe.Add(a, uint32(be)+4))
	u = dt
	bf = du
	goto aR
m:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = br
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	O = 0
	goto d
aS:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	al = dB
	goto aT
aU:
	K = bf
	goto aV
aW:
	if K != 0 {
		N = u
		bm = K
		goto a1
	}
	bg = 0
	bh = u >> 1
	bi = bg - bh
	bj = base.B2i32(bh == -1073741824)
	if bj != bg {
		am = bj
		L = bi
		goto aX
	}
	bk = 1
	O = bi<<(uint(bk)%32) | bk
	goto d
aY:
	m.StepsLeft = b - 1
	dF = Fn4195(m, L)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bp = am
		bq = L
		br = 0
		goto m
	}
	an = dF
	goto aZ
a0:
	O = an
	goto d
a2:
	m.StepsLeft = b - 1
	dJ = Fn4246(m, N)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dK = m.G1
	if dK == bn {
		bp = N
		bq = bm
		br = bn
		goto m
	}
	bo = dJ
	goto a3
a4:
	O = bo
	goto d
V:
	m.StepsLeft = b
	return ao
X:
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	bu = e & 1
	if bu == 0 {
		goto a5
	}
	by = bu
a6:
	P = e
	aq = by
	goto Y
a5:
	dY = base.B2i32(e == 0)
	if e == 0 {
		S = e
		v = dY
		goto f
	}
	bv = e & 2
	if bv != 0 {
		S = e
		v = bv
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = base.B2i32(bw&31 != 10)
	if bw&31 != 10 {
		S = e
		v = bx
		goto f
	}
	by = bx
	goto a6
Z:
	m.StepsLeft = b - 1
	d0 = Fn8636(m, l, P, 4167)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = P
		i = aq
		j = 3
		goto a
	}
	ar = d0
	goto aa
ab:
	m.StepsLeft = b
	return ar
y:
	bz = 0
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	R = Q
	au = bz
	av = 1
a8:
	ec = m.G1
	if ec == 2 {
		goto a9
	}
	aw = bz
ba:
	ej = m.G1
	bA = 0
	if base.B2i32(ej == bA)|base.B2i32(aw == bA) != 0 {
		goto bb
	}
	ax = R
bc:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aw == 1) != 0 {
		goto bd
	}
be:
	eo = m.G1
	if eo == 0 {
		goto bf
	}
bg:
	ey = m.G1
	if ey == 1 {
		h = Q
		i = as
		j = 4
		goto a
	}
	goto z
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(at)+8))
	R = d9
	au = ea
	av = eb
	goto a8
n:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bD
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bC
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = av
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	goto bg
a9:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aw = ei
	goto ba
bb:
	m.StepsLeft = b - 1
	ek = Fn10800(m, R, au, av)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bC = R
		bD = 0
		goto n
	}
	ax = ek
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5210(m, ax)
	a = m.M
	b = m.StepsLeft
	bB = 1
	en = m.G1
	if en == bB {
		bC = ax
		bD = bB
		goto n
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eB = *(*int32)(unsafe.Add(a, _consts[53]))
	T = eB
	goto C
D:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25218224, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		h = T
		i = v
		j = 5
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eG = *(*int32)(unsafe.Add(a, uint32(l+16)))
	aA = eG
	goto H
I:
	bE = 0
	eI = m.G1
	if eI == 2 {
		goto bh
	}
	p = w
	x = aA
	bF = bE
bi:
	eQ = m.G1
	if eQ == 2 {
		goto bj
	}
	U = bE
bk:
	eX = m.G1
	bG = 1
	eY = m.G1
	if eY != 0 {
		goto bl
	}
	V = base.B2i32(p&bG == 0)
bm:
	if V != 0 {
		goto bn
	}
	bH = bG
bo:
	if bH != 0 {
		goto bp
	}
	d = p
bq:
	e3 = m.G1
	if e3 != 0 {
		goto br
	}
	W = base.B2i32(d == 0)
bs:
	e4 = m.G1
	if e4 == 0 {
		goto bt
	}
bu:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(U == 1) != 0 {
		goto bv
	}
	aD = d
bw:
	e9 = m.G1
	if e9 == 0 {
		goto bx
	}
	q = aD
i:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(U == 2) != 0 {
		goto by
	}
	bK = q
bz:
	fd = m.G1
	if fd == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fn = m.G1
	if fn == 1 {
		h = w
		i = aA
		j = 6
		goto a
	}
	bL = X
	goto J
bh:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 12
	eM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aB)))
	eO = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	p = eN
	x = eP
	bF = eO
	goto bi
j:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = aG
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	X = 0
	goto e
bj:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	U = eW
	goto bk
bl:
	V = bF
	goto bm
bn:
	bH = eX
	goto bo
bp:
	eZ = m.G1
	bI = 0
	if base.B2i32(eZ == bI)|base.B2i32(U == bI) != 0 {
		goto bB
	}
	aC = p
bC:
	e2 = m.G1
	if e2 == 0 {
		goto bD
	}
	d = aC
	goto bq
bB:
	m.StepsLeft = b - 1
	e0 = Fn7418(m, p, x, 3697)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		aE = p
		aF = V
		aG = 0
		goto j
	}
	aC = e0
	goto bC
bD:
	X = aC
	goto e
br:
	W = V
	goto bs
bt:
	if W != 0 {
		q = d
		goto i
	}
	if d&2 != 0 {
		q = d
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e5&31 != 10 {
		q = d
		goto i
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	e7 = Fn4260(m, d, x)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	e8 = m.G1
	if e8 == bJ {
		aE = d
		aF = W
		aG = bJ
		goto j
	}
	aD = e7
	goto bw
bx:
	X = aD
	goto e
by:
	m.StepsLeft = b - 1
	fb = Fn7451(m, q, x)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		aE = q
		aF = W
		aG = 2
		goto j
	}
	bK = fb
	goto bz
bA:
	X = bK
	goto e
K:
	m.StepsLeft = b
	return bL
}
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, h, br, bs, bt, bu, bv, bw, bx, e, N int32
	var d, q, x, au, O, by, bz, bA, bB, bC, bD, bE, f, bF, bG, av int32
	var g, bH, aw, P, bI, bJ, bK, bL, bM, Q, bN, bO, bP, y, R, ax int32
	var bQ, bR, bS, bT, bU, bV, bW, S, bX, bY, z, bZ, ay, b0, b1, A int32
	var b2, b3, az, b4, b5, aA, aB, b6, b7, b8, b9, ca, cb, T, cc, cd int32
	var ce, aC, cf, c, cg, U, aD, aE, ch, ci, V, W, r, cj, aF, ck int32
	var X, cl, cm, cn, co, cp, aG, cq, cr, aH, aI, cs, ct, cu, cv, cw int32
	var cx, cy, aJ, cz, cA, B, cB, Y, aK, cC, cD, Z, aa, C, cE, aL int32
	var cF, cG, ab, cH, aM, cI, cJ, aN, D, cK, cL, cM, cN, cO, cP, cQ int32
	var aO, cR, cS, cT, ac, aP, cU, aQ, i, cV, cW, cX, cY, cZ, c0, aR int32
	var c1, c2, s, t, c3, c4, c5, c6, c7, c8, c9, ad, da, aS, db, aT int32
	var aU, dc, dd, aV, de, ae, df, dg, af, dh, di, aW, dj, dk, aX, aY int32
	var aZ, dl, dm, dn, do, dp, dq, a0, dr, ds, dt, du, dv, a1, dw, dx int32
	var dy, dz, dA, dB, dC, E, dD, u, dE, a2, dF, F, ag, dG, a3, dH int32
	var dI, dJ, dK, dL, ah, dM, dN, dO, ai, v, aj, dP, dQ, dR, dS, dT int32
	var dU, dV, ak, dW, dX, G, dY, a4, a5, dZ, d0, H, d1, d2, al, d3 int32
	var d4, a6, d5, a7, d6, a8, a9, ba, d7, d8, d9, ea, eb, ec, am, ed int32
	var ee, ef, bb, eg, bc, eh, ei, an, ej, bd, ek, el, em, en, eo, ao int32
	var ep, eq, er, ap, aq, be, es, et, eu, ev, ew, ex, ey, ar, ez, eA int32
	var w, eB, I, J, eC, bf, eD, eE, bg, eF, K, eG, as, eH, eI, bh int32
	var eJ, bi, bj, eK, eL, eM, eN, eO, eP, at, eQ, eR, eS, bk, eT, bl int32
	var eU, j, k, l, n, o, eV, eW, eX, eY, eZ, e0, p, e1, e2, e3 int32
	_, _, _ = b3, di, dw
	L = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	e = l0
	N = l1
	d = l2
	q = l3
	x = l4
	au = L
	O = L
n:
	by = m.G1
	if by == 2 {
		goto o
	}
	f = L
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	g = au
r:
	bH = m.G1
	aw = 0
	if base.B2i32(bH == aw)|base.B2i32(f == aw) != 0 {
		goto s
	}
	c = x
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	r = O
v:
	cj = m.G1
	if r != 0 {
		goto w
	}
	aF = 1
x:
	if aF != 0 {
		goto y
	}
	i = r
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	dA = m.G1
	if dA == 0 {
		goto G
	}
	F = e
	ag = d
H:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	bc = F
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	an = bc
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	bl = c
N:
	eU = m.G1
	if eU == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 28
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = br
	N = bx
	d = bs
	q = bt
	x = bu
	au = bv
	O = bw
	goto n
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = o
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	m.StepsLeft = b
	return 0
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	f = bE
	goto p
q:
	bG = m.G0
	av = bG - 16
	m.G0 = av
	g = av
	goto r
s:
	P = 0
	bI = m.G1
	if bI == 2 {
		goto P
	}
	y = x
	R = P
	ax = P
Q:
	bQ = m.G1
	if bQ == 2 {
		goto R
	}
	S = P
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	z = ax
U:
	bZ = m.G1
	ay = 0
	if base.B2i32(bZ == ay)|base.B2i32(S == ay) != 0 {
		goto V
	}
	A = R
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(S == 1) != 0 {
		goto X
	}
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cf = m.G1
	if cf == 1 {
		j = e
		k = d
		l = x
		n = O
		o = 0
		goto a
	}
	c = aC
	goto t
P:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = bN
	R = bP
	ax = bO
	goto Q
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aB
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aA
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aC = 0
	goto e
R:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn12676(m, y)
	a = m.M
	b = m.StepsLeft
	z = bY
	goto U
V:
	m.StepsLeft = b - 1
	b0 = Fn9511(m, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aA = R
		aB = 0
		goto f
	}
	A = b0
	goto W
X:
	m.StepsLeft = b - 1
	b3 = Fn9518(m, A, y, z)
	a = m.M
	b = m.StepsLeft
	az = 1
	b4 = m.G1
	if b4 == az {
		aA = A
		aB = az
		goto f
	}
	goto Y
Z:
	aC = A
	goto e
u:
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	if U != 0 {
		W = U
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[90]))
	if aD < 0 {
		W = U
		goto g
	}
	aE = aD & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[54]))
	if aE < ch {
		goto aa
	}
	V = 0
ab:
	*(*int32)(unsafe.Add(a, _consts[89])) = V
	W = V
g:
	r = W
	goto v
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[55])))
	V = ci
	goto ab
w:
	aF = cj
	goto x
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 1) != 0 {
		goto ac
	}
	aQ = r
ad:
	i = aQ
	goto z
ac:
	X = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	aH = X
	aI = X
af:
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aJ = X
ah:
	cz = m.G1
	if cz == 0 {
		goto ai
	}
	B = aI
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	aa = aH
	C = B
al:
	cE = m.G1
	aL = 0
	if base.B2i32(cE == aL)|base.B2i32(aJ == aL) != 0 {
		goto am
	}
	ab = aa
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	aN = C
ap:
	D = aN
b:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cU = m.G1
	if cU == aP {
		j = e
		k = d
		l = c
		n = r
		o = aP
		goto a
	}
	aQ = ac
	goto ad
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = cr
	aI = cq
	goto af
ar:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aa
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	ac = 0
	goto c
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aJ = cy
	goto ah
ai:
	cA = *(*int32)(unsafe.Add(a, _consts[91]))
	B = cA
	goto aj
ak:
	if B != 0 {
		D = B
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	if !(0 <= Y) {
		aa = Y
		C = 0
		goto al
	}
	aK = Y & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[54]))
	if aK < cC {
		goto as
	}
	Z = 0
at:
	*(*int32)(unsafe.Add(a, _consts[91])) = Z
	ac = Z
	goto c
as:
	cD = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[55])))
	Z = cD
	goto at
am:
	m.StepsLeft = b - 1
	cF = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ar
	}
	ab = cF
	goto an
ao:
	if ab < 0 {
		D = C
		goto b
	}
	aM = ab & 16777215
	cI = *(*int32)(unsafe.Add(a, _consts[54]))
	if cI <= aM {
		D = 0
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aM<<4)+uint32(_consts[55])))
	aN = cJ
	goto ap
aq:
	ac = D
	goto c
A:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	s = c
	t = d
av:
	c3 = m.G1
	if c3 == 2 {
		goto aw
	}
	ad = 0
ax:
	da = m.G1
	if t != 0 {
		goto ay
	}
	aS = 1
az:
	if aS != 0 {
		goto aA
	}
	ae = s
aB:
	df = m.G1
	if df == 0 {
		goto aC
	}
	af = t
aD:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(ad == 1) != 0 {
		goto aE
	}
aF:
	dk = m.G1
	if dk == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	du = m.G1
	if du == 1 {
		j = e
		k = d
		l = c
		n = i
		o = 2
		goto a
	}
	goto B
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	s = c1
	t = c2
	goto av
h:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto d
aw:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ad = c9
	goto ax
ay:
	aS = da
	goto az
aA:
	db = m.G1
	aT = 0
	if base.B2i32(db == aT)|base.B2i32(ad == aT) != 0 {
		goto aG
	}
	aV = s
aH:
	de = m.G1
	if de == 0 {
		goto d
	}
	ae = aV
	goto aB
aG:
	aU = 0
	m.StepsLeft = b - 1
	dc = Fn4593(m, s, aU)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aX = s
		aY = t
		aZ = aU
		goto h
	}
	aV = dc
	goto aH
aC:
	dg = *(*int32)(unsafe.Add(a, uint32(t+68)))
	af = dg & 16777215
	goto aD
aE:
	m.StepsLeft = b - 1
	di = Fn4593(m, ae, af)
	a = m.M
	b = m.StepsLeft
	aW = 1
	dj = m.G1
	if dj == aW {
		aX = ae
		aY = af
		aZ = aW
		goto h
	}
	goto aF
C:
	a1 = 3
	m.StepsLeft = b - 1
	dw = Fn9518(m, c, 25343123, a1)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		j = e
		k = d
		l = c
		n = i
		o = a1
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8848(m, c, e, N, d, i, 47)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = e
		k = d
		l = c
		n = i
		o = 4
		goto a
	}
	goto F
G:
	dB = 47
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(dB)
	if q&4 != 0 {
		goto aI
	}
	E = g + 12
aJ:
	if q&1 != 0 {
		goto aK
	}
	u = E
aL:
	if q&2 != 0 {
		goto aM
	}
	a2 = u
aN:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dF)
	F = g + 11
	ag = u
	goto H
aI:
	dC = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(dC)
	E = g + 13
	goto aJ
aK:
	dD = 105
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dD)
	u = E + 1
	goto aL
aM:
	dE = 120
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dE)
	a2 = u + 1
	goto aN
I:
	a3 = 0
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	ai = c
	v = F
	aj = a3
aP:
	dP = m.G1
	if dP == 2 {
		goto aQ
	}
	ak = a3
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	G = ai
aT:
	dY = m.G1
	a4 = 0
	if base.B2i32(dY == a4)|base.B2i32(ak == a4) != 0 {
		goto aU
	}
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	H = G
aX:
	d1 = m.G1
	if d1 == 0 {
		goto aY
	}
	al = aj
aZ:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ak == 1) != 0 {
		goto a0
	}
	a7 = H
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		j = F
		k = ag
		l = c
		n = i
		o = 5
		goto a
	}
	bc = bb
	goto J
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ah)))
	dN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = dM
	v = dN
	aj = dO
	goto aP
j:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ba
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a8
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = a9
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bb = 0
	goto i
aQ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ak = dV
	goto aR
aS:
	if v != 0 {
		H = ai
		goto aX
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	G = dX
	goto aT
aU:
	a5 = 0
	m.StepsLeft = b - 1
	Fn5036(m, G, 25235067, a5)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		a8 = G
		a9 = aj
		ba = a5
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	d2 = Fn12676(m, v)
	a = m.M
	b = m.StepsLeft
	al = d2
	goto aZ
a0:
	m.StepsLeft = b - 1
	d4 = Fn9518(m, H, v, al)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	d5 = m.G1
	if d5 == a6 {
		a8 = H
		a9 = al
		ba = a6
		goto j
	}
	a7 = d4
	goto a1
a2:
	bb = a7
	goto i
K:
	ei = *(*int32)(unsafe.Add(a, _consts[93]))
	an = ei
	goto L
M:
	bd = 0
	ek = m.G1
	if ek == 2 {
		goto a3
	}
	ap = an
	aq = c
	be = bd
a4:
	es = m.G1
	if es == 2 {
		goto a5
	}
	ar = bd
a6:
	ez = m.G1
	if ez == 0 {
		goto a7
	}
	I = aq
	J = be
a8:
	eC = m.G1
	bf = 0
	if base.B2i32(eC == bf)|base.B2i32(ar == bf) != 0 {
		goto a9
	}
	bg = I
ba:
	eF = m.G1
	if eF != 0 {
		goto bb
	}
	K = J + 8
bc:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ar == 1) != 0 {
		goto bd
	}
	bh = K
be:
	eJ = m.G1
	if eJ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eT = m.G1
	if eT == 1 {
		j = an
		k = ag
		l = c
		n = i
		o = 6
		goto a
	}
	bl = bk
	goto N
a3:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ao)))
	eq = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = ep
	aq = er
	be = eq
	goto a4
l:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bj
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = J
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	bk = 0
	goto k
a5:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ar = ey
	goto a6
a7:
	eA = m.G0
	w = eA - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aq
	m.StepsLeft = b - 1
	eB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eB
	I = w + 8
	J = w
	goto a8
a9:
	m.StepsLeft = b - 1
	eD = Fn9568(m, I)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bi = I
		bj = 0
		goto l
	}
	bg = eD
	goto ba
bb:
	K = bg
	goto bc
bd:
	as = 1
	m.StepsLeft = b - 1
	eH = Fn7613(m, as, K, ap)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == as {
		bi = K
		bj = as
		goto l
	}
	bh = eH
	goto be
bf:
	m.G0 = J + 16
	bk = bh
	goto k
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return bl
}
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aA, aB, aC, aD, aE, o, aF, aG, aH, aI, aJ, e, g, c, ag int32
	var ah, aK, aL, aM, aN, aO, aP, aQ, p, aR, aS, I, t, h, aT, aU int32
	var J, ai, aV, aj, u, ak, K, v, L, N, aW, al, aX, aY, am, O int32
	var P, j, aZ, w, f, a0, a1, an, a2, Q, a3, R, a4, d, a5, k int32
	var ao, S, i, ap, a6, l, n, aq, a7, ar, T, as, a8, a9, at, U int32
	var V, W, x, ba, bb, bc, au, y, z, A, q, bd, B, X, Y, Z int32
	var be, av, bf, bg, bh, bi, bj, aa, bk, bl, bm, C, ab, ac, bn, bo int32
	var bp, bq, br, bs, bt, ad, bu, aw, bv, bw, ae, bx, ax, by, bz, ay int32
	var az, bA, bB, bC, bD, bE, bF, af, bG, bH, bI, bJ, bK, D, E, F int32
	var G, H, bL, bM, bN, bO, bP, bQ, r, bR, bS, bT int32
	s = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	e = l0
	g = l1
	c = l2
	ag = s
	ah = s
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	p = s
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	t = ag
	h = ah
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	J = t
	ai = s
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	v = e
	L = g
	N = J
p:
	aW = m.G1
	al = 0
	if base.B2i32(aW == al)|base.B2i32(p == al) != 0 {
		goto q
	}
	am = N
r:
	O = v
	P = L
	j = am
d:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	w = O
	f = P
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	Q = w
v:
	a3 = m.G1
	if a3 != 0 {
		goto w
	}
	R = base.B2i32(0 <= Q)
x:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	U = R
	V = f
	W = c
	x = j
z:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	au = U
B:
	y = V
	z = W
	A = x
	q = au
b:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	B = q
	X = y
	Y = z
	Z = A
e:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
E:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	e = aF
	g = aG
	c = aH
	ag = aI
	ah = aJ
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = b
	return 0
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	p = aQ
	goto j
k:
	aS = m.G0
	I = aS - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 2
	t = base.B2i32(e <= 0)
	h = I
	goto l
m:
	if t != 0 {
		B = e
		X = g
		Y = c
		Z = t
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aU
	J = 0
	ai = base.B2i32(e == 1)
	goto n
o:
	if ai != 0 {
		O = e
		P = g
		j = J
		goto d
	}
	aj = base.B2i32(e != 2)
	if e != 2 {
		B = e
		X = g
		Y = c
		Z = aj
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ak = 0
	K = base.B2i32(u&1 == ak)
	if K != ak {
		v = u
		L = K
		N = aj
		goto p
	}
	O = u
	P = K
	j = u >> 1
	goto d
q:
	m.StepsLeft = b - 1
	aX = Fn7407(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		D = v
		E = L
		F = c
		G = N
		H = 0
		goto a
	}
	am = aX
	goto r
s:
	w = h + 8
	f = h + 12
	goto t
u:
	m.StepsLeft = b - 1
	a1 = Fn8771(m, c, w, j, f)
	a = m.M
	b = m.StepsLeft
	an = 1
	a2 = m.G1
	if a2 == an {
		D = w
		E = f
		F = c
		G = j
		H = an
		goto a
	}
	Q = a1
	goto v
w:
	R = Q
	goto x
y:
	if R == 0 {
		y = f
		z = c
		A = j
		q = 2
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == 0 {
		l = f
		n = c
		goto c
	}
	if d&3 != 0 {
		l = f
		n = c
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	k = a5
	ao = f
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = k | 4096
	if S == k {
		l = ao
		n = S
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == k {
		goto H
	}
	ap = i
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	a6 = base.B2i32(k != i)
	if k != i {
		k = i
		ao = i
		goto G
	}
	l = i
	n = a6
c:
	aq = 2
	if d == aq {
		y = l
		z = n
		A = d
		q = aq
		goto b
	}
	a7 = m.G0
	ar = 16
	T = a7 - ar
	m.G0 = T
	m.StepsLeft = b - 1
	as = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	a8 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	a9 = Fn10781(m, a8)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + ar
	at = base.B2i32(a9 != 0)
	if at == 0 {
		y = l
		z = n
		A = d
		q = d
		goto b
	}
	U = at
	V = l
	W = n
	x = d
	goto z
H:
	ap = S
	goto I
A:
	m.StepsLeft = b - 1
	bb = Fn11033(m, x)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		D = U
		E = V
		F = W
		G = x
		H = 2
		goto a
	}
	au = bb
	goto B
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
D:
	av = 2
	bf = m.G1
	if bf == av {
		goto J
	}
	C = B
	ab = 1
	ac = av
K:
	bn = m.G1
	if bn == 2 {
		goto L
	}
	ad = 0
M:
	bu = m.G1
	aw = 0
	if base.B2i32(bu == aw)|base.B2i32(ad == aw) != 0 {
		goto N
	}
	ae = C
O:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(ad == 1) != 0 {
		goto P
	}
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
S:
	bJ = m.G1
	if bJ == 1 {
		D = B
		E = X
		F = Y
		G = Z
		H = 3
		goto a
	}
	goto E
J:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	C = bk
	ab = bl
	ac = bm
	goto K
f:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = az
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ay
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	goto S
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ad = bt
	goto M
N:
	m.StepsLeft = b - 1
	bv = Fn10800(m, C, ab, ac)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ay = C
		az = 0
		goto f
	}
	ae = bv
	goto O
P:
	m.StepsLeft = b - 1
	Fn5210(m, ae)
	a = m.M
	b = m.StepsLeft
	ax = 1
	by = m.G1
	if by == ax {
		ay = ae
		az = ax
		goto f
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8822(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ar, as, at, au, av, i, aw, ax, ay, az, aA, b, v, C, W int32
	var f, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, X, j, aK, Y, aL int32
	var aM, d, aN, aO, h, aP, aQ, aR, aS, Z, aa, aT, k, l, aU, aV int32
	var aW, ab, aX, D, aY, ac, aZ, a0, E, ad, F, ae, af, w, G, a1 int32
	var H, a2, a3, a4, a5, a6, I, a7, a8, a9, n, ag, ah, ba, bb, bc int32
	var bd, be, bf, bg, ai, bh, aj, bi, x, y, bj, ak, J, bk, bl, e int32
	var bm, K, al, bn, am, an, bo, bp, bq, br, bs, bt, L, bu, bv, bw int32
	var ao, bx, ap, N, O, z, by, aq, P, Q, R, bz, bA, A, bB, bC int32
	var bD, S, B, T, U, bE, bF, V, bG, bH, bI, o, p, q, r, s int32
	var bJ, bK, bL, bM, bN, bO, t, bP, bQ, bR int32
	u = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	g = u
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	j = W
j:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	h = C
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	k = h
	l = f
p:
	aU = m.G1
	if l&base.B2i32(aU == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	w = D
	G = d
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ap = k
v:
	N = w
	O = G
	z = ap
b:
	by = m.G1
	if by == 0 {
		goto w
	}
	aq = N
	P = O
	Q = z
	R = l
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	A = aq
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	V = S
E:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = aw
	v = aA
	C = ax
	W = ay
	f = az
	goto f
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = s
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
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
	X = aJ - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aL = Fn8722(m, b, v)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aL
	goto l
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aO == 0)
	goto n
o:
	if h != 0 {
		aq = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aQ <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aT = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aT < 0)
	goto p
I:
	aS = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aS
	goto J
q:
	m.StepsLeft = c - 1
	aW = Fn8841(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aX = m.G1
	if aX == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aW
	goto r
s:
	ac = d<<3 + D
	aZ = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = aZ - a0
	ad = 0
	F = base.B2i32(E+1073741824 < ad)
	if F != ad {
		w = E
		G = F
		goto t
	}
	ae = 1
	af = E << (uint(ae) % 32)
	N = af
	O = F
	z = af | ae
	goto b
u:
	H = 0
	a2 = m.G1
	if a2 == 2 {
		goto K
	}
	n = w
	ag = H
	ah = H
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	ai = H
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	x = ag
	y = ah
P:
	bj = m.G1
	ak = 0
	if base.B2i32(bj == ak)|base.B2i32(ai == ak) != 0 {
		goto Q
	}
	e = x
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ap = ao
	goto v
K:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a7
	ag = a8
	ah = a9
	goto L
T:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	ao = 0
	goto d
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = bg
	goto N
O:
	aj = n >> 31
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	x = bi
	y = aj ^ n - aj
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bk = Fn4174(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == J {
		goto T
	}
	e = bk
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = y
	am = K
	an = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = an
	if n < 0 {
		goto W
	}
X:
	ao = e
	goto d
U:
	al = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = al
	an = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = am & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bA = *(*int32)(unsafe.Add(a, _consts[53]))
	A = bA
	goto z
A:
	m.StepsLeft = c - 1
	Fn5036(m, A, 25299985, 0)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bF = *(*int32)(unsafe.Add(a, _consts[94]))
	V = bF
	goto E
F:
	m.StepsLeft = c - 1
	Fn5036(m, V, 25198862, j)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, ag, ah, ai, aj, f, ak, al, am, an, ao, ap, aq, j, h int32
	var w, k, i, x, D, ar, as, at, au, av, aw, ax, y, ay, d, az int32
	var aA, aB, l, c, E, aC, F, aD, G, z, A, n, aE, H, o, aF int32
	var aG, p, aH, aI, I, q, r, s, aJ, aK, J, t, K, L, aL, B int32
	var aM, aN, aO, aP, aQ, N, aR, aS, e, O, aT, aU, aV, aW, aX, aY int32
	var aZ, C, a0, a1, a2, a3, P, u, Q, a4, R, a5, S, a6, a7, a8 int32
	var a9, T, ba, U, bb, bc, bd, be, bf, bg, V, bh, bi, bj, W, bk int32
	var bl, bm, X, Y, bn, Z, aa, ab, ac, ad, bo, bp, bq, br, bs, bt int32
	var g, bu, bv, bw int32
	var ae int64
	_ = a9
	v = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	j = l0
	h = l1
	w = l2
	k = l3
	i = l4
	x = l6
	D = v
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	y = v
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	c = D
	E = v
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	A = k
	n = i
l:
	aE = m.G1
	H = 0
	if base.B2i32(aE == H)|base.B2i32(y == H) != 0 {
		goto m
	}
	p = A
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	I = h
p:
	q = I
	r = p
	s = n
b:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	t = J
	K = base.B2i32(J == 0)
r:
	if K != 0 {
		goto s
	}
	L = 1
t:
	if L != 0 {
		goto u
	}
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	X = s
x:
	Y = X
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j = ak
	h = al
	w = am
	k = an
	i = ao
	x = ap
	D = aq
	goto f
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ad
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ac
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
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
	y = ax
	goto h
i:
	m.StepsLeft = b - 1
	d = Fn12690(m, 400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	if d == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, _consts[95]))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if aA == 0 {
		goto B
	}
C:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d+392))) = l
	*(*int32)(unsafe.Add(a, uint32(d+100))) = l
	*(*int32)(unsafe.Add(a, uint32(d+68))) = l
	*(*int32)(unsafe.Add(a, uint32(d+56))) = l
	c = d
	E = az
	goto j
A:
	m.StepsLeft = b
	return -5
B:
	aB = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(aB)
	goto C
k:
	if i == 0 {
		goto D
	}
	F = 384
	if k&F == F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c+60))) = i
	*(*int32)(unsafe.Add(a, uint32(c+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = l5
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+384))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+72))) = E
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ae
	aD = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	G = aD | k
	if k&64 != 0 {
		goto F
	}
	z = G
G:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = z
	A = z
	n = 0
	goto l
D:
	q = h
	r = -21
	s = i
	goto b
E:
	q = h
	r = -403
	s = i
	goto b
F:
	z = G & -9
	goto G
m:
	o = 0
	m.StepsLeft = b - 1
	aF = Fn8862(m, c, h, w, x, o, o, o)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Z = h
		aa = A
		ab = n
		ac = c
		ad = o
		goto c
	}
	p = aF
	goto n
o:
	aI = base.B2i32(p == 0)
	if p == 0 {
		Y = n
		goto y
	}
	I = aI
	goto p
q:
	t = c
	K = q
	goto r
s:
	L = aJ
	goto t
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(y == 1) != 0 {
		goto H
	}
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
K:
	goto v
H:
	B = 0
	aM = m.G1
	if aM == 2 {
		goto L
	}
	e = t
	O = B
M:
	aT = m.G1
	if aT == 2 {
		goto N
	}
	C = B
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
	u = O
	Q = B
Q:
	a4 = m.G1
	R = 0
	if Q&base.B2i32(a4 == R) == R {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(C == 1) != 0 {
		goto T
	}
a:
	W = 1
	bk = m.G1
	if bk == W {
		Z = q
		aa = r
		ab = s
		ac = t
		ad = W
		goto c
	}
	goto I
L:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = aR
	O = aS
	goto M
d:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = U
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = u
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	goto a
N:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	C = aZ
	goto O
P:
	if e == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12692(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(e+100)))
	m.StepsLeft = b - 1
	Fn12692(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn12692(m, a3)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(e+392)))
	u = P
	Q = base.B2i32(P == 0)
	goto Q
R:
	a5 = m.G1
	S = 0
	if base.B2i32(a5 == S)|base.B2i32(C == S) != 0 {
		goto U
	}
V:
	a7 = m.G1
	if a7 == 0 {
		goto W
	}
X:
	goto S
U:
	m.StepsLeft = b - 1
	Fn8857(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		U = 0
		goto d
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn12692(m, u)
	a = m.M
	b = m.StepsLeft
	goto X
T:
	m.StepsLeft = b - 1
	a9 = Fn8973(m, e)
	a = m.M
	b = m.StepsLeft
	T = 1
	ba = m.G1
	if ba == T {
		U = T
		goto d
	}
	goto a
J:
	m.StepsLeft = b - 1
	Fn12693(m, t)
	a = m.M
	b = m.StepsLeft
	goto K
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	X = r
	goto x
z:
	m.StepsLeft = b
	return Y
}
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, f, D, g, E, n, F, G, H, I, J, ao, ap, aq, ar, as int32
	var at, au, t, av, u, aw, K, v, w, x, e, j, L, y, z, ax int32
	var ay, az, o, aA, N, aB, aC, k, aD, aE, A, aF, O, P, Q, aG int32
	var B, l, aH, aI, p, aJ, aK, R, aL, h, aM, S, T, U, V, q int32
	var r, aN, s, C, aO, aP, W, X, Y, aQ, aR, aS, aT, aU, aV, d int32
	var aW, aX, aY int32
	i = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	f = l0
	D = l1
	g = l2
	E = l3
	n = l4
	F = i
	G = i
	H = i
	I = i
	J = i
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	t = i
g:
	av = m.G1
	if av != 0 {
		goto h
	}
	u = base.B2i32(n <= 0)
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	K = G
	v = H
	w = I
	x = J
k:
	e = D
	j = E
	L = n
	y = u
	z = K
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto m
	}
	o = L
n:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(t == N) != 0 {
		goto o
	}
	k = o
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	B = k
	l = y
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	p = B
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	h = l
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	U = p
	V = h
x:
	q = U
	r = V
a:
	aN = m.G1
	if aN == 0 {
		goto y
	}
b:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 40
	ad = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ae
	D = an
	g = af
	E = ag
	n = ah
	F = ai
	G = aj
	H = ak
	I = al
	J = am
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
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
	t = au
	goto g
h:
	u = F
	goto i
j:
	if u != 0 {
		goto b
	}
	K = n + 1
	v = f + 20
	w = f + 12
	x = f + 8
	goto k
m:
	if !(uint32(g) <= uint32(e)) {
		az = *(*int32)(unsafe.Add(a, uint32(v)))
		o = az
		goto n
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b
	return ay
o:
	m.StepsLeft = b - 1
	aB = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		W = o
		X = y
		Y = 0
		goto c
	}
	k = aB
	goto p
q:
	if uint32(k) <= 127 {
		goto A
	}
	A = k
B:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[97]))))
	if A != O {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	B = Q
	l = base.B2i32(Q == aG)
	goto r
A:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[97]))))
	A = aE
	goto B
C:
	if uint32(A) < uint32(O) {
		goto D
	}
	P = -1
E:
	m.StepsLeft = b
	return P
D:
	P = 1
	goto E
s:
	if l != 0 {
		q = B
		r = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aI
	goto t
u:
	m.StepsLeft = b - 1
	aK = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	b = m.StepsLeft
	R = 1
	aL = m.G1
	if aL == R {
		W = p
		X = l
		Y = R
		goto c
	}
	h = aK
	goto v
w:
	if 0 < h {
		goto F
	}
	T = base.B2i32(-2 < h)
	if -2 < h {
		q = 1
		r = T
		goto a
	}
	U = g - e
	V = T
	goto x
F:
	if uint32(g) < uint32(e+h) {
		goto G
	}
	S = h
H:
	q = S
	r = h
	goto a
G:
	S = g - e
	goto H
y:
	s = 1
	C = z - s
	aO = base.B2i32(uint32(s) < uint32(C))
	if uint32(s) < uint32(C) {
		e = e + q
		j = j + s
		L = aO
		y = r
		z = C
		goto l
	}
	goto b
z:
	m.StepsLeft = b
	return 0
}
func Fn8997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, j, k, l, n, H, o, p, q, r, I, d, f, J, K int32
	var L, s, t, u, v, w, x, e, N, y, O, z, P, A, Q, B int32
	var C, R, D, c, E, S, g, T, F, h, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if G != 0 {
		goto i
	}
	switch i {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
e:
	d = -1
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if J != 0 {
		goto l
	}
	switch f {
	case 0:
		s = 3
		t = 4
		goto g
	case 1:
		goto m
	default:
	}
b:
	m.StepsLeft = b
	return
i:
	switch i {
	case 0:
		goto n
	case 1:
	default:
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H != -1 {
		goto e
	}
	d = 2
	goto c
n:
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == j {
		goto o
	}
	l = j
p:
	if k != 1 {
		goto q
	}
	n = 0
r:
	d = n
	goto c
o:
	l = 1
	goto p
q:
	n = l
	goto r
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I != -1 {
		goto e
	}
	d = 5
	goto c
j:
	o = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p == o {
		goto s
	}
	q = o
t:
	if p == 1 {
		goto u
	}
	r = q
v:
	d = r
	goto c
s:
	q = 4
	goto t
u:
	r = 3
	goto v
f:
	if d < 0 {
		goto b
	}
	if e < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e*24+d<<2)+uint32(_consts[98])))
	switch N {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
d:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = D
	if l1 == D {
		goto h
	}
	c = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(E-8) {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn8985(m, T)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn12692(m, c)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		c = F
		goto C
	}
h:
	goto b
g:
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if v != u {
		goto E
	}
	w = t
F:
	if v == 1 {
		goto G
	}
	x = w
H:
	e = x
	goto f
l:
	switch f {
	case 0:
		s = f
		t = 1
		goto g
	case 1:
	default:
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if K != -1 {
		goto b
	}
	e = 2
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if L != -1 {
		goto b
	}
	e = 5
	goto f
E:
	w = u
	goto F
G:
	x = s
	goto H
x:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	m.StepsLeft = b
	return
B:
	B = 12
	*(*int32)(unsafe.Add(a, uint32(l0+B))) = 0
	C = 16
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1+B))) = 1
	*(*int64)(unsafe.Add(a, uint32(l1+C))) = 8589934591
	m.StepsLeft = b
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967296
	A = 8
	Q = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	*(*int32)(unsafe.Add(a, uint32(l0+A))) = Q
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = -4294967296
	z = 8
	P = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	*(*int32)(unsafe.Add(a, uint32(l0+z))) = P
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = -4294967296
	y = 8
	O = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = O
	goto d
a:
	m.StepsLeft = b - 1
	Fn12692(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
I:
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8985(m, Y)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	X = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn12692(m, X)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	W = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn8985(m, W)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8985(m, V)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	h = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn12692(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12692(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	switch E {
	case 0:
	case 1:
		goto M
	default:
		goto a
	case 4:
		goto J
	case 5:
		goto L
	case 6:
		goto K
	case 7:
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if S == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if g == 0 {
		goto a
	}
	if g == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12692(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn9369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, ar, h, i int32
	var R, J, K, L, N, as, at, au, av, aw, ax, ay, o, az, v, aA int32
	var S, T, w, O, aB, aC, p, x, d, j, k, l, aD, U, aE, V int32
	var aF, aG, P, aH, y, aI, aJ, q, z, aK, aL, W, aM, r, aN, s int32
	var aO, A, X, Y, t, n, u, aP, aQ, aR, c, aS, Z, aa, ab, ac int32
	var ad, ae, af, aT, aU, Q, aV, aW, aX, B, C, D, E, F, G, H int32
	var I, aY, aZ, a0, a1, a2, a3, f, a4, a5, a6 int32
	g = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	i = l1
	R = g
	J = g
	K = g
	L = g
	N = g
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	o = g
f:
	az = m.G1
	if az != 0 {
		goto g
	}
	v = base.B2i32(134217728 <= uint32(i))
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	p = i
	x = v
	d = J
	j = K
	k = L
	l = N
j:
	aD = m.G1
	if p != 0 {
		goto k
	}
	U = 1
l:
	if U != 0 {
		goto m
	}
	y = x
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	q = p
	z = y
p:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	r = z
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	X = q
	Y = d
t:
	t = X
	n = r
	u = Y
b:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	c = t
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	aa = c
	ab = n
	ac = u
	ad = j
	ae = k
	af = l
x:
	aT = m.G1
	if aT == 0 {
		goto y
	}
	Q = h
z:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
B:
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
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 28
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = al
	i = ar
	R = am
	J = an
	K = ao
	L = ap
	N = aq
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = I
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 28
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
	o = ay
	goto f
g:
	v = R
	goto h
i:
	if v != 0 {
		aa = i
		ab = v
		ac = J
		ad = K
		ae = L
		af = N
		goto x
	}
	S = 32 - base.I32_clz(i)
	T = 2
	if uint32(T) < uint32(S) {
		goto D
	}
	w = T
E:
	O = w << 3
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[100]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[101]))))
	p = base.B2i32(15 < uint32(i))
	x = O
	d = int32(12) << (uint(w) % 32)
	j = w
	k = aB
	l = aC
	goto j
D:
	w = S
	goto E
k:
	U = aD
	goto l
m:
	aE = m.G1
	V = 0
	if base.B2i32(aE == V)|base.B2i32(o == V) != 0 {
		goto F
	}
	P = x
G:
	aH = m.G1
	if aH == 0 {
		t = p
		n = P
		u = d
		goto b
	}
	y = P
	goto n
F:
	m.StepsLeft = b - 1
	aF = Fn5775(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		B = h
		C = p
		D = x
		E = d
		F = j
		G = k
		H = l
		I = 0
		goto a
	}
	P = aF
	goto G
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	q = y + 27863812
	z = d + aJ<<2
	goto p
q:
	m.StepsLeft = b - 1
	aL = Fn5775(m, z)
	a = m.M
	b = m.StepsLeft
	W = 1
	aM = m.G1
	if aM == W {
		B = h
		C = q
		D = z
		E = d
		F = j
		G = k
		H = l
		I = W
		goto a
	}
	r = aL
	goto r
s:
	s = r + d
	if s == 0 {
		t = q
		n = r
		u = s
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	A = aO << 2
	if A == 0 {
		t = A
		n = r
		u = s
		goto b
	}
	base.MemoryFill(m, s, int32(0), A)
	X = A
	Y = s
	goto t
u:
	m.StepsLeft = b - 1
	aQ = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		B = h
		C = t
		D = n
		E = u
		F = j
		G = k
		H = l
		I = 2
		goto a
	}
	c = aQ
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	m.StepsLeft = b
	return c
y:
	aU = *(*int32)(unsafe.Add(a, _consts[99]))
	Q = aU
	goto z
A:
	m.StepsLeft = b - 1
	Fn5036(m, Q, 25252436, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		B = Q
		C = aa
		D = ab
		E = ac
		F = ad
		G = ae
		H = af
		I = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aJ, aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, o, t, u, P, Q, v, w, x, R, y, aY, aZ, a0, a1, a2 int32
	var a3, a4, z, a5, S, a6, a7, A, T, U, a8, B, p, i, C, a9 int32
	var V, j, h, W, X, k, Y, ba, bb, Z, aa, l, g, e, bc, ab int32
	var D, bd, ac, be, bf, n, bg, E, bh, ad, ae, bi, bj, af, ag, F int32
	var ah, ai, G, q, bk, aj, r, ak, al, am, an, ao, H, I, J, K int32
	var L, N, bl, ap, aq, ar, as, at, au, bm, av, bn, bo, bp, bq, br int32
	var aw, bs, bt, O, s, bu, bv, bw, bx, by, bz, bA, ax, bB, bC, ay int32
	var bD, az, bE, bF, bG, bH, bI, bJ, bK, bL, aA, bM, bN, bO, aB, bP int32
	var bQ, aC, aD, aE, aF, aG, aH, aI, bR, bS, bT, bU, bV, bW, d, bX int32
	var bY, bZ int32
	f = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	o = l0
	t = l1
	u = l2
	P = f
	Q = f
	v = f
	w = f
	x = f
	R = f
	y = f
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	z = f
g:
	a5 = m.G1
	if a5 == 0 {
		goto h
	}
	B = o
	p = P
	i = Q
	C = R
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	V = w
	j = y
k:
	h = B
	W = p
	X = v
	k = V
	Y = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = m.G1
	if ba == 0 {
		goto m
	}
	l = W
	g = X
	e = Y
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	D = l
p:
	bd = m.G1
	ac = 0
	if base.B2i32(bd == ac)|base.B2i32(z == ac) != 0 {
		goto q
	}
	n = D
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ah = n
	ai = g
t:
	G = ah
	q = ai
a:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	am = h
	an = G
	ao = k
v:
	H = am
	I = an
	J = q
	K = ao
	L = e
	N = j
b:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = N
x:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(z == 1) != 0 {
		goto y
	}
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	m.StepsLeft = b
	return
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 40
	aN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = aO
	t = aX
	u = aP
	P = aQ
	Q = aR
	v = aS
	w = aT
	x = aU
	R = aV
	y = aW
	goto e
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aI
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aH
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 40
	m.StepsLeft = b
	return
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	z = a4
	goto g
h:
	S = o + 20
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if a6&1 == 0 {
		goto B
	}
	A = S
C:
	T = 4
	U = A + T
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	B = T
	p = base.B2i32(a8 == 0)
	i = A
	C = U
	goto i
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	A = a7
	goto C
j:
	if p != 0 {
		H = B
		I = p
		J = v
		K = w
		L = x
		N = y
		goto b
	}
	V = 0
	j = i + 16
	goto k
m:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = bb + h
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	g = base.B2i32(uint32(aa) < 2)
	e = Z
	goto n
o:
	if g != 0 {
		G = l
		q = g
		goto a
	}
	ab = base.B2i32(l == 2)
	if l == 2 {
		ap = h
		aq = ab
		ar = g
		as = k
		at = e
		au = j
		goto x
	}
	D = ab
	goto p
q:
	m.StepsLeft = b - 1
	be = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, u)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aC = h
		aD = D
		aE = g
		aF = k
		aG = e
		aH = j
		aI = 0
		goto c
	}
	n = be
	goto r
s:
	switch n - 1 {
	case 0:
		H = h
		I = n
		J = g
		K = k
		L = e
		N = j
		goto b
	case 1:
	default:
		G = n
		q = g
		goto a
	}
	E = e - 4
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if bh < 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bj - 1
	af = 0
	ag = af
	F = af
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	ah = E
	ai = F
	goto t
D:
	ad = 1
	ae = i + 8
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + ad
	ag = ad
	F = -2147483648
	goto E
u:
	aj = h + 8
	r = k + 1
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	al = base.B2i32(uint32(r) < uint32(ak))
	if uint32(r) < uint32(ak) {
		h = aj
		W = al
		X = q
		k = r
		Y = e
		goto l
	}
	am = aj
	an = al
	ao = r
	goto v
w:
	m.StepsLeft = b
	return
y:
	av = 0
	bn = m.G1
	if bn == 2 {
		goto F
	}
	O = 25166994
	s = av
G:
	bu = m.G1
	if bu == 2 {
		goto H
	}
	ax = av
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
K:
	bD = m.G1
	az = 0
	if base.B2i32(bD == az)|base.B2i32(ax == az) != 0 {
		goto L
	}
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
O:
	aB = 1
	bP = m.G1
	if bP == aB {
		aC = ap
		aD = aq
		aE = ar
		aF = as
		aG = at
		aH = au
		aI = aB
		goto c
	}
	goto z
F:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	bt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	O = bs
	s = bt
	goto G
P:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = O
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = s
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	goto O
H:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ax = bA
	goto I
J:
	bC = m.G0
	ay = bC - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = s
	goto K
L:
	m.StepsLeft = b - 1
	Fn5064(m, O, s)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto P
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, ax, ay, az int32
	var c, g, n, C, D, H, I, J, E, aA, aB, aC, aD, aE, aF, aG int32
	var o, aH, aI, K, L, q, k, r, aJ, N, aK, aL, s, O, P, aM int32
	var aN, F, aO, Q, R, p, h, f, i, aP, S, aQ, aR, l, aS, aT int32
	var aU, aV, T, U, t, V, W, aW, aX, X, aY, Y, u, aZ, a0, a1 int32
	var Z, aa, ab, ac, ad, ae, af, a2, ag, ah, ai, aj, ak, al, a3, a4 int32
	var G, a5, a6, a7, v, w, x, y, z, A, B, a8, a9, ba, bb, bc int32
	var bd, e, be, bf, bg int32
	j = 0
	am = m.G1
	if am == 2 {
		goto b
	}
	c = l0
	g = l1
	n = l2
	C = l3
	D = j
	H = j
	I = j
	J = j
	E = j
c:
	aA = m.G1
	if aA == 2 {
		goto d
	}
	o = j
e:
	aH = m.G1
	if aH == 0 {
		goto f
	}
	q = H
	k = I
	r = J
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	p = D
	h = q
	f = r
	i = E
i:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(o == S) != 0 {
		goto j
	}
	l = n
k:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aU) < uint32(f) {
		ag = c
		ah = l
		ai = p
		aj = h
		ak = f
		al = i
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	T = 127
	U = int32(uint32(aV)>>22) & T
	t = U
	V = base.B2i32(U != T)
n:
	if V != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
	u = t
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
	Z = c
t:
	aa = Z
	ab = l
	ac = u
	ad = h
	ae = f
	af = i
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
m:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	G = ag
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(o == 3) != 0 {
		goto y
	}
z:
	a7 = m.G1
	if a7 == 0 {
		goto A
	}
	m.StepsLeft = b
	return
b:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 36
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
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ar
	g = az
	n = as
	C = at
	D = au
	H = av
	I = aw
	J = ax
	E = ay
	goto c
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = B
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 36
	m.StepsLeft = b
	return
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = aG
	goto e
f:
	aI = m.G0
	K = aI - 16
	m.G0 = K
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	q = base.B2i32(L == 0)
	k = K
	r = L
	goto g
h:
	if q != 0 {
		aa = c
		ab = n
		ac = D
		ad = q
		ae = r
		af = E
		goto u
	}
	N = c + 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aK&32 != 0 {
		goto B
	}
	s = N
C:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	O = s + r
	if c != g {
		goto D
	}
	Q = s
	R = O
E:
	p = Q
	h = R
	f = O
	i = k + 12
	goto i
B:
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	s = aL
	goto C
D:
	P = g + 16
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aM&32 != 0 {
		goto F
	}
	F = P
G:
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Q = F
	R = F + aO
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	F = aN
	goto G
j:
	m.StepsLeft = b - 1
	aQ = Fn8943(m, n, i, f, p, h, C)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		v = c
		w = n
		x = p
		y = h
		z = f
		A = i
		B = 0
		goto a
	}
	l = aQ
	goto k
l:
	t = p
	V = l
	goto n
o:
	W = aS
	goto p
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
	Y = t
I:
	u = Y
	goto r
H:
	m.StepsLeft = b - 1
	aX = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aY = m.G1
	if aY == X {
		v = c
		w = l
		x = t
		y = h
		z = f
		A = i
		B = X
		goto a
	}
	Y = aX
	goto I
s:
	m.StepsLeft = b - 1
	a0 = Fn4593(m, g, u)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		v = c
		w = l
		x = u
		y = h
		z = f
		A = i
		B = 2
		goto a
	}
	Z = a0
	goto t
v:
	m.G0 = k + 16
	m.StepsLeft = b
	return
w:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a4
	goto x
y:
	m.StepsLeft = b - 1
	Fn5036(m, G, 25284964, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		v = G
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, E, c, g, F int32
	var G, ah, ai, aj, ak, al, am, an, j, ao, ap, H, I, e, f, k int32
	var aq, ar, J, K, z, r, h, as, s, A, B, at, L, au, av, N int32
	var aw, O, ax, d, ay, t, az, u, C, aA, P, aB, Q, R, S, aC int32
	var l, n, o, aD, aE, aF, T, U, V, aG, aH, D, aI, aJ, aK, v int32
	var w, x, y, aL, aM, aN, aO, aP, aQ, p, aR, aS, aT int32
	var W, aU int64
	q = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	E = l0
	c = l1
	g = q
	F = q
	G = q
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	j = q
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	e = E
	f = F
	k = G
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	z = e
	r = g
	h = f
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	B = z
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(j == L) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	N = B
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	u = N
	C = r
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	Q = u
	R = C
	S = h
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	l = Q
	n = R
	o = S
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	T = l
	U = n
	V = o
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	D = T
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	aK = m.G1
	if aK == 0 {
		goto E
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
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	E = ac
	c = ad
	g = ag
	F = ae
	G = af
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
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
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
	j = an
	goto f
g:
	ap = m.G0
	H = ap - 16
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	e = I
	f = I & 131072
	k = H
	goto h
i:
	if f != 0 {
		Q = e
		R = g
		S = f
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e | 131072
	if c == 0 {
		l = e
		n = g
		o = f
		goto b
	}
	if c&3 != 0 {
		l = e
		n = g
		o = f
		goto b
	}
	ar = base.B2i32(e&31 != 12)
	if e&31 != 12 {
		l = ar
		n = g
		o = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	z = K
	r = J
	h = K
	goto j
k:
	s = z
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27866256 {
		N = s
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if A != 0 {
		s = A
		goto F
	}
	B = A
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, h, 27866256)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = B
		w = r
		x = h
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if r&1 == 0 {
		goto G
	}
	d = O
H:
	ay = *(*int32)(unsafe.Add(a, _consts[69]))
	W = *(*int64)(unsafe.Add(a, uint32(ay+192)))
	t = d + 8
	aU = *(*int64)(unsafe.Add(a, uint32(t)))
	if W != aU {
		goto I
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if az == 0 {
		T = d
		U = t
		V = h
		goto z
	}
	u = d
	C = t
	goto r
G:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	d = ax
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(t))) = W
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto J
s:
	m.StepsLeft = b - 1
	Fn10091(m, u, 2147483647)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		v = u
		w = C
		x = h
		y = P
		goto a
	}
	goto t
v:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25257544)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		v = l
		w = n
		x = o
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	aH = *(*int32)(unsafe.Add(a, _consts[53]))
	D = aH
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25285815, k)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = D
		w = U
		x = V
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, ac, c int32
	var J, K, ad, n, o, aR, aS, aT, aU, aV, aW, aX, p, aY, aZ, ae int32
	var h, d, a0, a1, af, ag, L, t, i, a2, u, N, O, a3, ah, a4 int32
	var a5, ai, a6, aj, a7, v, ak, al, w, j, am, a8, a9, P, ba, bb int32
	var bc, bd, be, Q, bf, bg, bh, q, an, ao, bi, bj, bk, bl, bm, bn int32
	var bo, ap, bp, aq, bq, x, y, br, ar, R, bs, bt, f, bu, S, as int32
	var bv, at, au, bw, bx, by, bz, bA, bB, T, bC, bD, bE, av, aw, bF int32
	var ax, z, bG, bH, U, bI, bJ, bK, bL, bM, k, bN, bO, bP, bQ, bR int32
	var bS, V, W, X, A, ay, az, bT, bU, bV, bW, bX, bY, bZ, aA, b0 int32
	var b1, Y, aB, Z, aa, b2, aC, b3, b4, aD, b5, b6, b7, b8, b9, ca int32
	var cb, l, cc, cd, ce, aE, cf, ab, cg, B, r, C, D, ch, ci, cj int32
	var E, F, G, H, I, ck, cl, cm, cn, co, cp, g, cq, cr, cs int32
	s = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	ac = l0
	c = l1
	J = l2
	K = l3
	ad = s
	n = s
	o = s
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	p = s
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	h = ac
	d = ad
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	L = h
	t = n
	i = o
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	O = L
n:
	a3 = m.G1
	ah = 0
	if base.B2i32(a3 == ah)|base.B2i32(p == ah) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	ai = O
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	w = ai
	j = t
t:
	am = 1
	a8 = m.G1
	if a8|w == 0 {
		z = j<<(uint(am)%32) | am
		goto u
	}
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	ax = w
w:
	z = ax
u:
	bG = m.G1
	if bG == 0 {
		goto x
	}
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	ab = c
A:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	B = z
	r = ab
	C = j
	D = i
b:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = aK
	c = aQ
	J = aL
	K = aM
	ad = aN
	n = aO
	o = aP
	goto f
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 28
	m.StepsLeft = b
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	p = aX
	goto h
i:
	aZ = m.G0
	ae = aZ - 16
	m.G0 = ae
	h = base.B2i32(c == 0)
	d = ae
	goto j
k:
	if h != 0 {
		B = h
		r = c
		C = n
		D = o
		goto b
	}
	if c&3 != 0 {
		B = h
		r = c
		C = n
		D = o
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 12 {
		B = h
		r = c
		C = n
		D = o
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	L = ag
	t = af
	i = ag
	goto l
m:
	u = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27866448 {
		ai = u
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if N != 0 {
		u = N
		goto F
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, i, 27866448)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		E = O
		F = c
		G = t
		H = i
		I = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = c + 20
	if t&1 == 0 {
		goto G
	}
	v = aj
H:
	*(*int64)(unsafe.Add(a, uint32(v+8))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	w = base.B2i32(ak+1073741824 < al)
	j = ak
	goto t
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = a7
	goto H
v:
	P = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	q = j
	an = P
	ao = P
J:
	bi = m.G1
	if bi == 2 {
		goto K
	}
	ap = P
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	x = an
	y = ao
N:
	br = m.G1
	ar = 0
	if base.B2i32(br == ar)|base.B2i32(ap == ar) != 0 {
		goto O
	}
	f = x
P:
	bu = m.G1
	if bu == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = 1
	bF = m.G1
	if bF == aw {
		E = w
		F = c
		G = j
		H = i
		I = aw
		goto a
	}
	ax = av
	goto w
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	q = bf
	an = bg
	ao = bh
	goto J
R:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	av = 0
	goto c
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ap = bo
	goto L
M:
	aq = q >> 31
	bq = *(*int32)(unsafe.Add(a, _consts[23]))
	x = bq
	y = aq ^ q - aq
	goto N
O:
	R = 1
	m.StepsLeft = b - 1
	bs = Fn4174(m, x, R, R)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == R {
		goto R
	}
	f = bs
	goto P
Q:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S&16384 != 0 {
		goto S
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	at = S
	au = 1
T:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = au
	if q < 0 {
		goto U
	}
V:
	av = f
	goto c
S:
	as = S&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	at = as
	au = y
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = at & -8193
	goto V
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto y
z:
	U = 0
	bI = m.G1
	if bI == 2 {
		goto W
	}
	V = 4687
	W = d
	X = 4688
	A = d
	ay = U
	az = U
X:
	bT = m.G1
	if bT == 2 {
		goto Y
	}
	aA = U
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	Z = ay
	aa = az
ab:
	b2 = m.G1
	aC = 0
	if base.B2i32(b2 == aC)|base.B2i32(aA == aC) != 0 {
		goto ac
	}
	aD = A
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cf = m.G1
	if cf == 1 {
		E = z
		F = c
		G = j
		H = i
		I = 2
		goto a
	}
	ab = aE
	goto A
W:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	V = bN
	W = bO
	X = bP
	A = bQ
	ay = bS
	az = bR
	goto X
af:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	aE = 0
	goto d
Y:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aA = bZ
	goto Z
aa:
	b1 = m.G0
	Y = b1 - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aB
	Z = aB
	aa = Y
	goto ab
ac:
	m.StepsLeft = b - 1
	b3 = Fn5253(m, Z, V, W, X, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto af
	}
	aD = b3
	goto ad
ae:
	m.G0 = aa + 16
	aE = aD
	goto d
B:
	m.G0 = d + 16
	m.StepsLeft = b
	return ab
C:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25209562)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		E = B
		F = r
		G = C
		H = D
		I = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10162(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, c, B int32
	var C, D, E, F, G, ad, ae, af, ag, ah, ai, aj, H, ak, al, am int32
	var an, ao, I, ap, n, o, j, p, q, r, aq, J, ar, as, k, at int32
	var au, l, s, t, av, K, aw, u, ax, L, f, v, w, ay, N, az int32
	var x, aA, O, g, y, z, aB, P, aC, A, aD, Q, i, aE, aF, aG int32
	var aH, aI, aJ, h, aK, aL, aM int32
	d = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	B = d
	C = d
	D = d
	E = d
	F = d
	G = d
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	H = d
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	n = B
	o = C
	j = D
	p = E
	q = F
	r = G
i:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(H == J) != 0 {
		goto j
	}
	k = j
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = W
	B = X
	C = Y
	D = Z
	E = ac
	F = aa
	G = ab
	goto e
m:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 28
	m.StepsLeft = b
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = aj
	goto g
h:
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = *(*int32)(unsafe.Add(a, uint32(c+20)))
	an = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = c + 8
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	n = ap + 1
	o = I
	j = ao
	p = an
	q = al
	r = am
	goto i
j:
	m.StepsLeft = b - 1
	ar = Fn10189(m, n, j, q, r, p)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto m
	}
	k = ar
	goto k
l:
	if k == -1 {
		goto n
	}
	if k <= 0 {
		i = k
		goto a
	}
	l = 0
	s = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if s == l {
		f = l
		goto b
	}
	t = s + 4
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	K = t + av<<2
	if uint32(K) <= uint32(t) {
		f = l
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw != ax {
		goto p
	}
	f = 1
b:
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if v == 0 {
		g = f
		goto c
	}
	w = v + 4
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	N = w + ay<<2
	if uint32(N) <= uint32(w) {
		g = f
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = w
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if az != aA {
		goto r
	}
	g = f | 2
c:
	y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if y == 0 {
		i = g
		goto a
	}
	z = y + 4
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	P = z + aB<<2
	if uint32(P) <= uint32(z) {
		i = g
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC != aD {
		goto t
	}
	i = g | 512
a:
	m.StepsLeft = b
	return i
n:
	au = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	m.StepsLeft = b
	return -1
p:
	L = u + 4
	if uint32(L) < uint32(K) {
		u = L
		goto o
	}
	f = l
	goto b
r:
	O = x + 4
	if uint32(O) < uint32(N) {
		x = O
		goto q
	}
	g = f
	goto c
t:
	Q = A + 4
	if uint32(Q) < uint32(P) {
		A = Q
		goto s
	}
	i = g
	goto a
}
func Fn10388(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, by, bz, bA, bB, bC, G, bD, bE, bF, H, aK, ai, bG, bH, bI int32
	var bJ, bK, bL, bM, p, bN, bO, aL, d, bP, aM, q, bQ, bR, bS, bT int32
	var bU, r, bV, bW, bX, bY, bZ, g, s, t, aN, aO, b0, b1, b2, b3 int32
	var b4, b5, b6, I, b7, b8, aP, o, u, b9, ca, aQ, aR, aj, v, w int32
	var cb, J, ak, al, cc, aS, cd, ce, aT, cf, aU, cg, K, ch, x, y int32
	var z, ci, aV, cj, ck, aW, aX, aY, cl, cm, cn, am, co, cp, cq, an int32
	var ao, ap, aq, cr, cs, ct, cu, cv, cw, A, cx, cy, cz, aZ, cA, ar int32
	var cB, L, B, cC, a0, cD, cE, N, cF, a1, a2, as, cG, a3, cH, cI int32
	var cJ, cK, cL, at, cM, a4, cN, cO, cP, cQ, cR, cS, cT, a5, cU, a6 int32
	var cV, O, cW, a7, a8, cX, cY, h, cZ, a9, ba, bb, c0, bc, c1, c2 int32
	var c3, c4, c5, c6, c7, au, c8, c9, da, av, db, aw, dc, bd, dd, be int32
	var k, de, P, df, ax, bf, bg, bh, bi, bj, dg, ay, dh, di, dj, dk int32
	var dl, Q, dm, dn, do, dp, c, i, bk, bl, dq, dr, ds, dt, du, dv int32
	var dw, C, dx, dy, az, R, S, dz, bm, bn, bo, aA, dA, bp, dB, dC int32
	var aB, dD, e, T, dE, D, dF, dG, U, dH, aC, dI, dJ, aD, dK, l int32
	var dL, dM, dN, aE, dO, dP, dQ, bq, aF, dR, V, W, X, Y, dS, dT int32
	var dU, dV, dW, dX, Z, dY, dZ, d0, br, d1, bs, f, d2, d3, d4, d5 int32
	var E, aa, ab, ac, d6, d7, d8, d9, ea, eb, ad, ec, ed, ee int32
	var ef, aG, bt, bu, aH, bv, ae, af, F, eg, eh, n, bw, bx, j, aI int64
	var aJ, ag int64
	ah = 0
	by = m.G1
	if by == 2 {
		goto n
	}
	H = l0
	aK = ah
	aG = 0
	ai = ah
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	p = ah
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	d = aK
s:
	bP = m.G1
	aM = 0
	if base.B2i32(bP == aM)|base.B2i32(p == aM) != 0 {
		goto t
	}
	ar = H
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	L = ar
	aH = aG
	B = ai
w:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	N = L
	ae = aH
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	as = N
	F = ae
C:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
	aw = as
E:
	dc = m.G1
	if dc == 0 {
		k = aw
		aJ = F
		goto i
	}
	bd = aw
	aI = F
F:
	dd = m.G1
	if dd != 0 {
		goto G
	}
	be = base.I32_wrap_i64(aI)
H:
	k = be
	aJ = aI
i:
	de = m.G1
	if de != 0 {
		goto I
	}
	P = base.B2i32(k&1 == 0)
J:
	df = m.G1
	if df == 0 {
		goto K
	}
	bj = P
L:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 3) != 0 {
		goto M
	}
	bs = k
N:
	f = bs
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	ef = *(*int64)(unsafe.Add(a, uint32(G)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = bD
	aK = bF
	aG = ef
	ai = bE
	goto o
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ac
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ab
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	p = bM
	goto q
r:
	bO = m.G0
	aL = bO - 32
	m.G0 = aL
	d = aL
	goto s
t:
	q = 0
	bQ = m.G1
	if bQ == 2 {
		goto Q
	}
	g = H
	s = q
	t = q
	aN = q
	aO = q
R:
	b0 = m.G1
	if b0 == 2 {
		goto S
	}
	I = q
T:
	b7 = m.G1
	if b7 == 0 {
		goto U
	}
	o = aN
	u = aO
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	aj = s
	v = t
	w = o
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	al = aj
Z:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(I == aS) != 0 {
		goto aa
	}
ab:
	ce = m.G1
	if ce == 0 {
		goto ac
	}
	aT = al
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	x = aT
	y = v
	z = w
d:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(I == 1) != 0 {
		goto af
	}
ag:
	ck = m.G1
	if ck == 0 {
		goto ah
	}
	aW = x
	aX = y
	aY = z
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	am = aW
ak:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(I == 2) != 0 {
		goto al
	}
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cA = m.G1
	if cA == 1 {
		aa = H
		ag = aG
		ab = ai
		ac = 0
		goto a
	}
	ar = aZ
	goto u
Q:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	g = bV
	s = bW
	t = bZ
	aN = bX
	aO = bY
	goto R
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aq
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ao
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	aZ = 0
	goto j
S:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	I = b6
	goto T
U:
	b8 = m.G0
	aP = b8 - 16
	m.G0 = aP
	o = base.B2i32(g == 0)
	u = aP
	goto V
W:
	if o != 0 {
		x = s
		y = t
		z = o
		goto d
	}
	if g&3 != 0 {
		x = s
		y = t
		z = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca&31 != 12 {
		x = s
		y = t
		z = o
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aR = aQ & -2
	aj = aR
	v = aQ
	w = aR
	goto X
Y:
	J = aj
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27866816 {
		aT = J
		goto ad
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ak != 0 {
		J = ak
		goto ao
	}
	al = ak
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5076(m, w, 27866816)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		an = al
		ao = v
		ap = w
		aq = 0
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aU = g + 20
	if v&1 == 0 {
		goto ap
	}
	K = aU
aq:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(K+28))))
	if ch&14336 == 6144 {
		aW = K
		aX = v
		aY = w
		goto ai
	}
	m.G0 = u + 16
	aZ = K
	goto j
ap:
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	K = cg
	goto aq
af:
	m.StepsLeft = b - 1
	Fn5077(m, g, 25267078)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cj = m.G1
	if cj == aV {
		an = x
		ao = y
		ap = z
		aq = aV
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	cn = Fn7579(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	am = cm
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25386320, u)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		an = am
		ao = aX
		ap = aY
		aq = 2
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bt = 2000000001
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(d))) = bt
	L = d + 24
	aH = bu
	B = d + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn10406(m, L, B, d)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cD = m.G1
	if cD == a0 {
		aa = L
		ag = aH
		ab = B
		ac = a0
		goto a
	}
	goto y
z:
	bv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	N = base.B2i32(bv&1 == 0)
	ae = bv
	goto A
B:
	if N != 0 {
		bd = N
		aI = ae
		goto F
	}
	af = ae >> 1
	a1 = base.B2i32(2147483647 < uint64(af+1073741824))
	if a1 != 0 {
		as = a1
		F = af
		goto C
	}
	a2 = 1
	k = base.I32_wrap_i64(af)<<(uint(a2)%32) | a2
	aJ = af
	goto i
D:
	a3 = 0
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	n = F
	a4 = a3
	bw = 0
as:
	cN = m.G1
	if cN == 2 {
		goto at
	}
	a5 = a3
au:
	cU = m.G1
	if cU == 0 {
		goto av
	}
	O = a4
	j = bw
aw:
	cW = m.G1
	a7 = 0
	if base.B2i32(cW == a7)|base.B2i32(a5 == a7) != 0 {
		goto ax
	}
	h = O
ay:
	cZ = m.G1
	if cZ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	db = m.G1
	if db == 1 {
		aa = as
		ag = F
		ab = B
		ac = 2
		goto a
	}
	aw = av
	goto E
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cL)))
	eg = *(*int64)(unsafe.Add(a, uint32(at)))
	eh = *(*int64)(unsafe.Add(a, uint32(at)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(at)+8))
	n = eg
	a4 = cM
	bw = eh
	goto as
aA:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(au))) = n
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(au)+12)) = j
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	av = 0
	goto f
at:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a5 = cT
	goto au
av:
	if !(uint64(n+1073741824) <= 2147483647) {
		bx = n >> 63
		cV = *(*int32)(unsafe.Add(a, _consts[23]))
		O = cV
		j = bx ^ n - bx
		goto aw
	}
	a6 = 1
	av = base.I32_wrap_i64(n)<<(uint(a6)%32) | a6
	goto f
ax:
	a8 = 1
	m.StepsLeft = b - 1
	cX = Fn4174(m, O, 2, a8)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == a8 {
		goto aA
	}
	h = cX
	goto ay
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9&16384 != 0 {
		goto aB
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = j
	if 4294967296 <= uint64(j) {
		goto aC
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aD:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bc
aE:
	if n < 0 {
		goto aF
	}
aG:
	av = h
	goto f
aB:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aH
	}
	ba = 0
aI:
	if 4294967296 <= uint64(j) {
		goto aJ
	}
	bb = ba
aK:
	*(*int32)(unsafe.Add(a, uint32(h))) = a9&-16744449 | bb
	goto aE
aH:
	ba = 32768
	goto aI
aJ:
	bb = 65536
	goto aK
aC:
	bc = 2
	goto aD
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c1 & -8193
	goto aG
G:
	be = bd
	goto H
I:
	P = B
	goto J
K:
	if P != 0 {
		bi = P
		goto k
	}
	ax = k >> 1
	bf = 1000000000
	bg = base.I32_div_s(ax, bf)
	if bg*bf != ax {
		bi = ax
		goto k
	}
	bh = 1
	f = bg<<(uint(bh)%32) | bh
	goto O
k:
	bj = bi
	goto L
M:
	ay = 0
	dh = m.G1
	if dh == 2 {
		goto aL
	}
	c = k
	i = 2000000001
	bk = ay
	bl = ay
aM:
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	C = ay
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	R = bk
	S = bl
aQ:
	dz = m.G1
	if dz == 0 {
		goto aR
	}
	aA = R
aS:
	dA = m.G1
	bp = 0
	if base.B2i32(dA == bp)|base.B2i32(C == bp) != 0 {
		goto aT
	}
	aB = i
aU:
	dD = m.G1
	if dD == 0 {
		aF = aB
		goto l
	}
	e = aB
	T = aA
g:
	dE = m.G1
	if dE != 0 {
		goto aV
	}
	D = base.B2i32(e == 0)
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
	U = e
aY:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(C == 1) != 0 {
		goto aZ
	}
	aD = U
a0:
	dK = m.G1
	if dK == 0 {
		aF = aD
		goto l
	}
	l = aD
h:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(C == 2) != 0 {
		goto a1
	}
	aE = c
a2:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(C == 3) != 0 {
		goto a3
	}
	bq = l
a4:
	aF = bq
l:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d1 = m.G1
	if d1 == 1 {
		aa = k
		ag = aJ
		ab = bj
		ac = 3
		goto a
	}
	bs = br
	goto N
aL:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = dm
	i = dp
	bk = dn
	bl = do
	goto aM
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = Y
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = S
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	br = 0
	goto m
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	C = dw
	goto aO
aP:
	dy = m.G0
	az = dy - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = i
	R = base.B2i32(c == 0)
	S = az
	goto aQ
aR:
	if R != 0 {
		e = i
		T = R
		goto g
	}
	bm = c & 3
	if bm != 0 {
		e = i
		T = bm
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(bn&31 != 14)
	if bn&31 != 14 {
		e = i
		T = bo
		goto g
	}
	aA = bo
	goto aS
aT:
	m.StepsLeft = b - 1
	dB = Fn4484(m, c, i)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		V = c
		W = i
		X = aA
		Y = 0
		goto b
	}
	aB = dB
	goto aU
aV:
	D = T
	goto aW
aX:
	if D != 0 {
		l = e
		goto h
	}
	if e&3 != 0 {
		l = e
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if dG&31 != 4 {
		l = e
		goto h
	}
	U = S + 12
	goto aY
aZ:
	aC = 1
	m.StepsLeft = b - 1
	dI = Fn10953(m, c, 3729, aC, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == aC {
		V = c
		W = U
		X = D
		Y = aC
		goto b
	}
	aD = dI
	goto a0
a1:
	m.StepsLeft = b - 1
	dM = Fn7620(m, c, 15, 25241543, 25220984)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		V = c
		W = l
		X = D
		Y = 2
		goto b
	}
	aE = dM
	goto a2
a3:
	m.StepsLeft = b - 1
	dP = Fn8627(m, aE, l)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		V = aE
		W = l
		X = D
		Y = 3
		goto b
	}
	bq = dP
	goto a4
a5:
	m.G0 = S + 16
	br = aF
	goto m
P:
	if f == 0 {
		E = f
		goto c
	}
	if f&3 != 0 {
		E = f
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3&31 != 15 {
		E = f
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d4 != 3 {
		E = f
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	E = d5
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return E
}
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, am, c int32
	var n, d, h, F, G, H, t, an, ao, ap, aq, ar, as, at, u, au int32
	var av, I, J, v, aw, ax, ay, o, az, w, j, e, aA, x, y, k int32
	var l, K, L, N, O, z, A, P, p, B, aB, Q, aC, aD, q, aE int32
	var R, aF, r, C, aG, S, aH, T, aI, s, aJ, D, E, aK, U, aL int32
	var aM, aN, aO, aP, V, W, aQ, X, Y, Z, aR, aS, aT, aU, aV, aW int32
	var g, aX, aY, aZ int32
	i = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	n = l1
	d = l2
	h = l3
	F = i
	G = i
	H = i
	t = i
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	u = i
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	w = F
	j = G
	e = H
j:
	aA = m.G1
	if aA|w == 0 {
		goto k
	}
	B = w
l:
	aB = m.G1
	Q = 0
	if base.B2i32(aB == Q)|base.B2i32(u == Q) != 0 {
		goto m
	}
	q = B
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	R = q
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	r = R
	C = t
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	s = r
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	D = h
	E = s
a:
	aK = m.G1
	if aK != 0 {
		goto v
	}
	U = c + 52
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if aL != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = E
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aO
	*(*int32)(unsafe.Add(a, uint32(c+28))) = D
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aP
	V = 0
y:
	W = V
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+24))
	al = *(*int32)(unsafe.Add(a, uint32(f)+28))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = af
	n = am
	d = ag
	h = ah
	F = ai
	G = aj
	H = ak
	t = al
	goto f
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Z
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Y
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 32
	m.StepsLeft = b
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	u = at
	goto h
i:
	av = m.G0
	I = av - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if J == 0 {
		o = 25404065
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if aw == 2 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v+4)))
	o = ay
c:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(az == 0)
	j = o
	e = I
	goto j
B:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	o = ax
	goto c
k:
	x = h
	y = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if l != 0 {
		goto D
	}
	K = 0
E:
	if K == 0 {
		goto F
	}
	O = 1
	if uint32((k-65)&255) < 26 {
		goto G
	}
	z = k
H:
	if uint32((l-65)&255) < 26 {
		goto I
	}
	A = l
J:
	if z == A&255 {
		x = x + O
		y = y + O
		goto C
	}
	if base.I32_extend8_s(A) < base.I32_extend8_s(z) {
		goto K
	}
	P = -1
L:
	p = P
M:
	if p != 0 {
		R = p
		goto p
	}
	B = p
	goto l
D:
	K = k
	goto E
F:
	if l&255 != 0 {
		goto N
	}
	L = 0
O:
	if k != 0 {
		goto P
	}
	N = L
Q:
	p = N
	goto M
N:
	L = -1
	goto O
P:
	N = 1
	goto Q
G:
	z = k | 32
	goto H
I:
	A = l | 32
	goto J
K:
	P = 1
	goto L
m:
	m.StepsLeft = b - 1
	aC = Fn5775(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		X = B
		Y = t
		Z = 0
		goto b
	}
	q = aC
	goto n
o:
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, q, n, d)
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	D = h
	E = q
	goto a
q:
	r = e + 12
	C = e + 8
	goto r
s:
	S = 0
	m.StepsLeft = b - 1
	aH = Fn10462(m, h, j, n, d, S, S, r, C)
	a = m.M
	b = m.StepsLeft
	T = 1
	aI = m.G1
	if aI == T {
		X = r
		Y = C
		Z = T
		goto b
	}
	s = aH
	goto t
u:
	if s != 0 {
		D = j
		E = s
		goto a
	}
	W = -1
	goto z
v:
	V = c
	goto y
w:
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn5800(m, aM, aN)
	a = m.M
	b = m.StepsLeft
	goto x
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
}
func Fn10564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, aC, aD, c int32
	var i, C, r, S, T, l, g, aE, aF, aG, aH, aI, aJ, aK, s, aL int32
	var aM, U, aN, D, n, aO, V, E, aP, W, F, aQ, aR, aS, aT, aU int32
	var X, aV, aW, Y, Z, aX, aY, aZ, a0, a1, a2, a3, aa, a4, a5, ab int32
	var a6, t, u, a7, a8, ac, v, a9, ad, ba, bb, ae, G, bc, bd, be int32
	var bf, bg, bh, bi, af, bj, bk, bl, ag, bm, d, bn, bo, bp, bq, ah int32
	var j, w, br, H, bs, x, o, p, bt, bu, ai, bv, y, bw, aj, bx int32
	var ak, al, z, k, A, B, by, am, an, ao, ap, I, J, K, q, bz int32
	var L, bA, bB, bC, bD, aq, bE, bF, N, O, P, Q, R, bG, bH, bI int32
	var bJ, bK, bL, f, bM, bN, bO int32
	h = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	c = l0
	i = l1
	C = l2
	r = h
	S = h
	T = h
	l = h
	g = h
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	s = h
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	D = S
	n = T
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	E = D
o:
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(s == W) != 0 {
		goto p
	}
	d = r
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	j = E
	w = l
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	x = d
	o = w
	p = g
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	y = x
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	ak = y
	al = j
y:
	z = ak
	k = al
	A = o
	B = p
a:
	by = m.G1
	if by != 0 {
		goto z
	}
	am = c + 16
	if k != 0 {
		goto A
	}
	an = am
B:
	ao = am
	ap = an
C:
	I = ao
	J = A
	K = B
	q = ap
d:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	L = I
E:
	bA = m.G1
	if bA == 0 {
		goto F
	}
G:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
b:
	bD = m.G1
	if bD == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aw
	i = aD
	C = ax
	r = ay
	S = az
	T = aA
	l = aB
	g = aC
	goto i
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = R
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 32
	m.StepsLeft = b
	return
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = aK
	goto k
l:
	aM = m.G0
	U = aM - 16
	m.G0 = U
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	D = base.B2i32(aN&1 == 0)
	n = U
	goto m
n:
	if D == 0 {
		goto K
	}
L:
	I = r
	J = l
	K = g
	q = c + 16
	goto d
M:
	E = V
	goto o
K:
	V = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if V != 0 {
		goto M
	}
	goto L
p:
	F = 0
	aQ = m.G1
	if aQ == 2 {
		goto N
	}
	Y = F
	Z = F
O:
	aX = m.G1
	if aX == 2 {
		goto P
	}
	aa = F
Q:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
	t = Y
	u = Z
S:
	a7 = m.G1
	if a7 == 0 {
		goto T
	}
	v = t
U:
	a9 = m.G1
	ad = 0
	if base.B2i32(a9 == ad)|base.B2i32(aa == ad) != 0 {
		goto V
	}
	ae = v
W:
	G = ae
e:
	bc = m.G1
	if bc == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bm = m.G1
	if bm == 1 {
		N = r
		O = E
		P = l
		Q = g
		R = 0
		goto c
	}
	d = ag
	goto q
N:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	aW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = aV
	Z = aW
	goto O
Y:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(af))) = v
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	ag = 0
	goto f
P:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	aa = a3
	goto Q
R:
	a5 = m.G0
	ab = a5 - 16
	m.G0 = ab
	a6 = *(*int32)(unsafe.Add(a, _consts[50]))
	t = a6
	u = ab
	goto S
T:
	if t == 0 {
		goto Z
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a8 == 0 {
		G = t
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ac
	v = ac
	goto U
Z:
	G = 28490368
	goto e
V:
	m.StepsLeft = b - 1
	ba = Fn11147(m, v)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto Y
	}
	ae = ba
	goto W
X:
	m.G0 = u + 16
	ag = G
	goto f
r:
	if d == 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bo != 0 {
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bp == 0 {
		I = d
		J = l
		K = g
		q = c + 16
		goto d
	}
g:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ah = 0
	j = ah
	w = base.B2i32(bq&1 == ah)
	goto s
t:
	if w != 0 {
		z = d
		k = j
		A = w
		B = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if H == 0 {
		z = d
		k = j
		A = H
		B = g
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	x = bs
	o = H
	p = n + 12
	goto u
v:
	m.StepsLeft = b - 1
	bu = Fn9383(m, o, x, p)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bv = m.G1
	if bv == ai {
		N = x
		O = j
		P = o
		Q = p
		R = ai
		goto c
	}
	y = bu
	goto w
x:
	aj = base.B2i32(y == 0)
	if y == 0 {
		z = aj
		k = j
		A = o
		B = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = aj
	al = bx
	goto y
z:
	ao = z
	ap = k
	goto C
A:
	an = k
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(q+56))) = i
	L = base.B2i32(i == 0)
	goto E
F:
	if L != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5606(m, c, i)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		N = L
		O = q
		P = J
		Q = K
		R = 2
		goto c
	}
	goto b
I:
	aq = q + 78
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bF = C | bE&254
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bF)
	m.G0 = n + 16
	goto J
}
func Fn10726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, aJ, l int32
	var U, V, W, X, Y, Z, aa, aK, aL, aM, aN, aO, aP, aQ, u, aR int32
	var aS, ab, ac, n, o, c, v, i, w, h, aT, ad, aU, aV, j, aW int32
	var aX, H, aY, ae, af, I, x, aZ, J, a0, a1, a2, a3, a4, ag, a5 int32
	var a6, ah, ai, a7, a8, a9, ba, bb, bc, bd, aj, be, bf, ak, bg, y int32
	var z, bh, bi, al, A, bj, am, bk, bl, an, K, bm, bn, bo, bp, bq int32
	var br, bs, ao, bt, bu, bv, ap, aq, bw, d, bx, by, bz, bA, ar, k int32
	var B, bB, L, bC, bD, p, C, q, bE, bF, bG, as, bH, bI, at, r int32
	var D, E, au, bJ, av, F, G, N, bK, s, t, aw, bL, bM, O, P int32
	var Q, R, S, T, bN, bO, bP, bQ, bR, bS, f, bT, bU, bV int32
	g = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	l = l0
	U = l1
	V = g
	W = g
	X = g
	Y = g
	Z = g
	aa = g
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	u = g
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	ac = V
	n = aa
m:
	o = U
	c = ac
	v = W
	i = X
	w = Y
	h = Z
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	ad = 0
	if base.B2i32(aT == ad)|base.B2i32(u == ad) != 0 {
		goto n
	}
	j = o
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	H = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	I = H
	x = w
s:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	d = i
u:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	k = I
	B = h
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	p = d
	C = x
	q = B
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(u == 2) != 0 {
		goto z
	}
	as = C
A:
	bH = m.G1
	if bH == 0 {
		goto B
	}
	at = k
C:
	r = at
	D = p
	E = q
a:
	if r != 0 {
		goto D
	}
	au = c + 16
E:
	bJ = m.G1
	if bJ != 0 {
		goto F
	}
	av = au
G:
	F = D
	G = E
	N = av
d:
	bK = m.G1
	if bK == 0 {
		goto H
	}
I:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 32
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = aC
	U = aJ
	V = aD
	W = aE
	X = aF
	Y = aG
	Z = aH
	aa = aI
	goto i
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = T
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return 0
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	u = aQ
	goto k
l:
	aS = m.G0
	ab = aS - 16
	m.G0 = ab
	ac = l
	n = ab
	goto m
n:
	m.StepsLeft = b - 1
	aU = Fn10723(m, c, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		O = o
		P = v
		Q = i
		R = w
		S = h
		T = 0
		goto b
	}
	j = aU
	goto o
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(aX&1 == 0)
	goto q
r:
	if H == 0 {
		goto K
	}
L:
	F = i
	G = h
	N = c + 16
	goto d
M:
	I = af
	x = ae
	goto s
K:
	ae = c + 96
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		goto M
	}
	goto L
t:
	J = 0
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	ah = J
	ai = J
O:
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	aj = J
Q:
	be = m.G1
	if be == 0 {
		goto R
	}
	y = ah
	z = ai
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
	A = y
U:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(aj == am) != 0 {
		goto V
	}
	an = A
W:
	K = an
e:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bw = m.G1
	if bw == aq {
		O = j
		P = I
		Q = i
		R = x
		S = h
		T = aq
		goto b
	}
	d = ap
	goto u
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = a5
	ai = a6
	goto O
Y:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = z
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	ap = 0
	goto f
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aj = bd
	goto Q
R:
	bf = m.G0
	ak = bf - 16
	m.G0 = ak
	bg = *(*int32)(unsafe.Add(a, _consts[50]))
	y = bg
	z = ak
	goto S
T:
	if y == 0 {
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	if bi == 0 {
		K = y
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = al
	A = al
	goto U
Z:
	K = 28490368
	goto e
V:
	m.StepsLeft = b - 1
	bk = Fn11147(m, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto Y
	}
	an = bk
	goto W
X:
	m.G0 = z + 16
	ap = K
	goto f
v:
	if d == 0 {
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if by != 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bz == 0 {
		F = d
		G = h
		N = c + 16
		goto d
	}
g:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ar = 0
	k = ar
	B = base.B2i32(bA&1 == ar)
	goto w
x:
	if B != 0 {
		r = k
		D = d
		E = B
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	bC = base.B2i32(L == 0)
	if L == 0 {
		r = k
		D = d
		E = bC
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	p = bD
	C = L
	q = n + 12
	goto y
z:
	m.StepsLeft = b - 1
	bF = Fn9383(m, C, p, q)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = j
		P = k
		Q = p
		R = C
		S = q
		T = 2
		goto b
	}
	as = bF
	goto A
B:
	if as == 0 {
		r = k
		D = p
		E = q
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	at = bI
	goto C
D:
	au = r
	goto E
F:
	av = c
	goto G
H:
	s = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if s != 0 {
		goto aa
	}
ab:
	goto I
aa:
	t = *(*int32)(unsafe.Add(a, _consts[80]))
	aw = base.B2i32(s != t)
	if s != t {
		o = j
		c = s
		v = t
		i = F
		w = aw
		h = G
		goto c
	}
	bL = base.B2i32(l == t)
	if l == t {
		o = j
		c = s
		v = bL
		i = F
		w = aw
		h = G
		goto c
	}
	goto ab
J:
	m.G0 = n + 16
	m.StepsLeft = b
	return j
}
func Fn10869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bF, bG, bH, bI, bJ, h, bK, bL, bM, bN, bO, bP, bQ, bR, J int32
	var u, K, v, o, aU, aV, aW, bS, bT, bU, bV, bW, bX, bY, p, bZ int32
	var b0, aX, b1, c, ao, L, b2, ap, b3, aY, N, O, aq, b4, aZ, b5 int32
	var b6, b7, b8, b9, P, ca, cb, cc, cd, ar, as, at, Q, ce, cf, cg int32
	var ch, ci, cj, ck, cl, a0, cm, cn, a1, co, cp, cq, cr, cs, ct, cu int32
	var R, cv, cw, cx, a2, cy, au, cz, q, r, i, av, cA, S, s, cB int32
	var T, cC, U, cD, cE, cF, cG, cH, V, cI, cJ, cK, cL, d, a3, aw int32
	var w, cM, cN, cO, cP, cQ, cR, cS, W, cT, X, cU, cV, a4, Y, Z int32
	var cW, a5, cX, cY, e, cZ, aa, c0, c1, a6, ab, ac, c2, c3, a7, c4 int32
	var a8, c5, c6, a9, ba, bb, bc, bd, c7, be, bf, bg, bh, c8, c9, ax int32
	var da, db, dc, ay, az, aA, aB, aC, dd, de, df, dg, dh, di, ad, dj int32
	var dk, dl, bi, bj, dm, x, dn, do, dp, dq, bk, dr, bl, ae, af, ds int32
	var aD, dt, du, dv, dw, dx, ag, dy, dz, dA, dB, n, ah, bm, aE, dC int32
	var dD, dE, dF, dG, dH, dI, aF, dJ, dK, ai, dL, bn, dM, dN, f, dO int32
	var aG, dP, dQ, bo, dR, dS, bp, dT, bq, br, bs, dU, dV, dW, dX, dY int32
	var dZ, aj, d0, d1, d2, aH, d3, aI, d4, aJ, d5, aK, d6, d7, d8, d9 int32
	var ea, j, eb, ec, ed, ee, ef, eg, eh, ei, t, g, y, ak, al, aL int32
	var bt, aM, ej, ek, el, em, en, eo, ep, am, eq, bu, z, er, an, es int32
	var bv, bw, bx, et, eu, A, ev, ew, by, bz, ex, ey, bA, ez, aN, eA int32
	var aO, eB, bB, eC, eD, bC, eE, aP, aQ, aR, eF, eG, eH, eI, eJ, eK int32
	var k, eL, eM, eN, aS, eO, bD, bE, eP, B, C, D, E, F, G, H int32
	var eQ, eR, eS, eT, eU, eV, l, eW, eX, eY int32
	var aT int64
	I = 0
	bF = m.G1
	if bF == 2 {
		goto m
	}
	J = l0
	u = l1
	K = l2
	v = l3
	o = l4
	aU = I
	aV = I
	aW = I
n:
	bS = m.G1
	if bS == 2 {
		goto o
	}
	p = I
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	c = aU
	ao = aV
	L = aW
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	N = u
	O = K
	aq = ao
t:
	b4 = m.G1
	aZ = 0
	if base.B2i32(b4 == aZ)|base.B2i32(p == aZ) != 0 {
		goto u
	}
	au = o
v:
	cz = m.G1
	if cz == 0 {
		bE = au
		goto w
	}
	q = N
	r = O
	i = au
	av = aq
x:
	cA = m.G1
	if cA == 0 {
		goto y
	}
	S = v
	s = L
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	T = av
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	x = S
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	bk = x
H:
	dr = m.G1
	if dr != 0 {
		goto I
	}
	bl = 2
J:
	ae = bl
	af = T
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 3) != 0 {
		goto L
	}
	aI = q
M:
	d4 = m.G1
	if d4 != 0 {
		goto N
	}
	aJ = c + 8
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(p == 4) != 0 {
		goto P
	}
	bD = i
Q:
	bE = bD
w:
	eP = m.G1
	if eP == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 32
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = bK
	u = bR
	K = bL
	v = bM
	o = bN
	aU = bO
	aV = bP
	aW = bQ
	goto n
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = H
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = G
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 32
	m.StepsLeft = b
	return 0
o:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	p = bY
	goto p
q:
	b0 = m.G0
	aX = b0 - 32
	m.G0 = aX
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	c = aX
	ao = 0
	L = b1 & 8
	goto r
s:
	if L != 0 {
		q = u
		r = K
		i = o
		av = ao
		goto x
	}
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aT
	ap = c + 8
	b3 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = K
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = b3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = u
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	if o == 10 {
		goto S
	}
	aY = o
T:
	N = ap
	O = aY
	aq = ap
	goto t
S:
	aY = 2
	goto T
u:
	b5 = m.G1
	if b5 == 2 {
		goto U
	}
	ar = J
	as = N
	at = v
	Q = O
V:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto W
	}
	a0 = 0
X:
	if base.B2i32(ce == 0)|base.B2i32(a0 == 0) != 0 {
		goto Y
	}
	a1 = ar
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cy = m.G1
	if cy == 1 {
		B = N
		C = O
		D = v
		E = o
		F = aq
		G = L
		H = 0
		goto a
	}
	au = a2
	goto v
U:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	cb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ar = ca
	as = cb
	at = cc
	Q = cd
	goto V
ab:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	a2 = 0
	goto h
W:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	a0 = cl
	goto X
Y:
	m.StepsLeft = b - 1
	cm = Fn7720(m, Q, as, at, Q)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto ab
	}
	a1 = cm
	goto Z
aa:
	a2 = a1
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	S = 1
	s = base.B2i32(i == 10)
	goto z
A:
	if s != 0 {
		ae = S
		af = av
		goto K
	}
	T = 1
	goto B
C:
	U = 0
	cD = m.G1
	if cD == 2 {
		goto ac
	}
	d = 1
	a3 = U
	aw = U
	w = U
ad:
	cM = m.G1
	if cM == 2 {
		goto ae
	}
	W = U
af:
	cT = m.G1
	if cT != 0 {
		goto ag
	}
	X = base.B2i32(d < 0)
ah:
	cU = m.G1
	if cU == 0 {
		goto ai
	}
	Y = X
	Z = aw
aj:
	cW = m.G1
	a5 = 0
	if base.B2i32(cW == a5)|base.B2i32(W == a5) != 0 {
		goto ak
	}
	e = Y
al:
	cZ = m.G1
	if cZ == 0 {
		goto am
	}
	aa = Z
an:
	c0 = m.G1
	if c0 == 0 {
		goto ao
	}
	ab = aa
	ac = w
ap:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	a8 = d
ar:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	ba = a8
at:
	bb = ba
	bc = ab
	bd = ac
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	be = bb
	bf = e
	bg = bc
	bh = bd
aw:
	c8 = m.G1
	if c8 == 0 {
		goto ax
	}
	ax = be
ay:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(W == 2) != 0 {
		goto az
	}
aA:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = 1
	dm = m.G1
	if dm == bj {
		B = q
		C = r
		D = S
		E = i
		F = T
		G = s
		H = bj
		goto a
	}
	x = bi
	goto D
ac:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = cI
	a3 = cL
	aw = cJ
	w = cK
	goto ad
c:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aC
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aB
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bi = 0
	goto i
ae:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	W = cS
	goto af
ag:
	X = a3
	goto ah
ai:
	if X != 0 {
		be = d
		bf = X
		bg = aw
		bh = w
		goto aw
	}
	cV = *(*int32)(unsafe.Add(a, _consts[71]))
	if 4 < uint32(d) {
		goto j
	}
	if uint32(d) <= 2 {
		goto j
	}
	a4 = d<<3 + 20
aC:
	Y = cV
	Z = a4
	goto aj
j:
	a4 = 40
	goto aC
ak:
	m.StepsLeft = b - 1
	cX = Fn5602(m, Y, 8, Z)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ay = d
		az = Y
		aA = Z
		aB = w
		aC = 0
		goto c
	}
	e = cX
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	aa = base.B2i32(uint32(d) < 5)
	goto an
ao:
	if aa != 0 {
		bb = d
		bc = aa
		bd = w
		goto au
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c1&16777216 != 0 {
		goto aD
	}
	a6 = 27749744
aE:
	ab = e + 16
	ac = a6
	goto ap
aD:
	a6 = 27749632
	goto aE
aq:
	m.StepsLeft = b - 1
	c3 = Fn9367(m, ab, ac, d)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c4 = m.G1
	if c4 == a7 {
		ay = d
		az = e
		aA = ab
		aB = ac
		aC = a7
		goto c
	}
	a8 = c3
	goto ar
as:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = c6 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	ba = a9
	goto at
av:
	bi = e
	goto i
ax:
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = c9
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25356703, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		ay = ax
		az = bf
		aA = bg
		aB = bh
		aC = 2
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto F
G:
	m.StepsLeft = b - 1
	dp = Fn5990(m, x, 979214, i)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		B = q
		C = r
		D = x
		E = i
		F = T
		G = s
		H = 2
		goto a
	}
	bk = dp
	goto H
I:
	bl = bk
	goto J
L:
	aD = 0
	dt = m.G1
	if dt == 2 {
		goto aF
	}
	n = q
	ah = r
	bm = aD
	aE = aD
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	aF = aD
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	ai = bm
aK:
	dL = m.G1
	bn = 0
	if base.B2i32(dL == bn)|base.B2i32(aF == bn) != 0 {
		goto aL
	}
	f = ai
aM:
	dO = m.G1
	if dO != 0 {
		goto aN
	}
	aG = base.B2i32(n <= 0)
aO:
	dP = m.G1
	if dP == 0 {
		goto aP
	}
aQ:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aF == 1) != 0 {
		goto aR
	}
aS:
	dS = m.G1
	if dS == 0 {
		goto aT
	}
d:
	dT = m.G1
	if dT == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		B = q
		C = r
		D = ae
		E = i
		F = af
		G = s
		H = 3
		goto a
	}
	aI = aH
	goto M
aF:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	dz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	n = dy
	ah = dB
	bm = dz
	aE = dA
	goto aG
k:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bs
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = br
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	aH = 0
	goto e
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aF = dI
	goto aI
aJ:
	dK = *(*int32)(unsafe.Add(a, _consts[46]))
	ai = dK
	goto aK
aL:
	m.StepsLeft = b - 1
	dM = Fn3964(m, ai, n)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bq = ai
		br = aE
		bs = 0
		goto k
	}
	f = dM
	goto aM
aN:
	aG = aE
	goto aO
aP:
	if aG != 0 {
		goto d
	}
	if ah == 0 {
		goto d
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3968(m, f, 0, n, ah, f)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dR = m.G1
	if dR == bo {
		bq = f
		br = aG
		bs = bo
		goto k
	}
	goto aS
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp&-4161537 | n<<15
	aH = f
	goto e
aU:
	aH = f
	goto e
N:
	aJ = r
	goto O
P:
	aK = 0
	d6 = m.G1
	if d6 == 2 {
		goto aV
	}
	t = J
	g = aI
	y = 3809
	ak = ae
	al = aJ
	aL = af
	bt = aK
	aM = aK
aW:
	ej = m.G1
	if ej == 2 {
		goto aX
	}
	am = aK
aY:
	eq = m.G1
	if eq == 0 {
		goto aZ
	}
	an = bt
a0:
	es = m.G1
	bv = 0
	if base.B2i32(es == bv)|base.B2i32(am == bv) != 0 {
		goto a1
	}
	A = an
a2:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto a3
	}
	by = base.B2i32(A == 0)
a4:
	if by != 0 {
		goto a5
	}
	bz = 1
a6:
	if bz != 0 {
		goto a7
	}
	aO = t
a8:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(am == 2) != 0 {
		goto a9
	}
	bC = aO
ba:
	eE = m.G1
	if eE == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eO = m.G1
	if eO == 1 {
		B = aI
		C = aJ
		D = ae
		E = i
		F = af
		G = s
		H = 4
		goto a
	}
	bD = aS
	goto Q
aV:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 32
	ea = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(j)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = eb
	g = ei
	y = ec
	ak = ed
	al = ee
	aL = ef
	bt = eg
	aM = eh
	goto aW
g:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aR
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aM
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	aS = 0
	goto f
aX:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	am = ep
	goto aY
aZ:
	if g == 0 {
		goto l
	}
	if g&3 != 0 {
		goto l
	}
	z = g + 4
b:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	an = er
	goto a0
l:
	switch g {
	case 0:
		z = 28506244
		goto b
	default:
	case 2:
		goto bc
	case 6:
		goto bd
	}
	if g&1 != 0 {
		goto be
	}
	bu = 28507740
bf:
	z = bu
	goto b
bd:
	z = 28506240
	goto b
bc:
	z = 28506236
	goto b
be:
	bu = 28506172
	goto bf
a1:
	bw = 0
	bx = 1
	m.StepsLeft = b - 1
	et = Fn10848(m, an, y, bw, bx)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bx {
		aP = t
		aQ = an
		aR = bw
		goto g
	}
	A = et
	goto a2
a3:
	by = aM
	goto a4
a5:
	bz = ev
	goto a6
a7:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(am == 1) != 0 {
		goto bg
	}
	aN = t
bh:
	eA = m.G1
	if eA == 0 {
		goto bi
	}
	aO = aN
	goto a8
bg:
	m.StepsLeft = b - 1
	ey = Fn10858(m, t, g, y, ak, al, A, aL)
	a = m.M
	b = m.StepsLeft
	bA = 1
	ez = m.G1
	if ez == bA {
		aP = t
		aQ = A
		aR = bA
		goto g
	}
	aN = ey
	goto bh
bi:
	aS = aN
	goto f
a9:
	bB = 1
	m.StepsLeft = b - 1
	eC = Fn10867(m, g, y, ak, al, bB)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bB {
		aP = aO
		aQ = A
		aR = 2
		goto g
	}
	bC = eC
	goto ba
bb:
	aS = bC
	goto f
R:
	m.G0 = c + 32
	m.StepsLeft = b
	return bE
}
func Fn11228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, i, e int32
	var c, F, G, t, l, am, an, ao, ap, aq, ar, as, n, at, H, au int32
	var u, k, av, I, aw, ax, J, o, f, ay, K, az, aA, L, N, aB int32
	var p, q, r, aC, aD, O, aE, v, aF, s, P, g, Q, aG, R, S int32
	var T, U, aH, aI, V, aJ, W, X, w, x, Y, y, aK, aL, aM, Z int32
	var aN, z, A, B, C, D, E, aO, aP, aQ, aR, aS, aT, h, aU, aV int32
	var aW int32
	j = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	i = l0
	e = l1
	c = l2
	F = j
	G = j
	t = j
	l = j
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	n = j
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	u = F
	k = G
h:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(n == I) != 0 {
		goto i
	}
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	o = u
	f = t
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	p = o
	q = k
	r = f
n:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	v = i
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	s = v
	P = p
	g = q
	Q = r
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	w = P
	x = g
	Y = Q
	y = l
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	Z = s
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = af
	e = al
	c = ag
	F = ah
	G = ai
	t = aj
	l = ak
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
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 28
	m.StepsLeft = b
	return 0
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	n = as
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	u = H
	k = au
	goto h
i:
	m.StepsLeft = b - 1
	Fn11212(m, e, c, k, -3)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		z = i
		A = u
		B = k
		C = t
		D = l
		E = 0
		goto b
	}
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(c+24)))
	o = base.B2i32(J == 0)
	f = J
	goto l
m:
	if o != 0 {
		s = i
		P = o
		g = k
		Q = f
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K&8192 != 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = az
	N = aA
y:
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	p = aB - 8
	q = L
	r = N
	goto n
x:
	L = f + 12
	N = int32(uint32(K)>>15) & 127
	goto y
o:
	m.StepsLeft = b - 1
	aD = Fn11289(m, i, e, c, r, q, p)
	a = m.M
	b = m.StepsLeft
	O = 1
	aE = m.G1
	if aE == O {
		z = i
		A = p
		B = q
		C = r
		D = l
		E = O
		goto b
	}
	v = aD
	goto p
q:
	m.StepsLeft = b
	return v
s:
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = g & 1
	if S == 0 {
		goto z
	}
	if g&16 != 0 {
		goto a
	}
	U = int32(uint32(g) >> 4)
A:
	if U&96 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aH != 0 {
		goto a
	}
	if S == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = 5089
a:
	V = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(e+V)))
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = aJ - W<<2
	w = W
	x = X
	Y = R
	y = X - V
	goto t
z:
	T = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if T&1 == 0 {
		U = T
		goto A
	}
	goto a
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	if aI&32 != 0 {
		goto a
	}
	goto C
u:
	m.StepsLeft = b - 1
	aL = Fn11289(m, s, e, c, w, x, y)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		z = s
		A = w
		B = x
		C = Y
		D = y
		E = 2
		goto b
	}
	Z = aL
	goto v
w:
	m.StepsLeft = b
	return Z
}
func Fn11673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, c, g, s int32
	var A, B, k, ar, as, at, au, av, aw, ax, t, ay, C, l, d, az int32
	var D, n, u, aA, aB, E, v, aC, F, G, e, H, o, aD, aE, w int32
	var I, J, p, aF, K, aG, aH, L, aI, aJ, N, q, O, aK, h, r int32
	var x, aL, y, P, Q, R, S, T, U, aM, V, aN, aO, aP, aQ, aR int32
	var aS, aT, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, z, a3, Y int32
	var Z, a4, a5, a6, a7, a8, a9, ba, bb, aa, bc, bd, be, bf, bg, ab int32
	var bh, bi, ac, ad, ae, af, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = a4
	j = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	g = l1
	s = l2
	A = j
	B = j
	k = j
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	t = j
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	l = A
	d = B
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	n = l
	u = j
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	e = n
	H = u
	o = k
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
o:
	aF = m.G1
	K = 0
	if base.B2i32(aF == K)|base.B2i32(t == K) != 0 {
		goto p
	}
	L = e
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	N = d
s:
	q = L
	O = N
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
v:
	h = q
	r = O
	x = o
a:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	S = h
	T = r
	U = x
x:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = al
	g = aq
	s = am
	A = an
	B = ao
	k = ap
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = af
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = b
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = ax
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	l = base.B2i32(C == -1)
	d = C
	goto i
j:
	if l != 0 {
		S = l
		T = d
		U = k
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D
	u = base.B2i32(D == 0)
	goto k
l:
	if u == 0 {
		goto B
	}
	E = c + 4
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != aC {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	H = base.B2i32(G == 0)
	o = F
	goto m
B:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	h = n
	r = d
	x = k
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(E))) = v + 32
	h = v
	r = d
	x = k
	goto a
n:
	if H != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = aE - w
	J = e + w
	p = (-12 - J) & 31
	if uint32(I) < uint32(p) {
		goto c
	}
	if !(uint32(I-p) < 1024) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = p + w + 1024
		q = p + (J + 12)
		O = d
		goto t
	}
c:
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn11565(m, o, 1024, 32)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = e
		ad = d
		ae = o
		af = 0
		goto b
	}
	L = aG
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aJ
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q + 1024
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q + 32
	goto v
w:
	y = 4
	*(*int32)(unsafe.Add(a, uint32(h+y))) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	P = g + y
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 8
	if Q != 0 {
		goto D
	}
	R = 0
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	m.StepsLeft = b
	return
D:
	R = (Q - y) & -32
	goto E
y:
	V = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	W = V
G:
	aU = m.G1
	if aU == 2 {
		goto H
	}
	X = V
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	z = W
K:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
O:
	ab = 1
	bh = m.G1
	if bh == ab {
		ac = S
		ad = T
		ae = U
		af = ab
		goto b
	}
	goto z
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto G
P:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + aa
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + aa
	goto O
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto I
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[73]))
	z = a2
	goto K
L:
	Z = 1
	m.StepsLeft = b - 1
	a4 = Fn12637(m, 25393209, 33, Z, z)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto P
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, U, V, W, X, Y, r, Z, aa, ab, c, n, H, ac, ad, ae int32
	var af, ag, ah, ai, d, aj, ak, h, s, I, o, J, K, al, L, t int32
	var C, u, v, am, w, D, N, an, ao, ap, p, O, aq, P, x, E int32
	var y, z, ar, A, F, Q, as, at, i, q, au, R, av, aw, S, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, e, f, aT, aU, aV, aW, aX, aY, B, aZ int32
	var a0, a1 int32
	var a2, T, a3, j, a4, l, g int64
	_, _ = am, ar
	G = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	c = l0
	n = l2
	H = G
	T = 0
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	d = G
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	i = n
	q = H
	j = T
g:
	au = m.G1
	R = 0
	if base.B2i32(au == R)|base.B2i32(d == R) != 0 {
		goto h
	}
i:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto j
	}
k:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 2) != 0 {
		goto l
	}
m:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 3) != 0 {
		goto n
	}
o:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 4) != 0 {
		goto p
	}
q:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 5) != 0 {
		goto r
	}
s:
	aG = m.G1
	if aG == 0 {
		goto t
	}
	k = i
	l = j
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 6) != 0 {
		goto v
	}
w:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 7) != 0 {
		goto x
	}
y:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 8) != 0 {
		goto z
	}
A:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 9) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 10) != 0 {
		goto D
	}
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
b:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(r)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = Z
	n = ab
	H = aa
	T = a2
	goto c
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = f
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = g
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = ai
	goto e
f:
	ak = m.G0
	h = ak - 16
	m.G0 = h
	s = h + 8
	I = l1 + 380
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	J = l1 + 452
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+388)))
	t = 0
	C = al - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(uint32(C-t)>>1) + t
	v = *(*int32)(unsafe.Add(a, uint32(L+u<<2)))
	if o == v {
		goto I
	}
	am = base.B2i32(uint32(v) < uint32(o))
	if uint32(v) < uint32(o) {
		goto J
	}
	w = t
K:
	if uint32(v) < uint32(o) {
		goto L
	}
	D = u - 1
M:
	if uint32(w) <= uint32(D) {
		t = w
		C = D
		goto H
	}
	N = w - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = N + K
	an = *(*int32)(unsafe.Add(a, uint32(L+N<<2)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o - an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(n+4)))
	p = ao + ap
	O = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+388)))
	x = 0
	E = aq - 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(E-x)>>1) + x
	z = *(*int32)(unsafe.Add(a, uint32(P+y<<2)))
	if p == z {
		goto P
	}
	ar = base.B2i32(uint32(z) < uint32(p))
	if uint32(z) < uint32(p) {
		goto Q
	}
	A = x
R:
	if uint32(z) < uint32(p) {
		goto S
	}
	F = y - 1
T:
	if uint32(A) <= uint32(F) {
		x = A
		E = F
		goto O
	}
	Q = A - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + O
	as = *(*int32)(unsafe.Add(a, uint32(P+Q<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p - as
U:
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = at
	q = h
	j = a3
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = K + u
	goto N
J:
	w = u + 1
	goto K
L:
	D = C
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = O + y
	goto U
Q:
	A = y + 1
	goto R
S:
	F = E
	goto T
h:
	m.StepsLeft = b - 1
	Fn11585(m, c, 40)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		e = i
		g = j
		f = 0
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn11583(m, c, i, 0)
	a = m.M
	b = m.StepsLeft
	S = 1
	ax = m.G1
	if ax == S {
		e = i
		g = j
		f = S
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn11585(m, c, 44)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		e = i
		g = j
		f = 2
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn11576(m, c, j)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		e = i
		g = j
		f = 3
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn11585(m, c, 41)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		e = i
		g = j
		f = 4
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn11585(m, c, 45)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = i
		g = j
		f = 5
		goto a
	}
	goto s
t:
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	k = aH
	l = a4
	goto u
v:
	m.StepsLeft = b - 1
	Fn11585(m, c, 40)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		e = k
		g = l
		f = 6
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn11583(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		e = k
		g = l
		f = 7
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn11585(m, c, 44)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		e = k
		g = l
		f = 8
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn11576(m, c, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		e = k
		g = l
		f = 9
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn11585(m, c, 41)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		e = k
		g = l
		f = 10
		goto a
	}
	goto E
F:
	m.G0 = q + 16
	goto G
}
func Fn11979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, aJ, aK, aL, aM, j, aN, aO, aP, aQ, aR, aS, aT, E, l int32
	var v, w, I, x, J, aU, aV, aW, aX, aY, aZ, a0, F, a1, K, p int32
	var y, a2, L, z, q, a3, A, N, O, P, r, Q, a4, R, a5, S int32
	var T, G, U, V, a6, W, X, s, t, g, a7, a8, h, a9, Y, ba int32
	var Z, aa, bb, bc, ab, ac, u, B, bd, ad, be, bf, c, ae, bg, i int32
	var bh, af, C, bi, bj, bk, ag, f, d, e, bl, D, ah, ai, aj, ak int32
	var al, am, an, ao, bm, ap, aq, ar, as, at, au, bn, av, bo, bp, bq int32
	var br, bs, bt, bu, aw, bv, bw, bx, by, bz, bA, bB, ax, bC, bD, n int32
	var H, bE, ay, bF, bG, bH, bI, bJ, bK, bL, bM, az, bN, bO, bP, bQ int32
	var bR, aA, bS, bT, aB, aC, aD, aE, aF, aG, aH, bU, bV, bW, bX, bY int32
	var bZ, k, b0, b1, b2 int32
	_ = bF
	o = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	E = l0
	l = l1
	v = l2
	w = o
	I = o
	x = o
	J = o
d:
	aU = m.G1
	if aU == 2 {
		goto e
	}
	F = o
f:
	a1 = m.G1
	if a1 == 0 {
		goto g
	}
	p = I
	y = J
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	z = v
	q = y
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	A = w
	N = p
l:
	O = l
	P = z
	r = N
	Q = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	S = O
	T = P
o:
	G = S
	U = T
	V = Q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	s = G
	t = U
	g = V
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	u = s
	B = t
t:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(F == ad) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
		f = u
		d = B
		e = g
		goto a
	}
	c = u
	ae = B
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	f = c
	d = ae
	e = g
a:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	ai = f
	aj = r
z:
	ak = ai
	al = d
	am = A
	an = aj
	ao = e
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	ap = ak
	aq = al
	ar = am
	as = an
	at = ao
	au = q
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(F == 1) != 0 {
		goto D
	}
E:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	m.StepsLeft = b
	return
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	E = aN
	l = aO
	v = aP
	w = aT
	I = aQ
	x = aR
	J = aS
	goto d
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aH
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aD
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = a0
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(l+16)))
	p = K
	y = base.B2i32(K == 0)
	goto h
i:
	if y != 0 {
		ap = l
		aq = v
		ar = w
		as = p
		at = x
		au = y
		goto C
	}
	L = p - v
	z = base.B2i32(L == 0)
	q = L
	goto j
k:
	if z != 0 {
		ak = l
		al = z
		am = w
		an = p
		ao = x
		goto A
	}
	A = l + 20
	N = 0
	goto l
n:
	R = r << 2
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	S = R + a5
	T = R
	goto o
q:
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	s = W
	t = X
	g = base.B2i32(X == 11)
	goto r
s:
	if g != 0 {
		c = s
		ae = t
		goto w
	}
	a8 = base.B2i32(t != 117)
	if t != 117 {
		goto G
	}
	h = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a9 = base.B2i32(h == 0)
	if h == 0 {
		f = h
		d = a9
		e = g
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ba = base.B2i32(Y != 141)
	if Y != 141 {
		f = h
		d = ba
		e = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aa = base.B2i32(Z != 1)
	if Z != 1 {
		f = h
		d = aa
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = aa
	ac = bc
H:
	u = ac
	B = ab
	goto t
G:
	ab = a8
	ac = s
	goto H
u:
	m.StepsLeft = b - 1
	Fn11938(m, E, u)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aB = u
		aC = B
		aD = A
		aE = r
		aF = g
		aG = q
		aH = 0
		goto b
	}
	goto v
x:
	i = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bh = base.B2i32(i == 0)
	if i == 0 {
		f = c
		d = i
		e = bh
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if af != 0 {
		f = c
		d = i
		e = af
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if C != 0 {
		f = c
		d = i
		e = C
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bi != 0 {
		f = c
		d = i
		e = C
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+20)))
	bk = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ag = bk << 2
	G = bj + ag - 4
	U = ag
	V = C
	goto p
y:
	D = r + 1
	ah = base.B2i32(q != D)
	if q != D {
		O = ah
		P = d
		r = D
		Q = e
		goto m
	}
	ai = ah
	aj = D
	goto z
B:
	m.StepsLeft = b
	return
D:
	av = 0
	bo = m.G1
	if bo == 2 {
		goto I
	}
	aw = av
J:
	bv = m.G1
	if bv == 2 {
		goto K
	}
	ax = av
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	H = aw
N:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(ax == ay) != 0 {
		goto O
	}
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
R:
	aA = 1
	bS = m.G1
	if bS == aA {
		aB = ap
		aC = aq
		aD = ar
		aE = as
		aF = at
		aG = au
		aH = aA
		goto b
	}
	goto E
I:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aw = bu
	goto J
S:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + az
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + az
	goto R
K:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ax = bB
	goto L
M:
	bD = m.G0
	n = bD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1486
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25244596
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(n))) = 25342065
	H = n
	goto N
O:
	m.StepsLeft = b - 1
	bF = Fn12631(m, 28475104, 25402088, H)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto S
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12003(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, f int32
	var n, aa, ab, C, D, E, F, aM, aN, aO, aP, aQ, aR, aS, q, aT int32
	var aU, ac, aV, b, r, aW, ad, aX, ae, af, aY, aZ, a0, a1, a2, a3 int32
	var a4, ag, a5, a6, a7, a8, a9, ba, bb, ah, bc, bd, o, G, be, ai int32
	var bf, bg, bh, bi, bj, bk, bl, bm, aj, bn, bo, bp, bq, br, bs, bt int32
	var bu, ak, bv, al, am, bw, an, ao, bx, by, s, t, u, v, w, x int32
	var bz, H, bA, bB, bC, bD, bE, j, bF, bG, bH, bI, bJ, bK, bL, y int32
	var I, J, K, z, A, ap, bM, bN, bO, bP, bQ, bR, bS, aq, bT, ar int32
	var k, as, bU, bV, L, at, au, B, bW, av, bX, bY, aw, d, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, l, b7, b8, b9, ax, ay, ca, p, cb, cc int32
	var cd, ce, N, O, P, Q, R, cf, cg, ch, S, T, U, V, W, X int32
	var Y, Z, ci, cj, ck, cl, cm, cn, g, co, cp, cq int32
	var h, cr, cs, ct, cu, cv, cw int64
	_ = bf
	i = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	f = l0
	n = l1
	aa = i
	ab = i
	C = i
	D = i
	E = i
	F = i
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	q = i
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	b = aa
	r = ab
i:
	aW = m.G1
	if r != 0 {
		goto j
	}
	ad = 1
k:
	if ad != 0 {
		goto l
	}
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	s = n
	t = r
	u = C
	v = D
	w = E
	x = F
o:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	p = s
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	N = f
	O = t
	P = u
	Q = v
	R = w
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aE
	n = aL
	aa = aF
	ab = aG
	C = aH
	D = aI
	E = aJ
	F = aK
	goto e
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = Z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Y
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = c
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	q = aS
	goto g
h:
	aU = m.G0
	ac = aU - 80
	m.G0 = ac
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	b = ac
	r = base.B2i32(aV == 61)
	goto i
j:
	ad = aW
	goto k
l:
	aX = m.G1
	ae = 0
	if base.B2i32(aX == ae)|base.B2i32(q == ae) != 0 {
		goto w
	}
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	goto m
w:
	af = 0
	aY = m.G1
	if aY == 2 {
		goto z
	}
	ag = af
A:
	a5 = m.G1
	if a5 == 2 {
		goto B
	}
	ah = af
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
	G = ag
E:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(ah == ai) != 0 {
		goto F
	}
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
I:
	bs = m.G1
	if bs == 1 {
		S = f
		T = n
		U = r
		V = C
		W = D
		X = E
		Y = F
		Z = 0
		goto a
	}
	goto x
z:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ag = a4
	goto A
J:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + aj
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + aj
	goto I
B:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ah = bb
	goto C
D:
	bd = m.G0
	o = bd - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 4249
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25258984
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(o))) = 25316733
	G = o
	goto E
F:
	m.StepsLeft = c - 1
	bf = Fn12631(m, 28475104, 25402088, G)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ak = f + 28
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bv + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = n + 8
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	an = n + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw - ao
	bx = *(*int32)(unsafe.Add(a, uint32(f+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao - bx
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	cr = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	s = by
	t = al
	u = b + 32
	v = am
	w = an
	x = b + 16
	goto o
p:
	H = 0
	bA = m.G1
	if bA == 2 {
		goto K
	}
	y = s
	I = t
	J = 10
	K = u
	z = x
	A = b
	ap = H
L:
	bM = m.G1
	if bM == 2 {
		goto M
	}
	aq = H
N:
	bT = m.G1
	if bT == 0 {
		goto O
	}
	k = ap
	as = H
P:
	bU = m.G1
	if bU == 0 {
		goto Q
	}
R:
	bW = m.G1
	av = 0
	if base.B2i32(bW == av)|base.B2i32(aq == av) != 0 {
		goto S
	}
	aw = k
T:
	d = aw
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = 1
	ca = m.G1
	if ca == ay {
		S = f
		T = s
		U = t
		V = u
		W = v
		X = w
		Y = x
		Z = ay
		goto a
	}
	p = ax
	goto q
K:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 28
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = bF
	I = bL
	J = bG
	K = bH
	z = bI
	A = bJ
	ap = bK
	goto L
W:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = k
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	ax = 0
	goto b
M:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aq = bS
	goto N
O:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	k = ar
	as = base.B2i32(ar == 0)
	goto P
Q:
	if as != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	L = *(*int32)(unsafe.Add(a, uint32(k+8)))
	at = bV - L
	au = k + L
	B = (-12 - au) & 3
	if uint32(at) < uint32(B) {
		goto c
	}
	if !(uint32(at-B) < 48) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = B + L + 48
		d = B + (au + 12)
		goto U
	}
c:
	goto R
S:
	m.StepsLeft = c - 1
	bX = Fn11565(m, y, 48, 4)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto W
	}
	aw = bX
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(J)
	b0 = 124
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(b0)
	cs = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cw
	ax = d
	goto b
r:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	N = ce
	O = p + 16
	P = p + 32
	Q = cd - 1
	R = cc
	goto s
t:
	m.StepsLeft = c - 1
	Fn11910(m, N, O, P, R, Q)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		S = N
		T = p
		U = O
		V = P
		W = Q
		X = R
		Y = x
		Z = 2
		goto a
	}
	goto u
v:
	m.G0 = b + 80
	m.StepsLeft = c
	return p
}
