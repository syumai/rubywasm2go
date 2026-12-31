package p128

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p118"
	"math"
	"unsafe"
)

func Fn208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var d, i, G, g, ai, l, n, o, p, aP, aQ, aR, aS, aT, aU, aV int32
	var t, aW, aX, H, b, I, aY, aZ, aj, ak, al, q, u, v, r, a0 int32
	var J, am, a1, an, a2, a3, a4, ao, a5, w, ap, K, L, N, aq, ar int32
	var a6, as, x, y, O, P, Q, a7, R, a8, a9, ba, bb, bc, j, bd int32
	var be, bf, bg, bh, bi, S, T, U, z, at, au, bj, bk, bl, bm, bn int32
	var bo, bp, av, bq, br, V, aw, W, X, bs, ax, bt, bu, ay, bv, bw int32
	var bx, by, bz, bA, bB, k, bC, bD, bE, az, aA, bF, Y, bG, s, A int32
	var B, C, D, E, F, bH, bI, bJ, Z, aa, ab, ac, ad, ae, af, ag int32
	var bK, bL, bM, bN, bO, bP, f, bQ, bR, bS int32
	var ah int64
	h = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	d = l0
	i = l1
	G = l2
	g = l3
	ai = h
	l = h
	n = h
	o = h
	p = h
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	t = h
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	b = ai
	I = h
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	al = I
	q = l
	u = n
	v = o
	r = p
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
m:
	a1 = m.G1
	an = 0
	if base.B2i32(a1 == an)|base.B2i32(t == an) != 0 {
		goto n
	}
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	x = d
	y = i
	O = g
	P = u
	Q = v
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
	Y = x
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	s = Y
	A = y
	B = O
	C = q
	D = P
	E = Q
	F = r
a:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(t == 2) != 0 {
		goto w
	}
x:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d = aG
	i = aH
	G = aI
	g = aJ
	ai = aK
	l = aO
	n = aL
	o = aM
	p = aN
	goto e
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ag
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ac
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 36
	m.StepsLeft = c
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	t = aV
	goto g
h:
	aX = m.G0
	H = aX - 592
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+588)) = d
	b = H
	I = base.B2i32(d == 0)
	goto i
j:
	if I != 0 {
		s = d
		A = i
		B = g
		C = l
		D = n
		E = o
		F = p
		goto a
	}
	if d&3 != 0 {
		s = d
		A = i
		B = g
		C = l
		D = n
		E = o
		F = p
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ&31 != 12 {
		s = d
		A = i
		B = g
		C = l
		D = n
		E = o
		F = p
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = aj & -2
	al = ak
	q = ak
	u = aj
	v = b + 60
	r = b + 52
	goto k
l:
	J = al
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if J == 25589584 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if am != 0 {
		J = am
		goto z
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn5123(m, q, 25589584)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		Z = d
		aa = i
		ab = g
		ac = q
		ad = u
		ae = v
		af = r
		ag = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ao = d + 20
	if u&1 == 0 {
		goto A
	}
	w = ao
B:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ap = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if g&-3 == 0 {
		goto C
	}
	K = g
	L = 16383
	N = v
D:
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	if ap != 0 {
		goto E
	}
	aq = L
F:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	as = b + 12
	x = as
	y = as
	O = K
	P = L
	Q = N
	goto s
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	w = a5
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b - -64
	K = 512
	L = 1024
	N = r
	goto D
E:
	aq = ap
	goto F
t:
	R = 0
	a8 = m.G1
	if a8 == 2 {
		goto G
	}
	S = 196
	T = x
	U = 197
	z = y
	at = R
	au = R
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	av = R
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	W = at
	X = au
L:
	bs = m.G1
	ax = 0
	if base.B2i32(bs == ax)|base.B2i32(av == ax) != 0 {
		goto M
	}
	ay = z
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	bF = m.G1
	if bF == aA {
		Z = x
		aa = y
		ab = O
		ac = q
		ad = P
		ae = Q
		af = r
		ag = aA
		goto b
	}
	Y = az
	goto u
G:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	S = bd
	T = be
	U = bf
	z = bg
	at = bi
	au = bh
	goto H
P:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	az = 0
	goto c
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = bp
	goto J
K:
	br = m.G0
	V = br - 16
	m.G0 = V
	m.StepsLeft = c - 1
	aw = Fn11158(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	W = aw
	X = V
	goto L
M:
	m.StepsLeft = c - 1
	bt = Fn5300(m, W, S, T, U, z)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto P
	}
	ay = bt
	goto N
O:
	m.G0 = X + 16
	az = ay
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 588
	m.G0 = b + 592
	m.StepsLeft = c
	return Y
w:
	m.StepsLeft = c - 1
	Fn5124(m, s, 25259136)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		Z = s
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		af = F
		ag = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bk = Fn6345(m, x)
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
	bq = Fn12481(m, c, 3, 0)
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
	bv = Fn12481(m, c, 4, h)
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
	bO = Fn5215(m, A)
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
	Fn5257(m, Q)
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
	b6 = Fn11098(m, x)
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
	U = 473
	V = x
	W = 721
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
	aD = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	Y = aD
	Z = X
	goto an
ao:
	m.StepsLeft = b - 1
	cw = Fn5300(m, Y, U, V, W, C)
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
	c1 = Fn10865(m, E, af, ag)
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
	Fn5257(m, ai)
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
	dx = Fn5215(m, F)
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
	Fn5257(m, al)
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
func Fn1102(m *base.Module, l0 int32, l1 int32) int32 {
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
	if E == 25647416 {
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
	Fn5123(m, y, 25647416)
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
	Fn12604(m, 25178673, 25299517, 674, 25255161)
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
	bG = Fn819(m, i, H)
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
	Fn5124(m, c, 25215418)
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
	Fn5113(m, 25281253, aA)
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
	b8 = Fn5127(m, D)
	a = m.M
	b = m.StepsLeft
	Y = b8
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5126(m, D, Y, W)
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
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	L = co
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, L, 25178304, 0)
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
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	af = cu
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5083(m, af, 25208998, h)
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
func Fn1482(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, i, v, S, w, x, h, y, r, s, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, t, z, ad, A, j, B, ae, C int64
	var d, D, k, E, l, F, e, G, c, af, ag, ah, ai, aj, ak, al int64
	var am, aw, an, ao, ap, u, H, n, I, aq, J, f, K, o, L, g int64
	var N, p, O, ar, P, ax, ay, Q, R, as, az, at, au, av int64
	q = l0 + 80
	V = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	z = X
	v = 0
	A = Z
	B = ab
	C = V
	D = W
	E = Y
	F = aa
	G = ac
	t = z
	i = v
	ad = A
	j = B
	ae = C
	d = D
	k = E
	l = F
	e = G
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		c = *(*int64)(unsafe.Add(a, uint32(l1+i)))
		af = 56
		ag = 65280
		ah = 40
		ai = 16711680
		aj = 24
		ak = 4278190080
		al = 8
		am = c<<(uint(af)%64) | c&ag<<(uint(ah)%64) | (c&ai<<(uint(aj)%64) | c&ak<<(uint(al)%64)) | (int64(uint64(c)>>(uint(al)%64))&ak | int64(uint64(c)>>(uint(aj)%64))&ai | (int64(uint64(c)>>(uint(ah)%64))&ag | int64(uint64(c)>>(uint(af)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0+i+80))) = am
		aw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
		an = aw + (ad + (base.I64_rotl(d, int64(50)) ^ base.I64_rotl(d, int64(46)) ^ base.I64_rotl(d, int64(23))) + (k ^ (k^t)&d) + am)
		ao = an + (base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (e&(j^l) ^ j&l))
		ap = ae + an
		S = i + 8
		if S != 128 {
			z = d
			v = S
			A = k
			B = e
			C = l
			D = ap
			E = t
			F = j
			G = ao
			t = z
			i = v
			ad = A
			j = B
			ae = C
			d = D
			k = E
			l = F
			e = G
			continue
		}
		break
		break
	}
	x = 25742768
	H = d
	y = 30
	I = e
	J = k
	K = ap
	L = t
	N = ao
	O = j
	P = l
	w = x
	u = H
	h = y
	n = I
	aq = J
	f = K
	o = L
	g = N
	p = O
	ar = P
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		r = 15
		s = 3
		T = q + (h-14)&r<<(uint(s)%32)
		ax = *(*int64)(unsafe.Add(a, uint32(T)))
		ay = *(*int64)(unsafe.Add(a, uint32(q+(h-5)&r<<(uint(s)%32))))
		Q = *(*int64)(unsafe.Add(a, uint32(q+(h-13)&r<<(uint(s)%32))))
		R = *(*int64)(unsafe.Add(a, uint32(q+h&r<<(uint(s)%32))))
		as = ax + (ay + (base.I64_rotl(Q, int64(63)) ^ base.I64_rotl(Q, int64(56)) ^ int64(uint64(Q)>>7)) + (base.I64_rotl(R, int64(45)) ^ base.I64_rotl(R, int64(3)) ^ int64(uint64(R)>>6)))
		*(*int64)(unsafe.Add(a, uint32(T))) = as
		az = *(*int64)(unsafe.Add(a, uint32(w)))
		at = az + (aq + (base.I64_rotl(f, int64(50)) ^ base.I64_rotl(f, int64(46)) ^ base.I64_rotl(f, int64(23))) + (o ^ (o^u)&f)) + as
		au = base.I64_rotl(g, int64(36)) ^ base.I64_rotl(g, int64(30)) ^ base.I64_rotl(g, int64(25)) + (g&(n^p) ^ n&p) + at
		av = at + ar
		U = h + 1
		if U != 94 {
			x = w + 8
			H = f
			y = U
			I = g
			J = o
			K = av
			L = u
			N = au
			O = n
			P = p
			w = x
			u = H
			h = y
			n = I
			aq = J
			f = K
			o = L
			g = N
			p = O
			ar = P
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = o + Z
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u + Y
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f + X
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av + W
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p + V
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + aa
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g + ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = au + ac
	m.StepsLeft = b
	return
}
func Fn1802(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = -4294967295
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
func Fn1854(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 27710008 {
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
	Fn5123(m, w, 27710008)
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
	bf = Fn7683(m, k, 5, 25251004, 3377)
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
	ao = Fn1787(m, f+20, an, bx)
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
	Fn5124(m, l, 25238563)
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
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	F = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn5083(m, F, 25169695, 0)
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
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	G = bH
	goto J
K:
	m.StepsLeft = b - 1
	Fn5083(m, G, 25191864, 0)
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
	Fn1916(m, V, W)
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
func Fn1970(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, am, an, ao, ap, aq, l, ar, as, at, au, b, L, N, O, av int32
	var aw, ax, ay, az, aA, aB, e, aC, aD, P, aE, C, aF, Q, aG, s int32
	var t, d, aH, aI, R, u, aJ, aK, aL, aM, aN, D, aO, aP, aQ, v int32
	var S, T, aR, aS, aT, aU, aV, aW, aX, U, aY, aZ, w, E, x, a0 int32
	var V, W, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, X, G, Y, y, H, bj, Z, bk, bl, aa, g int32
	var z, bm, ab, bn, bo, ac, bp, n, o, bq, br, bs, ad, bt, ae, af int32
	var bu, ag, p, I, bv, ah, bw, bx, ai, by, A, B, bz, bA, bB, aj int32
	var bC, bD, bE, h, i, j, bF, bG, bH, bI, bJ, bK, q, bL, bM, bN int32
	var bO, J, bP, bQ, ak, al, K, f, k int64
	_ = a1
	r = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	b = l0
	L = r
	N = r
	O = r
	J = 0
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	e = r
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	s = L
	t = N
	d = O
i:
	aH = m.G1
	if aH|t == 0 {
		goto j
	}
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(e == R) != 0 {
		goto k
	}
	K = J
l:
	be = m.G1
	if be == 0 {
		goto m
	}
n:
	f = K
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	y = s
	H = t
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	g = y
	z = H
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	n = g
	o = z
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
A:
	ae = n
	af = o
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	p = ae
	I = af
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	A = p
	B = I
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
b:
	bD = m.G1
	if bD == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int64)(unsafe.Add(a, uint32(l)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = ar
	L = au
	N = as
	O = at
	J = bO
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = k
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	m.StepsLeft = c
	return
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aB
	goto g
h:
	aD = m.G0
	P = aD - 16
	m.G0 = P
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 2 {
		goto L
	}
	C = 0
M:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == 2 {
		goto N
	}
	Q = C | 16
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = Q
	t = base.B2i32(aG&4 == 0)
	d = P
	goto i
L:
	C = 8
	goto M
N:
	Q = C
	goto O
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	f = bP
	goto o
k:
	u = 0
	aJ = m.G1
	if aJ == 2 {
		goto P
	}
	v = u
	S = u
	T = u
Q:
	aR = m.G1
	if aR == 2 {
		goto R
	}
	U = u
S:
	aY = m.G1
	if aY == 0 {
		goto T
	}
	E = S
	x = T
U:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(U == V) != 0 {
		goto V
	}
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bd = m.G1
	if bd == 1 {
		h = s
		i = t
		k = J
		j = 0
		goto a
	}
	K = al
	goto l
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	v = aO
	S = aQ
	T = aP
	goto Q
Y:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	al = 0
	goto c
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	U = aX
	goto S
T:
	aZ = m.G0
	w = aZ - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	E = w + 8
	x = w
	goto U
V:
	W = 0
	m.StepsLeft = c - 1
	a1 = Fn12514(m, W, 1000000000, E)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Y
	}
	goto W
X:
	bQ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ak = base.I64_div_u_s(bQ, int64(1000000000))
	if v != 0 {
		goto Z
	}
aa:
	m.G0 = x + 16
	al = ak
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(v))) = ak
	goto aa
m:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	goto n
p:
	*(*uint32)(unsafe.Add(a, uint32(d)+10)) = uint32(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(s)
	bg = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bg)
	bh = 35615
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bi)
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 9 {
		goto ab
	}
	G = 0
ac:
	if X == 1 {
		goto ad
	}
	Y = G
ae:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(Y)
	y = d + 6
	H = G
	goto q
ab:
	G = 2
	goto ac
ad:
	Y = 4
	goto ae
r:
	m.StepsLeft = c - 1
	Fn1929(m, b, y, 10)
	a = m.M
	c = m.StepsLeft
	Z = 1
	bk = m.G1
	if bk == Z {
		h = y
		i = H
		k = f
		j = Z
		goto a
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = aa
	z = base.B2i32(aa == 2)
	goto u
v:
	if z != 0 {
		ae = g
		af = z
		goto B
	}
	ab = g + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bn&32 != 0 {
		goto af
	}
	ac = ab
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = bp
	o = ac
	goto w
af:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo
	goto ag
x:
	m.StepsLeft = c - 1
	Fn1929(m, b, o, n)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		h = n
		i = o
		k = f
		j = 2
		goto a
	}
	goto y
z:
	ad = 1
	m.StepsLeft = c - 1
	Fn1929(m, b, 27710160, ad)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == ad {
		h = n
		i = o
		k = f
		j = 3
		goto a
	}
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = ag
	I = base.B2i32(ag == 2)
	goto D
E:
	if I != 0 {
		goto b
	}
	ah = p + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bw&32 != 0 {
		goto ah
	}
	ai = ah
ai:
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = by
	B = ai
	goto F
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bx
	goto ai
G:
	m.StepsLeft = c - 1
	Fn1929(m, b, B, A)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = A
		i = B
		k = f
		j = 4
		goto a
	}
	goto H
I:
	aj = 1
	m.StepsLeft = c - 1
	Fn1929(m, b, 27710160, aj)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == aj {
		h = A
		i = B
		k = f
		j = 5
		goto a
	}
	goto b
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bE | 256
	m.G0 = d + 16
	goto K
}
func Fn1996(m *base.Module, l0 int32) int32 {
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
	cB = Fn5802(m, ao)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bd = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bd
	G = bd
	goto U
V:
	m.StepsLeft = b - 1
	cF = Fn5648(m, G, F, 5, t)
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
	bh = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bh
	H = bh
	goto aa
ab:
	m.StepsLeft = b - 1
	cK = Fn5648(m, H, F, 8197, 24)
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
	cO = Fn5850(m, I, j, I, I)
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
	ds = Fn9657(m, f, L, P)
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
	dz = Fn9656(m, f, S, T)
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
	Fn9636(m, U, f)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	d8 = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aJ = d7
	aK = d8
	goto aL
aM:
	m.StepsLeft = b - 1
	ea = Fn9538(m, aJ, W, aI, aK)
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
	eI = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	eJ = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aP = eI
	aQ = eJ
	goto aW
aX:
	m.StepsLeft = b - 1
	eL = Fn9538(m, aP, ab, aO, aQ)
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
func Fn2041(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aa, ab, ac, ad, ae, g, af, ag, ah, ai, b, d, z, v, aj int32
	var ak, al, am, an, ao, ap, e, aq, h, ar, A, as, i, j, at, B int32
	var au, C, D, w, av, aw, ax, E, k, ay, az, F, f, aA, l, aB int32
	var aC, G, aD, H, n, I, J, aE, x, aF, aG, aH, K, o, aI, L int32
	var aJ, aK, aL, N, aM, O, P, Q, aN, aO, aP, p, aQ, R, aR, S int32
	var aS, aT, T, aU, aV, U, aW, aX, y, aY, aZ, a0, a1, V, W, a2 int32
	var X, a3, a4, Y, a5, a6, Z, a7, q, r, s, a8, a9, ba, bb, bc int32
	var bd, t, be, bf, bg int32
	u = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	b = l0
	d = l1
	z = u
	v = u
c:
	aj = m.G1
	if aj == 2 {
		goto d
	}
	e = u
e:
	aq = m.G1
	if aq != 0 {
		goto f
	}
	h = base.B2i32(31 < uint32(d))
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	i = h
	j = v
i:
	at = m.G1
	B = 0
	if j&base.B2i32(at == B) == B {
		goto j
	}
	k = i
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	F = k
	f = j
m:
	aA = m.G1
	if aA != 0 {
		goto n
	}
	l = base.B2i32(255 < uint32(d))
o:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto p
	}
	if l != 0 {
		N = l
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if G != 0 {
		Q = G
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = H
	I = base.B2i32(1 < uint32(aD-H))
s:
	if I != 0 {
		goto t
	}
	J = 1
u:
	if J != 0 {
		goto v
	}
	o = n
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	N = o
q:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	P = N
z:
	Q = P
r:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	p = Q
B:
	aQ = m.G1
	if p != 0 {
		goto C
	}
	R = 1
D:
	if R != 0 {
		goto E
	}
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	y = p
H:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = base.B2i32(4 < uint32(a0-a1))
J:
	if V != 0 {
		goto K
	}
	W = 1
L:
	if W != 0 {
		goto M
	}
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = af
	d = ag
	z = ah
	v = ai
	goto c
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = c
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto e
f:
	h = z
	goto g
h:
	if h != 0 {
		F = h
		f = v
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = A
	j = base.B2i32(A != as)
	goto i
j:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(e == C) != 0 {
		goto Q
	}
R:
	aw = m.G1
	if aw != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = ax
T:
	k = E
	goto k
Q:
	D = 0
	w = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, D, w, w)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == w {
		q = i
		r = j
		s = D
		goto a
	}
	goto R
S:
	E = i
	goto T
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
	az = d | 160
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(az)
	m.StepsLeft = c
	return
n:
	l = F
	goto o
p:
	n = l
	I = f
	goto s
t:
	J = aB
	goto u
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	aG = m.G1
	if aG != 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = aH
X:
	o = K
	goto w
U:
	x = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, 0, 2, x)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == x {
		q = n
		r = f
		s = x
		goto a
	}
	goto V
W:
	K = n
	goto X
x:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + L
	aJ = 217
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL + L
	m.StepsLeft = c
	return
y:
	O = base.B2i32(65535 < uint32(d))
	if 65535 < uint32(d) {
		y = O
		goto H
	}
	P = O
	goto z
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = base.B2i32(2 < uint32(aO-aP))
	goto B
C:
	R = aQ
	goto D
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
Z:
	goto F
Y:
	S = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, 0, 3, S)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == S {
		q = p
		r = f
		s = 2
		goto a
	}
	goto Z
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 1
	aU = 218
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = 8
	aW = (d<<(uint(U)%32) | int32(uint32(d)>>(uint(U)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 2
	m.StepsLeft = c
	return
I:
	V = y
	goto J
K:
	W = aY
	goto L
M:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
ab:
	goto N
aa:
	X = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, 0, 5, X)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == X {
		q = y
		r = f
		s = 3
		goto a
	}
	goto ab
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 1
	a5 = 219
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = 16711935
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.I32_rotr(d, int32(24))&Z | base.I32_rotr(d&Z, int32(8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 4
	goto P
}
func Fn2086(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aa, ab, ac, ad, ae, g, af, ag, ah, ai, b, d, z, v, aj int32
	var ak, al, am, an, ao, ap, e, aq, h, ar, A, as, i, j, at, B int32
	var au, C, D, w, av, aw, ax, E, k, ay, az, F, f, aA, l, aB int32
	var aC, G, aD, H, n, I, J, aE, x, aF, aG, aH, K, o, aI, L int32
	var aJ, aK, aL, N, aM, O, P, Q, aN, aO, aP, p, aQ, R, aR, S int32
	var aS, aT, T, aU, aV, U, aW, aX, y, aY, aZ, a0, a1, V, W, a2 int32
	var X, a3, a4, Y, a5, a6, Z, a7, q, r, s, a8, a9, ba, bb, bc int32
	var bd, t, be, bf, bg int32
	u = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	b = l0
	d = l1
	z = u
	v = u
c:
	aj = m.G1
	if aj == 2 {
		goto d
	}
	e = u
e:
	aq = m.G1
	if aq != 0 {
		goto f
	}
	h = base.B2i32(31 < uint32(d))
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	i = h
	j = v
i:
	at = m.G1
	B = 0
	if j&base.B2i32(at == B) == B {
		goto j
	}
	k = i
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	F = k
	f = j
m:
	aA = m.G1
	if aA != 0 {
		goto n
	}
	l = base.B2i32(255 < uint32(d))
o:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto p
	}
	if l != 0 {
		N = l
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if G != 0 {
		Q = G
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = H
	I = base.B2i32(1 < uint32(aD-H))
s:
	if I != 0 {
		goto t
	}
	J = 1
u:
	if J != 0 {
		goto v
	}
	o = n
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	N = o
q:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	P = N
z:
	Q = P
r:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	p = Q
B:
	aQ = m.G1
	if p != 0 {
		goto C
	}
	R = 1
D:
	if R != 0 {
		goto E
	}
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	y = p
H:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = base.B2i32(4 < uint32(a0-a1))
J:
	if V != 0 {
		goto K
	}
	W = 1
L:
	if W != 0 {
		goto M
	}
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = af
	d = ag
	z = ah
	v = ai
	goto c
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = c
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto e
f:
	h = z
	goto g
h:
	if h != 0 {
		F = h
		f = v
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = A
	j = base.B2i32(A != as)
	goto i
j:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(e == C) != 0 {
		goto Q
	}
R:
	aw = m.G1
	if aw != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = ax
T:
	k = E
	goto k
Q:
	D = 0
	w = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, D, w, w)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == w {
		q = i
		r = j
		s = D
		goto a
	}
	goto R
S:
	E = i
	goto T
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
	az = d | 160
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(az)
	m.StepsLeft = c
	return
n:
	l = F
	goto o
p:
	n = l
	I = f
	goto s
t:
	J = aB
	goto u
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	aG = m.G1
	if aG != 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = aH
X:
	o = K
	goto w
U:
	x = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, 0, 2, x)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == x {
		q = n
		r = f
		s = x
		goto a
	}
	goto V
W:
	K = n
	goto X
x:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + L
	aJ = 217
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL + L
	m.StepsLeft = c
	return
y:
	O = base.B2i32(65535 < uint32(d))
	if 65535 < uint32(d) {
		y = O
		goto H
	}
	P = O
	goto z
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = base.B2i32(2 < uint32(aO-aP))
	goto B
C:
	R = aQ
	goto D
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
Z:
	goto F
Y:
	S = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, 0, 3, S)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == S {
		q = p
		r = f
		s = 2
		goto a
	}
	goto Z
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 1
	aU = 218
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = 8
	aW = (d<<(uint(U)%32) | int32(uint32(d)>>(uint(U)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 2
	m.StepsLeft = c
	return
I:
	V = y
	goto J
K:
	W = aY
	goto L
M:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
ab:
	goto N
aa:
	X = 1
	m.StepsLeft = c - 1
	Fn1995(m, b, 0, 5, X)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == X {
		q = y
		r = f
		s = 3
		goto a
	}
	goto ab
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 1
	a5 = 219
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = 16711935
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.I32_rotr(d, int32(24))&Z | base.I32_rotr(d&Z, int32(8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 4
	goto P
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, ar, as, at int32
	var au, G, q, k, H, I, J, S, T, r, U, av, aw, ax, ay, az int32
	var aA, aB, l, aC, aD, V, W, c, s, f, aE, X, K, aF, Y, aG int32
	var aH, h, aI, Z, t, aJ, L, aK, aa, N, O, ab, aL, n, aM, aN int32
	var u, aO, P, aP, v, aQ, aR, ac, aS, w, aT, Q, x, y, aU, ad int32
	var ae, o, g, p, aV, af, z, aW, aX, aY, i, aZ, R, a0, a1, a2 int32
	var a3, A, B, C, D, E, a4, a5, a6, a7, a8, a9, e, ba, bb, bc int32
	var F int64
	j = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	G = l0
	q = l1
	k = l2
	H = l3
	I = l4
	J = l5
	S = j
	T = j
	r = j
	U = j
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	l = j
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	c = S
	s = T
	f = U
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	K = s
m:
	aF = m.G1
	Y = 0
	if base.B2i32(aF == Y)|base.B2i32(l == Y) != 0 {
		goto n
	}
	h = K
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	P = h
q:
	aP = m.G1
	if aP != 0 {
		goto r
	}
	v = 0
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	w = P
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	ad = c
	ae = v
w:
	o = ad
	g = w
	p = ae
c:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	z = k
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	i = o
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	R = z
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
d:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 40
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
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = al
	q = au
	k = am
	H = an
	I = ao
	J = ap
	S = aq
	T = ar
	r = as
	U = at
	goto g
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 40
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
	l = aB
	goto i
j:
	aD = m.G0
	V = aD - 16
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	c = W
	s = base.B2i32(W == 0)
	f = V
	goto k
l:
	if s != 0 {
		P = s
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != 0 {
		K = X
		goto m
	}
	o = c
	g = c
	p = r
	goto c
n:
	m.StepsLeft = b - 1
	aG = Fn5822(m, 1028)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		A = k
		B = c
		C = K
		D = r
		E = 0
		goto a
	}
	h = aG
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	Z = 4
	base.MemoryCopy(m, h+Z, c+Z, int32(1024))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto I
	}
	aJ = m.G0
	L = aJ - 16
	m.G0 = L
	if c == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	if aK != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn12758(m, c)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = L + 16
	o = c
	g = h
	p = t
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = t - 1
	o = c
	g = h
	p = t
	goto c
J:
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	if aa == 0 {
		goto K
	}
	n = aa
L:
	if n == 0 {
		u = n
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	if aM != 0 {
		u = n
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn5747(m, aN, c)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	aO = Fn5629(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, aO, c)
	a = m.M
	b = m.StepsLeft
	goto e
K:
	m.StepsLeft = b - 1
	N = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	O = 0
	if N == O {
		u = O
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if ab == 0 {
		u = O
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	n = aL
	goto L
r:
	v = r
	goto s
t:
	m.StepsLeft = b - 1
	aR = Fn5822(m, 1028)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aS = m.G1
	if aS == ac {
		A = k
		B = c
		C = P
		D = v
		E = ac
		goto a
	}
	w = aR
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	Q = v
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + Q
	F = 8589934594
	*(*int64)(unsafe.Add(a, uint32(x+28))) = F
	*(*int64)(unsafe.Add(a, uint32(x+20))) = F
	*(*int64)(unsafe.Add(a, uint32(x+12))) = F
	*(*int64)(unsafe.Add(a, uint32(x+4))) = F
	y = Q + 32
	aU = base.B2i32(y != 1024)
	if y != 1024 {
		Q = y
		goto M
	}
	ad = aU
	ae = y
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	af = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I<<(uint(af)%32) | af
	z = g + H<<2 + 516
	goto y
z:
	m.StepsLeft = b - 1
	aX = Fn4013(m, 3, f)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		A = z
		B = o
		C = g
		D = p
		E = 2
		goto a
	}
	i = aX
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	R = base.B2i32(i == 0)
	goto C
D:
	if R != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5653(m, G, i)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = R
		B = i
		C = g
		D = p
		E = 3
		goto a
	}
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	m.G0 = f + 16
	goto H
}
func Fn2251(m *base.Module, l0 int32, l1 int32) int32 {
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
	if L == 27710744 {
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
	Fn5123(m, f, 27710744)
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
	bf = Fn7468(m, c)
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
	bx = Fn2356(m, A, O, P, P)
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
		bL = *(*int32)(unsafe.Add(a, _consts[9]))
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
	b3 = Fn12742(m, s)
	a = m.M
	b = m.StepsLeft
	S = b3
	goto ao
ap:
	m.StepsLeft = b - 1
	b5 = Fn9729(m, s, S, R)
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
	Fn5124(m, o, 25181865)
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
	F = 25229456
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
	cC = Fn9564(m, F)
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
	cF = Fn10631(m, G)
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
	Fn5083(m, H, 25264067, 0)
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
	I = 25229456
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
	dc = Fn9564(m, I)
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
	df = Fn10631(m, J)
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
	Fn5083(m, ac, 25180919, 0)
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
func Fn2319(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, d, N, O, P int32
	var Q, ah, ai, aj, ak, al, am, an, e, ao, ap, R, aq, D, c, ar int32
	var as, at, u, f, g, au, S, av, aw, E, ax, v, ay, az, w, aA int32
	var T, aB, aC, t, aD, x, aE, F, aF, y, G, aG, aH, aI, H, I int32
	var aJ, U, J, aK, aL, aM, h, V, aN, aO, aP, aQ, z, A, B, aR int32
	var aS, aT, K, aU, aV, aW, L, aX, aY, aZ, j, k, l, n, o, a0 int32
	var a1, a2, a3, a4, a5, p, a6, a7, a8 int32
	var a9, C, W, q, ba, bb, r int64
	s = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	d = l0
	N = s
	O = s
	P = s
	Q = s
	C = 0
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	e = s
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	D = N
	c = O
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	u = D
	f = P
	g = Q
j:
	au = m.G1
	S = 0
	if base.B2i32(au == S)|base.B2i32(e == S) != 0 {
		goto k
	}
	E = u
l:
	ax = m.G1
	if ax != 0 {
		goto m
	}
	v = base.B2i32(E == 0)
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	w = d
p:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	aC = m.G1
	if aC == 0 {
		goto a
	}
	t = w
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	x = v
	q = C
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	y = t
	G = x
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	aI = m.G1
	if aI == 0 {
		goto a
	}
	H = y
	I = G
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	J = H
B:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aM = m.G1
	if aM == 0 {
		goto a
	}
	h = J
	V = I
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	z = V
	A = f
	B = g
G:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	K = z
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	L = h
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
a:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 28
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int64)(unsafe.Add(a, uint32(i)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ac
	N = ag
	O = ad
	P = ae
	Q = af
	C = a9
	goto d
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = r
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 28
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto f
g:
	ap = m.G0
	R = ap - 352
	m.G0 = R
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	D = aq & 128
	c = R
	goto h
i:
	if D != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = at
	f = c - -64
	g = as
	goto j
k:
	m.StepsLeft = b - 1
	av = m.T0[g].(func(*base.Module, int32, int32) int32)(m, u, f)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		j = d
		k = u
		l = f
		n = g
		r = C
		o = 0
		goto b
	}
	E = av
	goto l
m:
	v = E
	goto n
o:
	if v != 0 {
		t = d
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = az
	w = c + 48
	goto p
q:
	m.StepsLeft = b - 1
	Fn2269(m, 28, 25203731, w)
	a = m.M
	b = m.StepsLeft
	T = 1
	aB = m.G1
	if aB == T {
		j = w
		k = v
		l = f
		n = g
		r = C
		o = T
		goto b
	}
	goto r
t:
	W = *(*int64)(unsafe.Add(a, uint32(c)+80))
	x = base.B2i32(1 < uint64(W))
	q = W
	goto u
v:
	if x != 0 {
		H = t
		I = x
		goto z
	}
	F = base.I32_wrap_i64(q)
	if F == 1 {
		h = t
		V = F
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	y = c + 16
	G = F
	goto w
x:
	m.StepsLeft = b - 1
	Fn2269(m, 28, 25205866, y)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		j = y
		k = G
		l = f
		n = g
		r = q
		o = 2
		goto b
	}
	goto y
A:
	U = *(*int32)(unsafe.Add(a, uint32(H)+32))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	J = U
	goto B
C:
	m.StepsLeft = b - 1
	Fn2269(m, 28, 25206914, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = J
		k = I
		l = f
		n = g
		r = q
		o = 3
		goto b
	}
	goto D
F:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	z = aQ
	A = c + 208
	B = aP
	goto G
H:
	m.StepsLeft = b - 1
	aS = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		j = h
		k = z
		l = A
		n = B
		r = q
		o = 4
		goto b
	}
	K = aS
	goto I
J:
	if K == 0 {
		goto O
	}
P:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW
	L = c + 32
	goto K
O:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+216))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if ba == bb {
		goto a
	}
	goto P
L:
	m.StepsLeft = b - 1
	Fn2269(m, 28, 25205838, L)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = L
		k = K
		l = A
		n = B
		r = q
		o = 5
		goto b
	}
	goto a
M:
	m.G0 = c + 352
	goto N
}
func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aM = Fn2829(m, d, c, n, T)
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
	ae = Fn12391(m, aY, aZ, ad)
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
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, e, q, h, w, i, x, K, y, L, N, aB, aC, aD, aE, aF int32
	var aG, aH, z, aI, aJ, aK, O, P, f, r, s, k, t, aL, Q, R int32
	var S, A, B, T, aM, aN, U, C, D, V, W, u, aO, E, F, l int32
	var aP, X, Y, Z, aQ, aR, aS, aT, aU, v, n, G, H, aV, aa, aW int32
	var ab, aX, aY, aZ, I, a0, a1, J, a2, ac, ad, ae, af, a3, a4, ag int32
	var ah, o, p, j, a5, a6, a7, a8, a9, ai, aj, ak, ba, al, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj int32
	g = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	e = l0
	q = l1
	h = l2
	w = l3
	i = l4
	x = l5
	K = g
	y = g
	L = g
	N = g
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	z = g
g:
	aI = m.G1
	if aI == 0 {
		goto h
	}
	f = K
	r = g
	s = L
	k = N
	t = g
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	v = e
	n = f
	G = y
	H = s
k:
	aV = m.G1
	if v != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(z == 1) != 0 {
		goto p
	}
	J = v
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	ac = J
	ad = n
	ae = G
	af = H
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	ah = af
u:
	o = ac
	p = ad
	j = ah
a:
	a5 = m.G1
	if a5 != 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if a9 != 0 {
		goto w
	}
	ai = j
x:
	aj = ai
y:
	ak = aj
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 40
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = ar
	q = as
	h = at
	w = au
	i = av
	x = aw
	K = ax
	y = aA
	L = ay
	N = az
	goto e
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 40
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
	z = aH
	goto g
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	f = O
	r = P
	s = base.B2i32(O != P)
	k = aK + i
	t = aJ + h
	goto i
j:
	if s == 0 {
		goto B
	}
	E = f - r
	if base.B2i32(7 < uint32(r))&base.B2i32(8 <= uint32(f)) != 0 {
		o = e
		p = f
		j = E
		goto a
	}
	if 7 < uint32(f) {
		goto C
	}
	F = E
D:
	if 7 < uint32(r) {
		goto E
	}
	l = F
F:
	if l <= 0 {
		ac = e
		ad = l
		ae = F
		af = E
		goto s
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if aP < 0 {
		goto G
	}
	X = l
H:
	o = e
	p = l
	j = X
	goto a
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+6)))
	if uint32(aS) < 2 {
		ak = 0
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	v = aU
	n = aT
	G = Y
	H = Z
	goto k
B:
	if uint32((f-7)&255) < 250 {
		Y = y
		Z = s
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
	R = 1
	if uint32(R) < uint32(Q) {
		goto I
	}
	S = R
J:
	A = t
	B = k
	T = S
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	U = aM - aN
	if U == 0 {
		goto L
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 0 <= base.I32_extend8_s(u^aO) {
		o = e
		p = u
		j = U
		goto a
	}
	o = e
	p = u
	j = u>>7 | 1
	goto a
I:
	S = Q
	goto J
L:
	C = 1
	D = T - C
	V = 0
	W = base.B2i32(D == V)
	if W == V {
		A = A + C
		B = B + C
		T = D
		goto K
	}
	Y = D
	Z = W
	goto c
C:
	F = -1
	goto D
E:
	l = 1
	goto F
G:
	X = -1
	goto H
l:
	aa = aV
	goto m
n:
	aW = m.G1
	ab = 0
	if base.B2i32(aW == ab)|base.B2i32(z == ab) != 0 {
		goto M
	}
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
P:
	goto o
M:
	m.StepsLeft = b - 1
	Fn2813(m, x, i, n)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		al = 0
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto P
p:
	I = 1
	m.StepsLeft = b - 1
	a0 = Fn2797(m, w, h, n, I)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == I {
		al = I
		goto b
	}
	J = a0
	goto q
r:
	m.StepsLeft = b
	return J
t:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if a4 < 0 {
		goto Q
	}
	ag = ae
R:
	ah = ag
	goto u
Q:
	ag = 1
	goto R
v:
	aj = p
	goto y
w:
	ai = 0 - j
	goto x
A:
	m.StepsLeft = b
	return ak
}
func Fn2935(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var B, bq, br, bs, bt, bu, q, bv, bw, bx, by, bz, f, c, as, at int32
	var au, bA, bB, bC, bD, bE, bF, bG, V, bH, bI, av, C, D, r, bJ int32
	var aw, bK, ax, s, bL, bM, bN, bO, bP, t, bQ, bR, bS, bT, bU, b int32
	var ay, az, W, E, bV, bW, bX, bY, bZ, b0, b1, X, b2, aA, h, F int32
	var b3, b4, l, G, b5, Y, b6, aB, aC, aD, H, I, b7, aE, aF, b8 int32
	var b9, Z, ca, aG, cb, cc, cd, ce, aH, cf, aI, aJ, J, K, aa, ab int32
	var cg, ch, ci, L, aK, aL, ac, cj, aM, ck, cl, cm, ad, cn, co, aN int32
	var aO, cp, aP, aQ, aR, aS, aT, cq, cr, cs, ct, cu, cv, u, cw, cx int32
	var cy, n, cz, ae, cA, aU, j, af, cB, cC, cD, aV, aW, aX, aY, cE int32
	var ag, ah, ai, cF, cG, cH, cI, cJ, cK, aZ, cL, cM, N, O, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, a0, cV, cW, a1, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, a2, c5, c6, c7, aj, a3, c8, a4, v, d, c9, P, da, w int32
	var ak, db, Q, dc, dd, al, R, a5, a6, de, a7, o, x, a8, a9, df int32
	var ba, S, dg, dh, di, bb, bc, i, dj, bd, dk, be, dl, bf, dm, dn int32
	var do, dp, am, an, y, dq, ao, dr, ap, aq, bg, k, ds, p, T, dt int32
	var bh, bi, U, bj, du, bk, g, dv, bl, z, dw, bm, bn, bo, dx, dy int32
	var dz, dA, dB, dC, A, dD, dE, dF int32
	var dG, ar, bp int64
	B = 0
	bq = m.G1
	if bq == 2 {
		goto n
	}
	f = l0
	c = l1
	as = B
	at = B
	au = B
o:
	bA = m.G1
	if bA == 2 {
		goto p
	}
	V = B
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	C = as
	D = at
	r = au
s:
	bJ = m.G1
	if D != 0 {
		goto t
	}
	aw = 1
u:
	if aw == 0 {
		z = C
		goto d
	}
	bK = m.G1
	ax = 0
	if base.B2i32(bK == ax)|base.B2i32(V == ax) != 0 {
		goto v
	}
	ae = C
w:
	cA = m.G1
	if cA == 0 {
		goto x
	}
	j = ae
	af = D
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	ah = j
	ai = af
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(V == 1) != 0 {
		goto B
	}
	a4 = ai
C:
	v = ah
	d = a4
e:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	bk = v
E:
	g = bk
a:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	bl = g
G:
	z = bl
d:
	dw = m.G1
	if dw == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	by = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = bv
	c = bz
	as = bw
	at = bx
	au = by
	goto o
i:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bo
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = r
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = e
	return 0
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	V = bG
	goto q
r:
	bI = m.G0
	av = bI - 16
	m.G0 = av
	dG = int64(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	C = 0
	D = base.B2i32(int64(1)<<(uint(dG)%64)&281474976776193 == 0)
	r = av
	goto s
t:
	aw = bJ
	goto u
v:
	s = 0
	bL = m.G1
	if bL == 2 {
		goto I
	}
	b = f
	ay = s
	az = s
	W = s
	E = s
J:
	bV = m.G1
	if bV == 2 {
		goto K
	}
	X = s
L:
	b2 = m.G1
	if b2 == 0 {
		goto M
	}
	h = ay
	F = az
N:
	b3 = m.G1
	if b3 == 0 {
		goto O
	}
	l = F
	G = W
P:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	H = G
	I = E
R:
	b7 = m.G1
	aE = 0
	if base.B2i32(b7 == aE)|base.B2i32(X == aE) != 0 {
		goto S
	}
	Z = h
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
	aI = Z
	aJ = l
V:
	J = aI
	K = aJ
	aa = H
	ab = I
j:
	cg = m.G1
	if cg == 0 {
		goto W
	}
	L = J
	aK = K
	aL = aa
	ac = ab
X:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
Z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(X == 1) != 0 {
		goto aa
	}
	aN = ac
ab:
	aO = aN
ac:
	cp = m.G1
	if cp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = m.G1
	if cz == 1 {
		bm = C
		bn = D
		bo = 0
		goto i
	}
	ae = n
	goto w
I:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = bQ
	ay = bU
	az = bR
	W = bS
	E = bT
	goto J
k:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aT
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aS
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	n = 0
	goto b
K:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	X = b1
	goto L
M:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	h = aA
	F = base.B2i32(aA&18 == 0)
	goto N
O:
	if F != 0 {
		L = h
		aK = F
		aL = W
		ac = E
		goto X
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = b4
	G = base.B2i32(h&1024 == 0)
	goto P
Q:
	if G != 0 {
		J = h
		K = l
		aa = G
		ab = E
		goto j
	}
	Y = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = b6 + l
	if aB <= Y {
		goto ae
	}
	aD = aB
af:
	H = aD
	I = Y
	goto R
ae:
	aC = 1
	if h&16 == 0 {
		J = h
		K = l
		aa = aC
		ab = Y
		goto j
	}
	aD = aC
	goto af
S:
	aF = 1
	m.StepsLeft = e - 1
	b8 = Fn2348(m, b, H, aF)
	a = m.M
	e = m.StepsLeft
	b9 = m.G1
	if b9 == aF {
		aP = h
		aQ = l
		aR = H
		aS = I
		aT = 0
		goto k
	}
	Z = b8
	goto T
U:
	if Z != 0 {
		aO = I
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG != 0 {
		goto ag
	}
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = cd + ce
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aI = cf & -1537
	aJ = aH
	goto V
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, cb+cc, int32(0), aG)
	goto ah
W:
	ch = J | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ch)
	if K != 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = ci
		goto b
	}
	n = 0
	goto b
Y:
	aM = 514
	if L&aM != aM {
		goto ai
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if ck == 1 {
		cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = cl
		goto b
	}
ai:
	if L&1 == 0 {
		goto Z
	}
	n = 0
	goto b
aa:
	ad = 1
	m.StepsLeft = e - 1
	cn = Fn2296(m, b, ad)
	a = m.M
	e = m.StepsLeft
	co = m.G1
	if co == ad {
		aP = L
		aQ = aK
		aR = aL
		aS = ac
		aT = ad
		goto k
	}
	aN = cn
	goto ab
ad:
	n = aO
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	j = aU
	af = base.B2i32(aU&2 == 0)
	goto y
z:
	if af != 0 {
		goto aj
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if cC == 1 {
		cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
		v = j
		d = cD
		goto e
	}
aj:
	aV = 0
	aW = base.B2i32(j&16 == aV)
	if aW == aV {
		goto ak
	}
	ag = j & 1
	if ag != 0 {
		g = ag
		goto a
	}
	ah = ag
	ai = aW
	goto A
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = base.B2i32(j&1024 == 0)
	if j&1024 == 0 {
		v = aY
		d = aX
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aY
	d = aX + cE
	goto e
B:
	cG = m.G1
	if cG == 2 {
		goto al
	}
	N = f
	O = 1
am:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto an
	}
	a0 = 0
ao:
	if base.B2i32(cN == 0)|base.B2i32(a0 == 0) != 0 {
		goto ap
	}
	a1 = O
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	c8 = m.G1
	if c8 == a3 {
		bm = ah
		bn = ai
		bo = a3
		goto i
	}
	a4 = aj
	goto C
al:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	N = cL
	O = cM
	goto am
as:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = N
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = O
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aj = 0
	goto f
an:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a0 = cU
	goto ao
ap:
	m.StepsLeft = e - 1
	cV = Fn2296(m, N, O)
	a = m.M
	e = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto as
	}
	a1 = cV
	goto aq
ar:
	if a1 != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(N)+12))
		aj = cY
		goto f
	}
	aj = 0
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		g = v
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	da = base.B2i32(P == 0)
	if P == 0 {
		g = da
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ak = w & 15
	db = base.B2i32(12 < uint32(ak))
	if 12 < uint32(ak) {
		g = db
		goto a
	}
	Q = int32(uint32(w) >> 4)
	if 192 <= uint32(w) {
		goto at
	}
	al = Q
	R = 1
au:
	a5 = al & 255
	ar = base.I64_extend_i32_u(R) + base.I64_extend_i32_u(al)&255
	if uint64(ar) <= uint64(base.I64_extend_i32_u(d)) {
		p = a5
		T = R
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	de = base.B2i32(uint64(ar) <= uint64(base.I64_extend_i32_u(d-a6)))
	if uint64(ar) <= uint64(base.I64_extend_i32_u(d-a6)) {
		p = a5
		T = R
		goto g
	}
	g = de
	goto a
g:
	dt = base.B2i32(d != p+T)
	if d != p+T {
		g = dt
		goto a
	}
	bh = base.B2i32(2 < uint32(ak))
	if p != 0 {
		goto av
	}
	bi = 1
aw:
	if bi == 0 {
		g = bh
		goto a
	}
	U = 1
	if 7 < uint32(p) {
		z = U
		goto d
	}
	if w&223 != 91 {
		goto ax
	}
ay:
	bj = 0
	m.StepsLeft = e - 1
	du = Fn2949(m, c, bj, d, 1)
	a = m.M
	e = m.StepsLeft
	if du == bj {
		z = U
		goto d
	}
	bk = U
	goto E
az:
	a7 = 0
	o = r + 12
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Q - 13 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bb = 8
	if uint32(x) <= uint32(bb) {
		goto aC
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if dj != 0 {
		goto aD
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if dk != 0 {
		goto aE
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if dl != 0 {
		goto aF
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if dm != 0 {
		ap = 0
		aq = a7
		goto l
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	am = dn<<16 | do<<24 | dp<<8
	an = bb + i
	y = 9
m:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = am | dq
	bp = base.I64_extend_i32_u(y) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(a7))
	if uint64(bp) <= uint64(base.I64_extend_i32_u(x)) {
		ap = y
		aq = ao
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(x-dr)) < uint64(bp) {
		goto h
	}
	ap = y
	aq = ao
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	k = ap
c:
	if k == 0 {
		g = Q
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r)+12))
	p = ds
	T = k
	goto g
at:
	if Q != 12 {
		goto az
	}
	dc = base.B2i32(d == 1)
	if d == 1 {
		g = dc
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	al = dd
	R = 2
	goto au
h:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	k = bg
	goto c
aB:
	ba = 4
	if uint32(x) <= uint32(ba) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	am = dg<<16 | dh<<24 | di<<8
	an = ba + S
	y = 5
	goto m
aA:
	a8 = 2
	if uint32(x) <= uint32(a8) {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a9+1))))
	am = df << 8
	an = a9 + a8
	y = 3
	goto m
aC:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	k = bc
	goto c
aD:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	k = bd
	goto c
aE:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	k = be
	goto c
aF:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	k = bf
	goto c
av:
	bi = bh
	goto aw
ax:
	if uint32((w-58)&255) < 246 {
		z = U
		goto d
	}
	goto ay
F:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bl = 0
	goto G
H:
	m.G0 = r + 16
	m.StepsLeft = e
	return z
}
func Fn3209(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = Fn3210(m, x, v, an)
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
	bt = Fn2550(m, j, h)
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
	bS = Fn3211(m, A, t, s)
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
	b2 = Fn2550(m, A, ad)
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
	cj = Fn3359(m, j, h, F)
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
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, as, f, g int32
	var s, F, G, H, I, at, au, av, aw, ax, ay, az, z, aA, aB, J int32
	var K, A, k, c, aC, w, t, aD, L, B, aE, N, aF, aG, O, aH int32
	var aI, aJ, P, aK, d, aL, u, aM, Q, aN, R, S, C, T, aO, U int32
	var V, aP, x, D, E, aQ, W, aR, aS, aT, X, h, i, e, aU, v int32
	var Y, aV, aW, Z, aa, l, n, p, aX, aY, aZ, ab, a0, a1, ac, q int32
	var a2, ad, ae, af, ag, a3, a4, a5, a6, a7, a8, o, a9, ba, bb int32
	var y int64
	r = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	f = l0
	g = l1
	s = l2
	F = r
	G = r
	H = r
	I = r
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	z = r
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	A = F
	k = H
	c = I
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	x = A
	D = G
	E = c
m:
	aQ = m.G1
	W = 0
	if base.B2i32(aQ == W)|base.B2i32(z == W) != 0 {
		goto n
	}
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	X = E
q:
	h = x
	i = D
	e = X
a:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	Z = h
	aa = i
s:
	l = Z
	n = aa
	p = e
b:
	aX = m.G1
	if aX == 0 {
		goto t
	}
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(z == 1) != 0 {
		goto v
	}
w:
	a1 = m.G1
	if a1 != 0 {
		goto x
	}
	ac = 1
y:
	q = ac
c:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	f = am
	g = an
	s = ao
	F = ap
	G = aq
	H = as
	I = ar
	goto g
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = k
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 28
	m.StepsLeft = b
	return 0
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = az
	goto i
j:
	aB = m.G0
	J = aB - 32
	m.G0 = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	A = base.B2i32(K != 1)
	k = J
	c = K
	goto k
l:
	if A == 0 {
		goto A
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aL = base.B2i32(d&4097 == 0)
	if d&4097 == 0 {
		h = aL
		i = d
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int64)(unsafe.Add(a, uint32(u)+32))
	if d&1 != 0 {
		goto B
	}
	aN = base.B2i32(y&268435456 == 0)
	if y&268435456 == 0 {
		h = aN
		i = d
		e = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+428))
	if R != 0 {
		h = R
		i = d
		e = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+220))
	if S != 0 {
		h = S
		i = d
		e = c
		goto a
	}
	C = 25292361
	T = *(*int32)(unsafe.Add(a, uint32(u)+408))
	aO = base.B2i32(T <= 0)
	if T <= 0 {
		l = C
		n = aO
		p = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+432))
	V = base.B2i32(U == 0)
	if U == 0 {
		h = C
		i = V
		e = c
		goto a
	}
	l = C
	n = V
	p = c
	goto b
C:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aP
	x = k + 16
	D = P
	E = t
	goto m
A:
	w = *(*int32)(unsafe.Add(a, uint32(g)+52))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if t != aD {
		goto D
	}
	N = w
E:
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if O == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aH != 0 {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if aI&32 != 0 {
		goto e
	}
	q = 0
	goto c
D:
	L = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(L)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if t != aE {
		L = B
		goto G
	}
	N = B
	goto E
F:
	l = 25292361
	n = O
	p = t
	goto b
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+32))
	P = int32(uint32(aJ)>>7) & 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	if uint32(P) < uint32(aK) {
		goto C
	}
	q = 0
	goto c
B:
	aM = base.B2i32(y&268435457 == 1)
	if y&268435457 == 1 {
		h = aM
		i = d
		e = c
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if Q != 0 {
		h = Q
		i = d
		e = c
		goto a
	}
	l = 25292361
	n = d
	p = c
	goto b
n:
	m.StepsLeft = b - 1
	Fn2347(m, f, 25373075, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ad = x
		ae = D
		af = E
		ag = 0
		goto d
	}
	goto o
p:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	X = aT
	goto q
r:
	v = 0
	if e&255 != 2 {
		q = v
		goto c
	}
	Y = 25172580
	if s == 0 {
		l = Y
		n = v
		p = e
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if aV == 0 {
		q = v
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if aW != 0 {
		q = v
		goto c
	}
	Z = Y
	aa = v
	goto s
t:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	goto u
v:
	m.StepsLeft = b - 1
	Fn2347(m, f, l, k)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a0 = m.G1
	if a0 == ab {
		ad = l
		ae = n
		af = p
		ag = ab
		goto d
	}
	goto w
x:
	ac = n
	goto y
z:
	m.G0 = k + 32
	m.StepsLeft = b
	return q
}
func Fn3335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, b, d, g int32
	var o, G, H, ar, as, at, au, av, aw, ax, p, ay, I, az, q, j int32
	var aA, J, aB, K, w, aC, aD, x, aE, r, aF, L, k, N, O, P int32
	var Q, R, aG, S, T, aH, l, s, h, aI, U, aJ, V, aK, W, aL int32
	var y, aM, t, aN, aO, e, z, X, Y, A, aP, aQ, Z, aR, u, aa int32
	var ab, aS, aT, aU, ac, aV, ad, aW, aX, n, ae, aY, B, aZ, a0, a1 int32
	var a2, a3, af, C, D, E, F, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	v = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	b = l0
	d = l1
	g = l2
	o = l3
	G = v
	H = v
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	p = v
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	q = G
	j = H
h:
	aA = m.G1
	if j != 0 {
		goto i
	}
	J = 1
j:
	if J != 0 {
		goto k
	}
	r = q
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	O = r
	P = j
n:
	Q = O
	R = P
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	l = o
	s = Q
	h = R
q:
	aI = m.G1
	if l != 0 {
		goto r
	}
	U = 1
s:
	if U != 0 {
		goto t
	}
	t = s
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	X = l
w:
	Y = X
	A = t
x:
	aP = m.G1
	aQ = m.G1
	if aQ != 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	u = Z
	aa = base.B2i32(Z < aR)
z:
	if aa != 0 {
		goto A
	}
	ab = 1
B:
	if ab != 0 {
		goto C
	}
	ad = d
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
b:
	aY = m.G1
	if aY == 0 {
		goto F
	}
G:
	m.StepsLeft = c
	return
c:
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
	b = al
	d = aq
	g = am
	o = an
	G = ao
	H = ap
	goto d
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = F
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = c
	return
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	q = I
	j = base.B2i32(I < az)
	goto h
i:
	J = aA
	goto j
k:
	aB = m.G1
	K = 0
	if base.B2i32(aB == K)|base.B2i32(p == K) != 0 {
		goto H
	}
	x = q
I:
	aE = m.G1
	if aE == 0 {
		Q = x
		R = j
		goto o
	}
	r = x
	goto l
H:
	w = 0
	m.StepsLeft = c - 1
	aC = Fn2518(m, b, 72, w, g, w)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		C = o
		D = q
		E = j
		F = w
		goto a
	}
	x = aC
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = L + r*20
	N = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(k))) = 72
	O = k
	P = L
	goto n
p:
	if o != 0 {
		goto J
	}
	S = 35
K:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = base.B2i32(T < aH)
	s = T
	h = S
	goto q
J:
	S = 31
	goto K
r:
	U = aI
	goto s
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	y = s
M:
	aM = m.G1
	if aM == 0 {
		Y = l
		A = y
		goto x
	}
	t = y
	goto u
L:
	V = 0
	m.StepsLeft = c - 1
	aK = Fn2518(m, b, h, d, V, V)
	a = m.M
	c = m.StepsLeft
	W = 1
	aL = m.G1
	if aL == W {
		C = l
		D = s
		E = h
		F = W
		goto a
	}
	y = aK
	goto M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + 1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = aO + t*20
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(z)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(z)
	X = e
	goto w
y:
	u = Y
	aa = h
	goto z
A:
	ab = aP
	goto B
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	ac = d
O:
	aV = m.G1
	if aV == 0 {
		goto b
	}
	ad = ac
	goto D
N:
	m.StepsLeft = c - 1
	aT = Fn2518(m, b, 95, d, 0, g)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		C = u
		D = A
		E = h
		F = 2
		goto a
	}
	ac = aT
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = aX + u*20
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(n))) = 95
	goto b
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < B {
		goto P
	}
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+83)))
	if a2 != 0 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = a3 + A*20
S:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	goto G
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = 128
	*(*uint16)(unsafe.Add(a, uint32(aZ+B*20-18))) = uint16(a0)
	goto Q
R:
	af = 28485400
	goto S
}
func Fn3358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = Fn2308(m, 25201480, n)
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
	aM = Fn2308(m, 25166063, z)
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
	Fn2347(m, g, 25287936, c)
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
	Fn2347(m, g, 25230461, 0)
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
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, c, g int32
	var k, u, am, an, v, a6, a7, a8, a9, ba, bb, bc, w, bd, be, ao int32
	var ap, bf, N, d, bg, bh, bi, x, bj, aq, O, bk, bl, bm, bn, bo int32
	var y, bp, bq, br, bs, n, h, ar, P, bt, bu, bv, bw, bx, by, bz int32
	var z, bA, bB, A, bC, o, bD, B, as, at, bE, Q, au, R, p, C int32
	var bF, av, bG, bH, q, bI, r, aw, ax, bJ, s, bK, D, ay, az, bL int32
	var S, aA, T, E, U, bM, bN, aB, bO, F, bP, aC, i, l, j, bQ int32
	var bR, bS, aD, V, bT, W, X, Y, Z, bU, bV, bW, bX, bY, bZ, G int32
	var b0, b1, b2, aE, b3, H, b4, aF, aG, b5, b6, aH, I, aa, b7, J int32
	var b8, b9, aI, ca, aJ, cb, aK, aL, aM, cc, ab, cd, ce, ac, aN, aO int32
	var cf, cg, ch, aP, ci, aQ, aR, cj, ck, cl, ad, ae, af, cm, cn, co int32
	var K, cp, cq, aS, cr, ag, ah, ai, aj, cs, ct, cu, cv, cw, cx, f int32
	var cy, cz, cA int32
	var cB, L, aT, ak, al int64
	t = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	c = l0
	g = l1
	k = l2
	u = l3
	am = t
	an = t
	v = t
	L = 0
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	w = t
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	N = am
	d = an
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	x = N
n:
	bj = m.G1
	aq = 0
	if base.B2i32(bj == aq)|base.B2i32(w == aq) != 0 {
		goto o
	}
	H = u
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	I = H
	aa = x
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	J = I
t:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	aJ = J
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	aL = aJ
x:
	aM = aL
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	ad = aM
	ae = aa
	af = v
	ak = L
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	K = ad
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
a:
	cr = m.G1
	if cr == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cB = *(*int64)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aZ
	g = a5
	k = a0
	u = a1
	am = a2
	an = a3
	v = a4
	L = cB
	goto h
c:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aj
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = al
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 36
	m.StepsLeft = b
	return
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	w = bc
	goto j
k:
	be = m.G0
	ao = 32
	ap = be - ao
	m.G0 = ap
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	N = bf & ao
	d = ap
	goto l
m:
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn3215(m, k)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bi
	goto n
o:
	O = 0
	bk = m.G1
	if bk == 2 {
		goto G
	}
	n = x
	h = u
	ar = O
	P = O
H:
	bt = m.G1
	if bt == 2 {
		goto I
	}
	z = O
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	A = ar
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	R = h
	p = A
	C = P
N:
	bF = m.G1
	av = 0
	if base.B2i32(bF == av)|base.B2i32(z == av) != 0 {
		goto O
	}
	q = R
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	r = q
	aw = p
	ax = C
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	T = r
	E = aw
	U = ax
T:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(z == 1) != 0 {
		goto U
	}
	F = T
V:
	bP = m.G1
	if F != 0 {
		goto W
	}
	aC = 1
X:
	if aC == 0 {
		V = F
		goto e
	}
	i = F
	l = E
	j = U
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(z == 2) != 0 {
		goto Y
	}
	aD = i
Z:
	V = aD
e:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		ag = u
		ah = x
		ai = v
		al = L
		aj = 0
		goto c
	}
	H = aE
	goto p
G:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bp
	h = bs
	ar = bq
	P = br
	goto H
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aE = 0
	goto f
I:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto J
K:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	A = base.B2i32(bB&4 == 0)
	goto L
M:
	if A != 0 {
		r = h
		aw = A
		ax = P
		goto R
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if bD&2 != 0 {
		goto ab
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = 0
	at = base.B2i32(B == as)
	if at == as {
		goto ac
	}
	au = at
ad:
	R = au
	p = o
	C = B
	goto N
ab:
	i = h
	l = o
	j = o
	goto b
ac:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	Q = bE & 2
	if Q != 0 {
		i = Q
		l = o
		j = B
		goto b
	}
	au = Q
	goto ad
O:
	m.StepsLeft = b - 1
	bG = Fn2550(m, n, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		W = R
		X = p
		Y = C
		Z = 0
		goto d
	}
	q = bG
	goto P
Q:
	if q == 0 {
		i = q
		l = p
		j = C
		goto b
	}
	V = q
	goto e
S:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if bK&2 != 0 {
		goto ae
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ay = 0
	az = base.B2i32(D == ay)
	if az == ay {
		goto af
	}
	aA = az
ag:
	T = aA
	E = s
	U = D
	goto T
ae:
	i = r
	l = s
	j = s
	goto b
af:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	S = bL & 2
	if S != 0 {
		i = S
		l = s
		j = D
		goto b
	}
	aA = S
	goto ag
U:
	m.StepsLeft = b - 1
	bN = Fn2550(m, n, E)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bO = m.G1
	if bO == aB {
		W = T
		X = E
		Y = U
		Z = aB
		goto d
	}
	F = bN
	goto V
W:
	aC = bP
	goto X
Y:
	m.StepsLeft = b - 1
	bR = Fn2550(m, n, j)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		W = i
		X = l
		Y = j
		Z = 2
		goto d
	}
	aD = bR
	goto Z
aa:
	aE = V
	goto f
q:
	aF = 0
	aG = base.B2i32(H == aF)
	if aG == aF {
		goto ah
	}
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1522
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	I = base.B2i32(k == aH)
	aa = aG
	goto r
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if b5 != 1461 {
		goto a
	}
	goto ai
s:
	if I != 0 {
		aM = I
		goto y
	}
	J = d + 4
	goto t
u:
	m.StepsLeft = b - 1
	b9 = Fn2502(m, J, k)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ca = m.G1
	if ca == aI {
		ag = J
		ah = aa
		ai = v
		al = L
		aj = aI
		goto c
	}
	aJ = b9
	goto v
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if aK != 0 {
		goto a
	}
	aL = aK
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ab {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	ci = Fn3215(m, g)
	a = m.M
	b = m.StepsLeft
	if ci <= 65 {
		goto al
	}
am:
	aQ = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	aR = aQ << 3
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ad = aR
	ae = cl
	af = cj
	ak = base.I64_extend_i32_u(aR)
	goto A
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = ce
	aN = ab
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if cf == cd {
		goto ao
	}
ap:
	aP = aN - 1
	if aP != 0 {
		ac = ac + 8
		aN = aP
		goto an
	}
	goto ak
ao:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+32)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(g)+32)))
	if cg == ch {
		goto a
	}
	goto ap
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto am
B:
	m.StepsLeft = b - 1
	cn = Fn2757(m, ae, af, ak)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ag = ad
		ah = ae
		ai = af
		al = ak
		aj = 2
		goto c
	}
	K = cn
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if K != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aS = K + cq<<3
		*(*int32)(unsafe.Add(a, uint32(aS-4))) = k
		*(*int32)(unsafe.Add(a, uint32(aS-8))) = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
E:
	m.G0 = d + 32
	goto F
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, U, V, W, X, Y, f, Z, aa, ab, ac, ad, ae, c, e, l int32
	var F, v, G, af, ag, ah, ai, aj, ak, al, i, am, an, w, x, ao int32
	var H, I, J, y, n, z, ap, K, aq, ar, g, as, at, L, au, N int32
	var b, A, av, j, aw, ax, ay, az, aA, aB, aC, aD, O, aE, aF, aG int32
	var aH, o, aI, aJ, p, aK, aL, aM, B, aN, aO, aP, aQ, aR, P, Q int32
	var R, aS, aT, C, aU, aV, aW, S, D, aX, q, r, s, t, u, aY int32
	var aZ, a0, a1, a2, a3, h, a4, a5, a6 int32
	var a7, T, E int64
	_, _ = aO, aQ
	k = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	e = l1
	l = l2
	F = k
	v = k
	G = k
	T = 0
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	i = k
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	w = F
	x = G
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	y = l
	n = w
	z = x
	E = T
l:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(i == K) != 0 {
		goto m
	}
	g = y
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	b = n
	A = v
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	j = A
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	aF = m.G1
	if aF == 0 {
		goto a
	}
c:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	o = c
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	p = o
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	B = p
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	Q = B
D:
	R = Q
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	C = R
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
a:
	aW = m.G1
	if aW == 0 {
		goto I
	}
	S = b
J:
	D = S
d:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = Z
	e = ae
	l = aa
	F = ab
	v = ac
	G = ad
	T = a7
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = u
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = E
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 32
	m.StepsLeft = d
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	i = al
	goto h
i:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	w = 0
	x = base.B2i32(l <= an)
	goto j
k:
	if x != 0 {
		D = w
		goto d
	}
	H = 7
	I = (l + H) & -8
	J = I << 2
	y = J
	n = H
	z = I
	E = base.I64_extend_i32_u(J)
	goto l
m:
	m.StepsLeft = d - 1
	aq = Fn2303(m, c, E)
	a = m.M
	d = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		q = c
		r = y
		s = n
		t = v
		u = 0
		goto b
	}
	g = aq
	goto n
o:
	if g == 0 {
		D = n
		goto d
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	L = at << 2
	if L != 0 {
		goto L
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b = N
	A = base.B2i32(N == e+60)
	goto p
L:
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, g, au, L)
	goto M
q:
	if A != 0 {
		goto a
	}
	j = base.B2i32(c == 0)
	goto r
s:
	if j != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ax) <= uint32(b) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ay) <= uint32(b) {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(b) < uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = aB
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = b
		goto a
	}
N:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aC == 0 {
		goto c
	}
	goto t
O:
	az = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = b
	goto a
u:
	m.StepsLeft = d - 1
	Fn2275(m, c, b)
	a = m.M
	d = m.StepsLeft
	O = 1
	aE = m.G1
	if aE == O {
		q = c
		r = g
		s = b
		t = j
		u = O
		goto b
	}
	goto v
w:
	if b == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	o = base.B2i32(aH == 0)
	goto x
y:
	if o != 0 {
		R = o
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[14]))
	p = aJ
	goto z
A:
	m.StepsLeft = d - 1
	aL = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		q = p
		r = g
		s = b
		t = j
		u = 2
		goto b
	}
	B = aL
	goto B
C:
	aO = 28484984
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aP - B
	aQ = 28485020
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	P = aR - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = P
	Q = P
	goto D
F:
	aT = *(*int32)(unsafe.Add(a, _consts[17]))
	C = aT
	goto G
H:
	m.StepsLeft = d - 1
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		q = C
		r = g
		s = b
		t = j
		u = 3
		goto b
	}
	goto a
I:
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g
	S = 0
	goto J
K:
	m.StepsLeft = d
	return D
}
func Fn3494(m *base.Module, l0 int32, l1 int32) int32 {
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
	bb = Fn3319(m, ab, p, n, -1)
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
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[18]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[18]))))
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
	br = Fn3319(m, 0, H, u, -1)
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
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, aN, w, f, J int32
	var ab, ac, l, aO, aP, aQ, aR, aS, aT, aU, i, aV, aW, K, ad, j int32
	var x, c, aX, aY, y, aZ, a0, z, a1, ae, a2, a3, L, a4, a5, af int32
	var a6, a7, ag, ah, ai, aj, N, a8, a9, A, ba, ak, bb, al, am, bc int32
	var bd, be, B, n, o, bf, an, bg, bh, bi, O, bj, ao, P, bk, Q int32
	var C, bl, bm, bn, ap, R, g, bo, bp, aq, bq, br, S, bs, T, bt int32
	var bu, bv, bw, bx, D, by, bz, bA, d, ar, as, bB, bC, bD, bE, bF int32
	var bG, bH, E, bI, at, p, F, bJ, au, bK, av, bL, bM, U, bN, V int32
	var bO, bP, aw, bQ, ax, e, bR, bS, bT, ay, bU, bV, bW, bX, bY, az int32
	var aA, bZ, b0, b1, W, X, b2, b3, b4, b5, b6, b7, G, b8, b9, ca int32
	var Y, cb, Z, cc, H, cd, ce, aB, aa, cf, q, r, s, t, u, cg int32
	var ch, ci, cj, ck, cl, k, cm, cn, co int32
	var cp, aC, cq, I int64
	_, _ = a5, a6
	v = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	w = l0
	f = l1
	J = l2
	ab = v
	ac = v
	l = v
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	i = v
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	j = J
	x = ab
	c = ac
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	y = x
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	z = y
o:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(i == ae) != 0 {
		goto p
	}
	L = z
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	ah = L
	ai = l
s:
	aj = ah
	N = ai
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	A = aj
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
x:
	al = A
	am = N
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = j
	n = al
	o = am
A:
	bf = m.G1
	if o != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	P = o
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	C = B
G:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	R = f
	g = C
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	S = R
M:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	Z = g
O:
	cc = m.G1
	if cc == 0 {
		aa = Z
		goto e
	}
	H = Z
b:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	aB = H
Q:
	aa = aB
e:
	cf = m.G1
	if cf == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = aI
	f = aN
	J = aJ
	ab = aL
	ac = aK
	l = aM
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = u
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = b
	return
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto i
j:
	aW = m.G0
	K = aW - 112
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = ad
	x = base.B2i32(ad == 0)
	c = K
	goto k
l:
	if x != 0 {
		al = x
		am = l
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	y = base.B2i32(aY == 0)
	goto m
n:
	if y != 0 {
		aj = y
		N = l
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	z = a0
	goto o
p:
	m.StepsLeft = b - 1
	a2 = m.T0[z].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		q = f
		r = j
		s = z
		t = l
		u = 0
		goto a
	}
	L = a2
	goto q
r:
	a5 = 28484984
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = af - L
	a6 = 28485020
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	ag = a7 - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = ag
	ah = ag
	ai = af
	goto s
u:
	a9 = *(*int32)(unsafe.Add(a, _consts[17]))
	A = a9
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bb = m.G1
	if bb == ak {
		q = f
		r = j
		s = A
		t = N
		u = ak
		goto a
	}
	goto x
z:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	B = 0
	n = bd
	o = be
	goto A
B:
	an = bf
	goto C
D:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto T
	}
	O = o
U:
	bj = m.G1
	if O != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		aa = B
		goto e
	}
	P = O
	goto E
T:
	m.StepsLeft = b - 1
	bh = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		q = f
		r = B
		s = n
		t = o
		u = 2
		goto a
	}
	O = bh
	goto U
V:
	ao = bj
	goto W
F:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	C = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	Fn2292(m, C, f, n)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		q = f
		r = C
		s = n
		t = P
		u = 3
		goto a
	}
	goto I
J:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = base.B2i32(ap == 0)
	g = ap
	goto K
L:
	if R != 0 {
		H = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(g+bp))) = uint8(aq)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bq == aq {
		H = g
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if br&4 != 0 {
		H = g
		goto b
	}
	S = c + 8
	goto M
N:
	T = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	d = S
	ar = T
	as = T
	aC = 0
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	E = T
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	p = ar
	F = as
	I = aC
ac:
	bJ = m.G1
	if F != 0 {
		goto ad
	}
	au = 1
ae:
	if au != 0 {
		goto af
	}
	V = p
ag:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(E == 1) != 0 {
		goto ah
	}
	ax = V
ai:
	e = ax
aj:
	bR = m.G1
	bS = m.G1
	if bS != 0 {
		goto ak
	}
	if e != 0 {
		goto al
	}
	bX = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = base.B2i32(bY == 0)
am:
	if az != 0 {
		goto an
	}
	aA = 1
ao:
	if aA != 0 {
		goto ap
	}
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		q = S
		r = g
		s = n
		t = P
		u = 4
		goto a
	}
	Z = Y
	goto O
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(D)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = by
	ar = bA
	as = bz
	aC = cp
	goto Y
d:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = I
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	Y = 0
	goto c
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	E = bH
	goto aa
ab:
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	p = at
	F = base.B2i32(at == 0)
	I = cq + 1
	goto ac
ad:
	au = bJ
	goto ae
af:
	bK = m.G1
	av = 0
	if base.B2i32(bK == av)|base.B2i32(E == av) != 0 {
		goto as
	}
	U = p
at:
	bN = m.G1
	if bN == 0 {
		e = U
		goto aj
	}
	V = U
	goto ag
as:
	m.StepsLeft = b - 1
	bL = Fn2303(m, p, I)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		W = p
		X = 0
		goto d
	}
	U = bL
	goto at
ah:
	m.StepsLeft = b - 1
	bP = Fn2287(m, I)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bQ = m.G1
	if bQ == aw {
		W = V
		X = aw
		goto d
	}
	ax = bP
	goto ai
ak:
	az = F
	goto am
al:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = bT + 1
	if ay != 0 {
		goto au
	}
av:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bW = bV | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	Y = e
	goto c
au:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, e, bU, ay)
	goto av
an:
	aA = bR
	goto ao
ap:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(E == 2) != 0 {
		goto aw
	}
ax:
	goto aq
aw:
	m.StepsLeft = b - 1
	Fn2299(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		W = e
		X = 2
		goto d
	}
	goto ax
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	Y = e
	goto c
P:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = ce
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	m.G0 = c + 112
	goto S
}
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, q int32
	var j, C, b, Z, D, E, F, aO, aP, aQ, aR, aS, aT, aU, r, aV int32
	var aW, aa, ab, aX, s, t, d, aY, ac, aZ, a0, u, a1, ad, a2, G int32
	var H, a3, ae, af, v, ag, ah, ai, aj, a4, a5, a6, a7, w, x, k int32
	var l, n, a8, a9, ak, ba, f, bb, al, bc, I, J, bd, be, bf, bg int32
	var bh, bi, K, y, z, o, bj, bk, bl, L, bm, N, A, bn, am, an int32
	var h, ao, ap, aq, ar, as, at, au, av, O, P, Q, R, bo, bp, p int32
	var aw, bq, ax, ay, br, az, B, bs, S, T, U, V, W, X, Y, bt int32
	var bu, bv, bw, bx, by, g, bz, bA, bB int32
	var aA int64
	i = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	q = l0
	j = l1
	C = l2
	b = l3
	Z = i
	D = i
	E = i
	F = i
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	r = i
g:
	aV = m.G1
	if aV == 0 {
		goto h
	}
	s = q
	t = C
	d = Z
i:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(r == ac) != 0 {
		goto j
	}
	u = j
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	G = s
	H = u
m:
	a3 = m.G1
	if G != 0 {
		goto n
	}
	ae = 1
o:
	if ae != 0 {
		goto p
	}
	ay = H
q:
	br = m.G1
	if br != 0 {
		goto r
	}
	az = 0
s:
	B = az
a:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 32
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = aG
	j = aN
	C = aH
	b = aI
	Z = aJ
	D = aK
	E = aL
	F = aM
	goto e
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = Y
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = X
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
	m.StepsLeft = c
	return 0
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	r = aU
	goto g
h:
	aW = m.G0
	aa = 16
	ab = aW - aa
	m.G0 = ab
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aX = *(*int32)(unsafe.Add(a, uint32(q)+32))
	s = aX
	t = b + aa
	d = ab
	goto i
j:
	m.StepsLeft = c - 1
	aZ = m.T0[s].(func(*base.Module, int32, int32) int32)(m, j, t)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		S = s
		T = j
		U = t
		V = D
		W = E
		X = F
		Y = 0
		goto b
	}
	u = aZ
	goto k
l:
	if u != 0 {
		B = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = base.B2i32(a2 <= ad)
	H = ad
	goto m
n:
	ae = a3
	goto o
p:
	af = G
	v = H
	ag = t
	ah = D
	ai = E
	aj = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	w = af
	x = ag
	k = ah
	l = ai
	n = aj
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
	f = v
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	I = w
	J = x
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	K = I
	y = J
	z = k
	o = l
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
	L = y
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	at = f
	au = L
	av = z
G:
	O = at
	P = au
	Q = av
	R = o
c:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	ax = O
I:
	ay = ax
	goto q
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = a7
	x = d + 12
	k = d + 8
	l = d + 4
	n = a6
	goto w
x:
	m.StepsLeft = c - 1
	a9 = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, v, x, k, l)
	a = m.M
	c = m.StepsLeft
	ak = 1
	ba = m.G1
	if ba == ak {
		S = w
		T = v
		U = x
		V = k
		W = l
		X = n
		Y = ak
		goto b
	}
	f = a9
	goto y
z:
	if f != 0 {
		B = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = base.B2i32(al != bc)
	J = al
	goto A
B:
	if I != 0 {
		O = f
		P = J
		Q = k
		R = l
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = bi
	y = be
	z = bf
	o = bh
	goto C
D:
	m.StepsLeft = c - 1
	bk = m.T0[o].(func(*base.Module, int32, int32) int32)(m, y, z)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		S = K
		T = f
		U = y
		V = z
		W = o
		X = n
		Y = 2
		goto b
	}
	L = bk
	goto E
F:
	N = K + L - 1
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = 0
	an = base.B2i32(am <= bn)
	if an == am {
		goto J
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = base.B2i32(h < A)
	if h < A {
		B = f
		goto a
	}
	ap = base.B2i32(N <= h)
	if N <= h {
		O = ap
		P = ao
		Q = h
		R = o
		goto c
	}
	aq = ap
	ar = ao
	as = h
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	at = aq
	au = ar
	av = as
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	aq = f
	ar = A
	as = an
	goto K
H:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = bp + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = base.B2i32(p < aw)
	if p < aw {
		af = bq
		v = p
		ag = P
		ah = Q
		ai = R
		aj = n
		goto u
	}
	ax = p
	goto I
r:
	az = ay
	goto s
t:
	m.G0 = d + 16
	m.StepsLeft = c
	return B
}
func Fn3926(m *base.Module, l0 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	k = base.B2i32(ak == 0)
	goto j
k:
	if k != 0 {
		I = k
		goto q
	}
	am = *(*int32)(unsafe.Add(a, _consts[14]))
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
	ar = 28484984
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = as - w
	at = 28485020
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	G = au - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = G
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
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	p = base.B2i32(aB == 0)
	goto z
A:
	if p != 0 {
		P = p
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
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
	aI = 28484984
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aJ - x
	aK = 28485020
	aL = *(*int32)(unsafe.Add(a, _consts[16]))
	N = aL - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = N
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
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	s = base.B2i32(aR == 0)
	goto N
O:
	if s != 0 {
		S = s
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, _consts[14]))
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
	aY = 28484984
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aZ - z
	a0 = 28485020
	a1 = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = a1 - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = Q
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
func Fn4128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = Fn7468(m, B)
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
	aV = *(*int32)(unsafe.Add(a, _consts[20]))
	C = aV
	e = aa
	goto v
I:
	aa = int32(uint32(Z)>>15) & 127
	goto J
w:
	m.StepsLeft = b - 1
	aX = Fn4011(m, C, e)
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
	Fn4015(m, c, 0, k, s, c)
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
	Fn4015(m, c, k, q, r, c)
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
	bt = Fn10865(m, F, P, Q)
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
	Fn5257(m, S)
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
func Fn4227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var e, k, d, c, f, g, l, y, S, bc, bd, be, bf, bg, bh, bi int32
	var p, bj, z, bk, T, U, V, bl, W, X, bm, r, bn, bo, Y, Z int32
	var bp, aa, ab, ac, bq, D, n, ad, ae, br, bs, bt, bu, af, bv, bw int32
	var bx, by, ag, ah, bz, ai, bA, bB, bC, bD, bE, s, bF, A, bG, aj int32
	var ak, q, al, i, E, F, o, am, G, t, an, ao, H, B, ap, I int32
	var aq, ar, bH, as, J, at, bI, C, au, av, aw, ax, bJ, bK, K, bL int32
	var bM, bN, bO, bP, ay, bQ, bR, az, aA, bS, bT, bU, bV, bW, bX, bY int32
	var aB, bZ, b0, L, aC, N, O, b1, aD, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, aE, ca, cb, cc, cd, ce, cf, cg, u, v, w, ch, ci, cj, ck int32
	var cl, cm, j, cn, co, cp int32
	var cq, aF, aG, aH, P, cr, aI, aJ, aK, Q, aL, cs, aM, aN, ct, aO int64
	var aP, aQ, aR, aS, R, cu, aT, aU, cv, aV, aW, aX int64
	_ = bH
	x = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	e = l0
	k = l1
	d = l2
	c = l3
	f = l4
	g = l5
	l = l6
	y = l7
	S = x
k:
	bc = m.G1
	if bc == 2 {
		goto l
	}
	p = x
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	z = base.B2i32(uint32(c) < 70)
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	n = z
	ad = x
	ae = x
q:
	br = m.G1
	if br == 0 {
		goto r
	}
s:
	bu = m.G1
	af = 0
	if base.B2i32(bu == af)|base.B2i32(p == af) != 0 {
		goto t
	}
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
e:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto w
	}
	ag = base.B2i32(uint32(n) < uint32(c))
x:
	if ag != 0 {
		goto y
	}
	ah = 1
z:
	if ah != 0 {
		goto A
	}
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	s = n
b:
	bF = m.G1
	if bF != 0 {
		goto F
	}
	A = base.B2i32(d != f)
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
I:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 3) != 0 {
		goto J
	}
K:
	ce = m.G1
	if ce == 0 {
		goto L
	}
f:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 4) != 0 {
		goto M
	}
g:
	m.StepsLeft = b
	return
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e = a3
	k = a4
	d = a5
	c = a6
	f = a7
	g = a8
	l = a9
	y = ba
	S = bb
	goto k
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = w
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 36
	m.StepsLeft = b
	return
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	p = bi
	goto m
n:
	z = S
	goto o
p:
	if z != 0 {
		s = z
		goto b
	}
	T = 2
	U = 1
	V = c << (uint(U) % 32)
	bl = base.I32_div_u_s(V, int32(5))
	W = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(T)%32)+d)))
	if W != 0 {
		goto N
	}
	X = U
O:
	bm = *(*int32)(unsafe.Add(a, uint32(V&-4+d)))
	if bm != 0 {
		goto P
	}
	r = base.B2i32(W != 0)
Q:
	if uint32(r) <= 1 {
		goto R
	}
S:
	Y = 2
	Z = 1
	bp = base.I32_div_u_s(g<<(uint(Z)%32), int32(5))
	aa = *(*int32)(unsafe.Add(a, uint32(bp<<(uint(Y)%32)+f)))
	if aa != 0 {
		goto T
	}
	ab = Z
U:
	ac = int32(uint32(g) >> 1)
	bq = *(*int32)(unsafe.Add(a, uint32(ac<<2+f)))
	if bq != 0 {
		goto V
	}
	D = base.B2i32(aa != 0)
W:
	n = ac
	ad = D
	ae = base.B2i32(1 < uint32(D))
	goto q
N:
	X = T
	goto O
P:
	r = X
	goto Q
R:
	bn = base.I32_div_u_s(c*3, int32(5))
	if r != 1 {
		s = r
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2+d)))
	if bo == 0 {
		s = r
		goto b
	}
	goto S
T:
	ab = Y
	goto U
V:
	D = ab
	goto W
r:
	if ae != 0 {
		goto e
	}
	bs = base.I32_div_u_s(g*3, int32(5))
	if ad == 1 {
		goto X
	}
Y:
	goto s
X:
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<2+f)))
	if bt != 0 {
		goto e
	}
	goto Y
t:
	m.StepsLeft = b - 1
	Fn4332(m, e, k, f, g, d, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		u = l
		v = n
		w = 0
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return
w:
	ag = n
	goto x
y:
	ah = bx
	goto z
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 1) != 0 {
		goto Z
	}
aa:
	bB = m.G1
	if bB == 0 {
		goto ab
	}
	goto B
Z:
	m.StepsLeft = b - 1
	Fn4224(m, e, k, d, c, f, g, l, y, 2089)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bA = m.G1
	if bA == ai {
		u = l
		v = n
		w = ai
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn4229(m, e, k, d, c, f, g, l, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		u = l
		v = n
		w = 2
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return
F:
	A = l
	goto G
H:
	if A != 0 {
		goto f
	}
	if c != g {
		goto f
	}
	aj = 0
	if k == aj {
		goto h
	}
	ak = k << 2
	if ak == 0 {
		goto h
	}
	base.MemoryFill(m, e, int32(0), ak)
h:
	if c == 0 {
		goto c
	}
	q = c - 1
	if q != 0 {
		goto ac
	}
ad:
	au = *(*int32)(unsafe.Add(a, uint32(d+q<<2)))
	if au == 0 {
		goto c
	}
	av = e + q<<3
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	aV = base.I64_extend_i32_u(au)
	aW = cv + aV*aV
	*(*uint32)(unsafe.Add(a, uint32(av))) = uint32(aW)
	aX = int64(uint64(aW) >> 32)
	if aX == 0 {
		goto c
	}
	aw = 2
	ax = e + q<<(uint(aw)%32) + c<<(uint(aw)%32)
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + base.I32_wrap_i64(aX)
c:
	goto I
ac:
	al = 2
	i = aj
	E = e
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = i << 2
	o = *(*int32)(unsafe.Add(a, uint32(d+F)))
	if o == 0 {
		goto af
	}
	am = e + i<<3
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	aF = base.I64_extend_i32_u(o)
	aG = cq + aF*aF
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(aG)
	G = 1
	t = i + G
	aH = int64(uint64(aG) >> 32)
	P = base.I64_extend_i32_u(o << (uint(G) % 32))
	if (q-i)&G != 0 {
		goto ag
	}
	Q = aH
	H = t
ah:
	if i != c-al {
		goto ai
	}
	R = Q
aj:
	if R == 0 {
		C = t
		goto d
	}
	J = F + (e + c<<(uint(al)%32))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aT = R + cu
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(aT)
	aU = int64(uint64(aT) >> 32)
	if aU == 0 {
		C = t
		goto d
	}
	at = J + 4
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bI + base.I32_wrap_i64(aU)
	C = t
d:
	if q != C {
		i = i + 1
		E = E + 4
		goto ae
	}
	goto ad
af:
	C = i + 1
	goto d
ag:
	an = t << 2
	ao = an + (e + F)
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(ao))))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(an+d))))
	aJ = aH + cr + aI*P
	*(*uint32)(unsafe.Add(a, uint32(ao))) = uint32(aJ)
	if o < 0 {
		goto ak
	}
	aK = 0
al:
	Q = int64(uint64(aJ)>>32) + aK
	H = i + 2
	goto ah
ak:
	aK = aI
	goto al
ai:
	B = H << 2
	aL = Q
	ap = c - H
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = B + E
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aq = B + d
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	aN = aL + cs + aM*P
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(aN)
	ar = I + 4
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	bH = base.B2i32(o < 0)
	if o < 0 {
		goto an
	}
	aO = 0
ao:
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(aq+4))))
	aQ = ct + (int64(uint64(aN)>>32) + aO) + aP*P
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(aQ)
	if o < 0 {
		goto ap
	}
	aR = 0
aq:
	aS = int64(uint64(aQ)>>32) + aR
	as = ap - 2
	if as != 0 {
		B = B + 8
		aL = aS
		ap = as
		goto am
	}
	R = aS
	goto aj
an:
	aO = aM
	goto ao
ap:
	aR = aP
	goto aq
J:
	K = 0
	bL = m.G1
	if bL == 2 {
		goto ar
	}
	az = K
	aA = K
as:
	bS = m.G1
	if bS == 2 {
		goto at
	}
	aB = K
au:
	bZ = m.G1
	if bZ == 0 {
		goto av
	}
	N = az
	O = aA
aw:
	b1 = m.G1
	aD = 0
	if base.B2i32(b1 == aD)|base.B2i32(aB == aD) != 0 {
		goto ax
	}
ay:
	b3 = m.G1
	if b3 == 0 {
		goto az
	}
i:
	cd = m.G1
	if cd == 1 {
		u = A
		v = s
		w = 3
		goto a
	}
	goto K
ar:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	bR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bR
	aA = bQ
	goto as
aA:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = N
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	goto i
at:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto au
av:
	b0 = m.G0
	L = b0 - 16
	m.G0 = L
	m.StepsLeft = b - 1
	aC = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aC
	N = aC
	O = L
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn10210(m, N)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aA
	}
	goto ay
az:
	m.G0 = O + 16
	goto i
L:
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	Fn4332(m, e, k, d, c, f, g)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		u = A
		v = s
		w = 4
		goto a
	}
	goto g
	goto g
}
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ap, aq, ar, as, at, h, au, av, aw, ax, ay, b, g, I, J int32
	var K, az, aA, aB, aC, aD, aE, aF, t, aG, aH, L, N, n, i, e int32
	var aI, O, P, u, v, w, aJ, x, Q, R, y, z, aK, S, aL, aM int32
	var d, aN, T, U, aO, aP, A, V, o, B, f, C, W, X, aQ, aR int32
	var p, q, aS, Y, r, j, aT, Z, aU, aa, aV, ab, ac, aW, ad, ae int32
	var af, D, E, F, s, aX, ag, G, ah, ai, aY, aZ, H, a0, aj, a1 int32
	var a2, ak, al, am, an, ao, a3, a4, a5, a6, a7, a8, k, a9, ba, bb int32
	l = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	b = l0
	g = l1
	I = l
	J = l
	K = l
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	t = l
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	n = I
	i = J
	e = K
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	y = n
	z = i
m:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(t == S) != 0 {
		goto n
	}
	d = y
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	p = d
	q = z
a:
	aS = m.G1
	if aS != 0 {
		goto q
	}
	Y = p - int32(uint32(base.I32_clz(q))>>3)
r:
	r = q
	j = Y
b:
	aT = m.G1
	if aT != 0 {
		goto s
	}
	if 5 <= uint32(j) {
		ag = b
		G = g
		ah = j
		ai = r
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aU = base.B2i32(Z&64 == 0)
	if Z&64 == 0 {
		goto u
	}
	ab = b
	ac = b + 12
v:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ab
	ae = aU
	af = aW
w:
	D = ad
	E = ae
	F = r
	s = af
c:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	ag = D
	G = E
	ah = s
	ai = F
t:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	H = ag
z:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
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
	h = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = au
	g = ay
	I = av
	J = aw
	K = ax
	goto g
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ao
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	m.StepsLeft = c
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	t = aF
	goto i
j:
	aH = m.G0
	L = aH - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	n = N
	i = N & 16384
	e = L
	goto k
l:
	if i == 0 {
		goto D
	}
	P = 0
	if n&16744448 == P {
		D = b
		E = g
		F = i
		s = P
		goto c
	}
	u = int32(uint32(n)>>13) & 2044
	v = *(*int32)(unsafe.Add(a, uint32(u+b+8)))
	if v == 0 {
		Q = u
		R = v
		goto e
	}
	p = u
	q = v
	goto a
e:
	y = Q
	z = R
	goto m
E:
	w = O << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = *(*int32)(unsafe.Add(a, uint32(w+aJ-4)))
	if x != 0 {
		p = w
		q = x
		goto a
	}
	Q = w
	R = x
	goto e
D:
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if O != 0 {
		goto E
	}
	D = b
	E = g
	F = i
	s = 0
	goto c
n:
	m.StepsLeft = c - 1
	aL = Fn7688(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		ak = b
		al = g
		am = y
		an = z
		ao = 0
		goto d
	}
	d = aL
	goto o
p:
	if d&1 != 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U&16384 == 0 {
		goto G
	}
	A = d + 12
	V = int32(uint32(U)>>15) & 511
H:
	o = A
	B = V<<2 + A
I:
	f = B
	C = o - B
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(o) {
		goto K
	}
	W = 4
	X = f - W
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == 0 {
		f = X
		C = C + W
		goto J
	}
K:
	if f == o {
		r = f
		j = 0
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f-4)))
	r = f
	j = 0 - (C + int32(uint32(base.I32_clz(aR))>>3))
	goto b
F:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d>>1 ^ T - T
	o = e + 12
	B = e + 16
	goto I
G:
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = aO
	V = aP
	goto H
q:
	Y = p
	goto r
s:
	ad = b
	ae = g
	af = j
	goto w
u:
	aa = b + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = aV
	goto v
x:
	m.G0 = e + 16
	m.StepsLeft = c
	return s
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	aZ = *(*int32)(unsafe.Add(a, _consts[21]))
	H = aZ
	goto z
A:
	m.StepsLeft = c - 1
	Fn5083(m, H, 25368494, e)
	a = m.M
	c = m.StepsLeft
	aj = 1
	a1 = m.G1
	if a1 == aj {
		ak = H
		al = G
		am = ah
		an = ai
		ao = aj
		goto d
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4498(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 25209626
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
	am = 25200539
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
	cx = Fn9576(m, 120)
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
	Fn9427(m, v, as, am, T)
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
	cS = Fn9583(m, d, 25384873, 2)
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
	dg = Fn11018(m, V, 2865, av, av)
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
	dj = Fn9611(m, X)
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
	dm = Fn4670(m)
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
	dp = Fn4666(m)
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
	bq = Fn4605(m, w)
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
	dv = Fn9559(m, c)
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
	dz = Fn4610(m, c)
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
	dE = Fn9559(m, c)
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
	dI = Fn9705(m, c)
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
	eg = Fn7683(m, f, 5, 25251004, 3377)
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
	ek = Fn9672(m, aD, ad)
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
	ez = Fn9583(m, d, 25385095, 2)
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
	eD = *(*int32)(unsafe.Add(a, _consts[22]))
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
	eW = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = eW
	af = Q + 8
	ag = Q
	goto bh
bi:
	m.StepsLeft = b - 1
	eY = Fn9633(m, af)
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
	e2 = Fn7674(m, aT, ah, aQ)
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
func Fn4823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bS, bT, bU, bV, bW, g, bX, bY, bZ, b0, b1, b2, b3, l, h int32
	var aL, Y, aM, Z, F, b4, b5, b6, b7, b8, b9, ca, i, cb, aN, aO int32
	var aa, n, cc, aP, ab, cd, ce, cf, cg, ch, ac, ci, cj, ck, d, ad int32
	var aQ, cl, cm, cn, co, cp, cq, cr, aR, cs, ct, aS, o, cu, aT, aU int32
	var cv, cw, e, cx, cy, cz, ae, aV, af, aW, aX, aY, aZ, a0, p, a1 int32
	var a2, a3, a4, cA, cB, cC, cD, cE, cF, ag, cG, cH, cI, a5, cJ, c int32
	var cK, a6, ah, cL, ai, a7, aj, a8, cM, G, cN, ak, cO, cP, a9, cQ int32
	var ba, cR, bb, cS, f, H, cT, cU, cV, cW, cX, cY, bc, cZ, c0, I int32
	var al, c1, c2, c3, c4, c5, c6, c7, c8, bd, c9, da, be, db, dc, dd int32
	var de, df, dg, dh, bf, di, dj, dk, bg, bh, dl, q, dm, dn, r, do int32
	var dp, dq, dr, ds, dt, bi, du, dv, J, am, dw, dx, dy, dz, dA, dB int32
	var dC, dD, bj, dE, dF, bk, dG, dH, dI, dJ, dK, dL, dM, bl, dN, dO int32
	var dP, bm, dQ, B, dR, bn, an, dS, K, dT, dU, dV, dW, dX, s, dY int32
	var dZ, d0, d1, d2, d3, ao, L, ap, C, aq, bo, d4, d5, d6, d7, d8 int32
	var d9, ea, ar, eb, ec, j, as, N, at, D, ed, bp, au, ee, bq, br int32
	var ef, eg, av, eh, bs, aw, ax, ei, ej, bt, ek, bu, el, bv, bw, bx int32
	var by, em, en, eo, ep, eq, er, t, es, et, eu, bz, ev, bA, ew, bB int32
	var ay, ex, az, bC, aA, bD, ey, O, ez, aB, eA, eB, bE, eC, bF, eD int32
	var aC, bG, aD, E, P, eE, eF, Q, eG, bH, eH, eI, eJ, eK, eL, bI int32
	var eM, eN, R, bJ, eO, eP, eQ, eR, eS, eT, eU, bK, eV, eW, S, T int32
	var eX, bL, eY, eZ, bM, e0, e1, e2, e3, e4, e5, e6, bN, e7, e8, e9 int32
	var bO, fa, aE, fb, bP, fc, aF, aG, fd, fe, ff, fg, fh, fi, U, fj int32
	var fk, fl, fm, aH, aI, aJ, aK, fn, fo, fp, fq, fr, fs, ft, fu, bQ int32
	var bR, fv, fw, fx, fy, fz, fA, fB, fC, fD, V, fE, fF, fG, fH, fI int32
	var u, v, w, x, y, z, A, fJ, fK, fL, fM, fN, fO, k, fP, fQ int32
	var fR int32
	var W int64
	_ = fv
	X = 0
	bS = m.G1
	if bS == 2 {
		goto m
	}
	l = l0
	h = l1
	aL = l2
	Y = l3
	aM = l4
	Z = X
	F = X
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	i = X
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	aa = aL
	n = aM
r:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(i == aP) != 0 {
		goto s
	}
	c = aa
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	f = Y
	H = Z
v:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	q = H
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	r = F
z:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	B = h
B:
	dR = m.G1
	if dR == 0 {
		goto C
	}
	an = l
D:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	bA = an
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	aD = bA
	E = c
	P = f
H:
	eE = m.G1
	if eE == 0 {
		goto I
	}
	Q = aD
J:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aE = Q
L:
	fb = m.G1
	if fb == 0 {
		goto M
	}
	aF = aE
	aG = B
N:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
b:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bX
	h = b3
	aL = bY
	Y = bZ
	aM = b0
	Z = b1
	F = b2
	goto n
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = A
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 28
	m.StepsLeft = b
	return 0
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ca
	goto p
q:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	aa = aN
	n = aO
	goto r
s:
	ab = 0
	cd = m.G1
	if cd == 2 {
		goto Q
	}
	d = 4
	ad = ab
	aQ = ab
R:
	cl = m.G1
	if cl == 2 {
		goto S
	}
	aR = ab
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
	o = aQ
V:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(aR == aT) != 0 {
		goto W
	}
	e = ad
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		u = l
		v = h
		w = aa
		x = Y
		y = Z
		z = F
		A = 0
		goto a
	}
	c = a5
	goto t
Q:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d = ci
	ad = ck
	aQ = cj
	goto R
Z:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aU
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = o
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	a5 = 0
	goto c
S:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aR = cr
	goto T
U:
	ct = m.G0
	aS = ct - 16
	m.G0 = aS
	o = aS
	goto V
W:
	aU = 0
	m.StepsLeft = b - 1
	cv = Fn4011(m, aU, d)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto Z
	}
	e = cv
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cy&32 != 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ae = cz
ab:
	if d == 0 {
		goto d
	}
	aV = d & 7
	if aV == 0 {
		goto ac
	}
	af = ae
	aW = aV
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
	aX = af + 4
	aY = aW - 1
	if aY != 0 {
		af = aX
		aW = aY
		goto ad
	}
	aZ = aX
	a0 = d & -8
ae:
	if uint32(d) < 8 {
		goto d
	}
	p = aZ
	a1 = a0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = W
	*(*int64)(unsafe.Add(a, uint32(p+24))) = W
	*(*int64)(unsafe.Add(a, uint32(p+16))) = W
	a2 = 8
	*(*int64)(unsafe.Add(a, uint32(p+a2))) = W
	a3 = a1 - a2
	if a3 != 0 {
		p = p + 32
		a1 = a3
		goto af
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4&8192 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
ah:
	m.G0 = o + 16
	a5 = e
	goto c
aa:
	ae = e + 12
	goto ab
ac:
	aZ = ae
	a0 = d
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = a4&-4161537 | d<<15
	goto ah
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto ai
	}
	ah = 0
	cL = m.G0
	ai = cL - 16
	m.G0 = ai
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a7 == ah {
		goto aj
	}
	G = a7
ak:
	if G != 0 {
		goto al
	}
am:
	ak = G
e:
	m.StepsLeft = b - 1
	cO = Fn5629(m, ak)
	a = m.M
	b = m.StepsLeft
	a9 = cO
an:
	m.StepsLeft = b - 1
	Fn5754(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = cQ
ao:
	if ba&8192 != 0 {
		goto ap
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bb = cR
aq:
	cS = *(*int32)(unsafe.Add(a, _consts[23]))
	f = bb
	H = cS
	goto v
ai:
	ba = a6
	goto ao
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(G+328)))
	a9 = cP
	goto an
aj:
	m.StepsLeft = b - 1
	aj = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	if aj == 0 {
		ak = ah
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if a8 == 0 {
		ak = ah
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	G = cM
	goto ak
al:
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	if cN == 0 {
		goto ar
	}
	goto am
ap:
	bb = c + 12
	goto aq
w:
	cU = m.G1
	if cU == 2 {
		goto as
	}
	I = h
	al = H
at:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	bd = 0
av:
	if base.B2i32(c1 == 0)|base.B2i32(bd == 0) != 0 {
		goto aw
	}
	be = I
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = 1
	dl = m.G1
	if dl == bh {
		u = l
		v = h
		w = c
		x = f
		y = H
		z = F
		A = bh
		goto a
	}
	q = bg
	goto x
as:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	I = cZ
	al = c0
	goto at
az:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = I
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = al
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	bg = 0
	goto f
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bd = c8
	goto av
aw:
	m.StepsLeft = b - 1
	c9 = Fn10707(m, I, al, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto az
	}
	be = c9
	goto ax
ay:
	bg = be
	goto f
y:
	dn = *(*int32)(unsafe.Add(a, _consts[24]))
	r = dn
	goto z
A:
	dp = m.G1
	if dp == 2 {
		goto aA
	}
	J = h
	am = r
aB:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	bj = 0
aD:
	if base.B2i32(dw == 0)|base.B2i32(bj == 0) != 0 {
		goto aE
	}
	bk = J
aF:
	dG = m.G1
	if dG == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		u = l
		v = h
		w = c
		x = f
		y = q
		z = r
		A = 2
		goto a
	}
	B = bm
	goto B
aA:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = du
	am = dv
	goto aB
aH:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = J
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = am
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bm = 0
	goto g
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bj = dD
	goto aD
aE:
	m.StepsLeft = b - 1
	dE = Fn10707(m, J, am, 2)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aH
	}
	bk = dE
	goto aF
aG:
	bm = bk
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l
	bn = f + 4
	*(*int64)(unsafe.Add(a, uint32(bn))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	an = bn
	goto D
E:
	K = 0
	dT = m.G1
	if dT == 2 {
		goto aI
	}
	ao = q
	L = 3169
	ap = K
	C = 2357
	aq = c
	bo = K
aJ:
	d4 = m.G1
	if d4 == 2 {
		goto aK
	}
	ar = K
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	N = ao
	at = ap
	D = bo
aN:
	ed = m.G1
	if N != 0 {
		goto aO
	}
	bp = 1
aP:
	au = 0
	ee = m.G1
	if base.B2i32(ee == au)|base.B2i32(ar == au) != 0 {
		goto aQ
	}
	bq = au
aR:
	if bq != 0 {
		goto aS
	}
	av = at
aT:
	eh = m.G1
	if eh == 0 {
		goto aU
	}
	aw = N
	ax = L
aV:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ar == 1) != 0 {
		goto aW
	}
	bu = C
aX:
	el = m.G1
	if el == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ev = m.G1
	if ev == 1 {
		u = an
		v = B
		w = c
		x = f
		y = q
		z = r
		A = 3
		goto a
	}
	bA = bz
	goto F
aI:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ao = dY
	L = dZ
	ap = d0
	C = d1
	aq = d2
	bo = d3
	goto aJ
i:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = by
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = D
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 24
	bz = 0
	goto h
aK:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto aL
aM:
	ec = m.G0
	j = ec - 32
	m.G0 = j
	as = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	N = base.B2i32(C == as)
	at = as
	D = j
	goto aN
aO:
	bp = ed
	goto aP
aQ:
	bq = bp
	goto aR
aS:
	br = 0
	m.StepsLeft = b - 1
	ef = Fn8111(m, C, aq, br, -1)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bv = N
		bw = L
		bx = at
		by = br
		goto i
	}
	av = ef
	goto aT
aU:
	bs = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bs
	aw = D + 8
	ax = bs
	goto aV
aW:
	m.StepsLeft = b - 1
	ej = Fn11106(m, 5067, aw, av, ax)
	a = m.M
	b = m.StepsLeft
	bt = 1
	ek = m.G1
	if ek == bt {
		bv = aw
		bw = ax
		bx = av
		by = bt
		goto i
	}
	bu = ej
	goto aX
aY:
	m.G0 = D + 32
	bz = bu
	goto h
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&2048 != 0 {
		goto aZ
	}
	ay = 0
	ex = m.G0
	az = ex - 16
	m.G0 = az
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	if bC == ay {
		goto a0
	}
	O = bC
a1:
	if O != 0 {
		goto a2
	}
a3:
	aB = O
j:
	m.StepsLeft = b - 1
	eA = Fn5629(m, aB)
	a = m.M
	b = m.StepsLeft
	bE = eA
a4:
	m.StepsLeft = b - 1
	Fn5754(m, bE, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + 16
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = eC
a5:
	if bF&8192 != 0 {
		goto a6
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = eD
a7:
	bG = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	aD = base.B2i32(bG == 2)
	E = aC
	P = bG
	goto H
aZ:
	bF = bB
	goto a5
a8:
	eB = *(*int32)(unsafe.Add(a, uint32(O+328)))
	bE = eB
	goto a4
a0:
	m.StepsLeft = b - 1
	aA = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	if aA == 0 {
		aB = ay
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bD == 0 {
		aB = ay
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	O = ey
	goto a1
a2:
	ez = *(*int32)(unsafe.Add(a, _consts[8]))
	if ez == 0 {
		goto a8
	}
	goto a3
a6:
	aC = c + 12
	goto a7
I:
	if aD != 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	Q = eF
	goto J
K:
	bH = 0
	eH = m.G1
	if eH == 2 {
		goto a9
	}
	R = P
	bJ = bH
ba:
	eO = m.G1
	if eO == 2 {
		goto bb
	}
	bK = bH
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	T = bJ
be:
	eX = m.G1
	bL = 0
	if base.B2i32(eX == bL)|base.B2i32(bK == bL) != 0 {
		goto bf
	}
	bM = R
bg:
	e0 = m.G1
	if e0 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fa = m.G1
	if fa == 1 {
		u = Q
		v = B
		w = E
		x = P
		y = q
		z = r
		A = 4
		goto a
	}
	aE = bO
	goto L
a9:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bI)))
	eN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	R = eM
	bJ = eN
	goto ba
bi:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = R
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = T
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	bO = 0
	goto k
bb:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bK = eU
	goto bc
bd:
	eW = m.G0
	S = eW - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	T = S
	goto be
bf:
	m.StepsLeft = b - 1
	eY = Fn4013(m, 2, T)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bi
	}
	bM = eY
	goto bg
bh:
	m.G0 = T + 16
	bO = bM
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	bP = 12
	fc = *(*int32)(unsafe.Add(a, uint32(E+bP)))
	aF = fc
	aG = n + bP
	goto N
O:
	fe = m.G1
	if fe == 2 {
		goto bj
	}
	aH = aF
	aI = 136
	aJ = 1
	aK = aG
bk:
	fn = m.G1
	fo = m.G1
	if fo == 2 {
		goto bl
	}
	bQ = 0
bm:
	if base.B2i32(fn == 0)|base.B2i32(bQ == 0) != 0 {
		goto bn
	}
bo:
	fx = m.G1
	if fx == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fH = m.G1
	if fH == 1 {
		u = aF
		v = aG
		w = E
		x = P
		y = q
		z = r
		A = 5
		goto a
	}
	goto b
bj:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aH = fj
	aI = fk
	aJ = fl
	aK = fm
	goto bk
bp:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aK
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	goto l
bl:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bQ = fu
	goto bm
bn:
	bR = 1
	m.StepsLeft = b - 1
	fv = Fn10932(m, aH, aI, aJ, aK, bR)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bR {
		goto bp
	}
	goto bo
P:
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
}
func Fn4871(m *base.Module, l0 int32, l1 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	r = *(*int32)(unsafe.Add(a, uint32(F+28)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	G = 3
	if aw&G == G {
		goto r
	}
	H = r + 24
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	aA = m.G0
	*(*int32)(unsafe.Add(a, uint32(az+104))) = aA - 4
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[27]))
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	O = 3
	if aG&O == O {
		t = I
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n+104)))
	t = aH
b:
	P = c + 196840
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = P
	*(*int32)(unsafe.Add(a, uint32(c+152))) = t
	aI = m.G0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = aI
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
	Fn10215(m, k+12)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(j+8) < uint32(aC) {
		goto y
	}
	s = -1
z:
	*(*int32)(unsafe.Add(a, _consts[27])) = s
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))))
	if aK == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = o
	R = h + 12
	*(*int32)(unsafe.Add(a, _consts[32])) = R
	m.StepsLeft = b - 1
	Fn12783(m, R)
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
	Fn12786(m)
	a = m.M
	b = m.StepsLeft
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = uint8(aL)
	goto B
m:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if aP == 0 {
		aV = *(*int32)(unsafe.Add(a, _consts[34]))
		x = aV
		goto n
	}
	w = c + 48
	*(*int32)(unsafe.Add(a, uint32(e+24))) = w
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, _consts[25])) = w
	*(*int32)(unsafe.Add(a, uint32(aQ+228))) = w
	aR = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+36)))
	if e != aS {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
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
	y = 25219077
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
	bc = Fn5209(m, p, y)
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
	Fn5257(m, A)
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
func Fn4993(m *base.Module, l0 int32) int32 {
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
	at = base.B2i32(s == 27752340)
	if s == 27752340 {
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
	Fn5123(m, y, 27752340)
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
	bi = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bC = Fn10914(m, F, am, an, ao, 10, aH)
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
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	P = bR
	goto E
F:
	m.StepsLeft = b - 1
	Fn5083(m, P, 25186150, 0)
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
	Fn5124(m, x, 25186184)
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
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aw = base.B2i32(v == 27751536)
	if v == 27751536 {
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
	Fn5123(m, k, 27751536)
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
	bL = Fn8111(m, w, ac, aG, -1)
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
	aH = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aH
	ai = x + 8
	aj = aH
	goto Z
aa:
	m.StepsLeft = b - 1
	bP = Fn11106(m, 5067, ai, ah, aj)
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
	Fn5124(m, p, 25212937)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn5083(m, aq, 25212900, 0)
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
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bx, by, bz, bA, bB, o, bC, bD, bE, bF, bG, bH, d, c, r int32
	var aF, aG, W, bI, bJ, bK, bL, bM, bN, bO, h, bP, bQ, aH, e, y int32
	var bR, X, aI, bS, aJ, Y, aK, bT, bU, s, Z, bV, aL, aa, bW, bX int32
	var bY, bZ, b0, aM, b1, b2, p, aN, b3, b4, b5, b6, b7, b8, b9, ab int32
	var ca, aO, z, aP, cb, A, cc, aQ, cd, ce, ac, cf, t, aR, cg, ch int32
	var ad, ci, cj, aS, ck, aT, cl, aU, aV, aW, cm, cn, co, cp, cq, cr int32
	var aX, cs, ct, cu, ae, cv, B, cw, af, aY, u, cx, aZ, C, cy, cz int32
	var cA, cB, cC, cD, a0, cE, cF, D, ag, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, a1, a2, cO, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, cY int32
	var cZ, a5, a6, c0, ah, c1, v, ai, E, c2, aj, a7, ak, g, f, c3 int32
	var c4, c5, c6, c7, c8, a8, c9, da, F, al, db, dc, dd, de, df, dg int32
	var dh, di, a9, ba, dj, dk, bb, dl, dm, dn, do, dp, dq, dr, bc, ds int32
	var dt, du, bd, dv, be, dw, dx, dy, dz, G, dA, dB, dC, bf, dD, bg int32
	var w, H, dE, dF, I, dG, dH, dI, dJ, dK, dL, am, dM, dN, dO, J int32
	var an, K, dP, dQ, dR, dS, dT, dU, dV, ao, dW, bh, dX, dY, dZ, bi int32
	var d0, d1, bj, d2, d3, d4, d5, d6, d7, ap, d8, d9, ea, bk, eb, bl int32
	var bm, aq, ec, ar, ed, L, N, ee, ef, eg, eh, ei, ej, as, ek, el int32
	var em, O, at, P, en, eo, ep, eq, er, es, et, au, eu, bn, ev, ew int32
	var ex, bo, ey, ez, bp, eA, eB, eC, eD, eE, eF, av, eG, eH, eI, bq int32
	var eJ, br, Q, R, S, T, eK, U, aw, ax, ay, eL, bs, eM, eN, eO int32
	var eP, eQ, az, eR, eS, eT, V, aA, aB, eU, eV, eW, eX, eY, eZ, e0 int32
	var aC, e1, bt, e2, e3, aD, e4, bu, e5, e6, bv, bw, e7, e8, e9, fa int32
	var fb, fc, aE, fd, fe, ff, fg, fh, i, j, k, l, n, fi, fj, fk int32
	var fl, fm, fn, q, fo, fp, fq int32
	_, _ = dZ, ex
	x = 0
	bx = m.G1
	if bx == 2 {
		goto n
	}
	d = l0
	c = l1
	r = l2
	aF = x
	aG = x
	W = x
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	h = x
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	e = aF
	y = aG
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	s = y
	Z = W
u:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(h == aL) != 0 {
		goto v
	}
	B = Z
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	aY = s
	u = B
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	C = aY
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	ah = d
C:
	c1 = m.G1
	if c1 == 0 {
		Q = ah
		R = c
		S = C
		T = u
		goto b
	}
	v = ah
	ai = C
	E = u
d:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	a7 = ai
E:
	ak = v
	g = a7
	f = E
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	be = ak
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	G = be
J:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	bf = G
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	w = bf
	H = c
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	I = H
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bl = w
R:
	bm = bl
	aq = I
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	L = bm
	N = aq
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	br = L
W:
	Q = br
	R = N
	S = g
	T = f
b:
	eK = m.G1
	if eK == 0 {
		goto X
	}
	U = Q
	aw = R
	ax = S
	ay = T
e:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bC
	c = bH
	r = bD
	aF = bE
	aG = bF
	W = bG
	goto o
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = n
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	h = bO
	goto q
r:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	e = aH
	y = base.B2i32(d <= 0)
	goto s
t:
	if y != 0 {
		aY = y
		u = W
		goto y
	}
	X = 2
	aI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(X)%32)+c-4)))
	bS = m.G0
	aJ = 16
	Y = bS - aJ
	m.G0 = Y
	m.StepsLeft = b - 1
	aK = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aK
	bT = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	bU = Fn10845(m, bT)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aJ
	if bU == 0 {
		v = d
		ai = aI
		E = X
		goto d
	}
	s = aI
	Z = X
	goto u
v:
	aa = 0
	bW = m.G1
	if bW == 2 {
		goto ab
	}
	p = s
	aN = aa
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	ab = aa
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	z = aN
	aP = aa
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	A = z
ai:
	cc = m.G1
	aQ = 0
	if base.B2i32(cc == aQ)|base.B2i32(ab == aQ) != 0 {
		goto aj
	}
	ac = p
ak:
	cf = m.G1
	if cf == 0 {
		goto al
	}
	t = ac
	aR = A
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	ad = aR
ao:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ab == 1) != 0 {
		goto ap
	}
	aT = t
aq:
	cl = m.G1
	if cl == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cv = m.G1
	if cv == 1 {
		i = d
		j = c
		k = s
		l = Z
		n = 0
		goto a
	}
	B = ae
	goto w
ab:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	p = b1
	aN = b2
	goto ac
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aW
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ae = 0
	goto c
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aO
	aP = aO & 32768
	goto ag
ah:
	if aP != 0 {
		t = p
		aR = z
		goto am
	}
	A = int32(uint32(z)>>16) & 15
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn6017(m, p, A)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aU = p
		aV = A
		aW = 0
		goto f
	}
	ac = cd
	goto ak
al:
	ae = ac
	goto c
an:
	ch = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ad = ch
	goto ao
ap:
	m.StepsLeft = b - 1
	cj = Fn6017(m, t, ad)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		aU = t
		aV = ad
		aW = aS
		goto f
	}
	aT = cj
	goto aq
ar:
	ae = aT
	goto c
x:
	af = d - 1
	if af != 0 {
		v = af
		ai = s
		E = B
		goto d
	}
	ak = af
	g = 0
	f = B
	goto F
z:
	aZ = base.B2i32(d < 0)
	if d < 0 {
		U = d
		aw = c
		ax = aZ
		ay = u
		goto e
	}
	C = aZ
	goto A
B:
	cz = m.G1
	if cz == 2 {
		goto as
	}
	D = d
	ag = c
at:
	cG = m.G1
	cH = m.G1
	if cH == 2 {
		goto au
	}
	a1 = 0
av:
	if base.B2i32(cG == 0)|base.B2i32(a1 == 0) != 0 {
		goto aw
	}
	a3 = D
ax:
	cQ = m.G1
	if cQ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	c0 = m.G1
	if c0 == a6 {
		i = d
		j = c
		k = C
		l = u
		n = a6
		goto a
	}
	ah = a5
	goto C
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a0)))
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	D = cE
	ag = cF
	goto at
az:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ag
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	a5 = 0
	goto g
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a1 = cN
	goto av
aw:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn11001(m, D, ag, a2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto az
	}
	a3 = cO
	goto ax
ay:
	a5 = a3
	goto g
D:
	aj = 1
	if v != aj {
		U = v
		aw = c
		ax = aj
		ay = E
		goto e
	}
	a7 = aj
	goto E
G:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	F = g
	al = c
aB:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	a9 = 0
aD:
	if base.B2i32(db == 0)|base.B2i32(a9 == 0) != 0 {
		goto aE
	}
	bb = F
aF:
	dl = m.G1
	if dl == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ak
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	be = bd
	goto H
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	F = c9
	al = da
	goto aB
aH:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = al
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 8
	bd = 0
	goto h
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a9 = di
	goto aD
aE:
	ba = 0
	m.StepsLeft = b - 1
	dj = Fn11001(m, F, al, ba)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aH
	}
	bb = dj
	goto aF
aG:
	bd = bb
	goto h
I:
	dx = base.B2i32(f == 2)
	if f == 2 {
		Q = dx
		R = c
		S = g
		T = f
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dz
	G = e + 8
	goto J
K:
	m.StepsLeft = b - 1
	dB = Fn4499(m, f, G, 0, 2, e)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	bf = dB
	goto L
M:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bg
	H = base.B2i32(bg == 10)
	goto N
O:
	if H != 0 {
		bm = w
		aq = H
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = dF
	goto P
Q:
	dH = m.G1
	if dH == 2 {
		goto aI
	}
	J = r
	an = I
	K = w
aJ:
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	ao = 0
aL:
	dW = m.G1
	bh = 0
	if base.B2i32(dW == bh)|base.B2i32(ao == bh) != 0 {
		goto aM
	}
aN:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(ao == 1) != 0 {
		goto aO
	}
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eb = m.G1
	if eb == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	bl = bk
	goto R
aI:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	dN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(am)+8))
	J = dM
	an = dN
	K = dO
	goto aJ
j:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = J
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = K
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bk = 0
	goto i
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ao = dV
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10723(m, J)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bj = 0
		goto j
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn10727(m, J, an, K)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d0 = m.G1
	if d0 == bi {
		bj = bi
		goto j
	}
	goto aP
aQ:
	bk = K
	goto i
T:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == 10 {
		Q = ar
		R = aq
		S = g
		T = f
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = ar
	N = ed
	goto U
V:
	ef = m.G1
	if ef == 2 {
		goto aR
	}
	O = r
	at = N
	P = L
aS:
	en = m.G1
	if en == 2 {
		goto aT
	}
	au = 0
aU:
	eu = m.G1
	bn = 0
	if base.B2i32(eu == bn)|base.B2i32(au == bn) != 0 {
		goto aV
	}
aW:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(au == 1) != 0 {
		goto aX
	}
aY:
	ez = m.G1
	if ez == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eJ = m.G1
	if eJ == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	br = bq
	goto W
aR:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	el = *(*int32)(unsafe.Add(a, uint32(as)+4))
	em = *(*int32)(unsafe.Add(a, uint32(as)+8))
	O = ek
	at = el
	P = em
	goto aS
l:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bp
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = P
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	bq = 0
	goto k
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	au = et
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10723(m, O)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bp = 0
		goto l
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	ex = Fn10727(m, O, at, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ey = m.G1
	if ey == bo {
		bp = bo
		goto l
	}
	goto aY
aZ:
	bq = P
	goto k
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
Y:
	bs = 0
	eM = m.G1
	if eM == 2 {
		goto a0
	}
	V = U
	aA = bs
	aB = 1
a1:
	eU = m.G1
	if eU == 2 {
		goto a2
	}
	aC = bs
a3:
	e1 = m.G1
	bt = 0
	if base.B2i32(e1 == bt)|base.B2i32(aC == bt) != 0 {
		goto a4
	}
	aD = V
a5:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aC == 1) != 0 {
		goto a6
	}
a7:
	e6 = m.G1
	if e6 == 0 {
		goto a8
	}
a9:
	fg = m.G1
	if fg == 1 {
		i = U
		j = aw
		k = ax
		l = ay
		n = 6
		goto a
	}
	goto Z
a0:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	eS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	V = eR
	aA = eS
	aB = eT
	goto a1
m:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bw
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto a9
a2:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aC = e0
	goto a3
a4:
	m.StepsLeft = b - 1
	e2 = Fn10865(m, V, aA, aB)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bv = V
		bw = 0
		goto m
	}
	aD = e2
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5257(m, aD)
	a = m.M
	b = m.StepsLeft
	bu = 1
	e5 = m.G1
	if e5 == bu {
		bv = aD
		bw = bu
		goto m
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bx, by, bz, bA, bB, o, bC, bD, bE, bF, bG, bH, d, c, r int32
	var aF, aG, W, bI, bJ, bK, bL, bM, bN, bO, h, bP, bQ, aH, e, y int32
	var bR, X, aI, bS, aJ, Y, aK, bT, bU, s, Z, bV, aL, aa, bW, bX int32
	var bY, bZ, b0, aM, b1, b2, p, aN, b3, b4, b5, b6, b7, b8, b9, ab int32
	var ca, aO, z, aP, cb, A, cc, aQ, cd, ce, ac, cf, t, aR, cg, ch int32
	var ad, ci, cj, aS, ck, aT, cl, aU, aV, aW, cm, cn, co, cp, cq, cr int32
	var aX, cs, ct, cu, ae, cv, B, cw, af, aY, u, cx, aZ, C, cy, cz int32
	var cA, cB, cC, cD, a0, cE, cF, D, ag, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, a1, a2, cO, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, cY int32
	var cZ, a5, a6, c0, ah, c1, v, ai, E, c2, aj, a7, ak, g, f, c3 int32
	var c4, c5, c6, c7, c8, a8, c9, da, F, al, db, dc, dd, de, df, dg int32
	var dh, di, a9, ba, dj, dk, bb, dl, dm, dn, do, dp, dq, dr, bc, ds int32
	var dt, du, bd, dv, be, dw, dx, dy, dz, G, dA, dB, dC, bf, dD, bg int32
	var w, H, dE, dF, I, dG, dH, dI, dJ, dK, dL, am, dM, dN, dO, J int32
	var an, K, dP, dQ, dR, dS, dT, dU, dV, ao, dW, bh, dX, dY, dZ, bi int32
	var d0, d1, bj, d2, d3, d4, d5, d6, d7, ap, d8, d9, ea, bk, eb, bl int32
	var bm, aq, ec, ar, ed, L, N, ee, ef, eg, eh, ei, ej, as, ek, el int32
	var em, O, at, P, en, eo, ep, eq, er, es, et, au, eu, bn, ev, ew int32
	var ex, bo, ey, ez, bp, eA, eB, eC, eD, eE, eF, av, eG, eH, eI, bq int32
	var eJ, br, Q, R, S, T, eK, U, aw, ax, ay, eL, bs, eM, eN, eO int32
	var eP, eQ, az, eR, eS, eT, V, aA, aB, eU, eV, eW, eX, eY, eZ, e0 int32
	var aC, e1, bt, e2, e3, aD, e4, bu, e5, e6, bv, bw, e7, e8, e9, fa int32
	var fb, fc, aE, fd, fe, ff, fg, fh, i, j, k, l, n, fi, fj, fk int32
	var fl, fm, fn, q, fo, fp, fq int32
	_, _ = dZ, ex
	x = 0
	bx = m.G1
	if bx == 2 {
		goto n
	}
	d = l0
	c = l1
	r = l2
	aF = x
	aG = x
	W = x
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	h = x
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	e = aF
	y = aG
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	s = y
	Z = W
u:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(h == aL) != 0 {
		goto v
	}
	B = Z
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	aY = s
	u = B
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	C = aY
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	ah = d
C:
	c1 = m.G1
	if c1 == 0 {
		Q = ah
		R = c
		S = C
		T = u
		goto b
	}
	v = ah
	ai = C
	E = u
d:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	a7 = ai
E:
	ak = v
	g = a7
	f = E
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	be = ak
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	G = be
J:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	bf = G
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	w = bf
	H = c
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	I = H
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bl = w
R:
	bm = bl
	aq = I
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	L = bm
	N = aq
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	br = L
W:
	Q = br
	R = N
	S = g
	T = f
b:
	eK = m.G1
	if eK == 0 {
		goto X
	}
	U = Q
	aw = R
	ax = S
	ay = T
e:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bC
	c = bH
	r = bD
	aF = bE
	aG = bF
	W = bG
	goto o
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = n
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	h = bO
	goto q
r:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	e = aH
	y = base.B2i32(d <= 0)
	goto s
t:
	if y != 0 {
		aY = y
		u = W
		goto y
	}
	X = 2
	aI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(X)%32)+c-4)))
	bS = m.G0
	aJ = 16
	Y = bS - aJ
	m.G0 = Y
	m.StepsLeft = b - 1
	aK = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aK
	bT = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	bU = Fn10845(m, bT)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aJ
	if bU == 0 {
		v = d
		ai = aI
		E = X
		goto d
	}
	s = aI
	Z = X
	goto u
v:
	aa = 0
	bW = m.G1
	if bW == 2 {
		goto ab
	}
	p = s
	aN = aa
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	ab = aa
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	z = aN
	aP = aa
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	A = z
ai:
	cc = m.G1
	aQ = 0
	if base.B2i32(cc == aQ)|base.B2i32(ab == aQ) != 0 {
		goto aj
	}
	ac = p
ak:
	cf = m.G1
	if cf == 0 {
		goto al
	}
	t = ac
	aR = A
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	ad = aR
ao:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ab == 1) != 0 {
		goto ap
	}
	aT = t
aq:
	cl = m.G1
	if cl == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cv = m.G1
	if cv == 1 {
		i = d
		j = c
		k = s
		l = Z
		n = 0
		goto a
	}
	B = ae
	goto w
ab:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	p = b1
	aN = b2
	goto ac
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aW
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ae = 0
	goto c
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aO
	aP = aO & 32768
	goto ag
ah:
	if aP != 0 {
		t = p
		aR = z
		goto am
	}
	A = int32(uint32(z)>>16) & 15
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn6017(m, p, A)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aU = p
		aV = A
		aW = 0
		goto f
	}
	ac = cd
	goto ak
al:
	ae = ac
	goto c
an:
	ch = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ad = ch
	goto ao
ap:
	m.StepsLeft = b - 1
	cj = Fn6017(m, t, ad)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		aU = t
		aV = ad
		aW = aS
		goto f
	}
	aT = cj
	goto aq
ar:
	ae = aT
	goto c
x:
	af = d - 1
	if af != 0 {
		v = af
		ai = s
		E = B
		goto d
	}
	ak = af
	g = 0
	f = B
	goto F
z:
	aZ = base.B2i32(d < 0)
	if d < 0 {
		U = d
		aw = c
		ax = aZ
		ay = u
		goto e
	}
	C = aZ
	goto A
B:
	cz = m.G1
	if cz == 2 {
		goto as
	}
	D = d
	ag = c
at:
	cG = m.G1
	cH = m.G1
	if cH == 2 {
		goto au
	}
	a1 = 0
av:
	if base.B2i32(cG == 0)|base.B2i32(a1 == 0) != 0 {
		goto aw
	}
	a3 = D
ax:
	cQ = m.G1
	if cQ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	c0 = m.G1
	if c0 == a6 {
		i = d
		j = c
		k = C
		l = u
		n = a6
		goto a
	}
	ah = a5
	goto C
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a0)))
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	D = cE
	ag = cF
	goto at
az:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ag
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	a5 = 0
	goto g
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a1 = cN
	goto av
aw:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn11001(m, D, ag, a2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto az
	}
	a3 = cO
	goto ax
ay:
	a5 = a3
	goto g
D:
	aj = 1
	if v != aj {
		U = v
		aw = c
		ax = aj
		ay = E
		goto e
	}
	a7 = aj
	goto E
G:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	F = g
	al = c
aB:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	a9 = 0
aD:
	if base.B2i32(db == 0)|base.B2i32(a9 == 0) != 0 {
		goto aE
	}
	bb = F
aF:
	dl = m.G1
	if dl == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ak
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	be = bd
	goto H
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	F = c9
	al = da
	goto aB
aH:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = al
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 8
	bd = 0
	goto h
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a9 = di
	goto aD
aE:
	ba = 0
	m.StepsLeft = b - 1
	dj = Fn11001(m, F, al, ba)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aH
	}
	bb = dj
	goto aF
aG:
	bd = bb
	goto h
I:
	dx = base.B2i32(f == 2)
	if f == 2 {
		Q = dx
		R = c
		S = g
		T = f
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dz
	G = e + 8
	goto J
K:
	m.StepsLeft = b - 1
	dB = Fn4499(m, f, G, 0, 2, e)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	bf = dB
	goto L
M:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bg
	H = base.B2i32(bg == 10)
	goto N
O:
	if H != 0 {
		bm = w
		aq = H
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = dF
	goto P
Q:
	dH = m.G1
	if dH == 2 {
		goto aI
	}
	J = r
	an = I
	K = w
aJ:
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	ao = 0
aL:
	dW = m.G1
	bh = 0
	if base.B2i32(dW == bh)|base.B2i32(ao == bh) != 0 {
		goto aM
	}
aN:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(ao == 1) != 0 {
		goto aO
	}
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eb = m.G1
	if eb == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	bl = bk
	goto R
aI:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	dN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(am)+8))
	J = dM
	an = dN
	K = dO
	goto aJ
j:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = J
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = K
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bk = 0
	goto i
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ao = dV
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10723(m, J)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bj = 0
		goto j
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn10727(m, J, an, K)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d0 = m.G1
	if d0 == bi {
		bj = bi
		goto j
	}
	goto aP
aQ:
	bk = K
	goto i
T:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == 10 {
		Q = ar
		R = aq
		S = g
		T = f
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = ar
	N = ed
	goto U
V:
	ef = m.G1
	if ef == 2 {
		goto aR
	}
	O = r
	at = N
	P = L
aS:
	en = m.G1
	if en == 2 {
		goto aT
	}
	au = 0
aU:
	eu = m.G1
	bn = 0
	if base.B2i32(eu == bn)|base.B2i32(au == bn) != 0 {
		goto aV
	}
aW:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(au == 1) != 0 {
		goto aX
	}
aY:
	ez = m.G1
	if ez == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eJ = m.G1
	if eJ == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	br = bq
	goto W
aR:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	el = *(*int32)(unsafe.Add(a, uint32(as)+4))
	em = *(*int32)(unsafe.Add(a, uint32(as)+8))
	O = ek
	at = el
	P = em
	goto aS
l:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bp
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = P
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	bq = 0
	goto k
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	au = et
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10723(m, O)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bp = 0
		goto l
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	ex = Fn10727(m, O, at, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ey = m.G1
	if ey == bo {
		bp = bo
		goto l
	}
	goto aY
aZ:
	bq = P
	goto k
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
Y:
	bs = 0
	eM = m.G1
	if eM == 2 {
		goto a0
	}
	V = U
	aA = bs
	aB = 1
a1:
	eU = m.G1
	if eU == 2 {
		goto a2
	}
	aC = bs
a3:
	e1 = m.G1
	bt = 0
	if base.B2i32(e1 == bt)|base.B2i32(aC == bt) != 0 {
		goto a4
	}
	aD = V
a5:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aC == 1) != 0 {
		goto a6
	}
a7:
	e6 = m.G1
	if e6 == 0 {
		goto a8
	}
a9:
	fg = m.G1
	if fg == 1 {
		i = U
		j = aw
		k = ax
		l = ay
		n = 6
		goto a
	}
	goto Z
a0:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	eS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	V = eR
	aA = eS
	aB = eT
	goto a1
m:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bw
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto a9
a2:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aC = e0
	goto a3
a4:
	m.StepsLeft = b - 1
	e2 = Fn10865(m, V, aA, aB)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bv = V
		bw = 0
		goto m
	}
	aD = e2
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5257(m, aD)
	a = m.M
	b = m.StepsLeft
	bu = 1
	e5 = m.G1
	if e5 == bu {
		bv = aD
		bw = bu
		goto m
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5371(m *base.Module, l0 int32) int32 {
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
	if w == 27753360 {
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
	Fn5123(m, d, 27753360)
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
	y = 25333726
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
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = ce
	goto al
am:
	aS = 0
	m.StepsLeft = b - 1
	cg = Fn9569(m, ac, y, ab, aS)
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
	cO = Fn7639(m, ae)
	a = m.M
	b = m.StepsLeft
	C = cO
	D = 2
	ah = ag
	E = ag + 15
	goto av
aw:
	m.StepsLeft = b - 1
	cQ = Fn10624(m, C, E, 4968)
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
	cV = Fn9578(m, F)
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
	dt = Fn7683(m, h, 5, 25251004, 3377)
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
	dx = Fn9672(m, ak, J)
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
	dL = Fn9583(m, e, 25336673, bg)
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
	ea = Fn7683(m, i, 5, 25251004, 3377)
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
	ee = Fn9672(m, as, N)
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
	es = Fn9583(m, e, 25332859, bq)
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
	eN = Fn10932(m, Q, aA, aB, aC, bt)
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
	Fn5124(m, s, 25215090)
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
func Fn5409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	cg = Fn5802(m, 24)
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
	cj = Fn5649(m, u, 8199, 24)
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
	aU = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aU
	Q = aU
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn5648(m, Q, P, 7, 24)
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
	cs = Fn5746(m, 0, 4)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	c7 = Fn10011(m, 25246870, 7)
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
	*(*int32)(unsafe.Add(a, _consts[39])) = aw
	goto aQ
aB:
	bb = 0
	m.StepsLeft = b - 1
	db = Fn11080(m, e, z, bb, bb, e)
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
	df = Fn9633(m, V)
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
	dk = Fn5444(m, W)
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
	dA = Fn5441(m, k, aa, ab, ac)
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
	Fn5113(m, 25296007, B)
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
	d0 = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	aF = d0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5292(m, aF, A)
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
	Fn5634(m)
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
func Fn5436(m *base.Module, l0 int32) int32 {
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
	a0 = Fn10216(m, 2634, v, -1, ah, 4)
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
	bg = Fn9585(m, i, j, u)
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
	bs = Fn10216(m, 2634, F, -1, 0, 4)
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
func Fn5716(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, at, au, av, aw, ax, h, ay, az, aA, aB, aC, aD, c, P, x int32
	var Q, R, S, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM, T, z, q int32
	var aN, A, U, r, V, aO, B, W, aP, o, C, X, aQ, D, s, E int32
	var aR, aS, Y, aT, aU, aV, aW, Z, aX, aa, aY, ab, F, ac, aZ, t int32
	var G, e, f, a0, b, a1, a2, ad, ae, a3, u, H, af, a4, a5, a6 int32
	var i, a7, ag, ah, v, ai, aj, I, a8, ak, j, k, l, J, K, L int32
	var a9, al, ba, bb, p, am, w, bc, bd, be, N, O, bf, an, bg, bh int32
	var bi, ao, ap, aq, ar, as, bj, bk, bl, bm, bn, bo, n, bp, bq, br int32
	var bs int64
	g = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	c = l0
	P = g
	x = g
	Q = g
	R = g
	S = g
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	y = g
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	z = Q
	q = S
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	t = P
	G = x
	e = z
	f = R
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	J = t
	K = G
	L = f
n:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(y == al) != 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto b
	}
	p = J
	am = K
	w = L
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	N = am
	O = e
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(y == 1) != 0 {
		goto t
	}
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
x:
	m.StepsLeft = d
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ay
	P = aD
	x = az
	Q = aC
	R = aA
	S = aB
	goto f
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = q
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = d
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	y = aK
	goto h
i:
	aM = m.G0
	T = aM - 16
	m.G0 = T
	z = base.B2i32(c == 0)
	q = T
	goto j
k:
	if z != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	if U == A {
		goto y
	}
	o = U
	C = x
z:
	X = o + 156
	if o != 0 {
		goto A
	}
B:
	D = C
	s = o
	E = X
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if aR == 1 {
		goto C
	}
D:
	if s == 0 {
		goto E
	}
	Z = s + 328
F:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aX
G:
	ab = D
	F = E
	ac = aa
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	t = aZ
	G = ab
	e = ac
	f = F
	goto l
I:
	aY = *(*int32)(unsafe.Add(a, uint32(o+328)))
	ab = C
	F = X
	ac = aY
	goto H
y:
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	V = 156
	aO = base.B2i32(r == 0)
	if r == 0 {
		D = aO
		s = A
		E = V
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(r+28)))
	W = base.B2i32(B == 0)
	if B == 0 {
		D = W
		s = A
		E = V
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B+12)))
	o = aP
	C = W
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aQ == 0 {
		goto I
	}
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aT != 0 {
		Z = Y
		goto F
	}
	goto D
E:
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	aa = aW
	goto G
m:
	if t != 0 {
		p = t
		am = G
		w = f
		goto q
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a1 = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		j = b
		k = a1
		l = f
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	ad = 0
	ae = base.B2i32(a2 == ad)
	if ae == ad {
		goto J
	}
	a5 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = a5
		k = ae
		l = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	i = a6
K:
	bs = *(*int64)(unsafe.Add(a, uint32(i+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ag = base.I32_wrap_i64(int64(uint64(bs*base.I64_extend_i32_u(c-a7)) >> 48))
	ah = int32(1) << (uint(ag) % 32)
	v = i + int32(uint32(ag)>>3)&8188 + 1852
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = ah & ai
	if aj != 0 {
		j = i
		k = aj
		l = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(ah) | int64(ai))
	I = i + 24
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	ak = a8 + 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ak)
	j = I
	k = ak
	l = v
a:
	J = j
	K = k
	L = l
	goto n
J:
	a3 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = b
		k = a3
		l = f
		goto a
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	af = *(*int32)(unsafe.Add(a, uint32(H+36)))
	a4 = base.B2i32(base.B2i32(b&128 == u)&base.B2i32(e != af) == u)
	if base.B2i32(b&128 == u)&base.B2i32(e != af) == u {
		i = H
		goto K
	}
	j = H
	k = a4
	l = f
	goto a
o:
	m.StepsLeft = d - 1
	Fn5713(m, e, c)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ao = J
		ap = K
		aq = e
		ar = L
		as = 0
		goto c
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	N = be
	O = bd
	goto s
t:
	m.StepsLeft = d - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c, N)
	a = m.M
	d = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		ao = p
		ap = N
		aq = O
		ar = w
		as = an
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	goto b
w:
	m.G0 = q + 16
	goto x
}
func Fn6430(m *base.Module, l0 int32, l1 int32) int32 {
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
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	y = 28507408
	ah = cl
	r = a0
	goto ae
af:
	if ah != 0 {
		A = y
		goto c
	}
	m.StepsLeft = b - 1
	a1 = Fn11158(m)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a3 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	a4 = Fn11158(m)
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
	ct = Fn6411(m)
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
	c6 = Fn9657(m, j, E, H)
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
	dd = Fn9656(m, j, K, L)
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
	Fn9636(m, N, j)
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
	dw = Fn7468(m, c)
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
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	dS = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	ay = dR
	az = dS
	goto aP
aQ:
	m.StepsLeft = b - 1
	dU = Fn9538(m, ay, S, ax, az)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	er = Fn10932(m, X, aB, aC, aD, bt)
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
	eG = *(*int32)(unsafe.Add(a, _consts[42]))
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
	eJ = Fn10011(m, 25297814, 4)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = aG
	goto a5
U:
	eN = m.G0
	by = 16
	aH = eN - by
	m.G0 = aH
	m.StepsLeft = b - 1
	bz = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bz
	eO = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	eP = Fn10845(m, eO)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	fg = Fn11086(m, aT, aK, aL, aM, aN, ac, aR)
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
func Fn6480(m *base.Module, l0 int32) int32 {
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
	Fn9582(m, d)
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
	Fn6322(m, c)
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
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	q = bj
	goto ao
ap:
	if q != 0 {
		s = q
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[46]))
	if !(0 <= C) {
		E = C
		r = 0
		goto aq
	}
	ai = C & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[47]))
	if ai < bl {
		goto ax
	}
	D = 0
ay:
	*(*int32)(unsafe.Add(a, _consts[45])) = D
	G = D
	goto d
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[48])))
	D = bm
	goto ay
ar:
	m.StepsLeft = b - 1
	bo = Fn4662(m)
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
	br = *(*int32)(unsafe.Add(a, _consts[47]))
	if br <= ak {
		s = 0
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak<<4)+uint32(_consts[48])))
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
	bI = Fn6584(m, c, i)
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
	Fn5227(m, j)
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
	bP = *(*int32)(unsafe.Add(a, _consts[44]))
	t = bP
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5083(m, t, 25238680, 0)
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
	at = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = at
	N = at
	O = L
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn10210(m, N)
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
	co = *(*int32)(unsafe.Add(a, _consts[44]))
	v = co
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5083(m, v, 27754832, 0)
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
	aA = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	T = aA
	U = S
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn10210(m, T)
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
	cX = *(*int32)(unsafe.Add(a, _consts[44]))
	V = cX
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5083(m, V, 27754832, 0)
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
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9582(m, d)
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
	Fn6328(m, f, aj)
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
	br = *(*int32)(unsafe.Add(a, _consts[44]))
	x = br
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5083(m, x, 25238680, 0)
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
	Fn10211(m)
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
	by = *(*int32)(unsafe.Add(a, _consts[44]))
	y = by
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5083(m, y, 27754832, 0)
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
	bD = *(*int32)(unsafe.Add(a, _consts[44]))
	J = bD
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5083(m, J, 25249444, 0)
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
	bW = Fn6329(m, d, 5, q)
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
	b1 = Fn7468(m, j)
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
	Fn5227(m, d)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[44]))
	z = b8
	goto N
O:
	m.StepsLeft = b - 1
	Fn5083(m, z, 25238680, 0)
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
	aw = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aw
	S = aw
	T = R
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10210(m, S)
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
	cH = *(*int32)(unsafe.Add(a, _consts[44]))
	B = cH
	goto V
W:
	m.StepsLeft = b - 1
	Fn5083(m, B, 27754832, 0)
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
	c2 = Fn10865(m, C, W, X)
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
	Fn5257(m, Z)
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
func Fn6659(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if D == 27755056 {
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
	Fn5123(m, p, 27755056)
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
	Fn5124(m, x, 25219213)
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
	if J == 27755056 {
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
	Fn5123(m, ae, 27755056)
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
	cb = Fn6658(m, d, O, q)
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
	cf = Fn6658(m, d, Q, R)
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
	Fn5124(m, r, 25219213)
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
	cm = *(*int32)(unsafe.Add(a, _consts[49]))
	P = cm
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, P, 25377136, 0)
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
	cr = *(*int32)(unsafe.Add(a, _consts[50]))
	am = cr
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5083(m, am, 25377432, 0)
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
func Fn6663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ap = 25377976
M:
	aq = K + q
	ar = ap
	goto m
L:
	ap = 25377977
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
	bB = Fn9422(m, R, S, o)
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
	Z = 25171786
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
	ca = Fn9422(m, Y, Z, z)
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
	cp = Fn9583(m, h, 25385131, 3)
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
	af = 25208952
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
	cN = Fn9422(m, ae, af, E)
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
		s = 25377976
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
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var n, h, i, f, F, aa, ab, G, t, aV, aW, aX, aY, aZ, a0, a1 int32
	var u, a2, a3, H, a4, v, w, d, a5, ac, ad, I, a6, a7, a8, a9 int32
	var ba, J, bb, bc, K, ae, bd, be, bf, bg, bh, bi, bj, L, bk, bl int32
	var af, g, ag, bm, bn, bo, ah, bp, bq, br, bs, ai, bt, bu, aj, bv int32
	var bw, bx, by, bz, bA, N, bB, bC, bD, ak, bE, x, bF, al, bG, bH int32
	var am, y, O, bI, bJ, an, bK, j, bL, ao, P, bM, ap, bN, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, Q, aA, z, A, aB, aC, bO, aD int32
	var aE, o, B, C, bP, bQ, bR, k, bS, R, p, D, bT, bU, bV, E int32
	var q, bW, r, s, bX, S, T, U, V, W, X, Y, bY, bZ, b0, b1 int32
	var b2, b3, e, b4, b5, b6 int32
	var b7, aF, aG, Z int64
	l = 0
	aH = m.G1
	if aH == 2 {
		goto f
	}
	n = l0
	h = l1
	i = l2
	f = l3
	F = l4
	aa = l
	ab = l
	G = l
	t = l
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	u = l
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	v = F
	w = aa
	d = ab
k:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(u == ac) != 0 {
		goto l
	}
	x = w
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	y = v
	O = G
o:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	j = y
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	aw = i
	ax = f
	ay = j
	az = x
	Q = O
s:
	aA = aw
	z = ax
	A = ay
	aB = az
	aC = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto u
	}
	o = aA
	B = aB
	C = aC
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	p = o
	D = B
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		r = p
		s = D
		goto a
	}
	E = p
	q = D
c:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	r = E
	s = q
a:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	n = aM
	h = aU
	i = aN
	f = aO
	F = aP
	aa = aQ
	ab = aR
	G = aS
	t = aT
	goto g
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 36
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
	u = a1
	goto i
j:
	a3 = m.G0
	H = a3 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = 0
	w = a4
	d = H
	goto k
l:
	ad = 4
	I = 0
	a6 = m.G1
	if a6 == 2 {
		goto C
	}
	K = w
	ae = I
	aF = 0
D:
	bd = m.G1
	if bd == 2 {
		goto E
	}
	L = I
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	g = ae
	Z = aF
	ag = I
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
J:
	bo = m.G1
	ah = 0
	if base.B2i32(bo == ah)|base.B2i32(L == ah) != 0 {
		goto K
	}
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
P:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(L == 1) != 0 {
		goto Q
	}
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		S = i
		T = f
		U = v
		V = w
		W = G
		X = t
		Y = 0
		goto b
	}
	x = ak
	goto m
C:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = bb
	ae = bc
	aF = b7
	goto D
e:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = Z
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	ak = 0
	goto d
E:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	L = bj
	goto F
G:
	bl = m.G0
	af = bl - 16
	m.G0 = af
	aG = base.I64_extend_i32_u(ad) * base.I64_extend_i32_u(f)
	g = af
	Z = aG
	ag = base.B2i32(int64(uint64(aG)>>32) == 0)
	goto H
I:
	if ag != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bn = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	goto J
K:
	m.StepsLeft = b - 1
	Fn5633(m, K, 25172945, g)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aj = 0
		goto e
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = g + 16
	ak = base.I32_wrap_i64(Z)
	goto d
Q:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bt = m.G1
	if bt == ai {
		aj = ai
		goto e
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	bG = base.B2i32(al&16 == 0)
	if al&16 == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+8)))
	am = bH
U:
	y = am + 44
	O = bG
	goto o
T:
	am = v
	goto U
p:
	m.StepsLeft = b - 1
	bJ = Fn6798(m, y, x)
	a = m.M
	b = m.StepsLeft
	an = 1
	bK = m.G1
	if bK == an {
		S = i
		T = f
		U = y
		V = x
		W = O
		X = t
		Y = an
		goto b
	}
	j = bJ
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao + P
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + P
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(j+P))) = bN
	aq = base.B2i32(f == 2)
	if aq == 0 {
		goto V
	}
	at = aq
W:
	au = h + 24
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	*(*int32)(unsafe.Add(a, uint32(h+16))) = f
	*(*int32)(unsafe.Add(a, uint32(h+12))) = i
	av = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[51]))))
	aw = av
	ax = 0
	ay = av + 27760032
	az = at
	Q = au
	goto s
V:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = as
	at = as
	goto W
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aE = aD - 67
	o = aE
	B = aD
	C = base.B2i32(19 < uint32(aE))
	goto v
w:
	if C != 0 {
		E = o
		q = B
		goto c
	}
	bQ = base.B2i32(int32(1)<<(uint(o)%32)&589857 == 0)
	if int32(1)<<(uint(o)%32)&589857 == 0 {
		E = bQ
		q = B
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = *(*int32)(unsafe.Add(a, uint32(z+bR)))
	bS = base.B2i32(k == 0)
	if k == 0 {
		r = k
		s = bS
		goto a
	}
	R = k & 3
	if R != 0 {
		r = k
		s = R
		goto a
	}
	p = k
	D = R
	goto x
y:
	m.StepsLeft = b - 1
	Fn5653(m, n, p)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		S = p
		T = z
		U = A
		V = D
		W = Q
		X = C
		Y = 2
		goto b
	}
	goto z
A:
	if q != 0 {
		r = E
		s = q
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
B:
	aA = r
	z = z + 4
	A = A + 1
	aB = s
	aC = C
	goto t
}
func Fn7012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bE, bF, bG, bH, bI, l, bJ, bK, bL, bM, bN, bO, W, c, aN int32
	var p, aO, aP, bP, bQ, bR, bS, bT, bU, bV, q, bW, bX, X, r, B int32
	var s, bY, bZ, t, C, b0, aQ, u, b1, b2, b3, b4, b5, f, b6, b7 int32
	var b8, b9, ca, cb, cc, Y, v, Z, aR, aS, D, E, cd, ce, cf, cg int32
	var ch, ci, cj, F, ck, cl, aT, G, H, cm, cn, I, co, aU, aV, cp int32
	var cq, w, cr, aW, J, cs, aX, ct, aY, cu, g, cv, aZ, cw, a0, aa int32
	var ab, cx, cy, cz, ac, cA, ad, ae, af, ag, ah, cB, cC, cD, cE, cF int32
	var cG, h, cH, cI, cJ, a1, cK, ai, cL, aj, a2, cM, x, ak, a3, a4 int32
	var a5, a6, a7, a8, y, cN, i, al, am, cO, an, ao, ap, aq, cP, a9 int32
	var ba, ar, as, cQ, at, au, av, cR, bb, cS, cT, cU, cV, cW, bc, cX int32
	var cY, aw, bd, cZ, c0, c1, c2, c3, c4, c5, be, c6, c7, K, c8, ax int32
	var ay, c9, bf, da, db, dc, dd, de, df, dg, dh, bg, di, dj, dk, bh int32
	var dl, dm, L, d, z, dn, bi, A, do, dp, dq, dr, ds, N, dt, du int32
	var dv, dw, j, bj, bk, az, dx, dy, dz, dA, dB, dC, dD, O, dE, dF int32
	var bl, dG, aA, e, bm, dH, bn, aB, aC, dI, aD, dJ, bo, dK, dL, P int32
	var dM, dN, bp, dO, aE, dP, bq, br, dQ, dR, dS, aF, aG, aH, dT, dU int32
	var dV, dW, dX, dY, Q, dZ, d0, d1, bs, d2, n, d3, bt, aI, d4, aJ int32
	var bu, d5, bv, d6, d7, bw, d8, d9, ea, eb, ec, bx, ed, ee, aK, by int32
	var ef, eg, eh, ei, ej, ek, el, bz, em, en, R, eo, aL, aM, ep, bA int32
	var eq, er, es, et, eu, ev, ew, ex, bB, ey, ez, eA, eB, eC, S, T int32
	var U, V, eD, eE, eF, eG, eH, eI, o, eJ, eK, eL int32
	var bC, bD int64
	k = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	W = l0
	c = l1
	aN = k
	p = k
	aO = k
	aP = k
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	q = k
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	r = aN
	B = aO
	s = aP
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	t = r
	C = B
q:
	b0 = m.G1
	aQ = 0
	if base.B2i32(b0 == aQ)|base.B2i32(q == aQ) != 0 {
		goto r
	}
	ai = C
s:
	cL = m.G1
	if cL == 0 {
		a7 = t
		a8 = p
		y = ai
		goto t
	}
	aj = t
	a2 = ai
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	a4 = aj
	a5 = p
	a6 = a2
w:
	a7 = a4
	a8 = a5
	y = a6
t:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	at = a7
	au = a8
	av = y
y:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	L = at
	d = au
	z = av
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	n = L
D:
	d3 = m.G1
	if d3 == 0 {
		goto E
	}
F:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
H:
	eC = m.G1
	if eC == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = bJ
	c = bO
	aN = bK
	p = bL
	aO = bM
	aP = bN
	goto k
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = V
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	m.StepsLeft = b
	return 0
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	q = bV
	goto m
n:
	bX = m.G0
	X = bX - 16
	m.G0 = X
	r = X
	B = base.B2i32(uint32(c) < 256)
	s = X
	goto o
p:
	if B != 0 {
		aj = r
		a2 = B
		goto u
	}
	bZ = base.B2i32(1073741824 <= uint32(c))
	if 1073741824 <= uint32(c) {
		at = r
		au = p
		av = bZ
		goto y
	}
	t = r + 12
	C = c << 2
	goto q
r:
	u = 0
	b1 = m.G1
	if b1 == 2 {
		goto J
	}
	Y = t
	v = C
	Z = 1
	aR = u
	aS = u
	D = u
	E = u
K:
	cd = m.G1
	if cd == 2 {
		goto L
	}
	F = u
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	G = aR
	H = aS
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	I = Y
Q:
	co = m.G1
	aU = 0
	if base.B2i32(co == aU)|base.B2i32(F == aU) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	w = I
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	J = G
W:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(F == 1) != 0 {
		goto X
	}
	g = J
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	aa = D
	ab = E
aa:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(F == 2) != 0 {
		goto ab
	}
	ac = w
ac:
	cA = m.G1
	if cA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		S = t
		T = p
		U = C
		V = 0
		goto a
	}
	ai = a1
	goto s
J:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 28
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = b6
	v = cc
	Z = b7
	aR = b8
	aS = b9
	D = ca
	E = cb
	goto K
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ah
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	a1 = 0
	goto e
L:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	F = cj
	goto M
N:
	cl = m.G0
	aT = cl - 16
	m.G0 = aT
	G = base.B2i32(0 <= v)
	H = aT
	goto O
P:
	if G != 0 {
		w = Y
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	I = cn
	goto Q
R:
	aV = 0
	m.StepsLeft = b - 1
	Fn5083(m, I, 25357428, aV)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ad = I
		ae = G
		af = D
		ag = E
		ah = aV
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	aW = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aW
	J = aW
	goto W
X:
	aX = 0
	m.StepsLeft = b - 1
	ct = Fn5645(m, J, aX, 32794, 1610612736, aX, 16)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cu = m.G1
	if cu == aY {
		ad = w
		ae = J
		af = D
		ag = E
		ah = aY
		goto b
	}
	g = ct
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5655(m, g)
	a = m.M
	b = m.StepsLeft
	aZ = g + 12
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cw)
	a0 = g + 4
	*(*int64)(unsafe.Add(a, uint32(a0))) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	aa = aZ
	ab = a0
	goto aa
ab:
	m.StepsLeft = b - 1
	cy = Fn5822(m, v)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ad = w
		ae = g
		af = aa
		ag = ab
		ah = 2
		goto b
	}
	ac = cy
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = v
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	m.G0 = H + 16
	a1 = ac
	goto e
v:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	ak = aj - (c<<2+15)&-16
	m.G0 = ak
	a3 = base.B2i32(c == x)
	if c == x {
		L = a3
		d = x
		z = ak
		goto d
	}
	a4 = a3
	a5 = x
	a6 = ak
	goto w
x:
	i = 0
	al = k
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al<<2+W)))
	if am&1 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cO = Fn10019(m, am)
	a = m.M
	b = m.StepsLeft
	an = cO
ag:
	ao = 0
	if i <= ao {
		ba = ao
		goto f
	}
	ap = y
	aq = ao
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if an == cP {
		ba = aq
		goto f
	}
	a9 = aq + 1
	if a9 != i {
		ap = ap + 4
		aq = a9
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(y+i<<2))) = an
	ar = i + 1
aj:
	as = al + 1
	cQ = base.B2i32(as != c)
	if as != c {
		i = ar
		al = as
		goto ae
	}
	L = cQ
	d = ar
	z = y
	goto d
af:
	an = am<<8 | 14
	goto ag
f:
	if i != ba {
		ar = i
		goto aj
	}
	goto ai
z:
	bb = 0
	cS = m.G1
	if cS == 2 {
		goto ak
	}
	aw = c
	bd = bb
al:
	cZ = m.G1
	if cZ == 2 {
		goto am
	}
	be = bb
an:
	c6 = m.G1
	if c6 == 0 {
		goto ao
	}
	ax = aw
	ay = bd
ap:
	c9 = m.G1
	bf = 0
	if base.B2i32(c9 == bf)|base.B2i32(be == bf) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
at:
	bh = 1
	dl = m.G1
	if dl == bh {
		S = at
		T = au
		U = av
		V = bh
		goto a
	}
	goto A
ak:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	cY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aw = cX
	bd = cY
	goto al
au:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ax
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ay
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto at
am:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	be = c5
	goto an
ao:
	c7 = m.G0
	K = c7 - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 4
	c8 = *(*int32)(unsafe.Add(a, _consts[22]))
	ax = c8
	ay = K
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5083(m, ax, 25350601, ay)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto au
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bi = 8
	A = 0
	do = m.G1
	if do == 2 {
		goto av
	}
	j = 4
	bj = A
	bk = A
	az = A
aw:
	dx = m.G1
	if dx == 2 {
		goto ax
	}
	O = A
ay:
	dE = m.G1
	if dE == 0 {
		goto az
	}
	aA = bj
	e = bk
	bm = A
	bD = 0
aA:
	dH = m.G1
	if dH == 0 {
		goto aB
	}
	aD = az
aC:
	dJ = m.G1
	bo = 0
	if base.B2i32(dJ == bo)|base.B2i32(O == bo) != 0 {
		goto aD
	}
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	P = aD
aG:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(O == 1) != 0 {
		goto aH
	}
	aE = j
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
	bq = aE
	br = P
aK:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(O == 2) != 0 {
		goto aL
	}
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		S = L
		T = d
		U = z
		V = 2
		goto a
	}
	n = bs
	goto D
av:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	du = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	j = dt
	bj = dw
	bk = du
	az = dv
	goto aw
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aH
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	bs = 0
	goto g
ax:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	O = dD
	goto ay
az:
	dF = m.G0
	bl = dF - 16
	m.G0 = bl
	bC = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(j)
	dG = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = dG
	e = bl
	bm = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	bD = bC
	goto aA
aB:
	if bm == 0 {
		goto aO
	}
	aC = az
aP:
	m.StepsLeft = b - 1
	dI = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		bq = j
		br = aC
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	aD = aC
	goto aC
aO:
	bn = base.I32_wrap_i64(bD)
	aB = bn + bi
	if uint32(bn) <= uint32(aB) {
		P = aB
		goto aG
	}
	aC = aB
	goto aP
aD:
	m.StepsLeft = b - 1
	Fn5633(m, aA, 25172905, e)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aF = j
		aG = aD
		aH = 0
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	dN = Fn5822(m, P)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dO = m.G1
	if dO == bp {
		aF = j
		aG = P
		aH = bp
		goto c
	}
	aE = dN
	goto aI
aJ:
	m.G0 = e + 16
	bs = aE
	goto g
aL:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aF = bq
		aG = br
		aH = 2
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 0
	if !(uint32(d) < 1073741824) {
		goto F
	}
	if d == 0 {
		goto h
	}
	bt = d << 2
	if bt == 0 {
		goto h
	}
	base.MemoryCopy(m, n+8, z, bt)
h:
	aI = s + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d4 == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu
	if aJ == bu {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	bv = aJ + 4
	d6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = 0
	m.StepsLeft = b - 1
	Fn5847(m, d6, d5)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = s + 16
	m.StepsLeft = b
	return n
G:
	bw = 0
	d8 = m.G1
	if d8 == 2 {
		goto aQ
	}
	aK = 4
	by = bw
aR:
	ef = m.G1
	if ef == 2 {
		goto aS
	}
	bz = bw
aT:
	em = m.G1
	if em == 0 {
		goto aU
	}
	aL = aK
	aM = by
aV:
	ep = m.G1
	bA = 0
	if base.B2i32(ep == bA)|base.B2i32(bz == bA) != 0 {
		goto aW
	}
aX:
	er = m.G1
	if er == 0 {
		goto aY
	}
aZ:
	eB = m.G1
	if eB == 1 {
		S = n
		T = d
		U = z
		V = 3
		goto a
	}
	goto H
aQ:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bx)))
	ee = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aK = ed
	by = ee
	goto aR
a0:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aL
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aM
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	goto aZ
aS:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bz = el
	goto aT
aU:
	en = m.G0
	R = en - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d
	eo = *(*int32)(unsafe.Add(a, _consts[22]))
	aL = eo
	aM = R
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5083(m, aL, 25350601, aM)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto a0
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7048(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, as, at, au, av, aw, i, ax, ay, az, aA, aB, aC, h, n, P int32
	var Q, R, E, aD, aE, aF, aG, aH, aI, aJ, j, aK, aL, S, T, aM int32
	var F, c, e, aN, U, G, aO, aP, aQ, aR, aS, V, aT, aU, o, W int32
	var aV, aW, aX, aY, aZ, a0, a1, X, a2, Y, Z, x, a3, H, aa, a4 int32
	var a5, ab, a6, y, a7, ac, ad, a8, a9, ae, ba, bb, bc, bd, be, bf int32
	var bg, bh, af, bi, bj, bk, ag, bl, p, bm, bn, ah, bo, z, f, bp int32
	var bq, ai, br, I, bs, J, bt, aj, bu, A, bv, bw, bx, ak, d, al int32
	var by, am, bz, bA, B, C, D, bB, an, bC, bD, ao, bE, ap, aq, ar int32
	var q, g, K, bF, bG, bH, L, N, O, bI, bJ, bK, bL, r, s, t int32
	var u, v, w, bM, bN, bO, bP, bQ, bR, k, bS, bT, bU int32
	_ = bJ
	l = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	h = l0
	n = l1
	P = l
	Q = l
	R = l
	E = l
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	j = l
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	F = P
	c = Q
	e = R
j:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(j == U) != 0 {
		goto k
	}
	p = F
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	z = n
	f = E
n:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	I = z
p:
	bs = m.G1
	if bs != 0 {
		goto q
	}
	J = base.B2i32(I == 0)
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	A = J
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	ak = e
v:
	d = A
	al = ak
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	B = h
	C = p
	D = al
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	ao = B
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	L = ao
	N = d
	O = C
C:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = ax
	n = aC
	P = ay
	Q = az
	R = aA
	E = aB
	goto f
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = w
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	m.StepsLeft = b
	return
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	j = aJ
	goto h
i:
	aL = m.G0
	S = aL - 16
	m.G0 = S
	T = n + 12
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	F = T
	c = S
	e = aM
	goto j
k:
	G = 0
	aO = m.G1
	if aO == 2 {
		goto H
	}
	o = n
	W = G
I:
	aV = m.G1
	if aV == 2 {
		goto J
	}
	X = G
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	Z = G
	x = W
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	y = o
O:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(X == ac) != 0 {
		goto P
	}
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	ae = y
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		r = h
		s = n
		t = F
		u = e
		v = E
		w = 0
		goto a
	}
	p = ag
	goto l
H:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = aT
	W = aU
	goto I
U:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = x
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	ag = 0
	goto c
J:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	X = a1
	goto K
L:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = base.B2i32(Y&131072 == 0)
	x = Y
	goto M
N:
	if Z != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if H == 0 {
		goto d
	}
	aa = H + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if a4&32 != 0 {
		goto V
	}
	ab = aa
W:
	if ab != 0 {
		ae = o
		goto S
	}
d:
	a6 = *(*int32)(unsafe.Add(a, _consts[52]))
	y = a6
	goto O
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a5
	goto W
P:
	ad = 0
	m.StepsLeft = b - 1
	Fn5083(m, y, 25221896, ad)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto U
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(ae+72)))
	ag = bb&7 | (int32(uint32(x)>>13)&32 | int32(uint32(x)>>12)&16)
	goto c
m:
	bn = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ah = 4
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ah)))
	z = c + ah
	f = bo
	goto n
o:
	m.StepsLeft = b - 1
	bq = Fn9448(m, f, e, z)
	a = m.M
	b = m.StepsLeft
	ai = 1
	br = m.G1
	if br == ai {
		r = h
		s = z
		t = p
		u = e
		v = f
		w = ai
		goto a
	}
	I = bq
	goto p
q:
	J = I
	goto r
s:
	if J == 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	A = bu
	goto t
X:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= aj {
		d = aj
		al = e
		goto w
	}
	goto Y
u:
	m.StepsLeft = b - 1
	bw = Fn9451(m, f, e, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		r = h
		s = A
		t = p
		u = e
		v = f
		w = 2
		goto a
	}
	ak = bw
	goto v
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(p)
	am = h + 12
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	C = c + 10
	D = am
	goto y
z:
	an = 1
	m.StepsLeft = b - 1
	bC = Fn9583(m, B, C, an)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == an {
		r = B
		s = d
		t = C
		u = D
		v = f
		w = 3
		goto a
	}
	ao = bC
	goto A
B:
	if uint32(d) < 128 {
		q = d
		g = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	ap = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ap)
	aq = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aq)
	ar = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ar)
	q = 0
	g = 4
b:
	K = 1
	bF = (q<<(uint(K)%32) | K) << (uint(g) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-g+15))) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	L = g + K
	N = bH
	O = c + (g ^ -1) + 16
	goto C
Z:
	q = ap
	g = 1
	goto b
aa:
	q = aq
	g = 2
	goto b
ab:
	q = ar
	g = 3
	goto b
D:
	m.StepsLeft = b - 1
	bJ = Fn9583(m, N, O, L)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		r = L
		s = N
		t = O
		u = D
		v = f
		w = 4
		goto a
	}
	goto E
F:
	m.G0 = c + 16
	goto G
}
func Fn7055(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, c, i, L int32
	var N, O, P, at, au, av, aw, ax, ay, az, g, aA, aB, C, Q, aC int32
	var R, aD, aE, t, e, d, u, aF, S, aG, aH, D, aI, E, aJ, T int32
	var aK, v, aL, aM, U, aN, V, F, W, aO, X, aP, aQ, aR, w, f int32
	var j, aS, aT, aU, G, aV, H, aW, Y, aX, x, aY, aZ, a0, Z, I int32
	var aa, a1, ab, ac, a2, ad, a3, ae, s, y, z, A, a4, B, a5, a6 int32
	var a7, af, a8, a9, ba, ag, J, ah, bb, K, bc, bd, be, bf, k, l int32
	var n, o, p, bg, bh, bi, bj, bk, bl, q, bm, bn, bo int32
	_ = bd
	r = 0
	ai = m.G1
	if ai == 2 {
		goto b
	}
	c = l0
	i = l1
	L = r
	N = r
	O = r
	P = r
c:
	at = m.G1
	if at == 2 {
		goto d
	}
	g = r
e:
	aA = m.G1
	if aA == 0 {
		goto f
	}
	t = L
	e = N
	d = O
	u = P
g:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(g == S) != 0 {
		goto h
	}
	D = t
i:
	aI = m.G1
	if aI != 0 {
		goto j
	}
	E = base.B2i32(D == 0)
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	v = E
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	V = e
o:
	F = v
	W = V
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	w = i
	f = F
	j = W
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	G = w
t:
	aV = m.G1
	if aV != 0 {
		goto u
	}
	H = base.B2i32(G == 0)
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	x = H
x:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	Z = f
z:
	I = x
	aa = Z
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	s = c
	y = I
	z = aa
	A = j
C:
	a4 = m.G1
	if a4 == 0 {
		goto D
	}
	B = z
E:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	af = s
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	ag = af
I:
	J = ag
	ah = B
J:
	bb = m.G1
	if bb != 0 {
		goto K
	}
	K = d + 4
L:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+20))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = an
	i = as
	L = ao
	N = ap
	O = aq
	P = ar
	goto c
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = p
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	m.StepsLeft = b
	return
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	g = az
	goto e
f:
	aB = m.G0
	C = aB - 16
	m.G0 = C
	Q = 12
	aC = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	R = 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC+R)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	t = C + R
	e = aD
	d = C
	u = aE
	goto g
h:
	m.StepsLeft = b - 1
	aG = Fn9448(m, e, u, t)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		k = c
		l = i
		n = t
		o = e
		p = 0
		goto a
	}
	D = aG
	goto i
j:
	E = D
	goto k
l:
	if E == 0 {
		goto Q
	}
R:
	aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	v = aK
	goto m
Q:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= T {
		F = T
		W = e
		goto p
	}
	goto R
n:
	m.StepsLeft = b - 1
	aM = Fn9451(m, e, u, v)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		k = c
		l = i
		n = v
		o = e
		p = U
		goto a
	}
	V = aM
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	X = 12
	aP = *(*int32)(unsafe.Add(a, uint32(c+X)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = d + X
	f = aQ
	j = aR
	goto r
s:
	m.StepsLeft = b - 1
	aT = Fn9448(m, f, j, w)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		k = c
		l = w
		n = f
		o = j
		p = 2
		goto a
	}
	G = aT
	goto t
u:
	H = G
	goto v
w:
	if H == 0 {
		goto S
	}
T:
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = aX
	goto x
S:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= Y {
		I = Y
		aa = f
		goto A
	}
	goto T
y:
	m.StepsLeft = b - 1
	aZ = Fn9451(m, f, j, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = x
		n = f
		o = j
		p = 3
		goto a
	}
	Z = aZ
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	ab = 12
	ac = c + ab
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = a3 & 3
	s = ad
	y = ac
	z = ae
	A = base.B2i32(ae == 0)
	goto C
D:
	if A != 0 {
		J = s
		ah = z
		goto J
	}
	B = 4 - z
	goto E
F:
	m.StepsLeft = b - 1
	a6 = Fn9583(m, s, 27755511, B)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = s
		l = y
		n = B
		o = A
		p = 4
		goto a
	}
	af = a6
	goto G
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = ba
	goto I
K:
	K = y
	goto L
M:
	m.StepsLeft = b - 1
	bd = Fn9583(m, J, K, 8)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		k = J
		l = K
		n = ah
		o = A
		p = 5
		goto a
	}
	goto N
O:
	m.G0 = d + 16
	goto P
}
func Fn7064(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = Fn6824(m, c, n)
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
	a0 = Fn4609(m, u)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn5083(m, G, 25279742, 0)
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
func Fn7201(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, aL, P int32
	var z, A, B, C, D, E, F, aM, aN, aO, aP, aQ, aR, aS, i, aT int32
	var V, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, a3, a4, a5, a6 int32
	var a7, Y, a8, a9, G, ba, n, H, Z, aa, ab, ac, Q, bb, ad, bc int32
	var bd, be, bf, bg, bh, bi, ae, bj, bk, bl, bm, bn, af, bo, c, bp int32
	var bq, br, bs, bt, bu, bv, bw, I, bx, by, bz, bA, bB, bC, bD, bE int32
	var ag, bF, bG, ah, bH, bI, bJ, bK, bL, bM, ai, bN, bO, bP, bQ, bR int32
	var aj, ak, bS, R, bT, al, am, an, ao, g, d, ap, j, aq, ar, as int32
	var bU, bV, at, bW, bX, bY, J, o, k, l, bZ, b0, b1, b2, p, b3 int32
	var b4, b5, au, av, K, aw, ax, ay, S, T, b6, b7, b8, b9, ca, cb int32
	var L, N, O, cc, cd, ce, cf, U, cg, ch, q, r, s, t, u, v int32
	var w, x, y, ci, cj, ck, cl, cm, cn, h, co, cp, cq int32
	e = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	P = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	i = e
i:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(i == V) != 0 {
		goto j
	}
	c = P
k:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	R = z
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	am = R
	an = A
	ao = C
o:
	g = am
	d = an
	ap = B
	j = ao
	aq = D
	ar = E
	as = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto q
	}
	J = ap
	o = aq
	k = ar
	l = as
r:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	p = J
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	ax = g
	ay = d
	S = j
	T = o
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	L = c
	N = ax
	O = ay
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	U = L
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 5) != 0 {
		goto G
	}
b:
	m.StepsLeft = b
	return
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = aE
	z = aL
	A = aF
	B = aH
	C = aG
	D = aI
	E = aJ
	F = aK
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto i
j:
	W = 0
	aU = m.G1
	if aU == 2 {
		goto H
	}
	X = W
I:
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	Y = W
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
	Q = X
M:
	bb = m.G1
	ad = 0
	if base.B2i32(bb == ad)|base.B2i32(Y == ad) != 0 {
		goto N
	}
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		q = P
		r = z
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 0
		goto a
	}
	c = af
	goto k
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
Q:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + ae
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ae
	af = 0
	goto c
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = a7
	goto K
L:
	a9 = m.G0
	G = a9 - 16
	m.G0 = G
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	if ba == 0 {
		goto R
	}
S:
	m.G0 = G + 16
	af = 28512960
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	Q = G
	goto M
R:
	n = -904
	H = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	if Z == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	if aa == 0 {
		ac = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57]))) = aa
	ab = n + 8
	if ab != 0 {
		n = ab
		H = H + 2
		goto T
	}
	goto S
U:
	ac = H - 1
	goto d
N:
	m.StepsLeft = b - 1
	Fn5113(m, 25264168, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto Q
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	I = 113
W:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto X
	}
	ag = 0
Y:
	if base.B2i32(bx == 0)|base.B2i32(ag == 0) != 0 {
		goto Z
	}
	ah = I
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = 1
	bS = m.G1
	if bS == ak {
		q = c
		r = z
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = ak
		goto a
	}
	R = aj
	goto m
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	I = bw
	goto W
ac:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ai
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = I
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ai
	aj = 0
	goto e
X:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ag = bE
	goto Y
Z:
	m.StepsLeft = b - 1
	bF = Fn9434(m, 27868240, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto ac
	}
	ah = bF
	goto aa
ab:
	aj = ah
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[58])) = R
	al = 0
	am = c
	an = al
	ao = al
	goto o
q:
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = bV
	at = *(*int32)(unsafe.Add(a, uint32(g+452)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = at
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = j
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, _consts[58]))
	J = bY
	o = d + 28508032
	k = bX
	l = at
	goto r
s:
	m.StepsLeft = b - 1
	Fn9457(m, J, k, o)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		q = c
		r = g
		s = d
		t = J
		u = j
		v = o
		w = k
		x = l
		y = 2
		goto a
	}
	goto t
u:
	b2 = *(*int32)(unsafe.Add(a, _consts[58]))
	p = b2
	goto v
w:
	m.StepsLeft = b - 1
	Fn9457(m, p, l, o)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = c
		r = g
		s = d
		t = p
		u = j
		v = o
		w = k
		x = l
		y = 3
		goto a
	}
	goto x
y:
	au = g + 4
	av = j + 1
	K = d + 16
	aw = base.B2i32(K != 1792)
	if K != 1792 {
		g = au
		d = K
		ap = p
		j = av
		aq = aw
		ar = k
		as = l
		goto p
	}
	ax = au
	ay = K
	S = av
	T = aw
	goto z
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+444)))
	*(*int32)(unsafe.Add(a, _consts[64])) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c+896)))
	*(*int32)(unsafe.Add(a, _consts[65])) = b8
	*(*int64)(unsafe.Add(a, _consts[66])) = 12884902000
	b9 = *(*int32)(unsafe.Add(a, uint32(c+900)))
	ca = *(*int32)(unsafe.Add(a, _consts[58]))
	cb = *(*int32)(unsafe.Add(a, uint32(c+448)))
	L = cb
	N = ca
	O = b9
	goto B
C:
	m.StepsLeft = b - 1
	Fn9457(m, N, L, 28509824)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = L
		r = N
		s = O
		t = p
		u = S
		v = T
		w = k
		x = l
		y = 4
		goto a
	}
	goto D
E:
	cf = *(*int32)(unsafe.Add(a, _consts[58]))
	U = cf
	goto F
G:
	m.StepsLeft = b - 1
	Fn9457(m, U, O, 28509824)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = U
		r = N
		s = O
		t = p
		u = S
		v = T
		w = k
		x = l
		y = 5
		goto a
	}
	goto b
	goto b
}
func Fn7460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aU, aV, aW, aX, aY, h, aZ, a0, a1, o, c, af, a2, a3, a4 int32
	var a5, a6, a7, a8, i, a9, ba, ag, P, d, bb, ah, ai, bc, bd, aj int32
	var z, p, be, ak, al, bf, bg, bh, bi, A, bj, Q, bk, bl, R, bm int32
	var S, B, bn, bo, bp, bq, br, bs, am, bt, C, bu, bv, bw, bx, by int32
	var bz, bA, T, bB, an, bC, bD, bE, ao, ap, bF, aq, bG, bH, bI, ar int32
	var bJ, bK, bL, bM, bN, bO, as, bP, bQ, bR, bS, U, V, bT, at, bU int32
	var D, E, bV, W, bW, bX, bY, bZ, b0, j, b1, b2, b3, b4, b5, b6 int32
	var X, F, G, H, au, av, b7, b8, b9, ca, cb, cc, cd, Y, ce, cf int32
	var Z, aw, cg, ch, ci, I, J, aa, cj, ax, ay, ck, cl, f, cm, cn int32
	var az, K, L, ab, co, aA, aB, aC, cp, aD, aE, aF, aG, cq, aH, cr int32
	var cs, aI, aJ, aK, aL, ct, cu, cv, cw, cx, cy, k, cz, cA, cB, aM int32
	var cC, e, cD, cE, cF, cG, q, cH, r, s, t, cI, cJ, cK, cL, cM int32
	var cN, l, cO, cP, cQ int32
	var ac, cR, cS, cT, u, aN, v, cU, w, cV, cW, ad, cX, n, aO, aP float64
	var aQ, aR, aS, aT, g, ae, N, x, y float64
	O = 0
	ac = float64(0)
	aU = m.G1
	if aU == 2 {
		goto k
	}
	o = l0
	c = l1
	af = O
	u = ac
	aN = ac
	v = ac
l:
	a2 = m.G1
	if a2 == 2 {
		goto m
	}
	i = O
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	P = O
	d = af
	w = aN
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	ai = P
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	z = o
	p = c
t:
	be = m.G1
	ak = 0
	if base.B2i32(be == ak)|base.B2i32(i == ak) != 0 {
		goto u
	}
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	A = z
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	R = p
z:
	bm = m.G1
	if bm == 0 {
		q = R
		goto b
	}
	S = A
	B = R
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	aT = u
C:
	U = S
	V = B
	g = aT
d:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	D = U
	E = V
	N = v
E:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	e = E
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
I:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	q = e
b:
	cH = m.G1
	if cH == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = *(*float64)(unsafe.Add(a, uint32(h)+12))
	cS = *(*float64)(unsafe.Add(a, uint32(h)+20))
	cT = *(*float64)(unsafe.Add(a, uint32(h)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = aZ
	c = a1
	af = a0
	u = cR
	aN = cS
	v = cT
	goto l
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l)+12)) = x
	*(*float64)(unsafe.Add(a, uint32(l)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(l)+28)) = y
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 36
	m.StepsLeft = b
	return 0
m:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto n
o:
	ba = m.G0
	ag = ba - 16
	m.G0 = ag
	cU = *(*float64)(unsafe.Add(a, uint32(o+12)))
	P = base.B2i32(c&1 == 0)
	d = ag
	w = cU
	goto p
q:
	if P != 0 {
		ai = base.B2i32(c == 0)
		goto r
	}
	ah = c >> 1
	U = ah
	V = c
	g = base.F64_convert_i32_s(ah)
	goto d
s:
	if ai != 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bd&31 - 4 {
	case 0:
		goto M
	default:
	case 6:
		S = o
		B = c
		goto A
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	z = d + 12
	p = d + 8
	goto t
M:
	aj = c + 12
	cV = *(*float64)(unsafe.Add(a, uint32(aj)))
	U = aj
	V = c
	g = cV
	goto d
u:
	al = 1
	m.StepsLeft = b - 1
	Fn7447(m, z, p, al)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == al {
		r = z
		s = p
		x = u
		y = v
		t = 0
		goto a
	}
	goto v
w:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = bi
	goto x
y:
	Q = 1
	m.StepsLeft = b - 1
	bk = Fn10899(m, A, 47, Q, d)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == Q {
		r = A
		s = p
		x = u
		y = v
		t = Q
		goto a
	}
	R = bk
	goto z
B:
	bo = m.G1
	if bo == 2 {
		goto N
	}
	C = B
	ad = float64(0)
O:
	bu = m.G1
	if bu == 2 {
		goto P
	}
	T = 0
Q:
	bB = m.G1
	an = 0
	if base.B2i32(bB == an)|base.B2i32(T == an) != 0 {
		goto R
	}
	n = ad
S:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto T
	}
	ao = base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
U:
	if ao != 0 {
		goto V
	}
	ap = 1
W:
	if ap != 0 {
		goto X
	}
	aQ = n
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = m.G1
	if bS == 1 {
		r = S
		s = B
		x = u
		y = v
		t = 2
		goto a
	}
	aT = aS
	goto C
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	cW = *(*float64)(unsafe.Add(a, uint32(am)+4))
	C = bt
	ad = cW
	goto O
g:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ar
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(as))) = C
	*(*float64)(unsafe.Add(a, uint32(as)+4)) = aR
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	aS = float64(0)
	goto f
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	T = bA
	goto Q
R:
	m.StepsLeft = b - 1
	cX = Fn4281(m, C)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aR = ad
		ar = 0
		goto g
	}
	n = cX
	goto S
T:
	ao = C
	goto U
V:
	ap = bD
	goto W
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(T == 1) != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH != 0 {
		goto ac
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto ad
	}
	aO = math.Float64frombits(uint64(0x7ff0000000000000))
ae:
	aP = aO
af:
	aQ = aP
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn5101(m, 25273999, 0)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bG = m.G1
	if bG == aq {
		aR = n
		ar = aq
		goto g
	}
	goto ab
ac:
	aP = n
	goto af
ad:
	aO = math.Float64frombits(uint64(0xfff0000000000000))
	goto ae
Z:
	aS = aQ
	goto f
D:
	if base.F64_ne(g, float64(0)) != 0 {
		ae = base.F64_div(w, g)
		goto h
	}
	if base.F64_eq(w, float64(0)) != 0 {
		ae = math.Float64frombits(uint64(0x7ff8000000000000))
		goto h
	}
	ae = base.F64_mul(base.F64_mul(w, base.F64_copysign(float64(1), g)), math.Float64frombits(uint64(0x7ff0000000000000)))
h:
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	bU = *(*int32)(unsafe.Add(a, _consts[67]))
	D = at
	E = bU
	N = ae
	goto E
F:
	W = 0
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	X = D
	F = E
	G = 4
	H = 20
	au = W
	av = W
ah:
	b7 = m.G1
	if b7 == 2 {
		goto ai
	}
	Y = W
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	I = X
	J = au
	aa = av
al:
	cj = m.G1
	ax = 0
	if base.B2i32(cj == ax)|base.B2i32(Y == ax) != 0 {
		goto am
	}
	f = I
an:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto ao
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if f&3 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K&31 != 26 {
		goto c
	}
	if K&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K & -131078
	aB = K
	aC = az
ap:
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	aD = aB
	aE = aC
	aF = base.B2i32(cp&64 == 0)
aq:
	if aF != 0 {
		goto ar
	}
	aG = 1
as:
	if aG != 0 {
		goto at
	}
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cC = m.G1
	if cC == 1 {
		r = D
		s = E
		x = g
		y = N
		t = 3
		goto a
	}
	e = aM
	goto G
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = b1
	F = b6
	G = b2
	H = b3
	au = b4
	av = b5
	goto ah
j:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aL
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	aM = 0
	goto i
ai:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Y = cd
	goto aj
ak:
	cf = m.G0
	Z = cf - 16
	m.G0 = Z
	aw = 12
	cg = *(*int32)(unsafe.Add(a, uint32(X+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aw)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+328)))
	I = ci
	J = Z
	aa = Z + aw
	goto al
am:
	ay = 1
	m.StepsLeft = b - 1
	ck = Fn5646(m, I, F, G, ay, H, aa)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == ay {
		aI = I
		aJ = G
		aK = H
		aL = 0
		goto j
	}
	f = ck
	goto an
ao:
	aD = G
	aE = H
	aF = F
	goto aq
c:
	L = int32(uint32(az-12) >> 2)
	ab = 127
	co = base.B2i32(uint32(L) < uint32(ab))
	if uint32(L) < uint32(ab) {
		goto aw
	}
	aA = ab
ax:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aA<<19 | 1610612736
	aB = co
	aC = L
	goto ap
aw:
	aA = L
	goto ax
ar:
	aG = cm
	goto as
at:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(Y == 1) != 0 {
		goto ay
	}
az:
	goto au
ay:
	m.StepsLeft = b - 1
	Fn5647(m, f)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cr = m.G1
	if cr == aH {
		aI = f
		aJ = aD
		aK = aE
		aL = aH
		goto j
	}
	goto az
av:
	m.G0 = J + 16
	aM = f
	goto i
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = N
	if e == 0 {
		q = e
		goto b
	}
	if e&3 != 0 {
		q = e
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cE&8 != 0 {
		q = e
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn10625(m, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		r = D
		s = e
		x = g
		y = N
		t = 4
		goto a
	}
	goto K
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
}
func Fn7496(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aT, aU, aV, aW, aX, u, aY, aZ, a0, a1, ag, ah, ai, aj, a2 int32
	var a3, a4, a5, a6, a7, a8, f, a9, ba, ak, k, c, D, E, bb, al int32
	var am, g, O, bc, bd, l, be, bf, v, w, bg, an, ao, bh, bi, bj int32
	var bk, bl, ap, bm, bn, x, aq, bo, bp, bq, br, bs, bt, bu, ar, bv int32
	var bw, P, F, bx, as, by, bz, bA, at, bB, bC, bD, bE, bF, bG, bH int32
	var au, bI, bJ, bK, av, bL, G, bM, bN, aw, bO, bP, y, H, I, bQ int32
	var bR, bS, bT, bU, bV, ax, bW, z, bX, bY, bZ, b0, b1, b2, b3, Q int32
	var b4, ay, b5, b6, b7, b8, R, b9, az, ca, cb, aA, aB, cc, cd, ce int32
	var cf, cg, ch, aC, ci, cj, ck, cl, cm, d, h, i, cn, co, cp, cq int32
	var cr, n, cs, aD, aE, ct, aF, aG, J, K, L, cu, S, T, U, cv int32
	var aH, cw, cx, cy, cz, cA, aI, cB, cC, V, W, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, aJ, cL, cM, cN, cO, cP, cQ, cR, cS, aK, cT, cU, cV int32
	var cW, cX, N, X, Y, cY, cZ, c0, c1, c2, c3, aL, c4, c5, Z, aa int32
	var c6, c7, c8, c9, da, db, dc, dd, aM, de, df, dg, dh, di, dj, dk int32
	var dl, aN, dm, dn, do, dp, dq, o, p, q, r, dr, ds, dt, du, dv int32
	var dw, A, dx, dy, dz int32
	var dA, aO, e, dB, ab, dC, s, aP, aQ, aR, ac, j, aS, B, ad, ae int64
	var t int64
	var af, dD float64
	_ = by
	C = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	ag = l0
	ah = C
	aO = 0
	ai = C
	aj = C
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	f = C
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	k = aj
n:
	c = ag
	D = ah
	e = aO
	E = ai
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto p
	}
	g = D
	O = E
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	l = O
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	v = g
	w = l
u:
	bg = m.G1
	an = 0
	if base.B2i32(bg == an)|base.B2i32(f == an) != 0 {
		goto v
	}
	G = c
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	y = G
	H = v
	I = w
C:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	ac = e
E:
	cm = m.G1
	if cm == 0 {
		J = y
		K = H
		B = ac
		L = I
		goto b
	}
	d = y
	h = H
	j = ac
	i = I
c:
	cn = m.G1
	if cn == 0 {
		goto F
	}
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	n = d
I:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	aE = h
K:
	ct = m.G1
	if ct == 0 {
		goto L
	}
	aG = n
	aS = j
M:
	J = aG
	K = aE
	B = aS
	L = i
b:
	cu = m.G1
	if cu == 0 {
		goto N
	}
	S = J
	T = K
	ad = B
	U = L
O:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	cX = m.G1
	if cX == 0 {
		goto R
	}
	N = S
	X = T
	ae = ad
	Y = U
d:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	dq = m.G1
	if dq == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = aY
	ah = a1
	aO = dA
	ai = aZ
	aj = a0
	goto j
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = r
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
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
	f = a8
	goto l
m:
	ba = m.G0
	ak = ba - 48
	m.G0 = ak
	k = ak
	goto n
p:
	if c == 2 {
		S = c
		T = D
		ad = e
		U = E
		goto O
	}
	if c&1 == 0 {
		am = int32(uint32(c&2) >> 1)
		g = am | base.B2i32(c == 0)
		O = am
		goto q
	}
	al = c >> 1
	J = al
	K = D
	B = base.I64_extend_i32_s(al)
	L = E
	goto b
r:
	if g != 0 {
		d = c
		h = g
		j = e
		i = O
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	l = bd&31 - 4
	goto s
t:
	switch l {
	case 0:
	default:
		d = c
		h = g
		j = e
		i = l
		goto c
	case 6:
		y = c
		H = g
		I = l
		goto C
	}
	af = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(af, float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	if base.F64_ge(af, float64(-9.223372036854776e+18)) != 0 {
		J = c
		K = g
		B = base.I64_trunc_sat_f64_s(af)
		L = l
		goto b
	}
V:
	bf = *(*int32)(unsafe.Add(a, _consts[21]))
	v = bf
	w = k + 16
	goto u
v:
	ao = 0
	bh = m.G1
	if bh == 2 {
		goto W
	}
	x = w
	aq = ao
X:
	bo = m.G1
	if bo == 2 {
		goto Y
	}
	ar = ao
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
	F = aq
ab:
	bx = m.G1
	as = 0
	if base.B2i32(bx == as)|base.B2i32(ar == as) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = m.G1
	if bL == 1 {
		o = c
		p = v
		t = e
		q = w
		r = 0
		goto a
	}
	G = av
	goto w
W:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = bm
	aq = bn
	goto X
af:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = F
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	av = 0
	goto e
Y:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ar = bu
	goto Z
aa:
	bw = m.G0
	P = bw - 16
	m.G0 = P
	dD = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(P))) = dD
	F = P
	goto ab
ac:
	m.StepsLeft = b - 1
	by = Fn9426(m, x, 24, 25253376, F)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto af
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	at = Fn12733(m, x, 32)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto ag
	}
ah:
	m.G0 = F + 16
	av = x
	goto e
ag:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bB)
	goto ah
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	goto y
z:
	m.StepsLeft = b - 1
	Fn5083(m, v, 25249113, k)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		o = G
		p = v
		t = e
		q = w
		r = aw
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	z = y
	ab = 0
aj:
	bX = m.G1
	if bX == 2 {
		goto ak
	}
	Q = 0
al:
	b4 = m.G1
	ay = 0
	if base.B2i32(b4 == ay)|base.B2i32(Q == ay) != 0 {
		goto am
	}
	s = ab
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	R = z
ap:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Q == 1) != 0 {
		goto aq
	}
ar:
	cb = m.G1
	if cb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = m.G1
	if cl == 1 {
		o = y
		p = H
		t = e
		q = I
		r = 2
		goto a
	}
	ac = aR
	goto E
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	dB = *(*int64)(unsafe.Add(a, uint32(ax)+4))
	z = bW
	ab = dB
	goto aj
g:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aB
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aA
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = aQ
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aR = 0
	goto f
ak:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Q = b3
	goto al
am:
	m.StepsLeft = b - 1
	dC = Fn4276(m, z, 25249224)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aA = z
		aQ = ab
		aB = 0
		goto g
	}
	s = dC
	goto an
ao:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if b7&32 != 0 {
		goto at
	}
	if 9223372036854775808 < uint64(s) {
		goto h
	}
	aP = 0 - s
au:
	aR = aP
	goto f
h:
	b8 = *(*int32)(unsafe.Add(a, _consts[21]))
	R = b8
	goto ap
at:
	if 0 <= s {
		aP = s
		goto au
	}
	goto h
aq:
	m.StepsLeft = b - 1
	Fn5083(m, R, 25369516, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	ca = m.G1
	if ca == az {
		aA = R
		aQ = s
		aB = az
		goto g
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	switch d {
	case 0, 6:
		N = d
		X = h
		ae = j
		Y = i
		goto d
	default:
	}
	if h == 0 {
		goto av
	}
aw:
	goto G
av:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if co&31 == 5 {
		N = d
		X = h
		ae = j
		Y = i
		goto d
	}
	goto aw
H:
	m.StepsLeft = b - 1
	cq = Fn7688(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		o = d
		p = h
		t = j
		q = i
		r = 3
		goto a
	}
	n = cq
	goto I
J:
	aD = base.B2i32(n&1 == 0)
	if n&1 == 0 {
		c = n
		D = aD
		e = j
		E = i
		goto o
	}
	aE = aD
	goto K
L:
	aF = n >> 1
	aG = aF
	aS = base.I64_extend_i32_s(aF)
	goto M
N:
	m.G0 = k + 48
	m.StepsLeft = b
	return B
P:
	aH = 2
	cw = m.G1
	if cw == aH {
		goto ax
	}
	V = aH
	W = 25219063
ay:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto az
	}
	aJ = 0
aA:
	if base.B2i32(cD == 0)|base.B2i32(aJ == 0) != 0 {
		goto aB
	}
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
aE:
	cW = m.G1
	if cW == 1 {
		o = S
		p = T
		t = ad
		q = U
		r = 4
		goto a
	}
	goto Q
ax:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	cC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	V = cB
	W = cC
	goto ay
aF:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = V
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = W
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	goto aE
az:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aJ = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5146(m, V, W, 25253588)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cZ = m.G1
	if cZ == 2 {
		goto aG
	}
	Z = N
	aa = 25219063
aH:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aI
	}
	aM = 0
aJ:
	if base.B2i32(c6 == 0)|base.B2i32(aM == 0) != 0 {
		goto aK
	}
aL:
	df = m.G1
	if df == 0 {
		goto aM
	}
aN:
	dp = m.G1
	if dp == 1 {
		o = N
		p = X
		t = ae
		q = Y
		r = 5
		goto a
	}
	goto T
aG:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Z = c4
	aa = c5
	goto aH
aO:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Z
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aa
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	goto aN
aI:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aM = dd
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5146(m, Z, aa, 25253588)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, as, at, au, av, aw, z, ax, ay, az, h, j, g, aA, aB, aC int32
	var aD, aE, aF, aG, c, aH, X, aI, aJ, Y, aK, Z, aa, aL, aM, A int32
	var aN, ab, aO, ac, o, k, aP, p, aQ, aR, ad, aS, B, aT, q, aU int32
	var aV, aW, r, aX, aY, aZ, C, a0, i, n, a1, a2, ae, a3, a4, a5 int32
	var D, a6, af, a7, ag, s, l, a8, t, a9, ba, bb, E, bc, u, bd int32
	var be, bf, v, bg, bh, bi, F, bj, w, G, bk, ah, bl, bm, bn, bo int32
	var bp, H, bq, br, bs, x, I, J, bt, bu, bv, bw, bx, by, bz, K int32
	var bA, ai, bB, bC, L, bD, aj, bE, bF, ak, al, bG, bH, bI, bJ, bK int32
	var bL, N, bM, bN, bO, bP, bQ, O, am, bR, an, bS, bT, bU, bV, bW int32
	var P, bX, bY, bZ, y, Q, R, b0, b1, b2, b3, b4, b5, b6, S, b7 int32
	var ao, b8, b9, T, ca, ap, cb, cc, aq, ar, cd, ce, cf, cg, ch, ci int32
	var U, cj, ck, cl, cm, cn, d, e, f, co, cp, cq, cr, cs, ct, V int32
	var cu, cv, cw int32
	var cx int64
	W = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	h = l0
	j = l1
	g = l2
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	c = W
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	X = W
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
k:
	aJ = m.G1
	if h != 0 {
		goto l
	}
	Y = 1
m:
	if Y != 0 {
		goto n
	}
	ab = h
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	o = ab
	k = j
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	p = o
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(c == 1) != 0 {
		goto t
	}
	B = p
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	q = B
w:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(c == 2) != 0 {
		goto x
	}
	r = q
y:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	C = r
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	i = C
	n = k
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)&base.B2i32(2 <= uint32(i)) != 0 {
		O = i
		am = n
		goto D
	}
	a2 = m.G1
	if i != 0 {
		goto E
	}
	ae = 1
F:
	if ae != 0 {
		goto G
	}
	af = i
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	s = af
	l = n
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	t = s
L:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(c == 5) != 0 {
		goto M
	}
	E = t
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	u = E
P:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
	v = u
R:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(c == 7) != 0 {
		goto S
	}
	F = v
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
	w = F
	G = l
V:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(c == 8) != 0 {
		goto W
	}
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	O = w
	am = G
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(c == 9) != 0 {
		goto Z
	}
aa:
	cn = m.G1
	if cn == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	az = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = ax
	j = ay
	g = az
	goto e
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = f
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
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
	c = aG
	goto g
h:
	cx = *(*int64)(unsafe.Add(a, uint32(g+12)))
	X = base.B2i32(0 <= cx)
	goto i
j:
	if X != 0 {
		i = h
		n = j
		goto C
	}
	if 2 <= uint32(h) {
		w = h
		G = j
		goto V
	}
	goto k
l:
	Y = aJ
	goto m
n:
	aK = m.G1
	Z = 0
	if base.B2i32(aK == Z)|base.B2i32(c == Z) != 0 {
		goto ac
	}
	A = h
ad:
	aN = m.G1
	if aN == 0 {
		goto ae
	}
	ab = A
	goto o
ac:
	aa = 0
	m.StepsLeft = b - 1
	aL = Fn7481(m, g, aa)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		d = h
		e = j
		f = aa
		goto a
	}
	A = aL
	goto ad
ae:
	m.StepsLeft = b
	return A
p:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	o = ac
	k = base.B2i32(ac&1 == 0)
	goto q
r:
	if k != 0 {
		q = o
		goto w
	}
	p = o >> 1
	goto s
t:
	m.StepsLeft = b - 1
	aR = Fn7481(m, g, p)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aS = m.G1
	if aS == ad {
		d = p
		e = k
		f = ad
		goto a
	}
	B = aR
	goto u
v:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	aV = Fn7468(m, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		d = q
		e = k
		f = 2
		goto a
	}
	r = aV
	goto y
z:
	m.StepsLeft = b - 1
	aY = Fn7481(m, g, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		d = r
		e = k
		f = 3
		goto a
	}
	C = aY
	goto A
B:
	m.StepsLeft = b
	return C
E:
	ae = a2
	goto F
G:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(c == 4) != 0 {
		goto af
	}
	D = i
ag:
	a6 = m.G1
	if a6 == 0 {
		goto ah
	}
	af = D
	goto H
af:
	m.StepsLeft = b - 1
	a4 = Fn7474(m, g, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		d = i
		e = n
		f = 4
		goto a
	}
	D = a4
	goto ag
ah:
	m.StepsLeft = b
	return D
I:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	s = ag
	l = base.B2i32(ag&1 == 0)
	goto J
K:
	if l != 0 {
		u = s
		goto P
	}
	t = s >> 1
	goto L
M:
	m.StepsLeft = b - 1
	ba = Fn7474(m, g, t)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		d = t
		e = l
		f = 5
		goto a
	}
	E = ba
	goto N
O:
	m.StepsLeft = b
	return E
Q:
	m.StepsLeft = b - 1
	be = Fn7468(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		d = u
		e = l
		f = 6
		goto a
	}
	v = be
	goto R
S:
	m.StepsLeft = b - 1
	bh = Fn7474(m, g, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		d = v
		e = l
		f = 7
		goto a
	}
	F = bh
	goto T
U:
	m.StepsLeft = b
	return F
W:
	ah = 0
	bl = m.G1
	if bl == 2 {
		goto ai
	}
	x = w
	I = ah
	J = 1
aj:
	bt = m.G1
	if bt == 2 {
		goto ak
	}
	K = ah
al:
	bA = m.G1
	ai = 0
	if base.B2i32(bA == ai)|base.B2i32(K == ai) != 0 {
		goto am
	}
	L = x
an:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(K == 1) != 0 {
		goto ao
	}
ap:
	bF = m.G1
	if bF == 0 {
		goto aq
	}
ar:
	bP = m.G1
	if bP == 1 {
		d = w
		e = G
		f = 8
		goto a
	}
	goto X
ai:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	br = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	x = bq
	I = br
	J = bs
	goto aj
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = al
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	goto ar
ak:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	K = bz
	goto al
am:
	m.StepsLeft = b - 1
	bB = Fn10865(m, x, I, J)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ak = x
		al = 0
		goto b
	}
	L = bB
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5257(m, L)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bE = m.G1
	if bE == aj {
		ak = L
		al = aj
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	an = 0
	bS = m.G1
	if bS == 2 {
		goto as
	}
	y = O
	Q = an
	R = 1
at:
	b0 = m.G1
	if b0 == 2 {
		goto au
	}
	S = an
av:
	b7 = m.G1
	ao = 0
	if base.B2i32(b7 == ao)|base.B2i32(S == ao) != 0 {
		goto aw
	}
	T = y
ax:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(S == 1) != 0 {
		goto ay
	}
az:
	cc = m.G1
	if cc == 0 {
		goto aA
	}
aB:
	cm = m.G1
	if cm == 1 {
		d = O
		e = am
		f = 9
		goto a
	}
	goto aa
as:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	y = bX
	Q = bY
	R = bZ
	goto at
c:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ar
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	goto aB
au:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	S = b6
	goto av
aw:
	m.StepsLeft = b - 1
	b8 = Fn10865(m, y, Q, R)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aq = y
		ar = 0
		goto c
	}
	T = b8
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5257(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	cb = m.G1
	if cb == ap {
		aq = T
		ar = ap
		goto c
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bn = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[69])))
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
	bB = Fn12735(m, 27763336, d)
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
	bA = Fn12735(m, 27763328, d)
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
	by = Fn12735(m, 27763312, d)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto d
	}
	e = 8
	goto a
aj:
	m.StepsLeft = b - 1
	bx = Fn12735(m, 27763304, d)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto d
	}
	e = 7
	goto a
ak:
	m.StepsLeft = b - 1
	bw = Fn12735(m, 27763296, d)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto d
	}
	e = 6
	goto a
ac:
	m.StepsLeft = b - 1
	bq = Fn12735(m, 27763248, d)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto ak
	}
	e = 0
	goto a
af:
	m.StepsLeft = b - 1
	bv = Fn12735(m, 27763288, d)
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
	bu = Fn12735(m, 27763280, d)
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
	bs = Fn12735(m, 27763264, d)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	bt = Fn12735(m, 27763272, d)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto ai
	}
	e = 3
	goto a
ad:
	m.StepsLeft = b - 1
	br = Fn12735(m, 27763256, d)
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
	bz = Fn12735(m, 27763320, d)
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
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[70]))))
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
	bW = Fn10914(m, C, Y, Z, aa, 10, aD)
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
	cr = Fn12742(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cs = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	ae = cr
	af = cs
	goto az
aA:
	aK = 0
	m.StepsLeft = b - 1
	cu = Fn10010(m, u, ae, af, aK)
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
	cZ = Fn10914(m, G, ai, aj, ak, 10, aP)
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
	df = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[69])))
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
	Fn5146(m, ap, aq, 25253588)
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
	Fn5149(m, L, t, i, N)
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
	Fn5146(m, au, av, 25176609)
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
func Fn7782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bd, be, bf, bg, bh, i, bi, bj, bk, bl, bm, bn, bo, d, e int32
	var ac, u, aJ, aK, ad, bp, bq, br, bs, bt, bu, bv, n, bw, bx, ae int32
	var f, H, by, o, I, p, aL, af, aM, q, J, aN, aO, aP, v, w int32
	var bz, r, bA, ag, ah, K, j, g, L, aQ, bB, ai, aj, ak, aR, aS int32
	var aT, al, aU, am, an, bC, ao, ap, N, O, aV, bD, aW, P, bE, aX int32
	var bF, bG, Q, bH, aY, aZ, bI, bJ, aq, h, a0, bK, R, k, bL, bM int32
	var a1, bN, x, bO, bP, s, bQ, a2, ar, a3, a4, a5, bR, as, S, T int32
	var U, bS, bT, V, bU, bV, bW, a6, at, au, av, bX, bY, W, bZ, b0 int32
	var b1, aw, ax, X, ay, b2, b3, az, b4, b5, b6, b7, b8, y, b9, ca int32
	var cb, cc, cd, z, t, aA, a7, a8, ce, cf, cg, ch, ci, cj, ck, Y int32
	var cl, cm, a9, c, Z, cn, co, aa, ab, cp, ba, cq, cr, bb, aB, aC int32
	var cs, ct, bc, cu, aD, cv, cw, aE, cx, cy, cz, aF, aG, aH, aI, cA int32
	var cB, cC, cD, cE, cF, A, cG, cH, cI, cJ, cK, B, C, D, E, F int32
	var cL, cM, cN, cO, cP, cQ, l, cR, cS, cT int32
	G = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	d = l0
	e = l1
	ac = l2
	u = l3
	aJ = G
	aK = G
	ad = G
i:
	bp = m.G1
	if bp == 2 {
		goto j
	}
	n = G
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	f = aJ
	H = aK
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	Q = d
o:
	bH = m.G1
	aY = 0
	if base.B2i32(bH == aY)|base.B2i32(n == aY) != 0 {
		goto p
	}
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	aq = Q
	h = H
	a0 = ad
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	R = aq
	k = a0
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	x = R
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	a2 = e
y:
	ar = x
	a3 = a2
	a4 = h
	a5 = k
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	as = ar
	S = a3
	T = a4
	U = a5
d:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	V = as
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	a6 = V
	at = S
	au = T
	av = U
G:
	bX = m.G1
	if bX == 0 {
		goto H
	}
	W = a6
I:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
K:
	b1 = m.G1
	if b1 == 0 {
		goto L
	}
	aw = W
	ax = at
	X = au
	ay = av
e:
	b2 = m.G1
	if b2 == 0 {
		goto M
	}
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(n == 4) != 0 {
		goto O
	}
P:
	cK = m.G1
	if cK == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bi
	e = bo
	ac = bj
	u = bk
	aJ = bl
	aK = bm
	ad = bn
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = F
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 28
	m.StepsLeft = b
	return 0
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	n = bv
	goto k
l:
	bx = m.G0
	ae = bx - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d
	f = ae
	H = base.B2i32(uint32(e) <= uint32(d))
	goto m
n:
	if H != 0 {
		bG = *(*int32)(unsafe.Add(a, _consts[22]))
		Q = bG
		goto o
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	I = base.B2i32(uint32(o-58) < 4294967286)
	if uint32(o-58) < 4294967286 {
		aq = d
		h = o
		a0 = I
		goto s
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = p
	aL = f + 8
	af = 10
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aM != 0 {
		goto R
	}
	ag = d
	ah = p
f:
	K = d
	j = af
	g = ag
	L = ah
b:
	aQ = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(bB)+uint32(_consts[71]))))
	if ai == -1 {
		goto S
	}
	if j <= ai {
		ap = aQ
		N = g
		O = p
		goto g
	}
	aj = 0
	ak = ai
	aR = g
	aS = p
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 1
	al = ak + j*aj
	if uint32(al) < uint32(ak) {
		goto U
	}
	aU = aS
V:
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(j)*base.I64_extend_i32_u(aj))>>32)) != 0 {
		goto W
	}
	am = aU
X:
	an = aR + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(bC)+uint32(_consts[71]))))
	if ao == -1 {
		goto Y
	}
	if ao < j {
		aj = al
		ak = ao
		aR = an
		aS = am
		goto T
	}
Y:
	ap = base.B2i32(am == 0)
	N = an
	O = al
g:
	if aL != 0 {
		goto Z
	}
aa:
	if ap == 0 {
		goto ab
	}
	if L != 0 {
		goto ac
	}
	aW = O
ad:
	P = aW
ae:
	*(*int32)(unsafe.Add(a, uint32(u))) = P
	bE = base.B2i32(P == 0)
	if P == 0 {
		as = bE
		S = e
		T = o
		U = I
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	if aX != 0 {
		as = aX
		S = e
		T = o
		U = I
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = bF
	a3 = e
	a4 = o
	a5 = I
	goto z
R:
	q = d + 1
	J = aM
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J&255 != 32 {
		goto ag
	}
ah:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aO = q + 1
	if aN != 0 {
		q = aO
		J = aN
		goto af
	}
	ag = aO - 1
	ah = p
	goto f
ai:
	switch J&255 - 43 {
	case 0:
		aP = q
		goto aj
	default:
	case 2:
		goto ak
	}
	aP = q - 1
aj:
	v = aP
	w = 0
al:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bz != 48 {
		goto am
	}
	r = v + 1
	switch af {
	case 0, 16:
		goto an
	default:
		K = r
		j = af
		g = r
		L = w
		goto b
	}
ag:
	if uint32(base.I32_extend8_s(J)-14) < 4294967291 {
		goto ai
	}
	goto ah
ak:
	v = q
	w = 1
	goto al
am:
	ag = v
	ah = w
	goto f
an:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bA|32 != 120 {
		K = r
		j = 16
		g = r
		L = w
		goto b
	}
	K = r
	j = 16
	g = v + 2
	L = w
	goto b
S:
	ap = aQ
	N = g
	O = p
	goto g
U:
	aU = aT
	goto V
W:
	am = aT
	goto X
Z:
	if g == N {
		goto ao
	}
	aV = N
ap:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aV
	goto aa
ao:
	aV = K
	goto ap
ab:
	m.StepsLeft = b - 1
	bD = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD))) = 68
	P = -1
	goto ae
ac:
	aW = 0 - O
	goto ad
p:
	aZ = 0
	m.StepsLeft = b - 1
	Fn5083(m, Q, 25180468, aZ)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		B = Q
		C = e
		D = H
		E = ad
		F = aZ
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	R = aq + 1
	k = f + 12
	goto u
v:
	m.StepsLeft = b - 1
	bM = Fn7783(m, R, e, h, k)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	bN = m.G1
	if bN == a1 {
		B = R
		C = e
		D = h
		E = k
		F = a1
		goto a
	}
	x = bM
	goto w
x:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bP != 0 {
		a6 = x
		at = e
		au = h
		av = k
		goto G
	}
	s = h - 67
	if 52 <= uint32(s&255) {
		aw = x
		ax = s
		X = h
		ay = k
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(2650780801264351))>>(uint(base.I64_extend_i32_u(s))%64)))&1 == 0 {
		aw = x
		ax = s
		X = h
		ay = k
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s&255<<2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	a2 = s
	goto y
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return ar
B:
	bT = *(*int32)(unsafe.Add(a, _consts[21]))
	V = bT
	goto C
D:
	m.StepsLeft = b - 1
	Fn5083(m, V, 25180486, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		B = V
		C = S
		D = T
		E = U
		F = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bY = *(*int32)(unsafe.Add(a, _consts[22]))
	W = bY
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, W, 25180423, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		B = W
		C = at
		D = au
		E = av
		F = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto N
O:
	az = 0
	b4 = m.G1
	if b4 == 2 {
		goto aq
	}
	z = 25180494
	t = X
	aA = ac
	a7 = az
	a8 = az
ar:
	ce = m.G1
	if ce == 2 {
		goto as
	}
	Y = az
at:
	cl = m.G1
	if cl == 0 {
		goto au
	}
	c = a7
	Z = a8
av:
	cn = m.G1
	if cn == 0 {
		goto aw
	}
	aa = t
	ab = Z
ax:
	cp = m.G1
	ba = 0
	if base.B2i32(cp == ba)|base.B2i32(Y == ba) != 0 {
		goto ay
	}
	bb = aa
az:
	aB = bb
	aC = ab
aA:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(Y == 1) != 0 {
		goto aB
	}
	aD = aB
aC:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
	aE = z
aE:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(Y == 2) != 0 {
		goto aF
	}
aG:
	cz = m.G1
	if cz == 0 {
		goto aH
	}
aI:
	cJ = m.G1
	if cJ == 1 {
		B = aw
		C = ax
		D = X
		E = ay
		F = 4
		goto a
	}
	goto P
aq:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = b9
	t = cd
	aA = ca
	a7 = cb
	a8 = cc
	goto ar
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aI
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aH
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	goto aI
as:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	Y = ck
	goto at
au:
	cm = m.G0
	a9 = cm - 32
	m.G0 = a9
	c = a9
	Z = base.B2i32(uint32(t-127) < 4294967201)
	goto av
aw:
	if Z != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t & 255
		aa = c + 27
		ab = c + 16
		goto ax
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(co)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(t)
	aB = t
	aC = Z
	goto aA
ay:
	m.StepsLeft = b - 1
	cq = Fn9426(m, aa, 5, 25171792, ab)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aF = z
		aG = aa
		aH = ab
		aI = 0
		goto c
	}
	bb = cq
	goto az
aB:
	m.StepsLeft = b - 1
	ct = Fn9721(m, aA)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cu = m.G1
	if cu == bc {
		aF = z
		aG = aB
		aH = aC
		aI = bc
		goto c
	}
	aD = ct
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	cw = *(*int32)(unsafe.Add(a, _consts[22]))
	aE = cw
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5083(m, aE, 25371473, c)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aF = aE
		aG = aD
		aH = aC
		aI = 2
		goto c
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aw = Fn7427(m, p, 19, 36, 4)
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
	aE = Fn7427(m, r, 21, 32, 4)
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
func Fn7881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bj, bk, bl, bm, bn, p, bo, bp, bq, br, bs, bt, f, l, T int32
	var aq, ar, A, bu, bv, bw, bx, by, bz, bA, t, bB, as, at, U, u int32
	var bC, au, bD, av, k, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, c, v, V, B, W, aw, ax, ay, X, bS, bT, bU int32
	var bV, bW, bX, bY, Y, bZ, b0, az, b1, b2, b3, aA, aB, b4, b5, C int32
	var D, Z, aa, b6, aC, b7, b8, aD, b9, aE, ca, cb, aF, cc, cd, ce int32
	var E, ab, ac, ad, cf, cg, aG, ch, aH, ci, aI, aJ, aK, aL, aM, cj int32
	var ck, cl, cm, cn, co, h, cp, cq, cr, cs, ct, cu, cv, aN, n, F int32
	var cw, G, w, cx, cy, ae, cz, cA, cB, cC, cD, aO, cE, cF, aP, aQ int32
	var cG, cH, cI, cJ, cK, cL, cM, aR, cN, cO, aS, cP, H, x, cQ, cR int32
	var aT, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aU, c1, c2, c3, aV, aW int32
	var c4, aX, y, c5, c6, o, c7, c8, c9, da, db, i, dc, dd, de, df int32
	var dg, dh, di, dj, dk, d, z, af, I, ag, aY, aZ, a0, ah, dl, dm int32
	var dn, do, dp, dq, dr, ai, ds, dt, a1, du, dv, dw, a2, a3, dx, dy int32
	var J, K, aj, ak, dz, a4, dA, dB, a5, dC, a6, dD, dE, a7, dF, dG int32
	var dH, L, al, am, an, dI, dJ, a8, dK, a9, dL, ba, bb, bc, bd, be int32
	var dM, dN, dO, dP, dQ, dR, j, dS, dT, dU, dV, dW, bf, bg, dX, dY int32
	var ao, dZ, ap, q, d0, d1, d2, d3, N, d4, d5, d6, e, d7, O, d8 int32
	var d9, bh, ea, eb, P, Q, R, S, ec, ed, ee, ef, eg, eh, r, ei int32
	var ej, ek int32
	var bi int64
	s = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	f = l0
	l = l1
	T = s
	aq = s
	ar = s
	A = s
k:
	bu = m.G1
	if bu == 2 {
		goto l
	}
	t = s
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	U = aq
	u = ar
o:
	bC = m.G1
	if l != 0 {
		goto p
	}
	au = 1
q:
	if au != 0 {
		goto r
	}
s:
	cu = m.G1
	if cu == 0 {
		goto t
	}
	n = T
	F = U
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	G = F
	w = A
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	aX = G
A:
	y = aX
c:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
C:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
E:
	dW = m.G1
	if dW == 0 {
		goto a
	}
	bf = y
	bg = w
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	ap = n
	q = bf
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	N = ap
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
	e = N
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
N:
	O = e
d:
	d8 = m.G1
	if d8 == 0 {
		goto O
	}
a:
	eb = m.G1
	if eb == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	br = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = bo
	l = bt
	T = bp
	aq = bq
	ar = br
	A = bs
	goto k
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = S
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = R
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 24
	m.StepsLeft = b
	return 0
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	t = bA
	goto m
n:
	as = m.G0
	at = as - 16
	m.G0 = at
	U = as
	u = at
	goto o
p:
	au = bC
	goto q
r:
	bD = m.G1
	av = 0
	if base.B2i32(bD == av)|base.B2i32(t == av) != 0 {
		goto Q
	}
R:
	ct = m.G1
	if ct == 0 {
		goto a
	}
	goto s
Q:
	k = 0
	bE = m.G1
	if bE == 2 {
		goto S
	}
	c = f
	v = k
	V = 25275805
	B = k
	W = k
	aw = k
	ax = k
	ay = k
	X = k
T:
	bS = m.G1
	if bS == 2 {
		goto U
	}
	Y = k
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
	C = v
	D = aw
	Z = ax
	aa = ay
X:
	b6 = m.G1
	aC = 0
	if base.B2i32(b6 == aC)|base.B2i32(Y == aC) != 0 {
		goto Y
	}
	aD = C
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	E = c
	ab = aD
	ac = W
	ad = X
ab:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Y == 1) != 0 {
		goto ac
	}
	aH = E
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
e:
	cs = m.G1
	if cs == 1 {
		P = T
		Q = U
		R = A
		S = 0
		goto b
	}
	goto R
S:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 36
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
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bJ
	v = bR
	V = bK
	B = bL
	W = bM
	aw = bN
	ax = bO
	ay = bP
	X = bQ
	goto T
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aM
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aL
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 36
	goto e
U:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Y = bY
	goto V
W:
	b0 = m.G0
	az = b0 - 16
	m.G0 = az
	if v != 0 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aA = b2 - b3
	aB = c + 144
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	C = b5
	D = az
	Z = aA
	aa = b4
	goto X
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = b1
	aB = v + 8
	goto ag
Y:
	m.StepsLeft = b - 1
	b7 = Fn6339(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aI = c
		aJ = C
		aK = W
		aL = X
		aM = 0
		goto f
	}
	aD = b7
	goto Z
aa:
	aE = c + 240
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cb = ca | 4096
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	aF = c + 260
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	cd = *(*int32)(unsafe.Add(a, uint32(c+152)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+156)))
	E = ce
	ab = aF
	ac = cc
	ad = cd
	goto ab
ac:
	m.StepsLeft = b - 1
	cg = Fn5082(m, ac, ad, aa, Z, E, V, B)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ch = m.G1
	if ch == aG {
		aI = E
		aJ = ab
		aK = ac
		aL = ad
		aM = aG
		goto f
	}
	aH = cg
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH
	m.G0 = D + 16
	goto e
t:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = int32(uint32(cv)>>8) & 127
	n = aN
	F = base.B2i32(uint32(aN-14) < 3)
	goto u
v:
	if F != 0 {
		bf = F
		bg = A
		goto F
	}
	G = 25313469
	w = n - 113
	goto w
x:
	switch w {
	case 0:
		y = G
		goto c
	case 1:
		goto ah
	default:
	}
	goto y
ah:
	y = 25308897
	goto c
z:
	ae = 0
	cz = m.G1
	if cz == 2 {
		goto ai
	}
	aP = ae
	aQ = ae
aj:
	cG = m.G1
	if cG == 2 {
		goto ak
	}
	aR = ae
al:
	cN = m.G1
	if cN == 0 {
		goto am
	}
	H = aP
	x = aQ
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
ap:
	cR = m.G1
	aT = 0
	if base.B2i32(cR == aT)|base.B2i32(aR == aT) != 0 {
		goto aq
	}
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
at:
	cU = m.G1
	if cU == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = 1
	c4 = m.G1
	if c4 == aW {
		P = n
		Q = G
		R = w
		S = aW
		goto b
	}
	aX = aV
	goto A
ai:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = cF
	aQ = cE
	goto aj
av:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = x
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = H
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	aV = 0
	goto g
ak:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aR = cM
	goto al
am:
	cO = m.G0
	aS = cO - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	cP = Fn7425(m, n)
	a = m.M
	b = m.StepsLeft
	H = cP
	x = aS
	goto an
ao:
	if H != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5113(m, 25297709, x)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto av
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = x + 16
	aV = H
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	goto C
D:
	o = 0
	c7 = m.G1
	if c7 == 2 {
		goto aw
	}
	d = f
	z = o
	af = 25207424
	I = u
	ag = o
	aY = o
	aZ = o
	a0 = o
	ah = o
ax:
	dl = m.G1
	if dl == 2 {
		goto ay
	}
	ai = o
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	J = z
	K = aY
	aj = aZ
	ak = a0
aB:
	dz = m.G1
	a4 = 0
	if base.B2i32(dz == a4)|base.B2i32(ai == a4) != 0 {
		goto aC
	}
	a5 = J
aD:
	dC = m.G1
	if dC == 0 {
		goto aE
	}
	L = d
	al = a5
	am = ag
	an = ah
aF:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ai == 1) != 0 {
		goto aG
	}
	a9 = L
aH:
	dL = m.G1
	if dL == 0 {
		goto aI
	}
h:
	dV = m.G1
	if dV == 1 {
		P = n
		Q = y
		R = w
		S = 2
		goto b
	}
	goto E
aw:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 36
	db = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	de = *(*int32)(unsafe.Add(a, uint32(i)+12))
	df = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	di = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dc
	z = dk
	af = dd
	I = de
	ag = df
	aY = dg
	aZ = dh
	a0 = di
	ah = dj
	goto ax
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = be
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bd
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 36
	goto h
ay:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ai = dr
	goto az
aA:
	dt = m.G0
	a1 = dt - 16
	m.G0 = a1
	if z != 0 {
		goto aJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dw = *(*int32)(unsafe.Add(a, uint32(d+36)))
	a2 = dv - dw
	a3 = d + 144
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	dy = *(*int32)(unsafe.Add(a, uint32(d+180)))
	J = dy
	K = a1
	aj = a2
	ak = dx
	goto aB
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(z+12)))
	a2 = du
	a3 = z + 8
	goto aK
aC:
	m.StepsLeft = b - 1
	dA = Fn6339(m, J)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		ba = d
		bb = J
		bc = ag
		bd = ah
		be = 0
		goto i
	}
	a5 = dA
	goto aD
aE:
	a6 = d + 240
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	dE = dD | 4096
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	a7 = d + 260
	dF = *(*int32)(unsafe.Add(a, uint32(a7)))
	dG = *(*int32)(unsafe.Add(a, uint32(d+152)))
	dH = *(*int32)(unsafe.Add(a, uint32(d+156)))
	L = dH
	al = a7
	am = dF
	an = dG
	goto aF
aG:
	m.StepsLeft = b - 1
	dJ = Fn5082(m, am, an, ak, aj, L, af, I)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dK = m.G1
	if dK == a8 {
		ba = L
		bb = al
		bc = am
		bd = an
		be = a8
		goto i
	}
	a9 = dJ
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(al))) = a9
	m.G0 = K + 16
	goto h
G:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+224))))
	if dY&1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+168)))
	if ao == 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	ap = dZ
	q = ao
	goto H
I:
	if ap == 0 {
		goto aL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	d2 = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if d1 <= d2 {
		goto aM
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f+204)))
	N = d3
	goto J
aL:
	O = q
	goto d
aM:
	O = q
	goto d
K:
	m.StepsLeft = b - 1
	d5 = Fn7427(m, N, 114, 56, 4)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		P = N
		Q = q
		R = bg
		S = 3
		goto b
	}
	e = d5
	goto L
M:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bi
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 29184
	*(*int32)(unsafe.Add(a, uint32(e+48))) = q
	*(*int32)(unsafe.Add(a, uint32(e+28))) = e
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+168))) = e
	goto N
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	*(*int32)(unsafe.Add(a, uint32(O+52))) = d9
	bh = O + 28
	ea = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = l
	*(*int32)(unsafe.Add(a, uint32(ea+24))) = l
	goto a
P:
	m.G0 = u + 16
	m.StepsLeft = b
	return l
}
func Fn7979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aq = Fn7427(m, o, 64, 36, 4)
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
	az = Fn7427(m, p, 67, 60, 4)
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
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bh = Fn5629(m, J)
	a = m.M
	b = m.StepsLeft
	am = bh
L:
	m.StepsLeft = b - 1
	Fn5754(m, am, d)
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
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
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
	I = Fn11158(m)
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
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8102(m, i, k)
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
	bx = *(*int32)(unsafe.Add(a, _consts[73]))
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
	bO = Fn10707(m, w, S, 2)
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
	cx = Fn11180(m, q, l, D, y, z, A, B, aK)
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
	cB = Fn11181(m, E, l, D, y, z, A, B, W)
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
func Fn8129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[25]))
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
	if E == 27860128 {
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
	Fn5123(m, h, 27860128)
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
	bC = Fn10923(m, L, W, X, Y, Z, aa, ab)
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
	Fn5124(m, p, 25282705)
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
	bU = *(*int32)(unsafe.Add(a, _consts[52]))
	N = bU
	goto B
C:
	m.StepsLeft = b - 1
	Fn5083(m, N, 25174873, 0)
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
	ai = 25346699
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
	Fn5111(m, ai, O)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ag
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if z == 27860000 {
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
	as = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = as
	bf = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bg = Fn10845(m, bf)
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
	o = *(*int32)(unsafe.Add(a, _consts[25]))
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
	bH = Fn11086(m, C, T, U, V, W, Y, Z)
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
	aD = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	bX = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bY = Fn10845(m, bX)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aC
	E = base.B2i32(bY != 0)
	goto s
t:
	m.StepsLeft = b - 1
	b0 = Fn8119(m, D, j, x, y, E)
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
	if G == 27860000 {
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
	co = Fn10932(m, K, af, ag, ah, aH)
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
	cE = Fn4013(m, aK, h)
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
	cH = Fn8117(m, r, ak, 0)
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
func Fn8292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, f int32
	var i, I, J, K, L, s, N, az, aA, aB, aC, aD, aE, aF, O, aG int32
	var t, aH, aI, aJ, P, Q, u, v, w, x, R, S, aK, T, aL, aM int32
	var U, aN, j, k, y, z, A, l, aO, V, B, aP, aQ, aR, aS, aT int32
	var n, aU, aV, aW, aX, o, C, W, X, aY, aZ, a0, a1, a2, a3, a4 int32
	var Y, a5, a6, a7, D, E, a8, Z, a9, ba, aa, bb, bc, bd, be, bf int32
	var bg, bh, p, bi, bj, bk, ab, bl, q, bm, ac, bn, bo, F, h, ad int32
	var G, g, bp, r, bq, ae, br, bs, af, ag, ah, H, bt, bu, ai, bv int32
	var aj, ak, bw, bx, al, by, bz, bA, bB, bC, bD, d, bE, bF, bG int32
	e = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	f = l0
	i = l1
	I = e
	J = e
	K = e
	L = e
	s = e
	N = e
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	O = e
g:
	aG = m.G1
	if aG != 0 {
		goto h
	}
	t = base.B2i32(f == 0)
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	j = f
	k = I
	y = t
	z = K
	A = L
	l = N
k:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(O == V) != 0 {
		goto l
	}
	q = s
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
a:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 32
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = ar
	i = as
	I = at
	J = au
	K = av
	L = ay
	s = aw
	N = ax
	goto e
p:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 32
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
	O = aF
	goto g
h:
	t = J
	goto i
j:
	if t != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f+32))))
	if aI&1 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+P)))
	u = *(*int32)(unsafe.Add(a, uint32(f+12)))
	v = -3
	w = Q + P
	x = 3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = v + R
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK != 0 {
		v = S
		w = w + 4
		x = x + R
		goto q
	}
	T = u + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if aL&32 != 0 {
		goto r
	}
	U = T
s:
	aN = *(*int32)(unsafe.Add(a, uint32(u+12)))
	j = S
	k = U
	y = v + 3
	z = aN
	A = x
	l = Q
	goto k
r:
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aM
	goto s
l:
	B = 0
	aP = m.G1
	if aP == 2 {
		goto t
	}
	o = k
	C = z
	W = B
	X = B
u:
	aY = m.G1
	if aY == 2 {
		goto v
	}
	Y = B
w:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	D = W
	E = X
y:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(Y == Z) != 0 {
		goto z
	}
	aa = o
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		goto p
	}
	q = ab
	goto m
t:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aU
	C = aV
	W = aX
	X = aW
	goto u
C:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	ab = 0
	goto b
v:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Y = a4
	goto w
x:
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	a7 = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	D = a6
	E = a7
	goto y
z:
	m.StepsLeft = b - 1
	a9 = Fn9538(m, D, o, C, E)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto C
	}
	aa = a9
	goto A
B:
	ab = aa
	goto b
n:
	ac = q + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bn&32 != 0 {
		goto D
	}
	F = ac
E:
	if y < 2 {
		goto c
	}
	h = F + (k ^ -1)
	if 3 <= uint32(j) {
		goto F
	}
	ag = 1
G:
	ah = A & 3
	H = l + ag<<2 + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	bu = 32
	*(*uint8)(unsafe.Add(a, uint32(bt+h))) = uint8(bu)
	ai = ah - 1
	if ai != 0 {
		ah = ai
		H = H + 4
		goto H
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	m.StepsLeft = b
	return F
D:
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	F = bo
	goto E
F:
	ad = j + 1
	G = 0
	g = l + 20
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g-12)))
	r = 32
	*(*uint8)(unsafe.Add(a, uint32(bp+h))) = uint8(r)
	bq = *(*int32)(unsafe.Add(a, uint32(g-8)))
	*(*uint8)(unsafe.Add(a, uint32(bq+h))) = uint8(r)
	ae = 4
	br = *(*int32)(unsafe.Add(a, uint32(g-ae)))
	*(*uint8)(unsafe.Add(a, uint32(br+h))) = uint8(r)
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(bs+h))) = uint8(r)
	af = G + ae
	if ad&-4 != af {
		G = af
		g = g + 16
		goto I
	}
	if ad&3 == 0 {
		goto c
	}
	ag = G + 5
	goto G
o:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = aj + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if bw&32 != 0 {
		goto J
	}
	al = ak
K:
	m.StepsLeft = b
	return al
J:
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bx
	goto K
}
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn8533(m, d, c)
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
	aI = Fn8550(m, d, v, 0)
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
	aN = Fn8389(m, d, c)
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
	Fn8533(m, h, g)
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
	a2 = Fn8550(m, h, A, 0)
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
	a7 = Fn8389(m, h, g)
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
func Fn8625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, d, c, ad, f int32
	var e, aS, aT, aU, aV, aW, aX, aY, g, aZ, h, a0, a1, a2, a3, F int32
	var G, p, a4, ae, a5, af, a6, a7, a8, ag, H, a9, ba, I, bb, bc int32
	var bd, be, bf, bg, ah, bh, bi, J, S, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ai, br, bs, aj, bt, bu, bv, bw, bx, by, bz, ak, bA, bB, bC int32
	var al, am, bD, q, bE, bF, K, bG, bH, bI, bJ, bK, bL, an, bM, bN int32
	var L, T, bO, bP, bQ, bR, bS, bT, bU, bV, ao, bW, bX, ap, bY, bZ int32
	var b0, b1, b2, b3, b4, aq, b5, b6, b7, ar, b8, x, b9, ca, N, cb int32
	var cc, cd, ce, cf, cg, as, ch, ci, O, U, cj, ck, cl, cm, cn, co int32
	var cp, cq, at, cr, cs, au, ct, cu, cv, cw, cx, cy, cz, av, cA, cB int32
	var cC, aw, cD, y, cE, P, cF, ax, Q, cG, cH, ay, cI, r, s, t int32
	var u, cJ, cK, R, cL, cM, cN, v, z, A, B, C, cO, cP, cQ, V int32
	var az, aA, aB, aC, cR, aD, cS, cT, cU, cV, cW, W, cX, cY, cZ, X int32
	var Y, Z, c0, c1, c2, c3, c4, c5, c6, aa, c7, aE, c8, c9, ab, da int32
	var aF, db, dc, aG, aH, dd, de, df, dg, dh, di, ac, dj, dk, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, D, du, dv int32
	var dw int32
	E = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	d = l0
	c = l1
	ad = E
	f = E
	e = E
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	g = E
k:
	aZ = m.G1
	if aZ != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	G = h
	p = f
o:
	a4 = m.G1
	if p != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
	H = G
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	I = H
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	q = I
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	K = p
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	x = K
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	N = e
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	y = c
E:
	cE = m.G1
	if cE != 0 {
		goto F
	}
	P = base.B2i32(y == 2)
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	Q = y
I:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	ay = Q
L:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	r = ay
	s = q
	t = x
	u = P
b:
	cJ = m.G1
	if cJ == 0 {
		goto N
	}
	R = d
O:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	v = R
	z = r
	A = s
	B = t
	C = u
c:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
T:
	cQ = m.G1
	if cQ == 0 {
		goto U
	}
	V = v
	az = z
	aA = A
	aB = B
	aC = C
V:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	dn = m.G1
	if dn == 0 {
		goto Y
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
	d = aN
	c = aR
	ad = aO
	f = aP
	e = aQ
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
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
	g = aY
	goto k
l:
	h = ad
	goto m
n:
	if h != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if c&3 != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 1 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[74]))
	if a2 != a3 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if d == 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	if d&3 != 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&2048 != 0 {
		v = d
		z = c
		A = F
		B = f
		C = e
		goto c
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto o
p:
	ae = a4
	goto q
r:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(g == af) != 0 {
		goto Z
	}
aa:
	a7 = m.G1
	if a7 != 0 {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a8
ac:
	H = ag
	goto s
Z:
	m.StepsLeft = b - 1
	Fn9582(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = d
		j = c
		k = G
		l = p
		n = e
		o = 0
		goto a
	}
	goto aa
ab:
	ag = G
	goto ac
t:
	if H&1073741824 != 0 {
		V = d
		az = c
		aA = H
		aB = p
		aC = e
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, _consts[75]))
	I = ba
	goto u
v:
	bc = m.G1
	if bc == 2 {
		goto ad
	}
	J = c
	S = I
ae:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto af
	}
	ai = 0
ag:
	if base.B2i32(bj == 0)|base.B2i32(ai == 0) != 0 {
		goto ah
	}
	aj = J
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bD = m.G1
	if bD == am {
		i = d
		j = c
		k = I
		l = p
		n = e
		o = am
		goto a
	}
	q = al
	goto w
ad:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = bh
	S = bi
	goto ae
ak:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = S
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	al = 0
	goto d
af:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = bq
	goto ag
ah:
	m.StepsLeft = b - 1
	br = Fn10707(m, J, S, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ak
	}
	aj = br
	goto ai
aj:
	al = aj
	goto d
x:
	bF = *(*int32)(unsafe.Add(a, _consts[76]))
	K = bF
	goto y
z:
	bH = m.G1
	if bH == 2 {
		goto al
	}
	L = c
	T = K
am:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto an
	}
	ao = 0
ao:
	if base.B2i32(bO == 0)|base.B2i32(ao == 0) != 0 {
		goto ap
	}
	ap = L
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		i = d
		j = c
		k = q
		l = K
		n = e
		o = 2
		goto a
	}
	x = ar
	goto A
al:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	bN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	L = bM
	T = bN
	goto am
as:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ar = 0
	goto e
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ao = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bW = Fn10707(m, L, T, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto as
	}
	ap = bW
	goto aq
ar:
	ar = ap
	goto e
B:
	ca = *(*int32)(unsafe.Add(a, _consts[77]))
	N = ca
	goto C
D:
	cc = m.G1
	if cc == 2 {
		goto at
	}
	O = c
	U = N
au:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto av
	}
	at = 0
aw:
	if base.B2i32(cj == 0)|base.B2i32(at == 0) != 0 {
		goto ax
	}
	au = O
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		i = d
		j = c
		k = q
		l = x
		n = N
		o = 3
		goto a
	}
	y = aw
	goto E
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	ci = *(*int32)(unsafe.Add(a, uint32(as)+4))
	O = ch
	U = ci
	goto au
aA:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aw = 0
	goto f
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	at = cq
	goto aw
ax:
	m.StepsLeft = b - 1
	cr = Fn10707(m, O, U, 2)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aA
	}
	au = cr
	goto ay
az:
	aw = au
	goto f
F:
	P = N
	goto G
H:
	if P != 0 {
		ay = y
		goto L
	}
	if y&-3 != 0 {
		goto aB
	}
	ax = 0
aC:
	Q = ax
	goto I
aB:
	ax = 6
	goto aC
J:
	m.StepsLeft = b - 1
	Fn8618(m, d, q, x, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = d
		j = Q
		k = q
		l = x
		n = P
		o = 4
		goto a
	}
	goto K
M:
	m.StepsLeft = b
	return d
N:
	cK = *(*int32)(unsafe.Add(a, _consts[52]))
	R = cK
	goto O
P:
	m.StepsLeft = b - 1
	Fn5083(m, R, 25187141, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = R
		j = r
		k = s
		l = t
		n = u
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5227(m, v)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = v
		j = z
		k = A
		l = B
		n = C
		o = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aD = 0
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	X = V
	Y = 839950
	Z = aD
aE:
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	aa = aD
aG:
	c7 = m.G1
	aE = 0
	if base.B2i32(c7 == aE)|base.B2i32(aa == aE) != 0 {
		goto aH
	}
	ab = Z
aI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aa == 1) != 0 {
		goto aJ
	}
aK:
	dc = m.G1
	if dc == 0 {
		goto aL
	}
aM:
	dm = m.G1
	if dm == 1 {
		i = V
		j = az
		k = aA
		l = aB
		n = aC
		o = 7
		goto a
	}
	goto X
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = cX
	Y = cZ
	Z = cY
	goto aE
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aH
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	goto aM
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aa = c6
	goto aG
aH:
	m.StepsLeft = b - 1
	c8 = Fn9554(m, 25280688)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aG = Z
		aH = 0
		goto g
	}
	ab = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn8676(m, ab, X, Y)
	a = m.M
	b = m.StepsLeft
	aF = 1
	db = m.G1
	if db == aF {
		aG = ab
		aH = aF
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, E, F, d, ag int32
	var ah, aS, aT, aU, aV, aW, aX, aY, f, aZ, a0, P, e, t, a1, ai int32
	var a2, a3, G, a4, H, a5, a6, a7, a8, I, u, v, a9, ba, aj, bb int32
	var Q, bc, R, J, S, bd, be, bf, ak, al, am, K, bg, an, w, x int32
	var bh, ao, bi, ap, bj, bk, bl, bm, bn, T, bo, bp, c, aq, bq, br int32
	var bs, bt, bu, bv, bw, i, bx, U, by, bz, ar, as, V, bA, at, bB int32
	var bC, au, bD, bE, j, bF, bG, av, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, aw, bQ, bR, ax, bS, y, z, bT, bU, bV, bW, bX, bY, W, bZ int32
	var b0, b1, b2, b3, ay, az, aA, b4, aB, b5, L, X, b6, b7, aC, b8 int32
	var Y, Z, b9, ca, A, cb, aD, aa, cc, cd, ab, ce, cf, cg, k, l int32
	var n, o, ch, ci, cj, ck, cl, cm, p, cn, co, cp int32
	var cq, B, N, cr, g, cs, ct, ac, ad, cu, ae, af, aE, cv, C, q float64
	var D, r, aF, s float64
	var aG, aH int64
	O = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	E = l0
	F = l1
	d = l2
	ag = O
	B = float64(0)
	ah = O
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	f = O
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	e = ag
	t = ah
j:
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(f == ai) != 0 {
		goto k
	}
	G = F
l:
	a4 = m.G1
	if a4 != 0 {
		goto m
	}
	H = base.B2i32(G != 2)
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	I = H
	u = G
	v = t
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	Q = I
r:
	bc = m.G1
	if bc == 0 {
		al = Q
		am = u
		K = v
		goto s
	}
	R = Q
	J = u
	S = v
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	ak = R
v:
	al = ak
	am = J
	K = S
s:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	w = al
	x = am
	N = B
x:
	bh = m.G1
	if w != 0 {
		goto y
	}
	ao = 1
z:
	if ao != 0 {
		goto A
	}
	aA = w
	r = N
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	L = aA
	X = x
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	Z = L
F:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	A = Z
d:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	aD = A
	aa = X
	aF = r
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	ab = aD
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
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cq = *(*float64)(unsafe.Add(a, uint32(h)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = aN
	F = aR
	d = aO
	ag = aP
	B = cq
	ah = aQ
	goto f
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
	m.StepsLeft = b
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto h
i:
	a0 = m.G0
	P = a0 - 32
	m.G0 = P
	e = P
	t = P + 16
	goto j
k:
	m.StepsLeft = b - 1
	a2 = Fn8901(m, E, F, t)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = E
		l = F
		s = B
		n = t
		o = 0
		goto a
	}
	G = a2
	goto l
m:
	H = E
	goto n
o:
	if H != 0 {
		R = H
		J = G
		S = t
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = a8
	u = a6
	v = a7
	goto p
q:
	m.StepsLeft = b - 1
	ba = Fn8902(m, d, I, u, v)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bb = m.G1
	if bb == aj {
		k = I
		l = u
		s = B
		n = v
		o = aj
		goto a
	}
	Q = ba
	goto r
u:
	m.StepsLeft = b - 1
	be = Fn8842(m, d, J)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = R
		l = J
		s = B
		n = S
		o = 2
		goto a
	}
	ak = be
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = base.B2i32(an == 2)
	x = an
	N = float64(0)
	goto x
y:
	ao = bh
	goto z
A:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	D = N
Q:
	b3 = m.G1
	if b3 == 0 {
		goto R
	}
	az = w
S:
	aA = az
	r = D
	goto B
P:
	ap = 0
	bj = m.G1
	if bj == 2 {
		goto T
	}
	c = x
	aq = ap
	g = float64(0)
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	i = ap
W:
	bx = m.G1
	if bx != 0 {
		goto X
	}
	U = base.B2i32(c == 0)
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	V = U
aa:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(i == at) != 0 {
		goto ab
	}
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	au = V
ae:
	bD = m.G1
	if bD == 0 {
		goto af
	}
	j = au
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto aj
	}
	ac = g
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	ad = ac
am:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 2) != 0 {
		goto an
	}
	ae = ad
ao:
	bL = m.G1
	if bL == 0 {
		goto ap
	}
	af = ae
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
as:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	aE = af
au:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto av
	}
	ax = c
aw:
	bS = m.G1
	if bS == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b2 = m.G1
	if b2 == 1 {
		k = w
		l = x
		s = N
		n = K
		o = 3
		goto a
	}
	D = q
	goto Q
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	cr = *(*float64)(unsafe.Add(a, uint32(T)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c = bo
	aq = bp
	g = cr
	goto U
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = C
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	q = float64(0)
	goto b
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto W
X:
	U = aq
	goto Y
Z:
	if U == 0 {
		goto ay
	}
az:
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as == ar {
		goto aA
	}
	V = as
	goto aa
ay:
	bz = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		au = bz
		goto ae
	}
	goto az
aA:
	q = base.F64_convert_i32_s(c >> 1)
	goto b
ab:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187903)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = V
		C = g
		z = 0
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bE&31 - 4
	goto ag
ah:
	switch j {
	case 0:
		goto aB
	case 1:
		af = g
		goto aq
	default:
		aE = g
		goto au
	case 6:
	case 11:
		ad = g
		goto am
	}
	goto ai
aB:
	cs = *(*float64)(unsafe.Add(a, uint32(c+12)))
	q = cs
	goto b
aj:
	m.StepsLeft = b - 1
	ct = Fn4280(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bH = m.G1
	if bH == av {
		y = j
		C = g
		z = av
		goto c
	}
	ac = ct
	goto ak
al:
	q = ac
	goto b
an:
	m.StepsLeft = b - 1
	cu = Fn7706(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		y = j
		C = ad
		z = 2
		goto c
	}
	ae = cu
	goto ao
ap:
	q = ae
	goto b
ar:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187903)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		y = j
		C = af
		z = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aw = 4
	m.StepsLeft = b - 1
	bQ = Fn7683(m, c, aw, 25187903, 3505)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		y = j
		C = aE
		z = aw
		goto c
	}
	ax = bQ
	goto aw
ax:
	cv = *(*float64)(unsafe.Add(a, uint32(ax+12)))
	q = cv
	goto b
R:
	ay = base.B2i32(base.F64_gt(D, float64(0)) == 0)
	if base.F64_gt(D, float64(0)) == 0 {
		aD = ay
		aa = x
		aF = D
		goto J
	}
	az = ay
	goto S
C:
	if base.F64_le(r, float64(0)) != 0 {
		goto aC
	}
	aG = base.I64_trunc_sat_f64_u(base.F64_mul(r, float64(1e+09)))
aD:
	if base.F64_ge(r, float64(9.223372036854776e+18)) != 0 {
		goto aE
	}
	aH = aG
aF:
	*(*int64)(unsafe.Add(a, uint32(d+404))) = aH
	aB = *(*int32)(unsafe.Add(a, _consts[78]))
	b5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	L = base.B2i32(aB != b5)
	X = aB
	goto D
aC:
	aG = 0
	goto aD
aE:
	aH = -1
	goto aF
E:
	if L != 0 {
		A = L
		goto d
	}
	b7 = base.B2i32(d == 0)
	if d == 0 {
		A = b7
		goto d
	}
	aC = d & 3
	if aC != 0 {
		A = aC
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = b8 & 8
	if Y != 0 {
		A = Y
		goto d
	}
	Z = Y
	goto F
G:
	m.StepsLeft = b - 1
	Fn10625(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = Z
		l = X
		s = r
		n = K
		o = 4
		goto a
	}
	goto H
I:
	m.G0 = e + 32
	m.StepsLeft = b
	return d
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25387324, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = ab
		l = aa
		s = aF
		n = K
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8907(m *base.Module, l0 int32, l1 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, _consts[20]))
	X = bJ
	goto R
S:
	m.StepsLeft = b - 1
	bL = Fn4011(m, X, C)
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
	cq = Fn9656(m, G, ac, H)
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
	Fn9636(m, I, G)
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
	cG = Fn4031(m, k, y)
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
	cL = *(*int32)(unsafe.Add(a, _consts[52]))
	ah = cL
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, ah, 25300714, 0)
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
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = Fn12756(m, 44)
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
	a4 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 27894352, c, w)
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
	a9 = Fn9085(m, e, n, ae, ae, k)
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
	Fn9050(m, be)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12758(m, d)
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
	Fn12758(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9050(m, bj)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12758(m, bi)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn9050(m, bh)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9050(m, bg)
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
	Fn12758(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12758(m, H)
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
	Fn12758(m, G)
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
	g = Fn12756(m, 44)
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
func Fn9292(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aG, aH, aI, aJ, aK, q, aL, aM, aN, aO, aP, aQ, c, aa, I int32
	var J, ab, f, aR, aS, aT, aU, aV, aW, aX, e, aY, aZ, ac, ad, t int32
	var y, a0, ae, K, a1, af, ag, z, g, a2, ah, L, a3, a4, a5, a6 int32
	var a7, u, a8, a9, ba, bb, bc, N, O, A, ai, aj, bd, be, bf, bg int32
	var bh, bi, bj, ak, bk, bl, P, al, bm, bn, bo, Q, R, bp, am, bq int32
	var br, an, bs, bt, bu, bv, bw, bx, by, v, bz, bA, bB, ao, bC, d int32
	var bD, ap, bE, aq, bF, ar, S, h, bG, bH, as, bI, at, bJ, r, bK int32
	var bL, au, av, B, T, i, bM, C, U, V, bN, bO, bP, aw, bQ, W int32
	var bR, ax, bS, w, x, bT, ay, bU, bV, bW, az, X, bX, aA, bY, bZ int32
	var b0, b1, b2, b3, b4, aB, b5, b6, b7, b8, b9, ca, cb, aC, cc, cd int32
	var D, ce, aD, cf, cg, Y, ch, ci, cj, ck, cl, cm, aE, cn, co, cp int32
	var cq, cr, aF, cs, Z, ct, E, cu, cv, cw, F, G, H, cx, cy, cz int32
	var j, k, l, n, o, cA, cB, cC, cD, cE, cF, s, cG, cH, cI int32
	p = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	c = l0
	aa = p
	I = p
	J = p
	ab = p
	f = p
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	e = p
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	z = aa
	g = ab
l:
	a2 = m.G1
	ah = 0
	if base.B2i32(a2 == ah)|base.B2i32(e == ah) != 0 {
		goto m
	}
	d = J
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	S = z
	h = I
p:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	at = S
r:
	bJ = m.G1
	if bJ != 0 {
		goto s
	}
	r = base.B2i32(c == 0)
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	B = r
	T = h
	i = f
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	V = T
x:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	aw = V
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	w = B
	x = aw
D:
	bT = m.G1
	if w != 0 {
		goto E
	}
	ay = 1
F:
	if ay != 0 {
		goto G
	}
	X = w
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	Z = X
J:
	ct = m.G1
	if ct == 0 {
		goto K
	}
	E = Z
L:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	F = E
	G = x
	H = i
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	cz = m.G1
	if cz == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aL
	aa = aQ
	I = aM
	J = aO
	ab = aN
	f = aP
	goto h
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = o
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	e = aX
	goto j
k:
	aZ = m.G0
	ac = aZ - 16
	m.G0 = ac
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	t = c + 4
b:
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if y == 0 {
		goto S
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if a0&8220 != 0 {
		goto T
	}
	af = y
U:
	ag = af
V:
	z = ag
	g = ac
	goto l
d:
	switch c {
	case 0:
		t = 28510868
		goto b
	default:
	case 2:
		goto W
	case 6:
		goto X
	}
	if c&1 != 0 {
		goto Y
	}
	ad = 28512348
Z:
	t = ad
	goto b
X:
	t = 28510864
	goto b
W:
	t = 28510860
	goto b
Y:
	ad = 28510796
	goto Z
S:
	ag = 0
	goto V
T:
	ae = y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if a1&8220 != 0 {
		ae = K
		goto aa
	}
	af = K
	goto U
m:
	L = 0
	a3 = m.G1
	if a3 == 2 {
		goto ab
	}
	N = z
	O = 24
	A = 27866684
	ai = L
	aj = L
ac:
	bd = m.G1
	if bd == 2 {
		goto ad
	}
	ak = L
ae:
	bk = m.G1
	if bk == 0 {
		goto af
	}
	Q = ai
	R = aj
ag:
	bp = m.G1
	am = 0
	if base.B2i32(bp == am)|base.B2i32(ak == am) != 0 {
		goto ah
	}
	an = A
ai:
	bs = m.G1
	if bs == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		j = z
		k = I
		l = J
		n = f
		o = 0
		goto a
	}
	d = ao
	goto n
ab:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	N = a8
	O = a9
	A = ba
	ai = bc
	aj = bb
	goto ac
ak:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	ao = 0
	goto e
ad:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ak = bj
	goto ae
af:
	bl = m.G0
	P = bl - 16
	m.G0 = P
	m.StepsLeft = b - 1
	al = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = al
	bm = *(*int32)(unsafe.Add(a, uint32(al+28)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+328)))
	Q = bo
	R = P
	goto ag
ah:
	m.StepsLeft = b - 1
	bq = Fn5660(m, Q, N, O, A)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ak
	}
	an = bq
	goto ai
aj:
	m.G0 = R + 16
	ao = an
	goto e
o:
	ap = d + 20
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	aq = bE & 1
	if aq != 0 {
		goto al
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = bF
am:
	S = aq
	h = ar
	goto p
al:
	ar = ap
	goto am
q:
	m.StepsLeft = b - 1
	bH = Fn9487(m, h, 27866756, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bI = m.G1
	if bI == as {
		j = S
		k = h
		l = d
		n = f
		o = as
		goto a
	}
	at = bH
	goto r
s:
	r = at
	goto t
u:
	if r != 0 {
		F = r
		G = h
		H = f
		goto c
	}
	if c&3 != 0 {
		F = r
		G = h
		H = f
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&31 != 12 {
		F = r
		G = h
		H = f
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	B = av
	T = av
	i = au
	goto v
w:
	C = T
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27866684 {
		aw = C
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if U != 0 {
		C = U
		goto an
	}
	V = U
	goto x
y:
	m.StepsLeft = b - 1
	Fn5123(m, B, 27866684)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = B
		k = V
		l = d
		n = i
		o = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	W = c + 20
	if i&1 != 0 {
		goto ao
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	ax = bR
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	w = base.B2i32(bS != 27866748)
	x = W
	goto D
ao:
	ax = W
	goto ap
E:
	ay = bT
	goto F
G:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	az = w
ar:
	X = az
	goto H
aq:
	m.StepsLeft = b - 1
	bV = Fn9284(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = w
		k = x
		l = d
		n = i
		o = 3
		goto a
	}
	az = bV
	goto ar
I:
	aA = 0
	bY = m.G1
	if bY == 2 {
		goto as
	}
	aB = aA
at:
	b5 = m.G1
	if b5 == 2 {
		goto au
	}
	aC = aA
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	D = aB
ax:
	ce = m.G1
	aD = 0
	if base.B2i32(ce == aD)|base.B2i32(aC == aD) != 0 {
		goto ay
	}
	Y = D
az:
	ch = m.G1
	if ch == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		j = X
		k = x
		l = d
		n = i
		o = 4
		goto a
	}
	Z = aF
	goto J
as:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aB = b4
	goto at
aB:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aE
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = D
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aE
	aF = 0
	goto f
au:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aC = cb
	goto av
aw:
	cd = *(*int32)(unsafe.Add(a, _consts[79]))
	D = cd
	goto ax
ay:
	m.StepsLeft = b - 1
	cf = Fn5649(m, D, 8, 40)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aB
	}
	Y = cf
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(Y+12))) = 2
	aF = Y
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = g + 4
	goto L
M:
	m.StepsLeft = b - 1
	Fn9254(m, c, 4436, E)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		j = E
		k = x
		l = d
		n = i
		o = 5
		goto a
	}
	goto N
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
P:
	m.StepsLeft = b - 1
	Fn5124(m, c, 25185412)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = F
		k = G
		l = d
		n = H
		o = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9852(m *base.Module, l0 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(aZ) <= uint32(D) {
		S = q
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[81]))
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
	a8 = Fn9720(m, g)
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
	bc = Fn9706(m, g)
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
	bg = Fn9541(m, h, F)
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
	bp = Fn4608(m, c)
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
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	if bs <= ax {
		W = 0
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[48])))
	W = bt
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	v = ay
	K = W
	L = c + 16
	X = bu
	Y = ay + 1
	goto B
C:
	m.StepsLeft = b - 1
	bw = Fn9538(m, X, 0, Y, K)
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
func Fn9876(m *base.Module, l0 int32) int64 {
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
	aB = Fn7688(m, w)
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
	aV = *(*int32)(unsafe.Add(a, _consts[52]))
	C = aV
	goto ab
ac:
	U = 0
	m.StepsLeft = b - 1
	Fn5083(m, C, 25219020, U)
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
	bc = Fn4264(m, -1)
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
	bf = Fn7523(m, c, y)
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
	bi = Fn4264(m, -1)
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
	bl = Fn4236(m, s, c, o)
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
	bQ = Fn7497(m, c)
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
	bs = *(*int32)(unsafe.Add(a, _consts[22]))
	z = bs
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, z, 25284910, q)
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
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	A = bx
	goto N
O:
	m.StepsLeft = b - 1
	Fn5083(m, A, 25246516, 0)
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
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	J = bC
	goto S
T:
	m.StepsLeft = b - 1
	Fn5083(m, J, 25274884, 0)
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
func Fn10169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, I, d, g int32
	var h, J, K, ao, ap, aq, ar, as, at, au, i, av, aw, L, N, w int32
	var l, n, ax, ay, O, az, P, Q, C, e, x, aA, y, D, E, aB int32
	var R, aC, aD, S, aE, T, aF, c, aG, F, z, U, G, aH, o, A int32
	var aI, V, aJ, aK, B, aL, aM, W, X, Y, aN, p, q, r, aO, aP int32
	var aQ, Z, aa, ab, aR, aS, H, aT, aU, aV, s, t, u, v, aW, aX int32
	var aY, aZ, a0, a1, j, a2, a3, a4 int32
	var ac, a5 int64
	k = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	I = l0
	d = l1
	g = k
	h = k
	J = k
	K = k
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	i = k
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	w = I
	l = J
	n = K
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	C = w
	e = g
	x = h
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	E = C
l:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(i == R) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	S = E
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	o = S
	A = x
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aK = m.G1
	if aK != 0 {
		goto u
	}
	B = o + 44
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	W = B
	X = e
	Y = A
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	p = W
	q = X
	r = Y
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	Z = p
	aa = q
	ab = r
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	H = Z
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = ai
	d = aj
	g = an
	h = ak
	J = al
	K = am
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	i = au
	goto f
g:
	aw = m.G0
	L = aw - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	w = N & 131072
	l = L
	n = N
	goto h
i:
	if w != 0 {
		W = w
		X = g
		Y = h
		goto y
	}
	ay = base.B2i32(d == 0)
	if d == 0 {
		p = ay
		q = g
		r = h
		goto b
	}
	O = d & 3
	if O != 0 {
		p = O
		q = g
		r = h
		goto b
	}
	az = base.B2i32(n&31 != 12)
	if n&31 != 12 {
		p = az
		q = g
		r = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	C = Q
	e = Q
	x = P
	goto j
k:
	y = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27870784 {
		S = y
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if D != 0 {
		y = D
		goto J
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn5123(m, e, 27870784)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		s = E
		t = e
		u = x
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = d + 20
	if x&1 == 0 {
		goto K
	}
	c = T
L:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = *(*int64)(unsafe.Add(a, uint32(aG+192)))
	F = c + 8
	a5 = *(*int64)(unsafe.Add(a, uint32(F)))
	if ac != a5 {
		goto M
	}
	G = F
N:
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aH == 0 {
		Z = c
		aa = e
		ab = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n | 131072
	o = c
	A = G
	goto r
K:
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	c = aF
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(F))) = ac
	z = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = z
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = U
	*(*int32)(unsafe.Add(a, uint32(c+40))) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	G = z
	goto N
s:
	m.StepsLeft = b - 1
	Fn10156(m, o, 2147483647)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		s = o
		t = e
		u = A
		v = V
		goto a
	}
	goto t
u:
	B = o
	goto v
w:
	m.StepsLeft = b - 1
	Fn10156(m, B, 2147483647)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = B
		t = e
		u = A
		v = 2
		goto a
	}
	goto x
z:
	m.G0 = l + 16
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	Fn5124(m, d, 25258088)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = p
		t = q
		u = r
		v = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	aS = *(*int32)(unsafe.Add(a, _consts[52]))
	H = aS
	goto F
G:
	m.StepsLeft = b - 1
	Fn5083(m, H, 25286516, l)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = H
		t = aa
		u = ab
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = 27874832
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
	Fn5123(m, I, n)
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
	Fn5124(m, f, an)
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
	cl = *(*int32)(unsafe.Add(a, _consts[82]))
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
	cn = Fn7659(m, i, P)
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
	cv = Fn7659(m, X, i)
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
	cQ = Fn10865(m, ai, ax, ay)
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
	Fn5257(m, aA)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[52]))
	aC = c7
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, aC, 25261953, 0)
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
func Fn10391(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, t, ae, af, ag, ah, b, H, p, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, k, f, ar, K, d, C int32
	var as, at, u, au, L, N, av, aw, v, ax, ay, O, az, l, aA, P int32
	var w, aB, aC, aD, x, aE, Q, R, S, q, aF, T, U, D, aG, aH int32
	var aI, E, aJ, y, r, aK, aL, V, aM, aN, z, aO, aP, aQ, W, X int32
	var F, aR, Y, n, o, aS, aT, A, aU, aV, aW, G, aX, g, h, i int32
	var j, aY, aZ, a0, a1, a2, a3, B, a4, a5, a6 int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	b = l0
	H = s
	p = s
	I = s
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = s
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	k = H
	f = I
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	d = k
	C = p
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	u = C
n:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(e == L) != 0 {
		goto o
	}
	v = u
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	l = v
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	w = l
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	x = d
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	R = x
x:
	S = R
	q = w
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	D = S
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	E = D
C:
	aJ = m.G1
	if aJ == 0 {
		X = q
		F = E >> 1
		goto D
	}
	y = E
	r = q
c:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	z = y
H:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	W = z
J:
	X = r
	F = W
D:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)&base.B2i32(F < Y) != 0 {
		G = b
		goto d
	}
	n = F
	o = X
b:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	A = b
L:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	G = A
d:
	aX = m.G1
	if aX == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = ae
	H = ah
	p = af
	I = ag
	goto f
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = c
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = ao
	goto h
i:
	aq = m.G0
	J = aq - 32
	m.G0 = J
	k = base.B2i32(b&1 == 0)
	f = J
	goto j
k:
	if k != 0 {
		K = int32(uint32(b&2) >> 1)
		d = K | base.B2i32(b == 0)
		C = K
		goto l
	}
	if b < -172799 {
		n = k
		o = p
		goto b
	}
	if b == -172799 {
		n = k
		o = p
		goto b
	}
	if 172801 <= b {
		n = k
		o = p
		goto b
	}
	G = b
	goto d
m:
	if d == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -172799
	u = f + 16
	goto n
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at&31 == 10 {
		w = C
		goto t
	}
	goto R
o:
	N = 1
	m.StepsLeft = c - 1
	av = Fn10899(m, b, 135, N, u)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == N {
		g = b
		h = d
		i = u
		j = 0
		goto a
	}
	v = av
	goto p
q:
	m.StepsLeft = c - 1
	ay = Fn4236(m, v, b, -172799)
	a = m.M
	c = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		g = b
		h = d
		i = v
		j = O
		goto a
	}
	l = ay
	goto r
s:
	if l <= 0 {
		n = d
		o = l
		goto b
	}
	P = base.B2i32(d == 0)
	if d == 0 {
		S = P
		q = l
		goto y
	}
	y = P
	r = l
	goto c
u:
	m.StepsLeft = c - 1
	aC = Fn4283(m, b, -172799)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = b
		h = d
		i = w
		j = 2
		goto a
	}
	x = aC
	goto v
w:
	Q = base.B2i32(x < 2)
	if x < 2 {
		n = Q
		o = w
		goto b
	}
	R = Q
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		y = U
		r = q
		goto c
	}
	D = U
	goto A
B:
	m.StepsLeft = c - 1
	aH = Fn4283(m, b, 172801)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = b
		h = D
		i = q
		j = 3
		goto a
	}
	E = aH
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = 172801
	goto F
G:
	V = 1
	m.StepsLeft = c - 1
	aM = Fn10899(m, b, 135, V, f)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == V {
		g = b
		h = y
		i = r
		j = 4
		goto a
	}
	z = aM
	goto H
I:
	m.StepsLeft = c - 1
	aP = Fn4236(m, z, b, 172801)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = b
		h = z
		i = r
		j = 5
		goto a
	}
	W = aP
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	A = aT
	goto L
M:
	m.StepsLeft = c - 1
	Fn5083(m, A, 25274506, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = f + 32
	m.StepsLeft = c
	return G
}
func Fn10451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj, K, aw, aa, ab int32
	var t, bk, bl, bm, bn, bo, bp, bq, g, br, bs, ax, c, bt, ay, u int32
	var bu, bv, bw, bx, by, v, bz, bA, bB, bC, bD, d, w, x, az, aA int32
	var bE, bF, bG, bH, bI, bJ, bK, L, bL, bM, aB, j, y, bN, bO, aC int32
	var aD, ac, z, A, bP, N, ad, ae, bQ, aE, bR, bS, aF, bT, aG, bU int32
	var O, bV, B, C, D, bW, aH, bX, bY, aI, aJ, aK, bZ, b0, b1, af int32
	var b2, b3, b4, ag, ah, ai, aj, b5, b6, b7, b8, b9, ca, E, cb, cc int32
	var cd, aL, ce, ak, cf, P, Q, R, cg, aM, ch, ci, S, T, U, cj int32
	var ck, cl, V, F, G, H, cm, cn, co, W, cp, aN, aO, al, cq, aP int32
	var cr, cs, ct, cu, cv, am, cw, aQ, cx, cy, cz, cA, cB, cC, cD, aR int32
	var cE, aS, cF, X, cG, aT, aU, cH, cI, e, cJ, aV, aW, aX, cK, aY int32
	var cL, cM, cN, cO, cP, cQ, cR, an, cS, cT, cU, ao, cV, ap, cW, aZ int32
	var cX, a0, I, cY, cZ, c0, a1, c1, k, l, n, o, p, c2, c3, c4 int32
	var c5, c6, c7, q, c8, c9, da int32
	var db, aq, a2, a3, ar, a4, a5, as, dc, a6, at, a7, Y, Z, J, dd int64
	var de, h, a8, a9, f, au, av, r int64
	s = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	K = l0
	aw = s
	aq = 0
	aa = s
	ab = s
	t = s
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	g = s
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	c = aw
l:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(g == ay) != 0 {
		goto m
	}
	ak = K
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
	P = ak
	ar = aq
	Q = aa
	R = ab
p:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	S = P
	as = ar
	T = Q
	U = R
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	V = S
	at = as
	F = T
	G = U
	H = t
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	W = V
	Y = at
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	al = W
	J = Y
D:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
	ap = al
F:
	cW = m.G1
	if cW == 0 {
		I = ap
		av = J
		goto e
	}
	aZ = ap
	au = J
G:
	cX = m.G1
	if cX != 0 {
		goto H
	}
	a0 = base.I32_wrap_i64(au)
I:
	I = a0
	av = au
e:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	a1 = I
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	db = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = bf
	aw = bj
	aq = db
	aa = bg
	ab = bh
	t = bi
	goto h
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 28
	m.StepsLeft = b
	return 0
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto j
k:
	bs = m.G0
	ax = bs - 112
	m.G0 = ax
	c = ax
	goto l
m:
	u = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	d = K
	w = u
	x = u
	az = u
	aA = u
N:
	bE = m.G1
	if bE == 2 {
		goto O
	}
	L = u
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	j = az
	y = aA
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	ac = w
	z = x
	A = j
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	ae = ac
V:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(L == aE) != 0 {
		goto W
	}
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	aF = ae
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	B = aF
	C = z
	D = A
b:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	aI = B
	aJ = C
	aK = D
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	af = aI
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(L == 2) != 0 {
		goto ah
	}
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		k = K
		r = aq
		l = aa
		n = ab
		o = t
		p = 0
		goto a
	}
	ak = aL
	goto n
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = bz
	w = bA
	x = bD
	az = bB
	aA = bC
	goto N
c:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aj
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ah
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aL = 0
	goto f
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	L = bK
	goto P
Q:
	bM = m.G0
	aB = bM - 16
	m.G0 = aB
	j = base.B2i32(d == 0)
	y = aB
	goto R
S:
	if j != 0 {
		B = w
		C = x
		D = j
		goto b
	}
	if d&3 != 0 {
		B = w
		C = x
		D = j
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO&31 != 12 {
		B = w
		C = x
		D = j
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = aC & -2
	ac = aD
	z = aC
	A = aD
	goto T
U:
	N = ac
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27871280 {
		aF = N
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ad != 0 {
		N = ad
		goto ak
	}
	ae = ad
	goto V
W:
	m.StepsLeft = b - 1
	Fn5123(m, A, 27871280)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ag = ae
		ah = z
		ai = A
		aj = 0
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aG = d + 20
	if z&1 == 0 {
		goto al
	}
	O = aG
am:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(O+28))))
	if bV&14336 == 6144 {
		aI = O
		aJ = z
		aK = A
		goto ae
	}
	m.G0 = y + 16
	aL = O
	goto f
al:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = bU
	goto am
ab:
	m.StepsLeft = b - 1
	Fn5124(m, d, 25267657)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bX = m.G1
	if bX == aH {
		ag = B
		ah = C
		ai = D
		aj = aH
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	b0 = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	b1 = Fn7640(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	af = b0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5083(m, af, 25387084, y)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ag = af
		ah = aJ
		ai = aK
		aj = 2
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a2 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a2
	P = c + 80
	ar = a3
	Q = c + 48
	R = c + 40
	goto p
q:
	m.StepsLeft = b - 1
	Fn10471(m, P, Q, R)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		k = P
		r = ar
		l = Q
		n = R
		o = t
		p = aM
		goto a
	}
	goto r
s:
	a4 = 2000001
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 2000000001
	S = c + 104
	as = a5
	T = c + 32
	U = c + 24
	goto t
u:
	m.StepsLeft = b - 1
	Fn10383(m, S, T, U)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = S
		r = as
		l = T
		n = U
		o = t
		p = 2
		goto a
	}
	goto v
w:
	dc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dc
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	V = c + 16
	at = a6
	F = c + 8
	G = c + 72
	H = c - -64
	goto x
y:
	m.StepsLeft = b - 1
	Fn10395(m, V, F, G, H)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = V
		r = at
		l = F
		n = G
		o = H
		p = 3
		goto a
	}
	goto z
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	W = base.B2i32(a7&1 == 0)
	Y = a7
	goto B
C:
	if W != 0 {
		aZ = W
		au = Y
		goto G
	}
	Z = Y >> 1
	aN = base.B2i32(2147483647 < uint64(Z+1073741824))
	if aN != 0 {
		al = aN
		J = Z
		goto D
	}
	aO = 1
	I = base.I32_wrap_i64(Z)<<(uint(aO)%32) | aO
	av = Z
	goto e
E:
	aP = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	h = J
	aQ = aP
	a8 = 0
ao:
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	aR = aP
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	X = aQ
	f = a8
as:
	cG = m.G1
	aT = 0
	if base.B2i32(cG == aT)|base.B2i32(aR == aT) != 0 {
		goto at
	}
	e = X
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		k = al
		r = J
		l = F
		n = G
		o = H
		p = 4
		goto a
	}
	ap = ao
	goto F
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cv)))
	dd = *(*int64)(unsafe.Add(a, uint32(am)))
	de = *(*int64)(unsafe.Add(a, uint32(am)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h = dd
	aQ = cw
	a8 = de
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
	an = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(an))) = h
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = f
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	ao = 0
	goto d
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aR = cD
	goto aq
ar:
	if !(uint64(h+1073741824) <= 2147483647) {
		a9 = h >> 63
		cF = *(*int32)(unsafe.Add(a, _consts[83]))
		X = cF
		f = a9 ^ h - a9
		goto as
	}
	aS = 1
	ao = base.I32_wrap_i64(h)<<(uint(aS)%32) | aS
	goto d
at:
	aU = 1
	m.StepsLeft = b - 1
	cH = Fn4221(m, X, 2, aU)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aU {
		goto aw
	}
	e = cH
	goto au
av:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV&16384 != 0 {
		goto ax
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = f
	if 4294967296 <= uint64(f) {
		goto ay
	}
	aY = base.B2i32(base.I32_wrap_i64(f) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aY
aA:
	if h < 0 {
		goto aB
	}
aC:
	ao = e
	goto d
ax:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto aD
	}
	aW = 0
aE:
	if 4294967296 <= uint64(f) {
		goto aF
	}
	aX = aW
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = aV&-16744449 | aX
	goto aA
aD:
	aW = 32768
	goto aE
aF:
	aX = 65536
	goto aG
ay:
	aY = 2
	goto az
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cL & -8193
	goto aC
H:
	a0 = aZ
	goto I
J:
	m.StepsLeft = b - 1
	cZ = Fn7688(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = I
		r = av
		l = F
		n = G
		o = H
		p = 5
		goto a
	}
	a1 = cZ
	goto K
L:
	m.G0 = c + 112
	m.StepsLeft = b
	return a1
}
func Fn10565(m *base.Module, l0 int32) int32 {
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
	bY = Fn7639(m, bX)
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
		B = 28510868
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
	aJ = 28512348
al:
	B = aJ
	goto b
aj:
	B = 28510864
	goto b
ai:
	B = 28510860
	goto b
ak:
	aJ = 28510796
	goto al
ae:
	m.StepsLeft = b - 1
	b0 = Fn10624(m, K, ae, 4968)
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
	if P == 27873456 {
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
	Fn5123(m, O, 27873456)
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
	ak = 25332111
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
	cJ = Fn9576(m, 120)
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
	Fn9427(m, v, aq, ak, T)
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
	as = 25379749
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
	dp = Fn9576(m, 120)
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
	Fn9427(m, y, ay, as, W)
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
	Fn10541(m, w, x, G, z)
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
	dM = Fn9583(m, z, 25332859, bg)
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
	Fn5124(m, H, 25172677)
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
func Fn10880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn5653(m, c, d)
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
func Fn11099(m *base.Module, l0 int32, l1 int32) int32 {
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
	ba = Fn11097(m, v, E, e, e, e, e, e, e, e)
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
	bg = Fn11097(m, v, I, W, H, x, x, x, x, x)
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
	J = 25235675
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
	bA = Fn11197(m, J, Z, aa)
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
	Fn5257(m, ac)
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
	K = 25235675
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
	b7 = Fn11197(m, K, af, ag)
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
	Fn5257(m, ai)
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
func Fn11214(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, aB, aC, aD, aE, t, aF, aG, aH, aI, f, W, X, Y, aJ int32
	var aK, aL, aM, aN, aO, aP, g, aQ, aR, Z, aa, ab, aS, aT, ac, u int32
	var v, j, aU, ad, r, ae, D, h, aV, af, aW, aX, E, aY, ag, ah int32
	var e, aZ, ai, s, w, a0, aj, F, a1, ak, G, al, am, a2, x, H int32
	var a3, an, a4, a5, I, a6, d, J, ao, c, a7, a8, ap, aq, K, a9 int32
	var ba, ar, bb, y, bc, as, L, bd, be, bf, N, bg, O, P, bh, bi int32
	var bj, Q, bk, at, z, au, av, aw, k, i, bl, bm, bn, R, bo, S int32
	var T, U, bp, A, bq, ax, B, V, ay, br, bs, bt, az, bu, l, n int32
	var o, p, bv, bw, bx, by, bz, bA, C, bB, bC, bD int32
	q = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	f = l0
	W = q
	X = q
	Y = q
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	g = q
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	u = W
	v = X
	j = Y
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	ad = v
m:
	r = f
	ae = q
	D = u
	h = ad
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto o
	}
	E = ae
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	ah = E
	e = D
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	x = r
	H = e
t:
	a3 = m.G1
	an = 0
	if base.B2i32(a3 == an)|base.B2i32(g == an) != 0 {
		goto u
	}
	I = x
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	d = I
	J = H
d:
	ao = J
	c = h
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	K = ao
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	y = K
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	L = y
D:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	N = L
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	P = N
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	Q = P
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	av = Q
	aw = c
L:
	k = av
	i = aw
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	R = d
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	S = R
	T = k
	U = i
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	ax = U
R:
	B = S
	V = T
	ay = ax
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	az = B
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = aF
	W = aG
	X = aH
	Y = aI
	goto g
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = p
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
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
	g = aP
	goto i
j:
	if f != 0 {
		goto W
	}
X:
	Z = *(*int32)(unsafe.Add(a, _consts[85]))
	if Z != 0 {
		goto Y
	}
	aa = 28494960
Z:
	m.StepsLeft = b
	return aa
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = aS + aT<<2
	u = ab
	v = base.B2i32(uint32(ac) <= uint32(ab))
	j = ac
	goto k
W:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aR&1 != 0 {
		goto aa
	}
	goto X
Y:
	aa = Z
	goto Z
l:
	if v != 0 {
		B = f
		V = u
		ay = v
		goto S
	}
	ad = u
	goto m
o:
	af = 16
	aW = *(*int32)(unsafe.Add(a, uint32(h+af)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	E = base.B2i32(aX&af == 0)
	goto p
q:
	if E != 0 {
		S = r
		T = D
		U = h
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ah = base.B2i32(ag&-3 == 0)
	e = ag
	goto r
s:
	if ah != 0 {
		d = r
		J = e
		goto d
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	s = e + 4
c:
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if w == 0 {
		goto ab
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if a0&8220 != 0 {
		goto ac
	}
	ak = w
ad:
	G = ak
ae:
	al = *(*int32)(unsafe.Add(a, _consts[87]))
	am = base.B2i32(G != al)
	if G != al {
		d = r
		J = am
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	x = a2
	H = am
	goto t
e:
	switch e {
	case 0:
		s = 28510868
		goto c
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if e&1 != 0 {
		goto ah
	}
	ai = 28512348
ai:
	s = ai
	goto c
ag:
	s = 28510864
	goto c
af:
	s = 28510860
	goto c
ah:
	ai = 28510796
	goto ai
ab:
	G = 0
	goto ae
ac:
	aj = w
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if a1&8220 != 0 {
		aj = F
		goto aj
	}
	ak = F
	goto ad
u:
	m.StepsLeft = b - 1
	a4 = Fn4355(m, x)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		l = x
		n = H
		o = h
		p = 0
		goto a
	}
	I = a4
	goto v
w:
	m.StepsLeft = b
	return I
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)))
	aq = base.B2i32(ap&2147418113 != 1431633921)
	if ap&2147418113 != 1431633921 {
		k = aq
		i = c
		goto b
	}
	K = aq
	goto z
A:
	m.StepsLeft = b - 1
	ba = Fn11213(m, d, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bb = m.G1
	if bb == ar {
		l = d
		n = K
		o = c
		p = ar
		goto a
	}
	y = ba
	goto B
C:
	as = base.B2i32(y == 0)
	if y == 0 {
		k = as
		i = c
		goto b
	}
	L = as
	goto D
E:
	m.StepsLeft = b - 1
	be = Fn11213(m, d, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		l = d
		n = L
		o = c
		p = 2
		goto a
	}
	N = be
	goto F
G:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if O != 0 {
		k = O
		i = c
		goto b
	}
	P = O
	goto H
I:
	m.StepsLeft = b - 1
	bi = Fn11213(m, d, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = d
		n = P
		o = c
		p = 3
		goto a
	}
	Q = bi
	goto J
K:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q+73))))
	if at != 0 {
		k = at
		i = c
		goto b
	}
	z = c + 28
	au = base.B2i32(uint32(z) < uint32(j))
	if uint32(z) < uint32(j) {
		ao = au
		c = z
		goto x
	}
	av = au
	aw = z
	goto L
M:
	m.StepsLeft = b - 1
	bm = Fn11213(m, d, i)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		l = d
		n = k
		o = i
		p = 4
		goto a
	}
	R = bm
	goto N
O:
	m.StepsLeft = b
	return R
Q:
	A = U + 28
	bq = base.B2i32(uint32(A) < uint32(j))
	if uint32(A) < uint32(j) {
		r = S
		ae = bq
		D = T
		h = A
		goto n
	}
	ax = A
	goto R
T:
	m.StepsLeft = b - 1
	bs = Fn11213(m, B, V)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = B
		n = V
		o = ay
		p = 5
		goto a
	}
	az = bs
	goto U
V:
	m.StepsLeft = b
	return az
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	u = aa
	goto x
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn10857(m, u, ac)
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
func Fn11700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn11698(m, w, e, 27880772, x, 2)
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
	aT = Fn11630(m, e, 24, 4)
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
	Fn11730(m)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(n))) = 25340661
	L = n
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn12694(m, 28479568, 25402852, L)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(o))) = 25264339
	N = o
	goto ah
ai:
	m.StepsLeft = b - 1
	b6 = Fn12694(m, 28479568, 25402852, N)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12547(m)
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
func Fn11702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[88]))))
	if aR != 4 {
		ak = e
		al = p
		am = E
		at = A
		goto D
	}
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	x = E + 27877808
	y = i + 8
	P = as
	goto k
l:
	V = 1
	m.StepsLeft = b - 1
	Fn11698(m, i, e, x, y, V)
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
	aY = Fn11630(m, e, 24, 4)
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
	Fn11730(m)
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(l))) = 25340661
	N = l
	goto W
X:
	m.StepsLeft = b - 1
	bE = Fn12694(m, 28479568, 25402852, N)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(n))) = 25264339
	O = n
	goto ah
ai:
	m.StepsLeft = b - 1
	cb = Fn12694(m, 28479568, 25402852, O)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12547(m)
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
func Fn11703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn11698(m, w, e, 27881192, x, 2)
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
	aU = Fn11630(m, e, 24, 4)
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
	Fn11730(m)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(n))) = 25340661
	K = n
	goto W
X:
	m.StepsLeft = b - 1
	bA = Fn12694(m, 28479568, 25402852, K)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(o))) = 25264339
	L = o
	goto ah
ai:
	m.StepsLeft = b - 1
	b7 = Fn12694(m, 28479568, 25402852, L)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12547(m)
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
func Fn11704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn11698(m, y, e, 27881564, z, 2)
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
	a4 = Fn11630(m, e, 24, 4)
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
	Fn11730(m)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(n))) = 25340661
	P = n
	goto Z
aa:
	m.StepsLeft = b - 1
	bK = Fn12694(m, 28479568, 25402852, P)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ae
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(o))) = 25264339
	Q = o
	goto ak
al:
	m.StepsLeft = b - 1
	ch = Fn12694(m, 28479568, 25402852, Q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn12547(m)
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
func Fn11706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, e, i int32
	var E, F, j, o, U, aM, aN, aO, aP, aQ, aR, aS, k, aT, aU, V int32
	var c, W, aV, X, Y, w, x, G, Z, aW, H, aX, aa, ab, y, z int32
	var aY, ac, aZ, a0, ad, g, A, a1, a2, I, p, ae, B, J, K, a3 int32
	var a4, af, a5, ag, L, d, a6, a7, a8, a9, ba, bb, bc, bd, be, ah int32
	var bf, ai, aj, bg, bh, bi, ak, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var N, O, P, bs, al, bt, bu, bv, bw, bx, by, bz, am, bA, bB, bC int32
	var bD, bE, bF, bG, an, bH, bI, l, Q, bJ, ao, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, ap, bS, bT, bU, bV, bW, bX, bY, aq, ar, as, bZ, at int32
	var b0, b1, b2, b3, b4, b5, b6, au, b7, b8, b9, ca, cb, cc, cd, av int32
	var ce, cf, n, R, cg, aw, ch, ci, cj, ck, cl, cm, cn, co, ax, cp int32
	var cq, cr, cs, ct, cu, cv, q, r, s, t, cw, cx, cy, cz, cA, cB int32
	var h, cC, cD, cE int32
	var cF, C, cG, ay, S, cH, u, T, az, v int64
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
	o = l5
	U = D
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
	c = U
	W = D
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	y = j
	z = o
	S = C
k:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(k == ac) != 0 {
		goto l
	}
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	g = y
	A = z
	u = S
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	K = A
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ag = e
s:
	L = K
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
	N = d
	O = g
	P = L
	T = u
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
	aq = N
	ar = O
	as = P
	az = T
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
	o = aJ
	U = aK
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
	V = aU + -64
	m.G0 = V
	c = V
	W = base.B2i32(331 <= uint32(j))
	goto i
j:
	if W != 0 {
		N = e
		O = j
		P = o
		T = C
		goto z
	}
	if j != 317 {
		aq = e
		ar = j
		as = o
		az = C
		goto D
	}
	cG = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cG
	ay = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	X = c + 53
	Y = l7 >> 31
	w = l7 ^ Y - Y
	x = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 10
	Z = base.I32_div_u_s(w, G)
	aW = w - Z*G | 48
	*(*uint8)(unsafe.Add(a, uint32(X-x&255+G))) = uint8(aW)
	H = x + 1
	if 9 < uint32(w) {
		w = Z
		x = H
		goto H
	}
	if l7 < 0 {
		goto I
	}
	aa = H
J:
	ab = aa & 255
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c - ab - -64
	y = c + 8
	z = c + 16
	S = ay
	goto k
I:
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(X-H&255+10))) = uint8(aX)
	aa = x + 2
	goto J
l:
	m.StepsLeft = b - 1
	Fn11698(m, y, e, 27881612, z, 3)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		q = e
		r = y
		s = z
		v = S
		t = 0
		goto a
	}
	goto m
n:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ad
	A = base.B2i32(ad == 0)
	u = cH
	goto o
p:
	if A != 0 {
		J = A
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	p = a2 - I
	ae = g + I
	B = (-12 - ae) & 3
	if uint32(p) < uint32(B) {
		J = p
		goto b
	}
	if uint32(p-B) < 24 {
		J = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = I + B + 24
	L = p
	d = B + (ae + 12)
	goto t
b:
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	a4 = Fn11630(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	af = 1
	a5 = m.G1
	if a5 == af {
		q = e
		r = g
		s = K
		v = u
		t = af
		goto a
	}
	ag = a4
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 317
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
		s = L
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
	Fn11730(m)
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
	m.G0 = c - -64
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
	Q = am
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
		q = N
		r = O
		s = P
		v = T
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
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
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
	l = bI - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(l))) = 25340661
	Q = l
	goto Z
aa:
	m.StepsLeft = b - 1
	bK = Fn12694(m, 28479568, 25402852, Q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ae
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	R = au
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
	*(*int32)(unsafe.Add(a, uint32(cq))) = R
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
	n = cf - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229729
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299605
	*(*int32)(unsafe.Add(a, uint32(n))) = 25264339
	R = n
	goto ak
al:
	m.StepsLeft = b - 1
	ch = Fn12694(m, 28479568, 25402852, R)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn12547(m)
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
func Fn11718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, g, p, v, P, Q, R, S, T, U, V, W, X, aV int32
	var aW, aX, aY, aZ, a0, a1, Y, a2, w, Z, x, q, aa, ab, a3, a4 int32
	var a5, a6, ac, ad, ae, af, ag, k, ah, ai, y, z, A, B, aj, ak int32
	var al, l, r, a7, am, i, an, C, D, ao, ap, E, F, G, s, t int32
	var a8, aq, a9, H, I, ba, bb, bc, ar, as, at, j, u, f, au, bd int32
	var be, h, bf, av, bg, bh, bi, bj, bk, bl, bm, aw, bn, ax, ay, bo int32
	var bp, az, bq, br, aA, bs, bt, aB, aC, bu, bv, bw, J, bx, aD, by int32
	var bz, bA, bB, bC, bD, bE, n, bF, o, bG, bH, K, L, N, bI, O int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, d, bR, bS, bT int32
	e = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	g = l0
	p = l1
	v = l2
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
	X = e
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	Y = e
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	af = P
	ag = Q
	k = R
	ah = S
	ai = T
	y = U
	z = V
	A = W
	B = X
j:
	aj = g
	ak = af
	al = ag
	l = ah
	r = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	G = aj
	s = ak
	t = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	as = G
	at = s
	j = t
	u = l
o:
	f = as
	au = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto q
	}
	h = au
r:
	bf = m.G1
	av = 0
	if base.B2i32(bf == av)|base.B2i32(Y == av) != 0 {
		goto s
	}
	o = h
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	K = o
	L = j
	N = u
c:
	bI = m.G1
	if bI == 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	g = aJ
	p = aU
	v = aK
	P = aL
	Q = aM
	R = aN
	S = aO
	T = aP
	U = aQ
	V = aR
	W = aS
	X = aT
	goto f
A:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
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
	Y = a1
	goto h
i:
	w = 0
	Z = g + 380
	x = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = x - 1
	if q != 0 {
		goto B
	}
	ad = x
	ae = w
C:
	af = ad
	ag = q
	k = ae
	ah = w
	ai = w
	y = Z
	z = g + 388
	A = g + 172
	B = g + 176
	goto j
B:
	aa = 2
	ab = x - aa
	a3 = *(*int32)(unsafe.Add(a, uint32(g+176)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+388)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+q<<(uint(aa)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if a3 == a5+a6 {
		goto D
	}
	ac = q
E:
	ad = ab
	ae = ac
	goto C
D:
	ac = ab
	goto E
l:
	am = 4
	i = *(*int32)(unsafe.Add(a, uint32(v+r<<(uint(am)%32)+am)))
	an = i - 2
	if uint32(an) <= uint32(i) {
		goto F
	}
	C = 0
G:
	if uint32(l) < uint32(C) {
		goto H
	}
	D = l
I:
	ao = 2
	if uint32(ao) < uint32(k-i) {
		goto J
	}
	ap = k
K:
	if uint32(i) < uint32(k) {
		goto L
	}
	E = k
M:
	if uint32(i) < uint32(E) {
		goto N
	}
	F = i
O:
	G = F
	s = D
	t = base.B2i32(uint32(F) < uint32(D))
	goto m
F:
	C = an
	goto G
H:
	D = C
	goto I
J:
	ap = i + ao
	goto K
L:
	E = ap
	goto M
N:
	F = E
	goto O
n:
	if t != 0 {
		K = s
		L = t
		N = l
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq+s<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	I = G + 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if I == ba {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aq+I<<2)))
	ar = H + bc
Q:
	as = a9 + H
	at = H
	j = ar
	u = I
	goto o
P:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = bb
	goto Q
q:
	be = base.B2i32(uint32(j) <= uint32(f))
	if uint32(j) <= uint32(f) {
		K = be
		L = j
		N = u
		goto c
	}
	h = j - f
	goto r
s:
	bg = m.G1
	if bg == 2 {
		goto R
	}
	aw = 0
S:
	bn = m.G1
	ax = 0
	if base.B2i32(bn == ax)&base.B2i32(ax <= h) != 0 {
		goto T
	}
	bx = m.G1
	aD = 0
	if base.B2i32(bx == aD)|base.B2i32(aw == aD) != 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bF = m.G1
	if bF == 1 {
		goto A
	}
	o = n
	goto t
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	n = 0
	goto a
R:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aw = bm
	goto S
T:
	ay = 0
	if h == ay {
		J = ay
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[89]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[90]))))
	if az == 0 {
		goto Y
	}
	if h == 1 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[89]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(br+az<<4)+uint32(_consts[90]))))
	if aA == 0 {
		goto Z
	}
	if h == 2 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[89]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+aA<<4)+uint32(_consts[90]))))
	if aB == 0 {
		goto aa
	}
	if h == 3 {
		goto b
	}
	aC = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[89]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aB<<(uint(aC)%32))+uint32(_consts[90]))))
	if bw == 0 {
		J = aC
		goto d
	}
b:
	J = 0
d:
	n = J
	goto a
Y:
	n = 1
	goto a
Z:
	n = 2
	goto a
aa:
	n = 3
	goto a
U:
	m.StepsLeft = b - 1
	Fn12604(m, 25342842, 25299550, 365, 25246636)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if o != 0 {
		f = f + o
		au = o
		goto p
	}
	goto v
w:
	m.StepsLeft = b
	return 0
x:
	O = r + 1
	bJ = base.B2i32(O != p)
	if O != p {
		aj = bJ
		ak = K
		al = L
		l = N
		r = O
		goto k
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn12222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = Fn11630(m, u, ar, ar)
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
	bT = Fn11750(m, l, B, R, N, R, O, R, P, Q, b)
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
func Fn12319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	V = Fn12317(m, c, i, n, o, p, j)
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
func Fn12427(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, u, v, w, x, y, z, h, A, B, C, D, E, F, G int32
	var i, H, j, c, f, I, J, k, K, L, N, l, n, O, P, Q int32
	var R, S, T, U, o, V, W, X, Y, Z, aa, ab, p, ac, ad, d int32
	var g, ae, q, af, ag, ah, ai, aj, ak, al, am, r, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, s, aC, aD, aE, aF int32
	var aG int32
	_ = af
	e = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	h = e
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = e
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = h
	f = e
g:
	I = m.G1
	if I == 0 {
		goto h
	}
	k = f
i:
	K = m.G1
	if K == 0 {
		goto j
	}
k:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(i == l) != 0 {
		goto l
	}
m:
	at = m.G1
	if at == 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
a:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto c
r:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + s
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + s
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto e
f:
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	c = j
	f = base.B2i32(j == 0)
	goto g
h:
	if f != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	k = J - 1
	goto i
j:
	switch k {
	case 0:
		goto o
	default:
	case 2:
		goto s
	}
	goto k
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b
	return c
l:
	n = 0
	O = m.G1
	if O == 2 {
		goto t
	}
	o = n
u:
	V = m.G1
	if V == 2 {
		goto v
	}
	p = n
w:
	ac = m.G1
	if ac == 0 {
		goto x
	}
	g = o
y:
	ae = m.G1
	q = 0
	if base.B2i32(ae == q)|base.B2i32(p == q) != 0 {
		goto z
	}
A:
	ah = m.G1
	if ah == 0 {
		goto B
	}
C:
	as = m.G1
	if as == 1 {
		goto r
	}
	goto m
t:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = U
	goto u
D:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + r
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + r
	goto C
v:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto w
x:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 225
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25283015
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25299435
	*(*int32)(unsafe.Add(a, uint32(d))) = 25373848
	g = d
	goto y
z:
	m.StepsLeft = b - 1
	af = Fn12694(m, 28479568, 25402852, g)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto D
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn12547(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = av
	goto a
q:
	m.StepsLeft = b
	return c
}
func Fn12484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, j, x, e, E int32
	var F, ah, ai, aj, ak, al, am, an, k, ao, ap, G, l, n, b, aq int32
	var H, I, o, p, q, ar, J, as, at, r, au, K, L, N, g, O int32
	var av, P, Q, h, R, y, aw, s, ax, ay, S, az, t, aA, T, aB int32
	var aC, aD, U, V, u, v, aE, aF, aG, z, aH, W, aI, d, aJ, A int32
	var B, C, D, aK, aL, aM, aN, aO, aP, i, aQ, aR, aS int32
	var aT int64
	w = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	j = l0
	x = l1
	e = l2
	E = w
	F = w
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	k = w
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	l = x
	n = E
	b = F
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	o = j
	p = l
	q = n
k:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(k == J) != 0 {
		goto l
	}
	r = q
m:
	au = m.G1
	if au == 0 {
		goto n
	}
	h = o
	R = p
	y = r
o:
	aw = m.G1
	if aw != 0 {
		goto p
	}
	s = b + 80
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	t = y
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	u = s
	v = t
u:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	z = u
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	W = v
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
A:
	d = W
a:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	j = ac
	x = ag
	e = ad
	E = ae
	F = af
	goto e
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = D
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = c
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto g
h:
	ap = m.G0
	G = ap - 176
	m.G0 = G
	l = x - 1
	n = -1
	b = G
	goto i
j:
	switch l {
	case 0:
	case 1:
		h = j
		R = l
		y = n
		goto o
	default:
		W = n
		goto y
	}
	H = b + 80
	base.MemoryFill(m, H, int32(0), int32(96))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(I)
	o = H
	p = b + 16
	q = b + 12
	goto k
l:
	m.StepsLeft = c - 1
	as = Fn12543(m, o, p, 2, q)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		A = o
		B = p
		C = q
		D = 0
		goto b
	}
	r = as
	goto m
n:
	if r != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 4
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 0 {
		goto c
	}
	N = L
	g = b + 32
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g-8))))
	if O != 0 {
		goto E
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g-6))))
	if av != 1 {
		goto F
	}
	aT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(aT)
	d = 0
	goto a
C:
	*(*int32)(unsafe.Add(a, _consts[34])) = r
	d = -1
	goto a
c:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	d = Q
	goto a
E:
	*(*int32)(unsafe.Add(a, _consts[34])) = O
	d = -1
	goto a
F:
	P = N - 1
	if P == 0 {
		goto c
	}
	N = P
	g = g + 32
	goto D
p:
	s = R
	goto q
r:
	m.StepsLeft = c - 1
	ay = Fn12518(m, h, s)
	a = m.M
	c = m.StepsLeft
	S = 1
	az = m.G1
	if az == S {
		A = h
		B = s
		C = y
		D = S
		goto b
	}
	t = ay
	goto s
t:
	if t != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + T
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		goto H
	}
	U = 0
I:
	V = aB&65531 | U
	*(*uint16)(unsafe.Add(a, uint32(b)+82)) = uint16(V)
	u = V
	v = 0
	goto u
G:
	*(*int32)(unsafe.Add(a, _consts[34])) = t
	d = -1
	goto a
H:
	U = T
	goto I
v:
	m.StepsLeft = c - 1
	aF = Fn12519(m, h, u)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		A = h
		B = u
		C = v
		D = 2
		goto b
	}
	z = aF
	goto w
x:
	if z == 0 {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = z
	d = -1
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[34])) = 28
	goto A
B:
	m.G0 = b + 176
	m.StepsLeft = c
	return d
}
func Fn12627(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if 1072693248 <= uint32(e) {
		goto a
	}
	if uint32(e) <= 1071644671 {
		goto b
	}
	if d < 0 {
		goto c
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
d:
	return o
a:
	if base.I32_wrap_i64(d)|(e-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	if 0 <= d {
		goto e
	}
	h = float64(3.141592653589793)
f:
	return h
e:
	h = float64(0)
	goto f
b:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto d
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
}
func Fn12643(m *base.Module, l0 int32, l1 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, d, a, v, w, l, n, O, P, Q, x, y, z, R, S, h float64
	var p, T, U, V, W, X, A, Y, B, e, o, Z, aa, ab, C, D float64
	var E, ac, ad, i, q, ae, af, ag, ah, ai, F, aj, G, f float64
	var r, s, ak, H, t, u, al, I int64
	var j, J, K, k, L, N int32
	g = base.F64_abs(l1)
	if uint32(l0) <= 1072955391 {
		goto e
	}
	a = base.F64_div(float64(1), base.F64_mul(l1, l1))
	if uint32(l0) <= 1074191212 {
		goto f
	}
	v = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-483.5191916086514)), float64(-1025.0951316110772))), float64(-637.5664433683896))), float64(-160.63638485582192))), float64(-17.757954917754752))), float64(-0.799283237680523))), float64(-0.0098649429247001))
	w = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-22.44095244658582)), float64(474.52854120695537))), float64(2553.0504064331644))), float64(3199.8582195085955))), float64(1536.729586084437))), float64(325.7925129965739))), float64(30.33806074348246))
g:
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & 9223372032559808512)
	n = base.F64_add(base.F64_mul(base.F64_sub(l, g), base.F64_add(g, l)), base.F64_div(v, base.F64_add(base.F64_mul(a, w), float64(1))))
	r = base.I64_reinterpret_f64(n)
	j = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if uint32(j-969) < 63 {
		goto h
	}
	if uint32(j) < 969 {
		goto i
	}
	if uint32(j) < 1033 {
		J = 0
		goto c
	}
	if r == -4503599627370496 {
		goto j
	}
	if j == 2047 {
		goto k
	}
	if r < 0 {
		goto l
	}
	m.StepsLeft = c - 1
	P = Fn12647(m, 0)
	b = m.M
	c = m.StepsLeft
	e = P
a:
	o = base.F64_sub(float64(-0.5625), base.F64_mul(l, l))
	t = base.I64_reinterpret_f64(o)
	k = base.I32_wrap_i64(int64(uint64(t)>>52)) & 2047
	if uint32(k-969) < 63 {
		goto m
	}
	if uint32(k) < 969 {
		goto n
	}
	if uint32(k) < 1033 {
		L = 0
		goto d
	}
	if t == -4503599627370496 {
		goto o
	}
	if k == 2047 {
		goto p
	}
	if t < 0 {
		goto q
	}
	m.StepsLeft = c - 1
	aa = Fn12647(m, 0)
	b = m.M
	c = m.StepsLeft
	f = aa
b:
	m.StepsLeft = c
	return base.F64_div(base.F64_mul(e, f), g)
e:
	d = base.F64_add(g, float64(-1))
	m.StepsLeft = c
	return base.F64_sub(float64(0.15493708848953247), base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.002166375594868791)), float64(0.035478304325618236))), float64(-0.11089469428239668))), float64(0.31834661990116175))), float64(-0.3722078760357013))), float64(0.41485611868374833))), float64(-0.0023621185607526594)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.011984499846799107)), float64(0.01363708391202905))), float64(0.12617121980876164))), float64(0.07182865441419627))), float64(0.540397917702171))), float64(0.10642088040084423))), float64(1))))
f:
	v = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-9.814329344169145)), float64(-81.2874355063066))), float64(-184.60509290671104))), float64(-162.39666946257347))), float64(-62.375332450326006))), float64(-10.558626225323291))), float64(-0.6938585727071818))), float64(-0.009864944034847148))
	w = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-0.0604244152148581)), float64(6.570249770319282))), float64(108.63500554177944))), float64(429.00814002756783))), float64(645.3872717332679))), float64(434.56587747522923))), float64(137.65775414351904))), float64(19.651271667439257))
	goto g
c:
	Q = *(*float64)(unsafe.Add(b, _consts[94]))
	x = *(*float64)(unsafe.Add(b, _consts[95]))
	y = base.F64_add(base.F64_mul(n, Q), x)
	z = base.F64_sub(y, x)
	R = *(*float64)(unsafe.Add(b, _consts[96]))
	S = *(*float64)(unsafe.Add(b, _consts[97]))
	h = base.F64_add(base.F64_mul(z, R), base.F64_add(base.F64_mul(z, S), n))
	p = base.F64_mul(h, h)
	T = *(*float64)(unsafe.Add(b, _consts[98]))
	U = *(*float64)(unsafe.Add(b, _consts[99]))
	V = *(*float64)(unsafe.Add(b, _consts[100]))
	W = *(*float64)(unsafe.Add(b, _consts[101]))
	s = base.I64_reinterpret_f64(y)
	K = base.I32_wrap_i64(s) << 4 & 2032
	X = *(*float64)(unsafe.Add(b, uint32(K)+uint32(_consts[102])))
	A = base.F64_add(base.F64_mul(base.F64_mul(p, p), base.F64_add(base.F64_mul(h, T), U)), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(h, V), W)), base.F64_add(X, h)))
	ak = *(*int64)(unsafe.Add(b, uint32(K)+uint32(_consts[103])))
	H = ak + s<<45
	if J == 0 {
		goto r
	}
	B = base.F64_reinterpret_i64(H)
	e = base.F64_add(base.F64_mul(B, A), B)
	goto a
h:
	J = j
	goto c
i:
	e = float64(1)
	goto a
j:
	e = float64(0)
	goto a
k:
	e = base.F64_add(n, float64(1))
	goto a
l:
	m.StepsLeft = c - 1
	O = Fn12646(m, 0)
	b = m.M
	c = m.StepsLeft
	e = O
	goto a
r:
	m.StepsLeft = c - 1
	Y = Fn12649(m, A, H, s)
	b = m.M
	c = m.StepsLeft
	e = Y
	goto a
d:
	ab = *(*float64)(unsafe.Add(b, _consts[94]))
	C = *(*float64)(unsafe.Add(b, _consts[95]))
	D = base.F64_add(base.F64_mul(o, ab), C)
	E = base.F64_sub(D, C)
	ac = *(*float64)(unsafe.Add(b, _consts[96]))
	ad = *(*float64)(unsafe.Add(b, _consts[97]))
	i = base.F64_add(base.F64_mul(E, ac), base.F64_add(base.F64_mul(E, ad), o))
	q = base.F64_mul(i, i)
	ae = *(*float64)(unsafe.Add(b, _consts[98]))
	af = *(*float64)(unsafe.Add(b, _consts[99]))
	ag = *(*float64)(unsafe.Add(b, _consts[100]))
	ah = *(*float64)(unsafe.Add(b, _consts[101]))
	u = base.I64_reinterpret_f64(D)
	N = base.I32_wrap_i64(u) << 4 & 2032
	ai = *(*float64)(unsafe.Add(b, uint32(N)+uint32(_consts[102])))
	F = base.F64_add(base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(i, ae), af)), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(i, ag), ah)), base.F64_add(ai, i)))
	al = *(*int64)(unsafe.Add(b, uint32(N)+uint32(_consts[103])))
	I = al + u<<45
	if L == 0 {
		goto s
	}
	G = base.F64_reinterpret_i64(I)
	f = base.F64_add(base.F64_mul(G, F), G)
	goto b
m:
	L = k
	goto d
n:
	f = float64(1)
	goto b
o:
	f = float64(0)
	goto b
p:
	f = base.F64_add(o, float64(1))
	goto b
q:
	m.StepsLeft = c - 1
	Z = Fn12646(m, 0)
	b = m.M
	c = m.StepsLeft
	f = Z
	goto b
s:
	m.StepsLeft = c - 1
	aj = Fn12649(m, F, I, u)
	b = m.M
	c = m.StepsLeft
	f = aj
	goto b
}
func Fn12650(m *base.Module, l0 float64) float64 {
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
