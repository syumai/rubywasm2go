package p133

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p123"
	"math"
	"unsafe"
)

func Fn96(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, T, U, V, W, X, v, Y, Z, f, w, aa, ab, ac, ad, ae int32
	var af, ag, x, ah, ai, g, aj, y, ak, al, am, an, ao, d, ap, aq int32
	var ar, as, at, au, h, z, A, B, i, j, av, aw, ax, ay, az, aA int32
	var aB, o, aC, aD, k, C, l, n, p, aE, D, aF, aG, q, aH, aI int32
	var E, r, F, G, aJ, aK, aL, aM, aN, aO, aP, aQ, s, aR, aS, aT int32
	var aU, aV, aW, aX, H, aY, I, aZ, t, a0, J, a1, a2, a3, a4, a5 int32
	var a6, a7, K, a8, a9, ba, bb, bc, L, bd, be, bf, N, O, P, bg int32
	var bh, bi, bj, bk, bl, e, bm, bn, bo, Q, bp, u, bq, br, R, bs int32
	var bt, bu, bv, bw, bx, S, by, bz, bA int32
	c = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	f = l0
	w = c
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	x = c
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	g = w
h:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(x == y) != 0 {
		goto i
	}
	u = g
j:
	bq = m.G1
	if bq == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = Y
	w = Z
	goto d
l:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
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
	x = ag
	goto f
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = ai
	goto h
i:
	ak = m.G1
	if ak == 2 {
		goto m
	}
	h = f
	z = c
	A = c
	B = c
	i = 80
	j = g
n:
	av = m.G1
	if av == 2 {
		goto o
	}
	o = c
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	l = z
	n = A
	p = B
r:
	aE = m.G1
	D = 0
	if base.B2i32(aE == D)|base.B2i32(o == D) != 0 {
		goto s
	}
	q = h
t:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r = E
	F = base.B2i32(E == 0)
v:
	if F != 0 {
		goto w
	}
	G = 1
x:
	if G != 0 {
		goto y
	}
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bp = m.G1
	if bp == 1 {
		goto l
	}
	u = Q
	goto j
m:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = au
	z = aq
	A = ar
	B = as
	i = at
	j = ap
	goto n
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = P
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	Q = 0
	goto a
o:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = aB
	goto p
q:
	aD = m.G0
	k = aD - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	l = k
	n = C
	p = k + 8
	goto r
s:
	m.StepsLeft = b - 1
	aF = Fn8803(m, j, i, h, p, n)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		N = h
		O = i
		P = 0
		goto b
	}
	q = aF
	goto t
u:
	r = i
	F = j
	goto v
w:
	G = aH
	goto x
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	goto z
B:
	aK = m.G1
	if aK == 2 {
		goto E
	}
	s = n
F:
	aR = m.G1
	if aR == 2 {
		goto G
	}
	H = 0
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	t = s
J:
	a0 = m.G1
	J = 0
	if base.B2i32(a0 == J)|base.B2i32(H == J) != 0 {
		goto K
	}
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
N:
	L = 1
	bd = m.G1
	if bd == L {
		N = q
		O = r
		P = L
		goto b
	}
	goto C
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto F
O:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + K
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + K
	goto N
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	H = aX
	goto H
I:
	I = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(I+16))) = r
	aZ = *(*int32)(unsafe.Add(a, uint32(I+8)))
	t = aZ
	goto J
K:
	m.StepsLeft = b - 1
	Fn9660(m, t)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = l + 16
	Q = q
	goto a
k:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u != br {
		goto P
	}
	R = 0
Q:
	m.StepsLeft = b
	return R
P:
	R = u
	goto Q
}
func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, F, k, l int32
	var j, G, H, ar, as, at, au, av, aw, ax, q, ay, az, c, I, b int32
	var r, n, aA, J, K, aB, aC, L, s, t, N, O, P, aD, Q, u int32
	var v, w, R, aE, x, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO int32
	var aP, y, z, A, o, S, T, aQ, aR, aS, aT, aU, aV, aW, U, aX int32
	var aY, B, V, C, D, aZ, W, a0, a1, X, a2, a3, a4, a5, a6, a7 int32
	var a8, g, a9, ba, bb, Y, Z, bc, aa, bd, ab, ac, ad, ae, af, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, bm int32
	var i, E int64
	p = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	F = l0
	k = l1
	l = l2
	j = l3
	G = p
	H = p
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	q = p
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	b = F
	r = G
	n = H
h:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(q == J) != 0 {
		goto i
	}
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = k
	v = l
	w = j
	R = n
l:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
	aa = w
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = al
	k = am
	l = an
	j = ao
	G = aq
	H = ap
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	m.StepsLeft = d
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = ax
	goto f
g:
	az = m.G0
	c = az - 624
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = i
	I = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 100
	b = c
	r = c + 576
	n = I
	goto h
i:
	K = 0
	m.StepsLeft = d - 1
	Fn178(m, r, K, l)
	a = m.M
	d = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		ab = k
		ac = l
		ad = j
		ae = n
		af = K
		goto a
	}
	goto j
k:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	L = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if j&-3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b - -64
	s = 512
	t = n
	N = b + 52
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if L != 0 {
		goto r
	}
	O = t
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 138
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 576
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	Q = b + 12
	u = Q
	v = Q
	w = s
	R = t
	goto l
p:
	s = j
	t = 16383
	N = b + 60
	goto q
r:
	O = L
	goto s
m:
	x = 0
	aF = m.G1
	if aF == 2 {
		goto t
	}
	y = 140
	z = u
	A = 141
	o = v
	S = x
	T = x
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	U = x
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	C = S
	D = T
y:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto z
	}
	X = o
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = 1
	bc = m.G1
	if bc == Z {
		ab = u
		ac = v
		ad = w
		ae = R
		af = Z
		goto a
	}
	aa = Y
	goto n
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = aK
	z = aL
	A = aM
	o = aN
	S = aP
	T = aO
	goto u
C:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	Y = 0
	goto b
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = aW
	goto w
x:
	aY = m.G0
	B = aY - 16
	m.G0 = B
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto y
z:
	m.StepsLeft = d - 1
	a0 = Fn4148(m, C, y, z, A, o)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto C
	}
	X = a0
	goto A
B:
	m.G0 = D + 16
	Y = X
	goto b
o:
	m.G0 = b + 624
	m.StepsLeft = d
	return aa
}
func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, F, k, l int32
	var j, G, H, ar, as, at, au, av, aw, ax, q, ay, az, c, I, b int32
	var r, n, aA, J, K, aB, aC, L, s, t, N, O, P, aD, Q, u int32
	var v, w, R, aE, x, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO int32
	var aP, y, z, A, o, S, T, aQ, aR, aS, aT, aU, aV, aW, U, aX int32
	var aY, B, V, C, D, aZ, W, a0, a1, X, a2, a3, a4, a5, a6, a7 int32
	var a8, g, a9, ba, bb, Y, Z, bc, aa, bd, ab, ac, ad, ae, af, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, bm int32
	var i, E int64
	p = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	F = l0
	k = l1
	l = l2
	j = l3
	G = p
	H = p
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	q = p
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	b = F
	r = G
	n = H
h:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(q == J) != 0 {
		goto i
	}
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = k
	v = l
	w = j
	R = n
l:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
	aa = w
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = al
	k = am
	l = an
	j = ao
	G = aq
	H = ap
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	m.StepsLeft = d
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = ax
	goto f
g:
	az = m.G0
	c = az - 624
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = i
	I = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 100
	b = c
	r = c + 576
	n = I
	goto h
i:
	K = 0
	m.StepsLeft = d - 1
	Fn178(m, r, K, l)
	a = m.M
	d = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		ab = k
		ac = l
		ad = j
		ae = n
		af = K
		goto a
	}
	goto j
k:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	L = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if j&-3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b - -64
	s = 512
	t = n
	N = b + 52
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if L != 0 {
		goto r
	}
	O = t
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 576
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	Q = b + 12
	u = Q
	v = Q
	w = s
	R = t
	goto l
p:
	s = j
	t = 16383
	N = b + 60
	goto q
r:
	O = L
	goto s
m:
	x = 0
	aF = m.G1
	if aF == 2 {
		goto t
	}
	y = 140
	z = u
	A = 141
	o = v
	S = x
	T = x
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	U = x
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	C = S
	D = T
y:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto z
	}
	X = o
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = 1
	bc = m.G1
	if bc == Z {
		ab = u
		ac = v
		ad = w
		ae = R
		af = Z
		goto a
	}
	aa = Y
	goto n
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = aK
	z = aL
	A = aM
	o = aN
	S = aP
	T = aO
	goto u
C:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	Y = 0
	goto b
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = aW
	goto w
x:
	aY = m.G0
	B = aY - 16
	m.G0 = B
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto y
z:
	m.StepsLeft = d - 1
	a0 = Fn4148(m, C, y, z, A, o)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto C
	}
	X = a0
	goto A
B:
	m.G0 = D + 16
	Y = X
	goto b
o:
	m.G0 = b + 624
	m.StepsLeft = d
	return aa
}
func Fn297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ak, al, am, an, ao, o, ap, aq, ar, as, at, d, c, P, p int32
	var Q, au, av, aw, ax, ay, az, aA, e, aB, aC, z, A, aD, B, R int32
	var aE, aF, q, t, aG, S, aH, T, aI, aJ, u, aK, aL, U, aM, C int32
	var aN, V, k, D, aO, aP, aQ, v, aR, W, aS, aT, f, aU, aV, aW int32
	var w, aX, aY, aZ, x, a0, X, Y, a1, Z, aa, a2, a3, E, ab, a4 int32
	var ac, a5, a6, ad, a7, F, G, a8, H, a9, ba, bb, bc, bd, l, be int32
	var bf, bg, bh, bi, bj, y, I, J, K, L, ae, bk, bl, bm, bn, bo int32
	var bp, bq, af, br, bs, N, bt, ag, bu, bv, ah, bw, bx, by, bz, bA int32
	var bB, bC, n, bD, bE, bF, ai, bG, aj, O, bH, g, h, i, j, bI int32
	var bJ, bK, bL, bM, bN, r, bO, bP, bQ int32
	s = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	c = l1
	P = s
	p = s
	Q = s
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	e = s
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	q = P
	t = Q
i:
	aG = m.G1
	if q != 0 {
		goto j
	}
	S = 1
k:
	if S != 0 {
		goto l
	}
	Z = q
	aa = p
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	F = c
	G = Z
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 6) != 0 {
		goto p
	}
	aj = d
q:
	O = aj
b:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = *(*int32)(unsafe.Add(a, uint32(o)+16))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ap
	c = at
	P = aq
	p = ar
	Q = as
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = j
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = t
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	e = aA
	goto g
h:
	aC = m.G0
	z = 16
	A = aC - z
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	aD = m.G0
	B = aD - z
	m.G0 = B
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aF = Fn8587(m, aE)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + z
	q = base.B2i32(base.B2i32(aF != 0) == 0)
	t = A
	goto i
j:
	S = aG
	goto k
l:
	aH = m.G1
	T = 0
	if base.B2i32(aH == T)|base.B2i32(e == T) != 0 {
		goto s
	}
	u = q
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	C = u
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	V = C
x:
	k = V
	D = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	v = D
A:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	f = k
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	w = v
E:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
	x = w
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	Y = x
I:
	a1 = m.G1
	if a1 == 0 {
		O = d
		goto b
	}
	Z = f
	aa = Y
	goto m
s:
	m.StepsLeft = b - 1
	aI = Fn299(m, d, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		g = c
		h = q
		i = p
		j = 0
		goto a
	}
	u = aI
	goto t
u:
	m.StepsLeft = b - 1
	aL = Fn3262(m, u, d, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aM = m.G1
	if aM == U {
		g = c
		h = u
		i = p
		j = U
		goto a
	}
	C = aL
	goto v
w:
	if 0 < C {
		O = d
		goto b
	}
	V = d
	goto x
z:
	m.StepsLeft = b - 1
	aP = Fn8776(m, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = c
		h = k
		i = D
		j = 2
		goto a
	}
	v = aP
	goto A
B:
	W = 3
	m.StepsLeft = b - 1
	aS = Fn285(m, k, W)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = c
		h = k
		i = v
		j = W
		goto a
	}
	f = aS
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn299(m, f, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = c
		h = f
		i = v
		j = 4
		goto a
	}
	w = aV
	goto E
F:
	m.StepsLeft = b - 1
	aY = Fn3262(m, w, f, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		g = c
		h = f
		i = w
		j = 5
		goto a
	}
	x = aY
	goto G
H:
	X = base.B2i32(x <= 0)
	if x <= 0 {
		k = f
		D = X
		goto y
	}
	Y = X
	goto I
n:
	a3 = m.G0
	E = a3 - 16
	m.G0 = E
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn8604(m, a4)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto J
	}
	ad = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a7 = Fn7944(m, ad)
	a = m.M
	b = m.StepsLeft
	F = a7
	G = t + 12
	goto o
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	ad = a6
	goto K
p:
	H = 0
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	y = d
	I = F
	J = 1
	K = G
	L = H
	ae = H
M:
	bk = m.G1
	if bk == 2 {
		goto N
	}
	af = H
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	N = ae
Q:
	bt = m.G1
	ag = 0
	if base.B2i32(bt == ag)|base.B2i32(af == ag) != 0 {
		goto R
	}
	ah = y
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		g = F
		h = G
		i = aa
		j = 6
		goto a
	}
	aj = ai
	goto q
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = be
	I = bf
	J = bg
	K = bh
	L = bi
	ae = bj
	goto M
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = N
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	ai = 0
	goto c
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	af = bq
	goto O
P:
	m.StepsLeft = b - 1
	bs = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	N = bs
	goto Q
R:
	m.StepsLeft = b - 1
	bu = Fn3842(m, y, I, J, K, L, N)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto U
	}
	ah = bu
	goto S
T:
	ai = ah
	goto c
r:
	m.G0 = t + 16
	m.StepsLeft = b
	return O
}
func Fn298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aj, ak, al, am, an, o, ao, ap, aq, ar, as, d, c, P, p int32
	var Q, at, au, av, aw, ax, ay, az, e, aA, aB, z, A, aC, B, R int32
	var aD, aE, q, t, aF, S, aG, T, aH, aI, u, aJ, aK, U, aL, C int32
	var aM, V, k, D, aN, aO, aP, v, aQ, aR, aS, f, aT, aU, aV, w int32
	var aW, aX, aY, x, aZ, W, X, a0, Y, Z, a1, a2, E, aa, a3, ab int32
	var a4, a5, ac, a6, F, G, a7, H, a8, a9, ba, bb, bc, l, bd, be int32
	var bf, bg, bh, bi, y, I, J, K, L, ad, bj, bk, bl, bm, bn, bo int32
	var bp, ae, bq, br, N, bs, af, bt, bu, ag, bv, bw, bx, by, bz, bA int32
	var bB, n, bC, bD, bE, ah, bF, ai, O, bG, g, h, i, j, bH, bI int32
	var bJ, bK, bL, bM, r, bN, bO, bP int32
	s = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	d = l0
	c = l1
	P = s
	p = s
	Q = s
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	e = s
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	q = P
	t = Q
i:
	aF = m.G1
	if q != 0 {
		goto j
	}
	S = 1
k:
	if S != 0 {
		goto l
	}
	Y = q
	Z = p
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	F = c
	G = Y
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 6) != 0 {
		goto p
	}
	ai = d
q:
	O = ai
b:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+16))
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ao
	c = as
	P = ap
	p = aq
	Q = ar
	goto e
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = j
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = az
	goto g
h:
	aB = m.G0
	z = 16
	A = aB - z
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	aC = m.G0
	B = aC - z
	m.G0 = B
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aD = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aE = Fn8587(m, aD)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + z
	q = base.B2i32(base.B2i32(aE != 0) == 0)
	t = A
	goto i
j:
	S = aF
	goto k
l:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(e == T) != 0 {
		goto s
	}
	u = q
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	C = u
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	V = C
x:
	k = V
	D = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	v = D
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	f = k
C:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	w = v
E:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
	x = w
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	X = x
I:
	a0 = m.G1
	if a0 == 0 {
		O = d
		goto b
	}
	Y = f
	Z = X
	goto m
s:
	m.StepsLeft = b - 1
	aH = Fn299(m, d, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = c
		h = q
		i = p
		j = 0
		goto a
	}
	u = aH
	goto t
u:
	m.StepsLeft = b - 1
	aK = Fn3262(m, u, d, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		g = c
		h = u
		i = p
		j = U
		goto a
	}
	C = aK
	goto v
w:
	if C < 0 {
		O = d
		goto b
	}
	V = d
	goto x
z:
	m.StepsLeft = b - 1
	aO = Fn8776(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		g = c
		h = k
		i = D
		j = 2
		goto a
	}
	v = aO
	goto A
B:
	m.StepsLeft = b - 1
	aR = Fn285(m, k, -1)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = c
		h = k
		i = v
		j = 3
		goto a
	}
	f = aR
	goto C
D:
	m.StepsLeft = b - 1
	aU = Fn299(m, f, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = c
		h = f
		i = v
		j = 4
		goto a
	}
	w = aU
	goto E
F:
	m.StepsLeft = b - 1
	aX = Fn3262(m, w, f, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = c
		h = f
		i = w
		j = 5
		goto a
	}
	x = aX
	goto G
H:
	W = base.B2i32(0 <= x)
	if 0 <= x {
		k = f
		D = W
		goto y
	}
	X = W
	goto I
n:
	a2 = m.G0
	E = a2 - 16
	m.G0 = E
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn8604(m, a3)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto J
	}
	ac = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a6 = Fn7944(m, ac)
	a = m.M
	b = m.StepsLeft
	F = a6
	G = t + 12
	goto o
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	ac = a5
	goto K
p:
	H = 0
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	y = d
	I = F
	J = 1
	K = G
	L = H
	ad = H
M:
	bj = m.G1
	if bj == 2 {
		goto N
	}
	ae = H
O:
	bq = m.G1
	if bq == 0 {
		goto P
	}
	N = ad
Q:
	bs = m.G1
	af = 0
	if base.B2i32(bs == af)|base.B2i32(ae == af) != 0 {
		goto R
	}
	ag = y
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		g = F
		h = G
		i = Z
		j = 6
		goto a
	}
	ai = ah
	goto q
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = bd
	I = be
	J = bf
	K = bg
	L = bh
	ad = bi
	goto M
U:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = N
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	ah = 0
	goto c
N:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ae = bp
	goto O
P:
	m.StepsLeft = b - 1
	br = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	N = br
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn3842(m, y, I, J, K, L, N)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto U
	}
	ag = bt
	goto S
T:
	ah = ag
	goto c
r:
	m.G0 = t + 16
	m.StepsLeft = b
	return O
}
func Fn360(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, a5, b, ac, ad int32
	var ae, J, p, a6, a7, a8, a9, ba, bb, bc, q, bd, be, af, ag, w int32
	var h, x, bf, ah, bg, ai, y, bh, bi, bj, bk, bl, z, bm, bn, bo int32
	var c, aj, ak, bp, bq, br, bs, bt, bu, bv, al, bw, bx, am, an, A int32
	var ao, g, by, bz, bA, K, ap, aq, r, ar, as, L, at, au, bB, av int32
	var aw, N, bC, ax, bD, bE, ay, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, B, bR, bS, bT, bU, bV, bW, az, s, bX, bY, t, u int32
	var bZ, aA, b0, aB, l, n, e, b1, aC, b2, b3, aD, aE, b4, f, aF int32
	var b5, aG, aH, aI, aJ, b6, b7, O, P, b8, aK, aL, aM, aN, b9, ca int32
	var Q, aO, aP, aQ, aR, aS, cb, cc, aT, R, S, T, cd, ce, U, V int32
	var W, cf, cg, X, Y, ch, ci, cj, ck, C, D, E, F, G, H, cl int32
	var cm, cn, co, cp, cq, j, cr, cs, ct int32
	var cu, o, cv, Z, cw, aU, cx, v, aa, ab, I float64
	k = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	b = l0
	ac = k
	ad = k
	ae = k
	J = k
	p = k
	o = float64(0)
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	q = k
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	w = ac
	h = ad
	x = ae
j:
	bf = m.G1
	if x != 0 {
		goto k
	}
	ah = 1
l:
	if ah != 0 {
		goto m
	}
	s = w
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	t = x
	u = J
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	l = s
	n = u
	e = p
r:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	v = o
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	R = l
	S = n
	T = e
	aa = v
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
x:
	U = R
	V = S
	W = T
	ab = aa
b:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	X = b
	Y = U
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(q == 3) != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cu = *(*float64)(unsafe.Add(a, uint32(i)+24))
	b = a0
	ac = a1
	ad = a2
	ae = a3
	J = a4
	p = a5
	o = cu
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = H
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = G
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = I
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 32
	m.StepsLeft = d
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	q = bc
	goto h
i:
	be = m.G0
	af = be - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	w = ag
	h = af
	x = base.B2i32(ag&128 == 0)
	goto j
k:
	ah = bf
	goto l
m:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(q == ai) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV != 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	az = bW
G:
	s = az
	goto n
D:
	y = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	c = b
	aj = y
	ak = y
	Z = float64(0)
I:
	bp = m.G1
	if bp == 2 {
		goto J
	}
	al = y
K:
	bw = m.G1
	if bw == 0 {
		goto L
	}
	A = aj
	ao = y
	g = ak
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	N = A
O:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(al == ax) != 0 {
		goto P
	}
	aU = Z
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
c:
	bK = m.G1
	if bK == 0 {
		goto S
	}
d:
	bU = m.G1
	if bU == 1 {
		C = b
		D = w
		E = x
		F = J
		G = p
		I = o
		H = 0
		goto a
	}
	goto E
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(z)+12))
	c = bm
	aj = bn
	ak = bo
	Z = cv
	goto I
T:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = Z
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto d
J:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	al = bv
	goto K
L:
	bx = m.G0
	am = bx - 16
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	A = an
	ao = an & 4
	g = am
	goto M
N:
	if ao != 0 {
		goto c
	}
	if A&2 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A | 2
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 63
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = K&ap - aq + int32(uint32(K)>>12)&31*3600 + int32(uint32(K)>>6)&ap*60
	ar = 86400
	if 86399 < uint32(r) {
		goto V
	}
	as = r
W:
	if r < 0 {
		goto X
	}
	L = as
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	at = L
	au = aq
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = at + au
	if av < 0 {
		goto aa
	}
	aw = base.B2i32(86399 < uint32(av))
ab:
	N = bB + aw
	goto O
U:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = bA
	au = bz
	goto Z
V:
	as = r - ar
	goto W
X:
	L = r + ar
	goto Y
aa:
	aw = -1
	goto ab
P:
	m.StepsLeft = d - 1
	cw = Fn366(m, c)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto T
	}
	aU = cw
	goto Q
R:
	ay = 4
	m.StepsLeft = d - 1
	Fn367(m, N, aU, g+12, g+8, g+ay)
	a = m.M
	d = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG | ay
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH&131071 | bI<<22 | bJ<<17
	goto c
S:
	m.G0 = g + 16
	goto d
F:
	az = w
	goto G
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = bY
	u = s & 128
	goto p
q:
	if u != 0 {
		R = s
		S = u
		T = p
		aa = o
		goto v
	}
	aA = s & 1
	if aA != 0 {
		U = aA
		V = u
		W = p
		ab = o
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = int32(uint32(aB)>>17) & 31
	n = b0
	e = int32(uint32(aB)>>22) & 15
	goto r
s:
	m.StepsLeft = d - 1
	cx = Fn366(m, b)
	a = m.M
	d = m.StepsLeft
	aC = 1
	b2 = m.G1
	if b2 == aC {
		C = b
		D = l
		E = t
		F = n
		G = e
		I = o
		H = aC
		goto a
	}
	v = cx
	goto t
u:
	aD = h + 12
	aE = h + 8
	b4 = base.B2i32(e < 3)
	f = n - b4
	if base.F64_eq(v, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ac
	}
	if e < 3 {
		goto ad
	}
	P = e
ae:
	b8 = base.I32_div_s(P*979-2919, int32(32))
	aK = f * 1461
	aL = 2
	if f < 0 {
		goto af
	}
	aM = int32(uint32(aK) >> (uint(aL) % 32))
ag:
	if f < 0 {
		goto ah
	}
	ca = base.I32_div_u_s(f, int32(100))
	Q = ca
ai:
	aO = l + b8 + aM - Q + Q>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(aO), v) != 0 {
		goto aj
	}
	aR = aO
	aS = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aS
	*(*int32)(unsafe.Add(a, uint32(aD))) = aR
al:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = cc | 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	U = aT
	V = n
	W = e
	ab = v
	goto b
ac:
	if e < 3 {
		goto am
	}
	aF = e
an:
	b5 = base.I32_div_s(aF*979-2919, int32(32))
	aG = f * 1461
	aH = 2
	if f < 0 {
		goto ao
	}
	aI = int32(uint32(aG) >> (uint(aH) % 32))
ap:
	if f < 0 {
		goto aq
	}
	b7 = base.I32_div_u_s(f, int32(100))
	O = b7
ar:
	*(*int32)(unsafe.Add(a, uint32(aD))) = l + b5 + aI - O + O>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	goto al
am:
	aF = e + 12
	goto an
ao:
	aI = aG >> (uint(aH) % 32)
	goto ap
aq:
	aJ = -1
	b6 = base.I32_div_u_s(f^aJ, int32(100))
	O = b6 ^ aJ
	goto ar
ad:
	P = e + 12
	goto ae
af:
	aM = aK >> (uint(aL) % 32)
	goto ag
ah:
	aN = -1
	b9 = base.I32_div_u_s(f^aN, int32(100))
	Q = b9 ^ aN
	goto ai
aj:
	aP = 0
	if e < 3 {
		goto as
	}
	aQ = aP
at:
	aR = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(n+aQ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(P+1), float64(30.6001)))), base.F64_convert_i32_s(l)), float64(-1524)))
	aS = aP
	goto ak
as:
	aQ = -1
	goto at
w:
	m.StepsLeft = d - 1
	Fn371(m, b)
	a = m.M
	d = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		C = b
		D = R
		E = t
		F = S
		G = T
		I = aa
		H = 2
		goto a
	}
	goto x
y:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = cg
	Y = h + 4
	goto z
A:
	m.StepsLeft = d - 1
	Fn363(m, t, X, Y)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = X
		D = Y
		E = t
		F = V
		G = W
		I = ab
		H = 3
		goto a
	}
	goto B
C:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.G0 = h + 16
	m.StepsLeft = d
	return ck
}
func Fn371(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, ak, al, am, an, ao, g, ap, aq, ar, as, at, b, v, w, x int32
	var y, au, av, aw, ax, ay, az, aA, z, aB, aC, A, aD, B, h, aE int32
	var aF, C, j, l, c, aG, D, aH, aI, E, F, aJ, d, G, aK, H int32
	var I, J, K, aL, aM, o, p, aN, L, N, O, P, aO, aP, q, Q int32
	var R, S, T, U, V, r, aQ, W, aR, k, X, Y, s, Z, aa, ab int32
	var ac, ad, ae, n, af, ag, aS, ah, ai, aj, aT, aU, aV, aW, aX, aY int32
	var aZ, i, a0, a1, a2 int32
	var a3, t, a4, u float64
	f = 0
	ak = m.G1
	if ak == 2 {
		goto b
	}
	b = l0
	v = f
	w = f
	x = f
	y = f
	t = float64(0)
c:
	au = m.G1
	if au == 2 {
		goto d
	}
	z = f
e:
	aB = m.G1
	if aB == 0 {
		goto f
	}
	B = f
	h = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = w
	l = x
	c = y
i:
	aG = m.G1
	D = 0
	if base.B2i32(aG == D)|base.B2i32(z == D) != 0 {
		goto j
	}
	u = t
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
a:
	aT = m.G1
	if aT == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
b:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*float64)(unsafe.Add(a, uint32(g)+20))
	b = ap
	v = aq
	w = ar
	x = as
	y = at
	t = a3
	goto c
o:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(i)+20)) = t
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 28
	m.StepsLeft = e
	return
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	z = aA
	goto e
f:
	aC = m.G0
	A = aC - 16
	m.G0 = A
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = aD & 1
	h = A
	goto g
h:
	if B != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = int32(uint32(C)>>17) & 31
	l = aF
	c = int32(uint32(C)>>22) & 15
	goto i
j:
	m.StepsLeft = e - 1
	a4 = Fn366(m, b)
	a = m.M
	e = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto o
	}
	u = a4
	goto k
l:
	E = h + 12
	F = h + 8
	aJ = base.B2i32(c < 3)
	d = l - aJ
	if base.F64_eq(u, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto p
	}
	if c < 3 {
		goto q
	}
	p = c
r:
	aN = base.I32_div_s(p*979-2919, int32(32))
	L = d * 1461
	N = 2
	if d < 0 {
		goto s
	}
	O = int32(uint32(L) >> (uint(N) % 32))
t:
	if d < 0 {
		goto u
	}
	aP = base.I32_div_u_s(d, int32(100))
	q = aP
v:
	Q = j + aN + O - q + q>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(Q), u) != 0 {
		goto w
	}
	T = Q
	U = 1
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	*(*int32)(unsafe.Add(a, uint32(E))) = T
y:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&8 != 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = W + aR
	X = 86400
	if 86399 < uint32(k) {
		goto A
	}
	Y = k
B:
	if k < 0 {
		goto C
	}
	s = Y
D:
	Z = 3600
	aa = base.I32_div_s(s, Z)
	ab = s - aa*Z
	ac = 60
	ad = base.I32_div_s(base.I32_extend16_s(ab), ac)
	ae = V&66977792 | aa<<12 | base.I32_extend16_s(ab-ad*ac) | base.I32_extend16_s(ad)<<6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	n = ae
	af = r | 8
	ag = W
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = af | 1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = 63
	ai = n&ah - ag + int32(uint32(n)>>12)&31*3600 + int32(uint32(n)>>6)&ah*60
	if ai < 0 {
		goto F
	}
	aj = base.B2i32(86399 < uint32(ai))
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + aj
	goto a
p:
	if c < 3 {
		goto H
	}
	G = c
I:
	aK = base.I32_div_s(G*979-2919, int32(32))
	H = d * 1461
	I = 2
	if d < 0 {
		goto J
	}
	J = int32(uint32(H) >> (uint(I) % 32))
K:
	if d < 0 {
		goto L
	}
	aM = base.I32_div_u_s(d, int32(100))
	o = aM
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = j + aK + J - o + o>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto y
H:
	G = c + 12
	goto I
J:
	J = H >> (uint(I) % 32)
	goto K
L:
	K = -1
	aL = base.I32_div_u_s(d^K, int32(100))
	o = aL ^ K
	goto M
q:
	p = c + 12
	goto r
s:
	O = L >> (uint(N) % 32)
	goto t
u:
	P = -1
	aO = base.I32_div_u_s(d^P, int32(100))
	q = aO ^ P
	goto v
w:
	R = 0
	if c < 3 {
		goto N
	}
	S = R
O:
	T = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l+S+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(p+1), float64(30.6001)))), base.F64_convert_i32_s(j)), float64(-1524)))
	U = R
	goto x
N:
	S = -1
	goto O
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = V
	af = r
	ag = aQ
	goto E
A:
	Y = k - X
	goto B
C:
	s = k + X
	goto D
F:
	aj = -1
	goto G
m:
	m.G0 = h + 16
	goto n
}
func Fn502(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, n, aE, aF, aG, aH, o, U, V, p, aI int32
	var aJ, aK, aL, aM, aN, aO, f, aP, aQ, J, q, c, aR, W, X, Y int32
	var aS, aT, g, aU, Z, h, aa, ab, aV, r, s, i, t, K, aW, u int32
	var aX, aY, aZ, a0, a1, v, a2, a3, a4, a5, w, L, ac, ad, a6, a7 int32
	var a8, a9, ba, bb, bc, ae, bd, be, bf, N, O, bg, af, bh, bi, ag int32
	var bj, bk, bl, bm, bn, bo, bp, x, bq, br, bs, ah, ai, bt, j, bu int32
	var aj, bv, bw, ak, bx, by, y, z, bz, al, bA, bB, A, am, bC, bD int32
	var d, bE, B, bF, C, bG, an, D, bH, P, e, ao, ap, aq, ar, Q int32
	var as, at, au, R, av, aw, bI, k, ax, S, T, ay, bJ, bK, bL, bM int32
	var bN, E, F, G, H, bO, bP, bQ, bR, bS, bT, I, bU, bV, bW int32
	_ = bK
	l = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	o = l0
	U = l
	V = l
	p = l
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	f = l
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	q = U
	c = V
k:
	aR = m.G1
	W = 0
	if base.B2i32(aR == W)|base.B2i32(f == W) != 0 {
		goto l
	}
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	i = o
	t = q
	K = p
o:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	j = t
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	y = j
	z = K
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	S = i
	T = y
	ay = z
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = aE
	U = aH
	V = aF
	p = aG
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	f = aO
	goto i
j:
	aQ = m.G0
	J = aQ - 32
	m.G0 = J
	q = J + 24
	c = J
	goto k
l:
	X = 0
	Y = 1
	m.StepsLeft = b - 1
	Fn520(m, q, o, X, Y)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == Y {
		E = o
		F = q
		G = p
		H = X
		goto a
	}
	goto m
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	if g == 0 {
		goto A
	}
	Z = 32
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	switch h {
	case 0, 3:
		r = Z
		s = h
		goto d
	case 1, 2:
		ab = h
		goto B
	default:
	}
	aa = base.B2i32(h == 65533)
	if h == 65533 {
		r = Z
		s = aa
		goto d
	}
	ab = aa
B:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = aV*9 + 25
	s = ab
d:
	i = g
	t = r
	K = s
	goto o
A:
	r = 24
	s = p
	goto d
p:
	u = 0
	aX = m.G1
	if aX == 2 {
		goto C
	}
	w = u
	L = t
	ac = u
	ad = u
D:
	a6 = m.G1
	if a6 == 2 {
		goto E
	}
	ae = u
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	N = ac
	O = ad
H:
	bg = m.G1
	af = 0
	if base.B2i32(bg == af)|base.B2i32(ae == af) != 0 {
		goto I
	}
	ag = w
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = 1
	bt = m.G1
	if bt == ai {
		E = i
		F = t
		G = K
		H = ai
		goto a
	}
	j = ah
	goto q
C:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = a2
	L = a3
	ac = a5
	ad = a4
	goto D
L:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = N
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	ah = 0
	goto e
E:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ae = bc
	goto F
G:
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	N = bf
	O = be
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn7526(m, N, w, L, O)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto L
	}
	ag = bh
	goto J
K:
	ah = ag
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	aj = j + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bv&32 != 0 {
		goto M
	}
	ak = aj
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	y = ak
	z = by
	goto s
M:
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bw
	goto N
t:
	al = 0
	m.StepsLeft = b - 1
	Fn526(m, i, y, z, al, al)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		E = i
		F = y
		G = z
		H = 2
		goto a
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = A + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if bC&32 != 0 {
		goto O
	}
	d = am
P:
	if d&3 == 0 {
		e = d
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bE == 0 {
		goto Q
	}
	B = d + 1
	if B&3 == 0 {
		e = B
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bF == 0 {
		k = B
		goto c
	}
	C = d + 2
	if C&3 == 0 {
		e = C
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bG == 0 {
		k = C
		goto c
	}
	an = 3
	D = d + an
	if D&an == 0 {
		e = D
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bH == 0 {
		k = D
		goto c
	}
	P = d + 4
	if P&3 != 0 {
		k = P
		goto c
	}
	e = P
b:
	ao = e - 5
	ap = e - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 4
	ar = ao + aq
	Q = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = Q
		goto R
	}
	au = ar
	R = Q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	aw = au + av
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bI != 0 {
		au = aw
		R = R + av
		goto S
	}
	k = aw
c:
	ax = k - d
T:
	S = ax
	T = A
	ay = A
	goto w
O:
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	d = bD
	goto P
Q:
	ax = 0
	goto T
x:
	m.StepsLeft = b - 1
	bK = Fn7527(m, T, S)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		E = S
		F = T
		G = ay
		H = 3
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 32
	m.StepsLeft = b
	return bN
}
func Fn515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, by, bz, bA, bB, bC, G, bD, bE, bF, bG, ai, i, aH, H, bH int32
	var bI, bJ, bK, bL, bM, bN, l, bO, bP, I, J, c, bQ, aI, aj, bR int32
	var bS, bT, bU, bV, aJ, bW, bX, K, aK, bY, bZ, b0, b1, b2, b3, b4 int32
	var aL, b5, aM, j, aN, b6, b7, b8, aO, b9, ca, ak, cb, aP, cc, cd int32
	var ce, cf, cg, ch, ci, aQ, cj, ck, cl, aR, cm, aS, cn, co, L, cp int32
	var al, cq, cr, cs, ct, cu, am, cv, cw, cx, N, aT, an, cy, cz, cA int32
	var cB, cC, cD, cE, O, cF, cG, aU, p, cH, aV, cI, cJ, q, cK, P int32
	var cL, Q, cM, cN, cO, R, cP, aW, cQ, cR, S, cS, cT, cU, ao, cV int32
	var cW, cX, ap, aq, ar, cY, cZ, c0, c1, c2, c3, as, c4, c5, c6, aX int32
	var c7, c8, at, aY, c9, da, f, aZ, g, db, a0, r, a1, a2, s, dc int32
	var a3, t, a4, a5, u, dd, au, v, a6, a7, w, de, a8, a9, d, e int32
	var h, df, T, av, dg, ba, bb, bc, bd, aw, ax, U, n, o, V, be int32
	var dh, bf, bg, bh, x, W, di, X, dj, dk, dl, dm, dn, ay, do, dp int32
	var dq, y, bi, bj, dr, ds, dt, du, dv, dw, dx, z, dy, dz, bk, bl int32
	var k, bm, A, dA, dB, dC, bn, dD, dE, az, dF, Y, dG, B, dH, dI int32
	var bo, dJ, Z, dK, bp, dL, aa, dM, dN, dO, aA, dP, aB, dQ, dR, dS int32
	var ab, ac, ad, dT, dU, dV, dW, dX, dY, aC, dZ, d0, d1, bq, d2, ae int32
	var d3, af, d4, br, d5, d6, bs, bt, aD, aE, aF, d7, bu, aG, d8, d9 int32
	var ea, bv, bw, eb, bx, ec, C, D, E, F, ed, ee, ef, eg, eh, ei int32
	var ag, ej, ek, el int32
	var em int64
	ah = 0
	by = m.G1
	if by == 2 {
		goto o
	}
	ai = l0
	i = l1
	aH = ah
	H = ah
p:
	bH = m.G1
	if bH == 2 {
		goto q
	}
	l = ah
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	J = ai
	c = aH
t:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(l == aI) != 0 {
		goto u
	}
	aS = J
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	L = aS
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	c8 = m.G1
	if c8 == 0 {
		goto A
	}
	x = L
	W = H
B:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	ae = W
D:
	d3 = m.G1
	if d3 != 0 {
		goto E
	}
	af = base.B2i32(i != 0)
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	d6 = m.G1
	if d6 == 0 {
		goto I
	}
	aD = x
	aE = af
	aF = ae
J:
	d7 = m.G1
	if d7 == 0 {
		goto K
	}
	aG = aD
L:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	bv = aG
N:
	bw = bv
O:
	eb = m.G1
	if eb == 0 {
		goto P
	}
Q:
	bx = bw
R:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = bD
	i = bG
	aH = bE
	H = bF
	goto p
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = F
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	m.StepsLeft = b
	return 0
q:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	l = bN
	goto r
s:
	bP = m.G0
	I = bP - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	J = I + 12
	c = I
	goto t
u:
	aj = 0
	bR = m.G1
	if bR == 2 {
		goto T
	}
	K = J
	aK = aj
U:
	bY = m.G1
	if bY == 2 {
		goto V
	}
	aL = aj
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	j = aK
	aN = aj
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
aa:
	b8 = m.G1
	aO = 0
	if base.B2i32(b8 == aO)|base.B2i32(aL == aO) != 0 {
		goto ab
	}
	ak = j
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
ae:
	aP = ak
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		C = J
		D = i
		E = H
		F = 0
		goto b
	}
	aS = aR
	goto v
T:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	K = bW
	aK = bX
	goto U
ah:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = j
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aR = 0
	goto f
V:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aL = b4
	goto W
X:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aM
	aN = base.B2i32(aM == 0)
	goto Y
Z:
	if aN != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7&31 == 5 {
		aP = j
		goto af
	}
g:
	goto aa
ab:
	m.StepsLeft = b - 1
	b9 = Fn6093(m, j, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ah
	}
	ak = b9
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	goto ae
ag:
	aR = aP
	goto f
w:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = co
	goto x
y:
	al = 0
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	N = L
	aT = al
	an = al
aj:
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	O = al
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	p = aT
an:
	cH = m.G1
	aV = 0
	if base.B2i32(cH == aV)|base.B2i32(O == aV) != 0 {
		goto ao
	}
	q = N
ap:
	cK = m.G1
	if cK != 0 {
		goto aq
	}
	P = base.B2i32(q == -1)
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	R = q
at:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(O == 1) != 0 {
		goto au
	}
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
	S = R
h:
	cS = m.G1
	if cS == 0 {
		goto ax
	}
	ao = S
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(O == 2) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
i:
	aX = 1
	c7 = m.G1
	if c7 == aX {
		C = L
		D = i
		E = H
		F = aX
		goto b
	}
	goto z
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	N = cv
	aT = cx
	an = cw
	goto aj
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto i
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	O = cE
	goto al
am:
	cG = m.G0
	aU = cG - 16
	m.G0 = aU
	p = aU
	goto an
ao:
	m.StepsLeft = b - 1
	cI = Fn3567(m, N)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ap = N
		aq = an
		ar = 0
		goto e
	}
	q = cI
	goto ap
aq:
	P = an
	goto ar
as:
	if P != 0 {
		cO = *(*int32)(unsafe.Add(a, _consts[3]))
		R = cO
		goto at
	}
	if 3 <= uint32(q) {
		goto aC
	}
aD:
	m.G0 = p + 16
	goto i
aC:
	m.StepsLeft = b - 1
	Q = Fn3574(m, q)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if cM != 1 {
		S = Q
		goto h
	}
	m.StepsLeft = b - 1
	cN = Fn3564(m, Q)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		S = Q
		goto h
	}
	goto aD
au:
	m.StepsLeft = b - 1
	Fn3992(m, R, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cQ = m.G1
	if cQ == aW {
		ap = R
		aq = P
		ar = aW
		goto e
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	cU = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = cU
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3992(m, ao, 16816847, p)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ap = ao
		aq = P
		ar = 2
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if i == 0 {
		goto aE
	}
aF:
	x = c + 24
	W = c + 12
	goto B
aE:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = at + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if c9&32 != 0 {
		goto aG
	}
	f = aY
aH:
	aZ = 0
	g = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if f&3 == aZ {
		goto j
	}
	if g == 0 {
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if db == 0 {
		goto aI
	}
	a0 = 1
	r = g - a0
	a1 = 0
	a2 = base.B2i32(r != a1)
	s = f + a0
	if s&3 == a1 {
		d = s
		e = r
		h = a2
		goto a
	}
	if r == 0 {
		d = s
		e = r
		h = a2
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dc == 0 {
		n = s
		o = r
		goto c
	}
	a3 = 2
	t = g - a3
	a4 = 0
	a5 = base.B2i32(t != a4)
	u = f + a3
	if u&3 == a4 {
		d = u
		e = t
		h = a5
		goto a
	}
	if t == 0 {
		d = u
		e = t
		h = a5
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dd == 0 {
		n = u
		o = t
		goto c
	}
	au = 3
	v = g - au
	a6 = 0
	a7 = base.B2i32(v != a6)
	w = f + au
	if w&au == a6 {
		d = w
		e = v
		h = a7
		goto a
	}
	if v == 0 {
		d = w
		e = v
		h = a7
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if de == 0 {
		n = w
		o = v
		goto c
	}
	a8 = 4
	a9 = g - a8
	d = f + a8
	e = a9
	h = base.B2i32(a9 != 0)
a:
	if h == 0 {
		goto k
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if df == 0 {
		ax = d
		U = e
		goto l
	}
	if uint32(e) < 4 {
		ax = d
		U = e
		goto l
	}
	T = d
	av = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	ba = dg ^ 0
	bb = -2139062144
	if (16843008-ba|ba)&bb != bb {
		n = T
		o = av
		goto c
	}
	bc = 4
	bd = T + bc
	aw = av - bc
	if 3 < uint32(aw) {
		T = bd
		av = aw
		goto aJ
	}
	ax = bd
	U = aw
l:
	if U == 0 {
		goto k
	}
	n = ax
	o = U
c:
	V = n
	be = o
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 0 == dh {
		goto aL
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		V = V + bf
		be = bg
		goto aK
	}
k:
	bh = 0
aM:
	if bh != 0 {
		bx = 2
		goto R
	}
	goto aF
aG:
	da = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = da
	goto aH
j:
	d = f
	e = g
	h = base.B2i32(g != aZ)
	goto a
aI:
	n = f
	o = g
	goto c
aL:
	bh = V
	goto aM
C:
	X = 0
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	y = W
	bi = X
	bj = X
aO:
	dr = m.G1
	if dr == 2 {
		goto aP
	}
	z = X
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	k = bi
	bm = X
	A = bj
aS:
	dA = m.G1
	if dA == 0 {
		goto aT
	}
aU:
	dC = m.G1
	bn = 0
	if base.B2i32(dC == bn)|base.B2i32(z == bn) != 0 {
		goto aV
	}
	az = k
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
aY:
	Y = az
aZ:
	dG = m.G1
	if dG != 0 {
		goto a0
	}
	B = A + 12
a1:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(z == 1) != 0 {
		goto a2
	}
	Z = Y
a3:
	dK = m.G1
	if dK == 0 {
		goto a4
	}
	aa = Z
a5:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(z == 2) != 0 {
		goto a6
	}
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
	aA = aa
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	aB = aA
bb:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(z == 3) != 0 {
		goto bc
	}
bd:
	dS = m.G1
	if dS == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d2 = m.G1
	if d2 == 1 {
		C = x
		D = i
		E = W
		F = 2
		goto b
	}
	ae = bq
	goto D
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	y = do
	bi = dp
	bj = dq
	goto aO
d:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = ad
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ab
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = A
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bq = 0
	goto m
aP:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	z = dx
	goto aQ
aR:
	dz = m.G0
	bk = dz - 16
	m.G0 = bk
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	k = bl
	bm = base.B2i32(bl == 0)
	A = bk
	goto aS
aT:
	if bm != 0 {
		goto n
	}
	if k&3 != 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if dB&31 == 5 {
		Y = k
		goto aZ
	}
n:
	goto aU
aV:
	m.StepsLeft = b - 1
	dD = Fn6093(m, k, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ab = y
		ac = k
		ad = 0
		goto d
	}
	az = dD
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	goto aY
a0:
	B = y
	goto a1
a2:
	m.StepsLeft = b - 1
	dI = Fn7613(m, Y, B)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dJ = m.G1
	if dJ == bo {
		ab = B
		ac = Y
		ad = bo
		goto d
	}
	Z = dI
	goto a3
a4:
	if Z != 0 {
		aA = Z
		goto a9
	}
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dL != 0 {
		aB = bp
		goto bb
	}
	aa = bp
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3992(m, aa, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ab = B
		ac = aa
		ad = 2
		goto d
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.G0 = A + 16
	bq = aA
	goto m
bc:
	m.StepsLeft = b - 1
	Fn3992(m, aB, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ab = B
		ac = aB
		ad = 3
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	af = i
	goto F
G:
	br = 1
	m.StepsLeft = b - 1
	Fn516(m, x, ae, br, af)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == br {
		C = x
		D = af
		E = ae
		F = 3
		goto b
	}
	goto H
I:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = 2
	aD = bt
	aE = bs
	aF = base.B2i32(bs == bt)
	goto J
K:
	if aF != 0 {
		bw = aD
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	em = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = em
	aG = bu
	goto L
M:
	m.StepsLeft = b - 1
	d9 = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		C = aG
		D = aE
		E = aF
		F = 4
		goto b
	}
	bv = d9
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	goto Q
S:
	m.G0 = c + 32
	m.StepsLeft = b
	return bx
}
func Fn601(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, V, W, X, Y, Z, p, aa, ab, ac, ad, c, N, q, r, ae int32
	var af, ag, ah, ai, aj, ak, e, al, am, s, an, O, ao, t, ap, P int32
	var Q, C, aq, ar, D, as, at, au, u, v, f, av, aw, R, ax, w int32
	var ay, az, g, E, aA, F, aB, aC, G, aD, d, x, S, H, aE, aF int32
	var y, aG, aH, aI, I, aJ, J, aK, aL, z, K, L, aM, aN, aO, T int32
	var aP, A, aQ, U, h, aR, i, j, k, l, n, aS, aT, aU, aV, aW int32
	var aX, B, aY, aZ, a0 int32
	o = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	N = o
	q = o
	r = o
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	e = o
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	s = N
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	t = s
k:
	ap = m.G1
	P = 0
	if base.B2i32(ap == P)|base.B2i32(e == P) != 0 {
		goto l
	}
	D = q
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	u = t
	v = D
	f = r
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	w = v
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	g = u
	E = w
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	G = c
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	d = G
	x = g
	S = E
	H = f
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	y = S
y:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	I = x
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	z = I
	K = y
	L = H
C:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	T = d
E:
	aP = m.G1
	if T|aP == 0 {
		h = z
		goto b
	}
	A = z
c:
	aQ = m.G1
	if aQ != 0 {
		goto F
	}
	U = 1
G:
	h = U
b:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = aa
	N = ab
	q = ad
	r = ac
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
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto g
h:
	am = *(*int32)(unsafe.Add(a, uint32(c)+196))
	s = am
	goto i
j:
	if s != 0 {
		d = c
		x = s
		S = q
		H = r
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ao = base.B2i32(O == 0)
	if O == 0 {
		A = ao
		goto c
	}
	t = 0
	goto k
l:
	Q = 1
	C = 0
	m.StepsLeft = b - 1
	aq = Fn592(m, c, 16941833, Q, C, C)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == Q {
		i = c
		j = t
		k = q
		l = r
		n = C
		goto a
	}
	D = aq
	goto m
n:
	if D == 0 {
		h = t
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+208))
	au = *(*int32)(unsafe.Add(a, uint32(c)+204))
	u = 0
	v = au
	f = at
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn599(m, c, v, f, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	ax = m.G1
	if ax == R {
		i = c
		j = u
		k = v
		l = f
		n = R
		goto a
	}
	w = aw
	goto q
r:
	az = base.B2i32(w == 0)
	if w == 0 {
		h = u
		goto b
	}
	g = 0
	E = az
	goto s
t:
	F = 0
	m.StepsLeft = b - 1
	aB = Fn592(m, c, 16940973, F, F, F)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = c
		j = g
		k = E
		l = f
		n = 2
		goto a
	}
	G = aB
	goto u
v:
	if G != 0 {
		A = g
		goto c
	}
	h = g
	goto b
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+200))
	y = aF
	goto y
z:
	m.StepsLeft = b - 1
	aH = Fn598(m, d, x, y)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = d
		j = x
		k = y
		l = H
		n = 3
		goto a
	}
	I = aH
	goto A
B:
	if I == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+204))
	aK = base.B2i32(J == 0)
	if J == 0 {
		A = aK
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+208))
	z = 0
	K = J
	L = aL
	goto C
I:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	aN = Fn599(m, d, K, L, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = d
		j = z
		k = K
		l = L
		n = 4
		goto a
	}
	T = aN
	goto E
F:
	U = A
	goto G
H:
	m.StepsLeft = b
	return h
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, K, L, x, y, N, O, h, j, z, P, k, A, B int64
	var Q, R, S, T, U, f, V, W, X, Y, Z, e, p, q, l, r int32
	var aa, ab, ac, ad, ae, af, ag, s, ah, i, ai, C, aj, n, o, ak int32
	var D, al, am, b, an, t, ao, ap, u, v, aq, ar, E, as, c, at int32
	var F, au, G, H, I, J, av, aw, ax, ay, az, aA, g, aB, aC, aD int32
	w = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	e = l0
	p = l1
	q = l2
	l = l3
	r = l5
	x = w
	y = w
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	s = 0
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	n = q
	o = r
	h = x
	j = y
h:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(s == D) != 0 {
		goto i
	}
	b = n
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	u = l
	v = o
	k = h
l:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto m
	}
	c = v
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 36
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	K = *(*int64)(unsafe.Add(a, uint32(f)+20))
	L = *(*int64)(unsafe.Add(a, uint32(f)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = V
	p = Z
	q = W
	l = X
	r = Y
	x = K
	y = L
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = j
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 36
	m.StepsLeft = d
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto f
g:
	N = *(*int64)(unsafe.Add(a, uint32(r)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	i = q
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if i == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai&32512 != 4608 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if C != 0 {
		i = C
		goto p
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+204))
	n = aj
	o = i
	h = O
	j = N
	goto h
i:
	m.StepsLeft = d - 1
	al = Fn5867(m, n, 20, 40)
	a = m.M
	d = m.StepsLeft
	am = m.G1
	if am == 1 {
		G = n
		H = l
		I = o
		B = h
		J = 0
		goto a
	}
	b = al
	goto j
k:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao&32767 | base.I32_wrap_i64(h)<<15
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = t + 1
	P = *(*int64)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+204))
	u = ap
	v = t
	k = P
	goto l
m:
	m.StepsLeft = d - 1
	ar = Fn5867(m, u, 19, 36)
	a = m.M
	d = m.StepsLeft
	E = 1
	as = m.G1
	if as == E {
		G = b
		H = u
		I = v
		B = k
		J = E
		goto a
	}
	c = ar
	goto n
o:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = A
	*(*int64)(unsafe.Add(a, uint32(c+12))) = A
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4864
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	F = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au&32767 | base.I32_wrap_i64(k)<<15
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = F + 1
	m.StepsLeft = d
	return c
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, K, L, N, O, P, h, Q, R, S, T, U, f, g, e, j int32
	var t, V, W, X, Y, Z, aa, ab, r, ac, u, v, ad, w, x, y int32
	var c, ae, k, af, z, s, ag, ah, ai, A, aj, ak, l, n, al, B int32
	var am, an, b, ao, C, D, ap, aq, ar, o, p, as, at, E, au, F int32
	var av, G, H, I, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	var J, aF, aG, aH int64
	q = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	f = l0
	g = l1
	e = l2
	j = l3
	t = q
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	r = q
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	y = q
	c = t
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	l = g
	n = j
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(r == B) != 0 {
		goto l
	}
	b = l
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	o = b
	p = n
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	F = f
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f = Q
	g = R
	e = S
	j = T
	t = U
	goto e
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = I
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = d
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = ab
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u&32512 == 19968 {
		goto r
	}
	w = g
	x = u
s:
	y = base.B2i32(x&32512 != 11008)
	c = w
	goto i
r:
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = v
	x = ad
	goto s
j:
	if y != 0 {
		o = g
		p = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k != 0 {
		goto t
	}
	z = c
u:
	s = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if s == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag&32512 != 11520 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ah == 0 {
		o = g
		p = j
		goto a
	}
c:
	if k != 0 {
		goto v
	}
	A = c
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+204))
	l = ak
	n = A
	goto k
t:
	af = *(*int32)(unsafe.Add(a, uint32(k)+28))
	z = af
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+28))
	A = ai
	goto w
l:
	m.StepsLeft = d - 1
	am = Fn5867(m, l, 43, 36)
	a = m.M
	d = m.StepsLeft
	an = m.G1
	if an == 1 {
		G = l
		H = n
		I = 0
		goto b
	}
	b = am
	goto m
n:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = J
	*(*int64)(unsafe.Add(a, uint32(b+12))) = J
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	aF = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aG
	C = *(*int32)(unsafe.Add(a, uint32(f)+208))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = C + D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ap<<15
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = b
	aH = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aH
	m.StepsLeft = d
	return c
o:
	m.StepsLeft = d - 1
	at = Fn835(m, f, o, e, p)
	a = m.M
	d = m.StepsLeft
	E = 1
	au = m.G1
	if au == E {
		G = o
		H = p
		I = E
		goto b
	}
	F = at
	goto p
q:
	m.StepsLeft = d
	return F
}
func Fn1047(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, y, z int32
	var A, V, B, C, D, aZ, a0, a1, a2, a3, a4, a5, k, a6, an, ao int32
	var a7, a8, a9, ba, bb, ap, bc, bd, c, aq, be, bf, bg, bh, bi, bj int32
	var bk, i, bl, l, bm, W, n, bn, ar, X, bo, as, bp, bq, br, at int32
	var bs, g, bt, bu, bv, au, bw, o, bx, by, bz, Y, bA, bB, E, bC int32
	var bD, bE, Z, aa, bF, bG, ab, bH, bI, bJ, p, q, r, bK, bL, bM int32
	var bN, bO, bP, av, bQ, bR, bS, aw, bT, d, bU, bV, s, bW, F, ac int32
	var bX, ad, G, ae, bY, ax, bZ, b0, b1, b2, b3, ay, b4, b5, H, az int32
	var b6, af, b7, b8, b9, ca, cb, cc, cd, ce, aA, cf, cg, ag, ch, aB int32
	var ci, cj, ah, ck, cl, cm, cn, co, cp, aC, cq, cr, cs, aD, aE, ct int32
	var aF, aG, aH, t, aI, cu, ai, u, aj, aJ, ak, cv, cw, al, I, j int32
	var v, J, w, cx, cy, cz, x, cA, cB, cC, aK, cD, aL, am, cE, K int32
	var cF, cG, cH, aM, L, cI, N, O, P, Q, R, S, T, U, cJ, cK int32
	var cL, cM, cN, cO, h, cP, cQ, cR int32
	e = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	y = l0
	z = e
	A = e
	V = e
	B = e
	C = e
	D = e
j:
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	k = e
l:
	a6 = m.G1
	an = 0
	if base.B2i32(a6 == an)|base.B2i32(k == an) != 0 {
		goto m
	}
	d = y
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	s = V
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	ad = z
	G = A
	ae = B
r:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aF = s
t:
	aG = ad
	aH = G
	t = aF
	aI = ae
u:
	cu = m.G1
	if cu == 0 {
		goto v
	}
	I = aG
	j = aH
	v = aI
	J = C
	w = D
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	x = I
y:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	K = x
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	aM = K
C:
	L = aM
c:
	cI = m.G1
	if cI == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = aS
	z = aY
	A = aT
	V = aU
	B = aV
	C = aW
	D = aX
	goto j
b:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = U
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = T
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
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
	k = a5
	goto l
m:
	ao = 0
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	c = y
	aq = ao
F:
	be = m.G1
	if be == 2 {
		goto G
	}
	i = ao
H:
	bl = m.G1
	if bl != 0 {
		goto I
	}
	l = base.B2i32(c == 0)
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	n = l
L:
	bn = m.G1
	if n != 0 {
		goto M
	}
	ar = 1
N:
	X = 0
	bo = m.G1
	if base.B2i32(bo == X)|base.B2i32(i == X) != 0 {
		goto O
	}
	as = X
P:
	if as != 0 {
		goto Q
	}
R:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	g = n
T:
	bt = m.G1
	if bt == 0 {
		goto U
	}
	o = g
d:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	Y = o
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
	E = c
aa:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 3) != 0 {
		goto ab
	}
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	Z = E
	aa = Y
e:
	bF = m.G1
	if bF == 0 {
		goto ae
	}
	ab = Z
af:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
ah:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		N = y
		O = z
		P = A
		Q = V
		R = B
		S = C
		T = D
		U = 0
		goto b
	}
	d = aw
	goto n
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c = bc
	aq = bd
	goto F
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(av))) = p
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = q
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	aw = 0
	goto f
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	i = bk
	goto H
I:
	l = aq
	goto J
K:
	if l != 0 {
		o = l
		goto d
	}
	if c&3 != 0 {
		o = l
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		o = W
		goto d
	}
	n = base.B2i32(W&16415 != 16389)
	goto L
M:
	ar = bn
	goto N
O:
	as = ar
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = c
		q = n
		r = 0
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	br = Fn4020(m, c, 17316220)
	a = m.M
	b = m.StepsLeft
	at = 1
	bs = m.G1
	if bs == at {
		p = c
		q = n
		r = at
		goto a
	}
	g = br
	goto T
U:
	if g == 0 {
		Y = g
		goto Y
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bu&1 == 0 {
		Z = c
		aa = g
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+16)))
	bw = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		Z = bw
		aa = g
		goto e
	}
	aw = g
	goto f
V:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = c
		q = o
		r = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	E = bB
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3992(m, E, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		p = E
		q = Y
		r = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = bG
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3992(m, ab, 16862152, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		p = ab
		q = aa
		r = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = bV
	goto p
q:
	if s != 0 {
		aG = z
		aH = A
		t = s
		aI = B
		goto u
	}
	F = 2
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = base.B2i32(ac == F)
	if ac == F {
		L = F
		goto c
	}
	ad = F
	G = ac
	ae = bX
	goto r
s:
	ax = 0
	bZ = m.G1
	if bZ == 2 {
		goto aj
	}
	H = G
	az = ax
ak:
	b6 = m.G1
	if b6 != 0 {
		goto al
	}
	af = 0
am:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto an
	}
	aA = ax
ao:
	if base.B2i32(b7 == 0)|base.B2i32(aA == 0) != 0 {
		goto ap
	}
	ag = H
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = 1
	ct = m.G1
	if ct == aE {
		N = d
		O = ad
		P = G
		Q = s
		R = ae
		S = C
		T = D
		U = aE
		goto b
	}
	aF = aD
	goto t
as:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = af
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	aD = 0
	goto g
aj:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	H = b4
	az = b5
	goto ak
al:
	af = az
	goto am
an:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aA = ce
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn3567(m, H)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto as
	}
	ag = cf
	goto aq
ar:
	if ag < 0 {
		ah = af
		goto h
	}
	aB = ag & 16777215
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	if ci <= aB {
		ah = 0
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[8])))
	ah = cj
h:
	aD = ah
	goto g
v:
	ai = 2
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == ai {
		L = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aJ <= aj {
		L = ai
		goto c
	}
	ak = u + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cv&32 != 0 {
		goto at
	}
	al = ak
au:
	I = aJ + al
	j = u
	v = ak
	J = aj
	w = al + aj
	goto w
at:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = cw
	goto au
x:
	m.StepsLeft = b - 1
	cy = Fn3608(m, w, I, t)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		N = d
		O = I
		P = j
		Q = t
		R = v
		S = J
		T = w
		U = 2
		goto b
	}
	x = cy
	goto y
z:
	if x <= -2 {
		goto av
	}
	if x == -1 {
		goto aw
	}
	aL = x
ax:
	am = aL
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am + cE
	K = am
	goto A
av:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cB&32 != 0 {
		goto az
	}
	aK = v
aA:
	cD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = aK + cD - w
	goto ay
az:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = cC
	goto aA
aw:
	aL = 1
	goto ax
B:
	m.StepsLeft = b - 1
	cG = Fn1075(m, j, J, K, t)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		N = d
		O = K
		P = j
		Q = t
		R = v
		S = J
		T = w
		U = 3
		goto b
	}
	aM = cG
	goto C
D:
	m.StepsLeft = b
	return L
}
func Fn1068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, c, e, Q int32
	var ag, R, S, a4, a5, a6, a7, a8, a9, ba, h, bb, T, bc, ah, bd int32
	var be, ai, U, aj, bf, bg, ak, o, f, B, bh, bi, al, V, bj, bk int32
	var bl, bm, bn, am, bo, bp, i, an, bq, br, bs, bt, bu, bv, bw, W int32
	var bx, ao, C, ap, by, D, bz, aq, bA, bB, X, bC, p, ar, bD, bE int32
	var Y, bF, bG, as, bH, at, bI, au, av, aw, bJ, bK, bL, bM, bN, bO int32
	var ax, bP, bQ, bR, Z, bS, E, bT, ay, j, d, bU, az, aA, aB, F int32
	var q, bV, bW, aC, bX, k, bY, r, bZ, b0, G, b1, aa, b2, b3, b4 int32
	var b5, b6, s, b7, b8, b9, ca, cb, ab, H, ac, aD, aE, cc, cd, ce int32
	var cf, cg, ch, ci, aF, cj, ck, ad, ae, I, cl, aG, cm, cn, aH, co int32
	var cp, aI, cq, cr, cs, ct, cu, cv, t, cw, cx, cy, aJ, cz, J, cA int32
	var aK, aL, cB, K, cC, aM, cD, cE, cF, cG, cH, cI, cJ, aN, cK, cL int32
	var cM, cN, cO, cP, cQ, aO, cR, cS, af, cT, aP, aQ, cU, cV, cW, cX int32
	var cY, cZ, c0, aR, c1, c2, c3, c4, c5, c6, c7, L, N, u, O, P int32
	var c8, aS, c9, da, v, w, x, y, z, A, db, dc, dd, de, df, dg int32
	var l, dh, di, dj int32
	n = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	c = l0
	e = l1
	Q = l2
	ag = n
	R = n
	S = n
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	h = n
k:
	bb = m.G1
	if bb != 0 {
		goto l
	}
	T = base.B2i32(0 < c)
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	ak = n
	o = T
	f = R
	B = S
o:
	bh = m.G1
	if ak&base.B2i32(bh == 0) != 0 {
		j = o
		d = B
		goto d
	}
	bi = m.G1
	al = 0
	if base.B2i32(bi == al)|base.B2i32(h == al) != 0 {
		goto p
	}
	E = B
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	j = o
	d = E
d:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	F = c
	q = j
t:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	k = F
v:
	bY = m.G1
	if bY != 0 {
		goto w
	}
	r = base.B2i32(k != 2)
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	G = r
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	J = G
B:
	cA = m.G1
	if J != 0 {
		goto C
	}
	aK = 1
D:
	if aK == 0 {
		K = J
		goto e
	}
	aL = J
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	K = aL
e:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	L = k
	N = K
	u = q
	O = f
	P = d
b:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	da = m.G1
	if da == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = aY
	e = aZ
	Q = a0
	ag = a1
	R = a3
	S = a2
	goto i
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = A
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 24
	m.StepsLeft = b
	return 0
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto k
l:
	T = ag
	goto m
n:
	if T != 0 {
		ah = 2
		bd = *(*int32)(unsafe.Add(a, uint32(c<<(uint(ah)%32)+e-4)))
		be = m.G0
		ai = 16
		U = be - ai
		m.G0 = U
		aj = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, uint32(U)+12)) = aj
		bf = *(*int32)(unsafe.Add(a, uint32(aj+8)))
		m.StepsLeft = b - 1
		bg = Fn8586(m, bf)
		a = m.M
		b = m.StepsLeft
		m.G0 = U + ai
		ak = base.B2i32(bg == 0)
		o = c
		f = bd
		B = ah
		goto o
	}
	L = c
	N = e
	u = c
	O = R
	P = S
	goto b
p:
	V = 0
	bj = m.G1
	if bj == 2 {
		goto M
	}
	i = f
	an = V
N:
	bq = m.G1
	if bq == 2 {
		goto O
	}
	W = V
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	C = an
	ap = V
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	D = C
T:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(W == aq) != 0 {
		goto U
	}
	X = i
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	p = X
	ar = D
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	Y = ar
Z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(W == 1) != 0 {
		goto aa
	}
	at = p
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bS = m.G1
	if bS == 1 {
		v = c
		w = e
		x = o
		y = f
		z = B
		A = 0
		goto a
	}
	E = Z
	goto q
M:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 8
	bn = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)+4))
	i = bo
	an = bp
	goto N
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	Z = 0
	goto c
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	W = bw
	goto P
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	C = ao
	ap = ao & 32768
	goto R
S:
	if ap != 0 {
		p = i
		ar = C
		goto X
	}
	D = int32(uint32(C)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bA = Fn4744(m, i, D)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		au = i
		av = D
		aw = 0
		goto f
	}
	X = bA
	goto V
W:
	Z = X
	goto c
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(p+28)))
	Y = bE
	goto Z
aa:
	m.StepsLeft = b - 1
	bG = Fn4744(m, p, Y)
	a = m.M
	b = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		au = p
		av = Y
		aw = as
		goto f
	}
	at = bG
	goto ab
ac:
	Z = at
	goto c
r:
	ay = o - 1
	if ay != 0 {
		j = ay
		d = E
		goto d
	}
	L = c
	N = e
	u = 0
	O = f
	P = E
	goto b
s:
	az = 1
	if uint32(az) < uint32(j) {
		goto ad
	}
	aA = az
ae:
	if aA != j {
		L = c
		N = e
		u = j
		O = f
		P = d
		goto b
	}
	aB = base.B2i32(d != 2)
	F = c - aB
	q = aB
	goto t
ad:
	aA = 2
	goto ae
u:
	m.StepsLeft = b - 1
	bW = Fn1053(m, F, e, Q)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		v = F
		w = e
		x = q
		y = f
		z = d
		A = aC
		goto a
	}
	k = bW
	goto v
w:
	r = e
	goto x
y:
	if r != 0 {
		aL = r
		goto E
	}
	if d == 2 {
		K = r
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	G = b0
	goto z
A:
	aa = 0
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	ab = d
	H = G
	ac = 10
	aD = aa
	aE = aa
ag:
	cc = m.G1
	if cc == 2 {
		goto ah
	}
	aF = aa
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	ae = aD
	I = aE
ak:
	cl = m.G1
	aG = 0
	if base.B2i32(cl == aG)|base.B2i32(aF == aG) != 0 {
		goto al
	}
	aH = H
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		v = k
		w = G
		x = q
		y = f
		z = d
		A = 2
		goto a
	}
	J = aJ
	goto B
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ab = b7
	H = b8
	ac = b9
	aD = cb
	aE = ca
	goto ag
ao:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ae
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aJ = 0
	goto g
ah:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aF = ci
	goto ai
aj:
	ck = m.G0
	ad = ck - 16
	m.G0 = ad
	ae = ad + 12
	I = ad
	goto ak
al:
	m.StepsLeft = b - 1
	cm = Fn4758(m, ab, H, ae)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto ao
	}
	aH = cm
	goto am
an:
	cp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.G0 = I + 16
	if aH != 0 {
		goto ap
	}
	aI = ac
aq:
	aJ = aI
	goto g
ap:
	aI = cp
	goto aq
C:
	aK = cA
	goto D
F:
	m.StepsLeft = b
	return k
G:
	aM = 0
	cD = m.G1
	if cD == 2 {
		goto ar
	}
	aN = aM
as:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	aO = aM
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	af = aN
aw:
	cT = m.G1
	aP = 0
	if base.B2i32(cT == aP)|base.B2i32(aO == aP) != 0 {
		goto ax
	}
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
aA:
	c6 = m.G1
	if c6 == 1 {
		v = k
		w = K
		x = q
		y = f
		z = d
		A = 3
		goto a
	}
	goto H
ar:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aN = cJ
	goto as
aB:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aQ
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + aR
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = af
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aR
	goto aA
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aO = cQ
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	af = cS
	goto aw
ax:
	aQ = 0
	m.StepsLeft = b - 1
	Fn3992(m, af, 16902398, aQ)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aS = 1
	m.StepsLeft = b - 1
	Fn8600(m, u, aS, 2)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == aS {
		v = L
		w = N
		x = u
		y = O
		z = P
		A = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bp, bq, br, bs, bt, h, bu, bv, bw, bx, by, bz, c, L, d int32
	var al, am, an, bA, bB, bC, bD, bE, bF, bG, N, bH, bI, O, ao, u int32
	var ap, o, p, bJ, aq, v, bK, ar, i, bL, bM, bN, bO, bP, f, bQ int32
	var bR, bS, bT, bU, bV, bW, P, q, Q, as, at, w, x, bX, bY, bZ int32
	var b0, b1, b2, b3, y, b4, b5, au, z, A, b6, b7, B, b8, av, aw int32
	var b9, ca, r, cb, ax, C, cc, ay, cd, az, ce, j, cf, aA, cg, aB int32
	var R, S, ch, ci, cj, T, ck, U, V, W, X, Y, cl, cm, cn, co int32
	var cp, cq, g, cr, cs, ct, aC, cu, aD, k, cv, aE, aF, cw, cx, Z int32
	var cy, cz, aG, cA, aa, cB, cC, cD, cE, cF, D, cG, cH, cI, cJ, E int32
	var s, aH, aI, cK, cL, cM, cN, cO, cP, cQ, ab, cR, cS, ac, aJ, F int32
	var ad, cT, aK, aL, cU, cV, t, cW, cX, aM, cY, cZ, c0, aN, aO, aP int32
	var c1, c2, c3, c4, c5, c6, G, c7, c8, c9, aQ, aR, da, aS, db, ae int32
	var dc, aT, aU, aV, dd, de, df, af, ag, H, aW, aX, aY, I, aZ, J int32
	var e, K, ah, a0, a1, ai, a2, a3, aj, ak, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, dg, be, bf, bg, dh, bh, bi, di, dj, bj, dk, dl int32
	var dm, dn, do, dp, dq, bk, dr, bl, bm, bn, ds, dt, du, dv, dw, dx int32
	var l, dy, dz, dA int32
	var bo int64
	n = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	c = l0
	L = l1
	d = l2
	al = n
	am = n
	an = n
l:
	bA = m.G1
	if bA == 2 {
		goto m
	}
	N = n
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	u = al
	ap = n
	o = am
	p = an
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	v = u
r:
	bK = m.G1
	ar = 0
	if base.B2i32(bK == ar)|base.B2i32(N == ar) != 0 {
		goto s
	}
	aD = v
t:
	k = aD
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	aG = p
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(N == 1) != 0 {
		goto x
	}
	aS = k
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	by = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = bu
	L = bv
	d = bw
	al = bx
	am = bz
	an = by
	goto l
c:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bn
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = o
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 24
	m.StepsLeft = b
	return 0
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = bG
	goto n
o:
	bI = m.G0
	O = bI - 16
	m.G0 = O
	ao = d + 1
	u = O
	ap = base.B2i32(1023 < uint32(ao))
	o = O
	p = ao
	goto p
q:
	if ap != 0 {
		v = o + 12
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	aq = u - (p+15)&-16
	m.G0 = aq
	k = aq
	goto u
s:
	i = 0
	bL = m.G1
	if bL == 2 {
		goto A
	}
	P = v
	q = p
	Q = i
	as = i
	at = i
	w = i
	x = i
B:
	bX = m.G1
	if bX == 2 {
		goto C
	}
	y = i
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	z = as
	A = at
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	B = P
H:
	b8 = m.G1
	av = 0
	if base.B2i32(b8 == av)|base.B2i32(y == av) != 0 {
		goto I
	}
J:
	ca = m.G1
	if ca == 0 {
		goto K
	}
	r = B
L:
	cb = m.G1
	if cb == 0 {
		goto M
	}
	C = z
N:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
	j = C
P:
	cf = m.G1
	if cf == 0 {
		goto Q
	}
	R = w
	S = x
R:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(y == 2) != 0 {
		goto S
	}
	T = r
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		bl = v
		bm = p
		bn = 0
		goto c
	}
	aD = aC
	goto t
A:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = bQ
	q = bW
	Q = bR
	as = bS
	at = bT
	w = bU
	x = bV
	goto B
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
	aC = 0
	goto d
C:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	y = b3
	goto D
E:
	b5 = m.G0
	au = b5 - 16
	m.G0 = au
	z = base.B2i32(0 <= q)
	A = au
	goto F
G:
	if z != 0 {
		r = P
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	B = b7
	goto H
I:
	aw = 0
	m.StepsLeft = b - 1
	Fn3992(m, B, 16965469, aw)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		U = B
		V = z
		W = w
		X = x
		Y = aw
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ax
	C = ax
	goto N
O:
	ay = 0
	m.StepsLeft = b - 1
	cd = Fn4458(m, C, ay, 32794, 1610612736, ay, 16)
	a = m.M
	b = m.StepsLeft
	az = 1
	ce = m.G1
	if ce == az {
		U = r
		V = C
		W = w
		X = x
		Y = az
		goto b
	}
	j = cd
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	aA = j + 12
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cg)
	aB = j + 4
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	R = aA
	S = aB
	goto R
S:
	m.StepsLeft = b - 1
	ci = Fn4591(m, q)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		U = r
		V = j
		W = R
		X = S
		Y = 2
		goto b
	}
	T = ci
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = q
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(Q)
	m.G0 = A + 16
	aC = T
	goto d
v:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = aE + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if cw&32 != 0 {
		goto V
	}
	Z = aF
W:
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, k, Z+cy, d)
e:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(cz)
	aG = Z
	goto w
V:
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	Z = cx
	goto W
x:
	aa = 0
	cB = m.G1
	if cB == 2 {
		goto X
	}
	E = k
	s = L
	aH = aa
	aI = aa
Y:
	cK = m.G1
	if cK == 2 {
		goto Z
	}
	ab = aa
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	F = aH
	ad = aI
ac:
	cT = m.G1
	aK = 0
	if base.B2i32(cT == aK)|base.B2i32(ab == aK) != 0 {
		goto ad
	}
	t = F
ae:
	cW = m.G1
	if cW == 0 {
		goto af
	}
ag:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ab == 1) != 0 {
		goto ah
	}
ai:
	cZ = m.G1
	if cZ == 0 {
		goto aj
	}
f:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = 1
	da = m.G1
	if da == aR {
		bl = k
		bm = aG
		bn = aR
		goto c
	}
	aS = aQ
	goto y
X:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = cG
	s = cJ
	aH = cH
	aI = cI
	goto Y
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aP
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	aQ = 0
	goto g
Z:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto aa
ab:
	cS = m.G0
	ac = cS - 16
	m.G0 = ac
	if s != 0 {
		goto al
	}
	aJ = 0
am:
	F = aJ
	ad = ac
	goto ac
al:
	aJ = ac + 12
	goto am
ad:
	aL = 0
	m.StepsLeft = b - 1
	cU = Fn3280(m, E, -1, F, aL, s, 7)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aO = F
		aP = aL
		goto h
	}
	t = cU
	goto ae
af:
	if s != 0 {
		goto f
	}
	if t != 2 {
		goto f
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4040(m, E)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cY = m.G1
	if cY == aM {
		aO = t
		aP = aM
		goto h
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.G0 = ad + 16
	if t == 2 {
		goto an
	}
	aN = t
ao:
	aQ = aN
	goto g
an:
	aN = 1
	goto ao
z:
	ae = o + 12
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dc == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU
	if aT == aU {
		goto i
	}
	aV = aT + 4
	dd = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, dd)
	a = m.M
	b = m.StepsLeft
i:
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + de
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = df | 1
	af = c + 16
	ag = 0
	H = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if H <= ag {
		goto j
	}
	aW = H & 3
	aX = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 4 <= uint32(H) {
		goto ap
	}
	a2 = ag
aq:
	a3 = a2 << 2
	aj = aY + a3
	ak = a3 + aX
	a4 = aW
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a5
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	a6 = 4
	a7 = a4 - 1
	if a7 != 0 {
		aj = aj + a6
		ak = ak + a6
		a4 = a7
		goto ar
	}
j:
	a8 = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a9 == 0 {
		goto as
	}
	if a8 <= a9 {
		goto at
	}
	bd = c + 24
	dg = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = 16
	m.StepsLeft = b - 1
	bf = Fn9850(m, dg, be)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	bg = c + 28
	dh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	bh = Fn9850(m, dh, be)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
au:
	*(*int32)(unsafe.Add(a, uint32(af))) = a8
at:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 1
	bj = 0
av:
	if bj == 0 {
		goto aw
	}
ax:
	m.G0 = o + 16
	m.StepsLeft = b
	return aS
ap:
	I = 0
	aZ = ag
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + aY
	e = -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	K = I + aX
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(J+ah))) = e
	*(*int32)(unsafe.Add(a, uint32(K+ah))) = e
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(J+a0))) = e
	*(*int32)(unsafe.Add(a, uint32(K+a0))) = e
	a1 = 12
	*(*int32)(unsafe.Add(a, uint32(J+a1))) = e
	*(*int32)(unsafe.Add(a, uint32(K+a1))) = e
	ai = aZ + ah
	if H&2147483644 != ai {
		I = I + 16
		aZ = ai
		goto ay
	}
	if aW == 0 {
		goto j
	}
	a2 = ai
	goto aq
a:
	bi = c + 24
	di = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	Fn9848(m, di)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn9848(m, dj)
	a = m.M
	b = m.StepsLeft
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(bi))) = bo
	*(*int64)(unsafe.Add(a, uint32(af))) = bo
	bj = -5
	goto av
as:
	ba = 16
	m.StepsLeft = b - 1
	bb = Fn9847(m, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bb
	m.StepsLeft = b - 1
	bc = Fn9847(m, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bc
	if bb == 0 {
		goto a
	}
	if bc != 0 {
		goto au
	}
	goto a
aw:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dk == 1 {
		goto az
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = dp - dq
aA:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bk
	goto ax
az:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = dn
	goto aA
}
func Fn1135(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, v, ag, ah, ai int32
	var N, aW, aX, aY, aZ, a0, a1, a2, c, a3, aj, ak, al, w, p, x int32
	var y, a4, am, a5, an, O, a6, a7, a8, a9, ba, P, bb, bc, bd, z int32
	var Q, ao, be, bf, bg, bh, bi, bj, bk, ap, bl, bm, R, bn, aq, ar int32
	var bo, bp, as, bq, br, bs, bt, bu, bv, bw, S, bx, by, bz, at, bA int32
	var T, bB, q, bC, au, bD, A, r, d, e, bE, av, aw, bF, U, B int32
	var C, s, bG, V, bH, bI, bJ, bK, bL, D, bM, bN, bO, bP, E, W int32
	var ax, ay, bQ, bR, bS, bT, bU, bV, bW, az, bX, bY, bZ, X, Y, b0 int32
	var aA, b1, b2, aB, b3, b4, b5, b6, b7, b8, b9, F, ca, cb, cc, aC int32
	var aD, cd, f, ce, cf, cg, Z, ch, ci, cj, aa, ck, ab, G, t, cl int32
	var cm, aE, H, cn, ac, co, cp, cq, cr, cs, I, ct, cu, cv, cw, J int32
	var ad, aF, aG, cx, cy, cz, cA, cB, cC, cD, aH, cE, cF, cG, ae, af int32
	var cH, aI, cI, cJ, aJ, cK, cL, cM, cN, cO, cP, cQ, K, cR, cS, cT int32
	var aK, cU, L, cV, cW, cX, aL, cY, g, h, i, j, k, l, cZ, c0 int32
	var c1, c2, c3, c4, u, c5, c6, c7 int32
	n = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	v = l0
	ag = n
	ah = n
	ai = n
	N = n
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	c = n
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	w = v
	p = ag
	x = ah
	y = ai
j:
	a4 = m.G1
	if x != 0 {
		goto k
	}
	am = 1
l:
	if am != 0 {
		goto m
	}
	q = w
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	A = p
	r = x
	d = y
	e = N
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	B = q
	C = A
	s = r
r:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	f = B
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(c == 2) != 0 {
		goto u
	}
	Z = C
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	aa = f
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	ab = aa
	G = Z
	t = s
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	H = ab
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
	L = H
D:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(c == 5) != 0 {
		goto E
	}
	aL = L
F:
	cY = m.G1
	if cY == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = aR
	ag = aV
	ah = aS
	ai = aT
	N = aU
	goto f
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = l
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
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
	c = a2
	goto h
i:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = al
	p = aj
	x = base.B2i32(al < ak)
	y = ak
	goto j
k:
	am = a4
	goto l
m:
	a5 = m.G1
	an = 0
	if base.B2i32(a5 == an)|base.B2i32(c == an) != 0 {
		goto H
	}
	T = w
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	q = T
	goto n
H:
	O = 0
	a6 = m.G1
	if a6 == 2 {
		goto K
	}
	z = 17012825
	Q = O
	ao = O
L:
	be = m.G1
	if be == 2 {
		goto M
	}
	ap = O
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	R = ao
P:
	bn = m.G1
	aq = 0
	if base.B2i32(bn == aq)|base.B2i32(ap == aq) != 0 {
		goto Q
	}
	as = z
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		g = w
		h = p
		i = x
		j = y
		k = N
		l = 0
		goto a
	}
	T = at
	goto I
K:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	z = bb
	Q = bc
	ao = bd
	goto L
T:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ar
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	at = 0
	goto b
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ap = bk
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	R = bm
	goto P
Q:
	ar = 0
	m.StepsLeft = b - 1
	bo = Fn7551(m, R, z, Q, ar)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto T
	}
	as = bo
	goto R
S:
	at = as
	goto b
J:
	m.StepsLeft = b
	return T
o:
	au = y - q
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	A = bD & 8192
	r = p + 16
	d = au
	e = base.B2i32(au < 6)
	goto p
q:
	if e != 0 {
		ab = q
		G = A
		t = r
		goto z
	}
	av = 0
	aw = base.B2i32(A == av)
	if aw == av {
		goto U
	}
	U = r
V:
	B = q + U
	C = aw
	s = U
	goto r
U:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	U = bF
	goto V
s:
	V = 0
	bH = m.G1
	if bH == 2 {
		goto W
	}
	E = B
	W = 5
	ax = V
	ay = V
X:
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	az = V
Z:
	bX = m.G1
	if bX == 0 {
		goto aa
	}
	X = ax
	Y = ay
ab:
	b0 = m.G1
	aA = 0
	if base.B2i32(b0 == aA)|base.B2i32(az == aA) != 0 {
		goto ac
	}
	aB = E
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = 1
	cd = m.G1
	if cd == aD {
		g = B
		h = C
		i = s
		j = d
		k = e
		l = aD
		goto a
	}
	f = aC
	goto t
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bM
	W = bN
	ax = bP
	ay = bO
	goto X
af:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aC = 0
	goto c
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	az = bW
	goto Z
aa:
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	X = bZ
	Y = bY
	goto ab
ac:
	m.StepsLeft = b - 1
	b1 = Fn7526(m, X, E, W, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto af
	}
	aB = b1
	goto ad
ae:
	aC = aB
	goto c
u:
	m.StepsLeft = b - 1
	cf = Fn7564(m, f, 16956693, 3)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = f
		h = C
		i = s
		j = d
		k = e
		l = 2
		goto a
	}
	Z = cf
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn7660(m, f)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = f
		h = Z
		i = s
		j = d
		k = e
		l = 3
		goto a
	}
	aa = ci
	goto x
y:
	m.StepsLeft = b
	return aa
A:
	if G != 0 {
		goto ag
	}
	aE = t
ah:
	H = aE + ab
	goto B
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = cm
	goto ah
C:
	ac = 0
	co = m.G1
	if co == 2 {
		goto ai
	}
	J = H
	ad = d
	aF = ac
	aG = ac
aj:
	cx = m.G1
	if cx == 2 {
		goto ak
	}
	aH = ac
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
	ae = aF
	af = aG
an:
	cH = m.G1
	aI = 0
	if base.B2i32(cH == aI)|base.B2i32(aH == aI) != 0 {
		goto ao
	}
	aJ = J
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		g = H
		h = G
		i = t
		j = d
		k = e
		l = 4
		goto a
	}
	L = aK
	goto D
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = ct
	ad = cu
	aF = cw
	aG = cv
	goto aj
ar:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	aK = 0
	goto d
ak:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aH = cD
	goto al
am:
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = cG
	af = cF
	goto an
ao:
	m.StepsLeft = b - 1
	cI = Fn7526(m, ae, J, ad, af)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ar
	}
	aJ = cI
	goto ap
aq:
	aK = aJ
	goto d
E:
	m.StepsLeft = b - 1
	cW = Fn7660(m, L)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = L
		h = G
		i = t
		j = d
		k = e
		l = 5
		goto a
	}
	aL = cW
	goto F
G:
	m.StepsLeft = b
	return aL
}
func Fn1232(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var f, A, B, b, C, i, j, D, k, q, l, r, s, n, o, t int32
	var u, v, c, E, e, d, F, w, G, p, x, H, y, I, h, J int32
	var K, L, N int32
	var z int64
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A == 0 {
		e = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if B == 0 {
		e = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != l0 {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch i - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = f
		goto a
	default:
	}
	if i == 666 {
		goto b
	}
	if i != 42 {
		e = f
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k < j {
		goto c
	}
	l = k
d:
	if l == 2 {
		goto e
	}
	r = 42
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l == 2 {
		goto g
	}
	s = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 17921480
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 17921460
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 17921440
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	o = n
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	t = b + o
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(t+152))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(t+148))) = uint16(u)
	v = o + 8
	if v != 1144 {
		o = v
		goto i
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 0
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1172)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	e = 0
a:
	if e == 0 {
		goto j
	}
k:
	m.StepsLeft = g
	return e
c:
	q = 0 - k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	l = q
	goto d
e:
	r = 57
	goto f
g:
	s = 0
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(a, uint32(d)+44))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = F << (uint(w) % 32)
	G = *(*int32)(unsafe.Add(a, uint32(d)+76))
	p = G<<(uint(w)%32) - 2
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(p+x))) = uint16(H)
	if p != 0 {
		goto l
	}
m:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = y
	z = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = y
	I = *(*int32)(unsafe.Add(a, uint32(d)+132))
	h = I * 12
	J = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = K
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = N
	goto k
l:
	base.MemoryFill(m, x, int32(0), p)
	goto m
}
func Fn1277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, as, at, au, av, aw, z, ax, ay, az, aA, c, j, T, k, aB int32
	var aC, aD, aE, aF, aG, aH, e, aI, f, aJ, aK, U, V, H, l, d int32
	var aL, A, I, J, aM, W, aN, aO, K, aP, X, aQ, n, aR, Y, o int32
	var B, p, aS, Z, aT, C, aU, aV, aW, aX, aY, L, aZ, a0, a1, D int32
	var N, aa, a2, a3, a4, a5, a6, a7, a8, ab, a9, ba, O, bb, ac, ad int32
	var bc, bd, ae, be, bf, bg, bh, bi, bj, bk, P, bl, bm, bn, af, ag int32
	var bo, Q, bp, E, bq, br, F, bs, ah, bt, bu, bv, bw, bx, ai, by int32
	var bz, g, h, bA, bB, bC, bD, bE, bF, bG, aj, bH, ak, bI, bJ, al int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, am, bS, bT, bU, bV, R, an, bW int32
	var i, q, r, s, bX, bY, bZ, ao, ap, aq, ar, b0, b1, S, b2, b3 int32
	var b4, t, u, v, w, x, b5, b6, b7, b8, b9, ca, G, cb, cc, cd int32
	y = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	c = l0
	j = y
	T = y
	k = y
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = y
i:
	aI = m.G1
	if aI != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	H = j
	l = f
	d = k
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	J = H
o:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(e == W) != 0 {
		goto p
	}
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	K = J
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	o = c
	B = K
	p = l
u:
	aS = m.G1
	if p != 0 {
		goto v
	}
	Z = 1
w:
	if Z != 0 {
		goto x
	}
	E = B
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	F = p
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
C:
	R = E
	an = F
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	i = o
	q = R
	r = an
	s = d
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	ao = i
	ap = q
	aq = r
	ar = s
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	S = ao
K:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	b4 = m.G1
	if b4 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	az = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = ax
	j = aA
	T = ay
	k = az
	goto g
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = x
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = w
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	f = T
	goto k
l:
	if f != 0 {
		i = c
		q = j
		r = f
		s = k
		goto c
	}
	if c&3 != 0 {
		i = c
		q = j
		r = f
		s = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		i = c
		q = j
		r = f
		s = k
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = U & -2
	H = V
	l = V
	d = U
	goto m
n:
	A = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17923448 {
		K = A
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if I != 0 {
		A = I
		goto O
	}
	J = I
	goto o
p:
	m.StepsLeft = b - 1
	Fn4018(m, l, 17923448)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		t = c
		u = J
		v = l
		w = d
		x = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if d&1 == 0 {
		goto P
	}
	n = X
Q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aR&64 != 0 {
		ao = n
		ap = K
		aq = l
		ar = d
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = n
	B = Y
	p = base.B2i32(Y != 2)
	goto u
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	n = aQ
	goto Q
v:
	Z = aS
	goto w
x:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
	Q = B
S:
	bp = m.G1
	if bp == 0 {
		R = Q
		an = p
		goto D
	}
	E = Q
	goto y
R:
	C = 0
	aU = m.G1
	if aU == 2 {
		goto T
	}
	D = C
	N = C
	aa = C
U:
	a2 = m.G1
	if a2 == 2 {
		goto V
	}
	ab = C
W:
	a9 = m.G1
	if a9 == 0 {
		goto X
	}
	O = aa
Y:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(ab == ac) != 0 {
		goto Z
	}
	ae = D
aa:
	be = m.G1
	if be == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bo = m.G1
	if bo == ag {
		t = o
		u = B
		v = p
		w = d
		x = ag
		goto a
	}
	Q = af
	goto S
T:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	D = aZ
	N = a0
	aa = a1
	goto U
ac:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	af = 0
	goto d
V:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = a8
	goto W
X:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	O = ba
	goto Y
Z:
	ad = 0
	m.StepsLeft = b - 1
	bc = Fn7551(m, O, D, N, ad)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto ac
	}
	ae = bc
	goto aa
ab:
	af = ae
	goto d
z:
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	F = br
	goto A
B:
	ah = 0
	bt = m.G1
	if bt == 2 {
		goto ad
	}
	g = E
	h = F
ae:
	bA = m.G1
	if bA == 2 {
		goto af
	}
	aj = ah
ag:
	bH = m.G1
	if bH != 0 {
		goto ah
	}
	ak = base.B2i32(g == 0)
ai:
	bI = m.G1
	if bI == 0 {
		goto aj
	}
ak:
	bJ = m.G1
	al = 0
	if base.B2i32(bJ == al)|base.B2i32(aj == al) != 0 {
		goto al
	}
b:
	bL = m.G1
	if bL == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bV = m.G1
	if bV == 1 {
		t = o
		u = E
		v = F
		w = d
		x = 2
		goto a
	}
	goto C
ad:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	g = by
	h = bz
	goto ae
am:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto e
af:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aj = bG
	goto ag
ah:
	ak = ah
	goto ai
aj:
	if ak != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	if h == 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4466(m, g, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto am
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2
	m.StepsLeft = b
	return R
F:
	m.StepsLeft = b - 1
	Fn4019(m, i, 16848225)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		t = i
		u = q
		v = r
		w = s
		x = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	b1 = *(*int32)(unsafe.Add(a, _consts[21]))
	S = b1
	goto K
L:
	m.StepsLeft = b - 1
	Fn3992(m, S, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		t = S
		u = ap
		v = aq
		w = ar
		x = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, d, e, c int32
	var o, I, p, ai, aj, ak, al, am, an, ao, q, ap, aq, J, D, f int32
	var ar, as, K, L, N, h, i, at, E, O, au, P, av, aw, ax, Q int32
	var ay, j, az, aA, v, w, F, aB, aC, R, aD, G, aE, r, s, k int32
	var t, u, aF, aG, aH, S, T, U, V, W, aI, aJ, H, aK, aL, aM int32
	var x, y, z, A, B, C, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV int32
	n = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	d = l0
	e = l1
	c = l2
	o = n
	I = n
	p = n
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	q = n
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	D = n
	f = I
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	N = D
	h = o
	i = p
j:
	at = m.G1
	if at == 0 {
		goto k
	}
l:
	au = m.G1
	P = 0
	if base.B2i32(au == P)|base.B2i32(q == P) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	v = d
	w = e
	F = c
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	G = F
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	r = v
	s = w
	k = G
	t = h
	u = i
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	S = r
	T = s
	U = k
	V = t
	W = u
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	H = S
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 3) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = ac
	e = ad
	c = ae
	o = ah
	I = af
	p = ag
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	q = ao
	goto f
g:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	D = base.B2i32(c == 0)
	f = J
	goto h
i:
	if D != 0 {
		r = d
		s = e
		k = c
		t = o
		u = p
		goto b
	}
	if c&3 != 0 {
		r = d
		s = e
		k = c
		t = o
		u = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		r = d
		s = e
		k = c
		t = o
		u = p
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = K & -2
	N = L
	h = L
	i = K
	goto j
k:
	E = N
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17923448 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if O != 0 {
		E = O
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, h, 17923448)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		x = d
		y = e
		z = c
		A = h
		B = i
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = c + 20
	if i&1 == 0 {
		goto F
	}
	j = Q
G:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if az&1 == 0 {
		S = d
		T = e
		U = j
		V = h
		W = i
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = aA
	w = f + 4
	F = j
	goto r
F:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = ay
	goto G
s:
	m.StepsLeft = b - 1
	aC = Fn8032(m, v, 924, w)
	a = m.M
	b = m.StepsLeft
	R = 1
	aD = m.G1
	if aD == R {
		x = v
		y = w
		z = F
		A = h
		B = i
		C = R
		goto a
	}
	G = aC
	goto t
u:
	m.G0 = f + 16
	m.StepsLeft = b
	return G
v:
	m.StepsLeft = b - 1
	Fn4019(m, k, 16848225)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		x = r
		y = s
		z = k
		A = t
		B = u
		C = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	H = aJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn3992(m, H, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = H
		y = T
		z = U
		A = V
		B = W
		C = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bV, bW, bX, bY, bZ, N, b0, b1, b2, b3, B, O, h, af, b4 int32
	var b5, b6, b7, b8, b9, ca, x, cb, aH, cc, cd, n, ce, P, cf, Q int32
	var cg, ag, ah, ch, ci, aI, cj, aJ, ck, ai, R, cl, C, cm, aK, cn int32
	var S, co, cp, cq, cr, cs, aj, ct, cu, cv, T, ak, aL, cw, cx, cy int32
	var cz, cA, cB, cC, aM, cD, cE, al, cF, aN, aO, cG, cH, aP, cI, cJ int32
	var cK, cL, cM, cN, cO, am, cP, cQ, cR, aQ, cS, an, cT, ao, cU, cV int32
	var cW, aR, cX, s, cY, U, cZ, c0, c1, y, c2, V, ap, aS, c3, c4 int32
	var c5, aT, g, t, k, W, c6, c7, aq, aU, aV, aW, c8, ar, c9, as int32
	var aX, aY, da, db, at, aZ, a0, a1, dc, dd, a2, z, u, A, au, a3 int32
	var a4, v, a5, a6, a7, a8, a9, de, X, D, f, df, E, dg, F, dh int32
	var G, H, di, ba, dj, Y, dk, dl, dm, dn, bb, do, Z, dp, dq, dr int32
	var ds, bc, dt, aa, du, dv, dw, dx, bd, dy, ab, dz, dA, dB, dC, be int32
	var bf, bg, bh, w, bi, bj, bk, bl, dD, dE, dF, dG, dH, bm, c, d int32
	var e, dI, bn, dJ, bo, dK, bp, dL, bq, dM, br, dN, bs, dO, bt, dP int32
	var bu, dQ, bv, dR, bw, dS, bx, dT, by, dU, bz, dV, bA, dW, bB, dX int32
	var bC, dY, bD, dZ, bE, d0, bF, d1, av, aw, ac, ax, i, bG, d2, o int32
	var l, d3, j, bH, d4, d5, bI, d6, d7, bJ, d8, d9, bK, ea, eb, bL int32
	var ec, ed, bM, ee, ef, bN, bO, eg, eh, bP, bQ, ay, ad, p, q, ei int32
	var ej, az, ek, bR, el, aA, em, en, aB, eo, ep, aC, eq, er, aD, es int32
	var et, aE, eu, ev, r, bS, bT, bU, aF, ew, I, J, K, L, ex, ey int32
	var ez, eA, eB, eC, ae, eD, eE, eF int32
	aG = 0
	bV = m.G1
	if bV == 2 {
		goto i
	}
	B = l0
	O = l1
	h = l2
	af = aG
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	x = aG
l:
	cb = m.G1
	aH = 0
	if base.B2i32(cb == aH)|base.B2i32(x == aH) != 0 {
		goto m
	}
	n = O
n:
	ce = m.G1
	if ce != 0 {
		goto o
	}
	P = base.B2i32(0 <= n)
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	ag = B
	ah = P
r:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 1) != 0 {
		goto s
	}
	aJ = ag
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	ai = aJ
	R = ah
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	C = ai
x:
	cm = m.G1
	if C != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
	ao = C
B:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(x == 3) != 0 {
		goto C
	}
	aR = ao
D:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	s = aR
F:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	U = 2
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(x == 4) != 0 {
		goto I
	}
	y = h
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bU = U
L:
	aF = bU
d:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	B = b0
	O = b3
	h = b1
	af = b2
	goto j
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = L
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = I
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = K
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	m.StepsLeft = b
	return 0
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	x = ca
	goto l
m:
	m.StepsLeft = b - 1
	cc = Fn1409(m, B, O, h)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		I = B
		J = O
		K = af
		L = 0
		goto b
	}
	n = cc
	goto n
o:
	P = af
	goto p
q:
	if P != 0 {
		ai = B
		R = P
		goto v
	}
	Q = 2
	cg = base.B2i32(h == Q)
	if h == Q {
		aF = Q
		goto d
	}
	ag = cg
	ah = Q
	goto r
s:
	m.StepsLeft = b - 1
	ci = Fn7527(m, h, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cj = m.G1
	if cj == aI {
		I = ag
		J = n
		K = ah
		L = aI
		goto b
	}
	aJ = ci
	goto t
u:
	m.StepsLeft = b
	return 2
w:
	if n != 0 {
		s = ai
		goto F
	}
	C = base.B2i32(h != 2)
	goto x
y:
	aK = cm
	goto z
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(x == 2) != 0 {
		goto N
	}
	an = C
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	ao = an
	goto B
N:
	S = 0
	co = m.G1
	if co == 2 {
		goto Q
	}
	T = S
	ak = S
	aL = S
R:
	cw = m.G1
	if cw == 2 {
		goto S
	}
	aM = S
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	al = aL
V:
	cF = m.G1
	aN = 0
	if base.B2i32(cF == aN)|base.B2i32(aM == aN) != 0 {
		goto W
	}
	aP = T
X:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		I = C
		J = n
		K = R
		L = 2
		goto b
	}
	an = aQ
	goto O
Q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	cu = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	T = ct
	ak = cu
	aL = cv
	goto R
Z:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aO
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = T
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	aQ = 0
	goto e
S:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aM = cC
	goto T
U:
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	al = cE
	goto V
W:
	aO = 0
	m.StepsLeft = b - 1
	cG = Fn7551(m, al, T, ak, aO)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto Z
	}
	aP = cG
	goto X
Y:
	aQ = aP
	goto e
P:
	m.StepsLeft = b
	return an
C:
	m.StepsLeft = b - 1
	cV = Fn7527(m, h, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		I = ao
		J = n
		K = R
		L = 3
		goto b
	}
	aR = cV
	goto D
E:
	m.StepsLeft = b
	return h
G:
	U = R
	goto H
I:
	m.StepsLeft = b - 1
	c0 = Fn1379(m, s, n, h)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		I = s
		J = n
		K = U
		L = 4
		goto b
	}
	y = c0
	goto J
K:
	if y == 2 {
		aF = U
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ap <= V {
		goto aa
	}
	aS = y + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+112))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if c4&32 != 0 {
		goto ab
	}
	aT = aS
ac:
	g = aT + V
	t = ap - V
	k = 0
	if g == k {
		goto ad
	}
	W = c3 ^ -1
	if 23 <= uint32(t) {
		goto ae
	}
	av = W
	aw = g
	ac = t
af:
	if 8 <= uint32(ac) {
		goto ag
	}
	ad = av
	p = aw
	q = ac
ah:
	if q == 0 {
		r = ad
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ej = *(*int32)(unsafe.Add(a, uint32((ei^ad)&255<<2)+uint32(_consts[23])))
	az = ej ^ int32(uint32(ad)>>8)
	if q == 1 {
		r = az
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bR = 2
	el = *(*int32)(unsafe.Add(a, uint32((ek^az)&255<<(uint(bR)%32))+uint32(_consts[23])))
	aA = el ^ int32(uint32(az)>>8)
	if q == bR {
		r = aA
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	en = *(*int32)(unsafe.Add(a, uint32((em^aA)&255<<2)+uint32(_consts[23])))
	aB = en ^ int32(uint32(aA)>>8)
	if q == 3 {
		r = aB
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	ep = *(*int32)(unsafe.Add(a, uint32((eo^aB)&255<<2)+uint32(_consts[23])))
	aC = ep ^ int32(uint32(aB)>>8)
	if q == 4 {
		r = aC
		goto a
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	er = *(*int32)(unsafe.Add(a, uint32((eq^aC)&255<<2)+uint32(_consts[23])))
	aD = er ^ int32(uint32(aC)>>8)
	if q == 5 {
		r = aD
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	et = *(*int32)(unsafe.Add(a, uint32((es^aD)&255<<2)+uint32(_consts[23])))
	aE = et ^ int32(uint32(aD)>>8)
	if q == 6 {
		r = aE
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	ev = *(*int32)(unsafe.Add(a, uint32((eu^aE)&255<<2)+uint32(_consts[23])))
	r = ev ^ int32(uint32(aE)>>8)
a:
	bS = r ^ -1
ai:
	*(*int32)(unsafe.Add(a, uint32(s)+112)) = bS
	bT = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(s)+124)) = bT
	bU = y
	goto L
aa:
	bT = V - ap
	goto aj
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = c5
	goto ac
ad:
	bS = 0
	goto ai
ae:
	if g&3 == 0 {
		z = W
		u = g
		A = t
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c7 = *(*int32)(unsafe.Add(a, uint32((c6^W)&255<<2)+uint32(_consts[23])))
	aq = c7 ^ int32(uint32(W)>>8)
	aU = 1
	aV = g + aU
	aW = t - aU
	if aW == 0 {
		goto f
	}
	if aV&3 == 0 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ar = 2
	c9 = *(*int32)(unsafe.Add(a, uint32((c8^aq)&255<<(uint(ar)%32))+uint32(_consts[23])))
	as = c9 ^ int32(uint32(aq)>>8)
	aX = g + ar
	aY = t - ar
	if aY == 0 {
		goto g
	}
	if aX&3 == 0 {
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	db = *(*int32)(unsafe.Add(a, uint32((da^as)&255<<2)+uint32(_consts[23])))
	at = db ^ int32(uint32(as)>>8)
	aZ = 3
	a0 = g + aZ
	a1 = t - aZ
	if a1 == 0 {
		goto h
	}
	if a0&3 == 0 {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dd = *(*int32)(unsafe.Add(a, uint32((dc^at)&255<<2)+uint32(_consts[23])))
	a2 = 4
	z = dd ^ int32(uint32(at)>>8)
	u = g + a2
	A = t - a2
c:
	au = base.I32_div_u_s(A, int32(20))
	a3 = au - 1
	if a3 == 0 {
		goto ak
	}
	a4 = z
	v = u
	a5 = k
	a6 = k
	a7 = k
	a8 = k
	a9 = a3
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	X = de ^ a4
	D = 22
	f = 1020
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(D)%32))&f)+uint32(_consts[24])))
	E = 14
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(E)%32))&f)+uint32(_consts[25])))
	F = 6
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(F)%32))&f)+uint32(_consts[26])))
	G = 255
	H = 2
	di = *(*int32)(unsafe.Add(a, uint32(X&G<<(uint(H)%32))+uint32(_consts[27])))
	ba = df ^ (dg ^ (dh ^ di))
	dj = *(*int32)(unsafe.Add(a, uint32(v+16)))
	Y = dj ^ a8
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(D)%32))&f)+uint32(_consts[24])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(E)%32))&f)+uint32(_consts[25])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(F)%32))&f)+uint32(_consts[26])))
	dn = *(*int32)(unsafe.Add(a, uint32(Y&G<<(uint(H)%32))+uint32(_consts[27])))
	bb = dk ^ (dl ^ (dm ^ dn))
	do = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Z = do ^ a7
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(D)%32))&f)+uint32(_consts[24])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&f)+uint32(_consts[25])))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&f)+uint32(_consts[26])))
	ds = *(*int32)(unsafe.Add(a, uint32(Z&G<<(uint(H)%32))+uint32(_consts[27])))
	bc = dp ^ (dq ^ (dr ^ ds))
	dt = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aa = dt ^ a5
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(D)%32))&f)+uint32(_consts[24])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&f)+uint32(_consts[25])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&f)+uint32(_consts[26])))
	dx = *(*int32)(unsafe.Add(a, uint32(aa&G<<(uint(H)%32))+uint32(_consts[27])))
	bd = du ^ (dv ^ (dw ^ dx))
	dy = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ab = dy ^ a6
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(D)%32))&f)+uint32(_consts[24])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&f)+uint32(_consts[25])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&f)+uint32(_consts[26])))
	dC = *(*int32)(unsafe.Add(a, uint32(ab&G<<(uint(H)%32))+uint32(_consts[27])))
	be = dz ^ (dA ^ (dB ^ dC))
	bf = a9 - 1
	if bf != 0 {
		a4 = ba
		v = v + 20
		a5 = bd
		a6 = be
		a7 = bc
		a8 = bb
		a9 = bf
		goto al
	}
	bg = 20
	bh = ba
	w = u + au*bg - bg
	bi = bd
	bj = be
	bk = bc
	bl = bb
am:
	dD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = dH ^ bh
	c = 8
	d = 255
	e = 2
	dI = *(*int32)(unsafe.Add(a, uint32(bm&d<<(uint(e)%32))+uint32(_consts[23])))
	bn = int32(uint32(bm)>>(uint(c)%32)) ^ dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bn&d<<(uint(e)%32))+uint32(_consts[23])))
	bo = int32(uint32(bn)>>(uint(c)%32)) ^ dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bo&d<<(uint(e)%32))+uint32(_consts[23])))
	bp = int32(uint32(bo)>>(uint(c)%32)) ^ dK
	dL = *(*int32)(unsafe.Add(a, uint32(bp&d<<(uint(e)%32))+uint32(_consts[23])))
	bq = dG ^ (dL ^ bj) ^ int32(uint32(bp)>>(uint(c)%32))
	dM = *(*int32)(unsafe.Add(a, uint32(bq&d<<(uint(e)%32))+uint32(_consts[23])))
	br = int32(uint32(bq)>>(uint(c)%32)) ^ dM
	dN = *(*int32)(unsafe.Add(a, uint32(br&d<<(uint(e)%32))+uint32(_consts[23])))
	bs = int32(uint32(br)>>(uint(c)%32)) ^ dN
	dO = *(*int32)(unsafe.Add(a, uint32(bs&d<<(uint(e)%32))+uint32(_consts[23])))
	bt = int32(uint32(bs)>>(uint(c)%32)) ^ dO
	dP = *(*int32)(unsafe.Add(a, uint32(bt&d<<(uint(e)%32))+uint32(_consts[23])))
	bu = dF ^ (dP ^ bi) ^ int32(uint32(bt)>>(uint(c)%32))
	dQ = *(*int32)(unsafe.Add(a, uint32(bu&d<<(uint(e)%32))+uint32(_consts[23])))
	bv = int32(uint32(bu)>>(uint(c)%32)) ^ dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bv&d<<(uint(e)%32))+uint32(_consts[23])))
	bw = int32(uint32(bv)>>(uint(c)%32)) ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(bw&d<<(uint(e)%32))+uint32(_consts[23])))
	bx = int32(uint32(bw)>>(uint(c)%32)) ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(bx&d<<(uint(e)%32))+uint32(_consts[23])))
	by = dE ^ (dT ^ bk) ^ int32(uint32(bx)>>(uint(c)%32))
	dU = *(*int32)(unsafe.Add(a, uint32(by&d<<(uint(e)%32))+uint32(_consts[23])))
	bz = int32(uint32(by)>>(uint(c)%32)) ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(bz&d<<(uint(e)%32))+uint32(_consts[23])))
	bA = int32(uint32(bz)>>(uint(c)%32)) ^ dV
	dW = *(*int32)(unsafe.Add(a, uint32(bA&d<<(uint(e)%32))+uint32(_consts[23])))
	bB = int32(uint32(bA)>>(uint(c)%32)) ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(bB&d<<(uint(e)%32))+uint32(_consts[23])))
	bC = dD ^ (dX ^ bl) ^ int32(uint32(bB)>>(uint(c)%32))
	dY = *(*int32)(unsafe.Add(a, uint32(bC&d<<(uint(e)%32))+uint32(_consts[23])))
	bD = int32(uint32(bC)>>(uint(c)%32)) ^ dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bD&d<<(uint(e)%32))+uint32(_consts[23])))
	bE = int32(uint32(bD)>>(uint(c)%32)) ^ dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bE&d<<(uint(e)%32))+uint32(_consts[23])))
	bF = int32(uint32(bE)>>(uint(c)%32)) ^ d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bF&d<<(uint(e)%32))+uint32(_consts[23])))
	av = int32(uint32(bF)>>(uint(c)%32)) ^ d1
	aw = w + 20
	ac = A + au*-20
	goto af
f:
	z = aq
	u = aV
	A = aW
	goto c
g:
	z = as
	u = aX
	A = aY
	goto c
h:
	z = at
	u = a0
	A = a1
	goto c
ak:
	bh = z
	w = u
	bi = k
	bj = k
	bk = k
	bl = k
	goto am
ag:
	ax = av
	i = aw
	bG = ac
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	o = 255
	l = 2
	d3 = *(*int32)(unsafe.Add(a, uint32((d2^ax)&o<<(uint(l)%32))+uint32(_consts[23])))
	j = 8
	bH = d3 ^ int32(uint32(ax)>>(uint(j)%32))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	d5 = *(*int32)(unsafe.Add(a, uint32((d4^bH)&o<<(uint(l)%32))+uint32(_consts[23])))
	bI = int32(uint32(bH)>>(uint(j)%32)) ^ d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	d7 = *(*int32)(unsafe.Add(a, uint32((d6^bI)&o<<(uint(l)%32))+uint32(_consts[23])))
	bJ = int32(uint32(bI)>>(uint(j)%32)) ^ d7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	d9 = *(*int32)(unsafe.Add(a, uint32((d8^bJ)&o<<(uint(l)%32))+uint32(_consts[23])))
	bK = int32(uint32(bJ)>>(uint(j)%32)) ^ d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	eb = *(*int32)(unsafe.Add(a, uint32((ea^bK)&o<<(uint(l)%32))+uint32(_consts[23])))
	bL = int32(uint32(bK)>>(uint(j)%32)) ^ eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	ed = *(*int32)(unsafe.Add(a, uint32((ec^bL)&o<<(uint(l)%32))+uint32(_consts[23])))
	bM = int32(uint32(bL)>>(uint(j)%32)) ^ ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	ef = *(*int32)(unsafe.Add(a, uint32((ee^bM)&o<<(uint(l)%32))+uint32(_consts[23])))
	bN = int32(uint32(bM)>>(uint(j)%32)) ^ ef
	bO = 7
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(i+bO))))
	eh = *(*int32)(unsafe.Add(a, uint32((eg^bN)&o<<(uint(l)%32))+uint32(_consts[23])))
	bP = int32(uint32(bN)>>(uint(j)%32)) ^ eh
	bQ = i + j
	ay = bG - j
	if uint32(bO) < uint32(ay) {
		ax = bP
		i = bQ
		bG = ay
		goto an
	}
	ad = bP
	p = bQ
	q = ay
	goto ah
M:
	m.StepsLeft = b
	return aF
}
func Fn1436(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ay, az, aA, aB, aC, l, aD, aE, aF, aG, aH, d, W, f, I int32
	var g, aI, aJ, aK, aL, aM, aN, aO, h, aP, aQ, w, aR, X, aS, aT int32
	var aU, aV, aW, Y, aX, aY, x, J, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var Z, a7, a8, aa, a9, ba, bb, bc, bd, be, bf, ab, bg, bh, bi, ac int32
	var bj, K, bk, ad, y, e, bl, ae, af, bm, ag, ah, z, L, i, bn int32
	var A, N, O, bo, ai, bp, bq, B, br, aj, ak, C, al, am, an, D int32
	var P, bs, Q, bt, bu, bv, bw, bx, R, by, bz, bA, c, ao, ap, bB int32
	var bC, bD, bE, bF, bG, bH, aq, bI, bJ, ar, S, E, bK, bL, bM, as int32
	var bN, bO, F, T, bP, bQ, bR, bS, bT, bU, bV, bW, bX, U, bY, bZ int32
	var b0, b1, b2, j, G, n, o, b3, b4, H, b5, b6, b7, at, au, av int32
	var aw, b8, b9, V, ca, cb, cc, p, q, r, s, t, u, cd, ce, cf int32
	var cg, ch, ci, v, cj, ck, cl int32
	var ax int64
	k = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	d = l0
	W = k
	f = k
	I = k
	g = k
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	h = k
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	w = W
j:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(h == X) != 0 {
		goto k
	}
	K = w
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	y = K
	e = I
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	z = y
	L = f
	i = g
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	O = L
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	B = O
v:
	br = m.G1
	if br == 0 {
		goto w
	}
	D = d
	P = z
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	j = D
	G = P
	n = B
	o = i
b:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	H = G
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	at = j
	au = H
	av = n
	aw = o
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	V = at
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aD
	W = aH
	f = aE
	I = aF
	g = aG
	goto f
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = u
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = b
	return 0
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = aO
	goto h
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	w = aQ
	goto j
k:
	aS = m.G1
	if aS == 2 {
		goto M
	}
	x = d
	J = w
N:
	aZ = m.G1
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(aZ == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
	aa = x
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		p = d
		q = w
		r = f
		s = I
		t = g
		u = 0
		goto a
	}
	K = ac
	goto l
M:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = aX
	J = aY
	goto N
T:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	ac = 0
	goto c
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a7 = Fn8484(m, x, J, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto T
	}
	aa = a7
	goto R
S:
	ac = aa
	goto c
m:
	if K&-3 != 0 {
		goto U
	}
	ad = 17923732
V:
	y = base.B2i32(d == 0)
	e = ad
	goto n
U:
	ad = 17923668
	goto V
o:
	if y != 0 {
		j = d
		G = y
		n = f
		o = g
		goto b
	}
	ae = d & 3
	if ae != 0 {
		j = d
		G = ae
		n = f
		o = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = base.B2i32(af&31 != 12)
	if af&31 != 12 {
		j = d
		G = bm
		n = f
		o = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = ag & -2
	z = ah
	L = ah
	i = ag
	goto p
q:
	A = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == e {
		B = A
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if N != 0 {
		A = N
		goto W
	}
	O = N
	goto r
s:
	m.StepsLeft = b - 1
	Fn4018(m, z, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bp = m.G1
	if bp == ai {
		p = d
		q = z
		r = O
		s = e
		t = i
		u = ai
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = d + 20
	ak = i & 1
	if ak == 0 {
		goto X
	}
	am = aj
	an = ak
Y:
	D = am
	P = an
	goto x
X:
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = base.B2i32(C == 0)
	if C == 0 {
		at = C
		au = al
		av = B
		aw = i
		goto G
	}
	am = C
	an = al
	goto Y
y:
	Q = 0
	bt = m.G1
	if bt == 2 {
		goto Z
	}
	c = D
	ao = Q
	ap = Q
aa:
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	aq = Q
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	ar = ao
	S = ap
ae:
	E = ar
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto ag
	}
ah:
	bM = m.G1
	as = 0
	if base.B2i32(bM == as)|base.B2i32(aq == as) != 0 {
		goto ai
	}
aj:
	bO = m.G1
	if bO == 0 {
		goto ak
	}
al:
	bR = m.G1
	if bR == 0 {
		goto am
	}
d:
	b1 = m.G1
	if b1 == 1 {
		p = D
		q = P
		r = B
		s = e
		t = i
		u = 2
		goto a
	}
	goto z
Z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = by
	ao = bz
	ap = bA
	goto aa
an:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	goto d
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aq = bH
	goto ac
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = bJ
	S = c + 8
	goto ae
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bL == E+8 {
		goto ao
	}
ap:
	goto ah
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn1415(m, E)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto an
	}
	goto aj
ak:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F == S {
		goto al
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	E = T
	goto af
am:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	goto d
A:
	m.StepsLeft = b
	return 2
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	H = b4
	goto C
D:
	m.StepsLeft = b - 1
	Fn4019(m, j, H)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		p = j
		q = H
		r = n
		s = e
		t = o
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	V = b9
	goto I
J:
	m.StepsLeft = b - 1
	Fn3992(m, V, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		p = V
		q = au
		r = av
		s = e
		t = aw
		u = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, al, am, an, ao, ap, k, aq, ar, as, at, au, c, P, e, F int32
	var f, av, aw, ax, ay, az, aA, aB, g, aC, aD, v, aE, Q, aF, aG int32
	var aH, aI, aJ, R, aK, aL, w, G, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var S, aU, aV, T, aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V int32
	var a6, H, a7, W, x, d, a8, X, Y, a9, Z, aa, y, I, h, ba int32
	var z, J, K, bb, ab, bc, bd, A, be, ac, ad, B, ae, af, ag, C int32
	var L, bf, bg, bh, N, bi, i, D, l, n, bj, bk, E, bl, bm, bn int32
	var ah, ai, aj, ak, bo, bp, O, bq, br, bs, o, p, q, r, s, t int32
	var bt, bu, bv, bw, bx, by, u, bz, bA, bB int32
	j = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	c = l0
	P = j
	e = j
	F = j
	f = j
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	g = j
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	v = P
i:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(g == Q) != 0 {
		goto j
	}
	H = v
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	x = H
	d = F
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	y = x
	I = e
	h = f
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	K = I
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = K
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	C = c
	L = y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	N = C
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	i = N
	D = L
	l = A
	n = h
b:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	E = D
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ah = i
	ai = E
	aj = l
	ak = n
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	O = ah
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aq
	P = au
	e = ar
	F = as
	f = at
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = t
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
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
	g = aB
	goto g
h:
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	v = aD
	goto i
j:
	aF = m.G1
	if aF == 2 {
		goto L
	}
	w = c
	G = v
M:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto N
	}
	S = 0
O:
	if base.B2i32(aM == 0)|base.B2i32(S == 0) != 0 {
		goto P
	}
	T = w
Q:
	aW = m.G1
	if aW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		o = c
		p = v
		q = e
		r = F
		s = f
		t = 0
		goto a
	}
	H = V
	goto k
L:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	w = aK
	G = aL
	goto M
S:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	V = 0
	goto c
N:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	S = aT
	goto O
P:
	m.StepsLeft = b - 1
	aU = Fn8484(m, w, G, 2)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto S
	}
	T = aU
	goto Q
R:
	V = T
	goto c
l:
	if H&-3 != 0 {
		goto T
	}
	W = 17923732
U:
	x = base.B2i32(c == 0)
	d = W
	goto m
T:
	W = 17923668
	goto U
n:
	if x != 0 {
		i = c
		D = x
		l = e
		n = f
		goto b
	}
	X = c & 3
	if X != 0 {
		i = c
		D = X
		l = e
		n = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(Y&31 != 12)
	if Y&31 != 12 {
		i = c
		D = a9
		l = e
		n = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	y = aa
	I = aa
	h = Z
	goto o
p:
	z = I
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == d {
		A = z
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if J != 0 {
		z = J
		goto V
	}
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	Fn4018(m, y, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		o = c
		p = y
		q = K
		r = d
		s = h
		t = ab
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = c + 20
	ad = h & 1
	if ad == 0 {
		goto W
	}
	af = ac
	ag = ad
X:
	C = af
	L = ag
	goto w
W:
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(B == 0)
	if B == 0 {
		ah = B
		ai = ae
		aj = A
		ak = h
		goto F
	}
	af = B
	ag = ae
	goto X
x:
	m.StepsLeft = b - 1
	bg = Fn1428(m, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = C
		p = L
		q = A
		r = d
		s = h
		t = 2
		goto a
	}
	N = bg
	goto y
z:
	m.StepsLeft = b
	return N
A:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	E = bk
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, i, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = E
		q = l
		r = d
		s = n
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	O = bp
	goto H
I:
	m.StepsLeft = b - 1
	Fn3992(m, O, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = O
		p = ai
		q = aj
		r = d
		s = ak
		t = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, al, am, an, ao, ap, k, aq, ar, as, at, au, c, P, e, F int32
	var f, av, aw, ax, ay, az, aA, aB, g, aC, aD, v, aE, Q, aF, aG int32
	var aH, aI, aJ, R, aK, aL, w, G, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var S, aU, aV, T, aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V int32
	var a6, H, a7, W, x, d, a8, X, Y, a9, Z, aa, y, I, h, ba int32
	var z, J, K, bb, ab, bc, bd, A, be, ac, ad, B, ae, af, ag, C int32
	var L, bf, bg, bh, N, bi, i, D, l, n, bj, bk, E, bl, bm, bn int32
	var ah, ai, aj, ak, bo, bp, O, bq, br, bs, o, p, q, r, s, t int32
	var bt, bu, bv, bw, bx, by, u, bz, bA, bB int32
	j = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	c = l0
	P = j
	e = j
	F = j
	f = j
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	g = j
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	v = P
i:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(g == Q) != 0 {
		goto j
	}
	H = v
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	x = H
	d = F
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	y = x
	I = e
	h = f
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	K = I
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = K
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	C = c
	L = y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	N = C
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	i = N
	D = L
	l = A
	n = h
b:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	E = D
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ah = i
	ai = E
	aj = l
	ak = n
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	O = ah
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aq
	P = au
	e = ar
	F = as
	f = at
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = t
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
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
	g = aB
	goto g
h:
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	v = aD
	goto i
j:
	aF = m.G1
	if aF == 2 {
		goto L
	}
	w = c
	G = v
M:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto N
	}
	S = 0
O:
	if base.B2i32(aM == 0)|base.B2i32(S == 0) != 0 {
		goto P
	}
	T = w
Q:
	aW = m.G1
	if aW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		o = c
		p = v
		q = e
		r = F
		s = f
		t = 0
		goto a
	}
	H = V
	goto k
L:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	w = aK
	G = aL
	goto M
S:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	V = 0
	goto c
N:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	S = aT
	goto O
P:
	m.StepsLeft = b - 1
	aU = Fn8484(m, w, G, 2)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto S
	}
	T = aU
	goto Q
R:
	V = T
	goto c
l:
	if H&-3 != 0 {
		goto T
	}
	W = 17923732
U:
	x = base.B2i32(c == 0)
	d = W
	goto m
T:
	W = 17923668
	goto U
n:
	if x != 0 {
		i = c
		D = x
		l = e
		n = f
		goto b
	}
	X = c & 3
	if X != 0 {
		i = c
		D = X
		l = e
		n = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(Y&31 != 12)
	if Y&31 != 12 {
		i = c
		D = a9
		l = e
		n = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	y = aa
	I = aa
	h = Z
	goto o
p:
	z = I
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == d {
		A = z
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if J != 0 {
		z = J
		goto V
	}
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	Fn4018(m, y, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		o = c
		p = y
		q = K
		r = d
		s = h
		t = ab
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = c + 20
	ad = h & 1
	if ad == 0 {
		goto W
	}
	af = ac
	ag = ad
X:
	C = af
	L = ag
	goto w
W:
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(B == 0)
	if B == 0 {
		ah = B
		ai = ae
		aj = A
		ak = h
		goto F
	}
	af = B
	ag = ae
	goto X
x:
	m.StepsLeft = b - 1
	bg = Fn1429(m, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = C
		p = L
		q = A
		r = d
		s = h
		t = 2
		goto a
	}
	N = bg
	goto y
z:
	m.StepsLeft = b
	return N
A:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	E = bk
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, i, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = E
		q = l
		r = d
		s = n
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	O = bp
	goto H
I:
	m.StepsLeft = b - 1
	Fn3992(m, O, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = O
		p = ai
		q = aj
		r = d
		s = ak
		t = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1564(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, c, C, r int32
	var v, s, D, at, au, av, aw, ax, ay, az, d, aA, J, aB, aC, e int32
	var aD, aE, w, aF, K, aG, aH, aI, aJ, aK, L, aL, aM, x, N, aN int32
	var aO, aP, aQ, aR, aS, aT, O, aU, aV, E, aW, P, aX, aY, Q, aZ int32
	var a0, a1, a2, a3, a4, a5, R, a6, a7, a8, S, T, a9, f, ba, bb int32
	var y, bc, U, V, W, i, X, t, bd, be, bf, z, bg, bh, bi, A int32
	var bj, bk, bl, bm, Y, B, Z, aa, ab, ac, ad, ae, F, G, bn, bo int32
	var u, bp, af, bq, ag, br, bs, H, bt, I, bu, bv, bw, ah, bx, j int32
	var k, l, n, o, p, by, bz, bA, bB, bC, bD, q, bE, bF, bG int32
	_ = bk
	g = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	c = l0
	C = g
	r = g
	v = g
	s = g
	D = g
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	d = g
f:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(d == J) != 0 {
		goto g
	}
	e = D
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	w = C
j:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
	f = v
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	y = w
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	V = y
	W = s
p:
	i = V
	X = r
	t = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto r
	}
	z = X
s:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	A = z
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	ab = i
	ac = A
	ad = t
y:
	ae = ab
	F = ac
	G = ad
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	u = ae
B:
	bp = m.G1
	if u != 0 {
		goto C
	}
	af = 1
D:
	if af != 0 {
		goto E
	}
	I = u
F:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
	ah = c
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	C = as
	r = ao
	v = ap
	s = aq
	D = ar
	goto d
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = b
	return 0
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d = az
	goto f
g:
	m.StepsLeft = b - 1
	aB = Fn1566(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		j = C
		k = r
		l = v
		n = s
		o = D
		p = 0
		goto a
	}
	e = aB
	goto h
i:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aE
	goto j
k:
	K = 0
	aG = m.G1
	if aG == 2 {
		goto J
	}
	x = w
	N = K
K:
	aN = m.G1
	if aN == 2 {
		goto L
	}
	O = K
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
	E = N
O:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(O == P) != 0 {
		goto P
	}
	Q = x
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 1
	a9 = m.G1
	if a9 == T {
		j = w
		k = r
		l = v
		n = s
		o = e
		p = T
		goto a
	}
	f = S
	goto l
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = aL
	N = aM
	goto K
S:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = x
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	S = 0
	goto b
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = aT
	goto M
N:
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	E = aV
	goto O
P:
	m.StepsLeft = b - 1
	aX = Fn3062(m, E, x)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto S
	}
	Q = aX
	goto Q
R:
	S = Q
	goto b
m:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = base.B2i32(bb <= 0)
	goto n
o:
	if y != 0 {
		ae = y
		F = r
		G = s
		goto z
	}
	U = 0
	V = U
	W = U
	goto p
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be+i)))
	z = bf
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn1577(m, z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = i
		k = z
		l = f
		n = t
		o = e
		p = 2
		goto a
	}
	A = bh
	goto u
v:
	m.StepsLeft = b - 1
	bk = Fn3076(m, f, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		j = i
		k = A
		l = f
		n = t
		o = e
		p = 3
		goto a
	}
	goto w
x:
	Y = i + 4
	B = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = base.B2i32(B < Z)
	if B < Z {
		i = Y
		X = aa
		t = B
		goto q
	}
	ab = Y
	ac = aa
	ad = B
	goto y
A:
	bo = *(*int32)(unsafe.Add(a, _consts[30]))
	u = bo
	goto B
C:
	af = bp
	goto D
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	H = u
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	I = H
	goto F
T:
	ag = 4
	m.StepsLeft = b - 1
	br = Fn7938(m, 16833777, ag)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = u
		k = F
		l = f
		n = G
		o = e
		p = ag
		goto a
	}
	H = br
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[30])) = H
	goto W
G:
	m.StepsLeft = b - 1
	bv = Fn8769(m, e, I, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = I
		k = F
		l = f
		n = G
		o = e
		p = 5
		goto a
	}
	ah = bv
	goto H
I:
	m.StepsLeft = b
	return ah
}
func Fn1714(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ap, aq, ar, as, at, i, au, av, aw, ax, d, j, O, P, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, n, o, aG, p, aH, Q, R, q int32
	var y, aI, S, aJ, z, e, A, aK, B, T, U, V, f, aL, aM, W int32
	var k, aN, aO, aP, aQ, g, C, X, aR, aS, aT, r, s, aU, D, aV int32
	var E, aW, F, aX, aY, aZ, a0, a1, Y, a2, a3, b, t, a4, a5, a6 int32
	var a7, a8, a9, ba, Z, bb, bc, u, aa, bd, be, ab, v, bf, ac, bg int32
	var G, H, I, bh, ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, br int32
	var af, bs, bt, bu, J, ag, bv, ah, ai, bw, bx, aj, ak, al, am, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG int32
	var bH, K, bI, an, bJ, h, L, ao int64
	var N float64
	_ = aQ
	w = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	j = l1
	O = w
	P = w
	K = 0
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	x = w
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	n = O
	o = P
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	q = j
	y = o
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	z = q
	e = n
	A = y
c:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	C = z
	X = A
	L = K
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	r = e
	s = X
t:
	aU = m.G1
	if aU|s == 0 {
		goto u
	}
	E = C
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	ah = E
x:
	ai = ah
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
d:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = au
	j = ax
	O = av
	P = aw
	K = bH
	goto h
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = c
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto j
k:
	n = 17929144
	o = base.B2i32(d == 0)
	goto l
m:
	if o != 0 {
		z = j
		e = n
		A = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if p == 0 {
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	if !(uint32(aH) <= uint32(j)) {
		Q = j * 40
		z = Q
		e = p + Q
		A = p
		goto c
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 25
	q = R
	y = p
	goto n
o:
	m.StepsLeft = c - 1
	Fn1731(m, q, 25)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		aj = q
		ak = n
		al = y
		ao = K
		am = 0
		goto e
	}
	goto p
q:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	T = 0
	U = base.B2i32(B&36 == T)
	if U == T {
		goto C
	}
	V = 0
	f = base.B2i32(B&8 == V)
	if f == V {
		goto D
	}
	an = 0
	if B&18 == 0 {
		g = f
		h = an
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		g = f
		h = an
		goto a
	}
	aM = m.G0
	W = 16
	k = aM - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = c - 1
	aQ = Fn1837(m, aN, k+8, aO, aP)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + W
	g = f
	h = bJ
a:
	C = base.B2i32(d == 0)
	X = g
	L = h
	goto r
C:
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	g = U
	h = bI
	goto a
D:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto E
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto F
	}
	g = f
	h = base.I64_trunc_sat_f64_s(N)
	goto a
E:
	g = f
	h = int64(-9223372036854775807 - 1)
	goto a
F:
	g = f
	h = 9223372036854775807
	goto a
s:
	if C != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aT
	s = aS
	goto t
u:
	D = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if aV == D {
		ai = D
		goto y
	}
	E = D
	goto v
w:
	F = 0
	aX = m.G1
	if aX == 2 {
		goto G
	}
	b = r
	t = s
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	Z = F
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	u = F
	aa = F
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	I = t
N:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(Z == ad) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	ae = I
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bv = m.G1
	if bv == ag {
		aj = E
		ak = r
		al = s
		ao = L
		am = ag
		goto e
	}
	ah = J
	goto x
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = a2
	t = a3
	goto H
T:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	J = 0
	goto b
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Z = ba
	goto J
K:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	u = bc
	aa = base.B2i32(t == 3082)
	goto L
M:
	if aa|u&255 == 0 {
		ae = t
		goto R
	}
	be = base.B2i32(u&255 == 0)
	if u&255 == 0 {
		H = be
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ab != 0 {
		H = ab
		goto f
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(v)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	if ac == v {
		goto U
	}
	G = v
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(G)
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	I = H
	goto N
U:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	G = bg
	goto V
O:
	m.StepsLeft = c - 1
	Fn1731(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	goto P
Q:
	J = 7
	goto b
S:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = ae & bl
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	goto d
A:
	m.StepsLeft = c
	return L
}
func Fn1717(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ap, aq, ar, as, at, i, au, av, aw, ax, d, j, O, P, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, n, o, aG, p, aH, Q, R, q int32
	var y, aI, S, aJ, z, e, A, aK, B, T, U, V, f, aL, aM, W int32
	var k, aN, aO, aP, aQ, g, C, X, aR, aS, aT, r, s, aU, D, aV int32
	var E, aW, F, aX, aY, aZ, a0, a1, Y, a2, a3, b, t, a4, a5, a6 int32
	var a7, a8, a9, ba, Z, bb, bc, u, aa, bd, be, ab, v, bf, ac, bg int32
	var G, H, I, bh, ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, br int32
	var af, bs, bt, bu, J, ag, bv, ah, ai, bw, bx, aj, ak, al, am, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG int32
	var bH, K, bI, an, bJ, h, L, ao int64
	var N float64
	_ = aQ
	w = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	j = l1
	O = w
	P = w
	K = 0
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	x = w
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	n = O
	o = P
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	q = j
	y = o
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	z = q
	e = n
	A = y
c:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	C = z
	X = A
	L = K
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	r = e
	s = X
t:
	aU = m.G1
	if aU|s == 0 {
		goto u
	}
	E = C
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	ah = E
x:
	ai = ah
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
d:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = au
	j = ax
	O = av
	P = aw
	K = bH
	goto h
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = c
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto j
k:
	n = 17929144
	o = base.B2i32(d == 0)
	goto l
m:
	if o != 0 {
		z = j
		e = n
		A = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if p == 0 {
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	if !(uint32(aH) <= uint32(j)) {
		Q = j * 40
		z = Q
		e = p + Q
		A = p
		goto c
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 25
	q = R
	y = p
	goto n
o:
	m.StepsLeft = c - 1
	Fn1731(m, q, 25)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		aj = q
		ak = n
		al = y
		ao = K
		am = 0
		goto e
	}
	goto p
q:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	T = 0
	U = base.B2i32(B&36 == T)
	if U == T {
		goto C
	}
	V = 0
	f = base.B2i32(B&8 == V)
	if f == V {
		goto D
	}
	an = 0
	if B&18 == 0 {
		g = f
		h = an
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		g = f
		h = an
		goto a
	}
	aM = m.G0
	W = 16
	k = aM - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = c - 1
	aQ = Fn1837(m, aN, k+8, aO, aP)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + W
	g = f
	h = bJ
a:
	C = base.B2i32(d == 0)
	X = g
	L = h
	goto r
C:
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	g = U
	h = bI
	goto a
D:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto E
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto F
	}
	g = f
	h = base.I64_trunc_sat_f64_s(N)
	goto a
E:
	g = f
	h = int64(-9223372036854775807 - 1)
	goto a
F:
	g = f
	h = 9223372036854775807
	goto a
s:
	if C != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aT
	s = aS
	goto t
u:
	D = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if aV == D {
		ai = D
		goto y
	}
	E = D
	goto v
w:
	F = 0
	aX = m.G1
	if aX == 2 {
		goto G
	}
	b = r
	t = s
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	Z = F
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	u = F
	aa = F
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	I = t
N:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(Z == ad) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	ae = I
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bv = m.G1
	if bv == ag {
		aj = E
		ak = r
		al = s
		ao = L
		am = ag
		goto e
	}
	ah = J
	goto x
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = a2
	t = a3
	goto H
T:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	J = 0
	goto b
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Z = ba
	goto J
K:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	u = bc
	aa = base.B2i32(t == 3082)
	goto L
M:
	if aa|u&255 == 0 {
		ae = t
		goto R
	}
	be = base.B2i32(u&255 == 0)
	if u&255 == 0 {
		H = be
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ab != 0 {
		H = ab
		goto f
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(v)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	if ac == v {
		goto U
	}
	G = v
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(G)
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	I = H
	goto N
U:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	G = bg
	goto V
O:
	m.StepsLeft = c - 1
	Fn1731(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	goto P
Q:
	J = 7
	goto b
S:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = ae & bl
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	goto d
A:
	m.StepsLeft = c
	return base.I32_wrap_i64(L)
}
func Fn1719(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, o, ae, af, ag, ah, d, G, H, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, f, ar, K, p, k, as int32
	var l, at, L, w, au, N, av, aw, ax, O, ay, g, az, aA, aB, x int32
	var aC, y, aD, z, aE, aF, aG, aH, aI, P, aJ, aK, c, q, aL, aM int32
	var aN, aO, aP, aQ, aR, Q, aS, aT, r, R, aU, aV, S, s, aW, T int32
	var aX, A, B, C, aY, U, aZ, a0, V, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, W, a9, ba, bb, D, bc, X, t, bd, be, bf, Y, E, bg, u int32
	var bh, bi, bj, bk, bl, F, bm, h, i, j, bn, bo, bp, bq, br, bs int32
	var v, bt, bu, bv int32
	var bw int64
	n = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	d = l0
	G = n
	H = n
	I = n
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = n
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	f = H
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	p = G
	k = I
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	l = p
n:
	at = m.G1
	if l != 0 {
		goto o
	}
	L = 1
p:
	w = 0
	au = m.G1
	if base.B2i32(au == w)|base.B2i32(e == w) != 0 {
		goto q
	}
	N = w
r:
	if N != 0 {
		goto s
	}
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	g = l
v:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aB = m.G1
	if aB|g == 0 {
		goto y
	}
	y = d
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	X = y
B:
	t = X
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		F = t
		goto c
	}
	Y = t
	E = g
F:
	bg = m.G1
	if bg != 0 {
		goto G
	}
	u = 21
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	F = u
c:
	bm = m.G1
	if bm == 0 {
		goto O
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
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ae
	G = ah
	H = af
	I = ag
	goto f
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = j
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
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
	e = ao
	goto h
i:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	f = J
	goto j
k:
	if d != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(d)))
		p = base.B2i32(K == 0)
		k = K
		goto l
	}
	F = 0
	goto c
m:
	if p != 0 {
		Y = d
		E = p
		goto F
	}
	bw = *(*int64)(unsafe.Add(a, uint32(d)+136))
	l = base.B2i32(bw <= 0)
	goto n
o:
	L = at
	goto p
q:
	N = L
	goto r
s:
	m.StepsLeft = b - 1
	Fn1721(m, k, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = d
		i = l
		j = 0
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn1722(m, d)
	a = m.M
	b = m.StepsLeft
	O = 1
	ay = m.G1
	if ay == O {
		h = d
		i = l
		j = O
		goto a
	}
	g = ax
	goto v
w:
	m.StepsLeft = b - 1
	Fn1660(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = d
		i = g
		j = 2
		goto a
	}
	goto x
y:
	x = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if aC == x {
		t = x
		goto C
	}
	y = x
	goto z
A:
	z = 0
	aE = m.G1
	if aE == 2 {
		goto P
	}
	c = k
	q = g
Q:
	aL = m.G1
	if aL == 2 {
		goto R
	}
	Q = z
S:
	aS = m.G1
	if aS == 0 {
		goto T
	}
	r = z
	R = z
U:
	aU = m.G1
	if aU == 0 {
		goto V
	}
	C = q
W:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(Q == U) != 0 {
		goto X
	}
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	V = C
aa:
	a1 = m.G1
	if a1 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		h = y
		i = g
		j = 3
		goto a
	}
	X = D
	goto B
P:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = aJ
	q = aK
	goto Q
ac:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	D = 0
	goto b
R:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Q = aR
	goto S
T:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	r = aT
	R = base.B2i32(q == 3082)
	goto U
V:
	if R|r&255 == 0 {
		V = q
		goto aa
	}
	aV = base.B2i32(r&255 == 0)
	if r&255 == 0 {
		B = aV
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if S != 0 {
		B = S
		goto d
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(s)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+328))
	T = aW - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = T
	if T == s {
		goto ad
	}
	A = s
ae:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(A)
	B = A
d:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	C = B
	goto W
ad:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	A = aX
	goto ae
X:
	m.StepsLeft = b - 1
	Fn1731(m, c, 7)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto ac
	}
	goto Y
Z:
	D = 7
	goto b
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	D = V & a2
	goto b
D:
	m.StepsLeft = b - 1
	Fn1735(m, k)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		h = t
		i = g
		j = 4
		goto a
	}
	goto E
G:
	u = Y
	goto H
I:
	m.StepsLeft = b - 1
	Fn1657(m, 21, 16792109, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		h = u
		i = E
		j = 5
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 94981
	*(*int32)(unsafe.Add(a, uint32(f))) = 16871380
	goto L
M:
	m.StepsLeft = b - 1
	Fn1657(m, 21, 16912874, f)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = u
		i = E
		j = 6
		goto a
	}
	goto N
O:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, U, V, W, X, Y, h, Z, aa, ab, ac, ad, d, i, C, D int32
	var E, ae, af, ag, ah, ai, aj, ak, l, al, F, G, s, t, u, am int32
	var H, I, v, n, e, an, J, ao, o, b, ap, aq, ar, as, K, at int32
	var au, av, p, aw, L, N, ax, ay, f, az, aA, O, g, aB, q, aC int32
	var P, aD, aE, r, aF, Q, aG, aH, R, w, S, aI, aJ, aK, T, x int32
	var aL, y, z, A, B, aM, aN, aO, aP, aQ, aR, j, aS, aT, aU int32
	k = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	d = l0
	i = l1
	C = k
	D = k
	E = k
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	l = k
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	s = C
	t = D
	u = E
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	v = s
	n = t
	e = u
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	o = v
	b = n
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	p = o
q:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(l == L) != 0 {
		goto r
	}
	f = p
s:
	az = m.G1
	if az == 0 {
		goto t
	}
u:
	g = f
b:
	aB = m.G1
	if aB == 0 {
		goto v
	}
w:
	q = g
c:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	r = i
y:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
C:
	R = r
	w = q
	S = b
D:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	aK = m.G1
	if aK != 0 {
		goto G
	}
	T = 0
H:
	x = T
d:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = Z
	i = ad
	C = aa
	D = ab
	E = ac
	goto g
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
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
	l = ak
	goto i
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	G = 0
	s = G
	t = F
	u = base.B2i32(F == G)
	goto k
l:
	if u != 0 {
		x = s
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	v = I
	n = base.B2i32(t != 2)
	e = H
	goto m
n:
	if n != 0 {
		R = i
		w = v
		S = n
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)+44))
	o = ao
	b = J
	goto o
p:
	if o != 0 {
		g = o
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ar != 2 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	at = base.B2i32(K != 1)
	if K == 1 {
		au = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(au)
		q = at
		goto c
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	p = av
	goto q
r:
	N = 1
	m.StepsLeft = c - 1
	ax = Fn1769(m, b, p, N)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == N {
		y = i
		z = p
		A = b
		B = 0
		goto a
	}
	f = ax
	goto s
t:
	switch f&255 - 10 {
	case 0, 3:
	default:
		g = f
		goto b
	}
	aA = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f != 0 {
		goto J
	}
	O = 1155
K:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	goto u
J:
	O = 1154
	goto K
v:
	if i != 0 {
		q = g
		goto c
	}
	if g != 0 {
		x = g
		goto d
	}
	goto w
x:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(P)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD - P
	aE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	r = aE
	goto y
z:
	m.StepsLeft = c - 1
	Fn1772(m, r)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aG = m.G1
	if aG == Q {
		y = r
		z = q
		A = b
		B = Q
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	goto C
E:
	m.StepsLeft = c - 1
	Fn1773(m, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = R
		z = w
		A = S
		B = 2
		goto a
	}
	goto F
G:
	T = w
	goto H
I:
	m.StepsLeft = c
	return x
}
func Fn1782(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, I, J, K, L, N, l, O, P, Q, b, t, u, R, S, T int32
	var U, V, W, X, f, Y, v, n, w, Z, x, y, d, aa, ab, ac int32
	var o, ad, ae, z, af, A, ag, e, ah, B, ai, C, aj, ak, al, am int32
	var g, an, ao, h, ap, aq, D, ar, p, as, at, au, av, aw, E, F int32
	var G, ax, ay, i, az, aA, j, aB, H, aC, aD, q, r, aE, aF, aG int32
	var aH, aI, aJ, s, aK, aL, aM int32
	_, _ = at, av
	k = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	b = l0
	t = k
	u = k
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	f = k
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	n = t
	w = u
h:
	Z = m.G1
	if n != 0 {
		goto i
	}
	x = 1
j:
	if x != 0 {
		goto k
	}
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = O
	t = Q
	u = P
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = r
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = c
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+516))
	n = base.B2i32(v == 0)
	w = v
	goto h
i:
	x = Z
	goto j
k:
	y = n
	d = w
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = m.G1
	if aa == 0 {
		goto p
	}
	o = y
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	e = o
s:
	ah = m.G1
	if e != 0 {
		goto t
	}
	B = 1
u:
	if B != 0 {
		goto v
	}
w:
	al = m.G1
	if al == 0 {
		goto x
	}
	g = e
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	h = g
A:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	p = h
C:
	as = m.G1
	if as == 0 {
		goto D
	}
	F = p
E:
	G = F
F:
	ax = m.G1
	if ax == 0 {
		goto G
	}
	i = G
H:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	j = i
b:
	aB = m.G1
	if aB == 0 {
		goto K
	}
L:
	goto l
p:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+380))
	o = base.B2i32(uint32(ac) <= uint32(d))
	goto q
r:
	if o != 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ae) <= uint32(d) {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(af)) {
		A = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		j = A
		goto b
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+552))
	e = base.B2i32(ag == 0)
	goto s
N:
	z = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	j = z
	goto b
t:
	B = ah
	goto u
v:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(f == C) != 0 {
		goto O
	}
P:
	ak = m.G1
	if ak == 0 {
		j = e
		goto b
	}
	goto w
O:
	m.StepsLeft = c - 1
	Fn1662(m, b, d)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		q = e
		r = 0
		goto a
	}
	goto P
x:
	am = *(*int32)(unsafe.Add(a, _consts[31]))
	g = base.B2i32(am == 0)
	goto y
z:
	if g != 0 {
		G = g
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	h = ao
	goto A
B:
	m.StepsLeft = c - 1
	aq = m.T0[h].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	D = 1
	ar = m.G1
	if ar == D {
		q = h
		r = D
		goto a
	}
	p = aq
	goto C
D:
	at = 18698216
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = au - p
	av = 18698252
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	E = aw - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = E
	F = E
	goto E
G:
	ay = *(*int32)(unsafe.Add(a, _consts[35]))
	i = ay
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		q = i
		r = 2
		goto a
	}
	goto J
K:
	H = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if H != 0 {
		y = j
		d = H
		goto o
	}
	goto L
m:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 0
	goto n
}
func Fn1784(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, h, I, J, K, L, c, r, v, w, N int32
	var O, P, Q, R, S, T, f, U, e, V, x, W, X, d, i, s int32
	var Y, y, Z, aa, g, ab, ac, ad, ae, af, ag, ah, ai, z, aj, ak int32
	var al, am, j, an, ao, k, ap, aq, ar, t, as, at, au, av, aw, A int32
	var B, C, ax, ay, u, az, aA, l, n, o, aB, aC, aD, aE, aF, aG int32
	var p, aH, aI, aJ int32
	_, _ = at, av
	q = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	c = l0
	r = l1
	v = q
	w = q
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	f = q
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	d = r
	i = v
	s = w
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(f == y) != 0 {
		goto j
	}
k:
	aa = m.G1
	if aa != 0 {
		goto l
	}
	g = base.B2i32(c == 0)
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
o:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
c:
	al = m.G1
	if al == 0 {
		goto s
	}
	j = c
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	k = j
v:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	t = k
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	B = t
z:
	C = B
A:
	ax = m.G1
	if ax == 0 {
		goto B
	}
	u = C
C:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = I
	r = L
	v = J
	w = K
	goto e
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = o
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	m.StepsLeft = b
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	f = T
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if e == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = e
	i = X
	s = W
	goto i
j:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		l = c
		n = i
		o = 0
		goto b
	}
	goto k
l:
	g = i
	goto m
n:
	if g != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ac) <= uint32(d) {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ad) <= uint32(d) {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(af)) {
		ag = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ag
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		m.StepsLeft = b
		return
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if ah == 0 {
		goto c
	}
	goto o
F:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn1662(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = 1
	aj = m.G1
	if aj == z {
		l = c
		n = g
		o = z
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return
s:
	am = *(*int32)(unsafe.Add(a, _consts[31]))
	j = base.B2i32(am == 0)
	goto t
u:
	if j != 0 {
		C = j
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	k = ao
	goto v
w:
	m.StepsLeft = b - 1
	aq = m.T0[k].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		l = k
		n = g
		o = 2
		goto b
	}
	t = aq
	goto x
y:
	at = 18698216
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = au - t
	av = 18698252
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	A = aw - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = A
	B = A
	goto z
B:
	ay = *(*int32)(unsafe.Add(a, _consts[35]))
	u = ay
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		l = u
		n = g
		o = 3
		goto b
	}
	goto a
	goto a
}
func Fn1822(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, aC, aD, aE, aF, aG, i, aH, aI, aJ, aK, aL, e, g, Z, aa int32
	var B, aM, aN, aO, aP, aQ, aR, aS, p, aT, q, r, aU, j, aV, ab int32
	var ac, ad, ae, af, s, C, D, aW, ag, aX, E, b, F, t, aY, ah int32
	var G, f, aZ, a0, a1, ai, aj, ak, al, H, I, J, a2, a3, a4, a5 int32
	var a6, a7, am, a8, a9, u, v, ba, bb, bc, bd, be, bf, bg, bh, an int32
	var bi, bj, ao, bk, bl, bm, bn, bo, bp, bq, br, ap, bs, bt, bu, K int32
	var aq, bv, ar, k, l, h, bw, L, bx, by, bz, w, x, bA, N, bB int32
	var O, bC, P, bD, bE, bF, bG, bH, as, bI, bJ, c, y, bK, bL, bM int32
	var bN, bO, bP, bQ, at, bR, bS, z, au, bT, bU, av, A, bV, aw, bW int32
	var Q, R, S, bX, ax, bY, bZ, ay, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var az, b8, b9, ca, T, cb, aA, aB, cc, cd, U, V, W, X, Y, ce int32
	var cf, cg, ch, ci, cj, n, ck, cl, cm int32
	o = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	e = l0
	g = l1
	Z = o
	aa = o
	B = o
j:
	aM = m.G1
	if aM == 2 {
		goto k
	}
	p = o
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	q = Z
	r = aa
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	s = g
	C = r
	D = B
p:
	aW = m.G1
	ag = 0
	if base.B2i32(aW == ag)|base.B2i32(p == ag) != 0 {
		goto q
	}
r:
	E = s
	b = q
	F = C
	t = D
e:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	G = E
	f = F
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	I = G
	J = f
v:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	ar = I
x:
	k = b
	l = J
	h = ar
a:
	bw = m.G1
	if bw != 0 {
		goto y
	}
	L = base.B2i32(e == 0)
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	w = L
	x = t
B:
	bA = m.G1
	if bA|x == 0 {
		goto C
	}
	O = l
D:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	aA = O
F:
	aB = aA
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
f:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aH
	g = aL
	Z = aI
	aa = aJ
	B = aK
	goto j
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = Y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = X
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = d
	return 0
k:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	p = aS
	goto l
m:
	q = 17929144
	r = base.B2i32(e == 0)
	goto n
o:
	if r != 0 {
		E = g
		b = q
		F = r
		t = B
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+120))
	aV = base.B2i32(j == 0)
	if j == 0 {
		ae = aV
		goto g
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	ac = base.B2i32(uint32(ab) <= uint32(g))
	if uint32(ab) <= uint32(g) {
		ae = ac
		goto g
	}
	ad = g * 40
	E = ad
	b = j + ad
	F = j
	t = ac
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = 25
	s = af
	C = j
	D = ae
	goto p
q:
	m.StepsLeft = d - 1
	Fn1731(m, s, 25)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		U = s
		V = q
		W = C
		X = D
		Y = 0
		goto b
	}
	goto r
s:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	G = base.B2i32(ah&2 == 0)
	f = ah
	goto t
u:
	if G != 0 {
		goto J
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if a0 == 1 {
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = b
		l = f
		h = a1
		goto a
	}
J:
	if f&16 != 0 {
		goto K
	}
	al = 0
	H = f & 1
	if H != 0 {
		k = b
		l = H
		h = al
		goto a
	}
	I = al
	J = H
	goto v
K:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = base.B2i32(f&1024 == 0)
	if f&1024 == 0 {
		k = b
		l = aj
		h = ai
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ak
	l = aj
	h = ak + ai
	goto a
w:
	a3 = m.G1
	if a3 == 2 {
		goto L
	}
	u = b
	v = 1
M:
	ba = m.G1
	bb = m.G1
	if bb == 2 {
		goto N
	}
	an = 0
O:
	if base.B2i32(ba == 0)|base.B2i32(an == 0) != 0 {
		goto P
	}
	ao = v
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	bv = m.G1
	if bv == aq {
		U = I
		V = b
		W = J
		X = t
		Y = aq
		goto b
	}
	ar = K
	goto x
L:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = a8
	v = a9
	goto M
S:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = v
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	K = 0
	goto c
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	an = bh
	goto O
P:
	m.StepsLeft = d - 1
	bi = Fn1676(m, u, v)
	a = m.M
	d = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto S
	}
	ao = bi
	goto Q
R:
	if ao != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
		K = bl
		goto c
	}
	K = 0
	goto c
y:
	L = k
	goto z
A:
	if L != 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bz
	x = by
	goto B
C:
	N = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	if bB == N {
		aB = N
		goto G
	}
	O = N
	goto D
E:
	P = 0
	bD = m.G1
	if bD == 2 {
		goto T
	}
	c = w
	y = x
U:
	bK = m.G1
	if bK == 2 {
		goto V
	}
	at = P
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	z = P
	au = P
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	S = y
aa:
	bX = m.G1
	ax = 0
	if base.B2i32(bX == ax)|base.B2i32(at == ax) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	ay = S
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		U = h
		V = w
		W = O
		X = x
		Y = 2
		goto b
	}
	aA = T
	goto F
T:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c = bI
	y = bJ
	goto U
ag:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(az))) = c
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	T = 0
	goto d
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	at = bQ
	goto W
X:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	z = bS
	au = base.B2i32(y == 3082)
	goto Y
Z:
	if au|z&255 == 0 {
		ay = y
		goto ae
	}
	bU = base.B2i32(z&255 == 0)
	if z&255 == 0 {
		R = bU
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if av != 0 {
		R = av
		goto h
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = A
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(A)
	bV = *(*int32)(unsafe.Add(a, uint32(c)+328))
	aw = bV - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aw
	if aw == A {
		goto ah
	}
	Q = A
ai:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(Q)
	R = Q
h:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	S = R
	goto aa
ah:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	Q = bW
	goto ai
ab:
	m.StepsLeft = d - 1
	Fn1731(m, c, 7)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ag
	}
	goto ac
ad:
	T = 7
	goto d
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	T = ay & b1
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	goto f
I:
	m.StepsLeft = d
	return h
}
func Fn1835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aH, aI, aJ, aK, aL, q, aM, aN, aO, aP, c, C, ad, ae, aQ int32
	var aR, aS, aT, aU, aV, aW, af, aX, aY, D, r, s, aZ, ag, a0, a1 int32
	var t, a2, u, ah, E, ai, F, G, aj, v, ak, al, H, I, J, am int32
	var an, e, K, w, g, j, ao, a3, L, N, k, h, x, a4, O, f int32
	var y, a5, P, Q, R, ap, aq, ar, as, n, S, at, a6, a7, au, l int32
	var av, z, T, U, V, a8, a9, W, aw, ax, X, ay, ba, Y, o, i int32
	var bb, bc, bd, be, bf, bg, bh, A, bi, bj, bk int32
	var d float64
	var p, az, Z, aA, aa, aB, ab, aC, aD, aE, aF, ac, aG int64
	B = 0
	aH = m.G1
	if aH == 2 {
		goto n
	}
	c = l0
	C = l1
	ad = B
	ae = B
o:
	aQ = m.G1
	if aQ == 2 {
		goto p
	}
	af = B
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	r = ad
	s = ae
s:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(af == ag) != 0 {
		goto t
	}
	t = r
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
n:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = aM
	C = aN
	ad = aO
	ae = aP
	goto o
x:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return
p:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	af = aW
	goto q
r:
	aY = m.G0
	D = aY - 16
	m.G0 = D
	r = D + 8
	s = D
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn1836(m, c, r)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto x
	}
	t = a0
	goto u
v:
	if t <= 0 {
		goto c
	}
	if t&16 != 0 {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(s)+8))
	if t&2 != 0 {
		goto d
	}
	if base.F64_lt(d, float64(-9.223372036854775e+18)) != 0 {
		p = int64(-9223372036854775807 - 1)
		goto e
	}
	if base.F64_gt(d, float64(9.223372036854775e+18)) != 0 {
		p = 9223372036854775807
		goto e
	}
	p = base.I64_trunc_sat_f64_s(d)
e:
	if base.F64_ne(d, float64(0)) != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = p
A:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	i = ba | 4
a:
	bb = i & 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bb)
c:
	m.G0 = s + 16
	goto w
d:
	*(*float64)(unsafe.Add(a, uint32(c))) = d
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	o = Y | 8
	if C == 0 {
		i = o
		goto a
	}
	if Y&32 == 0 {
		goto B
	}
C:
	i = Y&-3520 | 4
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ai = 0
	az = 0
	F = 1
	if E == F {
		goto D
	}
	G = 3 - E
	aj = ah & -2
	if aj <= G {
		I = G
		J = ai
		goto g
	}
	v = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	al = base.B2i32(ak != 0)
	if ak != 0 {
		I = v
		J = al
		goto g
	}
	H = v + 2
	if H < aj {
		v = H
		goto E
	}
	I = H
	J = al
g:
	am = 1
	an = I ^ am
	e = 2
	K = J
	w = u + E&am
F:
	g = u + an
	if uint32(g) <= uint32(w) {
		k = w
		h = F
		goto h
	}
	j = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[36]))))
	if a3&1 != 0 {
		goto H
	}
	switch ao - 43 {
	case 0:
		goto I
	default:
		N = j
	case 2:
		goto J
	}
i:
	k = N
	h = F
h:
	if uint32(g) <= uint32(k) {
		f = k
		goto j
	}
	x = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a4 != 48 {
		f = x
		goto j
	}
	O = x + e
	if uint32(O) < uint32(g) {
		x = O
		goto K
	}
	f = O
j:
	if uint32(g) <= uint32(f) {
		goto L
	}
	y = 0
	Z = az
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(y+f))))
	P = a5 - 48
	if uint32(P) <= 9 {
		goto N
	}
	R = y
	aa = Z
O:
	ap = base.B2i32(uint32(P) < 10)
	if 0 <= aa {
		aq = ap
		ar = R
		ab = aa
		goto k
	}
	if h != 0 {
		goto P
	}
	aB = int64(-9223372036854775807 - 1)
Q:
	as = ap
	n = R
	aD = aB
R:
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	if n != 0 {
		goto l
	}
	if k != f {
		goto l
	}
	l = -1
b:
	av = e * 19
	if uint32(n) < uint32(av) {
		X = l
		goto m
	}
	if uint32(av) < uint32(n) {
		goto S
	}
	z = 0
	T = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[37]))))
	a8 = base.B2i32(U != V)
	if a8 == 0 {
		goto U
	}
V:
	if U != V {
		goto W
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(f+e*18))))
	W = a9 - 56
X:
	if W < 0 {
		X = l
		goto m
	}
	if h != 0 {
		goto Y
	}
	aE = int64(-9223372036854775807 - 1)
Z:
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	if h != 0 {
		goto aa
	}
	aw = l
ab:
	if W != 0 {
		goto ac
	}
	ax = aw
ad:
	X = ax
m:
	ay = X
ae:
	if ay != 0 {
		goto d
	}
	goto A
y:
	if uint64(p-2251799813685248) < 18442240474082181120 {
		goto f
	}
	if base.I64_reinterpret_f64(d) != base.I64_reinterpret_f64(base.F64_convert_i64_s(p)) {
		goto f
	}
	goto z
D:
	an = ah
	e = 1
	K = ai
	w = u
	goto F
H:
	L = j + e
	if uint32(L) < uint32(g) {
		j = L
		goto G
	}
	N = L
	goto i
I:
	N = j + e
	goto i
J:
	k = j + e
	h = 0
	goto h
k:
	if h != 0 {
		goto af
	}
	aC = 0 - ab
ag:
	as = aq
	n = ar
	aD = aC
	goto R
L:
	aq = 1
	ar = 0
	ab = az
	goto k
N:
	aA = base.I64_extend_i32_u(P) + Z*10
	Q = y + e
	if uint32(f+Q) < uint32(g) {
		y = Q
		Z = aA
		goto M
	}
	R = Q
	aa = aA
	goto O
P:
	aB = 9223372036854775807
	goto Q
af:
	aC = ab
	goto ag
l:
	if as|K != 0 {
		l = K
		goto b
	}
	S = n + f
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[36]))))
	if a7&at == 0 {
		l = at
		goto b
	}
	au = S + e
	if uint32(au) < uint32(g) {
		S = au
		goto ah
	}
	l = 0
	goto b
S:
	if h != 0 {
		goto ai
	}
	aF = int64(-9223372036854775807 - 1)
aj:
	*(*int64)(unsafe.Add(a, uint32(c))) = aF
	ay = 2
	goto ae
U:
	if uint32(z) < 17 {
		z = z + 1
		T = T + e
		goto T
	}
	goto V
W:
	W = (base.I32_extend8_s(U) - base.I32_extend8_s(V)) * 10
	goto X
Y:
	aE = 9223372036854775807
	goto Z
aa:
	aw = 3
	goto ab
ac:
	ax = 2
	goto ad
ai:
	aF = 9223372036854775807
	goto aj
B:
	if base.F64_gt(base.F64_abs(d), float64(9.223372036854775e+18)) != 0 {
		i = o
		goto a
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		i = o
		goto a
	}
	ac = base.I64_trunc_sat_f64_s(d)
	if 18446744073709551613 < uint64(ac+9223372036854775807) {
		i = o
		goto a
	}
	aG = 0
	if base.B2i32(ac == aG)&base.B2i32(base.I64_reinterpret_f64(d) < aG) != 0 {
		i = o
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	goto C
}
func Fn1836(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, V, W, X, Y, Z, k, aa, ab, ac, ad, b, f, B, C, ae int32
	var af, ag, ah, ai, aj, ak, v, al, D, am, l, d, an, E, e, w int32
	var ao, ap, n, F, aq, G, x, H, ar, as, o, at, I, au, av, p int32
	var aw, q, ax, ay, az, J, K, g, r, aA, L, s, aB, t, aC, aD int32
	var N, y, z, aE, aF, aG, aH, O, P, A, aI, aJ, h, i, aK, aL int32
	var aM, aN, Q, aO, R, aP, S, T, U, aQ, aR, aS, aT, aU, aV, u int32
	var aW, aX, aY int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	f = l1
	B = j
	C = j
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	v = j
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	l = B
	d = C
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	e = l
	w = j
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	n = e
	F = w
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	x = n
	H = F
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	o = x
q:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(v == I) != 0 {
		goto r
	}
	p = o
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	J = p
	K = d
u:
	g = J
	r = K
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	L = g
	s = r
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	N = L
z:
	y = N
	z = s
b:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	O = z
B:
	P = y
	A = O
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	h = P
	i = A
a:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(v == 1) != 0 {
		goto G
	}
	R = b
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = aa
	f = ab
	B = ac
	C = ad
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = U
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = c
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != 0 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
		l = base.B2i32(am != 1)
		d = D
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c
	return 0
j:
	if l != 0 {
		h = l
		i = d
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e = E
	w = E & 512
	goto k
l:
	if w != 0 {
		P = e
		A = d
		goto C
	}
	ap = base.B2i32(e&24578 != 2)
	if e&24578 != 2 {
		h = e
		i = d
		goto a
	}
	n = base.B2i32(e&4096 == 0)
	F = ap
	goto m
n:
	if n != 0 {
		L = n
		s = d
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = G
	H = base.B2i32(G != 1146)
	goto o
p:
	if H != 0 {
		g = x
		r = d
		goto v
	}
	as = *(*int32)(unsafe.Add(a, _consts[32]))
	o = as
	goto q
r:
	m.StepsLeft = c - 1
	au = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		S = o
		T = d
		U = 0
		goto c
	}
	p = au
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint32(q+1) <= uint32(p)) {
		az = *(*int32)(unsafe.Add(a, uint32(b)+36))
		J = az
		K = q
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ax))) = uint8(ay)
	y = p
	z = q
	goto b
w:
	if g == 1147 {
		y = g
		z = r
		goto b
	}
	h = g
	i = r
	goto a
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aC <= t {
		h = t
		i = s
		goto a
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(t+s))) = uint8(aD)
	N = t
	goto z
A:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aG = aF | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = aH
	goto B
D:
	m.StepsLeft = c - 1
	aJ = Fn1918(m, A, f)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return aJ
E:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c
	return 0
G:
	m.StepsLeft = c - 1
	aN = Fn2038(m, b, f)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aO = m.G1
	if aO == Q {
		S = h
		T = i
		U = Q
		goto c
	}
	R = aN
	goto H
I:
	m.StepsLeft = c
	return R
}
func Fn2021(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, am, an, ao, ap, aq, f, ar, as, at, au, av, aw, ax, ay, c int32
	var B, C, r, D, s, t, u, az, aA, aB, aC, aD, aE, aF, v, aG int32
	var E, F, b, l, w, aH, aI, G, H, I, J, h, K, n, i, o int32
	var L, aJ, N, j, p, aK, O, aL, P, aM, aN, Q, aO, R, S, k int32
	var x, aP, T, q, U, V, W, X, Y, Z, aa, ab, ac, ad, aQ, aR int32
	var aS, aT, aU, aV, aW, y, z, A, aX, ae, aY, aZ, a0, a1, af, ag int32
	var ah, ai, aj, ak, al, a2, a3, a4, a5, a6, a7, g, a8, a9, ba int32
	var bb, bc, bd int64
	e = 0
	am = m.G1
	if am == 2 {
		goto b
	}
	c = l0
	B = e
	C = e
	r = e
	D = e
	s = e
	t = e
	u = e
c:
	az = m.G1
	if az == 2 {
		goto d
	}
	v = e
e:
	aG = m.G1
	if aG == 0 {
		goto f
	}
	b = B
	l = C
	w = D
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	H = l
	I = s
	J = t
i:
	h = H
	K = r
	n = w
	i = I
	o = J
	L = u
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	j = K
	p = L
l:
	aK = m.G1
	O = 0
	if j&base.B2i32(aK == O) == O {
		goto m
	}
	k = n
	x = i
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	V = h
	W = o
	X = p
p:
	Y = V
	Z = j
	aa = k
	ab = x
	ac = W
	ad = X
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	z = Y
	A = aa
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 32
	aq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c = ar
	B = as
	C = at
	r = ay
	D = au
	s = av
	t = aw
	u = ax
	goto c
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 32
	m.StepsLeft = d
	return 0
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = aF
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	b = E
	l = base.B2i32(F <= 0)
	w = F
	goto g
h:
	if l != 0 {
		Y = l
		Z = r
		aa = w
		ab = s
		ac = t
		ad = u
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	G = 0
	H = G
	I = aI
	J = G
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(h+i)))
	j = base.B2i32(N == 0)
	p = N
	goto l
m:
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(v == P) != 0 {
		goto w
	}
x:
	aN = m.G1
	if aN != 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(Q+h))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = Q
	S = aO
z:
	k = S
	x = R
	goto n
w:
	m.StepsLeft = d - 1
	Fn2022(m, b, p)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		af = h
		ag = j
		ah = n
		ai = i
		aj = o
		ak = p
		al = 0
		goto a
	}
	goto x
y:
	R = i
	S = n
	goto z
o:
	T = h + 4
	q = o + 1
	U = base.B2i32(q < k)
	if q < k {
		h = T
		K = j
		n = k
		i = x
		o = q
		L = U
		goto j
	}
	V = T
	W = q
	X = U
	goto p
r:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(y)+104)) = bd
	z = y
	A = b + 232
	goto s
t:
	m.StepsLeft = d - 1
	Fn2023(m, z, A, -1, 0)
	a = m.M
	d = m.StepsLeft
	ae = 1
	aY = m.G1
	if aY == ae {
		af = z
		ag = Z
		ah = A
		ai = ab
		aj = ac
		ak = ad
		al = ae
		goto a
	}
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = d
	return a1
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, aS, i int32
	var x, y, P, Q, aj, ak, z, aT, aU, aV, aW, aX, aY, aZ, n, a0 int32
	var al, am, A, o, a1, a2, B, a3, an, R, a4, a5, a6, a7, a8, S int32
	var a9, ba, bb, C, p, T, bc, bd, be, bf, bg, bh, bi, U, bj, ao int32
	var bk, bl, d, bm, bn, ap, bo, bp, bq, br, aq, ar, bs, bt, bu, bv int32
	var bw, bx, V, by, bz, bA, W, bB, X, bC, j, bD, as, bE, Y, q int32
	var bF, bG, r, bH, D, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, e int32
	var c, t, at, bR, bS, bT, bU, bV, bW, bX, E, bY, au, bZ, g, av int32
	var b0, b1, b2, b3, b4, aw, b5, b6, k, b7, ax, b8, ay, b9, ca, cb int32
	var F, az, cc, cd, ce, Z, aa, cf, aA, u, cg, aB, ab, ac, ad, ae int32
	var ch, ci, cj, ck, cl, cm, v, cn, co, cp, af, aC, cq, ag, cr, G int32
	var H, cs, ah, aD, l, I, J, ct, cu, cv, cw, cx, cy, cz, cA, K int32
	var L, N, O, cB, cC, cD, cE, cF, cG, h, cH, cI, cJ int32
	var cK, aE, ai, aF, cL int64
	w = 0
	aG = m.G1
	if aG == 2 {
		goto k
	}
	i = l0
	x = l1
	y = l2
	P = l3
	Q = l4
	aj = w
	ak = w
	z = w
l:
	aT = m.G1
	if aT == 2 {
		goto m
	}
	n = w
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	A = aj
	o = ak
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	B = x
r:
	a3 = m.G1
	an = 0
	if base.B2i32(a3 == an)|base.B2i32(n == an) != 0 {
		goto s
	}
	X = B
t:
	bC = m.G1
	if bC == 0 {
		l = X
		I = A
		J = z
		goto g
	}
	j = X
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	Y = A
	q = z
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	r = Y
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ag = j
A:
	cr = m.G1
	if cr == 0 {
		l = ag
		I = r
		J = q
		goto g
	}
	G = ag
	H = r
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
	aD = H
D:
	l = G
	I = aD
	J = q
g:
	ct = m.G1
	if ct == 0 {
		goto E
	}
F:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
b:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = aL
	x = aS
	y = aM
	P = aN
	Q = aO
	aj = aP
	ak = aQ
	z = aR
	goto l
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = O
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = N
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 32
	m.StepsLeft = b
	return 0
m:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	n = aZ
	goto n
o:
	al = m.G0
	am = al - 16
	m.G0 = am
	A = al
	o = am
	goto p
q:
	if x != 0 {
		j = x
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	B = a2
	goto r
s:
	R = 0
	a4 = m.G1
	if a4 == 2 {
		goto K
	}
	C = B
	p = R
	T = R
L:
	bc = m.G1
	if bc == 2 {
		goto M
	}
	U = R
N:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(U == ao) != 0 {
		goto O
	}
	d = T
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
R:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(U == 1) != 0 {
		goto S
	}
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
V:
	bq = m.G1
	if bq == 0 {
		goto W
	}
h:
	br = m.G1
	if br == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		K = B
		L = A
		N = z
		O = 0
		goto a
	}
	X = W
	goto t
K:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	C = a9
	p = bb
	T = ba
	goto L
i:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aq
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	W = 0
	goto c
M:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	U = bi
	goto N
O:
	m.StepsLeft = b - 1
	bk = Fn1683(m, C, 72)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aq = T
		ar = 0
		goto i
	}
	d = bk
	goto P
Q:
	if d != 0 {
		goto V
	}
	if p == 0 {
		goto h
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn1663(m, C, p)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bo = m.G1
	if bo == ap {
		aq = d
		ar = ap
		goto i
	}
	goto T
U:
	W = d
	goto c
W:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	goto h
X:
	W = d
	goto c
v:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = as
	q = base.B2i32(as < bE)
	goto w
x:
	if q != 0 {
		G = j
		H = Y
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	r = bG
	goto y
z:
	D = 0
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	e = r
	c = j
	t = D
	at = D
	aE = 0
Z:
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	E = D
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	g = at
	av = D
ad:
	b0 = m.G1
	if b0 == 0 {
		goto ae
	}
	ai = aE
af:
	b4 = m.G1
	aw = 0
	if base.B2i32(b4 == aw)|base.B2i32(E == aw) != 0 {
		goto ag
	}
	k = g
ah:
	b7 = m.G1
	if k != 0 {
		goto ai
	}
	ax = 1
aj:
	if ax == 0 {
		u = k
		goto ak
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
am:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto an
	}
	F = base.B2i32(t == 0)
ao:
	if F != 0 {
		goto ap
	}
	az = 1
aq:
	if az != 0 {
		goto ar
	}
as:
	ce = m.G1
	if ce == 0 {
		goto at
	}
	Z = F
	aa = k
j:
	cf = m.G1
	if cf != 0 {
		goto au
	}
	aA = Z
av:
	u = aA
ak:
	cg = m.G1
	if cg == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	cq = m.G1
	if cq == aC {
		K = j
		L = r
		N = q
		O = aC
		goto a
	}
	ag = af
	goto A
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cK = *(*int64)(unsafe.Add(a, uint32(s)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bN
	c = bQ
	t = bO
	at = bP
	aE = cK
	goto Z
e:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ae
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ai
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	af = 0
	goto d
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	E = bX
	goto ab
ac:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au << 1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+380))
	g = au<<5 | 8
	av = base.B2i32(uint32(bZ) <= uint32(c))
	goto ad
ae:
	if av != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(b1) <= uint32(c) {
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(c) < uint32(b2) {
		goto f
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	if uint32(g) <= uint32(b3) {
		Z = c
		aa = g
		goto j
	}
f:
	ai = base.I64_extend_i32_u(g)
	goto af
ax:
	if 129 <= uint32(g) {
		goto f
	}
	Z = c
	aa = g
	goto j
ag:
	m.StepsLeft = b - 1
	b5 = Fn1684(m, e, c, ai)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ac = c
		ad = g
		ae = 0
		goto e
	}
	k = b5
	goto ah
ai:
	ax = b7
	goto aj
al:
	m.StepsLeft = b - 1
	Fn1863(m, e, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	b9 = m.G1
	if b9 == ay {
		ac = c
		ad = k
		ae = ay
		goto e
	}
	goto am
an:
	F = c
	goto ao
ap:
	az = ca
	goto aq
ar:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(E == 2) != 0 {
		goto ay
	}
az:
	goto as
ay:
	m.StepsLeft = b - 1
	Fn1663(m, e, t)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ac = F
		ad = k
		ae = 2
		goto e
	}
	goto az
at:
	af = 0
	goto d
au:
	aA = aa
	goto av
aw:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	ab = u + aB<<4
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = t
	af = u
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	ah = H<<4 + G
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(ah+8))) = aF
	*(*int64)(unsafe.Add(a, uint32(ah+16))) = aF
	aD = ah
	goto D
E:
	if base.B2i32(P == 0)&base.B2i32(Q == -1) != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+201)))
	if cv != 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_rotl(cL, int64(32))
	goto F
G:
	m.StepsLeft = b - 1
	Fn1724(m, i, 16980503, o)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		K = l
		L = I
		N = J
		O = 2
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn2245(m, i, l, y)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		K = l
		L = I
		N = J
		O = 3
		goto a
	}
	goto I
J:
	m.G0 = o + 16
	m.StepsLeft = b
	return l
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, b, d, w, F int32
	var G, af, ag, ah, ai, aj, ak, al, g, am, H, an, n, h, ao, I int32
	var ap, J, o, aq, ar, x, as, p, at, K, i, au, L, N, O, j int32
	var av, aw, P, ax, e, Q, R, ay, y, az, aA, z, aB, A, aC, aD int32
	var k, S, B, C, aE, T, aF, aG, aH, aI, D, aJ, aK, E, aL, aM int32
	var aN, q, r, s, t, u, aO, aP, aQ, aR, aS, aT, l, aU, aV, aW int32
	var U int64
	_ = aM
	v = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	b = l0
	d = l1
	w = l2
	F = v
	G = v
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	g = v
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	n = F
	h = G
h:
	ao = m.G1
	if h != 0 {
		goto i
	}
	I = 1
j:
	if I != 0 {
		goto k
	}
	p = n
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	L = p
	N = h
n:
	O = L
	j = N
o:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = P
	Q = base.B2i32(P < ax)
q:
	if Q != 0 {
		goto r
	}
	R = 1
s:
	if R != 0 {
		goto t
	}
	A = d
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	S = e
w:
	B = A
	C = S
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	D = B
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	E = b
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
b:
	m.StepsLeft = c
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aa
	d = ae
	w = ab
	F = ac
	G = ad
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = al
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n = H
	h = base.B2i32(H < an)
	goto h
i:
	I = ao
	goto j
k:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(g == J) != 0 {
		goto F
	}
	x = n
G:
	as = m.G1
	if as == 0 {
		O = x
		j = h
		goto o
	}
	p = x
	goto l
F:
	o = 0
	m.StepsLeft = c - 1
	aq = Fn1857(m, b, 84, o, o, o)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		q = b
		r = d
		s = n
		t = h
		u = o
		goto a
	}
	x = aq
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = K + p*20
	U = 0
	*(*int64)(unsafe.Add(a, uint32(i)+1)) = U
	au = 84
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(i)+9)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	L = i
	N = K
	goto n
p:
	e = O
	Q = j
	goto q
r:
	R = av
	goto s
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	z = d
I:
	aB = m.G1
	if aB == 0 {
		B = z
		C = e
		goto x
	}
	A = z
	goto u
H:
	y = 1
	m.StepsLeft = c - 1
	az = Fn1857(m, b, 85, d, y, 0)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == y {
		q = b
		r = d
		s = e
		t = j
		u = y
		goto a
	}
	z = az
	goto I
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aD + e*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = 85
	S = k
	goto w
y:
	T = 1
	m.StepsLeft = c - 1
	Fn2426(m, b, T)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == T {
		q = b
		r = B
		s = C
		t = j
		u = 2
		goto a
	}
	goto z
A:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+83)))
	D = aI
	goto B
C:
	if D != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	E = aK
	goto D
E:
	m.StepsLeft = c - 1
	aM = Fn1800(m, E, w, -1, 0)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		q = E
		r = D
		s = C
		t = j
		u = 3
		goto a
	}
	goto b
	goto b
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, P, Q, R, S, T, f, U, V, W, X, Y, Z, c, d, s int32
	var A, B, z, aa, ab, ac, ad, ae, af, ag, g, ah, ai, C, aj, t int32
	var e, ak, al, u, am, v, an, D, ao, ap, E, aq, F, ar, w, as int32
	var at, G, au, H, av, j, I, aw, J, x, k, ax, K, ay, az, L int32
	var y, l, h, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, n, o int32
	var p, q, aJ, aK, aL, aM, aN, aO, i, aP, aQ, aR int32
	r = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	c = l0
	d = l1
	s = l2
	A = r
	B = r
	z = r
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = r
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	t = A
	e = B
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	u = t
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	v = u
n:
	an = m.G1
	D = 0
	if base.B2i32(an == D)|base.B2i32(g == D) != 0 {
		goto o
	}
	E = v
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	w = E
c:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	H = c
s:
	av = m.G1
	if av == 0 {
		goto b
	}
	j = H
	I = w
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	x = j
	k = I
d:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	L = d
w:
	y = x
	l = k
	h = L
x:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto y
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	N = aC
z:
	if N != 0 {
		goto A
	}
	O = 1
B:
	if O != 0 {
		goto C
	}
D:
	aF = m.G1
	if aF|h == 0 {
		goto b
	}
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
b:
	aI = m.G1
	if aI == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = U
	d = Z
	s = V
	A = W
	B = X
	z = Y
	goto f
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = q
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return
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
	ai = m.G0
	C = ai - 32
	m.G0 = C
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	t = base.B2i32(aj&128 == 0)
	e = C
	goto j
k:
	if t != 0 {
		j = c
		I = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1160
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1161
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(al)
	u = base.B2i32(d == 0)
	goto l
m:
	if u != 0 {
		w = u
		goto c
	}
	v = e + 4
	goto n
o:
	m.StepsLeft = b - 1
	ao = Fn1843(m, v, d)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		n = c
		o = d
		p = v
		q = 0
		goto a
	}
	E = ao
	goto p
q:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if F != 0 {
		w = F
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	x = c
	k = ar
	goto d
r:
	m.StepsLeft = b - 1
	at = Fn2466(m, c, d, s)
	a = m.M
	b = m.StepsLeft
	G = 1
	au = m.G1
	if au == G {
		n = c
		o = d
		p = w
		q = G
		goto a
	}
	H = at
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != 0 {
		x = j
		k = J
		goto d
	}
	y = j
	l = J
	h = 0
	goto x
v:
	K = 0
	m.StepsLeft = b - 1
	ay = Fn2310(m, k, d, K, K)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		n = x
		o = d
		p = k
		q = 2
		goto a
	}
	L = ay
	goto w
y:
	N = z
	goto z
A:
	O = aA
	goto B
C:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	goto D
H:
	m.StepsLeft = b - 1
	Fn2290(m, y, h, s)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		n = y
		o = h
		p = l
		q = 3
		goto a
	}
	goto I
E:
	m.StepsLeft = b - 1
	Fn1663(m, l, h)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		n = y
		o = h
		p = l
		q = 4
		goto a
	}
	goto b
F:
	m.G0 = e + 32
	goto G
}
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, ap, aq, ar int32
	var i, c, D, E, F, G, H, I, J, as, at, au, av, aw, ax, ay int32
	var K, az, aA, aB, v, w, aC, L, aD, N, aE, O, P, aF, Q, n int32
	var R, x, f, j, h, S, T, y, aG, U, o, k, aH, V, W, aI int32
	var X, Y, Z, aJ, aK, aa, ab, aL, aM, p, z, q, A, aN, ac, B int32
	var aO, aP, C, aQ, r, s, t, u, aR, ad, l, aS, aT, aU, aV, aW int32
	var aX, aY, e, aZ, a0, a1 int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	i = l0
	c = l1
	D = l2
	E = g
	F = g
	G = g
	H = g
	I = g
	J = g
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	K = g
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	v = E
	w = G
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	Q = v
	n = w
	R = I
	x = J
j:
	f = i
	j = D
	h = Q
	S = F
	T = H
	y = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto l
	}
	o = S
	k = T
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	p = f
	z = j
	q = h
	A = o
o:
	aN = m.G1
	ac = 0
	if base.B2i32(aN == ac)|base.B2i32(K == ac) != 0 {
		goto p
	}
	C = p
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	r = C
	s = z
	t = q
	u = A
b:
	aR = m.G1
	if aR == 0 {
		goto s
	}
t:
	l = n
a:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 36
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aj
	c = ar
	D = ak
	E = al
	F = am
	G = an
	H = ao
	I = ap
	J = aq
	goto d
v:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = B
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 36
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
	K = ay
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	v = aB
	w = 1
	goto h
i:
	if v != 0 {
		l = w
		goto a
	}
	L = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD != 168 {
		l = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if N&(aE|32) != 0 {
		l = L
		goto a
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if P <= 0 {
		l = O
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Q = aF
	n = O
	R = P
	x = N
	goto j
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	o = base.B2i32(U == c)
	k = U
	goto m
n:
	if o != 0 {
		r = f
		s = j
		t = h
		u = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = base.B2i32(V != W)
	if V != W {
		r = f
		s = j
		t = h
		u = aI
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(k)+32)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	Z = base.B2i32(X != Y)
	if X != Y {
		r = f
		s = j
		t = h
		u = Z
		goto b
	}
	if j != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x&-8388641 | 32
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK + 1
	aa = h + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	p = aM
	z = aa
	q = ab
	A = Z
	goto o
w:
	m.StepsLeft = b - 1
	aJ = Fn2391(m, k)
	a = m.M
	b = m.StepsLeft
	if aJ < 66 {
		l = n
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b
	return 1
p:
	B = 0
	m.StepsLeft = b - 1
	aO = Fn2310(m, p, q, B, B)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto v
	}
	C = aO
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	m.StepsLeft = b
	return 1
s:
	ad = y - 1
	if ad != 0 {
		f = r
		j = s
		h = t + 8
		S = u
		T = k
		y = ad
		goto k
	}
	goto t
u:
	m.StepsLeft = b
	return l
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, N, O, P, Q, n, R, S, T, U, e, f, d, B, V int32
	var W, X, Y, Z, aa, ab, g, ac, ad, C, u, h, ae, D, af, ag int32
	var E, ah, ai, c, aj, ak, o, al, v, am, an, F, ao, ap, p, aq int32
	var ar, q, as, at, au, w, av, aw, G, ax, ay, H, I, J, K, x int32
	var az, aA, r, aB, aC, aD, y, z, A, aE, aF, aG, i, j, k, l int32
	var aH, aI, aJ, aK, aL, aM, s, aN, aO, aP int32
	_, _ = aw, ax
	t = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	e = l0
	f = l1
	d = l2
	B = t
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	g = t
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	u = t
	h = B
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	D = u
j:
	af = m.G1
	if af == 0 {
		goto k
	}
l:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(g == E) != 0 {
		goto m
	}
	c = f
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	o = e
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	F = o
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	p = F
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	q = p
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	w = q
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	I = w
	J = d
z:
	K = I
	x = J
A:
	az = m.G1
	if az == 0 {
		goto B
	}
	r = K
C:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	aD = m.G1
	if aD == 0 {
		goto b
	}
	y = r
	z = c
	A = x
F:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
b:
	aG = m.G1
	if aG == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = R
	f = S
	d = T
	B = U
	goto d
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	m.StepsLeft = b
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = ab
	goto f
g:
	ad = m.G0
	C = ad - 16
	m.G0 = C
	u = base.B2i32(f <= 0)
	h = C
	goto h
i:
	if u != 0 {
		goto b
	}
	D = f & 1
	goto j
k:
	if D != 0 {
		y = e
		z = f
		A = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16890833
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn1688(m, 16800670, h)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		i = e
		j = f
		k = d
		l = 0
		goto a
	}
	c = ah
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	o = ak
	goto p
q:
	v = 1
	m.StepsLeft = b - 1
	am = Fn1728(m, o, c, -1, v, -1)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == v {
		i = o
		j = c
		k = d
		l = v
		goto a
	}
	F = am
	goto r
s:
	if c == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	p = base.B2i32(ap == 0)
	goto t
u:
	if p != 0 {
		K = p
		x = d
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	q = ar
	goto v
w:
	m.StepsLeft = b - 1
	at = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		i = q
		j = c
		k = d
		l = 2
		goto a
	}
	w = at
	goto x
y:
	aw = 18698216
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = G - w
	ax = 18698252
	ay = *(*int32)(unsafe.Add(a, _consts[34]))
	H = ay - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = H
	I = H
	J = G
	goto z
B:
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	r = aA
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = r
		j = c
		k = x
		l = 3
		goto a
	}
	goto E
G:
	m.StepsLeft = b - 1
	Fn2733(m, y, z, A, 2)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = y
		j = z
		k = A
		l = 4
		goto a
	}
	goto b
H:
	m.G0 = h + 16
	goto I
}
func Fn2877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, i, j, x int32
	var T, U, V, az, aA, aB, aC, aD, aE, aF, o, aG, aH, y, aI, z int32
	var b, aJ, aK, aL, p, k, A, aM, W, aN, X, aO, aP, B, aQ, Y int32
	var C, aR, D, q, aS, Z, aT, aU, aa, E, f, aV, aW, ab, aX, aY int32
	var F, aZ, G, a0, a1, a2, a3, a4, r, a5, a6, a7, d, ac, ad, a8 int32
	var a9, ba, bb, bc, bd, be, s, bf, ae, l, t, bg, af, bh, ag, bi int32
	var bj, H, bk, I, bl, bm, ah, bn, ai, e, bo, bp, bq, aj, br, bs int32
	var bt, bu, bv, ak, al, bw, bx, by, J, K, bz, bA, bB, bC, bD, bE int32
	var u, bF, bG, bH, L, bI, N, bJ, v, bK, bL, am, O, bM, bN, P int32
	var Q, R, S, bO, bP, bQ, bR, bS, bT, h, bU, bV, bW int32
	var bX, an, bY, w int64
	n = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	i = l0
	j = l1
	x = l2
	T = n
	U = n
	V = n
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	o = n
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	z = x
	b = T
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	p = z
	k = U
	A = V
n:
	aM = m.G1
	if k != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
	C = k
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	q = p
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	E = j
	f = q
x:
	aV = m.G1
	if aV == 0 {
		goto y
	}
	F = E
z:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	N = f
B:
	bJ = m.G1
	if bJ == 0 {
		O = N
		goto e
	}
	v = N
a:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	am = v
D:
	O = am
e:
	bM = m.G1
	if bM == 0 {
		goto E
	}
f:
	bN = m.G1
	if bN == 0 {
		goto F
	}
G:
	m.StepsLeft = c
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = at
	j = ay
	x = au
	T = av
	U = aw
	V = ax
	goto h
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = S
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = c
	return
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	o = aF
	goto j
k:
	aH = m.G0
	y = aH - 112
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = aI
	b = y
	goto l
m:
	if z != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[38]))
	p = 0
	k = aL
	A = aK
	goto n
o:
	W = aM
	goto p
q:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(o == X) != 0 {
		goto H
	}
	B = k
I:
	aQ = m.G1
	if B != 0 {
		goto J
	}
	Y = 1
K:
	if Y == 0 {
		O = p
		goto e
	}
	C = B
	goto r
H:
	m.StepsLeft = c - 1
	aO = Fn1667(m)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		P = j
		Q = p
		R = k
		S = 0
		goto b
	}
	B = aO
	goto I
J:
	Y = aQ
	goto K
s:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	q = b + 8
	goto t
u:
	m.StepsLeft = c - 1
	Fn1672(m, q, j, A)
	a = m.M
	c = m.StepsLeft
	Z = 1
	aT = m.G1
	if aT == Z {
		P = j
		Q = q
		R = C
		S = Z
		goto b
	}
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = base.B2i32(aa == 0)
	f = aa
	goto x
y:
	if E != 0 {
		v = f
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aW))) = uint8(ab)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aX == ab {
		v = f
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if aY&4 != 0 {
		v = f
		goto a
	}
	F = b + 8
	goto z
A:
	G = 0
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	d = F
	ac = G
	ad = G
	an = 0
M:
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	s = G
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	l = ac
	t = ad
	w = an
Q:
	bg = m.G1
	if t != 0 {
		goto R
	}
	af = 1
S:
	if af != 0 {
		goto T
	}
	I = l
U:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(s == 1) != 0 {
		goto V
	}
	ai = I
W:
	e = ai
X:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto Y
	}
	if e != 0 {
		goto Z
	}
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = base.B2i32(bv == 0)
aa:
	if ak != 0 {
		goto ab
	}
	al = 1
ac:
	if al != 0 {
		goto ad
	}
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		P = F
		Q = f
		R = C
		S = 2
		goto b
	}
	N = L
	goto B
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = a5
	ac = a7
	ad = a6
	an = bX
	goto M
d:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	L = 0
	goto c
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	s = be
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	l = ae
	t = base.B2i32(ae == 0)
	w = bY + 1
	goto Q
R:
	af = bg
	goto S
T:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(s == ag) != 0 {
		goto ag
	}
	H = l
ah:
	bk = m.G1
	if bk == 0 {
		e = H
		goto X
	}
	I = H
	goto U
ag:
	m.StepsLeft = c - 1
	bi = Fn1683(m, l, w)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		J = l
		K = 0
		goto d
	}
	H = bi
	goto ah
V:
	m.StepsLeft = c - 1
	bm = Fn1668(m, w)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bn = m.G1
	if bn == ah {
		J = I
		K = ah
		goto d
	}
	ai = bm
	goto W
Y:
	ak = t
	goto aa
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = bq + 1
	if aj != 0 {
		goto ai
	}
aj:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bt = bs | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	L = e
	goto c
ai:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, e, br, aj)
	goto aj
ab:
	al = bo
	goto ac
ad:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 2) != 0 {
		goto ak
	}
al:
	goto ae
ak:
	m.StepsLeft = c - 1
	Fn1679(m, d)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		J = e
		K = 2
		goto d
	}
	goto al
af:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	L = e
	goto c
C:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bL
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	goto f
F:
	m.G0 = b + 112
	goto G
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, F, G, H, I, J, g, K, L, N, O, o, d, p, x, P int32
	var Q, R, S, T, U, V, k, W, X, Y, Z, l, c, aa, ab, h int32
	var ac, y, ad, z, ae, af, ag, ah, e, ai, q, aj, ak, al, am, A int32
	var an, ao, i, ap, B, aq, r, ar, as, at, C, n, au, av, aw, s int32
	var t, D, ax, ay, az, u, v, aA, aB, aC, aD, aE, aF, j, aG, aH int32
	var aI int32
	var aJ, f, E, aK int64
	w = 0
	F = m.G1
	if F == 2 {
		goto e
	}
	o = l0
	d = l1
	p = l2
	f = l3
	x = w
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	k = w
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	l = p
	c = x
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	h = l
l:
	ac = m.G1
	if h != 0 {
		goto m
	}
	y = 1
n:
	if y != 0 {
		goto o
	}
p:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	e = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
u:
	i = e
a:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	r = i
w:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	C = r
y:
	n = C
z:
	au = m.G1
	if au == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = K
	d = O
	p = L
	f = aJ
	x = N
	goto f
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = v
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 24
	m.StepsLeft = b
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto h
i:
	X = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	l = base.B2i32(p == 0)
	c = Z
	goto j
k:
	if l != 0 {
		r = l
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = ab
	goto l
m:
	y = ac
	goto n
o:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(k == z) != 0 {
		goto B
	}
C:
	af = m.G1
	if af == 0 {
		i = h
		goto a
	}
	goto p
B:
	m.StepsLeft = b - 1
	Fn2892(m, c, f)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = h
		v = 0
		goto c
	}
	goto C
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = ah
	goto b
r:
	q = 1
	m.StepsLeft = b - 1
	Fn2893(m, e, c, q, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == q {
		u = e
		v = q
		goto c
	}
	goto s
t:
	al = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if al != 0 {
		i = e
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if am != 0 {
		i = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	E = *(*int64)(unsafe.Add(a, uint32(c+ao*104)+168))
	if base.B2i32(A == 0)&base.B2i32(f <= E) != 0 {
		i = e
		goto a
	}
	if A == 0 {
		goto b
	}
	if f < E {
		goto b
	}
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+44))
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = 0
	n = aq
	goto z
x:
	m.StepsLeft = b - 1
	as = Fn2894(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		u = r
		v = 2
		goto c
	}
	C = as
	goto y
A:
	if n != 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	s = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+68))
	if ay == 0 {
		goto D
	}
E:
	aK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(D == 0)
	m.StepsLeft = b
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b
	return n
D:
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = az
	goto E
}
func Fn3126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, N, O, P, Q, g, R, S, T, U, V, W, d, n, x int32
	var y, z, A, X, Y, Z, aa, ab, ac, ad, k, ae, E, af, ag, e int32
	var ah, F, ai, B, G, aj, C, ak, o, f, h, l, al, am, H, an int32
	var c, ao, ap, aq, I, p, ar, as, at, au, av, J, D, aw, ax, ay int32
	var K, q, r, s, t, u, v, w, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	j = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	d = l0
	n = l1
	x = j
	y = j
	z = j
	A = j
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	k = j
e:
	ae = m.G1
	E = 0
	if base.B2i32(ae == E)|base.B2i32(k == E) != 0 {
		goto f
	}
	e = x
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	o = n
	f = y
	h = z
	l = A
i:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	c = o
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	p = d
m:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 2) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	D = p
q:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(k == 3) != 0 {
		goto r
	}
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 24
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = R
	n = W
	x = S
	y = T
	z = U
	A = V
	goto c
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = w
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	m.StepsLeft = b
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = ad
	goto e
f:
	m.StepsLeft = b - 1
	af = Fn6093(m, n, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		q = d
		r = n
		s = x
		t = y
		u = z
		v = A
		w = 0
		goto a
	}
	e = af
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&8192 != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = ai
v:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G&8192 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	C = aj
x:
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	o = ak
	f = B + C
	h = B
	l = C
	goto i
u:
	B = int32(uint32(F)>>15) & 127
	goto v
w:
	C = int32(uint32(G)>>15) & 127
	goto x
j:
	m.StepsLeft = b - 1
	am = Fn3062(m, o, f)
	a = m.M
	b = m.StepsLeft
	H = 1
	an = m.G1
	if an == H {
		q = d
		r = o
		s = e
		t = f
		u = h
		v = l
		w = H
		goto a
	}
	c = am
	goto k
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ap&32 != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+20)))
	I = aq
z:
	p = I
	goto m
y:
	I = d + 12
	goto z
n:
	m.StepsLeft = b - 1
	Fn3066(m, c, 0, h, p, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		q = p
		r = c
		s = e
		t = f
		u = h
		v = l
		w = 2
		goto a
	}
	goto o
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if au&32 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+20)))
	J = av
B:
	D = J
	goto q
A:
	J = e + 12
	goto B
r:
	m.StepsLeft = b - 1
	Fn3066(m, c, h, l, D, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = D
		r = c
		s = e
		t = f
		u = h
		v = l
		w = 3
		goto a
	}
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = f
		m.StepsLeft = b
		return c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K&-4161537 | f<<15
	m.StepsLeft = b
	return c
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, j, C, f, D, E, F, G, H, I, J, aD, aE, aF, aG, aH int32
	var aI, aJ, q, aK, aL, K, L, N, r, s, aM, O, t, P, Q, u int32
	var v, k, R, l, h, w, x, aN, aO, n, aP, S, aQ, aR, aS, aT int32
	var aU, aV, aW, o, aX, aY, aZ, a0, a1, a2, a3, a4, T, a5, a6, U int32
	var a7, V, a8, a9, ba, bb, bc, W, bd, be, bf, bg, bh, X, bi, g int32
	var Y, bj, p, bk, bl, bm, Z, bn, aa, ab, bo, ac, ad, ae, af, bp int32
	var bq, i, y, z, br, ag, A, bs, ah, ai, aj, ak, B, al, am, an int32
	var bt, bu, bv, bw, bx, by, d, bz, bA, bB int32
	e = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	j = l0
	C = l1
	f = l2
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	q = e
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	r = E
	s = G
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	t = r
	P = F
	Q = H
	u = I
k:
	v = j
	k = C
	R = D
	l = P
	h = s
	w = Q
	x = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto m
	}
	n = R
n:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(q == S) != 0 {
		goto o
	}
	g = n
p:
	Y = 1
	bj = m.G1
	if bj != 0 {
		goto q
	}
	p = base.B2i32(g&Y == 0)
r:
	bk = m.G1
	if p|bk == 0 {
		ab = g >> (uint(Y) % 32)
		goto s
	}
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	aa = g
u:
	ab = aa
s:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	ag = h
w:
	A = ag
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 40
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = at
	C = aC
	f = au
	D = av
	E = aw
	F = ax
	G = ay
	H = az
	I = aA
	J = aB
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = am
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 40
	m.StepsLeft = b
	return 0
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	q = aJ
	goto g
h:
	aL = *(*int32)(unsafe.Add(a, _consts[39]))
	K = aL + j
	L = K + 1641
	N = int32(uint32(L*-862048943)>>15) | L*1520566272 ^ K
	r = base.B2i32(j <= 0)
	s = int32(uint32(N*461845907)>>21) | N*967612416
	goto i
j:
	if r != 0 {
		A = s
		goto x
	}
	O = 0
	t = f + 12
	P = O
	Q = O
	u = f + 20
	goto k
m:
	aO = *(*int32)(unsafe.Add(a, uint32(k+l)))
	n = aO
	goto n
o:
	aQ = m.G1
	if aQ == 2 {
		goto z
	}
	o = n
A:
	aX = m.G1
	aY = m.G1
	if aY == 2 {
		goto B
	}
	T = 0
C:
	if base.B2i32(aX == 0)|base.B2i32(T == 0) != 0 {
		goto D
	}
	U = o
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = m.G1
	if bi == 1 {
		al = n
		am = x
		an = 0
		goto a
	}
	g = X
	goto p
z:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	o = aW
	goto A
G:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + W
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = o
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + W
	X = 0
	goto b
B:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	T = a4
	goto C
D:
	m.StepsLeft = b - 1
	a5 = Fn4724(m, o, 2611)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto G
	}
	U = a5
	goto E
F:
	V = 1
	X = U<<(uint(V)%32) | V
	goto b
q:
	p = x
	goto r
t:
	m.StepsLeft = b - 1
	bm = Fn5900(m, g)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bn = m.G1
	if bn == Z {
		al = g
		am = p
		an = Z
		goto a
	}
	aa = bm
	goto u
v:
	ac = h + ab
	ad = int32(uint32(ac*-862048943)>>15) | ac*1520566272 ^ h
	ae = int32(uint32(ad*461845907)>>21) | ad*967612416
	if f == 0 {
		i = v
		y = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af&8192 != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	i = bq
	y = bp
c:
	z = w + 1
	br = base.B2i32(z < i)
	if z < i {
		v = i
		k = y
		R = br
		l = l + 4
		h = ae
		w = z
		x = p
		goto l
	}
	ag = ae
	goto w
H:
	i = int32(uint32(af)>>15) & 127
	y = t
	goto c
y:
	ah = 16
	ai = (int32(uint32(A)>>(uint(ah)%32)) ^ A) * -2048144789
	aj = (int32(uint32(ai)>>13) ^ ai) * -1028477387
	ak = int32(uint32(aj)>>(uint(ah)%32)) ^ aj
	B = 1
	m.StepsLeft = b
	return (int32(uint32(ak)>>(uint(B)%32))&1073741824|ak&1073741823)<<(uint(B)%32) | B
}
func Fn3266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, G, H, I, J, t, K, L, c, u, N, O, P, Q, R int32
	var S, T, v, U, w, V, g, W, X, n, h, o, p, Y, x, i int32
	var y, z, d, q, A, Z, aa, B, j, f, r, ab, ac, C, k, s int32
	var ad, D, ae, e, af, ag, ah, ai, aj, ak, al, E, am, an, ao int32
	l = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	u = l
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	v = l
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	w = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	k = c
	s = u
j:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(v == D) != 0 {
		goto k
	}
l:
	e = k
a:
	af = m.G1
	if af == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = K
	u = L
	goto d
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	m.StepsLeft = b
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = T
	goto f
g:
	w = l
	goto h
i:
	if w != 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&31 != 10 {
		e = c
		goto a
	}
	if g&16384 != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = W
	h = X
p:
	if h == 0 {
		goto q
	}
	o = h
	p = n + h<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y != 0 {
		goto s
	}
	x = o - 1
	if x != 0 {
		o = x
		p = p - 4
		goto r
	}
	m.StepsLeft = b
	return 1
o:
	n = c + 12
	h = int32(uint32(g)>>15) & 511
	goto p
q:
	m.StepsLeft = b
	return 1
s:
	if o != 1 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if g&8192 != 0 {
		goto t
	}
	if 1073741824 < uint32(i) {
		d = c
		goto b
	}
	z = 1
	d = z - i<<(uint(z)%32)
b:
	if d&1 != 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	A = q & 16384
	if A != 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = Z
	j = aa
v:
	if j == 0 {
		e = d
		goto a
	}
	f = j
	r = j<<2 + B - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 1 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab == 0 {
		f = f - 1
		r = r - 4
		goto w
	}
x:
	if A == 0 {
		goto y
	}
	C = int32(uint32(q)>>15) & 511
z:
	if uint32(C) <= uint32(f) {
		e = d
		goto a
	}
	k = d
	s = f
	goto j
t:
	if 1073741823 < uint32(i) {
		d = c
		goto b
	}
	y = 1
	d = i<<(uint(y)%32) | y
	goto b
u:
	B = d + 12
	j = int32(uint32(q)>>15) & 511
	goto v
y:
	ac = *(*int32)(unsafe.Add(a, uint32(d+12)))
	C = ac
	goto z
k:
	m.StepsLeft = b - 1
	Fn3259(m, k, s)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto n
	}
	goto l
m:
	m.StepsLeft = b
	return e
}
func Fn3316(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aN, aO, aP, aQ, aR, l, aS, aT, aU, aV, aW, aX, e, Q, R int32
	var S, x, p, aY, aZ, a0, a1, a2, a3, a4, s, a5, a6, y, T, a7 int32
	var z, t, c, q, a8, a9, u, h, ba, U, V, bb, bc, i, bd, be int32
	var bf, W, bg, bh, X, f, d, Y, bi, Z, aa, n, ab, g, A, B int32
	var j, ac, C, r, ad, ae, D, v, af, E, ag, ah, bj, ai, F, aj int32
	var bk, w, ak, al, am, an, bl, bm, ao, ap, bn, bo, aq, ar, as, at int32
	var bp, bq, G, br, bs, bt, H, I, J, K, L, bu, bv, bw, bx, by int32
	var bz, o, bA, bB, bC int32
	var bD, au, av, aw, N, bE, ax, ay, az, O, aA, bF, aB, aC, bG, aD int64
	var aE, aF, aG, aH, P, bH, aI, aJ, bI, aK, aL, aM int64
	_ = bj
	k = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	e = l0
	Q = k
	R = k
	S = k
	x = k
	p = k
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	s = k
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	t = Q
	c = R
	q = S
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	u = t
	h = x
m:
	ba = m.G1
	U = 0
	if base.B2i32(ba == U)|base.B2i32(s == U) != 0 {
		goto n
	}
	i = u
o:
	bd = m.G1
	if bd != 0 {
		goto p
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if be&64 != 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+16)))
	W = bf
r:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bg&64 != 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+16)))
	X = bh
t:
	f = W
	d = X
	Y = base.B2i32(69 < c)
u:
	bi = m.G1
	if Y|bi == 0 {
		goto v
	}
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
d:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	aq = f
	ar = i
	as = h
	at = d
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	G = aq
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aS
	Q = aX
	R = aT
	S = aU
	x = aV
	p = aW
	goto g
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 24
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
	s = a4
	goto i
j:
	a6 = m.G0
	y = a6 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&16384 == 0 {
		goto E
	}
	z = int32(uint32(T)>>15) & 511
F:
	t = base.B2i32(z+1073741824 < 0)
	c = z
	q = y
	goto k
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	z = a7
	goto F
l:
	if t != 0 {
		aq = e
		ar = t
		as = x
		at = p
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[40]))
	u = a9
	h = c << 1
	goto m
n:
	V = 1
	m.StepsLeft = b - 1
	bb = Fn3251(m, u, h, V)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == V {
		H = e
		I = u
		J = h
		K = p
		L = 0
		goto a
	}
	i = bb
	goto o
p:
	f = e
	d = p
	Y = p
	goto u
q:
	W = e + 12
	goto r
s:
	X = i + 12
	goto t
v:
	Z = 0
	if h == Z {
		goto e
	}
	aa = h << 2
	if aa == 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), aa)
e:
	if c == 0 {
		goto b
	}
	n = c - 1
	if n != 0 {
		goto G
	}
H:
	ak = *(*int32)(unsafe.Add(a, uint32(f+n<<2)))
	if ak == 0 {
		goto b
	}
	al = d + n<<3
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	aK = base.I64_extend_i32_u(ak)
	aL = bI + aK*aK
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(aL)
	aM = int64(uint64(aL) >> 32)
	if aM == 0 {
		goto b
	}
	am = 2
	an = d + n<<(uint(am)%32) + c<<(uint(am)%32)
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bl + base.I32_wrap_i64(aM)
b:
	goto d
G:
	ab = 2
	g = Z
	A = d
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = g << 2
	j = *(*int32)(unsafe.Add(a, uint32(f+B)))
	if j == 0 {
		goto J
	}
	ac = d + g<<3
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	au = base.I64_extend_i32_u(j)
	av = bD + au*au
	*(*uint32)(unsafe.Add(a, uint32(ac))) = uint32(av)
	C = 1
	r = g + C
	aw = int64(uint64(av) >> 32)
	N = base.I64_extend_i32_u(j << (uint(C) % 32))
	if (n-g)&C != 0 {
		goto K
	}
	O = aw
	D = r
L:
	if g != c-ab {
		goto M
	}
	P = O
N:
	if P == 0 {
		w = r
		goto c
	}
	F = B + (d + c<<(uint(ab)%32))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	aI = P + bH
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aI)
	aJ = int64(uint64(aI) >> 32)
	if aJ == 0 {
		w = r
		goto c
	}
	aj = F + 4
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + base.I32_wrap_i64(aJ)
	w = r
c:
	if n != w {
		g = g + 1
		A = A + 4
		goto I
	}
	goto H
J:
	w = g + 1
	goto c
K:
	ad = r << 2
	ae = ad + (d + B)
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(ad+f))))
	ay = aw + bE + ax*N
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(ay)
	if j < 0 {
		goto O
	}
	az = 0
P:
	O = int64(uint64(ay)>>32) + az
	D = g + 2
	goto L
O:
	az = ax
	goto P
M:
	v = D << 2
	aA = O
	af = c - D
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = v + A
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	ag = v + f
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	aC = aA + bF + aB*N
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(aC)
	ah = E + 4
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	bj = base.B2i32(j < 0)
	if j < 0 {
		goto R
	}
	aD = 0
S:
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(ag+4))))
	aF = bG + (int64(uint64(aC)>>32) + aD) + aE*N
	*(*uint32)(unsafe.Add(a, uint32(ah))) = uint32(aF)
	if j < 0 {
		goto T
	}
	aG = 0
U:
	aH = int64(uint64(aF)>>32) + aG
	ai = af - 2
	if ai != 0 {
		v = v + 8
		aA = aH
		af = ai
		goto Q
	}
	P = aH
	goto N
R:
	aD = aB
	goto S
T:
	aG = aE
	goto U
w:
	ao = 0
	m.StepsLeft = b - 1
	Fn3253(m, d, h, f, c, f, c, ao, ao)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bn = m.G1
	if bn == ap {
		H = f
		I = i
		J = h
		K = d
		L = ap
		goto a
	}
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	m.G0 = q + 16
	m.StepsLeft = b
	return i
z:
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	G = bq
	goto A
B:
	m.StepsLeft = b - 1
	Fn3992(m, G, 16783380, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		H = G
		I = ar
		J = as
		K = at
		L = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3340(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, T, U, V, W, i, X, Y, Z, aa, c, A, B, C, ab int32
	var ac, ad, ae, af, ag, ah, D, ai, aj, E, F, j, n, e, ak, G int32
	var H, o, p, q, al, r, I, J, s, t, am, K, an, ao, d, ap int32
	var L, N, aq, ar, u, O, k, v, f, w, P, Q, as, at, x, y int32
	var z, au, R, g, av, aw, ax, ay, az, aA, aB, l, aC, aD, aE int32
	h = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	A = h
	B = h
	C = h
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	D = h
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	j = A
	n = B
	e = C
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	s = j
	t = n
k:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(D == K) != 0 {
		goto l
	}
	d = c
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	x = d
	y = s
	z = t
b:
	au = m.G1
	if au != 0 {
		goto o
	}
	R = y - int32(uint32(base.I32_clz(z))>>3)
p:
	g = R
a:
	av = m.G1
	if av == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = X
	A = Z
	B = aa
	C = Y
	goto e
r:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = b
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	D = ah
	goto g
h:
	aj = m.G0
	E = aj - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = F
	n = F & 16384
	e = E
	goto i
j:
	if n == 0 {
		goto s
	}
	H = 0
	if j&16744448 == H {
		g = H
		goto a
	}
	o = int32(uint32(j)>>13) & 2044
	p = *(*int32)(unsafe.Add(a, uint32(o+c+8)))
	if p == 0 {
		I = o
		J = p
		goto c
	}
	x = c
	y = o
	z = p
	goto b
c:
	s = I
	t = J
	goto k
t:
	q = G << 2
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = *(*int32)(unsafe.Add(a, uint32(q+al-4)))
	if r != 0 {
		x = c
		y = q
		z = r
		goto b
	}
	I = q
	J = r
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G != 0 {
		goto t
	}
	g = 0
	goto a
l:
	m.StepsLeft = b - 1
	an = Fn6097(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto r
	}
	d = an
	goto m
n:
	if d&1 != 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&16384 == 0 {
		goto v
	}
	u = d + 12
	O = int32(uint32(N)>>15) & 511
w:
	k = u
	v = O<<2 + u
x:
	f = v
	w = k - v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(k) {
		goto z
	}
	P = 4
	Q = f - P
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if as == 0 {
		f = Q
		w = w + P
		goto y
	}
z:
	if f == k {
		g = 0
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f-4)))
	g = 0 - (w + int32(uint32(base.I32_clz(at))>>3))
	goto a
u:
	L = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d>>1 ^ L - L
	k = e + 12
	v = e + 16
	goto x
v:
	aq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = aq
	O = ar
	goto w
o:
	R = x
	goto p
q:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, o, ah, ai, aj, d, e, C, ak, al, am int32
	var an, ao, ap, aq, p, ar, D, q, as, E, at, au, av, aw, ax, f int32
	var ay, az, aA, aB, aC, i, r, j, s, t, aD, aE, aF, aG, aH, aI int32
	var aJ, u, aK, F, G, aL, aM, aN, aO, aP, aQ, aR, c, aS, aT, aU int32
	var aV, aW, aX, aY, H, aZ, I, a0, J, a1, K, a2, a3, v, a4, L int32
	var a5, a6, a7, a8, a9, ba, N, bb, bc, bd, be, bf, k, bg, w, bh int32
	var bi, x, l, bj, y, O, bk, P, Q, bl, bm, R, z, bn, A, bo int32
	var bp, S, bq, T, U, V, br, bs, bt, bu, bv, bw, g, bx, by, bz int32
	var W, bA, n, bB, bC, bD, X, bE, Y, bF, Z, aa, ab, bG, bH, bI int32
	var bJ, bK, bL, B, bM, bN, bO int32
	h = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	d = l0
	e = l1
	C = h
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	p = h
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	q = C
j:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(p == E) != 0 {
		goto k
	}
	n = q
l:
	bB = m.G1
	if base.B2i32(bB == 0)&base.B2i32(n == 2) != 0 {
		goto m
	}
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	Y = d
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ah
	e = aj
	C = ai
	goto f
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = aq
	goto h
i:
	D = base.B2i32(d != e)
	if D != 0 {
		q = D
		goto j
	}
	m.StepsLeft = b
	return 6
k:
	at = m.G1
	if at == 2 {
		goto q
	}
	i = e
	r = h
	j = 1842
	s = d
	t = e
r:
	aD = m.G1
	if aD == 2 {
		goto s
	}
	u = h
t:
	aK = m.G1
	F = 0
	if base.B2i32(aK == F)|base.B2i32(u == F) != 0 {
		goto u
	}
	w = i
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	z = r
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	S = j
z:
	bq = m.G1
	if bq == 0 {
		W = S
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		aa = q
		ab = 0
		goto b
	}
	n = W
	goto l
q:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = aC
	r = aA
	j = ay
	s = aB
	t = az
	goto r
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = V
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	W = 0
	goto c
s:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto t
u:
	G = 0
	aL = m.G1
	if aL == 2 {
		goto A
	}
	c = i
B:
	aS = m.G1
	if aS == 2 {
		goto C
	}
	H = G
D:
	aZ = m.G1
	if aZ != 0 {
		goto E
	}
	I = base.B2i32(c == 0)
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
H:
	a1 = m.G1
	K = 0
	if base.B2i32(a1 == K)|base.B2i32(H == K) != 0 {
		goto I
	}
	v = c
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	L = v
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bg = m.G1
	if bg == 1 {
		T = i
		U = r
		V = 0
		goto d
	}
	w = k
	goto v
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c = aR
	goto B
N:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + N
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = c
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + N
	k = 0
	goto a
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	H = aY
	goto D
E:
	I = G
	goto F
G:
	if I|c&3 == 0 {
		L = c
		goto L
	}
	if !(0 <= c+1073741824) {
		goto H
	}
	J = 1
	k = c<<(uint(J)%32) | J
	goto a
I:
	m.StepsLeft = b - 1
	a2 = Fn3268(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto N
	}
	v = a2
	goto J
K:
	k = v
	goto a
M:
	k = L | 1
	goto a
w:
	bi = m.G0
	x = bi - 16
	m.G0 = x
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	y = bj
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn8604(m, y)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto P
	}
Q:
	Q = y + 28
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(Q) < uint32(bl+bm<<2) {
		y = Q
		goto O
	}
	R = 0
R:
	m.G0 = x + 16
	z = R
	goto x
P:
	bk = *(*int32)(unsafe.Add(a, uint32(O+8)))
	P = *(*int32)(unsafe.Add(a, uint32(bk+32)))
	if P != 0 {
		R = P
		goto R
	}
	goto Q
y:
	A = 1
	m.StepsLeft = b - 1
	bo = Fn8126(m, j, s, w, t, A, z)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == A {
		T = w
		U = z
		V = A
		goto d
	}
	S = bo
	goto z
m:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	bD = Fn3262(m, n, d, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	bE = m.G1
	if bE == X {
		aa = n
		ab = X
		goto b
	}
	Y = bD
	goto o
p:
	if Y != 0 {
		goto S
	}
	Z = 6
T:
	m.StepsLeft = b
	return Z
S:
	Z = 0
	goto T
}
func Fn3540(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ak, al, am, an, ao, i, ap, aq, ar, as, f, N, O, g, at int32
	var au, av, aw, ax, ay, az, z, aA, P, c, j, aB, aC, A, aD, aE int32
	var k, l, aF, Q, B, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO, o int32
	var C, D, E, aP, aQ, aR, aS, aT, aU, aV, aW, R, S, aX, aY, T int32
	var aZ, a0, a1, a2, a3, a4, a5, p, a6, a7, a8, U, a9, q, ba, bb int32
	var V, r, e, s, bc, W, d, F, bd, be, bf, G, t, bg, H, bh int32
	var bi, bj, bk, bl, u, bm, bn, bo, bp, v, I, J, K, bq, br, bs int32
	var bt, bu, bv, bw, bx, X, Y, by, bz, Z, bA, bB, bC, bD, bE, bF int32
	var bG, w, bH, bI, bJ, aa, ab, bK, ac, bL, x, bM, ad, L, bN, ae int32
	var af, ag, ah, ai, bO, bP, bQ, bR, bS, bT, y, bU, bV, bW int32
	var aj, bX int64
	h = 0
	ak = m.G1
	if ak == 2 {
		goto i
	}
	f = l0
	N = h
	O = h
	g = h
j:
	at = m.G1
	if at == 2 {
		goto k
	}
	z = h
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	c = N
	j = O
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	k = j
	l = g
p:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(z == Q) != 0 {
		goto q
	}
	q = c
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	V = q
t:
	r = V
	e = k
	s = l
a:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	d = f
	F = r
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	G = F
	t = e
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(z == 1) != 0 {
		goto y
	}
	ac = d
z:
	bL = m.G1
	if bL|ac&-3 == 0 {
		L = t
		goto c
	}
	x = t
b:
	bM = m.G1
	if bM != 0 {
		goto A
	}
	ad = 6
B:
	L = ad
c:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = ap
	N = as
	O = aq
	g = ar
	goto j
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ah
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	m.StepsLeft = b
	return 0
k:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = az
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = P
	j = P & 1
	goto n
o:
	if j != 0 {
		r = c
		e = j
		s = g
		goto a
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aC&31 - 4
	switch A {
	case 0:
		goto D
	default:
	case 6, 11:
		r = c
		e = A
		s = g
		goto a
	}
e:
	aE = *(*int32)(unsafe.Add(a, _consts[41]))
	k = 0
	l = aE
	goto p
D:
	aj = *(*int64)(unsafe.Add(a, uint32(c+12)))
	aD = base.B2i32(uint64(aj&9223372036854775807) <= 9218868437227405311)
	if uint64(aj&9223372036854775807) <= 9218868437227405311 {
		r = aD
		e = A
		s = g
		goto a
	}
	m.StepsLeft = b
	return 0
q:
	B = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	o = c
	C = l
	D = B
	E = B
F:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	R = B
H:
	if base.B2i32(aP == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	T = o
J:
	aZ = m.G1
	if aZ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G1
	if a9 == 1 {
		ae = f
		af = c
		ag = k
		ah = l
		ai = 0
		goto d
	}
	q = U
	goto r
E:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aL
	C = aM
	D = aN
	E = aO
	goto F
L:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	U = 0
	goto f
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aX = Fn8648(m, o, C, D, E, S)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == S {
		goto L
	}
	T = aX
	goto J
K:
	U = T
	goto f
s:
	bb = base.B2i32(q&-3 == 0)
	if q&-3 == 0 {
		L = k
		goto c
	}
	V = bb
	goto t
u:
	W = *(*int32)(unsafe.Add(a, uint32(f+16)))
	d = W
	F = W & 1
	goto v
w:
	if F != 0 {
		x = e
		goto b
	}
	if d == 0 {
		goto g
	}
	if d&2 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	switch be&31 - 4 {
	case 0:
		goto M
	default:
	case 6, 11:
		x = e
		goto b
	}
g:
	bf = *(*int32)(unsafe.Add(a, _consts[41]))
	G = bf
	t = 0
	goto x
M:
	bX = *(*int64)(unsafe.Add(a, uint32(d+12)))
	if uint64(bX&9223372036854775807) <= 9218868437227405311 {
		x = e
		goto b
	}
	m.StepsLeft = b
	return 0
y:
	H = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	v = d
	I = G
	J = H
	K = H
O:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto P
	}
	X = H
Q:
	if base.B2i32(bq == 0)|base.B2i32(X == 0) != 0 {
		goto R
	}
	Z = v
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = 1
	bK = m.G1
	if bK == ab {
		ae = d
		af = G
		ag = t
		ah = s
		ai = ab
		goto d
	}
	ac = aa
	goto z
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bm
	I = bn
	J = bo
	K = bp
	goto O
U:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	aa = 0
	goto h
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	X = bx
	goto Q
R:
	Y = 1
	m.StepsLeft = b - 1
	by = Fn8648(m, v, I, J, K, Y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == Y {
		goto U
	}
	Z = by
	goto S
T:
	aa = Z
	goto h
A:
	ad = x
	goto B
C:
	m.StepsLeft = b
	return L
}
func Fn3543(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, ak, al, am, an, ao, g, ap, aq, ar, as, at, d, b, Q, R int32
	var e, au, av, aw, ax, ay, az, aA, h, aB, aC, S, p, i, aD, T int32
	var q, U, aE, V, W, aF, aG, r, j, aH, X, aI, aJ, aK, aL, aM int32
	var E, aN, aO, aP, s, F, t, aQ, aR, aS, aT, aU, aV, aW, G, aX int32
	var Y, aY, aZ, a0, Z, a1, a2, aa, a3, a4, a5, a6, a7, a8, H, a9 int32
	var ba, bb, ab, bc, ac, bd, be, bf, bg, ad, bh, u, v, bi, bj, bk int32
	var bl, bm, bn, I, bo, bp, bq, w, J, x, br, bs, bt, bu, bv, bw int32
	var bx, K, by, ae, bz, bA, bB, af, bC, bD, ag, bE, bF, bG, bH, bI int32
	var bJ, L, bK, bL, bM, ah, ai, bN, aj, bO, f, k, l, bP, bQ, bR int32
	var N, y, O, bS, bT, P, bU, bV, bW, z, A, B, C, D, bX, bY int32
	var bZ, b0, b1, b2, n, b3, b4, b5 int32
	_, _ = a0, bB
	o = 0
	ak = m.G1
	if ak == 2 {
		goto h
	}
	d = l0
	b = l1
	Q = o
	R = o
	e = o
i:
	au = m.G1
	if au == 2 {
		goto j
	}
	h = o
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	p = Q
	i = R
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	r = p
	j = e
o:
	aH = m.G1
	X = 0
	if base.B2i32(aH == X)|base.B2i32(h == X) != 0 {
		goto p
	}
	ac = r
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	u = b
	v = ac
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	aj = u
u:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	f = aj
	k = v
	l = j
b:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	N = f
	y = k
	O = l
c:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	P = d
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ap
	b = at
	Q = aq
	R = ar
	e = as
	goto i
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = D
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = c
	return 0
j:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto k
l:
	aC = m.G0
	S = aC - 16
	m.G0 = S
	p = base.B2i32(b == 0)
	i = S
	goto m
n:
	if p != 0 {
		f = b
		k = p
		l = e
		goto b
	}
	T = b & 3
	if T != 0 {
		f = b
		k = T
		l = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q&31 != 7 {
		f = b
		k = q
		l = e
		goto b
	}
	if q&8192 == 0 {
		goto E
	}
	V = int32(uint32(q)>>15) & 127
	if V != 2 {
		N = b
		y = V
		O = e
		goto c
	}
	W = b + 12
F:
	aF = *(*int32)(unsafe.Add(a, _consts[42]))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	r = aG
	j = aF
	goto o
E:
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if U != 2 {
		N = b
		y = U
		O = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = aE
	goto F
p:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	s = d
	F = j
	t = r
H:
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	G = 0
J:
	aX = m.G1
	Y = 0
	if base.B2i32(aX == Y)|base.B2i32(G == Y) != 0 {
		goto K
	}
L:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(G == 1) != 0 {
		goto M
	}
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = m.G1
	if bc == 1 {
		z = d
		A = b
		B = r
		C = j
		D = 0
		goto a
	}
	ac = ab
	goto q
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	aO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	s = aN
	F = aO
	t = aP
	goto H
e:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = t
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	ab = 0
	goto d
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	G = aW
	goto J
K:
	m.StepsLeft = c - 1
	Fn8497(m, s)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		aa = 0
		goto e
	}
	goto L
M:
	m.StepsLeft = c - 1
	a0 = Fn8500(m, s, F, t)
	a = m.M
	c = m.StepsLeft
	Z = 1
	a1 = m.G1
	if a1 == Z {
		aa = Z
		goto e
	}
	goto N
O:
	ab = t
	goto d
r:
	be = *(*int32)(unsafe.Add(a, _consts[43]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bf&32 != 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ad = bg
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	u = bh
	v = be
	goto s
P:
	ad = b + 12
	goto Q
t:
	bj = m.G1
	if bj == 2 {
		goto R
	}
	w = d
	J = v
	x = u
S:
	br = m.G1
	if br == 2 {
		goto T
	}
	K = 0
U:
	by = m.G1
	ae = 0
	if base.B2i32(by == ae)|base.B2i32(K == ae) != 0 {
		goto V
	}
W:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(K == 1) != 0 {
		goto X
	}
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = 1
	bN = m.G1
	if bN == ai {
		z = d
		A = u
		B = v
		C = j
		D = ai
		goto a
	}
	aj = ah
	goto u
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	w = bo
	J = bp
	x = bq
	goto S
g:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ag
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = x
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ah = 0
	goto f
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	K = bx
	goto U
V:
	m.StepsLeft = c - 1
	Fn8497(m, w)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ag = 0
		goto g
	}
	goto W
X:
	m.StepsLeft = c - 1
	bB = Fn8500(m, w, J, x)
	a = m.M
	c = m.StepsLeft
	af = 1
	bC = m.G1
	if bC == af {
		ag = af
		goto g
	}
	goto Y
Z:
	ah = x
	goto f
v:
	m.G0 = i + 16
	m.StepsLeft = c
	return d
w:
	m.StepsLeft = c - 1
	Fn3995(m, f, 7)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		z = d
		A = f
		B = k
		C = l
		D = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	P = bT
	goto A
B:
	m.StepsLeft = c - 1
	Fn3992(m, P, 16893969, i)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		z = P
		A = N
		B = y
		C = O
		D = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3580(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ar, as, at, au, av, e, aw, ax, ay, az, aA, d, J, K, j int32
	var w, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, L, aK, l, b, aL int32
	var n, aM, N, f, aN, aO, aP, aQ, aR, o, aS, aT, aU, aV, p, O int32
	var P, Q, aW, aX, aY, aZ, a0, a1, a2, R, a3, a4, x, S, T, U int32
	var V, W, a5, q, a6, X, r, Y, s, a7, Z, a8, aa, ab, ac, ad int32
	var ae, a9, y, z, ba, af, bb, bc, bd, be, bf, bg, bh, bi, t, bj int32
	var bk, bl, bm, ag, bn, bo, g, bp, u, bq, br, ah, bs, A, bt, bu int32
	var ai, bv, aj, ak, B, C, al, bw, D, bx, by, bz, bA, am, an, bB int32
	var ao, bC, bD, ap, bE, bF, v, bG, bH, E, bI, aq, bJ, F, G, H int32
	var I, bK, bL, bM, bN, bO, bP, h, bQ, bR, bS int32
	_ = by
	i = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	d = l0
	J = i
	K = i
	j = i
	w = 16946194
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	k = i
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	l = J
	b = K
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	n = l
m:
	aM = m.G1
	N = 0
	if base.B2i32(aM == N)|base.B2i32(k == N) != 0 {
		goto n
	}
o:
	ag = n
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	g = ag
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	u = j
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	A = g
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	aj = d
	ak = A
x:
	B = aj
	C = ak
	al = u
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	D = al
A:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
E:
	m.StepsLeft = c
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = aw
	J = aA
	K = ax
	j = ay
	w = az
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = I
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	m.StepsLeft = c
	return
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = aH
	goto i
j:
	aJ = m.G0
	L = aJ - 16
	m.G0 = L
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	l = aK
	b = L
	goto k
l:
	if l != 0 {
		ag = l
		goto p
	}
	n = b + 4
	goto m
n:
	f = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	p = n
	O = f
	P = f
	Q = f
G:
	aW = m.G1
	if aW == 2 {
		goto H
	}
	R = f
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	X = f
	r = O
	Y = P
	s = Q
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
	z = Y
M:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(R == af) != 0 {
		goto N
	}
b:
	bc = m.G1
	if bc == 0 {
		goto O
	}
c:
	bm = m.G1
	if bm == 1 {
		F = d
		G = n
		H = j
		I = 0
		goto a
	}
	goto o
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aS
	O = aV
	P = aT
	Q = aU
	goto G
P:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
H:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	R = a2
	goto I
J:
	a4 = m.G0
	x = a4 - 16
	m.G0 = x
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T != 0 {
		q = T
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if W == V {
		q = V
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W+12)))
	q = a5
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(S+44)))
	X = base.B2i32(q != a6)
	r = x
	Y = q
	s = S
	goto K
L:
	if X == 0 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	if ab != 0 {
		y = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		y = ad
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	y = a9
e:
	z = y
	goto M
Q:
	Z = s + 48
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	goto b
N:
	m.StepsLeft = c - 1
	Fn9085(m, z, s, p)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto P
	}
	goto b
O:
	m.G0 = r + 16
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[45]))
	g = bo
	goto r
s:
	if d != 0 {
		u = b + 8
		goto t
	}
	B = -1
	C = g
	al = j
	goto y
u:
	m.StepsLeft = c - 1
	br = Fn7463(m, g, d, u)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bs = m.G1
	if bs == ah {
		F = d
		G = g
		H = u
		I = ah
		goto a
	}
	A = br
	goto v
w:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto R
	}
	ai = -1
S:
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	aj = ai
	ak = bv
	goto x
R:
	ai = bu
	goto S
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	D = b + 12
	goto A
B:
	m.StepsLeft = c - 1
	by = Fn7463(m, C, w, D)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		F = B
		G = C
		H = D
		I = 2
		goto a
	}
	goto C
D:
	am = 4
	an = B << (uint(am) % 32)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bB&16777215<<(uint(am)%32))+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[46]))) = ao
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	if bC&1 != 0 {
		goto T
	}
U:
	bF = *(*int32)(unsafe.Add(a, _consts[44]))
	if bF == 0 {
		goto V
	}
W:
	m.G0 = b + 16
	goto E
T:
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	ap = bD + 68
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE | 16777216
	goto U
V:
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	bG = *(*int32)(unsafe.Add(a, uint32(v+184)))
	bH = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if bG == bH {
	}
	E = v + 48
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = bI - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aq
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if bJ == 0 {
		goto X
	}
Y:
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto Y
}
func Fn3615(m *base.Module) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[48]))
	if d < c {
		a = c
	} else {
		e = d & 16777215
		f = *(*int32)(unsafe.Add(b, _consts[7]))
		if f <= e {
			a = 0
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(e<<4)+uint32(_consts[8])))
			a = g
		}
	}
	return a
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, bp, bq, br, bs, bt, E, bu, bv, bw, bx, F, W, X, u, by int32
	var bz, bA, bB, bC, bD, bE, e, bF, bG, aI, Y, aJ, bH, bI, aK, Z int32
	var G, bJ, aL, bK, bL, aa, bM, aM, k, v, bN, aN, aO, bO, aP, ab int32
	var aQ, bP, bQ, ac, ad, ae, bR, w, bS, bT, bU, bV, bW, x, bX, bY int32
	var bZ, b0, b1, y, l, aR, aS, af, b2, b3, b4, b5, b6, b7, b8, H int32
	var b9, ca, aT, cb, cc, ag, c, cd, I, ce, aU, cf, cg, J, ch, ci int32
	var K, cj, ck, aV, cl, ah, cm, cn, co, ai, aj, ak, cp, aW, cq, cr int32
	var cs, al, am, an, ao, ap, ct, cu, cv, cw, cx, cy, z, cz, cA, cB int32
	var aX, cC, f, n, d, cD, L, cE, cF, cG, cH, cI, N, cJ, cK, cL int32
	var cM, aq, ar, as, at, cN, cO, cP, cQ, cR, cS, cT, cU, aY, aZ, cV int32
	var cW, A, cX, cY, cZ, c0, c1, c2, c3, O, c4, c5, c6, a0, c7, o int32
	var c8, au, c9, da, db, dc, dd, g, de, df, dg, dh, di, dj, dk, av int32
	var aw, ax, B, a1, P, Q, dl, dm, dn, do, dp, dq, dr, ay, ds, dt int32
	var h, a2, az, C, du, a3, a4, dv, dw, D, dx, dy, a5, aA, aB, dz int32
	var dA, a6, dB, a7, dC, a8, a9, ba, bb, dD, dE, dF, dG, dH, dI, i int32
	var dJ, dK, dL, bc, dM, bd, dN, dO, dP, j, R, dQ, be, dR, bf, dS int32
	var dT, dU, dV, dW, bg, dX, dY, S, bh, dZ, d0, d1, d2, d3, d4, d5 int32
	var bi, d6, d7, T, d8, bj, aC, d9, ea, p, eb, bk, ec, bl, ed, ee int32
	var ef, eg, eh, ei, bm, ej, ek, el, bn, em, bo, aD, en, U, aE, aF int32
	var eo, aG, ep, eq, q, r, s, t, er, es, et, eu, ev, ew, V, ex int32
	var ey, ez int32
	_ = cq
	aH = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	F = l0
	W = l1
	X = l2
	u = aH
l:
	by = m.G1
	if by == 2 {
		goto m
	}
	e = aH
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	Z = F
	G = W
p:
	bJ = m.G1
	aL = 0
	if base.B2i32(bJ == aL)|base.B2i32(e == aL) != 0 {
		goto q
	}
	aa = Z
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	k = aa
	v = G
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	ac = k
	ad = v
	ae = u
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	f = ac
	n = ad
	d = ae
b:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	o = n
z:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	bd = f
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	j = bd
	R = o
D:
	dQ = m.G1
	if dQ == 0 {
		goto E
	}
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	bo = j
H:
	aD = bo
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	U = aD
	aE = R
	aF = d
d:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	eq = m.G1
	if eq == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = bu
	W = bx
	X = bv
	u = bw
	goto l
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = t
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = s
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	m.StepsLeft = b
	return 0
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	e = bE
	goto n
o:
	if F != 0 {
		k = F
		v = W
		goto t
	}
	bG = m.G0
	aI = 16
	Y = bG - aI
	m.G0 = Y
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	bH = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bI = Fn8587(m, bH)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aI
	aK = base.B2i32(bI != 0)
	if aK != 0 {
		Z = aK
		G = 2
		goto p
	}
	f = 0
	n = 2
	d = 1978
	goto b
q:
	m.StepsLeft = b - 1
	bK = Fn6426(m)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = Z
		r = G
		s = u
		t = 0
		goto a
	}
	aa = bK
	goto r
s:
	if aa != 0 {
		goto N
	}
	aM = 0
O:
	f = aM
	n = G
	d = 1979
	goto b
N:
	aM = 2
	goto O
u:
	if k <= 0 {
		U = k
		aE = v
		aF = u
		goto d
	}
	if k != 1 {
		U = k
		aE = v
		aF = u
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	aO = 1980
	bO = m.G0
	aP = 16
	ab = bO - aP
	m.G0 = ab
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn8587(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aP
	if base.B2i32(bQ != 0) != 0 {
		ac = 0
		ad = aN
		ae = aO
		goto v
	}
	f = 0
	n = aN
	d = aO
	goto b
w:
	w = 0
	bS = m.G1
	if bS == 2 {
		goto P
	}
	y = 16898581
	l = w
	aR = w
	aS = w
	af = w
Q:
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	H = w
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	ag = aR
	c = aS
U:
	cd = m.G1
	if cd == 0 {
		goto V
	}
	I = ag
W:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(H == aU) != 0 {
		goto X
	}
	J = I
Y:
	ch = m.G1
	if ch == 0 {
		goto Z
	}
	K = af
aa:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(H == 1) != 0 {
		goto ab
	}
	ah = l
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	ai = y
	aj = ah
	ak = J
ae:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(H == 2) != 0 {
		goto af
	}
e:
	cs = m.G1
	if cs == 0 {
		goto ag
	}
f:
	aX = 1
	cC = m.G1
	if cC == aX {
		q = ac
		r = ad
		s = ae
		t = aX
		goto a
	}
	goto x
P:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bX
	l = b1
	aR = bY
	aS = bZ
	af = b0
	goto Q
c:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ap
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ao
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	goto f
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	H = b8
	goto S
T:
	ca = m.G0
	aT = ca - 16
	m.G0 = aT
	m.StepsLeft = b - 1
	cb = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ag = base.B2i32(cc == 2)
	c = aT
	goto U
V:
	if ag != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	I = c + 8
	goto W
X:
	m.StepsLeft = b - 1
	cf = Fn8829(m, I)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		al = y
		am = l
		an = I
		ao = af
		ap = 0
		goto c
	}
	J = cf
	goto Y
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = ci
	goto aa
ab:
	m.StepsLeft = b - 1
	ck = Fn3999(m, 0, J, K, y, l)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cl = m.G1
	if cl == aV {
		al = y
		am = l
		an = J
		ao = K
		ap = aV
		goto c
	}
	ah = ck
	goto ac
ad:
	cn = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	co = *(*int32)(unsafe.Add(a, _consts[50]))
	ai = cn
	aj = co
	ak = c + 12
	goto ae
af:
	aW = 1
	m.StepsLeft = b - 1
	cq = Fn8711(m, ai, aj, aW, ak)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aW {
		al = ai
		am = aj
		an = ak
		ao = K
		ap = 2
		goto c
	}
	goto e
ag:
	m.G0 = c + 16
	goto f
y:
	L = 0
	cE = m.G1
	if cE == 2 {
		goto ah
	}
	aq = n
	ar = L
	as = L
	at = L
ai:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto aj
	}
	aY = L
ak:
	if base.B2i32(cN == 0)|base.B2i32(aY == 0) != 0 {
		goto al
	}
	A = at
am:
	cX = m.G1
	if cX == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c7 = m.G1
	if c7 == 1 {
		q = f
		r = n
		s = d
		t = 2
		goto a
	}
	o = a0
	goto z
ah:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aq = cJ
	ar = cK
	as = cL
	at = cM
	goto ai
ao:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aZ
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = at
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a0 = 0
	goto g
aj:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aY = cU
	goto ak
al:
	aZ = 0
	m.StepsLeft = b - 1
	cV = Fn4462(m, aZ, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto ao
	}
	A = cV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = as
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(A+4))) = aq
	a0 = A
	goto g
A:
	au = 0
	c9 = m.G1
	if c9 == 2 {
		goto ap
	}
	av = X
	aw = d
	ax = o
	B = f
	a1 = au
	P = au
	Q = 3169
aq:
	dl = m.G1
	if dl == 2 {
		goto ar
	}
	ay = au
as:
	ds = m.G1
	if ds == 0 {
		goto at
	}
	az = av
	C = a1
au:
	du = m.G1
	a3 = 0
	if base.B2i32(du == a3)|base.B2i32(ay == a3) != 0 {
		goto av
	}
	D = P
aw:
	dx = m.G1
	if dx == 0 {
		goto ax
	}
	aA = az
	aB = Q
ay:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ay == 1) != 0 {
		goto az
	}
	a7 = B
aA:
	dC = m.G1
	if dC == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		q = f
		r = o
		s = d
		t = 3
		goto a
	}
	bd = bc
	goto B
ap:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	di = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	av = de
	aw = dh
	ax = di
	B = dj
	a1 = dk
	P = dg
	Q = df
	goto aq
i:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bb
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	bc = 0
	goto h
ar:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ay = dr
	goto as
at:
	dt = m.G0
	h = dt - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av
	a2 = B & 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a2
	az = a2
	C = h
	goto au
av:
	a4 = 0
	m.StepsLeft = b - 1
	dv = Fn6412(m, aw, ax, a4, -1)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		a8 = az
		a9 = P
		ba = Q
		bb = a4
		goto i
	}
	D = dv
	goto aw
ax:
	if B&2 != 0 {
		goto aC
	}
aD:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = a5
	aA = C + 8
	aB = a5
	goto ay
aC:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dy | 262144
	goto aD
az:
	m.StepsLeft = b - 1
	dA = Fn8783(m, 4742, aA, D, aB)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dB = m.G1
	if dB == a6 {
		a8 = aA
		a9 = D
		ba = aB
		bb = a6
		goto i
	}
	a7 = dA
	goto aA
aB:
	m.G0 = C + 32
	bc = a7
	goto h
C:
	dO = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	j = dO
	R = dP & 4
	goto D
E:
	if R != 0 {
		aD = j
		goto I
	}
	if !(uint32(j) <= 1073741823) {
		goto F
	}
	be = 1
	m.StepsLeft = b
	return j<<(uint(be)%32) | be
G:
	bf = 0
	dS = m.G1
	if dS == 2 {
		goto aE
	}
	S = j
	bh = bf
aF:
	dZ = m.G1
	if dZ == 2 {
		goto aG
	}
	bi = bf
aH:
	d6 = m.G1
	if d6 == 0 {
		goto aI
	}
	T = bh
aJ:
	d8 = m.G1
	bj = 0
	if base.B2i32(d8 == bj)|base.B2i32(bi == bj) != 0 {
		goto aK
	}
	p = T
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	em = m.G1
	if em == 1 {
		q = j
		r = R
		s = d
		t = 4
		goto a
	}
	bo = bn
	goto H
aE:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bg)))
	dY = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	S = dX
	bh = dY
	goto aF
aN:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = S
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = T
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	bn = 0
	goto j
aG:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bi = d5
	goto aH
aI:
	d7 = *(*int32)(unsafe.Add(a, _consts[40]))
	T = d7
	goto aJ
aK:
	aC = 1
	m.StepsLeft = b - 1
	d9 = Fn3251(m, T, aC, aC)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == aC {
		goto aN
	}
	p = d9
	goto aL
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if bk&16384 != 0 {
		goto aO
	}
	ec = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = S
	bl = 1
aP:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bl
	bn = p
	goto j
aO:
	*(*int32)(unsafe.Add(a, uint32(p))) = bk&-16744449 | 32768
	bl = S
	goto aP
J:
	m.StepsLeft = b
	return aD
K:
	aG = 1
	m.StepsLeft = b - 1
	Fn8600(m, U, aG, aG)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == aG {
		q = U
		r = aE
		s = aF
		t = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, by, bz, bA, bB, bC, t, bD, bE, bF, bG, bH, u, i, aa, aM int32
	var j, bI, bJ, bK, bL, bM, bN, bO, d, bP, v, bQ, H, bR, bS, I int32
	var k, bT, aN, ab, bU, bV, bW, bX, bY, J, bZ, b0, b1, b2, ac, ad int32
	var ae, af, b3, b4, b5, b6, b7, b8, b9, ca, aO, aP, cb, cc, w, cd int32
	var ce, cf, cg, ch, ci, cj, K, ck, cl, cm, aQ, cn, x, co, cp, aR int32
	var ag, aS, cq, aT, aU, L, cr, y, cs, ct, cu, cv, cw, z, cx, cy int32
	var cz, cA, cB, A, l, aV, aW, ah, cC, cD, cE, cF, cG, cH, cI, N int32
	var cJ, cK, aX, cL, cM, ai, c, cN, O, cO, aY, cP, cQ, P, cR, cS int32
	var Q, cT, cU, aZ, cV, aj, cW, cX, cY, ak, al, am, cZ, a0, c0, c1 int32
	var c2, an, ao, ap, aq, ar, c3, c4, c5, c6, c7, c8, B, c9, da, db int32
	var a1, dc, dd, as, at, au, de, R, df, dg, dh, di, dj, S, dk, dl int32
	var dm, dn, av, aw, ax, ay, do, dp, dq, dr, ds, dt, du, dv, a2, a3 int32
	var dw, dx, C, dy, dz, dA, dB, dC, dD, dE, T, dF, dG, dH, a4, dI int32
	var a5, dJ, dK, a6, az, a7, dL, a8, dM, a9, ba, bb, e, aA, n, dN int32
	var dO, bc, aB, bd, dP, dQ, be, U, D, dR, bf, dS, dT, dU, aC, bg int32
	var dV, bh, V, dW, aD, dX, dY, dZ, d0, d1, f, d2, d3, d4, d5, d6 int32
	var d7, d8, aE, aF, aG, W, bi, X, Y, d9, ea, eb, ec, ed, ee, ef int32
	var aH, eg, eh, g, bj, aI, E, ei, bk, bl, ej, ek, F, el, em, bm int32
	var aJ, aK, en, eo, bn, ep, eq, bo, bp, bq, br, er, es, et, eu, ev int32
	var ew, h, ex, ey, ez, eA, eB, bs, bt, aL, bu, bv, bw, eC, bx, eD int32
	var eE, o, p, q, r, s, eF, eG, eH, eI, eJ, eK, G, eL, eM, eN int32
	_, _ = c0, eo
	Z = 0
	by = m.G1
	if by == 2 {
		goto j
	}
	u = l0
	i = l1
	aa = l2
	aM = Z
	j = Z
k:
	bI = m.G1
	if bI == 2 {
		goto l
	}
	d = Z
m:
	bP = m.G1
	if bP != 0 {
		goto n
	}
	v = base.B2i32(2 <= uint32(u))
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	H = u
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	I = H
	k = v
s:
	bT = m.G1
	aN = 0
	if base.B2i32(bT == aN)|base.B2i32(d == aN) != 0 {
		goto t
	}
	x = I
u:
	co = m.G1
	if co == 0 {
		goto v
	}
	L = i
w:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	dd = m.G1
	if dd == 0 {
		e = x
		aA = L
		n = k
		goto c
	}
	as = x
	at = L
	au = k
z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	a5 = as
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	ba = at
	bb = au
D:
	e = a5
	aA = ba
	n = bb
c:
	dN = m.G1
	if dN == 0 {
		goto E
	}
	U = aA
	D = j
F:
	dR = m.G1
	if D != 0 {
		goto G
	}
	bf = 1
H:
	if bf != 0 {
		goto I
	}
	V = U
J:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	eB = m.G1
	if eB == 0 {
		goto M
	}
	aL = e
	bu = V
	bv = n
	bw = D
N:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bD
	i = bH
	aa = bE
	aM = bF
	j = bG
	goto k
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = s
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 20
	m.StepsLeft = b
	return 0
l:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	d = bO
	goto m
n:
	v = aM
	goto o
p:
	if v != 0 {
		aL = u
		bu = i
		bv = v
		bw = j
		goto N
	}
	H = base.B2i32(u == 0)
	goto q
r:
	if H != 0 {
		as = H
		at = i
		au = v
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	I = bS
	k = 2003
	goto s
t:
	ab = 0
	bU = m.G1
	if bU == 2 {
		goto R
	}
	ac = 10
	ad = I
	ae = ab
	af = ab
S:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto T
	}
	aO = ab
U:
	if base.B2i32(b3 == 0)|base.B2i32(aO == 0) != 0 {
		goto V
	}
	w = af
W:
	cd = m.G1
	if cd == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		o = I
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aQ
	goto u
R:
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
	ac = bZ
	ad = b0
	ae = b1
	af = b2
	goto S
Y:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aP
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aQ = 0
	goto d
T:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aO = ca
	goto U
V:
	aP = 0
	m.StepsLeft = b - 1
	cb = Fn4462(m, aP, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto Y
	}
	w = cb
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ac
	aQ = w
	goto d
v:
	cp = m.G0
	aR = 16
	ag = cp - aR
	m.G0 = ag
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	cq = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn8587(m, cq)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aR
	aU = base.B2i32(base.B2i32(aT != 0) == 0)
	if base.B2i32(aT != 0) == 0 {
		e = x
		aA = aU
		n = k
		goto c
	}
	L = aU
	goto w
x:
	y = 0
	cs = m.G1
	if cs == 2 {
		goto Z
	}
	A = 16898581
	l = y
	aV = y
	aW = y
	ah = y
aa:
	cC = m.G1
	if cC == 2 {
		goto ab
	}
	N = y
ac:
	cJ = m.G1
	if cJ == 0 {
		goto ad
	}
	ai = aV
	c = aW
ae:
	cN = m.G1
	if cN == 0 {
		goto af
	}
	O = ai
ag:
	cO = m.G1
	aY = 0
	if base.B2i32(cO == aY)|base.B2i32(N == aY) != 0 {
		goto ah
	}
	P = O
ai:
	cR = m.G1
	if cR == 0 {
		goto aj
	}
	Q = ah
ak:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	aj = l
am:
	cW = m.G1
	if cW == 0 {
		goto an
	}
	ak = A
	al = aj
	am = P
ao:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(N == 2) != 0 {
		goto ap
	}
e:
	c2 = m.G1
	if c2 == 0 {
		goto aq
	}
f:
	a1 = 1
	dc = m.G1
	if dc == a1 {
		o = x
		p = L
		q = k
		r = j
		s = a1
		goto a
	}
	goto y
Z:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cx
	l = cB
	aV = cy
	aW = cz
	ah = cA
	goto aa
b:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ar
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aq
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	goto f
ab:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	N = cI
	goto ac
ad:
	cK = m.G0
	aX = cK - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	cL = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ai = base.B2i32(cM == 2)
	c = aX
	goto ae
af:
	if ai != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	O = c + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	cP = Fn8829(m, O)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		an = A
		ao = l
		ap = O
		aq = ah
		ar = 0
		goto b
	}
	P = cP
	goto ai
aj:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = cS
	goto ak
al:
	m.StepsLeft = b - 1
	cU = Fn3999(m, 0, P, Q, A, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cV = m.G1
	if cV == aZ {
		an = A
		ao = l
		ap = P
		aq = Q
		ar = aZ
		goto b
	}
	aj = cU
	goto am
an:
	cX = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cY = *(*int32)(unsafe.Add(a, _consts[50]))
	ak = cX
	al = cY
	am = c + 12
	goto ao
ap:
	a0 = 1
	m.StepsLeft = b - 1
	c0 = Fn8711(m, ak, al, a0, am)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == a0 {
		an = ak
		ao = al
		ap = am
		aq = Q
		ar = 2
		goto b
	}
	goto e
aq:
	m.G0 = c + 16
	goto f
A:
	R = 0
	df = m.G1
	if df == 2 {
		goto ar
	}
	av = 10
	aw = R
	ax = R
	ay = R
as:
	do = m.G1
	dp = m.G1
	if dp == 2 {
		goto at
	}
	a2 = R
au:
	if base.B2i32(do == 0)|base.B2i32(a2 == 0) != 0 {
		goto av
	}
	C = ay
aw:
	dy = m.G1
	if dy == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dI = m.G1
	if dI == 1 {
		o = as
		p = at
		q = au
		r = j
		s = 2
		goto a
	}
	a5 = a4
	goto B
ar:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(S)))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = dk
	aw = dl
	ax = dm
	ay = dn
	goto as
ay:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = a3
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(T))) = av
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	a4 = 0
	goto g
at:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a2 = dv
	goto au
av:
	a3 = 0
	m.StepsLeft = b - 1
	dw = Fn4462(m, a3, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto ay
	}
	C = dw
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(C+4))) = av
	a4 = C
	goto g
C:
	dK = m.G0
	a6 = 16
	az = dK - a6
	m.G0 = az
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a7
	dL = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	a8 = Fn8587(m, dL)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + a6
	dM = base.B2i32(a8 != 0)
	if a8 != 0 {
		goto az
	}
	a9 = 2005
aA:
	ba = dM
	bb = a9
	goto D
az:
	a9 = 2004
	goto aA
E:
	dO = m.G0
	bc = 16
	aB = dO - bc
	m.G0 = aB
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bd
	dP = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	dQ = Fn8587(m, dP)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bc
	be = 0
	U = be
	D = base.B2i32(base.B2i32(dQ != 0) == be)
	goto F
G:
	bf = dR
	goto H
I:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 3) != 0 {
		goto aB
	}
	aC = U
aC:
	if aC != 0 {
		goto aD
	}
	bg = 0
aE:
	dV = m.G1
	if dV != 0 {
		goto aF
	}
	bh = bg
aG:
	V = bh
	goto J
aB:
	m.StepsLeft = b - 1
	dT = Fn6426(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = e
		p = U
		q = n
		r = D
		s = 3
		goto a
	}
	aC = dT
	goto aC
aD:
	bg = 2
	goto aE
aF:
	bh = aC
	goto aG
K:
	aD = 0
	dX = m.G1
	if dX == 2 {
		goto aH
	}
	aE = aa
	aF = n
	aG = e
	W = V
	bi = aD
	X = aD
	Y = 3169
aI:
	d9 = m.G1
	if d9 == 2 {
		goto aJ
	}
	aH = aD
aK:
	eg = m.G1
	if eg == 0 {
		goto aL
	}
	aI = aE
	E = bi
aM:
	ei = m.G1
	bk = 0
	if base.B2i32(ei == bk)|base.B2i32(aH == bk) != 0 {
		goto aN
	}
	F = X
aO:
	el = m.G1
	if el == 0 {
		goto aP
	}
	aJ = aI
	aK = Y
aQ:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aH == 1) != 0 {
		goto aR
	}
aS:
	eq = m.G1
	if eq == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eA = m.G1
	if eA == 1 {
		o = e
		p = V
		q = n
		r = D
		s = 4
		goto a
	}
	goto L
aH:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 28
	d1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aE = d2
	aF = d5
	aG = d6
	W = d7
	bi = d8
	X = d4
	Y = d3
	goto aI
i:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = br
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 28
	goto h
aJ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aH = ef
	goto aK
aL:
	eh = m.G0
	g = eh - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	bj = W & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bj
	aI = bj
	E = g
	goto aM
aN:
	bl = 0
	m.StepsLeft = b - 1
	ej = Fn6412(m, aF, aG, bl, -1)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bo = aI
		bp = X
		bq = Y
		br = bl
		goto i
	}
	F = ej
	goto aO
aP:
	if W&2 != 0 {
		goto aU
	}
aV:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bm
	aJ = E + 8
	aK = bm
	goto aQ
aU:
	em = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = em | 262144
	goto aV
aR:
	m.StepsLeft = b - 1
	eo = Fn8783(m, 4742, aJ, F, aK)
	a = m.M
	b = m.StepsLeft
	bn = 1
	ep = m.G1
	if ep == bn {
		bo = aJ
		bp = F
		bq = aK
		br = bn
		goto i
	}
	goto aS
aT:
	m.G0 = E + 32
	goto h
M:
	bs = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bs == 10 {
		goto aW
	}
	bt = bs
aX:
	m.StepsLeft = b
	return bt
aW:
	bt = 0
	goto aX
O:
	bx = 1
	m.StepsLeft = b - 1
	Fn8600(m, aL, 0, bx)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bx {
		o = aL
		p = bu
		q = bv
		r = bw
		s = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3810(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, p, U, V, W, X, c, z, h, A, Y int32
	var Z, aa, ab, ac, ad, ae, i, af, ag, B, d, j, ah, ai, C, D int32
	var E, k, e, aj, v, F, ak, G, al, am, an, H, ao, l, ap, aq int32
	var ar, as, I, at, J, w, au, av, K, aw, x, ax, f, n, o, ay int32
	var az, aA, L, N, O, aB, aC, y, aD, aE, aF, q, r, s, t, aG int32
	var aH, aI, aJ, aK, aL, u, aM, aN, aO int32
	g = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	z = g
	h = g
	A = g
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	i = g
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	d = z
	j = A
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	E = g
	k = d
	e = h
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
l:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(i == G) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	w = k
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	x = c
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	f = x
	n = w
	o = e
b:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	L = f
	N = n
	O = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	y = L
A:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = U
	z = V
	h = X
	A = W
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	m.StepsLeft = b
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = ae
	goto f
g:
	ag = m.G0
	B = ag - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	j = B
	goto h
i:
	if d != 0 {
		f = c
		n = d
		o = h
		goto b
	}
	if c&3 != 0 {
		f = c
		n = d
		o = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		f = c
		n = d
		o = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	k = D
	e = C
	goto j
k:
	v = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 17964884 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if F != 0 {
		v = F
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, k, 17964884)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		q = c
		r = k
		s = e
		t = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if e&1 == 0 {
		goto F
	}
	l = H
G:
	if l == 0 {
		L = c
		N = k
		O = e
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+76)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))))
	ar = aq | 8
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = as + 248
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	J = at + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	w = J
	goto r
F:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	l = ao
	goto G
s:
	m.StepsLeft = b - 1
	av = Fn8776(m, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		q = c
		r = w
		s = e
		t = K
		goto a
	}
	x = av
	goto t
u:
	m.G0 = j + 16
	m.StepsLeft = b
	return x
v:
	m.StepsLeft = b - 1
	Fn4019(m, f, 16831150)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		q = f
		r = n
		s = o
		t = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aC = *(*int32)(unsafe.Add(a, _consts[52]))
	y = aC
	goto A
B:
	m.StepsLeft = b - 1
	Fn3992(m, y, 16831059, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		q = y
		r = N
		s = O
		t = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, c, o int32
	var p, q, L, h, i, al, am, an, ao, ap, aq, ar, j, as, f, at int32
	var au, N, O, D, r, g, av, s, E, F, aw, P, ax, ay, Q, az int32
	var R, aA, S, G, aB, T, t, u, aC, k, aD, aE, U, aF, H, aG int32
	var I, J, aH, aI, V, W, aJ, X, Y, K, aK, l, v, w, x, aL int32
	var aM, aN, y, z, A, B, C, aO, aP, aQ, aR, aS, aT, e, aU, aV int32
	var aW int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	c = l0
	o = l1
	p = l2
	q = l3
	L = n
	h = n
	i = n
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	j = n
f:
	as = m.G1
	if as != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	D = f
	r = h
	g = i
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	F = D
l:
	aw = m.G1
	P = 0
	if base.B2i32(aw == P)|base.B2i32(j == P) != 0 {
		goto m
	}
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	Q = F
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	t = Q
	u = r
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	k = t
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	H = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	J = H
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	V = J
	W = k
A:
	aJ = m.G1
	if aJ != 0 {
		goto B
	}
	X = o
C:
	Y = V
	K = X
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	l = Y
	v = K
	w = u
	x = g
b:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ae
	o = ak
	p = af
	q = ag
	L = ah
	h = ai
	i = aj
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = C
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 28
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
	f = L
	goto h
i:
	if f != 0 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	if c&3 != 0 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	O = N & -2
	D = O
	r = N
	g = O
	goto j
k:
	s = D
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17965272 {
		Q = s
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto I
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, g, 17965272)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = c
		z = F
		A = r
		B = g
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = c + 20
	if r&1 == 0 {
		goto J
	}
	S = R
K:
	m.StepsLeft = b - 1
	G = Fn3086(m, p, q)
	a = m.M
	b = m.StepsLeft
	if G == 2 {
		goto L
	}
	T = G
M:
	t = T & -3
	u = G
	goto r
J:
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aA
	goto K
L:
	aB = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aB
	goto M
s:
	if t != 0 {
		V = c
		W = t
		goto A
	}
	k = 0
	goto t
u:
	m.StepsLeft = b - 1
	aE = Fn3961(m, c, o)
	a = m.M
	b = m.StepsLeft
	U = 1
	aF = m.G1
	if aF == U {
		y = c
		z = k
		A = u
		B = g
		C = U
		goto a
	}
	H = aE
	goto v
w:
	I = H & -3
	if I != 0 {
		Y = I
		K = k
		goto D
	}
	J = I
	goto x
y:
	m.StepsLeft = b - 1
	Fn3074(m, p, q, 6)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		y = J
		z = k
		A = u
		B = g
		C = 2
		goto a
	}
	goto z
B:
	X = W
	goto C
E:
	m.StepsLeft = b
	return K
F:
	m.StepsLeft = b - 1
	Fn4019(m, l, 16778307)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = l
		z = v
		A = w
		B = x
		C = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bI, bJ, bK, bL, bM, h, bN, bO, bP, bQ, bR, bS, o, p, aV int32
	var am, J, K, bT, bU, bV, bW, bX, bY, bZ, i, b0, b1, an, c, b2 int32
	var aW, ao, b3, b4, b5, b6, b7, ap, b8, b9, ca, d, aX, aY, cb, cc int32
	var cd, ce, cf, cg, ch, q, ci, cj, aZ, L, j, ck, cl, cm, r, cn int32
	var a0, co, a1, cp, cq, aq, cr, s, cs, a2, ct, a3, cu, ar, cv, N int32
	var cw, cx, cy, a4, cz, cA, a5, O, a6, cB, cC, cD, a7, cE, P, Q int32
	var R, cF, cG, cH, cI, cJ, cK, as, cL, cM, cN, a8, cO, at, cP, au int32
	var a9, S, av, cQ, ba, cR, cS, cT, cU, cV, bb, cW, cX, T, bc, cY int32
	var aw, cZ, c0, c1, c2, c3, c4, c5, c6, bd, c7, c8, ax, c9, be, da int32
	var db, ay, dc, dd, de, df, dg, dh, bf, di, dj, dk, bg, bh, dl, U int32
	var dm, az, bi, dn, do, V, bj, W, t, u, v, dp, aA, dq, dr, ds int32
	var dt, du, w, dv, dw, dx, dy, dz, k, e, X, bk, bl, dA, dB, dC int32
	var dD, dE, dF, dG, bm, dH, dI, aB, dJ, aC, aD, aE, dK, aF, f, bn int32
	var dL, dM, aG, dN, Y, dO, bo, aH, dP, Z, dQ, dR, dS, bp, dT, bq int32
	var x, dU, dV, aI, dW, dX, dY, dZ, d0, d1, d2, y, d3, d4, d5, br int32
	var d6, aJ, d7, bs, aa, aK, d8, d9, ab, ea, bt, eb, ec, ed, ee, ef int32
	var aL, eg, eh, ei, ac, aM, ad, ej, ek, el, em, en, eo, ep, aN, eq int32
	var bu, er, es, ae, et, bv, eu, ev, bw, bx, ew, ex, ey, ez, eA, eB int32
	var aO, eC, eD, eE, by, eF, aP, eG, aQ, eH, af, eI, eJ, eK, eL, eM int32
	var aR, eN, eO, eP, z, bz, bA, eQ, eR, eS, eT, eU, eV, eW, A, eX int32
	var eY, bB, bC, g, bD, B, eZ, e0, e1, bE, e2, e3, aS, e4, ag, e5 int32
	var C, e6, e7, bF, e8, ah, e9, bG, fa, ai, fb, fc, fd, bH, fe, aT int32
	var ff, fg, fh, aj, ak, al, fi, fj, fk, fl, fm, fn, aU, fo, fp, fq int32
	var fr, fs, ft, D, E, F, G, H, I, fu, fv, fw, fx, fy, fz, l int32
	var fA, fB, fC int32
	n = 0
	bI = m.G1
	if bI == 2 {
		goto o
	}
	o = l0
	p = l1
	aV = n
	am = n
	J = n
	K = n
p:
	bT = m.G1
	if bT == 2 {
		goto q
	}
	i = n
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	c = aV
t:
	b2 = m.G1
	aW = 0
	if base.B2i32(b2 == aW)|base.B2i32(i == aW) != 0 {
		goto u
	}
	at = o
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	S = at
	av = am
x:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	U = p
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	W = S
	t = av
	u = J
	v = K
B:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	aJ = U
D:
	d7 = m.G1
	if d7 == 0 {
		goto E
	}
	aa = W
	aK = aJ
F:
	d8 = m.G1
	if d8 == 0 {
		goto G
	}
	ab = aK
H:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	aP = aa
J:
	eG = m.G1
	if eG == 0 {
		goto K
	}
	aQ = aP
L:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
d:
	fs = m.G1
	if fs == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = bN
	p = bS
	aV = bO
	am = bP
	J = bQ
	K = bR
	goto p
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = I
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	m.StepsLeft = b
	return 0
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	i = bZ
	goto r
s:
	b1 = m.G0
	an = b1 - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = o
	c = an
	goto t
u:
	ao = 0
	b3 = m.G1
	if b3 == 2 {
		goto O
	}
	d = o
	aX = ao
	aY = ao
P:
	cb = m.G1
	if cb == 2 {
		goto Q
	}
	q = ao
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
	L = aX
	j = aY
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	r = L
V:
	cn = m.G1
	if r != 0 {
		goto W
	}
	a0 = 1
X:
	if a0 != 0 {
		goto Y
	}
	s = r
Z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(q == 1) != 0 {
		goto aa
	}
	ar = d
ab:
	cv = m.G1
	if cv == 0 {
		goto ac
	}
	N = ar
ad:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(q == 2) != 0 {
		goto ae
	}
	a4 = N
af:
	cz = m.G1
	if cz == 0 {
		goto ag
	}
	a5 = a4
ah:
	O = a5
	a6 = s
ai:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(q == 3) != 0 {
		goto aj
	}
	a7 = O
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		D = o
		E = p
		F = am
		G = J
		H = K
		I = 0
		goto a
	}
	at = a8
	goto v
O:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	d = b8
	aX = ca
	aY = b9
	goto P
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = R
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(as))) = P
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = j
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	a8 = 0
	goto e
Q:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	q = ch
	goto R
S:
	cj = m.G0
	aZ = cj - 16
	m.G0 = aZ
	L = base.B2i32(d == 0)
	j = aZ
	goto T
U:
	if L != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if cl&31 == 5 {
		O = d
		a6 = L
		goto ai
	}
f:
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	r = cm
	goto V
W:
	a0 = cn
	goto X
Y:
	co = m.G1
	a1 = 0
	if base.B2i32(co == a1)|base.B2i32(q == a1) != 0 {
		goto am
	}
	aq = r
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
ap:
	s = aq
	goto Z
am:
	m.StepsLeft = b - 1
	cp = Fn7938(m, 16856475, 7)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		P = d
		Q = r
		R = 0
		goto b
	}
	aq = cp
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[53])) = aq
	goto ap
aa:
	a2 = 0
	m.StepsLeft = b - 1
	ct = Fn8762(m, d, s, a2, a2, d)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cu = m.G1
	if cu == a3 {
		P = d
		Q = s
		R = a3
		goto b
	}
	ar = ct
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ar
	N = j + 12
	goto ad
ae:
	m.StepsLeft = b - 1
	cx = Fn7605(m, N)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		P = N
		Q = s
		R = 2
		goto b
	}
	a4 = cx
	goto af
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = cA
	goto ah
aj:
	m.StepsLeft = b - 1
	cC = Fn4282(m, O)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		P = O
		Q = a6
		R = 3
		goto b
	}
	a7 = cC
	goto ak
al:
	m.G0 = j + 16
	a8 = a7
	goto e
w:
	au = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	S = a9
	av = au
	goto x
y:
	ba = 0
	cR = m.G1
	if cR == 2 {
		goto aq
	}
	T = S
	bc = ba
ar:
	cY = m.G1
	if cY != 0 {
		goto as
	}
	aw = 0
at:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto au
	}
	bd = ba
av:
	if base.B2i32(cZ == 0)|base.B2i32(bd == 0) != 0 {
		goto aw
	}
	ax = T
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = 1
	dl = m.G1
	if dl == bh {
		D = S
		E = p
		F = av
		G = J
		H = K
		I = bh
		goto a
	}
	U = bg
	goto z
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
	*(*int32)(unsafe.Add(a, uint32(bf))) = T
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aw
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	bg = 0
	goto g
aq:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bb)))
	cX = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	T = cW
	bc = cX
	goto ar
as:
	aw = bc
	goto at
au:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bd = c6
	goto av
aw:
	m.StepsLeft = b - 1
	c7 = Fn3567(m, T)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto az
	}
	ax = c7
	goto ax
ay:
	if ax < 0 {
		ay = aw
		goto h
	}
	be = ax & 16777215
	da = *(*int32)(unsafe.Add(a, _consts[7]))
	if da <= be {
		ay = 0
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(be<<4)+uint32(_consts[8])))
	ay = db
h:
	bg = ay
	goto g
A:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = az + 16
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if dn&32 != 0 {
		goto aA
	}
	V = bi
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(az+12)))
	W = V
	t = bj
	u = V
	v = bj + V
	goto B
aA:
	do = *(*int32)(unsafe.Add(a, uint32(bi)))
	V = do
	goto aB
C:
	aA = 0
	dq = m.G1
	if dq == 2 {
		goto aC
	}
	k = u
	e = v
	X = U
	bk = aA
	bl = aA
aD:
	dA = m.G1
	if dA == 2 {
		goto aE
	}
	bm = aA
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	aC = k
	aD = bk
	aE = bl
aH:
	dK = m.G1
	if dK == 0 {
		goto aI
	}
	aF = aE
aJ:
	f = aC
	bn = aD
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto aL
	}
	aG = bn
aM:
	dN = m.G1
	if dN == 0 {
		goto aN
	}
	aH = aG
aO:
	dP = m.G1
	Z = 0
	dQ = m.G1
	if base.B2i32(aF&base.B2i32(dP == Z) == Z)&(base.B2i32(dQ == Z)|base.B2i32(bm == Z)) != 0 {
		goto aP
	}
	bp = aH
aQ:
	dT = m.G1
	if dT != 0 {
		goto aR
	}
	bq = bp + f
aS:
	x = bq
aT:
	dU = m.G1
	if dU == 0 {
		goto aU
	}
aV:
	aI = x
i:
	dW = m.G1
	if dW == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d6 = m.G1
	if d6 == 1 {
		D = W
		E = U
		F = t
		G = u
		H = v
		I = 2
		goto a
	}
	aJ = br
	goto D
aC:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = dv
	e = dz
	X = dw
	bk = dx
	bl = dy
	goto aD
aX:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aF
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	br = 0
	goto j
aE:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bm = dG
	goto aF
aG:
	if uint32(k) < uint32(e) {
		goto aY
	}
	aB = k
aZ:
	m.StepsLeft = b - 1
	dJ = Fn3563(m, X)
	a = m.M
	b = m.StepsLeft
	aC = aB
	aD = dJ
	aE = base.B2i32(uint32(e) <= uint32(aB))
	goto aH
aY:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aB = base.B2i32(dI == 47) + k
	goto aZ
aI:
	if aE != 0 {
		aI = aC
		goto i
	}
	aF = base.B2i32(uint32(aD) < 3)
	goto aJ
aL:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aG = base.B2i32(dM != 47)
	goto aM
aN:
	if aG != 0 {
		aH = 1
		goto aO
	}
	Y = f + 1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(Y) {
		aI = f
		goto i
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bo = Y + 1
	if dO == 47 {
		Y = bo
		goto a0
	}
	x = bo - 1
	goto aT
aP:
	m.StepsLeft = b - 1
	dR = Fn3607(m, f, e, X)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aX
	}
	bp = dR
	goto aQ
aR:
	bq = f
	goto aS
aU:
	dV = base.B2i32(uint32(x) < uint32(e))
	if uint32(x) < uint32(e) {
		f = x
		bn = dV
		goto aK
	}
	goto aV
aW:
	br = aI
	goto j
E:
	bs = aJ - W
	aa = bs
	aK = base.B2i32(t <= bs)
	goto F
G:
	if aK != 0 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = d9
	goto H
I:
	bt = 0
	eb = m.G1
	if eb == 2 {
		goto a1
	}
	ac = ab
	aM = bt
	ad = aa
a2:
	ej = m.G1
	if ej == 2 {
		goto a3
	}
	aN = bt
a4:
	eq = m.G1
	bu = 0
	if base.B2i32(eq == bu)|base.B2i32(aN == bu) != 0 {
		goto a5
	}
	ae = ad
a6:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aN == 1) != 0 {
		goto a7
	}
a8:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		D = aa
		E = ab
		F = t
		G = u
		H = v
		I = 3
		goto a
	}
	aP = by
	goto J
a1:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aL)))
	eh = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ac = eg
	aM = eh
	ad = ei
	goto a2
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bx
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ac
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bw
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	by = 0
	goto k
a3:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aN = ep
	goto a4
a5:
	m.StepsLeft = b - 1
	er = Fn7621(m, ac, aM, ad)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bw = ad
		bx = 0
		goto l
	}
	ae = er
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn7607(m, ae, ac)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eu = m.G1
	if eu == bv {
		bw = ae
		bx = bv
		goto l
	}
	goto a8
a9:
	by = ae
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	aQ = c + 12
	goto L
M:
	af = 0
	eI = m.G1
	if eI == 2 {
		goto ba
	}
	z = aQ
	bz = af
	bA = af
bb:
	eQ = m.G1
	if eQ == 2 {
		goto bc
	}
	A = af
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
	g = bz
	bD = af
	B = bA
bf:
	eZ = m.G1
	if eZ == 0 {
		goto bg
	}
bh:
	e1 = m.G1
	bE = 0
	if base.B2i32(e1 == bE)|base.B2i32(A == bE) != 0 {
		goto bi
	}
	aS = g
bj:
	e4 = m.G1
	if e4 == 0 {
		goto bk
	}
bl:
	ag = aS
bm:
	e5 = m.G1
	if e5 != 0 {
		goto bn
	}
	C = B + 12
bo:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(A == 1) != 0 {
		goto bp
	}
	ah = ag
bq:
	e9 = m.G1
	if e9 == 0 {
		goto br
	}
	ai = ah
bs:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(A == 2) != 0 {
		goto bt
	}
bu:
	fd = m.G1
	if fd == 0 {
		goto bv
	}
	bH = ai
bw:
	fe = m.G1
	if fe == 0 {
		goto bx
	}
	aT = bH
by:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(A == 3) != 0 {
		goto bz
	}
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fr = m.G1
	if fr == 1 {
		D = aQ
		E = ab
		F = t
		G = u
		H = v
		I = 4
		goto a
	}
	goto d
ba:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 12
	eM = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aR)))
	eO = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	z = eN
	bz = eO
	bA = eP
	goto bb
c:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = al
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = B
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	goto m
bc:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	A = eW
	goto bd
be:
	eY = m.G0
	bB = eY - 16
	m.G0 = bB
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	g = bC
	bD = base.B2i32(bC == 0)
	B = bB
	goto bf
bg:
	if bD != 0 {
		goto n
	}
	if g&3 != 0 {
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e0&31 == 5 {
		ag = g
		goto bm
	}
n:
	goto bh
bi:
	m.StepsLeft = b - 1
	e2 = Fn6093(m, g, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		aj = z
		ak = g
		al = 0
		goto c
	}
	aS = e2
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	goto bl
bn:
	C = z
	goto bo
bp:
	m.StepsLeft = b - 1
	e7 = Fn7613(m, ag, C)
	a = m.M
	b = m.StepsLeft
	bF = 1
	e8 = m.G1
	if e8 == bF {
		aj = C
		ak = ag
		al = bF
		goto c
	}
	ah = e7
	goto bq
br:
	if ah != 0 {
		bH = ah
		goto bw
	}
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	fa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if fa != 0 {
		aT = bG
		goto by
	}
	ai = bG
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3992(m, ai, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		aj = C
		ak = ai
		al = 2
		goto c
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	m.G0 = B + 16
	goto m
bz:
	m.StepsLeft = b - 1
	Fn3992(m, aT, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		aj = C
		ak = aT
		al = 3
		goto c
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return ft
}
func Fn4254(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, bU, bV, bW, l int32
	var aV, aW, aX, aY, ai, aj, aZ, bX, bY, bZ, b0, b1, b2, b3, x, b4 int32
	var a0, b5, y, z, A, b6, a1, ak, al, B, n, am, an, b7, a2, C int32
	var b8, b9, ca, cb, cc, D, cd, ce, cf, cg, q, a3, a4, E, ch, ci int32
	var cj, ck, cl, cm, cn, F, co, cp, a5, G, r, cq, s, cr, a6, a7 int32
	var cs, ct, ao, cu, H, a8, cv, cw, I, J, cx, cy, a9, cz, ba, K int32
	var bb, bc, cA, bd, ap, aq, cB, cC, L, cD, cE, cF, be, bf, cG, ar int32
	var as, at, au, cH, cI, cJ, cK, cL, cM, N, cN, cO, cP, bg, cQ, O int32
	var cR, t, av, P, aw, cS, Q, cT, cU, cV, cW, cX, o, cY, cZ, c0 int32
	var c1, c2, c3, ax, i, R, bh, bi, bj, c4, c5, c6, c7, c8, c9, da int32
	var bk, db, dc, ay, az, aA, dd, bl, aB, g, bm, S, de, df, aC, dg int32
	var T, dh, bn, aD, di, U, dj, dk, dl, bo, dm, bp, aE, V, dn, do int32
	var aF, dp, dq, dr, ds, dt, du, dv, p, dw, dx, dy, bq, br, dz, c int32
	var dA, dB, bs, dC, bt, dD, dE, aG, aH, dF, W, dG, dH, dI, dJ, dK int32
	var X, dL, dM, dN, dO, u, bu, bv, Y, dP, dQ, dR, dS, dT, dU, dV int32
	var Z, dW, dX, bw, aa, v, dY, w, dZ, bx, by, d0, d1, aI, d2, ab int32
	var bz, d3, d4, ac, ad, d5, d6, bA, d7, bB, ae, bC, bD, d8, bE, aJ int32
	var aK, d9, ea, af, eb, ec, ed, bF, bG, ee, aL, aM, aN, aO, ef, eg int32
	var eh, ei, ej, ek, ag, el, em, en, bH, eo, d, ep, eq, ah, bI, er int32
	var j, k, es, bJ, aP, et, aQ, aR, aS, aT, aU, eu, ev, ew, ex, ey int32
	var ez, h, eA, eB, eC int32
	e = 0
	bK = m.G1
	if bK == 2 {
		goto l
	}
	l = l0
	aV = e
	aW = e
	aX = e
	aY = e
	ai = e
	aj = e
	aZ = e
m:
	bX = m.G1
	if bX == 2 {
		goto n
	}
	x = e
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	al = aV
	B = aW
	n = aX
	am = aY
	an = aZ
q:
	b7 = m.G1
	a2 = 0
	if base.B2i32(b7 == a2)|base.B2i32(x == a2) != 0 {
		goto r
	}
	O = al
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	t = ai
u:
	av = O
	P = B
	aw = aj
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	c = P
x:
	dA = m.G1
	if dA == 0 {
		goto y
	}
	aG = av
	aH = aw
z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(x == 2) != 0 {
		goto A
	}
	d = aG
B:
	ep = m.G1
	if ep == 0 {
		goto C
	}
D:
	j = d
	k = c
a:
	es = m.G1
	if es != 0 {
		goto E
	}
	bJ = j
F:
	aP = bJ
e:
	et = m.G1
	if et == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = bP
	aV = bW
	aW = bQ
	aX = bR
	aY = bS
	ai = bT
	aj = bU
	aZ = bV
	goto m
b:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aU
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = an
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 32
	m.StepsLeft = b
	return 0
n:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	x = b3
	goto o
p:
	a0 = l + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(z) <= uint32(y) {
		ak = y
		goto f
	}
	A = y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b6 != 47 {
		ak = A
		goto f
	}
	a1 = A + 1
	if a1 != z {
		A = a1
		goto H
	}
	ak = z
f:
	al = a0
	B = z
	n = y
	am = ak
	an = b5
	goto q
r:
	C = 0
	b8 = m.G1
	if b8 == 2 {
		goto I
	}
	q = n
	a3 = C
	a4 = C
	E = C
J:
	ch = m.G1
	if ch == 2 {
		goto K
	}
	F = C
L:
	co = m.G1
	if co == 0 {
		goto M
	}
	G = a3
	r = a4
N:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	s = G
P:
	cr = m.G1
	a6 = 0
	if base.B2i32(cr == a6)|base.B2i32(F == a6) != 0 {
		goto Q
	}
	ao = q
R:
	cu = m.G1
	if cu == 0 {
		K = ao
		bb = s
		bc = E
		goto S
	}
	H = ao
	a8 = s
T:
	cv = m.G1
	if cv == 0 {
		goto U
	}
	I = a8
	J = E
V:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(F == 1) != 0 {
		goto W
	}
	ba = H
X:
	K = ba
	bb = I
	bc = J
S:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	ap = bb
	aq = bc
Z:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	L = ap
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(F == 2) != 0 {
		goto ac
	}
	be = L
ad:
	bf = be
ae:
	cG = m.G1
	if cG == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cQ = m.G1
	if cQ == 1 {
		aQ = al
		aR = B
		aS = ai
		aT = aj
		aU = 0
		goto b
	}
	O = bg
	goto s
I:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q = cd
	a3 = cg
	a4 = ce
	E = cf
	goto J
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = au
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	bg = 0
	goto g
K:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	F = cn
	goto L
M:
	cp = m.G0
	a5 = cp - 16
	m.G0 = a5
	G = 0
	r = a5
	goto N
O:
	if G != 0 {
		H = q
		a8 = G
		goto T
	}
	s = r + 12
	goto P
Q:
	a7 = 1
	m.StepsLeft = b - 1
	cs = Fn9728(m, q, s, 18889364, 18889368, a7)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == a7 {
		ar = q
		as = s
		at = E
		au = 0
		goto c
	}
	ao = cs
	goto R
U:
	cw = *(*int32)(unsafe.Add(a, _consts[54]))
	I = r + 12
	J = cw
	goto V
W:
	m.StepsLeft = b - 1
	cy = Fn9747(m, H, I, 18889364, J)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cz = m.G1
	if cz == a9 {
		ar = H
		as = I
		at = J
		au = a9
		goto c
	}
	ba = cy
	goto X
Y:
	bd = -1
	ap = bd
	aq = base.B2i32(K != bd)
	goto Z
aa:
	if aq != 0 {
		cC = *(*int32)(unsafe.Add(a, _consts[55]))
		L = cC
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 44
	bf = ap
	goto ae
ac:
	m.StepsLeft = b - 1
	cE = Fn9723(m, K, L)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ar = K
		as = L
		at = aq
		au = 2
		goto c
	}
	be = cE
	goto ad
af:
	m.G0 = r + 16
	bg = bf
	goto g
t:
	if O != 0 {
		j = O
		k = B
		goto a
	}
	t = n + 1
	goto u
w:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto ag
	}
	ax = am
	i = P
	R = an
	bh = Q
	bi = Q
	bj = Q
ah:
	c4 = m.G1
	if c4 == 2 {
		goto ai
	}
	bk = Q
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
	ay = bh
	az = bi
	aA = bj
al:
	dd = m.G1
	if dd == 0 {
		goto am
	}
	bl = az
	aB = aA
an:
	g = ax
	bm = ay
	S = bl
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto ap
	}
	aC = bm
aq:
	dg = m.G1
	if dg == 0 {
		goto ar
	}
	aD = aC
as:
	di = m.G1
	U = 0
	dj = m.G1
	if base.B2i32(aB&base.B2i32(di == U) == U)&(base.B2i32(dj == U)|base.B2i32(bk == U)) != 0 {
		goto at
	}
	bo = aD
au:
	dm = m.G1
	if dm != 0 {
		goto av
	}
	bp = bo + g
aw:
	aE = S
	V = bp
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
az:
	aF = aE
h:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	br = 1
	dz = m.G1
	if dz == br {
		aQ = av
		aR = P
		aS = t
		aT = aw
		aU = br
		goto b
	}
	c = bq
	goto x
ag:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ax = cY
	i = c3
	R = cZ
	bh = c0
	bi = c1
	bj = c2
	goto ah
aB:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aB
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	bq = 0
	goto i
ai:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bk = da
	goto aj
ak:
	m.StepsLeft = b - 1
	dc = Fn3563(m, R)
	a = m.M
	b = m.StepsLeft
	ay = dc
	az = 0
	aA = base.B2i32(uint32(i) <= uint32(ax))
	goto al
am:
	if aA != 0 {
		aF = az
		goto h
	}
	bl = 0
	aB = base.B2i32(uint32(ay) < 3)
	goto an
ap:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aC = base.B2i32(df != 47)
	goto aq
ar:
	if aC != 0 {
		aD = 1
		goto as
	}
	T = g + 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(T) {
		aF = S
		goto h
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bn = T + 1
	if dh == 47 {
		T = bn
		goto aC
	}
	aE = g
	V = bn - 1
	goto ax
at:
	m.StepsLeft = b - 1
	dk = Fn3607(m, g, i, R)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aB
	}
	bo = dk
	goto au
av:
	bp = g
	goto aw
ay:
	do = base.B2i32(uint32(V) < uint32(i))
	if uint32(V) < uint32(i) {
		g = V
		bm = do
		S = aE
		goto ao
	}
	goto az
aA:
	bq = aF
	goto i
y:
	if c == 0 {
		goto aD
	}
	dB = base.B2i32(c != t)
	if c != t {
		bt = dB
		goto j
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dC = base.B2i32(bs != 46)
	if bs != 46 {
		bt = dC
		goto j
	}
	j = 0
	k = c
	goto a
aD:
	j = 0
	k = c
	goto a
j:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dE)
	aG = bt
	aH = dD
	goto z
A:
	W = 0
	dG = m.G1
	if dG == 2 {
		goto aE
	}
	u = n
	bu = W
	bv = W
	Y = W
aF:
	dP = m.G1
	if dP == 2 {
		goto aG
	}
	Z = W
aH:
	dW = m.G1
	if dW == 0 {
		goto aI
	}
	aa = bu
	v = bv
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	w = aa
aL:
	dZ = m.G1
	bx = 0
	if base.B2i32(dZ == bx)|base.B2i32(Z == bx) != 0 {
		goto aM
	}
	aI = u
aN:
	d2 = m.G1
	if d2 == 0 {
		ae = aI
		bC = w
		bD = Y
		goto aO
	}
	ab = aI
	bz = w
aP:
	d3 = m.G1
	if d3 == 0 {
		goto aQ
	}
	ac = bz
	ad = Y
aR:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(Z == 1) != 0 {
		goto aS
	}
	bB = ab
aT:
	ae = bB
	bC = ac
	bD = ad
aO:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
	aJ = bC
	aK = bD
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
	af = aJ
aX:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(Z == 2) != 0 {
		goto aY
	}
	bF = af
aZ:
	bG = bF
a0:
	ee = m.G1
	if ee == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G1
	if eo == 1 {
		aQ = aG
		aR = c
		aS = t
		aT = aH
		aU = 2
		goto b
	}
	d = bH
	goto B
aE:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	u = dL
	bu = dO
	bv = dM
	Y = dN
	goto aF
d:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aO
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aN
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	bH = 0
	goto k
aG:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	Z = dV
	goto aH
aI:
	dX = m.G0
	bw = dX - 16
	m.G0 = bw
	aa = 0
	v = bw
	goto aJ
aK:
	if aa != 0 {
		ab = u
		bz = aa
		goto aP
	}
	w = v + 12
	goto aL
aM:
	by = 1
	m.StepsLeft = b - 1
	d0 = Fn9728(m, u, w, 18889364, 18889368, by)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == by {
		aL = u
		aM = w
		aN = Y
		aO = 0
		goto d
	}
	aI = d0
	goto aN
aQ:
	d4 = *(*int32)(unsafe.Add(a, _consts[54]))
	ac = v + 12
	ad = d4
	goto aR
aS:
	m.StepsLeft = b - 1
	d6 = Fn9747(m, ab, ac, 18889364, ad)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d7 = m.G1
	if d7 == bA {
		aL = ab
		aM = ac
		aN = ad
		aO = bA
		goto d
	}
	bB = d6
	goto aT
aU:
	bE = -1
	aJ = bE
	aK = base.B2i32(ae != bE)
	goto aV
aW:
	if aK != 0 {
		ea = *(*int32)(unsafe.Add(a, _consts[55]))
		af = ea
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 44
	bG = aJ
	goto a0
aY:
	m.StepsLeft = b - 1
	ec = Fn9723(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		aL = ae
		aM = af
		aN = aK
		aO = 2
		goto d
	}
	bF = ec
	goto aZ
a1:
	m.G0 = v + 16
	bH = bG
	goto k
C:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aH)
	if d < 0 {
		goto a2
	}
	er = base.B2i32(d == 0)
	if d == 0 {
		av = d
		P = c
		aw = er
		goto v
	}
	goto D
a2:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	if eq != 1 {
		j = d
		k = c
		goto a
	}
	ah = 0
	bI = *(*int32)(unsafe.Add(a, _consts[56]))
	switch bI - 44 {
	case 0, 11:
		aP = ah
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		j = d
		k = ah
		goto a
	default:
	}
	if bI != 20 {
		j = d
		k = ah
		goto a
	}
	aP = ah
	goto e
E:
	bJ = k
	goto F
G:
	m.StepsLeft = b
	return aP
}
func Fn4479(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var i, C, D, E, F, G, j, H, I, J, K, b, t, u, v, L int32
	var N, O, P, Q, R, S, w, T, U, x, y, k, g, d, V, f int32
	var W, X, z, Y, Z, aa, p, ab, ac, ad, ae, l, q, af, ag, ah int32
	var n, ai, r, aj, ak, A, s, al, am, h, an, B, c, ao, ap, aq int32
	var ar, as, at, au, o, av, aw, ax int32
	i = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	b = l0
	t = i
	u = i
	v = i
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	w = i
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	k = t
	g = u
	d = v
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	f = k
k:
	W = m.G1
	if W == 0 {
		goto l
	}
m:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(w == z) != 0 {
		goto n
	}
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	A = f
u:
	s = A
v:
	al = m.G1
	if al == 0 {
		goto w
	}
	h = s
b:
	an = m.G1
	if an != 0 {
		goto x
	}
	B = 1
y:
	c = B
a:
	ao = m.G1
	if ao == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = H
	t = I
	u = K
	v = J
	goto e
A:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = e
	return 0
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = S
	goto g
h:
	U = m.G0
	x = U - 16
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = base.B2i32(y == 0)
	g = y
	d = x
	goto i
j:
	if k != 0 {
		h = k
		goto b
	}
	f = g & 31
	goto k
l:
	switch f {
	case 0, 26, 28, 29, 30:
		h = f
		goto b
	case 1:
		goto s
	case 2:
		goto q
	default:
		s = f
		goto v
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = 27
	goto m
n:
	m.StepsLeft = e - 1
	Fn4012(m, 16781800, d)
	a = m.M
	e = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto A
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = 1
	ab = *(*int32)(unsafe.Add(a, _consts[57]))
	if ab == b {
		c = p
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac == 0 {
		h = p
		goto b
	}
	if g&8223 != 8194 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+68)))
	ae = *(*int32)(unsafe.Add(a, _consts[58]))
	if ad == ae {
		c = p
		goto a
	}
	l = 0
	q = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if q == l {
		n = l
		goto c
	}
	if q&3 != 0 {
		n = l
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af&31 != 2 {
		n = l
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+68)))
	n = base.B2i32(ah != b)
c:
	c = n
	goto a
B:
	c = 0
	goto a
t:
	r = 1
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	if aj == b {
		c = r
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[58]))
	if ak == b {
		c = r
		goto a
	}
	A = r
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am == 0 {
		h = s
		goto b
	}
	c = 0
	goto a
x:
	B = h
	goto y
z:
	m.G0 = d + 16
	m.StepsLeft = e
	return c
}
func Fn4538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, c, j, w, am int32
	var an, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, ao, ap, be, R, l int32
	var bf, bg, S, aq, bh, x, ar, as, n, d, bi, at, bj, au, y, bk int32
	var bl, bm, bn, bo, T, bp, bq, br, o, av, aw, bs, bt, bu, bv, bw int32
	var bx, by, z, bz, bA, ax, bB, f, U, bC, bD, bE, bF, bG, bH, bI int32
	var ay, az, bJ, A, aA, bK, B, bL, aB, bM, bN, aC, bO, p, bP, aD int32
	var bQ, bR, bS, bT, V, W, bU, bV, bW, bX, bY, bZ, X, b0, b1, b2 int32
	var b3, b4, Y, Z, b5, C, b6, b7, b8, b9, ca, D, cb, cc, cd, ce int32
	var q, aE, aF, E, cf, cg, ch, ci, cj, ck, cl, F, cm, cn, aG, co int32
	var cp, aa, g, h, cq, cr, cs, ct, aH, cu, G, cv, aI, cw, cx, ab int32
	var cy, r, cz, aJ, cA, cB, cC, s, cD, ac, ad, cE, cF, cG, cH, cI int32
	var cJ, H, cK, cL, cM, aK, aL, cN, I, cO, aM, cP, ae, aN, af, cQ int32
	var ag, cR, aO, ah, ai, cS, cT, cU, J, aj, t, cV, aP, u, e, K int32
	var cW, aQ, aR, aS, aT, aU, ak, cX, cY, al, cZ, L, N, O, P, c0 int32
	var c1, c2, c3, c4, c5, v, c6, c7, c8 int32
	Q = 0
	aV = m.G1
	if aV == 2 {
		goto n
	}
	c = l0
	j = l1
	w = l2
	am = Q
	an = Q
o:
	a5 = m.G1
	if a5 == 2 {
		goto p
	}
	k = Q
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	R = am
	l = an
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	n = j
	d = R
u:
	bi = m.G1
	if n != 0 {
		goto v
	}
	at = 1
w:
	if at != 0 {
		goto x
	}
	aM = n
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	aN = aM
	af = d
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	ah = c
	ai = aN
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	J = ah
	aj = ai
	t = af
g:
	cV = m.G1
	if cV == 0 {
		goto G
	}
	u = J
	e = aj
	K = t
d:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ak = K
I:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	al = e
h:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = a0
	j = a4
	w = a1
	am = a2
	an = a3
	goto o
b:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = P
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	m.StepsLeft = b
	return 0
p:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto q
r:
	bd = m.G0
	ao = 16
	ap = bd - ao
	m.G0 = ap
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao))))
	R = base.B2i32(be&72 != 64)
	l = ap
	goto s
t:
	if R != 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, _consts[44]))
	if bg == 0 {
		goto i
	}
	S = 0
	aq = *(*int32)(unsafe.Add(a, _consts[61]))
	if aq == S {
		x = S
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aq+168)))
	if bh != 0 {
		x = S
		goto j
	}
	x = 1
j:
	if x != 0 {
		aN = j
		af = x
		goto A
	}
i:
	ar = 1
	if uint32(j) <= uint32(ar) {
		goto M
	}
	as = j
N:
	n = base.B2i32(w == 0)
	d = as
	goto u
M:
	as = ar
	goto N
v:
	at = bi
	goto w
x:
	bj = m.G1
	au = 0
	if base.B2i32(bj == au)|base.B2i32(k == au) != 0 {
		goto O
	}
P:
	b4 = m.G1
	if b4 == 0 {
		goto Q
	}
	Z = n
R:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 1) != 0 {
		goto S
	}
	I = Z
T:
	cO = m.G1
	if cO == 0 {
		goto U
	}
	aM = I
	goto y
O:
	y = 0
	bk = m.G1
	if bk == 2 {
		goto V
	}
	o = c
	av = y
	aw = y
W:
	bs = m.G1
	if bs == 2 {
		goto X
	}
	z = y
Y:
	bz = m.G1
	if bz == 0 {
		goto Z
	}
	f = av
	U = aw
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	A = U
	aA = y
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	B = o
ae:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(z == aB) != 0 {
		goto af
	}
	aC = B
ag:
	bO = m.G1
	if bO == 0 {
		goto a
	}
	p = aC
ah:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 1) != 0 {
		goto ai
	}
aj:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(z == 2) != 0 {
		goto ak
	}
a:
	bT = m.G1
	if bT == 0 {
		goto al
	}
k:
	b3 = m.G1
	if b3 == 1 {
		L = c
		N = n
		O = d
		P = 0
		goto b
	}
	goto P
V:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	bq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	br = *(*int32)(unsafe.Add(a, uint32(T)+8))
	o = bp
	av = br
	aw = bq
	goto W
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = W
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = f
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	goto k
X:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	z = by
	goto Y
Z:
	bA = m.G0
	ax = bA - 16
	m.G0 = ax
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	f = ax
	U = base.B2i32(bB != 1)
	goto aa
ab:
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn8189(m)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, _consts[62]))
	bF = *(*int32)(unsafe.Add(a, _consts[47]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+608)))
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bH&8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn8189(m)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto a
	}
	ay = 9
	if bE&ay == ay {
		goto am
	}
	az = 45568
an:
	m.StepsLeft = b - 1
	bJ = Fn8105(m)
	a = m.M
	b = m.StepsLeft
	A = az
	aA = bJ
	goto ac
am:
	az = 111104
	goto an
ad:
	if aA != 0 {
		p = o
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	B = f + 8
	goto ae
af:
	m.StepsLeft = b - 1
	bM = Fn8104(m, 2558, B)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		V = B
		W = 0
		goto e
	}
	aC = bM
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn4496(m, p)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bQ = m.G1
	if bQ == aD {
		V = p
		W = aD
		goto e
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4557(m, p, A)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		V = p
		W = 2
		goto e
	}
	goto a
al:
	m.G0 = f + 16
	goto k
Q:
	m.StepsLeft = b - 1
	Y = Fn9847(m, d)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		u = c
		e = Y
		K = d
		goto d
	}
	Z = Y
	goto R
S:
	C = 0
	b6 = m.G1
	if b6 == 2 {
		goto ao
	}
	q = c
	aE = C
	aF = C
	E = 107008
ap:
	cf = m.G1
	if cf == 2 {
		goto aq
	}
	F = C
ar:
	cm = m.G1
	if cm == 0 {
		goto as
	}
	aa = C
	g = aE
	h = aF
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	aH = aa
av:
	cu = m.G1
	if cu == 0 {
		goto aw
	}
	G = q
ax:
	cv = m.G1
	aI = 0
	if base.B2i32(cv == aI)|base.B2i32(F == aI) != 0 {
		goto ay
	}
	ab = G
az:
	cy = m.G1
	if cy == 0 {
		goto aA
	}
	r = ab
aB:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(F == 1) != 0 {
		goto aC
	}
aD:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(F == 2) != 0 {
		goto aE
	}
aF:
	s = g
c:
	cD = m.G1
	if cD == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aL = 1
	cN = m.G1
	if cN == aL {
		L = c
		N = Z
		O = d
		P = aL
		goto b
	}
	I = aK
	goto T
ao:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = cb
	aE = ce
	aF = cd
	E = cc
	goto ap
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	aK = 0
	goto l
aq:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	F = cl
	goto ar
as:
	cn = m.G0
	aG = cn - 16
	m.G0 = aG
	co = *(*int32)(unsafe.Add(a, _consts[47]))
	cp = *(*int32)(unsafe.Add(a, uint32(co+608)))
	aa = cp
	g = 1
	h = aG
	goto at
au:
	if aa != 0 {
		s = g
		goto c
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if cr&8 != 0 {
		s = g
		goto c
	}
	m.StepsLeft = b - 1
	cs = Fn8189(m)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		s = g
		goto c
	}
	m.StepsLeft = b - 1
	ct = Fn8105(m)
	a = m.M
	b = m.StepsLeft
	aH = ct
	goto av
aw:
	if aH != 0 {
		r = q
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	G = h + 8
	goto ax
ay:
	m.StepsLeft = b - 1
	cw = Fn8104(m, 2558, G)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		ac = G
		ad = 0
		goto f
	}
	ab = cw
	goto az
aA:
	s = base.B2i32(ab != 0)
	goto c
aC:
	m.StepsLeft = b - 1
	Fn4496(m, r)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cA = m.G1
	if cA == aJ {
		ac = r
		ad = aJ
		goto f
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4557(m, r, E)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ac = r
		ad = 2
		goto f
	}
	goto aF
aG:
	m.G0 = h + 16
	aK = s
	goto l
U:
	if I != 0 {
		J = c
		aj = I
		t = d
		goto g
	}
	al = 0
	goto h
z:
	m.StepsLeft = b - 1
	ae = Fn9847(m, d)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		J = c
		aj = ae
		t = d
		goto g
	}
	u = c
	e = ae
	K = d
	goto d
B:
	ag = c + 16
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	aO = cR&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(l))) = 16907623
	ah = ag
	ai = aO
	goto C
D:
	m.StepsLeft = b - 1
	Fn4012(m, 16936530, l)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		L = ah
		N = ai
		O = af
		P = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	aP = Fn9847(m, t)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		u = J
		e = aP
		K = t
		goto d
	}
	al = 0
	goto h
H:
	if e == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e-4)))
	aR = aQ & 3
	if aR == 1 {
		goto m
	}
	aS = -8
	if aR != 0 {
		goto aH
	}
	aT = aS
aI:
	aU = aQ&aS + aT
aJ:
	ak = aU
	goto I
m:
	aU = 0
	goto aJ
aH:
	aT = -4
	goto aI
J:
	m.StepsLeft = b - 1
	Fn4608(m, u, ak, w)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		L = u
		N = e
		O = ak
		P = 3
		goto b
	}
	goto K
L:
	m.G0 = l + 16
	m.StepsLeft = b
	return al
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, x, c, R, y int32
	var S, aK, aL, aM, aN, aO, aP, aQ, j, aR, aS, T, k, e, aT, z int32
	var U, l, A, aU, f, V, aV, B, n, aW, aX, W, aY, aZ, a0, a1 int32
	var X, a2, Y, a3, Z, C, a4, a5, a6, a7, a8, aa, a9, ba, ab, ac int32
	var bb, bc, bd, be, bf, bg, bh, ad, bi, bj, D, bk, E, F, bl, ae int32
	var bm, bn, bo, bp, bq, br, bs, bt, af, bu, bv, bw, bx, by, G, ag int32
	var bz, ah, bA, ai, aj, ak, o, bB, al, H, I, am, an, ao, bC, p int32
	var q, bD, bE, ap, bF, r, bG, aq, bH, ar, bI, bJ, bK, bL, bM, bN int32
	var bO, as, bP, bQ, bR, bS, bT, bU, bV, g, bW, bX, s, bY, bZ, h int32
	var b0, at, b1, au, av, b2, b3, J, b4, aw, b5, b6, t, b7, K, b8 int32
	var b9, L, ca, ax, cb, cc, ay, cd, ce, cf, u, v, cg, ch, ci, cj int32
	var ck, az, cl, cm, cn, co, cp, cq, cr, N, O, P, Q, cs, ct, cu int32
	var cv, cw, cx, i, cy, cz, cA int32
	_ = b8
	w = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	x = l0
	c = l1
	R = l2
	y = w
	S = w
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	j = w
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	k = R
	e = S
j:
	aT = m.G1
	if aT|k == 0 {
		goto k
	}
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	G = k
	ag = y
o:
	bz = m.G1
	if bz != 0 {
		goto p
	}
	ah = G + 328
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ah
	aj = bA
q:
	ak = ai
	o = aj
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	q = ak
t:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	r = c
v:
	bG = m.G1
	if r != 0 {
		goto w
	}
	aq = 1
x:
	if aq == 0 {
		goto y
	}
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	cr = m.G1
	if cr == 0 {
		goto B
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
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = aF
	c = aJ
	R = aG
	y = aH
	S = aI
	goto f
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	j = aQ
	goto h
i:
	aS = m.G0
	T = aS - 16
	m.G0 = T
	k = base.B2i32(c < 0)
	e = T
	goto j
k:
	z = 0
	U = *(*int32)(unsafe.Add(a, _consts[44]))
	if U == z {
		goto C
	}
	f = U
D:
	if f != 0 {
		goto E
	}
F:
	B = f
	n = f
d:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aW == 1 {
		goto G
	}
H:
	if n == 0 {
		goto I
	}
	X = n + 328
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a2
K:
	ak = B
	o = Y
	goto r
C:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	if l == 0 {
		B = l
		n = z
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if A == 0 {
		B = A
		n = z
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A+12)))
	f = aU
	goto D
E:
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	aV = base.B2i32(V == 0)
	if V == 0 {
		G = f
		ag = aV
		goto o
	}
	goto F
G:
	aX = *(*int32)(unsafe.Add(a, _consts[47]))
	W = aX + 616
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if aY != 0 {
		X = W
		goto J
	}
	goto H
I:
	aZ = *(*int32)(unsafe.Add(a, _consts[47]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+328)))
	Y = a1
	goto K
l:
	C = 0
	a4 = m.G1
	if a4 == 2 {
		goto L
	}
	ab = C
	ac = C
M:
	bb = m.G1
	if bb == 2 {
		goto N
	}
	ad = C
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	E = ab
	F = ac
Q:
	bl = m.G1
	ae = 0
	if base.B2i32(bl == ae)|base.B2i32(ad == ae) != 0 {
		goto R
	}
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
U:
	bx = m.G1
	if bx == 1 {
		N = c
		O = k
		P = y
		Q = 0
		goto b
	}
	goto m
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = ba
	ac = a9
	goto M
V:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = E
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	goto U
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ad = bh
	goto O
P:
	bj = m.G0
	D = bj - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D))) = 16864342
	bk = *(*int32)(unsafe.Add(a, _consts[65]))
	E = bk
	F = D
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4450(m, E, 16819573, F)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ai = G
	aj = ag
	goto q
s:
	al = *(*int32)(unsafe.Add(a, _consts[44]))
	if al == 0 {
		goto W
	}
	ao = al
X:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao+320))))
	p = bC ^ 1
c:
	q = p & 1
	goto t
W:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	I = 1
	if H == 0 {
		p = I
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if am == 0 {
		p = I
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if an == 0 {
		p = I
		goto c
	}
	ao = an
	goto X
u:
	m.StepsLeft = b - 1
	bE = Fn4610(m, o, x, c, q)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bF = m.G1
	if bF == ap {
		N = c
		O = q
		P = o
		Q = ap
		goto b
	}
	r = bE
	goto v
w:
	aq = bG
	goto x
y:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
z:
	ar = 0
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	as = ar
Z:
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	g = ar
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	s = as
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	h = s
af:
	b0 = m.G1
	if h != 0 {
		goto ag
	}
	at = 1
ah:
	if at != 0 {
		goto ai
	}
	aw = h
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	t = aw
al:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto am
	}
an:
	L = t
ao:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 2) != 0 {
		goto ap
	}
aq:
	cc = m.G1
	if cc == 0 {
		goto ar
	}
	ay = L
as:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
au:
	cf = m.G1
	if cf == 0 {
		goto av
	}
aw:
	cq = m.G1
	if cq == 1 {
		N = r
		O = q
		P = o
		Q = 2
		goto b
	}
	goto A
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = bO
	goto Z
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + az
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = u
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + az
	goto aw
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	g = bV
	goto ab
ac:
	m.StepsLeft = b - 1
	bX = Fn8105(m)
	a = m.M
	b = m.StepsLeft
	s = bX
	goto ad
ae:
	if s != 0 {
		ay = s
		goto as
	}
	m.StepsLeft = b - 1
	bZ = Fn8189(m)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(bZ == 0)
	goto af
ag:
	at = b0
	goto ah
ai:
	b1 = m.G1
	au = 0
	if base.B2i32(b1 == au)|base.B2i32(g == au) != 0 {
		goto ax
	}
	J = h
ay:
	b4 = m.G1
	if b4 == 0 {
		L = J
		goto ao
	}
	aw = J
	goto aj
ax:
	av = 0
	m.StepsLeft = b - 1
	b2 = Fn8104(m, 2538, av)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		u = h
		v = av
		goto a
	}
	J = b2
	goto ay
ak:
	b6 = *(*int32)(unsafe.Add(a, _consts[66]))
	t = b6
	goto al
am:
	K = 1
	m.StepsLeft = b - 1
	b8 = Fn9813(m, 16997367, 34, K, t)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == K {
		u = t
		v = K
		goto a
	}
	goto an
ap:
	ax = 1
	m.StepsLeft = b - 1
	Fn9753(m, ax)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == ax {
		u = L
		v = 2
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn4451(m)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = ay
		v = 3
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bQ, bR, bS, bT, bU, B, bV, bW, bX, c, C, X, bY, bZ, b0 int32
	var b1, b2, b3, b4, D, b5, b6, Y, d, Z, b7, b8, aa, b9, ca, cb int32
	var cc, ab, k, cd, ce, cf, cg, ch, l, ci, cj, ck, cl, cm, e, E int32
	var ac, ad, F, cn, co, cp, cq, cr, cs, ct, G, cu, ae, q, i, cv int32
	var af, cw, ag, cx, ah, r, s, H, cy, ai, aj, I, t, cz, ak, J int32
	var cA, al, cB, cC, K, cD, cE, am, cF, an, ao, ap, aq, L, cG, cH int32
	var u, ar, as, at, au, cI, cJ, av, cK, aw, cL, ax, ay, az, aA, aB int32
	var aC, cM, cN, cO, cP, cQ, cR, n, cS, cT, cU, N, cV, O, cW, j int32
	var cX, aD, cY, cZ, aE, aF, aG, v, c0, P, c1, aH, Q, aI, o, c2 int32
	var c3, aJ, c4, aK, f, c5, aL, aM, aN, aO, c6, c7, c8, c9, da, db int32
	var R, dc, dd, de int32
	var S, aP, p, aQ, aR, T, aS, aT, aU, aV, aW, df, dg, aX, aY, U int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, V, a8, a9, ba, bb, bc, bd int64
	var g, dh, be, di, bf, dj, bg, dk, bh, dl, bi, dm, bj, dn, W, bk int64
	var w, bl, bm, x, bn, h, bo, bp, y, bq, br, bs, bt, z, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM int64
	var bN, bO, bP float64
	A = 0
	bQ = m.G1
	if bQ == 2 {
		goto n
	}
	c = l0
	C = l1
	X = A
o:
	bY = m.G1
	if bY == 2 {
		goto p
	}
	D = A
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	d = X
	Z = A
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
u:
	cc = m.G1
	ab = 0
	if base.B2i32(cc == ab)|base.B2i32(D == ab) != 0 {
		goto v
	}
	O = c
w:
	cW = m.G1
	if cW == 0 {
		f = O
		goto a
	}
	j = O
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	P = j
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	o = P
c:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(D == 1) != 0 {
		goto B
	}
	aK = o
C:
	f = aK
a:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = bV
	C = bW
	X = bX
	goto o
d:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aO
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	m.StepsLeft = b
	return 0
p:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	D = b4
	goto q
r:
	b6 = m.G0
	Y = b6 - 32
	m.G0 = Y
	d = Y
	Z = base.B2i32(c == 0)
	goto s
t:
	if Z != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = b8 & 31
E:
	switch aa - 4 {
	case 0:
		P = c
		goto z
	case 1:
	default:
		o = c
		goto c
	case 6:
		j = c
		goto x
	case 13, 14, 15, 17:
		goto f
	case 16:
		goto F
	}
	goto u
f:
	cb = *(*int32)(unsafe.Add(a, _consts[39]))
	S = base.I64_extend_i32_u(cb+c) + 2198850233
	aP = 0
	p = 32
	aQ = 772520036
	aR = int64(uint64(S) >> (uint(p) % 64))
	T = 4294967295
	aS = 3924458997
	aT = S & T
	aU = aS * aT
	aV = int64(uint64(aU)>>(uint(p)%64)) + aS*aR
	aW = aT*aQ + aV&T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S*aP + aP + aQ*aR + int64(uint64(aV)>>(uint(p)%64)) + int64(uint64(aW)>>(uint(p)%64))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU&T | aW<<(uint(p)%64)
	df = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.I32_wrap_i64(df ^ dg)
	goto a
F:
	if c&255 == 14 {
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = int32(uint32(ca) >> 1)
	goto a
e:
	switch base.I32_rotl(c, int32(31)) {
	case 0, 1, 3:
		goto f
	default:
	case 5:
		o = c
		goto c
	}
	aa = c&1 | 20
	goto E
G:
	b9 = *(*int32)(unsafe.Add(a, _consts[39]))
	f = b9 + int32(uint32(c)>>12)
	goto a
v:
	k = 0
	cd = m.G1
	if cd == 2 {
		goto H
	}
	e = c
	E = k
	ac = k
	ad = k
	F = k
I:
	cn = m.G1
	if cn == 2 {
		goto J
	}
	G = k
K:
	cu = m.G1
	if cu == 0 {
		goto L
	}
	q = ac
	i = ad
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	ah = k
	r = E
	s = q
	H = F
O:
	cy = m.G1
	if cy == 0 {
		goto P
	}
	I = i
	t = H
Q:
	cz = m.G1
	if t != 0 {
		goto R
	}
	ak = 1
S:
	J = 0
	cA = m.G1
	if base.B2i32(cA == J)|base.B2i32(G == J) != 0 {
		goto T
	}
	al = J
U:
	if al != 0 {
		goto V
	}
	K = I
W:
	cD = m.G1
	if cD == 0 {
		goto X
	}
	an = e
	ao = t
Y:
	ap = an
	aq = K
	L = ao
Z:
	cG = m.G1
	if cG == 0 {
		goto aa
	}
	u = ap
	ar = r
	as = s
	at = aq
	au = L
ab:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(G == 1) != 0 {
		goto ac
	}
	aw = u
ad:
	cL = m.G1
	if cL == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cV = m.G1
	if cV == 1 {
		aN = c
		aO = 0
		goto d
	}
	O = N
	goto w
H:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = ci
	E = cm
	ac = cj
	ad = ck
	F = cl
	goto I
g:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aC
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ay
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	N = 0
	goto b
J:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = ct
	goto K
L:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(ae&65536 == 0)
	i = ae
	goto M
N:
	if q != 0 {
		u = e
		ar = E
		as = q
		at = i
		au = F
		goto ab
	}
	af = e + 16
	if i&8192 != 0 {
		goto af
	}
	ag = af
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = base.B2i32(uint32(i&532676608) < 12582912)
	r = cx
	s = ag
	H = 1
	goto O
af:
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = cw
	goto ag
P:
	if ah != 0 {
		ap = e
		aq = i
		L = H
		goto Z
	}
	ai = 127
	aj = int32(uint32(i)>>22) & ai
	I = aj
	t = base.B2i32(aj != ai)
	goto Q
R:
	ak = cz
	goto S
T:
	al = ak
	goto U
V:
	m.StepsLeft = b - 1
	cB = Fn3567(m, e)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ax = e
		ay = r
		az = s
		aA = I
		aB = t
		aC = 0
		goto g
	}
	K = cB
	goto W
X:
	m.StepsLeft = b - 1
	cE = Fn3574(m, K)
	a = m.M
	b = m.StepsLeft
	am = cE + 12
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = cF
	goto Y
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(L+(r+s))))
	N = cH
	goto b
ac:
	m.StepsLeft = b - 1
	cJ = Fn7528(m, u)
	a = m.M
	b = m.StepsLeft
	av = 1
	cK = m.G1
	if cK == av {
		ax = u
		ay = ar
		az = as
		aA = at
		aB = au
		aC = av
		goto g
	}
	aw = cJ
	goto ad
ae:
	N = aw
	goto b
y:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if aD&16384 == 0 {
		goto ah
	}
	aE = j + 12
	aF = int32(uint32(aD)>>15) & 511
ai:
	m.StepsLeft = b - 1
	aG = Fn6780(m, aE, aF<<2)
	a = m.M
	b = m.StepsLeft
	v = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	f = ((int32(uint32(aG)>>(uint(v)%32))&1073741824|(int32(uint32(c0)>>13)&v^aG&1073741823))<<(uint(v)%32) | v) >> 1
	goto a
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aE = cY
	aF = cZ
	goto ai
A:
	bN = *(*float64)(unsafe.Add(a, uint32(P+12)))
	bO = float64(0)
	if base.F64_eq(bN, bO) != 0 {
		goto aj
	}
	bP = bN
ak:
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bP
	aX = *(*int64)(unsafe.Add(a, _consts[67]))
	aH = d + 32
	aY = *(*int64)(unsafe.Add(a, _consts[68]))
	Q = d + 24
	U = aY ^ 7237128888997146477
	aZ = aX ^ 7816392313619706465
	a0 = aX ^ 8317987319222330741
	a1 = aY ^ 8387220255154660723
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(Q)))
	a3 = a2 ^ a1
	a4 = a3 + aZ
	a5 = U + a0
	a6 = a5 ^ base.I64_rotl(U, int64(13))
	a7 = a4 + a6
	V = a7 ^ base.I64_rotl(a6, int64(17))
	a8 = base.I64_rotl(a3, int64(16)) ^ a4
	a9 = 32
	ba = a8 + base.I64_rotl(a5, a9)
	bb = base.I64_rotl(a8, int64(21)) ^ ba
	bc = base.I64_rotl(a7, a9)
	bd = a2 ^ ba
	aI = Q + 8
	if aI != aH {
		Q = aI
		U = V
		aZ = bc
		a0 = bd
		a1 = bb
		goto al
	}
	g = base.I64_extend_i32_u(int32(8)) << 56
	switch int32(-1) {
	case 0:
		bj = g
		goto h
	case 1:
		bi = g
		goto i
	case 2:
		bh = g
		goto j
	case 3:
		bg = g
		goto k
	case 4:
		bf = g
		goto l
	case 5:
		be = g
		goto m
	case 6:
		goto am
	default:
		W = g
	}
an:
	bk = W ^ bb
	w = 16
	bl = bc + bk
	bm = base.I64_rotl(bk, w) ^ bl
	x = 21
	bn = V + bd
	h = 32
	bo = bm + base.I64_rotl(bn, h)
	bp = base.I64_rotl(bm, x) ^ bo
	y = 13
	bq = bn ^ base.I64_rotl(V, y)
	br = bl + bq
	bs = base.I64_rotl(br, h) ^ 255 + bp
	bt = base.I64_rotl(bp, w) ^ bs
	z = 17
	bu = br ^ base.I64_rotl(bq, z)
	bv = bu + (W ^ bo)
	bw = base.I64_rotl(bv, h) + bt
	bx = base.I64_rotl(bt, x) ^ bw
	by = bv ^ base.I64_rotl(bu, y)
	bz = by + bs
	bA = base.I64_rotl(bz, h) + bx
	bB = base.I64_rotl(bx, w) ^ bA
	bC = base.I64_rotl(by, z) ^ bz
	bD = bC + bw
	bE = base.I64_rotl(bD, h) + bB
	bF = base.I64_rotl(bB, x) ^ bE
	bG = base.I64_rotl(bC, y) ^ bD
	bH = bG + bA
	bI = base.I64_rotl(bH, h) + bF
	bJ = base.I64_rotl(bG, z) ^ bH
	bK = base.I64_rotl(bJ, y) ^ (bJ + bE)
	bL = bK + bI
	bM = base.I64_rotl(base.I64_rotl(bF, w)^bI, x) ^ base.I64_rotl(bK, z) ^ base.I64_rotl(bL, h) ^ bL
	f = base.I32_wrap_i64(int64(uint64(bM)>>(uint(h)%64)) ^ bM)
	goto a
aj:
	bP = bO
	goto ak
h:
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(aH))))
	W = bj | dn
	goto an
i:
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(d+33))))
	bj = dm<<8 | bi
	goto h
j:
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	bi = dl<<16 | bh
	goto i
k:
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(d+35))))
	bh = dk<<24 | bg
	goto j
l:
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(d+36))))
	bg = dj<<32 | bf
	goto k
m:
	di = int64(*(*uint8)(unsafe.Add(a, uint32(d+37))))
	bf = di<<40 | be
	goto l
am:
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(d+38))))
	be = dh<<48 | g
	goto m
B:
	m.StepsLeft = b - 1
	c3 = m.T0[C].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	c4 = m.G1
	if c4 == aJ {
		aN = o
		aO = aJ
		goto d
	}
	aK = c3
	goto C
D:
	m.G0 = d + 32
	aL = 0
	if f <= aL {
		goto ao
	}
	aM = aL
ap:
	m.StepsLeft = b
	return f&1073741823 | aM
ao:
	aM = -1073741824
	goto ap
}
func Fn4759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, g, ax, ay, az, aA, aB, c, e, U, V int32
	var E, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, F, o, d, aL, W int32
	var aM, aN, G, aO, H, aP, aQ, X, aR, p, f, aS, Y, Z, aT, aa int32
	var aU, aV, aW, aX, aY, I, aZ, a0, a1, i, J, ab, a2, a3, a4, a5 int32
	var a6, a7, a8, ac, a9, j, ba, ad, ae, bb, bc, q, bd, af, be, bf int32
	var r, bg, bh, bi, bj, bk, bl, K, bm, bn, bo, L, ag, bp, s, bq int32
	var ah, ai, aj, br, ak, bs, al, t, N, u, bt, O, bu, bv, bw, bx int32
	var by, v, bz, bA, bB, bC, w, P, Q, R, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, am, an, bL, bM, ao, bN, bO, bP, bQ, bR, bS, bT, x, bU int32
	var bV, bW, ap, bX, S, bY, y, z, T, bZ, b0, aq, b1, b2, ar, k int32
	var b3, A, B, C, D, b4, b5, b6, b7, b8, b9, l, ca, cb, cc int32
	n = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	c = l0
	e = l1
	U = n
	V = n
	E = n
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	h = n
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	o = U
	d = V
l:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(h == W) != 0 {
		goto m
	}
	G = o
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	H = base.B2i32(G == 0)
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	p = H
	f = E
r:
	aS = m.G1
	if aS|f == 0 {
		goto s
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	s = p
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	ai = s
w:
	aj = ai
x:
	br = m.G1
	if br == 0 {
		goto y
	}
	t = c
	N = aj
	u = f
z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	S = N
B:
	bY = m.G1
	if bY == 0 {
		k = S
		goto a
	}
	y = t
	z = S
	T = u
e:
	bZ = m.G1
	if bZ == 0 {
		goto C
	}
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	ar = z
F:
	k = ar
a:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ax
	e = aB
	U = ay
	V = az
	E = aA
	goto h
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = D
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	m.StepsLeft = b
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = aI
	goto j
k:
	aK = m.G0
	F = aK - 16
	m.G0 = F
	o = F + 4
	d = F
	goto l
m:
	m.StepsLeft = b - 1
	aM = Fn4758(m, c, e, o)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = c
		B = o
		C = E
		D = 0
		goto b
	}
	G = aM
	goto n
o:
	H = G
	goto p
q:
	if H != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(c+4)))
		aR = *(*int32)(unsafe.Add(a, _consts[69]))
		p = X
		f = base.B2i32(X != aR)
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aQ
	goto a
s:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	Z = base.B2i32(Y&16 == 0)
	if Y&16 == 0 {
		aj = Z
		goto x
	}
	y = c
	z = Z
	T = f
	goto e
t:
	aa = 0
	aU = m.G1
	if aU == 2 {
		goto H
	}
	i = p
	J = 4065
	ab = aa
I:
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	ac = aa
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	j = ab
M:
	ba = m.G1
	ad = 0
	if base.B2i32(ba == ad)|base.B2i32(ac == ad) != 0 {
		goto N
	}
	q = i
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bp = m.G1
	if bp == ag {
		A = c
		B = p
		C = f
		D = ag
		goto b
	}
	s = L
	goto u
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	i = aZ
	J = a0
	ab = a1
	goto I
Q:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	L = 0
	goto c
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ac = a8
	goto K
L:
	if i != 0 {
		j = 0
		goto M
	}
	L = 1
	goto c
N:
	ae = 0
	m.StepsLeft = b - 1
	bb = Fn8617(m, i, J, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto Q
	}
	q = bb
	goto O
P:
	if q == 0 {
		r = j
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if af == 0 {
		r = j
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if be&15 == 7 {
		r = j
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(bf)>>20) & 1
d:
	L = r
	goto c
v:
	ah = base.B2i32(s == 0)
	if s == 0 {
		y = c
		z = ah
		T = f
		goto e
	}
	ai = ah
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bs&64 == 0 {
		goto R
	}
	al = 2
	if e == 10 {
		k = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	t = d + 8
	N = al
	u = ak
	goto z
R:
	k = ak
	goto a
A:
	O = 2
	bu = m.G1
	if bu == O {
		goto S
	}
	w = u
	P = O
	Q = t
	R = O
T:
	bD = m.G1
	bE = m.G1
	if bE == 2 {
		goto U
	}
	am = 0
V:
	if base.B2i32(bD == 0)|base.B2i32(am == 0) != 0 {
		goto W
	}
	ao = w
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G1
	if bX == 1 {
		A = t
		B = N
		C = u
		D = 2
		goto b
	}
	S = ap
	goto B
S:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bz
	P = bA
	Q = bB
	R = bC
	goto T
Z:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	ap = 0
	goto f
U:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	am = bK
	goto V
W:
	an = 0
	m.StepsLeft = b - 1
	bL = Fn6420(m, w, P, Q, R, an)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Z
	}
	ao = bL
	goto X
Y:
	ap = ao
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto D
E:
	aq = 1
	m.StepsLeft = b - 1
	b1 = Fn8624(m, y, 4065, aq, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aq {
		A = y
		B = z
		C = T
		D = 3
		goto b
	}
	ar = b1
	goto F
G:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
}
func Fn4769(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aj, ak, al, am, an, A, ao, ap, aq, i, O, B, ar, as, at int32
	var au, av, aw, ax, d, ay, az, P, C, Q, aA, aB, p, aC, aD, D int32
	var R, aE, S, aF, aG, q, T, U, aH, V, r, E, aI, W, s, aJ int32
	var aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, t, F, G, H, I int32
	var X, aU, aV, aW, aX, aY, aZ, a0, Y, a1, a2, J, a3, Z, a4, a5 int32
	var aa, a6, a7, a8, a9, ba, bb, bc, f, bd, be, bf, ab, bg, K, bh int32
	var c, ac, g, bi, j, bj, bk, u, v, ad, ae, bl, af, bm, bn, bo int32
	var ag, w, bp, bq, ah, h, br, ai, bs, bt, bu, bv, x, bw, bx, L int32
	var by, y, bz, bA, bB, k, l, n, o, bC, bD, bE, bF, bG, bH, N int32
	var bI, bJ, bK int32
	z = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	i = l0
	O = z
	B = z
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	d = z
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	p = O
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	r = p
	E = B
l:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(d == W) != 0 {
		goto m
	}
	K = i
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	c = K
	ac = r
	g = E
p:
	bi = m.G1
	if bi != 0 {
		goto q
	}
	j = base.B2i32(c == 0)
r:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto s
	}
	if j != 0 {
		y = j
		goto b
	}
	if c&3 != 0 {
		y = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		y = u
		goto b
	}
	v = u
	ad = base.B2i32(u&16415 != 16389)
t:
	if ad != 0 {
		goto u
	}
	ae = 1
v:
	if ae != 0 {
		goto w
	}
	w = v
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	h = w
z:
	br = m.G1
	if h != 0 {
		goto A
	}
	ai = 1
B:
	if ai == 0 {
		L = h
		goto c
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
D:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	x = h
F:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	L = x
c:
	by = m.G1
	if by == 0 {
		goto I
	}
	y = L
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = ao
	O = aq
	B = ap
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = n
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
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
	d = ax
	goto h
i:
	az = m.G0
	P = 16
	C = az - P
	m.G0 = C
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aA = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aB = Fn8587(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + P
	p = base.B2i32(aB != 0)
	goto j
k:
	if p != 0 {
		c = i
		ac = p
		g = B
		goto p
	}
	aD = m.G0
	D = aD - 16
	m.G0 = D
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	S = Fn8604(m, aE)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto M
	}
	q = 0
N:
	m.G0 = D + 16
	T = 0
	U = base.B2i32(q&1 == T)
	if U == T {
		goto O
	}
	m.StepsLeft = b - 1
	aH = Fn7944(m, q)
	a = m.M
	b = m.StepsLeft
	V = aH
P:
	r = V
	E = U
	goto l
M:
	aF = *(*int32)(unsafe.Add(a, uint32(S+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	q = aG
	goto N
O:
	V = q<<8 | 14
	goto P
m:
	s = 0
	aJ = m.G1
	if aJ == 2 {
		goto Q
	}
	t = i
	F = r
	G = s
	H = s
	I = 2621
	X = s
R:
	aU = m.G1
	if aU == 2 {
		goto S
	}
	Y = s
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
	J = X
V:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(Y == Z) != 0 {
		goto W
	}
	aa = t
X:
	a6 = m.G1
	if a6 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G1
	if bg == 1 {
		k = i
		l = r
		n = E
		o = 0
		goto a
	}
	K = ab
	goto n
Q:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = aO
	F = aP
	G = aQ
	H = aR
	I = aS
	X = aT
	goto R
Z:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	ab = 0
	goto d
S:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = a0
	goto T
U:
	m.StepsLeft = b - 1
	a2 = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	J = a2
	goto V
W:
	m.StepsLeft = b - 1
	a4 = Fn3842(m, t, F, G, H, I, J)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto Z
	}
	aa = a4
	goto X
Y:
	ab = aa
	goto d
o:
	m.StepsLeft = b
	return K
q:
	j = ac
	goto r
s:
	v = j
	ad = g
	goto t
u:
	ae = bj
	goto v
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
ab:
	bn = m.G1
	if bn != 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bo
ad:
	w = ag
	goto x
aa:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	bm = m.G1
	if bm == af {
		k = c
		l = v
		n = g
		o = af
		goto a
	}
	goto ab
ac:
	ag = v
	goto ad
y:
	if w&32768 != 0 {
		goto ae
	}
	ah = int32(uint32(w)>>16) & 15
af:
	h = base.B2i32(ah == 0)
	goto z
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bq
	goto af
A:
	ai = br
	goto B
C:
	m.StepsLeft = b - 1
	Fn4733(m, c, 2622, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		k = c
		l = h
		n = g
		o = 2
		goto a
	}
	goto D
E:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&-33521664 != 32768 {
		L = h
		goto c
	}
	x = c + 16
	goto F
G:
	m.StepsLeft = b - 1
	Fn7490(m, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		k = c
		l = x
		n = g
		o = 3
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return c
J:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = c
		l = y
		n = g
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4831(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, b, d, S, T int32
	var v, an, ao, ap, aq, ar, as, at, f, au, av, U, j, e, aw, I int32
	var J, w, K, ax, V, L, ay, W, az, aA, x, g, aB, aC, X, aD int32
	var N, aE, y, aF, z, Y, Z, k, A, B, aG, aH, aI, O, h, C int32
	var aJ, aK, aa, P, ab, aL, aM, Q, R, aN, aO, aP, ac, D, E, l int32
	var aQ, n, F, G, H, aR, aS, aT, o, p, q, r, s, aU, aV, aW int32
	var aX, aY, aZ, t, a0, a1, a2 int32
	u = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	b = l0
	d = l1
	S = u
	T = u
	v = u
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	f = u
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	j = S
	e = T
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	w = j
	K = v
l:
	ax = m.G1
	if w != 0 {
		goto m
	}
	V = 1
n:
	L = 0
	ay = m.G1
	if base.B2i32(ay == L)|base.B2i32(f == L) != 0 {
		goto o
	}
	W = L
p:
	if W != 0 {
		goto q
	}
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	x = w
	g = K
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	N = x
v:
	aE = m.G1
	if aE != 0 {
		goto w
	}
	y = base.B2i32(N == 0)
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	k = b
	A = d
	B = y
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		D = k
		E = A
		l = B
		goto b
	}
	O = k
	h = A
	C = B
d:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	R = O
D:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	ac = C
F:
	D = R
	E = h
	l = ac
b:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	n = D
	F = E
	G = l
	H = g
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = ai
	d = am
	S = aj
	T = ak
	v = al
	goto f
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = s
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
	m.StepsLeft = c
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	f = at
	goto h
i:
	av = m.G0
	U = av - 16
	m.G0 = U
	j = base.B2i32(b == 0)
	e = U
	goto j
k:
	if j != 0 {
		n = b
		F = d
		G = j
		H = v
		goto c
	}
	if b&3 != 0 {
		n = b
		F = d
		G = j
		H = v
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = I & 2048
	if J != 0 {
		n = b
		F = d
		G = I
		H = J
		goto c
	}
	w = base.B2i32(I&16415 != 16389)
	K = J
	goto l
m:
	V = ax
	goto n
o:
	W = V
	goto p
q:
	m.StepsLeft = c - 1
	Fn7563(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		o = b
		p = d
		q = w
		r = K
		s = 0
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	x = e + 12
	g = e + 8
	goto t
u:
	m.StepsLeft = c - 1
	aC = Fn4766(m, b, x, g)
	a = m.M
	c = m.StepsLeft
	X = 1
	aD = m.G1
	if aD == X {
		o = b
		p = d
		q = x
		r = g
		s = X
		goto a
	}
	N = aC
	goto v
w:
	y = N
	goto x
y:
	if y != 0 {
		O = b
		h = d
		C = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 10 {
		O = b
		h = d
		C = z
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = base.B2i32(Y&-33521664 != 32768)
	if Y&-33521664 != 32768 {
		D = b
		E = Z
		l = z
		goto b
	}
	k = b + 16
	A = Z
	B = z
	goto z
A:
	m.StepsLeft = c - 1
	Fn7490(m, k)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		o = k
		p = A
		q = B
		r = g
		s = 2
		goto a
	}
	goto B
C:
	aK = m.G0
	aa = 16
	P = aK - aa
	m.G0 = P
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ab
	aL = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = c - 1
	aM = Fn8587(m, aL)
	a = m.M
	c = m.StepsLeft
	m.G0 = P + aa
	Q = base.B2i32(aM != 0)
	if Q != 0 {
		R = Q
		goto D
	}
	D = Q
	E = h
	l = 2
	goto b
E:
	m.StepsLeft = c - 1
	aO = Fn8776(m, h)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = R
		p = h
		q = C
		r = g
		s = 3
		goto a
	}
	ac = aO
	goto F
G:
	m.G0 = e + 16
	m.StepsLeft = c
	return l
H:
	m.StepsLeft = c - 1
	Fn4102(m, n)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		o = n
		p = F
		q = G
		r = H
		s = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bo, bp, bq, br, bs, r, bt, bu, bv, bw, bx, aa, l, ab, ac int32
	var aw, by, bz, bA, bB, bC, bD, bE, e, bF, bG, B, C, D, bH, ax int32
	var ad, bI, bJ, bK, bL, bM, ay, bN, bO, E, az, bP, bQ, bR, bS, bT int32
	var bU, bV, aA, bW, aB, k, aC, bX, bY, bZ, aD, b0, b1, ae, b2, aE int32
	var b3, b4, b5, b6, b7, b8, b9, aF, ca, cb, cc, aG, cd, af, ce, cf int32
	var aH, cg, F, ch, n, ci, cj, ck, cl, cm, s, cn, co, cp, cq, cr int32
	var f, ag, ah, t, aI, cs, ct, cu, cv, cw, cx, cy, ai, cz, o, cA int32
	var cB, aJ, aK, aL, G, H, cC, aj, aM, cD, aN, cE, cF, cG, aO, cH int32
	var aP, aQ, aR, I, J, cI, aS, cJ, cK, aT, aU, aV, cL, cM, cN, cO int32
	var cP, cQ, u, cR, cS, cT, aW, cU, d, cV, cW, K, aX, cX, L, cY int32
	var cZ, c0, c1, c2, ak, c3, c4, c5, c, v, aY, c6, c7, c8, c9, da int32
	var db, dc, N, dd, p, de, df, aZ, a0, w, x, a1, dg, al, a2, dh int32
	var a3, di, dj, dk, a4, dl, a5, dm, O, dn, a6, do, dp, y, P, Q int32
	var dq, dr, ds, am, an, ao, ap, dt, du, dv, dw, dx, dy, aq, dz, dA int32
	var dB, dC, dD, dE, R, a7, dF, S, dG, dH, dI, dJ, dK, ar, dL, dM int32
	var dN, g, z, a8, dO, dP, dQ, dR, dS, dT, dU, as, dV, q, dW, dX int32
	var a9, ba, bb, T, U, dY, at, bc, dZ, bd, d0, d1, d2, be, d3, bf int32
	var d4, bg, d5, d6, V, W, d7, bh, d8, d9, bi, bj, bk, ea, eb, ec int32
	var ed, ee, ef, au, eg, eh, ei, ej, ek, el, X, bl, em, en, eo, ep int32
	var Y, eq, bm, er, es, Z, et, eu, ev, bn, ew, h, i, j, ex, ey int32
	var ez, eA, eB, eC, A, eD, eE, eF int32
	av = 0
	bo = m.G1
	if bo == 2 {
		goto m
	}
	aa = l0
	l = l1
	ab = l2
	ac = l3
	aw = av
n:
	by = m.G1
	if by == 2 {
		goto o
	}
	e = av
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	C = aa
	D = aw
r:
	bH = m.G1
	ax = 0
	if base.B2i32(bH == ax)|base.B2i32(e == ax) != 0 {
		goto s
	}
	af = C
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	F = af
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	d = F
x:
	cV = m.G1
	cW = m.G1
	if cW != 0 {
		goto y
	}
	K = base.B2i32(l&-3 == 0)
z:
	if K != 0 {
		goto A
	}
	aX = 1
B:
	if aX != 0 {
		goto C
	}
D:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto E
	}
	R = base.B2i32(ab&-3 == 0)
F:
	if R != 0 {
		goto G
	}
	a7 = 1
H:
	if a7 != 0 {
		goto I
	}
J:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto K
	}
	X = base.B2i32(ac&-3 == 0)
L:
	if X != 0 {
		goto M
	}
	bl = 1
N:
	if bl != 0 {
		goto O
	}
P:
	eo = m.G1
	if eo == 0 {
		goto Q
	}
	Y = X
R:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	Z = d
T:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	bn = Z
V:
	ew = m.G1
	if ew == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
	aa = bt
	l = bx
	ab = bu
	ac = bv
	aw = bw
	goto n
a:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = j
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = D
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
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
	e = bE
	goto p
q:
	bG = m.G0
	B = bG - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aa
	C = B + 12
	D = B
	goto r
s:
	ad = 0
	bI = m.G1
	if bI == 2 {
		goto X
	}
	E = C
	az = ad
Y:
	bP = m.G1
	if bP == 2 {
		goto Z
	}
	aA = ad
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
	k = az
	aC = ad
ac:
	bX = m.G1
	if bX == 0 {
		goto ad
	}
ae:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(aA == aD) != 0 {
		goto af
	}
	ae = k
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
ai:
	aE = ae
aj:
	b3 = m.G1
	if b3 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		h = C
		i = l
		j = 0
		goto a
	}
	af = aG
	goto t
X:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	E = bN
	az = bO
	goto Y
al:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = k
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aG = 0
	goto f
Z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aA = bV
	goto aa
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	k = aB
	aC = base.B2i32(aB == 0)
	goto ac
ad:
	if aC != 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY&31 == 5 {
		aE = k
		goto aj
	}
g:
	goto ae
af:
	m.StepsLeft = b - 1
	b0 = Fn6093(m, k, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto al
	}
	ae = b0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	goto ai
ak:
	aG = aE
	goto f
u:
	m.StepsLeft = b - 1
	cf = Fn7233(m)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cg = m.G1
	if cg == aH {
		h = af
		i = l
		j = aH
		goto a
	}
	F = cf
	goto v
w:
	n = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	f = F
	ag = n
	ah = n
	t = n
	aI = n
an:
	cs = m.G1
	if cs == 2 {
		goto ao
	}
	ai = n
ap:
	cz = m.G1
	if cz != 0 {
		goto aq
	}
	o = base.B2i32(f == 0)
ar:
	cA = m.G1
	if cA == 0 {
		goto as
	}
	aL = n
	G = t
	H = o
at:
	cC = m.G1
	if cC == 0 {
		goto au
	}
av:
	cD = m.G1
	aN = 0
	if base.B2i32(cD == aN)|base.B2i32(ai == aN) != 0 {
		goto aw
	}
ax:
	cF = m.G1
	if cF == 0 {
		goto ay
	}
az:
	cG = m.G1
	if cG == 0 {
		goto aA
	}
	I = G
	J = H
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ai == 1) != 0 {
		goto aB
	}
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = m.G1
	if cU == 1 {
		h = F
		i = l
		j = 2
		goto a
	}
	d = aW
	goto x
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	co = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = cn
	ag = co
	ah = cp
	t = cr
	aI = cq
	goto an
i:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aV
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aT
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	aW = 0
	goto h
ao:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	ai = cy
	goto ap
aq:
	o = aI
	goto ar
as:
	if o != 0 {
		I = t
		J = o
		goto b
	}
	if f&3 != 0 {
		I = t
		J = o
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB&31 != 12 {
		I = t
		J = o
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aK = aJ & -2
	aL = aK
	G = aJ
	H = aK
	goto at
au:
	aj = aL
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 18079868 {
		goto az
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aM != 0 {
		aj = aM
		goto aE
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4018(m, H, 18079868)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aT = G
		aU = H
		aV = 0
		goto i
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aO = f + 20
	if G&1 != 0 {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cH
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ+236))) = ag
	if ah != 0 {
		goto aH
	}
	aR = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(aQ+260))) = aR
	aW = f
	goto h
aF:
	aP = aO
	goto aG
aH:
	aR = 0
	goto aI
aB:
	m.StepsLeft = b - 1
	Fn4019(m, f, 16828144)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cJ = m.G1
	if cJ == aS {
		aT = I
		aU = J
		aV = aS
		goto i
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	K = l
	goto z
A:
	aX = cV
	goto B
C:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 3) != 0 {
		goto aJ
	}
aK:
	goto D
aJ:
	L = 0
	cY = m.G1
	if cY == 2 {
		goto aL
	}
	c = d
	v = L
	aY = L
aM:
	c6 = m.G1
	if c6 == 2 {
		goto aN
	}
	N = L
aO:
	dd = m.G1
	if dd != 0 {
		goto aP
	}
	p = base.B2i32(c == 0)
aQ:
	de = m.G1
	if de == 0 {
		goto aR
	}
	w = v
	x = p
	a1 = L
aS:
	dg = m.G1
	if dg == 0 {
		goto aT
	}
aU:
	dh = m.G1
	a3 = 0
	if base.B2i32(dh == a3)|base.B2i32(N == a3) != 0 {
		goto aV
	}
aW:
	dj = m.G1
	if dj == 0 {
		goto aX
	}
aY:
	dk = m.G1
	if dk == 0 {
		goto aZ
	}
	O = c
a0:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(N == 1) != 0 {
		goto a1
	}
a2:
	dp = m.G1
	if dp == 0 {
		goto j
	}
	y = O
	P = w
	Q = x
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(N == 2) != 0 {
		goto a3
	}
a4:
	ds = m.G1
	if ds == 0 {
		goto a5
	}
j:
	dC = m.G1
	if dC == 1 {
		h = d
		i = K
		j = 3
		goto a
	}
	goto aK
aL:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = c3
	v = c5
	aY = c4
	goto aM
d:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ap
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	goto j
aN:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	N = dc
	goto aO
aP:
	p = aY
	goto aQ
aR:
	if p != 0 {
		y = c
		P = v
		Q = p
		goto c
	}
	if c&3 != 0 {
		y = c
		P = v
		Q = p
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if df&31 != 12 {
		y = c
		P = v
		Q = p
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	w = aZ
	x = a0
	a1 = a0
	goto aS
aT:
	al = a1
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 18079868 {
		goto aY
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if a2 != 0 {
		al = a2
		goto a6
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4018(m, x, 18079868)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		am = c
		an = w
		ao = x
		ap = 0
		goto d
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	a4 = c + 20
	if w&1 != 0 {
		goto a7
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = dl
a8:
	dm = *(*int32)(unsafe.Add(a, uint32(a5)))
	O = dm
	goto a0
a7:
	a5 = a4
	goto a8
a1:
	m.StepsLeft = b - 1
	Fn6360(m, O)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	do = m.G1
	if do == a6 {
		am = O
		an = w
		ao = x
		ap = a6
		goto d
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4019(m, y, 16828144)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		am = y
		an = P
		ao = Q
		ap = 2
		goto d
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	R = K
	goto F
G:
	a7 = dD
	goto H
I:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto a9
	}
ba:
	goto J
a9:
	S = 0
	dG = m.G1
	if dG == 2 {
		goto bb
	}
	g = d
	z = S
	a8 = S
bc:
	dO = m.G1
	if dO == 2 {
		goto bd
	}
	as = S
be:
	dV = m.G1
	if dV != 0 {
		goto bf
	}
	q = base.B2i32(g == 0)
bg:
	dW = m.G1
	if dW == 0 {
		goto bh
	}
	bb = S
	T = z
	U = q
bi:
	dY = m.G1
	if dY == 0 {
		goto bj
	}
bk:
	dZ = m.G1
	bd = 0
	if base.B2i32(dZ == bd)|base.B2i32(as == bd) != 0 {
		goto bl
	}
bm:
	d1 = m.G1
	if d1 == 0 {
		goto bn
	}
bo:
	d2 = m.G1
	if d2 == 0 {
		goto bp
	}
	V = T
	W = U
e:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(as == 1) != 0 {
		goto bq
	}
br:
	d9 = m.G1
	if d9 == 0 {
		goto bs
	}
k:
	ej = m.G1
	if ej == 1 {
		h = d
		i = R
		j = 4
		goto a
	}
	goto ba
bb:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	dM = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	g = dL
	z = dN
	a8 = dM
	goto bc
l:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bk
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(au))) = g
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bi
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	goto k
bd:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	as = dU
	goto be
bf:
	q = a8
	goto bg
bh:
	if q != 0 {
		V = z
		W = q
		goto e
	}
	if g&3 != 0 {
		V = z
		W = q
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if dX&31 != 12 {
		V = z
		W = q
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ba = a9 & -2
	bb = ba
	T = a9
	U = ba
	goto bi
bj:
	at = bb
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 18079868 {
		goto bo
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if bc != 0 {
		at = bc
		goto bt
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4018(m, U, 18079868)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bi = T
		bj = U
		bk = 0
		goto l
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	be = g + 20
	if T&1 != 0 {
		goto bu
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = d4 + 256
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	d6 = d5 | 16
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(d6)
	goto k
bu:
	bf = be
	goto bv
bq:
	m.StepsLeft = b - 1
	Fn4019(m, g, 16828144)
	a = m.M
	b = m.StepsLeft
	bh = 1
	d8 = m.G1
	if d8 == bh {
		bi = V
		bj = W
		bk = bh
		goto l
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	X = R
	goto L
M:
	bl = ek
	goto N
O:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 5) != 0 {
		goto bw
	}
bx:
	goto P
bw:
	m.StepsLeft = b - 1
	Fn7238(m, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = d
		i = X
		j = 5
		goto a
	}
	goto bx
Q:
	ep = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Y = ep
	goto R
S:
	bm = 1
	m.StepsLeft = b - 1
	er = Fn7244(m, d, 2, Y, bm)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == bm {
		h = d
		i = Y
		j = 6
		goto a
	}
	Z = er
	goto T
U:
	m.StepsLeft = b - 1
	eu = Fn4964(m, Z)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = Z
		i = Y
		j = 7
		goto a
	}
	bn = eu
	goto V
W:
	m.G0 = D + 16
	m.StepsLeft = b
	return bn
}
func Fn5006(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aY, aZ, a0, a1, a2, n, a3, a4, a5, a6, a7, a8, g, av, af int32
	var aw, w, ax, a9, ba, bb, bc, bd, be, bf, h, bg, bh, ay, ag, i int32
	var ah, bi, bj, F, bk, az, G, bl, bm, bn, bo, bp, H, bq, br, bs int32
	var bt, e, ai, aA, aj, bu, bv, bw, bx, by, bz, bA, x, bB, bC, aB int32
	var c, bD, aC, aD, aE, bE, bF, o, bG, I, bH, aF, J, y, bI, K int32
	var bJ, bK, aG, bL, L, bM, aH, aI, bN, ak, al, bO, bP, bQ, bR, bS int32
	var bT, aJ, am, bU, bV, bW, an, bX, bY, bZ, N, O, P, Q, b0, b1 int32
	var b2, b3, b4, b5, R, b6, b7, b8, b9, ca, aK, cb, j, z, cc, S int32
	var cd, ce, cf, cg, ch, T, ci, cj, ck, cl, f, ao, aL, ap, cm, cn int32
	var co, cp, cq, cr, cs, A, ct, cu, aM, d, cv, aN, aO, aP, cw, cx int32
	var p, cy, U, cz, aQ, V, B, cA, W, cB, cC, aR, cD, X, cE, aS int32
	var aT, cF, aq, ar, cG, cH, cI, cJ, cK, cL, aU, as, cM, cN, cO, at int32
	var cP, cQ, cR, Y, Z, aa, ab, cS, cT, cU, cV, cW, cX, ac, cY, cZ int32
	var c0, aV, c1, c2, c3, k, c4, c5, c6, C, c7, D, c8, ad, c9, da int32
	var db, aW, aX, au, dc, dd, E, de, df, dg, ae, dh, di, dj, dk, dl int32
	var q, r, s, t, u, dm, dn, do, dp, dq, dr, v, ds, dt, du int32
	_ = dj
	l = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	g = l0
	av = l
	af = l
	aw = l
	w = l
	ax = l
h:
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	h = l
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	ag = av
	i = aw
	ah = ax
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	F = ag
n:
	bk = m.G1
	az = 0
	if base.B2i32(bk == az)|base.B2i32(h == az) != 0 {
		goto o
	}
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	j = F
	z = af
r:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	c2 = m.G1
	if c2 == 0 {
		goto u
	}
	k = g
v:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	C = z
x:
	c7 = m.G1
	if c7 != 0 {
		goto y
	}
	D = C & 4
z:
	c8 = m.G1
	if c8 == 0 {
		goto A
	}
	ad = C
B:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	aW = k
D:
	aX = aW
	au = ad
E:
	dc = m.G1
	if dc == 0 {
		goto F
	}
	E = aX
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	ae = j
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
d:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = a3
	av = a8
	af = a4
	aw = a5
	w = a6
	ax = a7
	goto h
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = u
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ah
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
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
	h = bf
	goto j
k:
	bh = m.G0
	ay = bh - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, _consts[56])) = 58
	ag = 1
	i = ay
	ah = -1
	goto l
m:
	if ag != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	F = bj
	goto n
o:
	G = 0
	bl = m.G1
	if bl == 2 {
		goto N
	}
	e = F
	ai = G
	aA = G
	aj = G
O:
	bu = m.G1
	if bu == 2 {
		goto P
	}
	x = G
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	c = aA
S:
	bD = m.G1
	aC = 0
	if base.B2i32(bD == aC)|base.B2i32(x == aC) != 0 {
		goto T
	}
	o = ai
U:
	bG = m.G1
	if bG != 0 {
		goto V
	}
	I = base.B2i32(o == -1)
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	J = o
	y = I
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	K = J
aa:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(x == 1) != 0 {
		goto ab
	}
	L = K
ac:
	bM = m.G1
	if L != 0 {
		goto ad
	}
	aH = 1
ae:
	if aH == 0 {
		aJ = L
		am = y
		goto af
	}
	aI = L
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
	ak = aI
	al = y
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
ak:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(x == 2) != 0 {
		goto al
	}
am:
	bT = m.G1
	if bT == 0 {
		goto an
	}
	aJ = ak
	am = al
af:
	bU = m.G1
	if bU == 0 {
		goto ao
	}
	an = e
ap:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(x == 3) != 0 {
		goto aq
	}
ar:
	bZ = m.G1
	if bZ == 0 {
		goto as
	}
e:
	b9 = m.G1
	if b9 == 1 {
		q = g
		r = F
		s = af
		t = w
		u = 0
		goto a
	}
	goto p
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	br = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = bq
	ai = bt
	aA = br
	aj = bs
	goto O
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	goto e
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	x = bA
	goto Q
R:
	bC = m.G0
	aB = bC - 48
	m.G0 = aB
	c = aB
	goto S
T:
	aD = 1
	aE = 0
	m.StepsLeft = b - 1
	bE = Fn9686(m, e, aD, aE)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aD {
		N = e
		O = ai
		P = aj
		Q = aE
		goto b
	}
	o = bE
	goto U
V:
	I = aj
	goto W
X:
	if I != 0 {
		ak = o
		al = I
		goto ai
	}
	aF = o&-2 | base.B2i32(2 < e)
	J = base.B2i32(aF == o)
	y = aF
	goto Y
Z:
	if J != 0 {
		aI = J
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	K = c + 32
	goto aa
ab:
	m.StepsLeft = b - 1
	bK = Fn9686(m, e, 2, K)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bL = m.G1
	if bL == aG {
		N = e
		O = K
		P = y
		Q = aG
		goto b
	}
	L = bK
	goto ac
ad:
	aH = bM
	goto ae
ah:
	m.G0 = c + 48
	goto e
aj:
	bP = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	bQ = Fn9751(m, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4012(m, 16818625, c)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		N = e
		O = ak
		P = al
		Q = 2
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bV = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	bW = Fn9751(m, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	an = c + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4012(m, 16818565, an)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		N = an
		O = aJ
		P = am
		Q = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aK = g + 4
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = aK
	z = cb
	goto r
s:
	S = 0
	cd = m.G1
	if cd == 2 {
		goto at
	}
	f = z
	ao = S
	aL = S
	ap = S
au:
	cm = m.G1
	if cm == 2 {
		goto av
	}
	A = S
aw:
	ct = m.G1
	if ct == 0 {
		goto ax
	}
	d = aL
ay:
	cv = m.G1
	aN = 0
	if base.B2i32(cv == aN)|base.B2i32(A == aN) != 0 {
		goto az
	}
	p = ao
aA:
	cy = m.G1
	if cy != 0 {
		goto aB
	}
	U = base.B2i32(p == -1)
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	V = p
	B = U
aE:
	cA = m.G1
	if cA == 0 {
		goto aF
	}
	W = V
aG:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(A == 1) != 0 {
		goto aH
	}
	X = W
aI:
	cE = m.G1
	if X != 0 {
		goto aJ
	}
	aS = 1
aK:
	if aS == 0 {
		aU = X
		as = B
		goto aL
	}
	aT = X
aM:
	cF = m.G1
	if cF == 0 {
		goto aN
	}
	aq = aT
	ar = B
aO:
	cG = m.G1
	if cG == 0 {
		goto aP
	}
aQ:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(A == 2) != 0 {
		goto aR
	}
aS:
	cL = m.G1
	if cL == 0 {
		goto aT
	}
	aU = aq
	as = ar
aL:
	cM = m.G1
	if cM == 0 {
		goto aU
	}
	at = f
aV:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(A == 3) != 0 {
		goto aW
	}
aX:
	cR = m.G1
	if cR == 0 {
		goto aY
	}
f:
	aV = 1
	c1 = m.G1
	if c1 == aV {
		q = g
		r = j
		s = z
		t = w
		u = aV
		goto a
	}
	goto t
at:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 16
	ch = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	cj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f = ci
	ao = cl
	aL = cj
	ap = ck
	goto au
c:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ab
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	goto f
av:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	A = cs
	goto aw
ax:
	cu = m.G0
	aM = cu - 48
	m.G0 = aM
	d = aM
	goto ay
az:
	aO = 1
	aP = 0
	m.StepsLeft = b - 1
	cw = Fn9686(m, f, aO, aP)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aO {
		Y = f
		Z = ao
		aa = ap
		ab = aP
		goto c
	}
	p = cw
	goto aA
aB:
	U = ap
	goto aC
aD:
	if U != 0 {
		aq = p
		ar = U
		goto aO
	}
	aQ = p&-2 | base.B2i32(2 < f)
	V = base.B2i32(aQ == p)
	B = aQ
	goto aE
aF:
	if V != 0 {
		aT = V
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	W = d + 32
	goto aG
aH:
	m.StepsLeft = b - 1
	cC = Fn9686(m, f, 2, W)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cD = m.G1
	if cD == aR {
		Y = f
		Z = W
		aa = B
		ab = aR
		goto c
	}
	X = cC
	goto aI
aJ:
	aS = cE
	goto aK
aN:
	m.G0 = d + 48
	goto f
aP:
	cH = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	cI = Fn9751(m, cH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4012(m, 16818625, d)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		Y = f
		Z = aq
		aa = ar
		ab = 2
		goto c
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cN = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	cO = Fn9751(m, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cO
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	at = d + 16
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4012(m, 16818565, at)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		Y = at
		Z = aU
		aa = as
		ab = 3
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	k = c3
	goto v
w:
	m.StepsLeft = b - 1
	c5 = Fn9686(m, k, 3, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		q = k
		r = j
		s = z
		t = w
		u = 2
		goto a
	}
	C = c5
	goto x
y:
	D = w
	goto z
A:
	if D != 0 {
		aX = k
		au = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C | 4
	ad = i + 16
	goto B
C:
	m.StepsLeft = b - 1
	da = Fn9686(m, k, 4, ad)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		q = k
		r = j
		s = ad
		t = D
		u = 3
		goto a
	}
	aW = da
	goto D
F:
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	E = dd
	goto G
H:
	m.StepsLeft = b - 1
	df = Fn9686(m, E, 3, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		q = E
		r = j
		s = au
		t = D
		u = 4
		goto a
	}
	ae = df
	goto I
J:
	if ae&4 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae | 4
	goto K
L:
	m.StepsLeft = b - 1
	dj = Fn9686(m, E, 4, i)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		q = E
		r = ae
		s = au
		t = D
		u = 5
		goto a
	}
	goto d
M:
	m.G0 = i + 32
	m.StepsLeft = b
	return ah
}
func Fn5089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, W, X, Y, Z, aa, n, ab, ac, ad, ae, af, d, v, r, g int32
	var H, ag, ah, ai, aj, ak, al, am, f, an, I, J, s, w, ao, K int32
	var ap, aq, c, ar, e, as, at, t, x, L, N, au, O, av, aw, o int32
	var ax, p, ay, az, aA, y, aB, aC, u, aD, aE, aF, z, A, aG, B int32
	var aH, aI, aJ, aK, aL, P, aM, aN, Q, R, aO, aP, aQ, aR, aS, aT int32
	var aU, S, aV, aW, C, T, D, E, aX, U, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, V, a6, a7, a8, a9, ba, bb, F, bc, bd, be, h, i, j int32
	var k, l, bf, bg, bh, bi, bj, bk, q, bl, bm, bn int32
	G = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	d = l0
	v = l1
	r = l2
	g = l3
	H = G
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	f = G
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	s = v
	w = H
i:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(f == K) != 0 {
		goto j
	}
	c = s
k:
	ar = m.G1
	if ar != 0 {
		goto l
	}
	e = base.B2i32(c == 0)
m:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto n
	}
	if e != 0 {
		p = g
		goto b
	}
	if c&3 != 0 {
		p = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&2048 != 0 {
		p = t
		goto b
	}
	x = t
	L = base.B2i32(t&16415 != 16389)
o:
	if L != 0 {
		goto p
	}
	N = 1
q:
	if N != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	p = x
b:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	y = p
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	u = d
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	z = u
	A = y
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	F = z
H:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	be = m.G1
	if be == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = ab
	v = af
	r = ac
	g = ad
	H = ae
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = l
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = w
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = b
	return 0
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = am
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if I < 0 {
		goto L
	}
	J = I
M:
	s = v | 65536
	w = J
	goto i
L:
	*(*int32)(unsafe.Add(a, _consts[56])) = 8
	J = -1
	goto M
j:
	m.StepsLeft = b - 1
	ap = Fn5024(m, w, s, r, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		h = d
		i = s
		j = r
		k = g
		l = 0
		goto a
	}
	c = ap
	goto k
l:
	e = r
	goto m
n:
	x = g
	L = e
	goto o
p:
	N = as
	goto q
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
O:
	goto s
N:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	av = m.G1
	if av == O {
		h = d
		i = c
		j = e
		k = x
		l = O
		goto a
	}
	goto O
t:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		y = o
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ax < 0 {
		z = d
		A = o
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = d
	m.StepsLeft = b
	return c
u:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		h = d
		i = c
		j = e
		k = p
		l = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	u = aC
	goto z
A:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = u
		i = c
		j = e
		k = y
		l = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	B = 0
	aH = m.G1
	if aH == 2 {
		goto P
	}
	Q = B
	R = B
Q:
	aO = m.G1
	if aO == 2 {
		goto R
	}
	S = B
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	D = Q
	E = R
U:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(S == U) != 0 {
		goto V
	}
W:
	aZ = m.G1
	if aZ == 0 {
		goto X
	}
c:
	a9 = m.G1
	if a9 == 1 {
		h = z
		i = c
		j = e
		k = A
		l = 4
		goto a
	}
	goto F
P:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	aN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = aN
	R = aM
	goto Q
Y:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = D
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	goto c
R:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	S = aU
	goto S
T:
	aW = m.G0
	C = aW - 16
	m.G0 = C
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = T
	D = T
	E = C
	goto U
V:
	m.StepsLeft = b - 1
	Fn8086(m, D)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto Y
	}
	goto W
X:
	m.G0 = E + 16
	goto c
G:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	F = bb
	goto H
I:
	m.StepsLeft = b - 1
	Fn3992(m, F, 17968272, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = F
		i = c
		j = e
		k = A
		l = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5240(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aN, aO, aP, aQ, aR, n, aS, aT, aU, aV, o, H, Z, p, aW int32
	var aX, aY, aZ, a0, a1, a2, q, a3, a4, aa, r, a5, ab, a6, a7, h int32
	var a8, I, a9, ba, ac, J, ad, bb, bc, s, bd, be, bf, bg, bh, bi int32
	var bj, bk, t, bl, bm, bn, bo, bp, bq, br, bs, ae, u, bt, bu, bv int32
	var bw, bx, v, by, bz, bA, bB, c, d, i, af, bC, bD, bE, bF, bG int32
	var bH, bI, K, bJ, e, bK, bL, ag, ah, ai, w, x, bM, L, aj, bN int32
	var ak, bO, bP, bQ, al, bR, am, y, z, bS, bT, N, bU, an, bV, bW int32
	var ao, ap, aq, ar, bX, bY, bZ, b0, b1, b2, A, b3, b4, b5, as, b6 int32
	var at, b7, au, av, b8, b9, ca, cb, cc, aw, cd, ce, cf, cg, ch, ax int32
	var ay, ci, az, cj, O, ck, cl, aA, P, aB, cm, cn, Q, R, S, co int32
	var j, cp, cq, cr, cs, ct, f, cu, cv, cw, cx, cy, cz, B, C, D int32
	var aC, T, aD, cA, cB, cC, cD, cE, cF, cG, U, cH, cI, aE, aF, E int32
	var cJ, aG, cK, cL, k, cM, cN, aH, aI, cO, cP, aJ, cQ, F, cR, cS int32
	var cT, cU, aK, cV, cW, aL, aM, cX, cY, cZ, c0, c1, c2, g, c3, c4 int32
	var c5, c6, c7, c8, V, W, X, Y, c9, da, db, dc, dd, de, G, df int32
	var dg, dh int32
	l = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	o = l0
	H = l
	Z = l
	p = l
k:
	aW = m.G1
	if aW == 2 {
		goto l
	}
	q = l
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	r = Z
o:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(q == ab) != 0 {
		goto p
	}
	h = o
q:
	a8 = m.G1
	if a8 != 0 {
		goto r
	}
	I = base.B2i32(h == 0)
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	s = I
u:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	az = s
w:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	Q = h
	R = az
	S = p
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
a:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aS
	H = aV
	Z = aT
	p = aU
	goto k
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = Y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = X
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	m.StepsLeft = b
	return 0
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto m
n:
	a4 = m.G0
	aa = a4 - 16
	m.G0 = aa
	r = aa
	goto o
p:
	m.StepsLeft = b - 1
	a6 = Fn5056(m, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		V = o
		W = H
		X = p
		Y = 0
		goto b
	}
	h = a6
	goto q
r:
	I = H
	goto s
t:
	if I != 0 {
		goto a
	}
	ba = m.G0
	ac = 16
	J = ba - ac
	m.G0 = J
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ad
	bb = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.G0 = J + ac
	s = bc
	goto u
v:
	be = m.G1
	if be == 2 {
		goto D
	}
	t = s
E:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto F
	}
	ae = 0
G:
	if base.B2i32(bl == 0)|base.B2i32(ae == 0) != 0 {
		goto H
	}
	at = t
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = 1
	ci = m.G1
	if ci == ay {
		V = h
		W = s
		X = p
		Y = ay
		goto b
	}
	az = ax
	goto w
D:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	t = bk
	goto E
K:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + aw
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = t
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aw
	ax = 0
	goto e
F:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ae = bs
	goto G
H:
	u = 0
	bt = m.G1
	if bt == 2 {
		goto L
	}
	c = t
	d = 18088272
	i = u
	af = u
M:
	bC = m.G1
	if bC == 2 {
		goto N
	}
	K = u
O:
	bJ = m.G1
	if bJ != 0 {
		goto P
	}
	e = base.B2i32(c == 0)
Q:
	bK = m.G1
	if bK == 0 {
		goto R
	}
	ai = u
	w = i
	x = e
S:
	bM = m.G1
	if bM == 0 {
		goto T
	}
U:
	bN = m.G1
	ak = 0
	if base.B2i32(bN == ak)|base.B2i32(K == ak) != 0 {
		goto V
	}
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	y = w
	z = x
c:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	N = d
ab:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		goto K
	}
	at = as
	goto I
L:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = by
	d = bz
	i = bB
	af = bA
	goto M
g:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ar
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ap
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	as = 0
	goto f
N:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	K = bI
	goto O
P:
	e = af
	goto Q
R:
	if e != 0 {
		y = i
		z = e
		goto c
	}
	if c&3 != 0 {
		y = i
		z = e
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&31 != 12 {
		y = i
		z = e
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	ai = ah
	w = ag
	x = ah
	goto S
T:
	L = ai
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == L {
		goto Y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aj != 0 {
		L = aj
		goto af
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4018(m, x, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ao = d
		ap = w
		aq = x
		ar = 0
		goto g
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	al = c + 20
	if w&1 != 0 {
		goto ag
	}
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bR
ah:
	as = am
	goto f
ag:
	am = al
	goto ah
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	N = bT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4019(m, c, N)
	a = m.M
	b = m.StepsLeft
	an = 1
	bV = m.G1
	if bV == an {
		ao = N
		ap = y
		aq = z
		ar = an
		goto g
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+160))))
	av = 3
	ax = int32(uint32(au&16)>>4) | base.B2i32(au&av == av)
	goto e
x:
	O = h + 16
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	if ck == 0 {
		goto a
	}
	cl = m.G0
	aA = 16
	P = cl - aA
	m.G0 = P
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aB
	cm = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	*(*int32)(unsafe.Add(a, uint32(cm+144))) = 2
	m.G0 = P + aA
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = O
	R = cn
	S = r + 12
	goto y
z:
	j = 0
	cp = m.G1
	if cp == 2 {
		goto ai
	}
	B = R
	C = S
	D = j
	aC = j
	T = j
	aD = j
aj:
	cA = m.G1
	if cA == 2 {
		goto ak
	}
	U = j
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	aF = aC
	E = aD
an:
	cJ = m.G1
	aG = 0
	if base.B2i32(cJ == aG)|base.B2i32(U == aG) != 0 {
		goto ao
	}
	k = D
ap:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto aq
	}
	aH = base.B2i32(k == 2)
ar:
	if aH != 0 {
		goto as
	}
	aI = 1
at:
	if aI == 0 {
		goto d
	}
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(U == 1) != 0 {
		goto au
	}
	F = T
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
d:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c6 = m.G1
	if c6 == 1 {
		V = Q
		W = R
		X = S
		Y = 2
		goto b
	}
	goto A
ai:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = cu
	C = cz
	D = cv
	aC = cw
	T = cy
	aD = cx
	goto aj
i:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	goto h
ak:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	U = cG
	goto al
am:
	cI = m.G0
	aE = cI - 16
	m.G0 = aE
	aF = 0
	E = aE
	goto an
ao:
	m.StepsLeft = b - 1
	cK = Fn6533(m, B, D)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aL = D
		aM = 0
		goto i
	}
	k = cK
	goto ap
aq:
	aH = B
	goto ar
as:
	aI = cM
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn4020(m, k, 18073772)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cQ = m.G1
	if cQ == aJ {
		aL = k
		aM = aJ
		goto i
	}
	F = cP
	goto av
aw:
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if C != 0 {
		goto ay
	}
az:
	if cS == -1 {
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aK
	cV = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	*(*int32)(unsafe.Add(a, uint32(cV+144))) = k
	goto d
ay:
	cT = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	goto az
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(F+8)))
	*(*int32)(unsafe.Add(a, _consts[56])) = cU
	goto d
ax:
	m.G0 = E + 16
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	goto a
C:
	m.G0 = r + 16
	m.StepsLeft = b
	return 2
}
func Fn5316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, h, ab, ac, ad, ae, af, ag, d, e, i, c int32
	var j, f, ah, ai, aj, ak, al, am, an, l, ao, o, ap, G, H, I int32
	var J, n, p, aq, K, q, ar, L, as, at, r, au, s, av, g, aw int32
	var N, ax, O, ay, t, az, z, aA, aB, u, aC, aD, aE, aF, aG, aH int32
	var P, aI, aJ, v, A, aK, aL, aM, aN, aO, aP, aQ, B, aR, Q, aS int32
	var aT, C, aU, R, aV, aW, S, T, aX, aY, aZ, a0, a1, a2, U, a3 int32
	var a4, a5, a6, a7, D, E, a8, a9, F, ba, bb, bc, w, x, y, bd int32
	var be, bf, bg, bh, bi, k, bj, bk, bl int32
	var V int64
	W = m.G1
	if W == 2 {
		goto h
	}
	d = l0
	e = l1
	i = l2
	c = l3
	j = l4
	f = l5
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	l = 0
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	o = i
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	q = o
o:
	ar = m.G1
	L = 0
	if base.B2i32(ar == L)|base.B2i32(l == L) != 0 {
		goto p
	}
	r = q
q:
	au = m.G1
	if base.B2i32(au == 0)&base.B2i32(r == -1) != 0 {
		z = r
		goto r
	}
	s = r
s:
	av = m.G1
	if av|s == 0 {
		D = d
		E = s
		goto d
	}
	g = s
e:
	aw = m.G1
	if aw == 0 {
		goto t
	}
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	t = g
b:
	az = m.G1
	if az == 0 {
		goto x
	}
	z = t
r:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	u = d
z:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	D = u
	E = z
d:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	F = D
E:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	bc = m.G1
	if bc == 0 {
		goto H
	}
	m.StepsLeft = b
	return
h:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d = ab
	e = ac
	i = ad
	c = ae
	j = af
	f = ag
	goto i
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	m.StepsLeft = b
	return
j:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	l = an
	goto k
l:
	if i != 0 {
		g = i
		goto e
	}
	if f != 2 {
		g = i
		goto e
	}
	if c == 0 {
		t = i
		goto b
	}
	o = base.B2i32(j&2 == 0)
	goto m
n:
	if o == 0 {
		goto I
	}
	if j&4 == 0 {
		D = d
		E = o
		goto d
	}
	if j&8 != 0 {
		goto J
	}
	K = 34
K:
	q = K
	goto o
I:
	G = 1
	H = 0
	if c == H {
		n = H
		goto f
	}
	V = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(G)
	I = base.I32_wrap_i64(V)
	if uint32(c|G) < 65536 {
		n = I
		goto f
	}
	if base.I32_wrap_i64(int64(uint64(V)>>32)) != 0 {
		goto L
	}
	J = I
M:
	n = J
f:
	m.StepsLeft = b - 1
	p = Fn9847(m, n)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if aq&3 == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, p, int32(0), n)
c:
	s = p
	goto s
L:
	J = -1
	goto M
J:
	K = 33
	goto K
p:
	m.StepsLeft = b - 1
	as = Fn9665(m, c, 3, q, -1, 0)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		w = d
		x = q
		y = 0
		goto a
	}
	r = as
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e+16))) = N
	*(*int32)(unsafe.Add(a, uint32(e+8))) = j & -513
	*(*int32)(unsafe.Add(a, uint32(e+4))) = c
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	if f == N {
		t = g
		goto b
	}
	if f&3 != 0 {
		t = g
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4466(m, d, f)
	a = m.M
	b = m.StepsLeft
	O = 1
	ay = m.G1
	if ay == O {
		w = d
		x = g
		y = O
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return
y:
	aB = *(*int32)(unsafe.Add(a, _consts[56]))
	u = aB
	goto z
A:
	aD = m.G1
	if aD == 2 {
		goto N
	}
	v = u
	A = 16834167
O:
	aK = m.G1
	if aK == 2 {
		goto P
	}
	B = 0
Q:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(B == Q) != 0 {
		goto R
	}
	C = v
S:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(B == 1) != 0 {
		goto T
	}
U:
	aW = m.G1
	if aW == 0 {
		goto V
	}
W:
	a6 = m.G1
	if a6 == 1 {
		w = u
		x = z
		y = 2
		goto a
	}
	goto B
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = aI
	A = aJ
	goto O
g:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = T
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	goto W
P:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = aQ
	goto Q
R:
	m.StepsLeft = b - 1
	aS = Fn4091(m, v, A)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		S = v
		T = 0
		goto g
	}
	C = aS
	goto S
T:
	m.StepsLeft = b - 1
	Fn4121(m, C)
	a = m.M
	b = m.StepsLeft
	R = 1
	aV = m.G1
	if aV == R {
		S = C
		T = R
		goto g
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a9 = *(*int32)(unsafe.Add(a, _consts[71]))
	F = a9
	goto E
F:
	m.StepsLeft = b - 1
	Fn3992(m, F, 16983852, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		w = F
		x = E
		y = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, c, B int32
	var C, H, I, l, n, ai, aj, ak, al, am, an, ao, o, ap, aq, J int32
	var f, g, ar, as, K, L, D, h, i, at, t, E, F, au, N, av int32
	var aw, O, ax, P, ay, Q, u, p, az, aA, R, aB, v, aC, aD, aE int32
	var j, q, r, s, aF, aG, aH, S, T, U, V, aI, aJ, G, aK, aL int32
	var aM, w, x, y, z, A, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	k = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	B = l1
	C = l2
	H = k
	I = k
	l = k
	n = k
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	o = k
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	f = H
	g = I
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	D = f
	h = l
	i = n
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	F = D
l:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(o == N) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	O = F
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	u = c
	p = O
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	v = u
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	j = v
	q = p
	r = h
	s = i
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	S = j
	T = q
	U = r
	V = s
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	G = S
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	m.StepsLeft = b
	return
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 28
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ab
	B = ah
	C = ac
	H = ad
	I = ae
	l = af
	n = ag
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 28
	m.StepsLeft = b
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
	J = aq - 16
	m.G0 = J
	f = base.B2i32(c == 0)
	g = J
	goto h
i:
	if f != 0 {
		j = c
		q = f
		r = l
		s = n
		goto b
	}
	if c&3 != 0 {
		j = c
		q = f
		r = l
		s = n
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		j = c
		q = f
		r = l
		s = n
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	D = L
	h = K
	i = L
	goto j
k:
	t = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17968496 {
		O = t
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if E != 0 {
		t = E
		goto E
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, i, 17968496)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = c
		x = F
		y = h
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
	P = c + 20
	if h&1 == 0 {
		goto F
	}
	Q = P
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	u = Q
	p = g + 12
	goto r
F:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ay
	goto G
s:
	m.StepsLeft = b - 1
	aA = Fn5323(m, u, p, C)
	a = m.M
	b = m.StepsLeft
	R = 1
	aB = m.G1
	if aB == R {
		w = u
		x = p
		y = h
		z = i
		A = R
		goto a
	}
	v = aA
	goto t
u:
	aD = base.B2i32(v == 0)
	if v == 0 {
		S = aD
		T = p
		U = h
		V = i
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	m.G0 = g + 16
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn4019(m, j, 16829774)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		w = j
		x = q
		y = r
		z = s
		A = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = *(*int32)(unsafe.Add(a, _consts[72]))
	G = aJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn3992(m, G, 16985568, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		w = G
		x = T
		y = U
		z = V
		A = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, r, z, c int32
	var A, H, s, az, aA, aB, aC, aD, aE, aF, d, aG, aH, I, i, aI int32
	var J, aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV int32
	var aW, aX, aY, aZ, K, a0, L, a1, B, a2, N, O, a3, a4, a5, a6 int32
	var a7, a8, a9, P, ba, bb, bc, bd, be, C, Q, bf, g, bg, R, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, t, bq, br, bs, bt, bu, bv, bw int32
	var bx, S, T, by, bz, U, bA, bB, bC, bD, bE, bF, V, bG, bH, bI int32
	var bJ, bK, W, bL, X, D, bM, u, bN, bO, bP, Y, v, q, bQ, Z int32
	var aa, bR, ab, bS, bT, bU, bV, bW, ac, bX, bY, w, ad, bZ, b0, b1 int32
	var b2, b3, b4, b5, ae, b6, b7, x, b8, af, E, b9, ca, j, cb, ag int32
	var cc, ah, cd, ce, cf, cg, ch, ci, ai, cj, ck, cl, aj, cm, ak, al int32
	var F, cn, am, an, co, cp, G, cq, cr, cs, k, l, n, o, ct, cu int32
	var cv, cw, cx, cy, p, cz, cA, cB int32
	y = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	r = l0
	z = l1
	c = l2
	A = l3
	H = y
	s = y
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	d = y
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	i = H
k:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(d == J) != 0 {
		goto l
	}
	e = r
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	g = s
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	if g != 0 {
		am = e
		an = c
		goto q
	}
	R = base.B2i32(c&1 == 0)
r:
	bh = m.G1
	if R|bh != 0 {
		goto s
	}
	D = c >> 1
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	u = D
v:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	v = e
	q = u
z:
	bQ = m.G1
	if bQ|v == 0 {
		goto A
	}
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
	ak = q
C:
	al = v
	F = ak
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	am = al
	an = F
q:
	co = m.G1
	if co == 0 {
		goto F
	}
	G = am
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
I:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = at
	z = ay
	c = au
	A = av
	H = aw
	s = ax
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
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
	d = aF
	goto i
j:
	aH = m.G0
	I = aH - 16
	m.G0 = I
	i = I
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn5332(m, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		k = r
		l = c
		n = s
		o = 0
		goto a
	}
	e = aJ
	goto m
n:
	aM = m.G1
	if aM == 2 {
		goto K
	}
	f = c
L:
	aT = m.G1
	if aT == 2 {
		goto M
	}
	K = 0
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
	B = f
P:
	a2 = m.G1
	N = 0
	if base.B2i32(a2 == N)|base.B2i32(K == N) != 0 {
		goto Q
	}
R:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = 1
	bf = m.G1
	if bf == Q {
		k = e
		l = c
		n = s
		o = Q
		goto a
	}
	g = C
	goto o
K:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto L
T:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = O
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + P
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + P
	C = 0
	goto b
M:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	K = aZ
	goto N
O:
	if f&1 != 0 {
		goto U
	}
	if f == 0 {
		goto c
	}
	if f&2 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L&31 != 10 {
		goto c
	}
	C = base.B2i32(L&8192 == 0)
	goto b
U:
	C = int32(uint32(f) >> 31)
	goto b
c:
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	B = a1
	goto P
Q:
	O = 0
	m.StepsLeft = b - 1
	Fn3992(m, B, 16829581, O)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto T
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = g
	goto r
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	X = c
W:
	D = X
	goto t
V:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	t = c
Y:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto Z
	}
	S = 0
aa:
	if base.B2i32(bq == 0)|base.B2i32(S == 0) != 0 {
		goto ab
	}
	U = t
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = m.G1
	if bL == 1 {
		k = e
		l = c
		n = g
		o = 2
		goto a
	}
	X = W
	goto W
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	t = bp
	goto Y
ae:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = T
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + V
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + V
	W = 0
	goto d
Z:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto aa
ab:
	T = 0
	m.StepsLeft = b - 1
	by = Fn5925(m, t, T)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ae
	}
	U = by
	goto ac
ad:
	W = U
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	u = i + 12
	goto v
w:
	m.StepsLeft = b - 1
	Fn5401(m, e, z, u, A)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = e
		l = u
		n = g
		o = 3
		goto a
	}
	goto x
y:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = base.B2i32(1073741823 < uint32(Y))
	q = Y
	goto z
A:
	Z = 1
	aa = q << (uint(Z) % 32)
	al = aa
	F = aa | Z
	goto D
B:
	ab = 0
	bS = m.G1
	if bS == 2 {
		goto af
	}
	w = q
	ad = ab
ag:
	bZ = m.G1
	if bZ == 2 {
		goto ah
	}
	ae = ab
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	x = ad
ak:
	b8 = m.G1
	af = 0
	if base.B2i32(b8 == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
	j = x
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		k = v
		l = q
		n = g
		o = 4
		goto a
	}
	ak = aj
	goto C
af:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w = bX
	ad = bY
	goto ag
ao:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = w
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = x
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aj = 0
	goto e
ah:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ae = b5
	goto ai
aj:
	b7 = *(*int32)(unsafe.Add(a, _consts[40]))
	x = b7
	goto ak
al:
	E = 1
	m.StepsLeft = b - 1
	b9 = Fn3251(m, x, E, E)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == E {
		goto ao
	}
	j = b9
	goto am
an:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag&16384 != 0 {
		goto ap
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	ah = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ah
	aj = j
	goto e
ap:
	*(*int32)(unsafe.Add(a, uint32(j))) = ag&-16744449 | 32768
	ah = w
	goto aq
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return F
F:
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	G = cp
	goto G
H:
	m.StepsLeft = b - 1
	Fn3992(m, G, 16984834, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = G
		l = an
		n = g
		o = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, c, a3, a4, a5, a6, a7, a8, a9, v, d int32
	var n, aj, ak, al, am, ba, bb, bc, bd, be, bf, bg, w, bh, bi, an int32
	var K, x, bj, L, o, bk, N, ao, bl, bm, O, ap, bn, bo, P, aq int32
	var bp, bq, ar, y, br, Q, R, as, at, i, au, z, p, q, r, bs int32
	var av, A, bt, aw, j, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD int32
	var bE, bF, S, s, T, ax, ay, B, C, bG, bH, bI, bJ, bK, bL, bM int32
	var D, bN, bO, az, E, F, bP, bQ, G, bR, aA, aB, bS, bT, t, bU int32
	var aC, H, bV, aD, bW, aE, bX, k, bY, aF, bZ, aG, U, V, b0, b1 int32
	var b2, W, b3, X, Y, Z, aa, ab, b4, b5, b6, b7, b8, b9, f, ca int32
	var cb, cc, aH, cd, aI, l, ce, aJ, aK, cf, aL, aM, cg, aN, aO, I int32
	var J, ch, aP, ci, cj, aQ, ck, aR, u, cl, aS, aT, cm, cn, ac, ad int32
	var co, cp, cq, aU, cr, ae, cs, aV, aW, aX, ct, af, ag, ah, ai, cu int32
	var cv, cw, cx, cy, cz, g, cA, cB, cC int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	v = l0
	d = l1
	n = l2
	aj = h
	ak = h
	al = h
	am = h
j:
	ba = m.G1
	if ba == 2 {
		goto k
	}
	w = h
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	i = n
	au = h
	z = aj
	p = ak
	q = al
	r = am
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	A = z
p:
	bt = m.G1
	aw = 0
	if base.B2i32(bt == aw)|base.B2i32(w == aw) != 0 {
		goto q
	}
	aI = A
r:
	l = aI
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	I = v
	J = d
u:
	ch = m.G1
	if I != 0 {
		goto v
	}
	aP = 1
w:
	if aP != 0 {
		goto x
	}
	u = J
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	ad = I
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	aU = u
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = a3
	d = a4
	n = a5
	aj = a6
	ak = a9
	al = a7
	am = a8
	goto j
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ai
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 28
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
	w = bg
	goto l
m:
	bi = m.G0
	an = 16
	K = bi - an
	m.G0 = K
	x = 0
	bj = m.G0
	L = bj - an
	if 174 < uint32(n) {
		goto E
	}
	o = n
F:
	if o == 0 {
		Q = x
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(bk) <= uint32(o) {
		Q = x
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	ao = N + 20
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bl&1 == 0 {
		goto G
	}
	O = ao
H:
	ap = int32(uint32(o) >> 9)
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bn) <= uint32(ap) {
		y = x
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = *(*int32)(unsafe.Add(a, uint32(bo+ap<<2)))
	if P == 0 {
		y = x
		goto d
	}
	aq = P + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bp&1 != 0 {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bq
J:
	y = ar + o&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = L + 12
	if y == 0 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(y+4)))
	Q = br
c:
	R = Q
L:
	as = *(*int32)(unsafe.Add(a, uint32(R+12)))
	at = as + d + 1
	i = as
	au = base.B2i32(1023 < uint32(at))
	z = K
	p = at
	q = K
	r = R
	goto n
E:
	o = int32(uint32(n) >> 4)
	goto F
G:
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	O = bm
	goto H
I:
	ar = aq
	goto J
K:
	R = 0
	goto L
o:
	if au != 0 {
		A = q + 12
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	av = z - (p+15)&-16
	m.G0 = av
	l = av
	goto s
q:
	j = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	S = A
	s = p
	T = j
	ax = j
	ay = j
	B = j
	C = j
N:
	bG = m.G1
	if bG == 2 {
		goto O
	}
	D = j
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	E = ax
	F = ay
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	G = S
T:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(D == aA) != 0 {
		goto U
	}
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	t = G
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	H = E
Z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(D == 1) != 0 {
		goto aa
	}
	k = H
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	U = B
	V = C
ad:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(D == 2) != 0 {
		goto ae
	}
	W = t
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		af = v
		ag = d
		ah = A
		ai = 0
		goto a
	}
	aI = aH
	goto r
M:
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
	S = bz
	s = bF
	T = bA
	ax = bB
	ay = bC
	B = bD
	C = bE
	goto N
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ab
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 28
	aH = 0
	goto e
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	D = bM
	goto P
Q:
	bO = m.G0
	az = bO - 16
	m.G0 = az
	E = base.B2i32(0 <= s)
	F = az
	goto R
S:
	if E != 0 {
		t = S
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	G = bQ
	goto T
U:
	aB = 0
	m.StepsLeft = b - 1
	Fn3992(m, G, 16965469, aB)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		X = G
		Y = E
		Z = B
		aa = C
		ab = aB
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aC
	H = aC
	goto Z
aa:
	aD = 0
	m.StepsLeft = b - 1
	bW = Fn4458(m, H, aD, 32794, 1610612736, aD, 16)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bX = m.G1
	if bX == aE {
		X = t
		Y = H
		Z = B
		aa = C
		ab = aE
		goto b
	}
	k = bW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	aF = k + 12
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bZ)
	aG = k + 4
	*(*int64)(unsafe.Add(a, uint32(aG))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	U = aF
	V = aG
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn4591(m, s)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		X = t
		Y = k
		Z = U
		aa = V
		ab = 2
		goto b
	}
	W = b1
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = s
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(T)
	m.G0 = F + 16
	aH = W
	goto e
t:
	if d != 0 {
		goto ah
	}
ai:
	aJ = r + 16
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if aK&8192 != 0 {
		goto aj
	}
	aL = aJ
ak:
	aM = d + l
	if i == 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	base.MemoryCopy(m, aM, aL, i)
f:
	cg = 62
	*(*uint8)(unsafe.Add(a, uint32(aM+i))) = uint8(cg)
	aN = 127
	aO = int32(uint32(aK)>>22) & aN
	I = base.B2i32(aO != aN)
	J = aO
	goto u
ah:
	base.MemoryCopy(m, l, v, d)
	goto ai
aj:
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = cf
	goto ak
v:
	aP = ch
	goto w
x:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(w == 1) != 0 {
		goto al
	}
	aR = J
am:
	u = aR
	goto y
al:
	m.StepsLeft = b - 1
	cj = Fn3567(m, r)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ck = m.G1
	if ck == aQ {
		af = I
		ag = J
		ah = l
		ai = aQ
		goto a
	}
	aR = cj
	goto am
z:
	aS = 0
	if u < aS {
		ac = aS
		goto g
	}
	aT = u & 16777215
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	if cm <= aT {
		ac = 0
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[8])))
	ac = cn
g:
	ad = ac
	goto A
B:
	m.StepsLeft = b - 1
	cp = Fn7680(m, l, p, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		af = ad
		ag = u
		ah = l
		ai = 2
		goto a
	}
	aU = cp
	goto C
D:
	ae = q + 12
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cs == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW
	if aV == aW {
		goto h
	}
	aX = aV + 4
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, ct)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = q + 16
	m.StepsLeft = b
	return aU
}
func Fn5473(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aA, aB, aC, aD, aE, l, aF, aG, aH, g, W, X, aI, aJ, aK int32
	var aL, aM, aN, aO, n, aP, Y, t, j, aQ, aR, k, aS, Z, aa, G int32
	var aT, ab, aU, aV, H, aW, I, aX, J, ac, ad, K, u, aY, ae, aZ int32
	var a0, a1, a2, a3, L, a4, af, a5, a6, a7, a8, a9, ba, bb, ag, bc int32
	var ah, bd, v, be, ai, aj, bf, bg, d, bh, ak, al, am, bi, an, bj int32
	var bk, bl, bm, bn, bo, bp, N, bq, br, bs, O, ao, bt, P, bu, w int32
	var ap, bv, bw, bx, aq, ar, x, y, by, bz, bA, as, e, o, bB, Q int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, R, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, at, bT, bU, bV, bW, bX, bY, bZ, au, b0, b1, b2, b3, b4 int32
	var b5, b6, z, A, B, C, b7, b8, b9, ca, cb, cc, p, cd, ce, cf int32
	var av, cg, ch, S, h, ci, b, T, q, cj, ck, i, aw, ax, f, ay int64
	var az, U, V, r, s, D, E int64
	F = 0
	av = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	g = l0
	W = F
	X = F
	S = av
	h = av
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	n = F
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	t = W
	j = X
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	k = t
	b = S
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	G = g
o:
	aT = m.G1
	ab = 0
	if base.B2i32(aT == ab)|base.B2i32(n == ab) != 0 {
		goto p
	}
	H = G
q:
	aW = m.G1
	if aW == 0 {
		e = H
		o = k
		r = b
		s = h
		goto a
	}
	I = H
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	K = I
	u = k
	q = h
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	P = K
v:
	bu = m.G1
	if bu == 0 {
		e = P
		o = u
		r = b
		s = q
		goto a
	}
	w = P
	ap = u
	ay = b
	az = q
w:
	bv = m.G1
	if bv != 0 {
		goto x
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	bx = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aq = bw<<9 | 66
	ar = bx
y:
	x = aq
	U = ay
	V = az
	y = ar
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
	as = y
B:
	e = as
	o = x
	r = U
	s = V
a:
	bB = m.G1
	if bB != 0 {
		goto C
	}
	Q = base.B2i32(e == 0)
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
c:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	cg = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ch = *(*int64)(unsafe.Add(a, uint32(l)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = aF
	W = aH
	X = aG
	S = cg
	h = ch
	goto g
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = C
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = E
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 28
	m.StepsLeft = c
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	n = aO
	goto i
j:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	t = base.B2i32(2 < uint32(Y))
	j = Y
	goto k
l:
	if t != 0 {
		w = g
		ap = t
		ay = S
		az = h
		goto w
	}
	ci = *(*int64)(unsafe.Add(a, uint32(g+8)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	k = aR
	b = ci
	goto m
n:
	if k != 0 {
		I = g
		goto r
	}
	Z = base.B2i32(1073741823 < uint64(b))
	if Z != 0 {
		G = Z
		goto o
	}
	aa = 1
	e = base.I32_wrap_i64(b)<<(uint(aa)%32) | aa
	o = k
	r = b
	s = h
	goto a
p:
	m.StepsLeft = c - 1
	aU = Fn3287(m, b)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		z = G
		A = k
		B = j
		D = b
		E = h
		C = 0
		goto b
	}
	H = aU
	goto q
s:
	J = base.B2i32(0 <= b)
	if J == 0 {
		goto I
	}
	T = 0 - b
	ac = base.B2i32(1073741824 < uint64(b))
	if ac == 0 {
		goto J
	}
	K = ac
	u = J
	q = T
	goto t
I:
	x = 578
	U = b
	V = h
	y = I + 8
	goto z
J:
	ad = 1
	e = base.I32_wrap_i64(T)<<(uint(ad)%32) | ad
	o = J
	r = b
	s = T
	goto a
u:
	ae = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	i = q
	af = ae
	aw = 0
L:
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	ag = ae
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	v = af
	f = aw
P:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(ag == ai) != 0 {
		goto Q
	}
	d = v
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	bt = m.G1
	if bt == ao {
		z = K
		A = u
		B = j
		D = b
		E = q
		C = ao
		goto b
	}
	P = O
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a3)))
	cj = *(*int64)(unsafe.Add(a, uint32(L)))
	ck = *(*int64)(unsafe.Add(a, uint32(L)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	i = cj
	af = a4
	aw = ck
	goto L
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = f
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	O = 0
	goto d
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ag = bb
	goto N
O:
	if !(uint64(i+1073741824) <= 2147483647) {
		ax = i >> 63
		bd = *(*int32)(unsafe.Add(a, _consts[40]))
		v = bd
		f = ax ^ i - ax
		goto P
	}
	ah = 1
	O = base.I32_wrap_i64(i)<<(uint(ah)%32) | ah
	goto d
Q:
	aj = 1
	m.StepsLeft = c - 1
	bf = Fn3251(m, v, 2, aj)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == aj {
		goto T
	}
	d = bf
	goto R
S:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&16384 != 0 {
		goto U
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = f
	if 4294967296 <= uint64(f) {
		goto V
	}
	an = base.B2i32(base.I32_wrap_i64(f) != 0)
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = an
X:
	if i < 0 {
		goto Y
	}
Z:
	O = d
	goto d
U:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto aa
	}
	al = 0
ab:
	if 4294967296 <= uint64(f) {
		goto ac
	}
	am = al
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak&-16744449 | am
	goto X
aa:
	al = 32768
	goto ab
ac:
	am = 65536
	goto ad
V:
	an = 2
	goto W
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bj & -8193
	goto Z
x:
	aq = ap
	ar = w
	goto y
A:
	m.StepsLeft = c - 1
	bz = Fn3273(m, y, j, 4, 0, x)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		z = y
		A = x
		B = j
		D = U
		E = V
		C = 2
		goto b
	}
	as = bz
	goto B
C:
	Q = j
	goto D
E:
	if Q != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto F
G:
	bE = m.G1
	if bE == 2 {
		goto ae
	}
	R = e
af:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ag
	}
	at = 0
ah:
	if base.B2i32(bL == 0)|base.B2i32(at == 0) != 0 {
		goto ai
	}
aj:
	bU = m.G1
	if bU == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		z = e
		A = o
		B = Q
		D = r
		E = s
		C = 3
		goto b
	}
	goto c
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
ak:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + au
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = R
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + au
	goto e
ag:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	at = bS
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn6629(m, R)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ak
	}
	goto aj
H:
	m.StepsLeft = c
	return e
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, y, j, z, F int32
	var G, am, an, ao, ap, aq, ar, as, f, at, au, H, I, J, K, av int32
	var k, l, n, g, aw, ax, L, A, N, O, o, p, d, ay, P, Q int32
	var az, aA, b, aB, R, aC, S, q, aD, r, aE, T, aF, B, C, aG int32
	var U, aH, h, aI, aJ, aK, aL, aM, aN, aO, aP, s, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, V, aY, aZ, a0, a1, a2, a3, a4, W, a5, a6, a7 int32
	var a8, a9, X, ba, Y, Z, bb, aa, D, ab, bc, bd, E, be, bf, bg int32
	var t, u, v, w, bh, bi, bj, bk, bl, bm, i, bn, bo, bp int32
	x = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	y = l0
	j = l1
	z = l2
	F = x
	G = x
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	f = x
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	k = y
	l = z
	n = F
	g = G
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	o = k
	p = l
	d = n
l:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(f == P) != 0 {
		goto m
	}
	b = p
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	q = o
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	r = q
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	C = r
t:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	h = C
b:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Y = h
x:
	Z = Y
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	aa = Z
	D = b
	ab = d
A:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	E = aa
C:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = ah
	j = al
	z = ai
	F = aj
	G = ak
	goto f
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = w
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	m.StepsLeft = c
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	f = as
	goto h
i:
	au = m.G0
	H = au - 16
	m.G0 = H
	I = 4
	J = (z-1)&-4 + I
	K = *(*int32)(unsafe.Add(a, uint32(y - -64)))
	av = *(*int32)(unsafe.Add(a, uint32(K+I)))
	k = K
	l = J
	n = base.B2i32(uint32(av) <= uint32(J))
	g = H
	goto j
k:
	if n != 0 {
		aa = k
		D = l
		ab = n
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	L = l + ax
	A = *(*int32)(unsafe.Add(a, uint32(L)))
	N = A >> 31
	if A <= 0 {
		goto G
	}
	O = 66
H:
	o = N ^ A - N
	p = O
	d = L + 4
	goto l
G:
	O = 578
	goto H
m:
	Q = 0
	m.StepsLeft = c - 1
	az = Fn3273(m, d, o, 4, Q, p)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		t = o
		u = p
		v = d
		w = Q
		goto a
	}
	b = az
	goto n
o:
	R = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if R < 0 {
		goto I
	}
	S = R
J:
	q = base.B2i32(S&64 == 0)
	goto p
I:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
c:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	S = aC
	goto J
q:
	if q != 0 {
		Z = q
		goto y
	}
	r = base.B2i32(b == 0)
	goto r
s:
	if r != 0 {
		h = r
		goto b
	}
	T = b & 3
	if T != 0 {
		h = T
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = aF & 8
	if B != 0 {
		h = B
		goto b
	}
	C = B
	goto t
u:
	m.StepsLeft = c - 1
	Fn8430(m, b)
	a = m.M
	c = m.StepsLeft
	U = 1
	aH = m.G1
	if aH == U {
		t = C
		u = b
		v = d
		w = U
		goto a
	}
	goto v
w:
	aJ = m.G1
	if aJ == 2 {
		goto K
	}
	s = b
L:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto M
	}
	V = 0
N:
	if base.B2i32(aQ == 0)|base.B2i32(V == 0) != 0 {
		goto O
	}
P:
	aZ = m.G1
	if aZ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		t = h
		u = b
		v = d
		w = 2
		goto a
	}
	Y = X
	goto x
K:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto L
R:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + W
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + W
	X = 0
	goto d
M:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	V = aX
	goto N
O:
	m.StepsLeft = c - 1
	Fn6629(m, s)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto R
	}
	goto P
Q:
	X = s
	goto d
z:
	m.G0 = g + 16
	m.StepsLeft = c
	return b
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	bd = *(*int32)(unsafe.Add(a, _consts[75]))
	E = bd
	goto C
D:
	m.StepsLeft = c - 1
	Fn3992(m, E, 16891016, g)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		t = E
		u = D
		v = ab
		w = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, P, Q, R, S, d, T, U, V, W, X, Y, e, k, F int32
	var G, H, u, Z, aa, ab, ac, ad, ae, af, l, ag, ah, v, ai, w int32
	var c, aj, n, o, p, ak, I, al, am, x, an, f, J, j, ao, K int32
	var L, ap, g, q, r, s, aq, ar, N, as, y, at, au, av, z, aw int32
	var ax, ay, t, az, A, B, C, D, E, aA, aB, aC, aD, aE, aF, h int32
	var aG, aH, aI int32
	_ = ax
	i = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	e = l0
	k = l1
	F = i
	G = i
	H = i
	u = i
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	l = i
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	w = F
	c = G
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	n = k
	o = w
	p = H
l:
	ak = m.G1
	I = 0
	if base.B2i32(ak == I)|base.B2i32(l == I) != 0 {
		goto m
	}
	x = n
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	g = x
	q = o
	r = p
	s = u
p:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	y = q
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	z = y
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	t = g
b:
	az = m.G1
	if az == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = T
	k = Y
	F = U
	G = V
	H = W
	u = X
	goto f
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 24
	m.StepsLeft = b
	return 0
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto h
i:
	ah = m.G0
	v = ah - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k+127))))
	w = base.B2i32(ai == 1)
	c = v
	goto j
k:
	if w != 0 {
		n = k + 100
		o = c + 8
		p = c + 12
		goto l
	}
	t = e
	goto b
m:
	m.StepsLeft = b - 1
	al = Fn7474(m, n, o, p)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		A = n
		B = o
		C = p
		D = u
		E = 0
		goto c
	}
	x = al
	goto n
o:
	if x == 0 {
		goto x
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	j = f + 4
a:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	if K != -1 {
		goto y
	}
	L = 0
z:
	ap = *(*int32)(unsafe.Add(a, _consts[76]))
	g = f
	q = L
	r = ap
	s = c + 12
	goto p
x:
	t = e
	goto b
d:
	switch f {
	case 0:
		j = 18723972
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if f&1 != 0 {
		goto C
	}
	J = 18725468
D:
	j = J
	goto a
B:
	j = 18723968
	goto a
A:
	j = 18723964
	goto a
C:
	J = 18723900
	goto D
y:
	L = K
	goto z
q:
	m.StepsLeft = b - 1
	ar = Fn7463(m, r, q, s)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		A = g
		B = q
		C = r
		D = s
		E = N
		goto c
	}
	y = ar
	goto r
s:
	if y == 0 {
		t = g
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	z = av
	goto t
u:
	m.StepsLeft = b - 1
	ax = m.T0[z].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		A = g
		B = z
		C = r
		D = s
		E = 2
		goto c
	}
	goto v
w:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
}
func Fn5858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, n, Y, Z, o, p, aa, ab, ac, ad, ae, af int32
	var ag, q, ah, A, ai, aj, B, f, ak, g, al, am, an, ao, ap, h int32
	var aq, ar, as, C, D, E, at, au, av, aw, ax, ay, az, r, aA, aB int32
	var s, F, aC, i, j, t, aD, G, aE, aF, e, aG, u, aH, aI, aJ int32
	var H, aK, aL, I, J, K, aM, aN, aO, aP, aQ, aR, k, aS, aT, aU int32
	var L, N, aV, O, aW, P, aX, aY, aZ, a0, a1, a2, v, a3, a4, a5 int32
	var a6, w, a7, c, d, a8, x, Q, l, y, a9, z, R float64
	var S int64
	T = m.G1
	if T == 2 {
		goto f
	}
	o = l0
	p = l1
	w = float64(0)
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	q = 0
i:
	ah = m.G1
	A = 0
	if base.B2i32(ah == A)|base.B2i32(q == A) != 0 {
		goto j
	}
	c = w
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	y = c
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	O = o
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = Y
	p = Z
	w = a6
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto i
j:
	m.StepsLeft = b - 1
	a7 = Fn6116(m, p)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		R = w
		P = 0
		goto c
	}
	c = a7
	goto k
l:
	S = base.I64_reinterpret_f64(c)
	B = base.I32_wrap_i64(int64(uint64(S) >> 32))
	f = B & 2147483647
	if 2146435072 <= uint32(f) {
		goto q
	}
	if uint32(f) <= 1072365567 {
		goto r
	}
	if uint32(f) <= 1075314687 {
		goto s
	}
	x = float64(1)
t:
	if S < 0 {
		goto u
	}
	Q = x
v:
	l = Q
b:
	y = l
	goto m
q:
	l = base.F64_add(base.F64_div(float64(1), c), base.F64_convert_i32_s(1-int32(uint32(B)>>30)&2))
	goto b
r:
	if uint32(f) <= 1043333119 {
		l = base.F64_mul(base.F64_add(base.F64_mul(c, float64(8)), base.F64_mul(c, float64(1.0270333367641007))), float64(0.125))
		goto b
	}
	d = base.F64_mul(c, c)
	l = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), float64(1)))), c)
	goto b
s:
	m.StepsLeft = b - 1
	a8 = Fn9772(m, f, c)
	a = m.M
	b = m.StepsLeft
	x = base.F64_sub(float64(1), a8)
	goto t
u:
	Q = base.F64_neg(x)
	goto v
n:
	g = 0
	al = m.G1
	if al == 2 {
		goto w
	}
	z = y
	C = g
	D = g
	E = g
x:
	at = m.G1
	if at == 2 {
		goto y
	}
	r = g
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	i = C
	j = D
	t = E
B:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(r == G) != 0 {
		goto C
	}
	e = i
D:
	aG = m.G1
	if aG == 0 {
		goto E
	}
	u = j
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
H:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
a:
	aL = m.G1
	if aL == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aV = m.G1
	if aV == N {
		R = y
		P = N
		goto c
	}
	O = L
	goto o
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	a9 = *(*float64)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = a9
	C = as
	D = aq
	E = ar
	goto x
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	L = 0
	goto d
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = az
	goto z
A:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = F
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	i = F
	j = aC
	t = s
	goto B
C:
	m.StepsLeft = b - 1
	aE = Fn4461(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		I = i
		J = j
		K = 0
		goto e
	}
	e = aE
	goto D
E:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = z
	u = base.B2i32(e == 0)
	goto F
G:
	if u != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aI&8 != 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn8430(m, e)
	a = m.M
	b = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		I = e
		J = u
		K = H
		goto e
	}
	goto a
J:
	m.G0 = t + 16
	L = e
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn5867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, y, S int32
	var n, T, U, o, V, aQ, aR, aS, aT, aU, aV, aW, z, aX, W, X int32
	var p, A, Y, B, Z, h, q, i, j, r, C, aa, aY, aZ, a0, a1 int32
	var ab, ac, ad, k, a2, a3, a4, a5, a6, s, a7, a8, a9, ba, f, ae int32
	var af, D, bb, bc, bd, be, bf, bg, bh, t, bi, bj, ag, bk, E, d int32
	var ah, bl, ai, F, G, bm, H, bn, aj, bo, bp, u, bq, br, ak, bs int32
	var I, bt, al, am, bu, bv, bw, J, K, L, bx, by, bz, bA, bB, bC int32
	var v, bD, bE, bF, an, bG, c, bH, bI, ao, bJ, ap, aq, ar, bK, w int32
	var N, bL, bM, as, bN, O, bO, bP, at, au, av, x, P, aw, Q, R int32
	var bQ, ax, ay, az, aA, aB, bR, bS, bT, bU, bV, bW, g, bX, bY, bZ int32
	var aC, aD int64
	l = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	y = l0
	S = l1
	n = l2
	T = l
	U = l
	o = 4
	V = l
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	z = l
g:
	aX = m.G1
	if aX != 0 {
		goto h
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	A = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Y = base.I32_rem_u_s(p+A+20, o)
	if Y != 0 {
		goto i
	}
	B = W
j:
	Z = *(*int32)(unsafe.Add(a, uint32(p+8)))
	h = p
	q = A
	i = X
	j = Z
	r = B
	C = W
	aa = base.B2i32(uint32(Z) < uint32(n+A+B))
k:
	aY = m.G1
	if aa|aY == 0 {
		goto l
	}
	a1 = m.G1
	ab = 0
	if base.B2i32(a1 == ab)|base.B2i32(z == ab) != 0 {
		goto m
	}
	c = h
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	w = q
	N = r
p:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
	O = j
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	au = w
	av = N
t:
	x = c
	P = au
	aw = O
	Q = av
	R = C
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = aJ
	S = aK
	n = aL
	T = aP
	U = aN
	o = aM
	V = aO
	goto e
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aB
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 28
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
	z = aW
	goto g
h:
	h = y
	q = S
	i = T
	j = U
	r = o
	C = V
	aa = 0
	goto k
i:
	B = o - Y
	goto j
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	x = h
	P = q
	aw = a0
	Q = r
	R = aZ
	goto u
m:
	ac = 2
	ad = 20
	k = 0
	a2 = m.G1
	if a2 == ac {
		goto w
	}
	f = ac
	ae = k
	af = k
	D = k
x:
	bb = m.G1
	if bb == 2 {
		goto y
	}
	t = k
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	E = ae
	d = af
	ah = k
	aD = 0
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
	H = D
D:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(t == aj) != 0 {
		goto E
	}
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	u = H
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
	I = f
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	al = I
	am = u
L:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		ay = h
		az = q
		aA = r
		aB = 0
		goto b
	}
	c = an
	goto n
w:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = a7
	ae = ba
	af = a8
	D = a9
	goto x
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = L
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	an = 0
	goto c
y:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	t = bh
	goto z
A:
	bj = m.G0
	ag = bj - 16
	m.G0 = ag
	aC = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(f)
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	E = bk
	d = ag
	ah = base.I32_wrap_i64(int64(uint64(aC) >> 32))
	aD = aC
	goto B
C:
	if ah == 0 {
		goto P
	}
	G = D
Q:
	m.StepsLeft = b - 1
	bm = Fn4449(m)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		al = f
		am = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	H = G
	goto D
P:
	ai = base.I32_wrap_i64(aD)
	F = ai + ad
	if uint32(ai) <= uint32(F) {
		u = F
		goto H
	}
	G = F
	goto Q
E:
	m.StepsLeft = b - 1
	Fn4450(m, E, 16784132, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		J = f
		K = H
		L = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	br = Fn4591(m, u)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bs = m.G1
	if bs == ak {
		J = f
		K = u
		L = ak
		goto a
	}
	I = br
	goto J
K:
	m.G0 = d + 16
	an = I
	goto c
M:
	m.StepsLeft = b - 1
	Fn4451(m)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		J = al
		K = am
		L = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+ao)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ap
	aq = c + ao
	ar = bJ << 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	bK = base.I32_div_u_s(ar, int32(24))
	w = bK << 2
	N = aq
	goto p
q:
	m.StepsLeft = b - 1
	bM = Fn4591(m, w)
	a = m.M
	b = m.StepsLeft
	as = 1
	bN = m.G1
	if bN == as {
		ay = c
		az = w
		aA = N
		aB = as
		goto b
	}
	O = bM
	goto r
s:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	*(*int32)(unsafe.Add(a, uint32(c+16))) = O
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	at = 0
	au = at
	av = at
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x+4))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(x+12))) = Q + (P + n)
	ax = Q + (x + P) + 20
	*(*int32)(unsafe.Add(a, uint32(aw+R<<2))) = ax
	m.StepsLeft = b
	return ax
}
func Fn5884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, v, l, w int32
	var J, K, L, aj, ak, al, am, an, ao, ap, n, aq, ar, o, as, p int32
	var e, f, x, at, N, au, av, aw, ax, ay, q, az, aA, aB, aC, r int32
	var y, z, A, aD, aE, aF, aG, aH, aI, aJ, aK, O, P, aL, aM, Q int32
	var aN, aO, aP, aQ, aR, aS, aT, s, aU, aV, aW, R, aX, b, aY, t int32
	var aZ, g, a0, a1, S, T, a2, a3, U, V, B, u, a4, C, a5, a6 int32
	var W, X, D, a7, h, i, a8, a9, E, ba, bb, bc, F, G, H, I int32
	var bd, be, bf, bg, bh, bi, j, bj, bk, bl int32
	k = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	v = l0
	l = l1
	w = l2
	J = k
	K = k
	L = k
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	n = k
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	p = v
	e = J
	f = K
	x = L
i:
	at = m.G1
	N = 0
	if base.B2i32(at == N)|base.B2i32(n == N) != 0 {
		goto j
	}
	b = p
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	t = b - 2
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	B = b
	u = e
o:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	W = u
q:
	X = B
	D = W
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	h = X
	i = D
a:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	E = h
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	bc = m.G1
	if bc == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = ad
	l = ai
	w = ae
	J = af
	K = ag
	L = ah
	goto e
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = I
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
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
	n = ap
	goto g
h:
	ar = m.G0
	o = ar - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	as = *(*int32)(unsafe.Add(a, _consts[78]))
	p = as
	e = 2
	f = o
	x = o + 12
	goto i
j:
	au = m.G1
	if au == 2 {
		goto y
	}
	r = l
	y = p
	z = 1
	A = x
z:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto A
	}
	O = 0
B:
	if base.B2i32(aD == 0)|base.B2i32(O == 0) != 0 {
		goto C
	}
	Q = r
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		F = p
		G = l
		H = e
		I = 0
		goto b
	}
	b = R
	goto k
y:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = az
	y = aA
	z = aB
	A = aC
	goto z
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = P
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = A
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	R = 0
	goto c
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto B
C:
	P = 0
	m.StepsLeft = c - 1
	aL = Fn8636(m, r, y, z, A, 10, P)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto F
	}
	Q = aL
	goto D
E:
	R = Q
	goto c
l:
	t = l
	goto m
n:
	switch t {
	case 0, 8:
		X = b
		D = e
		goto r
	default:
	}
	if b == 0 {
		h = b
		i = e
		goto a
	}
	if b&3 != 0 {
		h = b
		i = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&31 != 7 {
		h = b
		i = g
		goto a
	}
	if g&8192 == 0 {
		goto G
	}
	if g&4161536 != 65536 {
		h = b
		i = g
		goto a
	}
	S = b + 12
H:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a2&32 != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = a3
J:
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	B = V
	u = T
	goto o
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if a0 != 2 {
		h = b
		i = g
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = a1
	goto H
I:
	U = b + 12
	goto J
p:
	C = 1
	m.StepsLeft = c - 1
	a5 = Fn8624(m, u, w, C, f)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == C {
		F = B
		G = t
		H = u
		I = C
		goto b
	}
	W = a5
	goto q
s:
	m.G0 = f + 16
	m.StepsLeft = c
	return D
t:
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	E = a9
	goto u
v:
	m.StepsLeft = c - 1
	Fn3992(m, E, 16912841, 0)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = E
		G = t
		H = i
		I = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, d, c, ac, ad, aO int32
	var aP, aQ, aR, aS, aT, aU, i, aV, aW, ae, s, f, aX, t, aY, af int32
	var aZ, g, a0, a1, ag, a2, a3, I, a4, J, a5, K, a6, a7, a8, a9 int32
	var ba, j, bb, bc, bd, be, k, L, ah, ai, bf, bg, bh, bi, bj, bk int32
	var bl, u, bm, bn, aj, N, l, n, bo, ak, al, am, O, bp, an, bq int32
	var br, v, bs, bt, ao, bu, P, bv, bw, bx, ap, w, by, Q, R, bz int32
	var bA, bB, bC, bD, bE, o, bF, bG, bH, aq, ar, bI, S, bJ, x, bK int32
	var y, bL, as, bM, bN, bO, bP, bQ, p, bR, bS, bT, bU, bV, z, T int32
	var A, U, V, bW, bX, bY, bZ, b0, b1, b2, W, b3, at, b4, b5, X int32
	var b6, b7, Y, b8, b9, au, ca, av, cb, aw, ax, ay, cc, cd, ce, cf int32
	var cg, ch, q, ci, cj, ck, az, cl, Z, cm, aA, h, aB, cn, B, co int32
	var aa, cp, cq, cr, aC, e, cs, C, D, E, ct, cu, cv, cw, cx, cy int32
	var F, cz, cA, cB int32
	var cC, aD, aE, G, cD, cE, ab float64
	H = 0
	aF = m.G1
	if aF == 2 {
		goto i
	}
	d = l0
	c = l1
	ac = H
	ad = H
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	i = H
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	s = ac
	f = ad
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	t = s
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	g = t
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
t:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(i == ag) != 0 {
		goto u
	}
	I = g
v:
	a4 = m.G1
	if a4 == 0 {
		e = I
		goto a
	}
	J = I
w:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	S = J
y:
	bJ = m.G1
	if bJ == 0 {
		e = S
		goto a
	}
	x = S
c:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	y = x
A:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	Z = d
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	h = Z
	aB = y
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	aa = aB
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
	aC = aa
I:
	e = aC
a:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	c = aN
	ac = aL
	ad = aM
	goto j
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = E
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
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
	i = aU
	goto l
m:
	aW = m.G0
	ae = aW - 16
	m.G0 = ae
	s = base.B2i32(d&1 == 0)
	f = ae
	goto n
o:
	if s != 0 {
		h = d
		aB = s
		goto E
	}
	if d == c {
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	t = base.B2i32(c == 0)
	goto p
K:
	e = 6
	goto a
L:
	e = 0
	goto a
q:
	if t != 0 {
		x = t
		goto c
	}
	af = c & 2
	if af != 0 {
		x = af
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	g = aZ&31 - 4
	goto r
s:
	switch g {
	case 0:
		J = g
		goto w
	default:
		x = g
		goto c
	case 6:
	}
	goto t
u:
	m.StepsLeft = b - 1
	a2 = Fn3304(m, c, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		C = d
		D = g
		E = 0
		goto b
	}
	I = a2
	goto v
x:
	K = 0
	a6 = m.G1
	if a6 == 2 {
		goto M
	}
	k = d
	L = c
	ah = K
	ai = K
	aD = float64(0)
N:
	bf = m.G1
	if bf == 2 {
		goto O
	}
	u = K
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	N = L
	l = ah
	n = ai
	G = aD
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	O = N
	ab = G
T:
	bp = m.G1
	an = 0
	if base.B2i32(bp == an)|base.B2i32(u == an) != 0 {
		goto U
	}
	v = O
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 1) != 0 {
		goto W
	}
	P = v
X:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(u == 2) != 0 {
		goto Y
	}
	ap = l
Z:
	w = ap
d:
	by = m.G1
	if by == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = 1
	bI = m.G1
	if bI == ar {
		C = d
		D = J
		E = ar
		goto b
	}
	S = aq
	goto y
M:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	cC = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = bb
	L = be
	ah = bd
	ai = bc
	aD = cC
	goto N
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = R
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	aq = 0
	goto f
O:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = bl
	goto P
Q:
	bn = m.G0
	aj = bn - 16
	m.G0 = aj
	aE = *(*float64)(unsafe.Add(a, uint32(L+12)))
	N = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(aE)&9223372036854775807))
	l = 0
	n = aj
	G = aE
	goto R
S:
	if N != 0 {
		w = l
		goto d
	}
	m.StepsLeft = b - 1
	cD = Fn9787(m, G, n+8)
	a = m.M
	b = m.StepsLeft
	if base.F64_ne(cD, float64(0)) != 0 {
		w = l
		goto d
	}
	ak = 0
	al = base.B2i32(k&1 == ak)
	if al != ak {
		cE = *(*float64)(unsafe.Add(a, uint32(n)+8))
		O = al
		ab = cE
		goto T
	}
	if base.F64_eq(base.F64_convert_i32_s(k>>1), G) != 0 {
		goto ab
	}
	am = 0
ac:
	w = am
	goto d
ab:
	am = 6
	goto ac
U:
	m.StepsLeft = b - 1
	bq = Fn3298(m, ab)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		Q = O
		R = 0
		goto e
	}
	v = bq
	goto V
W:
	m.StepsLeft = b - 1
	bt = Fn3266(m, v)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bu = m.G1
	if bu == ao {
		Q = v
		R = ao
		goto e
	}
	P = bt
	goto X
Y:
	m.StepsLeft = b - 1
	bw = Fn3304(m, k, P)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		Q = P
		R = 2
		goto e
	}
	ap = bw
	goto Z
aa:
	m.G0 = n + 16
	aq = w
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 140
	y = f + 8
	goto A
B:
	as = 0
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	z = 3283
	T = d
	A = c
	U = y
	V = as
ae:
	bW = m.G1
	if bW == 2 {
		goto af
	}
	W = as
ag:
	b3 = m.G1
	at = 0
	if base.B2i32(b3 == at)|base.B2i32(W == at) != 0 {
		goto ah
	}
	X = A
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	Y = V
ak:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(W == 1) != 0 {
		goto al
	}
	av = z
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G1
	if cl == 1 {
		C = d
		D = y
		E = 2
		goto b
	}
	Z = az
	goto C
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = bR
	T = bV
	A = bS
	U = bT
	V = bU
	goto ae
h:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ay
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ax
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	az = 0
	goto g
af:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	W = b2
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn4499(m, A)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aw = A
		ax = V
		ay = 0
		goto h
	}
	X = b4
	goto ai
aj:
	m.StepsLeft = b - 1
	b7 = Fn4152(m)
	a = m.M
	b = m.StepsLeft
	Y = b7
	goto ak
al:
	m.StepsLeft = b - 1
	b9 = Fn8126(m, z, T, X, U, 0, Y)
	a = m.M
	b = m.StepsLeft
	au = 1
	ca = m.G1
	if ca == au {
		aw = X
		ax = Y
		ay = au
		goto h
	}
	av = b9
	goto am
an:
	az = av
	goto g
D:
	if Z&-3 != 0 {
		goto ao
	}
	aA = 0
ap:
	e = aA
	goto a
ao:
	aA = 6
	goto ap
F:
	B = 2
	if h == 0 {
		e = B
		goto a
	}
	if h&2 != 0 {
		e = B
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 10 {
		e = B
		goto a
	}
	aa = B
	goto G
H:
	m.StepsLeft = b - 1
	cq = Fn3304(m, h, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		C = h
		D = aa
		E = 3
		goto b
	}
	aC = cq
	goto I
J:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn5974(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, aM, aN, aO, aP, aQ, K, aR, aS, aT, b, ag, ah, aU, aV, aW int32
	var aX, aY, aZ, a0, e, a1, a2, ai, r, d, a3, a4, s, a5, aj, ak int32
	var a6, a7, a8, a9, ba, L, bb, bc, bd, h, N, al, be, bf, bg, bh int32
	var bi, bj, bk, am, bl, i, bm, an, ao, bn, bo, t, bp, ap, bq, br int32
	var u, bs, bt, bu, bv, bw, bx, O, by, bz, bA, P, bB, v, bC, Q int32
	var aq, bD, bE, ar, as, bF, bG, w, bH, at, bI, bJ, bK, bL, bM, R int32
	var bN, bO, bP, j, S, au, bQ, bR, bS, bT, bU, bV, bW, av, bX, k int32
	var bY, aw, ax, bZ, b0, x, b1, ay, b2, b3, y, b4, b5, b6, b7, b8 int32
	var b9, T, ca, cb, cc, U, az, cd, z, ce, V, cf, f, cg, A, ch int32
	var ci, cj, ck, cl, cm, B, cn, co, cp, cq, C, W, X, Y, cr, cs int32
	var ct, cu, cv, cw, cx, cy, aA, aB, cz, cA, aC, cB, cC, cD, cE, cF int32
	var cG, cH, D, cI, cJ, cK, aD, cL, g, cM, E, cN, aE, cO, cP, cQ int32
	var cR, cS, F, cT, cU, cV, cW, G, Z, aa, aF, cX, cY, cZ, c0, c1 int32
	var c2, c3, aG, c4, c5, ab, c6, aH, ac, c7, c8, aI, c9, da, db, dc int32
	var dd, de, df, H, dg, dh, di, aJ, dj, aK, l, I, dk, ad, aL, dl int32
	var dm, ae, dn, do, dp, n, o, p, q, dq, dr, ds, dt, du, dv, af int32
	var dw, dx, dy int32
	J = 0
	aM = m.G1
	if aM == 2 {
		goto k
	}
	b = l0
	ag = J
	ah = J
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	e = J
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	r = ag
	d = ah
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	s = r
r:
	a5 = m.G1
	aj = 0
	if base.B2i32(a5 == aj)|base.B2i32(e == aj) != 0 {
		goto s
	}
	v = s
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	aq = v
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	w = aq
x:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	z = w
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	f = z
a:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	A = f
C:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	g = A
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
G:
	E = g
h:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	aK = b
I:
	l = aK
	I = E
c:
	dk = m.G1
	if dk == 0 {
		goto J
	}
	ad = l
	aL = I
K:
	dl = m.G1
	if dl == 0 {
		goto L
	}
	ae = d
M:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	dp = m.G1
	if dp == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	aS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b = aR
	ag = aT
	ah = aS
	goto l
b:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = q
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(af))) = n
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = p
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	m.StepsLeft = c
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e = a0
	goto n
o:
	a2 = m.G0
	ai = a2 - 16
	m.G0 = ai
	r = base.B2i32(b&1 == 0)
	d = ai
	goto p
q:
	if r != 0 {
		aq = r
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[40]))
	s = a4
	goto r
s:
	ak = 0
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	h = s
	N = 60
	al = ak
R:
	be = m.G1
	if be == 2 {
		goto S
	}
	am = ak
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	i = al
V:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(am == an) != 0 {
		goto W
	}
	t = h
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		n = b
		o = s
		p = d
		q = 0
		goto b
	}
	v = P
	goto t
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	bc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	h = bb
	N = bc
	al = bd
	goto R
Z:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ao
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	P = 0
	goto d
S:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	am = bk
	goto T
U:
	if h != 0 {
		i = 0
		goto V
	}
	P = 1
	goto d
W:
	ao = 0
	m.StepsLeft = c - 1
	bn = Fn8617(m, h, N, ao)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto Z
	}
	t = bn
	goto X
Y:
	if t == 0 {
		u = i
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ap == 0 {
		u = i
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bq&15 == 7 {
		u = i
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(uint32(br)>>20) & 1
e:
	P = u
	goto d
u:
	Q = base.B2i32(v == 0)
	if v == 0 {
		f = Q
		goto a
	}
	if b < 0 {
		E = Q
		goto h
	}
	l = b
	I = Q
	goto c
w:
	bE = base.B2i32(b == 0)
	if b == 0 {
		f = bE
		goto a
	}
	ar = b & 2
	if ar != 0 {
		f = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = base.B2i32(as&31 != 10)
	if as&31 != 10 {
		f = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[40]))
	w = bG
	goto x
y:
	at = 0
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	j = w
	S = 60
	au = at
ab:
	bQ = m.G1
	if bQ == 2 {
		goto ac
	}
	av = at
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	k = au
af:
	bY = m.G1
	aw = 0
	if base.B2i32(bY == aw)|base.B2i32(av == aw) != 0 {
		goto ag
	}
	x = j
ah:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 1
	cd = m.G1
	if cd == az {
		n = b
		o = w
		p = d
		q = az
		goto b
	}
	z = U
	goto z
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	bO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	j = bN
	S = bO
	au = bP
	goto ab
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ax
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	U = 0
	goto f
ac:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	av = bW
	goto ad
ae:
	if j != 0 {
		k = 0
		goto af
	}
	U = 1
	goto f
ag:
	ax = 0
	m.StepsLeft = c - 1
	bZ = Fn8617(m, j, S, ax)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto aj
	}
	x = bZ
	goto ah
ai:
	if x == 0 {
		y = k
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ay == 0 {
		y = k
		goto g
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if b2&15 == 7 {
		y = k
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	y = int32(uint32(b3)>>20) & 1
g:
	U = y
	goto f
A:
	V = base.B2i32(z == 0)
	if z == 0 {
		f = V
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cf&32 == 0 {
		E = V
		goto h
	}
	l = b
	I = V
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	A = d + 12
	goto C
D:
	ci = m.G1
	if ci == 2 {
		goto ak
	}
	C = b
	W = 60
	X = 1
	Y = A
al:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto am
	}
	aA = 0
an:
	if base.B2i32(cr == 0)|base.B2i32(aA == 0) != 0 {
		goto ao
	}
	aC = C
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cL = m.G1
	if cL == 1 {
		n = b
		o = A
		p = d
		q = 2
		goto b
	}
	g = aD
	goto E
ak:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	co = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = cn
	W = co
	X = cp
	Y = cq
	goto al
ar:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aB
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aD = 0
	goto i
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aA = cy
	goto an
ao:
	aB = 0
	m.StepsLeft = c - 1
	cz = Fn8636(m, C, W, X, Y, 10, aB)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto ar
	}
	aC = cz
	goto ap
aq:
	aD = aC
	goto i
F:
	if g == 10 {
		ad = b
		aL = g
		goto K
	}
	if g&-3 == 0 {
		l = b
		I = g
		goto c
	}
	goto G
H:
	aE = 0
	cO = m.G1
	if cO == 2 {
		goto as
	}
	G = 3376
	Z = b
	aa = 133
	aF = aE
at:
	cX = m.G1
	if cX == 2 {
		goto au
	}
	aG = aE
av:
	c4 = m.G1
	if c4 == 0 {
		goto aw
	}
	ab = aF
ax:
	c6 = m.G1
	aH = 0
	if base.B2i32(c6 == aH)|base.B2i32(aG == aH) != 0 {
		goto ay
	}
	aI = G
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dj = m.G1
	if dj == 1 {
		n = b
		o = E
		p = d
		q = 3
		goto b
	}
	aK = aJ
	goto I
as:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cT
	Z = cU
	aa = cV
	aF = cW
	goto at
aB:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = ac
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ab
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	aJ = 0
	goto j
au:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aG = c3
	goto av
aw:
	m.StepsLeft = c - 1
	c5 = Fn4152(m)
	a = m.M
	c = m.StepsLeft
	ab = c5
	goto ax
ay:
	ac = 0
	m.StepsLeft = c - 1
	c7 = Fn8126(m, G, Z, ac, aa, ac, ab)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aB
	}
	aI = c7
	goto az
aA:
	aJ = aI
	goto j
J:
	m.G0 = d + 16
	m.StepsLeft = c
	return l
L:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = dm
	goto M
N:
	m.StepsLeft = c - 1
	Fn3478(m, ad, ae, 16836298)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		n = ad
		o = aL
		p = ae
		q = 4
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5983(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aT, aU, aV, aW, aX, t, aY, aZ, a0, a1, b, ai, aj, e, a2 int32
	var a3, a4, a5, a6, a7, a8, i, a9, ba, ak, u, d, bb, bc, v, bd int32
	var al, am, be, bf, bg, bh, bi, Q, bj, bk, bl, j, R, an, bm, bn int32
	var bo, bp, bq, br, bs, ao, bt, k, bu, ap, aq, bv, bw, w, bx, ar int32
	var by, bz, x, bA, bB, bC, bD, bE, bF, S, bG, bH, bI, T, bJ, y int32
	var bK, bL, bM, as, at, bN, bO, au, av, bP, bQ, l, z, bR, aw, bS int32
	var bT, bU, bV, bW, U, bX, bY, bZ, n, V, ax, b0, b1, b2, b3, b4 int32
	var b5, b6, ay, b7, o, b8, az, aA, b9, ca, A, cb, aB, cc, cd, B int32
	var ce, cf, cg, ch, ci, cj, W, ck, cl, cm, X, aC, cn, g, co, cp int32
	var aD, Y, Z, aE, cq, aa, aF, aG, cr, aH, aI, aJ, ab, ac, aK, cs int32
	var aL, p, q, aM, h, f, ct, C, cu, cv, cw, cx, cy, cz, D, cA int32
	var cB, cC, cD, E, ad, ae, af, cE, cF, cG, cH, cI, cJ, cK, cL, aN int32
	var aO, cM, cN, aP, cO, cP, cQ, cR, cS, cT, cU, F, cV, cW, cX, aQ int32
	var cY, G, cZ, H, r, I, c0, ag, aR, aS, c1, c2, ah, c3, c4, c5 int32
	var J, K, L, N, O, c6, c7, c8, c9, da, db, P, dc, dd, de int32
	s = 0
	aT = m.G1
	if aT == 2 {
		goto m
	}
	b = l0
	ai = s
	aj = s
	e = s
n:
	a2 = m.G1
	if a2 == 2 {
		goto o
	}
	i = s
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	u = ai
	d = aj
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	v = u
t:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(i == al) != 0 {
		goto u
	}
	y = v
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	at = y
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	l = at
	z = e
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	g = z
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	h = l
	f = g
a:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	C = h
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	G = C
G:
	cZ = m.G1
	if base.B2i32(cZ == 0)&base.B2i32(G == 10) != 0 {
		ag = b
		aR = G
		aS = f
		goto H
	}
	H = b
	r = G
	I = f
d:
	c0 = m.G1
	if c0 == 0 {
		goto I
	}
	ag = H
	aR = r
	aS = I
H:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	ah = d
K:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = aY
	ai = a1
	aj = aZ
	e = a0
	goto n
c:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = O
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(P))) = J
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	m.StepsLeft = c
	return 0
o:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto p
q:
	ba = m.G0
	ak = ba - 16
	m.G0 = ak
	u = base.B2i32(b&1 == 0)
	d = ak
	goto r
s:
	if u != 0 {
		at = u
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, _consts[40]))
	v = bc
	goto t
u:
	am = 0
	be = m.G1
	if be == 2 {
		goto O
	}
	j = v
	R = 62
	an = am
P:
	bm = m.G1
	if bm == 2 {
		goto Q
	}
	ao = am
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	k = an
T:
	bu = m.G1
	ap = 0
	if base.B2i32(bu == ap)|base.B2i32(ao == ap) != 0 {
		goto U
	}
	w = j
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bJ = m.G1
	if bJ == 1 {
		J = b
		K = v
		L = d
		N = e
		O = 0
		goto c
	}
	y = T
	goto v
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j = bj
	R = bk
	an = bl
	goto P
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aq
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	T = 0
	goto e
Q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ao = bs
	goto R
S:
	if j != 0 {
		k = 0
		goto T
	}
	T = 1
	goto e
U:
	aq = 0
	m.StepsLeft = c - 1
	bv = Fn8617(m, j, R, aq)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto X
	}
	w = bv
	goto V
W:
	if w == 0 {
		x = k
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ar == 0 {
		x = k
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if by&15 == 7 {
		x = k
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(bz)>>20) & 1
f:
	T = x
	goto e
w:
	bL = base.B2i32(y == 0)
	if y == 0 {
		h = bL
		f = e
		goto a
	}
	bM = base.B2i32(1 < b)
	if 1 < b {
		goto Y
	}
	as = 0
Z:
	H = bM
	r = as
	I = e
	goto d
Y:
	as = 6
	goto Z
y:
	bO = base.B2i32(b == 0)
	if b == 0 {
		h = bO
		f = e
		goto a
	}
	au = b & 2
	if au != 0 {
		h = au
		f = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = base.B2i32(av&31 != 10)
	if av&31 != 10 {
		h = bP
		f = e
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[40]))
	l = 0
	z = bQ
	goto z
A:
	aw = 0
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	n = z
	V = 62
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
	o = ax
af:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(ay == az) != 0 {
		goto ag
	}
	A = n
ah:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = 1
	cn = m.G1
	if cn == aC {
		J = b
		K = l
		L = d
		N = z
		O = aC
		goto c
	}
	g = X
	goto B
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	n = bX
	V = bY
	ax = bZ
	goto ab
aj:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = n
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = o
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	X = 0
	goto g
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
	if n != 0 {
		o = 0
		goto af
	}
	X = 1
	goto g
ag:
	aA = 0
	m.StepsLeft = c - 1
	b9 = Fn8617(m, n, V, aA)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto aj
	}
	A = b9
	goto ah
ai:
	if A == 0 {
		B = o
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aB == 0 {
		B = o
		goto h
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cc&15 == 7 {
		B = o
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	B = int32(uint32(cd)>>20) & 1
h:
	X = B
	goto g
C:
	if g == 0 {
		h = l
		f = g
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cp&32 == 0 {
		H = b
		r = l
		I = g
		goto d
	}
	aD = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y&16384 == aD {
		goto ak
	}
	aa = 1
	aF = Y & 16744448
	if aF == 0 {
		p = aa
		goto b
	}
	aG = b + 12
	cr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cr == 0 {
		goto al
	}
	q = 0
i:
	if q != 0 {
		goto am
	}
	aM = 6
an:
	H = q
	r = aM
	I = g
	goto d
b:
	q = p
	goto i
j:
	p = 1
	goto b
k:
	ac = ab<<2 + aJ - 4
	aK = ab
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cs != 0 {
		goto ap
	}
	aL = aK - 1
	if aL != 0 {
		ac = ac - 4
		aK = aL
		goto ao
	}
	goto j
al:
	if aF == 32768 {
		p = aa
		goto b
	}
	aI = int32(uint32(Y)>>15) & 511
	if aI == 0 {
		p = aa
		goto b
	}
	aJ = aG
	ab = aI
	goto k
aq:
	aH = 1
	if Z != aH {
		aJ = aE
		ab = Z
		goto k
	}
	p = aH
	goto b
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if Z == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cq == 0 {
		goto aq
	}
	q = 0
	goto i
ap:
	q = 0
	goto i
am:
	aM = aD
	goto an
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	C = d + 12
	goto E
F:
	cv = m.G1
	if cv == 2 {
		goto ar
	}
	E = b
	ad = 62
	ae = 1
	af = C
as:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto at
	}
	aN = 0
au:
	if base.B2i32(cE == 0)|base.B2i32(aN == 0) != 0 {
		goto av
	}
	aP = E
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cY = m.G1
	if cY == 1 {
		J = b
		K = C
		L = d
		N = f
		O = 2
		goto c
	}
	G = aQ
	goto G
ar:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = cA
	ad = cB
	ae = cC
	af = cD
	goto as
ay:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aO
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = af
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aQ = 0
	goto l
at:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aN = cL
	goto au
av:
	aO = 0
	m.StepsLeft = c - 1
	cM = Fn8636(m, E, ad, ae, af, 10, aO)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ay
	}
	aP = cM
	goto aw
ax:
	aQ = aP
	goto l
I:
	m.G0 = d + 16
	m.StepsLeft = c
	return r
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = c2
	goto K
L:
	m.StepsLeft = c - 1
	Fn3478(m, ag, ah, 16836298)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		J = ag
		K = aR
		L = ah
		N = aS
		O = 3
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5993(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bb, bc, bd, be, bf, v, bg, bh, bi, c, ak, al, bj, bk, bl int32
	var bm, bn, bo, bp, g, bq, br, am, w, h, bs, an, bt, ao, ap, aq int32
	var T, bu, ar, bv, bw, bx, by, bz, as, bA, x, bB, bC, bD, bE, bF int32
	var bG, bH, U, bI, at, bJ, bK, bL, au, av, bM, aw, bN, bO, bP, ax int32
	var bQ, bR, bS, bT, bU, bV, ay, bW, bX, bY, bZ, az, aA, b0, aB, b1 int32
	var y, z, b2, V, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd int32
	var W, A, B, C, aC, aD, ce, cf, cg, ch, ci, cj, ck, X, cl, cm int32
	var Y, aE, cn, co, cp, D, E, Z, cq, aF, aG, cr, cs, e, ct, cu int32
	var aH, F, G, aa, cv, aI, aJ, aK, cw, aL, aM, aN, aO, cx, aP, cy int32
	var cz, aQ, aR, aS, aT, cA, cB, cC, cD, cE, cF, j, cG, cH, cI, aU int32
	var aV, cJ, d, cK, H, cL, aW, cM, ab, ac, cN, cO, I, cP, k, J int32
	var cQ, cR, K, cS, L, cT, cU, cV, cW, cX, N, cY, cZ, c0, c1, f int32
	var aX, aY, aZ, c2, c3, c4, c5, c6, c7, c8, a0, c9, da, ad, a1, o int32
	var db, dc, ae, O, af, ag, dd, a2, de, df, P, dg, a3, dh, di, ah int32
	var dj, dk, dl, dm, dn, do, Q, dp, dq, dr, a4, ds, ai, dt, du, dv int32
	var dw, p, q, r, dx, dy, dz, dA, dB, dC, R, dD, dE, dF int32
	var dG, l, dH, aj, dI, n, a5, a6, a7, a8, a9, ba, s, t, u float64
	S = 0
	bb = m.G1
	if bb == 2 {
		goto m
	}
	c = l0
	ak = S
	al = S
	l = float64(0)
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	g = S
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	w = ak
	h = al
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	T = w
t:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(g == ar) != 0 {
		goto u
	}
	ba = l
v:
	az = c
	aA = T
	s = ba
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	y = az
	z = aA
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	d = y
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	H = z
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	ac = H
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	I = ac
c:
	cP = m.G1
	if cP == 0 {
		goto H
	}
	k = d
	J = I
	t = s
d:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	K = J
J:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	ai = k
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
N:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dG = *(*float64)(unsafe.Add(a, uint32(v)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bg
	ak = bi
	al = bh
	l = dG
	goto n
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = r
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(R)+12)) = u
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	g = bp
	goto p
q:
	br = m.G0
	am = br - 16
	m.G0 = am
	w = base.B2i32(c&1 == 0)
	h = am
	goto r
s:
	if w == 0 {
		goto R
	}
	bt = base.B2i32(c == 0)
	if c == 0 {
		k = c
		J = bt
		t = l
		goto d
	}
	ao = c & 2
	if ao != 0 {
		k = c
		J = ao
		t = l
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		k = c
		J = aq
		t = l
		goto d
	}
	T = aq
	goto t
R:
	an = c >> 1
	az = an
	aA = w
	s = base.F64_convert_i32_s(an)
	goto w
u:
	bv = m.G1
	if bv == 2 {
		goto S
	}
	x = c
	aj = float64(0)
T:
	bB = m.G1
	if bB == 2 {
		goto U
	}
	U = 0
V:
	bI = m.G1
	at = 0
	if base.B2i32(bI == at)|base.B2i32(U == at) != 0 {
		goto W
	}
	n = aj
X:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	au = base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
Z:
	if au != 0 {
		goto aa
	}
	av = 1
ab:
	if av != 0 {
		goto ac
	}
	a7 = n
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		p = c
		q = T
		u = l
		r = 0
		goto a
	}
	ba = a9
	goto v
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	dH = *(*float64)(unsafe.Add(a, uint32(as)+4))
	x = bA
	aj = dH
	goto T
g:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ax
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*float64)(unsafe.Add(a, uint32(ay)+4)) = a8
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	a9 = float64(0)
	goto f
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	U = bH
	goto V
W:
	m.StepsLeft = b - 1
	dI = Fn3300(m, x)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		a8 = aj
		ax = 0
		goto g
	}
	n = dI
	goto X
Y:
	au = x
	goto Z
aa:
	av = bK
	goto ab
ac:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(U == 1) != 0 {
		goto af
	}
ag:
	bO = m.G1
	if bO != 0 {
		goto ah
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto ai
	}
	a5 = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	a6 = a5
ak:
	a7 = a6
	goto ad
af:
	m.StepsLeft = b - 1
	Fn4005(m, 16883402, 0)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bN = m.G1
	if bN == aw {
		a8 = n
		ax = aw
		goto g
	}
	goto ag
ah:
	a6 = n
	goto ak
ai:
	a5 = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
ae:
	a9 = a7
	goto f
x:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	b1 = *(*int32)(unsafe.Add(a, _consts[77]))
	y = aB
	z = b1
	goto y
z:
	V = 0
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	W = y
	A = z
	B = 4
	C = 20
	aC = V
	aD = V
am:
	ce = m.G1
	if ce == 2 {
		goto an
	}
	X = V
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	D = W
	E = aC
	Z = aD
aq:
	cq = m.G1
	aF = 0
	if base.B2i32(cq == aF)|base.B2i32(X == aF) != 0 {
		goto ar
	}
	e = D
as:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if e&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F&31 != 26 {
		goto e
	}
	if F&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F & -131078
	aJ = F
	aK = aH
au:
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	aL = aJ
	aM = aK
	aN = base.B2i32(cw&64 == 0)
av:
	if aN != 0 {
		goto aw
	}
	aO = 1
ax:
	if aO != 0 {
		goto ay
	}
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = 1
	cJ = m.G1
	if cJ == aV {
		p = y
		q = z
		u = s
		r = aV
		goto a
	}
	d = aU
	goto A
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = b8
	A = cd
	B = b9
	C = ca
	aC = cb
	aD = cc
	goto am
i:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aT
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aU = 0
	goto h
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	X = ck
	goto ao
ap:
	cm = m.G0
	Y = cm - 16
	m.G0 = Y
	aE = 12
	cn = *(*int32)(unsafe.Add(a, uint32(W+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+aE)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+328)))
	D = cp
	E = Y
	Z = Y + aE
	goto aq
ar:
	aG = 1
	m.StepsLeft = b - 1
	cr = Fn4459(m, D, A, B, aG, C, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aG {
		aQ = D
		aR = B
		aS = C
		aT = 0
		goto i
	}
	e = cr
	goto as
at:
	aL = B
	aM = C
	aN = A
	goto av
e:
	G = int32(uint32(aH-12) >> 2)
	aa = 127
	cv = base.B2i32(uint32(G) < uint32(aa))
	if uint32(G) < uint32(aa) {
		goto aB
	}
	aI = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aI<<19 | 1610612736
	aJ = cv
	aK = G
	goto au
aB:
	aI = G
	goto aC
aw:
	aO = ct
	goto ax
ay:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn4460(m, e)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cy = m.G1
	if cy == aP {
		aQ = e
		aR = aL
		aS = aM
		aT = aP
		goto i
	}
	goto aE
aA:
	m.G0 = E + 16
	aU = e
	goto h
B:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = s
	H = base.B2i32(d == 0)
	goto C
D:
	if H != 0 {
		I = H
		goto c
	}
	aW = d & 3
	if aW != 0 {
		I = aW
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ab = cM & 8
	if ab != 0 {
		I = ab
		goto c
	}
	ac = ab
	goto E
F:
	m.StepsLeft = b - 1
	Fn8430(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = d
		q = ac
		u = s
		r = 2
		goto a
	}
	goto G
H:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
I:
	cR = *(*int32)(unsafe.Add(a, _consts[79]))
	K = cR
	goto J
K:
	L = 0
	cT = m.G1
	if cT == 2 {
		goto aF
	}
	f = k
	aX = L
	aY = L
	aZ = L
aG:
	c2 = m.G1
	if c2 == 2 {
		goto aH
	}
	a0 = L
aI:
	c9 = m.G1
	if c9 == 0 {
		goto aJ
	}
	ae = f
	O = aX
	af = aY
	ag = aZ
aK:
	dd = m.G1
	a2 = 0
	if base.B2i32(dd == a2)|base.B2i32(a0 == a2) != 0 {
		goto aL
	}
	P = O
aM:
	dg = m.G1
	if dg == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		p = k
		q = K
		u = t
		r = 3
		goto a
	}
	ai = a4
	goto L
aF:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f = cY
	aX = cZ
	aY = c1
	aZ = c0
	goto aG
aO:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a4 = 0
	goto j
aH:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a0 = c8
	goto aI
aJ:
	da = m.G0
	ad = da - 16
	m.G0 = ad
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	o = f + 4
b:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	dc = Fn6055(m, db)
	a = m.M
	b = m.StepsLeft
	ae = 0
	O = dc
	af = ad + 15
	ag = ad
	goto aK
k:
	switch f {
	case 0:
		o = 18723972
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if f&1 != 0 {
		goto aR
	}
	a1 = 18725468
aS:
	o = a1
	goto b
aQ:
	o = 18723968
	goto b
aP:
	o = 18723964
	goto b
aR:
	a1 = 18723900
	goto aS
aL:
	m.StepsLeft = b - 1
	de = Fn8429(m, O, af, 4643)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aO
	}
	P = de
	goto aM
aN:
	if P == 2 {
		ah = ae
		goto l
	}
	a3 = P + 16
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if dh&32 == 0 {
		ah = a3
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(a3)))
	ah = di
l:
	m.G0 = ag + 16
	a4 = ah
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	goto N
O:
	m.StepsLeft = b - 1
	Fn3992(m, K, 16816904, h)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = ai
		q = K
		u = t
		r = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, r, N, O, s, c, P, Q, R, S, T int32
	var U, V, t, W, l, u, X, h, Y, n, Z, v, aa, ab, ac, ad int32
	var ae, w, af, ag, i, o, ah, ai, aj, ak, al, am, an, p, ao, x int32
	var ap, aq, d, ar, y, as, j, at, k, au, av, e, aw, z, ax, A int32
	var B, C, D, ay, az, aA, aB, aC, aD, E, aE, aF, aG, q, aH, F int32
	var f, aI, aJ, aK, aL, aM, aN, aO, G, aP, aQ, aR int32
	g = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	s = l0
	c = l1
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	t = g
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	l = s
	u = g
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	n = l
k:
	Z = m.G1
	v = 0
	if base.B2i32(Z == v)|base.B2i32(t == v) != 0 {
		goto l
	}
	F = n
m:
	f = F
a:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = N
	c = O
	goto e
o:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	m.StepsLeft = b
	return 0
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto g
h:
	l = 9
	u = c & 1
	goto i
j:
	if u != 0 {
		f = l
		goto a
	}
	h = 2
	if c == 0 {
		f = h
		goto a
	}
	if c&2 != 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 10 {
		f = h
		goto a
	}
	n = h
	goto k
l:
	aa = m.G1
	if aa == 2 {
		goto p
	}
	i = c
	o = g
q:
	ah = m.G1
	if ah == 2 {
		goto r
	}
	p = g
s:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(p == x) != 0 {
		goto t
	}
	d = i
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	j = o
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	e = j
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		goto o
	}
	F = q
	goto m
p:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = af
	o = ag
	goto q
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = D
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
	q = 0
	goto b
r:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	p = an
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn3340(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = i
		C = o
		D = 0
		goto c
	}
	d = ap
	goto u
v:
	y = 1
	if uint32(d) <= 1073741823 {
		q = d<<(uint(y)%32) | y
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[40]))
	j = as
	goto w
x:
	k = 1
	m.StepsLeft = b - 1
	au = Fn3251(m, j, k, k)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == k {
		B = d
		C = j
		D = k
		goto c
	}
	e = au
	goto y
z:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z&16384 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = d
	A = 1
B:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = A
	q = e
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = z&-16744449 | 32768
	A = d
	goto B
n:
	m.StepsLeft = b
	return f
}
func Fn6188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, c, w, l, T int32
	var n, as, at, au, av, aw, ax, ay, o, az, f, aA, aB, U, V, p int32
	var q, x, aC, r, y, z, aD, W, aE, aF, A, aG, X, aH, B, Y int32
	var C, s, g, aI, aJ, t, D, E, d, h, Z, aK, aa, i, F, ab int32
	var ac, ad, aL, u, G, H, I, aM, ae, aN, aO, af, ag, ah, J, aP int32
	var v, K, L, N, aQ, aR, aS, O, P, Q, R, S, aT, aU, aV, aW int32
	var aX, aY, j, aZ, a0, a1 int32
	k = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	c = l0
	w = l1
	l = k
	T = k
	n = k
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	o = k
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	f = c & 3
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	p = l
	q = f
	x = n
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	z = x
m:
	aD = m.G1
	W = 0
	if base.B2i32(aD == W)|base.B2i32(o == W) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	A = z
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	C = c
	s = p
	g = q
s:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	u = C
	G = s
	H = g
	I = A
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	af = u
	ag = G
	ah = H
	J = I
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	v = af
	K = ag
	L = ah
	N = J
c:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	aS = m.G1
	if aS == 0 {
		goto C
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
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = an
	w = ao
	l = ar
	T = ap
	n = aq
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = S
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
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
	o = ay
	goto g
h:
	f = T
	goto i
j:
	if f != 0 {
		v = c
		K = l
		L = f
		N = n
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		v = c
		K = l
		L = f
		N = n
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	p = U
	q = V
	x = V
	goto k
l:
	r = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17977300 {
		A = r
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if y != 0 {
		r = y
		goto D
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4018(m, q, 17977300)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		O = c
		P = p
		Q = q
		R = z
		S = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if p&1 == 0 {
		goto E
	}
	B = X
F:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	C = B
	s = Y
	g = base.B2i32(Y == 0)
	goto s
E:
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	B = aH
	goto F
t:
	if g == 0 {
		goto G
	}
	ab = s
	ac = g
	ad = A
H:
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	u = aL
	G = ab
	H = ac
	I = ad
	goto u
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	t = aJ
	D = s
	E = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		i = E
		goto b
	}
	if d&3 != 0 {
		i = E
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h&31 != 5 {
		i = h
		goto b
	}
	Z = d + 16
	if h&8192 != 0 {
		goto J
	}
	aa = Z
K:
	if aa == w {
		af = t
		ag = D
		ah = h
		J = d
		goto y
	}
	i = h
b:
	F = D - 1
	if F != 0 {
		t = t + 4
		D = F
		E = i
		goto I
	}
	ab = F
	ac = i
	ad = d
	goto H
J:
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aK
	goto K
v:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16826279, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aN = m.G1
	if aN == ae {
		O = u
		P = G
		Q = H
		R = I
		S = ae
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b
	return J
A:
	m.StepsLeft = b - 1
	Fn4019(m, v, 16808604)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		O = v
		P = K
		Q = L
		R = N
		S = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, c, r, k int32
	var s, D, E, al, am, an, ao, ap, aq, ar, t, as, at, F, au, l int32
	var d, av, G, H, aw, ax, I, J, u, v, ay, K, az, L, N, aA int32
	var O, n, e, aB, aC, w, aD, P, Q, R, aE, S, aF, aG, aH, o int32
	var aI, x, aJ, T, y, z, U, aK, h, aL, aM, p, aN, aO, A, aP int32
	var V, B, C, W, aQ, i, aR, aS, q, aT, aU, aV, X, Y, Z, aW int32
	var aX, aY, aZ, a0, a1, g, a2, a3, a4 int32
	var a5, a6 int64
	j = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	c = l0
	r = l1
	k = l2
	s = j
	D = j
	E = j
i:
	al = m.G1
	if al == 2 {
		goto j
	}
	t = j
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	l = D
	d = E
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	u = s
	v = l
o:
	ay = m.G1
	K = 0
	if base.B2i32(ay == K)|base.B2i32(t == K) != 0 {
		goto p
	}
q:
	L = u
	N = v
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	n = L
	e = N
t:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto u
	}
	if n != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a5 = *(*int64)(unsafe.Add(a, uint32(c+188)))
	*(*int64)(unsafe.Add(a, uint32(w))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c+196)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = a6
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	P = w
	Q = base.B2i32(aD&32 == 0)
v:
	if Q != 0 {
		goto w
	}
	R = 1
x:
	if R != 0 {
		goto y
	}
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
f:
	aU = m.G1
	if aU == 0 {
		goto B
	}
e:
	aV = m.G1
	if aV == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = af
	r = ag
	k = ah
	s = ak
	D = ai
	E = aj
	goto i
g:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	t = ar
	goto k
l:
	at = m.G0
	F = at - 32
	m.G0 = F
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+241))))
	l = base.B2i32(au&1 == 0)
	d = F
	goto m
n:
	if l != 0 {
		L = s
		N = l
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+36)))
	H = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+144)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+44)))
	I = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax - I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I - H
	J = H - G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	u = G
	v = J
	goto o
p:
	m.StepsLeft = b - 1
	Fn6203(m, c, 17010659, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		X = u
		Y = v
		Z = 0
		goto g
	}
	goto q
s:
	O = *(*int32)(unsafe.Add(a, uint32(c+184)))
	n = base.B2i32(O == 0)
	e = O
	goto t
u:
	P = n
	Q = n
	goto v
w:
	R = aB
	goto x
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(t == 1) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto f
	}
	goto z
E:
	m.StepsLeft = b - 1
	Fn6368(m, c, e, r, k)
	a = m.M
	b = m.StepsLeft
	S = 1
	aF = m.G1
	if aF == S {
		X = P
		Y = e
		Z = S
		goto g
	}
	goto F
A:
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aI = m.G0
	x = aI - 16
	m.G0 = x
	if o == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[47]))
	if aJ != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn9848(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = x + 16
	aO = m.G0
	A = aO - 16
	m.G0 = A
	if e == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[47]))
	if aP != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn9848(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = A + 16
	goto f
G:
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T == 0 {
		goto I
	}
	h = T
J:
	if h == 0 {
		p = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[64]))
	if aL != 0 {
		p = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn4537(m, aM, o)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	aN = Fn4447(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, aN, o)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	z = 0
	if y == z {
		p = z
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if U == 0 {
		p = z
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(U+12)))
	h = aK
	goto J
H:
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	if V == 0 {
		goto K
	}
	i = V
L:
	if i == 0 {
		q = i
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[64]))
	if aR != 0 {
		q = i
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+328)))
	m.StepsLeft = b - 1
	Fn4537(m, aS, e)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	aT = Fn4447(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, aT, e)
	a = m.M
	b = m.StepsLeft
	goto d
K:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	C = 0
	if B == C {
		q = C
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if W == 0 {
		q = C
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	i = aQ
	goto L
B:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	goto e
C:
	m.G0 = d + 32
	goto D
}
func Fn6517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, e, J, K, ag, aL int32
	var aM, aN, aO, aP, aQ, aR, g, aS, aT, n, o, f, aU, ah, L, aV int32
	var aW, aX, aY, aZ, p, a0, a1, a2, a3, q, h, N, O, a4, a5, a6 int32
	var a7, a8, a9, ba, i, bb, ai, bc, bd, d, be, bf, P, j, bg, bh int32
	var bi, r, bj, aj, bk, bl, k, bm, bn, bo, Q, bp, ak, bq, br, bs int32
	var bt, s, t, u, v, bu, bv, bw, bx, by, bz, w, bA, bB, bC, al int32
	var bD, c, bE, bF, bG, am, bH, bI, x, bJ, an, bK, R, bL, ao, ap int32
	var bM, bN, y, bO, S, bP, bQ, z, bR, bS, T, aq, A, bT, bU, bV int32
	var bW, bX, bY, U, bZ, b0, b1, B, V, W, b2, b3, b4, b5, b6, b7 int32
	var b8, X, b9, ar, ca, cb, Y, cc, as, cd, ce, at, au, cf, cg, ch int32
	var ci, cj, ck, Z, cl, cm, cn, co, cp, av, cq, cr, aw, C, cs, ct int32
	var cu, cv, cw, cx, aa, cy, cz, cA, D, ab, ac, cB, cC, cD, cE, cF int32
	var cG, cH, ad, cI, ax, cJ, cK, ae, cL, ay, cM, cN, az, aA, cO, cP int32
	var cQ, cR, cS, cT, af, cU, cV, cW, cX, cY, aB, cZ, c0, E, F, G int32
	var c1, c2, c3, c4, c5, c6, H, c7, c8, c9 int32
	I = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	e = l0
	J = l1
	K = I
	ag = I
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	g = I
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	o = J
	f = ag
l:
	aU = m.G1
	ah = 0
	if base.B2i32(aU == ah)|base.B2i32(g == ah) != 0 {
		goto m
	}
	c = K
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	y = o
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	z = y
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	aq = z
t:
	A = aq
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	av = A
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	C = av
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	aB = C
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aH
	J = aK
	K = aJ
	ag = aI
	goto h
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = G
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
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
	g = aR
	goto j
k:
	aT = m.G0
	n = aT - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	o = n + 12
	f = n
	goto l
m:
	L = 0
	aV = m.G1
	if aV == 2 {
		goto G
	}
	q = e
	h = o
	N = L
	O = L
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	i = L
J:
	bb = m.G1
	ai = 0
	if base.B2i32(bb == ai)|base.B2i32(i == ai) != 0 {
		goto K
	}
	d = N
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	P = h
	j = O
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
	r = P
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	k = r
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	Q = j
V:
	bp = m.G1
	if Q != 0 {
		goto W
	}
	ak = 1
X:
	if ak == 0 {
		goto c
	}
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
c:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		E = o
		F = K
		G = 0
		goto a
	}
	c = al
	goto n
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = a0
	h = a3
	N = a1
	O = a2
	goto H
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = v
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	al = 0
	goto d
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto J
K:
	m.StepsLeft = b - 1
	bc = Fn7956(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		s = h
		t = N
		u = O
		v = 0
		goto b
	}
	d = bc
	goto L
M:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	P = bf
	j = base.B2i32(d == 0)
	goto N
O:
	if j != 0 {
		k = P
		goto T
	}
	m.StepsLeft = b - 1
	bh = Fn7953(m, d)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bi = Fn4009(m, d)
	a = m.M
	b = m.StepsLeft
	r = bi
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6162(m, 16819967, q, r)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bk = m.G1
	if bk == aj {
		s = r
		t = d
		u = j
		v = aj
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	bn = Fn7966(m, k)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		s = k
		t = d
		u = j
		v = 2
		goto b
	}
	Q = bn
	goto V
W:
	ak = bp
	goto X
Y:
	m.StepsLeft = b - 1
	Fn6162(m, 16819967, q, k)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		s = k
		t = d
		u = Q
		v = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	al = d
	goto d
o:
	if c == 0 {
		goto ac
	}
	bG = base.B2i32(4294967152 <= uint32(c-4048))
	if 4294967152 <= uint32(c-4048) {
		av = bG
		goto y
	}
	am = e + 20
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bH&1 == 0 {
		goto ad
	}
	x = am
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 3 {
		goto af
	}
	ao = x
ag:
	ap = 8
	bM = *(*int32)(unsafe.Add(a, uint32(ao+ap)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	y = f + ap
	goto p
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = bF
	goto u
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	x = bI
	goto ae
af:
	an = x
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(an+4)))
	R = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bL == 3 {
		an = R
		goto ah
	}
	ao = R
	goto ag
q:
	S = 1
	m.StepsLeft = b - 1
	bP = Fn6527(m, y, c, S)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == S {
		E = y
		F = c
		G = S
		goto a
	}
	z = bP
	goto r
s:
	if z != 0 {
		aB = z
		goto E
	}
	if c&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	bS = Fn7944(m, c)
	a = m.M
	b = m.StepsLeft
	T = bS
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	aq = T
	goto t
ai:
	T = c<<8 | 14
	goto aj
v:
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	B = 16819880
	V = e
	W = A
al:
	b2 = m.G1
	if b2 == 2 {
		goto am
	}
	X = 0
an:
	b9 = m.G1
	ar = 0
	if base.B2i32(b9 == ar)|base.B2i32(X == ar) != 0 {
		goto ao
	}
	Y = B
ap:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
ar:
	ce = m.G1
	if ce == 0 {
		goto as
	}
at:
	co = m.G1
	if co == 1 {
		E = A
		F = c
		G = 2
		goto a
	}
	goto w
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	B = bZ
	V = b0
	W = b1
	goto al
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = au
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto at
am:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	X = b8
	goto an
ao:
	m.StepsLeft = b - 1
	ca = Fn7537(m, B)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		at = B
		au = 0
		goto e
	}
	Y = ca
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4120(m, Y, V, W)
	a = m.M
	b = m.StepsLeft
	as = 1
	cd = m.G1
	if cd == as {
		at = Y
		au = as
		goto e
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if c&1 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cr = Fn7944(m, c)
	a = m.M
	b = m.StepsLeft
	aw = cr
av:
	C = aw
	goto A
au:
	aw = c<<8 | 14
	goto av
B:
	ct = m.G1
	if ct == 2 {
		goto aw
	}
	D = 16881809
	ab = e
	ac = C
ax:
	cB = m.G1
	if cB == 2 {
		goto ay
	}
	ad = 0
az:
	cI = m.G1
	ax = 0
	if base.B2i32(cI == ax)|base.B2i32(ad == ax) != 0 {
		goto aA
	}
	ae = D
aB:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ad == 1) != 0 {
		goto aC
	}
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
aF:
	cX = m.G1
	if cX == 1 {
		E = C
		F = c
		G = 3
		goto a
	}
	goto C
aw:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	D = cy
	ab = cz
	ac = cA
	goto ax
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aA
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(af))) = az
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	goto aF
ay:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ad = cH
	goto az
aA:
	m.StepsLeft = b - 1
	cJ = Fn7537(m, D)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		az = D
		aA = 0
		goto f
	}
	ae = cJ
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4120(m, ae, ab, ac)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cM = m.G1
	if cM == ay {
		az = ae
		aA = ay
		goto f
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.G0 = f + 16
	m.StepsLeft = b
	return c0
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, V, W, X, Y, Z, n, aa, ab, ac, ad, ae, d, c, H, z int32
	var A, af, ag, ah, ai, aj, ak, al, e, am, o, an, f, ao, I, ap int32
	var J, K, aq, ar, B, as, s, at, L, p, N, au, av, aw, O, ax int32
	var P, g, ay, t, az, Q, u, q, aA, v, aB, aC, aD, C, aE, w int32
	var aF, aG, aH, R, D, E, x, aI, aJ, aK, F, aL, G, S, T, U int32
	var aM, aN, aO, h, i, j, k, l, aP, aQ, aR, aS, aT, aU, r, aV int32
	var aW, aX int32
	y = 0
	V = m.G1
	if V == 2 {
		goto b
	}
	d = l0
	c = l1
	H = l2
	z = y
	A = y
c:
	af = m.G1
	if af == 2 {
		goto d
	}
	e = y
e:
	am = m.G1
	if am != 0 {
		goto f
	}
	o = base.B2i32(3 <= uint32(d))
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	f = z
i:
	ao = m.G1
	if d != 0 {
		goto j
	}
	I = 1
k:
	if I != 0 {
		goto l
	}
	s = d
m:
	at = m.G1
	if at != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L
	N = base.B2i32(L&1 == 0)
o:
	au = m.G1
	if N|au == 0 {
		goto p
	}
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	P = p
r:
	g = P
s:
	ay = m.G1
	if ay != 0 {
		goto t
	}
	t = base.B2i32(s != 2)
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	u = t
	q = c
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	v = u
y:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	C = v
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	w = C
C:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	R = f
E:
	D = w
	E = q
	x = R
F:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	F = D
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	G = F
	S = E
	T = g
	U = x
J:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	aO = m.G1
	if aO == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = aa
	c = ae
	H = ab
	z = ac
	A = ad
	goto c
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	m.StepsLeft = b
	return 0
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto e
f:
	o = H
	goto g
h:
	if o != 0 {
		G = d
		S = c
		T = o
		U = z
		goto J
	}
	f = 0
	goto i
j:
	I = ao
	goto k
l:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(e == J) != 0 {
		goto N
	}
	B = d
O:
	as = m.G1
	if as == 0 {
		goto P
	}
	s = B
	goto m
N:
	K = 0
	m.StepsLeft = b - 1
	aq = Fn6533(m, -1, K)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		h = d
		i = c
		j = o
		k = f
		l = K
		goto a
	}
	B = aq
	goto O
P:
	m.StepsLeft = b
	return B
n:
	p = o
	N = A
	goto o
p:
	g = p >> 1
	goto s
q:
	m.StepsLeft = b - 1
	aw = Fn5900(m, p)
	a = m.M
	b = m.StepsLeft
	O = 1
	ax = m.G1
	if ax == O {
		h = s
		i = c
		j = p
		k = f
		l = O
		goto a
	}
	P = aw
	goto r
t:
	t = s
	goto u
v:
	if t != 0 {
		D = t
		E = c
		x = f
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = Q
	q = base.B2i32(Q&1 == 0)
	goto w
x:
	if q != 0 {
		w = u
		goto C
	}
	v = u >> 1
	goto y
z:
	m.StepsLeft = b - 1
	aC = Fn6533(m, g, v)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		h = v
		i = q
		j = g
		k = f
		l = 2
		goto a
	}
	C = aC
	goto A
B:
	m.StepsLeft = b
	return C
D:
	m.StepsLeft = b - 1
	aG = Fn5900(m, w)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		h = w
		i = q
		j = g
		k = f
		l = 3
		goto a
	}
	R = aG
	goto E
G:
	m.StepsLeft = b - 1
	aJ = Fn6533(m, g, x)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		h = D
		i = E
		j = g
		k = x
		l = 4
		goto a
	}
	F = aJ
	goto H
I:
	m.StepsLeft = b
	return F
K:
	m.StepsLeft = b - 1
	Fn8600(m, G, 0, 2)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = G
		i = S
		j = T
		k = U
		l = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6657(m *base.Module, l0 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a1
	dc = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	c = d
	s = d + 24
	H = d + 20
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn6659(m, e, 3716, s, H)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[84]))
	i = a9
	goto t
u:
	t = 0
	bb = m.G1
	if bb == 2 {
		goto K
	}
	K = 16993290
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
	bu = Fn7557(m, 120)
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
	Fn7444(m, g, R, K, u)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b4
	w = l + 8
	x = l
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn7605(m, w)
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
	ca = Fn6086(m, W, y, T)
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
	cq = Fn6660(m, A)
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
	cK = *(*int32)(unsafe.Add(a, _consts[85]))
	F = cK
	goto at
au:
	m.StepsLeft = b - 1
	cM = Fn8499(m, C, F, D)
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
	Fn4121(m, C)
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
func Fn6736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, L, N, O, f, P, Q, R, S, T, j, k, w, o int32
	var p, U, V, W, X, Y, Z, aa, l, ab, ac, d, ad, x, ae, af int32
	var e, ag, y, ah, ai, aj, z, A, B, C, D, ak, al, am, g, an int32
	var E, ao, q, n, ap, aq, F, ar, c, as, G, at, H, r, I, au int32
	var av, aw, s, t, u, v, ax, ay, az, aA, aB, aC, h, aD, aE, aF int32
	var aG int64
	i = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	j = l0
	k = l1
	w = i
	o = i
	p = i
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	l = i
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	d = w
h:
	ad = m.G1
	x = 0
	if base.B2i32(ad == x)|base.B2i32(l == x) != 0 {
		goto i
	}
	e = o
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	g = p
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	q = d
	n = e
n:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	c = q
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	I = n
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
b:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = P
	k = T
	w = Q
	o = R
	p = S
	goto d
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = v
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
	m.StepsLeft = b
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(j+20)))
	d = ac
	goto h
i:
	m.StepsLeft = b - 1
	ae = Fn4591(m, 16)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		s = d
		t = o
		u = p
		v = 0
		goto a
	}
	e = ae
	goto j
k:
	aG = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aG
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != 0 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if z == 10 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D != 0 {
		goto y
	}
z:
	g = base.B2i32(z == 10)
	goto l
u:
	ah = *(*int32)(unsafe.Add(a, uint32(y+28)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai+320))) = uint8(aj)
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + 108
	A = d + 112
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	C = e + 8
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto x
y:
	ak = *(*int32)(unsafe.Add(a, uint32(D+28)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(al+320))) = uint8(am)
	goto z
m:
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4614(m, e)
	a = m.M
	b = m.StepsLeft
	E = d + 124
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	q = E
	n = ao
	goto n
o:
	m.StepsLeft = b - 1
	aq = Fn4591(m, 24)
	a = m.M
	b = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		s = q
		t = n
		u = g
		v = F
		goto a
	}
	c = aq
	goto p
q:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	at = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(at)
	if n != 0 {
		goto A
	}
	H = 987406
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	r = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	I = r
	goto r
A:
	H = 983310
	goto B
s:
	m.StepsLeft = b - 1
	Fn6632(m, k, c, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		s = c
		t = I
		u = g
		v = 2
		goto a
	}
	goto b
t:
	m.StepsLeft = b
	return g
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, c, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, e, g, o, p, q, f, r, A, B, C, am, an, ao, ap, aq int32
	var ar, as, s, at, D, t, k, l, au, E, F, u, av, G, aw, ax int32
	var H, h, ay, v, w, az, n, aA, aB, aC, I, aD, J, K, aE, L int32
	var x, N, aF, O, i, P, Q, y, R, z, S, T, U, V, W, aG int32
	var aH, aI, aJ, aK, aL, d, aM, aN, aO int32
	j = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	e = l0
	g = l1
	o = l2
	p = l3
	q = l4
	f = l5
	r = l6
	A = j
	B = j
	C = j
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = j
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	t = A
	k = B
	l = C
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	u = t
k:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(s == G) != 0 {
		goto l
	}
	H = u
m:
	h = H
a:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	v = e
	w = l
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	n = v
q:
	aA = m.G1
	if aA|n != 0 {
		goto r
	}
	K = g >> 1
s:
	aE = m.G1
	if aE != 0 {
		goto t
	}
	L = o
u:
	x = K
	N = L
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 40
	ab = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ac
	g = al
	o = ad
	p = ae
	q = af
	f = ag
	r = ah
	A = ai
	B = aj
	C = ak
	goto e
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = W
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 40
	m.StepsLeft = b
	return 0
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = as
	goto g
h:
	D = 0
	t = D
	k = D
	l = base.B2i32(e == 2)
	goto i
j:
	if l != 0 {
		h = t
		goto a
	}
	E = 0
	F = base.B2i32(e&1 == E)
	if F != E {
		u = F
		goto k
	}
	h = e >> 1
	goto a
l:
	m.StepsLeft = b - 1
	aw = Fn5900(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		T = e
		U = u
		V = l
		W = 0
		goto b
	}
	H = aw
	goto m
n:
	v = -1
	w = base.B2i32(g == 2)
	goto o
p:
	if w != 0 {
		x = v
		N = k
		goto v
	}
	n = base.B2i32(g&1 == 0)
	goto q
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
	J = n
y:
	K = J
	goto s
x:
	m.StepsLeft = b - 1
	aC = Fn5900(m, g)
	a = m.M
	b = m.StepsLeft
	I = 1
	aD = m.G1
	if aD == I {
		T = n
		U = h
		V = w
		W = I
		goto b
	}
	J = aC
	goto y
t:
	L = k
	goto u
w:
	if 0 <= h {
		i = h
		goto c
	}
	O = f + h
	if 0 <= O {
		i = O
		goto c
	}
	m.StepsLeft = b
	return 2
c:
	P = f&(x>>31) + x
	Q = 0
	y = P + base.B2i32(N == Q)&base.B2i32(P != 2147483647)
	if r&-3 == Q {
		goto z
	}
	z = y
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	if i < z {
		goto B
	}
	S = 0
C:
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	m.StepsLeft = b
	return 6
z:
	if f < i {
		goto D
	}
	if y < f {
		goto E
	}
	R = f
F:
	z = R
	goto A
D:
	m.StepsLeft = b
	return 2
E:
	R = y
	goto F
B:
	S = z - i
	goto C
}
func Fn6947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, c, j int32
	var Q, R, S, T, U, aP, aQ, aR, aS, aT, aU, aV, V, aW, aX, W int32
	var B, p, aY, X, aZ, k, a0, a1, a2, a3, l, a4, C, a5, Y, D int32
	var E, Z, a6, n, a7, a8, q, a9, ba, aa, ab, o, bb, ac, ad, ae int32
	var r, F, G, s, H, bc, af, I, bd, be, bf, bg, bh, h, bi, bj int32
	var bk, bl, bm, bn, J, t, u, v, ag, ah, bo, bp, bq, br, bs, bt int32
	var bu, K, bv, bw, L, ai, bx, by, bz, w, x, N, bA, aj, ak, bB int32
	var bC, d, bD, bE, al, y, z, O, bF, am, an, ao, bG, ap, aq, ar int32
	var as, bH, at, bI, bJ, au, av, aw, ax, bK, bL, bM, bN, bO, bP, i int32
	var bQ, bR, bS, ay, bT, A, bU, az, aA, P, bV, bW, bX, bY, bZ, b0 int32
	var b1, f, b2, b3, b4 int32
	var aB, aC int64
	g = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	j = l1
	Q = g
	R = g
	S = g
	T = g
	U = g
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	V = g
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	B = Q
	p = T
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	r = c
	F = B
	G = R
	s = S
	H = U
o:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(V == af) != 0 {
		goto p
	}
	A = r
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
s:
	P = A
e:
	bV = m.G1
	if bV == 0 {
		goto t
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
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = aI
	j = aJ
	Q = aK
	R = aO
	S = aL
	T = aM
	U = aN
	goto i
u:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 28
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
	V = aV
	goto k
l:
	aX = m.G0
	W = aX - 16
	m.G0 = W
	B = base.B2i32(c == 2)
	p = W
	goto m
n:
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&4127 != 13 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aZ < j<<1 {
		goto a
	}
	if X&8192 != 0 {
		goto v
	}
w:
	l = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if l == 0 {
		P = c
		goto e
	}
	a4 = m.G0
	C = a4 - 16
	m.G0 = C
	if l == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a5 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9848(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = C + 16
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	P = c
	goto e
a:
	ba = *(*int32)(unsafe.Add(a, _consts[86]))
	aa = j<<3 + 36
	ab = 52
	if uint32(ab) < uint32(aa) {
		goto y
	}
	o = ab
z:
	bb = base.B2i32(uint32(o) < 513)
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	if uint32(o) < 513 {
		goto A
	}
	ad = 52
B:
	if uint32(o) < 513 {
		goto C
	}
	ae = 8205
D:
	r = ba
	F = bb
	G = ae
	s = ad
	H = ac
	goto o
v:
	k = c + 36
	if k != 0 {
		goto E
	}
F:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c+44))) = aC
	*(*int64)(unsafe.Add(a, uint32(k))) = aC
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 & -8193
	goto w
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < a0 {
		goto G
	}
H:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(k))) = aB
	goto F
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	m.StepsLeft = b - 1
	Fn9848(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn9848(m, a2)
	a = m.M
	b = m.StepsLeft
	goto H
x:
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	if Y == 0 {
		goto I
	}
	n = Y
J:
	if n == 0 {
		q = n
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[64]))
	if a7 != 0 {
		q = n
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn4537(m, a8, l)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	a9 = Fn4447(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, a9, l)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	E = 0
	if D == E {
		q = E
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if Z == 0 {
		q = E
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	n = a6
	goto J
y:
	o = aa
	goto z
A:
	ad = o
	goto B
C:
	ae = 13
	goto D
p:
	I = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	J = H
	t = r
	u = G
	v = s
	ag = I
	ah = I
L:
	bo = m.G1
	if bo == 2 {
		goto M
	}
	K = I
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	w = J
	x = ag
	N = ah
P:
	bA = m.G1
	aj = 0
	if base.B2i32(bA == aj)|base.B2i32(K == aj) != 0 {
		goto Q
	}
	d = w
R:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto S
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if d&3 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&31 != 26 {
		goto d
	}
	if y&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y & -131078
	an = y
	ao = al
T:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	ap = an
	aq = ao
	ar = base.B2i32(bG&64 == 0)
U:
	if ar != 0 {
		goto V
	}
	as = 1
W:
	if as != 0 {
		goto X
	}
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		goto u
	}
	A = ay
	goto q
K:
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
	J = bi
	t = bn
	u = bj
	v = bk
	ag = bl
	ah = bm
	goto L
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ax
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	ay = 0
	goto f
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	K = bu
	goto N
O:
	bw = m.G0
	L = bw - 16
	m.G0 = L
	ai = 12
	bx = *(*int32)(unsafe.Add(a, uint32(J+28)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+ai)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+328)))
	w = bz
	x = L
	N = L + ai
	goto P
Q:
	ak = 1
	m.StepsLeft = b - 1
	bB = Fn4459(m, w, t, u, ak, v, N)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ak {
		au = w
		av = u
		aw = v
		ax = 0
		goto g
	}
	d = bB
	goto R
S:
	ap = u
	aq = v
	ar = t
	goto U
d:
	z = int32(uint32(al-12) >> 2)
	O = 127
	bF = base.B2i32(uint32(z) < uint32(O))
	if uint32(z) < uint32(O) {
		goto aa
	}
	am = O
ab:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = am<<19 | 1610612736
	an = bF
	ao = z
	goto T
aa:
	am = z
	goto ab
V:
	as = bD
	goto W
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn4460(m, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	bI = m.G1
	if bI == at {
		au = d
		av = ap
		aw = aq
		ax = at
		goto g
	}
	goto ad
Z:
	m.G0 = x + 16
	ay = d
	goto f
r:
	az = s - 12
	if az != 0 {
		goto ae
	}
af:
	if F != 0 {
		goto ag
	}
	aA = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(A+32))) = aA
	goto s
ae:
	base.MemoryFill(m, A+12, int32(0), az)
	goto af
ag:
	aA = j << 1
	goto ah
t:
	m.G0 = p + 16
	m.StepsLeft = b
	return P
}
func Fn7023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, an, ao, ap, aq, ar, k, as, at, au, av, c, l, D, V, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, aE, W, h, aF, X, aG, aH, d int32
	var aI, aJ, f, aK, aL, aM, E, aN, F, n, aO, G, aP, o, aQ, p int32
	var Y, H, Z, aa, q, I, J, aR, K, aS, aT, aU, aV, aW, L, aX int32
	var aY, aZ, i, ab, ac, a0, a1, a2, a3, a4, a5, a6, ad, a7, ae, a8 int32
	var r, s, a9, af, N, ba, bb, e, bc, O, ag, bd, ah, ai, be, bf int32
	var bg, bh, bi, bj, P, bk, bl, bm, aj, ak, bn, al, t, u, j, bo int32
	var am, Q, R, bp, bq, v, br, bs, bt, S, w, T, bu, bv, U, bw int32
	var bx, by, x, y, z, A, bz, bA, bB, bC, bD, bE, B, bF, bG, bH int32
	C = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	l = l1
	D = C
	V = C
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	g = C
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	h = V
j:
	aF = m.G1
	X = 0
	if base.B2i32(aF == X)|base.B2i32(g == X) != 0 {
		goto k
	}
	d = l
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	f = D
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	E = f
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	q = c
	I = d
	J = E
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	al = J
t:
	t = q
	u = I
	j = al
b:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	am = t
	Q = u
	R = j
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	v = am
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	S = v
	w = Q
	T = R
c:
	bu = m.G1
	if bu == 0 {
		goto B
	}
	U = S
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	by = m.G1
	if by == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = as
	l = av
	D = at
	V = au
	goto f
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = A
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto h
i:
	aE = m.G0
	W = aE - 16
	m.G0 = W
	h = W
	goto j
k:
	m.StepsLeft = b - 1
	aG = Fn6943(m, c, l)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		x = c
		y = l
		z = D
		A = 0
		goto a
	}
	d = aG
	goto l
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f = base.B2i32(aJ == 0)
	goto n
o:
	if f != 0 {
		am = c
		Q = d
		R = f
		goto v
	}
	if d < 0 {
		S = c
		w = d
		T = f
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aL <= d {
		S = c
		w = d
		T = f
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aM & 32
	goto p
q:
	if E == 0 {
		goto G
	}
	G = 2
	aP = *(*int32)(unsafe.Add(a, uint32(c+44)))
	o = *(*int32)(unsafe.Add(a, uint32(aP+d<<(uint(G)%32))))
	aQ = base.B2i32(o < 0)
	if o < 0 {
		t = o
		u = aQ
		j = G
		goto b
	}
	p = o
	Y = G
H:
	H = base.B2i32(1073741823 < uint32(p))
	if H == 0 {
		goto I
	}
	q = p
	I = H
	J = Y
	goto r
G:
	F = 2
	n = *(*int32)(unsafe.Add(a, uint32(d<<(uint(F)%32)+c+36)))
	aO = base.B2i32(0 <= n)
	if 0 <= n {
		p = n
		Y = F
		goto H
	}
	t = n
	u = aO
	j = F
	goto b
I:
	Z = 1
	aa = p << (uint(Z) % 32)
	t = aa
	u = H
	j = aa | Z
	goto b
s:
	K = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	i = q
	ab = K
	ac = K
K:
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	ad = K
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	r = ab
	s = ac
O:
	a9 = m.G1
	af = 0
	if base.B2i32(a9 == af)|base.B2i32(ad == af) != 0 {
		goto P
	}
	e = r
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bn = m.G1
	if bn == ak {
		x = q
		y = I
		z = J
		A = ak
		goto a
	}
	al = aj
	goto t
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	i = aX
	ab = aY
	ac = aZ
	goto K
S:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = s
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	aj = 0
	goto d
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ad = a6
	goto M
N:
	ae = i >> 31
	a8 = *(*int32)(unsafe.Add(a, _consts[40]))
	r = a8
	s = ae ^ i - ae
	goto O
P:
	N = 1
	m.StepsLeft = b - 1
	ba = Fn3251(m, r, N, N)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == N {
		goto S
	}
	e = ba
	goto Q
R:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = s
	ah = O
	ai = 1
U:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ai
	if i < 0 {
		goto V
	}
W:
	aj = e
	goto d
T:
	ag = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	ah = ag
	ai = s
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah & -8193
	goto W
u:
	m.G0 = h + 16
	m.StepsLeft = b
	return j
w:
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	v = bq
	goto x
y:
	m.StepsLeft = b - 1
	Fn3992(m, v, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		x = v
		y = Q
		z = R
		A = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	bv = *(*int32)(unsafe.Add(a, _consts[75]))
	U = bv
	goto C
D:
	m.StepsLeft = b - 1
	Fn3992(m, U, 16809889, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		x = U
		y = w
		z = T
		A = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, N, O, P, Q, R, g, S, T, U, V, W, k, h, l, q int32
	var v, X, Y, Z, aa, ab, ac, ad, w, ae, x, c, r, af, y, ag int32
	var z, s, f, n, o, A, ah, ai, B, C, d, p, D, aj, E, t int32
	var e, ak, F, u, al, G, am, an, H, ao, ap, I, J, aq, ar, K int32
	var L, as, at, au, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	k = l0
	h = l2
	l = l3
	q = l5
	v = j
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	w = j
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	c = v
	r = j
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	f = l1
	n = h
	o = r
	A = j
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	d = l
	p = l4
	D = o
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	t = k
	e = n
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	u = t
q:
	al = m.G1
	G = 0
	if base.B2i32(al == G)|base.B2i32(w == G) != 0 {
		goto r
	}
	H = u
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	I = d
u:
	J = I
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	K = e
x:
	L = K
y:
	as = m.G1
	if as == 0 {
		goto z
	}
a:
	at = m.G1
	if at == 0 {
		goto A
	}
b:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = S
	h = T
	l = U
	q = V
	v = W
	goto e
C:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = b
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = ad
	goto g
h:
	m.StepsLeft = b - 1
	x = Fn9847(m, 24)
	a = m.M
	b = m.StepsLeft
	c = x
	r = base.B2i32(x == 0)
	goto i
j:
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	y = l1 - k
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ag
	z = h << 2
	m.StepsLeft = b - 1
	s = Fn9847(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = s
	f = y
	n = s
	o = z
	A = base.B2i32(s == 0)
	goto k
l:
	if A != 0 {
		goto a
	}
	if o != 0 {
		goto D
	}
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l4+60)))
	B = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	m.StepsLeft = b - 1
	C = Fn9847(m, B+f)
	a = m.M
	b = m.StepsLeft
	d = C
	p = B
	D = base.B2i32(C == 0)
	goto m
D:
	base.MemoryCopy(m, n, l, o)
	goto E
n:
	if D != 0 {
		L = n
		goto y
	}
	if f != 0 {
		goto F
	}
G:
	if p <= 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	base.MemoryFill(m, f+d, int32(0), p)
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	E = Fn9847(m, 8)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(E == 0)
	e = E
	goto o
F:
	base.MemoryCopy(m, d, k, f)
	goto G
p:
	if t != 0 {
		J = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	F = e + 4
	*(*int32)(unsafe.Add(a, uint32(F))) = f + d
	u = F
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn7466(m, q, e, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto C
	}
	H = am
	goto s
t:
	if H != 0 {
		m.StepsLeft = b - 1
		Fn9848(m, e)
		a = m.M
		b = m.StepsLeft
		ap = *(*int32)(unsafe.Add(a, uint32(c)))
		I = ap
		goto u
	}
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn9848(m, J)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = ar
	goto x
z:
	m.StepsLeft = b - 1
	Fn9848(m, L)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	m.StepsLeft = b - 1
	Fn9848(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	m.StepsLeft = b
	return -1
}
func Fn7220(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, p, S, T int32
	var U, V, W, aI, aJ, aK, aL, aM, aN, aO, q, aP, X, Y, y, z int32
	var aQ, A, aR, Z, aS, aa, ab, ac, B, d, j, C, D, k, aT, ad int32
	var r, s, aU, ae, t, l, aV, aW, af, aX, ag, E, F, g, aY, ah int32
	var G, aZ, a0, a1, a2, a3, u, a4, a5, a6, a7, v, H, ai, aj, a8 int32
	var a9, ba, bb, bc, bd, be, ak, bf, bg, bh, I, J, bi, al, bj, bk int32
	var am, bl, bm, bn, bo, bp, bq, br, w, bs, bt, bu, an, bv, c, bw int32
	var ao, bx, by, K, n, x, bz, bA, L, bB, N, bC, bD, ap, bE, aq int32
	var h, o, bF, bG, bH, bI, ar, as, at, au, av, bJ, aw, bK, O, P int32
	var Q, R, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	_ = bG
	e = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	p = l0
	S = e
	T = e
	U = e
	V = e
	W = e
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	q = e
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	y = S
	z = U
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	aa = y
	ab = T
	ac = z
	B = W
n:
	d = p
	j = aa
	C = ab
	D = ac
	k = V
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto o
	}
	r = C
	s = D
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	E = j
	F = r
	g = s
r:
	aY = m.G1
	ah = 0
	if base.B2i32(aY == ah)|base.B2i32(q == ah) != 0 {
		goto s
	}
	c = F
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	n = E
	x = k
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	N = x
x:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	aq = c
z:
	h = aq
	o = N
d:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	at = h
	au = g
	av = o
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
a:
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = aC
	S = aD
	T = aH
	U = aE
	V = aF
	W = aG
	goto h
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = R
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	q = aO
	goto j
k:
	X = *(*int32)(unsafe.Add(a, _consts[87]))
	if X != 0 {
		goto F
	}
	Y = 18708096
G:
	y = base.B2i32(p == 0)
	z = Y
	goto l
F:
	Y = X
	goto G
m:
	if y != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aR = base.B2i32(A == 0)
	if A == 0 {
		goto a
	}
	Z = z + 12
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = A
	ab = aR
	ac = Z
	B = aS
	goto n
o:
	ad = j & 255
	r = base.B2i32(ad == 58)
	s = ad
	goto p
q:
	if r != 0 {
		at = r
		au = s
		av = k
		goto D
	}
	if s == 0 {
		goto a
	}
	ae = j
	t = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = ae & 255
	aV = base.B2i32(l == 0)
	if l == 0 {
		ag = l
		goto e
	}
	aW = base.B2i32(l == 58)
	if l == 58 {
		ag = aW
		goto e
	}
	af = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+t+af))))
	ae = aX
	t = t + af
	goto H
I:
	E = ag
	F = aV
	g = t
	goto r
e:
	goto I
s:
	G = 0
	aZ = m.G1
	if aZ == 2 {
		goto J
	}
	v = d
	H = g
	ai = G
	aj = G
K:
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	ak = G
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	I = ai
	J = aj
O:
	bi = m.G1
	al = 0
	if base.B2i32(bi == al)|base.B2i32(ak == al) != 0 {
		goto P
	}
	am = v
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		O = E
		P = F
		Q = k
		R = 0
		goto b
	}
	c = an
	goto t
J:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = a4
	H = a5
	ai = a7
	aj = a6
	goto K
S:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	an = 0
	goto f
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ak = be
	goto M
N:
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	I = bh
	J = bg
	goto O
P:
	m.StepsLeft = b - 1
	bj = Fn7526(m, I, v, H, J)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto S
	}
	am = bj
	goto Q
R:
	an = am
	goto f
u:
	ao = c + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bx&32 != 0 {
		goto T
	}
	K = ao
U:
	n = K
	x = base.B2i32(K == 0)
	goto v
T:
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	K = by
	goto U
w:
	if x != 0 {
		h = c
		o = x
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = base.B2i32(bA != 46)
	if L == 0 {
		goto V
	}
W:
	N = L
	goto x
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if bB == 47 {
		h = c
		o = L
		goto d
	}
	goto W
y:
	m.StepsLeft = b - 1
	bD = Fn4303(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bE = m.G1
	if bE == ap {
		O = n
		P = c
		Q = N
		R = ap
		goto b
	}
	aq = bD
	goto z
A:
	m.StepsLeft = b - 1
	bG = Fn3076(m, B, h)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		O = n
		P = h
		Q = o
		R = 2
		goto b
	}
	goto B
C:
	ar = d + g
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 0 {
		d = ar
		j = as
		C = h
		D = g
		k = o
		goto c
	}
	goto a
E:
	aw = d + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	d = aw
	j = bK
	C = at
	D = au
	k = av
	goto c
}
func Fn7253(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bj, bk, bl, bm, bn, r, bo, bp, bq, br, d, aF, h, i, bs int32
	var bt, bu, bv, bw, bx, by, g, bz, bA, j, bB, aG, ag, bC, aH, I int32
	var bD, bE, bF, bG, bH, J, bI, bJ, bK, aI, aJ, aK, bL, bM, bN, bO int32
	var bP, bQ, bR, ah, bS, bT, ai, aL, bU, K, L, aj, bV, aM, bW, bX int32
	var e, bY, ak, bZ, b0, b1, aN, b2, b3, aO, aP, aQ, b4, b5, b6, b7 int32
	var b8, b9, N, ca, cb, cc, aR, cd, al, ce, aS, cf, cg, ch, ci, O int32
	var s, t, cj, ck, aT, cl, am, cm, an, ao, ap, cn, co, cp, aU, aV int32
	var aq, cq, cr, cs, P, Q, ct, R, cu, cv, cw, cx, cy, u, cz, cA int32
	var cB, cC, cD, S, T, v, aW, aX, cE, cF, cG, cH, cI, cJ, cK, ar int32
	var cL, cM, as, aY, at, au, cN, aZ, a0, cO, cP, w, cQ, av, cR, cS int32
	var a1, cT, cU, cV, a2, a3, a4, a5, cW, cX, cY, cZ, c0, c1, x, c2 int32
	var c3, c4, a6, c5, a7, y, U, V, c6, W, c7, c8, c9, da, db, z int32
	var dc, dd, de, df, dg, k, a8, f, a9, ba, dh, di, dj, dk, dl, dm int32
	var dn, A, do, dp, aw, dq, bb, X, Y, ax, dr, bc, ds, dt, c, du int32
	var B, dv, dw, bd, dx, dy, Z, dz, ay, az, dA, dB, aA, dC, aB, dD int32
	var dE, dF, dG, dH, aa, ab, ac, ad, dI, dJ, dK, dL, dM, dN, C, dO int32
	var dP, dQ, be, dR, D, dS, dT, dU, bf, bg, dV, dW, dX, bh, bi, dY int32
	var l, n, o, p, dZ, d0, d1, d2, d3, d4, E, d5, d6, d7 int32
	var d8, F, d9, G, ea, aC, ae, aD, aE, af, q float64
	H = 0
	bj = m.G1
	if bj == 2 {
		goto n
	}
	d = l0
	aF = H
	h = H
	i = H
	F = float64(0)
o:
	bs = m.G1
	if bs == 2 {
		goto p
	}
	g = H
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	j = aF
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	ag = j
	G = F
u:
	bC = m.G1
	aH = 0
	if base.B2i32(bC == aH)|base.B2i32(g == aH) != 0 {
		goto v
	}
	al = ag
w:
	ce = m.G1
	if ce == 0 {
		y = al
		U = h
		V = i
		af = G
		goto f
	}
	aS = al
	ae = G
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	O = aS
	s = h
	t = i
z:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	am = O
B:
	cm = m.G1
	if cm == 0 {
		y = am
		U = s
		V = t
		af = ae
		goto f
	}
	an = am
	ao = s
	ap = t
	aD = ae
C:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	aU = an
	aV = ao
	aq = ap
	aE = aD
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	P = aU
	Q = aV
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	a7 = P
K:
	y = a7
	U = Q
	V = aq
	af = aE
f:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	D = y
M:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto N
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bf = base.B2i32(dU == 0)
O:
	if bf != 0 {
		goto P
	}
	bg = 1
Q:
	if bg != 0 {
		goto R
	}
	bi = D
S:
	dY = m.G1
	if dY == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d8 = *(*float64)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	br = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bo
	aF = br
	h = bp
	i = bq
	F = d8
	goto o
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = p
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	m.StepsLeft = b
	return 0
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = by
	goto q
r:
	bA = *(*int32)(unsafe.Add(a, uint32(d+40)))
	j = bA
	goto s
t:
	switch j {
	case 0:
		aU = j
		aV = h
		aq = i
		aE = F
		goto G
	case 1:
	case 2:
		aS = j
		ae = F
		goto x
	default:
		an = j
		ao = h
		ap = i
		aD = F
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	d9 = Fn8412(m, aG, 0)
	a = m.M
	b = m.StepsLeft
	ag = aG
	G = d9
	goto u
v:
	I = 0
	bD = m.G1
	if bD == 2 {
		goto U
	}
	aC = G
	aI = I
	aJ = I
	aK = I
V:
	bL = m.G1
	if bL == 2 {
		goto W
	}
	ah = I
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	K = aI
	L = aJ
	aj = aK
Z:
	bV = m.G1
	aM = 0
	if base.B2i32(bV == aM)|base.B2i32(ah == aM) != 0 {
		goto aa
	}
	e = K
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	ak = L
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
af:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(ah == 1) != 0 {
		goto ag
	}
b:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		l = ag
		n = h
		o = i
		q = G
		p = 0
		goto a
	}
	al = aR
	goto w
U:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bH)))
	ea = *(*float64)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aC = ea
	aI = bK
	aJ = bI
	aK = bJ
	goto V
h:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aQ
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*float64)(unsafe.Add(a, uint32(N))) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aj
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	aR = 0
	goto g
W:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ah = bR
	goto X
Y:
	bT = m.G0
	ai = bT - 16
	m.G0 = ai
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aL
	bU = *(*int32)(unsafe.Add(a, _consts[77]))
	K = aL
	L = bU
	aj = ai
	goto Z
aa:
	m.StepsLeft = b - 1
	bW = Fn4461(m, K, L, 4, 20)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aO = K
		aP = L
		aQ = 0
		goto h
	}
	e = bW
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = aC
	ak = base.B2i32(e == 0)
	goto ad
ae:
	if ak != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if b0&8 != 0 {
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn8430(m, e)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b2 = m.G1
	if b2 == aN {
		aO = e
		aP = ak
		aQ = aN
		goto h
	}
	goto b
ah:
	m.G0 = aj + 16
	aR = e
	goto g
y:
	cg = *(*int32)(unsafe.Add(a, uint32(d+32)))
	ch = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ci = *(*int32)(unsafe.Add(a, uint32(d+24)))
	O = ci
	s = cg
	t = ch
	goto z
A:
	m.StepsLeft = b - 1
	ck = Fn7252(m, O, s, t)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cl = m.G1
	if cl == aT {
		l = O
		n = s
		o = t
		q = ae
		p = aT
		goto a
	}
	am = ck
	goto B
D:
	m.StepsLeft = b - 1
	Fn4012(m, 16882542, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = an
		n = ao
		o = ap
		q = aD
		p = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cr = *(*int32)(unsafe.Add(a, uint32(d+32)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+24)))
	P = cs
	Q = cr
	goto I
J:
	R = 0
	cu = m.G1
	if cu == 2 {
		goto ai
	}
	S = P
	T = Q
	v = R
	aW = R
	aX = R
aj:
	cE = m.G1
	if cE == 2 {
		goto ak
	}
	ar = R
al:
	cL = m.G1
	if cL == 0 {
		goto am
	}
	at = aW
	au = aX
an:
	cN = m.G1
	aZ = 0
	if base.B2i32(cN == aZ)|base.B2i32(ar == aZ) != 0 {
		goto ao
	}
	w = T
ap:
	cQ = m.G1
	if cQ != 0 {
		goto aq
	}
	av = base.B2i32(v == 0)
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
at:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(ar == 1) != 0 {
		goto au
	}
av:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
i:
	cV = m.G1
	if cV == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c5 = m.G1
	if c5 == 1 {
		l = P
		n = Q
		o = aq
		q = aE
		p = 3
		goto a
	}
	a7 = a6
	goto K
ai:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = cz
	T = cD
	v = cA
	aW = cB
	aX = cC
	goto aj
k:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a5
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = au
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	a6 = 0
	goto j
ak:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ar = cK
	goto al
am:
	cM = m.G0
	as = cM - 16
	m.G0 = as
	if v != 0 {
		goto ay
	}
	aY = as + 12
az:
	at = as
	au = aY
	goto an
ay:
	aY = 0
	goto az
ao:
	a0 = 0
	m.StepsLeft = b - 1
	cO = Fn3280(m, S, -1, au, a0, T, 7)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		a3 = T
		a4 = v
		a5 = a0
		goto k
	}
	w = cO
	goto ap
aq:
	av = v
	goto ar
as:
	if av != 0 {
		goto i
	}
	if w != 2 {
		goto i
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4040(m, S)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cT = m.G1
	if cT == a1 {
		a3 = w
		a4 = av
		a5 = a1
		goto k
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.G0 = at + 16
	if w == 2 {
		goto aA
	}
	a2 = w
aB:
	a6 = a2
	goto j
aA:
	a2 = 1
	goto aB
L:
	W = 0
	c7 = m.G1
	if c7 == 2 {
		goto aC
	}
	k = y
	a8 = W
	f = 1
	a9 = W
	ba = W
aD:
	dh = m.G1
	if dh == 2 {
		goto aE
	}
	A = W
aF:
	do = m.G1
	if do == 0 {
		goto aG
	}
	X = a8
	Y = a9
	ax = ba
aH:
	dr = m.G1
	bc = 0
	if base.B2i32(dr == bc)|base.B2i32(A == bc) != 0 {
		goto aI
	}
	c = X
aJ:
	du = m.G1
	if du == 0 {
		goto aK
	}
	B = Y
aL:
	dv = m.G1
	if dv == 0 {
		goto aM
	}
aN:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(A == 1) != 0 {
		goto aO
	}
e:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
	Z = f
aQ:
	dz = m.G1
	if dz == 0 {
		goto aR
	}
	az = Z
aS:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(A == 2) != 0 {
		goto aT
	}
aU:
	aA = az
l:
	dC = m.G1
	if dC != 0 {
		goto aV
	}
	aB = base.B2i32(c == 0)
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
aY:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(A == 3) != 0 {
		goto aZ
	}
c:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dR = m.G1
	if dR == 1 {
		l = y
		n = U
		o = V
		q = af
		p = 4
		goto a
	}
	D = be
	goto M
aC:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 20
	db = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(z)+12))
	df = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = dg
	a8 = dd
	f = dc
	a9 = de
	ba = df
	goto aD
d:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ad
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ax
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 20
	be = 0
	goto m
aE:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	A = dn
	goto aF
aG:
	dp = m.G0
	aw = dp - 16
	m.G0 = aw
	dq = *(*int32)(unsafe.Add(a, _consts[88]))
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bb
	X = dq
	Y = bb
	ax = aw
	goto aH
aI:
	m.StepsLeft = b - 1
	ds = Fn4461(m, Y, X, 14, 20)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aa = X
		ab = f
		ac = Y
		ad = 0
		goto d
	}
	c = ds
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	B = base.B2i32(f == 0)
	goto aL
aM:
	if B != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4466(m, c, f)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dx = m.G1
	if dx == bd {
		aa = c
		ab = f
		ac = B
		ad = bd
		goto d
	}
	goto e
aP:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	Z = base.B2i32(k == 0)
	goto aQ
aR:
	if Z != 0 {
		aA = Z
		goto l
	}
	ay = k & 3
	if ay != 0 {
		aA = ay
		goto l
	}
	az = ay
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4466(m, c, k)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aa = c
		ab = az
		ac = B
		ad = 2
		goto d
	}
	goto aU
aV:
	aB = aA
	goto aW
aX:
	if aB != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dE&8 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aa = c
		ab = aB
		ac = B
		ad = 3
		goto d
	}
	goto c
a0:
	m.G0 = ax + 16
	be = c
	goto m
N:
	bf = d
	goto O
P:
	bg = dS
	goto Q
R:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 5) != 0 {
		goto a1
	}
	bh = D
a2:
	bi = bh
	goto S
a1:
	m.StepsLeft = b - 1
	dW = Fn7249(m, D)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		l = D
		n = U
		o = V
		q = af
		p = 5
		goto a
	}
	bh = dW
	goto a2
T:
	m.StepsLeft = b
	return bi
}
func Fn7265(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, s, K, L, d, t, N, O, P, Q, R int32
	var S, T, o, U, V, g, W, u, X, Y, Z, aa, ab, v, ac, ad int32
	var w, c, ae, af, ag, ah, ai, aj, ak, e, al, am, h, an, x, ao int32
	var ap, aq, i, ar, y, as, at, au, j, av, aw, ax, ay, p, az, aA int32
	var k, l, n, aB, aC, aD, aE, aF, aG, z, aH, aI, aJ, aK, aL, aM int32
	var q, aN, aO, r, aP, A, aQ, B, C, D, aR, aS, aT, aU, aV, aW int32
	var E, aX, aY, aZ int32
	f = 0
	F = m.G1
	if F == 2 {
		goto e
	}
	d = l0
	t = f
f:
	N = m.G1
	if N == 2 {
		goto g
	}
	o = f
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	g = t
j:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(o == u) != 0 {
		goto k
	}
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	q = g
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	r = d
p:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
b:
	m.StepsLeft = b
	return
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = K
	t = L
	goto f
c:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = D
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
	m.StepsLeft = b
	return
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	o = T
	goto h
i:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	g = V
	goto j
k:
	X = m.G1
	if X == 2 {
		goto r
	}
	w = f
	c = g
s:
	ae = m.G1
	if ae == 2 {
		goto t
	}
	e = f
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	h = w
w:
	an = m.G1
	x = 0
	if base.B2i32(an == x)|base.B2i32(e == x) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	i = h
A:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	at = m.G1
	if at == 0 {
		goto D
	}
	j = i
E:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	ax = m.G1
	if ax == 0 {
		goto H
	}
	p = c
I:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
d:
	aK = m.G1
	if aK == 1 {
		B = d
		C = g
		D = 0
		goto c
	}
	goto l
r:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ad
	c = ac
	goto s
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = n
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
	goto d
t:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto u
v:
	am = *(*int32)(unsafe.Add(a, uint32(c+152)))
	h = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn4513(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		k = h
		l = c
		n = 0
		goto a
	}
	goto y
z:
	aq = *(*int32)(unsafe.Add(a, uint32(c+260)))
	i = aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn4513(m, i)
	a = m.M
	b = m.StepsLeft
	y = 1
	as = m.G1
	if as == y {
		k = i
		l = c
		n = y
		goto a
	}
	goto C
D:
	au = *(*int32)(unsafe.Add(a, uint32(c+176)))
	j = au
	goto E
F:
	m.StepsLeft = b - 1
	Fn4513(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = j
		l = c
		n = 2
		goto a
	}
	goto G
H:
	ay = *(*int32)(unsafe.Add(a, uint32(c+180)))
	p = ay
	goto I
J:
	m.StepsLeft = b - 1
	Fn4513(m, p)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		k = j
		l = p
		n = 3
		goto a
	}
	goto d
m:
	aM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	q = base.B2i32(2 < uint32(aM))
	goto n
o:
	if q != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	r = aO
	goto p
q:
	m.StepsLeft = b - 1
	Fn4513(m, r)
	a = m.M
	b = m.StepsLeft
	A = 1
	aQ = m.G1
	if aQ == A {
		B = r
		C = q
		D = A
		goto c
	}
	goto b
	goto b
}
func Fn7274(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, aN, c, af, l, ag int32
	var n, aO, aP, aQ, aR, aS, aT, aU, o, aV, aW, ah, f, p, aX, aY int32
	var ai, aj, x, R, g, aZ, y, S, T, a0, ak, a1, a2, al, a3, am int32
	var a4, U, a5, e, z, h, a6, a7, A, a8, B, a9, ba, bb, bc, bd int32
	var V, be, bf, bg, d, q, an, bh, bi, bj, bk, bl, bm, bn, C, bo int32
	var i, bp, bq, ao, ap, r, s, aq, br, W, ar, bs, as, bt, bu, bv int32
	var at, bw, D, bx, au, av, t, u, by, aw, bz, bA, ax, ay, az, bB int32
	var bC, X, bD, bE, bF, Y, Z, aa, ab, bG, bH, bI, bJ, bK, bL, ac int32
	var bM, bN, bO, aA, aB, bP, E, bQ, bR, bS, F, G, bT, aC, bU, bV int32
	var aD, ad, ae, H, bW, v, I, J, K, bX, bY, bZ, L, N, O, P int32
	var Q, b0, b1, b2, b3, b4, b5, w, b6, b7, b8 int32
	j = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	c = l0
	af = j
	l = j
	ag = j
	n = j
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	o = j
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	f = af
	p = ag
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	x = f
	R = l
	g = n
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	T = R
p:
	a0 = m.G1
	ak = 0
	if base.B2i32(a0 == ak)|base.B2i32(o == ak) != 0 {
		goto q
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	al = T
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	e = c
	z = x
	h = al
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	A = z
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	E = A
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	F = e
	G = E
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	aD = h
D:
	ad = F
	ae = G
	H = aD
e:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	v = ad
	I = ae
	J = H
	K = g
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aJ
	af = aN
	l = aK
	ag = aL
	n = aM
	goto h
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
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
	o = aU
	goto j
k:
	aW = m.G0
	ah = aW - 16
	m.G0 = ah
	f = base.B2i32(c == 0)
	p = ah
	goto l
m:
	if f != 0 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	if c&3 != 0 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = ai & -2
	x = aj
	R = aj
	g = ai
	goto n
o:
	y = R
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18079996 {
		al = y
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if S != 0 {
		y = S
		goto I
	}
	T = S
	goto p
q:
	m.StepsLeft = b - 1
	Fn4018(m, x, 18079996)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		L = c
		N = x
		O = T
		P = g
		Q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	am = c + 20
	if g&1 == 0 {
		goto J
	}
	U = am
K:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	e = U
	z = base.B2i32(a5 != 1)
	h = 2
	goto v
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	U = a4
	goto K
w:
	if z != 0 {
		ad = e
		ae = z
		H = h
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	A = a7
	goto x
y:
	B = 0
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	d = A
	q = B
	an = B
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	C = B
O:
	bo = m.G1
	if bo != 0 {
		goto P
	}
	i = base.B2i32(d == 0)
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	r = q
	s = i
	aq = B
S:
	br = m.G1
	if br == 0 {
		goto T
	}
U:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(C == as) != 0 {
		goto V
	}
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	t = r
	u = s
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(C == 1) != 0 {
		goto aa
	}
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	ax = d
	ay = t
	az = u
ad:
	bB = m.G1
	if bB == 0 {
		goto ae
	}
	X = ax
af:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(C == 2) != 0 {
		goto ag
	}
ah:
	bF = m.G1
	if bF == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 1
	bP = m.G1
	if bP == aB {
		L = e
		N = A
		O = h
		P = g
		Q = aB
		goto a
	}
	E = aA
	goto z
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = be
	q = bg
	an = bf
	goto M
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	aA = 0
	goto f
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	C = bn
	goto O
P:
	i = an
	goto Q
R:
	if i != 0 {
		t = q
		u = i
		goto c
	}
	if d&3 != 0 {
		t = q
		u = i
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 12 {
		t = q
		u = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao & -2
	r = ao
	s = ap
	aq = ap
	goto S
T:
	W = aq
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17964884 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ar != 0 {
		W = ar
		goto aj
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4018(m, s, 17964884)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		Y = d
		Z = r
		aa = s
		ab = 0
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	at = d + 20
	if r&1 == 0 {
		goto ak
	}
	D = at
al:
	if D == 0 {
		ax = D
		ay = r
		az = s
		goto ad
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[51]))))
	au = 3
	if bx&au != au {
		goto am
	}
	av = 0
an:
	aA = av
	goto f
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	D = bw
	goto al
am:
	av = 6
	goto an
aa:
	m.StepsLeft = b - 1
	Fn4019(m, d, 16831150)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bz = m.G1
	if bz == aw {
		Y = d
		Z = t
		aa = u
		ab = aw
		goto d
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bC = *(*int32)(unsafe.Add(a, _consts[52]))
	X = bC
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3992(m, X, 16831059, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Y = X
		Z = ay
		aa = az
		ab = 2
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if E&-3 == 0 {
		ad = e
		ae = E
		H = h
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	F = p + 12
	G = bS
	goto B
C:
	aC = 1
	m.StepsLeft = b - 1
	bU = Fn3815(m, G, aC, F)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aC {
		L = F
		N = G
		O = h
		P = g
		Q = 2
		goto a
	}
	aD = bU
	goto D
E:
	m.G0 = p + 16
	m.StepsLeft = b
	return H
F:
	m.StepsLeft = b - 1
	Fn4019(m, v, 16796625)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		L = v
		N = I
		O = J
		P = K
		Q = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aW, aX, aY, aZ, a0, k, a1, a2, a3, a4, a5, a6, F, l, G int32
	var H, ao, Y, a7, a8, a9, ba, bb, bc, bd, f, be, bf, I, bg, ap int32
	var bh, bi, d, bj, Z, bk, bl, bm, bn, bo, t, bp, bq, br, bs, bt int32
	var aa, J, ab, aq, ar, bu, bv, bw, bx, by, bz, bA, as, bB, bC, ac int32
	var ad, K, bD, at, bE, bF, au, bG, bH, av, bI, bJ, bK, bL, bM, bN int32
	var u, bO, bP, bQ, aw, ax, bR, L, bS, v, bT, bU, N, bV, ae, bW int32
	var bX, bY, bZ, b0, w, b1, b2, b3, b4, b5, af, ag, O, ay, az, b6 int32
	var b7, b8, b9, ca, cb, cc, aA, cd, ce, ah, aB, cf, cg, ch, ai, aj int32
	var ci, aC, cj, ck, aD, cl, cm, cn, co, cp, cq, cr, x, cs, ct, cu int32
	var aE, cv, e, cw, aF, cx, cy, aG, n, cz, cA, cB, cC, cD, cE, aH int32
	var aI, cF, y, cG, cH, cI, cJ, cK, P, cL, cM, cN, cO, c, aJ, z int32
	var Q, cP, cQ, cR, cS, cT, cU, cV, A, cW, o, cX, ak, aK, aL, aM int32
	var R, p, q, cY, al, aN, cZ, aO, c0, c1, c2, aP, c3, aQ, c4, B int32
	var c5, c6, c7, aR, c8, c9, C, D, E, da, db, dc, aS, aT, aU, dd int32
	var de, am, df, dg, dh, S, T, U, V, W, di, dj, dk, dl, dm, dn int32
	var X, do, dp, dq, dr, ds, dt, du, an, aV, dv, dw, dx, dy, g, h int32
	var i, j, dz, dA, dB, dC, dD, dE, r, dF, dG, dH int32
	_, _, _, _ = cA, c7, dt, dw
	s = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	F = l0
	l = l1
	G = s
	H = s
	ao = s
	Y = s
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	f = s
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	I = ao
m:
	bg = m.G1
	ap = 0
	if base.B2i32(bg == ap)|base.B2i32(f == ap) != 0 {
		goto n
	}
	d = Y
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	L = G
q:
	bS = m.G1
	if bS != 0 {
		goto r
	}
	v = base.B2i32(L != 10)
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	N = L
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	e = N
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	n = v
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aH = base.B2i32(cE&-3 == 0)
C:
	if aH != 0 {
		goto D
	}
	aI = 1
E:
	if aI != 0 {
		goto F
	}
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	an = e
	aV = n
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 6) != 0 {
		goto K
	}
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = a1
	l = a6
	G = a2
	H = a3
	ao = a4
	Y = a5
	goto i
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	f = bd
	goto k
l:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	I = bf
	goto m
n:
	m.StepsLeft = b - 1
	bh = Fn8776(m, F)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = G
		h = H
		i = Y
		j = 0
		goto a
	}
	d = bh
	goto o
p:
	Z = 0
	bk = m.G1
	if bk == 2 {
		goto N
	}
	aa = I
	J = d
	ab = 10
	aq = Z
	ar = Z
O:
	bu = m.G1
	if bu == 2 {
		goto P
	}
	as = Z
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	ad = aq
	K = ar
S:
	bD = m.G1
	at = 0
	if base.B2i32(bD == at)|base.B2i32(as == at) != 0 {
		goto T
	}
	au = J
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	bR = m.G1
	if bR == ax {
		g = G
		h = H
		i = d
		j = ax
		goto a
	}
	L = aw
	goto q
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aa = bp
	J = bq
	ab = br
	aq = bt
	ar = bs
	goto O
W:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aw = 0
	goto d
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	as = bA
	goto Q
R:
	bC = m.G0
	ac = bC - 16
	m.G0 = ac
	ad = ac + 12
	K = ac
	goto S
T:
	m.StepsLeft = b - 1
	bE = Fn4758(m, aa, J, ad)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto W
	}
	au = bE
	goto U
V:
	bH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.G0 = K + 16
	if au != 0 {
		goto X
	}
	av = ab
Y:
	aw = av
	goto d
X:
	av = bH
	goto Y
r:
	v = H
	goto s
t:
	if v != 0 {
		an = L
		aV = v
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = bU
	goto u
v:
	ae = 0
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	af = N
	ag = 24
	O = 18080124
	ay = ae
	az = ae
aa:
	b6 = m.G1
	if b6 == 2 {
		goto ab
	}
	aA = ae
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	ai = ay
	aj = az
ae:
	ci = m.G1
	aC = 0
	if base.B2i32(ci == aC)|base.B2i32(aA == aC) != 0 {
		goto af
	}
	aD = O
ag:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		g = N
		h = v
		i = d
		j = 2
		goto a
	}
	e = aE
	goto w
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	af = b1
	ag = b2
	O = b3
	ay = b5
	az = b4
	goto aa
ai:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ai
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aE = 0
	goto e
ab:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aA = cc
	goto ac
ad:
	ce = m.G0
	ah = ce - 16
	m.G0 = ah
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aB
	cf = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	ai = ch
	aj = ah
	goto ae
af:
	m.StepsLeft = b - 1
	cj = Fn4473(m, ai, af, ag, O)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ai
	}
	aD = cj
	goto ag
ah:
	m.G0 = aj + 16
	aE = aD
	goto e
x:
	aF = e + 20
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cx&1 != 0 {
		goto aj
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cy
ak:
	n = aG
	goto y
aj:
	aG = aF
	goto ak
z:
	m.StepsLeft = b - 1
	cA = Fn7491(m, n, 18080196, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = e
		h = n
		i = d
		j = 3
		goto a
	}
	goto A
B:
	aH = l
	goto C
D:
	aI = cC
	goto E
F:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
am:
	goto G
al:
	y = 0
	cG = m.G1
	if cG == 2 {
		goto an
	}
	c = e
	aJ = y
	z = y
	Q = y
ao:
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	A = y
aq:
	cW = m.G1
	if cW != 0 {
		goto ar
	}
	o = base.B2i32(c == 0)
as:
	cX = m.G1
	if cX == 0 {
		goto at
	}
	aM = y
	R = o
	p = z
	q = Q
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
aw:
	cZ = m.G1
	aO = 0
	if base.B2i32(cZ == aO)|base.B2i32(A == aO) != 0 {
		goto ax
	}
ay:
	c1 = m.G1
	if c1 == 0 {
		goto az
	}
aA:
	c2 = m.G1
	if c2 == 0 {
		goto aB
	}
	B = R
aC:
	c5 = m.G1
	if c5 == 0 {
		goto aD
	}
aE:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(A == 1) != 0 {
		goto aF
	}
f:
	c9 = m.G1
	if c9 == 0 {
		goto g
	}
	C = B
	D = p
	E = q
c:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(A == 2) != 0 {
		goto aG
	}
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	aS = C
	aT = D
	aU = E
aJ:
	dd = m.G1
	if dd == 0 {
		goto aK
	}
	am = c
aL:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(A == 3) != 0 {
		goto aM
	}
aN:
	dh = m.G1
	if dh == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		g = e
		h = n
		i = d
		j = 4
		goto a
	}
	goto am
an:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	cM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c = cL
	aJ = cM
	z = cO
	Q = cN
	goto ao
b:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = W
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = U
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	goto g
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	A = cV
	goto aq
ar:
	o = aJ
	goto as
at:
	if o != 0 {
		C = o
		D = z
		E = Q
		goto c
	}
	if c&3 != 0 {
		C = o
		D = z
		E = Q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		C = o
		D = z
		E = ak
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aM = aL
	R = aL
	p = aK
	q = ak
	goto au
av:
	al = aM
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 18080124 {
		goto aA
	}
	aN = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aN != 0 {
		al = aN
		goto aP
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4018(m, R, 18080124)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		S = c
		T = R
		U = p
		V = q
		W = 0
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aP = c + 20
	if p&1 != 0 {
		goto aQ
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = c3
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	B = base.B2i32(c4 == 18080188)
	goto aC
aQ:
	aQ = aP
	goto aR
aD:
	if B != 0 {
		goto f
	}
	if 33554432 <= uint32(q) {
		aS = B
		aT = p
		aU = q
		goto aJ
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	c7 = Fn7372(m, c, 18080188)
	a = m.M
	b = m.StepsLeft
	aR = 1
	c8 = m.G1
	if c8 == aR {
		S = c
		T = B
		U = p
		V = q
		W = aR
		goto b
	}
	goto f
aG:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		S = c
		T = C
		U = D
		V = E
		W = 2
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	de = *(*int32)(unsafe.Add(a, _consts[89]))
	am = de
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3992(m, am, 16841325, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		S = am
		T = aS
		U = aT
		V = aU
		W = 3
		goto b
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	dt = Fn4774(m, I, d, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = e
		h = n
		i = d
		j = 5
		goto a
	}
	goto I
K:
	m.StepsLeft = b - 1
	dw = Fn7326(m, an, F)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = an
		h = aV
		i = d
		j = 6
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return 0
}
func Fn7449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, b, h, d int32
	var w, q, r, ak, al, am, an, ao, ap, aq, s, ar, i, as, x, y int32
	var z, A, B, C, j, D, at, E, au, av, F, G, H, k, t, l int32
	var n, o, aw, I, ax, ay, p, az, u, J, aA, K, aB, L, N, O int32
	var P, Q, aC, aD, v, aE, R, aF, aG, S, T, U, V, W, X, Y int32
	var aH, aI, aJ, aK, aL, aM, f, aN, aO, aP int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	b = l0
	h = l1
	d = l2
	w = g
	q = g
	r = g
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	s = g
f:
	ar = m.G1
	if ar != 0 {
		goto g
	}
	i = base.B2i32(134217728 <= uint32(d))
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	k = h
	t = d
	l = i
	n = q
	o = r
j:
	aw = m.G1
	I = 0
	if base.B2i32(aw == I)|base.B2i32(s == I) != 0 {
		goto k
	}
	p = t
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	L = k
	N = p
	O = l
	P = n
	Q = o
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	v = b
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(s == 1) != 0 {
		goto q
	}
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ae
	h = aj
	d = af
	w = ag
	q = ah
	r = ai
	goto d
b:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Y
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = X
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 24
	m.StepsLeft = c
	return 0
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	s = aq
	goto f
g:
	i = w
	goto h
i:
	if i != 0 {
		L = h
		N = d
		O = i
		P = q
		Q = r
		goto n
	}
	x = b + 20
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	*(*int32)(unsafe.Add(a, uint32(b+8))) = h
	z = b + 12
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	A = b + 4
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	B = 32 - base.I32_clz(d)
	C = 2
	if uint32(C) < uint32(B) {
		goto t
	}
	j = C
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	D = j << 3
	at = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[90]))))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(at)
	E = int32(12) << (uint(j) % 32)
	au = base.B2i32(uint32(d) < 16)
	if uint32(d) < 16 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	F = av << 2
	G = F
	H = int32(int64(F) + int64(E))
w:
	k = H
	t = G
	l = x
	n = z
	o = A
	goto j
t:
	j = B
	goto u
v:
	G = au
	H = E
	goto w
k:
	m.StepsLeft = c - 1
	ax = Fn4591(m, k)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		S = b
		T = k
		U = t
		V = l
		W = n
		X = o
		Y = 0
		goto b
	}
	p = ax
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(u) < 5 {
		goto a
	}
	J = int32(int64(int32(12)<<(uint(u)%32)) + int64(p))
	if J == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[91])))
	K = aA << 2
	if K == 0 {
		goto a
	}
	base.MemoryFill(m, J, int32(0), K)
a:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aB)
	m.StepsLeft = c
	return b
o:
	aD = *(*int32)(unsafe.Add(a, _consts[89]))
	v = aD
	goto p
q:
	m.StepsLeft = c - 1
	Fn3992(m, v, 16862519, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	aF = m.G1
	if aF == R {
		S = v
		T = L
		U = N
		V = O
		W = P
		X = Q
		Y = R
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, f, q, d int32
	var i, S, r, aF, aG, aH, aI, aJ, aK, aL, k, aM, T, l, s, aN int32
	var U, D, aO, V, W, aP, t, aQ, aR, X, aS, E, F, aT, Y, Z int32
	var aU, aV, aW, aX, aY, aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, G int32
	var a8, aa, u, a9, ba, ab, ac, H, n, ad, bb, ae, I, af, bc, ag int32
	var bd, be, bf, ah, bg, bh, J, bi, g, bj, bk, ai, bl, aj, bm, ak int32
	var al, bn, bo, bp, bq, br, am, bs, bt, bu, bv, bw, K, bx, an, e int32
	var o, by, bz, bA, v, bB, bC, ao, bD, p, bE, ap, aq, bF, L, ar int32
	var as, bG, at, w, N, bH, O, P, bI, bJ, Q, bK, R, bL, bM, bN int32
	var x, y, z, A, B, bO, bP, bQ, bR, bS, bT, j, bU, bV, bW int32
	C = 0
	au = m.G1
	if au == 2 {
		goto m
	}
	f = l0
	q = l1
	d = l2
	i = l3
	S = C
	r = C
n:
	aF = m.G1
	if aF == 2 {
		goto o
	}
	k = C
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	t = S
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	F = t
t:
	aT = m.G1
	Y = 0
	if base.B2i32(aT == Y)|base.B2i32(k == Y) != 0 {
		goto u
	}
	an = d
v:
	e = an
	o = F
a:
	by = m.G1
	if by == 0 {
		goto w
	}
	v = o
x:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	p = r
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	w = f
	N = v
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	P = w
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
F:
	Q = P
j:
	bK = m.G1
	if bK != 0 {
		goto G
	}
	R = base.B2i32(i == 0)
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
J:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
b:
	m.StepsLeft = b
	return
m:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = az
	q = aE
	d = aA
	i = aB
	S = aC
	r = aD
	goto n
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = B
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = b
	return
o:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto p
q:
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	l = d + 4
d:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s == 0 {
		goto L
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aN&8220 != 0 {
		goto M
	}
	V = s
N:
	W = V
O:
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.B2i32(W != aP)
	goto r
k:
	switch d {
	case 0:
		l = 18723972
		goto d
	default:
	case 2:
		goto P
	case 6:
		goto Q
	}
	if d&1 != 0 {
		goto R
	}
	T = 18725468
S:
	l = T
	goto d
Q:
	l = 18723968
	goto d
P:
	l = 18723964
	goto d
R:
	T = 18723900
	goto S
L:
	W = 0
	goto O
M:
	U = s
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(U+20)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aO&8220 != 0 {
		U = D
		goto T
	}
	V = D
	goto N
s:
	if t != 0 {
		e = d
		o = t
		goto a
	}
	aR = base.B2i32(d == 0)
	if d == 0 {
		e = d
		o = aR
		goto a
	}
	X = d & 3
	if X != 0 {
		e = d
		o = X
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	E = aS & 8
	if E != 0 {
		e = d
		o = E
		goto a
	}
	F = E
	goto t
u:
	Z = 0
	aU = m.G1
	if aU == 2 {
		goto U
	}
	c = d
V:
	a1 = m.G1
	if a1 == 2 {
		goto W
	}
	G = Z
X:
	a8 = m.G1
	if a8 == 0 {
		goto Y
	}
	u = Z
Z:
	a9 = m.G1
	if a9 == 0 {
		goto aa
	}
ab:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(G == ah) != 0 {
		goto ac
	}
	J = c
ad:
	bi = m.G1
	if bi == 0 {
		goto ae
	}
	g = J
e:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(G == 1) != 0 {
		goto af
	}
	aj = g
ag:
	bm = m.G1
	if bm == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G1
	if bx == 1 {
		x = f
		y = d
		z = F
		A = r
		B = 0
		goto c
	}
	an = K
	goto v
U:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c = a0
	goto V
l:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = al
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + am
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + am
	K = 0
	goto g
W:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	G = a7
	goto X
Y:
	aa = 0
	u = base.B2i32(c == aa) | base.B2i32(c&3 != aa)
	goto Z
aa:
	if u == 0 {
		goto ai
	}
	ab = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(ab)%32)&43 != 0 {
		goto aj
	}
	ac = 0
ak:
	if ac != 0 {
		goto f
	}
	H = c&1 | 20
al:
	if uint32(H) < 4 {
		goto h
	}
	if H == 26 {
		goto am
	}
	if u != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&31 != 26 {
		goto f
	}
	if I&127002 == 53274 {
		goto f
	}
	if I&131072 != 0 {
		goto an
	}
	af = 1610612736
ao:
	ag = af
ap:
	if ag&67633151 != 0 {
		g = c
		goto e
	}
h:
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	if bd != be {
		g = c
		goto e
	}
	goto ab
aq:
	if n&131072 != 0 {
		g = c
		goto e
	}
	goto h
f:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ag = bc
	goto ap
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ba & 31
	goto al
aj:
	ac = base.B2i32(uint32(ab) <= 5)
	goto ak
am:
	if u != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&127007 == 53274 {
		goto aq
	}
	if n&31 != 26 {
		goto i
	}
	if n&127002 == 53274 {
		goto i
	}
	if n&131072 != 0 {
		goto ar
	}
	ad = 1610612736
as:
	ae = ad
at:
	if ae&67633151 == 0 {
		goto h
	}
	g = c
	goto e
i:
	bb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = bb
	goto at
ar:
	ad = 1879048193
	goto as
an:
	af = 1879048193
	goto ao
ac:
	m.StepsLeft = b - 1
	bg = Fn7525(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ak = c
		al = 0
		goto l
	}
	J = bg
	goto ad
ae:
	K = J
	goto g
af:
	m.StepsLeft = b - 1
	bk = Fn7571(m, g)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bl = m.G1
	if bl == ai {
		ak = g
		al = ai
		goto l
	}
	aj = bk
	goto ag
ah:
	K = aj
	goto g
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	v = bA
	goto x
y:
	m.StepsLeft = b - 1
	bC = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bD = m.G1
	if bD == ao {
		x = f
		y = e
		z = v
		A = r
		B = ao
		goto c
	}
	p = bC
	goto z
A:
	ap = f + 16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	bF = *(*int32)(unsafe.Add(a, uint32(f+20)))
	L = bF + aq*12
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	if p != -1 {
		goto au
	}
	ar = 0
av:
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	as = f + 12
	bG = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bG + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	w = base.B2i32(e == 0)
	N = at
	goto B
au:
	ar = p
	goto av
C:
	if w != 0 {
		Q = w
		goto j
	}
	O = e & 3
	if O != 0 {
		Q = O
		goto j
	}
	P = O
	goto D
E:
	m.StepsLeft = b - 1
	Fn4466(m, q, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		x = P
		y = e
		z = N
		A = p
		B = 2
		goto c
	}
	goto F
G:
	R = Q
	goto H
I:
	if R != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4466(m, q, i)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		x = R
		y = e
		z = N
		A = p
		B = 3
		goto c
	}
	goto b
	goto b
}
func Fn7541(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aj, ak, al, am, an, h, ao, ap, aq, ar, c, G, H, I, as int32
	var at, au, av, aw, ax, ay, i, az, J, K, L, j, d, N, aA, O int32
	var k, e, aB, f, aC, P, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, Q, aS, aT, R, aU, aV, aW, aX, aY, aZ int32
	var S, a0, a1, a2, a3, a4, T, a5, n, a6, U, a7, a8, a9, V, W int32
	var X, o, v, ba, p, bb, Y, Z, q, r, bc, aa, bd, be, ab, bf int32
	var ac, s, bg, ad, ae, af, bh, bi, w, bj, bk, bl, ag, t, x, y int32
	var bm, bn, bo, z, bp, bq, A, br, ah, bs, ai, B, bt, C, D, E int32
	var F, bu, bv, bw, bx, by, bz, u, bA, bB, bC int32
	g = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	G = g
	H = g
	I = g
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	i = g
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	j = G
	d = H
	N = I
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	k = j
	e = N
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	f = k
n:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(i == P) != 0 {
		goto o
	}
	n = d
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	V = n
	W = e
r:
	X = f
	o = V
	v = W
s:
	ba = m.G1
	if ba != 0 {
		goto t
	}
	p = o & 3145728
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	q = p
	r = o
w:
	bc = m.G1
	if q != 0 {
		goto x
	}
	aa = 1
y:
	if aa != 0 {
		goto z
	}
	s = r
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	t = q
	x = s
	y = v
C:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	z = t
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
G:
	A = z
H:
	br = m.G1
	if br == 0 {
		goto I
	}
	ah = A
J:
	bs = m.G1
	if bs != 0 {
		goto K
	}
	ai = 0
L:
	B = ai
b:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = ao
	G = ap
	H = ar
	I = aq
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = E
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = b
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = ay
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = J & 3145728
	L = base.B2i32(K != 1048576)
	if L != 0 {
		j = K
		d = J
		N = L
		goto j
	}
	m.StepsLeft = b
	return 1
k:
	if j != 0 {
		ah = j
		goto J
	}
	O = int32(uint32(d)>>22) & 127
	k = base.B2i32(uint32(O) < 3)
	e = O
	goto l
m:
	if k != 0 {
		X = k
		o = d
		v = e
		goto s
	}
	f = 0
	goto n
o:
	aD = m.G1
	if aD == 2 {
		goto N
	}
	l = e
O:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto P
	}
	Q = 0
Q:
	if base.B2i32(aK == 0)|base.B2i32(Q == 0) != 0 {
		goto R
	}
	R = l
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		C = f
		D = d
		E = e
		F = 0
		goto a
	}
	n = T
	goto p
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto O
U:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + S
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	T = 0
	goto c
P:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Q = aR
	goto Q
R:
	m.StepsLeft = b - 1
	aS = Fn3589(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto U
	}
	R = aS
	goto S
T:
	T = R
	goto c
q:
	U = *(*int32)(unsafe.Add(a, uint32(n+12)))
	a7 = base.B2i32(U != 1)
	if U != 1 {
		B = f
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+71))))
	if a8&1 != 0 {
		B = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	V = a9
	W = a7
	goto r
t:
	p = X
	goto u
v:
	if p != 0 {
		A = p
		goto H
	}
	Y = 127
	Z = int32(uint32(o)>>22) & Y
	q = base.B2i32(Z != Y)
	r = Z
	goto w
x:
	aa = bc
	goto y
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto V
	}
	ac = r
W:
	s = ac
	goto A
V:
	m.StepsLeft = b - 1
	be = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bf = m.G1
	if bf == ab {
		C = q
		D = r
		E = v
		F = ab
		goto a
	}
	ac = be
	goto W
B:
	ad = c + 16
	ae = 0
	if s < ae {
		w = ae
		goto d
	}
	af = s & 16777215
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	if bh <= af {
		w = 0
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af<<4)+uint32(_consts[8])))
	w = bi
d:
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto X
	}
	ag = ad
Y:
	t = ag
	x = w
	y = bj
	goto C
X:
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = bl
	goto Y
D:
	m.StepsLeft = b - 1
	bn = Fn7539(m, t, y, x)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		C = t
		D = x
		E = y
		F = 2
		goto a
	}
	z = bn
	goto E
F:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z | bq&-3145729
	goto G
I:
	m.StepsLeft = b
	return base.B2i32(A == 1048576)
K:
	ai = ah
	goto L
M:
	m.StepsLeft = b
	return B
}
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, bj, d, g, x int32
	var S, G, aw, bk, bl, bm, bn, bo, bp, bq, e, br, bs, T, U, bt int32
	var ax, bu, bv, r, bw, bx, y, by, bz, bA, bB, bC, bD, bE, bF, H int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, ay, az, bO, bP, aA, bQ, bR, bS int32
	var bT, bU, bV, aB, bW, bX, bY, bZ, b0, aC, aD, b1, f, b2, b3, I int32
	var b4, aE, b5, b6, b7, b8, b9, V, ca, cb, cc, s, aF, W, cd, ce int32
	var cf, cg, ch, ci, cj, J, ck, cl, z, cm, aG, cn, aH, co, cp, X int32
	var cq, t, cr, K, cs, ct, aI, cu, p, cv, Y, cw, cx, cy, cz, Z int32
	var aa, ab, ac, cA, cB, cC, cD, cE, cF, ad, cG, cH, cI, ae, cJ, af int32
	var cK, cL, cM, c, cN, cO, u, cP, aJ, cQ, cR, cS, cT, cU, ag, cV int32
	var cW, cX, A, ah, aK, cY, cZ, c0, c1, c2, c3, c4, aL, c5, c6, ai int32
	var c7, aM, c8, c9, aN, da, db, dc, dd, de, df, dg, aj, dh, di, dj int32
	var aO, dk, B, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aP, dv, dw int32
	var v, aQ, dx, C, aR, L, aS, aT, aU, dy, dz, h, N, dA, dB, aV int32
	var dC, ak, al, dD, am, aW, dE, aX, aY, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, an, dP, ao, dQ, dR, dS, dT, dU, O, dV, dW, dX, dY int32
	var D, ap, aZ, a0, dZ, d0, d1, d2, d3, d4, d5, aq, d6, d7, ar, d8 int32
	var d9, E, P, Q, ea, a1, eb, a2, ec, ed, as, ee, at, ef, a3, au int32
	var av, eg, eh, a4, ei, ej, a5, a6, a7, a8, ek, el, em, en, eo, ep int32
	var R, eq, er, es, et, eu, i, j, k, l, n, o, ev, ew, ex, ey int32
	var ez, eA, w, eB, eC, eD int32
	_ = eh
	F = 0
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	d = l0
	g = l1
	x = l2
	S = F
	G = F
	aw = F
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	e = F
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	U = aw
q:
	bt = m.G1
	ax = 0
	if base.B2i32(bt == ax)|base.B2i32(e == ax) != 0 {
		goto r
	}
	r = x
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	y = S
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	f = G
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	I = y
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	af = I
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	c = r
C:
	cN = m.G1
	if cN == 0 {
		goto D
	}
	u = af
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	B = g
G:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 6) != 0 {
		goto J
	}
K:
	dN = m.G1
	if dN == 0 {
		goto L
	}
	an = d
M:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 7) != 0 {
		goto N
	}
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = be
	g = bj
	x = bf
	S = bg
	G = bi
	aw = bh
	goto m
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = o
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 24
	m.StepsLeft = b
	return 0
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto o
p:
	bs = m.G0
	T = bs - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = x
	U = T
	goto q
r:
	m.StepsLeft = b - 1
	bu = Fn7879(m, x)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = d
		j = g
		k = x
		l = S
		n = G
		o = 0
		goto a
	}
	r = bu
	goto s
t:
	bx = *(*int32)(unsafe.Add(a, _consts[92]))
	y = bx
	goto u
v:
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	H = y
R:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto S
	}
	ay = 0
T:
	if base.B2i32(bG == 0)|base.B2i32(ay == 0) != 0 {
		goto U
	}
	aA = H
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = 1
	b1 = m.G1
	if b1 == aD {
		i = d
		j = g
		k = r
		l = y
		n = G
		o = aD
		goto a
	}
	f = aC
	goto w
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	H = bF
	goto R
X:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aB
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = H
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aB
	aC = 0
	goto f
S:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ay = bN
	goto T
U:
	az = 1
	m.StepsLeft = b - 1
	bO = Fn3406(m, H, az)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == az {
		goto X
	}
	aA = bO
	goto V
W:
	aC = aA
	goto f
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	I = b3
	goto y
z:
	aE = 0
	b5 = m.G1
	if b5 == 2 {
		goto Y
	}
	s = f
	aF = I
	W = aE
Z:
	cd = m.G1
	if cd == 2 {
		goto aa
	}
	J = aE
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	z = aF
ad:
	cm = m.G1
	if z != 0 {
		goto ae
	}
	aG = 1
af:
	if aG != 0 {
		goto ag
	}
	t = s
ah:
	cr = m.G1
	if cr != 0 {
		goto ai
	}
	K = t + 4
aj:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(J == 1) != 0 {
		goto ak
	}
	p = z
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
	Y = K
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
ap:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 2) != 0 {
		goto aq
	}
b:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		i = d
		j = g
		k = r
		l = I
		n = f
		o = 2
		goto a
	}
	af = ae
	goto A
Y:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = ca
	aF = cc
	W = cb
	goto Z
d:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ac
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	ae = 0
	goto c
aa:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	J = cj
	goto ab
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	z = base.B2i32(cl&31 != 2)
	goto ad
ae:
	aG = cm
	goto af
ag:
	cn = m.G1
	aH = 0
	if base.B2i32(cn == aH)|base.B2i32(J == aH) != 0 {
		goto as
	}
	X = s
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	t = X
	goto ah
as:
	m.StepsLeft = b - 1
	co = Fn3417(m, s)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		Z = s
		aa = z
		ab = W
		ac = 0
		goto d
	}
	X = co
	goto at
au:
	ae = X
	goto c
ai:
	K = W
	goto aj
ak:
	m.StepsLeft = b - 1
	ct = Fn3419(m, t)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cu = m.G1
	if cu == aI {
		Z = t
		aa = z
		ab = K
		ac = aI
		goto d
	}
	p = ct
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	Y = base.B2i32(p == 0)
	goto an
ao:
	if Y != 0 {
		goto b
	}
	if p&3 != 0 {
		goto b
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4466(m, t, p)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Z = t
		aa = p
		ab = Y
		ac = 2
		goto d
	}
	goto b
ar:
	ae = p
	goto c
B:
	m.StepsLeft = b - 1
	cL = Fn7882(m, f, r)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = d
		j = g
		k = r
		l = af
		n = f
		o = 3
		goto a
	}
	c = cL
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, _consts[93]))
	u = cO
	goto E
F:
	aJ = 0
	cQ = m.G1
	if cQ == 2 {
		goto av
	}
	A = g
	ah = u
	aK = aJ
aw:
	cY = m.G1
	if cY == 2 {
		goto ax
	}
	aL = aJ
ay:
	c5 = m.G1
	if c5 == 0 {
		goto az
	}
	ai = aK
aA:
	c7 = m.G1
	aM = 0
	if base.B2i32(c7 == aM)|base.B2i32(aL == aM) != 0 {
		goto aB
	}
	aN = A
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dk = m.G1
	if dk == 1 {
		i = d
		j = g
		k = c
		l = u
		n = f
		o = 4
		goto a
	}
	B = aO
	goto G
av:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	cW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	A = cV
	ah = cW
	aK = cX
	goto aw
aE:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	aO = 0
	goto g
ax:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aL = c4
	goto ay
az:
	m.StepsLeft = b - 1
	c6 = Fn9839(m, A)
	a = m.M
	b = m.StepsLeft
	ai = c6
	goto aA
aB:
	m.StepsLeft = b - 1
	c8 = Fn7680(m, A, ai, ah)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aE
	}
	aN = c8
	goto aC
aD:
	aO = aN
	goto g
H:
	m.StepsLeft = b - 1
	Fn7881(m, d, B, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = d
		j = B
		k = c
		l = u
		n = f
		o = 5
		goto a
	}
	goto I
J:
	do = m.G1
	if do == 2 {
		goto aF
	}
	aP = 0
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
aI:
	dE = m.G1
	aX = 0
	if base.B2i32(dE == aX)|base.B2i32(aP == aX) != 0 {
		goto aJ
	}
aK:
	dG = m.G1
	if dG == 0 {
		goto aL
	}
h:
	dM = m.G1
	if dM == 1 {
		i = d
		j = B
		k = c
		l = u
		n = f
		o = 6
		goto a
	}
	goto K
aM:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aY
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	goto h
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aP = du
	goto aG
aH:
	dw = m.G0
	v = dw - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&30 != 2 {
		goto i
	}
	if aQ&4096 != 0 {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	C = dx
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = C | 4096
	if aR == C {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == L {
		goto aO
	}
	aS = L
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if C != L {
		C = L
		goto aN
	}
i:
	aT = *(*int32)(unsafe.Add(a, _consts[44]))
	if aT == 0 {
		goto aQ
	}
	h = aT
aR:
	N = *(*int32)(unsafe.Add(a, uint32(h+132)))
	dA = *(*int32)(unsafe.Add(a, uint32(h+136)))
	if N != dA {
		goto aS
	}
	aV = h + 128
	dC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if N != 0 {
		goto aT
	}
	ak = 64
aU:
	m.StepsLeft = b - 1
	al = Fn9850(m, dC, ak<<2)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h+136))) = ak
	*(*int32)(unsafe.Add(a, uint32(aV))) = al
	dD = *(*int32)(unsafe.Add(a, uint32(h+132)))
	am = dD
	aW = al
aV:
	*(*int32)(unsafe.Add(a, uint32(h+132))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(aW+am<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + 8
e:
	m.G0 = v + 16
	goto h
aO:
	aS = aR
	goto aP
aQ:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aU
	dy = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	h = dz
	goto aR
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(h+128)))
	am = N
	aW = dB
	goto aV
aT:
	ak = N << 1
	goto aU
aJ:
	aY = 0
	m.StepsLeft = b - 1
	Fn4012(m, 16778800, aY)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aM
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dO = *(*int32)(unsafe.Add(a, _consts[92]))
	an = dO
	goto M
N:
	ao = 0
	dQ = m.G1
	if dQ == 2 {
		goto aW
	}
	D = an
	ap = c
	aZ = ao
	a0 = ao
aX:
	dZ = m.G1
	if dZ == 2 {
		goto aY
	}
	aq = ao
aZ:
	d6 = m.G1
	if d6 == 0 {
		goto a0
	}
	E = ap
	P = aZ
	Q = a0
a1:
	ea = m.G1
	if E != 0 {
		goto a2
	}
	a1 = 1
a3:
	if a1 != 0 {
		goto a4
	}
	at = E
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	au = D
	av = P
a7:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aq == 1) != 0 {
		goto a8
	}
a9:
	ej = m.G1
	if ej == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	et = m.G1
	if et == 1 {
		i = an
		j = B
		k = c
		l = u
		n = f
		o = 7
		goto a
	}
	goto O
aW:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	D = dV
	ap = dY
	aZ = dW
	a0 = dX
	goto aX
k:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = a8
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	goto j
aY:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aq = d5
	goto aZ
a0:
	d7 = m.G0
	ar = d7 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	d8 = *(*int32)(unsafe.Add(a, _consts[94]))
	d9 = *(*int32)(unsafe.Add(a, _consts[95]))
	E = d9
	P = d8
	Q = ar
	goto a1
a2:
	a1 = ea
	goto a3
a4:
	eb = m.G1
	a2 = 0
	if base.B2i32(eb == a2)|base.B2i32(aq == a2) != 0 {
		goto bb
	}
	as = E
bc:
	ee = m.G1
	if ee == 0 {
		goto bd
	}
be:
	at = as
	goto a5
bb:
	m.StepsLeft = b - 1
	ec = Fn7938(m, 16897201, 9)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		a5 = D
		a6 = E
		a7 = P
		a8 = 0
		goto k
	}
	as = ec
	goto bc
bd:
	*(*int32)(unsafe.Add(a, _consts[95])) = as
	goto be
a6:
	if D != 0 {
		goto bf
	}
	a3 = P
bg:
	au = a3
	av = Q + 12
	goto a7
bf:
	a3 = D
	goto bg
a8:
	m.StepsLeft = b - 1
	eh = Fn8685(m, au, at, av)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ei = m.G1
	if ei == a4 {
		a5 = au
		a6 = at
		a7 = av
		a8 = a4
		goto k
	}
	goto a9
ba:
	m.G0 = Q + 16
	goto j
P:
	m.G0 = U + 16
	m.StepsLeft = b
	return c
}
func Fn8027(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ad, ae, af, ag, ah, i, ai, aj, ak, al, u, G, H, v, am int32
	var an, ao, ap, aq, ar, as, j, at, au, I, J, K, L, b, k, g int32
	var av, N, O, P, Q, R, S, l, T, e, aw, U, V, ax, ay, n int32
	var h, az, W, aA, aB, w, aC, x, d, aD, aE, X, aF, Y, aG, y int32
	var z, aH, o, p, A, aI, Z, aJ, q, r, s, aK, B, aa, ab, aL int32
	var ac, aM, aN, aO, C, D, E, F, aP, aQ, aR, aS, aT, aU, t, aV int32
	var aW, aX int32
	f = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	u = l0
	G = f
	H = f
	v = f
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	j = f
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	b = u
	k = G
	g = H
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	l = k
	T = f
	e = v
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	n = b
	h = l
m:
	az = m.G1
	W = 0
	if base.B2i32(az == W)|base.B2i32(j == W) != 0 {
		goto n
	}
	w = n
o:
	aC = m.G1
	if aC == 0 {
		q = w
		r = h
		s = e
		goto a
	}
	x = w
	d = h
c:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	o = x
	p = d
	A = e
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	q = o
	r = p
	s = A
a:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	B = q
	aa = r
	ab = s
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	m.StepsLeft = c
	return
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = ai
	G = aj
	H = al
	v = ak
	goto e
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = F
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = c
	return
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = as
	goto g
h:
	au = m.G0
	I = 16
	J = au - I
	m.G0 = J
	K = u + I
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	b = L
	k = base.B2i32(L == K)
	g = J
	goto i
j:
	if k != 0 {
		q = b
		r = k
		s = v
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = 4
	P = b + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(P))) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	R = *(*int32)(unsafe.Add(a, uint32(b-8)))
	S = *(*int32)(unsafe.Add(a, uint32(R+244)))
	l = R
	T = base.B2i32(S == 2)
	e = S
	goto k
l:
	if T != 0 {
		x = b
		d = l
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if U == 0 {
		x = b
		d = l
		goto c
	}
	V = 12
	ax = *(*int32)(unsafe.Add(a, uint32(b-V)))
	ay = *(*int32)(unsafe.Add(a, uint32(U+V)))
	n = ax
	h = ay
	goto m
n:
	m.StepsLeft = c - 1
	aA = Fn7283(m, e, n, h)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		C = n
		D = h
		E = e
		F = 0
		goto b
	}
	w = aA
	goto o
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	X = aE & 3
	switch X - 1 {
	case 0, 2:
		B = X
		aa = d
		ab = e
		goto u
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Y = aF + 16
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	y = aG | 2
	*(*int32)(unsafe.Add(a, uint32(Y))) = y
	z = *(*int32)(unsafe.Add(a, uint32(d+192)))
	if z == 0 {
		q = z
		r = d
		s = y
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+196)))
	o = z
	p = aH
	A = y
	goto q
r:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	Z = 1
	aJ = m.G1
	if aJ == Z {
		C = o
		D = p
		E = A
		F = Z
		goto b
	}
	goto s
t:
	m.G0 = g + 16
	m.StepsLeft = c
	return
v:
	if B == 1 {
		goto A
	}
	ac = 16935695
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	goto w
A:
	ac = 16935643
	goto B
x:
	m.StepsLeft = c - 1
	Fn4012(m, 16814745, g)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		C = B
		D = aa
		E = ab
		F = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, e, X, Y, Z, aa, ab, C, c, f, D int32
	var g, ac, ad, ae, af, ag, ah, ai, p, aj, ak, E, q, h, al, F int32
	var G, am, H, I, t, i, r, an, s, u, v, ao, J, ap, aq, K int32
	var ar, L, as, d, at, w, au, j, k, l, av, N, aw, ax, O, P int32
	var Q, ay, az, x, aA, aB, aC, y, z, A, B, aD, aE, aF, aG, aH int32
	var aI, n, aJ, aK, aL int32
	var R, aM int64
	o = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	C = l0
	c = l1
	f = o
	D = o
	g = o
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	p = o
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	q = C
	h = D
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	t = q
	i = f
	r = g
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	v = t
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(p == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = v
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	j = K
	k = i
	l = r
a:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	O = j
	P = k
	Q = l
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	x = O
w:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = X
	c = Y
	f = ab
	D = Z
	g = aa
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = ai
	goto f
g:
	ak = m.G0
	E = ak - 16
	m.G0 = E
	q = base.B2i32(c == 0)
	h = E
	goto h
i:
	if q != 0 {
		j = q
		k = f
		l = g
		goto a
	}
	F = c & 3
	if F != 0 {
		j = F
		k = f
		l = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(G&31 != 12)
	if G&31 != 12 {
		j = am
		k = f
		l = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	t = I
	i = I
	r = H
	goto j
k:
	s = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18084160 {
		K = s
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if u != 0 {
		s = u
		goto A
	}
	v = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, i, 18084160)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		y = v
		z = i
		A = r
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if r&1 == 0 {
		goto B
	}
	d = L
C:
	at = *(*int32)(unsafe.Add(a, _consts[47]))
	R = *(*int64)(unsafe.Add(a, uint32(at+192)))
	w = d + 8
	aM = *(*int64)(unsafe.Add(a, uint32(w)))
	if R != aM {
		goto D
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if au == 0 {
		O = d
		P = i
		Q = w
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	m.G0 = h + 16
	m.StepsLeft = b
	return c
B:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	d = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto E
r:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16867622)
	a = m.M
	b = m.StepsLeft
	N = 1
	aw = m.G1
	if aw == N {
		y = j
		z = k
		A = l
		B = N
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	x = az
	goto w
x:
	m.StepsLeft = b - 1
	Fn3992(m, x, 16895791, h)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		y = x
		z = P
		A = Q
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8052(m *base.Module) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aQ, aR, aS, aT, aU, S, aV, aW, T, U, aX, aY, aZ, a0, a1 int32
	var a2, a3, u, a4, a5, v, h, c, a6, V, w, a7, a8, a9, ba, bb int32
	var i, bc, bd, be, bf, x, d, W, X, bg, bh, bi, bj, bk, bl, bm int32
	var Y, bn, bo, y, bp, j, z, k, bq, Z, br, bs, A, bt, aa, ab int32
	var bu, bv, bw, bx, by, bz, l, bA, bB, bC, ac, bD, B, bE, C, bF int32
	var D, bG, bH, bI, bJ, bK, bL, bM, bN, n, bO, bP, bQ, bR, bS, bT int32
	var bU, E, bV, ad, F, bW, bX, bY, bZ, b0, o, b1, b2, b3, b4, G int32
	var e, ae, af, b5, b6, b7, b8, b9, ca, cb, ag, cc, cd, H, ce, p int32
	var I, q, cf, ah, cg, ch, J, ci, ai, aj, cj, ck, cl, cm, cn, co int32
	var r, cp, cq, cr, ak, cs, K, ct, cu, L, cv, cw, cx, cy, cz, cA int32
	var al, cB, cC, s, N, cD, cE, cF, cG, cH, cI, cJ, O, cK, am, cL int32
	var cM, P, cN, an, cO, cP, ao, ap, cQ, cR, cS, cT, cU, cV, aq, cW int32
	var cX, cY, ar, cZ, c0, as, at, c1, c2, c3, c4, c5, au, c6, c7, c8 int32
	var c9, da, av, db, dc, aw, ax, dd, de, df, dg, dh, di, ay, dj, dk int32
	var dl int32
	var az, aA, aB, dm, aC, aD, aE, dn, Q, t, aF, f, aG, R, aH, aI int64
	var aJ, aK, do, aL, dp, aM, aN, aO, aP int64
	g = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	T = g
	U = g
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	u = g
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	h = T
	c = U
m:
	a6 = m.G1
	V = 0
	if base.B2i32(a6 == V)|base.B2i32(u == V) != 0 {
		goto n
	}
	B = h
o:
	bE = m.G1
	if bE != 0 {
		goto p
	}
	C = base.B2i32(B == 0)
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	D = C
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
a:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = aW
	U = aV
	goto i
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ax
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	m.StepsLeft = b
	return 0
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	u = a3
	goto k
l:
	a5 = m.G0
	v = a5 - 32
	m.G0 = v
	h = v + 16
	c = v
	goto m
n:
	w = 0
	a7 = m.G1
	if a7 == 2 {
		goto v
	}
	x = 18663744
	d = h
	W = w
	X = w
w:
	bg = m.G1
	if bg == 2 {
		goto x
	}
	Y = w
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	j = x
	z = W
	k = X
A:
	bq = m.G1
	Z = 0
	if base.B2i32(bq == Z)|base.B2i32(Y == Z) != 0 {
		goto B
	}
	A = j
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		aw = h
		ax = 0
		goto b
	}
	B = ac
	goto o
v:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x = bc
	d = bd
	W = bf
	X = be
	goto w
E:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ac = 0
	goto c
x:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Y = bm
	goto y
z:
	bo = m.G0
	y = bo - 16
	m.G0 = y
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	j = bp
	z = y + 8
	k = y
	goto A
B:
	m.StepsLeft = b - 1
	br = Fn9709(m, j, 1, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto E
	}
	A = br
	goto C
D:
	if A != 0 {
		goto F
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	az = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aA = 1000000000
	aB = base.I64_div_u_s(az, aA)
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	dm = az - aB*aA
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(dm)
	ab = aa
G:
	m.G0 = k + 16
	ac = ab
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[56])) = A
	ab = -1
	goto G
p:
	C = B
	goto q
r:
	if C != 0 {
		goto a
	}
	D = c + 16
	goto s
t:
	bH = m.G1
	if bH == 2 {
		goto H
	}
	n = D
I:
	bO = m.G1
	if bO == 2 {
		goto J
	}
	E = g
K:
	bV = m.G1
	ad = 0
	if base.B2i32(bV == ad)|base.B2i32(E == ad) != 0 {
		goto L
	}
	K = n
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	L = K
O:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(E == 1) != 0 {
		goto P
	}
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
d:
	av = 1
	db = m.G1
	if db == av {
		aw = D
		ax = av
		goto b
	}
	goto a
H:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	n = bN
	goto I
e:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = at
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + au
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = as
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + au
	goto d
J:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	E = bU
	goto K
L:
	F = 0
	bW = m.G1
	if bW == 2 {
		goto S
	}
	G = 18663748
	e = n
	ae = F
	af = F
T:
	b5 = m.G1
	if b5 == 2 {
		goto U
	}
	ag = F
V:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	p = G
	I = ae
	q = af
X:
	cf = m.G1
	ah = 0
	if base.B2i32(cf == ah)|base.B2i32(ag == ah) != 0 {
		goto Y
	}
	J = p
Z:
	ci = m.G1
	if ci == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		as = n
		at = 0
		goto e
	}
	K = ak
	goto M
S:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	G = b1
	e = b2
	ae = b4
	af = b3
	goto T
ab:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = I
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	ak = 0
	goto f
U:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ag = cb
	goto V
W:
	cd = m.G0
	H = cd - 16
	m.G0 = H
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	p = ce
	I = H + 8
	q = H
	goto X
Y:
	m.StepsLeft = b - 1
	cg = Fn9709(m, p, 1, I)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ab
	}
	J = cg
	goto Z
aa:
	if J != 0 {
		goto ac
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aD = 1000000000
	aE = base.I64_div_u_s(aC, aD)
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	dn = aC - aE*aD
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(dn)
	aj = ai
ad:
	m.G0 = q + 16
	ak = aj
	goto f
ac:
	*(*int32)(unsafe.Add(a, _consts[56])) = J
	aj = -1
	goto ad
N:
	if K != -1 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, _consts[56]))
	L = cu
	goto O
P:
	cw = m.G1
	if cw == 2 {
		goto ae
	}
	s = L
	N = 16876885
af:
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	O = 0
ah:
	cK = m.G1
	am = 0
	if base.B2i32(cK == am)|base.B2i32(O == am) != 0 {
		goto ai
	}
	P = s
aj:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(O == 1) != 0 {
		goto ak
	}
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
an:
	ar = 1
	cZ = m.G1
	if cZ == ar {
		as = L
		at = ar
		goto e
	}
	goto Q
ae:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(al)))
	cC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	s = cB
	N = cC
	goto af
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ap
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = N
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	goto an
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	O = cJ
	goto ah
ai:
	m.StepsLeft = b - 1
	cL = Fn4091(m, s, N)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ao = s
		ap = 0
		goto g
	}
	P = cL
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4121(m, P)
	a = m.M
	b = m.StepsLeft
	an = 1
	cO = m.G1
	if cO == an {
		ao = P
		ap = an
		goto g
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	t = 0
	aF = 1000000000
	f = 32
	aG = int64(uint64(Q) >> (uint(f) % 64))
	R = 4294967295
	aH = Q & R
	aI = aF * aH
	aJ = int64(uint64(aI)>>(uint(f)%64)) + aF*aG
	aK = aH*t + aJ&R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q*t + t + t*aG + int64(uint64(aJ)>>(uint(f)%64)) + int64(uint64(aK)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = aI&R | aK<<(uint(f)%64)
	do = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	dp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 32
	aM = do + aL
	aN = -1
	if uint64(aM) < uint64(aL) {
		goto ao
	}
	aO = aM
ap:
	if dp != 0 {
		goto aq
	}
	aP = aO
ar:
	m.StepsLeft = b
	return aP
ao:
	aO = aN
	goto ap
aq:
	aP = aN
	goto ar
}
func Fn8130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bd, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, e, W, B int32
	var X, ap, Y, bo, bp, bq, br, bs, bt, bu, i, bv, bw, aq, j, bx int32
	var ar, p, by, bz, bA, bB, bC, q, bD, bE, bF, bG, bH, C, as, at int32
	var D, au, bI, bJ, bK, bL, bM, bN, bO, r, bP, bQ, Z, av, aw, bR int32
	var bS, ax, ay, bT, E, F, G, bU, az, bV, bW, f, bX, bY, aA, bZ int32
	var g, b0, aB, aC, aD, aE, b1, aa, aF, H, b2, b3, b4, b5, b6, I int32
	var J, K, L, b7, b8, b9, ca, cb, cc, s, cd, ce, cf, aG, cg, c int32
	var ch, aH, aI, ci, cj, aJ, ck, cl, aK, N, cm, cn, aL, ab, aM, co int32
	var cp, k, cq, aN, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, ac int32
	var ad, ae, af, aO, cB, cC, cD, cE, cF, cG, cH, aP, cI, cJ, aQ, ag int32
	var ah, aR, cK, cL, cM, aS, cN, ai, cO, aT, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, u, cY, cZ, c0, aU, c1, c2, O, c3, c4, c5, c6, c7 int32
	var P, c8, c9, da, db, d, l, v, aV, dc, dd, de, df, dg, dh, di int32
	var aj, dj, n, dk, dl, aW, aX, aY, Q, R, dm, ak, aZ, dn, a0, do int32
	var dp, dq, a1, dr, a2, S, T, ds, dt, al, du, a3, dv, dw, a4, a5 int32
	var a6, a7, dx, dy, dz, dA, dB, dC, U, dD, dE, dF, a8, dG, am, dH int32
	var a9, dI, ba, an, dJ, dK, V, dL, dM, dN, bb, bc, dO, dP, ao, dQ int32
	var dR, dS, w, x, y, z, dT, dU, dV, dW, dX, dY, o, dZ, d0, d1 int32
	_ = cP
	A = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	e = l0
	W = l1
	B = l2
	X = A
	ap = A
	Y = A
j:
	bo = m.G1
	if bo == 2 {
		goto k
	}
	i = A
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	j = ap
n:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(i == ar) != 0 {
		goto o
	}
	c = Y
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	N = X
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	k = N
t:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	am = e
x:
	dH = m.G1
	if dH == 0 {
		goto y
	}
	ba = am
	an = k
z:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	V = ba
B:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	dN = m.G1
	if dN == 0 {
		goto E
	}
	bb = V
	bc = an
F:
	dO = m.G1
	if dO == 0 {
		goto G
	}
	ao = bb
H:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	e = bi
	W = bn
	B = bj
	X = bk
	ap = bl
	Y = bm
	goto j
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = z
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	m.StepsLeft = b
	return 0
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	i = bu
	goto l
m:
	bw = m.G0
	aq = bw - 16
	m.G0 = aq
	j = aq
	goto n
o:
	p = 0
	by = m.G1
	if by == 2 {
		goto L
	}
	C = B
	as = p
	at = p
	D = p
	au = p
M:
	bI = m.G1
	if bI == 2 {
		goto N
	}
	r = p
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	E = as
	F = at
	G = au
Q:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(r == az) != 0 {
		goto R
	}
	f = C
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	g = E
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	H = D
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(r == 3) != 0 {
		goto Z
	}
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		w = e
		x = X
		y = Y
		z = 0
		goto a
	}
	c = aG
	goto p
L:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = bD
	as = bH
	at = bE
	D = bF
	au = bG
	goto M
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = L
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = G
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aG = 0
	goto d
N:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	r = bO
	goto O
P:
	bQ = m.G0
	Z = bQ - 16
	m.G0 = Z
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	if av != 0 {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aw
	bR = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	ax = bS
ad:
	ay = ax + 328
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = ay
	F = Z
	G = bT
	goto Q
ac:
	ax = av
	goto ad
R:
	m.StepsLeft = b - 1
	bV = Fn4475(m, G, C)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		I = C
		J = E
		K = D
		L = 0
		goto b
	}
	f = bV
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn4020(m, f, 18088272)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		I = f
		J = E
		K = D
		L = aA
		goto b
	}
	g = bY
	goto U
V:
	aB = *(*int32)(unsafe.Add(a, _consts[44]))
	if aB != 0 {
		aa = aB
		goto e
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aE == aC {
		aa = aC
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aa = b1
e:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aa
	aF = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	H = aF
	goto W
X:
	m.StepsLeft = b - 1
	Fn8880(m, g, f, H)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		I = f
		J = g
		K = H
		L = 2
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3802(m, g, G)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		I = f
		J = g
		K = H
		L = 3
		goto b
	}
	goto aa
ab:
	m.G0 = F + 16
	aG = f
	goto d
q:
	aH = *(*int32)(unsafe.Add(a, _consts[44]))
	if aH != 0 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	ci = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	aJ = cj
af:
	ck = *(*int32)(unsafe.Add(a, uint32(aJ+232)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+160))))
	aK = 3
	N = base.B2i32(cl&aK == aK)
	goto r
ae:
	aJ = aH
	goto af
s:
	if N != 0 {
		ba = e
		an = N
		goto z
	}
	cn = m.G0
	aL = 16
	ab = cn - aL
	m.G0 = ab
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aM
	co = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	cp = Fn8586(m, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aL
	k = base.B2i32(cp != 0)
	goto t
u:
	aN = 0
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	ac = c
	ad = e
	ae = W
	af = k
	aO = aN
ah:
	cB = m.G1
	if cB == 2 {
		goto ai
	}
	aP = aN
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	ai = aO
al:
	cO = m.G1
	aT = 0
	if base.B2i32(cO == aT)|base.B2i32(aP == aT) != 0 {
		goto am
	}
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
f:
	aU = 1
	c1 = m.G1
	if c1 == aU {
		w = e
		x = k
		y = c
		z = aU
		goto a
	}
	goto v
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ac = cw
	ad = cx
	ae = cy
	af = cz
	aO = cA
	goto ah
ap:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ai
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 20
	goto f
ai:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aP = cH
	goto aj
ak:
	cJ = m.G0
	aQ = 16
	ag = cJ - aQ
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	aR = ah + 8
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	cL = Fn8587(m, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah+80))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(cM+aQ)))
	cN = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cN | 2048
	ai = ag
	goto al
am:
	m.StepsLeft = b - 1
	cP = Fn8768(m, ac, 3281, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ap
	}
	goto an
ao:
	m.G0 = ai + 16
	goto f
w:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aq
	}
	d = c
	l = 18088272
	v = O
	aV = O
ar:
	dc = m.G1
	if dc == 2 {
		goto as
	}
	aj = O
at:
	dj = m.G1
	if dj != 0 {
		goto au
	}
	n = base.B2i32(d == 0)
av:
	dk = m.G1
	if dk == 0 {
		goto aw
	}
	aY = O
	Q = v
	R = n
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
az:
	dn = m.G1
	a0 = 0
	if base.B2i32(dn == a0)|base.B2i32(aj == a0) != 0 {
		goto aA
	}
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
aD:
	dq = m.G1
	if dq == 0 {
		goto aE
	}
	S = Q
	T = R
c:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	al = l
aG:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aj == 1) != 0 {
		goto aH
	}
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		w = e
		x = k
		y = c
		z = 2
		goto a
	}
	am = a8
	goto x
aq:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	da = *(*int32)(unsafe.Add(a, uint32(P)+8))
	db = *(*int32)(unsafe.Add(a, uint32(P)+12))
	d = c8
	l = c9
	v = db
	aV = da
	goto ar
h:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a7
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a5
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a8 = 0
	goto g
as:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aj = di
	goto at
au:
	n = aV
	goto av
aw:
	if n != 0 {
		S = v
		T = n
		goto c
	}
	if d&3 != 0 {
		S = v
		T = n
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if dl&31 != 12 {
		S = v
		T = n
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = aW & -2
	aY = aX
	Q = aW
	R = aX
	goto ax
ay:
	ak = aY
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == ak {
		goto aD
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aZ != 0 {
		ak = aZ
		goto aK
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4018(m, R, l)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		a4 = l
		a5 = Q
		a6 = R
		a7 = 0
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	a1 = d + 20
	if Q&1 != 0 {
		goto aL
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dr
aM:
	a8 = a2
	goto g
aL:
	a2 = a1
	goto aM
aF:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	al = dt
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4019(m, d, al)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dv = m.G1
	if dv == a3 {
		a4 = al
		a5 = S
		a6 = T
		a7 = a3
		goto h
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(am+236)))
	dI = base.B2i32(a9 == 0)
	if a9 == 0 {
		bb = dI
		bc = k
		goto F
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return c
A:
	dK = *(*int32)(unsafe.Add(a, _consts[96]))
	V = dK
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, V, 16903625, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		w = V
		x = an
		y = c
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	dP = *(*int32)(unsafe.Add(a, _consts[96]))
	ao = dP
	goto H
I:
	m.StepsLeft = b - 1
	Fn3992(m, ao, 16977672, j)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		w = ao
		x = bc
		y = c
		z = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ba, bb, bc, bd, be, y, bf, bg, bh, bi, z, o, an, ao, bj int32
	var bk, bl, bm, bn, bo, bp, i, bq, br, X, j, c, bs, ap, A, bt int32
	var bu, bv, bw, bx, B, by, bz, bA, bB, d, k, p, aq, bC, bD, bE int32
	var bF, bG, bH, bI, Y, bJ, l, bK, bL, ar, as, at, C, D, bM, Z int32
	var au, bN, av, bO, bP, bQ, aw, bR, ax, E, F, bS, bT, aa, bU, ay int32
	var bV, bW, az, aA, aB, aC, bX, bY, bZ, b0, b1, b2, G, b3, b4, b5 int32
	var aD, b6, e, b7, H, b8, I, b9, J, ca, cb, cc, cd, ce, ab, cf int32
	var cg, ch, q, aE, aF, ci, cj, ck, cl, cm, cn, co, r, cp, cq, aG int32
	var aH, f, aI, s, cr, cs, ct, aJ, cu, cv, ac, cw, K, cx, t, cy int32
	var cz, aK, cA, L, cB, aL, cC, N, cD, cE, cF, ad, cG, ae, cH, cI int32
	var cJ, O, P, Q, cK, cL, cM, cN, cO, cP, af, cQ, cR, cS, aM, aN int32
	var cT, aO, cU, cV, n, cW, aP, cX, cY, cZ, c0, c1, aQ, c2, c3, R int32
	var aR, c4, ag, c5, c6, c7, c8, c9, da, db, dc, aS, dd, de, ah, df int32
	var aT, dg, dh, ai, di, dj, dk, dl, dm, dn, aU, do, dp, dq, aV, dr int32
	var g, ds, dt, du, dv, S, dw, aW, dx, dy, dz, dA, dB, aX, dC, dD int32
	var h, aY, dE, dF, dG, dH, dI, dJ, dK, aZ, dL, dM, aj, dN, dO, ak int32
	var dP, a0, a1, dQ, dR, a2, a3, dS, dT, dU, dV, dW, dX, dY, a4, dZ int32
	var d0, d1, a5, d2, a6, a7, T, d3, d4, a8, a9, al, U, d5, d6, d7 int32
	var am, d8, d9, ea, u, v, w, x, eb, ec, ed, ee, ef, eg, V, eh int32
	var ei, ej int32
	W = 0
	ba = m.G1
	if ba == 2 {
		goto m
	}
	z = l0
	o = l1
	an = W
	ao = W
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	i = W
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	j = an
	c = ao
r:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(i == ap) != 0 {
		goto s
	}
	e = z
t:
	b7 = m.G1
	if b7 != 0 {
		goto u
	}
	H = base.B2i32(o == 2)
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	I = H
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	aO = I
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	n = aO
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	g = j
D:
	ds = m.G1
	if ds == 0 {
		goto E
	}
	S = n
F:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	a6 = g
H:
	a7 = S
	T = a6
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	al = a7
	U = T
d:
	d5 = m.G1
	if d5 == 0 {
		goto K
	}
	am = e
L:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = bf
	o = bi
	an = bg
	ao = bh
	goto n
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = x
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto p
q:
	br = m.G0
	X = br - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = o
	j = 2
	c = X
	goto r
s:
	A = 0
	bt = m.G1
	if bt == 2 {
		goto P
	}
	d = z
	k = 18088272
	p = A
	aq = A
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	Y = A
S:
	bJ = m.G1
	if bJ != 0 {
		goto T
	}
	l = base.B2i32(d == 0)
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
	at = A
	C = p
	D = l
W:
	bM = m.G1
	if bM == 0 {
		goto X
	}
Y:
	bN = m.G1
	av = 0
	if base.B2i32(bN == av)|base.B2i32(Y == av) != 0 {
		goto Z
	}
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	E = C
	F = D
c:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	aa = k
af:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		u = z
		v = o
		w = j
		x = 0
		goto a
	}
	e = aD
	goto t
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d = by
	k = bz
	p = bB
	aq = bA
	goto Q
f:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aC
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aA
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aD = 0
	goto e
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = bI
	goto S
T:
	l = aq
	goto U
V:
	if l != 0 {
		E = p
		F = l
		goto c
	}
	if d&3 != 0 {
		E = p
		F = l
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if bL&31 != 12 {
		E = p
		F = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = ar & -2
	at = as
	C = ar
	D = as
	goto W
X:
	Z = at
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == Z {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if au != 0 {
		Z = au
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4018(m, D, k)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		az = k
		aA = C
		aB = D
		aC = 0
		goto f
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aw = d + 20
	if C&1 != 0 {
		goto ak
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bR
al:
	aD = ax
	goto e
ak:
	ax = aw
	goto al
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = bT
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4019(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bV = m.G1
	if bV == ay {
		az = aa
		aA = E
		aB = F
		aC = ay
		goto f
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	H = o
	goto v
w:
	if H != 0 {
		a7 = H
		T = j
		goto I
	}
	I = c + 12
	goto x
y:
	J = 0
	ca = m.G1
	if ca == 2 {
		goto am
	}
	q = I
	aE = J
	aF = J
an:
	ci = m.G1
	if ci == 2 {
		goto ao
	}
	r = J
ap:
	cp = m.G1
	if cp == 0 {
		goto aq
	}
	f = aE
	aI = J
	s = aF
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
at:
	ct = m.G1
	aJ = 0
	if base.B2i32(ct == aJ)|base.B2i32(r == aJ) != 0 {
		goto au
	}
	ac = f
av:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	K = ac
ay:
	cx = m.G1
	if cx != 0 {
		goto az
	}
	t = s + 12
aA:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(r == 1) != 0 {
		goto aB
	}
	L = K
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	N = L
aE:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(r == 2) != 0 {
		goto aF
	}
aG:
	cF = m.G1
	if cF == 0 {
		goto aH
	}
	ad = N
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	ae = ad
aK:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(r == 3) != 0 {
		goto aL
	}
aM:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = 1
	cT = m.G1
	if cT == aN {
		u = e
		v = I
		w = j
		x = aN
		goto a
	}
	aO = aM
	goto z
am:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	q = cf
	aE = cg
	aF = ch
	goto an
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = Q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(af))) = O
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = s
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	aM = 0
	goto g
ao:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	r = co
	goto ap
aq:
	cq = m.G0
	aG = cq - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	f = aH
	aI = base.B2i32(aH == 0)
	s = aG
	goto ar
as:
	if aI != 0 {
		goto h
	}
	if f&3 != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs&31 == 5 {
		K = f
		goto ay
	}
h:
	goto at
au:
	m.StepsLeft = b - 1
	cu = Fn6093(m, f, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		O = q
		P = f
		Q = 0
		goto b
	}
	ac = cu
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	goto ax
az:
	t = q
	goto aA
aB:
	m.StepsLeft = b - 1
	cz = Fn7613(m, K, t)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cA = m.G1
	if cA == aK {
		O = t
		P = K
		Q = aK
		goto b
	}
	L = cz
	goto aC
aD:
	if L != 0 {
		ad = L
		goto aI
	}
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cC != 0 {
		ae = aL
		goto aK
	}
	N = aL
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3992(m, N, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		O = t
		P = N
		Q = 2
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = s + 16
	aM = ad
	goto g
aL:
	m.StepsLeft = b - 1
	Fn3992(m, ae, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		O = t
		P = ae
		Q = 3
		goto b
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = cV
	goto B
C:
	aP = 0
	cX = m.G1
	if cX == 2 {
		goto aO
	}
	R = n
	aR = aP
aP:
	c4 = m.G1
	if c4 != 0 {
		goto aQ
	}
	ag = 0
aR:
	c5 = m.G1
	c6 = m.G1
	if c6 == 2 {
		goto aS
	}
	aS = aP
aT:
	if base.B2i32(c5 == 0)|base.B2i32(aS == 0) != 0 {
		goto aU
	}
	ah = R
aV:
	df = m.G1
	if df == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dr = m.G1
	if dr == 1 {
		u = e
		v = n
		w = j
		x = 2
		goto a
	}
	g = aV
	goto D
aX:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = R
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ag
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	aV = 0
	goto i
aO:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	R = c2
	aR = c3
	goto aP
aQ:
	ag = aR
	goto aR
aS:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aS = dc
	goto aT
aU:
	m.StepsLeft = b - 1
	dd = Fn3567(m, R)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aX
	}
	ah = dd
	goto aV
aW:
	if ah < 0 {
		ai = ag
		goto j
	}
	aT = ah & 16777215
	dg = *(*int32)(unsafe.Add(a, _consts[7]))
	if dg <= aT {
		ai = 0
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[8])))
	ai = dh
j:
	aV = ai
	goto i
E:
	dt = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dt != 1 {
		al = n
		U = g
		goto d
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if du&1 != 0 {
		al = n
		U = g
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = dv
	goto F
G:
	aW = 0
	dx = m.G1
	if dx == 2 {
		goto aY
	}
	h = S
	aY = aW
aZ:
	dE = m.G1
	if dE == 2 {
		goto a0
	}
	aZ = aW
a1:
	dL = m.G1
	if dL == 0 {
		goto a2
	}
	aj = aY
a3:
	dN = m.G1
	if dN == 0 {
		goto a4
	}
	ak = aj
a5:
	dP = m.G1
	a0 = 0
	if base.B2i32(dP == a0)|base.B2i32(aZ == a0) != 0 {
		goto a6
	}
	a2 = h
a7:
	a3 = a2
a8:
	dS = m.G1
	if dS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d2 = m.G1
	if d2 == 1 {
		u = e
		v = S
		w = g
		x = 3
		goto a
	}
	a6 = a5
	goto H
aY:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aX)))
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h = dC
	aY = dD
	goto aZ
ba:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = h
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ak
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	a5 = 0
	goto k
a0:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aZ = dK
	goto a1
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = base.B2i32(dM&18432 == 2048)
	goto a3
a4:
	if aj != 0 {
		a3 = h
		goto a8
	}
	m.StepsLeft = b - 1
	dO = Fn6056(m, h)
	a = m.M
	b = m.StepsLeft
	ak = dO
	goto a5
a6:
	a1 = 1
	m.StepsLeft = b - 1
	dQ = Fn7531(m, ak, h, a1)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == a1 {
		goto ba
	}
	a2 = dQ
	goto a7
a9:
	a5 = a3
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(e+252))) = T
	d4 = *(*int32)(unsafe.Add(a, uint32(e+236)))
	if d4 == 0 {
		goto l
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	if a8&8 == 0 {
		goto l
	}
	a9 = 3
	if a8&a9 != a9 {
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return T
K:
	d6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	am = d7
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, am, 16961645, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		u = am
		v = al
		w = U
		x = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bb, bc, bd, be, bf, P, bg, bh, bi, bj, Q, d, az, ad, bk int32
	var bl, bm, bn, bo, bp, bq, g, br, bs, aA, c, bt, aB, q, bu, bv int32
	var bw, bx, by, r, bz, bA, bB, bC, bD, e, s, t, aC, aD, bE, bF int32
	var bG, bH, bI, bJ, bK, R, bL, bM, aE, h, u, bN, bO, aF, aG, ae int32
	var v, w, bP, S, af, ag, bQ, aH, bR, bS, aI, bT, aJ, bU, T, bV int32
	var x, y, z, bW, aK, bX, bY, aL, aM, aN, bZ, b0, b1, ah, b2, b3 int32
	var b4, ai, aj, ak, al, b5, b6, b7, b8, b9, ca, A, cb, cc, cd, aO int32
	var ce, i, cf, am, cg, ch, ci, U, aP, cj, V, ck, cl, aQ, cm, an int32
	var cn, ao, W, co, B, cp, cq, cr, cs, ct, C, cu, cv, cw, cx, cy int32
	var f, D, E, aR, aS, cz, cA, cB, cC, cD, cE, cF, X, cG, cH, aT int32
	var j, F, cI, cJ, aU, aV, ap, G, H, cK, Y, aq, ar, cL, aW, cM int32
	var cN, aX, cO, aY, cP, Z, cQ, I, J, K, cR, aZ, cS, cT, a0, a1 int32
	var a2, cU, cV, cW, as, cX, cY, cZ, at, au, av, aw, c0, c1, c2, c3 int32
	var c4, c5, L, c6, c7, c8, a3, c9, ax, da, N, k, O, db, dc, dd int32
	var de, df, dg, ay, dh, di, dj, dk, dl, dm, dn, do, aa, dp, dq, dr int32
	var ds, dt, du, dv, dw, a4, a5, dx, dy, a6, dz, dA, dB, dC, dD, dE int32
	var a7, dF, dG, dH, dI, dJ, a8, dK, a9, ba, dL, l, n, o, p, dM int32
	var dN, dO, dP, dQ, dR, ab, dS, dT, dU int32
	var dV, dW, dX int64
	ac = 0
	bb = m.G1
	if bb == 2 {
		goto j
	}
	Q = l0
	d = l1
	az = ac
	ad = ac
k:
	bk = m.G1
	if bk == 2 {
		goto l
	}
	g = ac
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	c = az
o:
	bt = m.G1
	aB = 0
	if base.B2i32(bt == aB)|base.B2i32(g == aB) != 0 {
		goto p
	}
	i = ad
q:
	cf = m.G1
	if cf != 0 {
		goto r
	}
	am = base.B2i32(d == 0)
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	V = am
u:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	an = d
w:
	cn = m.G1
	if cn == 0 {
		ba = an
		goto x
	}
	ao = V
	W = an
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ax = W
A:
	da = m.G1
	if da == 0 {
		goto B
	}
	N = ao
	k = ax
	O = i
C:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	dd = m.G1
	if dd == 0 {
		goto F
	}
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	ay = N
I:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	a9 = k
K:
	ba = a9
x:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	bh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = bg
	d = bj
	az = bh
	ad = bi
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = p
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = o
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	m.StepsLeft = b
	return 0
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto m
n:
	bs = m.G0
	aA = bs - 32
	m.G0 = aA
	c = aA
	goto o
p:
	q = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	e = Q
	s = q
	t = q
	aC = q
	aD = q
N:
	bE = m.G1
	if bE == 2 {
		goto O
	}
	R = q
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	h = aC
	u = aD
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	ae = s
	v = t
	w = h
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	ag = ae
V:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(R == aH) != 0 {
		goto W
	}
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	aI = ag
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	x = aI
	y = v
	z = w
b:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(R == 1) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	aL = x
	aM = y
	aN = z
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	ah = aL
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(R == 2) != 0 {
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
g:
	ce = m.G1
	if ce == 1 {
		l = Q
		n = d
		o = ad
		p = 0
		goto a
	}
	i = aO
	goto q
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = bz
	s = bA
	t = bD
	aC = bB
	aD = bC
	goto N
c:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = al
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aj
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aO = 0
	goto g
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	R = bK
	goto P
Q:
	bM = m.G0
	aE = bM - 16
	m.G0 = aE
	h = base.B2i32(e == 0)
	u = aE
	goto R
S:
	if h != 0 {
		x = s
		y = t
		z = h
		goto b
	}
	if e&3 != 0 {
		x = s
		y = t
		z = h
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO&31 != 12 {
		x = s
		y = t
		z = h
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aG = aF & -2
	ae = aG
	v = aF
	w = aG
	goto T
U:
	S = ae
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 18084720 {
		aI = S
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if af != 0 {
		S = af
		goto ak
	}
	ag = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn4018(m, w, 18084720)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ai = ag
		aj = v
		ak = w
		al = 0
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aJ = e + 20
	if v&1 == 0 {
		goto al
	}
	T = aJ
am:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(T+28))))
	if bV&14336 == 6144 {
		aL = T
		aM = v
		aN = w
		goto ae
	}
	m.G0 = u + 16
	aO = T
	goto g
al:
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	T = bU
	goto am
ab:
	m.StepsLeft = b - 1
	Fn4019(m, e, 16877133)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bX = m.G1
	if bX == aK {
		ai = x
		aj = y
		ak = z
		al = aK
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	b1 = Fn6056(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	ah = b0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3992(m, ah, 16995125, u)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ai = ah
		aj = aM
		ak = aN
		al = 2
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = Q
	goto s
t:
	if am != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch&31 != 12 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = ci & -2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 18084720 {
		ao = U
		W = d
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aP != 0 {
		U = aP
		goto an
	}
d:
	cj = *(*int32)(unsafe.Add(a, _consts[97]))
	V = cj
	goto u
v:
	m.StepsLeft = b - 1
	cl = Fn8296(m, V, i, d, -1)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cm = m.G1
	if cm == aQ {
		l = V
		n = d
		o = i
		p = aQ
		goto a
	}
	an = cl
	goto w
z:
	B = 0
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	f = W
	D = B
	E = B
	aR = B
	aS = B
ap:
	cz = m.G1
	if cz == 2 {
		goto aq
	}
	X = B
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	j = aR
	F = aS
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	ap = D
	G = E
	H = j
av:
	cK = m.G1
	if cK == 0 {
		goto aw
	}
	ar = ap
ax:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(X == aW) != 0 {
		goto ay
	}
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	aX = ar
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	I = aX
	J = G
	K = H
e:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
	a0 = I
	a1 = J
	a2 = K
aG:
	cU = m.G1
	if cU == 0 {
		goto aH
	}
	as = a0
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(X == 2) != 0 {
		goto aJ
	}
aK:
	cZ = m.G1
	if cZ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c9 = m.G1
	if c9 == 1 {
		l = ao
		n = W
		o = i
		p = 2
		goto a
	}
	ax = a3
	goto A
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f = cu
	D = cv
	E = cy
	aR = cw
	aS = cx
	goto ap
f:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aw
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = au
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	a3 = 0
	goto h
aq:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	X = cF
	goto ar
as:
	cH = m.G0
	aT = cH - 16
	m.G0 = aT
	j = base.B2i32(f == 0)
	F = aT
	goto at
au:
	if j != 0 {
		I = D
		J = E
		K = j
		goto e
	}
	if f&3 != 0 {
		I = D
		J = E
		K = j
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ&31 != 12 {
		I = D
		J = E
		K = j
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aV = aU & -2
	ap = aV
	G = aU
	H = aV
	goto av
aw:
	Y = ap
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 18084720 {
		aX = Y
		goto aB
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aq != 0 {
		Y = aq
		goto aM
	}
	ar = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4018(m, H, 18084720)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		at = ar
		au = G
		av = H
		aw = 0
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aY = f + 20
	if G&1 == 0 {
		goto aN
	}
	Z = aY
aO:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z+28))))
	if cQ&14336 == 6144 {
		a0 = Z
		a1 = G
		a2 = H
		goto aG
	}
	m.G0 = F + 16
	a3 = Z
	goto h
aN:
	cP = *(*int32)(unsafe.Add(a, uint32(aY)))
	Z = cP
	goto aO
aD:
	m.StepsLeft = b - 1
	Fn4019(m, f, 16877133)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cS = m.G1
	if cS == aZ {
		at = I
		au = J
		av = K
		aw = aZ
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	cW = Fn6056(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F))) = cW
	as = cV
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3992(m, as, 16995125, F)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		at = as
		au = a1
		av = a2
		aw = 2
		goto f
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dV = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dW
	N = c + 24
	k = c + 16
	O = c + 8
	goto C
D:
	m.StepsLeft = b - 1
	Fn8233(m, N, k, O)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		l = N
		n = k
		o = O
		p = 3
		goto a
	}
	goto E
F:
	dX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = dX
	goto G
H:
	m.StepsLeft = b - 1
	df = Fn8289(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = N
		n = k
		o = O
		p = 4
		goto a
	}
	ay = df
	goto I
J:
	di = m.G1
	if di == 2 {
		goto aP
	}
	aa = ay
aQ:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	a4 = 0
aS:
	if base.B2i32(dp == 0)|base.B2i32(a4 == 0) != 0 {
		goto aT
	}
	a6 = aa
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dK = m.G1
	if dK == 1 {
		l = ay
		n = k
		o = O
		p = 5
		goto a
	}
	a9 = a8
	goto K
aP:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aa = do
	goto aQ
aW:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a7
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aa
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a7
	a8 = 0
	goto i
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a4 = dw
	goto aS
aT:
	a5 = 1
	m.StepsLeft = b - 1
	dx = Fn6110(m, aa, a5)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == a5 {
		goto aW
	}
	a6 = dx
	goto aU
aV:
	a8 = a6
	goto i
L:
	m.G0 = c + 32
	m.StepsLeft = b
	return ba
}
func Fn8592(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aq, ar, as, at, au, j, av, aw, ax, ay, k, O, P, Q, az int32
	var aA, aB, aC, aD, aE, aF, l, aG, aH, R, c, S, T, n, aI, U int32
	var aJ, A, aK, aL, g, aM, V, o, W, X, Y, Z, aN, aO, aa, B int32
	var aP, ab, ac, ad, ae, e, p, aQ, af, aR, C, D, aS, ag, aT, q int32
	var aU, ah, d, E, aV, ai, r, s, aW, t, aX, F, G, aY, aj, aZ int32
	var u, a0, a1, a2, a3, a4, a5, a6, a7, H, a8, a9, ba, bb, bc, bd int32
	var be, bf, ak, bg, bh, bi, bj, bk, bl, bm, al, bn, bo, bp, bq, br int32
	var bs, v, bt, bu, bv, f, am, an, h, w, ao, ap, x, y, bw, I int32
	var bx, J, K, L, N, by, bz, bA, bB, bC, bD, z, bE, bF, bG int32
	var bH int64
	i = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	k = l0
	O = i
	P = i
	Q = i
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	l = i
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	R = P
m:
	c = k
	S = O
	T = R
	n = Q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = m.G1
	if aI == 0 {
		goto o
	}
	e = S
	p = T
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	D = p
r:
	aS = m.G1
	ag = 0
	if base.B2i32(aS == ag)|base.B2i32(l == ag) != 0 {
		goto s
	}
t:
	q = D
b:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	d = e
	E = q
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	r = E
	s = n
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	t = s
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	G = t
B:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
D:
	u = G
f:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	v = u
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	ao = d
	ap = v
I:
	x = ao
	y = ap
c:
	bw = m.G1
	if bw == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = av
	O = aw
	P = ay
	Q = ax
	goto i
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = N
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = L
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	m.StepsLeft = b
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
	aH = base.B2i32(uint32(k) < 2)
	if uint32(k) < 2 {
		goto a
	}
	R = aH
	goto m
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U | 256
	aJ = m.G0
	A = aJ - 16
	m.G0 = A
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	if aK == 0 {
		goto K
	}
L:
	g = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bH = *(*int64)(unsafe.Add(a, uint32(g+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	V = base.I32_wrap_i64(int64(uint64(bH*base.I64_extend_i32_u(c-aM)) >> 48))
	o = int32(1) << (uint(V) % 32)
	W = g + int32(uint32(V)>>5)<<2
	X = W + 1340
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if o&Y != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(o) | int64(Y))
	Z = g + 28
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aO = aN | 16
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aO)
	aa = *(*int32)(unsafe.Add(a, uint32(g+36)))
	B = aa + 512
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aP + 1
	ab = W + 1596
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac&o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac & int32(int64(o)^int64(int32(-1)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aa+512))) = ad - 1
e:
	m.G0 = A + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = ae
	p = base.B2i32(ae == 0)
	goto p
K:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aL
	goto L
q:
	if p != 0 {
		q = p
		goto b
	}
	af = e & 3
	if af != 0 {
		q = af
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	C = aR & 1
	if C != 0 {
		q = C
		goto b
	}
	D = C
	goto r
s:
	m.StepsLeft = b - 1
	Fn4466(m, c, e)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		J = e
		K = D
		L = n
		N = 0
		goto d
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = ah
	E = base.B2i32(ah == 2)
	goto v
w:
	if E != 0 {
		x = d
		y = n
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	r = ai
	s = ai & 256
	goto x
y:
	if s != 0 {
		v = s
		goto G
	}
	t = base.B2i32(d == 0)
	goto z
A:
	if t != 0 {
		u = t
		goto f
	}
	F = r & 2048
	if F|d&3 != 0 {
		u = F
		goto f
	}
	G = F
	goto B
C:
	m.StepsLeft = b - 1
	Fn8430(m, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aZ = m.G1
	if aZ == aj {
		J = d
		K = r
		L = G
		N = aj
		goto d
	}
	goto D
E:
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	H = d
N:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ak = 0
P:
	if base.B2i32(a8 == 0)|base.B2i32(ak == 0) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G1
	if bs == 1 {
		J = d
		K = r
		L = u
		N = 2
		goto d
	}
	goto F
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	H = a7
	goto N
S:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + al
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = H
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + al
	goto g
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = bf
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6629(m, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto S
	}
	goto R
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bu&16 != 0 {
		x = d
		y = v
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	f = bv
	am = v
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = f | 1048576
	if an == f {
		x = f
		y = am
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == h {
		goto U
	}
	w = h
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if f != h {
		f = h
		am = w
		goto T
	}
	ao = h
	ap = w
	goto I
U:
	w = an
	goto V
J:
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bx = base.B2i32(1 < uint32(I))
	if 1 < uint32(I) {
		c = I
		S = x
		T = bx
		n = y
		goto n
	}
	goto a
	goto a
}
func Fn8635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aA, aB, aC, aD, aE, c, aF, aG, aH, aI, aJ, aK, aL, aM, e int32
	var l, h, I, U, J, V, W, aN, aO, aP, aQ, aR, aS, aT, n, aU int32
	var X, Y, f, K, i, aV, Z, aW, aX, o, aY, L, aZ, aa, a0, p int32
	var a1, ab, ac, a2, s, g, q, a3, t, a4, r, a5, a6, a7, a8, a9 int32
	var u, ba, bb, bc, bd, v, ad, ae, af, be, bf, bg, bh, bi, bj, bk int32
	var ag, bl, bm, N, ah, ai, aj, ak, al, bn, w, bo, am, x, an, y int32
	var bp, ao, bq, ap, aq, ar, as, at, br, O, P, bs, au, bt, bu, bv int32
	var bw, bx, by, bz, bA, z, bB, bC, bD, av, bE, Q, bF, bG, bH, R int32
	var bI, bJ, S, bK, bL, bM, A, bN, bO, B, bP, bQ, T, bR, aw, bS int32
	var ax, ay, bT, az, j, bU, C, D, E, F, G, H, bV, bW, bX, bY int32
	var bZ, b0, d, b1, b2, b3 int32
	k = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	e = l0
	l = l1
	h = l2
	I = l3
	U = k
	J = k
	V = k
	W = k
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	n = k
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	f = U
	K = V
	i = W
l:
	aV = m.G1
	Z = 0
	if base.B2i32(aV == Z)|base.B2i32(n == Z) != 0 {
		goto m
	}
	o = K
n:
	aY = m.G1
	if aY != 0 {
		goto o
	}
	L = base.B2i32(o == 0)
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	p = L
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	s = h
	g = f
	q = o
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	t = s
v:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	Q = t
y:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	R = Q
A:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	S = e
C:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	A = g
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	ax = A
	ay = q
G:
	bT = m.G1
	if bT != 0 {
		goto H
	}
	az = ay
I:
	j = az
a:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 32
	aE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aF
	l = aM
	h = aG
	I = aH
	U = aI
	J = aJ
	V = aK
	W = aL
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = H
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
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
	n = aT
	goto j
k:
	X = m.G0
	Y = X - 16
	m.G0 = Y
	f = 0
	K = X
	i = Y
	goto l
m:
	m.StepsLeft = b - 1
	aW = Fn8617(m, e, l, h)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		C = e
		D = h
		E = f
		F = J
		G = K
		H = 0
		goto b
	}
	o = aW
	goto n
o:
	L = J
	goto p
q:
	if L != 0 {
		j = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aa == 0 {
		j = f
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	p = a0&15 - 7
	goto r
s:
	switch p {
	case 0:
		j = f
		goto a
	default:
		ax = f
		ay = o
		goto G
	case 4:
	}
	ab = i + 12
	if h != 0 {
		goto K
	}
	ac = ab
L:
	a2 = *(*int32)(unsafe.Add(a, _consts[44]))
	s = a2
	g = ac
	q = ab
	goto t
K:
	ac = h
	goto L
u:
	if s != 0 {
		Q = s
		goto y
	}
	t = i + 8
	goto v
w:
	r = 0
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	v = t
	ad = r
	ae = r
	af = r
N:
	be = m.G1
	if be == 2 {
		goto O
	}
	ag = r
P:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	am = r
	x = ad
	an = ae
	y = af
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
	P = an
T:
	bs = m.G1
	au = 0
	if base.B2i32(bs == au)|base.B2i32(ag == au) != 0 {
		goto U
	}
c:
	bu = m.G1
	if bu == 0 {
		goto V
	}
d:
	av = 1
	bE = m.G1
	if bE == av {
		C = e
		D = t
		E = g
		F = p
		G = q
		H = av
		goto b
	}
	goto x
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = ba
	ad = bd
	ae = bb
	af = bc
	goto N
W:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	goto d
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ag = bk
	goto P
Q:
	bm = m.G0
	N = bm - 16
	m.G0 = N
	ah = *(*int32)(unsafe.Add(a, _consts[47]))
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	if ai != 0 {
		w = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if al == ak {
		w = ak
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(al+12)))
	w = bn
e:
	bo = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	am = base.B2i32(w != bo)
	x = N
	an = w
	y = ah
	goto R
S:
	if am == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, _consts[44]))
	if aq != 0 {
		O = aq
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if at == as {
		O = as
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(at+12)))
	O = br
f:
	P = O
	goto T
X:
	ao = y + 48
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bq + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	goto c
U:
	m.StepsLeft = b - 1
	Fn9085(m, P, y, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto W
	}
	goto c
V:
	m.G0 = x + 16
	goto d
z:
	m.StepsLeft = b - 1
	bG = Fn8714(m, e, l, I, g)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		C = e
		D = Q
		E = g
		F = p
		G = q
		H = 2
		goto b
	}
	R = bG
	goto A
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	S = bJ
	goto C
D:
	m.StepsLeft = b - 1
	bL = Fn8713(m, S, l, R)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		C = S
		D = R
		E = g
		F = p
		G = q
		H = 3
		goto b
	}
	A = bL
	goto E
F:
	bO = *(*int32)(unsafe.Add(a, _consts[44]))
	if bO != 0 {
		j = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	bP = *(*int32)(unsafe.Add(a, uint32(B+184)))
	bQ = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if bP == bQ {
	}
	T = B + 48
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	aw = bR - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aw
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aw
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if bS == 0 {
		goto Y
	}
Z:
	j = A
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(B+44))) = 0
	goto Z
H:
	az = ax
	goto I
J:
	m.G0 = i + 16
	m.StepsLeft = b
	return j
}
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Q, R, S, T, U, V, W, y, X, Y, r, l, Z, aa, z int32
	var A, n, h, B, C, ab, s, t, ac, ad, u, ae, D, o, E, v int32
	var af, ag, w, p, ah, F, ai, G, aj, x, ak, H, f, j, al, I int32
	var am, an, q, ao, J, ap, aq, e, g, K, ar, k, L, i, as, N int32
	var d, at, O, P, au, av, aw, ax, ay, az, aA int32
	c = 0
	Q = m.G1
	if Q == 2 {
		goto i
	}
	y = c
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(y == O) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = P
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	m.StepsLeft = b
	return 0
i:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	y = W
	goto j
k:
	Y = m.G0
	r = Y - 16
	m.G0 = r
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	z = Z + aa<<2
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if uint32(z) <= uint32(A) {
		d = c
		goto a
	}
	n = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(n+16)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&128 == 0 {
		goto r
	}
	C = n + 28
	if uint32(C) < uint32(z) {
		n = C
		goto q
	}
	d = c
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return d
r:
	ab = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ab != l0 {
		d = c
		goto a
	}
	if B&2 == 0 {
		goto s
	}
	D = h
t:
	o = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if o == 0 {
		d = c
		goto a
	}
	if o&3 != 0 {
		d = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if E&31 != 26 {
		d = c
		goto a
	}
	switch int32(uint32(E)>>12)&31 - 1 {
	case 0:
	case 1:
		goto u
	default:
		d = c
		goto a
	}
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ag&2 == 0 {
		goto v
	}
	H = h
w:
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if j == f {
		e = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	switch int32(uint32(al)>>12)&31 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		e = f
	case 5:
		goto z
	}
b:
	g = e
d:
	if g == 0 {
		goto l
	}
	K = g + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ar&32 == 0 {
		i = K
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	i = k + 4
c:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == as {
		goto A
	}
	N = 0
B:
	d = N
	goto a
s:
	s = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if t == 0 {
		goto h
	}
	if t&3 != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac&127007 == 4122 {
		goto f
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(s-4)))
	u = ad & -4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ae&2 == 0 {
		s = u
		goto C
	}
	D = u
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if v == 0 {
		d = c
		goto a
	}
	if v&3 != 0 {
		d = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af&127007 != 4122 {
		d = c
		goto a
	}
	goto f
v:
	w = h
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if p == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	switch int32(uint32(ah)>>12)&31 - 1 {
	case 0:
		e = p
		goto b
	default:
	case 5:
		goto E
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(w-4)))
	x = aj & -4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak&2 == 0 {
		w = x
		goto D
	}
	H = x
	goto w
E:
	F = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ai&15 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if G != 0 {
		e = G
		goto b
	}
	goto e
y:
	q = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if q == 0 {
		e = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	switch int32(uint32(ao)>>12)&31 - 1 {
	case 0:
		goto F
	default:
		e = f
		goto b
	case 5:
		goto G
	}
x:
	g = j
	goto d
z:
	I = *(*int32)(unsafe.Add(a, uint32(j+8)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am&15 != 0 {
		e = f
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(I+12)))
	g = an
	goto d
F:
	e = q
	goto b
G:
	J = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ap&15 != 0 {
		e = f
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J+12)))
	g = aq
	goto d
g:
	switch k {
	case 0:
		i = 18723972
		goto c
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if k&1 != 0 {
		goto J
	}
	L = 18725468
K:
	i = L
	goto c
I:
	i = 18723968
	goto c
H:
	i = 18723964
	goto c
J:
	L = 18723900
	goto K
A:
	N = g
	goto B
m:
	P = 0
	m.StepsLeft = b - 1
	Fn4012(m, 16882387, P)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto p
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, F, g, G, H int32
	var I, al, am, an, ao, ap, aq, ar, l, as, at, t, u, J, au, av int32
	var n, v, w, h, aw, x, ax, ay, i, az, K, y, aA, aB, e, L int32
	var aC, N, aD, o, p, c, aE, aF, O, aG, aH, P, z, aI, q, aJ int32
	var aK, Q, aL, aM, aN, aO, aP, R, aQ, aR, r, S, aS, aT, aU, aV int32
	var aW, aX, aY, T, aZ, a0, A, a1, U, a2, a3, V, a4, a5, a6, a7 int32
	var a8, a9, ba, W, bb, bc, bd, X, Y, be, B, bf, s, bg, Z, bh int32
	var bi, aa, d, bj, C, D, E, bk, bl, bm, bn, bo, bp, j, bq, br int32
	var bs int32
	k = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	F = l0
	g = l1
	G = k
	H = k
	I = k
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	l = k
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	n = F
	v = G
	w = H
	h = I
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	p = n
	c = v
l:
	aE = m.G1
	if aE|p != 0 {
		goto m
	}
	z = g >> 1
n:
	aI = m.G1
	if aI != 0 {
		goto o
	}
	q = z + 1
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
r:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	B = c
t:
	bf = m.G1
	if bf == 0 {
		d = B
		goto a
	}
	s = B
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	aa = s
w:
	d = aa
a:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = ag
	g = ak
	G = ah
	H = ai
	I = aj
	goto f
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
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
	l = ar
	goto h
i:
	at = m.G0
	t = at - 16
	m.G0 = t
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u+8)))
	au = *(*int32)(unsafe.Add(a, uint32(J+44)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	n = J
	v = av & 128
	w = t
	h = u
	goto j
k:
	if v != 0 {
		goto y
	}
	y = n + 28
z:
	if y == 0 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	if L&31 == 5 {
		o = e
		goto B
	}
c:
	if L&8192 != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = aC
D:
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	o = aD
B:
	if o&-3 == 0 {
		d = o
		goto a
	}
	p = base.B2i32(g&1 == 0)
	c = o
	goto l
y:
	x = 2
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = n + 72
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax+ay<<(uint(x)%32)) <= uint32(i-16) {
		d = x
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	if K&128 == 0 {
		y = i - 16
		goto z
	}
	if K&2048 != 0 {
		i = i + 28
		goto E
	}
	d = x
	goto a
A:
	d = 2
	goto a
C:
	N = e + 12
	goto D
m:
	aF = m.G1
	O = 0
	if base.B2i32(aF == O)|base.B2i32(l == O) != 0 {
		goto F
	}
	P = p
G:
	z = P
	goto n
F:
	m.StepsLeft = b - 1
	aG = Fn5900(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		C = p
		D = c
		E = 0
		goto b
	}
	P = aG
	goto G
o:
	q = z
	goto p
q:
	switch q - 1 {
	case 0:
	case 1:
		d = c
		goto a
	default:
		s = c
		goto u
	}
	goto r
s:
	Q = 0
	aL = m.G1
	if aL == 2 {
		goto H
	}
	r = c
	S = Q
I:
	aS = m.G1
	if aS == 2 {
		goto J
	}
	T = Q
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	A = S
M:
	a1 = m.G1
	U = 0
	if base.B2i32(a1 == U)|base.B2i32(T == U) != 0 {
		goto N
	}
	V = r
O:
	a4 = m.G1
	if a4 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	be = m.G1
	if be == Y {
		C = q
		D = c
		E = Y
		goto b
	}
	B = X
	goto t
H:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	r = aQ
	S = aR
	goto I
Q:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	X = 0
	goto d
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	A = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn7556(m, A, r)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto Q
	}
	V = a2
	goto O
P:
	X = V
	goto d
v:
	Z = 1
	m.StepsLeft = b - 1
	bh = Fn7589(m, h, s, Z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == Z {
		C = q
		D = s
		E = 2
		goto b
	}
	aa = bh
	goto w
x:
	m.G0 = w + 16
	m.StepsLeft = b
	return d
}
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, h, L, b, k, l, n, o, p, q, r, s, t int32
	var u, aB, aC, aD, aE, aF, aG, aH, v, aI, aJ, i, aK, aL, w, x int32
	var N, O, P, aM, Q, R, aN, j, y, aO, S, T, aP, aQ, g, z int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, A, B, C, D int32
	var E, F, G, H, I, J, K, a3, a4, U, a5, V, a6, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, a7, a8, a9, ba, bb, bc int32
	var d, bd, be, bf int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	h = l0
	L = l1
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
d:
	aB = m.G1
	if aB == 2 {
		goto e
	}
	v = e
f:
	aI = m.G1
	if aI == 0 {
		goto g
	}
	i = L
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	j = h
	y = i
j:
	aO = m.G1
	S = 0
	if base.B2i32(aO == S)|base.B2i32(v == S) != 0 {
		goto k
	}
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	g = j
	z = y
a:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	A = z
	B = b
	C = l
	D = n
	E = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
o:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(v == 1) != 0 {
		goto p
	}
	V = g
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 52
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h = ao
	L = ap
	b = aq
	k = ar
	l = aA
	n = as
	o = at
	p = au
	q = av
	r = aw
	s = ax
	t = ay
	u = az
	goto d
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ai
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 52
	m.StepsLeft = f
	return 0
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	v = aH
	goto f
g:
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	i = aJ
	goto h
i:
	if i != 0 {
		g = h
		z = i
		goto a
	}
	aL = m.G0
	w = 16
	x = aL - w
	m.G0 = x
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	P = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aM = *(*int32)(unsafe.Add(a, uint32(O+w)))
	Q = *(*int32)(unsafe.Add(a, uint32(aM+32)))
	m.G0 = x + w
	R = base.B2i32(Q == P)
	if Q == P {
		g = h
		z = R
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[98]))
	j = aN
	y = R
	goto j
k:
	T = 0
	m.StepsLeft = f - 1
	Fn3992(m, j, 16820628, T)
	a = m.M
	f = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		W = j
		X = y
		Y = b
		Z = l
		aa = n
		ab = o
		ac = p
		ad = q
		ae = r
		af = s
		ag = t
		ah = u
		ai = T
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	A = aS
	B = a2
	C = a1
	D = aT
	E = aU
	F = aV
	G = aW
	H = aX
	I = aY
	J = aZ
	K = a0
	goto o
p:
	m.StepsLeft = f - 1
	a4 = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, A, D, E, F, G, H, I, J, K, C, B)
	a = m.M
	f = m.StepsLeft
	U = 1
	a5 = m.G1
	if a5 == U {
		W = g
		X = A
		Y = B
		Z = C
		aa = D
		ab = E
		ac = F
		ad = G
		ae = H
		af = I
		ag = J
		ah = K
		ai = U
		goto b
	}
	V = a4
	goto q
r:
	m.StepsLeft = f
	return V
}
func Fn9046(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aT, aU, aV, aW, aX, q, aY, aZ, a0, a1, f, c, af, ag, a2 int32
	var a3, a4, a5, a6, a7, a8, k, a9, ba, ah, K, d, bb, ai, r, bc int32
	var s, bd, t, u, be, aj, bf, bg, bh, bi, bj, ak, bk, bl, v, L int32
	var bm, bn, bo, bp, bq, br, bs, bt, al, bu, bv, am, bw, bx, by, bz int32
	var bA, bB, bC, an, bD, bE, bF, ao, bG, h, bH, bI, bJ, N, bK, w int32
	var bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU, O, x, ap, P, aq int32
	var bV, bW, bX, bY, bZ, b0, b1, Q, b2, ar, R, S, T, b3, as, b4 int32
	var b5, i, b6, at, b7, b8, au, U, b9, av, ca, cb, aw, ax, ay, cc int32
	var cd, ce, cf, cg, ch, n, ci, cj, ck, az, aA, cl, V, cm, y, g int32
	var aB, cn, z, co, cp, cq, cr, cs, ct, aC, cu, cv, A, W, cw, cx int32
	var cy, cz, cA, cB, cC, cD, aD, cE, cF, aE, cG, cH, cI, cJ, cK, cL int32
	var cM, aF, cN, cO, cP, aG, cQ, B, cR, cS, X, cT, C, cU, cV, cW int32
	var cX, cY, o, cZ, c0, c1, c2, c3, Y, D, aH, Z, aI, c4, c5, c6 int32
	var c7, c8, c9, da, aa, db, aJ, ab, ac, ad, dc, aK, dd, de, j, df int32
	var aL, dg, dh, aM, ae, di, aN, dj, dk, aO, aP, aQ, dl, dm, dn, do int32
	var dp, dq, p, dr, ds, dt, aR, du, aS, e, dv, E, F, G, H, dw int32
	var dx, dy, dz, dA, dB, I, dC, dD, dE int32
	J = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	f = l0
	c = l1
	af = J
	ag = J
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	k = J
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	K = af
	d = ag
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	r = K
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	t = f
	u = r
r:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(k == aj) != 0 {
		goto s
	}
	h = t
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	N = u
v:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	V = c
x:
	cm = m.G1
	if cm == 0 {
		e = V
		goto a
	}
	y = h
	g = V
	aB = N
y:
	cn = m.G1
	if cn != 0 {
		goto z
	}
	z = d + 31
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	B = y
C:
	cR = m.G1
	if cR == 0 {
		goto D
	}
	X = B
E:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	aS = g
G:
	e = aS
a:
	dv = m.G1
	if dv == 0 {
		goto H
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
	q = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aY
	c = a1
	af = aZ
	ag = a0
	goto j
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = H
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = d
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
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
	k = a8
	goto l
m:
	ba = m.G0
	ah = ba - 32
	m.G0 = ah
	K = base.B2i32(f == 0)
	d = ah
	goto n
o:
	if K != 0 {
		e = c
		goto a
	}
	if f&3 != 0 {
		e = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai&30 != 2 {
		e = c
		goto a
	}
	r = base.B2i32(ai&8195 != 8194)
	goto p
q:
	if r != 0 {
		y = f
		g = c
		aB = r
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if s == 0 {
		e = c
		goto a
	}
	if s&3 != 0 {
		e = c
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if bd&30 != 2 {
		e = c
		goto a
	}
	t = s
	u = d + 31
	goto r
s:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	v = t
	L = u
J:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto K
	}
	al = 0
L:
	if base.B2i32(bm == 0)|base.B2i32(al == 0) != 0 {
		goto M
	}
	am = v
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		E = t
		F = c
		G = u
		H = 0
		goto b
	}
	h = ao
	goto t
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(ak)))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = bk
	L = bl
	goto J
P:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	ao = 0
	goto c
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = bt
	goto L
M:
	m.StepsLeft = b - 1
	bu = Fn8423(m, v, L)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto P
	}
	am = bu
	goto N
O:
	ao = am
	goto c
u:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if bI != 1 {
		e = c
		goto a
	}
	bJ = base.B2i32(h == 2)
	if h == 2 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	N = bJ
	goto v
w:
	w = 0
	bL = m.G1
	if bL == 2 {
		goto Q
	}
	O = 16993828
	x = d
	ap = w
	P = w
	aq = w
R:
	bV = m.G1
	if bV == 2 {
		goto S
	}
	Q = w
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	S = ap
	T = aq
V:
	b3 = m.G1
	as = 0
	if base.B2i32(b3 == as)|base.B2i32(Q == as) != 0 {
		goto W
	}
	i = S
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	U = P
Z:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Q == 1) != 0 {
		goto aa
	}
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	cl = m.G1
	if cl == aA {
		E = h
		F = c
		G = N
		H = aA
		goto b
	}
	V = az
	goto x
Q:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = bQ
	x = bU
	ap = bR
	P = bS
	aq = bT
	goto R
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ay
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	az = 0
	goto d
S:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto T
U:
	ar = m.G0
	R = ar - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = x
	S = ar
	T = R
	goto V
W:
	m.StepsLeft = b - 1
	b4 = Fn7557(m, 120)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aw = S
		ax = P
		ay = 0
		goto e
	}
	i = b4
	goto X
Y:
	at = i + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if b7&32 != 0 {
		goto ad
	}
	au = at
ae:
	U = au
	goto Z
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(at)))
	au = b8
	goto ae
aa:
	m.StepsLeft = b - 1
	Fn7444(m, i, U, O, x)
	a = m.M
	b = m.StepsLeft
	av = 1
	ca = m.G1
	if ca == av {
		aw = i
		ax = U
		ay = av
		goto e
	}
	goto ab
ac:
	m.G0 = T + 16
	az = i
	goto d
z:
	z = aB
	goto A
B:
	cp = m.G1
	if cp == 2 {
		goto af
	}
	A = y
	W = z
ag:
	cw = m.G1
	cx = m.G1
	if cx == 2 {
		goto ah
	}
	aD = 0
ai:
	if base.B2i32(cw == 0)|base.B2i32(aD == 0) != 0 {
		goto aj
	}
	aE = A
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		E = y
		F = g
		G = z
		H = 2
		goto b
	}
	B = aG
	goto C
af:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	cv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	A = cu
	W = cv
	goto ag
am:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = A
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = W
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	aG = 0
	goto f
ah:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aD = cD
	goto ai
aj:
	m.StepsLeft = b - 1
	cE = Fn8423(m, A, W)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto am
	}
	aE = cE
	goto ak
al:
	aG = aE
	goto f
D:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if cS != 1 {
		e = g
		goto a
	}
	if B == 2 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	X = d + 16
	goto E
F:
	C = 0
	cU = m.G1
	if cU == 2 {
		goto an
	}
	Y = 16993895
	D = X
	aH = C
	Z = C
	aI = C
ao:
	c4 = m.G1
	if c4 == 2 {
		goto ap
	}
	aa = C
aq:
	db = m.G1
	if db == 0 {
		goto ar
	}
	ac = aH
	ad = aI
as:
	dc = m.G1
	aK = 0
	if base.B2i32(dc == aK)|base.B2i32(aa == aK) != 0 {
		goto at
	}
	j = ac
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	ae = Z
aw:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		E = X
		F = g
		G = z
		H = 3
		goto b
	}
	aS = aR
	goto G
an:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = cZ
	D = c3
	aH = c0
	Z = c1
	aI = c2
	goto ao
h:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aQ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	aR = 0
	goto g
ap:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aa = da
	goto aq
ar:
	aJ = m.G0
	ab = aJ - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = D
	ac = aJ
	ad = ab
	goto as
at:
	m.StepsLeft = b - 1
	dd = Fn7557(m, 120)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		aO = ac
		aP = Z
		aQ = 0
		goto h
	}
	j = dd
	goto au
av:
	aL = j + 16
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dg&32 != 0 {
		goto aA
	}
	aM = aL
aB:
	ae = aM
	goto aw
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dh
	goto aB
ax:
	m.StepsLeft = b - 1
	Fn7444(m, j, ae, Y, D)
	a = m.M
	b = m.StepsLeft
	aN = 1
	dj = m.G1
	if dj == aN {
		aO = j
		aP = ae
		aQ = aN
		goto h
	}
	goto ay
az:
	m.G0 = ad + 16
	aR = j
	goto g
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, J, K, L, N, O, i, P, Q, R, S, T, d, c, e, z int32
	var j, U, V, W, X, Y, Z, aa, g, ab, h, ac, ad, A, B, s int32
	var C, f, ae, y, D, af, E, ag, ah, ai, F, aj, G, ak, t, al int32
	var am, H, an, I, ao, k, ap, aq, ar, as, u, at, au, av, aw, v int32
	var w, x, ax, ay, az, l, n, o, p, aA, aB, aC, aD, aE, aF, q int32
	var aG, aH, aI int32
	r = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	d = l0
	c = l1
	e = l2
	z = r
	j = r
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	g = r
h:
	ab = m.G1
	if ab != 0 {
		goto i
	}
	h = base.B2i32(d == 0)
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	s = h
	C = r
	f = j
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
n:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(g == E) != 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	t = s
t:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	I = t
v:
	ao = m.G1
	if ao != 0 {
		goto w
	}
	k = base.B2i32(c == 0)
x:
	ap = m.G1
	if ap == 0 {
		goto y
	}
z:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
b:
	as = m.G1
	if as != 0 {
		goto B
	}
	u = base.B2i32(e == 0)
C:
	at = m.G1
	if at == 0 {
		goto D
	}
E:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
c:
	aw = m.G1
	if aw == 0 {
		goto G
	}
	v = u
	w = k
	x = f
d:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	az = m.G1
	if az == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = P
	c = T
	e = Q
	z = R
	j = S
	goto f
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = p
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return 0
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = aa
	goto h
i:
	h = z
	goto j
k:
	if h != 0 {
		v = c
		w = h
		x = j
		goto d
	}
	if d&3 != 0 {
		v = c
		w = h
		x = j
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad&31 != 12 {
		v = c
		w = h
		x = j
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+16)))
	B = A & -2
	s = B
	C = B
	f = A
	goto l
m:
	y = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18090548 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if D != 0 {
		y = D
		goto K
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, s, 18090548)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		l = c
		n = s
		o = f
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	F = d + 20
	if f&1 != 0 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj
M:
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	t = ak
	goto t
L:
	G = F
	goto M
u:
	m.StepsLeft = b - 1
	am = Fn7466(m, t, c, e)
	a = m.M
	b = m.StepsLeft
	H = 1
	an = m.G1
	if an == H {
		l = c
		n = t
		o = f
		p = H
		goto a
	}
	I = am
	goto v
w:
	k = I
	goto x
y:
	if k != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn4466(m, d, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		l = c
		n = k
		o = f
		p = 2
		goto a
	}
	goto b
B:
	u = c
	goto C
D:
	if u != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4466(m, d, e)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		l = u
		n = k
		o = f
		p = 3
		goto a
	}
	goto c
G:
	m.StepsLeft = b
	return e
H:
	m.StepsLeft = b - 1
	Fn4019(m, d, 16834225)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		l = v
		n = w
		o = x
		p = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab, n int32
	var e, h, i, x, y, j, z, ac, ad, ae, af, ag, ah, ai, A, aj int32
	var u, ak, B, al, C, D, E, k, F, f, G, am, v, an, o, p int32
	var ao, H, ap, aq, q, ar, as, r, at, s, l, I, w, J, au, K int32
	var L, t, av, aw, ax, ay, az, aA, aB, d, aC, aD, aE int32
	var aF, N, O int64
	g = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	n = l0
	e = l1
	h = l2
	i = l3
	x = g
	y = g
	j = g
	z = g
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	A = g
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	u = base.B2i32(i == 18097488)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	D = u
	E = y
	k = j
j:
	F = D
	f = E
	G = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = m.G1
	if am == 0 {
		goto l
	}
	o = F
	p = G
m:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(A == H) != 0 {
		goto n
	}
	q = o
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		t = k
		goto a
	}
	r = k
b:
	at = m.G1
	if at == 0 {
		goto r
	}
	L = r
s:
	t = L
a:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 32
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = U
	e = ab
	h = V
	i = W
	x = X
	y = Y
	j = Z
	z = aa
	goto d
u:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 32
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = ai
	goto f
g:
	u = x
	goto h
i:
	if u != 0 {
		r = j
		goto b
	}
	if uint32(e) < 64 {
		r = j
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	al = base.B2i32(uint32(B) < 2)
	if uint32(B) < 2 {
		r = j
		goto b
	}
	C = 0
	D = al
	E = C
	k = C
	goto j
l:
	if uint32(h) <= uint32(f) {
		t = k
		goto a
	}
	v = n + f
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if e != an {
		o = v
		p = h - f
		goto m
	}
	m.StepsLeft = b
	return v
n:
	m.StepsLeft = b - 1
	ap = Fn9236(m, i, o, p)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto u
	}
	q = ap
	goto o
p:
	if q != 0 {
		F = q
		f = q + f
		G = p
		goto k
	}
	goto q
r:
	s = n
	l = h
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < 8 {
		goto w
	}
	I = 8
	aF = *(*int64)(unsafe.Add(a, uint32(s)))
	N = base.I64_extend_i32_u(e)*72340172838076673 ^ aF
	O = -9187201950435737472
	if (N|(72340172838076672-N))&O == O {
		s = s + I
		l = l - I
		goto v
	}
x:
	w = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = w + s
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if e == au {
		t = J
		goto a
	}
	K = w + 1
	if l != K {
		w = K
		goto y
	}
z:
	L = 0
	goto s
w:
	if l == 0 {
		goto z
	}
	goto x
t:
	m.StepsLeft = b
	return t
}
func Fn9665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, I, J, K, L, N, f, O, P, Q, R, S, c, j, d, p int32
	var w, T, U, V, W, X, Y, Z, x, aa, y, z, q, A, g, r int32
	var k, ab, B, h, l, s, ac, C, ad, ae, e, af, D, ag, o, E int32
	var F, G, ah, t, ai, aj, ak, al, am, an, ao, ap, i, aq, ar, as int32
	var at, u, n, H int64
	v = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	j = l1
	d = l2
	p = l3
	u = l4
	w = v
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	x = v
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	r = j
	k = w
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	B = r
j:
	h = c
	l = B
	s = d
	n = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(x == C) != 0 {
		goto l
	}
	e = s
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	G = h
o:
	ah = m.G1
	if ah == 0 {
		goto a
	}
	t = G
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
a:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 28
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int64)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = S
	j = P
	d = Q
	p = R
	u = at
	w = O
	goto d
s:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = n
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 28
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	x = Z
	goto f
g:
	if d&1327360 != 0 {
		goto b
	}
	y = 3
	z = d & y
	if z == y {
		goto b
	}
	if z == 0 {
		goto b
	}
	if d&16 == 0 {
		goto t
	}
b:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	m.StepsLeft = b
	return -1
t:
	q = 0
	if base.B2i32(j&4 == q)&base.B2i32(j != q) == q {
		goto u
	}
	if c == 0 {
		goto v
	}
	A = c + 24
	if uint32(A) < uint32(c) {
		goto w
	}
	m.StepsLeft = b - 1
	g = Fn9847(m, A)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	r = d & 32
	k = g + 24
	goto h
u:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	m.StepsLeft = b
	return -1
v:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	m.StepsLeft = b
	return -1
w:
	*(*int32)(unsafe.Add(a, _consts[56])) = 48
	m.StepsLeft = b
	return -1
x:
	*(*int32)(unsafe.Add(a, _consts[56])) = 48
	m.StepsLeft = b
	return -1
i:
	if r != 0 {
		t = c
		goto p
	}
	B = k
	goto j
l:
	m.StepsLeft = b - 1
	ad = Fn9701(m, p, l, h, n)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	e = ad
	goto m
n:
	if e < 0 {
		goto y
	}
	if e == 0 {
		goto a
	}
	o = h - e
	E = l + e
	F = e
	H = base.I64_extend_i32_u(e) + n
z:
	if o != 0 {
		h = o
		l = E
		s = F
		n = H
		goto k
	}
	G = o
	goto o
y:
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	ag = base.B2i32(D == 27)
	if D == 27 {
		o = h
		E = l
		F = ag
		H = n
		goto z
	}
	m.StepsLeft = b
	return -1
q:
	if t == 0 {
		goto a
	}
	base.MemoryFill(m, k, int32(0), t)
	goto a
r:
	m.StepsLeft = b
	return k
}
func Fn9783(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var v, w, h int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606619468846596096) <= 854320534781951 {
		goto a
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(v-32752) <= 4294934559 {
		goto b
	}
	i = d
c:
	j = i - 4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	H = *(*float64)(unsafe.Add(a, _consts[110]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[115]))
	O = *(*float64)(unsafe.Add(a, _consts[116]))
	P = *(*float64)(unsafe.Add(a, _consts[117]))
	Q = *(*float64)(unsafe.Add(a, _consts[118]))
	R = *(*float64)(unsafe.Add(a, _consts[119]))
	S = *(*float64)(unsafe.Add(a, _consts[120]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[99]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[100]))
	y = *(*float64)(unsafe.Add(a, _consts[101]))
	z = *(*float64)(unsafe.Add(a, _consts[102]))
	A = *(*float64)(unsafe.Add(a, _consts[103]))
	B = *(*float64)(unsafe.Add(a, _consts[104]))
	C = *(*float64)(unsafe.Add(a, _consts[105]))
	D = *(*float64)(unsafe.Add(a, _consts[106]))
	E = *(*float64)(unsafe.Add(a, _consts[107]))
	F = *(*float64)(unsafe.Add(a, _consts[108]))
	G = *(*float64)(unsafe.Add(a, _consts[109]))
	return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		u = l0
		goto d
	}
	w = 32752
	if base.B2i32(v&w != w)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, at, l, d int32
	var b, J, z, A, K, au, av, aw, ax, ay, az, aA, B, aB, aC, p int32
	var aD, L, N, O, C, aE, P, aF, Q, R, S, q, n, i, aG, aH int32
	var r, aI, T, aJ, aK, D, aL, e, U, aM, V, aN, E, s, aO, F int32
	var o, aP, W, aQ, t, G, H, j, aR, aS, X, aT, u, aU, aV, Y int32
	var Z, aa, v, g, w, x, y, aW, aX, ab, I, aY, ac, ad, ae, af int32
	var ag, ah, aZ, a0, a1, a2, a3, a4, h, a5, a6, a7 int32
	k = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	l = l0
	d = l1
	b = l2
	J = k
	z = k
	A = k
	K = k
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	B = k
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	p = J
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	q = p
	n = z
	i = K
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	r = q
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(B == T) != 0 {
		goto n
	}
	D = l
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	e = D
	U = r
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	E = U
	s = A
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	t = d
	G = E
	H = n
	j = s
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(B == 1) != 0 {
		goto v
	}
	u = H
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	Y = e
	Z = t
	aa = i
y:
	v = Y
	g = Z
	w = u
	x = j
	y = aa
a:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	ab = w
A:
	I = ab
b:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+24))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = an
	d = at
	b = ao
	J = ap
	z = aq
	A = ar
	K = as
	goto e
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ah
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 28
	m.StepsLeft = c
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	B = aA
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = aC
	goto i
j:
	if p != 0 {
		goto C
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N - 1 | N
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&8 != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + aE
	P = 0
E:
	if P != 0 {
		I = L
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = L
	R = aF
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = base.B2i32(uint32(d) <= uint32(R-S))
	n = Q
	i = S
	goto k
C:
	Q = z
	R = p
	goto F
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = O | 32
	P = -1
	goto E
l:
	if q != 0 {
		e = l
		U = q
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = aH
	goto m
n:
	m.StepsLeft = c - 1
	aJ = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, l, d)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		ac = l
		ad = d
		ae = r
		af = n
		ag = A
		ah = 0
		goto c
	}
	D = aJ
	goto o
p:
	m.StepsLeft = c
	return D
r:
	V = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = base.B2i32(aN < V)
	s = V
	goto s
t:
	if E != 0 {
		v = e
		g = d
		w = n
		x = s
		y = i
		goto a
	}
	if d == 0 {
		v = e
		g = d
		w = n
		x = s
		y = i
		goto a
	}
	F = e + d
	o = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o+F-1))))
	if aP == 10 {
		goto H
	}
	W = o - 1
	if W+d != 0 {
		o = W
		goto G
	}
	v = e
	g = d
	w = F
	x = 0
	y = i
	goto a
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = aQ
	G = o
	H = F
	j = d + o
	goto u
v:
	m.StepsLeft = c - 1
	aS = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, e, j)
	a = m.M
	c = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		ac = e
		ad = t
		ae = G
		af = H
		ag = j
		ah = X
		goto c
	}
	u = aS
	goto w
x:
	if uint32(u) < uint32(j) {
		I = u
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = e + j
	Z = 0 - G
	aa = aV
	goto y
z:
	if g != 0 {
		goto I
	}
J:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + aX
	ab = g + x
	goto A
I:
	base.MemoryCopy(m, y, v, g)
	goto J
B:
	m.StepsLeft = c
	return I
}
