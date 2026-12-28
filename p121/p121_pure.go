package p121

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p111"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32) int32 {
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
	aA = Fn406(m, f)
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
	aH = Fn8618(m, g, 42, H, x)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aS = Fn8618(m, c, y, ab, z)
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
	aX = Fn8618(m, c, 47, ad, B)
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
	a1 = Fn8618(m, e, 43, ae, d)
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
func Fn594(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, b, B, r, s int32
	var t, ar, as, at, au, av, aw, ax, u, ay, az, v, aA, aB, C, l int32
	var h, aC, D, E, w, aD, aE, x, aF, F, y, z, aG, G, H, n int32
	var I, c, J, aH, aI, aJ, o, aK, K, aL, aM, L, aN, N, aO, aP int32
	var p, e, O, aQ, P, Q, aR, R, aS, S, A, aT, T, aU, U, aV int32
	var i, q, V, j, W, aW, aX, X, Y, aY, Z, aZ, aa, ab, a0, ac int32
	var ad, ae, af, ag, a1, a2, a3, a4, a5, a6, k, a7, a8, a9 int32
	f = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	b = l0
	B = f
	r = f
	s = f
	t = f
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	u = f
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	v = B
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	l = v
	h = r
k:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(u == D) != 0 {
		goto l
	}
	x = l
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	y = x
	z = s
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	H = h
	n = t
q:
	I = y
	c = H
	J = z
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aH = m.G1
	if aH == 0 {
		goto s
	}
	o = I
t:
	aK = m.G1
	if o != 0 {
		goto u
	}
	K = 1
v:
	if K == 0 {
		goto b
	}
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	N = o
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
b:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	X = c
A:
	Y = X
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
D:
	Z = Y
E:
	aZ = m.G1
	if aZ != 0 {
		goto F
	}
	aa = 1
G:
	ab = aa
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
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
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = am
	B = aq
	r = an
	s = ao
	t = ap
	goto e
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = af
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = d
	return 0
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
	az = *(*int32)(unsafe.Add(a, uint32(b)+184))
	v = base.B2i32(az == 0)
	goto i
j:
	if v != 0 {
		Z = r
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aB != 0 {
		goto J
	}
	C = 16979621
K:
	l = C
	h = 0
	goto k
J:
	C = 16957583
	goto K
l:
	E = 1
	w = 0
	m.StepsLeft = d - 1
	aD = Fn586(m, b, l, E, w, w)
	a = m.M
	d = m.StepsLeft
	aE = m.G1
	if aE == E {
		ac = l
		ad = h
		ae = s
		af = t
		ag = w
		goto c
	}
	x = aD
	goto m
n:
	if x == 0 {
		ab = h
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = base.B2i32(F == 0)
	z = F
	goto o
p:
	if y != 0 {
		Y = h
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	H = G
	n = z + G
	goto q
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = base.B2i32(uint32(aJ+5) < uint32(aI))
	goto t
u:
	K = aK
	goto v
w:
	m.StepsLeft = d - 1
	aM = Fn1221(m, b)
	a = m.M
	d = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		ac = o
		ad = c
		ae = J
		af = n
		ag = L
		goto c
	}
	N = aM
	goto x
y:
	if N != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
z:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = base.I32_extend8_s(p)
	if 0 <= e {
		i = e
		q = c + 1
		goto a
	}
	if p&224 == 192 {
		goto L
	}
	if p&240 == 224 {
		goto M
	}
	if p&248 != 240 {
		j = c
		W = e
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + A
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(e)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + A
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + A
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	i = aV
	q = c + 4
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(i)
	j = q
	W = i
N:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW + 1
	aX = base.B2i32(j != n)
	if j != n {
		I = aX
		c = j
		J = W
		goto r
	}
	X = j
	goto A
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(e)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = aQ
	q = c + 2
	goto a
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + Q
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = aS
	q = c + 3
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	goto D
F:
	aa = Z
	goto G
I:
	m.StepsLeft = d
	return ab
}
func Fn926(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ay, az, aA, aB, aC, g, aD, aE, aF, aG, aH, aI, b, u, ab int32
	var L, N, O, aJ, v, aK, aL, aM, aN, aO, aP, aQ, k, aR, ac, aS int32
	var aT, P, aU, aV, Q, ad, ae, af, w, x, R, aW, ag, aX, S, y int32
	var aY, aZ, ah, a0, z, a1, a2, ai, a3, A, a4, a5, aj, ak, e, a6 int32
	var h, T, a7, al, am, U, an, ao, ap, aq, ar, d, l, n, o, a8 int32
	var a9, B, ba, as, bb, bc, at, bd, C, p, q, r, be, bf, bg, V int32
	var bh, D, au, bi, W, s, X, bj, bk, bl, E, bm, bn, Y, Z, bo int32
	var t, bp, bq, av, aa, br, bs, aw, bt, ax, f, bu, F, G, H, I int32
	var J, K, bv, bw, bx, by, bz, bA, i, bB, bC, bD int32
	j = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	b = l0
	u = l1
	ab = j
	L = j
	N = j
	O = j
h:
	aJ = m.G1
	if aJ != 0 {
		goto i
	}
	v = -1
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	k = j
l:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(k == ac) != 0 {
		goto m
	}
	P = u
n:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto o
	}
	Q = base.B2i32(P == -1)
p:
	if Q != 0 {
		goto q
	}
	ad = 1
r:
	if ad == 0 {
		f = v
		goto a
	}
	ae = Q
	af = v
	w = L
	x = N
	R = O
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = m.G1
	if aW == 0 {
		goto t
	}
	S = ae
	y = af
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	z = S
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	A = y
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	aj = A
A:
	ak = z
	e = aj
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	ap = ak
	aq = w
	ar = x
D:
	d = ap
	l = e
	n = aq
	o = ar
b:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	B = l
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	C = B
	p = n
	q = o
	r = R
H:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
	V = C
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	s = V
	X = p
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	E = d
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	Y = E
	Z = s
d:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	ax = Z
Q:
	f = ax
a:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aD
	u = aI
	ab = aE
	L = aF
	N = aG
	O = aH
	goto h
c:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = K
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = J
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	m.StepsLeft = c
	return 0
i:
	v = ab
	goto j
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	k = aQ
	goto l
m:
	m.StepsLeft = c - 1
	aS = Fn920(m, b, u)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		F = u
		G = v
		H = L
		I = N
		J = O
		K = 0
		goto c
	}
	P = aS
	goto n
o:
	Q = P
	goto p
q:
	ad = aU
	goto r
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = base.B2i32(uint32(aX) <= uint32(ag))
	y = ag
	goto u
v:
	if S != 0 {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if aZ&64 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a0 = base.B2i32(uint32(ah) < 2)
	if uint32(ah) < 2 {
		ak = a0
		e = y
		goto B
	}
e:
	z = -1
	goto w
x:
	m.StepsLeft = c - 1
	a2 = Fn899(m, b)
	a = m.M
	c = m.StepsLeft
	ai = 1
	a3 = m.G1
	if a3 == ai {
		F = z
		G = y
		H = w
		I = x
		J = R
		K = ai
		goto c
	}
	A = a2
	goto y
z:
	if A != 0 {
		d = z
		l = A
		n = w
		o = x
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = a5
	goto A
C:
	h = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a7 = base.B2i32(T != 13)
	if T != 13 {
		d = T
		l = e
		n = h
		o = a7
		goto b
	}
	al = 13
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	U = base.B2i32(uint32(am) <= uint32(h))
	if uint32(am) <= uint32(h) {
		d = al
		l = e
		n = h
		o = U
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ao = base.B2i32(an != 10)
	if an != 10 {
		d = al
		l = e
		n = ao
		o = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + 2
	ap = 10
	aq = ao
	ar = U
	goto D
E:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	B = a9 & 64
	goto F
G:
	if B != 0 {
		Y = d
		Z = B
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bb = *(*int32)(unsafe.Add(a, uint32(as)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = bc - 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	C = as
	p = at
	q = bd
	r = bb
	goto H
I:
	m.StepsLeft = c - 1
	bf = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, q, 13, C)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		F = d
		G = C
		H = p
		I = q
		J = r
		K = 2
		goto c
	}
	V = bf
	goto J
K:
	if V != 0 {
		W = p
		goto f
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	au = base.B2i32(D == 95)
	if D == 95 {
		W = au
		goto f
	}
	bi = base.B2i32(0 <= D)
	if 0 <= D {
		Y = d
		Z = bi
		goto d
	}
	W = au
f:
	s = -1
	X = W
	goto L
M:
	m.StepsLeft = c - 1
	bk = Fn920(m, b, d)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		F = d
		G = s
		H = X
		I = q
		J = r
		K = 3
		goto c
	}
	E = bk
	goto N
O:
	bn = base.B2i32(E != -1)
	if E != -1 {
		ae = bn
		af = s
		w = X
		x = q
		R = r
		goto s
	}
	f = s
	goto a
P:
	t = 0
	if Y == -1 {
		f = t
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	bq = bp & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(bq)
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = av - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	br = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aa) <= uint32(br) {
		f = t
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bs != 10 {
		f = t
		goto a
	}
	aw = av - 2
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bt != 13 {
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = t
	goto Q
R:
	m.StepsLeft = c
	return f
}
func Fn1050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bF, bG, bH, bI, bJ, r, bK, bL, bM, bN, bO, bP, bQ, c, g int32
	var aW, aX, x, y, z, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, aY int32
	var U, e, b0, aZ, a0, a1, V, b1, a2, W, b2, b3, b4, b5, b6, H int32
	var b7, b8, b9, ca, cb, s, X, as, a3, at, cc, cd, ce, cf, cg, ch int32
	var ci, Y, cj, ck, Z, aa, ab, cl, a4, cm, cn, ac, co, a5, cp, cq int32
	var cr, au, ad, av, ae, cs, ct, a6, cu, af, cv, cw, a7, cx, aw, ax int32
	var ay, az, cy, cz, cA, cB, cC, cD, I, cE, cF, cG, a8, cH, aA, cI int32
	var ag, A, cJ, ah, cK, cL, cM, a9, cN, ba, aB, cO, ai, cP, aC, cQ int32
	var cR, cS, cT, cU, aj, cV, cW, cX, cY, ak, aD, bb, bc, cZ, c0, c1 int32
	var c2, c3, c4, c5, bd, c6, c7, c8, aE, aF, c9, be, da, db, bf, dc int32
	var dd, de, df, dg, dh, di, al, dj, dk, dl, bg, dm, bh, aG, t, dn int32
	var bi, do, dp, dq, dr, ds, bj, dt, du, d, bk, dv, dw, dx, dy, dz int32
	var dA, dB, B, dC, J, dD, aH, K, dE, bl, aI, dF, bm, dG, dH, dI int32
	var bn, dJ, u, dK, dL, dM, bo, dN, L, dO, dP, dQ, aJ, dR, dS, am int32
	var dT, dU, dV, aK, aL, dW, dX, aM, dY, dZ, d0, N, O, P, d1, d2 int32
	var d3, d4, d5, d6, bp, d7, d8, d9, bq, ea, j, eb, br, i, an, ec int32
	var ao, ed, ee, C, ef, eg, eh, ei, D, ej, bs, ek, el, em, en, eo int32
	var aN, ep, eq, er, f, Q, R, es, et, eu, ev, ew, ex, ey, E, ez int32
	var aO, eA, eB, bt, bu, bv, aP, eC, bw, eD, eE, eF, bx, eG, F, eH int32
	var eI, ap, eJ, eK, by, bz, eL, G, eM, eN, eO, bA, eP, eQ, aq, eR int32
	var eS, eT, ar, eU, eV, aQ, eW, eX, eY, S, T, eZ, e0, e1, e2, e3 int32
	var e4, aR, e5, e6, e7, e8, e9, fa, fb, fc, fd, bB, aS, aT, aU, fe int32
	var bC, bD, bE, ff, fg, aV, fh, fi, fj, k, l, n, o, p, q, fk int32
	var fl, fm, fn, fo, fp, v, fq, fr, fs int32
	var ft int64
	w = 0
	bF = m.G1
	if bF == 2 {
		goto p
	}
	c = l0
	g = l1
	aW = w
	aX = w
	x = w
	y = w
	z = w
q:
	bR = m.G1
	if bR == 2 {
		goto r
	}
	h = w
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	U = aW
	e = aX
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	V = U
w:
	b1 = m.G1
	a2 = 0
	if base.B2i32(b1 == a2)|base.B2i32(h == a2) != 0 {
		goto x
	}
	aA = z
y:
	cI = m.G1
	if cI == 0 {
		aG = V
		t = aA
		goto z
	}
	ag = V
	A = aA
d:
	cJ = m.G1
	if cJ != 0 {
		goto A
	}
	ah = base.B2i32(g&1 == 0)
B:
	cK = m.G1
	if ah|cK != 0 {
		goto C
	}
	aB = g >> 1
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	ai = aB
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	bh = A
H:
	aG = ai
	t = bh
z:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	j = y
J:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	i = aG
	an = x
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	C = an
N:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	D = i
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
	bB = c
X:
	aS = bB
	aT = D
	aU = C
i:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	bC = aS
	bD = aT
	bE = aU
Z:
	ff = m.G1
	if ff == 0 {
		goto aa
	}
	aV = bC
ab:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
ad:
	fj = m.G1
	if fj == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bK
	g = bQ
	aW = bL
	aX = bM
	x = bN
	y = bO
	z = bP
	goto q
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 28
	m.StepsLeft = b
	return 0
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = bX
	goto s
t:
	bZ = m.G0
	aY = bZ - 32
	m.G0 = aY
	U = base.B2i32(g == 0)
	e = aY
	goto u
v:
	if U != 0 {
		ag = U
		A = z
		goto d
	}
	aZ = g & 3
	if aZ != 0 {
		ag = aZ
		A = z
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = base.B2i32(a0&31 != 5)
	if a0&31 != 5 {
		ag = a1
		A = z
		goto d
	}
	V = a1
	goto w
x:
	W = 0
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	s = g
	X = W
	as = 1
	a3 = W
	at = W
ag:
	cc = m.G1
	if cc == 2 {
		goto ah
	}
	Y = W
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	aa = as
	ab = a3
ak:
	cl = m.G1
	a4 = 0
	if base.B2i32(cl == a4)|base.B2i32(Y == a4) != 0 {
		goto al
	}
	ac = X
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	ad = ac
	av = aa
	ae = at
ao:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(Y == 1) != 0 {
		goto ap
	}
	af = av
aq:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(Y == 2) != 0 {
		goto ar
	}
as:
	a7 = af
at:
	cx = m.G1
	if cx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cH = m.G1
	if cH == 1 {
		k = c
		l = V
		n = x
		o = y
		p = z
		q = 0
		goto a
	}
	aA = a8
	goto y
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = b7
	X = cb
	as = b8
	a3 = b9
	at = ca
	goto ag
e:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ay
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a8 = 0
	goto j
ah:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	Y = ci
	goto ai
aj:
	ck = m.G0
	Z = ck - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = as
	aa = Z + 12
	ab = Z
	goto ak
al:
	m.StepsLeft = b - 1
	cm = Fn7616(m, s, X, aa)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aw = X
		ax = aa
		ay = at
		az = 0
		goto e
	}
	ac = cm
	goto am
an:
	if ac == 0 {
		goto av
	}
	a5 = s + 16
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cq&32 != 0 {
		goto aw
	}
	au = a5
ax:
	ad = ac - au
	av = au
	ae = cp
	goto ao
av:
	a7 = 2
	goto at
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	au = cr
	goto ax
ap:
	m.StepsLeft = b - 1
	ct = Fn7615(m, s, ad, ae)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cu = m.G1
	if cu == a6 {
		aw = ad
		ax = av
		ay = ae
		az = a6
		goto e
	}
	af = ct
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7601(m, af, s)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aw = ad
		ax = af
		ay = ae
		az = 2
		goto e
	}
	goto as
au:
	m.G0 = ab + 16
	a8 = a7
	goto j
A:
	ah = ag
	goto B
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 1) != 0 {
		goto ay
	}
	ba = ah
az:
	aB = ba
	goto D
ay:
	m.StepsLeft = b - 1
	cM = Fn5894(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cN = m.G1
	if cN == a9 {
		k = c
		l = ah
		n = x
		o = y
		p = A
		q = a9
		goto a
	}
	ba = cM
	goto az
E:
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aB)
	ai = e + 20
	goto F
G:
	aC = 0
	cQ = m.G1
	if cQ == 2 {
		goto aA
	}
	ak = ai
	aD = 1
	bb = aC
	bc = aC
aB:
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	bd = aC
aD:
	c6 = m.G1
	if c6 == 0 {
		goto aE
	}
	aE = bb
	aF = bc
aF:
	c9 = m.G1
	be = 0
	if base.B2i32(c9 == be)|base.B2i32(bd == be) != 0 {
		goto aG
	}
	bf = ak
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dm = m.G1
	if dm == 1 {
		k = c
		l = ai
		n = x
		o = y
		p = A
		q = 2
		goto a
	}
	bh = bg
	goto H
aA:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = cV
	aD = cW
	bb = cY
	bc = cX
	goto aB
aJ:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aE
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bg = 0
	goto k
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto aD
aE:
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = c8
	aF = c7
	goto aF
aG:
	m.StepsLeft = b - 1
	da = Fn7520(m, aE, ak, aD, aF)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aJ
	}
	bf = da
	goto aH
aI:
	bg = bf
	goto k
I:
	bi = 0
	do = m.G1
	if do == 2 {
		goto aK
	}
	d = c
	bk = bi
aL:
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	B = bi
aN:
	dC = m.G1
	if dC != 0 {
		goto aO
	}
	J = base.B2i32(d == 0)
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	K = J
aR:
	dE = m.G1
	if K != 0 {
		goto aS
	}
	bl = 1
aT:
	aI = 0
	dF = m.G1
	if base.B2i32(dF == aI)|base.B2i32(B == aI) != 0 {
		goto aU
	}
	bm = aI
aV:
	if bm != 0 {
		goto aW
	}
aX:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(B == 1) != 0 {
		goto aY
	}
	u = K
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
	L = u
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(B == 2) != 0 {
		goto a1
	}
a2:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
	aJ = L
a4:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	am = d
a6:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(B == 3) != 0 {
		goto a7
	}
a8:
	dV = m.G1
	if dV == 0 {
		goto a9
	}
	aK = am
	aL = aJ
l:
	dW = m.G1
	if dW == 0 {
		goto ba
	}
	aM = aK
bb:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(B == 4) != 0 {
		goto bc
	}
bd:
	d0 = m.G1
	if d0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ea = m.G1
	if ea == 1 {
		k = c
		l = aG
		n = x
		o = y
		p = t
		q = 3
		goto a
	}
	j = bq
	goto J
aK:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	d = dt
	bk = du
	goto aL
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = P
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = N
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = O
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bq = 0
	goto m
aM:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	B = dB
	goto aN
aO:
	J = bk
	goto aP
aQ:
	if J != 0 {
		L = J
		goto f
	}
	if d&3 != 0 {
		L = J
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&2048 != 0 {
		L = aH
		goto f
	}
	K = base.B2i32(aH&16415 != 16389)
	goto aR
aS:
	bl = dE
	goto aT
aU:
	bm = bl
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn7557(m, d)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		N = d
		O = K
		P = 0
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	dI = Fn4014(m, d, 17315980)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dJ = m.G1
	if dJ == bn {
		N = d
		O = K
		P = bn
		goto b
	}
	u = dI
	goto aZ
a0:
	if u == 0 {
		aJ = u
		goto a4
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dL&2 == 0 {
		aK = d
		aL = u
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+16)))
	dN = base.B2i32(bo&2 == 0)
	if bo&2 == 0 {
		aK = dN
		aL = u
		goto l
	}
	bq = u
	goto m
a1:
	m.StepsLeft = b - 1
	Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		N = d
		O = L
		P = 2
		goto b
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[3]))
	am = dS
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3986(m, am, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		N = am
		O = aJ
		P = 3
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = dX
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3986(m, aM, 16858975, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		N = aM
		O = aL
		P = 4
		goto b
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	i = br
	an = base.B2i32(br == 2)
	goto L
M:
	if an != 0 {
		aS = c
		aT = i
		aU = an
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao&2048 != 0 {
		bC = c
		bD = i
		bE = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	ed = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ed
	ee = int32(uint32(ao)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ee)
	C = ao
	goto N
O:
	m.StepsLeft = b - 1
	Fn7557(m, i)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = c
		l = i
		n = C
		o = j
		p = t
		q = 4
		goto a
	}
	goto P
Q:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ei
	ft = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ft
	D = e + 8
	goto R
S:
	bs = 0
	ek = m.G1
	if ek == 2 {
		goto bf
	}
	f = c
	Q = j
	R = D
bg:
	es = m.G1
	if es == 2 {
		goto bh
	}
	E = bs
bi:
	ez = m.G1
	if ez != 0 {
		goto bj
	}
	aO = base.B2i32(f == 0)
bk:
	eA = m.G1
	eB = m.G1
	if eB != 0 {
		goto bl
	}
	if aO != 0 {
		G = f
		goto g
	}
	if f&3 != 0 {
		G = f
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if bt&2048 != 0 {
		G = f
		goto g
	}
	bu = base.B2i32(bt&16415 != 16389)
bm:
	if bu != 0 {
		goto bn
	}
	bv = 1
bo:
	aP = 0
	eC = m.G1
	if base.B2i32(eC == aP)|base.B2i32(E == aP) != 0 {
		goto bp
	}
	bw = aP
bq:
	if bw != 0 {
		goto br
	}
bs:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(E == 1) != 0 {
		goto bt
	}
	F = f
bu:
	eH = m.G1
	if eH == 0 {
		goto bv
	}
	G = F
g:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(E == 2) != 0 {
		goto bw
	}
bx:
	eO = m.G1
	if eO == 0 {
		goto by
	}
	bA = G
bz:
	eP = m.G1
	if eP == 0 {
		goto bA
	}
	aq = bA
bB:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(E == 3) != 0 {
		goto bC
	}
bD:
	eT = m.G1
	if eT == 0 {
		goto bE
	}
	ar = aq
h:
	eU = m.G1
	if eU == 0 {
		goto bF
	}
	aQ = ar
bG:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(E == 4) != 0 {
		goto bH
	}
bI:
	eY = m.G1
	if eY == 0 {
		goto bJ
	}
n:
	e8 = m.G1
	if e8 == 1 {
		k = c
		l = D
		n = C
		o = j
		p = t
		q = 5
		goto a
	}
	goto T
bf:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)))
	eq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	er = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f = ep
	Q = eq
	R = er
	goto bg
c:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = T
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = S
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = R
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto n
bh:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	E = ey
	goto bi
bj:
	aO = bs
	goto bk
bl:
	bu = aO
	goto bm
bn:
	bv = eA
	goto bo
bp:
	bw = bv
	goto bq
br:
	m.StepsLeft = b - 1
	Fn7557(m, f)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		S = f
		T = 0
		goto c
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	eF = Fn4014(m, f, 17315980)
	a = m.M
	b = m.StepsLeft
	bx = 1
	eG = m.G1
	if eG == bx {
		S = f
		T = bx
		goto c
	}
	F = eF
	goto bu
bv:
	if F == 0 {
		bA = F
		goto bz
	}
	eI = base.B2i32(F != Q)
	if F != Q {
		ar = eI
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if ap == 2 {
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eJ != ap {
		ar = ap
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if eK != 1 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eL = base.B2i32(by != bz)
	if by != bz {
		ar = eL
		goto h
	}
o:
	goto n
bw:
	m.StepsLeft = b - 1
	Fn4096(m, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		S = G
		T = 2
		goto c
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	eQ = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = eQ
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3986(m, aq, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		S = aq
		T = 3
		goto c
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = eV
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3986(m, aQ, 16901411, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		S = aQ
		T = 4
		goto c
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if fa == 2 {
		aS = c
		aT = D
		aU = C
		goto i
	}
	goto V
W:
	m.StepsLeft = b - 1
	fc = Fn1072(m, c, t)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		k = c
		l = D
		n = C
		o = j
		p = t
		q = 6
		goto a
	}
	bB = fc
	goto X
Y:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
aa:
	fg = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = fg
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3986(m, aV, 16860059, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		k = aV
		l = bD
		n = bE
		o = j
		p = t
		q = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1119(m *base.Module, l0 int32) int32 {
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
	r = 17316044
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
	Fn4012(m, L, r)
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
	Fn4013(m, e, ak)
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
	cU = *(*int32)(unsafe.Add(a, _consts[4]))
	al = cU
	goto aA
aB:
	m.StepsLeft = b - 1
	cW = Fn3056(m, al, S)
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
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = dD
	ar = dC
	goto aQ
aR:
	m.StepsLeft = b - 1
	dF = Fn7520(m, aq, aa, ap, ar)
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
	ea = Fn3561(m, ae)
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
	ed = Fn3590(m, as, au)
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
	eq = Fn3070(m, n, v)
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
	ev = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = ev
	goto U
V:
	m.StepsLeft = b - 1
	Fn3986(m, aC, 16797766, 0)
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
func Fn1354(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bg, bh, bi, bj, bk, B, bl, bm, bn, t, al, am, bo, bp, bq int32
	var br, bs, bt, bu, e, bv, bw, an, f, C, ao, u, bx, by, ap, bz int32
	var aq, ar, bA, as, D, at, bB, bC, bD, au, av, d, o, c, bE, aw int32
	var bF, ax, E, bG, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP, bQ, F int32
	var G, H, v, ay, az, bR, bS, bT, bU, bV, bW, bX, aA, bY, bZ, I int32
	var aB, J, K, b0, aC, b1, b2, aD, b3, b4, b5, b6, b7, b8, b9, k int32
	var ca, cb, cc, aE, cd, aF, ce, aG, L, aH, cf, aI, N, aJ, cg, ch int32
	var ci, aK, aL, O, P, cj, Q, ck, cl, cm, cn, co, l, cp, cq, cr int32
	var cs, ct, cu, R, S, T, w, aM, aN, cv, cw, cx, cy, cz, cA, cB int32
	var aO, cC, cD, U, aP, V, W, cE, aQ, cF, cG, aR, cH, cI, cJ, cK int32
	var cL, cM, cN, n, cO, cP, cQ, aS, aT, cR, aU, cS, X, Y, cT, cU int32
	var cV, Z, cW, aV, aa, cX, cY, x, cZ, c0, c1, ab, y, c2, ac, c3 int32
	var c4, c5, c6, c7, aW, c8, c9, p, aX, da, db, dc, dd, de, df, dg int32
	var ad, dh, di, aY, q, aZ, dj, dk, a0, dl, dm, dn, do, ae, dp, a1 int32
	var dq, dr, a2, a3, ds, dt, du, dv, dw, dx, a4, dy, dz, dA, dB, dC int32
	var a5, af, dD, dE, z, dF, dG, dH, a6, ag, dI, ah, dJ, dK, dL, dM int32
	var dN, a7, dO, dP, r, a8, dQ, dR, dS, dT, dU, dV, dW, ai, dX, dY int32
	var a9, s, ba, dZ, d0, bb, d1, d2, d3, d4, aj, d5, bc, d6, d7, bd int32
	var be, d8, d9, ea, eb, ec, ed, bf, ee, ef, eg, eh, ei, g, h, i int32
	var ej, ek, el, em, en, eo, ak, ep, eq, er int32
	A = 0
	bg = m.G1
	if bg == 2 {
		goto f
	}
	t = l0
	al = A
	am = A
g:
	bo = m.G1
	if bo == 2 {
		goto h
	}
	e = A
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	d = t
	o = al
	c = am
k:
	bE = m.G1
	if o != 0 {
		goto l
	}
	aw = 1
m:
	if aw != 0 {
		goto n
	}
	aV = d
	aa = o
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	x = aV
q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
s:
	c1 = m.G1
	if c1 == 0 {
		goto t
	}
	ab = x
	y = aa
u:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 4) != 0 {
		goto v
	}
w:
	dC = m.G1
	if dC == 0 {
		goto x
	}
	a5 = ab
	af = y
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	z = a5
A:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto B
	}
C:
	dH = m.G1
	if dH == 0 {
		goto D
	}
	a6 = z
	ag = af
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 6) != 0 {
		goto F
	}
G:
	ei = m.G1
	if ei == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = bl
	al = bn
	am = bm
	goto g
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = i
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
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
	e = bu
	goto i
j:
	bw = m.G0
	an = 32
	f = bw - an
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = C + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bx&an != 0 {
		goto I
	}
	ap = ao
J:
	bz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar&16 == aq {
		goto K
	}
	au = ar
	av = aq
L:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = av
	d = u
	o = au & 64
	c = f
	goto k
I:
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = by
	goto J
K:
	bA = m.G0
	as = 16
	D = bA - as
	m.G0 = D
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = at
	bB = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	bC = Fn8581(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + as
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	au = bD
	av = base.B2i32(base.B2i32(bC != 0) != 0)
	goto L
l:
	aw = bE
	goto m
n:
	bF = m.G1
	ax = 0
	if base.B2i32(bF == ax)|base.B2i32(e == ax) != 0 {
		goto M
	}
	aF = o
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	P = aF
P:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	aU = P
R:
	cS = m.G1
	if cS == 0 {
		goto S
	}
	Y = aU
T:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
	Z = d
V:
	cW = m.G1
	if cW == 0 {
		goto W
	}
	aV = Z
	aa = Y
	goto o
M:
	E = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	F = 910
	G = c
	H = 911
	v = c
	ay = E
	az = E
Y:
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	aA = E
aa:
	bY = m.G1
	if bY == 0 {
		goto ab
	}
	J = ay
	K = az
ac:
	b0 = m.G1
	aC = 0
	if base.B2i32(b0 == aC)|base.B2i32(aA == aC) != 0 {
		goto ad
	}
	aD = v
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cd = m.G1
	if cd == 1 {
		g = d
		h = o
		i = 0
		goto a
	}
	aF = aE
	goto N
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	F = bL
	G = bM
	H = bN
	v = bO
	ay = bQ
	az = bP
	goto Y
ag:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = J
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
	aE = 0
	goto b
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aA = bX
	goto aa
ab:
	bZ = m.G0
	I = bZ - 16
	m.G0 = I
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aB
	J = aB
	K = I
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn4142(m, J, F, G, H, v)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ag
	}
	aD = b1
	goto ae
af:
	m.G0 = K + 16
	aE = aD
	goto b
O:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aG != 0 {
		ab = d
		y = aG
		goto u
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17012653
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&16 == L {
		goto ah
	}
	aK = aH
	aL = L
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aL
	O = aK & 64
	if O != 0 {
		a5 = d
		af = O
		goto y
	}
	P = O
	goto P
ah:
	cf = m.G0
	aI = 16
	N = cf - aI
	m.G0 = N
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aJ
	cg = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	ch = Fn8581(m, cg)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + aI
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = ci
	aL = base.B2i32(base.B2i32(ch != 0) != 0)
	goto ai
Q:
	Q = 0
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	R = 910
	S = c
	T = 911
	w = c
	aM = Q
	aN = Q
ak:
	cv = m.G1
	if cv == 2 {
		goto al
	}
	aO = Q
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	V = aM
	W = aN
ao:
	cE = m.G1
	aQ = 0
	if base.B2i32(cE == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ap
	}
	aR = w
aq:
	cH = m.G1
	if cH == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = 1
	cR = m.G1
	if cR == aT {
		g = d
		h = P
		i = aT
		goto a
	}
	aU = aS
	goto R
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 24
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	R = cp
	S = cq
	T = cr
	w = cs
	aM = cu
	aN = ct
	goto ak
as:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = V
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	aS = 0
	goto c
al:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aO = cB
	goto am
an:
	cD = m.G0
	U = cD - 16
	m.G0 = U
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aP
	V = aP
	W = U
	goto ao
ap:
	m.StepsLeft = b - 1
	cF = Fn4142(m, V, R, S, T, w)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto as
	}
	aR = cF
	goto aq
ar:
	m.G0 = W + 16
	aS = aR
	goto c
S:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X != 0 {
		a6 = d
		ag = X
		goto E
	}
	Y = X
	goto T
U:
	m.StepsLeft = b - 1
	cU = Fn1346(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = d
		h = Y
		i = 2
		goto a
	}
	Z = cU
	goto V
W:
	m.G0 = c + 32
	m.StepsLeft = b
	return Z
p:
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	x = cY
	goto q
r:
	m.StepsLeft = b - 1
	Fn3986(m, x, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		g = x
		h = aa
		i = 3
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = 0
	c3 = m.G1
	if c3 == 2 {
		goto at
	}
	p = y
	aX = ac
au:
	da = m.G1
	if da == 2 {
		goto av
	}
	ad = ac
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	q = aX
	aZ = ac
ay:
	dj = m.G1
	if dj == 0 {
		goto az
	}
aA:
	dk = m.G1
	a0 = 0
	if base.B2i32(dk == a0)|base.B2i32(ad == a0) != 0 {
		goto aB
	}
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
aE:
	dn = m.G1
	if dn == 0 {
		goto aF
	}
	ae = q
aG:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ad == 1) != 0 {
		goto aH
	}
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
aK:
	dB = m.G1
	if dB == 1 {
		g = ab
		h = y
		i = 4
		goto a
	}
	goto w
at:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	p = c8
	aX = c9
	goto au
d:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = a3
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto aK
av:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ad = dg
	goto aw
ax:
	di = m.G0
	aY = di - 16
	m.G0 = aY
	q = aY
	aZ = base.B2i32(4294967287 < uint32(p-9))
	goto ay
az:
	if aZ != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4006(m, 16905017, q)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		a2 = q
		a3 = 0
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	do = Fn4120(m)
	a = m.M
	b = m.StepsLeft
	ae = do
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4135(m, ae, p)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dq = m.G1
	if dq == a1 {
		a2 = ae
		a3 = a1
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	z = dE
	goto A
B:
	m.StepsLeft = b - 1
	Fn3986(m, z, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		g = z
		h = af
		i = 5
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ah = 0
	dJ = m.G1
	if dJ == 2 {
		goto aL
	}
	r = ag
	a8 = ah
aM:
	dQ = m.G1
	if dQ == 2 {
		goto aN
	}
	ai = ah
aO:
	dX = m.G1
	if dX == 0 {
		goto aP
	}
	s = a8
	ba = ah
aQ:
	dZ = m.G1
	if dZ == 0 {
		goto aR
	}
aS:
	d0 = m.G1
	bb = 0
	if base.B2i32(d0 == bb)|base.B2i32(ai == bb) != 0 {
		goto aT
	}
aU:
	d2 = m.G1
	if d2 == 0 {
		goto aV
	}
aW:
	d3 = m.G1
	if d3 == 0 {
		goto aX
	}
	aj = s
aY:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(ai == 1) != 0 {
		goto aZ
	}
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
a2:
	eh = m.G1
	if eh == 1 {
		g = a6
		h = ag
		i = 6
		goto a
	}
	goto G
aL:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(a7)))
	dP = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	r = dO
	a8 = dP
	goto aM
e:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = be
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto a2
aN:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ai = dW
	goto aO
aP:
	dY = m.G0
	a9 = dY - 16
	m.G0 = a9
	s = a9
	ba = base.B2i32(4294967287 < uint32(r-9))
	goto aQ
aR:
	if ba != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4006(m, 16905017, s)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bd = s
		be = 0
		goto e
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	d4 = Fn4120(m)
	a = m.M
	b = m.StepsLeft
	aj = d4
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4135(m, aj, r)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d6 = m.G1
	if d6 == bc {
		bd = aj
		be = bc
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, b int32
	var u, e, aa, ab, F, ac, ad, bh, bi, bj, bk, bl, bm, bn, G, bo int32
	var ae, bp, af, ag, ah, H, I, J, bq, ai, v, l, n, K, L, N int32
	var aj, br, bs, O, ak, al, bt, am, P, w, h, Q, i, bu, an, R int32
	var bv, bw, bx, by, bz, ao, bA, bB, j, ap, bC, bD, bE, bF, bG, bH int32
	var bI, aq, bJ, ar, S, o, bK, bL, as, bM, bN, at, bO, bP, au, bQ int32
	var x, p, bR, av, bS, aw, bT, ax, ay, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, az, b4, b5, b6, b7, b8, y, q, b9, z, ca, aA, aB int32
	var aC, aD, aE, T, r, aF, A, B, cb, cc, cd, U, V, aG, ce, W int32
	var C, aH, cf, cg, ch, X, ci, cj, ck, cl, cm, aI, cn, co, k, aJ int32
	var cp, cq, cr, cs, ct, cu, cv, aK, cw, aL, Y, s, cx, cy, aM, cz int32
	var cA, aN, cB, cC, aO, cD, D, t, cE, aP, cF, aQ, cG, aR, aS, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aT, cR, cS, cT, aU, cU, cV int32
	var E, Z, aV, cW, cX, cY, aW, aX, aY, aZ, a0, a1, a2, cZ, c0, c1 int32
	var c2, c3, c4, f, c5, c6, c7 int32
	var a3 int64
	_, _ = bO, cB
	g = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	b = l0
	u = l1
	e = l2
	aa = g
	ab = g
	F = g
	ac = g
	ad = g
h:
	bh = m.G1
	if bh == 2 {
		goto i
	}
	G = g
j:
	bo = m.G1
	if bo == 0 {
		goto k
	}
	ah = g
	H = aa
	I = ab
	J = ac
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	ai = I
	v = F
n:
	l = u
	n = ah
	K = H
	L = ai
	N = J
	aj = ad
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	br = m.G1
	if br == 0 {
		goto p
	}
	P = l
	w = K
	h = L
	Q = N
	i = aj
q:
	bu = m.G1
	an = 0
	if base.B2i32(bu == an)|base.B2i32(G == an) != 0 {
		goto r
	}
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
	aB = P
	aC = w
	aD = Q
u:
	aE = aB
	T = aC
	r = h
	aF = v
	A = aD
	B = i
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	W = aE
	C = T
	aH = A
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(G == 1) != 0 {
		goto A
	}
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
c:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 32
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b = a9
	u = ba
	e = bb
	aa = bc
	ab = bd
	F = bg
	ac = be
	ad = bf
	goto h
d:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a2
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aZ
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 32
	m.StepsLeft = c
	return 0
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	G = bn
	goto j
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = bp - af
	ah = ag
	H = ae
	I = base.B2i32(uint32(ag) < uint32(e))
	J = af
	goto l
m:
	if I != 0 {
		ai = e
		v = b + 8
		goto n
	}
	aE = u
	T = H
	r = e
	aF = F
	A = J
	B = u
	goto v
p:
	if l != 0 {
		goto E
	}
	O = K
	ak = 0
F:
	al = O + 8
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = base.B2i32(al != bt)
	if am == 0 {
		goto G
	}
H:
	P = am
	w = O
	h = L - n
	Q = al
	i = ak
	goto q
E:
	if n != 0 {
		goto I
	}
J:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = bs
	ak = l + n
	goto F
I:
	base.MemoryCopy(m, l, N, n)
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto H
r:
	R = 0
	bv = m.G1
	if bv == 2 {
		goto K
	}
	j = w
	ap = R
L:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	aq = R
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	S = R
	o = ap
P:
	bK = m.G1
	if bK == 0 {
		goto Q
	}
	as = S
R:
	bM = m.G1
	if bM == 0 {
		goto S
	}
T:
	bT = m.G1
	ax = 0
	if base.B2i32(bT == ax)|base.B2i32(aq == ax) != 0 {
		goto U
	}
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
a:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
e:
	b7 = m.G1
	if b7 == 1 {
		aW = P
		aX = w
		aY = h
		aZ = v
		a0 = Q
		a1 = i
		a2 = 0
		goto d
	}
	goto s
K:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	j = bA
	ap = bB
	goto L
aa:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ay
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(az))) = j
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = o
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto e
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aq = bI
	goto N
O:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = base.B2i32(ar == 0)
	o = ar
	goto P
Q:
	if S != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	as = base.B2i32(bL != 1)
	goto R
S:
	if as != 0 {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	at = o - bN
	if uint32(at) <= 131071 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, _consts[9]))
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	x = bQ
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if x == au {
		goto T
	}
	p = x - 8
	bR = *(*int32)(unsafe.Add(a, uint32(x-4)))
	av = o - bR
	if 131071 < uint32(av) {
		x = p
		goto ac
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = int32(int64(bS) | int64(int32(1)<<(uint(int32(uint32(av)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if p == au {
		goto a
	}
	if aw != -1 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1515(m, 18697552, p)
	a = m.M
	c = m.StepsLeft
	goto a
ab:
	bO = 18697552
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = int32(int64(bP) | int64(int32(1)<<(uint(int32(uint32(at)>>12))%32)))
	goto a
U:
	ay = 0
	m.StepsLeft = c - 1
	Fn4006(m, 16938177, ay)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = c - 1
	Fn4534(m, o)
	a = m.M
	c = m.StepsLeft
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto e
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == v {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = ca - z
	if uint32(aA) < uint32(h) {
		l = i
		n = aA
		K = q
		L = h
		N = z
		aj = i
		goto o
	}
	aB = i
	aC = q
	aD = z
	goto u
ad:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	m.StepsLeft = c
	return e - h
w:
	if B != 0 {
		goto ae
	}
	U = T
	V = A
af:
	aG = r + V
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	ce = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = base.B2i32(uint32(aG) < uint32(ce))
	C = U
	aH = V
	goto x
ae:
	if r != 0 {
		goto ag
	}
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = cd
	V = cc
	goto af
ag:
	base.MemoryCopy(m, B, A, r)
	goto ah
y:
	if W != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cg == C+8 {
		goto ai
	}
aj:
	goto z
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aj
A:
	X = 0
	ci = m.G1
	if ci == 2 {
		goto ak
	}
	k = C
	aJ = X
al:
	cp = m.G1
	if cp == 2 {
		goto am
	}
	aK = X
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
	Y = X
	s = aJ
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	aM = Y
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
at:
	cG = m.G1
	aR = 0
	if base.B2i32(cG == aR)|base.B2i32(aK == aR) != 0 {
		goto au
	}
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
b:
	cK = m.G1
	if cK == 0 {
		goto az
	}
f:
	aU = 1
	cU = m.G1
	if cU == aU {
		aW = W
		aX = C
		aY = r
		aZ = aF
		a0 = aH
		a1 = B
		a2 = aU
		goto d
	}
	goto B
ak:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	co = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	k = cn
	aJ = co
	goto al
aA:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aS
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = k
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = s
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto f
am:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aK = cv
	goto an
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = base.B2i32(aL == 0)
	s = aL
	goto ap
aq:
	if Y != 0 {
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	aM = base.B2i32(cy != 1)
	goto ar
as:
	if aM != 0 {
		goto ax
	}
	cA = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = s - cA
	if uint32(aN) <= 131071 {
		goto aB
	}
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	cD = *(*int32)(unsafe.Add(a, _consts[10]))
	D = cD
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == aO {
		goto at
	}
	t = D - 8
	cE = *(*int32)(unsafe.Add(a, uint32(D-4)))
	aP = s - cE
	if 131071 < uint32(aP) {
		D = t
		goto aC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = int32(int64(cF) | int64(int32(1)<<(uint(int32(uint32(aP)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if t == aO {
		goto b
	}
	if aQ != -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1515(m, 18697552, t)
	a = m.M
	c = m.StepsLeft
	goto b
aB:
	cB = 18697552
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = int32(int64(cC) | int64(int32(1)<<(uint(int32(uint32(aN)>>12))%32)))
	goto b
au:
	aS = 0
	m.StepsLeft = c - 1
	Fn4006(m, 16938177, aS)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aA
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = c - 1
	Fn4534(m, s)
	a = m.M
	c = m.StepsLeft
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto f
C:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != b+8 {
		aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
		cW = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(E)+12)) = cW
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
		cX = *(*int32)(unsafe.Add(a, uint32(aV)))
		*(*int32)(unsafe.Add(a, uint32(b))) = cX
		goto c
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	m.StepsLeft = c
	return e
D:
	m.StepsLeft = c
	return e
}
func Fn1647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aC, aD, aE, aF, aG, v, aH, aI, aJ, aK, c, k, r, V, aL int32
	var aM, aN, aO, aP, aQ, aR, d, aS, n, aT, aU, W, X, Y, f, e int32
	var aV, J, Z, aW, aa, aX, aY, aZ, ab, a0, w, a1, a2, K, l, ac int32
	var a3, a4, a5, a6, ad, a7, o, a8, ae, a9, af, ba, bb, bc, bd, be int32
	var ag, bf, bg, x, ah, bh, bi, bj, bk, bl, bm, bn, ai, bo, bp, y int32
	var bq, aj, L, br, bs, p, bt, ak, bu, al, bv, bw, bx, by, bz, bA int32
	var am, bB, bC, bD, an, bE, N, bF, z, bG, bH, A, bI, bJ, bK, q int32
	var s, t, bL, bM, bN, O, B, C, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var D, bW, bX, bY, bZ, b0, b1, b2, P, b3, ao, b4, b5, E, b6, b7 int32
	var ap, b8, aq, b9, ar, as, ca, cb, cc, cd, ce, at, cf, cg, ch, ci int32
	var cj, au, ck, F, cl, cm, cn, Q, R, S, co, cp, cq, cr, cs, ct int32
	var cu, cv, G, cw, cx, cy, cz, cA, cB, cC, T, cD, av, cE, cF, H int32
	var cG, cH, aw, cI, ax, cJ, ay, az, cK, cL, cM, cN, cO, aA, cP, cQ int32
	var cR, cS, cT, aB, cU, U, cV, cW, cX, g, h, i, j, cY, cZ, c0 int32
	var c1, c2, c3, I, c4, c5, c6 int32
	u = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	c = l0
	k = l1
	r = u
	V = u
j:
	aL = m.G1
	if aL == 2 {
		goto k
	}
	d = u
l:
	aS = m.G1
	if aS != 0 {
		goto m
	}
	n = base.B2i32(c == 0)
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	Y = u
	f = r
	e = n
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
r:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(d == aa) != 0 {
		goto s
	}
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
v:
	aZ = m.G1
	if aZ != 0 {
		goto w
	}
	ab = c + 20
	if f&1 == 0 {
		goto x
	}
	w = ab
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		O = w
		B = f
		C = e
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K == 0 {
		Q = K
		R = f
		S = e
		goto A
	}
	l = K
	ac = base.B2i32(k&255 == 14)
B:
	a3 = m.G1
	if ac|a3 == 0 {
		goto C
	}
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	o = l
F:
	a8 = m.G1
	if base.B2i32(a8 == 0)&base.B2i32(uint32(o) <= 1073741823) != 0 {
		goto G
	}
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	N = o
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	z = N
b:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	A = z
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	q = A
	s = f
	t = e
c:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	O = q
	B = s
	C = t
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	F = O
T:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	Q = F
	R = B
	S = C
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
	U = Q
Y:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 8) != 0 {
		goto Z
	}
aa:
	cX = m.G1
	if cX == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = aH
	k = aI
	r = aK
	V = aJ
	goto j
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = j
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	m.StepsLeft = b
	return 0
k:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = aR
	goto l
m:
	n = V
	goto n
o:
	if n != 0 {
		q = c
		s = r
		t = n
		goto c
	}
	if c&3 != 0 {
		q = c
		s = r
		t = n
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		q = c
		s = r
		t = n
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	Y = X
	f = W
	e = X
	goto p
q:
	J = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17923944 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if Z != 0 {
		J = Z
		goto ac
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4012(m, e, 17923944)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		g = c
		h = f
		i = e
		j = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = c
	ac = e
	goto B
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = a0
	goto y
C:
	if k == 0 {
		z = l
		goto b
	}
	if k&3 != 0 {
		z = l
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a4&31 != 20 {
		z = l
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	a6 = Fn1648(m, k, l)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a7 = m.G1
	if a7 == ad {
		g = l
		h = f
		i = e
		j = ad
		goto a
	}
	o = a6
	goto F
G:
	ae = 1
	m.StepsLeft = b
	return o<<(uint(ae)%32) | ae
H:
	af = 0
	ba = m.G1
	if ba == 2 {
		goto ad
	}
	x = o
	ah = af
ae:
	bh = m.G1
	if bh == 2 {
		goto af
	}
	ai = af
ag:
	bo = m.G1
	if bo == 0 {
		goto ah
	}
	y = ah
ai:
	bq = m.G1
	aj = 0
	if base.B2i32(bq == aj)|base.B2i32(ai == aj) != 0 {
		goto aj
	}
	p = y
ak:
	bt = m.G1
	if bt == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		g = o
		h = f
		i = e
		j = 2
		goto a
	}
	N = an
	goto I
ad:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = bf
	ah = bg
	goto ae
am:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(am))) = x
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	an = 0
	goto d
af:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ai = bn
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	y = bp
	goto ai
aj:
	L = 1
	m.StepsLeft = b - 1
	br = Fn3245(m, y, L, L)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == L {
		goto am
	}
	p = br
	goto ak
al:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak&16384 != 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = x
	al = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = al
	an = p
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = ak&-16744449 | 32768
	al = x
	goto ao
J:
	m.StepsLeft = b
	return N
K:
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	A = bH
	goto L
M:
	m.StepsLeft = b - 1
	Fn3986(m, A, 16845223, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = A
		h = f
		i = e
		j = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn4013(m, q, 16793025)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = q
		h = s
		i = t
		j = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	D = 16839077
aq:
	bW = m.G1
	if bW == 2 {
		goto ar
	}
	P = 0
as:
	b3 = m.G1
	ao = 0
	if base.B2i32(b3 == ao)|base.B2i32(P == ao) != 0 {
		goto at
	}
	E = D
au:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(P == 1) != 0 {
		goto av
	}
	aq = E
aw:
	b9 = m.G1
	if b9 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		g = O
		h = B
		i = C
		j = 5
		goto a
	}
	F = au
	goto T
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	D = bV
	goto aq
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = as
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + at
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ar
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + at
	au = 0
	goto e
ar:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	P = b2
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn7540(m, D)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ar = D
		as = 0
		goto f
	}
	E = b4
	goto au
av:
	m.StepsLeft = b - 1
	b7 = Fn8428(m, E)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b8 = m.G1
	if b8 == ap {
		ar = E
		as = ap
		goto f
	}
	aq = b7
	goto aw
ax:
	au = aq
	goto e
U:
	m.StepsLeft = b - 1
	Fn3986(m, F, 16873466, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = F
		h = B
		i = C
		j = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cp = m.G1
	if cp == 2 {
		goto ay
	}
	G = 16839077
az:
	cw = m.G1
	if cw == 2 {
		goto aA
	}
	T = 0
aB:
	cD = m.G1
	av = 0
	if base.B2i32(cD == av)|base.B2i32(T == av) != 0 {
		goto aC
	}
	H = G
aD:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(T == 1) != 0 {
		goto aE
	}
	ax = H
aF:
	cJ = m.G1
	if cJ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		g = Q
		h = R
		i = S
		j = 7
		goto a
	}
	U = aB
	goto Y
ay:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	G = cv
	goto az
h:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = az
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aA
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ay
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aA
	aB = 0
	goto g
aA:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	T = cC
	goto aB
aC:
	m.StepsLeft = b - 1
	cE = Fn7540(m, G)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ay = G
		az = 0
		goto h
	}
	H = cE
	goto aD
aE:
	m.StepsLeft = b - 1
	cH = Fn8428(m, H)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cI = m.G1
	if cI == aw {
		ay = H
		az = aw
		goto h
	}
	ax = cH
	goto aF
aG:
	aB = ax
	goto g
Z:
	m.StepsLeft = b - 1
	Fn3986(m, U, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		g = U
		h = R
		i = S
		j = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1728(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, h, ai, aj, ak, al, am, an, i, J, K int32
	var r, L, N, ao, ap, aq, ar, as, at, au, s, av, aw, O, j, w int32
	var d, ax, P, k, p, ay, Q, R, q, t, az, S, aA, aB, aC, T int32
	var aD, aE, e, x, aF, U, aG, f, V, aH, W, l, y, aI, X, Y int32
	var z, A, aJ, aK, aL, aM, Z, aN, aO, aa, u, aP, aQ, ab, n, aR int32
	var B, aS, v, C, aT, aU, ac, c, aV, D, E, F, G, H, I, aW int32
	var aX, aY, aZ, a0, a1, o, a2, a3, a4 int32
	g = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	i = l0
	J = g
	K = g
	r = g
	L = g
	N = g
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	s = g
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	j = J
	w = K
	d = L
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	k = w
	p = N
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	q = i
	t = k
o:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(s == S) != 0 {
		goto p
	}
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	e = q
	x = t
c:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	f = j
	V = x
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
	l = V
	y = p
z:
	aI = m.G1
	if aI == 0 {
		goto A
	}
	z = r
	A = y
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
D:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
	aa = f
F:
	u = aa
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	ab = u
I:
	n = ab
d:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	v = e
	C = n
e:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	ac = C
L:
	c = ac
a:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = ai
	J = aj
	K = ak
	r = an
	L = al
	N = am
	goto g
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = I
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = G
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return 0
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto i
j:
	aw = m.G0
	O = aw - 32
	m.G0 = O
	j = 16779118
	w = base.B2i32(i == 0)
	d = O
	goto k
l:
	if w != 0 {
		c = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+93)))
	k = P
	p = P - 109
	goto m
n:
	switch p {
	case 0, 9:
		e = i
		x = k
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8:
		R = k
		goto N
	default:
	}
	Q = base.B2i32(k == 186)
	if k == 186 {
		e = i
		x = Q
		goto c
	}
	R = Q
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16894853
	q = d + 16
	t = R
	goto o
p:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16826169, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = q
		E = j
		F = t
		G = r
		H = p
		I = 0
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 195365
	*(*int32)(unsafe.Add(a, uint32(d))) = 16871287
	goto s
t:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, d)
	a = m.M
	b = m.StepsLeft
	T = 1
	aD = m.G1
	if aD == T {
		D = q
		E = j
		F = t
		G = r
		H = p
		I = T
		goto b
	}
	goto u
v:
	c = 16871260
	goto a
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if U != 0 {
		c = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f = aG
	V = U
	goto x
y:
	if f != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(e)+312))
		l = W
		y = base.B2i32(W == 0)
		goto z
	}
	v = 0
	C = f
	goto e
A:
	if y != 0 {
		n = f
		goto d
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	Y = 514
	z = base.B2i32(X&Y != Y)
	A = X
	goto B
C:
	if z != 0 {
		goto O
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if aK == 1 {
		aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
		u = aL
		goto G
	}
O:
	if A&1 != 0 {
		n = f
		goto d
	}
	goto D
E:
	Z = 1
	m.StepsLeft = b - 1
	aN = Fn1670(m, l, Z)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == Z {
		D = e
		E = f
		F = l
		G = z
		H = A
		I = 2
		goto b
	}
	aa = aN
	goto F
H:
	if u != 0 {
		c = u
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ab = aQ
	goto I
J:
	switch n - 100 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if n == 516 {
		c = 16926004
		goto a
	}
	B = n & 255
	aS = base.B2i32(uint32(B) <= 28)
	if uint32(B) <= 28 {
		v = B
		C = aS
		goto e
	}
	c = 16824111
	goto a
Q:
	c = 16881240
	goto a
P:
	c = 16881218
	goto a
K:
	if int32(1)<<(uint(v)%32)&21037060 == 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[14])))
		ac = aU
		goto L
	}
	c = 16824111
	goto a
M:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn1922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aJ, aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, aU, aV, e int32
	var p, h, q, aa, I, r, J, aW, aX, aY, aZ, a0, a1, a2, s, a3 int32
	var a4, t, a5, ab, ac, a6, a7, u, a8, ad, ae, af, ag, c, k, i int32
	var ah, a9, ba, bb, v, w, bc, bd, ai, be, f, bf, aj, ak, K, al int32
	var am, an, ao, bg, x, y, L, z, N, bh, bi, bj, ap, aq, ar, as int32
	var at, bk, au, av, bl, l, A, B, bm, C, aw, bn, ax, ay, az, D int32
	var aA, bo, aB, aC, O, aD, bp, aE, aF, n, bq, P, Q, R, S, T int32
	var U, br, bs, bt, bu, bv, bw, g, bx, by, bz int32
	var bA, bB, E, V, bC, W, o, F, aG, aH, aI, G, X, bD, H, Y int64
	var Z int64
	j = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	e = l0
	p = l1
	h = l2
	E = l3
	q = j
	aa = j
	I = j
	r = j
	J = j
	V = 0
e:
	aW = m.G1
	if aW == 2 {
		goto f
	}
	s = j
g:
	a3 = m.G1
	if a3 == 0 {
		goto h
	}
	t = aa
i:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(s == ab) != 0 {
		goto j
	}
	W = V
k:
	a7 = m.G1
	if a7 != 0 {
		goto l
	}
	u = base.B2i32(W < 0)
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	ad = u
	ae = I
	af = r
o:
	o = E
	ag = q
	c = ad
	k = ae
	i = af
	ah = J
	F = W
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	v = ag
	w = ah
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	f = v
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	G = o
	x = f
	y = c
	L = k
	z = i
	N = w
	X = F
v:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
	H = X
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	aq = x
z:
	ar = aq
	as = y
	at = z
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	l = ar
	A = as
	B = at
b:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	ax = l
	ay = A
D:
	az = e
	D = ax
	aA = ay
E:
	bo = m.G1
	if bo == 0 {
		goto F
	}
	aC = az
	O = D
	aD = aA
G:
	bp = m.G1
	if bp == 0 {
		goto H
	}
	aF = aD
I:
	n = aF
a:
	bq = m.G1
	if bq == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 48
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bB = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e = aO
	p = aP
	h = aQ
	E = bA
	q = aR
	aa = aS
	I = aV
	r = aT
	J = aU
	V = bB
	goto e
c:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = U
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = R
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 48
	m.StepsLeft = b
	return 0
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	s = a2
	goto g
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = a4
	goto i
j:
	ac = 0
	m.StepsLeft = b - 1
	bC = Fn9694(m, t, E, ac)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		Y = E
		P = q
		Q = t
		R = I
		S = r
		T = J
		Z = V
		U = ac
		goto c
	}
	W = bC
	goto k
l:
	u = t
	goto m
n:
	if u != 0 {
		ar = q
		as = u
		at = r
		goto A
	}
	ad = h
	ae = p
	af = 0
	goto o
q:
	ba = *(*int32)(unsafe.Add(a, _consts[15]))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = bb
	w = ba
	goto r
s:
	m.StepsLeft = b - 1
	bd = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, v, k, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	be = m.G1
	if be == ai {
		Y = o
		P = v
		Q = c
		R = k
		S = i
		T = w
		Z = F
		U = ai
		goto c
	}
	f = bd
	goto t
u:
	if f == c {
		goto K
	}
	aj = 0
	ak = base.B2i32(aj <= f)
	if ak == aj {
		goto L
	}
	if f == 0 {
		goto M
	}
	aG = base.I64_extend_i32_u(f)
	aH = aG + o
	al = c - f
	am = f + k
	an = f + i
	ao = ak
	aI = aG
N:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = aH
	x = bg
	y = al
	L = am
	z = an
	N = ao
	X = aI
	goto v
K:
	l = c
	A = c
	B = i
	goto b
L:
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	if K == 27 {
		aH = o
		al = c
		am = k
		an = i
		ao = K
		aI = F
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	l = f
	A = c
	B = 0
	goto b
M:
	l = 0
	A = c
	B = i
	goto b
w:
	m.StepsLeft = b - 1
	bD = Fn9694(m, x, G, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		Y = G
		P = x
		Q = y
		R = L
		S = z
		T = N
		Z = X
		U = 2
		goto c
	}
	H = bD
	goto x
y:
	ap = base.B2i32(0 <= H)
	if 0 <= H {
		o = G
		ag = ap
		c = y
		k = L
		i = z
		ah = N
		F = H
		goto p
	}
	aq = ap
	goto z
B:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = av
	bl = base.B2i32(h == -1)
	if h == -1 {
		n = au
		goto a
	}
	az = bl
	D = av
	aA = au
	goto E
C:
	C = l + B
	if C == h {
		n = 0
		goto a
	}
	aw = base.B2i32(0 <= C)
	if 0 <= C {
		aC = e
		O = C
		aD = aw
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = bn
	ay = aw
	goto D
F:
	aB = 8458
	switch D - 60 {
	case 0, 8:
		n = aB
		goto a
	case 1, 2, 3, 4, 5, 6, 7:
		goto O
	default:
	}
	if D == 29 {
		n = aB
		goto a
	}
O:
	m.StepsLeft = b
	return 266
H:
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 0
	aE = h - O
	if aE != 0 {
		goto P
	}
Q:
	aF = 522
	goto I
P:
	base.MemoryFill(m, p+O, int32(0), aE)
	goto Q
J:
	m.StepsLeft = b
	return n
}
func Fn1925(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, ar, e, P, t int32
	var Q, u, v, as, at, au, av, aw, ax, ay, f, az, aA, R, aB, b int32
	var w, aC, S, aD, aE, G, aF, x, aG, y, T, U, aH, V, aI, W int32
	var X, z, H, A, I, aJ, Y, aK, aL, d, Z, aa, ab, aM, J, aN int32
	var aO, aP, B, h, s, i, aQ, aR, aS, K, aT, aU, C, aV, aW, aX int32
	var ac, aY, aZ, a0, D, E, a1, a2, a3, L, a4, N, F, a5, ad, a6 int32
	var ae, af, ag, a7, a8, a9, ba, bb, O, bc, j, k, l, n, o, p int32
	var bd, be, bf, bg, bh, bi, q, bj, bk, bl int32
	r = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	e = l0
	P = l1
	t = r
	Q = r
	u = r
	v = r
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	f = r
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	b = P
	w = Q
i:
	aC = m.G1
	S = 0
	if base.B2i32(aC == S)|base.B2i32(f == S) != 0 {
		goto j
	}
	G = w
k:
	aF = m.G1
	if aF != 0 {
		goto l
	}
	x = base.B2i32(G == 0)
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	z = e
	H = t
	A = x
	I = u
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	aL = m.G1
	if aL == 0 {
		O = A
		goto c
	}
	d = z
	Z = H
	aa = A
	ab = I
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	B = Z
	h = aa
	s = ab
	i = v
t:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	K = B
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	C = K
x:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	ac = C
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	D = ac
	E = s
B:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
	L = D
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	af = L
	ag = E
F:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 5) != 0 {
		goto G
	}
b:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
I:
	O = h
c:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = am
	P = ar
	t = an
	Q = ao
	u = ap
	v = aq
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = p
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	m.StepsLeft = c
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
	aA = m.G0
	R = aA + -64
	m.G0 = R
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = R
	w = aB
	goto i
j:
	m.StepsLeft = c - 1
	aD = Fn9692(m, w)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		j = e
		k = t
		l = w
		n = u
		o = v
		p = 0
		goto a
	}
	G = aD
	goto k
l:
	x = G
	goto m
n:
	if x != 0 {
		d = e
		Z = t
		aa = x
		ab = u
		goto r
	}
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	T = *(*int32)(unsafe.Add(a, uint32(e)+32))
	U = b + 48
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	if aH != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 18889156
K:
	if uint32(y) <= 76 {
		goto L
	}
	V = 0
M:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[19]))))
	W = aI + 18663584
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	if T != 0 {
		goto N
	}
	X = 17012653
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 16907559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 45852
	z = b + 32
	H = U
	A = 1034
	I = W
	goto o
L:
	V = y
	goto M
N:
	X = T
	goto O
p:
	m.StepsLeft = c - 1
	Fn1651(m, 1034, 16819334, z)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aK = m.G1
	if aK == Y {
		j = z
		k = H
		l = A
		n = I
		o = v
		p = Y
		goto a
	}
	goto q
s:
	J = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aN&8 == J {
		O = J
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	B = aP
	h = J
	s = b + 60
	i = aO
	goto t
u:
	m.StepsLeft = c - 1
	aR = m.T0[i].(func(*base.Module, int32, int32) int32)(m, B, s)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = d
		k = B
		l = h
		n = s
		o = i
		p = 2
		goto a
	}
	K = aR
	goto v
w:
	if K != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = aU
	goto x
y:
	m.StepsLeft = c - 1
	aW = Fn9692(m, C)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		j = d
		k = C
		l = h
		n = s
		o = i
		p = 3
		goto a
	}
	ac = aW
	goto z
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[20]))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = a0
	E = aZ
	goto B
C:
	m.StepsLeft = c - 1
	a2 = m.T0[E].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = d
		k = D
		l = h
		n = E
		o = i
		p = 4
		goto a
	}
	L = a2
	goto D
E:
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	a5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a5 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 18889156
P:
	if uint32(F) <= 76 {
		goto Q
	}
	ad = 0
R:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[19]))))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = a6 + 18663584
	if N != 0 {
		goto S
	}
	ae = 17012653
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16872240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = 45866
	af = N
	ag = F
	goto F
Q:
	ad = F
	goto R
S:
	ae = N
	goto T
G:
	m.StepsLeft = c - 1
	Fn1651(m, 4106, 16819334, b)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		j = d
		k = af
		l = h
		n = ag
		o = i
		p = 5
		goto a
	}
	goto b
H:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	bb = ba & 65527
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(bb)
	goto I
J:
	m.G0 = b - -64
	m.StepsLeft = c
	return O
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1656(m, d, b)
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
	aX = *(*int32)(unsafe.Add(a, _consts[21]))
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
	a4 = 18697960
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ac - K
	a5 = 18697996
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ad
	ae = ad
	af = ac
	goto H
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[25]))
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
func Fn2081(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, al, am, b, j int32
	var I, J, K, B, C, an, ao, ap, aq, ar, as, at, k, au, av, L int32
	var N, D, d, q, aw, r, ax, O, ay, az, l, aA, P, Q, aB, aC int32
	var aD, aE, R, aF, aG, aH, s, i, n, o, aI, aJ, S, aK, t, aL int32
	var E, aM, aN, aO, T, aP, u, f, aQ, p, U, aR, V, aS, aT, W int32
	var X, Y, aU, F, G, aV, aW, Z, aX, aY, aa, aZ, H, a0, v, w int32
	var x, y, z, A, a1, a2, a3, a4, a5, a6, g, a7, a8, a9 int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	b = l0
	j = l1
	I = h
	J = h
	K = h
	B = h
	C = h
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	k = h
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	D = I
	d = J
	q = K
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	r = D
j:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(k == O) != 0 {
		goto k
	}
l:
	az = m.G1
	if az == 0 {
		H = r
		goto b
	}
	l = r
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	s = l
	i = q
	n = B
	o = C
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	t = s
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	u = j
	f = t
s:
	aQ = m.G1
	if aQ|u == 0 {
		goto t
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	W = u
	X = f
	Y = i
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	F = W
	G = X
y:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	Z = G
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
D:
	H = Z
b:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ag
	j = am
	I = ah
	J = ai
	K = aj
	B = ak
	C = al
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	m.StepsLeft = c
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	k = at
	goto f
g:
	av = m.G0
	L = av - 32
	m.G0 = L
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+68)))
	D = N
	d = L
	q = base.B2i32(N < 19)
	goto h
i:
	if q != 0 {
		l = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 79632
	*(*int32)(unsafe.Add(a, uint32(d))) = 16837980
	r = 11
	goto j
k:
	m.StepsLeft = c - 1
	Fn1651(m, 11, 16912702, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		v = j
		w = r
		x = q
		y = B
		z = C
		A = 0
		goto a
	}
	goto l
n:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(P)
	Q = 1
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+70)))
	*(*uint16)(unsafe.Add(a, uint32(l<<(uint(Q)%32)+b+72))) = uint16(aB)
	aC = l + Q
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aE = aD & 249
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	R = b + 120
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(R+l<<2))) = aF
	*(*uint16)(unsafe.Add(a, uint32(b)+70)) = uint16(P)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = aH
	i = b + 116
	n = R
	o = aG
	goto o
p:
	m.StepsLeft = c - 1
	aJ = Fn2088(m, s, j, i, o)
	a = m.M
	c = m.StepsLeft
	S = 1
	aK = m.G1
	if aK == S {
		v = j
		w = s
		x = i
		y = n
		z = o
		A = S
		goto a
	}
	t = aJ
	goto q
r:
	if t != 0 {
		Z = t
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E)+24)))
	if aM != 0 {
		goto F
	}
G:
	T = *(*int32)(unsafe.Add(a, uint32(E)+72))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T)+28)))
	u = base.B2i32(aP&32 == 0)
	f = T
	goto s
F:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if aN == aO {
		H = 0
		goto b
	}
	goto G
t:
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = *(*int32)(unsafe.Add(a, uint32(p)+144))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	aR = *(*int32)(unsafe.Add(a, uint32(p)+128))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = V
	W = p
	X = V
	Y = U
	goto w
u:
	m.StepsLeft = c - 1
	Fn1712(m, f)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		v = u
		w = f
		x = i
		y = n
		z = o
		A = 2
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 79646
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16837980
	F = d + 16
	G = 11
	goto y
z:
	m.StepsLeft = c - 1
	Fn1651(m, 11, 16912702, F)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = F
		w = G
		x = Y
		y = n
		z = o
		A = 3
		goto a
	}
	goto A
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aa = aY - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aa)
	aZ = *(*int32)(unsafe.Add(a, uint32(n+base.I32_extend8_s(aa)<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	goto D
E:
	m.G0 = d + 32
	m.StepsLeft = c
	return H
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = Fn1677(m, c, k)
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
	aY = Fn1662(m, k)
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
	Fn1656(m, c, e)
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
	be = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bl = 18697960
	bm = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bm - S
	bn = 18697996
	bo = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = bo - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aq
	ar = aq
	goto N
P:
	bq = *(*int32)(unsafe.Add(a, _consts[25]))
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
func Fn2161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, l, W, X, Y, Z, x, y, D, g, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, h, aj, E, ak, F, al, am int32
	var n, an, G, H, ao, ap, o, aq, ar, p, as, at, I, au, f, av int32
	var aw, ax, q, ay, az, aA, c, aB, aC, r, aD, aE, aF, z, aG, aH int32
	var aI, A, aJ, aK, aL, B, aM, J, K, aN, aO, s, aP, aQ, aR, t int32
	var aS, L, u, aT, d, aU, i, j, k, aV, aW, aX, aY, aZ, a0, v int32
	var a1, a2, a3 int32
	var N, O, P, Q, C int64
	_, _ = aH, aK
	w = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	x = l0
	y = l1
	D = w
	g = w
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	e = w
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	h = D
j:
	aj = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	H = h
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	o = H
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	p = o
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	f = p
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	q = g
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	c = f
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	r = q
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	z = r
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	J = c
	K = z
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	s = J
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	t = s
H:
	aS = m.G1
	if t != 0 {
		goto I
	}
	L = 1
J:
	if L == 0 {
		d = t
		goto b
	}
	u = t
c:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	d = u
b:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	x = W
	y = Z
	D = X
	g = Y
	goto f
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = k
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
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
	e = ag
	goto h
i:
	ai = *(*int32)(unsafe.Add(a, _consts[26]))
	h = ai
	goto j
k:
	E = aj
	goto l
m:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(e == F) != 0 {
		goto M
	}
	n = h
N:
	an = m.G1
	if n != 0 {
		goto O
	}
	G = 1
P:
	if G == 0 {
		u = n
		goto c
	}
	H = n
	goto n
M:
	m.StepsLeft = b - 1
	al = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		i = h
		j = g
		k = 0
		goto a
	}
	n = al
	goto N
O:
	G = an
	goto P
o:
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	o = base.B2i32(ap == 0)
	goto p
q:
	if o != 0 {
		J = o
		K = g
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, _consts[28]))
	p = ar
	goto r
s:
	m.StepsLeft = b - 1
	at = m.T0[p].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	I = 1
	au = m.G1
	if au == I {
		i = p
		j = g
		k = I
		goto a
	}
	f = at
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(aw) <= 23 {
		goto Q
	}
R:
	N = *(*int64)(unsafe.Add(a, _consts[30]))
	if N <= 0 {
		goto d
	}
	O = base.I64_extend_i32_s(f)
	P = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if N-O <= P {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
d:
	ax = *(*int32)(unsafe.Add(a, _consts[27]))
	q = ax
	goto v
Q:
	*(*int32)(unsafe.Add(a, _consts[29])) = 24
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	Q = *(*int64)(unsafe.Add(a, _consts[32]))
	if Q == 0 {
		goto d
	}
	if P < Q-O {
		goto d
	}
	u = f
	goto c
w:
	m.StepsLeft = b - 1
	az = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		i = f
		j = q
		k = 2
		goto a
	}
	c = az
	goto x
y:
	if c == 0 {
		u = c
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	r = aC
	goto z
A:
	m.StepsLeft = b - 1
	aE = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = c
		j = r
		k = 3
		goto a
	}
	z = aE
	goto B
C:
	aH = 18697960
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	A = aI + z
	*(*int32)(unsafe.Add(a, _consts[23])) = A
	aJ = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(aJ) < uint32(A) {
		goto T
	}
U:
	aK = 18697996
	aL = *(*int32)(unsafe.Add(a, _consts[24]))
	B = aL + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = B
	aM = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(B) <= uint32(aM) {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = B
	d = c
	goto b
T:
	*(*int32)(unsafe.Add(a, _consts[33])) = A
	goto U
E:
	aO = *(*int32)(unsafe.Add(a, _consts[27]))
	s = aO
	goto F
G:
	m.StepsLeft = b - 1
	aQ = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = s
		j = K
		k = 4
		goto a
	}
	t = aQ
	goto H
I:
	L = aS
	goto J
K:
	m.StepsLeft = b
	return 7
L:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	m.StepsLeft = b
	return 0
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, az, c int32
	var o, h, R, S, T, z, A, aA, aB, aC, aD, aE, aF, aG, j, aH int32
	var aI, U, V, W, B, F, f, aJ, X, aK, Y, Z, aL, aM, aN, p int32
	var aO, aa, aP, aQ, aR, G, aS, H, I, J, i, aT, aU, aV, d, aW int32
	var ab, ac, aX, aY, k, C, D, aZ, a0, a1, a2, a3, a4, a5, K, a6 int32
	var ad, ae, L, af, ag, ah, ai, N, aj, O, a7, a8, a9, P, ak, ba int32
	var bb, al, E, bc, q, r, s, t, u, v, w, x, bd, be, bf, bg int32
	var bh, bi, g, bj, bk, bl int32
	var bm, Q, am, l, y int64
	n = 0
	an = m.G1
	if an == 2 {
		goto c
	}
	c = l0
	o = l1
	h = l2
	R = n
	S = n
	T = n
	z = n
	A = n
	Q = 0
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	j = n
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	B = R
	F = S
	f = T
h:
	aJ = m.G1
	if B != 0 {
		goto i
	}
	X = 1
j:
	if X != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	p = F
	l = Q
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	G = B
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	J = o
	i = G
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	d = J
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	k = p
	C = z
	D = A
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 4) != 0 {
		goto A
	}
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	K = h
D:
	a6 = m.G1
	if a6 == 0 {
		goto E
	}
	N = c
	aj = i
	O = k
F:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 5) != 0 {
		goto G
	}
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	P = N
	ak = O
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	al = ak
L:
	E = al
b:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 40
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bm = *(*int64)(unsafe.Add(a, uint32(e)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+36))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = as
	o = az
	h = at
	R = au
	S = av
	T = aw
	z = ax
	A = ay
	Q = bm
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = x
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 40
	m.StepsLeft = b
	return 0
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	j = aG
	goto f
g:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+140))
	B = base.B2i32(U < W)
	F = W
	f = V
	goto h
i:
	X = aJ
	goto j
k:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(j == Y) != 0 {
		goto N
	}
O:
	aM = m.G1
	if aM == 0 {
		goto P
	}
	goto l
N:
	Z = 0
	m.StepsLeft = b - 1
	Fn1718(m, c, 16834014, Z)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		q = c
		r = o
		s = h
		t = B
		u = F
		v = z
		w = A
		y = Q
		x = Z
		goto a
	}
	goto O
P:
	m.StepsLeft = b
	return 0
m:
	am = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = am&-69 | 64
	p = 0
	l = am
	goto n
o:
	m.StepsLeft = b - 1
	Fn2327(m, c, o, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		q = c
		r = o
		s = h
		t = B
		u = p
		v = z
		w = A
		y = l
		x = aa
		goto a
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = l
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = aR
	goto r
s:
	if G != 0 {
		E = p
		goto b
	}
	H = o
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if I != 0 {
		H = I
		goto Q
	}
	J = I
	i = H
	goto t
u:
	m.StepsLeft = b - 1
	aU = Fn1677(m, f, 80)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		q = c
		r = J
		s = h
		t = i
		u = p
		v = z
		w = A
		y = l
		x = 2
		goto a
	}
	d = aU
	goto v
w:
	if d == 0 {
		E = p
		goto b
	}
	ab = d + 4
	ac = 0
	base.MemoryFill(m, ab, ac, int32(76))
	aX = 200
	*(*uint16)(unsafe.Add(a, uint32(d)+38)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	aY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	k = ab
	C = aY
	D = d + 34
	goto x
y:
	m.StepsLeft = b - 1
	Fn2487(m, c, C, D, k)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		q = c
		r = d
		s = h
		t = i
		u = k
		v = C
		w = D
		y = l
		x = 3
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn2488(m, c, d, i, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		q = c
		r = d
		s = h
		t = i
		u = k
		v = C
		w = D
		y = l
		x = 4
		goto a
	}
	goto B
C:
	a4 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	K = base.B2i32(a5 == 0)
	goto D
E:
	if K != 0 {
		P = c
		ak = k
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+552))
	if ad == 0 {
		goto R
	}
	ag = ad
	ah = i
	ai = k
S:
	N = ag
	aj = ah
	O = ai
	goto F
R:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	af = 0
	if L != 0 {
		E = af
		goto b
	}
	ag = ae
	ah = L
	ai = af
	goto S
G:
	m.StepsLeft = b - 1
	Fn1653(m, f, d)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		q = N
		r = d
		s = K
		t = aj
		u = O
		v = C
		w = D
		y = l
		x = 5
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(P)+60))
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = bb - 1
	al = d
	goto L
M:
	m.StepsLeft = b
	return E
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, b int32
	var j, l, D, w, E, x, y, ap, aq, ar, as, at, au, av, n, aw int32
	var ax, F, ay, p, f, az, G, aA, H, I, z, aB, J, aC, aD, K int32
	var g, aE, L, aF, N, O, aG, P, d, q, aH, Q, aI, R, aJ, aK int32
	var aL, S, aM, o, T, U, aN, aO, aP, A, aQ, r, aR, aS, k, V int32
	var W, aT, X, B, aU, Y, aV, aW, Z, aa, ab, aX, aY, aZ, C, a0 int32
	var s, t, u, v, a1, a2, a3, a4, a5, a6, h, a7, a8, a9 int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	b = l0
	j = l1
	l = l2
	D = i
	w = i
	E = i
	x = i
	y = i
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	n = i
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	p = D
	f = E
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	z = p
j:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(n == J) != 0 {
		goto k
	}
	K = z
l:
	g = K
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	d = w
	q = x
o:
	aH = m.G1
	if q != 0 {
		goto p
	}
	Q = 1
q:
	if Q != 0 {
		goto r
	}
s:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+112))
	o = S
	T = base.B2i32(S < aM)
u:
	if T != 0 {
		goto v
	}
	U = 1
w:
	if U != 0 {
		goto x
	}
	r = g
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	V = r
A:
	W = V
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
	aa = W
	ab = o
D:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
H:
	m.StepsLeft = c
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ah
	j = ao
	l = ai
	D = aj
	w = ak
	E = al
	x = am
	y = an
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
	h = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 32
	m.StepsLeft = c
	return
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	n = av
	goto f
g:
	ax = m.G0
	F = ax - 16
	m.G0 = F
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = ay
	f = F
	goto h
i:
	if p != 0 {
		g = p
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto I
	}
	I = G
J:
	z = I
	goto j
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	H = aA | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(H)
	I = H
	goto J
k:
	m.StepsLeft = c - 1
	aC = Fn1838(m, b)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		s = z
		t = w
		u = x
		v = 0
		goto a
	}
	K = aC
	goto l
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if L == 0 {
		goto K
	}
	O = L - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(O)
	aG = *(*int32)(unsafe.Add(a, uint32(O&255<<2+b)+132))
	P = aG
L:
	d = P
	q = base.B2i32(1 < j)
	goto o
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	N = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	P = N
	goto L
p:
	Q = aH
	goto q
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
N:
	goto s
M:
	m.StepsLeft = c - 1
	Fn1718(m, b, 16910298, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		s = g
		t = d
		u = q
		v = R
		goto a
	}
	goto N
t:
	o = q
	T = y
	goto u
v:
	U = aK
	goto w
x:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
	A = g
P:
	aQ = m.G1
	if aQ == 0 {
		W = A
		goto B
	}
	r = A
	goto y
O:
	m.StepsLeft = c - 1
	aO = Fn1851(m, g, 146, j, d, l)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = g
		t = d
		u = o
		v = 2
		goto a
	}
	A = aO
	goto P
z:
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = o + 1
	aS = *(*int32)(unsafe.Add(a, uint32(r)+104))
	k = aS + o*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = 146
	V = k
	goto A
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X != 0 {
		goto Q
	}
	B = b
R:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(B)+27)))
	Y = aU | 2
	*(*uint16)(unsafe.Add(a, uint32(B)+27)) = uint16(Y)
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aW+l<<4)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	aa = Z
	ab = Y
	goto D
Q:
	B = X
	goto R
E:
	m.StepsLeft = c - 1
	Fn2301(m, b, 16904523, f)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		s = aa
		t = d
		u = ab
		v = 3
		goto a
	}
	goto F
G:
	if d == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if 7 < uint32(C) {
		goto b
	}
	a0 = C + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(C<<2+b)+132)) = d
b:
	m.G0 = f + 16
	goto H
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1718(m, r, 16779118, Q)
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
	aJ = Fn1677(m, b, v)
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
	Fn1718(m, E, 16779118, 0)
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
func Fn2436(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, aI, b, d int32
	var T, U, V, W, X, aJ, aK, aL, aM, aN, aO, aP, k, aQ, aR, aS int32
	var aT, Y, Z, G, aa, g, y, o, l, n, aU, ab, H, aV, ac, aW int32
	var aX, ad, I, aY, ae, af, ag, J, K, e, aZ, ah, ai, a0, a1, aj int32
	var L, z, a2, a3, a4, A, B, p, ak, a5, a6, q, a7, a8, a9, N int32
	var al, am, O, P, Q, ba, bb, C, bc, an, bd, ao, ap, R, be, bf int32
	var bg, D, bh, bi, aq, ar, h, bj, bk, as, bl, E, at, au, bm, av int32
	var bn, bo, aw, bp, S, bq, br, F, r, s, t, u, v, w, x, bs int32
	var bt, bu, bv, bw, bx, i, by, bz, bA int32
	j = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	b = l0
	d = l1
	T = j
	U = j
	V = j
	W = j
	X = j
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	k = j
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	g = T
	y = U
	o = V
	l = W
	n = X
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	H = y
k:
	aV = m.G1
	ac = 0
	if base.B2i32(aV == ac)|base.B2i32(k == ac) != 0 {
		goto l
	}
	ad = H
m:
	I = ad
b:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	J = g
	K = I
	e = o
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	L = J
	z = K
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	A = z
	B = n
u:
	p = L
	ak = l
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	q = ak
x:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	al = p
B:
	am = al
	O = A
	P = q
	Q = B
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	C = am
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	R = C
G:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	D = R
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
	aq = b
K:
	ar = aq
	h = D
L:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+112))
	E = as
	at = base.B2i32(as < bl)
N:
	if at != 0 {
		goto O
	}
	au = 1
P:
	if au != 0 {
		goto Q
	}
	S = E
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
c:
	m.StepsLeft = c
	return
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aC
	d = aI
	T = aD
	U = aE
	V = aF
	W = aG
	X = aH
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	m.StepsLeft = c
	return
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto g
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+d<<4)+12))
	Y = int32(1) << (uint(d) % 32)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		goto T
	}
	G = b
U:
	aa = *(*int32)(unsafe.Add(a, uint32(G)+92))
	g = G
	y = aa
	o = Y
	l = Y & aa
	n = aT
	goto i
T:
	G = Z
	goto U
j:
	if l != 0 {
		I = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = y | o
	ab = base.B2i32(d != 1)
	if d != 1 {
		I = ab
		goto b
	}
	H = ab
	goto k
l:
	m.StepsLeft = c - 1
	aW = Fn1735(m, g)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = b
		s = g
		t = H
		u = o
		v = l
		w = n
		x = 0
		goto a
	}
	ad = aW
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ae | o
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag = af + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	J = ag
	K = ae
	e = af
	goto o
p:
	ah = 0
	m.StepsLeft = c - 1
	Fn2437(m, b, d, e, ah, ah)
	a = m.M
	c = m.StepsLeft
	ai = 1
	a0 = m.G1
	if a0 == ai {
		r = b
		s = J
		t = K
		u = e
		v = l
		w = n
		x = ai
		goto a
	}
	goto q
r:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	L = aj
	z = base.B2i32(aj == 0)
	goto s
t:
	if z != 0 {
		am = L
		O = z
		P = l
		Q = n
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = a4
	B = a3 + 1
	goto u
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = a6
	goto x
y:
	m.StepsLeft = c - 1
	Fn2438(m, b, q, 0, e, B, A)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = b
		s = p
		t = A
		u = e
		v = q
		w = B
		x = 2
		goto a
	}
	goto z
A:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 0 {
		p = N
		ak = q
		goto v
	}
	al = N
	goto B
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = bb
	goto E
F:
	if C != 0 {
		ar = b
		h = C
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto V
	}
	ap = an
W:
	R = ap
	goto G
V:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	ao = bd | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(ao)
	ap = ao
	goto W
H:
	m.StepsLeft = c - 1
	bf = Fn1838(m, b)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		r = b
		s = R
		t = O
		u = e
		v = P
		w = Q
		x = 3
		goto a
	}
	D = bf
	goto I
J:
	bi = base.B2i32(D == 0)
	if D == 0 {
		goto c
	}
	aq = bi
	goto K
M:
	E = ar
	at = e
	goto N
O:
	au = bj
	goto P
Q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 4) != 0 {
		goto X
	}
	aw = E
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	S = aw
	goto R
X:
	av = 0
	m.StepsLeft = c - 1
	bn = Fn1851(m, h, 155, d, av, av)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		r = E
		s = h
		t = O
		u = e
		v = P
		w = Q
		x = 4
		goto a
	}
	aw = bn
	goto Y
Z:
	m.StepsLeft = c
	return
S:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = S + 1
	br = *(*int32)(unsafe.Add(a, uint32(h)+104))
	F = br + S*20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F))) = 155
	goto c
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = 18698356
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[35]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[35]))))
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
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[35]))))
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
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[35]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[35]))))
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
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ck, cl, cm, cn, co, u, cp, cq, cr, cs, ct, g, I, a2, ag int32
	var a3, cu, cv, cw, cx, cy, cz, cA, v, cB, a4, J, ah, k, cC, a5 int32
	var a6, cD, cE, cF, cG, cH, K, cI, cJ, cK, cL, ai, aj, w, a7, cM int32
	var cN, cO, cP, cQ, cR, cS, a8, cT, cU, ak, al, cV, a9, cW, cX, ba int32
	var cY, cZ, c0, c1, c2, c3, c4, L, c5, c6, c7, bb, c8, f, c9, bc int32
	var l, h, d, c, x, da, bd, am, db, be, dc, dd, an, de, df, dg int32
	var bf, N, bg, dh, bh, di, dj, dk, dl, dm, bi, dn, bj, do, bk, bl int32
	var dp, dq, dr, ao, ap, ds, aq, bm, ar, dt, bn, bo, as, du, at, O int32
	var bp, dv, dw, bq, dx, dy, au, br, dz, dA, dB, bs, bt, bu, P, av int32
	var dC, dD, dE, aw, ax, dF, dG, bv, bw, dH, dI, bx, ay, by, dJ, az int32
	var aA, dK, dL, aB, dM, dN, Q, R, y, bz, bA, bB, dO, bC, aC, z int32
	var aD, aE, bD, aF, aG, bE, aH, bF, A, bG, bH, bI, dP, aI, aJ, B int32
	var dQ, aK, dR, dS, C, bJ, dT, bK, bL, dU, dV, bM, q, S, i, dW int32
	var dX, dY, dZ, d0, d1, bN, bO, aL, d2, bP, d3, d4, D, d5, d6, T int32
	var d7, d8, U, d9, ea, eb, aM, ec, ed, ee, ef, eg, bQ, bR, bS, bT int32
	var eh, ei, aN, ej, ek, E, el, V, W, X, Y, Z, em, en, eo, ep int32
	var eq, er, F, es, et, eu int32
	var aa, G, bU, bV, aO, bW, ab, bX, bY, aP, ac, bZ, aQ, b0, aR, aS int64
	var b1, b2, b3, n, r, aT, b4, b5, b6, aU, aV, ad, aW, b7, b8, j int64
	var ev, ew, ex, ey, b9, ca, cb, ae, cc, aX, cd, ce, o, cf, cg, af int64
	var aY, aZ, ch, a0, s, a1, p, ci, cj, t, e int64
	_, _ = ed, ef
	H = 0
	ck = m.G1
	if ck == 2 {
		goto C
	}
	g = l0
	I = l1
	a2 = H
	ag = H
	a3 = H
D:
	cu = m.G1
	if cu == 2 {
		goto E
	}
	v = H
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	ah = a2
	k = a3
H:
	cC = m.G1
	a5 = 0
	if base.B2i32(cC == a5)|base.B2i32(v == a5) != 0 {
		goto I
	}
	f = ah
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	S = I
	i = ag
L:
	dW = m.G1
	if dW == 0 {
		goto M
	}
	aL = S
N:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(v == 1) != 0 {
		goto O
	}
P:
	d4 = m.G1
	if d4 == 0 {
		E = i
		goto g
	}
	D = aL
l:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
	T = g
R:
	d7 = m.G1
	if d7 == 0 {
		goto S
	}
	U = T
T:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(v == 2) != 0 {
		goto U
	}
	aM = D
V:
	ec = m.G1
	if ec == 0 {
		goto W
	}
	bR = U
X:
	bS = bR
	bT = aM
Y:
	eh = m.G1
	if eh == 0 {
		goto Z
	}
	aN = bS
aa:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(v == 3) != 0 {
		goto ab
	}
ac:
	E = i
g:
	el = m.G1
	if el == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+16))
	g = cp
	I = cq
	a2 = cr
	ag = ct
	a3 = cs
	goto D
h:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = Z
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Y
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	m.StepsLeft = b
	return 0
E:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	v = cA
	goto F
G:
	a4 = m.G0
	J = a4 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = l2
	ah = a4
	k = J
	goto H
I:
	a6 = 0
	cD = m.G1
	if cD == 2 {
		goto ae
	}
	ai = g
	aj = 16811534
	w = k
	a7 = a6
af:
	cM = m.G1
	if cM == 2 {
		goto ag
	}
	a8 = a6
ah:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	al = a7
aj:
	cV = m.G1
	a9 = 0
	if base.B2i32(cV == a9)|base.B2i32(a8 == a9) != 0 {
		goto ak
	}
	ba = w
al:
	cY = m.G1
	if cY == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c8 = m.G1
	if c8 == 1 {
		V = g
		W = I
		X = ah
		Y = ag
		Z = 0
		goto h
	}
	f = bb
	goto J
ae:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(K)))
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ai = cI
	aj = cJ
	w = cK
	a7 = cL
	goto af
an:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	bb = 0
	goto m
ag:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a8 = cS
	goto ah
ai:
	cU = m.G0
	ak = cU - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = w
	al = ak
	goto aj
ak:
	m.StepsLeft = b - 1
	cW = Fn1733(m, ai, aj, w)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto an
	}
	ba = cW
	goto al
am:
	m.G0 = al + 16
	bb = ba
	goto m
K:
	if f == 0 {
		goto ao
	}
	bc = 0
	l = bc
	h = bc
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	d = l + f
	c = k + 12
	aa = 0
	G = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[36]))))
	switch da {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2, 27:
		o = G
		goto c
	case 3:
		goto o
	case 4, 5:
		goto ar
	case 6:
		goto as
	case 7:
		goto at
	case 8:
		goto au
	case 9:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 12:
		goto ay
	case 13:
		goto az
	case 14:
		goto aA
	case 15:
		goto aB
	case 16:
		goto aC
	case 17:
		goto aD
	case 18:
		goto aE
	case 19:
		goto aF
	case 20:
		goto aG
	case 21:
		goto aH
	case 22:
		goto aI
	case 23:
		goto aJ
	case 24:
		goto aK
	case 25:
		goto aL
	case 26:
		goto aM
	default:
	case 29:
		goto aN
	case 30:
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
b:
	t = 1
d:
	e = t
a:
	C = base.I32_wrap_i64(e)
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch bJ - 184 {
	case 0:
		q = h
		goto e
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
	}
	if bJ == 1 {
		q = h
		goto e
	}
	q = l + C
e:
	l = l + C
	h = q
	goto n
ao:
	E = 0
	goto g
aQ:
	S = base.B2i32(g == 0)
	i = h
	goto L
f:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[37]))))
	if dQ&70 == 0 {
		t = p
		goto d
	}
	aK = base.I32_wrap_i64(p) + d + 1
	ci = p
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cj = ci + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[37]))))
	if dS&70 != 0 {
		aK = aK + 1
		ci = cj
		goto aR
	}
	t = cj
	goto d
j:
	Q = 0
	R = bl
	y = bk
	af = aa
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((R-58)&255) <= 245 {
		goto aT
	}
	bB = y
aU:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(Q+(d+1)))))
	Q = Q + 1
	R = dO
	y = bB
	af = af + 1
	goto aS
c:
	aB = d + base.I32_wrap_i64(o)
	cf = o - 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = cf + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[37]))))
	if dN&70 != 0 {
		aB = aB + 1
		cf = cg
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = cg
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = 0
	goto a
aO:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dK != 187 {
		o = G
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dL != 191 {
		o = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	e = 3
	goto a
ap:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dI != 39 {
		o = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	bx = d + 1
	cb = 1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cb + 1
	ay = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[37]))))
	if dJ&8 != 0 {
		bx = ay
		cb = ae
		goto aW
	}
	if by == 39 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	az = ay
	aX = ae
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA == 0 {
		goto q
	}
	if aA == 39 {
		goto q
	}
	az = az + 1
	aX = aX + 1
	goto aZ
aq:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[36]))))
	if 2 < uint32(dy) {
		o = G
		goto c
	}
	au = d + 2
	b8 = 1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = b8 + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[36]))))
	if uint32(dz) < 3 {
		au = au + 1
		b8 = j
		goto a0
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[37]))))
	if dA&70 != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(j)-1))))
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[35]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[35]))))
	ex = base.I64_rem_s(j^(ev*3^ew<<2), int64(127))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ex))+uint32(_consts[38]))))
	if bt != 0 {
		goto a2
	}
r:
	e = j
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bn == 0 {
		goto a3
	}
	bo = bn
	n = 1
	r = aa
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = bo & 255
	du = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[37]))))
	if du&70 != 0 {
		goto a5
	}
	if as != 40 {
		goto s
	}
	if r <= 0 {
		goto s
	}
	at = d + base.I32_wrap_i64(n) + 1
	aT = n + 1
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if O == 0 {
		goto a7
	}
	b4 = aT + 1
	if O != 41 {
		goto a8
	}
a9:
	if O == 41 {
		t = b4
		goto d
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = aT
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	ar = d + 1
	b2 = aa
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = b2 + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 246 <= uint32((dt-58)&255) {
		ar = ar + 1
		b2 = b3
		goto ba
	}
	t = b3
	goto d
bb:
	aq = d + 1
	aS = 1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bm == 0 {
		goto bd
	}
	b1 = aS + 1
	if bm != 93 {
		aq = aq + 1
		aS = b1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = b1
	goto a
o:
	bk = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bl != 48 {
		goto j
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dp|32 != 120 {
		goto j
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[37]))))
	if dr&8 == 0 {
		goto j
	}
	ao = d + 3
	aR = 3
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[37]))))
	if ds&8 == 0 {
		goto bf
	}
bg:
	ao = ao + 1
	aR = aR + 1
	goto be
aM:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((do-58)&255) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto b
bh:
	if x == 39 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = ac
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = b0
	goto a
bj:
	bi = bd
	aP = 1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == bi&255 {
		goto bl
	}
	bZ = aP
bm:
	aQ = bZ + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(aQ)))))
	if bj != 0 {
		bi = bj
		aP = aQ
		goto bk
	}
	b0 = aQ
	goto t
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto b
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto b
aw:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dm != 124 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	e = 2
	goto a
aB:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dl != 61 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	e = 2
	goto a
az:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dk - 61 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto b
ay:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dj - 60 {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto bt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if di == 61 {
		goto bu
	}
	bY = 1
bv:
	e = bY
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto b
aC:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dg != 42 {
		goto p
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bf == 0 {
		goto p
	}
	N = d + 3
	bg = bf
	ab = 3
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg&255 == 42 {
		goto bx
	}
by:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bh == 0 {
		bX = ab
		goto u
	}
	N = N + 1
	bg = bh
	ab = ab + 1
	goto bw
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto b
ax:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dd - 45 {
	case 0:
		goto bz
	default:
	case 17:
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto b
at:
	am = d + 1
	bU = aa
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bU + 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	be = 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[37]))))
	if dc&be != 0 {
		am = am + be
		bU = bV
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	e = bV
	goto a
au:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bd != 0 {
		goto bj
	}
	b0 = 1
	goto t
av:
	if x != 93 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = 1
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if df == 62 {
		goto bC
	}
	bW = 2
bD:
	e = bW
	goto a
bz:
	an = d + 2
	aO = 2
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch de {
	case 0, 10:
		goto bF
	default:
	}
	an = an + 1
	aO = aO + 1
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	e = aO
	goto a
bC:
	bW = 3
	goto bD
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	e = bX
	goto a
bG:
	bX = ab + 1
	goto u
bx:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dh == 47 {
		goto bG
	}
	goto by
bu:
	bY = 2
	goto bv
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	e = 2
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	e = 2
	goto a
bs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	e = 2
	goto a
bq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	e = 2
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	e = 2
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto b
bl:
	ac = aP + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ac)))))
	if dn != x {
		goto bh
	}
	bZ = ac
	goto bm
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	e = ac
	goto a
bf:
	if ap != 95 {
		B = ap
		p = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto bg
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = aS
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = b7
	goto a
a3:
	b7 = 1
	goto v
bH:
	if aW != 0 {
		t = ad
		goto d
	}
	b7 = ad
	goto v
k:
	goto bH
w:
	aV = b6 + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(aV)))))
	if bq != 0 {
		bo = bq
		n = aV
		r = aU
		goto a4
	}
	ad = aV
	aW = aU
	goto k
a5:
	b6 = n
	aU = r + 1
	goto w
s:
	if as != 58 {
		ad = n
		aW = r
		goto k
	}
	b5 = n + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(b5)))))
	if dw != 58 {
		ad = n
		aW = r
		goto k
	}
	b6 = b5
	aU = r
	goto w
a8:
	bp = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[37]))))
	if dv&bp == 0 {
		at = at + bp
		aT = b4
		goto a6
	}
	goto a9
a1:
	o = j + 1
	goto c
x:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[39]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	goto r
a2:
	bu = bt
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = bu & 255
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[40]))))
	if j != ey {
		goto i
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[41]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[42]))))
	if bs&223 != dC {
		goto i
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[43]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dD != dE&223 {
		goto i
	}
	if j < 3 {
		goto x
	}
	aw = d + 2
	ax = av + 17924898
	b9 = j - 2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dF != dG&223 {
		goto i
	}
	bv = 1
	ca = b9 - 1
	if ca != 0 {
		aw = aw + bv
		ax = ax + bv
		b9 = ca
		goto bJ
	}
	goto x
i:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[44]))))
	if bw != 0 {
		bu = bw
		goto bI
	}
	goto r
y:
	e = ce + cd
	goto a
aX:
	cc = 1
	if ae&cc == 0 {
		cd = ae
		ce = cc
		goto y
	}
	goto aY
bK:
	cd = aX
	ce = base.I64_extend_i32_u(base.B2i32(aA != 0))
	goto y
q:
	goto bK
z:
	if (A|32)&255 != 101 {
		B = A
		p = s
		goto f
	}
	bH = d + bF
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+1))))
	if uint32((bI-58)&255) <= 245 {
		goto bL
	}
bM:
	if bG == 156 {
		goto bN
	}
bO:
	aI = base.I32_wrap_i64(s) + d + 2
	a1 = s + 2
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32((aJ-58)&255) <= 245 {
		goto bQ
	}
bR:
	aI = aI + 1
	a1 = a1 + 1
	goto bP
A:
	z = bC
	aE = 154
	aF = y
	aZ = af
	aC = z
	aD = aE
	bD = aF
	aY = aZ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto bS
	}
	aG = base.I32_wrap_i64(aY)
	ch = aY
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = aG + 1
	a0 = ch + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+(d+1)))))
	if 245 < uint32((aH-58)&255) {
		aG = bE
		ch = a0
		goto bT
	}
	if aH&255 != 95 {
		bF = bE
		A = aH
		bG = bD
		s = a0
		goto z
	}
	z = 0
	aE = 183
	aZ = a0
	aC = z
	aD = aE
	aY = aZ
	goto B
bU:
	bC = 1
	goto A
aT:
	bz = R & 255
	if bz == 95 {
		bA = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = bA
		bB = bA
		goto aU
	}
	if bz != 46 {
		bF = Q
		A = R
		bG = y
		s = af
		goto z
	}
	if y != 156 {
		goto bU
	}
	bC = 0
	goto A
bS:
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	z = 1
	aF = aD
	aC = z
	bD = aF
	goto B
bL:
	switch bI - 43 {
	case 0, 2:
	default:
		B = A
		p = s
		goto f
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bH+2))))
	if uint32((dP-58)&255) < 246 {
		B = A
		p = s
		goto f
	}
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto bO
bQ:
	if aJ&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto bR
	}
	B = aJ
	p = a1
	goto f
aP:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dT != 47 {
		q = h
		goto e
	}
	if C < 4 {
		q = h
		goto e
	}
	bK = l + C
	bL = bK + f
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bL-2))))
	if dU != 42 {
		q = h
		goto e
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bL-1))))
	if dV == 47 {
		goto bV
	}
	bM = h
bW:
	l = l + C
	h = bM
	goto n
bV:
	bM = bK
	goto bW
M:
	if S != 0 {
		D = S
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(dX) <= uint32(f) {
		goto bX
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(dY) <= uint32(f) {
		goto bY
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(f) < uint32(d0)) {
		d1 = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = d1
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = f
		E = i
		goto g
	}
bX:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+552))
	bO = base.B2i32(bN == 0)
	if bN == 0 {
		D = bO
		goto l
	}
	aL = bO
	goto N
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = f
	E = i
	goto g
O:
	m.StepsLeft = b - 1
	Fn1656(m, g, f)
	a = m.M
	b = m.StepsLeft
	bP = 1
	d3 = m.G1
	if d3 == bP {
		V = g
		W = aL
		X = f
		Y = i
		Z = bP
		goto h
	}
	goto P
Q:
	d6 = *(*int32)(unsafe.Add(a, _consts[21]))
	T = base.B2i32(d6 == 0)
	goto R
S:
	if T != 0 {
		bS = T
		bT = D
		goto Y
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[22]))
	U = d8
	goto T
U:
	m.StepsLeft = b - 1
	ea = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		V = U
		W = D
		X = f
		Y = i
		Z = 2
		goto h
	}
	aM = ea
	goto V
W:
	ed = 18697960
	ee = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ee - aM
	ef = 18697996
	eg = *(*int32)(unsafe.Add(a, _consts[24]))
	bQ = eg - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = bQ
	bR = bQ
	goto X
Z:
	ei = *(*int32)(unsafe.Add(a, _consts[25]))
	aN = ei
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		V = aN
		W = bT
		X = f
		Y = i
		Z = 3
		goto h
	}
	goto ac
ad:
	m.G0 = k + 16
	m.StepsLeft = b
	return E
}
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU, aV, l, I int32
	var i, g, h, t, J, aW, aX, aY, aZ, a0, a1, a2, n, a3, ab, j int32
	var a4, ac, a5, a6, c, a7, ad, a8, ae, a9, ba, bb, bc, bd, af, be int32
	var bf, k, K, bg, bh, bi, bj, bk, bl, bm, L, bn, bo, ag, bp, o int32
	var ah, ai, bq, aj, br, bs, bt, bu, bv, N, bw, ak, bx, d, O, by int32
	var bz, bA, bB, al, bC, am, P, bD, an, bE, bF, ao, ap, p, bG, aq int32
	var ar, as, at, bH, bI, bJ, bK, bL, bM, au, bN, bO, bP, av, bQ, bR int32
	var bS, u, bT, q, v, w, aw, Q, bU, ax, ay, az, bV, aA, aB, r int32
	var s, aC, R, bW, bX, aD, aE, S, x, T, bY, y, z, U, V, W int32
	var bZ, b0, A, b1, b2, b3, X, b4, b5, b6, b7, b8, aF, aG, aH, aI int32
	var b9, ca, Y, cb, cc, cd, B, C, D, E, F, G, H, ce, cf, cg int32
	var ch, ci, cj, f, ck, cl, cm int32
	var cn, aJ, Z int64
	_, _ = b5, b7
	aa = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	l = l0
	I = l1
	i = l2
	g = l3
	h = l4
	t = l5
	J = aa
	aJ = 0
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	n = aa
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	j = I
	Z = aJ
j:
	a4 = m.G1
	ac = 0
	if base.B2i32(a4 == ac)|base.B2i32(n == ac) != 0 {
		goto k
	}
	c = J
l:
	a7 = m.G1
	if c != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	y = l
	z = j
	U = i
	V = g
	W = h
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	A = y
t:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	X = z
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	aG = A
x:
	aH = aG
	aI = X
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	Y = aH
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = *(*int64)(unsafe.Add(a, uint32(e)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = aP
	I = aV
	i = aQ
	g = aR
	h = aS
	t = aT
	J = aU
	aJ = cn
	goto f
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 36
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
	n = a2
	goto h
i:
	if I != 186 {
		ab = g + 1
		j = ab
		Z = base.I64_extend_i32_s(ab)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	a5 = Fn1662(m, Z)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		B = l
		C = j
		D = i
		E = g
		F = h
		G = J
		H = 0
		goto b
	}
	c = a5
	goto l
m:
	ad = a7
	goto n
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
F:
	bR = m.G1
	if bR == 0 {
		goto G
	}
	goto p
E:
	ae = 0
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	k = l
	K = ae
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	L = ae
K:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto L
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	o = ag
	ah = base.B2i32(bp&144 == 0)
M:
	if ah != 0 {
		goto N
	}
	ai = 1
O:
	if ai != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
S:
	N = o
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	d = k
	O = N
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	P = O
X:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(L == 1) != 0 {
		goto Y
	}
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
a:
	av = 1
	bQ = m.G1
	if bQ == av {
		B = l
		C = j
		D = i
		E = g
		F = h
		G = c
		H = av
		goto b
	}
	goto F
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	bf = *(*int32)(unsafe.Add(a, uint32(af)+4))
	k = be
	K = bf
	goto I
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = at
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	goto a
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	L = bm
	goto K
L:
	o = K
	ah = K
	goto M
N:
	ai = bn
	goto O
P:
	bq = m.G1
	aj = 0
	if base.B2i32(bq == aj)|base.B2i32(L == aj) != 0 {
		goto ab
	}
ac:
	bs = m.G1
	if bs == 0 {
		goto ad
	}
	goto Q
ab:
	m.StepsLeft = b - 1
	Fn1723(m, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ar = k
		as = o
		at = 0
		goto d
	}
	goto ac
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	N = bt
	goto T
R:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bv)
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 7
	ak = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+83)))
	d = ak
	O = bx
	goto V
W:
	if O != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bz != 0 {
		goto a
	}
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bB {
		goto ae
	}
af:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(al)
	bC = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bC + 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if am == al {
		goto a
	}
	P = am
	goto X
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto af
Y:
	m.StepsLeft = b - 1
	Fn1718(m, P, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bE = m.G1
	if bE == an {
		ar = d
		as = P
		at = an
		goto d
	}
	goto Z
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 7
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+164))
	if ap == 0 {
		goto a
	}
	p = ap
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	bG = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bG + 1
	aq = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if aq != 0 {
		p = aq
		goto ag
	}
	goto a
G:
	m.StepsLeft = b
	return 7
q:
	if j != 0 {
		goto ah
	}
ai:
	if g != 0 {
		goto aj
	}
ak:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[37]))))
	if bT < 0 {
		goto al
	}
	aA = u
	aB = i
am:
	if h == 0 {
		goto an
	}
	r = c
	s = h
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC == R {
		goto ap
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[35]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[35]))))
	aD = bW - bX
	if aD != 0 {
		S = r
		x = aD
		T = s
		goto c
	}
aq:
	aE = 1
	r = r + aE
	s = s + aE
	goto ao
ah:
	base.MemoryFill(m, c, int32(0), j)
	goto ai
aj:
	base.MemoryCopy(m, c, i, g)
	goto ak
al:
	if u == 91 {
		goto ar
	}
	q = u
as:
	v = 1
	w = c
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	if aw == q {
		goto au
	}
	ax = aw
	ay = v
av:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ax)
	az = 1
	v = ay + az
	w = w + az
	goto at
ar:
	q = 93
	goto as
aw:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bV)
	aA = Q
	aB = q
	goto am
au:
	Q = v + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+Q))))
	if q != bU {
		goto aw
	}
	ax = q
	ay = Q
	goto av
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	bY = *(*int32)(unsafe.Add(a, _consts[21]))
	y = base.B2i32(bY == 0)
	z = S
	U = aB
	V = x
	W = T
	goto r
an:
	S = aA
	x = 1
	T = h
	goto c
ap:
	if R != 0 {
		goto aq
	}
	S = r
	x = 0
	T = s
	goto c
s:
	if y != 0 {
		aH = y
		aI = z
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[22]))
	A = b0
	goto t
u:
	m.StepsLeft = b - 1
	b2 = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		B = A
		C = z
		D = U
		E = V
		F = W
		G = c
		H = 2
		goto b
	}
	X = b2
	goto v
w:
	b5 = 18697960
	b6 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = b6 - X
	b7 = 18697996
	b8 = *(*int32)(unsafe.Add(a, _consts[24]))
	aF = b8 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aF
	aG = aF
	goto x
z:
	ca = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = ca
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		B = Y
		C = aI
		D = U
		E = V
		F = W
		G = c
		H = 3
		goto b
	}
	goto C
D:
	m.StepsLeft = b
	return 0
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aB, aC, aD, aE, aF, l, aG, aH, aI, aJ, aK, aL, h, e, v int32
	var n, ac, ad, aM, aN, aO, aP, aQ, aR, aS, i, aT, aU, N, aV, c int32
	var w, aW, ae, aX, af, aY, aZ, z, a0, a1, O, a2, P, j, a3, ag int32
	var a4, a5, ah, A, k, a6, a7, Q, ai, a8, a9, aj, x, ba, R, bb int32
	var bc, bd, be, bf, B, bg, bh, bi, d, ak, al, bj, bk, bl, bm, bn int32
	var bo, bp, C, bq, am, y, D, br, an, bs, ao, bt, bu, S, bv, T int32
	var bw, bx, ap, by, aq, f, bz, bA, bB, ar, bC, bD, bE, bF, bG, as int32
	var at, bH, bI, bJ, U, V, bK, bL, bM, bN, bO, bP, E, bQ, bR, bS int32
	var W, bT, X, bU, F, G, bV, bW, au, Y, g, bX, bY, av, bZ, b0 int32
	var H, b1, b2, I, b3, b4, J, b5, b6, b7, Z, b8, b9, ca, cb, cc int32
	var aw, ax, ay, az, cd, ce, aa, cf, cg, ab, ch, o, p, q, r, s int32
	var t, ci, cj, ck, cl, cm, cn, u, co, cp, cq int32
	var cr, aA, cs, K int64
	_, _ = b9, cb
	L = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	h = l0
	e = l1
	v = l2
	n = l3
	ac = L
	ad = L
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	i = L
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	c = ac
	w = ad
l:
	aW = m.G1
	if w != 0 {
		goto m
	}
	ae = 1
n:
	if ae == 0 {
		O = w
		goto e
	}
	aX = m.G1
	af = 0
	if base.B2i32(aX == af)|base.B2i32(i == af) != 0 {
		goto o
	}
	z = w
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	O = z
e:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	j = O
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	A = v
	k = n
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	x = A
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	X = k
A:
	bU = m.G1
	if bU == 0 {
		Y = x
		g = X
		goto B
	}
	F = x
	G = X
b:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	au = G
D:
	Y = F
	g = au
B:
	bX = m.G1
	if bX|g == 0 {
		goto E
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	H = Y
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	I = h
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	J = I
K:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	Z = e
M:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	ax = J
O:
	ay = ax
	az = Z
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	aa = ay
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	ab = H
f:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = aG
	e = aL
	v = aH
	n = aI
	ac = aJ
	ad = aK
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = t
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto j
k:
	aU = m.G0
	N = aU - 112
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	aV = *(*int32)(unsafe.Add(a, _consts[26]))
	c = N
	w = aV
	goto l
m:
	ae = aW
	goto n
o:
	m.StepsLeft = b - 1
	aY = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = h
		p = e
		q = v
		r = n
		s = w
		t = 0
		goto a
	}
	z = aY
	goto p
q:
	a1 = base.B2i32(z == 0)
	if z == 0 {
		O = a1
		goto e
	}
	ab = 7
	goto f
r:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	j = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn1666(m, j, v, n)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a4 = m.G1
	if a4 == ag {
		o = h
		p = e
		q = v
		r = n
		s = j
		t = ag
		goto a
	}
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = base.B2i32(ah == 0)
	k = ah
	goto w
x:
	if A != 0 {
		F = A
		G = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k+a7))) = uint8(Q)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = base.B2i32(ai == Q)
	if ai == Q {
		F = a8
		G = k
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	aj = a9 & 4
	if aj != 0 {
		F = aj
		G = k
		goto b
	}
	x = c + 8
	goto y
z:
	R = 0
	bb = m.G1
	if bb == 2 {
		goto V
	}
	d = x
	ak = R
	al = R
	aA = 0
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	C = R
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	y = ak
	D = al
	K = aA
aa:
	br = m.G1
	if D != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
	T = y
ae:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
	aq = T
ag:
	f = aq
ah:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto ai
	}
	if f != 0 {
		goto aj
	}
	bF = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = base.B2i32(bG == 0)
ak:
	if as != 0 {
		goto al
	}
	at = 1
am:
	if at != 0 {
		goto an
	}
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		o = h
		p = e
		q = x
		r = k
		s = j
		t = 2
		goto a
	}
	X = W
	goto A
V:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(B)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = bg
	ak = bi
	al = bh
	aA = cr
	goto W
d:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = V
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = K
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	W = 0
	goto c
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	C = bp
	goto Y
Z:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	y = am
	D = base.B2i32(am == 0)
	K = cs + 1
	goto aa
ab:
	an = br
	goto ac
ad:
	bs = m.G1
	ao = 0
	if base.B2i32(bs == ao)|base.B2i32(C == ao) != 0 {
		goto aq
	}
	S = y
ar:
	bv = m.G1
	if bv == 0 {
		f = S
		goto ah
	}
	T = S
	goto ae
aq:
	m.StepsLeft = b - 1
	bt = Fn1677(m, y, K)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		U = y
		V = 0
		goto d
	}
	S = bt
	goto ar
af:
	m.StepsLeft = b - 1
	bx = Fn1662(m, K)
	a = m.M
	b = m.StepsLeft
	ap = 1
	by = m.G1
	if by == ap {
		U = T
		V = ap
		goto d
	}
	aq = bx
	goto ag
ai:
	as = D
	goto ak
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = bB + 1
	if ar != 0 {
		goto as
	}
at:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bE = bD | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = f
	goto c
as:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, f, bC, ar)
	goto at
al:
	at = bz
	goto am
an:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(C == 2) != 0 {
		goto au
	}
av:
	goto ao
au:
	m.StepsLeft = b - 1
	Fn1673(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		U = f
		V = 2
		goto d
	}
	goto av
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = f
	goto c
C:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = bW
	goto D
E:
	ab = 7
	goto f
F:
	av = 0
	m.StepsLeft = b - 1
	bZ = Fn1710(m, h, g, av, av, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = h
		p = e
		q = Y
		r = g
		s = j
		t = 3
		goto a
	}
	H = bZ
	goto G
H:
	b2 = *(*int32)(unsafe.Add(a, _consts[21]))
	I = base.B2i32(b2 == 0)
	goto I
J:
	if I != 0 {
		ay = I
		az = e
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[22]))
	J = b4
	goto K
L:
	m.StepsLeft = b - 1
	b6 = m.T0[J].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		o = J
		p = e
		q = H
		r = g
		s = j
		t = 4
		goto a
	}
	Z = b6
	goto M
N:
	b9 = 18697960
	ca = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ca - Z
	cb = 18697996
	cc = *(*int32)(unsafe.Add(a, _consts[24]))
	aw = cc - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aw
	ax = aw
	goto O
Q:
	ce = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = ce
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = aa
		p = az
		q = H
		r = g
		s = j
		t = 5
		goto a
	}
	goto T
U:
	m.G0 = c + 112
	m.StepsLeft = b
	return ab
}
func Fn2804(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, au, av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, k, F int32
	var G, H, v, w, x, aG, aH, aI, aJ, aK, aL, aM, g, aN, V, aO int32
	var aP, c, aQ, I, aR, W, X, Y, y, J, aS, Z, aa, h, K, ab int32
	var ac, l, aT, ad, i, j, aU, aV, z, aW, aX, A, aY, aZ, ae, a0 int32
	var L, a1, a2, af, a3, a4, ag, ah, ai, aj, N, a5, a6, B, a7, a8 int32
	var a9, ba, ak, n, O, bb, al, C, am, an, ao, ap, aq, P, Q, R int32
	var S, bc, bd, D, be, bf, E, bg, bh, bi, T, bj, bk, bl, bm, bn int32
	var ar, as, at, bo, bp, U, bq, br, bs, bt, o, p, q, r, s, t int32
	var u, bu, bv, bw, bx, by, bz, f, bA, bB, bC int32
	_, _, _, _ = a2, a3, bk, bm
	d = 0
	au = m.G1
	if au == 2 {
		goto c
	}
	k = l0
	F = d
	G = d
	H = d
	v = d
	w = d
	x = d
d:
	aG = m.G1
	if aG == 2 {
		goto e
	}
	g = d
f:
	aN = m.G1
	V = 0
	if base.B2i32(aN == V)|base.B2i32(g == V) != 0 {
		goto g
	}
	c = H
h:
	aQ = m.G1
	if aQ != 0 {
		goto i
	}
	I = base.B2i32(c == 0)
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	y = I
	J = G
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	Z = y
	aa = x
n:
	h = Z
	K = J
	ab = v
	ac = w
	l = aa
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto p
	}
	i = ab
	j = ac
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	z = K
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	A = z
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	L = A
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	ah = L
	ai = j
y:
	aj = ah
	N = ai
z:
	a5 = m.G1
	if a5 == 0 {
		goto A
	}
	B = aj
B:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	ak = B
F:
	n = ak
	O = N
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
	an = h
	ao = i
	ap = l
I:
	aq = an
	P = n
	Q = ao
	R = O
	S = ap
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	D = aq
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	E = D
N:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	T = E
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	as = T
R:
	at = as
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	U = at
U:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
b:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = u
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 28
	m.StepsLeft = b
	return 0
c:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = az
	F = aF
	G = aA
	H = aB
	v = aC
	w = aD
	x = aE
	goto d
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	g = aM
	goto f
g:
	m.StepsLeft = b - 1
	aO = Fn2824(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = F
		p = G
		q = H
		r = v
		s = w
		t = x
		u = 0
		goto a
	}
	c = aO
	goto h
i:
	I = F
	goto j
k:
	if I != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W - X
	if X < W {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = base.B2i32(Y <= 0)
	J = Y
	goto l
m:
	if y != 0 {
		aq = y
		P = J
		Q = v
		R = w
		S = x
		goto J
	}
	Z = c + 40
	aa = 0
	goto n
p:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ad
	j = base.B2i32(ad == 0)
	goto q
r:
	if j != 0 {
		n = K
		O = j
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	z = base.B2i32(aV == 0)
	goto s
t:
	if z != 0 {
		aj = z
		N = j
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	A = aX
	goto u
v:
	m.StepsLeft = b - 1
	aZ = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a0 = m.G1
	if a0 == ae {
		o = h
		p = A
		q = c
		r = i
		s = j
		t = l
		u = ae
		goto a
	}
	L = aZ
	goto w
x:
	a2 = 18697960
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = af - L
	a3 = 18697996
	a4 = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = a4 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ag
	ah = ag
	ai = af
	goto y
A:
	a6 = *(*int32)(unsafe.Add(a, _consts[25]))
	B = a6
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		o = h
		p = B
		q = c
		r = i
		s = N
		t = l
		u = 2
		goto a
	}
	goto D
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = ba
	goto F
H:
	al = h + 12
	C = l + 1
	am = base.B2i32(C < n)
	if C < n {
		h = al
		K = n
		ab = am
		ac = O
		l = C
		goto o
	}
	an = al
	ao = am
	ap = C
	goto I
K:
	bd = *(*int32)(unsafe.Add(a, _consts[21]))
	D = base.B2i32(bd == 0)
	goto L
M:
	if D != 0 {
		at = D
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	E = bf
	goto N
O:
	m.StepsLeft = b - 1
	bh = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		o = E
		p = P
		q = c
		r = Q
		s = R
		t = S
		u = 3
		goto a
	}
	T = bh
	goto P
Q:
	bk = 18697960
	bl = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bl - T
	bm = 18697996
	bn = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = bn - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ar
	as = ar
	goto R
T:
	bp = *(*int32)(unsafe.Add(a, _consts[25]))
	U = bp
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = U
		p = P
		q = c
		r = Q
		s = R
		t = S
		u = 4
		goto a
	}
	goto b
W:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	m.StepsLeft = b
	return bt
}
func Fn2920(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, l, x, c int32
	var ak, al, am, bl, bm, bn, bo, bp, bq, br, J, bs, bt, K, bu, an int32
	var ao, ap, aq, y, L, o, ar, as, bv, bw, at, bx, by, z, s, bz int32
	var au, bA, av, bB, bC, N, bD, aw, O, bE, bF, ax, bG, A, bH, bI int32
	var ay, az, aA, bJ, e, aB, bK, bL, bM, t, u, P, B, bN, Q, R int32
	var bO, bP, aC, aD, p, S, C, aE, bQ, aF, aG, bR, bS, bT, aH, D int32
	var aI, aJ, T, U, aK, bU, V, aL, W, i, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aM, X, b3, aN, b4, f, aO, q, b5, b6, b7, v, w, Y int32
	var E, b8, Z, aa, b9, ca, aP, aQ, r, ab, F, aR, cb, aS, aT, cc int32
	var cd, ce, aU, G, aV, aW, ac, ad, aX, cf, ae, aY, af, j, cg, ch int32
	var ci, cj, ck, cl, cm, cn, aZ, ag, co, a0, cp, cq, cr, a1, cs, a2 int32
	var a3, a4, ct, ah, cu, a5, a6, cv, cw, cx, cy, cz, cA, k, cB, cC int32
	var cD int32
	var cE, cF, d, a7, H, I, ai, a8, g, aj, a9 int64
	n = 0
	ba = m.G1
	if ba == 2 {
		goto e
	}
	l = l0
	d = l1
	x = l2
	c = l3
	ak = n
	al = n
	am = n
	a7 = 0
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	J = n
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	K = ak
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	y = K
	L = al
	o = am
	ar = n
	as = n
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	z = y
	s = L
	I = a7
n:
	bz = m.G1
	if s != 0 {
		goto o
	}
	au = 1
p:
	if au != 0 {
		goto q
	}
	O = s
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(J == 1) != 0 {
		goto s
	}
	A = z
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	ay = O
v:
	az = A
	aA = ay
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	a3 = l
y:
	a4 = a3
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	ah = a4
a:
	cu = m.G1
	if cu == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
e:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 40
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cE = *(*int64)(unsafe.Add(a, uint32(h)+32))
	cF = *(*int64)(unsafe.Add(a, uint32(h)+4))
	l = bf
	d = cF
	x = bg
	c = bh
	ak = bi
	al = bj
	am = bk
	a7 = cE
	goto f
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a6
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = I
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 40
	m.StepsLeft = b
	return
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	J = br
	goto h
i:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+44))
	K = bt
	goto j
k:
	if K != 0 {
		a4 = l
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aq = ao + ap + 26
	y = an
	L = ao
	o = ap
	ar = base.B2i32(uint32(an) < uint32(aq))
	as = aq
	goto l
m:
	if ar == 0 {
		goto D
	}
	if y != 0 {
		goto E
	}
	at = 64
F:
	H = base.I64_extend_i32_s(at)
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(H) < uint64(base.I64_extend_i32_u(as)) {
		H = H << 1
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, _consts[26]))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	z = by
	s = bx
	I = H
	goto n
D:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bw
	aA = L
	goto w
E:
	at = y
	goto F
o:
	au = bz
	goto p
q:
	bA = m.G1
	av = 0
	if base.B2i32(bA == av)|base.B2i32(J == av) != 0 {
		goto H
	}
	N = s
I:
	bD = m.G1
	if N != 0 {
		goto J
	}
	aw = 1
K:
	if aw == 0 {
		ah = l
		goto a
	}
	O = N
	goto r
H:
	m.StepsLeft = b - 1
	bB = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		a5 = s
		a6 = 0
		goto b
	}
	N = bB
	goto I
J:
	aw = bD
	goto K
s:
	m.StepsLeft = b - 1
	bF = Fn1665(m, z, I)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bG = m.G1
	if bG == ax {
		a5 = O
		a6 = ax
		goto b
	}
	A = bF
	goto t
u:
	if A == 0 {
		ah = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(I)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = bI
	goto v
x:
	e = az + aA
	if uint64(d) <= 127 {
		goto L
	}
	if uint64(d) <= 16383 {
		goto M
	}
	if uint64(d) <= 72057594037927935 {
		goto N
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(d)
	W = base.I32_wrap_i64(d)
	i = 128
	bV = int32(uint32(W)>>8) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bV)
	bW = int32(uint32(W)>>15) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bW)
	bX = int32(uint32(W)>>22) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bX)
	bY = base.I32_wrap_i64(int64(uint64(d)>>29)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bY)
	bZ = base.I32_wrap_i64(int64(uint64(d)>>36)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bZ)
	b0 = base.I32_wrap_i64(int64(uint64(d)>>43)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(b0)
	b1 = base.I32_wrap_i64(int64(uint64(d)>>50)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(b1)
	b2 = base.I32_wrap_i64(int64(uint64(d)>>57)) | i
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b2)
	aM = 9
O:
	X = aM
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = X + b3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	f = b4 + aN
	aO = 1
	q = o << (uint(aO) % 32)
	if uint32(q) <= 127 {
		goto P
	}
	if uint32(q) <= 16383 {
		goto Q
	}
	g = base.I64_extend_i32_s(q)
	if uint64(g) <= 72057594037927935 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(g)
	af = base.I32_wrap_i64(g)
	j = 128
	cg = int32(uint32(af)>>8) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(cg)
	ch = int32(uint32(af)>>15) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(ch)
	ci = int32(uint32(af)>>22) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(ci)
	cj = base.I32_wrap_i64(int64(uint64(g)>>29)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cj)
	ck = base.I32_wrap_i64(int64(uint64(g)>>36)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ck)
	cl = base.I32_wrap_i64(int64(uint64(g)>>43)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cl)
	cm = base.I32_wrap_i64(int64(uint64(g)>>50)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cm)
	cn = base.I32_wrap_i64(int64(uint64(g)>>57)) | j
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cn)
	aZ = 9
S:
	ag = aZ
d:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = ag + co
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	if o != 0 {
		goto T
	}
U:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = o + cr
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = cs + a1
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	a3 = a2
	goto y
L:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	X = 1
	goto c
M:
	aB = base.I32_wrap_i64(d)
	bK = aB & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bK)
	bL = int32(uint32(aB)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bL)
	X = 2
	goto c
N:
	bM = m.G0
	t = bM - 16
	ai = d
	u = 1
	P = t + 3
	B = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = base.I32_wrap_i64(ai) | 128
	*(*uint8)(unsafe.Add(a, uint32(B+(t+6)))) = uint8(bN)
	Q = 1
	R = B + Q
	a8 = int64(uint64(ai) >> 7)
	if a8 != 0 {
		ai = a8
		u = u + Q
		P = P + Q
		B = R
		goto V
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	bP = bO & 127
	*(*uint8)(unsafe.Add(a, uint32(t)+6)) = uint8(bP)
	aC = u & 3
	aD = 0
	if 4 <= uint32(u) {
		goto W
	}
	aI = B
	aJ = aD
X:
	T = e + aJ
	U = t + 6 + aI
	aK = aC
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bU)
	V = 1
	aL = aK - V
	if aL != 0 {
		T = T + V
		U = U - V
		aK = aL
		goto Y
	}
Z:
	aM = R
	goto O
W:
	p = P
	S = aD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = e + S
	aE = 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p+aE))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bQ)
	aF = 1
	aG = 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p+aG))))
	*(*uint8)(unsafe.Add(a, uint32(C+aF))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p+aF))))
	*(*uint8)(unsafe.Add(a, uint32(C+aG))) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(C+aE))) = uint8(bT)
	aH = 4
	D = S + aH
	if u&-4 != D {
		p = p - aH
		S = D
		goto aa
	}
	if aC == 0 {
		goto Z
	}
	aI = D ^ -1 + R
	aJ = D
	goto X
P:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
	ag = aO
	goto d
Q:
	b5 = q & 126
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(b5)
	b6 = int32(uint32(q)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b6)
	ag = 2
	goto d
R:
	b7 = m.G0
	v = b7 - 16
	aj = g
	w = 1
	Y = v + 3
	E = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = base.I32_wrap_i64(aj) | 128
	*(*uint8)(unsafe.Add(a, uint32(E+(v+6)))) = uint8(b8)
	Z = 1
	aa = E + Z
	a9 = int64(uint64(aj) >> 7)
	if a9 != 0 {
		aj = a9
		w = w + Z
		Y = Y + Z
		E = aa
		goto ab
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	ca = b9 & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(ca)
	aP = w & 3
	aQ = 0
	if 4 <= uint32(w) {
		goto ac
	}
	aV = E
	aW = aQ
ad:
	ac = f + aW
	ad = v + 6 + aV
	aX = aP
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cf)
	ae = 1
	aY = aX - ae
	if aY != 0 {
		ac = ac + ae
		ad = ad - ae
		aX = aY
		goto ae
	}
af:
	aZ = aa
	goto S
ac:
	r = Y
	ab = aQ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = f + ab
	aR = 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(r+aR))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cb)
	aS = 1
	aT = 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r+aT))))
	*(*uint8)(unsafe.Add(a, uint32(F+aS))) = uint8(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r+aS))))
	*(*uint8)(unsafe.Add(a, uint32(F+aT))) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(F+aR))) = uint8(ce)
	aU = 4
	G = ab + aU
	if w&-4 != G {
		r = r - aU
		ab = G
		goto ag
	}
	if aP == 0 {
		goto af
	}
	aV = G ^ -1 + aa
	aW = G
	goto ad
T:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	base.MemoryCopy(m, cp+a0, cq, o)
	goto U
A:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(ah)+44)) = 7
	goto C
}
func Fn2986(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, N, O, P, Q, R, v, S, T, U, c, B, f, V, W, X int32
	var Y, Z, aa, ab, d, ac, ad, g, ae, C, af, D, ag, ah, l, ai int32
	var aj, w, ak, al, n, am, an, o, ao, ap, E, aq, h, ar, as, at int32
	var p, au, av, aw, e, ax, ay, q, az, aA, aB, x, aC, aD, aE, y int32
	var aF, aG, aH, z, aI, F, G, aJ, aK, r, aL, aM, aN, s, aO, t int32
	var aP, H, i, j, k, aQ, aR, aS, aT, aU, aV, A, aW, aX, aY int32
	var I, J, K, L int64
	_, _ = aD, aG
	u = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	c = l0
	B = u
	f = u
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	d = u
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	g = B
j:
	ae = m.G1
	if g != 0 {
		goto k
	}
	C = 1
l:
	if C == 0 {
		w = g
		goto c
	}
	af = m.G1
	D = 0
	if base.B2i32(af == D)|base.B2i32(d == D) != 0 {
		goto m
	}
	l = g
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	w = l
c:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	n = w
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	o = n
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	h = o
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	p = f
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	e = h
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	q = p
A:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	x = q
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	F = e
	G = x
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	r = F
G:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	s = r
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	t = s
d:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+8))
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = S
	B = U
	f = T
	goto f
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	m.StepsLeft = b
	return 0
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	d = ab
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	g = ad
	goto j
k:
	C = ae
	goto l
m:
	m.StepsLeft = b - 1
	ag = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		i = g
		j = f
		k = 0
		goto a
	}
	l = ag
	goto n
o:
	aj = base.B2i32(l == 0)
	if l == 0 {
		w = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
p:
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	n = base.B2i32(al == 0)
	goto q
r:
	if n != 0 {
		F = n
		G = f
		goto E
	}
	an = *(*int32)(unsafe.Add(a, _consts[28]))
	o = an
	goto s
t:
	m.StepsLeft = b - 1
	ap = m.T0[o].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	b = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		i = o
		j = f
		k = E
		goto a
	}
	h = ap
	goto u
v:
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(as) <= 2047 {
		goto L
	}
M:
	I = *(*int64)(unsafe.Add(a, _consts[30]))
	if I <= 0 {
		goto b
	}
	J = base.I64_extend_i32_s(h)
	K = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if I-J <= K {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
b:
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	p = at
	goto w
L:
	*(*int32)(unsafe.Add(a, _consts[29])) = 2048
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	L = *(*int64)(unsafe.Add(a, _consts[32]))
	if L == 0 {
		goto b
	}
	if K < L-J {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
x:
	m.StepsLeft = b - 1
	av = m.T0[p].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		i = h
		j = p
		k = 2
		goto a
	}
	e = av
	goto y
z:
	if e != 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[22]))
		q = ay
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
B:
	m.StepsLeft = b - 1
	aA = m.T0[q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		i = e
		j = q
		k = 3
		goto a
	}
	x = aA
	goto C
D:
	aD = 18697960
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	y = aE + x
	*(*int32)(unsafe.Add(a, _consts[23])) = y
	aF = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(aF) < uint32(y) {
		goto O
	}
P:
	aG = 18697996
	aH = *(*int32)(unsafe.Add(a, _consts[24]))
	z = aH + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = z
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(aI) < uint32(z) {
		goto Q
	}
R:
	t = e
	goto d
O:
	*(*int32)(unsafe.Add(a, _consts[33])) = y
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[34])) = z
	goto R
F:
	aK = *(*int32)(unsafe.Add(a, _consts[27]))
	r = aK
	goto G
H:
	m.StepsLeft = b - 1
	aM = m.T0[r].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		i = r
		j = G
		k = 4
		goto a
	}
	s = aM
	goto I
J:
	if s != 0 {
		t = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
K:
	H = 0
	base.MemoryFill(m, t, H, int32(2048))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b
	return H
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, F, G, H, j, I, J, k, h, l, n, d, K, L, o, b int32
	var N, c, p, O, q, e, P, f, g, Q, r, R, s, S, t, T int32
	var U, u, V, v, W, w, X, Y, x, Z, y, aa, z, ab, ac, A int32
	var ad, B, ae, C, af, ag, D, ah, ai, aj, ak, E int32
	if l3 < 16 {
		goto b
	}
	if l5 < 30 {
		goto b
	}
	if uint32(l1-32) < 4294967268 {
		goto d
	}
	i = 0
e:
	if i != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F != 36 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G != 50 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	j = H - 97
	if 24 < uint32(j) {
		goto a
	}
	if int32(1)<<(uint(j)%32)&16777219 == 0 {
		goto a
	}
	I = 12836
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = 36
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(J)
	if l1 != 0 {
		goto f
	}
	h = 5
g:
	l = 10
	n = base.I32_div_u_s(h&255, l)
	d = 48
	K = n | d
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(K)
	L = h - n*l | d
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(L)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	b = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(b)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(N)
	c = 4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o<<(uint(c)%32)&d|int32(uint32(p)>>(uint(c)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(O)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	e = 63
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q&e)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(P)
	f = 60
	g = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p<<(uint(b)%32)&f|int32(uint32(q)>>(uint(g)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(Q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(b)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(R)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r<<(uint(c)%32)&d|int32(uint32(s)>>(uint(c)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(S)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t&e)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s<<(uint(b)%32)&f|int32(uint32(t)>>(uint(g)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(U)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(b)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(V)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u<<(uint(c)%32)&d|int32(uint32(v)>>(uint(c)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+16)) = uint8(W)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w&e)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+18)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v<<(uint(b)%32)&f|int32(uint32(w)>>(uint(g)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+17)) = uint8(Y)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(b)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+19)) = uint8(Z)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x<<(uint(c)%32)&d|int32(uint32(y)>>(uint(c)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+20)) = uint8(aa)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z&e)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+22)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y<<(uint(b)%32)&f|int32(uint32(z)>>(uint(g)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+21)) = uint8(ac)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(b)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+23)) = uint8(ad)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A<<(uint(c)%32)&d|int32(uint32(B)>>(uint(c)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(ae)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C&e)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+26)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B<<(uint(b)%32)&f|int32(uint32(C)>>(uint(g)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+25)) = uint8(ag)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+29)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(b)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+27)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D<<(uint(c)%32)&d)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+28)) = uint8(aj)
	return l4
c:
	if l5 < 30 {
		goto h
	}
	E = 28
i:
	*(*int32)(unsafe.Add(a, _consts[16])) = E
	return 0
a:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ak)
	goto c
b:
	if l5 <= 0 {
		goto c
	}
	goto a
d:
	i = l1
	goto e
f:
	h = l1
	goto g
h:
	E = 68
	goto i
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = 16979784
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
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	E = bH
	goto U
V:
	aD = 0
	m.StepsLeft = b - 1
	bJ = Fn7545(m, E, s, D, aD)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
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
	b2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(b2) <= uint32(l) {
		g = t
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[47]))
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
	aM = 16900188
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
	R = 16846380
	S = 16900188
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
	aM = 16902470
	goto ah
i:
	switch c {
	case 0:
		n = 18723716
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
	aN = 18725212
aq:
	n = aN
	goto c
ao:
	n = 18723712
	goto c
an:
	n = 18723708
	goto c
ap:
	aN = 18723644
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
	Fn3986(m, w, 16969266, d)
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
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(cn) <= uint32(p) {
		h = y
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[47]))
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
	aX = 16900188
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
	ai = 16846380
	aj = 16900188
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
	aX = 16902470
	goto aC
aE:
	aZ = int32(uint32(aY)>>15) & 127
	goto aF
H:
	m.StepsLeft = b - 1
	Fn3986(m, A, 16970708, ak)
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
	cC = Fn3080(m, c, 0)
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
	cE = Fn3080(m, c, 1)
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
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7557(m, c)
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
	aS = Fn5894(m, r)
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
	Fn3122(m, c, F, ai, E, D, ai)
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
	Fn8594(m, G, an, -1)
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
	Fn4096(m, c)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[48]))
	U = a9
	goto N
O:
	m.StepsLeft = b - 1
	Fn3986(m, U, 16894310, i)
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
func Fn3169(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0, a1, a2, d int32
	var ah, S, q, r, T, s, t, a3, a4, a5, a6, a7, a8, a9, o, ba int32
	var bb, ai, U, aj, bc, bd, u, be, bf, V, ak, bg, al, bh, bi, v int32
	var am, an, ao, bj, ap, aq, W, w, bk, ar, x, bl, bm, bn, bo, bp int32
	var j, bq, br, bs, bt, bu, bv, y, X, Y, Z, aa, as, bw, bx, by int32
	var bz, bA, bB, bC, at, bD, bE, ab, bF, au, bG, bH, av, bI, bJ, bK int32
	var bL, bM, bN, bO, k, bP, bQ, bR, aw, bS, ac, bT, ax, ay, ad, bU int32
	var az, bV, aA, bW, z, A, g, bX, bY, aB, bZ, i, b0, aC, aD, aE int32
	var p, aF, c, aG, l, b1, B, b2, b3, b4, aH, aI, b5, C, D, b6 int32
	var b7, b8, ae, b9, E, ca, af, aJ, aK, cb, n, cc, cd, aL, aM, ce int32
	var F, G, ag, H, cf, cg, ch, aN, aO, aP, ci, I, cj, J, K, L int32
	var N, O, P, Q, R, ck, cl, cm, cn, co, cp, h, cq, cr, cs int32
	e = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	d = l0
	ah = e
	S = e
	q = e
	r = e
	T = e
	s = e
	t = e
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	o = e
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	u = ah
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	W = u
	w = S
l:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(o == ar) != 0 {
		goto m
	}
	ac = r
n:
	bT = m.G1
	if bT == 0 {
		I = ac
		goto b
	}
	ax = W
	ay = w
	ad = ac
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	z = ax
	A = ay
	g = T
q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	i = ad
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	aD = A
	aE = s
	p = t
u:
	aF = z
	c = aD
	aG = q
	l = aE
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	C = aF
	D = aG
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	ae = C
z:
	b9 = m.G1
	if b9 != 0 {
		goto A
	}
	E = base.B2i32(ae&-3 == 0)
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	ag = E
	H = D
D:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
	aN = ag
F:
	aO = aN
	aP = H
G:
	ci = m.G1
	if ci == 0 {
		goto H
	}
	I = i
b:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aV
	ah = a2
	S = aW
	q = aY
	r = a0
	T = aX
	s = aZ
	t = a1
	goto f
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = R
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return 0
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	o = a9
	goto h
i:
	bb = m.G0
	ai = 16
	U = bb - ai
	m.G0 = U
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aj
	bc = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	bd = Fn8581(m, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + ai
	u = base.B2i32(bd != 0)
	goto j
k:
	if u != 0 {
		ax = u
		ay = S
		ad = r
		goto o
	}
	bf = m.G0
	V = bf - 16
	m.G0 = V
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ak
	bg = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	al = Fn8598(m, bg)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto J
	}
	v = 0
K:
	m.G0 = V + 16
	am = 0
	an = base.B2i32(v&1 == am)
	if an == am {
		goto L
	}
	m.StepsLeft = b - 1
	bj = Fn7938(m, v)
	a = m.M
	b = m.StepsLeft
	ap = an
	aq = bj
M:
	W = ap
	w = aq
	goto l
J:
	bh = *(*int32)(unsafe.Add(a, uint32(al+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+32)))
	v = bi
	goto K
L:
	ao = v << 8
	ap = ao
	aq = ao | 14
	goto M
m:
	x = 0
	bl = m.G1
	if bl == 2 {
		goto N
	}
	y = d
	X = w
	Y = x
	Z = x
	aa = 1630
	as = x
O:
	bw = m.G1
	if bw == 2 {
		goto P
	}
	at = x
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
	ab = as
S:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(at == au) != 0 {
		goto T
	}
	av = y
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		J = W
		K = w
		L = q
		N = r
		O = T
		P = s
		Q = t
		R = 0
		goto a
	}
	ac = aw
	goto n
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	y = bq
	X = br
	Y = bs
	Z = bt
	aa = bu
	as = bv
	goto O
W:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	aw = 0
	goto d
P:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = bC
	goto Q
R:
	m.StepsLeft = b - 1
	bE = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	ab = bE
	goto S
T:
	m.StepsLeft = b - 1
	bG = Fn3836(m, y, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto W
	}
	av = bG
	goto U
V:
	aw = av
	goto d
p:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&8192 != 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = bV
Y:
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	z = bW
	A = aA
	g = d + 12
	goto q
X:
	aA = int32(uint32(az)>>15) & 127
	goto Y
r:
	m.StepsLeft = b - 1
	bY = Fn3056(m, z, A)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bZ = m.G1
	if bZ == aB {
		J = z
		K = A
		L = q
		N = ad
		O = g
		P = s
		Q = t
		R = aB
		goto a
	}
	i = bY
	goto s
t:
	aC = 0
	aD = aC
	aE = aC
	p = d + 20
	goto u
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&8192 == 0 {
		goto Z
	}
	b4 = base.B2i32(int32(uint32(B)>>15)&127 <= c)
	if int32(uint32(B)>>15)&127 <= c {
		I = i
		goto b
	}
	aH = g
	aI = b4
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(aH+l)))
	C = b5
	D = aI
	goto x
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b2 <= c {
		I = i
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = b3
	aI = B
	goto aa
y:
	m.StepsLeft = b - 1
	b7 = Fn8770(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		J = C
		K = c
		L = D
		N = i
		O = g
		P = l
		Q = p
		R = 2
		goto a
	}
	ae = b7
	goto z
A:
	E = ae
	goto B
C:
	if E != 0 {
		aO = E
		aP = D
		goto G
	}
	af = 2
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = aJ & 8192
	if aK != 0 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	n = cb
ac:
	if n == 0 {
		F = n
		G = af
		goto c
	}
	if c < 0 {
		F = n
		G = af
		goto c
	}
	cc = base.B2i32(n <= c)
	if n <= c {
		F = cc
		G = af
		goto c
	}
	if aK != 0 {
		goto ad
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = cd
ae:
	aM = aL + l
	ce = *(*int32)(unsafe.Add(a, uint32(aM)))
	F = aM
	G = ce
c:
	ag = F
	H = G
	goto D
ab:
	n = int32(uint32(aJ)>>15) & 127
	goto ac
ad:
	aL = g
	goto ae
E:
	m.StepsLeft = b - 1
	cg = Fn3070(m, i, H)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		J = ag
		K = c
		L = H
		N = i
		O = g
		P = l
		Q = p
		R = 3
		goto a
	}
	aN = cg
	goto F
H:
	aF = aO
	c = c + 1
	aG = aP
	l = l + 4
	goto v
I:
	m.StepsLeft = b
	return I
}
func Fn3200(m *base.Module, l0 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	bk = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bl = Fn8581(m, bk)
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
	bs = Fn8770(m, F)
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
	bO = *(*int32)(unsafe.Add(a, _consts[12]))
	I = bO
	J = ay ^ C - ay
	goto ac
ad:
	Y = 1
	m.StepsLeft = b - 1
	bQ = Fn3245(m, I, Y, Y)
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
	b7 = Fn5894(m, h)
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
	cc = Fn3081(m, c, 0, r)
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
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	K = cg
	goto J
K:
	m.StepsLeft = b - 1
	Fn3986(m, K, 16864362, 0)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cm = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn8598(m, cm)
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
	cp = Fn7938(m, N)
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
	cK = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	ai = cK
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn3836(m, O, ae, af, ag, ah, ai)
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
func Fn3305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bw = Fn3306(m, c, j)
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
	bA = Fn3306(m, x, c)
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
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bI = Fn3245(m, O, z, J)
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
func Fn3309(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn3310(m, c)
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
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bf = Fn3245(m, B, l, I)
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
		Fn3246(m, p, q, k, f)
		a = m.M
		b = m.StepsLeft
		goto a
	}
ag:
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3336(m, p, q, k, f, r, i)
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
	Fn3336(m, p, q, r, i, k, f)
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
	Fn3247(m, p, q, k, f, r, i, aq, aq)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = b6
	goto C
D:
	m.StepsLeft = b - 1
	Fn3986(m, ac, 16783328, 0)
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
func Fn3370(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bo, bp, bq, br, bs, s, bt, bu, bv, bw, bx, t, aA, u, aB int32
	var Y, by, bz, bA, bB, bC, bD, bE, e, bF, aC, aD, C, v, bG, aE int32
	var bH, aF, aG, bI, bJ, bK, bL, bM, Z, bN, bO, bP, D, aa, aH, bQ int32
	var bR, bS, bT, bU, bV, bW, aI, bX, bY, ab, bZ, aJ, aK, b0, b1, aL int32
	var b2, b3, b4, b5, b6, b7, b8, ac, b9, ca, cb, aM, cc, ad, cd, E int32
	var ce, F, cf, cg, ch, ci, cj, G, ck, cl, cm, cn, n, aN, aO, k int32
	var co, cp, cq, cr, cs, ct, cu, w, cv, aP, aQ, aR, cw, x, H, cx int32
	var aS, cy, aT, cz, cA, ae, cB, l, cC, cD, aU, cE, f, cF, o, cG int32
	var cH, aV, aW, af, I, J, cI, K, ag, ah, cJ, cK, cL, aX, cM, aY int32
	var cN, aZ, L, N, O, cO, cP, cQ, P, Q, R, S, T, cR, cS, cT int32
	var cU, cV, cW, U, cX, cY, cZ, ai, a0, c0, c, c1, a1, aj, c2, V int32
	var c3, c4, c5, c6, c7, y, c8, c9, da, db, dc, ak, W, a2, al, a3 int32
	var dd, de, df, dg, dh, di, dj, am, dk, a4, an, ao, ap, dl, a5, dm int32
	var dn, p, do, a6, dp, dq, a7, aq, dr, a8, ds, dt, a9, ba, bb, du int32
	var dv, dw, dx, dy, dz, z, dA, dB, dC, bc, dD, d, dE, dF, X, dG int32
	var ar, as, dH, dI, dJ, bd, dK, be, bf, bg, at, dL, dM, dN, bh, au int32
	var dO, dP, bi, dQ, q, bj, bk, dR, bl, dS, dT, dU, dV, av, aw, dW int32
	var dX, dY, ax, dZ, A, d0, d1, ay, d2, d3, d4, az, d5, bm, d6, d7 int32
	var bn, d8, g, h, i, j, d9, ea, eb, ec, ed, ee, B, ef, eg, eh int32
	_, _, _ = dS, d3, d6
	r = 0
	bo = m.G1
	if bo == 2 {
		goto k
	}
	t = l0
	aA = r
	u = r
	aB = r
	Y = r
l:
	by = m.G1
	if by == 2 {
		goto m
	}
	e = r
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	C = aA
	v = aB
p:
	bG = m.G1
	if t != 0 {
		goto q
	}
	aE = 1
r:
	if aE != 0 {
		goto s
	}
	E = t
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	c = C
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	aj = E
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	d = aj
z:
	dE = m.G1
	if dE == 0 {
		goto A
	}
	X = u
B:
	dG = m.G1
	if dG == 0 {
		goto C
	}
	as = X
D:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	bd = as
F:
	dK = m.G1
	if dK == 0 {
		goto G
	}
	bg = bd
H:
	at = bg
I:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	bh = at
K:
	au = bh
e:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto L
	}
	bi = c + 73
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	q = bi
	bj = base.B2i32(dQ != 1)
M:
	if bj != 0 {
		goto N
	}
	bk = 1
O:
	if bk == 0 {
		A = c
		goto f
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	aw = c
S:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	ax = aw
U:
	dZ = m.G1
	if dZ == 0 {
		az = ax
		goto g
	}
	A = ax
f:
	d0 = m.G1
	if d0 == 0 {
		goto V
	}
W:
	ay = A
X:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	az = ay
g:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
ab:
	bn = d
ac:
	d8 = m.G1
	if d8 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bt
	aA = bx
	u = bu
	aB = bv
	Y = bw
	goto l
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = j
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Y
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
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
	aC = m.G0
	aD = aC - 16
	m.G0 = aD
	C = aC
	v = aD
	goto p
q:
	aE = bG
	goto r
s:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(e == aF) != 0 {
		goto ae
	}
	ad = t
af:
	cd = m.G1
	if cd == 0 {
		bn = ad
		goto ac
	}
	E = ad
	goto t
ae:
	aG = 0
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	D = 16939814
	aa = 19
	aH = aG
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	aI = aG
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	ab = aH
al:
	bZ = m.G1
	aJ = 0
	if base.B2i32(bZ == aJ)|base.B2i32(aI == aJ) != 0 {
		goto am
	}
	aL = D
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cc = m.G1
	if cc == 1 {
		g = t
		h = C
		i = u
		j = 0
		goto a
	}
	ad = aM
	goto af
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	D = bN
	aa = bO
	aH = bP
	goto ah
ap:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = D
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aM = 0
	goto h
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aI = bW
	goto aj
ak:
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = bY
	goto al
am:
	aK = 0
	m.StepsLeft = b - 1
	b0 = Fn7545(m, ab, D, aa, aK)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ap
	}
	aL = b0
	goto an
ao:
	aM = aL
	goto h
u:
	F = 0
	cf = m.G1
	if cf == 2 {
		goto aq
	}
	n = E
	aN = F
	aO = F
	k = F
ar:
	co = m.G1
	if co == 2 {
		goto as
	}
	w = F
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	x = aN
	H = aO
av:
	cx = m.G1
	if x != 0 {
		goto aw
	}
	aS = 1
ax:
	if aS != 0 {
		goto ay
	}
	l = x
az:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(w == 1) != 0 {
		goto aA
	}
	f = n
aB:
	cF = m.G1
	if cF != 0 {
		goto aC
	}
	o = base.B2i32(f == 0)
aD:
	cG = m.G1
	if cG == 0 {
		goto aE
	}
	af = l
	I = o
	J = k
aF:
	cI = m.G1
	if cI == 0 {
		goto aG
	}
	ah = af
aH:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(w == 2) != 0 {
		goto aI
	}
aJ:
	cL = m.G1
	if cL == 0 {
		goto aK
	}
	aX = ah
aL:
	cM = m.G1
	if cM == 0 {
		goto aM
	}
	L = aX
	N = I
	O = J
c:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(w == 3) != 0 {
		goto aN
	}
aO:
	cQ = m.G1
	if cQ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = 1
	c0 = m.G1
	if c0 == a0 {
		g = E
		h = C
		i = u
		j = a0
		goto a
	}
	c = ai
	goto v
aq:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = ck
	aN = cn
	aO = cl
	k = cm
	goto ar
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = T
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(U))) = P
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	ai = 0
	goto d
as:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	w = cu
	goto at
au:
	aP = base.B2i32(n != 2)
	if aP != 0 {
		cw = *(*int32)(unsafe.Add(a, _consts[49]))
		x = cw
		H = aP
		goto av
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[50]))
	if aQ != 0 {
		goto aQ
	}
	aR = 18707840
aR:
	ai = aR
	goto d
aQ:
	aR = aQ
	goto aR
aw:
	aS = cx
	goto ax
ay:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(w == aT) != 0 {
		goto aS
	}
	ae = x
aT:
	cB = m.G1
	if cB == 0 {
		goto aU
	}
aV:
	l = ae
	goto az
aS:
	m.StepsLeft = b - 1
	cz = Fn7932(m, 16912086, 13)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		P = n
		Q = x
		R = H
		S = k
		T = 0
		goto b
	}
	ae = cz
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[49])) = ae
	goto aV
aA:
	m.StepsLeft = b - 1
	cD = Fn8480(m, n, l)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cE = m.G1
	if cE == aU {
		P = n
		Q = l
		R = H
		S = k
		T = aU
		goto b
	}
	f = cD
	goto aB
aC:
	o = H
	goto aD
aE:
	if o != 0 {
		L = l
		N = o
		O = k
		goto c
	}
	if f&3 != 0 {
		L = l
		N = o
		O = k
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if cH&31 != 12 {
		L = l
		N = o
		O = k
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aW = aV & -2
	af = aW
	I = aW
	J = aV
	goto aF
aG:
	K = af
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17964300 {
		aX = K
		goto aL
	}
	ag = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ag != 0 {
		K = ag
		goto aW
	}
	ah = ag
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4012(m, I, 17964300)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		P = f
		Q = ah
		R = I
		S = J
		T = 2
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aY = f + 20
	if J&1 != 0 {
		goto aX
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cN
aY:
	ai = aZ
	goto d
aX:
	aZ = aY
	goto aY
aN:
	m.StepsLeft = b - 1
	Fn4013(m, f, 16778438)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		P = f
		Q = L
		R = N
		S = O
		T = 3
		goto b
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	aj = a1
	goto x
y:
	V = 0
	c3 = m.G1
	if c3 == 2 {
		goto aZ
	}
	ak = 16893688
	W = v
	a2 = V
	al = V
	a3 = V
a0:
	dd = m.G1
	if dd == 2 {
		goto a1
	}
	am = V
a2:
	dk = m.G1
	if dk == 0 {
		goto a3
	}
	ao = a2
	ap = a3
a4:
	dl = m.G1
	a5 = 0
	if base.B2i32(dl == a5)|base.B2i32(am == a5) != 0 {
		goto a5
	}
	p = ao
a6:
	do = m.G1
	if do == 0 {
		goto a7
	}
	aq = al
a8:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(am == 1) != 0 {
		goto a9
	}
ba:
	dt = m.G1
	if dt == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dD = m.G1
	if dD == 1 {
		g = aj
		h = c
		i = u
		j = 2
		goto a
	}
	d = bc
	goto z
aZ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 20
	c7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	da = *(*int32)(unsafe.Add(a, uint32(y)+12))
	db = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ak = c8
	W = dc
	a2 = c9
	al = da
	a3 = db
	goto a0
j:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bb
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ap
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 20
	bc = 0
	goto i
a1:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	am = dj
	goto a2
a3:
	a4 = m.G0
	an = a4 - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = W
	ao = a4
	ap = an
	goto a4
a5:
	m.StepsLeft = b - 1
	dm = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		a9 = ao
		ba = al
		bb = 0
		goto j
	}
	p = dm
	goto a6
a7:
	a6 = p + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if dp&32 != 0 {
		goto bc
	}
	a7 = a6
bd:
	aq = a7
	goto a8
bc:
	dq = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dq
	goto bd
a9:
	m.StepsLeft = b - 1
	Fn7438(m, p, aq, ak, W)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	ds = m.G1
	if ds == a8 {
		a9 = p
		ba = aq
		bb = a8
		goto j
	}
	goto ba
bb:
	m.G0 = ap + 16
	bc = p
	goto i
A:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	X = dF
	goto B
C:
	if X != 0 {
		at = X
		goto I
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+73))))
	if ar != 0 {
		au = ar
		goto e
	}
	as = ar
	goto D
E:
	m.StepsLeft = b - 1
	dI = Fn7558(m, d, 16826062, 7)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = d
		h = c
		i = as
		j = 3
		goto a
	}
	bd = dI
	goto F
G:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	bf = base.B2i32(be != 1)
	if be != 1 {
		au = bf
		goto e
	}
	bg = bf
	goto H
J:
	m.StepsLeft = b - 1
	dM = Fn7558(m, d, 16788488, 5)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		g = d
		h = c
		i = at
		j = 4
		goto a
	}
	bh = dM
	goto K
L:
	q = au
	bj = Y
	goto M
N:
	bk = dO
	goto O
P:
	bl = 5
	m.StepsLeft = b - 1
	dS = Fn7558(m, d, 16828032, bl)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = d
		h = c
		i = q
		j = bl
		goto a
	}
	goto Q
R:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if dV != 1 {
		A = c
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+74))))
	if av != 0 {
		ay = av
		goto X
	}
	aw = av
	goto S
T:
	m.StepsLeft = b - 1
	dX = Fn7558(m, d, 16844700, 5)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = d
		h = aw
		i = q
		j = 6
		goto a
	}
	ax = dX
	goto U
V:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+74))))
	if d1 != 1 {
		az = A
		goto g
	}
	goto W
Y:
	m.StepsLeft = b - 1
	d3 = Fn7558(m, d, 16851545, 9)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = d
		h = ay
		i = q
		j = 7
		goto a
	}
	goto Z
aa:
	bm = 1
	m.StepsLeft = b - 1
	d6 = Fn7558(m, d, 16940801, bm)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bm {
		g = d
		h = az
		i = q
		j = 8
		goto a
	}
	goto ab
ad:
	m.G0 = v + 16
	m.StepsLeft = b
	return bn
}
func Fn3483(m *base.Module, l0 float64, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cs, ct, cu, cv, cw, e, cx, cy, cz, cA, bj, aG, bk, bl, cB int32
	var cC, cD, cE, cF, cG, cH, l, cI, cJ, W, X, aH, bm, E, F, cK int32
	var bn, Y, aI, bo, cL, bp, bq, aJ, aK, G, cM, br, Z, cN, cO, cP int32
	var cQ, cR, aa, cS, cT, cU, bs, bt, bu, cV, cW, cX, cY, cZ, c0, c1 int32
	var aL, c2, c3, aM, bv, c4, ab, ac, aN, c5, bw, c6, c7, f, c8, aO int32
	var c9, da, db, bx, dc, dd, by, bz, bA, de, df, dg, dh, di, dj, ad int32
	var dk, dl, dm, bB, dn, ae, do, dp, af, dq, dr, bC, ds, aP, dt, bD int32
	var H, I, du, ag, dv, ah, aQ, bE, bF, aR, dw, ai, dx, dy, dz, dA int32
	var dB, aj, dC, dD, dE, bG, bH, bI, dF, dG, dH, dI, dJ, dK, dL, aS int32
	var dM, dN, aT, bJ, dO, ak, al, aU, dP, bK, dQ, dR, g, dS, aV, dT int32
	var dU, dV, bL, dW, dX, bM, bN, bO, dY, dZ, d0, d1, d2, d3, am, d4 int32
	var d5, d6, bP, d7, aW, d8, aX, d9, ea, J, aY, eb, ec, K, aZ, ed int32
	var ee, an, ef, eg, eh, ei, ej, ao, ek, el, em, bQ, bR, bS, en, eo int32
	var ep, eq, er, es, et, a0, eu, ev, a1, bT, ew, ap, aq, a2, ex, bU int32
	var ey, ez, h, eA, a3, eB, eC, eD, bV, eE, eF, bW, bX, bY, eG, eH int32
	var eI, eJ, eK, eL, ar, eM, eN, eO, bZ, eP, L, eQ, eR, as, eS, eT int32
	var eU, eV, eW, at, eX, eY, eZ, b0, b1, b2, e0, e1, e2, e3, e4, e5 int32
	var e6, a4, e7, e8, a5, b3, e9, au, av, a6, fa, b4, fb, fc, i, fd int32
	var a7, fe, ff, fg, b5, fh, fi, b6, b7, b8, fj, fk, fl, fm, fn, fo int32
	var aw, fp, fq, fr, b9, fs, a8, ft, fu, a9, fv, fw, fx, ca, ba, fy int32
	var s, t, u, v, fz, fA, fB, fC, fD, fE, j, fF, fG, fH int32
	var cb, fI, fJ, fK, fL, N, d, cc, cd, ce, O, fM, k, ax, w, cf float64
	var P, cg, ch, Q, ay, az, fN, bb, R, bc, x, ci, y, cj, S, ck float64
	var aA, bd, be, fO, bf, T, bg, cl, c, fP, aB, aC, fQ, fR, fS, fT float64
	var n, fU, aD, aE, fV, fW, fX, fY, o, U, V, fZ, bh, aF, f0, bi float64
	var z, A, B, C float64
	var p, cm, cn, q, co, cp, r, cq, cr int64
	D = 0
	cb = float64(0)
	cs = m.G1
	if cs == 2 {
		goto t
	}
	N = l0
	d = l1
	bj = D
	aG = D
	bk = D
	bl = D
	cc = cb
	cd = cb
u:
	cB = m.G1
	if cB == 2 {
		goto v
	}
	l = D
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	E = bj
	F = bk
	k = cc
	ax = cd
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	Q = N
	ay = d
	aJ = E
	aK = aG
	G = bl
	az = ax
A:
	cM = m.G1
	br = 0
	if base.B2i32(cM == br)|base.B2i32(l == br) != 0 {
		goto B
	}
	ae = aJ
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	af = aK
E:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
	aP = ae
G:
	dt = m.G1
	if dt == 0 {
		ba = aP
		goto k
	}
	R = Q
	bc = ay
	bD = aP
	H = af
	I = G
	x = az
H:
	du = m.G1
	if du != 0 {
		goto I
	}
	ag = base.F64_ne(k, float64(0))
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	aA = R
	bd = bc
	aR = ag
	be = k
L:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	aW = aR
N:
	d8 = m.G1
	if d8 == 0 {
		ba = aW
		goto k
	}
	T = aA
	bg = bd
	aX = aW
	cl = be
O:
	d9 = m.G1
	if d9 == 0 {
		goto P
	}
	U = bg
	V = cl
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	L = aX
S:
	eQ = m.G1
	if eQ != 0 {
		goto T
	}
	aF = base.F64_mul(T, U)
U:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	a8 = I
W:
	ft = m.G1
	if ft == 0 {
		goto X
	}
	a9 = H
Y:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	ca = L
aa:
	ba = ca
k:
	fy = m.G1
	if fy == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 48
	cw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cw)))
	fI = *(*float64)(unsafe.Add(a, uint32(e)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fJ = *(*float64)(unsafe.Add(a, uint32(e)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fK = *(*float64)(unsafe.Add(a, uint32(e)+40))
	fL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	N = fI
	d = fL
	bj = cx
	aG = cy
	bk = cz
	bl = cA
	cc = fJ
	cd = fK
	goto u
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = v
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*float64)(unsafe.Add(a, uint32(j))) = z
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = C
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 48
	m.StepsLeft = b
	return 0
v:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	l = cH
	goto w
x:
	cJ = m.G0
	W = cJ - 32
	m.G0 = W
	X = W + 24
	p = base.I64_reinterpret_f64(d)
	aH = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	bm = aH - 1023
	if 1075 <= uint32(aH) {
		goto ac
	}
	if uint32(aH) <= 1022 {
		goto ad
	}
	cm = base.I64_extend_i32_u(bm)
	if p<<(uint(cm)%64)&4503599627370495 == 0 {
		goto ae
	}
	cn = int64(-4503599627370496) >> (uint(cm) % 64) & p
	*(*int64)(unsafe.Add(a, uint32(X))) = cn
	ce = base.F64_sub(d, base.F64_reinterpret_i64(cn))
af:
	O = ce
h:
	fM = *(*float64)(unsafe.Add(a, uint32(W)+24))
	E = base.F64_eq(O, float64(0.5))
	F = W
	k = O
	ax = fM
	goto y
ac:
	*(*float64)(unsafe.Add(a, uint32(X))) = d
	if base.B2i32(bm == 1024)&base.B2i32(p&4503599627370495 != 0) != 0 {
		ce = d
		goto af
	}
	O = base.F64_reinterpret_i64(p & int64(-9223372036854775807-1))
	goto h
ad:
	*(*int64)(unsafe.Add(a, uint32(X))) = p & int64(-9223372036854775807-1)
	O = d
	goto h
ae:
	*(*float64)(unsafe.Add(a, uint32(X))) = d
	O = base.F64_reinterpret_i64(p & int64(-9223372036854775807-1))
	goto h
z:
	if E == 0 {
		goto ag
	}
ah:
	w = base.F64_mul(ax, float64(0.5))
	Y = F + 8
	q = base.I64_reinterpret_f64(w)
	aI = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	bo = aI - 1023
	if 1075 <= uint32(aI) {
		goto ai
	}
	if uint32(aI) <= 1022 {
		goto aj
	}
	co = base.I64_extend_i32_u(bo)
	if q<<(uint(co)%64)&4503599627370495 == 0 {
		goto ak
	}
	cp = int64(-4503599627370496) >> (uint(co) % 64) & q
	*(*int64)(unsafe.Add(a, uint32(Y))) = cp
	cf = base.F64_sub(w, base.F64_reinterpret_i64(cp))
al:
	P = cf
i:
	cL = *(*int32)(unsafe.Add(a, _consts[51]))
	cg = base.F64_neg(N)
	bp = base.F64_ne(P, k)
	bq = bp ^ E
	if bq != 0 {
		goto am
	}
	ch = N
an:
	Q = ch
	ay = P
	aJ = bq
	aK = bp
	G = cL
	az = cg
	goto A
ag:
	bn = base.F64_ne(k, float64(-0.5))
	if bn != 0 {
		R = N
		bc = d
		bD = E
		H = aG
		I = bn
		x = ax
		goto H
	}
	goto ah
ai:
	*(*float64)(unsafe.Add(a, uint32(Y))) = w
	if base.B2i32(bo == 1024)&base.B2i32(q&4503599627370495 != 0) != 0 {
		cf = w
		goto al
	}
	P = base.F64_reinterpret_i64(q & int64(-9223372036854775807-1))
	goto i
aj:
	*(*int64)(unsafe.Add(a, uint32(Y))) = q & int64(-9223372036854775807-1)
	P = w
	goto i
ak:
	*(*float64)(unsafe.Add(a, uint32(Y))) = w
	P = base.F64_reinterpret_i64(q & int64(-9223372036854775807-1))
	goto i
am:
	ch = cg
	goto an
B:
	Z = 0
	cN = m.G1
	if cN == 2 {
		goto ao
	}
	bb = Q
	bs = Z
	bt = Z
	bu = Z
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	aL = Z
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
	ab = bs
	ac = bt
	aN = bu
at:
	c5 = m.G1
	bw = 0
	if base.B2i32(c5 == bw)|base.B2i32(aL == bw) != 0 {
		goto au
	}
	f = ab
av:
	c8 = m.G1
	if c8 == 0 {
		goto aw
	}
	aO = ac
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
az:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aL == 1) != 0 {
		goto aA
	}
d:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dn = m.G1
	if dn == 1 {
		z = Q
		A = ay
		s = aJ
		t = aK
		u = G
		B = k
		C = az
		v = 0
		goto a
	}
	ae = bB
	goto C
ao:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cR)))
	fN = *(*float64)(unsafe.Add(a, uint32(aa)))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bb = fN
	bs = cU
	bt = cS
	bu = cT
	goto ap
m:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bA
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*float64)(unsafe.Add(a, uint32(ad))) = bb
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aN
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bB = 0
	goto l
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aL = c1
	goto ar
as:
	c3 = m.G0
	aM = c3 - 16
	m.G0 = aM
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bv
	c4 = *(*int32)(unsafe.Add(a, _consts[52]))
	ab = bv
	ac = c4
	aN = aM
	goto at
au:
	m.StepsLeft = b - 1
	c6 = Fn4455(m, ab, ac, 4, 20)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		by = ab
		bz = ac
		bA = 0
		goto m
	}
	f = c6
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = bb
	aO = base.B2i32(f == 0)
	goto ax
ay:
	if aO != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if da&8 != 0 {
		goto d
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn8424(m, f)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dc = m.G1
	if dc == bx {
		by = f
		bz = aO
		bA = bx
		goto m
	}
	goto d
aB:
	m.G0 = aN + 16
	bB = f
	goto l
D:
	dp = *(*int32)(unsafe.Add(a, _consts[53]))
	af = dp
	goto E
F:
	m.StepsLeft = b - 1
	dr = Fn3484(m, af, G, ae)
	a = m.M
	b = m.StepsLeft
	bC = 1
	ds = m.G1
	if ds == bC {
		z = Q
		A = ay
		s = ae
		t = af
		u = G
		B = k
		C = az
		v = bC
		goto a
	}
	aP = dr
	goto G
I:
	ag = bD
	goto J
K:
	if ag != 0 {
		T = R
		bg = bc
		aX = ag
		cl = k
		goto O
	}
	ci = base.F64_neg(R)
	y = base.F64_mul(x, float64(0.5))
	ah = F + 16
	r = base.I64_reinterpret_f64(y)
	aQ = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	bE = aQ - 1023
	if 1075 <= uint32(aQ) {
		goto aC
	}
	if uint32(aQ) <= 1022 {
		goto aD
	}
	cq = base.I64_extend_i32_u(bE)
	if r<<(uint(cq)%64)&4503599627370495 == 0 {
		goto aE
	}
	cr = int64(-4503599627370496) >> (uint(cq) % 64) & r
	*(*int64)(unsafe.Add(a, uint32(ah))) = cr
	cj = base.F64_sub(y, base.F64_reinterpret_i64(cr))
aF:
	S = cj
j:
	bF = base.F64_ne(S, float64(0))
	if bF != 0 {
		goto aG
	}
	ck = R
aH:
	aA = ck
	bd = ci
	aR = bF
	be = S
	goto L
aC:
	*(*float64)(unsafe.Add(a, uint32(ah))) = y
	if base.B2i32(bE == 1024)&base.B2i32(r&4503599627370495 != 0) != 0 {
		cj = y
		goto aF
	}
	S = base.F64_reinterpret_i64(r & int64(-9223372036854775807-1))
	goto j
aD:
	*(*int64)(unsafe.Add(a, uint32(ah))) = r & int64(-9223372036854775807-1)
	S = y
	goto j
aE:
	*(*float64)(unsafe.Add(a, uint32(ah))) = y
	S = base.F64_reinterpret_i64(r & int64(-9223372036854775807-1))
	goto j
aG:
	ck = ci
	goto aH
M:
	ai = 0
	dx = m.G1
	if dx == 2 {
		goto aI
	}
	bf = aA
	bG = ai
	bH = ai
	bI = ai
aJ:
	dF = m.G1
	if dF == 2 {
		goto aK
	}
	aS = ai
aL:
	dM = m.G1
	if dM == 0 {
		goto aM
	}
	ak = bG
	al = bH
	aU = bI
aN:
	dP = m.G1
	bK = 0
	if base.B2i32(dP == bK)|base.B2i32(aS == bK) != 0 {
		goto aO
	}
	g = ak
aP:
	dS = m.G1
	if dS == 0 {
		goto aQ
	}
	aV = al
aR:
	dT = m.G1
	if dT == 0 {
		goto aS
	}
aT:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aS == 1) != 0 {
		goto aU
	}
e:
	dX = m.G1
	if dX == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d7 = m.G1
	if d7 == 1 {
		z = aA
		A = bd
		s = aR
		t = H
		u = I
		B = be
		C = x
		v = 2
		goto a
	}
	aW = bP
	goto N
aI:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dB)))
	fO = *(*float64)(unsafe.Add(a, uint32(aj)))
	dC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bf = fO
	bG = dE
	bH = dC
	bI = dD
	goto aJ
o:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bO
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*float64)(unsafe.Add(a, uint32(am))) = bf
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aU
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bP = 0
	goto n
aK:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aS = dL
	goto aL
aM:
	dN = m.G0
	aT = dN - 16
	m.G0 = aT
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bJ
	dO = *(*int32)(unsafe.Add(a, _consts[52]))
	ak = bJ
	al = dO
	aU = aT
	goto aN
aO:
	m.StepsLeft = b - 1
	dQ = Fn4455(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bM = ak
		bN = al
		bO = 0
		goto o
	}
	g = dQ
	goto aP
aQ:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = bf
	aV = base.B2i32(g == 0)
	goto aR
aS:
	if aV != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dU&8 != 0 {
		goto e
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn8424(m, g)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dW = m.G1
	if dW == bL {
		bM = g
		bN = aV
		bO = bL
		goto o
	}
	goto e
aV:
	m.G0 = aU + 16
	bP = g
	goto n
P:
	c = base.F64_mul(bg, float64(3.141592653589793))
	ea = m.G0
	J = ea - 16
	m.G0 = J
	aY = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aY) <= 1072243195 {
		goto aW
	}
	if 2146435072 <= uint32(aY) {
		goto aX
	}
	m.StepsLeft = b - 1
	eb = Fn9761(m, c, J)
	a = m.M
	b = m.StepsLeft
	aB = *(*float64)(unsafe.Add(a, uint32(J)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(J)))
	switch eb&3 - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	m.StepsLeft = b - 1
	fQ = Fn9762(m, aC, aB, 1)
	a = m.M
	b = m.StepsLeft
	n = fQ
b:
	m.G0 = J + 16
	ec = m.G0
	K = ec - 16
	m.G0 = K
	aZ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aZ) <= 1072243195 {
		goto a1
	}
	if 2146435072 <= uint32(aZ) {
		o = base.F64_sub(c, c)
		goto c
	}
	m.StepsLeft = b - 1
	ed = Fn9761(m, c, K)
	a = m.M
	b = m.StepsLeft
	aD = *(*float64)(unsafe.Add(a, uint32(K)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(K)))
	switch ed&3 - 1 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
	m.StepsLeft = b - 1
	fV = Fn9760(m, aE, aD)
	a = m.M
	b = m.StepsLeft
	o = fV
c:
	m.G0 = K + 16
	U = n
	V = base.F64_mul(T, o)
	goto Q
aW:
	if uint32(aY) < 1045430272 {
		n = c
		goto b
	}
	m.StepsLeft = b - 1
	fP = Fn9762(m, c, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	n = fP
	goto b
aX:
	n = base.F64_sub(c, c)
	goto b
a0:
	m.StepsLeft = b - 1
	fT = Fn9760(m, aC, aB)
	a = m.M
	b = m.StepsLeft
	n = base.F64_neg(fT)
	goto b
aZ:
	m.StepsLeft = b - 1
	fS = Fn9762(m, aC, aB, 1)
	a = m.M
	b = m.StepsLeft
	n = base.F64_neg(fS)
	goto b
aY:
	m.StepsLeft = b - 1
	fR = Fn9760(m, aC, aB)
	a = m.M
	b = m.StepsLeft
	n = fR
	goto b
a1:
	if uint32(aZ) < 1044816030 {
		o = float64(1)
		goto c
	}
	m.StepsLeft = b - 1
	fU = Fn9760(m, c, float64(0))
	a = m.M
	b = m.StepsLeft
	o = fU
	goto c
a4:
	m.StepsLeft = b - 1
	fY = Fn9762(m, aE, aD, 1)
	a = m.M
	b = m.StepsLeft
	o = fY
	goto c
a3:
	m.StepsLeft = b - 1
	fX = Fn9760(m, aE, aD)
	a = m.M
	b = m.StepsLeft
	o = base.F64_neg(fX)
	goto c
a2:
	m.StepsLeft = b - 1
	fW = Fn9762(m, aE, aD, 1)
	a = m.M
	b = m.StepsLeft
	o = base.F64_neg(fW)
	goto c
R:
	an = 0
	ef = m.G1
	if ef == 2 {
		goto a5
	}
	bh = V
	bQ = an
	bR = an
	bS = an
a6:
	en = m.G1
	if en == 2 {
		goto a7
	}
	a0 = an
a8:
	eu = m.G1
	if eu == 0 {
		goto a9
	}
	ap = bQ
	aq = bR
	a2 = bS
ba:
	ex = m.G1
	bU = 0
	if base.B2i32(ex == bU)|base.B2i32(a0 == bU) != 0 {
		goto bb
	}
	h = ap
bc:
	eA = m.G1
	if eA == 0 {
		goto bd
	}
	a3 = aq
be:
	eB = m.G1
	if eB == 0 {
		goto bf
	}
bg:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(a0 == 1) != 0 {
		goto bh
	}
f:
	eF = m.G1
	if eF == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eP = m.G1
	if eP == 1 {
		z = T
		A = U
		s = aX
		t = H
		u = I
		B = V
		C = x
		v = 3
		goto a
	}
	L = bZ
	goto S
a5:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ej)))
	fZ = *(*float64)(unsafe.Add(a, uint32(ao)))
	ek = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	em = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bh = fZ
	bQ = em
	bR = ek
	bS = el
	goto a6
q:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bY
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*float64)(unsafe.Add(a, uint32(ar))) = bh
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = a2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	bZ = 0
	goto p
a7:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	a0 = et
	goto a8
a9:
	ev = m.G0
	a1 = ev - 16
	m.G0 = a1
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bT
	ew = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = bT
	aq = ew
	a2 = a1
	goto ba
bb:
	m.StepsLeft = b - 1
	ey = Fn4455(m, ap, aq, 4, 20)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bW = ap
		bX = aq
		bY = 0
		goto q
	}
	h = ey
	goto bc
bd:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = bh
	a3 = base.B2i32(h == 0)
	goto be
bf:
	if a3 != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if eC&8 != 0 {
		goto f
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn8424(m, h)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eE = m.G1
	if eE == bV {
		bW = h
		bX = a3
		bY = bV
		goto q
	}
	goto f
bi:
	m.G0 = a2 + 16
	bZ = h
	goto p
T:
	aF = T
	goto U
V:
	as = 0
	eS = m.G1
	if eS == 2 {
		goto bj
	}
	bi = aF
	b0 = as
	b1 = as
	b2 = as
bk:
	e0 = m.G1
	if e0 == 2 {
		goto bl
	}
	a4 = as
bm:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	au = b0
	av = b1
	a6 = b2
bo:
	fa = m.G1
	b4 = 0
	if base.B2i32(fa == b4)|base.B2i32(a4 == b4) != 0 {
		goto bp
	}
	i = au
bq:
	fd = m.G1
	if fd == 0 {
		goto br
	}
	a7 = av
bs:
	fe = m.G1
	if fe == 0 {
		goto bt
	}
bu:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(a4 == 1) != 0 {
		goto bv
	}
g:
	fi = m.G1
	if fi == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fs = m.G1
	if fs == 1 {
		z = aF
		A = U
		s = L
		t = H
		u = I
		B = V
		C = x
		v = 4
		goto a
	}
	a8 = b9
	goto W
bj:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 20
	eW = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eW)))
	f0 = *(*float64)(unsafe.Add(a, uint32(at)))
	eX = *(*int32)(unsafe.Add(a, uint32(at)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(at)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bi = f0
	b0 = eZ
	b1 = eX
	b2 = eY
	goto bk
s:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = b8
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*float64)(unsafe.Add(a, uint32(aw))) = bi
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = a6
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
	b9 = 0
	goto r
bl:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	a4 = e6
	goto bm
bn:
	e8 = m.G0
	a5 = e8 - 16
	m.G0 = a5
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = b3
	e9 = *(*int32)(unsafe.Add(a, _consts[52]))
	au = b3
	av = e9
	a6 = a5
	goto bo
bp:
	m.StepsLeft = b - 1
	fb = Fn4455(m, au, av, 4, 20)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		b6 = au
		b7 = av
		b8 = 0
		goto s
	}
	i = fb
	goto bq
br:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = bi
	a7 = base.B2i32(i == 0)
	goto bs
bt:
	if a7 != 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ff&8 != 0 {
		goto g
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn8424(m, i)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fh = m.G1
	if fh == b5 {
		b6 = i
		b7 = a7
		b8 = b5
		goto s
	}
	goto g
bw:
	m.G0 = a6 + 16
	b9 = i
	goto r
X:
	fu = *(*int32)(unsafe.Add(a, _consts[53]))
	a9 = fu
	goto Y
Z:
	m.StepsLeft = b - 1
	fw = Fn3484(m, a9, L, a8)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		z = aF
		A = U
		s = L
		t = a9
		u = a8
		B = V
		C = x
		v = 5
		goto a
	}
	ca = fw
	goto aa
ab:
	m.G0 = F + 32
	m.StepsLeft = b
	return ba
}
func Fn3490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bk, bl, bm, bn, bo, t, bp, bq, br, bs, bt, c, e, aH, aI int32
	var r, bu, bv, bw, bx, by, bz, bA, i, bB, bC, aJ, aj, u, bD, bE int32
	var aK, aL, bF, bG, L, bH, aM, aN, bI, bJ, bK, bL, bM, ak, bN, bO int32
	var bP, v, al, aO, bQ, bR, bS, bT, bU, bV, bW, aP, bX, w, bY, aQ int32
	var aR, bZ, b0, N, b1, aS, b2, b3, O, b4, b5, b6, b7, b8, b9, am int32
	var ca, cb, cc, an, cd, P, ce, cf, aT, ao, cg, ap, ch, ci, cj, ck int32
	var cl, Q, cm, cn, co, cp, s, k, aU, aV, cq, cr, cs, ct, cu, cv int32
	var cw, x, cx, cy, aW, f, R, cz, aX, cA, aY, cB, cC, aq, cD, g int32
	var cE, y, cF, cG, cH, cI, aZ, cJ, ar, cK, z, cL, S, T, cM, cN int32
	var cO, cP, cQ, U, cR, a0, cS, cT, a1, as, cU, V, W, X, Y, cV int32
	var cW, cX, cY, cZ, c0, Z, c1, c2, c3, a2, a3, c4, at, c5, d, A int32
	var c6, B, c7, a4, au, h, c8, c9, aa, da, a5, db, dc, dd, de, df int32
	var av, dg, dh, di, C, aw, a6, dj, dk, dl, dm, dn, do, dp, a7, dq int32
	var D, dr, a8, a9, ds, dt, ab, du, ba, dv, dw, ac, dx, dy, dz, dA int32
	var dB, dC, ax, dD, dE, dF, ay, dG, ad, dH, dI, bb, ae, dJ, dK, af int32
	var dL, bc, dM, dN, dO, dP, dQ, az, dR, dS, dT, E, aA, bd, dU, dV int32
	var dW, dX, dY, dZ, d0, be, d1, F, d2, bf, bg, d3, d4, ag, d5, bh int32
	var d6, d7, ah, d8, d9, ea, eb, ec, ed, aB, ee, ef, eg, aC, eh, G int32
	var ei, aD, ej, ek, el, em, aE, en, ai, aF, eo, ep, eq, aG, er, l int32
	var H, I, es, et, bi, eu, ev, bj, j, ew, n, o, p, q, ex, ey int32
	var ez, eA, eB, eC, J, eD, eE, eF int32
	K = 0
	bk = m.G1
	if bk == 2 {
		goto o
	}
	c = l0
	e = l1
	aH = K
	aI = K
	r = K
p:
	bu = m.G1
	if bu == 2 {
		goto q
	}
	i = K
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	aj = aH
	u = aI
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	L = aj
v:
	bH = m.G1
	aM = 0
	if base.B2i32(bH == aM)|base.B2i32(i == aM) != 0 {
		goto w
	}
	P = L
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	ao = P
z:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	at = e
B:
	c5 = m.G1
	if c5 == 0 {
		j = at
		goto a
	}
	d = at
	A = ao
c:
	c6 = m.G1
	if c6 != 0 {
		goto C
	}
	B = base.B2i32(c == 0)
D:
	c7 = m.G1
	if c7 == 0 {
		goto E
	}
	au = B
	h = r
F:
	c8 = m.G1
	if c8 == 0 {
		goto G
	}
	aa = au
H:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	ad = aa
J:
	dH = m.G1
	if dH == 0 {
		goto K
	}
	bb = ad
L:
	ae = bb
M:
	dJ = m.G1
	if dJ == 0 {
		goto N
	}
	af = ae
O:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	G = af
Q:
	ei = m.G1
	if ei == 0 {
		goto R
	}
	aD = G
S:
	ej = m.G1
	if base.B2i32(ej == 0)&base.B2i32(d == 1) != 0 {
		goto T
	}
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
	aE = d
V:
	en = m.G1
	if en == 0 {
		j = aE
		goto a
	}
	ai = aE
	aF = aD
W:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	aG = ai
Y:
	er = m.G1
	if er == 0 {
		j = aG
		goto a
	}
	l = aG
	H = aF
	I = h
d:
	es = m.G1
	if es == 0 {
		goto Z
	}
aa:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(i == 6) != 0 {
		goto ab
	}
	bj = l
ac:
	j = bj
a:
	ew = m.G1
	if ew == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bp
	e = bt
	aH = bq
	aI = br
	r = bs
	goto p
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = q
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
	m.StepsLeft = b
	return 0
q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	i = bA
	goto r
s:
	bC = m.G0
	aJ = bC - 16
	m.G0 = aJ
	aj = c & 1
	u = aJ
	goto t
u:
	if aj == 0 {
		goto ae
	}
af:
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	L = bG
	goto v
ae:
	bE = base.B2i32(c == 0)
	if c == 0 {
		d = e
		A = bE
		goto c
	}
	aK = c & 2
	if aK != 0 {
		d = e
		A = aK
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = base.B2i32(aL&31 != 10)
	if aL&31 != 10 {
		d = e
		A = bF
		goto c
	}
	goto af
w:
	aN = 0
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	v = L
	al = 43
	aO = aN
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	aP = aN
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	w = aO
al:
	bY = m.G1
	aQ = 0
	if base.B2i32(bY == aQ)|base.B2i32(aP == aQ) != 0 {
		goto am
	}
	N = v
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		n = e
		o = L
		p = r
		q = 0
		goto b
	}
	P = an
	goto x
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ak)))
	bO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = bN
	al = bO
	aO = bP
	goto ah
ap:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = w
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	an = 0
	goto f
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aP = bW
	goto aj
ak:
	if v != 0 {
		w = 0
		goto al
	}
	an = 1
	goto f
am:
	aR = 0
	m.StepsLeft = b - 1
	bZ = Fn8611(m, v, al, aR)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ap
	}
	N = bZ
	goto an
ao:
	if N == 0 {
		O = w
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aS == 0 {
		O = w
		goto g
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if b2&15 == 7 {
		O = w
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = int32(uint32(b3)>>20) & 1
g:
	an = O
	goto f
y:
	cf = base.B2i32(P == 0)
	if P == 0 {
		d = e
		A = cf
		goto c
	}
	if c == 1 {
		j = e
		goto a
	}
	aT = base.B2i32(e != 1)
	if aT != 0 {
		ao = aT
		goto z
	}
	j = c
	goto a
A:
	ap = 0
	ch = m.G1
	if ch == 2 {
		goto aq
	}
	s = c
	k = e
	aU = ap
	aV = ap
ar:
	cq = m.G1
	if cq == 2 {
		goto as
	}
	x = ap
at:
	cx = m.G1
	if cx == 0 {
		goto au
	}
	f = aU
	R = aV
av:
	cz = m.G1
	if R != 0 {
		goto aw
	}
	aX = 1
ax:
	if aX != 0 {
		goto ay
	}
	g = s
az:
	cE = m.G1
	if cE != 0 {
		goto aA
	}
	y = base.B2i32(g == 0)
aB:
	cF = m.G1
	if cF == 0 {
		goto aC
	}
aD:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(x == 1) != 0 {
		goto aE
	}
	ar = g
aF:
	cK = m.G1
	if cK == 0 {
		as = ar
		goto m
	}
	z = ar
h:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	S = z
	T = k
aH:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(x == 2) != 0 {
		goto aI
	}
aJ:
	cO = m.G1
	if cO == 0 {
		goto aK
	}
	U = S
aL:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(x == 3) != 0 {
		goto aM
	}
	a1 = U
aN:
	as = a1
m:
	cU = m.G1
	if cU == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a3 = 1
	c4 = m.G1
	if c4 == a3 {
		n = e
		o = ao
		p = r
		q = a3
		goto b
	}
	at = a2
	goto B
aq:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	cn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = cm
	k = cp
	aU = cn
	aV = co
	goto ar
e:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = Y
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a2 = 0
	goto n
as:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	x = cw
	goto at
au:
	cy = m.G0
	aW = cy - 16
	m.G0 = aW
	f = aW
	R = base.B2i32(s&1 == 0)
	goto av
aw:
	aX = cz
	goto ax
ay:
	cA = m.G1
	aY = 0
	if base.B2i32(cA == aY)|base.B2i32(x == aY) != 0 {
		goto aP
	}
	aq = s
aQ:
	cD = m.G1
	if cD == 0 {
		as = aq
		goto m
	}
	g = aq
	goto az
aP:
	m.StepsLeft = b - 1
	cB = Fn5911(m, s, k)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		V = s
		W = k
		X = R
		Y = 0
		goto e
	}
	aq = cB
	goto aQ
aA:
	y = R
	goto aB
aC:
	if y != 0 {
		z = g
		goto h
	}
	if g&2 != 0 {
		z = g
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if cG&31 != 10 {
		z = g
		goto h
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	cI = Fn3302(m, g, k)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cJ = m.G1
	if cJ == aZ {
		V = g
		W = k
		X = y
		Y = aZ
		goto e
	}
	ar = cI
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	S = f + 12
	T = f + 8
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5876(m, S, T)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		V = S
		W = T
		X = y
		Y = 2
		goto e
	}
	goto aJ
aK:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = cQ
	goto aL
aM:
	a0 = 1
	m.StepsLeft = b - 1
	cS = Fn8618(m, U, 43, a0, f)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a0 {
		V = U
		W = T
		X = y
		Y = 3
		goto e
	}
	a1 = cS
	goto aN
aO:
	m.G0 = f + 16
	a2 = as
	goto n
C:
	B = A
	goto D
E:
	if B != 0 {
		l = d
		H = B
		I = r
		goto d
	}
	if c&3 != 0 {
		l = d
		H = B
		I = r
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a4
	h = base.B2i32(a4&31 != 4)
	goto F
G:
	if h != 0 {
		ae = au
		goto M
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[52]))
	aa = c9
	goto H
I:
	a5 = 0
	db = m.G1
	if db == 2 {
		goto aR
	}
	C = aa
	aw = 43
	a6 = a5
aS:
	dj = m.G1
	if dj == 2 {
		goto aT
	}
	a7 = a5
aU:
	dq = m.G1
	if dq == 0 {
		goto aV
	}
	D = a6
aW:
	dr = m.G1
	a8 = 0
	if base.B2i32(dr == a8)|base.B2i32(a7 == a8) != 0 {
		goto aX
	}
	ab = C
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		n = d
		o = aa
		p = h
		q = 2
		goto b
	}
	ad = ay
	goto J
aR:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	dh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	di = *(*int32)(unsafe.Add(a, uint32(av)+8))
	C = dg
	aw = dh
	a6 = di
	goto aS
a0:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a9
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = C
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = D
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	ay = 0
	goto i
aT:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a7 = dp
	goto aU
aV:
	if C != 0 {
		D = 0
		goto aW
	}
	ay = 1
	goto i
aX:
	a9 = 0
	m.StepsLeft = b - 1
	ds = Fn8611(m, C, aw, a9)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a0
	}
	ab = ds
	goto aY
aZ:
	if ab == 0 {
		ac = D
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if ba == 0 {
		ac = D
		goto j
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if dv&15 == 7 {
		ac = D
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = int32(uint32(dw)>>20) & 1
j:
	ay = ac
	goto i
K:
	if ad != 0 {
		aD = ad
		goto S
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = dI
	goto L
N:
	if ae&31 != 15 {
		l = d
		H = ae
		I = h
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, _consts[54]))
	af = dK
	goto O
P:
	bc = 0
	dM = m.G1
	if dM == 2 {
		goto a1
	}
	E = af
	aA = 43
	bd = bc
a2:
	dU = m.G1
	if dU == 2 {
		goto a3
	}
	be = bc
a4:
	d1 = m.G1
	if d1 == 0 {
		goto a5
	}
	F = bd
a6:
	d2 = m.G1
	bf = 0
	if base.B2i32(d2 == bf)|base.B2i32(be == bf) != 0 {
		goto a7
	}
	ag = E
a8:
	d5 = m.G1
	if d5 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eh = m.G1
	if eh == 1 {
		n = d
		o = af
		p = h
		q = 3
		goto b
	}
	G = aC
	goto Q
a1:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	dS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	E = dR
	aA = dS
	bd = dT
	goto a2
ba:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bg
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = F
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	aC = 0
	goto k
a3:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	be = d0
	goto a4
a5:
	if E != 0 {
		F = 0
		goto a6
	}
	aC = 1
	goto k
a7:
	bg = 0
	m.StepsLeft = b - 1
	d3 = Fn8611(m, E, aA, bg)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto ba
	}
	ag = d3
	goto a8
a9:
	if ag == 0 {
		ah = F
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if bh == 0 {
		ah = F
		goto l
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if d6&15 == 7 {
		ah = F
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(uint32(d7)>>20) & 1
l:
	aC = ah
	goto k
R:
	if G == 0 {
		l = d
		H = G
		I = h
		goto d
	}
	if d != 1 {
		ai = d
		aF = G
		goto W
	}
	j = c
	goto a
T:
	j = c
	goto a
U:
	m.StepsLeft = b - 1
	el = Fn5883(m, c, d)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		n = d
		o = aD
		p = h
		q = 4
		goto b
	}
	aE = el
	goto V
X:
	m.StepsLeft = b - 1
	ep = Fn6864(m, c, ai)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		n = ai
		o = aF
		p = h
		q = 5
		goto b
	}
	aG = ep
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	goto aa
ab:
	bi = 1
	m.StepsLeft = b - 1
	eu = Fn8618(m, c, 43, bi, u)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == bi {
		n = l
		o = H
		p = I
		q = 6
		goto b
	}
	bj = eu
	goto ac
ad:
	m.G0 = u + 16
	m.StepsLeft = b
	return j
}
func Fn3540(m *base.Module, l0 int32) int32 {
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
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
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
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	if aD == bH {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, _consts[57]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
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
	b4 = Fn8617(m, I, o, 140, J)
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
	if b9 != 3399 {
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
	cb = Fn8618(m, o, 140, ac, t)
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
	dT = Fn6102(m, ah, ai, a1, a2)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a7
	de = *(*int32)(unsafe.Add(a, _consts[52]))
	S = a7
	T = de
	am = al
	goto aJ
aK:
	m.StepsLeft = c - 1
	dg = Fn4455(m, S, T, 4, 20)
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
	Fn8424(m, h)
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
	dA = Fn8618(m, p, 3505, be, be)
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
	dE = *(*int32)(unsafe.Add(a, _consts[55]))
	aq = dE
	goto V
W:
	m.StepsLeft = c - 1
	Fn3986(m, aq, 16798855, r)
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
func Fn3901(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var c, aF, t, g, u, h, v, l, j, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, p, bm, bn, aG, aH, C, at, n, bo, x, aI, au, av, aw int32
	var bp, aJ, bq, br, aK, y, bs, aL, bt, ax, z, q, bu, ay, aM, aN int32
	var D, E, r, F, bv, s, aO, k, az, d, o, aP, bw, G, bx, by int32
	var aQ, bz, bA, H, I, bB, aA, bC, bD, bE, bF, bG, J, bH, bI, bJ int32
	var bK, aB, aC, aD, aE, bL, bM, bN, bO, bP, bQ, bR, bS, aR, aS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, K, b2, b3, b4, aT, b5, b6, A int32
	var aU, aV, aW, aX, aY, aZ, L, N, O, P, Q, R, b7, S, T, U int32
	var V, W, X, Y, Z, b8, b9, aa, ca, cb, cc, B, ab, ac, ad, ae int32
	var af, ag, ah, ai, cd, ce, cf, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, cg, ch, ci, cj, ck, cl, i, cm, cn, co int32
	_ = bT
	e = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	c = l0
	aF = e
	t = e
	g = e
	u = e
	h = e
	v = e
	l = e
	j = e
g:
	be = m.G1
	if be == 2 {
		goto h
	}
	w = e
i:
	bl = m.G1
	if bl != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	C = p
	at = t
	n = u
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	av = at
	aw = v
o:
	bp = m.G1
	aJ = 0
	if base.B2i32(bp == aJ)|base.B2i32(w == aJ) != 0 {
		goto p
	}
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	aK = av
	y = aw
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	z = C
	q = aK
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	D = z
	E = q
	r = l
	F = j
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	s = g
	aO = n
	k = y
y:
	az = D
	d = E
	o = aO
	aP = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto A
	}
	H = az
	I = aP
B:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	aW = H
	aX = d
	aY = o
	aZ = I
F:
	L = aW
	N = aX
	O = s
	P = aY
	Q = aZ
	R = k
b:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	S = L
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = r
	Z = F
d:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	aa = c
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(w == 2) != 0 {
		goto J
	}
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
	B = aa
	ab = S
	ac = T
	ad = U
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(w == 3) != 0 {
		goto M
	}
N:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 36
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = a5
	aF = a6
	t = a7
	g = bd
	u = a8
	h = a9
	v = ba
	l = bb
	j = bc
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = as
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = am
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 36
	m.StepsLeft = b
	return 0
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	w = bk
	goto i
j:
	p = aF
	goto k
l:
	if p != 0 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	if c&3 != 0 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 != 12 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	C = aH
	at = aH
	n = aG
	goto m
n:
	x = at
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.B2i32(x == 17965476)
	if x == 17965476 {
		aK = x
		y = aI
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if au != 0 {
		x = au
		goto P
	}
	av = au
	aw = aI
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, C, 17965476)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aj = c
		ak = C
		al = av
		am = g
		an = n
		ao = h
		ap = aw
		aq = l
		ar = j
		as = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = c + 20
	if n&1 == 0 {
		goto Q
	}
	ax = aL
R:
	z = base.B2i32(ax == 0)
	q = ax
	goto u
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(aL)))
	ax = bt
	goto R
v:
	if z != 0 {
		S = z
		T = q
		U = g
		V = n
		W = h
		X = y
		Y = l
		Z = j
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay == 10 {
		S = z
		T = q
		U = g
		V = n
		W = h
		X = y
		Y = ay
		Z = j
		goto d
	}
	aM = q + 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = base.B2i32(aN < 0)
	E = aN
	r = ay
	F = aM
	goto w
x:
	if D != 0 {
		L = D
		N = E
		O = g
		P = n
		Q = h
		R = y
		goto b
	}
	s = r + 20
	aO = E << 2
	k = r + 12
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G&8192 == 0 {
		goto S
	}
	if uint32(int32(uint32(G)>>15)&127) <= uint32(d) {
		L = k
		N = d
		O = s
		P = o
		Q = G
		R = k
		goto b
	}
	aQ = k
T:
	bz = *(*int32)(unsafe.Add(a, _consts[58]))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ+o)))
	H = bA
	I = bz
	goto B
S:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx <= d {
		L = az
		N = d
		O = s
		P = o
		Q = G
		R = k
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = by
	goto T
C:
	aA = 0
	bC = m.G1
	if bC == 2 {
		goto U
	}
	aB = H
	aC = I
	aD = aA
	aE = aA
V:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto W
	}
	aR = aA
X:
	if base.B2i32(bL == 0)|base.B2i32(aR == 0) != 0 {
		goto Y
	}
Z:
	bV = m.G1
	if bV == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	b5 = m.G1
	if b5 == aT {
		aj = c
		ak = H
		al = d
		am = s
		an = o
		ao = I
		ap = k
		aq = r
		ar = F
		as = aT
		goto a
	}
	goto D
U:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aB = bH
	aC = bI
	aD = bJ
	aE = bK
	goto V
aa:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aS
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aE
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	goto e
W:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aR = bS
	goto X
Y:
	aS = 0
	m.StepsLeft = b - 1
	bT = Fn8630(m, aB, aC, aD, aE, 10, aS)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	goto Z
E:
	A = d - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	aU = o - 4
	aV = base.B2i32(0 < d)
	if 0 < d {
		az = A
		d = A
		o = aU
		aP = aV
		goto z
	}
	aW = A
	aX = A
	aY = aU
	aZ = aV
	goto F
G:
	m.StepsLeft = b
	return c
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = b9
	goto I
J:
	m.StepsLeft = b - 1
	Fn3986(m, aa, 16844738, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aj = aa
		ak = S
		al = T
		am = U
		an = V
		ao = W
		ap = X
		aq = Y
		ar = Z
		as = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4013(m, B, 16844770)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aj = B
		ak = ab
		al = ac
		am = ad
		an = ae
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, c, a4 int32
	var d, a5, a6, y, z, cs, ct, cu, cv, cw, cx, cy, h, cz, cA, a7 int32
	var a8, A, K, cB, a9, ar, cC, ba, bb, s, e, L, cD, cE, bc, bd int32
	var as, f, g, cF, N, at, au, cG, be, cH, cI, bf, cJ, bg, cK, av int32
	var B, aw, cL, bh, bi, C, cM, O, cN, cO, cP, cQ, cR, P, cS, cT int32
	var cU, cV, Q, bj, bk, bl, cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4 int32
	var ay, R, S, az, c5, bm, c6, c7, T, c8, c9, bn, bo, da, db, bp int32
	var dc, bq, br, dd, bs, bt, de, df, dg, dh, di, dj, U, dk, dl, dm int32
	var bu, bv, dn, V, do, dp, W, dq, dr, ds, dt, du, D, dv, dw, dx int32
	var dy, dz, aA, X, bw, aB, bx, dA, dB, dC, dD, dE, dF, dG, aC, dH int32
	var by, aD, aE, aF, dI, bz, dJ, dK, t, dL, bA, dM, dN, bB, aG, dO int32
	var bC, dP, dQ, bD, bE, bF, dR, dS, dT, dU, dV, dW, E, dX, dY, dZ int32
	var bG, d0, aH, d1, Y, aI, d2, Z, d3, d4, d5, d6, d7, aa, d8, d9 int32
	var ea, eb, ab, bH, bI, bJ, ec, ed, ee, ef, eg, eh, ei, aJ, ej, ek int32
	var aK, ac, ad, aL, el, bK, em, en, ae, eo, ep, bL, bM, eq, er, bN int32
	var es, bO, bP, et, bQ, bR, eu, ev, ew, ex, ey, ez, af, eA, eB, eC int32
	var bS, eD, j, eE, u, eF, ag, eG, ah, eH, eI, eJ, eK, eL, F, eM int32
	var eN, eO, eP, eQ, aM, ai, bT, aN, bU, eR, eS, eT, eU, eV, eW, eX int32
	var aO, eY, bV, aP, aQ, aR, eZ, bW, e0, e1, v, e2, bX, e3, e4, bY int32
	var aS, e5, bZ, e6, e7, b0, b1, b2, e8, e9, fa, fb, fc, fd, G, fe int32
	var ff, fg, b3, fh, aT, fi, aU, fj, fk, aj, fl, ak, fm, fn, fo, fp int32
	var fq, H, fr, fs, ft, fu, fv, aV, al, b4, aW, b5, fw, fx, fy, fz int32
	var fA, fB, fC, aX, fD, b6, aY, aZ, a0, fE, b7, fF, fG, w, fH, b8 int32
	var fI, fJ, b9, a1, fK, ca, fL, fM, cb, cc, cd, fN, fO, fP, fQ, fR int32
	var fS, I, fT, fU, fV, ce, fW, cf, am, a2, a3, fX, J, an, ao, ap int32
	var aq, fY, fZ, f0, k, l, n, o, p, q, f1, f2, f3, f4, f5, f6 int32
	var r, f7, f8, f9 int32
	x = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	c = l0
	a4 = l1
	d = l2
	a5 = x
	a6 = x
	y = x
	z = x
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	h = x
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	s = a4
	e = a5
	L = a6
u:
	cD = m.G1
	if cD == 0 {
		goto v
	}
	as = s
	f = y
	g = z
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	au = as
y:
	cG = m.G1
	be = 0
	if base.B2i32(cG == be)|base.B2i32(h == be) != 0 {
		goto z
	}
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	bf = au
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	B = c
	aw = bf
E:
	cL = m.G1
	if cL|aw == 0 {
		goto F
	}
	C = aw
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	V = B
I:
	do = m.G1
	if do == 0 {
		goto J
	}
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aH = V
M:
	d1 = m.G1
	if d1 == 0 {
		am = aH
		a2 = C
		a3 = d
		goto d
	}
	Y = aH
	aI = C
N:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	j = aI
P:
	eE = m.G1
	if eE != 0 {
		goto Q
	}
	u = base.B2i32(d == 0)
R:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	ag = Y
T:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	aT = ag
V:
	fi = m.G1
	if fi == 0 {
		am = aT
		a2 = j
		a3 = u
		goto d
	}
	aU = aT
W:
	fj = m.G1
	if fj == 0 {
		goto X
	}
	aj = aU
Y:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	cf = aj
aa:
	am = cf
	a2 = j
	a3 = u
d:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
	J = am
	an = a2
	ao = a3
	ap = f
	aq = g
c:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cl
	a4 = cr
	d = cm
	a5 = cn
	a6 = co
	y = cp
	z = cq
	goto q
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = q
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	h = cy
	goto s
t:
	cA = m.G0
	a7 = cA - 48
	m.G0 = a7
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	A = c + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cB&8220 != 0 {
		goto ag
	}
	ba = K
ah:
	bb = ba
ai:
	s = base.B2i32(c == 0)
	e = a7
	L = bb
	goto u
e:
	switch c {
	case 0:
		A = 18723716
		goto b
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	if c&1 != 0 {
		goto al
	}
	a8 = 18725212
am:
	A = a8
	goto b
ak:
	A = 18723712
	goto b
aj:
	A = 18723708
	goto b
al:
	a8 = 18723644
	goto am
af:
	bb = 0
	goto ai
ag:
	a9 = K
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cC&8220 != 0 {
		a9 = ar
		goto an
	}
	ba = ar
	goto ah
v:
	if s != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	if c&3 != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = bc & -2
	as = bd
	f = bc
	g = bd
	goto w
x:
	N = as
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17965476 {
		bf = N
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if at != 0 {
		N = at
		goto ao
	}
	au = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn4012(m, g, 17965476)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = c
		l = au
		n = d
		o = f
		p = g
		q = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bg = c + 20
	if f&1 == 0 {
		goto ap
	}
	av = bg
aq:
	B = av
	aw = base.B2i32(av == 0)
	goto E
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(bg)))
	av = cK
	goto aq
F:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = base.B2i32(bh != 10)
	if bh != 10 {
		Y = B
		aI = bi
		goto N
	}
	C = bi
	goto G
H:
	O = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	Q = L
	bj = O
	bk = O
	bl = O
as:
	cW = m.G1
	if cW == 2 {
		goto at
	}
	ax = O
au:
	c3 = m.G1
	if c3 == 0 {
		goto av
	}
	R = bj
	S = bk
	az = bl
aw:
	c5 = m.G1
	bm = 0
	if base.B2i32(c5 == bm)|base.B2i32(ax == bm) != 0 {
		goto ax
	}
	T = Q
ay:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto az
	}
	bn = base.B2i32(T == 2)
aA:
	if bn != 0 {
		goto aB
	}
	bo = 1
aC:
	if bo != 0 {
		goto aD
	}
	br = R
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 1
	dn = m.G1
	if dn == bv {
		k = B
		l = C
		n = d
		o = f
		p = g
		q = bv
		goto a
	}
	V = bu
	goto I
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cS
	bj = cV
	bk = cT
	bl = cU
	goto as
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bt
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bu = 0
	goto f
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ax = c2
	goto au
av:
	c4 = m.G0
	ay = c4 - 16
	m.G0 = ay
	R = 2
	S = ay + 15
	az = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	c6 = Fn8423(m, Q, S, 4637)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bs = Q
		bt = 0
		goto g
	}
	T = c6
	goto ay
az:
	bn = S
	goto aA
aB:
	bo = c8
	goto aC
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ax == 1) != 0 {
		goto aG
	}
	bq = R
aH:
	br = bq
	goto aE
aG:
	m.StepsLeft = b - 1
	db = Fn7553(m, T)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dc = m.G1
	if dc == bp {
		bs = T
		bt = bp
		goto g
	}
	bq = db
	goto aH
aF:
	m.G0 = az + 16
	bu = br
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto K
L:
	W = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	aA = 16940097
	X = e
	bw = W
	aB = W
	bx = W
aJ:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	aC = W
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	aE = bw
	aF = bx
aN:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(aC == bz) != 0 {
		goto aO
	}
	t = aE
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
	aG = aB
aR:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
aT:
	dQ = m.G1
	if dQ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		k = V
		l = C
		n = d
		o = f
		p = g
		q = 2
		goto a
	}
	aH = bG
	goto M
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	dw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = dv
	X = dz
	bw = dw
	aB = dx
	bx = dy
	goto aJ
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bF
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aF
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bG = 0
	goto h
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto aL
aM:
	by = m.G0
	aD = by - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = X
	aE = by
	aF = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	dJ = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bD = aE
		bE = aB
		bF = 0
		goto i
	}
	t = dJ
	goto aP
aQ:
	bA = t + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dM&32 != 0 {
		goto aV
	}
	bB = bA
aW:
	aG = bB
	goto aR
aV:
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dN
	goto aW
aS:
	m.StepsLeft = b - 1
	Fn7438(m, t, aG, aA, X)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dP = m.G1
	if dP == bC {
		bD = t
		bE = aG
		bF = bC
		goto i
	}
	goto aT
aU:
	m.G0 = aF + 16
	bG = t
	goto h
O:
	Z = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	ab = L
	bH = Z
	bI = Z
	bJ = Z
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	aJ = Z
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	ac = bH
	ad = bI
	aL = bJ
a2:
	el = m.G1
	bK = 0
	if base.B2i32(el == bK)|base.B2i32(aJ == bK) != 0 {
		goto a3
	}
	ae = ab
a4:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto a5
	}
	bL = base.B2i32(ae == 2)
a6:
	if bL != 0 {
		goto a7
	}
	bM = 1
a8:
	if bM != 0 {
		goto a9
	}
	bP = ac
ba:
	et = m.G1
	if et == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		k = Y
		l = aI
		n = d
		o = f
		p = g
		q = 3
		goto a
	}
	j = bS
	goto P
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = d8
	bH = eb
	bI = d9
	bJ = ea
	goto aY
k:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bS = 0
	goto j
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aJ = ei
	goto a0
a1:
	ek = m.G0
	aK = ek - 16
	m.G0 = aK
	ac = 2
	ad = aK + 15
	aL = aK
	goto a2
a3:
	m.StepsLeft = b - 1
	em = Fn8423(m, ab, ad, 4637)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bQ = ab
		bR = 0
		goto k
	}
	ae = em
	goto a4
a5:
	bL = ad
	goto a6
a7:
	bM = eo
	goto a8
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aJ == 1) != 0 {
		goto bc
	}
	bO = ac
bd:
	bP = bO
	goto ba
bc:
	m.StepsLeft = b - 1
	er = Fn7553(m, ae)
	a = m.M
	b = m.StepsLeft
	bN = 1
	es = m.G1
	if es == bN {
		bQ = ae
		bR = bN
		goto k
	}
	bO = er
	goto bd
bb:
	m.G0 = aL + 16
	bS = bP
	goto j
Q:
	u = d
	goto R
S:
	if u != 0 {
		aU = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	ag = e + 32
	goto T
U:
	ah = 0
	eH = m.G1
	if eH == 2 {
		goto be
	}
	aM = 16940394
	ai = ag
	bT = ah
	aN = ah
	bU = ah
bf:
	eR = m.G1
	if eR == 2 {
		goto bg
	}
	aO = ah
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	aQ = bT
	aR = bU
bj:
	eZ = m.G1
	bW = 0
	if base.B2i32(eZ == bW)|base.B2i32(aO == bW) != 0 {
		goto bk
	}
	v = aQ
bl:
	e2 = m.G1
	if e2 == 0 {
		goto bm
	}
	aS = aN
bn:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aO == 1) != 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		k = ag
		l = j
		n = u
		o = f
		p = g
		q = 4
		goto a
	}
	aT = b3
	goto V
be:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 20
	eL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(F)))
	eN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aM = eM
	ai = eQ
	bT = eN
	aN = eO
	bU = eP
	goto bf
m:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = b2
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aR
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	b3 = 0
	goto l
bg:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aO = eX
	goto bh
bi:
	bV = m.G0
	aP = bV - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ai
	aQ = bV
	aR = aP
	goto bj
bk:
	m.StepsLeft = b - 1
	e0 = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		b0 = aQ
		b1 = aN
		b2 = 0
		goto m
	}
	v = e0
	goto bl
bm:
	bX = v + 16
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if e3&32 != 0 {
		goto br
	}
	bY = bX
bs:
	aS = bY
	goto bn
br:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = e4
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn7438(m, v, aS, aM, ai)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	e6 = m.G1
	if e6 == bZ {
		b0 = v
		b1 = aS
		b2 = bZ
		goto m
	}
	goto bp
bq:
	m.G0 = aR + 16
	b3 = v
	goto l
X:
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	aj = e + 16
	goto Y
Z:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bt
	}
	aV = 16940607
	al = aj
	b4 = ak
	aW = ak
	b5 = ak
bu:
	fw = m.G1
	if fw == 2 {
		goto bv
	}
	aX = ak
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
	aZ = b4
	a0 = b5
by:
	fE = m.G1
	b7 = 0
	if base.B2i32(fE == b7)|base.B2i32(aX == b7) != 0 {
		goto bz
	}
	w = aZ
bA:
	fH = m.G1
	if fH == 0 {
		goto bB
	}
	a1 = aW
bC:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aX == 1) != 0 {
		goto bD
	}
bE:
	fM = m.G1
	if fM == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fW = m.G1
	if fW == 1 {
		k = aj
		l = j
		n = u
		o = f
		p = g
		q = 5
		goto a
	}
	cf = ce
	goto aa
bt:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aV = fr
	al = fv
	b4 = fs
	aW = ft
	b5 = fu
	goto bu
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cd
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 20
	ce = 0
	goto n
bv:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aX = fC
	goto bw
bx:
	b6 = m.G0
	aY = b6 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = al
	aZ = b6
	a0 = aY
	goto by
bz:
	m.StepsLeft = b - 1
	fF = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cb = aZ
		cc = aW
		cd = 0
		goto o
	}
	w = fF
	goto bA
bB:
	b8 = w + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fI&32 != 0 {
		goto bG
	}
	b9 = b8
bH:
	a1 = b9
	goto bC
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = fJ
	goto bH
bD:
	m.StepsLeft = b - 1
	Fn7438(m, w, a1, aV, al)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fL = m.G1
	if fL == ca {
		cb = w
		cc = a1
		cd = ca
		goto o
	}
	goto bE
bF:
	m.G0 = a0 + 16
	ce = w
	goto n
ab:
	m.G0 = e + 48
	m.StepsLeft = b
	return am
ac:
	m.StepsLeft = b - 1
	Fn4013(m, J, 16844770)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = J
		l = an
		n = ao
		o = ap
		p = aq
		q = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, c, a4 int32
	var d, a5, a6, y, z, cs, ct, cu, cv, cw, cx, cy, h, cz, cA, a7 int32
	var a8, A, K, cB, a9, ar, cC, ba, bb, s, e, L, cD, cE, bc, bd int32
	var as, f, g, cF, N, at, au, cG, be, cH, cI, bf, cJ, bg, cK, av int32
	var B, aw, cL, bh, bi, C, cM, O, cN, cO, cP, cQ, cR, P, cS, cT int32
	var cU, cV, Q, bj, bk, bl, cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4 int32
	var ay, R, S, az, c5, bm, c6, c7, T, c8, c9, bn, bo, da, db, bp int32
	var dc, bq, br, dd, bs, bt, de, df, dg, dh, di, dj, U, dk, dl, dm int32
	var bu, bv, dn, V, do, dp, W, dq, dr, ds, dt, du, D, dv, dw, dx int32
	var dy, dz, aA, X, bw, aB, bx, dA, dB, dC, dD, dE, dF, dG, aC, dH int32
	var by, aD, aE, aF, dI, bz, dJ, dK, t, dL, bA, dM, dN, bB, aG, dO int32
	var bC, dP, dQ, bD, bE, bF, dR, dS, dT, dU, dV, dW, E, dX, dY, dZ int32
	var bG, d0, aH, d1, Y, aI, d2, Z, d3, d4, d5, d6, d7, aa, d8, d9 int32
	var ea, eb, ab, bH, bI, bJ, ec, ed, ee, ef, eg, eh, ei, aJ, ej, ek int32
	var aK, ac, ad, aL, el, bK, em, en, ae, eo, ep, bL, bM, eq, er, bN int32
	var es, bO, bP, et, bQ, bR, eu, ev, ew, ex, ey, ez, af, eA, eB, eC int32
	var bS, eD, j, eE, u, eF, ag, eG, ah, eH, eI, eJ, eK, eL, F, eM int32
	var eN, eO, eP, eQ, aM, ai, bT, aN, bU, eR, eS, eT, eU, eV, eW, eX int32
	var aO, eY, bV, aP, aQ, aR, eZ, bW, e0, e1, v, e2, bX, e3, e4, bY int32
	var aS, e5, bZ, e6, e7, b0, b1, b2, e8, e9, fa, fb, fc, fd, G, fe int32
	var ff, fg, b3, fh, aT, fi, aU, fj, fk, aj, fl, ak, fm, fn, fo, fp int32
	var fq, H, fr, fs, ft, fu, fv, aV, al, b4, aW, b5, fw, fx, fy, fz int32
	var fA, fB, fC, aX, fD, b6, aY, aZ, a0, fE, b7, fF, fG, w, fH, b8 int32
	var fI, fJ, b9, a1, fK, ca, fL, fM, cb, cc, cd, fN, fO, fP, fQ, fR int32
	var fS, I, fT, fU, fV, ce, fW, cf, am, a2, a3, fX, J, an, ao, ap int32
	var aq, fY, fZ, f0, k, l, n, o, p, q, f1, f2, f3, f4, f5, f6 int32
	var r, f7, f8, f9 int32
	x = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	c = l0
	a4 = l1
	d = l2
	a5 = x
	a6 = x
	y = x
	z = x
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	h = x
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	s = a4
	e = a5
	L = a6
u:
	cD = m.G1
	if cD == 0 {
		goto v
	}
	as = s
	f = y
	g = z
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	au = as
y:
	cG = m.G1
	be = 0
	if base.B2i32(cG == be)|base.B2i32(h == be) != 0 {
		goto z
	}
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	bf = au
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	B = c
	aw = bf
E:
	cL = m.G1
	if cL|aw == 0 {
		goto F
	}
	C = aw
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	V = B
I:
	do = m.G1
	if do == 0 {
		goto J
	}
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aH = V
M:
	d1 = m.G1
	if d1 == 0 {
		am = aH
		a2 = C
		a3 = d
		goto d
	}
	Y = aH
	aI = C
N:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	j = aI
P:
	eE = m.G1
	if eE != 0 {
		goto Q
	}
	u = base.B2i32(d == 0)
R:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	ag = Y
T:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	aT = ag
V:
	fi = m.G1
	if fi == 0 {
		am = aT
		a2 = j
		a3 = u
		goto d
	}
	aU = aT
W:
	fj = m.G1
	if fj == 0 {
		goto X
	}
	aj = aU
Y:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	cf = aj
aa:
	am = cf
	a2 = j
	a3 = u
d:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
	J = am
	an = a2
	ao = a3
	ap = f
	aq = g
c:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cl
	a4 = cr
	d = cm
	a5 = cn
	a6 = co
	y = cp
	z = cq
	goto q
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = q
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	h = cy
	goto s
t:
	cA = m.G0
	a7 = cA - 48
	m.G0 = a7
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	A = c + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cB&8220 != 0 {
		goto ag
	}
	ba = K
ah:
	bb = ba
ai:
	s = base.B2i32(c == 0)
	e = a7
	L = bb
	goto u
e:
	switch c {
	case 0:
		A = 18723716
		goto b
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	if c&1 != 0 {
		goto al
	}
	a8 = 18725212
am:
	A = a8
	goto b
ak:
	A = 18723712
	goto b
aj:
	A = 18723708
	goto b
al:
	a8 = 18723644
	goto am
af:
	bb = 0
	goto ai
ag:
	a9 = K
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cC&8220 != 0 {
		a9 = ar
		goto an
	}
	ba = ar
	goto ah
v:
	if s != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	if c&3 != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = bc & -2
	as = bd
	f = bc
	g = bd
	goto w
x:
	N = as
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17965540 {
		bf = N
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if at != 0 {
		N = at
		goto ao
	}
	au = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn4012(m, g, 17965540)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = c
		l = au
		n = d
		o = f
		p = g
		q = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bg = c + 20
	if f&1 == 0 {
		goto ap
	}
	av = bg
aq:
	B = av
	aw = base.B2i32(av == 0)
	goto E
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(bg)))
	av = cK
	goto aq
F:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = base.B2i32(bh != 10)
	if bh != 10 {
		Y = B
		aI = bi
		goto N
	}
	C = bi
	goto G
H:
	O = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	Q = L
	bj = O
	bk = O
	bl = O
as:
	cW = m.G1
	if cW == 2 {
		goto at
	}
	ax = O
au:
	c3 = m.G1
	if c3 == 0 {
		goto av
	}
	R = bj
	S = bk
	az = bl
aw:
	c5 = m.G1
	bm = 0
	if base.B2i32(c5 == bm)|base.B2i32(ax == bm) != 0 {
		goto ax
	}
	T = Q
ay:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto az
	}
	bn = base.B2i32(T == 2)
aA:
	if bn != 0 {
		goto aB
	}
	bo = 1
aC:
	if bo != 0 {
		goto aD
	}
	br = R
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 1
	dn = m.G1
	if dn == bv {
		k = B
		l = C
		n = d
		o = f
		p = g
		q = bv
		goto a
	}
	V = bu
	goto I
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cS
	bj = cV
	bk = cT
	bl = cU
	goto as
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bt
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bu = 0
	goto f
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ax = c2
	goto au
av:
	c4 = m.G0
	ay = c4 - 16
	m.G0 = ay
	R = 2
	S = ay + 15
	az = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	c6 = Fn8423(m, Q, S, 4637)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bs = Q
		bt = 0
		goto g
	}
	T = c6
	goto ay
az:
	bn = S
	goto aA
aB:
	bo = c8
	goto aC
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ax == 1) != 0 {
		goto aG
	}
	bq = R
aH:
	br = bq
	goto aE
aG:
	m.StepsLeft = b - 1
	db = Fn7553(m, T)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dc = m.G1
	if dc == bp {
		bs = T
		bt = bp
		goto g
	}
	bq = db
	goto aH
aF:
	m.G0 = az + 16
	bu = br
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto K
L:
	W = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	aA = 16940097
	X = e
	bw = W
	aB = W
	bx = W
aJ:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	aC = W
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	aE = bw
	aF = bx
aN:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(aC == bz) != 0 {
		goto aO
	}
	t = aE
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
	aG = aB
aR:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
aT:
	dQ = m.G1
	if dQ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		k = V
		l = C
		n = d
		o = f
		p = g
		q = 2
		goto a
	}
	aH = bG
	goto M
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	dw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = dv
	X = dz
	bw = dw
	aB = dx
	bx = dy
	goto aJ
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bF
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aF
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bG = 0
	goto h
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto aL
aM:
	by = m.G0
	aD = by - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = X
	aE = by
	aF = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	dJ = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bD = aE
		bE = aB
		bF = 0
		goto i
	}
	t = dJ
	goto aP
aQ:
	bA = t + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dM&32 != 0 {
		goto aV
	}
	bB = bA
aW:
	aG = bB
	goto aR
aV:
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dN
	goto aW
aS:
	m.StepsLeft = b - 1
	Fn7438(m, t, aG, aA, X)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dP = m.G1
	if dP == bC {
		bD = t
		bE = aG
		bF = bC
		goto i
	}
	goto aT
aU:
	m.G0 = aF + 16
	bG = t
	goto h
O:
	Z = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	ab = L
	bH = Z
	bI = Z
	bJ = Z
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	aJ = Z
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	ac = bH
	ad = bI
	aL = bJ
a2:
	el = m.G1
	bK = 0
	if base.B2i32(el == bK)|base.B2i32(aJ == bK) != 0 {
		goto a3
	}
	ae = ab
a4:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto a5
	}
	bL = base.B2i32(ae == 2)
a6:
	if bL != 0 {
		goto a7
	}
	bM = 1
a8:
	if bM != 0 {
		goto a9
	}
	bP = ac
ba:
	et = m.G1
	if et == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		k = Y
		l = aI
		n = d
		o = f
		p = g
		q = 3
		goto a
	}
	j = bS
	goto P
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = d8
	bH = eb
	bI = d9
	bJ = ea
	goto aY
k:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bS = 0
	goto j
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aJ = ei
	goto a0
a1:
	ek = m.G0
	aK = ek - 16
	m.G0 = aK
	ac = 2
	ad = aK + 15
	aL = aK
	goto a2
a3:
	m.StepsLeft = b - 1
	em = Fn8423(m, ab, ad, 4637)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bQ = ab
		bR = 0
		goto k
	}
	ae = em
	goto a4
a5:
	bL = ad
	goto a6
a7:
	bM = eo
	goto a8
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aJ == 1) != 0 {
		goto bc
	}
	bO = ac
bd:
	bP = bO
	goto ba
bc:
	m.StepsLeft = b - 1
	er = Fn7553(m, ae)
	a = m.M
	b = m.StepsLeft
	bN = 1
	es = m.G1
	if es == bN {
		bQ = ae
		bR = bN
		goto k
	}
	bO = er
	goto bd
bb:
	m.G0 = aL + 16
	bS = bP
	goto j
Q:
	u = d
	goto R
S:
	if u != 0 {
		aU = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	ag = e + 32
	goto T
U:
	ah = 0
	eH = m.G1
	if eH == 2 {
		goto be
	}
	aM = 16940394
	ai = ag
	bT = ah
	aN = ah
	bU = ah
bf:
	eR = m.G1
	if eR == 2 {
		goto bg
	}
	aO = ah
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	aQ = bT
	aR = bU
bj:
	eZ = m.G1
	bW = 0
	if base.B2i32(eZ == bW)|base.B2i32(aO == bW) != 0 {
		goto bk
	}
	v = aQ
bl:
	e2 = m.G1
	if e2 == 0 {
		goto bm
	}
	aS = aN
bn:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aO == 1) != 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		k = ag
		l = j
		n = u
		o = f
		p = g
		q = 4
		goto a
	}
	aT = b3
	goto V
be:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 20
	eL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(F)))
	eN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aM = eM
	ai = eQ
	bT = eN
	aN = eO
	bU = eP
	goto bf
m:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = b2
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aR
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	b3 = 0
	goto l
bg:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aO = eX
	goto bh
bi:
	bV = m.G0
	aP = bV - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ai
	aQ = bV
	aR = aP
	goto bj
bk:
	m.StepsLeft = b - 1
	e0 = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		b0 = aQ
		b1 = aN
		b2 = 0
		goto m
	}
	v = e0
	goto bl
bm:
	bX = v + 16
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if e3&32 != 0 {
		goto br
	}
	bY = bX
bs:
	aS = bY
	goto bn
br:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = e4
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn7438(m, v, aS, aM, ai)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	e6 = m.G1
	if e6 == bZ {
		b0 = v
		b1 = aS
		b2 = bZ
		goto m
	}
	goto bp
bq:
	m.G0 = aR + 16
	b3 = v
	goto l
X:
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	aj = e + 16
	goto Y
Z:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bt
	}
	aV = 16940607
	al = aj
	b4 = ak
	aW = ak
	b5 = ak
bu:
	fw = m.G1
	if fw == 2 {
		goto bv
	}
	aX = ak
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
	aZ = b4
	a0 = b5
by:
	fE = m.G1
	b7 = 0
	if base.B2i32(fE == b7)|base.B2i32(aX == b7) != 0 {
		goto bz
	}
	w = aZ
bA:
	fH = m.G1
	if fH == 0 {
		goto bB
	}
	a1 = aW
bC:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aX == 1) != 0 {
		goto bD
	}
bE:
	fM = m.G1
	if fM == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fW = m.G1
	if fW == 1 {
		k = aj
		l = j
		n = u
		o = f
		p = g
		q = 5
		goto a
	}
	cf = ce
	goto aa
bt:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aV = fr
	al = fv
	b4 = fs
	aW = ft
	b5 = fu
	goto bu
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cd
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 20
	ce = 0
	goto n
bv:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aX = fC
	goto bw
bx:
	b6 = m.G0
	aY = b6 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = al
	aZ = b6
	a0 = aY
	goto by
bz:
	m.StepsLeft = b - 1
	fF = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cb = aZ
		cc = aW
		cd = 0
		goto o
	}
	w = fF
	goto bA
bB:
	b8 = w + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fI&32 != 0 {
		goto bG
	}
	b9 = b8
bH:
	a1 = b9
	goto bC
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = fJ
	goto bH
bD:
	m.StepsLeft = b - 1
	Fn7438(m, w, a1, aV, al)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fL = m.G1
	if fL == ca {
		cb = w
		cc = a1
		cd = ca
		goto o
	}
	goto bE
bF:
	m.G0 = a0 + 16
	ce = w
	goto n
ab:
	m.G0 = e + 48
	m.StepsLeft = b
	return am
ac:
	m.StepsLeft = b - 1
	Fn4013(m, J, 16797160)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = J
		l = an
		n = ao
		o = ap
		p = aq
		q = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, d, c, v int32
	var ao, ap, w, bb, bc, bd, be, bf, bg, bh, g, bi, bj, aq, k, x int32
	var bk, bl, ar, as, W, F, f, bm, G, X, Y, bn, at, bo, bp, Z int32
	var bq, au, br, av, aw, y, H, bs, bt, bu, ax, bv, ay, e, bw, az int32
	var aa, l, bx, I, by, ab, aA, J, aB, aC, ac, z, bz, ad, bA, bB int32
	var bC, bD, bE, ae, bF, bG, bH, A, aD, aE, bI, bJ, bK, bL, bM, bN int32
	var bO, aF, bP, aG, bQ, K, L, bR, aH, af, bS, bT, h, bU, ag, aI int32
	var bV, aJ, aK, bW, bX, bY, bZ, b0, b1, ah, b2, b3, b4, aL, b5, ai int32
	var b6, aM, B, b7, N, b8, b9, aj, ca, cb, cc, cd, ce, ak, cf, cg int32
	var ch, C, aN, aO, ci, cj, ck, cl, cm, cn, co, aP, cp, aQ, cq, O int32
	var P, cr, aR, al, cs, ct, i, cu, am, aS, cv, aT, aU, cw, cx, cy int32
	var cz, cA, cB, an, cC, cD, cE, aV, cF, aW, aX, Q, cG, cH, aY, cI int32
	var cJ, aZ, D, R, cK, E, S, T, U, V, cL, cM, cN, n, o, p int32
	var q, r, s, cO, cP, cQ, cR, cS, cT, t, cU, cV, cW int32
	u = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	d = l0
	c = l1
	v = u
	ao = u
	ap = u
	w = u
g:
	bb = m.G1
	if bb == 2 {
		goto h
	}
	g = u
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	k = ao
	x = ap
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	W = v
	F = k
	f = w
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	Y = W
o:
	bn = m.G1
	at = 0
	if base.B2i32(bn == at)|base.B2i32(g == at) != 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	Z = Y
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	y = d
	H = F
u:
	bs = m.G1
	if bs|H == 0 {
		e = y >> 1
		goto v
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ay = Z
x:
	e = ay
v:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	aa = y
	l = H
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	I = aa
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	ac = I
	z = c
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ai = ac
F:
	b6 = m.G1
	if b6 == 0 {
		D = ai
		R = z
		goto b
	}
	aM = ai
	B = z
G:
	b7 = m.G1
	if b7 != 0 {
		goto H
	}
	N = base.B2i32(e+1073741824 < 0)
I:
	b8 = m.G1
	if N|b8 != 0 {
		goto J
	}
	aX = 1
	Q = e<<(uint(aX)%32) | aX
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
M:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	aZ = Q
O:
	D = aZ
	R = B
b:
	cK = m.G1
	if cK == 0 {
		goto P
	}
	E = D
	S = R
	T = e
	U = l
	V = f
c:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = a5
	c = ba
	v = a6
	ao = a7
	ap = a8
	w = a9
	goto g
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = s
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	m.StepsLeft = b
	return 0
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto i
j:
	bj = m.G0
	aq = bj - 16
	m.G0 = aq
	k = base.B2i32(d == 0)
	x = aq
	goto k
l:
	if k != 0 {
		E = d
		S = c
		T = v
		U = k
		V = w
		goto c
	}
	if d&3 != 0 {
		E = d
		S = c
		T = v
		U = k
		V = w
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl&31 != 12 {
		E = d
		S = c
		T = v
		U = k
		V = w
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = ar & -2
	W = as
	F = as
	f = ar
	goto m
n:
	G = W
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17965032 {
		Z = G
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if X != 0 {
		G = X
		goto T
	}
	Y = X
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, F, 17965032)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = d
		o = c
		p = Y
		q = F
		r = f
		s = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	au = d + 20
	if f&1 != 0 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	av = br
V:
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	y = aw
	H = base.B2i32(aw&1 == 0)
	goto u
U:
	av = au
	goto V
w:
	m.StepsLeft = b - 1
	bu = Fn5894(m, y)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		n = y
		o = c
		p = Z
		q = H
		r = f
		s = ax
		goto a
	}
	ay = bu
	goto x
y:
	az = 2
	aa = az
	l = base.B2i32(c == az)
	goto z
A:
	if l != 0 {
		D = aa
		R = c
		goto b
	}
	I = base.B2i32(c&1 == 0)
	goto B
C:
	if I != 0 {
		aM = I
		B = c
		goto G
	}
	ab = c>>1 - e
	aA = 0
	if aA < ab {
		goto W
	}
	J = aA
X:
	aB = base.B2i32(1073741823 < ab)
	if aB == 0 {
		goto Y
	}
	ac = aB
	z = J
	goto D
W:
	J = ab
	goto X
Y:
	aC = 1
	D = J<<(uint(aC)%32) | aC
	R = J
	goto b
E:
	ad = 0
	bA = m.G1
	if bA == 2 {
		goto Z
	}
	A = z
	aD = ad
	aE = ad
aa:
	bI = m.G1
	if bI == 2 {
		goto ab
	}
	aF = ad
ac:
	bP = m.G1
	if bP == 0 {
		goto ad
	}
	K = aD
	L = aE
ae:
	bR = m.G1
	aH = 0
	if base.B2i32(bR == aH)|base.B2i32(aF == aH) != 0 {
		goto af
	}
	h = K
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b5 = m.G1
	if b5 == 1 {
		n = ac
		o = z
		p = e
		q = l
		r = f
		s = 2
		goto a
	}
	ai = aL
	goto F
Z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	A = bF
	aD = bG
	aE = bH
	goto aa
ai:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = L
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	aL = 0
	goto d
ab:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aF = bO
	goto ac
ad:
	aG = A >> 31
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	K = bQ
	L = aG ^ A - aG
	goto ae
af:
	af = 1
	m.StepsLeft = b - 1
	bS = Fn3245(m, K, af, af)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == af {
		goto ai
	}
	h = bS
	goto ag
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag&16384 != 0 {
		goto aj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = L
	aJ = ag
	aK = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aK
	if A < 0 {
		goto al
	}
am:
	aL = h
	goto d
aj:
	aI = ag&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = aI
	aK = L
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ & -8193
	goto am
H:
	N = aM
	goto I
J:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto an
	}
	aW = N
ao:
	Q = aW
	goto K
an:
	aj = 0
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	C = e
	aN = aj
	aO = aj
aq:
	ci = m.G1
	if ci == 2 {
		goto ar
	}
	aP = aj
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	O = aN
	P = aO
au:
	cr = m.G1
	aR = 0
	if base.B2i32(cr == aR)|base.B2i32(aP == aR) != 0 {
		goto av
	}
	i = O
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		n = N
		o = B
		p = e
		q = l
		r = f
		s = 3
		goto a
	}
	aW = aV
	goto ao
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	C = cf
	aN = cg
	aO = ch
	goto aq
ay:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = P
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	aV = 0
	goto e
ar:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aP = co
	goto as
at:
	aQ = C >> 31
	cq = *(*int32)(unsafe.Add(a, _consts[12]))
	O = cq
	P = aQ ^ C - aQ
	goto au
av:
	al = 1
	m.StepsLeft = b - 1
	cs = Fn3245(m, O, al, al)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == al {
		goto ay
	}
	i = cs
	goto aw
ax:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am&16384 != 0 {
		goto az
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = P
	aT = am
	aU = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aU
	if C < 0 {
		goto aB
	}
aC:
	aV = i
	goto e
az:
	aS = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	aT = aS
	aU = P
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(i))) = aT & -8193
	goto aC
L:
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	goto M
N:
	aY = 1
	m.StepsLeft = b - 1
	cI = Fn8618(m, B, 45, aY, x)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aY {
		n = Q
		o = B
		p = e
		q = l
		r = f
		s = 4
		goto a
	}
	aZ = cI
	goto O
P:
	m.G0 = x + 16
	m.StepsLeft = b
	return D
Q:
	m.StepsLeft = b - 1
	Fn4013(m, E, 16778307)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		n = E
		o = S
		p = T
		q = U
		r = V
		s = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3989(m *base.Module, l0 int32, l1 int32) {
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
	Fn4006(m, 16890507, ag)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[59])))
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
	u = d*10 + 17965616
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
	Fn4013(m, s, v)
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
	bx = *(*int32)(unsafe.Add(a, _consts[60]))
	l = bx
	goto N
O:
	w = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	N = 16963756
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
	bS = Fn7551(m, 120)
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
	Fn7438(m, f, T, N, x)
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
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cs
	z = p + 8
	A = p
	goto aq
ar:
	m.StepsLeft = b - 1
	cu = Fn7599(m, z)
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
	cy = Fn6080(m, Y, B, V)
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
	Fn4127(m, ab, 6, 10)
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
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, b2, b3, b4, b5, b6, aq, b7, b8, b9, a7, e, a8, ca, cb, cc int32
	var cd, ce, cf, cg, h, ch, ci, ar, c, N, cj, ck, cl, w, cm, a9 int32
	var cn, ba, co, cp, as, cq, x, cr, at, cs, ct, cu, cv, cw, y, cx int32
	var cy, cz, cA, cB, O, au, av, aw, ax, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, bb, bc, cK, cL, bd, cM, cN, cO, cP, cQ, cR, cS, z, cT, cU int32
	var cV, be, bf, cW, P, cX, cY, ay, cZ, c0, c1, c2, c3, bg, c4, c5 int32
	var Q, bh, c6, c7, c8, c9, da, db, dc, bi, dd, bj, n, bk, de, df int32
	var dg, bl, dh, di, az, dj, bm, dk, dl, dm, dn, do, dp, dq, bn, dr int32
	var ds, dt, bo, du, bp, dv, dw, bq, R, q, dx, S, dy, dz, dA, dB int32
	var dC, T, dD, dE, dF, dG, d, br, bs, A, dH, dI, dJ, dK, dL, dM int32
	var dN, r, dO, dP, bt, bu, U, aA, dQ, bv, aB, dR, bw, dS, dT, f int32
	var dU, V, dV, W, bx, by, B, aC, dW, dX, bz, dY, C, dZ, d0, d1 int32
	var X, Y, d2, d3, d4, bA, o, s, t, u, d5, d6, d7, Z, d8, d9 int32
	var ea, bB, eb, D, E, F, G, H, ec, ed, ee, ef, eg, eh, aa, ei int32
	var ej, ek, bC, el, aD, em, aE, ab, en, ac, eo, ep, eq, er, es, aF int32
	var et, eu, ev, I, bD, bE, ew, ex, ey, ez, eA, eB, eC, J, eD, eE int32
	var bF, bG, p, bH, K, eF, eG, eH, bI, eI, eJ, aG, eK, ad, eL, L int32
	var eM, eN, bJ, eO, ae, eP, bK, eQ, af, eR, eS, eT, aH, eU, aI, eV int32
	var eW, eX, ag, ah, ai, eY, eZ, e0, e1, e2, e3, aJ, e4, e5, e6, bL int32
	var e7, aK, e8, aj, e9, fa, fb, aL, fc, ak, fd, fe, aM, ff, bM, al int32
	var aN, fg, aO, fh, fi, fj, fk, fl, aP, fm, fn, fo, am, bN, bO, fp int32
	var fq, fr, fs, ft, fu, fv, aQ, fw, fx, g, aR, fy, fz, an, v, aS int32
	var fA, bP, fB, fC, aT, fD, ao, aU, fE, fF, bQ, fG, bR, fH, bS, bT int32
	var bU, fI, fJ, fK, fL, fM, fN, aV, fO, fP, fQ, bV, fR, aW, fS, bW int32
	var bX, fT, fU, fV, aX, aY, fW, fX, fY, fZ, f0, f1, aZ, f2, f3, f4 int32
	var ap, a0, a1, f5, f6, f7, f8, f9, ga, gb, a2, gc, bY, gd, ge, a3 int32
	var gf, bZ, gg, gh, b0, b1, gi, gj, gk, gl, gm, gn, a4, gp, gq, gr int32
	var gs, gt, i, j, k, l, gu, gv, gw, gx, gy, gz, a5, gA, gB, gC int32
	a6 = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	a7 = l0
	e = l1
	a8 = a6
p:
	ca = m.G1
	if ca == 2 {
		goto q
	}
	h = a6
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	c = a7
	N = a8
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	w = N
v:
	cm = m.G1
	if w != 0 {
		goto w
	}
	a9 = 1
x:
	if a9 != 0 {
		goto y
	}
	x = w
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	P = e
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	bp = P
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	bq = bp
H:
	R = bq
	q = x
I:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	aD = R
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	ab = aD
M:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
	aK = ab
O:
	e8 = m.G1
	if e8 == 0 {
		goto P
	}
	aj = aK
Q:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
	aL = aj
S:
	fc = m.G1
	if fc != 0 {
		goto T
	}
	ak = base.B2i32(aL == -1)
U:
	fd = m.G1
	if fd == 0 {
		goto V
	}
	al = ak
	aN = q
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
	aW = al
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	bW = aW
	bX = aN
aa:
	fT = m.G1
	if fT == 0 {
		goto ab
	}
	aX = c
	aY = bW
ac:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	gt = m.G1
	if gt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a7 = b7
	e = b9
	a8 = b8
	goto p
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = l
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = i
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = k
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	m.StepsLeft = b
	return 0
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = cg
	goto r
s:
	ci = m.G0
	ar = ci - 160
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+148)) = e
	c = ar
	N = base.B2i32(e == 0)
	goto t
u:
	if N != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck&31 == 5 {
		R = e
		q = N
		goto I
	}
e:
	cl = *(*int32)(unsafe.Add(a, _consts[61]))
	w = cl
	goto v
w:
	a9 = cm
	goto x
y:
	cn = m.G1
	ba = 0
	if base.B2i32(cn == ba)|base.B2i32(h == ba) != 0 {
		goto ag
	}
	as = w
ah:
	cq = m.G1
	if cq == 0 {
		goto ai
	}
aj:
	x = as
	goto z
ag:
	m.StepsLeft = b - 1
	co = Fn7932(m, 16856401, 7)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = c
		j = e
		k = w
		l = 0
		goto a
	}
	as = co
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[61])) = as
	goto aj
A:
	at = 0
	cs = m.G1
	if cs == 2 {
		goto ak
	}
	O = e
	au = x
	av = at
	aw = at
	ax = e
al:
	cC = m.G1
	cD = m.G1
	if cD == 2 {
		goto am
	}
	bb = at
an:
	if base.B2i32(cC == 0)|base.B2i32(bb == 0) != 0 {
		goto ao
	}
	bd = O
ap:
	cM = m.G1
	if cM == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 1
	cW = m.G1
	if cW == bf {
		i = c
		j = e
		k = x
		l = bf
		goto a
	}
	P = be
	goto B
ak:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	O = cx
	au = cy
	av = cz
	aw = cA
	ax = cB
	goto al
ar:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bc
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ax
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	be = 0
	goto f
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	bb = cJ
	goto an
ao:
	bc = 0
	m.StepsLeft = b - 1
	cK = Fn8630(m, O, au, av, aw, ax, bc)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto ar
	}
	bd = cK
	goto ap
aq:
	be = bd
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto D
E:
	ay = 0
	cZ = m.G1
	if cZ == 2 {
		goto as
	}
	Q = c
	bh = ay
at:
	c6 = m.G1
	if c6 == 2 {
		goto au
	}
	bi = ay
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	n = bh
	bk = ay
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
az:
	dg = m.G1
	bl = 0
	if base.B2i32(dg == bl)|base.B2i32(bi == bl) != 0 {
		goto aA
	}
	az = n
aB:
	dj = m.G1
	if dj == 0 {
		goto aC
	}
aD:
	bm = az
aE:
	dk = m.G1
	if dk == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		i = c
		j = P
		k = x
		l = 2
		goto a
	}
	bp = bo
	goto F
as:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Q = c4
	bh = c5
	goto at
aG:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = n
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bo = 0
	goto g
au:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bi = dc
	goto av
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = bj
	bk = base.B2i32(bj == 0)
	goto ax
ay:
	if bk != 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if df&31 == 5 {
		bm = n
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	dh = Fn6087(m, n, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aG
	}
	az = dh
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	goto aD
aF:
	bo = bm
	goto g
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = dw
	goto H
J:
	S = 0
	dy = m.G1
	if dy == 2 {
		goto aH
	}
	d = R
	br = S
	bs = S
	A = S
aI:
	dH = m.G1
	if dH == 2 {
		goto aJ
	}
	r = S
aK:
	dO = m.G1
	if dO == 0 {
		goto aL
	}
	U = br
	aA = bs
aM:
	dQ = m.G1
	if U != 0 {
		goto aN
	}
	bv = 1
aO:
	aB = 0
	dR = m.G1
	if base.B2i32(dR == aB)|base.B2i32(r == aB) != 0 {
		goto aP
	}
	bw = aB
aQ:
	if bw != 0 {
		goto aR
	}
	f = aA
aS:
	dU = m.G1
	if dU != 0 {
		goto aT
	}
	V = base.B2i32(f&-3 == 0)
aU:
	dV = m.G1
	if dV == 0 {
		goto aV
	}
	B = V
	aC = A
aW:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(r == 1) != 0 {
		goto aX
	}
	C = aC
aY:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	X = B
	Y = f
a0:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(r == 2) != 0 {
		goto a1
	}
	bA = d
a2:
	o = bA
	s = X
	t = Y
	u = C
c:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(r == 3) != 0 {
		goto a3
	}
	Z = o
a4:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(r == 4) != 0 {
		goto a5
	}
	bB = Z
a6:
	eb = m.G1
	if eb == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	el = m.G1
	if el == 1 {
		i = c
		j = R
		k = q
		l = 3
		goto a
	}
	aD = bC
	goto K
aH:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	dE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d = dD
	br = dE
	bs = dG
	A = dF
	goto aI
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = H
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = G
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bC = 0
	goto i
aJ:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	r = dN
	goto aK
aL:
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = 127
	bu = int32(uint32(dP)>>22) & bt
	U = base.B2i32(bu != bt)
	aA = bu
	goto aM
aN:
	bv = dQ
	goto aO
aP:
	bw = bv
	goto aQ
aR:
	m.StepsLeft = b - 1
	dS = Fn3561(m, d)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		D = d
		E = U
		F = aA
		G = A
		H = 0
		goto b
	}
	f = dS
	goto aS
aT:
	V = U
	goto aU
aV:
	if V != 0 {
		o = d
		s = V
		t = f
		u = A
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[62]))
	if W == f {
		o = d
		s = W
		t = f
		u = A
		goto c
	}
	m.StepsLeft = b - 1
	bx = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	by = base.B2i32(bx == 0)
	if bx == 0 {
		o = d
		s = W
		t = f
		u = by
		goto c
	}
	B = W
	aC = by
	goto aW
aX:
	m.StepsLeft = b - 1
	dX = Fn7535(m, d)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dY = m.G1
	if dY == bz {
		D = d
		E = B
		F = f
		G = aC
		H = bz
		goto b
	}
	C = dX
	goto aY
aZ:
	if C != 0 {
		o = d
		s = B
		t = f
		u = C
		goto c
	}
	m.StepsLeft = b - 1
	d0 = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn3568(m, B)
	a = m.M
	b = m.StepsLeft
	X = d1
	Y = d0
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn7559(m, d, Y, X)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		D = d
		E = X
		F = Y
		G = C
		H = 2
		goto b
	}
	bA = d3
	goto a2
a3:
	m.StepsLeft = b - 1
	d6 = Fn4277(m, o)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		D = o
		E = s
		F = t
		G = u
		H = 3
		goto b
	}
	Z = d6
	goto a4
a5:
	m.StepsLeft = b - 1
	d9 = Fn7565(m, Z)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		D = Z
		E = s
		F = t
		G = u
		H = 4
		goto b
	}
	bB = d9
	goto a6
a7:
	bC = bB
	goto i
L:
	aE = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	ab = aE
	goto M
N:
	ac = 0
	eo = m.G1
	if eo == 2 {
		goto a8
	}
	I = ab
	bD = ac
	bE = ac
a9:
	ew = m.G1
	if ew == 2 {
		goto ba
	}
	J = ac
bb:
	eD = m.G1
	if eD == 0 {
		goto bc
	}
	p = bD
	bH = ac
	K = bE
bd:
	eF = m.G1
	if eF == 0 {
		goto be
	}
bf:
	eH = m.G1
	bI = 0
	if base.B2i32(eH == bI)|base.B2i32(J == bI) != 0 {
		goto bg
	}
	aG = p
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
bj:
	ad = aG
bk:
	eL = m.G1
	if eL != 0 {
		goto bl
	}
	L = K + 12
bm:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(J == 1) != 0 {
		goto bn
	}
	ae = ad
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	af = ae
bq:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(J == 2) != 0 {
		goto br
	}
bs:
	eT = m.G1
	if eT == 0 {
		goto bt
	}
	aH = af
bu:
	eU = m.G1
	if eU == 0 {
		goto bv
	}
	aI = aH
bw:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(J == 3) != 0 {
		goto bx
	}
by:
	eX = m.G1
	if eX == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e7 = m.G1
	if e7 == 1 {
		i = c
		j = ab
		k = q
		l = 4
		goto a
	}
	aK = bL
	goto O
a8:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	eu = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	I = et
	bD = eu
	bE = ev
	goto a9
d:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ai
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ag
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = K
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	bL = 0
	goto j
ba:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	J = eC
	goto bb
bc:
	eE = m.G0
	bF = eE - 16
	m.G0 = bF
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	p = bG
	bH = base.B2i32(bG == 0)
	K = bF
	goto bd
be:
	if bH != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(p)))
	if eG&31 == 5 {
		ad = p
		goto bk
	}
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	eI = Fn6087(m, p, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		ag = I
		ah = p
		ai = 0
		goto d
	}
	aG = eI
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	goto bj
bl:
	L = I
	goto bm
bn:
	m.StepsLeft = b - 1
	eN = Fn7607(m, ad, L)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eO = m.G1
	if eO == bJ {
		ag = L
		ah = ad
		ai = bJ
		goto d
	}
	ae = eN
	goto bo
bp:
	if ae != 0 {
		aH = ae
		goto bu
	}
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	eQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if eQ != 0 {
		aI = bK
		goto bw
	}
	af = bK
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3986(m, af, 16867793, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ag = L
		ah = af
		ai = 2
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.G0 = K + 16
	bL = aH
	goto j
bx:
	m.StepsLeft = b - 1
	Fn3986(m, aI, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		ag = L
		ah = aI
		ai = 3
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	aj = c + 152
	goto Q
R:
	m.StepsLeft = b - 1
	fa = Fn8085(m, 2497, aj, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = c
		j = aj
		k = q
		l = 5
		goto a
	}
	aL = fa
	goto S
T:
	ak = aL
	goto U
V:
	if ak != 0 {
		bW = ak
		bX = q
		goto aa
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = fe&61440 - 4096
	if uint32(aM) <= 49151 {
		goto bA
	}
	bM = 16836957
bB:
	al = bM
	aN = aM
	goto W
bA:
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>10))+uint32(_consts[63])))
	bM = ff
	goto bB
X:
	aO = 0
	fh = m.G1
	if fh == 2 {
		goto bC
	}
	am = al
	bN = aO
	bO = aO
bD:
	fp = m.G1
	if fp == 2 {
		goto bE
	}
	aQ = aO
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	an = am
	v = bN
	aS = bO
bH:
	fA = m.G1
	bP = 0
	if base.B2i32(fA == bP)|base.B2i32(aQ == bP) != 0 {
		goto bI
	}
	aT = an
bJ:
	fD = m.G1
	if fD == 0 {
		goto bK
	}
	ao = aT
	aU = aS
bL:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aQ == 1) != 0 {
		goto bM
	}
	bR = ao
bN:
	fH = m.G1
	if fH == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fR = m.G1
	if fR == 1 {
		i = c
		j = al
		k = aN
		l = 6
		goto a
	}
	aW = bV
	goto Y
bC:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aP)))
	fn = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	am = fm
	bN = fo
	bO = fn
	goto bD
m:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bU
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bT
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 12
	bV = 0
	goto l
bE:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	aQ = fv
	goto bF
bG:
	fx = m.G0
	g = fx - 32
	m.G0 = g
	m.StepsLeft = b - 1
	aR = Fn9833(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aR
	fy = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fy
	fz = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(fz)
	an = g + 4
	v = g
	aS = aR
	goto bH
bI:
	m.StepsLeft = b - 1
	fB = Fn7522(m, an)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		bS = an
		bT = aS
		bU = 0
		goto m
	}
	aT = fB
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aT
	ao = v + 4
	aU = v + 30
	goto bL
bM:
	m.StepsLeft = b - 1
	fF = Fn7506(m, 18725168, ao, aU)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fG = m.G1
	if fG == bQ {
		bS = ao
		bT = aU
		bU = bQ
		goto m
	}
	bR = fF
	goto bN
bO:
	m.G0 = v + 32
	bV = bR
	goto l
Z:
	m.G0 = c + 160
	m.StepsLeft = b
	return aW
ab:
	fU = *(*int32)(unsafe.Add(a, _consts[16]))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aX = fV
	aY = fU
	goto ac
ad:
	fX = m.G1
	if fX == 2 {
		goto bP
	}
	ap = 16874799
	a0 = aY
	a1 = aX
bQ:
	f5 = m.G1
	if f5 == 2 {
		goto bR
	}
	a2 = 0
bS:
	gc = m.G1
	bY = 0
	if base.B2i32(gc == bY)|base.B2i32(a2 == bY) != 0 {
		goto bT
	}
	a3 = ap
bU:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(a2 == 1) != 0 {
		goto bV
	}
bW:
	gh = m.G1
	if gh == 0 {
		goto bX
	}
bY:
	gs = m.G1
	if gs == 1 {
		i = aX
		j = aY
		k = bX
		l = 7
		goto a
	}
	goto ae
bP:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ap = f2
	a0 = f3
	a1 = f4
	goto bQ
n:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = b1
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	goto bY
bR:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	a2 = gb
	goto bS
bT:
	m.StepsLeft = b - 1
	gd = Fn4092(m, ap, a0, a1)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		b0 = ap
		b1 = 0
		goto n
	}
	a3 = gd
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4115(m, a3)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	gg = m.G1
	if gg == bZ {
		b0 = a3
		b1 = bZ
		goto n
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, bI, bJ, bK, bL, O, bM, bN, bO, aU, e, r, bP, bQ, bR, bS int32
	var bT, bU, bV, g, bW, bX, ap, c, aV, bY, aW, bZ, aX, b0, aY, b1 int32
	var P, b2, b3, b4, w, b5, aZ, b6, b7, a0, b8, aq, b9, x, ca, ar int32
	var cb, cc, cd, ce, cf, y, cg, ch, ci, cj, ck, Q, as, at, au, av int32
	var cl, cm, cn, co, cp, cq, cr, cs, a1, a2, ct, cu, a3, cv, cw, cx int32
	var cy, cz, cA, cB, z, cC, cD, cE, a4, cF, aw, cG, R, cH, ax, cI int32
	var cJ, cK, cL, cM, a5, cN, cO, S, a6, cP, cQ, cR, cS, cT, cU, cV int32
	var a7, cW, a8, o, a9, cX, cY, cZ, ba, c0, c1, ay, c2, bb, c3, c4 int32
	var c5, c6, c7, c8, c9, bc, da, db, dc, bd, dd, be, de, df, bf, T int32
	var A, dg, U, dh, di, dj, dk, dl, V, dm, dn, do, dp, d, bg, bh int32
	var B, dq, dr, ds, dt, du, dv, dw, s, dx, dy, bi, bj, W, az, dz int32
	var bk, aA, dA, bl, dB, dC, f, dD, X, dE, Y, bm, bn, C, aB, dF int32
	var dG, bo, dH, D, dI, dJ, dK, Z, aa, dL, dM, dN, bp, p, t, u int32
	var v, dO, dP, dQ, ab, dR, dS, dT, bq, dU, E, F, G, H, I, dV int32
	var dW, dX, dY, dZ, d0, ac, d1, d2, d3, br, d4, aC, d5, aD, ad, d6 int32
	var ae, d7, d8, d9, ea, eb, aE, ec, ed, ee, J, bs, bt, ef, eg, eh int32
	var ei, ej, ek, el, K, em, en, bu, bv, q, bw, L, eo, ep, eq, bx int32
	var er, es, aF, et, af, eu, N, ev, ew, by, ex, ag, ey, bz, ez, ah int32
	var eA, eB, eC, aG, eD, aH, eE, eF, eG, ai, aj, ak, eH, eI, eJ, eK int32
	var eL, eM, aI, eN, eO, eP, bA, eQ, aJ, eR, al, eS, eT, eU, aK, eV int32
	var aL, eW, eX, eY, am, aM, eZ, e0, e1, e2, e3, e4, aN, e5, e6, e7 int32
	var an, aO, aP, e8, e9, fa, fb, fc, fd, fe, aQ, ff, bB, fg, fh, aR int32
	var fi, bC, fj, fk, bD, bE, fl, fm, fn, fo, fp, fq, aS, fr, fs, ft int32
	var fu, fv, bF, fw, i, j, k, l, fx, fy, fz, fA, fB, fC, ao, fD int32
	var fE, fF int32
	var fG, aT, fH, bG, h, n int64
	bH = m.G1
	if bH == 2 {
		goto m
	}
	aU = l0
	e = l1
	r = l2
	aT = 0
n:
	bP = m.G1
	if bP == 2 {
		goto o
	}
	g = 0
p:
	bW = m.G1
	if bW != 0 {
		goto q
	}
	bX = m.G0
	ap = bX - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = e
	c = ap
	aV = base.B2i32(r&1 == 0)
r:
	bY = m.G1
	if aV|bY == 0 {
		goto s
	}
	bZ = m.G1
	aX = 0
	if base.B2i32(bZ == aX)|base.B2i32(g == aX) != 0 {
		goto t
	}
	bG = aT
u:
	aY = r
	h = bG
v:
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	P = aY
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	w = P
z:
	b5 = m.G1
	if w != 0 {
		goto A
	}
	aZ = 1
B:
	if aZ != 0 {
		goto C
	}
	x = w
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	aw = e
F:
	cG = m.G1
	if cG == 0 {
		goto G
	}
	R = aw
H:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	be = R
J:
	de = m.G1
	if de == 0 {
		goto K
	}
	bf = be
L:
	T = bf
	A = x
M:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	aC = T
O:
	d5 = m.G1
	if d5 == 0 {
		goto P
	}
	ad = aC
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	aJ = ad
S:
	eR = m.G1
	if eR == 0 {
		goto T
	}
	al = aJ
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	aK = al
W:
	eV = m.G1
	if eV != 0 {
		goto X
	}
	aL = base.B2i32(0 <= aK)
Y:
	eW = m.G1
	if eW == 0 {
		goto Z
	}
	am = c
	aM = aL
aa:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	fv = m.G1
	if fv == 0 {
		goto ad
	}
	bF = am
ae:
	fw = m.G1
	if fw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(O)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aU = bM
	e = bO
	r = bN
	aT = fG
	goto n
a:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = l
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = n
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 20
	m.StepsLeft = b
	return 0
o:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	g = bV
	goto p
q:
	c = aU
	aV = 0
	goto r
s:
	aW = r >> 1
	aY = aW
	h = base.I64_extend_i32_s(aW)
	goto v
t:
	m.StepsLeft = b - 1
	fH = Fn5921(m, r)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = c
		j = e
		k = r
		n = aT
		l = 0
		goto a
	}
	bG = fH
	goto u
w:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	P = base.B2i32(e == 0)
	goto x
y:
	if P != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3&31 == 5 {
		T = e
		A = P
		goto M
	}
e:
	b4 = *(*int32)(unsafe.Add(a, _consts[61]))
	w = b4
	goto z
A:
	aZ = b5
	goto B
C:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
	aq = w
ah:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
aj:
	x = aq
	goto D
ag:
	m.StepsLeft = b - 1
	b7 = Fn7932(m, 16856401, 7)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b8 = m.G1
	if b8 == a0 {
		i = c
		j = e
		k = w
		n = h
		l = a0
		goto a
	}
	aq = b7
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[61])) = aq
	goto aj
E:
	ar = 0
	cb = m.G1
	if cb == 2 {
		goto ak
	}
	Q = e
	as = x
	at = ar
	au = ar
	av = e
al:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto am
	}
	a1 = ar
an:
	if base.B2i32(cl == 0)|base.B2i32(a1 == 0) != 0 {
		goto ao
	}
	a3 = Q
ap:
	cv = m.G1
	if cv == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cF = m.G1
	if cF == 1 {
		i = c
		j = e
		k = x
		n = h
		l = 2
		goto a
	}
	aw = a4
	goto F
ak:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = cg
	as = ch
	at = ci
	au = cj
	av = ck
	goto al
ar:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a2
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = av
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	a4 = 0
	goto f
am:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a1 = cs
	goto an
ao:
	a2 = 0
	m.StepsLeft = b - 1
	ct = Fn8630(m, Q, as, at, au, av, a2)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ar
	}
	a3 = ct
	goto ap
aq:
	a4 = a3
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	R = c + 28
	goto H
I:
	ax = 0
	cI = m.G1
	if cI == 2 {
		goto as
	}
	S = R
	a6 = ax
at:
	cP = m.G1
	if cP == 2 {
		goto au
	}
	a7 = ax
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	o = a6
	a9 = ax
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
az:
	cZ = m.G1
	ba = 0
	if base.B2i32(cZ == ba)|base.B2i32(a7 == ba) != 0 {
		goto aA
	}
	ay = o
aB:
	c2 = m.G1
	if c2 == 0 {
		goto aC
	}
aD:
	bb = ay
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		i = c
		j = R
		k = x
		n = h
		l = 3
		goto a
	}
	be = bd
	goto J
as:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a5)))
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	S = cN
	a6 = cO
	goto at
aG:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = S
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = o
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	bd = 0
	goto g
au:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a7 = cV
	goto av
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	o = a8
	a9 = base.B2i32(a8 == 0)
	goto ax
ay:
	if a9 != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if cY&31 == 5 {
		bb = o
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	c0 = Fn6087(m, o, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aG
	}
	ay = c0
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	goto aD
aF:
	bd = bb
	goto g
K:
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bf = df
	goto L
N:
	U = 0
	dh = m.G1
	if dh == 2 {
		goto aH
	}
	d = T
	bg = U
	bh = U
	B = U
aI:
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	s = U
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
	W = bg
	az = bh
aM:
	dz = m.G1
	if W != 0 {
		goto aN
	}
	bk = 1
aO:
	aA = 0
	dA = m.G1
	if base.B2i32(dA == aA)|base.B2i32(s == aA) != 0 {
		goto aP
	}
	bl = aA
aQ:
	if bl != 0 {
		goto aR
	}
	f = az
aS:
	dD = m.G1
	if dD != 0 {
		goto aT
	}
	X = base.B2i32(f&-3 == 0)
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	C = X
	aB = B
aW:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 1) != 0 {
		goto aX
	}
	D = aB
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	Z = C
	aa = f
a0:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(s == 2) != 0 {
		goto a1
	}
	bp = d
a2:
	p = bp
	t = Z
	u = aa
	v = D
c:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(s == 3) != 0 {
		goto a3
	}
	ab = p
a4:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(s == 4) != 0 {
		goto a5
	}
	bq = ab
a6:
	dU = m.G1
	if dU == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		i = c
		j = T
		k = A
		n = h
		l = 4
		goto a
	}
	aC = br
	goto O
aH:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	do = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = dm
	bg = dn
	bh = dp
	B = do
	goto aI
b:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = I
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = H
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	br = 0
	goto i
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	s = dw
	goto aK
aL:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = 127
	bj = int32(uint32(dy)>>22) & bi
	W = base.B2i32(bj != bi)
	az = bj
	goto aM
aN:
	bk = dz
	goto aO
aP:
	bl = bk
	goto aQ
aR:
	m.StepsLeft = b - 1
	dB = Fn3561(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		E = d
		F = W
		G = az
		H = B
		I = 0
		goto b
	}
	f = dB
	goto aS
aT:
	X = W
	goto aU
aV:
	if X != 0 {
		p = d
		t = X
		u = f
		v = B
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[62]))
	if Y == f {
		p = d
		t = Y
		u = f
		v = B
		goto c
	}
	m.StepsLeft = b - 1
	bm = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	bn = base.B2i32(bm == 0)
	if bm == 0 {
		p = d
		t = Y
		u = f
		v = bn
		goto c
	}
	C = Y
	aB = bn
	goto aW
aX:
	m.StepsLeft = b - 1
	dG = Fn7535(m, d)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dH = m.G1
	if dH == bo {
		E = d
		F = C
		G = f
		H = aB
		I = bo
		goto b
	}
	D = dG
	goto aY
aZ:
	if D != 0 {
		p = d
		t = C
		u = f
		v = D
		goto c
	}
	m.StepsLeft = b - 1
	dJ = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dK = Fn3568(m, C)
	a = m.M
	b = m.StepsLeft
	Z = dK
	aa = dJ
	goto a0
a1:
	m.StepsLeft = b - 1
	dM = Fn7559(m, d, aa, Z)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		E = d
		F = Z
		G = aa
		H = D
		I = 2
		goto b
	}
	bp = dM
	goto a2
a3:
	m.StepsLeft = b - 1
	dP = Fn4277(m, p)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		E = p
		F = t
		G = u
		H = v
		I = 3
		goto b
	}
	ab = dP
	goto a4
a5:
	m.StepsLeft = b - 1
	dS = Fn7565(m, ab)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		E = ab
		F = t
		G = u
		H = v
		I = 4
		goto b
	}
	bq = dS
	goto a6
a7:
	br = bq
	goto i
P:
	aD = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	ad = aD
	goto Q
R:
	ae = 0
	d7 = m.G1
	if d7 == 2 {
		goto a8
	}
	J = ad
	bs = ae
	bt = ae
a9:
	ef = m.G1
	if ef == 2 {
		goto ba
	}
	K = ae
bb:
	em = m.G1
	if em == 0 {
		goto bc
	}
	q = bs
	bw = ae
	L = bt
bd:
	eo = m.G1
	if eo == 0 {
		goto be
	}
bf:
	eq = m.G1
	bx = 0
	if base.B2i32(eq == bx)|base.B2i32(K == bx) != 0 {
		goto bg
	}
	aF = q
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
bj:
	af = aF
bk:
	eu = m.G1
	if eu != 0 {
		goto bl
	}
	N = L + 12
bm:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(K == 1) != 0 {
		goto bn
	}
	ag = af
bo:
	ey = m.G1
	if ey == 0 {
		goto bp
	}
	ah = ag
bq:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(K == 2) != 0 {
		goto br
	}
bs:
	eC = m.G1
	if eC == 0 {
		goto bt
	}
	aG = ah
bu:
	eD = m.G1
	if eD == 0 {
		goto bv
	}
	aH = aG
bw:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(K == 3) != 0 {
		goto bx
	}
by:
	eG = m.G1
	if eG == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eQ = m.G1
	if eQ == 1 {
		i = c
		j = ad
		k = A
		n = h
		l = 5
		goto a
	}
	aJ = bA
	goto S
a8:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	ed = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	J = ec
	bs = ed
	bt = ee
	goto a9
d:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = ak
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ai
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = L
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	bA = 0
	goto j
ba:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	K = el
	goto bb
bc:
	en = m.G0
	bu = en - 16
	m.G0 = bu
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	q = bv
	bw = base.B2i32(bv == 0)
	L = bu
	goto bd
be:
	if bw != 0 {
		goto k
	}
	if q&3 != 0 {
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if ep&31 == 5 {
		af = q
		goto bk
	}
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	er = Fn6087(m, q, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ai = J
		aj = q
		ak = 0
		goto d
	}
	aF = er
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
	goto bj
bl:
	N = J
	goto bm
bn:
	m.StepsLeft = b - 1
	ew = Fn7607(m, af, N)
	a = m.M
	b = m.StepsLeft
	by = 1
	ex = m.G1
	if ex == by {
		ai = N
		aj = af
		ak = by
		goto d
	}
	ag = ew
	goto bo
bp:
	if ag != 0 {
		aG = ag
		goto bu
	}
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	ez = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ez != 0 {
		aH = bz
		goto bw
	}
	ah = bz
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3986(m, ah, 16867793, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ai = N
		aj = ah
		ak = 2
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.G0 = L + 16
	bA = aG
	goto j
bx:
	m.StepsLeft = b - 1
	Fn3986(m, aH, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ai = N
		aj = aH
		ak = 3
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	al = c + 8
	goto U
V:
	m.StepsLeft = b - 1
	eT = Fn8085(m, 2504, al, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = c
		j = al
		k = A
		n = h
		l = 6
		goto a
	}
	aK = eT
	goto W
X:
	aL = aK
	goto Y
Z:
	if aL != 0 {
		bF = c
		goto ae
	}
	eX = *(*int32)(unsafe.Add(a, _consts[16]))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = eY
	aM = eX
	goto aa
ab:
	e0 = m.G1
	if e0 == 2 {
		goto bA
	}
	an = 16870984
	aO = aM
	aP = am
bB:
	e8 = m.G1
	if e8 == 2 {
		goto bC
	}
	aQ = 0
bD:
	ff = m.G1
	bB = 0
	if base.B2i32(ff == bB)|base.B2i32(aQ == bB) != 0 {
		goto bE
	}
	aR = an
bF:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aQ == 1) != 0 {
		goto bG
	}
bH:
	fk = m.G1
	if fk == 0 {
		goto bI
	}
bJ:
	fu = m.G1
	if fu == 1 {
		i = am
		j = aM
		k = A
		n = h
		l = 7
		goto a
	}
	goto ac
bA:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	an = e5
	aO = e6
	aP = e7
	goto bB
l:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bE
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	goto bJ
bC:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aQ = fe
	goto bD
bE:
	m.StepsLeft = b - 1
	fg = Fn4092(m, an, aO, aP)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bD = an
		bE = 0
		goto l
	}
	aR = fg
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4115(m, aR)
	a = m.M
	b = m.StepsLeft
	bC = 1
	fj = m.G1
	if fj == bC {
		bD = aR
		bE = bC
		goto l
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.G0 = bF + 32
	m.StepsLeft = b
	return 1
}
func Fn5118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a5, a6, a7, a8, a9, j, ba, bb, bc, bd, be, h, c, ap, aq int32
	var R, bf, bg, bh, bi, bj, bk, bl, o, bm, bn, S, ar, as, d, E int32
	var bo, T, bp, r, F, bq, U, at, br, bs, G, f, e, bt, au, av int32
	var aw, V, bu, ax, bv, W, bw, H, bx, ay, az, aA, X, by, aB, bz int32
	var Y, bA, aC, I, s, bB, Z, bC, bD, bE, bF, bG, p, bH, bI, bJ int32
	var bK, bL, bM, aa, ab, ac, J, aD, aE, bN, bO, bP, bQ, bR, bS, bT int32
	var aF, bU, bV, ad, aG, ae, af, bW, aH, bX, bY, aI, bZ, b0, b1, b2 int32
	var b3, b4, b5, q, b6, b7, b8, aJ, b9, aK, ca, K, aL, cb, cc, aM int32
	var cd, ce, cf, cg, ch, ag, ci, aN, cj, ck, cl, cm, cn, co, cp, aO int32
	var cq, aP, cr, L, cs, aQ, aR, ct, cu, g, cv, aS, aT, aU, cw, aV int32
	var cx, cy, cz, cA, cB, cC, cD, ah, cE, cF, cG, ai, cH, aW, aj, cI int32
	var N, ak, al, am, cJ, aX, cK, cL, t, u, v, w, x, cM, cN, cO int32
	var cP, cQ, cR, k, cS, cT, cU int32
	var aY, cV, cW, O, P, aZ, y, Q, cX, a0, l, cY, a1, z, a2, A int64
	var cZ, c0, n, a3, a4, i, an, ao, B, C int64
	D = 0
	aY = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	h = l0
	c = l1
	ap = D
	aq = D
	R = D
	O = aY
	P = aY
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	o = D
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	as = l2
	d = ap
	E = aq
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	G = h
	f = E
	e = R
	y = O
	Q = P
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	V = G
p:
	bu = m.G1
	ax = 0
	if base.B2i32(bu == ax)|base.B2i32(o == ax) != 0 {
		goto q
	}
	a0 = Q
r:
	W = V
	l = a0
c:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	H = W
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	X = H
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	a1 = y
x:
	Y = X
	z = a1
d:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	I = Y
	s = c
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	aK = I
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	K = aK
	A = z
D:
	aL = 1
	cb = m.G1
	if cb|K == 0 {
		aj = base.I32_wrap_i64(A)<<(uint(aL)%32) | aL
		goto E
	}
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
	aW = K
G:
	aj = aW
E:
	cI = m.G1
	if cI == 0 {
		goto H
	}
	N = aj
	ak = s
	al = f
	am = e
	an = A
	ao = l
e:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 4) != 0 {
		goto I
	}
J:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 36
	a9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cW = *(*int64)(unsafe.Add(a, uint32(j)+28))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = ba
	c = be
	ap = bb
	aq = bc
	R = bd
	O = cV
	P = cW
	goto h
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = x
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = C
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 36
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
	o = bl
	goto j
k:
	bn = m.G0
	S = bn - 368
	m.G0 = S
	base.MemoryFill(m, S+16, int32(0), int32(352))
	ar = 2
	as = base.B2i32(h < ar)
	d = S
	E = ar
	goto l
m:
	if as != 0 {
		N = h
		ak = c
		al = E
		am = R
		an = O
		ao = P
		goto e
	}
	T = 2
	if h != T {
		goto L
	}
	r = T
	F = E
M:
	if uint32(h) <= uint32(r) {
		U = T
		at = r
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r<<2+c)))
	U = bq
	at = r + 1
N:
	if at != h {
		N = h
		ak = c
		al = F
		am = U
		an = O
		ao = P
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	aZ = -1
	G = base.B2i32(F == 2)
	f = F
	e = U
	y = aZ
	Q = aZ
	goto n
L:
	bp = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = 3
	F = bp
	goto M
o:
	if G != 0 {
		W = G
		l = Q
		goto c
	}
	au = 0
	av = base.B2i32(f&1 == au)
	if av != au {
		V = av
		goto p
	}
	aw = f >> 1
	W = aw
	l = base.I64_extend_i32_s(aw)
	goto c
q:
	m.StepsLeft = b - 1
	cX = Fn5921(m, f)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		t = V
		u = c
		v = f
		w = e
		B = y
		C = Q
		x = 0
		goto a
	}
	a0 = cX
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	H = base.B2i32(e == 2)
	goto t
u:
	if H != 0 {
		Y = H
		z = y
		goto d
	}
	ay = 0
	az = base.B2i32(e&1 == ay)
	if az != ay {
		X = az
		goto v
	}
	aA = e >> 1
	Y = aA
	z = base.I64_extend_i32_s(aA)
	goto d
w:
	m.StepsLeft = b - 1
	cY = Fn5921(m, e)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bz = m.G1
	if bz == aB {
		t = X
		u = c
		v = f
		w = e
		B = y
		C = l
		x = aB
		goto a
	}
	a1 = cY
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
	aC = d + 8
	I = aC
	s = aC
	goto z
A:
	Z = 0
	bC = m.G1
	if bC == 2 {
		goto O
	}
	aa = 2992
	ab = I
	ac = 2993
	J = s
	aD = Z
	aE = Z
P:
	bN = m.G1
	if bN == 2 {
		goto Q
	}
	aF = Z
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	ae = aD
	af = aE
T:
	bW = m.G1
	aH = 0
	if base.B2i32(bW == aH)|base.B2i32(aF == aH) != 0 {
		goto U
	}
	aI = J
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b9 = m.G1
	if b9 == 1 {
		t = I
		u = s
		v = f
		w = e
		B = z
		C = l
		x = 2
		goto a
	}
	aK = aJ
	goto B
O:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aa = bH
	ab = bI
	ac = bJ
	J = bK
	aD = bM
	aE = bL
	goto P
X:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ae
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	aJ = 0
	goto f
Q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aF = bT
	goto R
S:
	bV = m.G0
	ad = bV - 16
	m.G0 = ad
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	ae = aG
	af = ad
	goto T
U:
	m.StepsLeft = b - 1
	bX = Fn4142(m, ae, aa, ab, ac, J)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto X
	}
	aI = bX
	goto V
W:
	m.G0 = af + 16
	aJ = aI
	goto f
C:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	K = base.B2i32(2147483647 < uint64(a2+1073741824))
	A = a2
	goto D
F:
	aM = 0
	cd = m.G1
	if cd == 2 {
		goto Y
	}
	n = A
	aN = aM
	a3 = 0
Z:
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	aO = aM
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	L = aN
	i = a3
ad:
	cs = m.G1
	aQ = 0
	if base.B2i32(cs == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ae
	}
	g = L
af:
	cv = m.G1
	if cv == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cH = m.G1
	if cH == 1 {
		t = K
		u = s
		v = f
		w = e
		B = A
		C = l
		x = 3
		goto a
	}
	aW = ai
	goto G
Y:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ch)))
	cZ = *(*int64)(unsafe.Add(a, uint32(ag)))
	c0 = *(*int64)(unsafe.Add(a, uint32(ag)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	n = cZ
	aN = ci
	a3 = c0
	goto Z
ah:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = n
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = i
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	ai = 0
	goto b
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aO = cp
	goto ab
ac:
	if !(uint64(n+1073741824) <= 2147483647) {
		a4 = n >> 63
		cr = *(*int32)(unsafe.Add(a, _consts[12]))
		L = cr
		i = a4 ^ n - a4
		goto ad
	}
	aP = 1
	ai = base.I32_wrap_i64(n)<<(uint(aP)%32) | aP
	goto b
ae:
	aR = 1
	m.StepsLeft = b - 1
	ct = Fn3245(m, L, 2, aR)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aR {
		goto ah
	}
	g = ct
	goto af
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS&16384 != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = i
	if 4294967296 <= uint64(i) {
		goto aj
	}
	aV = base.B2i32(base.I32_wrap_i64(i) != 0)
ak:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aV
al:
	if n < 0 {
		goto am
	}
an:
	ai = g
	goto b
ai:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto ao
	}
	aT = 0
ap:
	if 4294967296 <= uint64(i) {
		goto aq
	}
	aU = aT
ar:
	*(*int32)(unsafe.Add(a, uint32(g))) = aS&-16744449 | aU
	goto al
ao:
	aT = 32768
	goto ap
aq:
	aU = 65536
	goto ar
aj:
	aV = 2
	goto ak
am:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cx & -8193
	goto an
H:
	m.G0 = d + 368
	m.StepsLeft = b
	return aj
I:
	aX = 4
	m.StepsLeft = b - 1
	Fn8594(m, N, 2, aX)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		t = N
		u = ak
		v = al
		w = am
		B = an
		C = ao
		x = aX
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5135(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aP, aQ, aR, aS, aT, ak, aU, aV, l, al, aW, aX, aY, aZ, a0 int32
	var a1, a2, c, a3, am, r, an, a4, ao, g, a5, ap, G, n, s, a6 int32
	var aq, H, a7, ar, a8, a9, j, ba, as, at, h, I, bb, bc, au, bd int32
	var t, be, av, J, bf, bg, bh, u, bi, aw, K, bj, bk, v, bl, bm int32
	var bn, k, o, bo, bp, bq, ax, L, br, bs, w, bt, bu, bv, N, x int32
	var bw, O, bx, by, bz, bA, bB, ay, bC, bD, az, aA, bE, bF, bG, bH int32
	var bI, bJ, bK, aB, bL, bM, P, aC, Q, R, bN, aD, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, aE, bW, bX, bY, bZ, b0, b1, y, b2, b3, b4, z int32
	var S, b5, T, b6, b7, b8, b9, ca, U, cb, cc, cd, i, aF, aG, ce int32
	var cf, cg, ch, ci, cj, ck, A, cl, cm, cn, B, p, co, aH, cp, cq int32
	var q, cr, C, cs, ct, cu, D, cv, cw, aI, cx, V, cy, cz, cA, W int32
	var X, Y, Z, cB, cC, cD, cE, cF, cG, aa, cH, cI, cJ, cK, cL, ab int32
	var aJ, cM, cN, cO, ac, ad, cP, cQ, cR, cS, cT, cU, ae, cV, cW, cX int32
	var E, af, ag, cY, cZ, c0, c1, c2, c3, c4, ah, c5, aK, c6, c7, ai int32
	var c8, aL, c9, da, aM, aN, db, dc, dd, de, df, dg, aj, dh, di, dj int32
	var dk, dl, d, e, f, dm, dn, do, dp, dq, dr, aO, ds, dt, du int32
	_ = cw
	F = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	l = l0
	al = F
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	c = F
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	r = al
	an = F
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	n = l
	s = r
n:
	a6 = m.G1
	if s != 0 {
		goto o
	}
	aq = 1
p:
	H = 0
	a7 = m.G1
	if base.B2i32(a7 == H)|base.B2i32(c == H) != 0 {
		goto q
	}
	ar = H
r:
	if ar != 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	h = n
	I = s
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	t = I
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	J = t
z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
	u = J
B:
	bi = m.G1
	if bi == 0 {
		goto C
	}
	aw = h
	K = u
D:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	v = aw
F:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(c == 3) != 0 {
		goto G
	}
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	k = v
	o = K
b:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	ax = k
	L = o
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	w = ax
O:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(c == 5) != 0 {
		goto P
	}
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	N = w
	x = L
S:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(c == 6) != 0 {
		goto T
	}
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	y = N
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(c == 7) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	z = y
	S = x
aa:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(c == 8) != 0 {
		goto ab
	}
ac:
	cL = m.G1
	if cL == 0 {
		goto ad
	}
	ab = z
	aJ = S
ae:
	cM = m.G1
	if cM == 0 {
		goto af
	}
	ac = ab
	ad = aJ
ag:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 9) != 0 {
		goto ah
	}
ai:
	dl = m.G1
	if dl == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	l = aU
	al = aV
	goto h
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = f
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = d
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = e
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 8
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
	c = a2
	goto j
k:
	am = *(*int32)(unsafe.Add(a, uint32(l+12)))
	r = am
	an = base.B2i32(am == 0)
	goto l
m:
	if an != 0 {
		aw = l
		K = r
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r - -64)))
	if ao != 0 {
		goto ak
	}
	g = l
al:
	a5 = base.B2i32(g == 0)
	if g == 0 {
		k = g
		o = a5
		goto b
	}
	ap = g & 3
	if ap != 0 {
		k = g
		o = ap
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G&2048 != 0 {
		k = g
		o = G
		goto b
	}
	n = g
	s = base.B2i32(G&16415 != 16389)
	goto n
ak:
	g = ao
	goto al
o:
	aq = a6
	goto p
q:
	ar = aq
	goto r
s:
	m.StepsLeft = b - 1
	Fn7557(m, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		d = n
		e = s
		f = 0
		goto a
	}
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ba = base.B2i32(j == 0)
	if j == 0 {
		ax = j
		L = ba
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = base.B2i32(as < 0)
	if as < 0 {
		N = j
		x = at
		goto S
	}
	h = j
	I = at
	goto v
w:
	m.StepsLeft = b - 1
	bc = Fn5010(m, h)
	a = m.M
	b = m.StepsLeft
	au = 1
	bd = m.G1
	if bd == au {
		d = h
		e = I
		f = au
		goto a
	}
	t = bc
	goto x
y:
	av = base.B2i32(t < 0)
	if t < 0 {
		z = h
		S = av
		goto aa
	}
	J = av
	goto z
A:
	m.StepsLeft = b - 1
	bg = Fn8095(m, h, 2998, h, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		d = h
		e = J
		f = 2
		goto a
	}
	u = bg
	goto B
C:
	if u != 0 {
		ab = h
		aJ = u
		goto ae
	}
	m.StepsLeft = b
	return 1
E:
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	v = bk
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, v, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		d = v
		e = K
		f = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn4096(m, k)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		d = k
		e = o
		f = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	w = bs
	goto O
P:
	m.StepsLeft = b - 1
	Fn3986(m, w, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		d = w
		e = L
		f = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	O = 0
	bx = m.G1
	if bx == 2 {
		goto am
	}
	az = O
	aA = O
an:
	bE = m.G1
	if bE == 2 {
		goto ao
	}
	aB = O
ap:
	bL = m.G1
	if bL == 0 {
		goto aq
	}
	Q = az
	R = aA
ar:
	bN = m.G1
	aD = 0
	if base.B2i32(bN == aD)|base.B2i32(aB == aD) != 0 {
		goto as
	}
at:
	bP = m.G1
	if bP == 0 {
		goto au
	}
d:
	bZ = m.G1
	if bZ == 1 {
		d = N
		e = x
		f = 6
		goto a
	}
	goto U
am:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	bD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bD
	aA = bC
	goto an
av:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = R
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto d
ao:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aB = bK
	goto ap
aq:
	bM = m.G0
	P = bM - 16
	m.G0 = P
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aC
	Q = aC
	R = P
	goto ar
as:
	m.StepsLeft = b - 1
	Fn8080(m, Q)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto av
	}
	goto at
au:
	m.G0 = R + 16
	goto d
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	y = b1
	goto W
X:
	m.StepsLeft = b - 1
	Fn3986(m, y, 17968032, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		d = y
		e = x
		f = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	T = 0
	b6 = m.G1
	if b6 == 2 {
		goto aw
	}
	i = z
	aF = T
	aG = T
ax:
	ce = m.G1
	if ce == 2 {
		goto ay
	}
	A = T
az:
	cl = m.G1
	if cl == 0 {
		goto aA
	}
	B = aF
	p = aG
aB:
	co = m.G1
	aH = 0
	if base.B2i32(co == aH)|base.B2i32(A == aH) != 0 {
		goto aC
	}
	q = B
aD:
	cr = m.G1
	if cr != 0 {
		goto aE
	}
	C = base.B2i32(p != 64)
aF:
	cs = m.G1
	if cs == 0 {
		goto aG
	}
	D = i
aH:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(A == 1) != 0 {
		goto aI
	}
aJ:
	V = D
e:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(A == 2) != 0 {
		goto aK
	}
aL:
	cA = m.G1
	if cA == 0 {
		goto aM
	}
aN:
	cK = m.G1
	if cK == 1 {
		d = z
		e = S
		f = 8
		goto a
	}
	goto ac
aw:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	i = cb
	aF = cd
	aG = cc
	goto ax
c:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = Z
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	goto aN
ay:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	A = ck
	goto az
aA:
	cm = *(*int32)(unsafe.Add(a, _consts[16]))
	cn = *(*int32)(unsafe.Add(a, uint32(i+24)))
	B = cn
	p = cm
	goto aB
aC:
	m.StepsLeft = b - 1
	cp = Fn4092(m, 16868044, p, B)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		W = i
		X = B
		Y = p
		Z = 0
		goto c
	}
	q = cp
	goto aD
aE:
	C = p
	goto aF
aG:
	if C != 0 {
		V = i
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if ct&131072 == 0 {
		V = i
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, _consts[64]))
	D = cu
	goto aH
aI:
	m.StepsLeft = b - 1
	cw = Fn8493(m, q, D, 27)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cx = m.G1
	if cx == aI {
		W = D
		X = q
		Y = C
		Z = aI
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4115(m, q)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		W = V
		X = q
		Y = C
		Z = 2
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cN = *(*int32)(unsafe.Add(a, _consts[16]))
	cO = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	ac = cO
	ad = cN
	goto ag
ah:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	E = 16907547
	af = ad
	ag = ac
aP:
	cY = m.G1
	if cY == 2 {
		goto aQ
	}
	ah = 0
aR:
	c5 = m.G1
	aK = 0
	if base.B2i32(c5 == aK)|base.B2i32(ah == aK) != 0 {
		goto aS
	}
	ai = E
aT:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(ah == 1) != 0 {
		goto aU
	}
aV:
	da = m.G1
	if da == 0 {
		goto aW
	}
aX:
	dk = m.G1
	if dk == 1 {
		d = ac
		e = ad
		f = 9
		goto a
	}
	goto ai
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ae)))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	E = cV
	af = cW
	ag = cX
	goto aP
f:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aN
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	goto aX
aQ:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ah = c4
	goto aR
aS:
	m.StepsLeft = b - 1
	c6 = Fn4092(m, E, af, ag)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aM = E
		aN = 0
		goto f
	}
	ai = c6
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4115(m, ai)
	a = m.M
	b = m.StepsLeft
	aL = 1
	c9 = m.G1
	if c9 == aL {
		aM = ai
		aN = aL
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, T, U, V, W, X, Y, i, Z, aa, ab, ac, ad, ae, af int32
	var ag, q, ah, ai, aj, ak, al, j, am, an, ao, r, s, t, ap, aq int32
	var ar, as, at, au, av, u, aw, ax, v, ay, k, e, d, az, w, x int32
	var aA, aB, aC, y, z, aD, aE, A, l, B, n, f, aF, C, D, aG int32
	var aH, aI, aJ, aK, E, aL, aM, F, G, aN, aO, aP, aQ, aR, aS, aT int32
	var H, aU, aV, aW, g, o, aX, I, J, aY, aZ, K, a0, a1, a2, a3 int32
	var a4, a5, a6, L, a7, a8, a9, N, ba, O, bb, h, bc, bd, be, bf int32
	var bg, bh, bi, bj, p, bk, bl, bm, P, bn, Q, bo, bp, bq, br, bs int32
	var bt, R, bu, bv, bw, bx, by int32
	c = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	i = l0
e:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto f
	}
	q = 0
g:
	if base.B2i32(Z == 0)|base.B2i32(q == 0) != 0 {
		goto h
	}
	Q = i
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	i = Y
	goto e
k:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + R
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = i
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + R
	m.StepsLeft = b
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto g
h:
	ah = m.G1
	if ah == 2 {
		goto l
	}
	r = c
	s = c
	t = c
m:
	ap = m.G1
	if ap == 2 {
		goto n
	}
	u = c
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	k = r
	e = s
	d = t
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	n = k
	f = e
s:
	aF = m.G1
	C = 0
	if base.B2i32(aF == C)|base.B2i32(u == C) != 0 {
		goto t
	}
	O = n
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
w:
	h = f
a:
	bc = m.G1
	if bc == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = m.G1
	if bn == 1 {
		goto k
	}
	Q = P
	goto i
l:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = ao
	s = am
	t = an
	goto m
y:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	P = 0
	goto b
n:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	u = av
	goto o
p:
	ax = m.G0
	v = ax - 16
	m.G0 = v
	ay = *(*int32)(unsafe.Add(a, _consts[65]))
	k = ay
	e = 18720252
	d = v
	goto q
r:
	if k != 0 {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	if aA == aC {
		h = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	if y != 0 {
		goto z
	}
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	aD = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	A = aE
A:
	l = A + 300
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B != 0 {
		h = l
		goto a
	}
	n = B
	f = l
	goto s
z:
	A = y
	goto A
t:
	D = 0
	aG = m.G1
	if aG == 2 {
		goto B
	}
	F = D
	G = c
C:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	H = D
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	g = F
	o = G
G:
	aX = m.G1
	I = 0
	if base.B2i32(aX == I)|base.B2i32(H == I) != 0 {
		goto H
	}
	K = g
I:
	a0 = m.G1
	if a0 == 0 {
		N = K
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		goto y
	}
	O = N
	goto u
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = aL
	G = aM
	goto C
J:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	N = 0
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	H = aT
	goto E
F:
	aV = *(*int32)(unsafe.Add(a, _consts[66]))
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	g = aW
	o = aV
	goto G
H:
	J = 1
	m.StepsLeft = b - 1
	aY = Fn5083(m, g, J, o, 16940349)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == J {
		goto J
	}
	K = aY
	goto I
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	goto w
x:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = d + 16
	P = bd
	goto b
j:
	m.StepsLeft = b
	return Q
}
func Fn5205(m *base.Module, l0 int32) int32 {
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
	bf = Fn5086(m, n)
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
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aw
	bm = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn8598(m, bm)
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
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	bq = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	br = Fn8580(m, bq)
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
	W = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bS = Fn8761(m, Z, Q, R, S, T, z, X)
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
	cc = Fn5151(m, C)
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
	cf = *(*int32)(unsafe.Add(a, _consts[68]))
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
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	D = ci
	goto B
C:
	m.StepsLeft = b - 1
	Fn3986(m, D, 16892244, 0)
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
	Fn4096(m, E)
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
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	F = cq
	goto L
M:
	m.StepsLeft = b - 1
	Fn3986(m, F, 16848282, 0)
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
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aV
	aq = aV
	ar = ap
	goto as
at:
	m.StepsLeft = b - 1
	Fn8080(m, aq)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	as = cZ
	goto T
U:
	m.StepsLeft = b - 1
	Fn3986(m, as, 17968032, 0)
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
func Fn5222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aO = Fn5086(m, l)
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
	aV = Fn5091(m, o, p, f)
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
	Fn4460(m, l, A)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	B = a8
	goto y
z:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16861659, 0)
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
	Fn4096(m, C)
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
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	D = bg
	goto I
J:
	m.StepsLeft = b - 1
	Fn3986(m, D, 16848282, 0)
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
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = at
	ab = at
	ac = aa
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn8080(m, ab)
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
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = bP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3986(m, ad, 17968032, 0)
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
func Fn5309(m *base.Module, l0 int32) int32 {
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
	if E == 17968256 {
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
	Fn4012(m, f, 17968256)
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
	Fn9660(m, bP, bQ)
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
	Fn9842(m, am)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = bO
	goto av
am:
	m.StepsLeft = b - 1
	bS = Fn7619(m, H)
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
	bW = *(*int32)(unsafe.Add(a, _consts[69]))
	R = bW
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3986(m, R, 16985425, 0)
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
	cb = Fn5329(m, c)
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
	Fn4013(m, n, 16829731)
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
	ci = *(*int32)(unsafe.Add(a, _consts[70]))
	S = ci
	goto V
W:
	m.StepsLeft = b - 1
	Fn3986(m, S, 16984144, 0)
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
func Fn5415(m *base.Module, l0 int32) {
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
	ap = Fn5639(m, h)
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
func Fn5471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bM, bN, bO, bP, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, A, f, d, aj, aR, H, aS, I, aT, J, K, b2, b3, b4 int32
	var b5, b6, b7, b8, k, b9, ca, aU, aV, cb, cc, L, w, N, cd, aW int32
	var ce, cf, g, cg, ch, O, ci, aX, aY, i, aZ, P, l, ak, cj, ck int32
	var cl, Q, cm, cn, a0, co, n, cp, cq, cr, x, cs, al, ct, cu, cv int32
	var cw, cx, R, cy, cz, cA, cB, B, S, am, T, cC, cD, cE, cF, cG int32
	var cH, cI, U, cJ, a1, cK, cL, V, cM, cN, a2, cO, an, cP, cQ, cR int32
	var a3, cS, ao, ap, aq, cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, a4 int32
	var c2, X, c3, a5, Y, c4, c5, c6, a6, c7, a7, Z, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, c8, bi, C, aa, ab, D, c9, da, ac, y int32
	var bj, z, ar, as, j, bk, db, at, au, dc, bl, av, aw, E, bm, bn int32
	var bo, bp, bq, ax, ay, az, dd, br, F, G, de, bs, df, dg, dh, di int32
	var dj, bt, dk, dl, ad, bu, dm, aA, dn, do, dp, dq, dr, ds, dt, du int32
	var bv, dv, dw, aB, dx, bw, dy, dz, aC, dA, dB, dC, dD, dE, dF, bx int32
	var dG, dH, dI, by, dJ, aD, dK, bz, dL, aE, ae, dM, bA, dN, dO, dP int32
	var dQ, dR, bB, dS, dT, af, bC, dU, aF, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, bD, d3, d4, aG, d5, bE, d6, d7, aH, d8, d9, ea, eb, ec, ed int32
	var bF, ee, ef, eg, bG, eh, aI, ei, ej, ek, el, em, en, eo, ep, ag int32
	var eq, er, es, et, aJ, aK, aL, aM, eu, ev, ew, ex, ey, ez, eA, aN int32
	var eB, eC, aO, eD, eE, ah, aP, eF, bH, bI, eG, eH, aQ, eI, bJ, eJ int32
	var eK, bK, bL, eL, eM, eN, eO, eP, eQ, ai, eR, eS, eT, eU, eV, o int32
	var p, q, r, s, t, u, v, eW, eX, eY, eZ, e0, e1, e, e2, e3 int32
	var e4 int32
	h = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	A = l0
	f = l1
	d = l2
	aj = h
	aR = h
	H = h
	aS = h
	I = h
	aT = h
	J = h
	K = h
l:
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	k = h
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	L = aR
	w = aS
	N = aT
p:
	cd = m.G1
	aW = 0
	if base.B2i32(cd == aW)|base.B2i32(k == aW) != 0 {
		goto q
	}
	g = L
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	O = aj
t:
	ci = m.G1
	if ci == 0 {
		goto u
	}
	aX = O
	aY = J
v:
	i = aX
	aZ = H
	P = I
	l = aY
	ak = K
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto x
	}
	Q = aZ
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	n = Q
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	x = ak
C:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	X = P
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	Y = X
G:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	a6 = n
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ba = i
	bb = a6
	bc = l
K:
	bd = ba
	be = bb
	bf = Y
	bg = bc
	bh = x
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	bi = bd
	C = be
	aa = bf
	ab = bg
	D = bh
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	G = bi
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
	aD = f
R:
	dK = m.G1
	if dK == 0 {
		goto S
	}
	aE = aD
	ae = g
T:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
	aI = aE
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
X:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 6) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 44
	bQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = bR
	f = b1
	d = bS
	aj = bT
	aR = bU
	H = bV
	aS = bW
	I = b0
	aT = bX
	J = bY
	K = bZ
	goto l
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = v
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 44
	m.StepsLeft = b
	return 0
m:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	k = b8
	goto n
o:
	ca = m.G0
	aU = ca - 16
	m.G0 = aU
	aV = f + 4
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	w = aU
	N = aV
	goto p
q:
	m.StepsLeft = b - 1
	ce = Fn5605(m, A, L, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		o = f
		p = aj
		q = L
		r = H
		s = I
		t = J
		u = K
		v = 0
		goto a
	}
	g = ce
	goto r
s:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	O = base.B2i32(uint32(ch) < 2)
	goto t
u:
	if O != 0 {
		bd = O
		be = H
		bf = I
		bg = J
		bh = K
		goto L
	}
	aX = 4
	aY = 1
	goto v
x:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	cl = *(*int32)(unsafe.Add(a, uint32(i+ck)))
	Q = cl
	goto y
z:
	m.StepsLeft = b - 1
	cn = Fn5605(m, A, Q, d)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	co = m.G1
	if co == a0 {
		o = f
		p = i
		q = g
		r = Q
		s = P
		t = l
		u = ak
		v = a0
		goto a
	}
	n = cn
	goto A
B:
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+i)))
	x = cr
	goto C
D:
	al = 0
	ct = m.G1
	if ct == 2 {
		goto ab
	}
	B = g
	S = n
	am = al
	T = al
ac:
	cC = m.G1
	if cC == 2 {
		goto ad
	}
	U = al
ae:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(U == a1) != 0 {
		goto af
	}
	V = am
ag:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	an = T
ai:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(U == 2) != 0 {
		goto aj
	}
	a3 = B
ak:
	cS = m.G1
	if cS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		o = f
		p = i
		q = g
		r = n
		s = P
		t = l
		u = x
		v = 2
		goto a
	}
	X = a4
	goto E
ab:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	B = cy
	S = cB
	am = cz
	T = cA
	goto ac
c:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ap
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	a4 = 0
	goto e
ad:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	U = cI
	goto ae
af:
	m.StepsLeft = b - 1
	cK = Fn3561(m, B)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ao = am
		ap = T
		aq = 0
		goto c
	}
	V = cK
	goto ag
ah:
	m.StepsLeft = b - 1
	cN = Fn3561(m, S)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cO = m.G1
	if cO == a2 {
		ao = V
		ap = T
		aq = a2
		goto c
	}
	an = cN
	goto ai
aj:
	m.StepsLeft = b - 1
	cQ = Fn3594(m, B, S, V, an)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ao = V
		ap = an
		aq = 2
		goto c
	}
	a3 = cQ
	goto ak
al:
	a4 = a3
	goto e
F:
	a5 = base.B2i32(X == 0)
	if X == 0 {
		bi = i
		C = n
		aa = a5
		ab = l
		D = x
		goto N
	}
	Y = a5
	goto G
H:
	m.StepsLeft = b - 1
	c5 = Fn7626(m, g, n)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		o = f
		p = i
		q = g
		r = n
		s = Y
		t = l
		u = x
		v = 3
		goto a
	}
	a6 = c5
	goto I
J:
	a7 = i + 4
	Z = l + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = base.B2i32(uint32(Z) < uint32(a8))
	if uint32(Z) < uint32(a8) {
		i = a7
		aZ = a9
		P = Y
		l = Z
		ak = x
		goto w
	}
	ba = a7
	bb = a9
	bc = Z
	goto K
M:
	m.G0 = w + 16
	m.StepsLeft = b
	return g
O:
	da = m.G0
	ac = da - 16
	m.G0 = ac
	y = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bj = 8
	z = *(*int32)(unsafe.Add(a, uint32(D+bj)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+60)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+bj)))
	j = *(*int32)(unsafe.Add(a, uint32(d+112)))
	bk = as + j<<2
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(db) <= uint32(z) {
		goto am
	}
	bp = j - 8
	if uint32(bp) <= uint32(j) {
		goto an
	}
	bq = 0
ao:
	ax = bk - 4
	ay = j
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay) <= uint32(bq) {
		goto d
	}
	az = ay - 1
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(z) < uint32(dd) {
		ax = ax - 4
		ay = az
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = az
	F = az + y
b:
	m.G0 = ac + 16
	G = F
	goto P
d:
	m.StepsLeft = b - 1
	Fn9241(m, ac+8, ar, z, y)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = br - y
	F = br
	goto b
am:
	at = j + 1
	au = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(at) < uint32(au) {
		goto aq
	}
ar:
	F = j + y
	goto b
as:
	bl = j + 9
	if uint32(bl) < uint32(au) {
		goto at
	}
	av = au
au:
	if uint32(av) <= uint32(at) {
		goto d
	}
	aw = j<<2 + as + 4
	E = j
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(z) < uint32(bm) {
		goto aw
	}
	if bm == z {
		goto ax
	}
	bo = E + 1
	if av-1 != bo {
		aw = aw + 4
		E = bo
		goto av
	}
	goto d
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(as+at<<2)))
	if uint32(dc) <= uint32(z) {
		goto as
	}
	goto ar
at:
	av = bl
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = E
	F = E + y
	goto b
ax:
	bn = E + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bn
	F = bn + y
	goto b
an:
	bq = bp
	goto ao
Q:
	bs = 0
	df = m.G1
	if df == 2 {
		goto ay
	}
	ad = g
	bu = bs
az:
	dm = m.G1
	if dm != 0 {
		goto aA
	}
	aA = 0
aB:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aC
	}
	bv = bs
aD:
	if base.B2i32(dn == 0)|base.B2i32(bv == 0) != 0 {
		goto aE
	}
	aB = ad
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		o = f
		p = G
		q = g
		r = C
		s = aa
		t = ab
		u = D
		v = 4
		goto a
	}
	aD = by
	goto R
aH:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aA
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	by = 0
	goto f
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(bt)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ad = dk
	bu = dl
	goto az
aA:
	aA = bu
	goto aB
aC:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bv = du
	goto aD
aE:
	m.StepsLeft = b - 1
	dv = Fn3561(m, ad)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aH
	}
	aB = dv
	goto aF
aG:
	if aB < 0 {
		aC = aA
		goto g
	}
	bw = aB & 16777215
	dy = *(*int32)(unsafe.Add(a, _consts[71]))
	if dy <= bw {
		aC = 0
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bw<<4)+uint32(_consts[72])))
	aC = dz
g:
	by = aC
	goto f
S:
	bz = aD + 4
	dL = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = bz
	ae = dL
	goto T
U:
	bA = 0
	dN = m.G1
	if dN == 2 {
		goto aI
	}
	af = C
	bC = bA
aJ:
	dU = m.G1
	if dU != 0 {
		goto aK
	}
	aF = 0
aL:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aM
	}
	bD = bA
aN:
	if base.B2i32(dV == 0)|base.B2i32(bD == 0) != 0 {
		goto aO
	}
	aG = af
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		o = aE
		p = G
		q = ae
		r = C
		s = aa
		t = ab
		u = D
		v = 5
		goto a
	}
	aI = bG
	goto V
aR:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bG = 0
	goto h
aI:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	dT = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	af = dS
	bC = dT
	goto aJ
aK:
	aF = bC
	goto aL
aM:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bD = d2
	goto aN
aO:
	m.StepsLeft = b - 1
	d3 = Fn3561(m, af)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aR
	}
	aG = d3
	goto aP
aQ:
	if aG < 0 {
		aH = aF
		goto i
	}
	bE = aG & 16777215
	d6 = *(*int32)(unsafe.Add(a, _consts[71]))
	if d6 <= bE {
		aH = 0
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bE<<4)+uint32(_consts[72])))
	aH = d7
i:
	bG = aH
	goto h
W:
	ej = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto X
Y:
	el = m.G1
	if el == 2 {
		goto aS
	}
	aJ = A
	aK = G
	aL = 16962112
	aM = w
aT:
	eu = m.G1
	if eu == 2 {
		goto aU
	}
	aN = 0
aV:
	eB = m.G1
	if eB == 0 {
		goto aW
	}
	ah = aJ
	aP = aM
aX:
	eF = m.G1
	bH = 0
	if base.B2i32(eF == bH)|base.B2i32(aN == bH) != 0 {
		goto aY
	}
	aQ = ah
aZ:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aN == 1) != 0 {
		goto a0
	}
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
a3:
	eU = m.G1
	if eU == 1 {
		o = aI
		p = G
		q = ae
		r = C
		s = aa
		t = ab
		u = D
		v = 6
		goto a
	}
	goto Z
aS:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aJ = eq
	aK = er
	aL = es
	aM = et
	goto aT
j:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bK
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aP
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
	goto a3
aU:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aN = eA
	goto aV
aW:
	eC = m.G0
	aO = eC - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aM
	m.StepsLeft = b - 1
	eD = Fn5660(m, aJ)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ah = eD
	aP = eE
	goto aX
aY:
	bI = 0
	m.StepsLeft = b - 1
	eG = Fn3985(m, 2, ah, aK, -1, bI, aL, aP)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bK = ah
		bL = bI
		goto j
	}
	aQ = eG
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4115(m, aQ)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eJ = m.G1
	if eJ == bJ {
		bK = aQ
		bL = bJ
		goto j
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bE, bF, bG, bH, bI, f, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, d, i, j, c, V, t, aB, aC, aD, aE, bT, bU, bV, bW, bX int32
	var bY, bZ, aF, b0, b1, aG, W, h, n, b2, aH, aI, b3, aJ, aK, aL int32
	var aM, aN, X, o, Y, u, aO, Z, aP, aQ, y, z, aR, aS, b4, aT int32
	var aa, aU, aV, aW, ab, b5, aX, ac, aY, aZ, a0, a1, ad, p, ae, v int32
	var a2, af, a3, a4, A, B, a5, a6, b6, a7, k, b7, a8, ag, C, ah int32
	var ai, aj, D, a9, E, F, ba, ak, G, al, am, an, H, bb, I, J int32
	var ao, bc, K, ap, q, bd, w, be, L, bf, b8, bg, bh, b9, ca, bi int32
	var cb, N, aq, cc, bj, ar, cd, ce, cf, cg, ch, as, ci, cj, ck, O int32
	var bk, bl, cl, cm, cn, co, cp, cq, cr, bm, cs, bn, P, l, ct, bo int32
	var at, au, av, cu, bp, cv, cw, Q, cx, cy, bq, br, bs, cz, bt, cA int32
	var bu, cB, cC, cD, cE, cF, cG, aw, cH, cI, cJ, bv, cK, R, cL, S int32
	var cM, bw, bx, ax, r, ay, x, by, az, bz, bA, T, U, bB, bC, cN int32
	var aA, cO, bD, e, cP, cQ, cR, cS, cT, cU, cV, g, cW, cX, cY int32
	s = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = l0
	i = l1
	j = l2
	c = l3
	V = l4
	t = l5
	aB = s
	aC = s
	aD = s
	aE = s
k:
	bT = m.G1
	if bT == 2 {
		goto l
	}
	aF = s
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	W = aC
	h = aD
	n = aE
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	bc = i
	K = j
	ap = V
	q = aB
	bd = W
q:
	w = bc
	be = c
	L = bd
	bf = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	N = be
	aq = bf
t:
	cc = m.G1
	bj = 0
	if base.B2i32(cc == bj)|base.B2i32(aF == bj) != 0 {
		goto u
	}
	R = N
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	e = aq
a:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bJ
	i = bS
	j = bK
	c = bL
	V = bM
	t = bN
	aB = bO
	aC = bP
	aD = bQ
	aE = bR
	goto k
y:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 40
	m.StepsLeft = b
	return 0
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aF = bZ
	goto m
n:
	b1 = m.G0
	aG = b1 - 16
	m.G0 = aG
	W = base.B2i32(i < c+1)
	h = 0
	n = aG
	goto o
p:
	if W != 0 {
		e = h
		goto a
	}
	aH = 46
	m.StepsLeft = b - 1
	aI = Fn9827(m, j, aH)
	a = m.M
	b = m.StepsLeft
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if b3 == aH {
		goto z
	}
	aJ = 0
A:
	if aJ != 0 {
		goto B
	}
C:
	if i != 0 {
		goto D
	}
	ab = d + i
E:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aX = b5
	ac = ab
F:
	if aX&255 != 46 {
		e = h
		goto a
	}
	aY = ac - d
	if aY < c {
		e = h
		goto a
	}
	aZ = ac - c
	if c == 0 {
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 == 0 {
		goto H
	}
	a1 = 1
	ad = aZ + a1
	p = j
	ae = c - a1
	v = a0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if v != a2 {
		A = p
		B = v
		goto b
	}
	if a2 == 0 {
		A = p
		B = v
		goto b
	}
	if ae == 0 {
		A = p
		B = v
		goto b
	}
	af = 1
	a3 = p + af
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a4 != 0 {
		ad = ad + af
		p = a3
		ae = ae - af
		v = a4
		goto I
	}
	A = a3
	B = 0
b:
	a5 = A
	a6 = B
J:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a7 = a6 - b6
K:
	if a7 != 0 {
		e = h
		goto a
	}
	k = aY - c
L:
	if 0 < k {
		goto M
	}
N:
	switch V - 114 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
g:
	ao = 0
	bc = ao
	K = t + 12
	ap = t + 20
	q = k - base.B2i32(ao < k)
	bd = ao
	goto q
z:
	aJ = aI
	goto A
B:
	aK = i - c
	aL = aK + d
	if c == 0 {
		goto Q
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM == 0 {
		goto R
	}
	aN = 1
	X = aL + aN
	o = j
	Y = c - aN
	u = aM
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u != aO {
		y = o
		z = u
		goto c
	}
	if aO == 0 {
		y = o
		z = u
		goto c
	}
	if Y == 0 {
		y = o
		z = u
		goto c
	}
	Z = 1
	aP = o + Z
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aQ != 0 {
		X = X + Z
		o = aP
		Y = Y - Z
		u = aQ
		goto S
	}
	y = aP
	z = 0
c:
	aR = y
	aS = z
T:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aT = aS - b4
U:
	if aT == 0 {
		k = aK
		goto L
	}
	goto C
Q:
	aT = 0
	goto U
R:
	aR = j
	aS = 0
	goto T
D:
	aa = i
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = d + aa
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV&254 == 46 {
		aX = aV
		ac = aU
		goto F
	}
	aW = aa - 1
	if aW != 0 {
		aa = aW
		goto V
	}
	ab = d
	goto E
G:
	a7 = 0
	goto K
H:
	a5 = j
	a6 = 0
	goto J
M:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+k-1))))
	if b7 != 47 {
		e = h
		goto a
	}
	goto N
P:
	ba = c + (d + k)
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if G == 0 {
		I = ak
		J = G
		goto d
	}
	if ak != G {
		I = ak
		J = G
		goto d
	}
	al = ba + 1
	am = 16836219
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if H == 0 {
		I = an
		J = H
		goto d
	}
	bb = 1
	if an == H {
		al = al + bb
		am = am + bb
		goto W
	}
	I = an
	J = H
d:
	if J-I != 0 {
		e = h
		goto a
	}
	goto g
O:
	a8 = c + (d + k)
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if C == 0 {
		E = ag
		F = C
		goto e
	}
	if ag != C {
		E = ag
		F = C
		goto e
	}
	ah = a8 + 1
	ai = 16909374
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if D == 0 {
		E = aj
		F = D
		goto e
	}
	a9 = 1
	if aj == D {
		ah = ah + a9
		ai = ai + a9
		goto X
	}
	E = aj
	F = D
e:
	if F-E != 0 {
		e = h
		goto a
	}
	goto g
s:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	bh = bg & 8192
	if bh == 0 {
		goto Y
	}
	if uint32(int32(uint32(bg)>>15)&127) <= uint32(w) {
		goto Z
	}
	bi = K
aa:
	cb = *(*int32)(unsafe.Add(a, uint32(bi+L)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cb
	N = n + 12
	aq = bh
	goto t
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = ca
	goto aa
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if w < b9 {
		goto ab
	}
	e = 0
	goto a
Z:
	e = 0
	goto a
u:
	ar = 0
	cd = m.G1
	if cd == 2 {
		goto ac
	}
	O = N
	bk = ar
	bl = ar
ad:
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	bm = ar
af:
	cs = m.G1
	if cs == 0 {
		goto ag
	}
	P = bk
	l = bl
ah:
	ct = m.G1
	if ct == 0 {
		goto ai
	}
	av = P
aj:
	cu = m.G1
	bp = 0
	if base.B2i32(cu == bp)|base.B2i32(bm == bp) != 0 {
		goto ak
	}
	Q = l
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	bq = av
an:
	br = bq
	bs = Q
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cK = m.G1
	if cK == 1 {
		goto y
	}
	R = bv
	goto v
ac:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	cj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(as)+8))
	O = ci
	bk = ck
	bl = cj
	goto ad
aq:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = O
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	bv = 0
	goto h
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	bm = cr
	goto af
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	P = base.B2i32(bn == 0)
	l = bn
	goto ah
ai:
	if P != 0 {
		au = P
		goto i
	}
	bo = l & 3
	if bo != 0 {
		au = bo
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at&31 == 5 {
		br = at
		bs = l
		goto ao
	}
	au = at
i:
	av = au
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn6087(m, l, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aq
	}
	Q = cv
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	bq = cy
	goto an
ap:
	bt = bs + 16
	if br&8192 != 0 {
		goto ar
	}
	bu = bt
as:
	bv = bu
	goto h
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = cA
	goto as
w:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if q == cM {
		goto at
	}
	bD = R
au:
	w = w + 1
	be = bD
	L = L + 4
	bf = S
	goto r
at:
	if q == 0 {
		e = S
		goto a
	}
	if q == 0 {
		goto av
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bw == 0 {
		goto aw
	}
	bx = 1
	ax = d + bx
	r = R
	ay = q - bx
	x = bw
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if x != by {
		T = r
		U = x
		goto f
	}
	if by == 0 {
		T = r
		U = x
		goto f
	}
	if ay == 0 {
		T = r
		U = x
		goto f
	}
	az = 1
	bz = r + az
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bA != 0 {
		ax = ax + az
		r = bz
		ay = ay - az
		x = bA
		goto ax
	}
	T = bz
	U = 0
f:
	bB = T
	bC = U
ay:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	aA = bC - cN
az:
	cO = base.B2i32(aA == 0)
	if aA == 0 {
		e = S
		goto a
	}
	bD = cO
	goto au
av:
	aA = 0
	goto az
aw:
	bB = R
	bC = 0
	goto ay
x:
	m.G0 = n + 16
	m.StepsLeft = b
	return e
}
func Fn5803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bd, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, d, F, p int32
	var aA, aB, aC, bo, bp, bq, br, bs, bt, bu, i, bv, bw, aD, bx, by int32
	var G, e, j, bz, bA, Y, Z, bB, aE, aF, bC, bD, bE, bF, bG, bH int32
	var bI, aG, bJ, bK, bL, bM, bN, bO, bP, aH, bQ, bR, q, bS, aI, bT int32
	var aJ, bU, bV, aa, bW, aK, bX, bY, bZ, b0, b1, b2, aL, b3, b4, b5 int32
	var b6, b7, aM, b8, H, b9, aN, aO, aP, r, k, ca, s, aQ, l, aR int32
	var I, J, cb, K, cc, cd, ce, cf, cg, t, ch, ci, cj, ck, cl, u int32
	var n, aS, aT, ab, cm, cn, co, cp, cq, cr, cs, L, ct, cu, aU, cv int32
	var cw, ac, f, cx, N, cy, aV, cz, cA, O, cB, cC, P, cD, cE, aW int32
	var cF, ad, cG, cH, cI, ae, af, ag, cJ, aX, cK, cL, cM, ah, ai, aj int32
	var ak, al, cN, cO, cP, cQ, cR, cS, v, cT, cU, cV, aY, cW, cX, c int32
	var g, Q, am, cY, R, cZ, an, w, c0, ao, aZ, c1, c2, ap, a0, c3 int32
	var c4, aq, a1, c5, c6, a2, S, c7, ar, a3, as, at, a4, c8, a5, a6 int32
	var c9, T, U, x, da, db, dc, dd, de, V, W, df, dg, au, av, aw int32
	var ax, dh, a7, a8, a9, ba, di, dj, y, dk, dl, dm, bb, bc, dn, X int32
	var ay, az, do, dp, dq, z, A, B, C, D, dr, ds, dt, du, dv, dw int32
	var o, dx, dy, dz int32
	_ = cK
	E = 0
	bd = m.G1
	if bd == 2 {
		goto n
	}
	d = l0
	F = l1
	p = l2
	aA = E
	aB = E
	aC = E
o:
	bo = m.G1
	if bo == 2 {
		goto p
	}
	i = E
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	G = aA
	e = aB
	j = aC
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	Z = G
u:
	bB = m.G1
	aE = 0
	if base.B2i32(bB == aE)|base.B2i32(i == aE) != 0 {
		goto v
	}
	H = Z
w:
	b9 = m.G1
	if b9 != 0 {
		goto x
	}
	aN = base.B2i32(d != H)
	if d != H {
		c = d
		g = F
		Q = p
		am = aN
		goto y
	}
	aO = aN
	aP = 16861930
z:
	r = aO
	k = aP
e:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	I = d
	J = p
B:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	cX = m.G1
	if cX == 0 {
		au = I
		av = k
		aw = J
		ax = r
		goto f
	}
	c = I
	g = k
	Q = J
	am = r
y:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	T = c
	U = Q
	x = am
F:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	V = T
	W = U
J:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	au = V
	av = g
	aw = W
	ax = x
f:
	dh = m.G1
	if dh == 0 {
		goto M
	}
	a7 = au
	a8 = av
	a9 = aw
	ba = ax
N:
	di = m.G1
	if di == 0 {
		goto O
	}
	ay = a7
	az = a8
P:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	dq = m.G1
	if dq == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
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
	F = bn
	p = bj
	aA = bk
	aB = bl
	aC = bm
	goto o
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = D
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = j
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	m.StepsLeft = b
	return 0
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	i = bu
	goto q
r:
	bw = m.G0
	aD = bw - 32
	m.G0 = aD
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	by = *(*int32)(unsafe.Add(a, _consts[75]))
	G = base.B2i32(by != d)
	e = aD
	j = bx
	goto s
t:
	if G == 0 {
		r = G
		k = 16934202
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[76]))
	Y = base.B2i32(bA != d)
	if Y == 0 {
		r = Y
		k = 16926053
		goto e
	}
	Z = Y
	goto u
v:
	aF = 0
	bC = m.G1
	if bC == 2 {
		goto T
	}
	aG = aF
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	aH = aF
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	q = aG
Y:
	bS = m.G1
	if q != 0 {
		goto Z
	}
	aI = 1
aa:
	if aI != 0 {
		goto ab
	}
	aK = q
ac:
	bX = m.G1
	if bX == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = m.G1
	if b8 == 1 {
		z = d
		A = F
		B = p
		C = Z
		D = 0
		goto a
	}
	H = aM
	goto w
T:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aG = bI
	goto U
ae:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aL
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = q
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + aL
	aM = 0
	goto g
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aH = bP
	goto W
X:
	bR = *(*int32)(unsafe.Add(a, _consts[77]))
	q = bR
	goto Y
Z:
	aI = bS
	goto aa
ab:
	bT = m.G1
	aJ = 0
	if base.B2i32(bT == aJ)|base.B2i32(aH == aJ) != 0 {
		goto af
	}
	aa = q
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
ai:
	aK = aa
	goto ac
af:
	m.StepsLeft = b - 1
	bU = Fn7932(m, 16861930, 8)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ae
	}
	aa = bU
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[77])) = aa
	goto ai
ad:
	aM = aK
	goto g
x:
	aO = H
	aP = F
	goto z
A:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	l = s + 4
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	I = aR
	J = l
	goto B
h:
	switch s {
	case 0:
		l = 18723716
		goto b
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	if s&1 != 0 {
		goto al
	}
	aQ = 18725212
am:
	l = aQ
	goto b
ak:
	l = 18723712
	goto b
aj:
	l = 18723708
	goto b
al:
	aQ = 18723644
	goto am
C:
	K = 0
	cc = m.G1
	if cc == 2 {
		goto an
	}
	u = 16900048
	n = e
	aS = K
	aT = K
	ab = K
ao:
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	L = K
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	ac = aS
	f = aT
as:
	cx = m.G1
	if cx == 0 {
		goto at
	}
	N = ac
au:
	cy = m.G1
	aV = 0
	if base.B2i32(cy == aV)|base.B2i32(L == aV) != 0 {
		goto av
	}
	O = N
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
	P = ab
ay:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(L == 1) != 0 {
		goto az
	}
	ad = n
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
	ae = u
	af = ad
	ag = O
aC:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(L == 2) != 0 {
		goto aD
	}
i:
	cM = m.G1
	if cM == 0 {
		goto aE
	}
j:
	aY = 1
	cW = m.G1
	if cW == aY {
		z = I
		A = k
		B = J
		C = r
		D = aY
		goto a
	}
	goto D
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ch
	n = cl
	aS = ci
	aT = cj
	ab = ck
	goto ao
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = al
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ak
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	goto j
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	L = cs
	goto aq
ar:
	cu = m.G0
	aU = cu - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	cv = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ac = base.B2i32(cw == 2)
	f = aU
	goto as
at:
	if ac != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	N = f + 8
	goto au
av:
	m.StepsLeft = b - 1
	cz = Fn8823(m, N)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ah = u
		ai = n
		aj = N
		ak = ab
		al = 0
		goto c
	}
	O = cz
	goto aw
ax:
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = cC
	goto ay
az:
	m.StepsLeft = b - 1
	cE = Fn3993(m, 0, O, P, u, n)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cF = m.G1
	if cF == aW {
		ah = u
		ai = n
		aj = O
		ak = P
		al = aW
		goto c
	}
	ad = cE
	goto aA
aB:
	cH = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	cI = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = cH
	af = cI
	ag = f + 12
	goto aC
aD:
	aX = 1
	m.StepsLeft = b - 1
	cK = Fn8705(m, ae, af, aX, ag)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aX {
		ah = ae
		ai = af
		aj = ag
		ak = P
		al = 2
		goto c
	}
	goto i
aE:
	m.G0 = f + 16
	goto j
E:
	R = 0
	cZ = m.G0
	an = cZ - 16
	if 174 < uint32(c) {
		goto aF
	}
	w = c
aG:
	if w == 0 {
		ar = R
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(c0) <= uint32(w) {
		ar = R
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	aZ = ao + 20
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if c1&1 == 0 {
		goto aH
	}
	ap = aZ
aI:
	a0 = int32(uint32(w) >> 9)
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(c3) <= uint32(a0) {
		S = R
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(c4+a0<<2)))
	if aq == 0 {
		S = R
		goto l
	}
	a1 = aq + 20
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if c5&1 != 0 {
		goto aJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = c6
aK:
	S = a2 + w&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = an + 12
	if S == 0 {
		goto aL
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	ar = c7
k:
	a3 = ar
aM:
	if a3 == 0 {
		au = c
		av = g
		aw = Q
		ax = am
		goto f
	}
	as = Q + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		a7 = c
		a8 = g
		a9 = as
		ba = at
		goto N
	}
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at - a4
	if c&a4 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	c8 = Fn7938(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = c8
aO:
	a6 = j + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	T = a5
	U = a6
	x = c9
	goto F
aF:
	w = int32(uint32(c) >> 4)
	goto aG
aH:
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ap = c2
	goto aI
aJ:
	a2 = a1
	goto aK
aL:
	a3 = 0
	goto aM
aN:
	a5 = c<<8 | 14
	goto aO
G:
	m.StepsLeft = b - 1
	Fn5784(m, T, x)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		z = T
		A = g
		B = U
		C = x
		D = 2
		goto a
	}
	goto H
I:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	de = *(*int32)(unsafe.Add(a, uint32(j+8)))
	V = dd
	W = de
	goto J
K:
	m.StepsLeft = b - 1
	Fn5772(m, g, V, W)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		z = V
		A = g
		B = W
		C = x
		D = 3
		goto a
	}
	goto L
M:
	m.G0 = e + 32
	m.StepsLeft = b
	return 0
O:
	dj = *(*int32)(unsafe.Add(a, _consts[80]))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y == 0 {
		goto m
	}
	if y&3 != 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y+4)))
	X = dk
d:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	ay = dj
	az = e + 16
	goto P
m:
	switch y {
	case 0:
		bc = 18723716
		goto aP
	default:
	case 2:
		goto aQ
	case 6:
		goto aR
	}
	if y&1 != 0 {
		goto aS
	}
	bb = 18725212
aT:
	bc = bb
aP:
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	X = dn
	goto d
aR:
	dm = *(*int32)(unsafe.Add(a, _consts[81]))
	X = dm
	goto d
aQ:
	dl = *(*int32)(unsafe.Add(a, _consts[82]))
	X = dl
	goto d
aS:
	bb = 18723644
	goto aT
Q:
	m.StepsLeft = b - 1
	Fn3986(m, ay, 16833374, az)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = ay
		A = az
		B = a9
		C = ba
		D = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bo, bp, bq, br, bs, v, bt, bu, bv, bw, w, x, aB, aC, bx int32
	var by, bz, bA, bB, bC, bD, f, bE, bF, aD, J, c, bG, aE, aF, K int32
	var L, ae, af, bH, aG, ag, bI, bJ, bK, bL, bM, ah, bN, bO, bP, y int32
	var aH, aI, bQ, bR, bS, bT, bU, bV, bW, aJ, bX, aK, bY, N, O, bZ int32
	var aL, ai, b0, b1, j, b2, aj, aM, b3, aN, aO, b4, b5, b6, b7, b8 int32
	var b9, ak, ca, cb, cc, aP, cd, al, ce, k, d, aQ, cf, z, cg, ch int32
	var s, ci, P, cj, am, ck, cl, cm, cn, co, an, cp, cq, cr, A, aR int32
	var aS, cs, ct, cu, cv, cw, cx, cy, aT, cz, aU, cA, Q, R, cB, aV int32
	var ao, cC, cD, l, cE, ap, aW, cF, aX, aY, cG, cH, cI, cJ, cK, cL int32
	var aq, cM, cN, cO, aZ, a0, cP, S, cQ, cR, cS, ar, cT, T, as, cU int32
	var a1, cV, U, B, cW, at, cX, cY, cZ, c0, c1, t, c2, c3, c4, c5 int32
	var c6, c7, au, V, W, X, a2, a3, c8, c9, da, db, dc, dd, de, av int32
	var df, dg, aw, a4, dh, di, dj, Y, Z, ax, dk, a5, a6, dl, dm, g int32
	var dn, do, a7, aa, ab, ay, dp, a8, a9, ba, dq, bb, bc, bd, be, dr int32
	var bf, ds, dt, bg, bh, bi, bj, du, dv, dw, dx, dy, dz, u, dA, dB int32
	var dC, bk, dD, e, dE, dF, bl, az, dG, dH, dI, C, D, E, dJ, ac int32
	var F, dK, dL, dM, dN, dO, aA, dP, bm, dQ, dR, bn, h, dS, n, o int32
	var p, q, dT, dU, dV, dW, dX, dY, G, dZ, d0, d1 int32
	var d2, i, d3, H, I, r float64
	ad = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	w = l0
	x = l1
	aB = ad
	aC = ad
	i = float64(0)
j:
	bx = m.G1
	if bx == 2 {
		goto k
	}
	f = ad
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	J = aB
	c = aC
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	L = w
	ae = x
	af = J
p:
	bH = m.G1
	aG = 0
	if base.B2i32(bH == aG)|base.B2i32(f == aG) != 0 {
		goto q
	}
	al = ae
r:
	ce = m.G1
	if ce == 0 {
		h = al
		goto a
	}
	k = L
	d = al
	aQ = af
s:
	cf = m.G1
	if cf != 0 {
		goto t
	}
	z = base.B2i32(d == 0)
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	s = z
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	P = k
y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	S = P
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ar = d
C:
	cT = m.G1
	if cT == 0 {
		h = ar
		goto a
	}
	T = S
	as = ar
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	U = as
	B = s
	H = i
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	e = U
H:
	dE = m.G1
	if dE == 0 {
		goto I
	}
	az = T
J:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	dI = m.G1
	if dI == 0 {
		h = e
		goto a
	}
	C = az
	D = e
	E = B
	I = H
c:
	dJ = m.G1
	if dJ == 0 {
		goto M
	}
	ac = C
	F = D
N:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	dM = m.G1
	if dM == 0 {
		goto Q
	}
	aA = ac
R:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	bn = F
T:
	h = bn
a:
	dS = m.G1
	if dS == 0 {
		goto U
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
	v = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d2 = *(*float64)(unsafe.Add(a, uint32(v)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = bt
	x = bw
	aB = bu
	aC = bv
	i = d2
	goto j
b:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = q
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = r
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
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
	f = bD
	goto l
m:
	bF = m.G0
	aD = bF - 16
	m.G0 = aD
	J = base.B2i32(x&1 == 0)
	c = aD
	goto n
o:
	if J != 0 {
		k = w
		d = x
		aQ = J
		goto s
	}
	aE = x - 1
	aF = base.B2i32(0 < aE)
	K = w - aE
	if aF == base.B2i32(K < w) {
		h = K
		goto a
	}
	L = K>>1 ^ -2147483648
	ae = K
	af = aF
	goto p
q:
	ag = 0
	bI = m.G1
	if bI == 2 {
		goto V
	}
	y = L
	aH = ag
	aI = ag
W:
	bQ = m.G1
	if bQ == 2 {
		goto X
	}
	aJ = ag
Y:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
	N = aH
	O = aI
aa:
	bZ = m.G1
	aL = 0
	if base.B2i32(bZ == aL)|base.B2i32(aJ == aL) != 0 {
		goto ab
	}
	j = N
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		n = L
		o = ae
		p = af
		r = i
		q = 0
		goto b
	}
	al = aP
	goto r
V:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	bO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	y = bN
	aH = bO
	aI = bP
	goto W
ae:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = y
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = O
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aP = 0
	goto e
X:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aJ = bW
	goto Y
Z:
	aK = y >> 31
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	N = bY
	O = aK ^ y - aK
	goto aa
ab:
	ai = 1
	m.StepsLeft = b - 1
	b0 = Fn3245(m, N, ai, ai)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == ai {
		goto ae
	}
	j = b0
	goto ac
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj&16384 != 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = O
	aN = aj
	aO = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aO
	if y < 0 {
		goto ah
	}
ai:
	aP = j
	goto e
af:
	aM = aj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	aN = aM
	aO = O
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(j))) = aN & -8193
	goto ai
t:
	z = aQ
	goto u
v:
	if z != 0 {
		C = k
		D = d
		E = z
		I = i
		goto c
	}
	if d&2 != 0 {
		C = k
		D = d
		E = z
		I = i
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	s = ch&31 - 4
	goto w
x:
	switch s {
	case 0:
		T = k
		as = d
		goto D
	default:
		C = k
		D = d
		E = s
		I = i
		goto c
	case 6:
	}
	P = k >> 1
	goto y
z:
	am = 0
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	A = P
	aR = am
	aS = am
ak:
	cs = m.G1
	if cs == 2 {
		goto al
	}
	aT = am
am:
	cz = m.G1
	if cz == 0 {
		goto an
	}
	Q = aR
	R = aS
ao:
	cB = m.G1
	aV = 0
	if base.B2i32(cB == aV)|base.B2i32(aT == aV) != 0 {
		goto ap
	}
	l = Q
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cP = m.G1
	if cP == a0 {
		n = P
		o = d
		p = s
		r = i
		q = a0
		goto b
	}
	S = aZ
	goto A
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	cq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(an)+8))
	A = cp
	aR = cq
	aS = cr
	goto ak
as:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = R
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	aZ = 0
	goto f
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aT = cy
	goto am
an:
	aU = A >> 31
	cA = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = cA
	R = aU ^ A - aU
	goto ao
ap:
	ao = 1
	m.StepsLeft = b - 1
	cC = Fn3245(m, Q, ao, ao)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == ao {
		goto as
	}
	l = cC
	goto aq
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap&16384 != 0 {
		goto at
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = R
	aX = ap
	aY = 1
au:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aY
	if A < 0 {
		goto av
	}
aw:
	aZ = l
	goto f
at:
	aW = ap&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	aX = aW
	aY = R
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l))) = aX & -8193
	goto aw
B:
	m.StepsLeft = b - 1
	cR = Fn3307(m, S, d)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		n = S
		o = d
		p = s
		r = i
		q = 2
		goto b
	}
	ar = cR
	goto C
E:
	d3 = *(*float64)(unsafe.Add(a, uint32(as+12)))
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	cV = *(*int32)(unsafe.Add(a, _consts[52]))
	U = a1
	B = cV
	H = d3
	goto F
G:
	at = 0
	cX = m.G1
	if cX == 2 {
		goto ax
	}
	au = U
	V = B
	W = 4
	X = 20
	a2 = at
	a3 = at
ay:
	c8 = m.G1
	if c8 == 2 {
		goto az
	}
	av = at
aA:
	df = m.G1
	if df == 0 {
		goto aB
	}
	Y = au
	Z = a2
	ax = a3
aC:
	dk = m.G1
	a5 = 0
	if base.B2i32(dk == a5)|base.B2i32(av == a5) != 0 {
		goto aD
	}
	g = Y
aE:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto aF
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if g&3 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa&31 != 26 {
		goto d
	}
	if aa&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa & -131078
	a9 = aa
	ba = a7
aG:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	bb = a9
	bc = ba
	bd = base.B2i32(dq&64 == 0)
aH:
	if bd != 0 {
		goto aI
	}
	be = 1
aJ:
	if be != 0 {
		goto aK
	}
aL:
	dt = m.G1
	if dt == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		n = T
		o = U
		p = B
		r = H
		q = 3
		goto b
	}
	e = bk
	goto H
ax:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = c2
	V = c7
	W = c3
	X = c4
	a2 = c5
	a3 = c6
	goto ay
h:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bj
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ax
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	bk = 0
	goto g
az:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	av = de
	goto aA
aB:
	dg = m.G0
	aw = dg - 16
	m.G0 = aw
	a4 = 12
	dh = *(*int32)(unsafe.Add(a, uint32(au+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+a4)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+328)))
	Y = dj
	Z = aw
	ax = aw + a4
	goto aC
aD:
	a6 = 1
	m.StepsLeft = b - 1
	dl = Fn4453(m, Y, V, W, a6, X, ax)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == a6 {
		bg = Y
		bh = W
		bi = X
		bj = 0
		goto h
	}
	g = dl
	goto aE
aF:
	bb = W
	bc = X
	bd = V
	goto aH
d:
	ab = int32(uint32(a7-12) >> 2)
	ay = 127
	dp = base.B2i32(uint32(ab) < uint32(ay))
	if uint32(ab) < uint32(ay) {
		goto aN
	}
	a8 = ay
aO:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = a8<<19 | 1610612736
	a9 = dp
	ba = ab
	goto aG
aN:
	a8 = ab
	goto aO
aI:
	be = dn
	goto aJ
aK:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(av == 1) != 0 {
		goto aP
	}
aQ:
	goto aL
aP:
	m.StepsLeft = b - 1
	Fn4454(m, g)
	a = m.M
	b = m.StepsLeft
	bf = 1
	ds = m.G1
	if ds == bf {
		bg = g
		bh = bb
		bi = bc
		bj = bf
		goto h
	}
	goto aQ
aM:
	m.G0 = Z + 16
	bk = g
	goto g
I:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = base.F64_sub(base.F64_convert_i32_s(T>>1), H)
	if e == 0 {
		h = e
		goto a
	}
	if e&3 != 0 {
		h = e
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bl = dF & 8
	if bl != 0 {
		h = e
		goto a
	}
	az = bl
	goto J
K:
	m.StepsLeft = b - 1
	Fn8424(m, e)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		n = az
		o = e
		p = B
		r = H
		q = 4
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ac = c + 12
	F = c + 8
	goto N
O:
	m.StepsLeft = b - 1
	Fn5876(m, ac, F)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		n = ac
		o = F
		p = E
		r = I
		q = 5
		goto b
	}
	goto P
Q:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dO
	goto R
S:
	bm = 1
	m.StepsLeft = b - 1
	dQ = Fn8618(m, aA, 45, bm, c)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == bm {
		n = aA
		o = F
		p = E
		r = I
		q = 6
		goto b
	}
	bn = dQ
	goto T
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
}
func Fn6146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ba, bb, bc, bd, be, p, bf, bg, bh, bi, bj, q, U, aF, V int32
	var W, bk, bl, bm, bn, bo, bp, bq, g, br, bs, t, u, r, bt, aG int32
	var bu, bv, d, bw, bx, e, h, by, bz, bA, bB, bC, bD, bE, v, bF int32
	var bG, bH, bI, w, aH, aI, X, bJ, bK, bL, bM, bN, bO, bP, aJ, bQ int32
	var bR, x, Y, Z, bS, aK, bT, bU, aL, bV, bW, bX, bY, bZ, b0, b1 int32
	var y, b2, b3, b4, aM, aN, b5, aa, b6, ab, b7, z, b8, b9, ca, cb int32
	var cc, A, cd, ce, cf, cg, ac, aO, ad, ae, ch, ci, cj, ck, cl, cm int32
	var cn, B, co, cp, C, D, j, cq, aP, cr, cs, E, ct, aQ, cu, F int32
	var G, cv, cw, aR, cx, H, cy, cz, cA, aS, cB, aT, af, ag, ah, ai int32
	var cC, cD, cE, cF, cG, cH, I, cI, cJ, cK, aU, cL, J, cM, cN, cO int32
	var K, cP, cQ, cR, cS, cT, cU, aj, cV, cW, cX, L, ak, al, cY, cZ int32
	var c0, c1, c2, c3, c4, am, c5, aV, c6, c7, an, c8, aW, c9, da, aX int32
	var aY, db, dc, dd, de, df, dg, ao, dh, di, dj, dk, dl, N, dm, aZ int32
	var dn, do, dp, dq, dr, ap, ds, dt, du, O, i, a0, dv, dw, dx, dy int32
	var dz, dA, dB, P, dC, dD, aq, c, dE, a1, ar, dF, a2, dG, dH, Q int32
	var dI, dJ, dK, R, dL, dM, a3, dN, as, dO, S, at, dP, dQ, dR, a4 int32
	var dS, au, av, aw, dT, dU, dV, dW, dX, dY, ax, dZ, d0, d1, a5, d2 int32
	var ay, d3, d4, d5, d6, d7, d8, az, d9, ea, eb, T, aA, aB, ec, ed int32
	var ee, ef, eg, eh, ei, aC, ej, a6, ek, el, aD, em, a7, en, eo, a8 int32
	var a9, ep, eq, er, es, et, eu, aE, ev, ew, ex, ey, ez, k, l, n int32
	var o, eA, eB, eC, eD, eE, eF, s, eG, eH, eI int32
	f = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	q = l0
	U = l1
	aF = f
	V = f
	W = f
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	g = f
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	u = U
	r = aF
p:
	bt = m.G1
	aG = 0
	if base.B2i32(bt == aG)|base.B2i32(g == aG) != 0 {
		goto q
	}
	d = u
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	e = V
	h = W
t:
	by = m.G1
	if by == 0 {
		goto u
	}
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	aa = d
x:
	b6 = m.G1
	if b6 == 0 {
		goto y
	}
	ab = aa
z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	J = ab
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	K = J
D:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	N = K
d:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	ay = N
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	ez = m.G1
	if ez == 0 {
		goto L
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
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bf
	U = bj
	aF = bg
	V = bh
	W = bi
	goto l
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = q
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = n
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 20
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
	g = bq
	goto n
o:
	bs = m.G0
	t = bs - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = U
	u = t + 12
	r = t
	goto p
q:
	m.StepsLeft = b - 1
	bu = Fn7950(m, u)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		k = u
		l = V
		n = W
		o = 0
		goto a
	}
	d = bu
	goto r
s:
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = bx
	h = base.B2i32(d == 0)
	goto t
u:
	if h != 0 {
		ab = d
		goto z
	}
	if base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) == 0 {
		N = d
		goto d
	}
	goto v
w:
	bA = m.G1
	if bA == 2 {
		goto M
	}
	w = d
	aH = f
	aI = f
	X = q
N:
	bJ = m.G1
	if bJ == 2 {
		goto O
	}
	aJ = f
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
	Y = aH
	Z = aI
R:
	bS = m.G1
	aK = 0
	if base.B2i32(bS == aK)|base.B2i32(aJ == aK) != 0 {
		goto S
	}
	aL = w
T:
	bV = m.G1
	if bV == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	b5 = m.G1
	if b5 == aN {
		k = d
		l = e
		n = h
		o = aN
		goto a
	}
	aa = aM
	goto x
M:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bG
	aH = bI
	aI = bH
	X = bF
	goto N
V:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	aM = 0
	goto e
O:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aJ = bP
	goto P
Q:
	bR = m.G0
	x = bR - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	Y = x + 12
	Z = x
	goto R
S:
	m.StepsLeft = b - 1
	bT = Fn8563(m, X, w, Y)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto V
	}
	aL = bT
	goto T
U:
	m.G0 = Z + 16
	aM = aL
	goto e
y:
	m.G0 = r + 16
	m.StepsLeft = b
	return aa
A:
	z = 0
	b8 = m.G1
	if b8 == 2 {
		goto W
	}
	ac = e
	aO = z
	ad = z
	ae = z
X:
	ch = m.G1
	if ch == 2 {
		goto Y
	}
	B = z
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	D = ac
	j = aO
ab:
	cq = m.G1
	aP = 0
	if base.B2i32(cq == aP)|base.B2i32(B == aP) != 0 {
		goto ac
	}
	E = ad
ad:
	ct = m.G1
	if ct == 0 {
		goto ae
	}
	F = D
	G = ae
af:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(B == 1) != 0 {
		goto ag
	}
	H = F
ah:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(B == 2) != 0 {
		goto ai
	}
	aS = H
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		k = ab
		l = e
		n = h
		o = 2
		goto a
	}
	J = aU
	goto B
W:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = cd
	aO = ce
	ad = cg
	ae = cf
	goto X
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ai
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aU = 0
	goto f
Y:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	B = cn
	goto Z
aa:
	cp = m.G0
	C = cp - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ac
	D = C + 12
	j = C
	goto ab
ac:
	m.StepsLeft = b - 1
	cr = Fn7604(m, D)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		af = D
		ag = ad
		ah = ae
		ai = 0
		goto b
	}
	E = cr
	goto ad
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	F = aQ
	G = cu
	goto af
ag:
	m.StepsLeft = b - 1
	cw = Fn3563(m, F)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cx = m.G1
	if cx == aR {
		af = F
		ag = E
		ah = G
		ai = aR
		goto b
	}
	H = cw
	goto ah
ai:
	m.StepsLeft = b - 1
	cz = Fn7928(m, E, G, H, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		af = H
		ag = E
		ah = G
		ai = 2
		goto b
	}
	aS = cz
	goto aj
ak:
	aT = 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + aT
	m.G0 = j + 16
	aU = base.B2i32(aS == aT)
	goto f
C:
	cN = base.B2i32(J == 0)
	if J == 0 {
		N = cN
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = cO
	goto D
E:
	cQ = m.G1
	if cQ == 2 {
		goto al
	}
	L = 16819966
	ak = q
	al = K
am:
	cY = m.G1
	if cY == 2 {
		goto an
	}
	am = 0
ao:
	c5 = m.G1
	aV = 0
	if base.B2i32(c5 == aV)|base.B2i32(am == aV) != 0 {
		goto ap
	}
	an = L
aq:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(am == 1) != 0 {
		goto ar
	}
as:
	da = m.G1
	if da == 0 {
		goto at
	}
au:
	dk = m.G1
	if dk == 1 {
		k = K
		l = e
		n = h
		o = 3
		goto a
	}
	goto F
al:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	L = cV
	ak = cW
	al = cX
	goto am
g:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aY
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = al
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	goto au
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	am = c4
	goto ao
ap:
	m.StepsLeft = b - 1
	c6 = Fn7531(m, L)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aX = L
		aY = 0
		goto g
	}
	an = c6
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4114(m, an, ak, al)
	a = m.M
	b = m.StepsLeft
	aW = 1
	c9 = m.G1
	if c9 == aW {
		aX = an
		aY = aW
		goto g
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aZ = 0
	dn = m.G1
	if dn == 2 {
		goto av
	}
	O = 17976640
	i = 46
	a0 = aZ
aw:
	dv = m.G1
	if dv == 2 {
		goto ax
	}
	P = aZ
ay:
	dC = m.G1
	if dC == 0 {
		goto az
	}
	c = a0
aA:
	dE = m.G1
	if dE == 0 {
		goto aB
	}
	ar = O
aC:
	dF = m.G1
	a2 = 0
	if base.B2i32(dF == a2)|base.B2i32(P == a2) != 0 {
		goto aD
	}
aE:
	dH = m.G1
	if dH == 0 {
		goto aF
	}
	Q = ar
h:
	dI = m.G1
	if dI == 0 {
		goto aG
	}
	R = Q
aH:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(P == 1) != 0 {
		goto aI
	}
	as = R
aJ:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	S = as
	at = i
aL:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(P == 2) != 0 {
		goto aM
	}
	a4 = S
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		k = N
		l = e
		n = h
		o = 4
		goto a
	}
	ay = a5
	goto I
av:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	dt = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	O = ds
	i = du
	a0 = dt
	goto aw
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aw
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = c
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	a5 = 0
	goto i
ax:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	P = dB
	goto ay
az:
	dD = m.G0
	aq = dD - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 1610612736
	c = aq
	goto aA
aB:
	if O != 0 {
		Q = O
		goto h
	}
	a1 = 17012653
	if i == 0 {
		Q = a1
		goto h
	}
	ar = a1
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4010(m, 16908551, 755, 16820208, 16950909)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		au = ar
		av = i
		aw = 0
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	dJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	dK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dK)
	R = c + 4
	goto aH
aI:
	m.StepsLeft = b - 1
	dM = Fn7522(m, R)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dN = m.G1
	if dN == a3 {
		au = R
		av = i
		aw = a3
		goto c
	}
	as = dM
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	S = c + 4
	at = c + 30
	goto aL
aM:
	m.StepsLeft = b - 1
	dQ = Fn7506(m, 18725168, S, at)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		au = S
		av = at
		aw = 2
		goto c
	}
	a4 = dQ
	goto aN
aO:
	m.G0 = c + 32
	a5 = a4
	goto i
J:
	d4 = m.G1
	if d4 == 2 {
		goto aP
	}
	T = ay
	aA = q
	aB = e
aQ:
	ec = m.G1
	if ec == 2 {
		goto aR
	}
	aC = 0
aS:
	ej = m.G1
	a6 = 0
	if base.B2i32(ej == a6)|base.B2i32(aC == a6) != 0 {
		goto aT
	}
	aD = T
aU:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aC == 1) != 0 {
		goto aV
	}
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
aY:
	ey = m.G1
	if ey == 1 {
		k = ay
		l = e
		n = h
		o = 5
		goto a
	}
	goto K
aP:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	ea = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+8))
	T = d9
	aA = ea
	aB = eb
	goto aQ
j:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = a9
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = a8
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	goto aY
aR:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aC = ei
	goto aS
aT:
	m.StepsLeft = b - 1
	ek = Fn4025(m, T, aA, aB)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		a8 = T
		a9 = 0
		goto j
	}
	aD = ek
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4115(m, aD)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	en = m.G1
	if en == a7 {
		a8 = aD
		a9 = a7
		goto j
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cm, cn, co, cp, cq, z, cr, cs, ct, cu, cv, cw, cx, h, t int32
	var i, g, aY, aZ, a0, cy, cz, cA, cB, cC, cD, cE, A, cF, cG, a1 int32
	var cH, u, j, D, cI, cJ, a2, v, cK, cL, cM, cN, cO, k, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, c, I, ah, O, ai, a3, a4, a5, aj int32
	var cY, cZ, c0, c1, c2, c3, c4, ak, c5, c6, a6, c7, c8, c9, a7, a8 int32
	var da, db, P, Q, al, am, dc, a9, dd, de, ba, df, bb, dg, dh, bc int32
	var di, dj, dk, R, an, ao, ap, dl, dm, bd, dn, be, do, bf, bg, bh int32
	var bi, bj, dp, dq, dr, ds, dt, du, l, dv, dw, dx, dy, dz, dA, w int32
	var dB, dC, dD, dE, dF, n, dG, dH, dI, dJ, dK, dL, dM, dN, dO, d int32
	var J, aq, S, ar, bk, bl, bm, as, dP, dQ, dR, dS, dT, dU, dV, at int32
	var dW, dX, bn, dY, dZ, d0, bo, bp, d1, d2, T, U, au, av, d3, bq int32
	var d4, d5, br, d6, bs, d7, d8, bt, d9, ea, eb, V, aw, ax, ay, ec int32
	var ed, bu, ee, bv, ef, bw, bx, by, bz, bA, eg, eh, ei, ej, ek, el int32
	var o, em, en, eo, bB, ep, eq, er, x, es, et, eu, ev, ew, p, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, e, K, az, W, aA, bC, bD, bE int32
	var aB, eG, eH, eI, eJ, eK, eL, eM, aC, eN, eO, bF, eP, eQ, eR, bG int32
	var bH, eS, eT, X, Y, aD, aE, eU, bI, eV, eW, bJ, eX, bK, eY, eZ int32
	var bL, e0, e1, e2, Z, aF, aG, aH, e3, e4, bM, e5, bN, e6, bO, bP int32
	var bQ, bR, bS, e7, e8, e9, fa, fb, fc, q, fd, fe, ff, fg, fh, fi int32
	var fj, fk, B, fl, aa, fm, aI, bT, bU, aJ, aK, fn, y, fo, fp, fq int32
	var fr, fs, r, ft, fu, fv, fw, fx, fy, fz, fA, fB, f, L, aL, ab int32
	var aM, bV, bW, bX, aN, fC, fD, fE, fF, fG, fH, fI, aO, fJ, fK, bY int32
	var fL, fM, fN, bZ, b0, fO, fP, ac, ad, aP, aQ, fQ, b1, fR, fS, b2 int32
	var fT, b3, fU, fV, b4, fW, fX, fY, ae, aR, aS, aT, fZ, f0, b5, f1 int32
	var b6, f2, b7, b8, b9, ca, cb, f3, f4, f5, f6, f7, f8, s, f9, ga int32
	var gb, gc, af, ag, gd, cc, cd, ge, ce, aU, cf, gf, cg, ch, ci, aV int32
	var aW, aX, gg, gh, gi, cj, gj, gk, ck, cl, gl, E, F, G, H, gm int32
	var gn, gp, gq, gr, gs, C, gt, gu, gv int32
	var gw, gx, gy, gz, gA int64
	N = 0
	cm = m.G1
	if cm == 2 {
		goto l
	}
	h = l0
	t = l1
	i = l2
	g = l3
	aY = N
	aZ = N
	a0 = N
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	A = N
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	u = aY
	j = aZ
	D = a0
q:
	cI = m.G1
	if cI == 0 {
		goto r
	}
s:
	cJ = m.G1
	a2 = 0
	if base.B2i32(cJ == a2)|base.B2i32(A == a2) != 0 {
		goto t
	}
u:
	dz = m.G1
	if dz == 0 {
		goto b
	}
v:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(A == 1) != 0 {
		goto w
	}
x:
	eq = m.G1
	if eq == 0 {
		goto b
	}
y:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(A == 2) != 0 {
		goto z
	}
A:
	fh = m.G1
	if fh == 0 {
		goto b
	}
B:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(A == 3) != 0 {
		goto C
	}
	B = u
D:
	fl = m.G1
	if fl != 0 {
		goto E
	}
	aa = base.B2i32(i == 0)
F:
	fm = m.G1
	if fm == 0 {
		goto G
	}
	aJ = B
	aK = aa
H:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(A == 4) != 0 {
		goto I
	}
J:
	af = aJ
	ag = aK
c:
	gd = m.G1
	if gd == 0 {
		goto K
	}
	cc = af
	cd = ag
L:
	ge = m.G1
	if ge != 0 {
		goto M
	}
	ce = 28
N:
	aU = ce
	cf = cd
O:
	gf = m.G1
	if gf == 0 {
		goto P
	}
	aV = g
	aW = aU
	aX = cf
Q:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(A == 5) != 0 {
		goto R
	}
	cj = h
S:
	gj = m.G1
	if gj == 0 {
		goto T
	}
b:
	gk = m.G1
	if gk != 0 {
		goto U
	}
	ck = t
V:
	cl = ck
W:
	gl = m.G1
	if gl == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 28
	cq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = cr
	t = cx
	i = cs
	g = ct
	aY = cu
	aZ = cv
	a0 = cw
	goto m
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = H
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = D
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 28
	m.StepsLeft = b
	return 0
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	A = cE
	goto o
p:
	cG = m.G0
	a1 = cG - 16
	m.G0 = a1
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 24
	j = int32(uint32(cH)>>8)&127 - 14
	D = a1
	goto q
r:
	switch j {
	case 0, 1:
		cc = u
		cd = j
		goto L
	case 2:
		goto v
	case 3:
		goto y
	default:
		goto B
	case 32:
		aU = u
		cf = j
		goto O
	case 33:
	}
	goto s
t:
	v = 0
	cK = m.G1
	if cK == 2 {
		goto Y
	}
	c = h
	I = v
	ah = 16893347
	O = v
	ai = v
	a3 = v
	a4 = v
	a5 = v
	aj = v
Z:
	cY = m.G1
	if cY == 2 {
		goto aa
	}
	ak = v
ab:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
	P = I
	Q = a3
	al = a4
	am = a5
ad:
	dc = m.G1
	a9 = 0
	if base.B2i32(dc == a9)|base.B2i32(ak == a9) != 0 {
		goto ae
	}
	ba = P
af:
	df = m.G1
	if df == 0 {
		goto ag
	}
	R = c
	an = ba
	ao = ai
	ap = aj
ah:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ak == 1) != 0 {
		goto ai
	}
	be = R
aj:
	do = m.G1
	if do == 0 {
		goto ak
	}
d:
	dy = m.G1
	if dy == 1 {
		E = g
		F = u
		G = j
		H = 0
		goto a
	}
	goto u
Y:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 36
	cO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = cP
	I = cX
	ah = cQ
	O = cR
	ai = cS
	a3 = cT
	a4 = cU
	a5 = cV
	aj = cW
	goto Z
e:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bj
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bi
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 36
	goto d
aa:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ak = c4
	goto ab
ac:
	c6 = m.G0
	a6 = c6 - 16
	m.G0 = a6
	if I != 0 {
		goto al
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a7 = c8 - c9
	a8 = c + 144
am:
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	db = *(*int32)(unsafe.Add(a, uint32(c+180)))
	P = db
	Q = a6
	al = a7
	am = da
	goto ad
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	a7 = c7
	a8 = I + 8
	goto am
ae:
	m.StepsLeft = b - 1
	dd = Fn5025(m, P)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bf = c
		bg = P
		bh = ai
		bi = aj
		bj = 0
		goto e
	}
	ba = dd
	goto af
ag:
	bb = c + 240
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	dh = dg | 4096
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	bc = c + 260
	di = *(*int32)(unsafe.Add(a, uint32(bc)))
	dj = *(*int32)(unsafe.Add(a, uint32(c+152)))
	dk = *(*int32)(unsafe.Add(a, uint32(c+156)))
	R = dk
	an = bc
	ao = di
	ap = dj
	goto ah
ai:
	m.StepsLeft = b - 1
	dm = Fn3985(m, ao, ap, am, al, R, ah, O)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dn = m.G1
	if dn == bd {
		bf = R
		bg = an
		bh = ao
		bi = ap
		bj = bd
		goto e
	}
	be = dm
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(an))) = be
	m.G0 = Q + 16
	goto d
w:
	w = 0
	dB = m.G1
	if dB == 2 {
		goto an
	}
	d = h
	J = w
	aq = 16922740
	S = w
	ar = w
	bk = w
	bl = w
	bm = w
	as = w
ao:
	dP = m.G1
	if dP == 2 {
		goto ap
	}
	at = w
aq:
	dW = m.G1
	if dW == 0 {
		goto ar
	}
	T = J
	U = bk
	au = bl
	av = bm
as:
	d3 = m.G1
	bq = 0
	if base.B2i32(d3 == bq)|base.B2i32(at == bq) != 0 {
		goto at
	}
	br = T
au:
	d6 = m.G1
	if d6 == 0 {
		goto av
	}
	V = d
	aw = br
	ax = ar
	ay = as
aw:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(at == 1) != 0 {
		goto ax
	}
	bv = V
ay:
	ef = m.G1
	if ef == 0 {
		goto az
	}
f:
	bB = 1
	ep = m.G1
	if ep == bB {
		E = g
		F = u
		G = j
		H = bB
		goto a
	}
	goto x
an:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	dH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(n)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = dG
	J = dO
	aq = dH
	S = dI
	ar = dJ
	bk = dK
	bl = dL
	bm = dM
	as = dN
	goto ao
g:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bA
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bz
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 36
	goto f
ap:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	at = dV
	goto aq
ar:
	dX = m.G0
	bn = dX - 16
	m.G0 = bn
	if J != 0 {
		goto aA
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d+40)))
	d0 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bo = dZ - d0
	bp = d + 144
aB:
	d1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d+180)))
	T = d2
	U = bn
	au = bo
	av = d1
	goto as
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bo = dY
	bp = J + 8
	goto aB
at:
	m.StepsLeft = b - 1
	d4 = Fn5025(m, T)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bw = d
		bx = T
		by = ar
		bz = as
		bA = 0
		goto g
	}
	br = d4
	goto au
av:
	bs = d + 240
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	d8 = d7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	bt = d + 260
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	ea = *(*int32)(unsafe.Add(a, uint32(d+152)))
	eb = *(*int32)(unsafe.Add(a, uint32(d+156)))
	V = eb
	aw = bt
	ax = d9
	ay = ea
	goto aw
ax:
	m.StepsLeft = b - 1
	ed = Fn3985(m, ax, ay, av, au, V, aq, S)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ee = m.G1
	if ee == bu {
		bw = V
		bx = aw
		by = ax
		bz = ay
		bA = bu
		goto g
	}
	bv = ed
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv
	m.G0 = U + 16
	goto f
z:
	x = 0
	es = m.G1
	if es == 2 {
		goto aC
	}
	e = h
	K = x
	az = 16913112
	W = x
	aA = x
	bC = x
	bD = x
	bE = x
	aB = x
aD:
	eG = m.G1
	if eG == 2 {
		goto aE
	}
	aC = x
aF:
	eN = m.G1
	if eN == 0 {
		goto aG
	}
	X = K
	Y = bC
	aD = bD
	aE = bE
aH:
	eU = m.G1
	bI = 0
	if base.B2i32(eU == bI)|base.B2i32(aC == bI) != 0 {
		goto aI
	}
	bJ = X
aJ:
	eX = m.G1
	if eX == 0 {
		goto aK
	}
	Z = e
	aF = bJ
	aG = aA
	aH = aB
aL:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aC == 1) != 0 {
		goto aM
	}
	bN = Z
aN:
	e6 = m.G1
	if e6 == 0 {
		goto aO
	}
h:
	fg = m.G1
	if fg == 1 {
		E = g
		F = u
		G = j
		H = 2
		goto a
	}
	goto A
aC:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 36
	ew = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	ey = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = ex
	K = eF
	az = ey
	W = ez
	aA = eA
	bC = eB
	bD = eC
	bE = eD
	aB = eE
	goto aD
i:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bS
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bR
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 36
	goto h
aE:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aC = eM
	goto aF
aG:
	eO = m.G0
	bF = eO - 16
	m.G0 = bF
	if K != 0 {
		goto aP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e+40)))
	eR = *(*int32)(unsafe.Add(a, uint32(e+36)))
	bG = eQ - eR
	bH = e + 144
aQ:
	eS = *(*int32)(unsafe.Add(a, uint32(bH)))
	eT = *(*int32)(unsafe.Add(a, uint32(e+180)))
	X = eT
	Y = bF
	aD = bG
	aE = eS
	goto aH
aP:
	eP = *(*int32)(unsafe.Add(a, uint32(K+12)))
	bG = eP
	bH = K + 8
	goto aQ
aI:
	m.StepsLeft = b - 1
	eV = Fn5025(m, X)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bO = e
		bP = X
		bQ = aA
		bR = aB
		bS = 0
		goto i
	}
	bJ = eV
	goto aJ
aK:
	bK = e + 240
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	eZ = eY | 4096
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(eZ)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	bL = e + 260
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e+152)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e+156)))
	Z = e2
	aF = bL
	aG = e0
	aH = e1
	goto aL
aM:
	m.StepsLeft = b - 1
	e4 = Fn3985(m, aG, aH, aE, aD, Z, az, W)
	a = m.M
	b = m.StepsLeft
	bM = 1
	e5 = m.G1
	if e5 == bM {
		bO = Z
		bP = aF
		bQ = aG
		bR = aH
		bS = bM
		goto i
	}
	bN = e4
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN
	m.G0 = Y + 16
	goto h
C:
	m.StepsLeft = b - 1
	fj = Fn6281(m, h, t)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		E = g
		F = u
		G = j
		H = 3
		goto a
	}
	B = fj
	goto D
E:
	aa = j
	goto F
G:
	if aa != 0 {
		af = B
		ag = aa
		goto c
	}
	aI = base.B2i32(B == 0)
	if B == 0 {
		af = B
		ag = aI
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = base.B2i32(bT&32512 != 20224)
	if bT&32512 != 20224 {
		af = bU
		ag = aI
		goto c
	}
	aJ = bU
	aK = aI
	goto H
I:
	y = 0
	fo = m.G1
	if fo == 2 {
		goto aR
	}
	f = h
	L = y
	aL = 16845296
	ab = y
	aM = y
	bV = y
	bW = y
	bX = y
	aN = y
aS:
	fC = m.G1
	if fC == 2 {
		goto aT
	}
	aO = y
aU:
	fJ = m.G1
	if fJ == 0 {
		goto aV
	}
	ac = L
	ad = bV
	aP = bW
	aQ = bX
aW:
	fQ = m.G1
	b1 = 0
	if base.B2i32(fQ == b1)|base.B2i32(aO == b1) != 0 {
		goto aX
	}
	b2 = ac
aY:
	fT = m.G1
	if fT == 0 {
		goto aZ
	}
	ae = f
	aR = b2
	aS = aM
	aT = aN
a0:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aO == 1) != 0 {
		goto a1
	}
	b6 = ae
a2:
	f2 = m.G1
	if f2 == 0 {
		goto a3
	}
j:
	gc = m.G1
	if gc == 1 {
		E = g
		F = aJ
		G = aK
		H = 4
		goto a
	}
	goto J
aR:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 36
	fs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	fu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = ft
	L = fB
	aL = fu
	ab = fv
	aM = fw
	bV = fx
	bW = fy
	bX = fz
	aN = fA
	goto aS
k:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cb
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = ca
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 36
	goto j
aT:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aO = fI
	goto aU
aV:
	fK = m.G0
	bY = fK - 16
	m.G0 = bY
	if L != 0 {
		goto a4
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f+40)))
	fN = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bZ = fM - fN
	b0 = f + 144
a5:
	fO = *(*int32)(unsafe.Add(a, uint32(b0)))
	fP = *(*int32)(unsafe.Add(a, uint32(f+180)))
	ac = fP
	ad = bY
	aP = bZ
	aQ = fO
	goto aW
a4:
	fL = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bZ = fL
	b0 = L + 8
	goto a5
aX:
	m.StepsLeft = b - 1
	fR = Fn5025(m, ac)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		b7 = f
		b8 = ac
		b9 = aM
		ca = aN
		cb = 0
		goto k
	}
	b2 = fR
	goto aY
aZ:
	b3 = f + 240
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	fV = fU | 4096
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(fV)
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	b4 = f + 260
	fW = *(*int32)(unsafe.Add(a, uint32(b4)))
	fX = *(*int32)(unsafe.Add(a, uint32(f+152)))
	fY = *(*int32)(unsafe.Add(a, uint32(f+156)))
	ae = fY
	aR = b4
	aS = fW
	aT = fX
	goto a0
a1:
	m.StepsLeft = b - 1
	f0 = Fn3985(m, aS, aT, aQ, aP, ae, aL, ab)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	f1 = m.G1
	if f1 == b5 {
		b7 = ae
		b8 = aR
		b9 = aS
		ca = aT
		cb = b5
		goto k
	}
	b6 = f0
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b6
	m.G0 = ad + 16
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = t
	gw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = gx
	cl = i
	goto W
M:
	ce = cc
	goto N
P:
	cg = g + 8
	gy = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = gy
	ch = t + aU
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	gz = *(*int64)(unsafe.Add(a, uint32(ci+4)))
	*(*int64)(unsafe.Add(a, uint32(D))) = gz
	aV = cg
	aW = ch
	aX = ci
	goto Q
R:
	m.StepsLeft = b - 1
	gh = Fn6300(m, h, aX, i, D)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		E = aV
		F = aW
		G = aX
		H = 5
		goto a
	}
	cj = gh
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cj
	gA = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(t+12))) = gA
	goto b
U:
	ck = i
	goto V
X:
	m.G0 = D + 16
	m.StepsLeft = b
	return cl
}
func Fn6380(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, b, y int32
	var ac, ad, ae, af, K, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, z int32
	var ag, ah, L, N, O, i, j, aY, P, ai, A, Q, aj, B, R, aZ int32
	var C, l, S, d, T, a0, a1, ak, al, D, k, E, a2, am, an, ao int32
	var n, o, p, F, a3, a4, G, a5, ap, U, a6, a7, a8, aq, a9, ba int32
	var ar, as, at, V, W, X, bb, au, bc, bd, av, aw, Y, Z, H, q int32
	var I, be, bf, bg, ax, bh, ay, az, aa, bi, r, J, bj, bk, bl, bm int32
	var bn, aA, ab, aB, bo, bp, aC, bq, s, t, u, v, w, x, br, bs int32
	var bt, bu, bv, bw, f, bx, by, bz int32
	g = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	b = l0
	y = l1
	ac = g
	ad = g
	ae = g
	af = g
	K = g
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	h = g
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	C = y
	l = ac
	S = ad
	d = ae
	T = af
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	D = C
	k = l
	E = T
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	n = D
	o = S
	p = E
	F = K
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	G = F
o:
	a5 = m.G1
	ap = 0
	if base.B2i32(a5 == ap)|base.B2i32(h == ap) != 0 {
		goto p
	}
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	as = n
	at = k
s:
	V = as
	W = at
	X = G
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	aw = V
x:
	Y = aw
	Z = W
	H = o
	q = p
	I = X
y:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	r = Y
	J = Z
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
	aA = r
	ab = J
	aB = q
I:
	bo = m.G1
	if bo == 0 {
		goto J
	}
K:
	aC = aB
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	b = aI
	y = aJ
	ac = aK
	ad = aO
	ae = aL
	af = aM
	K = aN
	goto e
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 28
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
	h = aV
	goto g
h:
	aX = m.G0
	z = aX - 32
	m.G0 = z
	ag = b + 40
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = 16
	N = z + 12
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = 2
	i = 0
	j = ah
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(aY)+uint32(_consts[84]))))
	if P == -1 {
		goto N
	}
	if L <= P {
		goto O
	}
	ai = L * i
	A = ai + P
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(L)*base.I64_extend_i32_u(i))>>32) == 0)&base.B2i32(uint32(ai) <= uint32(A)) == 0 {
		goto P
	}
Q:
	Q = j + 1
	if O < 0 {
		i = A
		j = Q
		goto b
	}
	aj = O - 1
	if aj != 0 {
		O = aj
		i = A
		j = Q
		goto b
	}
	B = A
	R = Q
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = R - ah
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = B
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	C = aZ
	l = ag
	S = N
	d = z
	T = B
	goto i
N:
	B = i
	R = j
	goto c
O:
	B = i
	R = j
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	goto Q
j:
	if C != 0 {
		aA = C
		ab = l
		aB = T
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = a1 - 2
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b+184)))
	D = ak
	k = al
	E = base.B2i32(al == 0)
	goto k
l:
	if E != 0 {
		Y = D
		Z = k
		H = S
		q = E
		I = K
		goto y
	}
	am = b + 48
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = D - an
	n = ao
	o = an
	p = am
	F = base.B2i32(ao <= 0)
	goto m
n:
	if F != 0 {
		V = n
		W = k
		X = F
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	G = a4
	goto o
p:
	U = 0
	m.StepsLeft = c - 1
	Fn6363(m, b, k, o, n, G, U, U)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = n
		t = k
		u = o
		v = p
		w = G
		x = U
		goto a
	}
	goto q
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+196))) = a8
	aq = b + 200
	a9 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ar = a9 - ba
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = aq
	at = ar
	goto s
u:
	m.StepsLeft = c - 1
	Fn6199(m, b, 321, 8863)
	a = m.M
	c = m.StepsLeft
	au = 1
	bc = m.G1
	if bc == au {
		s = V
		t = W
		u = o
		v = p
		w = X
		x = au
		goto a
	}
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	aw = av
	goto x
z:
	m.StepsLeft = c - 1
	Fn6200(m, b, 321, 8866)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = Y
		t = Z
		u = H
		v = q
		w = I
		x = 2
		goto a
	}
	goto A
B:
	ax = b + 40
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bh + 2
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	aa = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ay - aa
	bi = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bi - aa
	r = d + 16
	J = aa
	goto C
D:
	m.StepsLeft = c - 1
	Fn6212(m, b, r, 16875377)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = r
		t = J
		u = H
		v = q
		w = I
		x = 3
		goto a
	}
	goto E
F:
	m.StepsLeft = c - 1
	Fn6200(m, b, 321, 8126)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = r
		t = J
		u = H
		v = q
		w = I
		x = 4
		goto a
	}
	goto G
H:
	aC = 0
	goto L
J:
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + bp
	goto K
M:
	m.G0 = d + 32
	m.StepsLeft = c
	return aC
}
func Fn6573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bq, br, bs, bt, bu, K, bv, bw, bx, by, aI, h, L, N, bz int32
	var bA, bB, bC, bD, bE, bF, l, bG, O, bH, bI, aJ, bJ, bK, aK, d int32
	var bL, bM, bN, bO, bP, bQ, ao, bR, bS, bT, ap, aL, P, bU, bV, bW int32
	var bX, bY, bZ, b0, aq, b1, b2, n, b3, Q, ar, b4, aM, r, b5, b6 int32
	var b7, b8, b9, s, ca, cb, cc, cd, ce, R, aN, aO, S, aP, cf, cg int32
	var ch, ci, cj, ck, cl, t, cm, cn, as, aQ, aR, co, cp, aS, aT, cq int32
	var T, U, V, cr, aU, cs, ct, i, cu, cv, aV, cw, j, cx, aW, aX int32
	var aY, aZ, cy, at, a0, W, cz, cA, cB, cC, cD, X, Y, Z, aa, cE int32
	var cF, cG, cH, cI, cJ, u, cK, cL, cM, a1, cN, au, cO, av, cP, a2 int32
	var cQ, cR, a3, a4, a5, cS, cT, cU, cV, cW, cX, aw, cY, cZ, c0, a6 int32
	var c1, e, c2, c3, v, w, c4, c5, ax, c6, c7, c8, c9, da, ay, db int32
	var dc, dd, x, a7, a8, de, df, dg, dh, di, dj, dk, a9, dl, ba, dm int32
	var ab, ac, dn, bb, az, do, dp, k, dq, aA, bc, dr, bd, be, ds, dt int32
	var du, dv, dw, dx, aB, dy, dz, dA, bf, dB, bg, bh, ad, dC, aC, dD int32
	var dE, dF, dG, dH, y, dI, dJ, dK, dL, dM, c, z, f, bi, o, dN int32
	var dO, dP, dQ, dR, dS, dT, A, dU, B, dV, dW, aD, aE, dX, bj, dY int32
	var dZ, p, d0, bk, d1, g, C, d2, d3, d4, bl, d5, d6, bm, d7, aF int32
	var d8, d9, ae, ea, eb, ec, bn, bo, ed, D, af, ag, ee, ef, eg, ah int32
	var ai, aj, ak, eh, ei, ej, ek, el, em, E, en, eo, ep, al, eq, bp int32
	var er, aG, am, aH, es, et, eu, ev, F, G, H, I, J, ew, ex, ey int32
	var ez, eA, eB, an, eC, eD, eE int32
	_ = d3
	q = 0
	bq = m.G1
	if bq == 2 {
		goto k
	}
	aI = l0
	h = l1
	L = q
	N = q
l:
	bz = m.G1
	if bz == 2 {
		goto m
	}
	l = q
n:
	bG = m.G1
	if bG != 0 {
		goto o
	}
	O = base.B2i32(h&1 == 0)
p:
	bH = m.G1
	if O|bH != 0 {
		goto q
	}
	d = h >> 1
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	e = h
t:
	c2 = m.G1
	if c2 == 0 {
		goto u
	}
	v = L
	w = N
v:
	c4 = m.G1
	if c4|w != 0 {
		goto w
	}
	bh = 1
	ad = d<<(uint(bh)%32) | bh
x:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	bp = ad
z:
	er = m.G1
	if er == 0 {
		goto A
	}
	am = bp
	aH = v
B:
	es = m.G1
	if es == 0 {
		goto C
	}
D:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
e:
	ev = m.G1
	if ev == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aI = bv
	h = by
	L = bw
	N = bx
	goto l
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = J
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(an))) = F
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = I
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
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
	l = bF
	goto n
o:
	O = aI
	goto p
q:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(l == aJ) != 0 {
		goto G
	}
	aK = O
H:
	d = aK
	goto r
G:
	m.StepsLeft = b - 1
	bJ = Fn5894(m, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		F = O
		G = h
		H = L
		I = N
		J = 0
		goto a
	}
	aK = bJ
	goto H
s:
	bM = m.G1
	if bM == 2 {
		goto I
	}
	ap = 3694
	aL = q
	P = d
J:
	bU = m.G1
	if bU == 2 {
		goto K
	}
	aq = q
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	Q = ap
	ar = aL
N:
	b4 = m.G1
	aM = 0
	if base.B2i32(b4 == aM)|base.B2i32(aq == aM) != 0 {
		goto O
	}
	au = Q
P:
	cO = m.G1
	if cO != 0 {
		goto Q
	}
	av = ar + 12
R:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(aq == 1) != 0 {
		goto S
	}
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ao)))
	bS = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bR
	aL = bS
	P = bT
	goto J
g:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a5
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ar
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	a6 = 1
	c1 = m.G1
	if c1 == a6 {
		F = d
		G = h
		H = L
		I = N
		J = a6
		goto a
	}
	e = 0
	goto t
K:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aq = b0
	goto L
M:
	b2 = m.G0
	n = b2 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ap
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 3
	b3 = *(*int32)(unsafe.Add(a, _consts[85]))
	Q = b3
	ar = n
	goto N
O:
	r = 0
	b5 = m.G1
	if b5 == 2 {
		goto V
	}
	R = Q
	aN = r
	aO = r
	S = r
	aP = r
W:
	cf = m.G1
	if cf == 2 {
		goto X
	}
	t = r
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	T = aN
	U = aO
	V = aP
aa:
	cr = m.G1
	aU = 0
	if base.B2i32(cr == aU)|base.B2i32(t == aU) != 0 {
		goto ab
	}
	i = R
ac:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 1) != 0 {
		goto ad
	}
	j = T
ae:
	cx = m.G1
	if cx == 0 {
		goto af
	}
	W = S
ag:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(t == 2) != 0 {
		goto ah
	}
ai:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(t == 3) != 0 {
		goto aj
	}
ak:
	cD = m.G1
	if cD == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = m.G1
	if cN == 1 {
		a3 = Q
		a4 = P
		a5 = 0
		goto g
	}
	au = a1
	goto P
V:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+4))
	R = ca
	aN = ce
	aO = cb
	S = cc
	aP = cd
	goto W
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aa
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = V
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	a1 = 0
	goto h
X:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	t = cl
	goto Y
Z:
	cn = m.G0
	as = cn - 16
	m.G0 = as
	aQ = *(*int32)(unsafe.Add(a, _consts[65]))
	if aQ != 0 {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aR
	co = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	aS = cp
an:
	aT = aS + 328
	cq = *(*int32)(unsafe.Add(a, uint32(aT)))
	T = aT
	U = as
	V = cq
	goto aa
am:
	aS = aQ
	goto an
ab:
	m.StepsLeft = b - 1
	cs = Fn4469(m, V, R)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		X = R
		Y = T
		Z = S
		aa = 0
		goto b
	}
	i = cs
	goto ac
ad:
	m.StepsLeft = b - 1
	cv = Fn4014(m, i, 18088032)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cw = m.G1
	if cw == aV {
		X = i
		Y = T
		Z = S
		aa = aV
		goto b
	}
	j = cv
	goto ae
af:
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
	if aW != 0 {
		at = aW
		goto i
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if aZ == aX {
		at = aX
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	at = cy
i:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = at
	a0 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = a0
	W = a0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8874(m, j, i, W)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		X = i
		Y = j
		Z = W
		aa = 2
		goto b
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3796(m, j, V)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		X = i
		Y = j
		Z = W
		aa = 3
		goto b
	}
	goto ak
al:
	m.G0 = U + 16
	a1 = i
	goto h
Q:
	av = P
	goto R
S:
	m.StepsLeft = b - 1
	Fn8076(m, au, av)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cQ = m.G1
	if cQ == a2 {
		a3 = au
		a4 = av
		a5 = a2
		goto g
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c3 = *(*int32)(unsafe.Add(a, _consts[87]))
	v = c3
	w = base.B2i32(d+1073741824 < 0)
	goto v
w:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(l == 2) != 0 {
		goto ao
	}
	bg = d
ap:
	ad = bg
	goto x
ao:
	ax = 0
	c6 = m.G1
	if c6 == 2 {
		goto aq
	}
	x = d
	a7 = ax
	a8 = ax
ar:
	de = m.G1
	if de == 2 {
		goto as
	}
	a9 = ax
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	ab = a7
	ac = a8
av:
	dn = m.G1
	bb = 0
	if base.B2i32(dn == bb)|base.B2i32(a9 == bb) != 0 {
		goto aw
	}
	k = ab
ax:
	dq = m.G1
	if dq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dB = m.G1
	if dB == 1 {
		F = d
		G = e
		H = v
		I = w
		J = 2
		goto a
	}
	bg = bf
	goto ap
aq:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(ay)))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	x = db
	a7 = dc
	a8 = dd
	goto ar
az:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = x
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ac
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	bf = 0
	goto j
as:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a9 = dk
	goto at
au:
	ba = x >> 31
	dm = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = dm
	ac = ba ^ x - ba
	goto av
aw:
	az = 1
	m.StepsLeft = b - 1
	do = Fn3245(m, ab, az, az)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == az {
		goto az
	}
	k = do
	goto ax
ay:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA&16384 != 0 {
		goto aA
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ac
	bd = aA
	be = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = be
	if x < 0 {
		goto aC
	}
aD:
	bf = k
	goto j
aA:
	bc = aA&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	bd = bc
	be = ac
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(k))) = bd & -8193
	goto aD
y:
	aC = 0
	dD = m.G1
	if dD == 2 {
		goto aE
	}
	c = e
	z = v
	f = ad
	bi = aC
	o = aC
aF:
	dN = m.G1
	if dN == 2 {
		goto aG
	}
	A = aC
aH:
	dU = m.G1
	if dU != 0 {
		goto aI
	}
	B = base.B2i32(c == 0)
aJ:
	dV = m.G1
	if dV == 0 {
		goto aK
	}
	aE = B
aL:
	dX = m.G1
	bj = 0
	if base.B2i32(dX == bj)|base.B2i32(A == bj) != 0 {
		goto aM
	}
	p = aE
aN:
	d0 = m.G1
	if d0 == 0 {
		goto aO
	}
	g = c
	C = o
aP:
	d2 = m.G1
	if d2|C == 0 {
		goto aQ
	}
	d4 = m.G1
	if g != 0 {
		goto aR
	}
	bl = 1
aS:
	if bl != 0 {
		goto aT
	}
	ae = g
aU:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(A == 2) != 0 {
		goto aV
	}
	bn = ae
aW:
	bo = bn
aX:
	ed = m.G1
	if ed == 0 {
		goto aY
	}
	D = bo
	af = p
	ag = C
f:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(A == 3) != 0 {
		goto aZ
	}
a0:
	eg = m.G1
	if eg == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eq = m.G1
	if eq == 1 {
		F = ad
		G = e
		H = v
		I = w
		J = 3
		goto a
	}
	bp = al
	goto z
aE:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dI
	z = dM
	f = dJ
	bi = dK
	o = dL
	goto aF
d:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ak
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aj
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	al = 0
	goto c
aG:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	A = dT
	goto aH
aI:
	B = bi
	goto aJ
aK:
	if B != 0 {
		D = c
		af = B
		ag = o
		goto f
	}
	if c&3 != 0 {
		D = c
		af = B
		ag = o
		goto f
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aD = dW & 8
	if aD != 0 {
		D = c
		af = aD
		ag = o
		goto f
	}
	aE = aD
	goto aL
aM:
	m.StepsLeft = b - 1
	dY = Fn4014(m, c, 18088032)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		ah = c
		ai = aE
		aj = o
		ak = 0
		goto d
	}
	p = dY
	goto aN
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if z != 3249 {
		d1 = *(*int32)(unsafe.Add(a, uint32(bk+48)))
		g = d1
		C = base.B2i32(f != 2)
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bk+52))) = f
	al = f
	goto c
aQ:
	if g == 0 {
		bo = g
		goto aX
	}
	m.StepsLeft = b - 1
	d3 = Fn7970(m, g, z)
	a = m.M
	b = m.StepsLeft
	al = f
	goto c
aR:
	bl = d4
	goto aS
aT:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(A == 1) != 0 {
		goto a2
	}
	aF = g
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
a5:
	ae = aF
	goto aU
a2:
	m.StepsLeft = b - 1
	d6 = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	bm = 1
	d7 = m.G1
	if d7 == bm {
		ah = g
		ai = p
		aj = C
		ak = bm
		goto d
	}
	aF = d6
	goto a3
a4:
	d9 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	*(*int32)(unsafe.Add(a, uint32(d9+48))) = aF
	goto a5
aV:
	m.StepsLeft = b - 1
	eb = Fn7968(m, ae, z, f)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		ah = ae
		ai = p
		aj = C
		ak = 2
		goto d
	}
	bn = eb
	goto aW
aY:
	al = f
	goto c
aZ:
	m.StepsLeft = b - 1
	Fn4095(m, D)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		ah = D
		ai = af
		aj = ag
		ak = 3
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aG = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = aG
	am = aG
	aH = base.B2i32(aG == 0)
	goto B
C:
	if aH != 0 {
		goto e
	}
	if am&3 != 0 {
		goto e
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4460(m, e, am)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		F = am
		G = e
		H = aH
		I = w
		J = 4
		goto a
	}
	goto e
F:
	m.StepsLeft = b
	return e
}
func Fn6683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, y, e, U int32
	var al, t, p, aZ, a0, a1, a2, a3, a4, a5, c, a6, a7, V, q, a8 int32
	var am, W, a9, ba, bb, bc, bd, X, be, bf, bg, f, an, ao, bh, bi int32
	var bj, bk, bl, bm, bn, z, bo, bp, ap, J, u, bq, br, bs, A, bt int32
	var aq, bu, ar, bv, bw, Y, bx, B, by, as, bz, at, bA, Z, bB, K int32
	var bC, bD, bE, au, bF, bG, av, L, aw, bH, bI, bJ, ax, bK, N, O int32
	var P, bL, bM, bN, bO, bP, bQ, aa, bR, bS, bT, ay, bU, C, bV, ab int32
	var D, bW, bX, az, bY, E, bZ, b0, b1, b2, Q, b3, aA, b4, R, b5 int32
	var b6, b7, b8, b9, F, ca, cb, cc, cd, ce, ac, ad, S, aB, aC, cf int32
	var cg, ch, ci, cj, ck, cl, aD, cm, cn, ae, aE, co, cp, cq, af, ag int32
	var cr, aF, cs, ct, aG, cu, cv, cw, cx, cy, cz, cA, G, cB, cC, cD int32
	var aH, cE, d, cF, aI, cG, aJ, cH, aK, n, ah, cI, cJ, cK, ai, o int32
	var r, cL, cM, cN, cO, aL, cP, H, cQ, cR, cS, v, cT, cU, cV, T int32
	var cW, cX, cY, I, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aj, c8, c9 int32
	var da, db, dc, dd, de, df, aM, dg, dh, di, dj, dk, dl, dm, aN, dn int32
	var do, dp, dq, dr, ds, dt, ak, du, g, h, i, j, k, l, dv, dw int32
	var dx, dy, dz, dA, w, dB, dC, dD int32
	x = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	y = l0
	e = l1
	U = x
	al = x
	t = x
	p = x
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	c = x
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	q = al
m:
	a8 = m.G1
	am = 0
	if base.B2i32(a8 == am)|base.B2i32(c == am) != 0 {
		goto n
	}
	C = y
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	D = U
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	E = C
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	Q = E
w:
	b3 = m.G1
	if Q != 0 {
		goto x
	}
	aA = 1
y:
	if aA == 0 {
		ak = e
		goto d
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	d = D
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	n = Q
	ah = t
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(c == 4) != 0 {
		goto D
	}
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	o = ah
	r = p
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(c == 5) != 0 {
		goto J
	}
c:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	H = e
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 6) != 0 {
		goto M
	}
	v = n
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 7) != 0 {
		goto O
	}
	T = d
P:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(c == 8) != 0 {
		goto Q
	}
	I = H
R:
	cZ = m.G1
	if cZ|T&-3 == 0 {
		ak = I
		goto d
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 9) != 0 {
		goto S
	}
T:
	dt = m.G1
	if dt == 0 {
		goto U
	}
	ak = I
d:
	du = m.G1
	if du == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	y = aT
	e = aY
	U = aU
	al = aV
	t = aW
	p = aX
	goto i
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = l
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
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
	c = a5
	goto k
l:
	a7 = m.G0
	V = a7 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = y
	q = V
	goto m
n:
	W = 0
	a9 = m.G1
	if a9 == 2 {
		goto W
	}
	f = y
	an = W
	ao = W
X:
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	z = W
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	J = an
	u = ao
ab:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
	A = J
ad:
	bt = m.G1
	if A != 0 {
		goto ae
	}
	aq = 1
af:
	if aq != 0 {
		goto ag
	}
	B = A
ah:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(z == 1) != 0 {
		goto ai
	}
	Z = f
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
	K = Z
al:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(z == 2) != 0 {
		goto am
	}
	au = K
an:
	bF = m.G1
	if bF == 0 {
		goto ao
	}
	av = au
ap:
	L = av
	aw = B
aq:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(z == 3) != 0 {
		goto ar
	}
	ax = L
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bU = m.G1
	if bU == 1 {
		g = y
		h = e
		i = U
		j = t
		k = p
		l = 0
		goto a
	}
	C = ay
	goto o
W:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = be
	an = bg
	ao = bf
	goto X
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = u
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	ay = 0
	goto e
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	z = bn
	goto Z
aa:
	bp = m.G0
	ap = bp - 16
	m.G0 = ap
	J = base.B2i32(f == 0)
	u = ap
	goto ab
ac:
	if J != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br&31 == 5 {
		L = f
		aw = J
		goto aq
	}
f:
	bs = *(*int32)(unsafe.Add(a, _consts[61]))
	A = bs
	goto ad
ae:
	aq = bt
	goto af
ag:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(z == ar) != 0 {
		goto au
	}
	Y = A
av:
	bx = m.G1
	if bx == 0 {
		goto aw
	}
ax:
	B = Y
	goto ah
au:
	m.StepsLeft = b - 1
	bv = Fn7932(m, 16856401, 7)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		N = f
		O = A
		P = 0
		goto b
	}
	Y = bv
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[61])) = Y
	goto ax
ai:
	as = 0
	m.StepsLeft = b - 1
	bz = Fn8756(m, f, B, as, as, f)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		N = f
		O = B
		P = at
		goto b
	}
	Z = bz
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Z
	K = u + 12
	goto al
am:
	m.StepsLeft = b - 1
	bD = Fn7599(m, K)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		N = K
		O = B
		P = 2
		goto b
	}
	au = bD
	goto an
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	av = bG
	goto ap
ar:
	m.StepsLeft = b - 1
	bI = Fn4276(m, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		N = L
		O = aw
		P = 3
		goto b
	}
	ax = bI
	goto as
at:
	m.G0 = u + 16
	ay = ax
	goto e
p:
	ab = q + 12
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	D = ab
	goto q
r:
	m.StepsLeft = b - 1
	bX = Fn7519(m, C)
	a = m.M
	b = m.StepsLeft
	az = 1
	bY = m.G1
	if bY == az {
		g = C
		h = e
		i = D
		j = t
		k = p
		l = az
		goto a
	}
	E = bX
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	goto u
v:
	m.StepsLeft = b - 1
	b1 = Fn5718(m, E)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = E
		h = e
		i = D
		j = t
		k = p
		l = 2
		goto a
	}
	Q = b1
	goto w
x:
	aA = b3
	goto y
z:
	R = 0
	b5 = m.G1
	if b5 == 2 {
		goto ay
	}
	ac = R
	ad = 28
	S = 18074000
	aB = R
	aC = R
az:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	aD = R
aB:
	cm = m.G1
	if cm == 0 {
		goto aC
	}
	af = aB
	ag = aC
aD:
	cr = m.G1
	aF = 0
	if base.B2i32(cr == aF)|base.B2i32(aD == aF) != 0 {
		goto aE
	}
	aG = S
aF:
	cu = m.G1
	if cu == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cE = m.G1
	if cE == 1 {
		g = Q
		h = e
		i = D
		j = t
		k = p
		l = 3
		goto a
	}
	d = aH
	goto A
ay:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = ca
	ad = cb
	S = cc
	aB = ce
	aC = cd
	goto az
aH:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = af
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	aH = 0
	goto g
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aD = cl
	goto aB
aC:
	cn = m.G0
	ae = cn - 16
	m.G0 = ae
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	co = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	af = cq
	ag = ae
	goto aD
aE:
	m.StepsLeft = b - 1
	cs = Fn4467(m, af, ac, ad, S)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aH
	}
	aG = cs
	goto aF
aG:
	m.G0 = ag + 16
	aH = aG
	goto g
B:
	aI = d + 20
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	aJ = cG & 1
	if aJ != 0 {
		goto aI
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = cH
aJ:
	n = aK
	ah = aJ
	goto C
aI:
	aK = aI
	goto aJ
D:
	m.StepsLeft = b - 1
	Fn6623(m, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = n
		h = e
		i = d
		j = ah
		k = p
		l = 4
		goto a
	}
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ai
	o = ai
	r = base.B2i32(ai == 0)
	goto G
H:
	if r != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4460(m, d, o)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = n
		h = e
		i = d
		j = o
		k = r
		l = 5
		goto a
	}
	goto c
K:
	*(*uint8)(unsafe.Add(a, uint32(n+24))) = uint8(e)
	aL = n + 8
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cP)
	H = aL
	goto L
M:
	m.StepsLeft = b - 1
	cR = Fn6685(m, d, n, 3723)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = n
		h = H
		i = d
		j = o
		k = r
		l = 6
		goto a
	}
	v = cR
	goto N
O:
	m.StepsLeft = b - 1
	cU = Fn3073(m, v)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = v
		h = H
		i = d
		j = o
		k = r
		l = 7
		goto a
	}
	T = cU
	goto P
Q:
	m.StepsLeft = b - 1
	cX = Fn3073(m, v)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = v
		h = H
		i = T
		j = o
		k = r
		l = 8
		goto a
	}
	I = cX
	goto R
S:
	c1 = m.G1
	if c1 == 2 {
		goto aK
	}
	aj = I
aL:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aM
	}
	aM = 0
aN:
	if base.B2i32(c8 == 0)|base.B2i32(aM == 0) != 0 {
		goto aO
	}
aP:
	dh = m.G1
	if dh == 0 {
		goto aQ
	}
aR:
	ds = m.G1
	if ds == 1 {
		g = v
		h = I
		i = T
		j = o
		k = r
		l = 9
		goto a
	}
	goto T
aK:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aj = c7
	goto aL
aS:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aN
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aj
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aN
	goto aR
aM:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aM = df
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4127(m, aj, 6, 10)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = q + 16
	m.StepsLeft = b
	return ak
}
func Fn6783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, at, au, av, aw, ax, l, ay, az, aA, aB, aC, aD, d, c, ad int32
	var f, g, h, aE, aF, aG, aH, aI, aJ, aK, i, aL, aM, x, ae, aN int32
	var af, aO, aP, y, aQ, aR, ag, ah, R, j, k, aS, z, ai, S, T int32
	var U, aT, aj, aU, aV, ak, A, aW, al, aX, B, aY, am, an, e, V int32
	var n, o, aZ, L, W, X, a0, a1, a2, ao, a3, ap, a4, aq, ar, C int32
	var D, a5, a6, a7, a8, E, a9, ba, as, Y, Z, aa, ab, ac, bb, F int32
	var G, H, I, J, bc, bd, be, K, N, O, P, Q, bf, bg, bh, p int32
	var q, r, s, t, u, bi, bj, bk, bl, bm, bn, v, bo, bp, bq int32
	w = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	c = l1
	ad = w
	f = w
	g = w
	h = w
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	i = w
i:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto j
	}
	x = base.B2i32(d == c)
k:
	if x != 0 {
		goto l
	}
	ae = 1
m:
	if ae == 0 {
		Y = c
		Z = x
		aa = f
		ab = g
		ac = h
		goto e
	}
	aN = m.G1
	af = 0
	if base.B2i32(aN == af)|base.B2i32(i == af) != 0 {
		goto n
	}
	y = x
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	R = y
	j = f
	k = g
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	T = R
	U = h
s:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	ak = T
	A = U
w:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	e = ak
	V = j
	n = k
	o = A
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	X = V
A:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	ao = X
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	C = c
	D = ao
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
I:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
b:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	as = C
L:
	Y = as
	Z = e
	aa = D
	ab = n
	ac = o
e:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	F = Y
	G = Z
	H = aa
	I = ab
	J = ac
c:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	K = F
	N = G
	O = H
	P = I
	Q = J
d:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ay
	c = aD
	ad = az
	f = aA
	g = aB
	h = aC
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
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
	i = aK
	goto i
j:
	x = ad
	goto k
l:
	ae = aL
	goto m
n:
	m.StepsLeft = b - 1
	aO = Fn6063(m, d, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		p = c
		q = x
		r = f
		s = g
		t = h
		u = 0
		goto a
	}
	y = aO
	goto o
p:
	if d == 0 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	if d&3 != 0 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = ag & -2
	R = ah
	j = ag
	k = ah
	goto q
r:
	z = R
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = base.B2i32(z == 18074840)
	if z == 18074840 {
		ak = z
		A = ai
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if S != 0 {
		z = S
		goto T
	}
	T = S
	U = ai
	goto s
t:
	m.StepsLeft = b - 1
	Fn4012(m, k, 18074840)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aU = m.G1
	if aU == aj {
		p = c
		q = T
		r = j
		s = k
		t = U
		u = aj
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = d + 20
	if j&1 == 0 {
		goto U
	}
	B = al
V:
	if c == 0 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	if c&3 != 0 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	e = B
	V = an
	n = am
	o = an
	goto y
U:
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	B = aX
	goto V
z:
	L = V
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 18074840 {
		ao = L
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if W != 0 {
		L = W
		goto W
	}
	X = W
	goto A
B:
	m.StepsLeft = b - 1
	Fn4012(m, o, 18074840)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		p = c
		q = e
		r = X
		s = n
		t = o
		u = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	if n&1 != 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = a4
Y:
	base.MemoryCopy(m, e, aq, int32(2508))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ar
	D = base.B2i32(ar == 0)
	goto G
X:
	aq = ap
	goto Y
H:
	if D != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4460(m, d, C)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		p = C
		q = e
		r = D
		s = n
		t = o
		u = 3
		goto a
	}
	goto b
K:
	E = e + 2500
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a9 == 0 {
		Y = E
		Z = e
		aa = D
		ab = n
		ac = o
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+2504)))
	*(*int32)(unsafe.Add(a, uint32(E))) = E - ba<<2 + 4
	as = E
	goto L
M:
	m.StepsLeft = b
	return d
N:
	m.StepsLeft = b - 1
	Fn4013(m, d, 16916267)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		p = F
		q = G
		r = H
		s = I
		t = J
		u = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn4013(m, K, 16916267)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = K
		q = N
		r = O
		s = P
		t = Q
		u = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aG, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, c int32
	var N, O, P, ai, aj, p, g, aT, aU, aV, aW, aX, aY, aZ, f, a0 int32
	var a1, v, q, a2, ak, a3, a4, Q, a5, R, a6, al, a7, w, S, a8 int32
	var a9, ba, x, bb, bc, am, bd, T, be, bf, y, z, bg, U, bh, bi int32
	var bj, bk, bl, A, bm, bn, bo, bp, B, V, W, X, bq, br, bs, bt int32
	var bu, bv, bw, bx, an, ao, by, bz, ap, bA, bB, bC, bD, bE, bF, bG int32
	var C, bH, bI, bJ, aq, bK, h, bL, bM, D, E, bN, Y, bO, bP, bQ int32
	var bR, bS, F, bT, bU, bV, bW, G, Z, aa, ab, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, ar, as, b5, b6, at, b7, b8, b9, ca, cb, cc, cd, H int32
	var ce, cf, cg, au, ch, r, ci, cj, s, t, ck, av, cl, cm, cn, ac int32
	var co, ad, cp, ae, cq, cr, cs, ct, cu, I, cv, cw, cx, cy, J, af int32
	var ag, ah, cz, cA, cB, cC, cD, cE, cF, cG, aw, ax, cH, cI, ay, cJ int32
	var cK, cL, cM, cN, cO, cP, K, cQ, cR, cS, az, cT, L, cU, aA, aB int32
	var aC, aD, aE, cV, aF, u, cW, i, j, k, l, n, cX, cY, cZ, c0 int32
	var c1, c2, e, c3, c4, c5 int32
	o = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	c = l0
	N = l1
	O = l2
	P = l3
	ai = o
	aj = o
	p = o
	g = o
g:
	aT = m.G1
	if aT == 2 {
		goto h
	}
	f = o
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	v = ai
	q = aj
k:
	a2 = m.G1
	ak = 0
	if base.B2i32(a2 == ak)|base.B2i32(f == ak) != 0 {
		goto l
	}
	Q = v
m:
	a5 = m.G1
	if a5 != 0 {
		goto n
	}
	R = base.B2i32(Q == 0)
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	x = R
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	T = x
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	y = T
	z = q
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	h = y
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	D = z
	E = p
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	r = g
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	s = D
	t = E
C:
	ck = m.G1
	if t != 0 {
		goto D
	}
	av = 1
E:
	if av != 0 {
		goto F
	}
	ad = t
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	L = c
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	aA = L
K:
	aB = aA
	aC = h
	aD = s
	aE = r
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	aF = aD
N:
	u = aF
b:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aL
	N = aS
	O = aM
	P = aN
	ai = aO
	aj = aP
	p = aQ
	g = aR
	goto g
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = n
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 32
	m.StepsLeft = b
	return 0
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto i
j:
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	v = a1
	q = 0
	goto k
l:
	m.StepsLeft = b - 1
	a3 = Fn6068(m, c, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = v
		j = q
		k = p
		l = g
		n = 0
		goto a
	}
	Q = a3
	goto m
n:
	R = Q
	goto o
p:
	if R != 0 {
		ba = *(*int32)(unsafe.Add(a, _consts[90]))
		x = ba
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&1040384 != 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	w = a7
Q:
	S = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = base.B2i32(c&3 == S) & base.B2i32(c != S) & base.B2i32(al < S)
	aC = a9
	aD = w
	aE = a8
	goto L
P:
	w = c + 16
	goto Q
r:
	m.StepsLeft = b - 1
	bc = Fn6068(m, c, x)
	a = m.M
	b = m.StepsLeft
	am = 1
	bd = m.G1
	if bd == am {
		i = x
		j = q
		k = p
		l = g
		n = am
		goto a
	}
	T = bc
	goto s
t:
	if T&-3 != 0 {
		u = q
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, _consts[91]))
	y = bf
	z = 0
	goto u
v:
	U = 0
	bh = m.G1
	if bh == 2 {
		goto R
	}
	B = c
	V = y
	W = U
	X = U
S:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto T
	}
	an = U
U:
	if base.B2i32(bq == 0)|base.B2i32(an == 0) != 0 {
		goto V
	}
	ap = B
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		i = y
		j = z
		k = p
		l = g
		n = 2
		goto a
	}
	h = aq
	goto w
R:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bm
	V = bn
	W = bo
	X = bp
	goto S
Y:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = X
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	aq = 0
	goto c
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	an = bx
	goto U
V:
	ao = 0
	m.StepsLeft = b - 1
	by = Fn8630(m, B, V, W, X, 10, ao)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Y
	}
	ap = by
	goto W
X:
	aq = ap
	goto c
x:
	if h == 10 {
		u = z
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[92]))
	D = 0
	E = bM
	goto y
z:
	Y = 0
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	G = c
	Z = E
	aa = Y
	ab = Y
aa:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	ar = Y
ac:
	if base.B2i32(bX == 0)|base.B2i32(ar == 0) != 0 {
		goto ad
	}
	at = G
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		i = h
		j = D
		k = E
		l = g
		n = 3
		goto a
	}
	r = au
	goto A
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	bU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bT
	Z = bU
	aa = bV
	ab = bW
	goto aa
ag:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = as
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ab
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	au = 0
	goto d
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ar = b4
	goto ac
ad:
	as = 0
	m.StepsLeft = b - 1
	b5 = Fn8630(m, G, Z, aa, ab, 10, as)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ag
	}
	at = b5
	goto ae
af:
	au = at
	goto d
B:
	if r == 10 {
		u = D
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, _consts[93]))
	s = 0
	t = cj
	goto C
D:
	av = ck
	goto E
F:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	ac = t
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
ak:
	ad = ac
	goto G
ah:
	m.StepsLeft = b - 1
	cm = Fn7932(m, 16938846, 12)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = h
		j = s
		k = t
		l = r
		n = 4
		goto a
	}
	ac = cm
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[93])) = ac
	goto ak
H:
	ae = 0
	cq = m.G1
	if cq == 2 {
		goto al
	}
	J = c
	af = ad
	ag = ae
	ah = ae
am:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto an
	}
	aw = ae
ao:
	if base.B2i32(cz == 0)|base.B2i32(aw == 0) != 0 {
		goto ap
	}
	ay = J
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		i = h
		j = s
		k = ad
		l = r
		n = 5
		goto a
	}
	L = az
	goto I
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cv
	af = cw
	ag = cx
	ah = cy
	goto am
as:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ax
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	az = 0
	goto e
an:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aw = cG
	goto ao
ap:
	ax = 0
	m.StepsLeft = b - 1
	cH = Fn8630(m, J, af, ag, ah, 10, ax)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto as
	}
	ay = cH
	goto aq
ar:
	az = ay
	goto e
J:
	if L == 10 {
		u = s
		goto b
	}
	aA = base.B2i32(L&-3 != 0)
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
	*(*int32)(unsafe.Add(a, uint32(O))) = aE
	aF = 6
	goto N
O:
	m.StepsLeft = b
	return u
}
func Fn6974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a0, a1, a2, a3, a4, k, a5, a6, a7, a8, a9, z, c, e, af int32
	var ag, ba, bb, bc, bd, be, bf, bg, h, bh, bi, K, L, d, ah, bj int32
	var A, bk, bl, ai, aj, ak, al, l, bm, N, bn, bo, am, B, bp, O int32
	var an, bq, br, P, ao, bs, bt, Q, ap, bu, bv, aq, C, bw, R, S int32
	var T, D, U, bx, ar, V, by, bz, bA, bB, bC, as, bD, bE, E, at int32
	var bF, bG, bH, bI, bJ, bK, bL, au, bM, av, f, aw, bN, bO, bP, ax int32
	var bQ, bR, W, bS, ay, bT, bU, bV, bW, bX, bY, bZ, az, b0, b1, b2 int32
	var aA, b3, aB, aC, g, b4, b5, aD, n, b6, aE, b7, b8, b9, ca, cb int32
	var cc, cd, ce, F, cf, cg, ch, ci, cj, ck, cl, X, cm, aF, aG, cn int32
	var co, i, cp, aH, aI, cq, cr, aJ, cs, aK, ct, aL, aM, cu, cv, cw int32
	var cx, cy, aN, cz, cA, cB, cC, cD, Y, aO, cE, j, aP, cF, G, cG int32
	var cH, cI, cJ, aQ, Z, cK, aa, H, aR, o, p, ab, cL, q, cM, cN int32
	var cO, I, cP, ac, aS, cQ, cR, aT, aU, aV, r, ad, s, cS, cT, ae int32
	var cU, cV, cW, aW, cX, aX, aY, cY, aZ, J, cZ, t, u, v, w, c0 int32
	var c1, c2, c3, c4, c5, x, c6, c7, c8 int32
	y = 0
	a0 = m.G1
	if a0 == 2 {
		goto n
	}
	z = l0
	c = l1
	e = l2
	af = y
	ag = y
o:
	ba = m.G1
	if ba == 2 {
		goto p
	}
	h = y
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	L = af
	d = ag
	ah = y
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	A = L
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	D = c
	U = A
w:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(h == ar) != 0 {
		goto x
	}
	aB = D
y:
	aC = U
	g = aB
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	n = aC
D:
	b6 = m.G1
	if n != 0 {
		goto E
	}
	aE = 1
F:
	if aE == 0 {
		o = g
		p = e
		ab = n
		goto f
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	j = g
H:
	aP = 1
	cF = m.G1
	if cF != 0 {
		goto I
	}
	G = base.B2i32(j&aP == 0)
J:
	cG = m.G1
	if G|cG == 0 {
		Z = j >> (uint(aP) % 32)
		goto K
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aQ = j
M:
	Z = aQ
K:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	o = Z
	p = e
	ab = G
f:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	q = ab
P:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	I = p
R:
	cP = m.G1
	if cP != 0 {
		goto S
	}
	if I == 0 {
		aY = q
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = ac + 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if cQ&32 != 0 {
		goto U
	}
	aT = aS
V:
	aU = ac
	aV = I - aT
W:
	r = aU
	ad = I
	s = aV
g:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	ae = ad
Y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	aW = z
aa:
	cX = m.G1
	if cX == 0 {
		goto ab
	}
	aY = s
T:
	cY = m.G1
	if cY != 0 {
		goto ac
	}
	aZ = 0
ad:
	J = aZ
b:
	cZ = m.G1
	if cZ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = a5
	c = a6
	e = a7
	af = a8
	ag = a9
	goto o
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = w
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	m.StepsLeft = b
	return 0
p:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	h = bg
	goto q
r:
	bi = m.G0
	K = bi - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	L = 0
	d = K
	ah = base.B2i32(c == 2)
	goto s
t:
	if ah != 0 {
		J = L
		goto b
	}
	A = base.B2i32(c&255 == 14)
	goto u
v:
	if A == 0 {
		goto af
	}
	al = A
ag:
	l = 0
	bm = m.G0
	N = bm - 16
	if c == l {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 != 20 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = bo
h:
	aC = al
	g = S
	goto z
d:
	D = d + 12
	U = T
	goto w
af:
	bl = base.B2i32(c == 0)
	if c == 0 {
		T = bl
		goto d
	}
	ai = c & 3
	if ai != 0 {
		T = ai
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = base.B2i32(aj&31 != 20)
	if aj&31 != 20 {
		T = ak
		goto d
	}
	al = ak
	goto ag
c:
	if 44799 < uint32(c) {
		goto ah
	}
	am = 8
ai:
	B = int32(uint32(c) >> (uint(am) % 32))
	if B == 0 {
		R = l
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(bp) <= uint32(B) {
		R = l
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	an = O + 20
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bq&1 == 0 {
		goto aj
	}
	P = an
ak:
	ao = int32(uint32(B) >> 9)
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bs) <= uint32(ao) {
		C = l
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(bt+ao<<2)))
	if Q == 0 {
		C = l
		goto j
	}
	ap = Q + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bu&1 != 0 {
		goto al
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bv
am:
	C = aq + B&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = N + 12
	if C == 0 {
		goto an
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C+4)))
	R = bw
i:
	S = R
	goto h
ah:
	am = 12
	goto ai
aj:
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	P = br
	goto ak
al:
	aq = ap
	goto am
an:
	S = 0
	goto h
x:
	V = 0
	by = m.G1
	if by == 2 {
		goto ao
	}
	E = D
	at = V
ap:
	bF = m.G1
	if bF == 2 {
		goto aq
	}
	au = V
ar:
	bM = m.G1
	if bM == 0 {
		goto as
	}
	f = at
	aw = V
at:
	bN = m.G1
	if bN == 0 {
		goto au
	}
av:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(au == ax) != 0 {
		goto aw
	}
	W = f
ax:
	bS = m.G1
	if bS == 0 {
		goto ay
	}
az:
	ay = W
aA:
	bT = m.G1
	if bT == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b3 = m.G1
	if b3 == 1 {
		t = D
		u = e
		v = U
		w = 0
		goto a
	}
	aB = aA
	goto y
ao:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = bD
	at = bE
	goto ap
aC:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = E
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = f
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	aA = 0
	goto k
aq:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	au = bL
	goto ar
as:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	f = av
	aw = base.B2i32(av == 0)
	goto at
au:
	if aw != 0 {
		goto l
	}
	if f&3 != 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if bO&31 == 5 {
		ay = f
		goto aA
	}
l:
	goto av
aw:
	m.StepsLeft = b - 1
	bQ = Fn6087(m, f, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto aC
	}
	W = bQ
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	goto az
aB:
	aA = ay
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	goto B
C:
	aD = 0
	if e == aD {
		r = g
		ad = e
		s = aD
		goto g
	}
	n = base.B2i32(0 <= e)
	goto D
E:
	aE = b6
	goto F
G:
	b8 = m.G1
	if b8 == 2 {
		goto aD
	}
	F = g
aE:
	cf = m.G1
	if cf == 2 {
		goto aF
	}
	X = 0
aG:
	cm = m.G1
	aF = 0
	if base.B2i32(cm == aF)|base.B2i32(X == aF) != 0 {
		goto aH
	}
	i = F
aI:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)&base.B2i32(aH <= i+1073741824) != 0 {
		goto aJ
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(X == 1) != 0 {
		goto aK
	}
	aK = i
aL:
	ct = m.G1
	if ct == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = 1
	cE = m.G1
	if cE == aO {
		t = g
		u = e
		v = n
		w = aO
		goto a
	}
	j = Y
	goto H
aD:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	F = ce
	goto aE
m:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aM
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aN
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aL
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aN
	Y = 0
	goto e
aF:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	X = cl
	goto aG
aH:
	aG = 0
	m.StepsLeft = b - 1
	cn = Fn7594(m, F, aG)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aL = F
		aM = aG
		goto m
	}
	i = cn
	goto aI
aJ:
	aI = 1
	Y = i<<(uint(aI)%32) | aI
	goto e
aK:
	m.StepsLeft = b - 1
	cr = Fn3262(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cs = m.G1
	if cs == aJ {
		aL = i
		aM = aJ
		goto m
	}
	aK = cr
	goto aL
aM:
	Y = aK
	goto e
I:
	G = n
	goto J
L:
	m.StepsLeft = b - 1
	cI = Fn5894(m, j)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		t = j
		u = e
		v = G
		w = 2
		goto a
	}
	aQ = cI
	goto M
N:
	aa = 0
	H = Z + e
	if H < aa {
		J = aa
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != 0 {
		o = aR
		p = H
		ab = aa
		goto f
	}
	r = aR
	ad = H
	s = 0
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	q = d + 4
	goto P
Q:
	m.StepsLeft = b - 1
	cN = Fn7616(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		t = o
		u = p
		v = q
		w = 3
		goto a
	}
	I = cN
	goto R
S:
	aU = o
	aV = q
	goto W
U:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cR
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	cT = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cT
	ae = d + 4
	goto Y
Z:
	m.StepsLeft = b - 1
	cV = Fn6945(m, z, r, 3918, ae, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		t = r
		u = ae
		v = s
		w = 4
		goto a
	}
	aW = cV
	goto aa
ab:
	if aW != -1 {
		goto aN
	}
	aX = 0
aO:
	J = aX
	goto b
aN:
	aX = 6
	goto aO
ac:
	aZ = aY
	goto ad
ae:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
func Fn7015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a9, ba, bb, bc, bd, v, be, bf, bg, bh, c, w, P, aj, bi int32
	var bj, bk, bl, bm, bn, bo, e, bp, bq, ak, p, br, al, bs, bt, d int32
	var bu, bv, n, bw, bx, by, bz, am, bA, o, bB, an, bC, Q, ao, bD int32
	var bE, bF, bG, bH, ap, bI, bJ, x, aq, bK, bL, bM, bN, bO, bP, bQ int32
	var ar, bR, bS, y, z, bT, as, bU, bV, at, bW, bX, bY, bZ, b0, b1 int32
	var b2, au, b3, b4, b5, av, aw, b6, R, b7, A, b8, b9, ca, S, cb int32
	var ax, ay, B, q, j, az, cc, cd, T, ce, cf, cg, ch, ci, U, cj int32
	var ck, cl, r, aA, aB, cm, cn, co, cp, cq, cr, cs, aC, ct, aD, cu int32
	var C, D, cv, aE, V, cw, cx, k, cy, W, aF, cz, aG, aH, cA, cB int32
	var cC, cD, cE, cF, X, cG, cH, cI, aI, cJ, aJ, s, cK, aK, t, aL int32
	var cL, aM, cM, Y, cN, cO, cP, cQ, cR, Z, cS, cT, cU, u, aN, aO int32
	var cV, cW, cX, cY, cZ, c0, c1, aP, c2, aQ, c3, E, F, c4, aR, aa int32
	var c5, c6, l, c7, ab, aS, c8, aT, aU, c9, da, db, dc, dd, de, ac int32
	var df, dg, dh, aV, di, aW, G, dj, aX, dk, dl, dm, dn, do, aY, dp int32
	var dq, H, aZ, dr, ds, dt, du, dv, dw, dx, a0, dy, dz, I, J, dA int32
	var a1, dB, dC, a2, dD, dE, dF, dG, dH, dI, dJ, a3, dK, dL, dM, a4 int32
	var dN, a5, ad, a6, a7, dO, a8, ae, af, dP, dQ, K, dR, dS, dT, ag int32
	var L, ah, dU, dV, ai, dW, dX, dY, f, g, h, i, dZ, d0, d1, d2 int32
	var d3, d4, N, d5, d6, d7 int32
	O = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	c = l0
	w = l1
	P = O
	aj = O
h:
	bi = m.G1
	if bi == 2 {
		goto i
	}
	e = O
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	p = aj
l:
	br = m.G1
	al = 0
	if base.B2i32(br == al)|base.B2i32(e == al) != 0 {
		goto m
	}
	d = w
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	n = P
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	o = n
r:
	bB = m.G1
	an = 0
	if o&base.B2i32(bB == an) == an {
		goto s
	}
	A = c
t:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	S = A
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	B = S
	q = d
	j = o
x:
	az = 1
	cc = m.G1
	if cc|j == 0 {
		s = q<<(uint(az)%32) | az
		goto y
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aJ = q
A:
	s = aJ
y:
	cK = m.G1
	if cK != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	t = aK
	aL = base.B2i32(aK+1073741824 < 0)
C:
	cL = m.G1
	if aL|cL == 0 {
		goto D
	}
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	aW = t
F:
	G = aW
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
	a5 = G
I:
	ad = a5
	a6 = s
	a7 = j
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	a8 = ad
	ae = a6
	af = a7
L:
	dP = m.G1
	if dP == 0 {
		goto M
	}
	K = a8
N:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	dT = m.G1
	if dT == 0 {
		goto Q
	}
	ag = K
	L = ae
	ah = af
b:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	ai = ag
S:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
U:
	dY = m.G1
	if dY == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = be
	w = bh
	P = bf
	aj = bg
	goto h
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = i
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = p
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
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
	e = bo
	goto j
k:
	bq = m.G0
	ak = bq - 16
	m.G0 = ak
	p = ak
	goto l
m:
	m.StepsLeft = b - 1
	bs = Fn6937(m, c, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = c
		g = w
		h = P
		i = 0
		goto a
	}
	d = bs
	goto n
o:
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = base.B2i32(bv == 0)
	goto p
q:
	if n != 0 {
		a8 = c
		ae = d
		af = n
		goto L
	}
	if d < 0 {
		ag = c
		L = d
		ah = n
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bx <= d {
		ag = c
		L = d
		ah = n
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by&32 != 0 {
		goto W
	}
	am = c + 36
X:
	bA = *(*int32)(unsafe.Add(a, uint32(am+d<<2)))
	o = base.B2i32(0 <= bA)
	goto r
W:
	bz = *(*int32)(unsafe.Add(a, uint32(c+44)))
	am = bz
	goto X
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	R = c
Z:
	b7 = m.G1
	if b7 == 0 {
		ad = R
		a6 = d
		a7 = o
		goto J
	}
	A = R
	goto t
Y:
	Q = 2
	ao = 0
	bD = m.G1
	if bD == Q {
		goto aa
	}
	x = Q
	aq = ao
ab:
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	ar = ao
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	z = aq
af:
	bT = m.G1
	as = 0
	if base.B2i32(bT == as)|base.B2i32(ar == as) != 0 {
		goto ag
	}
	at = x
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = 1
	b6 = m.G1
	if b6 == aw {
		f = c
		g = d
		h = o
		i = aw
		goto a
	}
	R = av
	goto Z
aa:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = bI
	aq = bJ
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
	au = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	av = 0
	goto c
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ar = bQ
	goto ad
ae:
	bS = m.G0
	y = bS - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	z = y
	goto af
ag:
	m.StepsLeft = b - 1
	bU = Fn3058(m, 2, z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto aj
	}
	at = bU
	goto ah
ai:
	m.G0 = z + 16
	av = at
	goto c
u:
	m.StepsLeft = b - 1
	b9 = Fn7040(m, A)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = A
		g = d
		h = o
		i = 2
		goto a
	}
	S = b9
	goto v
w:
	ax = d<<3 + S
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = ax
	q = ay
	j = base.B2i32(ay+1073741824 < 0)
	goto x
z:
	T = 0
	ce = m.G1
	if ce == 2 {
		goto ak
	}
	r = q
	aA = T
	aB = T
al:
	cm = m.G1
	if cm == 2 {
		goto am
	}
	aC = T
an:
	ct = m.G1
	if ct == 0 {
		goto ao
	}
	C = aA
	D = aB
ap:
	cv = m.G1
	aE = 0
	if base.B2i32(cv == aE)|base.B2i32(aC == aE) != 0 {
		goto aq
	}
	k = C
ar:
	cy = m.G1
	if cy == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		f = B
		g = q
		h = j
		i = 3
		goto a
	}
	aJ = aI
	goto A
ak:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	r = cj
	aA = ck
	aB = cl
	goto al
at:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = r
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = D
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aI = 0
	goto d
am:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aC = cs
	goto an
ao:
	aD = r >> 31
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	C = cu
	D = aD ^ r - aD
	goto ap
aq:
	V = 1
	m.StepsLeft = b - 1
	cw = Fn3245(m, C, V, V)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == V {
		goto at
	}
	k = cw
	goto ar
as:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W&16384 != 0 {
		goto au
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = D
	aG = W
	aH = 1
av:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aH
	if r < 0 {
		goto aw
	}
ax:
	aI = k
	goto d
au:
	aF = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	aG = aF
	aH = D
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG & -8193
	goto ax
B:
	t = B
	aL = j
	goto C
D:
	aM = 1
	G = t<<(uint(aM)%32) | aM
	goto G
E:
	Y = 0
	cN = m.G1
	if cN == 2 {
		goto ay
	}
	u = t
	aN = Y
	aO = Y
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	aP = Y
aB:
	c2 = m.G1
	if c2 == 0 {
		goto aC
	}
	E = aN
	F = aO
aD:
	c4 = m.G1
	aR = 0
	if base.B2i32(c4 == aR)|base.B2i32(aP == aR) != 0 {
		goto aE
	}
	l = E
aF:
	c7 = m.G1
	if c7 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	di = m.G1
	if di == 1 {
		f = t
		g = s
		h = j
		i = 4
		goto a
	}
	aW = aV
	goto F
ay:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	u = cS
	aN = cT
	aO = cU
	goto az
aH:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = F
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	aV = 0
	goto e
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aP = c1
	goto aB
aC:
	aQ = u >> 31
	c3 = *(*int32)(unsafe.Add(a, _consts[12]))
	E = c3
	F = aQ ^ u - aQ
	goto aD
aE:
	aa = 1
	m.StepsLeft = b - 1
	c5 = Fn3245(m, E, aa, aa)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == aa {
		goto aH
	}
	l = c5
	goto aF
aG:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab&16384 != 0 {
		goto aI
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	aT = ab
	aU = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aU
	if u < 0 {
		goto aK
	}
aL:
	aV = l
	goto e
aI:
	aS = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	aT = aS
	aU = F
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(l))) = aT & -8193
	goto aL
H:
	aX = 0
	dk = m.G1
	if dk == 2 {
		goto aM
	}
	H = G
	aZ = aX
aN:
	dr = m.G1
	if dr == 2 {
		goto aO
	}
	a0 = aX
aP:
	dy = m.G1
	if dy == 0 {
		goto aQ
	}
	J = aZ
aR:
	dA = m.G1
	a1 = 0
	if base.B2i32(dA == a1)|base.B2i32(a0 == a1) != 0 {
		goto aS
	}
	a2 = H
aT:
	dD = m.G1
	if dD == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dN = m.G1
	if dN == 1 {
		f = G
		g = s
		h = j
		i = 5
		goto a
	}
	a5 = a4
	goto I
aM:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	dq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = dp
	aZ = dq
	goto aN
aV:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = H
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = J
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	a4 = 0
	goto f
aO:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a0 = dx
	goto aP
aQ:
	dz = m.G0
	I = dz - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	J = I
	goto aR
aS:
	m.StepsLeft = b - 1
	dB = Fn3058(m, 2, J)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aV
	}
	a2 = dB
	goto aT
aU:
	m.G0 = J + 16
	a4 = a2
	goto f
K:
	m.G0 = p + 16
	m.StepsLeft = b
	return ad
M:
	dQ = *(*int32)(unsafe.Add(a, _consts[13]))
	K = dQ
	goto N
O:
	m.StepsLeft = b - 1
	Fn3986(m, K, 16909718, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		f = K
		g = ae
		h = af
		i = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	dV = *(*int32)(unsafe.Add(a, _consts[48]))
	ai = dV
	goto S
T:
	m.StepsLeft = b - 1
	Fn3986(m, ai, 16809846, p)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		f = ai
		g = L
		h = ah
		i = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, a8, a9, ba, bb, bc, t, bd, be, bf, bg, bh, bi, bj, r, c int32
	var e, j, ao, ap, x, bk, bl, bm, bn, bo, bp, bq, h, br, bs, aq int32
	var y, s, bt, ar, bu, as, at, bv, bw, bx, by, bz, au, bA, bB, H int32
	var av, bC, Z, bD, bE, bF, bG, bH, bI, bJ, bK, aw, bL, bM, aa, bN int32
	var ax, bO, bP, ab, bQ, bR, bS, bT, bU, bV, ay, bW, bX, bY, az, bZ int32
	var I, b0, aA, b1, b2, b3, aB, J, d, b4, aC, b5, aD, b6, f, b7 int32
	var aE, b8, aF, b9, ca, cb, cc, cd, aG, ce, cf, K, aH, cg, ac, ch int32
	var ci, cj, ck, cl, cm, cn, co, aI, cp, cq, ad, cr, aJ, cs, ct, ae int32
	var cu, cv, cw, cx, cy, cz, aK, cA, cB, cC, aL, cD, g, cE, cF, z int32
	var aM, cG, aN, cH, cI, cJ, cK, cL, aO, cM, cN, A, aP, cO, cP, cQ int32
	var cR, cS, cT, cU, aQ, cV, cW, af, cX, aR, cY, cZ, aS, c0, c1, c2 int32
	var c3, c4, c5, c6, aT, c7, c8, c9, aU, da, L, db, dc, dd, de, df int32
	var dg, aV, dh, di, B, C, dj, dk, dl, dm, dn, do, dp, ag, dq, aW int32
	var dr, aX, aY, ds, dt, ah, du, N, dv, dw, ai, dx, dy, aZ, dz, a0 int32
	var dA, a1, a2, a3, dB, dC, dD, dE, dF, dG, a4, dH, dI, dJ, aj, dK int32
	var a5, O, dL, D, dM, dN, dO, i, dP, ak, P, dQ, dR, dS, v, Q int32
	var w, E, F, dT, dU, a6, dV, dW, R, dX, a7, S, T, U, V, W int32
	var dY, X, al, Y, am, an, dZ, d0, d1, k, l, n, o, p, q, d2 int32
	var d3, d4, d5, d6, d7, u, d8, d9, ea int32
	G = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	r = l0
	c = l1
	e = l2
	j = l3
	ao = G
	ap = G
	x = G
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	h = G
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	y = ao
	s = ap
q:
	bt = m.G1
	if y != 0 {
		goto r
	}
	ar = 1
s:
	if ar == 0 {
		v = c
		Q = e
		w = j
		E = y
		F = x
		goto d
	}
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(h == as) != 0 {
		goto t
	}
	I = y
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	J = I
	d = x
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	f = J
y:
	b7 = m.G1
	if f != 0 {
		goto z
	}
	aE = 1
A:
	if aE == 0 {
		X = c
		al = e
		Y = j
		am = f
		an = d
		goto e
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	g = j
C:
	cE = m.G1
	cF = m.G1
	if cF != 0 {
		goto D
	}
	z = base.B2i32(e == g)
E:
	if z != 0 {
		goto F
	}
	aM = 1
G:
	if aM != 0 {
		goto H
	}
	O = c
I:
	dL = m.G1
	if dL != 0 {
		goto J
	}
	D = r + 12
K:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	i = O
M:
	dP = m.G1
	if dP == 0 {
		goto N
	}
	P = D
O:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
Q:
	dS = m.G1
	if dS == 0 {
		S = i
		T = P
		U = g
		V = f
		W = d
		goto b
	}
	v = i
	Q = P
	w = g
	E = f
	F = d
d:
	dT = m.G1
	if dT == 0 {
		goto R
	}
S:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 7) != 0 {
		goto T
	}
	R = Q
U:
	dX = m.G1
	if R != 0 {
		goto V
	}
	a7 = 1
W:
	if a7 == 0 {
		X = v
		al = R
		Y = w
		am = E
		an = F
		goto e
	}
	S = v
	T = R
	U = w
	V = E
	W = F
b:
	dY = m.G1
	if dY == 0 {
		goto X
	}
	X = S
	al = T
	Y = U
	am = V
	an = W
e:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 8) != 0 {
		goto Y
	}
Z:
	d1 = m.G1
	if d1 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = bd
	c = bj
	e = be
	j = bf
	ao = bg
	ap = bh
	x = bi
	goto m
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = q
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 28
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
	h = bq
	goto o
p:
	bs = m.G0
	aq = bs - 96
	m.G0 = aq
	y = base.B2i32(e == 0)
	s = aq
	goto q
r:
	ar = bt
	goto s
t:
	at = 0
	bv = m.G1
	if bv == 2 {
		goto ab
	}
	H = c
	av = at
ac:
	bC = m.G1
	if bC != 0 {
		goto ad
	}
	Z = 0
ae:
	bD = m.G1
	bE = m.G1
	if bE == 2 {
		goto af
	}
	aw = at
ag:
	if base.B2i32(bD == 0)|base.B2i32(aw == 0) != 0 {
		goto ah
	}
	aa = H
ai:
	bN = m.G1
	if bN == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		k = c
		l = e
		n = j
		o = y
		p = x
		q = 0
		goto a
	}
	I = az
	goto u
ak:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = H
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	az = 0
	goto f
ab:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	bB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	H = bA
	av = bB
	goto ac
ad:
	Z = av
	goto ae
af:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aw = bK
	goto ag
ah:
	m.StepsLeft = b - 1
	bL = Fn3561(m, H)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ak
	}
	aa = bL
	goto ai
aj:
	if aa < 0 {
		ab = Z
		goto g
	}
	ax = aa & 16777215
	bO = *(*int32)(unsafe.Add(a, _consts[71]))
	if bO <= ax {
		ab = 0
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[72])))
	ab = bP
g:
	az = ab
	goto f
v:
	if e == I {
		v = c
		Q = e
		w = j
		E = I
		F = x
		goto d
	}
	base.MemoryFill(m, s, int32(0), int32(90))
	aA = c + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b2&32 != 0 {
		goto al
	}
	aB = aA
am:
	J = aB
	d = b1
	goto w
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b3
	goto am
x:
	aC = 0
	m.StepsLeft = b - 1
	b5 = Fn6965(m, r, J, d, e, j, s, aC, aC)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b6 = m.G1
	if b6 == aD {
		k = c
		l = e
		n = j
		o = J
		p = d
		q = aD
		goto a
	}
	f = b5
	goto y
z:
	aE = b7
	goto A
B:
	aF = 0
	b9 = m.G1
	if b9 == 2 {
		goto an
	}
	K = r
	aH = aF
ao:
	cg = m.G1
	if cg != 0 {
		goto ap
	}
	ac = 0
aq:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto ar
	}
	aI = aF
as:
	if base.B2i32(ch == 0)|base.B2i32(aI == 0) != 0 {
		goto at
	}
	ad = K
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cD = m.G1
	if cD == 1 {
		k = c
		l = e
		n = j
		o = f
		p = d
		q = 2
		goto a
	}
	g = aL
	goto C
aw:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ac
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aL = 0
	goto h
an:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	K = ce
	aH = cf
	goto ao
ap:
	ac = aH
	goto aq
ar:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aI = co
	goto as
at:
	m.StepsLeft = b - 1
	cp = Fn3561(m, K)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aw
	}
	ad = cp
	goto au
av:
	if ad < 0 {
		ae = ac
		goto i
	}
	aJ = ad & 16777215
	cs = *(*int32)(unsafe.Add(a, _consts[71]))
	if cs <= aJ {
		ae = 0
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[72])))
	ae = ct
i:
	aL = ae
	goto h
D:
	z = e
	goto E
F:
	aM = cE
	goto G
H:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 3) != 0 {
		goto ax
	}
	L = c
ay:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 4) != 0 {
		goto az
	}
	a5 = L
aA:
	O = a5
	goto I
ax:
	aN = 0
	cH = m.G1
	if cH == 2 {
		goto aB
	}
	A = c
	aP = aN
aC:
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	aQ = aN
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	af = aP
aG:
	cX = m.G1
	aR = 0
	if base.B2i32(cX == aR)|base.B2i32(aQ == aR) != 0 {
		goto aH
	}
	aS = A
aI:
	c0 = m.G1
	if c0 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	da = m.G1
	if da == 1 {
		k = c
		l = z
		n = g
		o = f
		p = d
		q = 3
		goto a
	}
	L = aU
	goto ay
aB:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aO)))
	cN = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	A = cM
	aP = cN
	goto aC
aK:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = A
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = af
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	aU = 0
	goto j
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aQ = cU
	goto aE
aF:
	m.StepsLeft = b - 1
	cW = Fn6050(m, A)
	a = m.M
	b = m.StepsLeft
	af = cW
	goto aG
aH:
	m.StepsLeft = b - 1
	cY = Fn7550(m, af, A)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aK
	}
	aS = cY
	goto aI
aJ:
	aU = aS
	goto j
az:
	dc = m.G1
	if dc == 2 {
		goto aL
	}
	B = L
	C = g
aM:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	ag = 0
aO:
	dq = m.G1
	if C != 0 {
		goto aP
	}
	aW = 1
aQ:
	if aW != 0 {
		goto aR
	}
	N = B
aS:
	dv = m.G1
	if dv == 0 {
		goto aT
	}
	ai = C
aU:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ag == 1) != 0 {
		goto aV
	}
	a0 = N
aW:
	dA = m.G1
	if dA == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dK = m.G1
	if dK == 1 {
		k = L
		l = z
		n = g
		o = f
		p = d
		q = 4
		goto a
	}
	a5 = aj
	goto aA
aL:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aV)))
	di = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	B = dh
	C = di
	goto aM
k:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a3
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	aj = 0
	goto c
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	ag = dp
	goto aO
aP:
	aW = dq
	goto aQ
aR:
	dr = m.G1
	aX = 0
	if base.B2i32(dr == aX)|base.B2i32(ag == aX) != 0 {
		goto aY
	}
	ah = B
aZ:
	du = m.G1
	if du == 0 {
		goto a0
	}
	N = ah
	goto aS
aY:
	aY = 0
	m.StepsLeft = b - 1
	ds = Fn3590(m, B, aY)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		a1 = B
		a2 = C
		a3 = aY
		goto k
	}
	ah = ds
	goto aZ
a0:
	aj = ah
	goto c
aT:
	dw = *(*int32)(unsafe.Add(a, uint32(C+68)))
	ai = dw & 16777215
	goto aU
aV:
	m.StepsLeft = b - 1
	dy = Fn3590(m, N, ai)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dz = m.G1
	if dz == aZ {
		a1 = N
		a2 = ai
		a3 = aZ
		goto k
	}
	a0 = dy
	goto aW
aX:
	aj = a0
	goto c
J:
	D = z
	goto K
L:
	m.StepsLeft = b - 1
	dN = Fn7519(m, O)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = O
		l = D
		n = g
		o = f
		p = d
		q = 5
		goto a
	}
	i = dN
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	if i == 0 {
		S = i
		T = D
		U = g
		V = f
		W = d
		goto b
	}
	ak = i & 3
	if ak != 0 {
		S = i
		T = ak
		U = g
		V = f
		W = d
		goto b
	}
	P = ak
	goto O
P:
	m.StepsLeft = b - 1
	Fn4460(m, r, i)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		k = i
		l = P
		n = g
		o = f
		p = d
		q = 6
		goto a
	}
	goto Q
R:
	base.MemoryFill(m, s, int32(0), int32(90))
	goto S
T:
	a6 = 0
	m.StepsLeft = b - 1
	dV = Fn6962(m, r, v, w, s, a6, a6)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		k = v
		l = Q
		n = w
		o = E
		p = F
		q = 7
		goto a
	}
	R = dV
	goto U
V:
	a7 = dX
	goto W
X:
	m.G0 = s + 96
	m.StepsLeft = b
	return r
Y:
	m.StepsLeft = b - 1
	Fn6963(m, X, Y, s)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		k = X
		l = al
		n = Y
		o = am
		p = an
		q = 8
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, s, c, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, bf, bg, bh, bi, bj, bk, bl, am, bm, bn, an, ao, ap, aq, bo int32
	var t, j, i, F, l, bp, G, bq, ar, as, H, I, at, o, p, au int32
	var av, u, aw, v, br, ax, bs, bt, J, w, x, q, bu, ay, bv, bw int32
	var y, bx, K, L, z, az, A, aA, N, B, C, O, P, Q, R, S int32
	var aB, T, aC, U, V, W, aD, aE, aF, aG, aH, aI, by, aJ, aK, X int32
	var n, bz, bA, Y, aL, g, bB, k, h, D, aM, aN, aO, aP, bC, r int32
	var bD, aQ, bE, bF, Z, aR, bG, E, aS, bH, bI, aa, aT, aU, aV, bJ int32
	var aW, bK, bL, bM, bN, bO, bP, bQ, e, bR, bS, bT int32
	f = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	s = l0
	c = l1
	ab = f
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
	ak = f
	al = f
f:
	bf = m.G1
	if bf == 2 {
		goto g
	}
	am = f
h:
	bm = m.G1
	if bm == 0 {
		goto i
	}
	t = ab
	j = ac
	i = ae
	F = ag
	l = ai
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	G = t
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	ar = G
	as = aj
	H = ak
	I = al
n:
	at = s
	o = ar
	p = j
	au = ad
	av = af
	u = F
	aw = ah
	v = as
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if br == 0 {
		goto p
	}
	J = at
	w = au
	x = av
	q = aw
q:
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(am == ay) != 0 {
		goto r
	}
	y = x
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	aJ = o
	aK = p
u:
	X = aJ
	n = aK
v:
	bz = m.G1
	if bz != 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bA == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Y == 0 {
		goto a
	}
	if Y == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9842(m, Y)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	aL = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aL
	g = X - n
	if 0 < g {
		goto x
	}
y:
	aa = 0
c:
	aT = aa
z:
	aU = n
	aV = aT
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
C:
	aW = aV
D:
	bK = m.G1
	if bK == 0 {
		goto E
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
	s = a2
	c = be
	ab = a3
	ac = a4
	ad = a5
	ae = a6
	af = a7
	ag = a8
	ah = a9
	ai = ba
	aj = bb
	ak = bc
	al = bd
	goto f
F:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 52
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
	am = bl
	goto h
i:
	bn = m.G0
	an = bn - 32
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = (ao - ap) << 1
	m.StepsLeft = b - 1
	bo = Fn9841(m, aq)
	a = m.M
	b = m.StepsLeft
	t = ap
	j = bo
	i = an
	F = aq
	l = ao
	goto j
k:
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
		G = base.B2i32(uint32(t) < uint32(l))
		goto l
	}
	aW = -5
	goto D
m:
	if G != 0 {
		ar = j
		as = j + F
		H = s + 72
		I = s + 60
		goto n
	}
	X = j
	n = j
	goto v
p:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	J = ax
	w = bt
	x = bs
	q = i + 28
	goto q
r:
	m.StepsLeft = b - 1
	bv = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, q, l, i, J)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto F
	}
	y = bv
	goto s
t:
	if 0 < y {
		goto G
	}
	V = o
	W = p
	aD = w
	aE = y
	aF = u
	aG = q
	aH = v
H:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+28))
	by = base.B2i32(uint32(aI) < uint32(l))
	if uint32(aI) < uint32(l) {
		at = by
		o = V
		p = W
		au = aD
		av = aE
		u = aF
		aw = aG
		v = aH
		goto o
	}
	aJ = V
	aK = W
	goto u
G:
	K = i
	L = o
	z = p
	az = y
	A = u
	aA = q
	N = v
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N) <= uint32(L) {
		goto J
	}
	O = L
	P = z
	Q = A
	R = aA
	S = N
K:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aB)
	T = 1
	aC = O + T
	U = az - T
	if U != 0 {
		K = K + T
		L = aC
		z = P
		az = U
		A = Q
		aA = R
		N = S
		goto I
	}
	V = aC
	W = P
	aD = aB
	aE = U
	aF = Q
	aG = R
	aH = S
	goto H
J:
	B = A << 1
	m.StepsLeft = b - 1
	C = Fn9844(m, z, B)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		aU = z
		aV = -5
		goto A
	}
	O = C + A
	P = C
	Q = B
	R = B
	S = C + B
	goto K
w:
	aT = X
	goto z
x:
	bB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = bB - k
	D = h + g
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = 0
	if base.B2i32(D < 24)&base.B2i32(aM <= aN) == aN {
		goto L
	}
	aR = k + h
	if g != 0 {
		goto M
	}
N:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(g+aR))) = uint8(bG)
d:
	bI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bI + h + g
	goto y
b:
	aS = E + h
	if g != 0 {
		goto O
	}
P:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(g+aS))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(c+4))) = E
	goto d
L:
	aO = D + 16
	if aO <= aM {
		goto Q
	}
	if c+20 == k {
		goto R
	}
	aQ = D + 17
	if k != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bF = Fn9841(m, aQ)
	a = m.M
	b = m.StepsLeft
	Z = bF
T:
	if Z != 0 {
		E = Z
		goto b
	}
	aa = -5
	goto c
Q:
	aP = k + h
	if g != 0 {
		goto U
	}
V:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+aP))) = uint8(bC)
	goto d
U:
	base.MemoryCopy(m, aP, n, g)
	goto V
R:
	m.StepsLeft = b - 1
	r = Fn9841(m, D+17)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto W
	}
	if h <= 0 {
		E = r
		goto b
	}
	if h != 0 {
		goto X
	}
Y:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(r+h))) = uint8(bD)
	E = r
	goto b
W:
	aa = -5
	goto c
X:
	base.MemoryCopy(m, r, k, h)
	goto Y
S:
	m.StepsLeft = b - 1
	bE = Fn9844(m, k, aQ)
	a = m.M
	b = m.StepsLeft
	Z = bE
	goto T
M:
	base.MemoryCopy(m, aR, n, g)
	goto N
O:
	base.MemoryCopy(m, aS, n, g)
	goto P
B:
	m.StepsLeft = b - 1
	Fn9842(m, aU)
	a = m.M
	b = m.StepsLeft
	goto C
E:
	m.G0 = i + 32
	m.StepsLeft = b
	return aW
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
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
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aL = Fn5894(m, u)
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
	aQ = Fn5894(m, w)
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
	aT = Fn7649(m, o, v, B, ab)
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
	Fn8594(m, C, ac, 2)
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
	a2 = Fn6812(m, l, p, q, D, 0)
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
	a8 = Fn7649(m, o, E, F, ah)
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
	bc = Fn5894(m, G)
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
	bf = Fn7649(m, o, H, am, 0)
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
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aH = Fn7823(m, v, w, 24576)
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
	aN = Fn3561(m, c)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[71]))
	if aQ <= ac {
		A = 0
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[72])))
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
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aZ = Fn7550(m, r, c)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	G = a5
	H = a4
	goto D
E:
	m.StepsLeft = b - 1
	a7 = Fn7520(m, G, 0, h, H)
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
	Fn7824(m, c, s, t, g)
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
	bf = Fn7825(m, c, I, g)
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
	bk = *(*int32)(unsafe.Add(a, _consts[96]))
	S = bk
	goto S
T:
	m.StepsLeft = b - 1
	Fn3986(m, S, 16816166, f)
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
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aS, aT, aU, aV, aW, p, aX, aY, aZ, a0, a1, a2, a3, d, e int32
	var c, ad, ae, af, h, a4, a5, a6, a7, a8, a9, ba, f, bb, bc, ag int32
	var ah, g, C, x, bd, D, be, ai, aj, ak, K, L, bf, al, bg, u int32
	var v, bh, bi, bj, bk, bl, bm, bn, bo, y, bp, bq, br, bs, bt, bu int32
	var bv, am, bw, bx, by, N, bz, an, ao, bA, bB, bC, bD, bE, bF, bG int32
	var ap, bH, bI, bJ, bK, bL, aq, bM, bN, ar, bO, bP, bQ, bR, bS, bT int32
	var bU, q, bV, bW, bX, bY, bZ, b0, b1, O, b2, P, b3, b4, as, at int32
	var au, Q, b5, av, b6, b7, b8, aw, b9, ca, ax, cb, cc, cd, ce, cf int32
	var ay, cg, ch, ci, cj, ck, cl, az, E, cm, R, cn, co, cp, z, cq int32
	var S, cr, cs, r, ct, cu, cv, cw, cx, cy, aA, cz, cA, T, F, cB int32
	var cC, cD, cE, cF, cG, cH, U, cI, aB, cJ, cK, V, cL, cM, aC, cN int32
	var aD, aE, cO, cP, cQ, cR, cS, cT, aF, cU, cV, cW, cX, A, B, aG int32
	var aH, cY, W, s, G, cZ, aI, aJ, aK, X, Y, c0, aL, c1, c2, Z int32
	var c3, H, I, c4, J, c5, c6, c7, aa, c8, ab, aM, aN, aO, ac, aP int32
	var aQ, c9, aR, da, db, i, j, k, l, n, o, dc, dd, de, df, dg int32
	var dh, t, di, dj, dk int32
	_ = cM
	w = 0
	aS = m.G1
	if aS == 2 {
		goto k
	}
	d = l0
	e = l1
	c = l2
	ad = w
	ae = w
	af = w
	h = w
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	f = w
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	g = ad
	C = ae
	x = af
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	D = C
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	K = g
	L = D
t:
	bf = m.G1
	al = 0
	if base.B2i32(bf == al)|base.B2i32(f == al) != 0 {
		goto u
	}
v:
	u = K
	v = L
c:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	az = u
	E = v
A:
	cm = m.G1
	if cm != 0 {
		goto B
	}
	R = base.B2i32(d != 1)
C:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	z = R
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	r = E
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	A = d
	B = e
	aG = z
	aH = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto K
	}
	s = aG
	G = aH
L:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	Y = G
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	Z = s
P:
	c3 = m.G1
	if c3 == 0 {
		goto Q
	}
R:
	H = Z
	I = Y
S:
	c4 = m.G1
	if c4 != 0 {
		goto T
	}
	J = B + 4
U:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	aa = H
W:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	aM = A
Y:
	aN = aM
	aO = J
	ac = aa
	aP = r
	aQ = I
Z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
e:
	db = m.G1
	if db == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aX
	e = a3
	c = aY
	ad = aZ
	ae = a0
	af = a1
	h = a2
	goto l
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = o
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 28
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
	bc = m.G0
	ag = bc - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ah
	C = base.B2i32(ah&542720 == 0)
	x = ag
	goto p
q:
	if C != 0 {
		az = g
		E = C
		goto A
	}
	D = base.B2i32(c == 0)
	goto r
s:
	if D != 0 {
		u = g
		v = D
		goto c
	}
	ai = c & 3
	if ai != 0 {
		u = g
		v = ai
		goto c
	}
	aj = base.B2i32(g&16415 != 16389)
	if g&16415 != 16389 {
		u = g
		v = aj
		goto c
	}
	ak = g & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	K = ak
	L = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn4098(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = d
		j = e
		k = K
		l = L
		n = h
		o = 0
		goto a
	}
	goto v
w:
	bi = m.G1
	if bi == 2 {
		goto ac
	}
	y = c
ad:
	bp = m.G1
	if bp == 2 {
		goto ae
	}
	am = 0
af:
	bw = m.G1
	if bw == 0 {
		goto ag
	}
	N = y
ah:
	bz = m.G1
	an = 0
	if base.B2i32(bz == an)|base.B2i32(am == an) != 0 {
		goto ai
	}
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
b:
	aq = 1
	bM = m.G1
	if bM == aq {
		i = d
		j = e
		k = u
		l = v
		n = h
		o = aq
		goto a
	}
	goto x
ac:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	y = bo
	goto ad
al:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ap
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = N
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ap
	goto b
ae:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	am = bv
	goto af
ag:
	if y == 0 {
		goto b
	}
	if y&3 != 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if bx&8 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[80]))
	N = by
	goto ah
ai:
	ao = 0
	m.StepsLeft = b - 1
	Fn3986(m, N, 16901031, ao)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto al
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ar = 0
	bO = m.G1
	if bO == 2 {
		goto am
	}
	q = c
an:
	bV = m.G1
	if bV == 2 {
		goto ao
	}
	O = ar
ap:
	b2 = m.G1
	if b2 != 0 {
		goto aq
	}
	P = base.B2i32(q == 0)
ar:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto as
	}
	if P != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as&2048 != 0 {
		goto d
	}
	at = base.B2i32(as&16415 != 16389)
at:
	if at != 0 {
		goto au
	}
	au = 1
av:
	Q = 0
	b5 = m.G1
	if base.B2i32(b5 == Q)|base.B2i32(O == Q) != 0 {
		goto aw
	}
	av = Q
ax:
	if av != 0 {
		goto ay
	}
az:
	b7 = m.G1
	if b7 == 0 {
		goto f
	}
d:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(O == 1) != 0 {
		goto aA
	}
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
f:
	cl = m.G1
	if cl == 1 {
		i = d
		j = e
		k = u
		l = v
		n = h
		o = 2
		goto a
	}
	goto z
am:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	q = bU
	goto an
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + ay
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + ay
	goto f
ao:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	O = b1
	goto ap
aq:
	P = ar
	goto ar
as:
	at = P
	goto at
au:
	au = b3
	goto av
aw:
	av = au
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn7557(m, q)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ax = 0
		goto g
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4096(m, q)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b9 = m.G1
	if b9 == aw {
		ax = aw
		goto g
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	R = az
	goto C
D:
	if R == 0 {
		goto aD
	}
	if d < 2 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	z = cp
	goto E
aD:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = d
	aO = e
	ac = co
	aP = E
	aQ = h
	goto Z
F:
	S = 0
	m.StepsLeft = b - 1
	cr = Fn7520(m, S, S, S, z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = d
		j = e
		k = z
		l = E
		n = h
		o = 3
		goto a
	}
	r = cr
	goto G
H:
	cu = m.G1
	if cu == 2 {
		goto aE
	}
	T = r
	F = c
aF:
	cB = m.G1
	if cB == 2 {
		goto aG
	}
	U = 0
aH:
	cI = m.G1
	aB = 0
	if base.B2i32(cI == aB)|base.B2i32(U == aB) != 0 {
		goto aI
	}
	V = F
aJ:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(U == 1) != 0 {
		goto aK
	}
h:
	cX = m.G1
	if cX == 1 {
		i = d
		j = e
		k = z
		l = r
		n = h
		o = 4
		goto a
	}
	goto I
aE:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	cA = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	T = cz
	F = cA
	goto aF
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aE
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = T
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto h
aG:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	U = cH
	goto aH
aI:
	m.StepsLeft = b - 1
	cJ = Fn3561(m, F)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aD = F
		aE = 0
		goto i
	}
	V = cJ
	goto aJ
aK:
	m.StepsLeft = b - 1
	cM = Fn3590(m, T, V)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cN = m.G1
	if cN == aC {
		aD = V
		aE = aC
		goto i
	}
	goto h
K:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	s = W
	G = base.B2i32(W == 0)
	goto L
M:
	if G != 0 {
		X = G
		goto j
	}
	aI = s & 3
	if aI != 0 {
		X = aI
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = base.B2i32(aJ&31 == 5)
	if aJ&31 == 5 {
		H = s
		I = aK
		goto S
	}
	X = aK
j:
	Y = X
	goto N
O:
	aL = 5
	m.StepsLeft = b - 1
	c1 = Fn6087(m, s, aL, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = A
		j = B
		k = s
		l = r
		n = Y
		o = aL
		goto a
	}
	Z = c1
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	goto R
T:
	J = B
	goto U
V:
	m.StepsLeft = b - 1
	c6 = Fn7626(m, r, H)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = A
		j = J
		k = H
		l = r
		n = I
		o = 6
		goto a
	}
	aa = c6
	goto W
X:
	ab = A - 1
	if ab != 0 {
		A = ab
		B = J
		aG = aa
		aH = I
		goto J
	}
	aM = ab
	goto Y
aa:
	aR = 0
	m.StepsLeft = b - 1
	Fn7645(m, c, aR, aR, ac)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = aN
		j = aO
		k = ac
		l = aP
		n = aQ
		o = 7
		goto a
	}
	goto e
ab:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn7830(m *base.Module, l0 int32) int32 {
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
	ag = 16860535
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
	b9 = Fn8755(m, E, G, aj, aj)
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
	ce = Fn7940(m, G)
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
	cd = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[97])))
	ak = u
	al = cd
	goto h
at:
	m.StepsLeft = b - 1
	Fn4033(m, E, ag, am, e)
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
	ao = 16860535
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
	cP = Fn8755(m, J, L, ar, ar)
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
	cU = Fn7940(m, L)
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
	cT = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[97])))
	as = x
	at = cT
	goto l
aI:
	m.StepsLeft = b - 1
	Fn4033(m, J, ao, au, f)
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
	de = Fn3561(m, d)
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
	dh = *(*int32)(unsafe.Add(a, _consts[71]))
	if dh <= bh {
		av = 0
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(bh<<4)+uint32(_consts[72])))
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
	dn = Fn7533(m, T, V, U)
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
	dv = Fn6958(m, z)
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
	Fn4127(m, aB, 6, 10)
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
	Fn3989(m, aa, bu)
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
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bv, bw, bx, by, bz, c, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, l, n, aa, ab, A, f, ay, az, aA, aB, aC, bL, bM, bN int32
	var bO, bP, bQ, bR, o, bS, bT, aD, aE, B, ac, r, bU, aF, aG, ad int32
	var i, j, bV, C, bW, aH, bX, bY, g, bZ, D, b0, E, b1, aI, aJ int32
	var b2, aK, b3, b4, b5, b6, b7, aL, b8, b9, F, aM, ca, cb, cc, cd int32
	var ce, cf, cg, aN, ch, ci, G, cj, aO, ae, ck, cl, p, cm, aP, cn int32
	var aQ, co, cp, cq, cr, cs, ct, aR, cu, cv, cw, aS, aT, cx, aU, aV int32
	var e, cy, H, cz, h, cA, af, cB, cC, cD, cE, cF, I, cG, cH, cI int32
	var cJ, ag, J, aW, aX, cK, cL, cM, cN, cO, cP, cQ, aY, cR, cS, ah int32
	var ai, K, cT, aZ, cU, cV, a0, cW, cX, a1, cY, cZ, c0, c1, c2, c3 int32
	var L, c4, c5, c6, a2, c7, N, c8, c9, a3, s, da, aj, db, dc, dd int32
	var de, df, O, dg, dh, di, dj, ak, P, a4, a5, dk, dl, dm, dn, do int32
	var dp, dq, a6, dr, ds, al, am, Q, dt, a7, du, dv, a8, dw, dx, a9 int32
	var dy, dz, dA, dB, dC, dD, R, dE, dF, dG, ba, dH, S, dI, bb, bc int32
	var t, bd, dJ, be, bf, T, an, dK, ao, dL, dM, dN, dO, dP, U, dQ int32
	var dR, dS, dT, ap, V, bg, bh, dU, dV, dW, dX, dY, dZ, d0, bi, d1 int32
	var d2, aq, ar, W, d3, bj, d4, d5, bk, d6, d7, bl, d8, d9, ea, eb int32
	var ec, ed, X, ee, ef, eg, bm, eh, Y, ei, ej, bn, q, u, v, ek int32
	var bo, bp, bq, as, at, au, el, em, Z, br, bs, bt, av, aw, en, bu int32
	var ax, eo, w, x, y, z, ep, eq, er, es, et, eu, d, ev, ew, ex int32
	k = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	l = l0
	n = l1
	aa = l2
	ab = l3
	A = l4
	f = l5
	ay = k
	az = k
	aA = k
	aB = k
	aC = k
k:
	bL = m.G1
	if bL == 2 {
		goto l
	}
	o = k
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	B = ay
	ac = aA
	r = aC
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	aF = ac
q:
	aG = B
	ad = az
	i = aF
	j = aB
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = m.G1
	if bV != 0 {
		goto s
	}
	C = r + 12
t:
	bW = m.G1
	aH = 0
	if base.B2i32(bW == aH)|base.B2i32(o == aH) != 0 {
		goto u
	}
	g = C
v:
	bZ = m.G1
	if bZ != 0 {
		goto w
	}
	D = base.B2i32(uint32(g) < 256)
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	E = D
z:
	b1 = m.G1
	if b1|E == 0 {
		goto A
	}
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	aU = E
C:
	aV = g
	e = aU
D:
	cy = m.G1
	if cy != 0 {
		goto E
	}
	H = base.B2i32(A == 0)
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	h = H
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	N = j
J:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	s = N
L:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	S = e
N:
	dI = m.G1
	if dI == 0 {
		goto O
	}
	bc = h
	t = S
	bd = s
P:
	dJ = m.G1
	if dJ == 0 {
		goto Q
	}
	T = bc
	an = bd
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 4) != 0 {
		goto S
	}
	Y = t
T:
	ei = m.G1
	if ei == 0 {
		goto U
	}
	bn = Y
V:
	q = T
	u = bn
	v = an
b:
	ek = m.G1
	if ek == 0 {
		goto W
	}
	bq = q
X:
	as = bq
	at = u
	au = v
c:
	el = m.G1
	if el == 0 {
		goto Y
	}
	bs = as
	bt = i
Z:
	av = bs
	aw = bt
d:
	en = m.G1
	if en != 0 {
		goto aa
	}
	bu = aw - l
ab:
	ax = bu
e:
	eo = m.G1
	if eo == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = bA
	n = bK
	aa = bB
	ab = bC
	A = bD
	f = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
	aC = bJ
	goto k
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = z
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 44
	m.StepsLeft = b
	return 0
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	o = bR
	goto m
n:
	bT = m.G0
	aD = bT - 16
	m.G0 = aD
	aE = 0
	B = aE
	ac = base.B2i32(l == aE)
	r = aD
	goto o
p:
	if ac != 0 {
		ax = B
		goto e
	}
	if uint32(n) <= uint32(l) {
		ax = B
		goto e
	}
	aF = l
	goto q
s:
	C = aG
	goto t
u:
	m.StepsLeft = b - 1
	bX = Fn3604(m, i, n, C, aa)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		w = C
		x = ad
		y = j
		z = 0
		goto a
	}
	g = bX
	goto v
w:
	D = ad
	goto x
y:
	if D != 0 {
		q = g
		u = D
		v = j
		goto b
	}
	E = base.B2i32(1073741823 < uint32(g))
	goto z
A:
	aI = 1
	aJ = g << (uint(aI) % 32)
	aV = aJ
	e = aJ | aI
	goto D
B:
	aK = 0
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	F = g
	aM = aK
ae:
	ca = m.G1
	if ca == 2 {
		goto af
	}
	aN = aK
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	G = aM
ai:
	cj = m.G1
	aO = 0
	if base.B2i32(cj == aO)|base.B2i32(aN == aO) != 0 {
		goto aj
	}
	p = G
ak:
	cm = m.G1
	if cm == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 1
	cx = m.G1
	if cx == aT {
		w = g
		x = E
		y = j
		z = aT
		goto a
	}
	aU = aS
	goto C
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	F = b8
	aM = b9
	goto ae
am:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = G
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aS = 0
	goto f
af:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aN = cg
	goto ag
ah:
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	G = ci
	goto ai
aj:
	ae = 1
	m.StepsLeft = b - 1
	ck = Fn3245(m, G, ae, ae)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == ae {
		goto am
	}
	p = ck
	goto ak
al:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if aP&16384 != 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = F
	aQ = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aQ
	aS = p
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = aP&-16744449 | 32768
	aQ = F
	goto ao
E:
	H = aV
	goto F
G:
	if H != 0 {
		bc = H
		t = e
		bd = j
		goto P
	}
	h = 256
	goto H
I:
	af = 0
	cB = m.G1
	if cB == 2 {
		goto ap
	}
	ag = A
	J = e
	aW = af
	aX = af
aq:
	cK = m.G1
	if cK == 2 {
		goto ar
	}
	aY = af
as:
	cR = m.G1
	if cR == 0 {
		goto at
	}
	ai = aW
	K = aX
au:
	cT = m.G1
	aZ = 0
	if base.B2i32(cT == aZ)|base.B2i32(aY == aZ) != 0 {
		goto av
	}
	a0 = J
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c7 = m.G1
	if c7 == 1 {
		w = h
		x = e
		y = j
		z = 2
		goto a
	}
	N = a2
	goto J
ap:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ag = cG
	J = cH
	aW = cJ
	aX = cI
	goto aq
ay:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ai
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a2 = 0
	goto g
ar:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aY = cQ
	goto as
at:
	cS = m.G0
	ah = cS - 16
	m.G0 = ah
	ai = ah + 12
	K = ah
	goto au
av:
	m.StepsLeft = b - 1
	cU = Fn4752(m, ag, J, ai)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto ay
	}
	a0 = cU
	goto aw
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.G0 = K + 16
	if a0 != 0 {
		goto az
	}
	a1 = 2
aA:
	a2 = a1
	goto g
az:
	a1 = cX
	goto aA
K:
	c9 = base.B2i32(N == 2)
	if N == 2 {
		q = h
		u = e
		v = c9
		goto b
	}
	a3 = base.B2i32(f == 0)
	if f == 0 {
		as = h
		at = e
		au = a3
		goto c
	}
	s = a3
	goto L
M:
	aj = 0
	db = m.G1
	if db == 2 {
		goto aB
	}
	ak = f
	P = e
	a4 = aj
	a5 = aj
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	a6 = aj
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
	am = a4
	Q = a5
aG:
	dt = m.G1
	a7 = 0
	if base.B2i32(dt == a7)|base.B2i32(a6 == a7) != 0 {
		goto aH
	}
	a8 = P
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		w = h
		x = e
		y = s
		z = 3
		goto a
	}
	S = ba
	goto N
aB:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	di = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ak = dg
	P = dh
	a4 = dj
	a5 = di
	goto aC
aK:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = am
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	ba = 0
	goto h
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a6 = dq
	goto aE
aF:
	ds = m.G0
	al = ds - 16
	m.G0 = al
	am = al + 12
	Q = al
	goto aG
aH:
	m.StepsLeft = b - 1
	du = Fn4752(m, ak, P, am)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aK
	}
	a8 = du
	goto aI
aJ:
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.G0 = Q + 16
	if a8 != 0 {
		goto aL
	}
	a9 = 2
aM:
	ba = a9
	goto h
aL:
	a9 = dx
	goto aM
O:
	bb = base.B2i32(S != 2)
	if S != 2 {
		q = h
		u = bb
		v = s
		goto b
	}
	as = h
	at = bb
	au = s
	goto c
Q:
	be = 256
	bf = base.B2i32(f == 0)
	if f == 0 {
		q = be
		u = t
		v = bf
		goto b
	}
	T = be
	an = bf
	goto R
S:
	ao = 0
	dL = m.G1
	if dL == 2 {
		goto aN
	}
	ap = f
	V = t
	bg = ao
	bh = ao
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	bi = ao
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	ar = bg
	W = bh
aS:
	d3 = m.G1
	bj = 0
	if base.B2i32(d3 == bj)|base.B2i32(bi == bj) != 0 {
		goto aT
	}
	bk = V
aU:
	d6 = m.G1
	if d6 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eh = m.G1
	if eh == 1 {
		w = T
		x = t
		y = an
		z = 4
		goto a
	}
	Y = bm
	goto T
aN:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(U)))
	dR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ap = dQ
	V = dR
	bg = dT
	bh = dS
	goto aO
aW:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ar
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bm = 0
	goto i
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bi = d0
	goto aQ
aR:
	d2 = m.G0
	aq = d2 - 16
	m.G0 = aq
	ar = aq + 12
	W = aq
	goto aS
aT:
	m.StepsLeft = b - 1
	d4 = Fn4752(m, ap, V, ar)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aW
	}
	bk = d4
	goto aU
aV:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.G0 = W + 16
	if bk != 0 {
		goto aX
	}
	bl = 2
aY:
	bm = bl
	goto i
aX:
	bl = d7
	goto aY
U:
	ej = base.B2i32(Y != 2)
	if Y != 2 {
		av = T
		aw = i
		goto d
	}
	bn = ej
	goto V
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ab+q))))
	bp = base.B2i32(bo == 0)
	if bo == 0 {
		av = bp
		aw = i
		goto d
	}
	bq = bp
	goto X
Y:
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Z = i + em
	br = base.B2i32(uint32(Z) < uint32(n))
	if uint32(Z) < uint32(n) {
		aG = br
		ad = at
		i = Z
		j = au
		goto r
	}
	bs = br
	bt = Z
	goto Z
aa:
	bu = av
	goto ab
ac:
	m.G0 = r + 16
	m.StepsLeft = b
	return ax
}
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if C == 18083984 {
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
	Fn4012(m, i, 18083984)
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
	aN = *(*int32)(unsafe.Add(a, _consts[86]))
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
	aQ = Fn8033(m, e, c, g, I, J)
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
	Fn8037(m, H, ac)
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
	Fn4013(m, l, 16867510)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	R = a3
	goto H
I:
	m.StepsLeft = b - 1
	Fn3986(m, R, 16895648, q)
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
func Fn8168(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cn, co, cp, cq, cr, s, cs, ct, cu, cv, cw, cx, d, a8, av int32
	var a9, aw, J, cy, cz, cA, cB, cC, cD, cE, g, cF, cG, ba, bb, z int32
	var K, cH, bc, ax, cI, bd, be, A, c, cJ, bf, L, cK, cL, cM, cN int32
	var cO, N, cP, cQ, cR, cS, O, bg, bh, bi, cT, cU, cV, cW, cX, cY int32
	var cZ, ay, c0, c1, az, P, Q, aA, c2, bj, c3, c4, R, c5, c6, bk int32
	var bl, c7, c8, bm, c9, bn, bo, da, bp, bq, db, dc, dd, de, df, dg int32
	var S, dh, di, dj, br, dk, B, dl, T, dm, U, dn, do, dp, dq, dr int32
	var V, ds, dt, du, dv, h, t, C, bs, dw, dx, dy, dz, dA, dB, dC int32
	var aB, dD, u, dE, dF, bt, bu, bv, W, X, dG, aC, bw, dH, bx, dI int32
	var dJ, dK, by, dL, bz, Y, Z, dM, dN, aD, dO, bA, dP, dQ, bB, bC int32
	var bD, bE, dR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, bF, bG, d0, e int32
	var d1, aE, bH, ab, ac, i, aF, d2, ad, d3, d4, d5, d6, d7, D, d8 int32
	var d9, ea, eb, ec, aG, ae, bI, aH, bJ, ed, ee, ef, eg, eh, ei, ej int32
	var aI, ek, bK, aJ, aK, aL, el, bL, em, en, v, eo, bM, ep, eq, bN int32
	var aM, er, bO, es, et, bP, bQ, bR, eu, ev, ew, ex, ey, ez, E, eA int32
	var eB, eC, bS, eD, f, eE, bT, af, w, eF, ag, eG, bU, eH, eI, eJ int32
	var eK, eL, ah, eM, eN, eO, eP, aN, aO, F, bV, eQ, eR, eS, eT, eU int32
	var eV, eW, bW, eX, eY, aP, aQ, eZ, bX, e0, e1, bY, e2, e3, e4, e5 int32
	var e6, e7, e8, ai, e9, fa, fb, bZ, fc, b0, b1, fd, fe, G, ff, fg int32
	var aj, fh, aR, fi, fj, fk, fl, fm, aS, fn, fo, fp, ak, b2, aT, fq int32
	var fr, fs, ft, fu, fv, fw, al, fx, fy, b3, x, fz, b4, b5, fA, fB int32
	var H, fC, fD, fE, b6, I, am, b7, fF, fG, fH, b8, fI, b9, aU, fJ int32
	var an, fK, ca, fL, fM, cb, cc, fN, aV, aW, aX, fO, fP, fQ, fR, fS int32
	var fT, aY, fU, fV, fW, cd, fX, j, fY, fZ, f0, ce, ao, f1, cf, f2 int32
	var f3, f4, f5, f6, ap, f7, f8, f9, ga, aZ, a0, aq, cg, gb, gc, gd int32
	var ge, gf, gg, gh, ch, gi, gj, a1, a2, gk, ci, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, ar, gv, gw, gx, gy, a3, gz, gA, cj, gB, gC, gD int32
	var gE, gF, as, gG, gH, gI, gJ, a4, a5, at, ck, gK, gL, gM, gN, gO int32
	var gP, gQ, cl, gR, gS, a6, a7, gT, cm, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, au, g3, g4, g5, g6, g7, k, l, n, o, p, q, g8, g9 int32
	var ha, hb, hc, hd, y, he, hf, hg int32
	var hh int64
	_, _ = gl, gU
	r = 0
	cn = m.G1
	if cn == 2 {
		goto r
	}
	d = l0
	a8 = r
	av = r
	a9 = r
	aw = r
	J = r
s:
	cy = m.G1
	if cy == 2 {
		goto t
	}
	g = r
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	A = a8
	c = a9
w:
	cJ = m.G1
	bf = 0
	if base.B2i32(cJ == bf)|base.B2i32(g == bf) != 0 {
		goto x
	}
	B = av
y:
	dl = m.G1
	if dl != 0 {
		goto z
	}
	T = 16903740
A:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	e = A
C:
	d1 = m.G1
	if d1 == 0 {
		goto D
	}
	ac = d
	i = T
	aF = J
E:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	f = ac
G:
	eE = m.G1
	if eE == 0 {
		goto H
	}
	af = B
	w = aF
I:
	eF = m.G1
	if eF == 0 {
		goto J
	}
	ag = af
K:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	b0 = ag
M:
	b1 = b0
N:
	fd = m.G1
	if fd == 0 {
		goto O
	}
	G = b1
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	aj = e
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	j = aj
T:
	fY = m.G1
	if fY == 0 {
		goto U
	}
	ao = j
V:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	a3 = ao
f:
	gz = m.G1
	if gz == 0 {
		goto Y
	}
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
ab:
	g7 = m.G1
	if g7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cs
	a8 = cx
	av = cu
	a9 = ct
	aw = cv
	J = cw
	goto s
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = q
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	m.StepsLeft = b
	return 0
t:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	g = cE
	goto u
v:
	cG = m.G0
	ba = cG + -64
	m.G0 = ba
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	z = d + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K == 0 {
		goto ad
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cH&8220 != 0 {
		goto ae
	}
	bd = K
af:
	be = bd
ag:
	A = be
	c = ba
	goto w
g:
	switch d {
	case 0:
		z = 18723716
		goto b
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if d&1 != 0 {
		goto aj
	}
	bb = 18725212
ak:
	z = bb
	goto b
ai:
	z = 18723712
	goto b
ah:
	z = 18723708
	goto b
aj:
	bb = 18723644
	goto ak
ad:
	be = 0
	goto ag
ae:
	bc = K
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if cI&8220 != 0 {
		bc = ax
		goto al
	}
	bd = ax
	goto af
x:
	L = 0
	cK = m.G1
	if cK == 2 {
		goto am
	}
	O = A
	bg = L
	bh = L
	bi = L
an:
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	ay = L
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	P = bg
	Q = bh
	aA = bi
ar:
	c2 = m.G1
	bj = 0
	if base.B2i32(c2 == bj)|base.B2i32(ay == bj) != 0 {
		goto as
	}
	R = O
at:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto au
	}
	bk = base.B2i32(R == 2)
av:
	if bk != 0 {
		goto aw
	}
	bl = 1
ax:
	if bl != 0 {
		goto ay
	}
	bo = P
az:
	da = m.G1
	if da == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		k = d
		l = A
		n = av
		o = aw
		p = J
		q = 0
		goto a
	}
	B = br
	goto y
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cP
	bg = cS
	bh = cQ
	bi = cR
	goto an
i:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bq
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = P
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	br = 0
	goto h
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ay = cZ
	goto ap
aq:
	c1 = m.G0
	az = c1 - 16
	m.G0 = az
	P = 2
	Q = az + 15
	aA = az
	goto ar
as:
	m.StepsLeft = b - 1
	c3 = Fn8423(m, O, Q, 4637)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bp = O
		bq = 0
		goto i
	}
	R = c3
	goto at
au:
	bk = Q
	goto av
aw:
	bl = c5
	goto ax
ay:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(ay == 1) != 0 {
		goto aB
	}
	bn = P
aC:
	bo = bn
	goto az
aB:
	m.StepsLeft = b - 1
	c8 = Fn7553(m, R)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c9 = m.G1
	if c9 == bm {
		bp = R
		bq = bm
		goto i
	}
	bn = c8
	goto aC
aA:
	m.G0 = aA + 16
	br = bo
	goto h
z:
	T = aw
	goto A
B:
	U = 0
	dn = m.G1
	if dn == 2 {
		goto aD
	}
	h = d
	t = 18088032
	C = U
	bs = U
aE:
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	aB = U
aG:
	dD = m.G1
	if dD != 0 {
		goto aH
	}
	u = base.B2i32(h == 0)
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	bv = U
	W = C
	X = u
aK:
	dG = m.G1
	if dG == 0 {
		goto aL
	}
aM:
	dH = m.G1
	bx = 0
	if base.B2i32(dH == bx)|base.B2i32(aB == bx) != 0 {
		goto aN
	}
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	Y = W
	Z = X
c:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	aD = t
aT:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aB == 1) != 0 {
		goto aU
	}
aV:
	dQ = m.G1
	if dQ == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = 1
	d0 = m.G1
	if d0 == bG {
		k = d
		l = A
		n = B
		o = T
		p = J
		q = bG
		goto a
	}
	e = bF
	goto C
aD:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	dt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	du = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+12))
	h = ds
	t = dt
	C = dv
	bs = du
	goto aE
k:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bE
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bF = 0
	goto j
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aB = dC
	goto aG
aH:
	u = bs
	goto aI
aJ:
	if u != 0 {
		Y = C
		Z = u
		goto c
	}
	if h&3 != 0 {
		Y = C
		Z = u
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if dF&31 != 12 {
		Y = C
		Z = u
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bu = bt & -2
	bv = bu
	W = bt
	X = bu
	goto aK
aL:
	aC = bv
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aC {
		goto aQ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC+52)))
	if bw != 0 {
		aC = bw
		goto aX
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4012(m, X, t)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bB = t
		bC = W
		bD = X
		bE = 0
		goto k
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	by = h + 20
	if W&1 != 0 {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dL
aZ:
	bF = bz
	goto j
aY:
	bz = by
	goto aZ
aS:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = dN
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4013(m, h, aD)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dP = m.G1
	if dP == bA {
		bB = aD
		bC = Y
		bD = Z
		bE = bA
		goto k
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	switch aE&3 - 1 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		ab = T
		goto d
	default:
	}
	if aE&16 != 0 {
		goto a2
	}
	bH = 16837053
a3:
	ab = bH
d:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	ac = c + 48
	i = ab
	aF = aE
	goto E
a0:
	ab = 16833848
	goto d
a1:
	ab = 16825856
	goto d
a2:
	bH = 16858857
	goto a3
F:
	ad = 0
	d3 = m.G1
	if d3 == 2 {
		goto a4
	}
	aG = 16834935
	ae = ac
	bI = ad
	aH = ad
	bJ = ad
a5:
	ed = m.G1
	if ed == 2 {
		goto a6
	}
	aI = ad
a7:
	ek = m.G1
	if ek == 0 {
		goto a8
	}
	aK = bI
	aL = bJ
a9:
	el = m.G1
	bL = 0
	if base.B2i32(el == bL)|base.B2i32(aI == bL) != 0 {
		goto ba
	}
	v = aK
bb:
	eo = m.G1
	if eo == 0 {
		goto bc
	}
	aM = aH
bd:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aI == 1) != 0 {
		goto be
	}
bf:
	et = m.G1
	if et == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		k = ac
		l = e
		n = B
		o = i
		p = aF
		q = 2
		goto a
	}
	f = bS
	goto G
a4:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aG = d8
	ae = ec
	bI = d9
	aH = ea
	bJ = eb
	goto a5
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aL
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	bS = 0
	goto l
a6:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aI = ej
	goto a7
a8:
	bK = m.G0
	aJ = bK - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ae
	aK = bK
	aL = aJ
	goto a9
ba:
	m.StepsLeft = b - 1
	em = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bP = aK
		bQ = aH
		bR = 0
		goto m
	}
	v = em
	goto bb
bc:
	bM = v + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ep&32 != 0 {
		goto bh
	}
	bN = bM
bi:
	aM = bN
	goto bd
bh:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = eq
	goto bi
be:
	m.StepsLeft = b - 1
	Fn7438(m, v, aM, aG, ae)
	a = m.M
	b = m.StepsLeft
	bO = 1
	es = m.G1
	if es == bO {
		bP = v
		bQ = aM
		bR = bO
		goto m
	}
	goto bf
bg:
	m.G0 = aL + 16
	bS = v
	goto l
H:
	bT = *(*int32)(unsafe.Add(a, uint32(e+252)))
	af = bT
	w = base.B2i32(bT == 2)
	goto I
J:
	if w != 0 {
		b1 = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	ag = c + 32
	goto K
L:
	bU = 0
	eH = m.G1
	if eH == 2 {
		goto bj
	}
	aN = f
	aO = 16993571
	F = ag
	bV = bU
bk:
	eQ = m.G1
	if eQ == 2 {
		goto bl
	}
	bW = bU
bm:
	eX = m.G1
	if eX == 0 {
		goto bn
	}
	aQ = bV
bo:
	eZ = m.G1
	bX = 0
	if base.B2i32(eZ == bX)|base.B2i32(bW == bX) != 0 {
		goto bp
	}
	bY = F
bq:
	e2 = m.G1
	if e2 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fc = m.G1
	if fc == 1 {
		k = f
		l = e
		n = ag
		o = i
		p = w
		q = 3
		goto a
	}
	b0 = bZ
	goto M
bj:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ah)))
	eN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aN = eM
	aO = eN
	F = eO
	bV = eP
	goto bk
bs:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aQ
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bZ = 0
	goto n
bl:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bW = eW
	goto bm
bn:
	eY = m.G0
	aP = eY - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = F
	aQ = aP
	goto bo
bp:
	m.StepsLeft = b - 1
	e0 = Fn7433(m, aN, aO, F)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bs
	}
	bY = e0
	goto bq
br:
	m.G0 = aQ + 16
	bZ = bY
	goto n
O:
	fe = *(*int32)(unsafe.Add(a, uint32(e+236)))
	G = base.B2i32(fe != 1)
	goto P
Q:
	if G != 0 {
		a3 = e
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e+224)))
	aj = fg
	goto R
S:
	aR = 0
	fi = m.G1
	if fi == 2 {
		goto bt
	}
	ak = aj
	b2 = aR
	aT = aR
bu:
	fq = m.G1
	if fq == 2 {
		goto bv
	}
	al = aR
bw:
	fx = m.G1
	if fx == 0 {
		goto bx
	}
	x = b2
by:
	fz = m.G1
	b4 = 0
	if base.B2i32(fz == b4)|base.B2i32(al == b4) != 0 {
		goto bz
	}
	H = ak
bA:
	fC = m.G1
	if fC == 0 {
		goto bB
	}
	I = H
	am = aT
bC:
	b7 = 1
	fF = m.G1
	if fF|am == 0 {
		aU = I<<(uint(b7)%32) | b7
		goto bD
	}
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(al == 1) != 0 {
		goto bE
	}
	b9 = I
bF:
	aU = b9
bD:
	fJ = m.G1
	if fJ == 0 {
		goto bG
	}
	an = aU
bH:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(al == 2) != 0 {
		goto bI
	}
	cb = an
bJ:
	cc = cb
bK:
	fN = m.G1
	if fN == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fX = m.G1
	if fX == 1 {
		k = f
		l = aj
		n = G
		o = i
		p = w
		q = 4
		goto a
	}
	j = cd
	goto T
bt:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	fo = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ak = fn
	b2 = fp
	aT = fo
	goto bu
e:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aX
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aW
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cd = 0
	goto o
bv:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	al = fw
	goto bw
bx:
	fy = m.G0
	b3 = fy - 16
	m.G0 = b3
	x = b3
	goto by
bz:
	b5 = 0
	m.StepsLeft = b - 1
	fA = Fn6422(m, ak, b5)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		aV = ak
		aW = aT
		aX = b5
		goto e
	}
	H = fA
	goto bA
bB:
	if H == 0 {
		cc = 2
		goto bK
	}
	m.StepsLeft = b - 1
	fD = Fn5660(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(H+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(fE+36)))
	I = b6
	am = base.B2i32(b6+1073741824 < 0)
	goto bC
bE:
	m.StepsLeft = b - 1
	fH = Fn3262(m, I)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fI = m.G1
	if fI == b8 {
		aV = I
		aW = am
		aX = b8
		goto e
	}
	b9 = fH
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aU
	an = x + 8
	goto bH
bI:
	ca = 2
	m.StepsLeft = b - 1
	fL = Fn3061(m, ca, an)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aV = an
		aW = am
		aX = ca
		goto e
	}
	cb = fL
	goto bJ
bL:
	m.G0 = x + 16
	cd = cc
	goto o
U:
	if j == 2 {
		a3 = j
		goto f
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fZ&32 != 0 {
		goto bM
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ce = f0
bN:
	hh = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hh
	ao = c + 16
	goto V
bM:
	ce = j + 12
	goto bN
W:
	cf = 0
	f2 = m.G1
	if f2 == 2 {
		goto bO
	}
	aZ = f
	a0 = 16993645
	aq = ao
	cg = cf
bP:
	gb = m.G1
	if gb == 2 {
		goto bQ
	}
	ch = cf
bR:
	gi = m.G1
	if gi == 0 {
		goto bS
	}
	a2 = cg
bT:
	gk = m.G1
	ci = 0
	if base.B2i32(gk == ci)|base.B2i32(ch == ci) != 0 {
		goto bU
	}
bV:
	gn = m.G1
	if gn == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		k = f
		l = ao
		n = G
		o = i
		p = w
		q = 5
		goto a
	}
	goto X
bO:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 16
	f6 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aZ = f7
	a0 = f8
	aq = f9
	cg = ga
	goto bP
bX:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a2
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto p
bQ:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	ch = gh
	goto bR
bS:
	gj = m.G0
	a1 = gj - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aq
	a2 = a1
	goto bT
bU:
	m.StepsLeft = b - 1
	gl = Fn7433(m, aZ, a0, aq)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bX
	}
	goto bV
bW:
	m.G0 = a2 + 16
	goto p
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto Z
aa:
	cj = 0
	gB = m.G1
	if gB == 2 {
		goto bY
	}
	a4 = f
	a5 = 16939792
	at = c
	ck = cj
bZ:
	gK = m.G1
	if gK == 2 {
		goto b0
	}
	cl = cj
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	a7 = ck
b3:
	gT = m.G1
	cm = 0
	if base.B2i32(gT == cm)|base.B2i32(cl == cm) != 0 {
		goto b4
	}
b5:
	gW = m.G1
	if gW == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g6 = m.G1
	if g6 == 1 {
		k = f
		l = a3
		n = G
		o = i
		p = w
		q = 6
		goto a
	}
	goto ab
bY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(as)))
	gH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a4 = gG
	a5 = gH
	at = gI
	ck = gJ
	goto bZ
b7:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 16
	goto q
b0:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cl = gQ
	goto b1
b2:
	gS = m.G0
	a6 = gS - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = at
	a7 = a6
	goto b3
b4:
	m.StepsLeft = b - 1
	gU = Fn7433(m, a4, a5, at)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b7
	}
	goto b5
b6:
	m.G0 = a7 + 16
	goto q
ac:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
}
func Fn8377(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, as, at, au, av, aw, w, ax, ay, az, aA, aB, c, x, W, y int32
	var X, aC, aD, aE, aF, aG, aH, aI, f, aJ, aK, Y, h, q, aL, aM int32
	var Z, aa, K, r, d, aN, E, L, N, aO, ab, aP, aQ, ac, aR, ad int32
	var aS, F, i, aT, G, aU, aV, aW, aX, aY, O, aZ, a0, a1, H, P int32
	var ae, a2, a3, a4, a5, a6, a7, a8, af, a9, ba, Q, bb, ag, ah, bc int32
	var bd, ai, be, bf, bg, bh, bi, bj, bk, R, bl, bm, bn, aj, ak, bo int32
	var g, bp, bq, br, bs, e, bt, bu, bv, bw, bx, s, z, A, B, by int32
	var bz, bA, al, S, T, U, bB, bC, I, bD, bE, bF, C, p, t, u int32
	var bG, bH, bI, J, bJ, bK, bL, bM, bN, bO, bP, bQ, V, bR, bS, bT int32
	var bU, bV, bW, bX, bY, am, bZ, b0, b1, b2, b3, b4, b5, an, b6, b7 int32
	var b8, b9, ca, cb, cc, ao, ap, aq, ar, cd, ce, cf, j, k, l, n int32
	var o, cg, ch, ci, cj, ck, cl, D, cm, cn, co int32
	v = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	x = v
	W = v
	y = v
	X = v
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	f = v
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	h = W
	q = X
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	K = x
	r = y
	d = q
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	N = K
n:
	aO = m.G1
	ab = 0
	if base.B2i32(aO == ab)|base.B2i32(f == ab) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	ac = N
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	i = ac
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	g = r
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	e = c
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	s = e
	z = i
	A = g
	B = d
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	al = s
	S = z
	T = A
	U = B
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	I = al
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	C = I
	p = S
	t = T
	u = U
c:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	J = C
L:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	ao = J
	ap = p
	aq = t
	ar = u
P:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 7) != 0 {
		goto Q
	}
R:
	cf = m.G1
	if cf == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	az = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c = ax
	x = ay
	W = az
	y = aB
	X = aA
	goto f
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	m.StepsLeft = b
	return 0
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	f = aI
	goto h
i:
	aK = m.G0
	Y = aK - 32
	m.G0 = Y
	h = Y
	q = base.B2i32(c == 0)
	goto j
k:
	if q != 0 {
		s = c
		z = x
		A = y
		B = q
		goto b
	}
	if c&3 != 0 {
		s = c
		z = x
		A = y
		B = q
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 != 12 {
		s = c
		z = x
		A = y
		B = q
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	r = Z
	d = aa
	goto l
m:
	E = K
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 18086656 {
		ac = E
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if L != 0 {
		E = L
		goto T
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn4012(m, d, 18086656)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = c
		k = N
		l = r
		n = d
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = c + 20
	if r&1 == 0 {
		goto U
	}
	F = ad
V:
	if F == 0 {
		al = c
		S = F
		T = r
		U = d
		goto E
	}
	i = F
	goto t
U:
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	F = aS
	goto V
u:
	G = 0
	aU = m.G1
	if aU == 2 {
		goto W
	}
	H = G
	P = G
	ae = G
X:
	a2 = m.G1
	if a2 == 2 {
		goto Y
	}
	af = G
Z:
	a9 = m.G1
	if a9 == 0 {
		goto aa
	}
	Q = ae
ab:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(af == ag) != 0 {
		goto ac
	}
	ai = H
ad:
	be = m.G1
	if be == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bo = m.G1
	if bo == ak {
		j = c
		k = i
		l = r
		n = d
		o = ak
		goto a
	}
	g = aj
	goto v
W:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	H = aZ
	P = a0
	ae = a1
	goto X
af:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(R))) = H
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	aj = 0
	goto d
Y:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	af = a8
	goto Z
aa:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = ba
	goto ab
ac:
	ah = 0
	m.StepsLeft = b - 1
	bc = Fn7545(m, Q, H, P, ah)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto af
	}
	ai = bc
	goto ad
ae:
	aj = ai
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	goto x
y:
	m.StepsLeft = b - 1
	br = Fn8375(m, 5, h, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = c
		k = i
		l = g
		n = d
		o = 2
		goto a
	}
	e = br
	goto z
A:
	bu = *(*int32)(unsafe.Add(a, _consts[98]))
	if bu == e {
		C = e
		p = i
		t = g
		u = d
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, _consts[99]))
	if bv == e {
		C = e
		p = i
		t = g
		u = d
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, _consts[100]))
	if bw == e {
		C = e
		p = i
		t = g
		u = d
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, _consts[101]))
	if bx != e {
		ao = e
		ap = i
		aq = g
		ar = d
		goto P
	}
	m.G0 = h + 32
	m.StepsLeft = b
	return g
B:
	m.StepsLeft = b - 1
	Fn4013(m, s, 16783904)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = s
		k = z
		l = A
		n = B
		o = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	I = bC
	goto G
H:
	m.StepsLeft = b - 1
	Fn3986(m, I, 16826107, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		j = I
		k = S
		l = T
		n = U
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	bH = Fn8344(m, p)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = C
		k = p
		l = t
		n = u
		o = 5
		goto a
	}
	J = bH
	goto L
M:
	bK = m.G1
	if bK == 2 {
		goto ag
	}
	V = J
ah:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto ai
	}
	am = 0
aj:
	if base.B2i32(bR == 0)|base.B2i32(am == 0) != 0 {
		goto ak
	}
al:
	b0 = m.G1
	if b0 == 0 {
		goto am
	}
an:
	cb = m.G1
	if cb == 1 {
		j = J
		k = p
		l = t
		n = u
		o = 6
		goto a
	}
	goto N
ag:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	V = bQ
	goto ah
ao:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + an
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = V
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + an
	goto an
ai:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	am = bY
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4127(m, V, 6, 10)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn4006(m, 16787768, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		j = ao
		k = ap
		l = aq
		n = ar
		o = 7
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8383(m *base.Module, l0 int32, l1 int32) int32 {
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
	if E == 18086656 {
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
	Fn4012(m, v, 18086656)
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
	bs = Fn6087(m, g, 5, 16860535, 3377)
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
	bZ = Fn3561(m, J)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[71]))
	if b2 <= ax {
		U = 0
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[72])))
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
	ck = Fn8350(m, p, z, y, x)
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
	Fn4013(m, q, 16783904)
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
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	L = cs
	goto M
N:
	m.StepsLeft = b - 1
	Fn3986(m, L, 16826107, 0)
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
	cx = *(*int32)(unsafe.Add(a, _consts[102]))
	aa = cx
	goto S
T:
	m.StepsLeft = b - 1
	Fn3986(m, aa, 16900795, 0)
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
func Fn8597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA, i, e int32
	var j, D, R, S, T, aB, aC, aD, aE, aF, aG, aH, h, aI, U, aJ int32
	var aK, V, aL, aM, w, k, l, aN, x, aO, W, X, aP, aQ, Y, Z int32
	var E, aR, y, aS, aT, aU, aV, aW, aX, aa, aY, aZ, z, F, a0, a1 int32
	var a2, a3, a4, a5, a6, ab, a7, ac, G, a8, ad, a9, ba, ae, bb, bc int32
	var bd, be, bf, bg, bh, af, bi, bj, bk, ag, ah, bl, c, bm, ai, H int32
	var d, A, n, bn, I, J, bo, bp, K, bq, L, B, o, br, N, O int32
	var bs, bt, P, bu, aj, ak, al, Q, C, bv, bw, bx, by, bz, bA, am int32
	var an, p, bB, bC, ao, q, r, s, t, u, bD, bE, bF, bG, bH, bI int32
	var g, bJ, bK, bL int32
	v = 0
	ap = m.G1
	if ap == 2 {
		goto h
	}
	i = l0
	e = l1
	j = l2
	D = l3
	R = v
	S = v
	T = v
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	h = v
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	w = R
	k = S
	l = T
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	x = w
o:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(h == W) != 0 {
		goto p
	}
	Y = i
q:
	Z = Y
	E = x
r:
	aR = m.G1
	if aR != 0 {
		goto s
	}
	y = base.B2i32(l != 7)
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	c = y
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	d = j
	A = E
	n = k
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	J = A
z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	K = J
e:
	bq = m.G1
	if bq == 0 {
		goto C
	}
	B = K
	o = n
D:
	br = m.G1
	if br == 0 {
		goto E
	}
	O = B
F:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	P = O
f:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	Q = P
	C = o
J:
	bv = m.G1
	if bv == 0 {
		goto K
	}
L:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
b:
	by = m.G1
	if by == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = au
	e = aA
	j = av
	D = aw
	R = ax
	S = ay
	T = az
	goto i
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = u
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 28
	m.StepsLeft = b
	return 0
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	h = aH
	goto k
l:
	U = e + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	V = 4
	aL = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	w = aM & V
	k = U
	l = int32(uint32(aK)>>12) & 31
	goto m
n:
	if w != 0 {
		Z = i
		E = w
		goto r
	}
	x = e - 12
	goto o
p:
	X = 0
	m.StepsLeft = b - 1
	aP = Fn8786(m, i, x, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = i
		r = j
		s = x
		t = k
		u = X
		goto a
	}
	Y = aP
	goto q
s:
	y = Z
	goto t
u:
	aT = m.G1
	if aT == 2 {
		goto O
	}
	z = j
	F = y
P:
	a0 = m.G1
	if a0 == 2 {
		goto Q
	}
	ab = 0
R:
	a7 = m.G1
	if a7 == 0 {
		goto S
	}
	G = F
T:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(ab == ad) != 0 {
		goto U
	}
	ae = z
V:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = 1
	bl = m.G1
	if bl == ah {
		q = y
		r = j
		s = E
		t = k
		u = ah
		goto a
	}
	c = ag
	goto v
O:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = aY
	F = aZ
	goto P
X:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = G
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	ag = 0
	goto g
Q:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ab = a6
	goto R
S:
	if F&-2 == 2 {
		goto Y
	}
	ac = 16
Z:
	G = ac
	goto T
Y:
	ac = 8
	goto Z
U:
	m.StepsLeft = b - 1
	a9 = Fn4466(m, z, G, 18073200)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto X
	}
	ae = a9
	goto V
W:
	ag = ae
	goto g
w:
	ai = *(*int32)(unsafe.Add(a, uint32(c+20)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = H
	d = ai
	A = base.B2i32(H == 0)
	n = H
	goto x
y:
	if A != 0 {
		K = A
		goto e
	}
	I = n & 3
	if I != 0 {
		K = I
		goto e
	}
	J = I
	goto z
A:
	m.StepsLeft = b - 1
	Fn4460(m, c, n)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		q = c
		r = d
		s = J
		t = n
		u = 2
		goto a
	}
	goto B
C:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = L
	B = base.B2i32(L == 0)
	o = L
	goto D
E:
	if B != 0 {
		P = B
		goto f
	}
	N = o & 3
	if N != 0 {
		P = N
		goto f
	}
	O = N
	goto F
G:
	m.StepsLeft = b - 1
	Fn4460(m, c, o)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		q = c
		r = d
		s = O
		t = o
		u = 3
		goto a
	}
	goto H
I:
	aj = 4
	ak = *(*int32)(unsafe.Add(a, uint32(e+aj)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(ak+aj)))
	Q = base.B2i32(al == 0)
	C = al
	goto J
K:
	if Q != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4460(m, c, C)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = c
		r = d
		s = Q
		t = C
		u = 4
		goto a
	}
	goto b
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(base.B2i32(l != 7))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bA = bz&64767 | D&1<<9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bA)
	if l != 4 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if an == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	if p == 0 {
		goto d
	}
	if p&3 != 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB&127007 != 26 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ao = bC
aa:
	*(*int32)(unsafe.Add(a, uint32(am+4))) = ao
c:
	m.StepsLeft = b
	return c
d:
	if p&4 != 0 {
		goto c
	}
	ao = 0
	goto aa
}
func Fn8612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, g, c int32
	var j, ab, I, k, l, aT, aU, aV, aW, aX, aY, aZ, n, a0, a1, a2 int32
	var J, a3, t, ac, ad, u, a4, ae, a5, a6, af, a7, K, ag, ah, a8 int32
	var ai, a9, ba, aj, d, bb, ak, al, bc, bd, e, be, L, bf, bg, bh int32
	var bi, bj, v, bk, bl, bm, bn, o, N, am, an, bo, bp, bq, br, bs int32
	var bt, bu, ao, bv, bw, ap, O, aq, bx, by, ar, as, P, Q, p, bz int32
	var at, bA, bB, bC, bD, bE, bF, bG, bH, w, bI, bJ, bK, au, av, bL int32
	var aw, bM, ax, q, x, bN, R, S, bO, bP, T, bQ, ay, U, bR, az int32
	var V, aA, aB, aC, aD, W, y, r, aE, bS, aF, z, A, bT, X, Y int32
	var bU, bV, bW, bX, aG, s, Z, bY, aa, bZ, b0, B, C, D, E, F int32
	var G, H, b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	i = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	g = l0
	c = l1
	j = l2
	ab = i
	I = i
	k = i
	l = i
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	n = i
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	J = ab
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	d = J
n:
	bb = m.G1
	ak = 0
	if base.B2i32(bb == ak)|base.B2i32(n == ak) != 0 {
		goto o
	}
	e = I
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	aw = g
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	q = aw
	x = c
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	S = x
v:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	T = S
c:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	az = q
	V = T
	aA = d
	aB = e
	aC = k
z:
	aD = az
	W = aA
	y = aB
	r = aC
	aE = l
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto B
	}
	z = aD
	A = aE
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	Y = A
E:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	aG = r
I:
	s = aG
	Z = Y
d:
	bY = m.G1
	if bY == 0 {
		goto J
	}
a:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aM
	c = aS
	j = aN
	ab = aO
	I = aP
	k = aQ
	l = aR
	goto h
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = H
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	m.StepsLeft = b
	return 0
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	n = aZ
	goto j
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	J = base.B2i32(a2&128 == 0)
	goto l
m:
	if J != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = 12
		d = ba*aj + aj
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t <= 0 {
		goto a
	}
	ac = 0
	if t != 1 {
		goto L
	}
	ag = ac
M:
	ah = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(c+ah+ag*ah)))
	ai = a8 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a9 == 10 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 10
	m.StepsLeft = b
	return 0
L:
	ad = ac
	u = c + 24
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u-12)))
	ae = a4 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 != 10 {
		goto O
	}
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	af = a6 + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a7 != 10 {
		goto Q
	}
R:
	K = ad + 2
	if t&2147483646 != K {
		ad = K
		u = u + 24
		goto N
	}
	if t&1 == 0 {
		goto a
	}
	ag = K
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 10
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(af))) = 10
	goto R
o:
	al = 1
	m.StepsLeft = b - 1
	bc = Fn4468(m, al, d)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == al {
		B = g
		C = c
		D = d
		E = I
		F = k
		G = l
		H = 0
		goto b
	}
	e = bc
	goto p
q:
	L = 0
	bf = m.G1
	if bf == 2 {
		goto S
	}
	o = j
	N = e
	am = L
	an = L
T:
	bo = m.G1
	if bo == 2 {
		goto U
	}
	ao = L
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
	P = o
	Q = am
	p = an
X:
	bz = m.G1
	at = 0
	if base.B2i32(bz == at)|base.B2i32(ao == at) != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	bL = m.G1
	if bL == av {
		B = g
		C = c
		D = d
		E = e
		F = k
		G = l
		H = av
		goto b
	}
	aw = au
	goto r
S:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	o = bk
	N = bl
	am = bn
	an = bm
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	au = 0
	goto e
U:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ao = bu
	goto V
W:
	bw = m.G0
	ap = 16
	O = bw - ap
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = o
	aq = o + 20
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o+ap))))
	if bx&1 == 0 {
		goto ac
	}
	ar = aq
ad:
	if 174 < uint32(g) {
		goto ae
	}
	as = g
af:
	P = as
	Q = ar
	p = O
	goto X
ac:
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = by
	goto ad
ae:
	as = int32(uint32(g) >> 4)
	goto af
Y:
	m.StepsLeft = b - 1
	Fn7969(m, Q, P, N)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	m.G0 = p + 16
	au = 1
	goto e
s:
	if d == 0 {
		goto f
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, e, c, d)
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = ax
	x = base.B2i32(ax == 0)
	goto t
u:
	if x != 0 {
		T = x
		goto c
	}
	R = q & 3
	if R != 0 {
		T = R
		goto c
	}
	S = R
	goto v
w:
	m.StepsLeft = b - 1
	Fn4460(m, j, q)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		B = q
		C = S
		D = d
		E = e
		F = k
		G = l
		H = 2
		goto b
	}
	goto x
y:
	ay = e + 4
	U = *(*int32)(unsafe.Add(a, uint32(ay)))
	bR = base.B2i32(U <= 0)
	if U <= 0 {
		goto a
	}
	az = bR
	V = ay
	aA = 0
	aB = e + 12
	aC = U
	goto z
B:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aF
	A = base.B2i32(aF == 0)
	goto C
D:
	if A != 0 {
		s = r
		Z = A
		goto d
	}
	X = z & 3
	if X != 0 {
		s = r
		Z = X
		goto d
	}
	Y = X
	goto E
F:
	m.StepsLeft = b - 1
	Fn4460(m, j, z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		B = z
		C = V
		D = W
		E = y
		F = r
		G = Y
		H = 3
		goto b
	}
	goto G
H:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = bX
	goto I
J:
	aa = W + 1
	bZ = base.B2i32(aa < s)
	if aa < s {
		aD = bZ
		W = aa
		y = y + 12
		r = s
		aE = Z
		goto A
	}
	goto a
K:
	m.StepsLeft = b
	return 0
}
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, aW, c int32
	var o, x, af, ag, ah, y, z, aX, aY, aZ, a0, a1, a2, a3, j, a4 int32
	var a5, P, ai, p, a6, A, B, e, a7, aj, ak, a8, a9, d, ba, C int32
	var bb, D, Q, al, am, R, S, E, F, bc, T, bd, be, U, bf, k int32
	var an, V, bg, bh, G, bi, bj, bk, H, I, bl, bm, bn, ao, ap, q int32
	var J, bo, h, bp, aq, W, X, ar, as, at, Y, K, bq, br, bs, au int32
	var Z, av, aw, ax, bt, ay, L, az, aA, bu, aa, bv, aB, aC, aD, bw int32
	var ab, bx, by, bz, bA, bB, aE, bC, bD, i, l, bE, bF, bG, bH, bI int32
	var bJ, bK, N, bL, bM, aF, bN, O, bO, aG, bP, bQ, ac, bR, aH, bS int32
	var bT, aI, bU, bV, bW, bX, bY, bZ, b0, b1, ad, ae, b2, b3, b4, b5 int32
	var b6, b7, aJ, b8, b9, ca, cb, cc, r, s, t, u, v, w, cd, ce int32
	var cf, cg, ch, ci, g, cj, ck, cl int32
	n = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	c = l0
	o = l1
	x = l2
	af = n
	ag = n
	ah = n
	y = 1
	z = n
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	j = n
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	A = af
	B = ag
	e = ah
l:
	a7 = m.G1
	aj = 0
	if base.B2i32(a7 == aj)|base.B2i32(j == aj) != 0 {
		goto m
	}
	d = B
n:
	ba = m.G1
	if ba != 0 {
		goto o
	}
	C = base.B2i32(d == 0)
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	E = C
	F = z
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	U = c
t:
	bf = m.G1
	if bf == 0 {
		Z = U
		av = E
		aw = d
		ax = F
		goto u
	}
	k = U
	an = E
	V = F
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	G = an
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	H = G
	I = V
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	ao = d
B:
	ap = H
	q = ao
	J = I
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	K = ap
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	au = k
G:
	Z = au
	av = K
	aw = q
	ax = J
u:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	ay = Z
	L = av
	az = aw
	aA = ax
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	aC = ay
	aD = e
K:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aP
	o = aW
	x = aR
	af = aS
	ag = aT
	ah = aU
	y = aQ
	z = aV
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = w
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 32
	m.StepsLeft = b
	return 0
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	j = a3
	goto j
k:
	a5 = m.G0
	P = a5 - 16
	m.G0 = P
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	p = c + 4
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	A = P + 8
	B = a6
	e = P
	goto l
d:
	switch c {
	case 0:
		p = 18723716
		goto b
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if c&1 != 0 {
		goto Q
	}
	ai = 18725212
R:
	p = ai
	goto b
P:
	p = 18723712
	goto b
O:
	p = 18723708
	goto b
Q:
	ai = 18723644
	goto R
m:
	ak = 0
	m.StepsLeft = b - 1
	a8 = Fn8662(m, B, o, A, ak)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = c
		s = A
		t = B
		u = e
		v = z
		w = ak
		goto a
	}
	d = a8
	goto n
o:
	C = A
	goto p
q:
	if C != 0 {
		R = C
		S = z
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Q = base.B2i32(D == 0)
	if D == 0 {
		R = D
		S = Q
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	am = base.B2i32(al&15 != 7)
	if al&15 != 7 {
		k = c
		an = am
		V = Q
		goto v
	}
	R = am
	S = Q
e:
	E = R
	F = S
	goto r
s:
	T = 1
	m.StepsLeft = b - 1
	bd = Fn8642(m, c, o, y, x, T)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == T {
		r = c
		s = E
		t = d
		u = e
		v = F
		w = T
		goto a
	}
	U = bd
	goto t
w:
	bh = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = bh
	goto x
y:
	if G != 0 {
		ap = G
		q = d
		J = V
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	H = bk
	I = bj
	goto z
A:
	m.StepsLeft = b - 1
	bm = Fn8622(m, d, H, I)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		r = k
		s = H
		t = d
		u = e
		v = I
		w = 2
		goto a
	}
	ao = bm
	goto B
D:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bp&2 == 0 {
		goto S
	}
T:
	K = h
	goto E
S:
	aq = h + 104
	m.StepsLeft = b - 1
	Fn8084(m, aq)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(aq)))
	X = *(*int32)(unsafe.Add(a, uint32(h+100)))
	if uint32(W) < uint32(X) {
		goto U
	}
	ar = (W-X)>>2 + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(h+108)))
	at = int32(uint32(as) >> 2)
	if at == 0 {
		goto W
	}
	if uint32(as) < 8196 {
		goto X
	}
	Y = base.B2i32(uint32(at-2048) < uint32(ar))
f:
	if Y != 0 {
		ay = k
		L = h
		az = q
		aA = J
		goto I
	}
	goto T
U:
	ar = (X - W) >> 2
	goto V
W:
	Y = 0
	goto f
X:
	Y = 1
	goto f
F:
	m.StepsLeft = b - 1
	br = Fn8636(m, K, k, o, y, x, q, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		r = k
		s = K
		t = q
		u = e
		v = J
		w = 3
		goto a
	}
	au = br
	goto G
H:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
J:
	aa = L + 84
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aB = bv | 2
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aB)
	aC = aB
	aD = aa
	goto K
L:
	ab = 0
	bx = m.G1
	if bx == 2 {
		goto Y
	}
	i = L
	l = ab
Z:
	bE = m.G1
	if bE == 2 {
		goto aa
	}
	N = ab
ab:
	bL = m.G1
	if bL == 0 {
		goto ac
	}
	aF = ab
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	O = l
af:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(N == aG) != 0 {
		goto ag
	}
ah:
	bQ = m.G1
	if bQ == 0 {
		goto ai
	}
	ac = O
aj:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(N == 1) != 0 {
		goto ak
	}
al:
	bT = m.G1
	if bT == 0 {
		goto am
	}
	aI = ac
an:
	bU = m.G1
	if bU == 0 {
		goto ao
	}
ap:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(N == 2) != 0 {
		goto aq
	}
ar:
	b1 = m.G1
	if b1 == 0 {
		goto as
	}
at:
	cb = m.G1
	if cb == 1 {
		r = aC
		s = L
		t = az
		u = aD
		v = aA
		w = 4
		goto a
	}
	goto M
Y:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	i = bC
	l = bD
	goto Z
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ae
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ad
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto at
aa:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	N = bK
	goto ab
ac:
	m.StepsLeft = b - 1
	bM = Fn4443(m)
	a = m.M
	b = m.StepsLeft
	aF = bM
	goto ad
ae:
	if aF != 0 {
		ac = l
		goto aj
	}
	if 2 <= uint32(l) {
		aI = l
		goto an
	}
	O = l ^ 1
	goto af
ag:
	m.StepsLeft = b - 1
	Fn8590(m, i, O)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ad = O
		ae = 0
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn4006(m, 16937816, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bS = m.G1
	if bS == aH {
		ad = ac
		ae = aH
		goto c
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bV = 2
	*(*uint8)(unsafe.Add(a, uint32(i+84))) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+216)))
	*(*int32)(unsafe.Add(a, uint32(i+76))) = bY
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4135(m, i, 6)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		ad = aI
		ae = 2
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cq, cr, cs, ct, cu, g, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var w, c, h, ap, V, bj, bk, bl, aq, cE, cF, cG, cH, cI, cJ, cK int32
	var f, cL, cM, ar, bm, x, G, W, cN, bn, cO, cP, e, cQ, X, cR int32
	var bo, as, cS, cT, cU, cV, cW, cX, cY, cZ, bp, c0, at, au, bq, br int32
	var av, bs, bt, aw, bu, ax, ay, c1, c2, az, c3, bv, u, Y, bw, aA int32
	var c4, aB, bx, c5, by, bz, c6, q, c7, bA, bB, c8, c9, da, db, dc int32
	var dd, de, bC, bD, df, H, dg, y, dh, z, di, dj, dk, dl, dm, dn int32
	var do, dp, bE, dq, aC, aD, bF, bG, aE, bH, bI, aF, bJ, aG, aH, dr int32
	var ds, aI, dt, bK, r, Z, bL, aJ, du, aK, bM, dv, bN, bO, dw, s int32
	var dx, bP, bQ, dy, dz, dA, dB, dC, dD, dE, bR, dF, aa, dG, bS, ab int32
	var dH, I, dI, dJ, dK, dL, dM, J, dN, dO, dP, dQ, dR, K, A, bT int32
	var bU, aL, dS, dT, dU, dV, dW, dX, dY, ac, dZ, d0, bV, d1, d2, aM int32
	var t, d3, ad, d4, bW, d5, d6, ae, d7, d8, af, d9, ea, bX, eb, aN int32
	var ec, ed, ee, aO, aP, aQ, ef, bY, eg, eh, ei, aR, aS, aT, aU, aV int32
	var ej, ek, el, em, en, eo, L, ep, eq, er, es, et, bZ, b0, eu, b1 int32
	var B, d, ev, ag, ew, aW, N, ex, aX, b2, ey, ez, aY, b3, eA, eB int32
	var aZ, b4, eC, eD, b5, ah, eE, a0, a1, a2, eF, ai, eG, eH, eI, eJ int32
	var eK, O, eL, eM, eN, eO, eP, a3, aj, b6, a4, b7, eQ, eR, eS, eT int32
	var eU, eV, eW, a5, eX, b8, a6, a7, a8, eY, b9, eZ, e0, C, e1, ca int32
	var e2, e3, cb, a9, e4, cc, e5, e6, cd, ce, cf, e7, e8, e9, fa, fb int32
	var fc, P, fd, fe, ff, cg, fg, ak, fh, ba, fi, fj, fk, fl, fm, bb int32
	var fn, fo, fp, bc, ch, bd, fq, fr, fs, ft, fu, fv, fw, Q, fx, fy int32
	var R, al, be, fz, ci, cj, fA, fB, S, fC, T, fD, bf, bg, fE, ck int32
	var fF, fG, v, fH, fI, fJ, fK, fL, U, fM, fN, fO, cl, fP, am, an int32
	var ao, fQ, fR, fS, fT, fU, fV, bh, fW, fX, fY, cm, fZ, D, f0, f1 int32
	var E, cn, f2, f3, f4, f5, co, cp, f6, f7, f8, bi, f9, ga, gb, i int32
	var j, k, l, n, o, gc, gd, ge, gf, gg, gh, p, gi, gj, gk int32
	_ = eg
	F = 0
	cq = m.G1
	if cq == 2 {
		goto v
	}
	w = l0
	c = l1
	h = l2
	ap = l3
	V = l4
	bj = F
	bk = F
	bl = F
	aq = F
w:
	cE = m.G1
	if cE == 2 {
		goto x
	}
	f = F
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	x = bj
	G = bk
	W = bl
A:
	cN = m.G1
	bn = 0
	if base.B2i32(cN == bn)|base.B2i32(f == bn) != 0 {
		goto B
	}
	e = aq
C:
	cQ = m.G1
	if cQ != 0 {
		goto D
	}
	X = base.B2i32(V == 0)
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	as = X
G:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	H = x
I:
	dg = m.G1
	if dg != 0 {
		goto J
	}
	y = H - 2
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	z = H
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
	aa = y
O:
	dG = m.G1
	if dG == 0 {
		goto P
	}
	ab = aa
Q:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
S:
	et = m.G1
	if et == 0 {
		B = ab
		d = z
		goto d
	}
	bZ = ab
	b0 = z
T:
	eu = m.G1
	if eu != 0 {
		goto U
	}
	b1 = 1
V:
	B = bZ
	d = b1
d:
	ev = m.G1
	if ev == 0 {
		goto W
	}
	a2 = B
X:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	ak = a2
Z:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	D = ak
ab:
	f0 = m.G1
	f1 = m.G1
	if f1 != 0 {
		goto ac
	}
	E = base.B2i32(h == 0)
ad:
	if E != 0 {
		goto ae
	}
	cn = 1
af:
	if cn != 0 {
		goto ag
	}
ah:
	f4 = m.G1
	f5 = m.G1
	if f5 != 0 {
		goto ai
	}
	co = base.B2i32(ap == 0)
aj:
	if co != 0 {
		goto ak
	}
	cp = 1
al:
	if cp != 0 {
		goto am
	}
an:
	gb = m.G1
	if gb == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
v:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 36
	cu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = cv
	c = cD
	h = cw
	ap = cx
	V = cy
	bj = cz
	bk = cA
	bl = cB
	aq = cC
	goto w
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = o
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = n
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 36
	m.StepsLeft = b
	return
x:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f = cK
	goto y
z:
	cM = m.G0
	ar = cM - 16
	m.G0 = ar
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bm
	x = 1
	G = ar
	W = bm
	goto A
B:
	m.StepsLeft = b - 1
	cO = Fn8716(m, w, w)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = c
		j = h
		k = V
		l = x
		n = aq
		o = 0
		goto a
	}
	e = cO
	goto C
D:
	X = V
	goto E
F:
	if X != 0 {
		B = X
		d = x
		goto d
	}
	bo = base.B2i32(e == 0)
	if e == 0 {
		B = bo
		d = x
		goto d
	}
	as = bo
	goto G
H:
	cT = m.G1
	if cT == 2 {
		goto aq
	}
	bp = 0
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
at:
	c7 = m.G1
	bA = 0
	if base.B2i32(c7 == bA)|base.B2i32(bp == bA) != 0 {
		goto au
	}
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bD = 1
	df = m.G1
	if df == bD {
		i = c
		j = h
		k = as
		l = x
		n = e
		o = bD
		goto a
	}
	H = bC
	goto I
ax:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bB
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	bC = 0
	goto i
aq:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bp = cZ
	goto ar
as:
	at = *(*int32)(unsafe.Add(a, uint32(W+8)))
	au = *(*int32)(unsafe.Add(a, uint32(at+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	br = bq & 128
	if br != 0 {
		goto ay
	}
	aw = au
	bu = bq
az:
	if bu&2 == 0 {
		goto aA
	}
	bv = aw
aB:
	u = 1
	Y = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	if Y == 0 {
		q = u
		goto b
	}
	if Y&3 != 0 {
		q = u
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bw&31 != 26 {
		q = u
		goto b
	}
	switch int32(uint32(bw)>>12)&31 - 1 {
	case 0:
		goto f
	case 1:
		goto aC
	default:
		q = u
	}
b:
	bC = q
	goto i
ay:
	av = at + 44
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt&128 != 0 {
		av = av + 28
		goto aD
	}
	aw = bs
	bu = bt
	goto az
f:
	if br != 0 {
		goto aE
	}
	by = au
aF:
	m.StepsLeft = b - 1
	bz = Fn8600(m, by)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto at
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+16))))
	q = c6 & 7
	goto b
aA:
	ax = aw
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	if ay == 0 {
		goto j
	}
	if ay&3 != 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c1&127007 == 4122 {
		goto f
	}
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	az = c2 & -4
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if c3&2 == 0 {
		ax = az
		goto aG
	}
	bv = az
	goto aB
aC:
	aA = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if aA == 0 {
		q = u
		goto b
	}
	if aA&3 != 0 {
		q = u
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if c4&127007 != 4122 {
		q = u
		goto b
	}
	goto f
aE:
	aB = at + 44
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if c5&128 != 0 {
		aB = aB + 28
		goto aH
	}
	by = bx
	goto aF
au:
	bB = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16882294, bB)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto ax
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	y = as
	goto K
L:
	switch y {
	case 0:
	case 1:
		B = y
		d = H
		goto d
	default:
		bZ = y
		b0 = H
		goto T
	}
	z = 2
	goto M
N:
	dj = m.G1
	if dj == 2 {
		goto aI
	}
	bE = 0
aJ:
	dq = m.G1
	if dq == 0 {
		goto aK
	}
aL:
	dx = m.G1
	bP = 0
	if base.B2i32(dx == bP)|base.B2i32(bE == bP) != 0 {
		goto aM
	}
aN:
	dz = m.G1
	if dz == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = m.G1
	if dF == 1 {
		i = c
		j = h
		k = y
		l = z
		n = e
		o = 2
		goto a
	}
	aa = bR
	goto O
aP:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bQ
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	bR = 0
	goto k
aI:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bE = dp
	goto aJ
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(W+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bG = bF & 128
	if bG != 0 {
		goto aQ
	}
	aF = aD
	bJ = bF
aR:
	if bJ&2 == 0 {
		goto aS
	}
	bK = aF
aT:
	r = 0
	Z = *(*int32)(unsafe.Add(a, uint32(bK-8)))
	if Z == r {
		s = r
		goto c
	}
	if Z&3 != 0 {
		s = r
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bL&31 != 26 {
		s = r
		goto c
	}
	switch int32(uint32(bL)>>12)&31 - 1 {
	case 0:
		goto g
	case 1:
		goto aU
	default:
		s = r
	}
c:
	bR = s
	goto k
aQ:
	aE = aC + 44
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI&128 != 0 {
		aE = aE + 28
		goto aV
	}
	aF = bH
	bJ = bI
	goto aR
g:
	if bG != 0 {
		goto aW
	}
	bN = aD
aX:
	m.StepsLeft = b - 1
	bO = Fn8600(m, bN)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto aL
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bO+16))))
	s = int32(uint32(dw)>>3) & 1
	goto c
aS:
	aG = aF
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	if aH == 0 {
		goto l
	}
	if aH&3 != 0 {
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dr&127007 == 4122 {
		goto g
	}
l:
	ds = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	aI = ds & -4
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if dt&2 == 0 {
		aG = aI
		goto aY
	}
	bK = aI
	goto aT
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aJ == 0 {
		s = r
		goto c
	}
	if aJ&3 != 0 {
		s = r
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if du&127007 != 4122 {
		s = r
		goto c
	}
	goto g
aW:
	aK = aC + 44
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aK)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if dv&128 != 0 {
		aK = aK + 28
		goto aZ
	}
	bN = bM
	goto aX
aM:
	bQ = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16882294, bQ)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aP
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bS = base.B2i32(aa == 0)
	if aa == 0 {
		B = bS
		d = z
		goto d
	}
	ab = bS
	goto Q
R:
	I = 0
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	K = 16840121
	A = I
	bT = I
	bU = I
	aL = I
a1:
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	ac = I
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	aM = bT
	t = bU
a5:
	d3 = m.G1
	if d3 == 0 {
		goto a6
	}
	ad = aM
a7:
	d4 = m.G1
	bW = 0
	if base.B2i32(d4 == bW)|base.B2i32(ac == bW) != 0 {
		goto a8
	}
	ae = ad
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
	af = aL
bb:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ac == 1) != 0 {
		goto bc
	}
	aN = A
bd:
	ec = m.G1
	if ec == 0 {
		goto be
	}
	aO = K
	aP = aN
	aQ = ae
bf:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ac == 2) != 0 {
		goto bg
	}
m:
	ei = m.G1
	if ei == 0 {
		goto bh
	}
n:
	es = m.G1
	if es == 1 {
		i = c
		j = h
		k = ab
		l = z
		n = e
		o = 3
		goto a
	}
	goto S
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	dO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = dN
	A = dR
	bT = dO
	bU = dP
	aL = dQ
	goto a1
h:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aV
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aU
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	goto n
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ac = dY
	goto a3
a4:
	d0 = m.G0
	bV = d0 - 16
	m.G0 = bV
	m.StepsLeft = b - 1
	d1 = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aM = base.B2i32(d2&-3 == 0)
	t = bV
	goto a5
a6:
	if aM != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	ad = t + 8
	goto a7
a8:
	m.StepsLeft = b - 1
	d5 = Fn8823(m, ad)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aR = K
		aS = A
		aT = ad
		aU = aL
		aV = 0
		goto h
	}
	ae = d5
	goto a9
ba:
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = d8
	goto bb
bc:
	m.StepsLeft = b - 1
	ea = Fn3993(m, 0, ae, af, K, A)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eb = m.G1
	if eb == bX {
		aR = K
		aS = A
		aT = ae
		aU = af
		aV = bX
		goto h
	}
	aN = ea
	goto bd
be:
	ed = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aN
	ee = *(*int32)(unsafe.Add(a, _consts[79]))
	aO = ed
	aP = ee
	aQ = t + 12
	goto bf
bg:
	bY = 1
	m.StepsLeft = b - 1
	eg = Fn8705(m, aO, aP, bY, aQ)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == bY {
		aR = aO
		aS = aP
		aT = aQ
		aU = af
		aV = 2
		goto h
	}
	goto m
bh:
	m.G0 = t + 16
	goto n
U:
	b1 = b0
	goto V
W:
	ag = 0
	ew = m.G0
	aW = ew - 16
	if 174 < uint32(c) {
		goto bi
	}
	N = c
bj:
	if N == 0 {
		a0 = ag
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(ex) <= uint32(N) {
		a0 = ag
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aX
	b2 = aX + 20
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if ey&1 == 0 {
		goto bk
	}
	aY = b2
bl:
	b3 = int32(uint32(N) >> 9)
	eA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(eA) <= uint32(b3) {
		ah = ag
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(eB+b3<<2)))
	if aZ == 0 {
		ah = ag
		goto p
	}
	b4 = aZ + 20
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	if eC&1 != 0 {
		goto bm
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = eD
bn:
	ah = b5 + N&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aW + 12
	if ah == 0 {
		goto bo
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	a0 = eE
o:
	a1 = a0
bp:
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	a2 = a1
	goto X
bi:
	N = int32(uint32(c) >> 4)
	goto bj
bk:
	ez = *(*int32)(unsafe.Add(a, uint32(b2)))
	aY = ez
	goto bl
bm:
	b5 = b4
	goto bn
bo:
	a1 = 0
	goto bp
Y:
	ai = 0
	eG = m.G1
	if eG == 2 {
		goto bq
	}
	a3 = 16993571
	aj = G
	b6 = ai
	a4 = ai
	b7 = ai
br:
	eQ = m.G1
	if eQ == 2 {
		goto bs
	}
	a5 = ai
bt:
	eX = m.G1
	if eX == 0 {
		goto bu
	}
	a7 = b6
	a8 = b7
bv:
	eY = m.G1
	b9 = 0
	if base.B2i32(eY == b9)|base.B2i32(a5 == b9) != 0 {
		goto bw
	}
	C = a7
bx:
	e1 = m.G1
	if e1 == 0 {
		goto by
	}
	a9 = a4
bz:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bA
	}
bB:
	e6 = m.G1
	if e6 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fg = m.G1
	if fg == 1 {
		i = c
		j = h
		k = a2
		l = d
		n = e
		o = 4
		goto a
	}
	ak = cg
	goto Z
bq:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	eM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a3 = eL
	aj = eP
	b6 = eM
	a4 = eN
	b7 = eO
	goto br
r:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = cf
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = a8
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	cg = 0
	goto q
bs:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	a5 = eW
	goto bt
bu:
	b8 = m.G0
	a6 = b8 - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = aj
	a7 = b8
	a8 = a6
	goto bv
bw:
	m.StepsLeft = b - 1
	eZ = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		cd = a7
		ce = a4
		cf = 0
		goto r
	}
	C = eZ
	goto bx
by:
	ca = C + 16
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if e2&32 != 0 {
		goto bD
	}
	cb = ca
bE:
	a9 = cb
	goto bz
bD:
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = e3
	goto bE
bA:
	m.StepsLeft = b - 1
	Fn7438(m, C, a9, a3, aj)
	a = m.M
	b = m.StepsLeft
	cc = 1
	e5 = m.G1
	if e5 == cc {
		cd = C
		ce = a9
		cf = cc
		goto r
	}
	goto bB
bC:
	m.G0 = a8 + 16
	cg = C
	goto q
aa:
	ba = 0
	fi = m.G1
	if fi == 2 {
		goto bF
	}
	bc = ak
	ch = ba
	bd = ba
bG:
	fq = m.G1
	if fq == 2 {
		goto bH
	}
	Q = ba
bI:
	fx = m.G1
	if fx == 0 {
		goto bJ
	}
	al = bc
	be = ch
bK:
	fz = m.G1
	ci = 0
	if base.B2i32(fz == ci)|base.B2i32(Q == ci) != 0 {
		goto bL
	}
	S = al
bM:
	fC = m.G1
	if fC != 0 {
		goto bN
	}
	T = base.B2i32(S&1 == 0)
bO:
	fD = m.G1
	if fD == 0 {
		goto bP
	}
	bg = S
bQ:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(Q == 1) != 0 {
		goto bR
	}
bS:
	fG = m.G1
	if fG == 0 {
		goto bT
	}
	v = bg
bU:
	fH = m.G1
	if fH == 0 {
		goto bV
	}
bW:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(Q == 2) != 0 {
		goto bX
	}
bY:
	fL = m.G1
	if fL == 0 {
		goto bZ
	}
	U = v
s:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(Q == 3) != 0 {
		goto b0
	}
	cl = U
b1:
	fP = m.G1
	if fP == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fZ = m.G1
	if fZ == 1 {
		i = c
		j = h
		k = ak
		l = d
		n = e
		o = 5
		goto a
	}
	D = cm
	goto ab
bF:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	fo = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = fn
	ch = fp
	bd = fo
	goto bG
e:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ao
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = am
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = an
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	cm = 0
	goto t
bH:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	Q = fw
	goto bI
bJ:
	fy = m.G0
	R = fy - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	al = R + 8 | 1
	be = R
	goto bK
bL:
	cj = 0
	m.StepsLeft = b - 1
	fA = Fn7506(m, 18690392, al, cj)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		am = al
		an = bd
		ao = cj
		goto e
	}
	S = fA
	goto bM
bN:
	T = bd
	goto bO
bP:
	if T != 0 {
		v = S
		goto bU
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S&-2)))
	if bf&255 == 14 {
		U = bf
		goto s
	}
	bg = bf
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fF = m.G1
	if fF == ck {
		am = bg
		an = T
		ao = ck
		goto e
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	if v == 0 {
		goto u
	}
	if v&2 != 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)))
	if fI&31 == 20 {
		U = v
		goto s
	}
u:
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		am = v
		an = T
		ao = 2
		goto e
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	m.StepsLeft = b - 1
	fN = Fn7925(m, U)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		am = U
		an = T
		ao = 3
		goto e
	}
	cl = fN
	goto b1
b2:
	m.G0 = be + 16
	cm = cl
	goto t
ac:
	E = h
	goto ad
ae:
	cn = f0
	goto af
ag:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 6) != 0 {
		goto b3
	}
b4:
	goto ah
b3:
	m.StepsLeft = b - 1
	Fn8676(m, w, c, 3, D, d)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = c
		j = E
		k = D
		l = d
		n = e
		o = 6
		goto a
	}
	goto b4
ai:
	co = E
	goto aj
ak:
	cp = f4
	goto al
am:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 7) != 0 {
		goto b5
	}
	bi = c
b6:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(f == 8) != 0 {
		goto b7
	}
b8:
	goto an
b5:
	m.StepsLeft = b - 1
	f7 = Fn7922(m, c)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = c
		j = E
		k = D
		l = d
		n = e
		o = 7
		goto a
	}
	bi = f7
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn8676(m, w, bi, 2, D, d)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		i = bi
		j = E
		k = D
		l = d
		n = e
		o = 8
		goto a
	}
	goto b8
ao:
	m.G0 = G + 16
	goto ap
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var K, L, c, N, O, ac, ad, ae, af, aS, aT, aU, aV, aW, aX, aY int32
	var i, aZ, a0, P, u, a1, a2, ag, ah, ai, v, A, d, B, a3, C int32
	var a4, a5, Q, aj, a6, D, R, a7, ak, al, a8, a9, E, F, ba, bb int32
	var am, an, S, j, bc, bd, ao, be, f, bf, bg, w, ap, bh, bi, T int32
	var bj, U, G, bk, aq, bl, ar, bm, V, bn, as, k, x, bo, at, bp int32
	var bq, H, br, au, bs, bt, g, l, av, W, I, bu, bv, bw, aw, y int32
	var t, z, bx, by, bz, bA, bB, X, bC, ax, Y, Z, aa, bD, bE, J int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, ab, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, ay, bV, bW, bX, bY, bZ, b0, b1, az, b2, b3, b4, b5, b6, b7 int32
	var b8, aA, aB, aC, aD, b9, ca, cb, n, o, p, q, r, cc, cd, ce int32
	var cf, cg, ch, h, ci, cj, ck int32
	var cl int64
	s = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	K = l0
	L = l1
	c = l2
	N = l3
	O = l4
	ac = s
	ad = s
	ae = s
	af = s
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	i = s
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	ai = s
	v = ac
	A = ad
	d = ae
	B = af
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	D = K
	R = A
m:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(i == ak) != 0 {
		goto n
	}
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	E = D
	F = R
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	S = F
	j = B
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	f = S
u:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto v
	}
	w = base.B2i32(f == 0)
w:
	if w != 0 {
		goto x
	}
	ap = 1
y:
	if ap != 0 {
		goto z
	}
	ax = w
	Y = c
	Z = f
	aa = j
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	J = ax
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 5) != 0 {
		goto D
	}
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	aA = J
	aB = Y
	aC = Z
	aD = aa
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 6) != 0 {
		goto H
	}
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 36
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	K = aJ
	L = aK
	c = aL
	N = aM
	O = aN
	ac = aR
	ad = aO
	ae = aP
	af = aQ
	goto g
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = r
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 36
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
	i = aY
	goto i
j:
	a0 = m.G0
	P = a0 - 16
	m.G0 = P
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ag = a1 + a2<<2
	ah = *(*int32)(unsafe.Add(a, uint32(u+8)))
	ai = base.B2i32(uint32(ag) <= uint32(ah))
	v = u
	A = ah
	d = P
	B = ag
	goto k
l:
	if ai == 0 {
		goto K
	}
	aj = A
L:
	a6 = *(*int32)(unsafe.Add(a, _consts[80]))
	D = a6
	R = aj
	goto m
K:
	C = A
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if a5&128 == 0 {
		E = K
		F = C
		goto q
	}
	Q = C + 28
	if uint32(Q) < uint32(B) {
		C = Q
		goto M
	}
	aj = Q
	goto L
n:
	al = 0
	m.StepsLeft = b - 1
	Fn3986(m, D, 16903509, al)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		n = D
		o = c
		p = R
		q = B
		r = al
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cl = *(*int64)(unsafe.Add(a, uint32(F+12)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = cl
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bb)
	am = F + 8
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	S = am
	j = an
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn8784(m, L, N, O, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	be = m.G1
	if be == ao {
		n = E
		o = c
		p = S
		q = j
		r = ao
		goto b
	}
	f = bd
	goto u
v:
	w = E
	goto w
x:
	ap = bf
	goto y
z:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	W = w
	I = j
O:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
	aw = c
Q:
	y = W
	t = aw
	z = I
e:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
S:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	X = f
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	ax = y
	Y = t
	Z = X
	aa = z
	goto A
N:
	if c != 0 {
		y = w
		t = c
		z = j
		goto e
	}
	bi = base.B2i32(j == 0)
	if j == 0 {
		y = bi
		t = c
		z = j
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bj&2 == 0 {
		goto W
	}
	as = T
X:
	k = 0
	x = *(*int32)(unsafe.Add(a, uint32(as-8)))
	if x == k {
		g = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	switch int32(uint32(bo)>>12)&31 - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		g = k
	case 5:
		goto aa
	}
a:
	l = g
c:
	av = base.B2i32(l == 0)
	if l == 0 {
		aA = av
		aB = c
		aC = f
		aD = l
		goto G
	}
	W = av
	I = l
	goto O
W:
	U = T
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(U-8)))
	if G == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	switch int32(uint32(bk)>>12)&31 - 1 {
	case 0:
		g = G
		goto a
	default:
	case 5:
		goto ac
	}
d:
	bm = *(*int32)(unsafe.Add(a, uint32(U-4)))
	V = bm & -4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bn&2 == 0 {
		U = V
		goto ab
	}
	as = V
	goto X
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bl&15 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if ar != 0 {
		g = ar
		goto a
	}
	goto d
Z:
	H = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if H == 0 {
		g = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	switch int32(uint32(br)>>12)&31 - 1 {
	case 0:
		goto ad
	default:
		g = k
		goto a
	case 5:
		goto ae
	}
Y:
	l = x
	goto c
aa:
	at = *(*int32)(unsafe.Add(a, uint32(x+8)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bp&15 != 0 {
		g = k
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(at+12)))
	l = bq
	goto c
ad:
	g = H
	goto a
ae:
	au = *(*int32)(unsafe.Add(a, uint32(H+8)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bs&15 != 0 {
		g = k
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(au+12)))
	l = bt
	goto c
P:
	m.StepsLeft = b - 1
	bv = Fn8582(m, I)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		n = W
		o = c
		p = f
		q = I
		r = 2
		goto b
	}
	aw = bv
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8785(m, v, f, t, d)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		n = y
		o = t
		p = f
		q = z
		r = 3
		goto b
	}
	goto S
T:
	m.StepsLeft = b - 1
	bA = Fn8634(m, v)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = y
		o = t
		p = f
		q = z
		r = 4
		goto b
	}
	X = bA
	goto U
V:
	m.G0 = d + 16
	m.StepsLeft = b
	return X
B:
	bE = *(*int32)(unsafe.Add(a, uint32(v+76)))
	J = bE
	goto C
D:
	bG = m.G1
	if bG == 2 {
		goto af
	}
	ab = J
ag:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto ah
	}
	ay = 0
ai:
	if base.B2i32(bN == 0)|base.B2i32(ay == 0) != 0 {
		goto aj
	}
ak:
	bW = m.G1
	if bW == 0 {
		goto al
	}
am:
	b7 = m.G1
	if b7 == 1 {
		n = J
		o = Y
		p = Z
		q = aa
		r = 5
		goto b
	}
	goto E
af:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ab = bM
	goto ag
an:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + az
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + az
	goto am
ah:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ay = bU
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4127(m, ab, 6, 10)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn4006(m, 16882294, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = aA
		o = aB
		p = aC
		q = aD
		r = 6
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var k, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, g, d, l, u, v, h, i, n, L, N, O, ax, ay, az int32
	var aA, aB, aC, aD, o, aE, aF, P, aG, Q, R, j, p, b, w, q int32
	var aH, S, aI, T, aJ, r, s, aK, U, V, aL, aM, W, X, Y, Z int32
	var aa, ab, x, aN, y, aO, ac, aP, z, t, A, aQ, aR, ad, aS, B int32
	var aT, ae, aU, af, aV, ag, aW, C, D, E, aX, aY, aZ, a0, a1, F int32
	var G, H, I, J, K, a2, a3, a4, a5, a6, a7, e, a8, a9, ba int32
	k = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	g = l0
	d = l1
	l = l2
	u = l3
	v = l4
	h = l5
	i = l6
	n = l7
	L = k
	N = k
	O = k
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	o = k
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	j = u
	p = v
	b = L
	w = N
	q = O
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	r = p
	s = w
j:
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(o == U) != 0 {
		goto k
	}
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	Y = r
	Z = h
n:
	aa = Y
	ab = Z
	x = s
o:
	aN = m.G1
	if aN != 0 {
		goto p
	}
	y = base.B2i32(i == 0)
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	t = y
	A = ab
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	B = t
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	C = g
	D = A
	E = i
w:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
a:
	a1 = m.G1
	if a1 == 0 {
		goto A
	}
B:
	m.StepsLeft = f
	return
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 44
	al = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = am
	d = aw
	l = an
	u = ao
	v = ap
	h = aq
	i = ar
	n = as
	L = at
	N = au
	O = av
	goto d
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = K
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 44
	m.StepsLeft = f
	return
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	o = aD
	goto f
g:
	aF = m.G0
	P = aF - 48
	m.G0 = P
	aG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Q = u & v
	R = *(*int32)(unsafe.Add(a, uint32(h+4)))
	j = Q
	p = base.B2i32(Q&R == 0)
	b = P
	w = R
	q = aG
	goto h
i:
	if p != 0 {
		aa = p
		ab = h
		x = w
		goto o
	}
	S = l << 2
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = S + aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	r = S
	s = b + 4
	goto j
k:
	V = 0
	m.StepsLeft = f - 1
	Fn9094(m, s, h, V)
	a = m.M
	f = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		F = g
		G = r
		H = h
		I = i
		J = s
		K = V
		goto b
	}
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = W - r
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Y = X
	Z = W
	goto n
p:
	y = aa
	goto q
r:
	if y != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if ac != 0 {
		goto C
	}
	z = 0
D:
	t = z + 36
	A = z
	goto s
C:
	aP = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	z = aP
	goto D
t:
	m.StepsLeft = f - 1
	aR = Fn7457(m, t, i, b)
	a = m.M
	f = m.StepsLeft
	ad = 1
	aS = m.G1
	if aS == ad {
		F = g
		G = t
		H = A
		I = i
		J = x
		K = ad
		goto b
	}
	B = aR
	goto u
v:
	if B == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if aU&j == 0 {
		goto a
	}
	af = l << 2
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	C = b + 4
	D = ae
	E = af
	goto w
x:
	m.StepsLeft = f - 1
	Fn9094(m, C, D, 0)
	a = m.M
	f = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		F = C
		G = B
		H = D
		I = E
		J = x
		K = 2
		goto b
	}
	goto y
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 - E
	goto a
A:
	m.G0 = b + 48
	goto B
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var g, b, d, W, X, Y, x, y, z, a2, a3, a4, a5, a6, a7, a8 int32
	var n, a9, ba, j, bb, Z, aa, ab, ac, A, ad, bc, ae, af, B, bd int32
	var ag, C, D, ah, ai, be, bf, aj, ak, o, E, i, F, G, bg, al int32
	var am, bh, bi, bj, p, q, r, s, bk, an, bl, bm, bn, ao, H, ap int32
	var k, I, J, bo, aq, ar, as, at, t, au, K, L, bp, av, aw, l int32
	var u, v, bq, w, br, ax, bs, ay, bt, bu, az, bv, bw, aA, bx, by int32
	var aB, aC, aD, aE, aF, aG, aH, bz, aI, bA, bB, bC, bD, bE, bF, bG int32
	var aJ, bH, bI, bJ, bK, bL, bM, bN, aK, bO, bP, N, bQ, aL, aM, bR int32
	var bS, bT, bU, bV, bW, bX, bY, aN, bZ, b0, b1, b2, b3, b4, b5, O int32
	var P, Q, R, S, T, U, V, b6, b7, b8, b9, ca, cb, f, cc, cd int32
	var ce int32
	var cf int64
	_ = bR
	h = 0
	aO = m.G1
	if aO == 2 {
		goto b
	}
	g = l0
	b = l1
	d = l2
	W = h
	X = h
	Y = h
	x = h
	y = h
	z = h
c:
	a2 = m.G1
	if a2 == 2 {
		goto d
	}
	n = h
e:
	a9 = m.G1
	if a9 == 0 {
		goto f
	}
	j = Y
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	o = W
	E = X
	i = x
	F = y
	G = z
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = o
	q = E
	r = F
	s = G
k:
	bk = m.G1
	an = 0
	if base.B2i32(bk == an)|base.B2i32(n == an) != 0 {
		goto l
	}
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ao = j
o:
	H = p
	ap = q
	k = ao
	I = r
	J = s
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	ar = ap
r:
	as = H
	at = ar
	t = k
	au = i
	K = I
	L = J
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	l = as
	u = at
	v = au
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	w = g
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	ay = w
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	aB = ay
	aC = l
	aD = u
	aE = t
	aF = v
	aG = K
	aH = L
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	m.StepsLeft = c
	return
b:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aT
	b = a1
	d = aU
	W = aW
	X = aV
	Y = aX
	x = aY
	y = aZ
	z = a0
	goto c
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = V
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 36
	m.StepsLeft = c
	return
d:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	n = a8
	goto e
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	j = ba
	goto g
h:
	if j == 0 {
		goto F
	}
	ac = 8
	A = *(*int32)(unsafe.Add(a, uint32(d+ac)))
	ad = 12
	bc = *(*int32)(unsafe.Add(a, uint32(d+ad)))
	ae = A + bc
	af = b + ac
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	ag = B + bd
	if uint32(ae) < uint32(ag) {
		goto G
	}
	C = ae
H:
	if uint32(B) < uint32(A) {
		goto I
	}
	D = A
J:
	ah = C - D
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(ah)<<32 | base.I64_extend_i32_u(D)
	ai = 4
	be = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	bf = *(*int32)(unsafe.Add(a, uint32(be-ai)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ak = aj - 107
	o = ak
	E = base.B2i32(26 < uint32(ak))
	i = aj
	F = C
	G = ah
	goto i
F:
	Z = 8
	aa = b + Z
	ab = d + Z
	cf = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = cf
	as = aa
	at = ab
	t = 0
	au = x
	K = y
	L = z
	goto s
G:
	C = ag
	goto H
I:
	D = B
	goto J
j:
	al = 1
	if al<<(uint(o)%32)&100925441 != 0 {
		goto K
	}
	am = al
L:
	if am != 0 {
		goto M
	}
N:
	bi = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	p = bj
	q = bi
	r = g + 4
	s = g + 264
	goto k
K:
	am = E
	goto L
M:
	bh = base.B2i32(i != 17)
	if i != 17 {
		H = o
		ap = bh
		k = j
		I = F
		J = G
		goto p
	}
	goto N
l:
	m.StepsLeft = c - 1
	Fn9220(m, r, s, p, q, 328)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		O = g
		P = p
		Q = q
		R = j
		S = i
		T = r
		U = s
		V = 0
		goto a
	}
	goto m
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = bn
	goto o
q:
	aq = base.B2i32(k == -1)
	if k == -1 {
		aB = g
		aC = H
		aD = aq
		aE = k
		aF = i
		aG = I
		aH = J
		goto B
	}
	ar = aq
	goto r
t:
	av = b + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = aw
	u = base.B2i32(aw&31 == 0)
	v = av
	goto u
v:
	if u != 0 {
		w = g + 156
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(v))) = l + 4
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	ay = g
	goto z
x:
	m.StepsLeft = c - 1
	Fn9249(m, w, b, d)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bs = m.G1
	if bs == ax {
		O = w
		P = l
		Q = u
		R = t
		S = v
		T = K
		U = L
		V = ax
		goto a
	}
	goto y
A:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bu == 121 {
		goto O
	}
P:
	aA = d + 2
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	by = bx | 1
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(by)
	m.StepsLeft = c
	return
O:
	az = b + 16
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	bw = bv | 4
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(bw)
	goto P
C:
	aI = 0
	bA = m.G1
	if bA == 2 {
		goto Q
	}
	aJ = aI
R:
	bH = m.G1
	if bH == 2 {
		goto S
	}
	aK = aI
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	N = aJ
V:
	bQ = m.G1
	aL = 0
	if base.B2i32(bQ == aL)|base.B2i32(aK == aL) != 0 {
		goto W
	}
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
Z:
	b4 = m.G1
	if b4 == 1 {
		O = aB
		P = aC
		Q = aD
		R = aE
		S = aF
		T = aG
		U = aH
		V = 2
		goto a
	}
	goto D
Q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aJ = bG
	goto R
aa:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aN
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = N
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aN
	goto Z
S:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aK = bN
	goto T
U:
	bP = *(*int32)(unsafe.Add(a, _consts[103]))
	N = bP
	goto V
W:
	aM = 1
	m.StepsLeft = c - 1
	bR = Fn9807(m, 17001842, 33, aM, N)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == aM {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	if p == 18097248 {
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
	Fn9224(m, Q, R, P, S, 187, g)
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
	*(*int32)(unsafe.Add(a, uint32(K))) = 18097248
	goto r
t:
	ah = aR
	goto u
v:
	m.StepsLeft = b - 1
	aT = Fn9193(m, k, i)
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
	Fn9220(m, w, y, v, x, 83)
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
	Fn9191(m, k, 239)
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
	Fn9191(m, k, 191)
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
	Fn9191(m, k, 189)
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
func Fn9442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, A, d, S, k, l, T, U, V, af, W, X, Y, aS int32
	var aT, aU, aV, aW, aX, aY, n, aZ, a0, ag, B, e, a1, a2, a3, a4 int32
	var a5, o, C, D, p, E, a6, ah, ai, a7, a8, a9, ba, bb, aj, bc int32
	var bd, F, G, be, bf, bg, bh, bi, bj, bk, ak, bl, bm, al, am, bn int32
	var an, bo, bp, bq, ao, br, ap, bs, bt, bu, bv, bw, bx, aq, by, bz int32
	var bA, bB, bC, H, I, J, K, bD, ar, bE, as, L, Z, aa, N, bF int32
	var bG, at, q, bH, bI, bJ, bK, bL, O, P, Q, R, bM, bN, bO, bP int32
	var ab, ac, bQ, bR, bS, ad, bT, bU, bV, b, r, au, bW, bX, av, aw int32
	var bY, bZ, b0, ax, b1, b2, ay, b3, ae, b4, b5, az, b6, b7, b8, b9 int32
	var ca, cb, i, h, aA, s, t, u, v, w, x, y, z, cc, cd, ce int32
	var cf, cg, ch, g, ci, cj, ck int32
	var cl, cm int64
	j = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	A = l0
	d = l1
	S = l2
	k = l3
	l = l4
	T = l5
	U = l6
	V = j
	af = j
	W = j
	X = j
	Y = j
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	n = j
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	B = S
	e = af
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	o = B
	C = V
	D = W
	p = X
	E = Y
n:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(n == ah) != 0 {
		goto o
	}
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	H = o
	I = C
	J = D
	K = E
r:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	as = H
	L = I
	Z = J
	aa = p
	N = K
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	q = as
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	O = k
	P = l
	Q = Z
	R = aa
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	ab = O
	ac = P
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
	ad = d
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 48
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	A = aG
	d = aH
	S = aI
	k = aJ
	l = aK
	T = aL
	U = aM
	V = aR
	af = aN
	W = aO
	X = aP
	Y = aQ
	goto h
c:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 48
	m.StepsLeft = c
	return
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	n = aY
	goto j
k:
	a0 = m.G0
	ag = a0 - 32
	m.G0 = ag
	B = base.B2i32(uint32(S) < 47)
	e = ag
	goto l
m:
	if B != 0 {
		as = B
		L = V
		Z = W
		aa = X
		N = Y
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+204)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+196)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+200)))
	o = a5
	C = a4
	D = a2
	p = a3
	E = e + 16
	goto n
o:
	ai = 0
	a7 = m.G1
	if a7 == 2 {
		goto J
	}
	F = E
	G = C
K:
	be = m.G1
	if be == 2 {
		goto L
	}
	ak = ai
M:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto N
	}
	al = base.B2i32(4294967125 < uint32(G-171))
O:
	if al != 0 {
		goto P
	}
	am = 1
Q:
	if am != 0 {
		goto R
	}
S:
	bq = m.G1
	if bq == 0 {
		goto T
	}
e:
	bB = m.G1
	if bB == 1 {
		s = o
		t = k
		u = l
		v = C
		w = D
		x = p
		y = E
		z = 0
		goto c
	}
	goto p
J:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	F = bc
	G = bd
	goto K
U:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = G
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	goto e
L:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ak = bk
	goto M
N:
	al = ai
	goto O
P:
	am = bl
	goto Q
R:
	bn = m.G1
	an = 0
	if base.B2i32(bn == an)|base.B2i32(ak == an) != 0 {
		goto V
	}
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = c - 1
	Fn9746(m, 16981824, 16908263, 723, 16859271)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ao = G << 1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+uint32(_consts[104]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+uint32(_consts[105]))))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = br - ap
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 18106176
	goto e
q:
	cl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cl
	H = p - o
	I = d + 276
	J = o - D
	K = d + 4
	goto r
s:
	m.StepsLeft = c - 1
	Fn9224(m, K, I, J, H, 281, e)
	a = m.M
	c = m.StepsLeft
	ar = 1
	bE = m.G1
	if bE == ar {
		s = H
		t = k
		u = l
		v = I
		w = J
		x = p
		y = K
		z = ar
		goto c
	}
	goto t
v:
	bG = *(*int32)(unsafe.Add(a, uint32(d+204)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bG
	at = d + 196
	cm = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cm
	q = at
	goto w
x:
	m.StepsLeft = c - 1
	Fn9364(m, d)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		s = q
		t = k
		u = l
		v = L
		w = Z
		x = aa
		y = N
		z = 2
		goto c
	}
	goto y
z:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK*12)+uint32(_consts[106])))
	O = k & 4
	P = (l + 1) & 65535
	Q = e + 8
	R = bL
	goto A
B:
	m.StepsLeft = c - 1
	Fn9399(m, Q, d, R, O, 282, P)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		s = q
		t = O
		u = P
		v = L
		w = Q
		x = R
		y = N
		z = 3
		goto c
	}
	goto C
D:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = e + 16
	ac = bP
	goto E
F:
	m.StepsLeft = c - 1
	bR = Fn9505(m, d, ab, ac, T, U)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		s = q
		t = ab
		u = ac
		v = L
		w = Q
		x = R
		y = N
		z = 4
		goto c
	}
	ad = bR
	goto G
H:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU*12)+uint32(_consts[107])))
	if 9 <= uint32(bV) {
		goto Y
	}
Z:
	aA = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	m.G0 = e + 32
	goto I
Y:
	b = ad
	r = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch au - 107 {
	case 0:
		goto ab
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		i = r
		goto b
	case 22:
		goto ac
	case 26:
		goto ad
	case 36:
		goto ae
	case 45:
		goto af
	default:
	}
	switch au - 17 {
	case 0:
		goto ag
	default:
		i = r
	case 2:
		goto ah
	}
b:
	h = i
a:
	if h != 0 {
		aA = 2
		goto aa
	}
	goto Z
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	i = base.B2i32(cb != 0)
	goto b
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b = ca
	goto f
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if b8 != 0 {
		i = r
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	h = base.B2i32(b9 != 0)
	goto a
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if b5 != 0 {
		i = r
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if az == 0 {
		goto ai
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	h = base.B2i32(b7 != 14)
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if av != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if aw != 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if bZ == 0 {
		goto d
	}
ak:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if b0&16 != 0 {
		goto d
	}
	ax = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if b1 == 0 {
		i = ax
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if b2 != 0 {
		i = ax
		goto b
	}
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ay == 0 {
		goto al
	}
	if av != 0 {
		goto am
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if b3 != 0 {
		goto an
	}
	ae = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if b4 == ae {
		b = ay
		r = ae
		goto f
	}
	i = ae
	goto b
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(bX != 0)
	goto a
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(bW != 0)
	goto a
aj:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bY == 12 {
		goto ak
	}
	goto d
al:
	h = 0
	goto a
am:
	h = 0
	goto a
an:
	h = 0
	goto a
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	h = base.B2i32(b6 != 0)
	goto a
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, c int32
	var d, f, ac, ad, l, L, ae, a0, a1, a2, a3, a4, a5, a6, n, a7 int32
	var a8, af, ag, j, N, g, a9, ba, O, P, ah, ai, v, Q, R, bb int32
	var bc, bd, o, p, q, r, be, aj, bf, bg, ak, al, am, an, bh, ao int32
	var k, S, bi, ap, w, s, aq, T, ar, bj, as, at, U, au, x, y int32
	var z, A, bk, av, bl, V, W, X, Y, bm, bn, aw, t, ax, Z, aa int32
	var bo, B, bp, ay, az, u, C, D, bq, E, br, bs, aA, bt, aB, aC int32
	var aD, aE, bu, aF, bv, bw, bx, by, bz, bA, bB, aG, bC, bD, bE, bF int32
	var bG, bH, bI, aH, bJ, bK, ab, bL, aI, aJ, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, aK, bU, bV, bW, bX, bY, bZ, b0, F, G, H, I, J, K int32
	var b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	var ca, aL, aM, cb int64
	_ = bM
	i = 0
	aN = m.G1
	if aN == 2 {
		goto c
	}
	c = l0
	d = l1
	f = l2
	ac = i
	ad = i
	l = i
	L = i
	ae = i
d:
	a0 = m.G1
	if a0 == 2 {
		goto e
	}
	n = i
f:
	a7 = m.G1
	if a7 == 0 {
		goto g
	}
	j = ac
	N = ad
	g = ae
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	v = j
	Q = N
	R = L
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	o = v
	p = Q
	q = l
	r = R
l:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(n == aj) != 0 {
		goto m
	}
n:
	bg = m.G1
	if bg == 0 {
		V = o
		W = p
		X = q
		Y = r
		goto b
	}
	ak = o
	al = p
	am = q
	an = r
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	x = ak
	y = al
	z = am
	A = an
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	V = x
	W = y
	X = z
	Y = A
b:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	aw = V
u:
	t = aw
	ax = W
	Z = X
	aa = Y
v:
	bo = m.G1
	if bo != 0 {
		goto w
	}
	B = base.B2i32(t == -1)
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	u = B
	C = Z
	D = aa
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	E = c
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	aA = E
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	aB = aA
	aC = u
	aD = C
	aE = D
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
c:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = aS
	d = aT
	f = aU
	ac = aV
	ad = aW
	l = aZ
	L = aX
	ae = aY
	goto d
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = K
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 32
	m.StepsLeft = b
	return
e:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	n = a6
	goto f
g:
	a8 = m.G0
	af = a8 - 16
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = ag
	N = base.B2i32(ag == 140)
	g = af
	goto h
i:
	if N == 0 {
		goto K
	}
L:
	O = d + 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto M
	}
	v = base.B2i32(j != 140)
	Q = O
	R = P
	goto j
K:
	ba = base.B2i32(j != 71)
	if j != 71 {
		V = j
		W = ba
		X = l
		Y = L
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	ah = d + 12
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	t = ai
	ax = ah
	Z = l
	aa = P
	goto v
k:
	if v != 0 {
		ak = v
		al = Q
		am = l
		an = R
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	o = c + 4
	p = c + 276
	q = bd
	r = bc
	goto l
m:
	m.StepsLeft = b - 1
	Fn9220(m, o, p, r, q, 191)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		F = c
		G = o
		H = p
		I = q
		J = r
		K = 0
		goto a
	}
	goto n
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c+204)))
	k = *(*int32)(unsafe.Add(a, uint32(c+200)))
	S = ao - k
	bi = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if k == ao {
		goto N
	}
	ap = 0
	w = k
	s = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < 8 {
		goto P
	}
	aq = 8
	ca = *(*int64)(unsafe.Add(a, uint32(w)))
	aL = ca ^ base.I64_extend_i32_u(ap)*72340172838076673
	aM = -9187201950435737472
	if (72340172838076672-aL|aL)&aM == aM {
		w = w + aq
		s = s - aq
		goto O
	}
Q:
	T = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = T + w
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bj == ap {
		at = ar
		goto S
	}
	as = T + 1
	if s != as {
		T = as
		goto R
	}
T:
	at = 0
S:
	U = at
U:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	if U != 0 {
		goto V
	}
	au = S
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = cb
	x = c + 4
	y = S
	z = k - bi
	A = c + 276
	goto q
N:
	U = 0
	goto U
P:
	if s == 0 {
		goto T
	}
	goto Q
V:
	au = U - k
	goto W
r:
	m.StepsLeft = b - 1
	Fn9224(m, x, A, z, y, 192, g)
	a = m.M
	b = m.StepsLeft
	av = 1
	bl = m.G1
	if bl == av {
		F = c
		G = x
		H = y
		I = z
		J = A
		K = av
		goto a
	}
	goto s
t:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bn
	goto u
w:
	B = ax
	goto x
y:
	if B != 0 {
		aB = c
		aC = B
		aD = Z
		aE = aa
		goto G
	}
	ay = d + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = az
	C = base.B2i32(az&31 == 0)
	D = ay
	goto z
A:
	if C != 0 {
		E = c + 156
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(D))) = u + 4
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	aA = c
	goto E
C:
	m.StepsLeft = b - 1
	Fn9249(m, E, d, f)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		F = E
		G = t
		H = u
		I = C
		J = D
		K = 2
		goto a
	}
	goto D
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return
H:
	aF = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	aG = aF
Y:
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	aH = aF
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	ab = aG
ac:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(aH == aI) != 0 {
		goto ad
	}
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
ag:
	bZ = m.G1
	if bZ == 1 {
		F = aB
		G = t
		H = aC
		I = aD
		J = aE
		K = 3
		goto a
	}
	goto I
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = bB
	goto Y
ah:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aK
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ab
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aK
	goto ag
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aH = bI
	goto aa
ab:
	bK = *(*int32)(unsafe.Add(a, _consts[103]))
	ab = bK
	goto ac
ad:
	aJ = 1
	m.StepsLeft = b - 1
	bM = Fn9807(m, 17001842, 33, aJ, ab)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aJ {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bd, be, bf, bg, bh, am, bi, bj, c, o, bk, bl, bm, bn, bo int32
	var bp, bq, P, br, bs, an, ao, bt, ap, bu, bv, bw, bx, by, aq, bz int32
	var bA, d, e, bB, bC, bD, bE, bF, bG, bH, Q, bI, bJ, ar, bK, bL int32
	var as, p, bM, bN, bO, bP, bQ, q, bR, bS, bT, bU, f, at, au, r int32
	var bV, bW, bX, bY, bZ, b0, b1, s, b2, b3, av, t, g, b4, h, b5 int32
	var aw, ax, b6, b7, R, b8, u, ay, b9, ca, v, w, cb, cc, az, cd int32
	var aA, x, aB, aC, ce, aD, S, T, cf, cg, y, ch, ci, cj, aE, aF int32
	var ck, U, V, W, X, cl, cm, cn, co, cp, cq, z, cr, cs, ct, aG int32
	var cu, Y, cv, A, cw, cx, aH, cy, aI, cz, aJ, aK, cA, cB, cC, cD int32
	var cE, cF, aL, cG, cH, cI, Z, cJ, aa, cK, B, cL, cM, cN, cO, cP int32
	var cQ, aM, cR, cS, i, j, cT, cU, cV, cW, cX, cY, cZ, ab, c0, c1 int32
	var aN, c2, c3, aO, C, c4, c5, c6, c7, c8, D, c9, da, db, dc, k int32
	var aP, aQ, E, dd, de, df, dg, dh, di, dj, F, dk, dl, aR, G, l int32
	var dm, n, dn, aS, aT, do, dp, ac, dq, H, aU, dr, ds, I, J, dt int32
	var du, aV, dv, aW, K, aX, aY, dw, aZ, ad, ae, dx, dy, L, dz, dA int32
	var dB, a0, a1, dC, af, ag, ah, ai, dD, dE, dF, dG, dH, dI, N, dJ int32
	var dK, dL, a2, dM, aj, dN, O, dO, dP, a3, dQ, a4, dR, a5, a6, dS int32
	var dT, dU, dV, dW, dX, a7, dY, dZ, d0, ak, a8, d1, a9, d2, ba, bb int32
	var d3, d4, d5, d6, d7, d8, bc, d9, ea, eb int32
	al = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	c = l0
	o = l1
k:
	bk = m.G1
	if bk == 2 {
		goto l
	}
	P = al
m:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto n
	}
	an = base.B2i32(l2&4 == 0)
o:
	if an != 0 {
		goto p
	}
	ao = 1
q:
	if ao != 0 {
		goto r
	}
	B = c
s:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(P == 1) != 0 {
		goto t
	}
	a9 = B
u:
	d2 = m.G1
	if d2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = bi
	o = bj
	goto k
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bb
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ba
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = o
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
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
	P = bq
	goto m
n:
	an = l2
	goto o
p:
	ao = br
	goto q
r:
	bt = m.G1
	ap = 0
	if base.B2i32(bt == ap)|base.B2i32(P == ap) != 0 {
		goto w
	}
	aa = c
x:
	cK = m.G1
	if cK == 0 {
		goto y
	}
	B = aa
	goto s
w:
	bu = m.G1
	if bu == 2 {
		goto z
	}
	d = c
	e = o
A:
	bB = m.G1
	if bB == 2 {
		goto B
	}
	Q = al
C:
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto D
	}
	ar = base.B2i32(d == -2)
E:
	if bI|ar == 0 {
		goto F
	}
G:
	bL = m.G1
	as = 0
	if base.B2i32(bL == as)|base.B2i32(Q == as) != 0 {
		goto H
	}
	Y = d
I:
	cv = m.G1
	if cv == 0 {
		Z = Y
		goto a
	}
	A = Y
J:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(Q == 1) != 0 {
		goto K
	}
	aI = A
L:
	cz = m.G1
	if cz == 0 {
		Z = aI
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cJ = m.G1
	if cJ == 1 {
		ba = c
		bb = 0
		goto e
	}
	aa = Z
	goto x
z:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d = bz
	e = bA
	goto A
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aK
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = e
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	Z = 0
	goto a
B:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	Q = bH
	goto C
D:
	ar = 0
	goto E
F:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bK != 47 {
		A = d
		goto J
	}
	goto G
H:
	p = 0
	bM = m.G1
	if bM == 2 {
		goto M
	}
	f = e
	at = p
	au = p
	r = p
N:
	bV = m.G1
	if bV == 2 {
		goto O
	}
	s = p
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	t = at
	g = au
R:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	h = t
T:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(s == aw) != 0 {
		goto U
	}
	R = f
V:
	b8 = m.G1
	if b8 == 0 {
		x = R
		aB = h
		aC = r
		goto W
	}
	u = R
	ay = h
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	v = ay
	w = r
Z:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto aa
	}
	aA = u
ab:
	x = aA
	aB = v
	aC = w
W:
	ce = m.G1
	if ce == 0 {
		goto ac
	}
	S = aB
	T = aC
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	y = S
af:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(s == 2) != 0 {
		goto ag
	}
	aE = y
ah:
	aF = aE
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cu = m.G1
	if cu == 1 {
		aJ = d
		aK = 0
		goto f
	}
	Y = aG
	goto I
M:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = bR
	at = bU
	au = bS
	r = bT
	goto N
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = X
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = W
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aG = 0
	goto g
O:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	s = b1
	goto P
Q:
	b3 = m.G0
	av = b3 - 16
	m.G0 = av
	t = 0
	g = av
	goto R
S:
	if t != 0 {
		u = f
		ay = t
		goto X
	}
	h = g + 12
	goto T
U:
	ax = 1
	m.StepsLeft = b - 1
	b6 = Fn9722(m, f, h, 18889108, 18889112, ax)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ax {
		U = f
		V = h
		W = r
		X = 0
		goto b
	}
	R = b6
	goto V
Y:
	ca = *(*int32)(unsafe.Add(a, _consts[108]))
	v = g + 12
	w = ca
	goto Z
aa:
	m.StepsLeft = b - 1
	cc = Fn9741(m, u, v, 18889108, w)
	a = m.M
	b = m.StepsLeft
	az = 1
	cd = m.G1
	if cd == az {
		U = u
		V = v
		W = w
		X = az
		goto b
	}
	aA = cc
	goto ab
ac:
	aD = -1
	S = aD
	T = base.B2i32(x != aD)
	goto ad
ae:
	if T != 0 {
		cg = *(*int32)(unsafe.Add(a, _consts[109]))
		y = cg
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 44
	aF = S
	goto ai
ag:
	m.StepsLeft = b - 1
	ci = Fn9717(m, x, y)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		U = x
		V = y
		W = T
		X = 2
		goto b
	}
	aE = ci
	goto ah
aj:
	m.G0 = g + 16
	aG = aF
	goto g
K:
	m.StepsLeft = b - 1
	cx = Fn9717(m, A, e)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cy = m.G1
	if cy == aH {
		aJ = A
		aK = aH
		goto f
	}
	aI = cx
	goto L
y:
	m.StepsLeft = b
	return aa
t:
	cM = m.G1
	if cM == 2 {
		goto ak
	}
	i = B
	j = o
al:
	cT = m.G1
	if cT == 2 {
		goto am
	}
	ab = 0
an:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto ao
	}
	aN = base.B2i32(i == -2)
ap:
	if c0|aN == 0 {
		goto aq
	}
ar:
	c3 = m.G1
	aO = 0
	if base.B2i32(c3 == aO)|base.B2i32(ab == aO) != 0 {
		goto as
	}
	aj = i
at:
	dN = m.G1
	if dN == 0 {
		ak = aj
		goto c
	}
	O = aj
au:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ab == 1) != 0 {
		goto av
	}
	a4 = O
aw:
	dR = m.G1
	if dR == 0 {
		ak = a4
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = 1
	d1 = m.G1
	if d1 == a8 {
		ba = B
		bb = a8
		goto e
	}
	a9 = ak
	goto u
ak:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aM)))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	i = cR
	j = cS
	goto al
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = a6
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = j
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	ak = 0
	goto c
am:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ab = cZ
	goto an
ao:
	aN = 0
	goto ap
aq:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c2 != 47 {
		O = i
		goto au
	}
	goto ar
as:
	C = 0
	c4 = m.G1
	if c4 == 2 {
		goto ax
	}
	k = j
	aP = C
	aQ = C
	E = C
ay:
	dd = m.G1
	if dd == 2 {
		goto az
	}
	F = C
aA:
	dk = m.G1
	if dk == 0 {
		goto aB
	}
	G = aP
	l = aQ
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	n = G
aE:
	dn = m.G1
	aS = 0
	if base.B2i32(dn == aS)|base.B2i32(F == aS) != 0 {
		goto aF
	}
	ac = k
aG:
	dq = m.G1
	if dq == 0 {
		K = ac
		aX = n
		aY = E
		goto aH
	}
	H = ac
	aU = n
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	I = aU
	J = E
aK:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(F == 1) != 0 {
		goto aL
	}
	aW = H
aM:
	K = aW
	aX = I
	aY = J
aH:
	dw = m.G1
	if dw == 0 {
		goto aN
	}
	ad = aX
	ae = aY
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	L = ad
aQ:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(F == 2) != 0 {
		goto aR
	}
	a0 = L
aS:
	a1 = a0
aT:
	dC = m.G1
	if dC == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dM = m.G1
	if dM == 1 {
		a5 = i
		a6 = 0
		goto h
	}
	aj = a2
	goto at
ax:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	da = *(*int32)(unsafe.Add(a, uint32(D)+8))
	db = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k = c9
	aP = dc
	aQ = da
	E = db
	goto ay
d:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ai
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(N))) = af
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	a2 = 0
	goto i
az:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	F = dj
	goto aA
aB:
	dl = m.G0
	aR = dl - 16
	m.G0 = aR
	G = 0
	l = aR
	goto aC
aD:
	if G != 0 {
		H = k
		aU = G
		goto aI
	}
	n = l + 12
	goto aE
aF:
	aT = 1
	m.StepsLeft = b - 1
	do = Fn9722(m, k, n, 18889108, 18889112, aT)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == aT {
		af = k
		ag = n
		ah = E
		ai = 0
		goto d
	}
	ac = do
	goto aG
aJ:
	ds = *(*int32)(unsafe.Add(a, _consts[108]))
	I = l + 12
	J = ds
	goto aK
aL:
	m.StepsLeft = b - 1
	du = Fn9741(m, H, I, 18889108, J)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dv = m.G1
	if dv == aV {
		af = H
		ag = I
		ah = J
		ai = aV
		goto d
	}
	aW = du
	goto aM
aN:
	aZ = -1
	ad = aZ
	ae = base.B2i32(K != aZ)
	goto aO
aP:
	if ae != 0 {
		dy = *(*int32)(unsafe.Add(a, _consts[109]))
		L = dy
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 44
	a1 = ad
	goto aT
aR:
	m.StepsLeft = b - 1
	dA = Fn9716(m, K, L)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		af = K
		ag = L
		ah = ae
		ai = 2
		goto d
	}
	a0 = dA
	goto aS
aU:
	m.G0 = l + 16
	a2 = a1
	goto i
av:
	m.StepsLeft = b - 1
	dP = Fn9716(m, O, j)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dQ = m.G1
	if dQ == a3 {
		a5 = O
		a6 = a3
		goto h
	}
	a4 = dP
	goto aw
v:
	m.StepsLeft = b
	return a9
}
func Fn9737(m *base.Module, l0 int32) int32 {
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
	bg = Fn9722(m, f, h, 18889108, 18889112, an)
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
	bk = *(*int32)(unsafe.Add(a, _consts[108]))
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
	x = 18889108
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
	bH = Fn9722(m, v, w, x, A, as)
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
	bL = Fn9742(m, v, w, x)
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
		b0 = *(*int32)(unsafe.Add(a, _consts[109]))
		U = b0
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 44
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
	cj = Fn9712(m, C, B, 67117060)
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
	aL = Fn9841(m, 40)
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
	Y = Fn9841(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if Y != 0 {
		H = Y
		Z = c + 28
		goto av
	}
	m.StepsLeft = b - 1
	Fn9842(m, c)
	a = m.M
	b = m.StepsLeft
	K = 0
	goto a
aw:
	m.StepsLeft = b - 1
	cH = Fn9707(m, G, H, 4096, 0, Z)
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
	Fn9842(m, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9842(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = I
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
	cY = Fn9702(m, e)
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
func Fn9854(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = f*c + h&b
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l1*l4 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = g&b | i<<(uint(a)%64)
	return
}
