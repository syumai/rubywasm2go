package p81

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p71"
	"math"
	"unsafe"
)

func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aH, aI, aJ, aK, aL, d, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, i, q, D, j, k, E, l, F, r, ah, ai, aX, aY, aZ int32
	var a0, a1, a2, a3, n, a4, a5, aj, G, f, a6, H, a7, I, a8, ak int32
	var al, a9, ba, Z, bb, aa, am, bc, s, an, J, bd, ao, ap, g, be int32
	var bf, bg, aq, K, bh, ar, bi, bj, as, ab, c, bk, bl, ac, at, o int32
	var ad, au, bm, av, bn, L, N, bo, aw, bp, bq, O, br, bs, ax, ay int32
	var bt, bu, az, P, t, bv, bw, Q, R, bx, by, bz, ae, S, af, ag int32
	var bA, bB, bC, bD, bE, aA, aB, bF, T, U, bG, aC, V, bH, u, v int32
	var w, x, y, bI, bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	var bR, bS, h, aD, z, bT, bU, bV, aE, p, A, aF, W, aG, X, B float64
	var C float64
	Y = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	i = l0
	q = l1
	D = l2
	h = l3
	j = l4
	k = l5
	E = l6
	l = l7
	F = l8
	r = l9
	ah = Y
	ai = Y
	aD = float64(0)
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	n = Y
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	G = ah
	f = ai
	z = aD
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	H = G
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	I = H
p:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(n == ak) != 0 {
		goto q
	}
	Z = I
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	am = Z
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	an = am
	aE = z
v:
	J = an
	p = aE
b:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	ap = J
x:
	g = ap
	A = p
y:
	be = m.G1
	if be == 0 {
		goto z
	}
	K = q
A:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
C:
	bj = m.G1
	if bj == 0 {
		goto D
	}
	ab = K
	c = j
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	L = ab
	N = l
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	O = L
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	ax = O
	ay = N
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	az = ax
M:
	P = az
	t = ay
c:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	Q = P
	W = h
	R = c
O:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	bz = m.G1
	if bz == 0 {
		V = R
		goto d
	}
	ae = Q
	aG = W
	S = R
	af = t
	ag = g
	X = A
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	aA = S
	aB = ag
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
	T = aA
	U = aB
e:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	aC = T
Y:
	V = aC
d:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 60
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bS = *(*float64)(unsafe.Add(a, uint32(d)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aM
	q = aW
	D = aN
	h = bR
	j = aO
	k = aP
	E = aQ
	l = aR
	F = aS
	r = aT
	ah = aU
	ai = aV
	aD = bS
	goto h
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(e)+52)) = C
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 60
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
	n = a3
	goto j
k:
	a5 = m.G0
	aj = a5 - 32
	m.G0 = aj
	G = base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000)))
	f = aj
	z = h
	goto l
m:
	if G != 0 {
		J = G
		p = z
		goto b
	}
	H = i & 1
	goto n
o:
	if H != 0 {
		am = H
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	I = f + 16
	goto p
q:
	al = 1
	m.StepsLeft = b - 1
	a9 = Fn6978(m, i, 60, al, I)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == al {
		u = q
		B = h
		v = j
		w = l
		x = I
		C = z
		y = 0
		goto a
	}
	Z = a9
	goto r
s:
	if Z != 0 {
		goto aa
	}
	aa = 18623912
ab:
	bT = *(*float64)(unsafe.Add(a, uint32(aa)))
	J = aa
	p = bT
	goto b
aa:
	aa = 18623904
	goto ab
u:
	s = i >> 1
	if s <= 1581 {
		goto ac
	}
	if uint32(s) < 1931 {
		g = s
		A = z
		goto y
	}
	bV = *(*float64)(unsafe.Add(a, _consts[0]))
	an = s
	aE = bV
	goto v
ac:
	bU = *(*float64)(unsafe.Add(a, _consts[1]))
	J = s
	p = bU
	goto b
w:
	ao = base.F64_ne(p, float64(0))
	if ao != 0 {
		ae = q
		aG = h
		S = j
		af = l
		ag = ao
		X = p
		goto R
	}
	ap = i >> 1
	goto x
z:
	m.StepsLeft = b - 1
	bf = Fn384(m, g, q, D, h, E, l, f+28, r)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		aA = j
		aB = g
		goto V
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aq = 1
	K = bg<<(uint(aq)%32) | aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn348(m, K, j, F)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bi = m.G1
	if bi == ar {
		u = K
		B = h
		v = j
		w = l
		x = g
		C = A
		y = ar
		goto a
	}
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = base.B2i32(as == 0)
	c = as
	goto E
F:
	if ab != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	o = bl & 31
ad:
	ad = o - 10
	switch ad {
	case 0:
		P = ad
		t = o
		goto c
	default:
		av = o
	case 5:
		goto ae
	case 11:
		ax = ad
		ay = o
		goto K
	}
af:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	L = bn
	N = av
	goto G
ae:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bm = base.B2i32(au == 1)
	if au == 1 {
		T = c
		U = g
		goto e
	}
	P = bm
	t = o
	goto c
f:
	ac = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(ac)%32)&43 != 0 {
		goto ag
	}
	at = 0
ah:
	if at != 0 {
		av = ac
		goto af
	}
	o = c&1 | 20
	goto ad
ag:
	at = base.B2i32(uint32(ac) <= 5)
	goto ah
H:
	aw = 1
	m.StepsLeft = b - 1
	bp = Fn6978(m, c, L, aw, f)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == aw {
		u = L
		B = h
		v = c
		w = N
		x = g
		C = A
		y = 2
		goto a
	}
	O = bp
	goto I
J:
	bs = base.B2i32(O == 0)
	if O == 0 {
		P = bs
		t = N
		goto c
	}
	T = c
	U = g
	goto e
L:
	bu = base.B2i32(uint32(c) < 2)
	if uint32(c) < 2 {
		T = c
		U = g
		goto e
	}
	az = bu
	goto M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if bw != 0 {
		goto ai
	}
	aF = float64(1)
aj:
	Q = f + 24
	W = aF
	R = 1
	goto O
ai:
	aF = float64(-1)
	goto aj
P:
	m.StepsLeft = b - 1
	Fn344(m, i, W, Q, k)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		u = Q
		B = W
		v = R
		w = t
		x = g
		C = A
		y = 3
		goto a
	}
	goto Q
S:
	m.StepsLeft = b - 1
	Fn344(m, i, X, S, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		u = ae
		B = aG
		v = S
		w = af
		x = ag
		C = X
		y = 4
		goto a
	}
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	bE = Fn384(m, bD, ae, D, X, E, af, F, r)
	a = m.M
	b = m.StepsLeft
	V = bE
	goto d
W:
	V = 0
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	aC = 1
	goto Y
Z:
	m.G0 = f + 32
	m.StepsLeft = b
	return V
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aK, aL, aM, aN, aO, p, aP, aQ, aR, aS, aT, f, c, x, aj int32
	var ak, aU, aV, aW, aX, aY, aZ, a0, n, a1, a2, al, k, a3, y, a4 int32
	var am, a5, a6, P, a7, q, a8, a9, z, ba, bb, an, bc, ao, bd, A int32
	var be, bf, bg, ap, bh, bi, B, d, bj, C, bk, bl, bm, e, bn, aq int32
	var ar, as, Q, R, D, at, S, au, T, U, E, av, V, aw, F, W int32
	var G, ax, X, ay, Y, az, g, h, i, o, bo, Z, H, I, aa, aA int32
	var ab, aB, aC, ac, J, K, ad, aD, aE, aF, ae, L, af, aG, ag, aH int32
	var aI, ah, j, l, bp, N, bq, aJ, br, ai, bs, r, s, t, u, v int32
	var bt, bu, bv, bw, bx, by, w, bz, bA, bB int32
	O = 0
	aK = m.G1
	if aK == 2 {
		goto j
	}
	f = l0
	c = l1
	x = l2
	aj = O
	ak = O
k:
	aU = m.G1
	if aU == 2 {
		goto l
	}
	n = O
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	k = ak
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	y = aj
q:
	a4 = m.G1
	am = 0
	if base.B2i32(a4 == am)|base.B2i32(n == am) != 0 {
		goto r
	}
	P = y
s:
	a7 = m.G1
	if a7 != 0 {
		goto t
	}
	q = base.B2i32(P == 0)
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	z = x
w:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	ao = z
y:
	bd = m.G1
	if bd != 0 {
		goto z
	}
	A = k + 12
A:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
	ap = f
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	B = ap
	d = A
E:
	bj = m.G1
	if bj != 0 {
		goto F
	}
	C = d + 1
G:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	e = C
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	N = c
K:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
M:
	ai = N
d:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aP
	c = aT
	x = aQ
	aj = aR
	ak = aS
	goto k
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = v
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	m.StepsLeft = b
	return 0
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	n = a0
	goto m
n:
	a2 = m.G0
	al = a2 - 16
	m.G0 = al
	k = al
	goto o
p:
	if c != 0 {
		y = k + 12
		goto q
	}
	ai = 0
	goto d
r:
	m.StepsLeft = b - 1
	a5 = Fn5818(m, f, c, y)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		r = f
		s = c
		t = x
		u = y
		v = 0
		goto b
	}
	P = a5
	goto s
t:
	q = P
	goto u
v:
	if q != 0 {
		B = f
		d = x
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = a9 + 1
	goto w
x:
	m.StepsLeft = b - 1
	bb = Fn5821(m, f, c, z)
	a = m.M
	b = m.StepsLeft
	an = 1
	bc = m.G1
	if bc == an {
		r = f
		s = c
		t = z
		u = q
		v = an
		goto b
	}
	ao = bb
	goto y
z:
	A = ao
	goto A
B:
	m.StepsLeft = b - 1
	bf = Fn5820(m, f, c, A)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		r = f
		s = c
		t = A
		u = q
		v = 2
		goto b
	}
	ap = bf
	goto C
D:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ai = bi
	goto d
F:
	C = q
	goto G
H:
	m.StepsLeft = b - 1
	bl = Fn2944(m, C)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		r = B
		s = c
		t = d
		u = C
		v = 3
		goto b
	}
	e = bl
	goto I
J:
	if (e^c)&3 != 0 {
		goto O
	}
	aq = 0
	ar = base.B2i32(d != aq)
	if c&3 == aq {
		goto P
	}
	if d == 0 {
		goto Q
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(as)
	if as == 0 {
		goto R
	}
	Q = 1
	R = e + Q
	D = d - Q
	at = 0
	S = c + Q
	if S&3 == at {
		goto e
	}
	if D == 0 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(au)
	if au == 0 {
		j = D
		l = R
		goto a
	}
	T = 2
	U = e + T
	E = d - T
	av = 0
	V = c + T
	if V&3 == av {
		goto f
	}
	if E == 0 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aw)
	if aw == 0 {
		j = E
		l = U
		goto a
	}
	F = 3
	W = e + F
	G = d - F
	ax = 0
	X = c + F
	if X&F == ax {
		goto g
	}
	if G == 0 {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ay)
	if ay == 0 {
		j = G
		l = W
		goto a
	}
	Y = 4
	az = d - Y
	g = az
	h = e + Y
	i = c + Y
	o = base.B2i32(az != 0)
c:
	if o == 0 {
		ah = h
		goto h
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bo == 0 {
		goto S
	}
	if uint32(g) < 4 {
		J = g
		K = h
		ad = i
		goto i
	}
	Z = g
	H = h
	I = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = -2139062144
	if (16843008-aa|aa)&aA != aA {
		aD = Z
		aE = H
		aF = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	ab = 4
	aB = H + ab
	aC = I + ab
	ac = Z - ab
	if 3 < uint32(ac) {
		Z = ac
		H = aB
		I = aC
		goto T
	}
	J = ac
	K = aB
	ad = aC
i:
	if J == 0 {
		ah = K
		goto h
	}
	aD = J
	aE = K
	aF = ad
U:
	ae = aD
	L = aE
	af = aF
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aG)
	if aG == 0 {
		goto W
	}
	ag = 1
	aH = L + ag
	aI = ae - ag
	if aI != 0 {
		ae = aI
		L = aH
		af = af + ag
		goto V
	}
	ah = aH
h:
	j = 0
	l = ah
a:
	if j != 0 {
		goto X
	}
Y:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(bp)
	N = e
	goto K
O:
	J = d
	K = e
	ad = c
	goto i
P:
	g = d
	h = e
	i = c
	o = ar
	goto c
Q:
	g = d
	h = e
	i = c
	o = ar
	goto c
R:
	j = d
	l = e
	goto a
e:
	g = D
	h = R
	i = S
	o = base.B2i32(D != at)
	goto c
f:
	g = E
	h = U
	i = V
	o = base.B2i32(E != av)
	goto c
g:
	g = G
	h = W
	i = X
	o = base.B2i32(G != ax)
	goto c
S:
	j = g
	l = h
	goto a
W:
	j = ae
	l = L
	goto a
X:
	base.MemoryFill(m, l, int32(0), j)
	goto Y
L:
	aJ = 1
	m.StepsLeft = b - 1
	Fn5825(m, B, N, aJ)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == aJ {
		r = B
		s = N
		t = d
		u = e
		v = 4
		goto b
	}
	goto M
N:
	m.G0 = k + 16
	m.StepsLeft = b
	return ai
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bA) <= uint32(x) {
		af = D
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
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
	if bF&1 != 0 {
		goto aa
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bG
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
	aL = aK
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
	bN = Fn5818(m, G, d, aP)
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
	K = 16861055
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
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = ce
	goto am
an:
	m.StepsLeft = c - 1
	cg = Fn5881(m, aq, K, ao, ap)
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
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	N = cv
	O = cu
	P = i + 16
	goto B
C:
	a0 = 1
	m.StepsLeft = c - 1
	cx = Fn6978(m, O, N, a0, P)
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
	U = 16826314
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
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	az = c4
	goto ax
ay:
	m.StepsLeft = c - 1
	c6 = Fn5881(m, az, U, ax, ay)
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
	dl = *(*int32)(unsafe.Add(a, _consts[6]))
	W = dl
	X = dk
	goto N
O:
	bc = 1
	m.StepsLeft = c - 1
	dn = Fn6978(m, X, W, bc, i)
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
	dv = Fn5821(m, aD, Y, 0)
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
func Fn958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bl, bm, bn, bo, bp, an, bq, br, ao, k, bs, bt, bu, bv, bw int32
	var bx, by, L, bz, x, bA, bB, ap, bC, bD, aq, N, bE, bF, bG, bH int32
	var bI, bJ, ar, bK, bL, y, O, bM, bN, bO, bP, bQ, bR, bS, bT, as int32
	var bU, bV, bW, bX, bY, f, bZ, b0, b1, b2, b3, b4, b5, P, at, Q int32
	var R, S, T, U, b6, V, b7, b8, b9, ca, cb, cc, cd, l, ce, au int32
	var z, cf, cg, ch, ci, cj, W, ck, cl, cm, A, X, av, cn, co, cp int32
	var cq, cr, cs, ct, aw, cu, cv, Y, cw, ax, ay, cx, cy, az, cz, cA int32
	var cB, cC, cD, cE, cF, Z, cG, cH, cI, aA, cJ, c, cK, aB, aC, aD int32
	var aE, B, aF, aG, aH, cL, aI, aJ, C, d, g, n, aK, cM, h, cN int32
	var o, cO, aL, cP, aa, cQ, cR, aM, ab, cS, aN, cT, cU, cV, cW, cX int32
	var ac, cY, cZ, c0, ad, p, ae, c1, c2, c3, c4, c5, c6, c7, af, c8 int32
	var c9, D, da, aO, aP, db, dc, E, dd, de, ag, df, dg, aQ, dh, aR int32
	var di, aS, aT, aU, dj, dk, dl, dm, dn, do, ah, dp, dq, dr, aV, ds int32
	var aW, dt, aX, aY, aZ, i, du, a0, a1, a2, F, a3, a4, G, H, I int32
	var dv, a5, ai, dw, dx, dy, a6, aj, J, ak, al, am, dz, dA, dB, dC int32
	var dD, dE, dF, dG, K, dH, dI, dJ, dK, dL, dM, dN, dO, a7, dP, dQ int32
	var a8, dR, dS, dT, dU, dV, dW, a9, dX, dY, dZ, d0, d1, ba, d2, bb int32
	var d3, q, r, s, t, u, v, w, d4, d5, d6, d7, d8, d9, j, ea int32
	var eb, ec, bc, ed, bd, ee, ef, eg, eh, ei, ej, ek, be, el, em, en int32
	var bf, bg, eo, bh, ep, bi, bj, eq, er, es, et, eu, ev, bk, ew, ex int32
	var ey int32
	e = 0
	bl = m.G1
	if bl == 2 {
		goto j
	}
	ao = l0
	k = l1
k:
	bs = m.G1
	if bs == 2 {
		goto l
	}
	L = e
m:
	bz = m.G1
	if bz != 0 {
		goto n
	}
	x = base.B2i32(k&1 == 0)
o:
	bA = m.G1
	if x|bA != 0 {
		goto p
	}
	N = k >> 1
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(L == 1) != 0 {
		goto r
	}
	bh = x
s:
	ep = m.G1
	if ep == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	br = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = bq
	k = br
	goto k
b:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bj
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = x
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	m.StepsLeft = b
	return 0
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	L = by
	goto m
n:
	x = ao
	goto o
p:
	bB = m.G1
	ap = 0
	if base.B2i32(bB == ap)|base.B2i32(L == ap) != 0 {
		goto u
	}
	aq = k
v:
	N = aq
	goto q
u:
	m.StepsLeft = b - 1
	bC = Fn4254(m, k)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		bi = k
		bj = 0
		goto b
	}
	aq = bC
	goto v
r:
	bF = m.G1
	if bF == 2 {
		goto w
	}
	y = 0
	O = N
x:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto y
	}
	as = 0
z:
	if base.B2i32(bM == 0)|base.B2i32(as == 0) != 0 {
		goto A
	}
	bd = y
B:
	ee = m.G1
	if ee == 0 {
		bf = bd
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = 1
	eo = m.G1
	if eo == bg {
		bi = N
		bj = bg
		goto b
	}
	bh = bf
	goto s
w:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	y = bK
	O = bL
	goto x
C:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(be))) = y
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = O
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	bf = 0
	goto c
y:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	as = bT
	goto z
A:
	bU = m.G1
	if bU == 2 {
		goto D
	}
	P = e
	at = y
	Q = e
	R = e
	S = e
	T = e
	U = O
E:
	b6 = m.G1
	if b6 != 0 {
		goto F
	}
	V = 0
G:
	b7 = m.G1
	if b7 == 2 {
		goto H
	}
	l = e
I:
	ce = m.G1
	au = 0
	if base.B2i32(ce == au)|base.B2i32(l == au) != 0 {
		goto J
	}
	c = R
K:
	cK = m.G1
	if cK == 0 {
		goto L
	}
	aC = P
	aD = Q
M:
	aE = aC
	B = V
	aF = aD
	aG = S
	aH = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto O
	}
	aI = B
	aJ = aG
P:
	C = aE
	d = aI
	g = aF
	n = aJ
	aK = aH
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = m.G1
	if cM != 0 {
		goto R
	}
	h = base.B2i32(g&U == 0)
S:
	cN = m.G1
	if cN == 0 {
		goto T
	}
	o = C
U:
	cO = m.G1
	if o != 0 {
		goto V
	}
	aL = 1
W:
	if aL != 0 {
		goto X
	}
	ab = o
Y:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 2) != 0 {
		goto Z
	}
	aW = ab
aa:
	dt = m.G1
	if dt == 0 {
		goto ab
	}
	i = aW
ac:
	du = m.G1
	if du == 0 {
		goto ad
	}
	a4 = d
	G = g
	H = n
	I = h
ae:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	ai = a4
ag:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 3) != 0 {
		goto ah
	}
	a6 = ai
ai:
	aj = i
	J = a6
	ak = G
	al = H
	am = I
d:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 4) != 0 {
		goto aj
	}
	bb = J
ak:
	d3 = m.G1
	if d3 == 0 {
		bc = bb
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ed = m.G1
	if ed == 1 {
		goto C
	}
	bd = bc
	goto B
D:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = b5
	at = bZ
	Q = b0
	R = b1
	S = b2
	T = b3
	U = b4
	goto E
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = w
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 28
	bc = 0
	goto e
F:
	V = at
	goto G
H:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	l = cd
	goto I
J:
	z = 0
	cf = m.G1
	if cf == 2 {
		goto al
	}
	A = z
	X = z
	av = z
am:
	cn = m.G1
	if cn == 2 {
		goto an
	}
	aw = z
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	Y = av
aq:
	cw = m.G1
	ax = 0
	if base.B2i32(cw == ax)|base.B2i32(aw == ax) != 0 {
		goto ar
	}
	az = A
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		q = P
		r = V
		s = Q
		t = R
		u = S
		v = T
		w = 0
		goto a
	}
	c = aA
	goto K
al:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	cl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(W)+8))
	A = ck
	X = cl
	av = cm
	goto am
au:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ay
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aA = 0
	goto f
an:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aw = ct
	goto ao
ap:
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = cv
	goto aq
ar:
	ay = 0
	m.StepsLeft = b - 1
	cx = Fn5906(m, Y, A, X, ay)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto au
	}
	az = cx
	goto as
at:
	aA = az
	goto f
L:
	aB = 1
	aC = aB
	aD = aB
	goto M
O:
	aI = B + 1
	aJ = B<<3 + 17996352
	goto P
R:
	h = aK
	goto S
T:
	if h != 0 {
		i = C
		goto ac
	}
	o = C & 1
	goto U
V:
	aL = cO
	goto W
X:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 1) != 0 {
		goto av
	}
	aM = o
aw:
	ab = aM
	goto Y
av:
	aa = 1
	m.StepsLeft = b - 1
	cQ = Fn5919(m, c, 16777336, aa)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aa {
		q = o
		r = d
		s = g
		t = c
		u = n
		v = h
		w = aa
		goto a
	}
	aM = cQ
	goto aw
Z:
	aN = 0
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	ad = c
	p = n
	ae = aN
ay:
	c1 = m.G1
	if c1 == 2 {
		goto az
	}
	af = aN
aA:
	c8 = m.G1
	if c8 == 0 {
		goto aB
	}
	D = ad
aC:
	da = m.G1
	aO = 0
	if base.B2i32(da == aO)|base.B2i32(af == aO) != 0 {
		goto aD
	}
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	E = D
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	ag = ae
aI:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(af == 1) != 0 {
		goto aJ
	}
	aR = E
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		q = ab
		r = d
		s = g
		t = c
		u = n
		v = h
		w = 2
		goto a
	}
	aW = aV
	goto aa
ax:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = cY
	p = cZ
	ae = c0
	goto ay
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aU
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aT
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	aV = 0
	goto g
az:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	af = c7
	goto aA
aB:
	if p != 0 {
		E = ad
		goto aG
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[7]))
	D = c9
	goto aC
aD:
	aP = 0
	m.StepsLeft = b - 1
	Fn2345(m, D, 16831967, aP)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aS = D
		aT = ae
		aU = aP
		goto h
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	de = Fn8202(m, p)
	a = m.M
	b = m.StepsLeft
	ag = de
	goto aI
aJ:
	m.StepsLeft = b - 1
	dg = Fn5919(m, E, p, ag)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	dh = m.G1
	if dh == aQ {
		aS = E
		aT = ag
		aU = aQ
		goto h
	}
	aR = dg
	goto aK
aL:
	aV = aR
	goto g
ab:
	aX = g << 1
	aY = 0
	aZ = base.B2i32(d != 13)
	if d != 13 {
		aE = aY
		B = d
		aF = aX
		aG = aZ
		aH = h
		goto N
	}
	aj = aY
	J = d
	ak = aX
	al = aZ
	am = h
	goto d
ad:
	a0 = n + 8
	a1 = 1
	a2 = g << (uint(a1) % 32)
	F = d + a1
	a3 = base.B2i32(F != 14)
	if F != 14 {
		C = i
		d = F
		g = a2
		n = a0
		aK = a3
		goto Q
	}
	a4 = F
	G = a2
	H = a0
	I = a3
	goto ae
af:
	a5 = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		aj = i
		J = a5
		ak = G
		al = H
		am = I
		goto d
	}
	ai = a5
	goto ag
ah:
	m.StepsLeft = b - 1
	dx = Fn5919(m, c, 17996340, 4)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		q = i
		r = ai
		s = G
		t = c
		u = H
		v = I
		w = 3
		goto a
	}
	a6 = dx
	goto ai
aj:
	dA = m.G1
	if dA == 2 {
		goto aM
	}
	K = c
aN:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	a7 = 0
aP:
	if base.B2i32(dH == 0)|base.B2i32(a7 == 0) != 0 {
		goto aQ
	}
	a8 = K
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		q = aj
		r = J
		s = ak
		t = c
		u = al
		v = am
		w = 4
		goto a
	}
	bb = ba
	goto ak
aM:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	K = dG
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + a9
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = K
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + a9
	ba = 0
	goto i
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a7 = dO
	goto aP
aQ:
	m.StepsLeft = b - 1
	dP = Fn5880(m, K)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aT
	}
	a8 = dP
	goto aR
aS:
	ba = a8
	goto i
t:
	m.StepsLeft = b
	return bh
}
func Fn1343(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, dI, dJ, dK, dL, dM, aA, dN, dO, dP, h, G, bO, dQ, dR, dS int32
	var dT, dU, dV, dW, d, dX, dY, bP, bQ, dZ, bR, c, bS, j, d0, d1 int32
	var H, d2, bT, aB, d3, d4, d5, d6, d7, I, d8, d9, ea, eb, aC, k int32
	var bU, bV, ec, ed, ee, ef, eg, eh, ei, aD, ej, ek, bW, el, l, aE int32
	var em, bX, en, eo, aF, ep, J, eq, aG, er, es, bY, et, bZ, b0, eu int32
	var ev, ew, ex, ey, ez, K, eA, eB, eC, b1, eD, L, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, aH, eM, eN, eO, eP, eQ, eR, eS, eT, b2, eU, eV int32
	var eW, eX, eY, eZ, e0, b3, e1, e2, e3, e4, e5, b4, e6, e7, b5, e8 int32
	var e9, N, fa, aI, fb, fc, fd, fe, ff, O, fg, fh, fi, fj, aJ, n int32
	var b6, b7, fk, fl, fm, fn, fo, fp, fq, aK, fr, fs, b8, ft, o, aL int32
	var fu, b9, fv, fw, aM, fx, P, fy, aN, fz, fA, ca, fB, cb, cc, fC int32
	var fD, fE, fF, fG, fH, Q, fI, fJ, fK, cd, fL, R, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, aO, fU, fV, fW, fX, fY, fZ, f0, f1, ce, f2, f3 int32
	var f4, f5, f6, f7, f8, cf, f9, ga, gb, gc, gd, ge, gf, cg, gg, gh int32
	var S, gi, aP, gj, gk, gl, gm, gn, T, gp, gq, gr, gs, aQ, p, ch int32
	var ci, gt, gu, gv, gw, gx, gy, gz, aR, gA, gB, cj, gC, q, aS, gD int32
	var ck, gE, gF, aT, gG, U, gH, aU, gI, gJ, cl, gK, cm, cn, gL, gM int32
	var gN, gO, gP, gQ, V, gR, gS, gT, co, gU, W, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, aV, g3, g4, g5, g6, g7, g8, g9, ha, cp, hb, hc, hd int32
	var he, hf, hg, hh, cq, hi, hj, hk, hl, hm, hn, ho, cr, hp, hq, X int32
	var hr, aW, hs, ht, hu, hv, hw, Y, hx, hy, hz, hA, aX, r, cs, ct int32
	var hB, hC, hD, hE, hF, hG, hH, aY, hI, hJ, cu, hK, s, aZ, hL, cv int32
	var hM, hN, a0, hO, Z, hP, a1, hQ, hR, cw, hS, cx, cy, hT, hU, hV int32
	var hW, hX, hY, aa, hZ, h0, h1, cz, h2, ab, h3, h4, h5, h6, h7, h8 int32
	var h9, ia, a2, ib, ic, id, ie, ig, ih, ii, ij, cA, ik, il, im, in int32
	var io, ip, iq, cB, ir, is, it, iu, iv, iw, ix, cC, iy, iz, ac, iA int32
	var a3, iB, iC, iD, iE, iF, ad, iG, iH, iI, iJ, a4, t, cD, cE, iK int32
	var iL, iM, iN, iO, iP, iQ, a5, iR, iS, cF, iT, u, a6, iU, cG, iV int32
	var iW, a7, iX, ae, iY, a8, iZ, i0, cH, i1, cI, cJ, i2, i3, i4, i5 int32
	var i6, i7, af, i8, i9, ja, cK, jb, ag, jc, jd, je, jf, jg, jh, ji int32
	var jj, a9, jk, jl, jm, jn, jo, jp, jq, jr, cL, js, jt, ju, jv, jw int32
	var jx, jy, cM, jz, jA, jB, jC, jD, jE, jF, cN, jG, jH, ah, jI, ba int32
	var jJ, jK, jL, jM, jN, ai, jO, jP, jQ, jR, bb, v, cO, cP, jS, jT int32
	var jU, jV, jW, jX, jY, bc, jZ, j0, cQ, j1, w, bd, j2, cR, j3, j4 int32
	var be, j5, aj, j6, bf, j7, j8, cS, j9, cT, cU, ka, kb, kc, kd, ke int32
	var kf, ak, kg, kh, ki, cV, kj, al, kk, kl, km, kn, ko, kp, kq, kr int32
	var bg, ks, kt, ku, kv, kw, kx, ky, kz, cW, kA, kB, kC, kD, kE, kF int32
	var kG, cX, kH, kI, kJ, kK, kL, kM, kN, cY, kO, kP, am, kQ, bh, kR int32
	var kS, kT, kU, kV, an, kW, kX, kY, kZ, bi, x, cZ, c0, k0, k1, k2 int32
	var k3, k4, k5, k6, bj, k7, k8, c1, k9, y, bk, la, c2, lb, lc, bl int32
	var ld, ao, le, bm, lf, lg, c3, lh, c4, c5, li, lj, lk, ll, lm, ln int32
	var ap, lo, lp, lq, c6, lr, aq, ls, lt, lu, lv, lw, lx, ly, lz, bn int32
	var lA, lB, lC, lD, lE, lF, lG, lH, c7, lI, lJ, lK, lL, lM, lN, lO int32
	var c8, lP, lQ, lR, lS, lT, lU, lV, bo, lW, ar, lX, lY, lZ, l2, l3 int32
	var l4, l5, as, l6, l7, l8, l9, ma, mb, mc, bp, md, c9, me, mf, mg int32
	var mh, mi, bq, mj, mk, ml, z, da, db, mm, mn, mo, mp, mq, mr, ms int32
	var br, mt, mu, dc, mv, mw, A, B, mx, bs, bt, my, dd, mz, mA, bu int32
	var mB, mC, de, mD, df, mE, dg, dh, mF, mG, mH, mI, mJ, mK, bv, mL int32
	var mM, mN, di, mO, bw, mP, dj, mQ, mR, dk, dl, mS, mT, mU, mV, mW int32
	var dm, mX, mY, mZ, m0, m1, m2, m3, bx, m4, m5, C, m6, at, m7, m8 int32
	var m9, na, nb, D, nc, nd, ne, nf, ng, by, au, dn, bz, do, nh, ni int32
	var nj, nk, nl, nm, nn, bA, no, dp, bB, bC, bD, np, dq, nq, nr, i int32
	var ns, dr, nt, nu, ds, bE, nv, dt, nw, nx, du, dv, dw, ny, nz, nA int32
	var nB, nC, nD, E, nE, nF, nG, dx, nH, av, nI, dy, nJ, nK, nL, nM int32
	var nN, bF, nO, nP, nQ, bG, bH, dz, nR, nS, nT, nU, nV, nW, nX, bI int32
	var nY, nZ, F, n0, aw, ax, n1, dA, n2, n3, dB, n4, ay, n5, bJ, n6 int32
	var n7, dC, n8, dD, dE, n9, oa, ob, oc, od, oe, bK, of, og, oh, dF int32
	var oi, bL, oj, ok, ol, om, on, oo, op, oq, bM, or, os, ot, ou, ov int32
	var ow, ox, oy, dG, oz, oA, oB, oC, oD, oE, oF, dH, oG, oH, oI, oJ int32
	var oK, oL, oM, e, f, g, oN, oO, oP, oQ, oR, oS, bN, oT, oU, oV int32
	_ = mv
	az = 0
	dI = m.G1
	if dI == 2 {
		goto w
	}
	h = l0
	G = l1
	bO = az
x:
	dQ = m.G1
	if dQ == 2 {
		goto y
	}
	d = az
z:
	dX = m.G1
	if dX == 0 {
		goto A
	}
	c = G
	bS = az
	j = bO
B:
	d0 = m.G1
	if d0 == 0 {
		goto C
	}
	H = h
D:
	d2 = m.G1
	bT = 0
	if base.B2i32(d2 == bT)|base.B2i32(d == bT) != 0 {
		goto E
	}
	L = H
F:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	e7 = m.G1
	if e7 == 0 {
		goto I
	}
	b5 = L
J:
	e8 = m.G1
	if e8 == 0 {
		goto K
	}
	N = b5
L:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 2) != 0 {
		goto M
	}
	R = N
N:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
P:
	gf = m.G1
	if gf == 0 {
		goto Q
	}
	cg = R
R:
	gg = m.G1
	if gg == 0 {
		goto S
	}
	S = cg
T:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
	W = S
V:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
X:
	ho = m.G1
	if ho == 0 {
		goto Y
	}
	cr = W
Z:
	hp = m.G1
	if hp == 0 {
		goto aa
	}
	X = cr
ab:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(d == 6) != 0 {
		goto ac
	}
	ab = X
ad:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	ix = m.G1
	if ix == 0 {
		goto ag
	}
	cC = ab
ah:
	iy = m.G1
	if iy == 0 {
		goto ai
	}
	ac = cC
aj:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	ag = ac
al:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
an:
	jF = m.G1
	if jF == 0 {
		goto ao
	}
	cN = ag
ap:
	jG = m.G1
	if jG == 0 {
		goto aq
	}
	ah = cN
ar:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	al = ah
at:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 11) != 0 {
		goto au
	}
av:
	kN = m.G1
	if kN == 0 {
		goto aw
	}
	cY = al
ax:
	kO = m.G1
	if kO == 0 {
		goto ay
	}
	am = cY
az:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
	aq = am
aB:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(d == 13) != 0 {
		goto aC
	}
aD:
	lV = m.G1
	if lV == 0 {
		goto aE
	}
	bo = aq
aF:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(d == 14) != 0 {
		goto aG
	}
aH:
	m3 = m.G1
	if m3 == 0 {
		goto aI
	}
	bx = bo
aJ:
	m4 = m.G1
	if m4 == 0 {
		goto aK
	}
	C = bx
aL:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 15) != 0 {
		goto aM
	}
	av = c
aN:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(d == 16) != 0 {
		goto aO
	}
	bL = C
aP:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 17) != 0 {
		goto aQ
	}
aR:
	oM = m.G1
	if oM == 0 {
		goto aS
	}
	m.StepsLeft = b
	return
w:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aA)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	h = dN
	G = dO
	bO = dP
	goto x
a:
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = g
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 4
	oS = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = e
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = j
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 12
	m.StepsLeft = b
	return
y:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	d = dW
	goto z
A:
	dY = m.G0
	bP = dY - 16
	m.G0 = bP
	if G != 0 {
		goto aT
	}
	if uint32(h-3) < 4294967287 {
		goto aU
	}
	bQ = 2 - h
aV:
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[8])))
	bR = dZ
aW:
	c = bR
	bS = h + 6
	j = bP
	goto B
aT:
	bR = G
	goto aW
aU:
	bQ = 9
	goto aV
C:
	switch bS {
	case 0:
		cN = h
		goto ap
	case 1:
		cC = h
		goto ah
	case 2:
		cY = h
		goto ax
	case 3:
		cr = h
		goto Z
	case 4:
		cg = h
		goto R
	case 5:
		bo = h
		goto aF
	default:
		bx = h
		goto aJ
	case 7:
	case 8:
		b5 = h
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[10]))
	H = d1
	goto D
E:
	aB = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	aC = H
	k = c
	bU = aB
	bV = aB
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	aD = aB
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	l = bU
	aE = bV
a2:
	em = m.G1
	bX = 0
	if base.B2i32(em == bX)|base.B2i32(aD == bX) != 0 {
		goto a3
	}
	aF = k
a4:
	ep = m.G1
	if ep == 0 {
		goto a5
	}
	J = aF
a6:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aD == 1) != 0 {
		goto a7
	}
	bY = J
a8:
	et = m.G1
	if et == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eD = m.G1
	if eD == 1 {
		e = H
		f = c
		g = 0
		goto a
	}
	L = b1
	goto F
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = d8
	k = eb
	bU = d9
	bV = ea
	goto aY
c:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = b0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aE
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	b1 = 0
	goto b
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aD = ei
	goto a0
a1:
	ek = m.G0
	bW = ek - 16
	m.G0 = bW
	m.StepsLeft = b - 1
	el = Fn8202(m, k)
	a = m.M
	b = m.StepsLeft
	l = bW
	aE = el
	goto a2
a3:
	m.StepsLeft = b - 1
	en = Fn5897(m, k, aE)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bZ = k
		b0 = 0
		goto c
	}
	aF = en
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF
	J = l + 12
	goto a6
a7:
	aG = 1
	m.StepsLeft = b - 1
	er = Fn4440(m, aG, J, aC)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == aG {
		bZ = J
		b0 = aG
		goto c
	}
	bY = er
	goto a8
a9:
	m.G0 = l + 16
	b1 = bY
	goto b
G:
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	aH = L
bb:
	eM = m.G1
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	b2 = 0
bd:
	if base.B2i32(eM == 0)|base.B2i32(b2 == 0) != 0 {
		goto be
	}
bf:
	eV = m.G1
	if eV == 0 {
		goto bg
	}
bh:
	b4 = 1
	e6 = m.G1
	if e6 == b4 {
		e = L
		f = c
		g = b4
		goto a
	}
	goto H
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aH = eL
	goto bb
bi:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + b3
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + b3
	goto bh
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	b2 = eT
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2486(m, aH, 6, 10)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	e9 = *(*int32)(unsafe.Add(a, _consts[11]))
	N = e9
	goto L
M:
	aI = 0
	fb = m.G1
	if fb == 2 {
		goto bj
	}
	aJ = N
	n = c
	b6 = aI
	b7 = aI
bk:
	fk = m.G1
	if fk == 2 {
		goto bl
	}
	aK = aI
bm:
	fr = m.G1
	if fr == 0 {
		goto bn
	}
	o = b6
	aL = b7
bo:
	fu = m.G1
	b9 = 0
	if base.B2i32(fu == b9)|base.B2i32(aK == b9) != 0 {
		goto bp
	}
	aM = n
bq:
	fx = m.G1
	if fx == 0 {
		goto br
	}
	P = aM
bs:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aK == 1) != 0 {
		goto bt
	}
	ca = P
bu:
	fB = m.G1
	if fB == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fL = m.G1
	if fL == 1 {
		e = N
		f = c
		g = 2
		goto a
	}
	R = cd
	goto N
bj:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 16
	ff = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(O)))
	fh = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aJ = fg
	n = fj
	b6 = fh
	b7 = fi
	goto bk
e:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cc
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aL
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	cd = 0
	goto d
bl:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aK = fq
	goto bm
bn:
	fs = m.G0
	b8 = fs - 16
	m.G0 = b8
	m.StepsLeft = b - 1
	ft = Fn8202(m, n)
	a = m.M
	b = m.StepsLeft
	o = b8
	aL = ft
	goto bo
bp:
	m.StepsLeft = b - 1
	fv = Fn5897(m, n, aL)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		cb = n
		cc = 0
		goto e
	}
	aM = fv
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aM
	P = o + 12
	goto bs
bt:
	aN = 1
	m.StepsLeft = b - 1
	fz = Fn4440(m, aN, P, aJ)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == aN {
		cb = P
		cc = aN
		goto e
	}
	ca = fz
	goto bu
bv:
	m.G0 = o + 16
	cd = ca
	goto d
O:
	fN = m.G1
	if fN == 2 {
		goto bw
	}
	aO = R
bx:
	fU = m.G1
	fV = m.G1
	if fV == 2 {
		goto by
	}
	ce = 0
bz:
	if base.B2i32(fU == 0)|base.B2i32(ce == 0) != 0 {
		goto bA
	}
bB:
	f3 = m.G1
	if f3 == 0 {
		goto bC
	}
bD:
	ge = m.G1
	if ge == 1 {
		e = R
		f = c
		g = 3
		goto a
	}
	goto P
bw:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	aO = fT
	goto bx
bE:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + cf
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aO
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cf
	goto bD
by:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ce = f1
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2486(m, aO, 6, 10)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bE
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gh = *(*int32)(unsafe.Add(a, _consts[12]))
	S = gh
	goto T
U:
	aP = 0
	gj = m.G1
	if gj == 2 {
		goto bF
	}
	aQ = S
	p = c
	ch = aP
	ci = aP
bG:
	gt = m.G1
	if gt == 2 {
		goto bH
	}
	aR = aP
bI:
	gA = m.G1
	if gA == 0 {
		goto bJ
	}
	q = ch
	aS = ci
bK:
	gD = m.G1
	ck = 0
	if base.B2i32(gD == ck)|base.B2i32(aR == ck) != 0 {
		goto bL
	}
	aT = p
bM:
	gG = m.G1
	if gG == 0 {
		goto bN
	}
	U = aT
bO:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aR == 1) != 0 {
		goto bP
	}
	cl = U
bQ:
	gK = m.G1
	if gK == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gU = m.G1
	if gU == 1 {
		e = S
		f = c
		g = 4
		goto a
	}
	W = co
	goto V
bF:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(T)))
	gq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aQ = gp
	p = gs
	ch = gq
	ci = gr
	goto bG
g:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = cn
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 16
	co = 0
	goto f
bH:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	aR = gz
	goto bI
bJ:
	gB = m.G0
	cj = gB - 16
	m.G0 = cj
	m.StepsLeft = b - 1
	gC = Fn8202(m, p)
	a = m.M
	b = m.StepsLeft
	q = cj
	aS = gC
	goto bK
bL:
	m.StepsLeft = b - 1
	gE = Fn5897(m, p, aS)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cm = p
		cn = 0
		goto g
	}
	aT = gE
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aT
	U = q + 12
	goto bO
bP:
	aU = 1
	m.StepsLeft = b - 1
	gI = Fn4440(m, aU, U, aQ)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == aU {
		cm = U
		cn = aU
		goto g
	}
	cl = gI
	goto bQ
bR:
	m.G0 = q + 16
	co = cl
	goto f
W:
	gW = m.G1
	if gW == 2 {
		goto bS
	}
	aV = W
bT:
	g3 = m.G1
	g4 = m.G1
	if g4 == 2 {
		goto bU
	}
	cp = 0
bV:
	if base.B2i32(g3 == 0)|base.B2i32(cp == 0) != 0 {
		goto bW
	}
bX:
	hc = m.G1
	if hc == 0 {
		goto bY
	}
bZ:
	hn = m.G1
	if hn == 1 {
		e = W
		f = c
		g = 5
		goto a
	}
	goto X
bS:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	aV = g2
	goto bT
b0:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	cq = 4
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + cq
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = aV
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + cq
	goto bZ
bU:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cp = ha
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2486(m, aV, 6, 10)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto b0
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hq = *(*int32)(unsafe.Add(a, _consts[13]))
	X = hq
	goto ab
ac:
	aW = 0
	hs = m.G1
	if hs == 2 {
		goto b1
	}
	aX = X
	r = c
	cs = aW
	ct = aW
b2:
	hB = m.G1
	if hB == 2 {
		goto b3
	}
	aY = aW
b4:
	hI = m.G1
	if hI == 0 {
		goto b5
	}
	s = cs
	aZ = ct
b6:
	hL = m.G1
	cv = 0
	if base.B2i32(hL == cv)|base.B2i32(aY == cv) != 0 {
		goto b7
	}
	a0 = r
b8:
	hO = m.G1
	if hO == 0 {
		goto b9
	}
	Z = a0
ca:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(aY == 1) != 0 {
		goto cb
	}
	cw = Z
cc:
	hS = m.G1
	if hS == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h2 = m.G1
	if h2 == 1 {
		e = X
		f = c
		g = 6
		goto a
	}
	ab = cz
	goto ad
b1:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 16
	hw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(Y)))
	hy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aX = hx
	r = hA
	cs = hy
	ct = hz
	goto b2
i:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cy
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aZ
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	cz = 0
	goto h
b3:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	aY = hH
	goto b4
b5:
	hJ = m.G0
	cu = hJ - 16
	m.G0 = cu
	m.StepsLeft = b - 1
	hK = Fn8202(m, r)
	a = m.M
	b = m.StepsLeft
	s = cu
	aZ = hK
	goto b6
b7:
	m.StepsLeft = b - 1
	hM = Fn5897(m, r, aZ)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		cx = r
		cy = 0
		goto i
	}
	a0 = hM
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a0
	Z = s + 12
	goto ca
cb:
	a1 = 1
	m.StepsLeft = b - 1
	hQ = Fn4440(m, a1, Z, aX)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == a1 {
		cx = Z
		cy = a1
		goto i
	}
	cw = hQ
	goto cc
cd:
	m.G0 = s + 16
	cz = cw
	goto h
ae:
	h4 = m.G1
	if h4 == 2 {
		goto ce
	}
	a2 = ab
cf:
	ib = m.G1
	ic = m.G1
	if ic == 2 {
		goto cg
	}
	cA = 0
ch:
	if base.B2i32(ib == 0)|base.B2i32(cA == 0) != 0 {
		goto ci
	}
cj:
	il = m.G1
	if il == 0 {
		goto ck
	}
cl:
	iw = m.G1
	if iw == 1 {
		e = ab
		f = c
		g = 7
		goto a
	}
	goto af
ce:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	a2 = ia
	goto cf
cm:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cB = 4
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + cB
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = a2
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + cB
	goto cl
cg:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cA = ij
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn2486(m, a2, 6, 10)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cm
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	iz = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = iz
	goto aj
ak:
	a3 = 0
	iB = m.G1
	if iB == 2 {
		goto cn
	}
	a4 = ac
	t = c
	cD = a3
	cE = a3
co:
	iK = m.G1
	if iK == 2 {
		goto cp
	}
	a5 = a3
cq:
	iR = m.G1
	if iR == 0 {
		goto cr
	}
	u = cD
	a6 = cE
cs:
	iU = m.G1
	cG = 0
	if base.B2i32(iU == cG)|base.B2i32(a5 == cG) != 0 {
		goto ct
	}
	a7 = t
cu:
	iX = m.G1
	if iX == 0 {
		goto cv
	}
	ae = a7
cw:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(a5 == 1) != 0 {
		goto cx
	}
	cH = ae
cy:
	i1 = m.G1
	if i1 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jb = m.G1
	if jb == 1 {
		e = ac
		f = c
		g = 8
		goto a
	}
	ag = cK
	goto al
cn:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 16
	iF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	iH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a4 = iG
	t = iJ
	cD = iH
	cE = iI
	goto co
k:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = cJ
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a4
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a6
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 16
	cK = 0
	goto j
cp:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	a5 = iQ
	goto cq
cr:
	iS = m.G0
	cF = iS - 16
	m.G0 = cF
	m.StepsLeft = b - 1
	iT = Fn8202(m, t)
	a = m.M
	b = m.StepsLeft
	u = cF
	a6 = iT
	goto cs
ct:
	m.StepsLeft = b - 1
	iV = Fn5897(m, t, a6)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		cI = t
		cJ = 0
		goto k
	}
	a7 = iV
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a7
	ae = u + 12
	goto cw
cx:
	a8 = 1
	m.StepsLeft = b - 1
	iZ = Fn4440(m, a8, ae, a4)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == a8 {
		cI = ae
		cJ = a8
		goto k
	}
	cH = iZ
	goto cy
cz:
	m.G0 = u + 16
	cK = cH
	goto j
am:
	jd = m.G1
	if jd == 2 {
		goto cA
	}
	a9 = ag
cB:
	jk = m.G1
	jl = m.G1
	if jl == 2 {
		goto cC
	}
	cL = 0
cD:
	if base.B2i32(jk == 0)|base.B2i32(cL == 0) != 0 {
		goto cE
	}
cF:
	jt = m.G1
	if jt == 0 {
		goto cG
	}
cH:
	jE = m.G1
	if jE == 1 {
		e = ag
		f = c
		g = 9
		goto a
	}
	goto an
cA:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	a9 = jj
	goto cB
cI:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + cM
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = a9
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + cM
	goto cH
cC:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	cL = jr
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn2486(m, a9, 6, 10)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		goto cI
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	jH = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = jH
	goto ar
as:
	ba = 0
	jJ = m.G1
	if jJ == 2 {
		goto cJ
	}
	bb = ah
	v = c
	cO = ba
	cP = ba
cK:
	jS = m.G1
	if jS == 2 {
		goto cL
	}
	bc = ba
cM:
	jZ = m.G1
	if jZ == 0 {
		goto cN
	}
	w = cO
	bd = cP
cO:
	j2 = m.G1
	cR = 0
	if base.B2i32(j2 == cR)|base.B2i32(bc == cR) != 0 {
		goto cP
	}
	be = v
cQ:
	j5 = m.G1
	if j5 == 0 {
		goto cR
	}
	aj = be
cS:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bc == 1) != 0 {
		goto cT
	}
	cS = aj
cU:
	j9 = m.G1
	if j9 == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kj = m.G1
	if kj == 1 {
		e = ah
		f = c
		g = 10
		goto a
	}
	al = cV
	goto at
cJ:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 16
	jN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(ai)))
	jP = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bb = jO
	v = jR
	cO = jP
	cP = jQ
	goto cK
m:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = cU
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bd
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	cV = 0
	goto l
cL:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	bc = jY
	goto cM
cN:
	j0 = m.G0
	cQ = j0 - 16
	m.G0 = cQ
	m.StepsLeft = b - 1
	j1 = Fn8202(m, v)
	a = m.M
	b = m.StepsLeft
	w = cQ
	bd = j1
	goto cO
cP:
	m.StepsLeft = b - 1
	j3 = Fn5897(m, v, bd)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		cT = v
		cU = 0
		goto m
	}
	be = j3
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = be
	aj = w + 12
	goto cS
cT:
	bf = 1
	m.StepsLeft = b - 1
	j7 = Fn4440(m, bf, aj, bb)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == bf {
		cT = aj
		cU = bf
		goto m
	}
	cS = j7
	goto cU
cV:
	m.G0 = w + 16
	cV = cS
	goto l
au:
	kl = m.G1
	if kl == 2 {
		goto cW
	}
	bg = al
cX:
	ks = m.G1
	kt = m.G1
	if kt == 2 {
		goto cY
	}
	cW = 0
cZ:
	if base.B2i32(ks == 0)|base.B2i32(cW == 0) != 0 {
		goto c0
	}
c1:
	kB = m.G1
	if kB == 0 {
		goto c2
	}
c3:
	kM = m.G1
	if kM == 1 {
		e = al
		f = c
		g = 11
		goto a
	}
	goto av
cW:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bg = kr
	goto cX
c4:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + cX
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = bg
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + cX
	goto c3
cY:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	cW = kz
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn2486(m, bg, 6, 10)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	kP = *(*int32)(unsafe.Add(a, _consts[15]))
	am = kP
	goto az
aA:
	bh = 0
	kR = m.G1
	if kR == 2 {
		goto c5
	}
	bi = am
	x = c
	cZ = bh
	c0 = bh
c6:
	k0 = m.G1
	if k0 == 2 {
		goto c7
	}
	bj = bh
c8:
	k7 = m.G1
	if k7 == 0 {
		goto c9
	}
	y = cZ
	bk = c0
da:
	la = m.G1
	c2 = 0
	if base.B2i32(la == c2)|base.B2i32(bj == c2) != 0 {
		goto db
	}
	bl = x
dc:
	ld = m.G1
	if ld == 0 {
		goto dd
	}
	ao = bl
de:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(bj == 1) != 0 {
		goto df
	}
	c3 = ao
dg:
	lh = m.G1
	if lh == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	lr = m.G1
	if lr == 1 {
		e = am
		f = c
		g = 12
		goto a
	}
	aq = c6
	goto aB
c5:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 16
	kV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(an)))
	kX = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bi = kW
	x = kZ
	cZ = kX
	c0 = kY
	goto c6
o:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = c5
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bk
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 16
	c6 = 0
	goto n
c7:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	bj = k6
	goto c8
c9:
	k8 = m.G0
	c1 = k8 - 16
	m.G0 = c1
	m.StepsLeft = b - 1
	k9 = Fn8202(m, x)
	a = m.M
	b = m.StepsLeft
	y = c1
	bk = k9
	goto da
db:
	m.StepsLeft = b - 1
	lb = Fn5897(m, x, bk)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		c4 = x
		c5 = 0
		goto o
	}
	bl = lb
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bl
	ao = y + 12
	goto de
df:
	bm = 1
	m.StepsLeft = b - 1
	lf = Fn4440(m, bm, ao, bi)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == bm {
		c4 = ao
		c5 = bm
		goto o
	}
	c3 = lf
	goto dg
dh:
	m.G0 = y + 16
	c6 = c3
	goto n
aC:
	lt = m.G1
	if lt == 2 {
		goto di
	}
	bn = aq
dj:
	lA = m.G1
	lB = m.G1
	if lB == 2 {
		goto dk
	}
	c7 = 0
dl:
	if base.B2i32(lA == 0)|base.B2i32(c7 == 0) != 0 {
		goto dm
	}
dn:
	lJ = m.G1
	if lJ == 0 {
		goto do
	}
dp:
	lU = m.G1
	if lU == 1 {
		e = aq
		f = c
		g = 13
		goto a
	}
	goto aD
di:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	bn = lz
	goto dj
dq:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + c8
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = bn
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + c8
	goto dp
dk:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	c7 = lH
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn2486(m, bn, 6, 10)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto dq
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ar = 0
	lX = m.G1
	if lX == 2 {
		goto dr
	}
	as = c
ds:
	l6 = m.G1
	if l6 == 2 {
		goto dt
	}
	bp = ar
du:
	md = m.G1
	c9 = 0
	if base.B2i32(md == c9)|base.B2i32(bp == c9) != 0 {
		goto dv
	}
	bw = as
dw:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(bp == 1) != 0 {
		goto dx
	}
dy:
	mR = m.G1
	if mR == 0 {
		goto dz
	}
dA:
	m2 = m.G1
	if m2 == 1 {
		e = bo
		f = c
		g = 14
		goto a
	}
	goto aH
dr:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	as = l5
	goto ds
p:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = dl
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + dm
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = dk
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + dm
	goto dA
dt:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	bp = mc
	goto du
dv:
	me = m.G1
	if me == 2 {
		goto dB
	}
	z = as
	da = ar
	db = ar
dC:
	mm = m.G1
	if mm == 2 {
		goto dD
	}
	br = ar
dE:
	mt = m.G1
	if mt == 0 {
		goto dF
	}
	A = da
	B = db
dG:
	mx = m.G1
	if mx == 0 {
		goto dH
	}
	bt = z
dI:
	my = m.G1
	dd = 0
	if base.B2i32(my == dd)|base.B2i32(br == dd) != 0 {
		goto dJ
	}
dK:
	mA = m.G1
	if mA == 0 {
		goto dL
	}
	bu = bt
dM:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(br == 1) != 0 {
		goto dN
	}
	df = B
dO:
	mE = m.G1
	if mE == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mO = m.G1
	if mO == 1 {
		dk = as
		dl = 0
		goto p
	}
	bw = di
	goto dw
dB:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 12
	mi = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(bq)))
	mk = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	z = mj
	da = ml
	db = mk
	goto dC
r:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = dh
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = dg
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = A
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 12
	di = 0
	goto q
dD:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	br = ms
	goto dE
dF:
	mu = m.G0
	dc = mu - 16
	m.G0 = dc
	mv = 18818292
	mw = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	A = dc
	B = mw
	goto dG
dH:
	if B != 0 {
		bu = z
		goto dM
	}
	if z != 0 {
		goto dQ
	}
	bs = 16976656
dR:
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	bt = bs
	goto dI
dQ:
	bs = z
	goto dR
dJ:
	m.StepsLeft = b - 1
	Fn2365(m, 16922360, A)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		dg = bt
		dh = 0
		goto r
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	m.StepsLeft = b - 1
	mC = Fn2444(m, B, bu)
	a = m.M
	b = m.StepsLeft
	de = 1
	mD = m.G1
	if mD == de {
		dg = bu
		dh = de
		goto r
	}
	df = mC
	goto dO
dP:
	m.G0 = A + 16
	di = df
	goto q
dx:
	m.StepsLeft = b - 1
	Fn2474(m, bw)
	a = m.M
	b = m.StepsLeft
	dj = 1
	mQ = m.G1
	if mQ == dj {
		dk = bw
		dl = dj
		goto p
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	m5 = *(*int32)(unsafe.Add(a, _consts[17]))
	C = m5
	goto aL
aM:
	at = 0
	m7 = m.G1
	if m7 == 2 {
		goto dS
	}
	by = 16809493
	au = j
	dn = at
	bz = at
	do = at
dT:
	nh = m.G1
	if nh == 2 {
		goto dU
	}
	bA = at
dV:
	no = m.G1
	if no == 0 {
		goto dW
	}
	bC = dn
	bD = do
dX:
	np = m.G1
	dq = 0
	if base.B2i32(np == dq)|base.B2i32(bA == dq) != 0 {
		goto dY
	}
	i = bC
dZ:
	ns = m.G1
	if ns == 0 {
		goto d0
	}
	bE = bz
d1:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(bA == 1) != 0 {
		goto d2
	}
d3:
	nx = m.G1
	if nx == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nH = m.G1
	if nH == 1 {
		e = C
		f = c
		g = 15
		goto a
	}
	av = dx
	goto aN
dS:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 20
	nb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(D)))
	nd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(D)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(D)+4))
	by = nc
	au = ng
	dn = nd
	bz = ne
	do = nf
	goto dT
t:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = dw
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bD
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 20
	dx = 0
	goto s
dU:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	bA = nn
	goto dV
dW:
	dp = m.G0
	bB = dp - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = au
	bC = dp
	bD = bB
	goto dX
dY:
	m.StepsLeft = b - 1
	nq = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		du = bC
		dv = bz
		dw = 0
		goto t
	}
	i = nq
	goto dZ
d0:
	dr = i + 16
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nt&32 != 0 {
		goto d5
	}
	ds = dr
d6:
	bE = ds
	goto d1
d5:
	nu = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = nu
	goto d6
d2:
	m.StepsLeft = b - 1
	Fn5799(m, i, bE, by, au)
	a = m.M
	b = m.StepsLeft
	dt = 1
	nw = m.G1
	if nw == dt {
		du = i
		dv = bE
		dw = dt
		goto t
	}
	goto d3
d4:
	m.G0 = bD + 16
	dx = i
	goto s
aO:
	dy = 0
	nJ = m.G1
	if nJ == 2 {
		goto d7
	}
	bG = C
	bH = av
	dz = dy
d8:
	nR = m.G1
	if nR == 2 {
		goto d9
	}
	bI = dy
ea:
	nY = m.G1
	if nY == 0 {
		goto eb
	}
	aw = bH
	ax = dz
ec:
	n1 = m.G1
	dA = 0
	if base.B2i32(n1 == dA)|base.B2i32(bI == dA) != 0 {
		goto ed
	}
	dB = aw
ee:
	n4 = m.G1
	if n4 != 0 {
		goto ef
	}
	ay = ax + 8
eg:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(bI == 1) != 0 {
		goto eh
	}
	dC = ay
ei:
	n8 = m.G1
	if n8 == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oi = m.G1
	if oi == 1 {
		e = C
		f = av
		g = 16
		goto a
	}
	bL = dF
	goto aP
d7:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 12
	nN = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(bF)))
	nP = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = nO
	bH = nQ
	dz = nP
	goto d8
v:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = dE
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = ax
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 12
	dF = 0
	goto u
d9:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	bI = nX
	goto ea
eb:
	nZ = m.G0
	F = nZ - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bH
	n0 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n0
	aw = F + 8
	ax = F
	goto ec
ed:
	m.StepsLeft = b - 1
	n2 = Fn5960(m, aw)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		dD = aw
		dE = 0
		goto v
	}
	dB = n2
	goto ee
ef:
	ay = dB
	goto eg
eh:
	bJ = 1
	m.StepsLeft = b - 1
	n6 = Fn4440(m, bJ, ay, bG)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == bJ {
		dD = ay
		dE = bJ
		goto v
	}
	dC = n6
	goto ei
ej:
	m.G0 = ax + 16
	dF = dC
	goto u
aQ:
	ok = m.G1
	if ok == 2 {
		goto ek
	}
	bM = bL
el:
	or = m.G1
	os = m.G1
	if os == 2 {
		goto em
	}
	dG = 0
en:
	if base.B2i32(or == 0)|base.B2i32(dG == 0) != 0 {
		goto eo
	}
ep:
	oA = m.G1
	if oA == 0 {
		goto eq
	}
er:
	oL = m.G1
	if oL == 1 {
		e = bL
		f = av
		g = 17
		goto a
	}
	goto aR
ek:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	bM = oq
	goto el
es:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = 0
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + dH
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = bM
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + dH
	goto er
em:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	dG = oy
	goto en
eo:
	m.StepsLeft = b - 1
	Fn2486(m, bM, 6, 10)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		goto es
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, k, l, c, aR, aS, aT, r, s, aU, t, bM, bN, bO, bP, bQ int32
	var bR, bS, u, bT, bU, aV, aa, bV, aW, D, ab, n, v, bW, E, bX int32
	var aX, ac, aY, bY, bZ, ad, b0, F, ae, af, b1, aZ, ag, b2, a0, w int32
	var b3, b4, b5, b6, b7, x, b8, b9, ca, cb, cc, y, o, a1, a2, ah int32
	var cd, ce, cf, cg, ch, ci, cj, G, ck, cl, a3, cm, cn, ai, g, co int32
	var H, cp, a4, cq, cr, I, cs, ct, J, cu, cv, a5, cw, aj, cx, cy int32
	var cz, ak, al, am, cA, a6, cB, cC, cD, an, ao, ap, aq, ar, cE, cF int32
	var cG, cH, cI, cJ, z, cK, cL, cM, cN, cO, as, a7, a8, a9, A, K int32
	var B, ba, h, p, bb, cP, bc, cQ, cR, bd, cS, be, at, C, cT, au int32
	var cU, cV, av, cW, aw, L, ax, ay, az, aA, aB, aC, cX, bf, cY, cZ int32
	var bg, aD, aE, aF, bh, bi, bj, c0, aG, c1, aH, bk, N, bl, bm, aI int32
	var O, bn, i, q, bo, c2, aJ, c3, c4, bp, c5, P, aK, c6, c7, c8 int32
	var bq, c9, aL, aM, aN, da, db, br, aO, aP, bs, dc, bt, dd, bu, aQ int32
	var bv, Q, de, bw, j, df, R, S, T, U, V, W, X, Y, Z, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	_ = cB
	f = 0
	bx = m.G1
	if bx == 2 {
		goto g
	}
	k = l0
	l = l1
	c = l2
	aR = f
	aS = f
	aT = f
	r = f
	s = f
	aU = f
	t = f
h:
	bM = m.G1
	if bM == 2 {
		goto i
	}
	u = f
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	D = aR
	ab = aS
	n = aT
	v = aU
l:
	bW = m.G1
	if bW == 0 {
		goto m
	}
	F = k
	ae = D
	af = ab
n:
	b1 = m.G1
	if F != 0 {
		goto o
	}
	aZ = 1
p:
	ag = 0
	b2 = m.G1
	if base.B2i32(b2 == ag)|base.B2i32(u == ag) != 0 {
		goto q
	}
	a0 = ag
r:
	if a0 != 0 {
		goto s
	}
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	a7 = F
	a8 = af
	a9 = n
	A = s
	K = t
v:
	B = a7
	ba = ae
	h = a8
	p = a9
	bb = r
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto x
	}
	at = ba
	C = bb
y:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	av = at
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	L = B
	ax = av
	ay = h
	az = p
	aA = C
	aB = A
	aC = K
C:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	bg = L
	aD = ax
	aE = ay
	aF = az
	bh = aA
	bi = aB
	bj = aC
G:
	c0 = m.G1
	if c0 != 0 {
		goto H
	}
	aG = base.B2i32(aD == 0)
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	bk = aG
	N = l
	bl = aE
	bm = aF
	aI = bi
K:
	O = bk
	bn = aD
	i = bl
	q = bm
	bo = bh
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	P = bn
	aK = bo
N:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
	bq = P
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	aM = i
	aN = q
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	Q = aM
c:
	de = m.G1
	if de != 0 {
		goto T
	}
	bw = 0
U:
	j = bw
a:
	df = m.G1
	if df == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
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
	bK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bC
	l = bL
	c = bD
	aR = bE
	aS = bF
	aT = bG
	r = bH
	s = bI
	aU = bJ
	t = bK
	goto h
b:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = Z
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 40
	m.StepsLeft = b
	return 0
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	u = bS
	goto j
k:
	bU = m.G0
	aV = bU - 16
	m.G0 = aV
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&8192 != 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aW = bV
X:
	D = base.B2i32(2 <= uint32(k))
	ab = aa
	n = aW
	v = aV
	goto l
W:
	aW = int32(uint32(aa)>>15) & 127
	goto X
m:
	if D != 0 {
		L = k
		ax = D
		ay = ab
		az = n
		aA = r
		aB = s
		aC = t
		goto C
	}
	E = 0
	if n == E {
		j = E
		goto a
	}
	bX = m.G0
	aX = 16
	ac = bX - aX
	m.G0 = ac
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aY
	bY = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	bZ = Fn6941(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aX
	ad = base.B2i32(bZ != 0)
	b0 = base.B2i32(k == 0)
	if k == 0 {
		bg = b0
		aD = ad
		aE = E
		aF = n
		bh = r
		bi = s
		bj = t
		goto G
	}
	F = base.B2i32(ad == 0)
	ae = ad
	af = E
	goto n
o:
	aZ = b1
	goto p
q:
	a0 = aZ
	goto r
s:
	w = 0
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	y = 16878565
	o = w
	a1 = w
	a2 = w
	ah = w
Z:
	cd = m.G1
	if cd == 2 {
		goto aa
	}
	G = w
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	ai = a1
	g = a2
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	H = ai
af:
	cp = m.G1
	a4 = 0
	if base.B2i32(cp == a4)|base.B2i32(G == a4) != 0 {
		goto ag
	}
	I = H
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	J = ah
aj:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(G == 1) != 0 {
		goto ak
	}
	aj = o
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	ak = y
	al = aj
	am = I
an:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(G == 2) != 0 {
		goto ao
	}
e:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
f:
	cN = m.G1
	if cN == 1 {
		R = F
		S = l
		T = ae
		U = af
		V = n
		W = r
		X = s
		Y = t
		Z = 0
		goto b
	}
	goto t
Y:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = b8
	o = cc
	a1 = b9
	a2 = ca
	ah = cb
	goto Z
d:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ar
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aq
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	goto f
aa:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	G = cj
	goto ab
ac:
	cl = m.G0
	a3 = cl - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	cm = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ai = base.B2i32(cn == 2)
	g = a3
	goto ad
ae:
	if ai != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	H = g + 8
	goto af
ag:
	m.StepsLeft = b - 1
	cq = Fn7181(m, H)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		an = y
		ao = o
		ap = H
		aq = ah
		ar = 0
		goto d
	}
	I = cq
	goto ah
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = ct
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn2352(m, 0, I, J, y, o)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cw = m.G1
	if cw == a5 {
		an = y
		ao = o
		ap = I
		aq = J
		ar = a5
		goto d
	}
	aj = cv
	goto al
am:
	cy = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	cz = *(*int32)(unsafe.Add(a, _consts[20]))
	ak = cy
	al = cz
	am = g + 12
	goto an
ao:
	a6 = 1
	m.StepsLeft = b - 1
	cB = Fn7065(m, ak, al, a6, am)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == a6 {
		an = ak
		ao = al
		ap = am
		aq = J
		ar = 2
		goto d
	}
	goto e
ap:
	m.G0 = g + 16
	goto f
u:
	as = 0
	a7 = as
	a8 = as
	a9 = as
	A = c + 12
	K = c + 20
	goto v
x:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&8192 == 0 {
		goto aq
	}
	if uint32(int32(uint32(bc)>>15)&127) <= uint32(p) {
		j = h
		goto a
	}
	bd = A
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(B+bd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	at = be
	C = cS
	goto y
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if cQ <= p {
		j = h
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	bd = cR
	goto ar
z:
	au = 1
	m.StepsLeft = b - 1
	cU = Fn6978(m, C, 141, au, v)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == au {
		R = B
		S = l
		T = at
		U = h
		V = p
		W = C
		X = A
		Y = K
		Z = au
		goto b
	}
	av = cU
	goto A
B:
	if av&-3 == 0 {
		goto as
	}
	if h != 0 {
		Q = h
		goto c
	}
	aw = 6
at:
	B = B + 4
	ba = aw
	h = aw
	p = p + 1
	bb = C
	goto w
as:
	aw = h
	goto at
D:
	bf = 1
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, bf)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bf {
		R = L
		S = l
		T = ax
		U = ay
		V = az
		W = aA
		X = aB
		Y = aC
		Z = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aG = bg
	goto I
J:
	if aG != 0 {
		aM = aE
		aN = aF
		goto R
	}
	aH = 0
	bk = aH
	N = c + 12
	bl = aH
	bm = aH
	aI = c + 20
	goto K
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&8192 == 0 {
		goto au
	}
	if uint32(int32(uint32(aJ)>>15)&127) <= uint32(q) {
		j = i
		goto a
	}
	bp = N
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(O+bp)))
	P = c5
	aK = aJ
	goto N
au:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if c3 <= q {
		j = i
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	bp = c4
	goto av
O:
	m.StepsLeft = b - 1
	c7 = Fn7129(m, P)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		R = O
		S = N
		T = P
		U = i
		V = q
		W = aK
		X = aI
		Y = bj
		Z = 3
		goto b
	}
	bq = c7
	goto P
Q:
	if bq&-3 == 0 {
		goto aw
	}
	if i != 0 {
		Q = i
		goto c
	}
	aL = 6
ax:
	O = O + 4
	bn = aL
	i = aL
	q = q + 1
	bo = aK
	goto L
aw:
	aL = i
	goto ax
S:
	if aN <= 0 {
		j = aM
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	br = 0
	aO = br
	aP = br
	bs = aN
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db&8192 != 0 {
		goto az
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bt = dc
aA:
	dd = *(*int32)(unsafe.Add(a, uint32(bt+aO)))
	if dd&-3 == 0 {
		goto aB
	}
	bu = 6
	if aP != 0 {
		Q = bu
		goto c
	}
	aQ = bu
aC:
	bv = bs - 1
	if bv != 0 {
		aO = aO + 4
		aP = aQ
		bs = bv
		goto ay
	}
	j = aQ
	goto a
az:
	bt = c + 12
	goto aA
aB:
	aQ = aP
	goto aC
T:
	bw = Q
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = b
	return j
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bg, bh, bi, bj, bk, d, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, t, h, R, aC, af, aD, i, ag, ah, j, k, bw, bx, by int32
	var bz, bA, bB, bC, q, bD, bE, aE, S, l, bF, aF, aG, aH, aI, bG int32
	var E, F, e, n, bH, aJ, bI, bJ, T, bK, aK, aL, bL, bM, r, bN int32
	var aM, bO, aN, aO, U, aP, bP, G, H, bQ, bR, aQ, bS, V, bT, bU int32
	var bV, o, bW, ai, aR, bX, bY, aS, aj, I, W, X, Y, Z, bZ, s int32
	var ak, b0, b1, J, aT, al, am, aa, b2, b3, an, ao, ap, b4, aU, aV int32
	var aW, aq, K, c, L, N, O, b5, P, ab, ar, as, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, aX, ce, cf, u, aY, cg, Q, aZ, ac, a0, a1, a2 int32
	var ch, ci, p, ad, cj, ck, a3, cl, at, au, cm, av, a4, cn, a5, a6 int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, a7, aw, ae, ax, ay, az, aA int32
	var cx, cy, aB, a8, a9, ba, bb, bc, bd, be, cz, cA, cB, cC, v, w int32
	var x, y, z, A, B, C, D, cD, cE, cF, cG, cH, cI, f, cJ, cK int32
	var cL int32
	var bf int64
	g = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	t = l0
	h = l1
	R = l2
	aC = g
	af = g
	aD = g
	i = g
	ag = g
	ah = g
	j = g
	k = g
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	q = g
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	S = aC
	l = aD
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	E = S
	F = af
	e = ag
	n = ah
p:
	bH = m.G1
	if E != 0 {
		goto q
	}
	aJ = 1
r:
	if aJ == 0 {
		aw = t
		ae = E
		ax = F
		ay = i
		az = j
		aA = k
		goto c
	}
	bI = m.G1
	if bI == 0 {
		goto s
	}
	T = t
t:
	bK = m.G1
	aK = 0
	if base.B2i32(bK == aK)|base.B2i32(q == aK) != 0 {
		goto u
	}
	r = F
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	U = T
	aP = r
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	G = E
	H = aP
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	V = U
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	o = H
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	I = V
	W = G
	X = i
	Y = j
	Z = k
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
	al = I
	am = W
	aa = X
H:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
J:
	an = al
	ao = am
	ap = aa
d:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
	aV = an
	aW = ao
L:
	aq = aV
	K = aW
	c = o
	L = ap
	N = Y
	O = Z
e:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	ar = aq
	as = K
N:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(q == 4) != 0 {
		goto O
	}
P:
	cw = m.G1
	if cw != 0 {
		goto Q
	}
	a7 = c
R:
	aw = ar
	ae = a7
	ax = c
	ay = L
	az = N
	aA = O
c:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	aB = aw
	a8 = ae
	a9 = ax
	ba = ay
	bb = e
	bc = n
	bd = az
	be = aA
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
V:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(q == 5) != 0 {
		goto W
	}
X:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 44
	bk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = bl
	h = bv
	R = bm
	aC = bn
	af = bo
	aD = bp
	i = bq
	ag = br
	ah = bs
	j = bt
	k = bu
	goto j
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = D
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = C
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 44
	m.StepsLeft = b
	return 0
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	q = bC
	goto l
m:
	bE = m.G0
	aE = bE - 16
	m.G0 = aE
	S = base.B2i32(33 <= h)
	l = aE
	goto n
o:
	if S != 0 {
		aB = t
		a8 = S
		a9 = af
		ba = i
		bb = ag
		bc = ah
		bd = j
		be = k
		goto T
	}
	aF = 2
	aG = h << (uint(aF) % 32)
	aH = t - aF
	aI = aG + aH*132
	bG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[21])))
	E = bG
	F = aG
	e = aH
	n = aI + 18627808
	goto p
q:
	aJ = bH
	goto r
s:
	if h != 0 {
		U = t
		aP = F
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	T = bJ
	goto t
u:
	aL = 1
	m.StepsLeft = b - 1
	bL = Fn1604(m, T, 2, aL)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aL {
		v = T
		w = E
		x = F
		y = i
		z = e
		A = n
		B = j
		C = k
		D = 0
		goto a
	}
	r = bL
	goto v
w:
	aM = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[23])))
	bf = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[24])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bO&64 == 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(r+16)))
		*(*int64)(unsafe.Add(a, uint32(aO))) = bf
		aq = aO
		K = aM
		c = r
		L = i
		N = j
		O = k
		goto e
	}
	aN = r + 12
	*(*int64)(unsafe.Add(a, uint32(aN))) = bf
	aq = aN
	K = aM
	c = r
	L = i
	N = j
	O = k
	goto e
y:
	G = h - 1
	H = l + 12
	goto z
A:
	m.StepsLeft = b - 1
	bR = Fn1636(m, U, G, H)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bS = m.G1
	if bS == aQ {
		v = U
		w = G
		x = H
		y = i
		z = e
		A = n
		B = j
		C = k
		D = aQ
		goto a
	}
	V = bR
	goto B
C:
	m.StepsLeft = b - 1
	bU = Fn1667(m, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		v = V
		w = G
		x = H
		y = i
		z = e
		A = n
		B = j
		C = k
		D = 2
		goto a
	}
	o = bU
	goto D
E:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = ai & 16384
	if aR != 0 {
		goto Z
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aS = bX
	aj = bY
aa:
	I = aj
	W = aS
	X = base.B2i32(aj == 0)
	Y = ai
	Z = aR
	goto F
Z:
	aS = o + 12
	aj = int32(uint32(ai)>>15) & 511
	goto aa
G:
	if X != 0 {
		an = I
		ao = W
		ap = X
		goto d
	}
	s = I
	ak = I<<2 + W - 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 1 {
		goto ac
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b0 == 0 {
		s = s - 1
		ak = ak - 4
		goto ab
	}
ac:
	if Z == 0 {
		goto ad
	}
	J = int32(uint32(Y)>>15) & 511
ae:
	aT = base.B2i32(uint32(J) <= uint32(s))
	if uint32(J) <= uint32(s) {
		an = aT
		ao = J
		ap = s
		goto d
	}
	al = aT
	am = J
	aa = s
	goto H
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	J = b1
	goto ae
I:
	m.StepsLeft = b - 1
	Fn1612(m, o, aa)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		v = al
		w = am
		x = o
		y = aa
		z = e
		A = n
		B = Y
		C = Z
		D = 3
		goto a
	}
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = aU
	aW = aU << 1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[25]))) = K
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P != 0 {
		goto af
	}
	ab = c
ag:
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if P != 0 {
		aw = ab
		ae = P
		ax = c
		ay = L
		az = N
		aA = O
		goto c
	}
	ar = ab
	as = P
	goto N
af:
	ab = P
	goto ag
O:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	aX = 0
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
ak:
	cn = m.G1
	a5 = 0
	if base.B2i32(cn == a5)|base.B2i32(aX == a5) != 0 {
		goto al
	}
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
g:
	cv = m.G1
	if cv == 1 {
		v = ar
		w = as
		x = c
		y = L
		z = e
		A = n
		B = N
		C = O
		D = 4
		goto a
	}
	goto P
ao:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a6
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	goto g
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aX = cd
	goto ai
aj:
	cf = m.G0
	u = cf - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&30 != 2 {
		goto h
	}
	if aY&4096 != 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = cg
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = Q | 4096
	if aZ == Q {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == ac {
		goto aq
	}
	a0 = ac
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if Q != ac {
		Q = ac
		goto ap
	}
h:
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a1 == 0 {
		goto as
	}
	p = a1
at:
	ad = *(*int32)(unsafe.Add(a, uint32(p+132)))
	cj = *(*int32)(unsafe.Add(a, uint32(p+136)))
	if ad != cj {
		goto au
	}
	a3 = p + 128
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ad != 0 {
		goto av
	}
	at = 64
aw:
	m.StepsLeft = b - 1
	au = Fn8212(m, cl, at<<2)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p+136))) = at
	*(*int32)(unsafe.Add(a, uint32(a3))) = au
	cm = *(*int32)(unsafe.Add(a, uint32(p+132)))
	av = cm
	a4 = au
ax:
	*(*int32)(unsafe.Add(a, uint32(p+132))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(a4+av<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + 8
b:
	m.G0 = u + 16
	goto g
aq:
	a0 = aZ
	goto ar
as:
	a2 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a2
	ch = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	p = ci
	goto at
au:
	ck = *(*int32)(unsafe.Add(a, uint32(p+128)))
	av = ad
	a4 = ck
	goto ax
av:
	at = ad << 1
	goto aw
al:
	a6 = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778590, a6)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ao
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a7 = as
	goto R
S:
	if R != 0 {
		goto ay
	}
az:
	m.G0 = l + 16
	m.StepsLeft = b
	return ae
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	goto az
U:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	goto V
W:
	m.StepsLeft = b - 1
	Fn2365(m, 16938467, l)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		v = aB
		w = a8
		x = a9
		y = ba
		z = bb
		A = bc
		B = bd
		C = be
		D = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, aY, d, k int32
	var p, aj, ak, al, am, aZ, a0, a1, a2, a3, a4, a5, s, a6, a7, an int32
	var ao, G, q, c, a8, t, u, ap, H, a9, aq, I, ar, as, J, at int32
	var v, K, au, av, L, N, O, P, Q, R, ba, aw, bb, bc, S, bd int32
	var ax, ay, i, az, T, U, V, be, bf, W, X, e, l, aA, bg, aB int32
	var w, f, bh, aC, x, aD, n, aE, aF, aG, aH, y, r, z, A, bi int32
	var aI, bj, B, Y, bk, aJ, bl, bm, C, D, bn, bo, bp, aK, E, Z int32
	var bq, aL, aa, ab, F, br, bs, bt, aM, g, bu, ac, ad, ae, af, ag int32
	var ah, ai, bv, bw, bx, by, bz, bA, j, bB, bC, bD int32
	var bE int64
	o = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	d = l0
	k = l1
	p = l2
	aj = o
	ak = o
	al = o
	am = o
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	s = o
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	G = aj
	q = ak
	c = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	P = G
	Q = q
	R = am
o:
	ba = m.G1
	aw = 0
	if base.B2i32(ba == aw)|base.B2i32(s == aw) != 0 {
		goto p
	}
	S = P
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	y = p
	r = S
	z = Q
	A = R
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	B = d
	Y = r
u:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	C = B
	D = Y
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	E = C
	Z = D
e:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	aa = k
	ab = y
	F = Z
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	aM = F
D:
	g = aM
a:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aS
	k = aY
	p = aT
	aj = aU
	ak = aV
	al = aW
	am = aX
	goto i
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ah
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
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
	s = a5
	goto k
l:
	a7 = m.G0
	an = a7 - 16
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ao & 16384
	q = ao
	c = an
	goto m
n:
	if G == 0 {
		goto F
	}
	u = 1
	ap = q & 16744448
	if ap == 0 {
		g = u
		goto a
	}
	H = d + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9 != 0 {
		L = u
		N = q
		O = H
		goto c
	}
	if ap == 32768 {
		g = u
		goto a
	}
	aq = int32(uint32(q)>>15) & 511
	if aq == 0 {
		g = u
		goto a
	}
	J = aq
	at = H
G:
	v = at + J<<2 - 4
	K = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au != 0 {
		L = v
		N = K
		O = au
		goto c
	}
	av = K - 1
	if av != 0 {
		v = v - 4
		K = av
		goto H
	}
	g = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	P = L
	Q = N
	R = O
	goto o
I:
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		L = ar
		N = t
		O = I
		goto c
	}
	as = 1
	if t == as {
		g = as
		goto a
	}
	J = t
	at = I
	goto G
F:
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if t != 0 {
		goto I
	}
	g = 1
	goto a
p:
	m.StepsLeft = b - 1
	bb = Fn4451(m, p)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ac = d
		ad = k
		ae = p
		af = P
		ag = Q
		ah = R
		ai = 0
		goto b
	}
	S = bb
	goto q
r:
	ax = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = S
	ay = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&ay != 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&8192 != 0 {
		goto K
	}
	V = -1
L:
	if U&16384 == 0 {
		goto M
	}
	W = int32(uint32(U)>>15) & 511
	X = V
	e = i + 12
f:
	l = W << 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(e+l) {
		goto O
	}
P:
	aB = 0
	if l == aB {
		goto Q
	}
	if l != 0 {
		goto R
	}
	w = 0
S:
	f = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f+e-1))))
	if bh != 0 {
		goto U
	}
	aC = f - 1
	if aC != 0 {
		f = aC
		goto T
	}
	x = 0
g:
	aD = 8 - x
	if aD == 0 {
		n = w
		goto d
	}
	base.MemoryFill(m, x+c, int32(0), aD)
	n = w
d:
	aE = 31
	aF = n >> (uint(aE) % 32)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = int32(uint32(n) >> (uint(aE) % 32))
	y = aH
	r = base.B2i32(1 < uint32(aF^n-aF)) | base.B2i32(7 < uint32(aG))
	z = aG
	A = base.B2i32(aH == k)
	goto s
J:
	az = 1
	T = i >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i>>(uint(az)%32) ^ T - T
	W = ay
	X = T | az
	e = c + 8
	goto f
K:
	V = 1
	goto L
M:
	be = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(i+16)))
	W = be
	X = V
	e = bf
	goto f
O:
	aA = l - 4
	bg = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	if bg == 0 {
		l = aA
		goto N
	}
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	n = aB
	goto d
R:
	w = X
	goto S
V:
	bE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	n = w << 1
	goto d
U:
	if 8 < uint32(f) {
		goto V
	}
	if f == 0 {
		x = f
		goto g
	}
	base.MemoryCopy(m, c, e, f)
	x = f
	goto g
t:
	if A != 0 {
		C = d
		D = r
		goto y
	}
	aI = base.B2i32(r == 0)
	if r == 0 {
		E = d
		Z = aI
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, _consts[27]))
	B = bj
	Y = aI
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16847457, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bl = m.G1
	if bl == aJ {
		ac = B
		ad = k
		ae = y
		af = Y
		ag = z
		ah = A
		ai = aJ
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bo = base.B2i32(D == 0)
	if D == 0 {
		E = C
		Z = bo
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bp&32 != 0 {
		goto W
	}
	aK = -1
X:
	g = aK
	goto a
W:
	aK = 1
	goto X
A:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = k ^ y
	ab = z<<27 | int32(uint32(aL)>>5)
	F = aL & 31
	goto B
C:
	m.StepsLeft = b - 1
	bs = Fn1678(m, E, aa, ab, F)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ac = E
		ad = aa
		ae = ab
		af = F
		ag = z
		ah = A
		ai = 2
		goto b
	}
	aM = bs
	goto D
E:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
}
func Fn1797(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bK, bL, bM, bN, bO, g, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var d, aK, aL, N, D, E, z, O, A, bY, bZ, b0, b1, b2, b3, b4 int32
	var h, b5, b6, P, aM, ag, c, b7, aN, ah, b8, b9, ca, cb, cc, aO int32
	var cd, ce, ai, aj, cf, cg, ch, ci, cj, ck, cl, ak, cm, aP, cn, co int32
	var al, cp, cq, aQ, cr, B, cs, aR, aS, ct, cu, cv, cw, cx, cy, aT int32
	var cz, cA, cB, aU, cC, F, cD, cE, am, cF, cG, an, cH, aV, cI, e int32
	var i, cJ, aW, cK, cL, ao, Q, cM, aX, aY, aZ, G, R, S, a0, a1 int32
	var cN, a2, T, H, cO, a3, cP, cQ, cR, cS, a4, I, cT, a5, U, a6 int32
	var a7, a8, a9, ap, x, k, l, y, cU, aq, cV, cW, cX, V, cY, ba int32
	var cZ, c0, c1, c2, c3, bb, c4, c5, W, bc, c6, c7, c8, c9, da, db int32
	var dc, bd, dd, de, ar, df, be, dg, dh, bf, di, dj, dk, dl, dm, dn int32
	var do, bg, dp, dq, dr, bh, ds, as, dt, bi, X, du, dv, dw, dx, dy int32
	var dz, dA, dB, Y, dC, dD, dE, dF, dG, dH, dI, dJ, bj, dK, dL, bk int32
	var dM, dN, dO, dP, dQ, dR, bl, dS, dT, dU, dV, dW, bm, dX, C, dY int32
	var dZ, bn, d0, d1, bo, d2, at, d3, au, bp, av, bq, d4, Z, d5, aw int32
	var d6, d7, br, d8, d9, aa, n, ea, bs, eb, ec, ax, ay, bt, bu, bv int32
	var J, ab, ac, bw, bx, ed, by, ad, K, ee, bz, ef, eg, eh, ei, bA int32
	var L, ej, bB, ae, bC, bD, bE, bF, az, aA, aB, aC, aD, ek, aE, el int32
	var aF, bG, aG, bH, em, af, en, aH, eo, ep, bI, eq, aI, er, bJ, es int32
	var et, eu, ev, aJ, ew, ex, ey, o, p, q, r, s, t, u, v, w int32
	var ez, eA, eB, eC, eD, eE, j, eF, eG, eH int32
	var eI int64
	f = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	d = l0
	aK = f
	aL = f
	N = f
	D = f
	E = f
	z = f
	O = f
	A = f
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	h = f
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	ag = aK
	c = aL
o:
	b7 = m.G1
	aN = 0
	if base.B2i32(b7 == aN)|base.B2i32(h == aN) != 0 {
		goto p
	}
	F = ag
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
s:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	an = F
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
	e = N
	i = O
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	aX = an
	aY = D
	aZ = E
y:
	G = aX
	R = aY
	S = aZ
	a0 = z
	a1 = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto A
	}
	T = a0
	H = a1
B:
	cO = m.G1
	a3 = 0
	if H&base.B2i32(cO == a3) == a3 {
		goto C
	}
	I = R
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	a7 = G
	a8 = S
	a9 = T
F:
	ap = a7
	x = I
	k = a8
	l = a9
	y = H
b:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	V = ap
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	as = V
J:
	dt = m.G1
	if dt == 0 {
		goto K
	}
	X = as
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	C = X
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
P:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	bo = d
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	aa = bo
	n = e
T:
	ea = m.G1
	if ea == 0 {
		goto U
	}
	bt = C
	bu = x
	bv = k
V:
	J = bt
	ab = bu
	ac = bv
	bw = l
	bx = i
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = m.G1
	if ed == 0 {
		goto X
	}
	ad = bw
	K = bx
Y:
	ee = m.G1
	if K != 0 {
		goto Z
	}
	bz = 1
aa:
	if bz != 0 {
		goto ab
	}
	L = ab
ac:
	ej = m.G1
	if ej == 0 {
		goto ad
	}
	bD = J
	bE = ac
	bF = ad
ae:
	az = bD
	aA = L
	aB = bE
	aC = bF
	aD = K
c:
	ek = m.G1
	if ek == 0 {
		goto af
	}
	aI = aa
ag:
	er = m.G1
	if aI != 0 {
		goto ah
	}
	bJ = 1
ai:
	if bJ != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 36
	bO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bP
	aK = bX
	aL = bQ
	N = bR
	D = bS
	E = bT
	z = bU
	O = bV
	A = bW
	goto k
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = w
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 36
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	h = b4
	goto m
n:
	b6 = m.G0
	P = b6 - 16
	m.G0 = P
	aM = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aM
	eI = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(P))) = eI
	ag = aM
	c = P
	goto o
p:
	ah = 0
	b8 = m.G1
	if b8 == 2 {
		goto am
	}
	ai = ah
	aj = ah
an:
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	ak = ah
ap:
	cm = m.G1
	aP = 0
	if base.B2i32(cm == aP)|base.B2i32(ak == aP) != 0 {
		goto aq
	}
	al = aj
ar:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ak == 1) != 0 {
		goto as
	}
	B = ai
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		o = d
		p = ag
		q = N
		r = D
		s = E
		t = z
		u = O
		v = A
		w = 0
		goto a
	}
	F = aU
	goto q
am:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ai = cd
	aj = ce
	goto an
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aS
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = ai
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	aU = 0
	goto d
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ak = cl
	goto ap
aq:
	m.StepsLeft = b - 1
	cn = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aR = aj
		aS = 0
		goto e
	}
	al = cn
	goto ar
as:
	m.StepsLeft = b - 1
	cq = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cr = m.G1
	if cr == aQ {
		aR = al
		aS = aQ
		goto e
	}
	B = cq
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	aU = B
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto s
t:
	am = 1
	m.StepsLeft = b - 1
	cF = Fn5821(m, F, d, am)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == am {
		o = d
		p = F
		q = N
		r = D
		s = E
		t = z
		u = O
		v = A
		w = am
		goto a
	}
	an = cF
	goto u
v:
	aV = d + 56
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	e = cI
	i = aV
	goto w
x:
	switch e {
	case 0, 6:
		ap = an
		x = D
		k = E
		l = z
		y = A
		goto b
	default:
	}
	aW = e + 12
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cK&4 != 0 {
		goto av
	}
	ao = aW
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cM = base.B2i32(Q == 0)
	if Q == 0 {
		ap = ao
		x = Q
		k = cM
		l = z
		y = A
		goto b
	}
	aX = ao
	aY = Q
	aZ = 0
	goto y
av:
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	ao = cL
	goto aw
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	T = a2
	H = base.B2i32(a2 == 0)
	goto B
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 2) != 0 {
		goto ax
	}
ay:
	cR = m.G1
	if cR != 0 {
		goto az
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a4 = cS
aA:
	I = a4
	goto D
ax:
	m.StepsLeft = b - 1
	Fn1798(m, T, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		o = d
		p = G
		q = e
		r = R
		s = S
		t = T
		u = i
		v = H
		w = 2
		goto a
	}
	goto ay
az:
	a4 = R
	goto aA
E:
	a5 = G + 4
	U = S + 1
	a6 = base.B2i32(uint32(U) < uint32(I))
	if uint32(U) < uint32(I) {
		G = a5
		R = I
		S = U
		a0 = a6
		a1 = H
		goto z
	}
	a7 = a5
	a8 = U
	a9 = a6
	goto F
G:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if !(5 <= uint32(cW)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, cV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, aq)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = cX
	goto H
I:
	ba = 0
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	W = V
	bc = ba
aC:
	c6 = m.G1
	if c6 == 2 {
		goto aD
	}
	bd = ba
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	ar = bc
aG:
	df = m.G1
	be = 0
	if base.B2i32(df == be)|base.B2i32(bd == be) != 0 {
		goto aH
	}
	bf = W
aI:
	di = m.G1
	if di == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		o = d
		p = V
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 3
		goto a
	}
	as = bh
	goto J
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	W = c4
	bc = c5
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
	bg = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = W
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ar
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	bh = 0
	goto f
aD:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bd = dc
	goto aE
aF:
	de = *(*int32)(unsafe.Add(a, _consts[30]))
	ar = de
	goto aG
aH:
	m.StepsLeft = b - 1
	dg = Fn1414(m, ar, W)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aK
	}
	bf = dg
	goto aI
aJ:
	bh = bf
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	X = bi + 1
	goto L
M:
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	Y = X
aM:
	dC = m.G1
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	bj = 0
aO:
	if base.B2i32(dC == 0)|base.B2i32(bj == 0) != 0 {
		goto aP
	}
	bk = Y
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		o = d
		p = X
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 4
		goto a
	}
	C = bm
	goto N
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	Y = dB
	goto aM
aS:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bl
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = Y
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bl
	bm = 0
	goto g
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bj = dJ
	goto aO
aP:
	m.StepsLeft = b - 1
	dK = Fn5806(m, 18005712, Y)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aS
	}
	bk = dK
	goto aQ
aR:
	bm = bk
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	goto P
Q:
	bn = 1
	m.StepsLeft = b - 1
	d0 = Fn5821(m, C, d, bn)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == bn {
		o = d
		p = C
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 5
		goto a
	}
	bo = d0
	goto R
S:
	at = 0
	d3 = m.G0
	au = d3 - 16
	m.G0 = au
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
	if bp == at {
		goto aT
	}
	Z = bp
aU:
	if Z != 0 {
		goto aV
	}
aW:
	aw = Z
h:
	m.StepsLeft = b - 1
	d6 = Fn2800(m, aw)
	a = m.M
	b = m.StepsLeft
	br = d6
aX:
	d8 = *(*int32)(unsafe.Add(a, uint32(br+712)))
	m.G0 = au + 16
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = d8
	n = d9
	goto T
aY:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z+328)))
	br = d7
	goto aX
aT:
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	if av == 0 {
		aw = at
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if bq == 0 {
		aw = at
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	Z = d4
	goto aU
aV:
	d5 = *(*int32)(unsafe.Add(a, _consts[31]))
	if d5 == 0 {
		goto aY
	}
	goto aW
U:
	switch n {
	case 0, 6:
		az = C
		aA = x
		aB = k
		aC = l
		aD = i
		goto c
	default:
	}
	bs = n + 12
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if eb&4 != 0 {
		goto aZ
	}
	ax = bs
a0:
	ay = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ay == 0 {
		az = ax
		aA = ay
		aB = k
		aC = l
		aD = i
		goto c
	}
	bt = ax
	bu = ay
	bv = 0
	goto V
aZ:
	ec = *(*int32)(unsafe.Add(a, uint32(bs)))
	ax = ec
	goto a0
X:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	ad = by
	K = base.B2i32(by == 0)
	goto Y
Z:
	bz = ee
	goto aa
ab:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto a1
	}
a2:
	eh = m.G1
	if eh != 0 {
		goto a3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bA = ei
a4:
	L = bA
	goto ac
a1:
	m.StepsLeft = b - 1
	Fn1798(m, ad, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = aa
		p = J
		q = n
		r = ab
		s = ac
		t = ad
		u = K
		v = y
		w = 6
		goto a
	}
	goto a2
a3:
	bA = ab
	goto a4
ad:
	bB = J + 4
	ae = ac + 1
	bC = base.B2i32(uint32(ae) < uint32(L))
	if uint32(ae) < uint32(L) {
		J = bB
		ab = L
		ac = ae
		bw = bC
		bx = K
		goto W
	}
	bD = bB
	bE = ae
	bF = bC
	goto ae
af:
	aE = 0
	el = m.G0
	aF = el - 16
	m.G0 = aF
	bG = *(*int32)(unsafe.Add(a, _consts[26]))
	if bG == aE {
		goto a5
	}
	af = bG
a6:
	if af != 0 {
		goto a7
	}
a8:
	aH = af
i:
	m.StepsLeft = b - 1
	eo = Fn2800(m, aH)
	a = m.M
	b = m.StepsLeft
	bI = eo
a9:
	eq = *(*int32)(unsafe.Add(a, uint32(bI+712)))
	m.G0 = aF + 16
	aI = base.B2i32(eq == aa)
	goto ag
ba:
	ep = *(*int32)(unsafe.Add(a, uint32(af+328)))
	bI = ep
	goto a9
a5:
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	if aG == 0 {
		aH = aE
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bH == 0 {
		aH = aE
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	af = em
	goto a6
a7:
	en = *(*int32)(unsafe.Add(a, _consts[31]))
	if en == 0 {
		goto ba
	}
	goto a8
ah:
	bJ = er
	goto ai
aj:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 7) != 0 {
		goto bb
	}
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	goto ak
bb:
	m.StepsLeft = b - 1
	Fn2365(m, 16797522, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		o = aI
		p = az
		q = n
		r = aA
		s = aB
		t = aC
		u = aD
		v = y
		w = 7
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if !(5 <= uint32(ex)) {
	}
be:
	m.StepsLeft = b - 1
	Fn2967(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, aJ)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ey
	goto be
}
func Fn1855(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bZ = Fn6971(m, r, Z, aK)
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
	cj = Fn4266(m, b, d)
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
	cp = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cI = Fn6971(m, u, ai, aY)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	dk = Fn6971(m, w, am, a5)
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
	dE = Fn4245(m, b, d)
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
	dI = Fn5229(m, b, d)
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
		o = 18652948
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
	a9 = 18654428
aZ:
	ba = a9
	goto ae
aX:
	y = n
	o = 18652944
	goto d
aW:
	y = n
	o = 18652940
	goto d
aY:
	a9 = 18652876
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
	d7 = Fn6971(m, z, av, bf)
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
	ep = Fn6978(m, b, 42, bi, q)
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
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = Fn1861(m, I, y)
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
	bM = Fn1861(m, K, L)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
	O = bQ
	goto I
J:
	m.StepsLeft = b - 1
	bS = Fn4428(m, c, O)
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
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	if aS == ci {
		ao = v
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, _consts[36]))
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
	cl = Fn6976(m, u, aU)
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
	cB = *(*int32)(unsafe.Add(a, _consts[37]))
	V = cB
	goto V
W:
	aZ = 0
	m.StepsLeft = b - 1
	cD = Fn6978(m, c, V, aZ, aZ)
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
	cH = Fn1861(m, c, d)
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
	cN = Fn1861(m, Y, c)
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
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
	if Z == cU {
		av = Z
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[36]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	dh = Fn6977(m, ac, w, 140, ad)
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
	if dm != 2718 {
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
	do = Fn6978(m, w, 140, aA, D)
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
func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var g, j, o, h, aD, aE, aF, aG, aH, bJ, bK, bL, bM, bN, bO, bP int32
	var y, bQ, aI, U, V, bR, W, aJ, bS, bT, z, aK, bU, bV, A, aL int32
	var bW, bX, X, t, bY, bZ, B, C, d, e, D, q, b0, aM, b1, Y int32
	var b2, aN, aO, b3, b4, aP, aQ, Z, E, aa, b5, aR, b6, b7, ab, b8 int32
	var p, u, f, b9, F, ca, cb, cc, cd, aS, aT, ac, aU, v, ce, ad int32
	var cf, G, w, cg, aV, ch, H, ci, cj, ck, cl, cm, I, cn, co, cp int32
	var cq, k, aW, aX, ae, cr, cs, ct, cu, cv, cw, cx, af, cy, cz, aY int32
	var aZ, J, ag, cA, a0, ah, cB, a1, cC, cD, ai, cE, a2, cF, cG, cH int32
	var cI, a3, K, aj, ak, cJ, cK, a4, cL, al, cM, cN, a5, a6, a7, a8 int32
	var cO, cP, cQ, cR, cS, cT, L, cU, cV, cW, a9, ba, cX, bb, s, cY int32
	var am, cZ, an, c0, x, N, c1, bc, c2, O, c3, c4, c5, c6, c7, P int32
	var c8, c9, da, db, l, bd, be, ao, dc, dd, de, df, dg, dh, di, ap int32
	var dj, dk, bf, bg, Q, aq, dl, bh, ar, dm, bi, dn, do, as, dp, bj int32
	var dq, dr, ds, dt, bk, R, at, au, du, dv, bl, dw, av, dx, dy, bm int32
	var bn, bo, bp, dz, dA, dB, dC, dD, dE, S, dF, dG, dH, bq, dI, br int32
	var aw, dJ, bs, dK, bt, T, dL, bu, c, dM, ax, ay, az, aA, aB, aC int32
	var dN, dO, dP, dQ, dR, dS, n, dT, dU, dV int32
	r = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	g = l0
	j = l1
	o = l2
	h = l3
	aD = r
	aE = r
	aF = r
	aG = r
	aH = r
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	y = r
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	U = aD
	V = aE
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	C = U
	d = V
	e = aF
	D = aG
	q = aH
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	Z = g
	E = C
	aa = D
u:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(y == aR) != 0 {
		goto v
	}
	ab = Z
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	p = ab
	u = E
	f = aa
b:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	ac = o
	aU = h
	v = u
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	G = ac
	w = aU
B:
	cg = m.G1
	if w != 0 {
		goto C
	}
	aV = 1
D:
	if aV != 0 {
		goto E
	}
	s = w
F:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	am = base.B2i32(f&q == 0)
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	x = am
	N = v
J:
	c1 = m.G1
	if x != 0 {
		goto K
	}
	bc = 1
L:
	if bc != 0 {
		goto M
	}
	aw = x
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
	bs = N
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	bt = bs
R:
	T = bt
d:
	dL = m.G1
	if dL != 0 {
		goto S
	}
	bu = 0
T:
	c = bu
a:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 36
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = bA
	j = bI
	o = bB
	h = bC
	aD = bD
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	goto m
e:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aC
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = q
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 36
	m.StepsLeft = b
	return 0
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	y = bP
	goto o
p:
	aI = 0
	U = aI
	V = base.B2i32(o|h < aI)
	goto q
r:
	if V != 0 {
		c = U
		goto a
	}
	if o == h {
		goto V
	}
	z = 0
	if o < z {
		A = z
		goto f
	}
	aK = o & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[38]))
	if bU <= aK {
		A = 0
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[39])))
	A = bV
f:
	if h < 0 {
		X = z
		goto g
	}
	aL = h & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[38]))
	if bW <= aL {
		X = z
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[39])))
	X = bX
g:
	t = 0
	if j == t {
		B = t
		goto c
	}
	if j&3 != 0 {
		B = t
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY&31 != 5 {
		B = t
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bZ != 0 {
		B = 1
		goto c
	}
	m.StepsLeft = b
	return A
V:
	W = 0
	if h < W {
		c = W
		goto a
	}
	aJ = h & 16777215
	bS = *(*int32)(unsafe.Add(a, _consts[38]))
	if bS <= aJ {
		c = W
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[39])))
	m.StepsLeft = b
	return bT
c:
	C = base.B2i32(g == 0)
	d = A
	e = X
	D = t
	q = B
	goto s
t:
	if C != 0 {
		p = g
		u = C
		f = D
		goto b
	}
	aM = g & 3
	if aM != 0 {
		p = g
		u = aM
		f = D
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = base.B2i32(b1&31 == 5)
	b2 = base.B2i32(q&Y == 0)
	if q&Y == 0 {
		p = g
		u = b2
		f = Y
		goto b
	}
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO != 0 {
		p = g
		u = aO
		f = aN
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if b3 != 1 {
		goto W
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	aP = 0
	aQ = base.B2i32(b4&1 == aP)
	if aQ == aP {
		goto X
	}
	Z = aQ
	E = d
	aa = aN
	goto u
W:
	m.StepsLeft = b
	return e
X:
	m.StepsLeft = b
	return e
v:
	m.StepsLeft = b - 1
	b6 = Fn5896(m, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = Z
		ay = o
		az = h
		aA = E
		aB = aa
		aC = 0
		goto e
	}
	ab = b6
	goto w
x:
	if ab != 0 {
		c = E
		goto a
	}
	m.StepsLeft = b
	return e
y:
	F = 0
	ca = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ca != 1 {
		c = F
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if cb&1 != 0 {
		c = F
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cc != 1 {
		c = F
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if cd&1 != 0 {
		c = F
		goto a
	}
	aS = base.B2i32(q == 0)
	if aS&base.B2i32(h == 2) != 0 {
		goto Y
	}
	aT = base.B2i32(f == 0)
	if aT&base.B2i32(o == 2) != 0 {
		goto Z
	}
	ac = base.B2i32(f|q == 0)
	aU = aT
	v = aS
	goto z
Y:
	m.StepsLeft = b
	return d
Z:
	m.StepsLeft = b
	return e
A:
	if ac != 0 {
		T = v
		goto d
	}
	if f != 0 {
		goto aa
	}
	ad = j
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	G = ad
	w = cf & 3145728
	goto B
aa:
	ad = p
	goto ab
C:
	aV = cg
	goto D
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(y == 1) != 0 {
		goto ac
	}
	bb = w
ad:
	s = bb
	goto F
ac:
	H = 0
	ci = m.G1
	if ci == 2 {
		goto ae
	}
	k = G
	aW = H
	aX = H
	ae = H
af:
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	af = H
ah:
	cy = m.G1
	if cy == 0 {
		goto ai
	}
	J = aW
	ag = aX
aj:
	cA = m.G1
	if J != 0 {
		goto ak
	}
	a0 = 1
al:
	ah = 0
	cB = m.G1
	if base.B2i32(cB == ah)|base.B2i32(af == ah) != 0 {
		goto am
	}
	a1 = ah
an:
	if a1 != 0 {
		goto ao
	}
	ai = ag
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	K = J
	aj = ai
	ak = ae
ar:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(af == 1) != 0 {
		goto as
	}
	al = K
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = 1
	cX = m.G1
	if cX == ba {
		ax = p
		ay = G
		az = w
		aA = v
		aB = f
		aC = ba
		goto e
	}
	bb = a9
	goto ad
ae:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	co = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = cn
	aW = cq
	aX = co
	ae = cp
	goto af
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = a8
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a7
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a9 = 0
	goto h
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	af = cx
	goto ah
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = 127
	aZ = int32(uint32(cz)>>22) & aY
	J = base.B2i32(aZ != aY)
	ag = aZ
	goto aj
ak:
	a0 = cA
	goto al
am:
	a1 = a0
	goto an
ao:
	m.StepsLeft = b - 1
	cC = Fn1919(m, k)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		a5 = J
		a6 = ag
		a7 = ae
		a8 = 0
		goto i
	}
	ai = cC
	goto ap
aq:
	a2 = k + 16
	m.StepsLeft = b - 1
	cF = Fn1926(m, ai)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cH&32 != 0 {
		goto av
	}
	a3 = a2
aw:
	K = a3
	aj = cF
	ak = cG
	goto ar
av:
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cI
	goto aw
as:
	m.StepsLeft = b - 1
	cK = Fn5894(m, K, ak, aj)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cL = m.G1
	if cL == a4 {
		a5 = K
		a6 = aj
		a7 = ak
		a8 = a4
		goto i
	}
	al = cK
	goto at
au:
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cN&-3145729 | al
	a9 = al
	goto h
G:
	am = G
	goto H
I:
	if am != 0 {
		bs = v
		goto P
	}
	if f != 0 {
		goto ax
	}
	an = p
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	x = c0 & 3145728
	N = an
	goto J
ax:
	an = j
	goto ay
K:
	bc = c1
	goto L
M:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(y == 2) != 0 {
		goto az
	}
	br = x
aA:
	aw = br
	goto N
az:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aB
	}
	l = N
	bd = O
	be = O
	ao = O
aC:
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	ap = O
aE:
	dj = m.G1
	if dj == 0 {
		goto aF
	}
	Q = bd
	aq = be
aG:
	dl = m.G1
	if Q != 0 {
		goto aH
	}
	bh = 1
aI:
	ar = 0
	dm = m.G1
	if base.B2i32(dm == ar)|base.B2i32(ap == ar) != 0 {
		goto aJ
	}
	bi = ar
aK:
	if bi != 0 {
		goto aL
	}
	as = aq
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	R = Q
	at = as
	au = ao
aO:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ap == 1) != 0 {
		goto aP
	}
	av = R
aQ:
	dx = m.G1
	if dx == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = m.G1
	if dI == 1 {
		ax = p
		ay = x
		az = s
		aA = N
		aB = f
		aC = 2
		goto e
	}
	br = bq
	goto aA
aB:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	da = *(*int32)(unsafe.Add(a, uint32(P)+12))
	db = *(*int32)(unsafe.Add(a, uint32(P)+4))
	l = c8
	bd = db
	be = c9
	ao = da
	goto aC
k:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bp
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bo
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	bq = 0
	goto j
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ap = di
	goto aE
aF:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = 127
	bg = int32(uint32(dk)>>22) & bf
	Q = base.B2i32(bg != bf)
	aq = bg
	goto aG
aH:
	bh = dl
	goto aI
aJ:
	bi = bh
	goto aK
aL:
	m.StepsLeft = b - 1
	dn = Fn1919(m, l)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bm = Q
		bn = aq
		bo = ao
		bp = 0
		goto k
	}
	as = dn
	goto aM
aN:
	bj = l + 16
	m.StepsLeft = b - 1
	dq = Fn1926(m, as)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ds&32 != 0 {
		goto aS
	}
	bk = bj
aT:
	R = bk
	at = dq
	au = dr
	goto aO
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dt
	goto aT
aP:
	m.StepsLeft = b - 1
	dv = Fn5894(m, R, au, at)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dw = m.G1
	if dw == bl {
		bm = R
		bn = at
		bo = au
		bp = bl
		goto k
	}
	av = dv
	goto aQ
aR:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dy&-3145729 | av
	bq = av
	goto j
O:
	if aw != s {
		goto aU
	}
	if s != 1048576 {
		T = d
		goto d
	}
	c = d
	goto a
aU:
	if s == 1048576 {
		c = e
		goto a
	}
	if aw != 1048576 {
		T = d
		goto d
	}
	c = d
	goto a
Q:
	if s == 1048576 {
		c = e
		goto a
	}
	bt = e
	goto R
S:
	bu = T
	goto T
U:
	m.StepsLeft = b
	return c
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a3, a4, a5, a6, a7, s, a8, a9, ba, bb, bc, d, af, c, t int32
	var av, bd, be, bf, bg, bh, bi, bj, u, bk, h, bl, bm, aw, ax, ay int32
	var i, j, bn, ag, az, bo, aA, bp, bq, br, aB, bs, G, H, bt, bu int32
	var bv, bw, bx, by, k, bz, bA, bB, bC, bD, bE, aC, I, g, aD, aE int32
	var J, bF, bG, bH, bI, bJ, bK, bL, v, bM, bN, ah, e, l, w, bO int32
	var aF, ai, bP, bQ, n, bR, aj, bS, bT, o, bU, aG, bV, p, bW, bX int32
	var bY, bZ, b0, x, b1, b2, b3, b4, b5, aH, aI, aJ, ak, K, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, aK, cf, cg, y, N, O, ch, aL int32
	var ci, aM, cj, ck, al, cl, P, cm, aN, Q, cn, co, aO, cp, z, cq int32
	var aP, aQ, am, an, cr, cs, ct, aR, cu, aS, cv, ao, ap, aq, ar, cw int32
	var cx, cy, cz, cA, cB, A, cC, cD, cE, aT, aU, cF, as, cG, B, cH int32
	var R, cI, aV, cJ, cK, S, cL, cM, cN, cO, cP, aW, cQ, T, cR, U int32
	var V, W, X, Y, Z, cS, cT, cU, cV, cW, cX, q, cY, cZ, c0, aX int32
	var aY, c1, at, c2, C, r, D, E, c3, c4, c5, aZ, a0, a1, a2, c6 int32
	var c7, au, c8, c9, da, aa, ab, ac, ad, ae, db, dc, dd, de, df, dg int32
	var F, dh, di, dj int32
	f = 0
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	d = l0
	af = l1
	c = l2
	t = f
	av = f
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	u = f
k:
	bk = m.G1
	if bk != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	ay = f
	i = t
	j = h
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
q:
	bo = m.G1
	aA = 0
	if base.B2i32(bo == aA)|base.B2i32(u == aA) != 0 {
		goto r
	}
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	H = c
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
	at = d
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
	C = at
	r = H
	D = i
	E = j
c:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(u == 2) != 0 {
		goto A
	}
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	aZ = C
	a0 = r
	a1 = D
	a2 = E
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	au = aZ
F:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(u == 3) != 0 {
		goto G
	}
H:
	da = m.G1
	if da == 0 {
		goto I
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
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d = a8
	af = a9
	c = ba
	t = bc
	av = bb
	goto i
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ae
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ac
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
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
	u = bj
	goto k
l:
	h = av
	goto m
n:
	if h != 0 {
		C = d
		r = c
		D = t
		E = h
		goto c
	}
	if c&3 != 0 {
		C = d
		r = c
		D = t
		E = h
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		C = d
		r = c
		D = t
		E = h
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	ay = ax
	i = aw
	j = ax
	goto o
p:
	ag = ay
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 17888916 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if az != 0 {
		ag = az
		goto J
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, j, 17888916)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aa = d
		ab = c
		ac = i
		ad = j
		ae = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aB = c + 20
	if i&1 == 0 {
		goto K
	}
	G = aB
L:
	if G == 0 {
		aZ = d
		a0 = G
		a1 = i
		a2 = j
		goto D
	}
	H = G + 48
	goto w
K:
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = bs
	goto L
x:
	bu = m.G1
	if bu == 2 {
		goto M
	}
	aC = f
	I = d
	g = H
	aD = f
	aE = f
	J = af
N:
	bF = m.G1
	if bF == 2 {
		goto O
	}
	v = f
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	e = aC
	l = aD
	w = aE
R:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(v == aF) != 0 {
		goto S
	}
	n = J
T:
	bR = m.G1
	if bR != 0 {
		goto U
	}
	aj = base.B2i32(n < 0)
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	o = aj
X:
	bU = m.G1
	if o != 0 {
		goto Y
	}
	aG = 1
Z:
	if aG != 0 {
		goto aa
	}
	B = l
ab:
	cH = m.G1
	if cH != 0 {
		goto ac
	}
	R = e + 4
ad:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 2) != 0 {
		goto ae
	}
	S = g
af:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
ah:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(v == 3) != 0 {
		goto ai
	}
	aW = B
aj:
	cQ = m.G1
	if cQ == 0 {
		goto ak
	}
al:
	T = aW
d:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = 1
	c1 = m.G1
	if c1 == aY {
		aa = d
		ab = H
		ac = i
		ad = j
		ae = aY
		goto a
	}
	at = aX
	goto y
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = bA
	I = bz
	g = bE
	aD = bC
	aE = bB
	J = bD
	goto N
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = Z
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = W
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 24
	aX = 0
	goto f
O:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	v = bL
	goto P
Q:
	bN = m.G0
	ah = bN - 16
	m.G0 = ah
	e = ah
	l = 2
	w = ah + 12
	goto R
S:
	ai = 0
	m.StepsLeft = b - 1
	bP = Fn7410(m, g, I, J, ai, ai, w)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		U = I
		V = g
		W = l
		X = w
		Y = J
		Z = ai
		goto b
	}
	n = bP
	goto T
U:
	aj = I
	goto V
W:
	if aj != 0 {
		T = l
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = bT
	goto X
Y:
	aG = bU
	goto Z
aa:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(v == 1) != 0 {
		goto an
	}
	as = l
ao:
	cG = m.G1
	if cG == 0 {
		T = as
		goto d
	}
	B = as
	goto ab
an:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto ap
	}
	aH = p
	aI = p
	aJ = p
	ak = p
	K = p
aq:
	b6 = m.G1
	if b6 == 2 {
		goto ar
	}
	L = p
as:
	cd = m.G1
	if cd == 0 {
		goto at
	}
	y = aH
	N = aI
	O = aJ
au:
	ch = m.G1
	if N != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
	P = y
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	Q = N
aA:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto aB
	}
	z = P
aC:
	cq = m.G1
	if cq == 0 {
		goto aD
	}
	am = Q
	an = K
aE:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(L == 2) != 0 {
		goto aF
	}
	aR = ak
aG:
	cu = m.G1
	if cu == 0 {
		goto aH
	}
aI:
	aS = z
aJ:
	cv = m.G1
	if cv == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = 1
	cF = m.G1
	if cF == aU {
		U = o
		V = g
		W = l
		X = w
		Y = n
		Z = aU
		goto b
	}
	as = aT
	goto ao
ap:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aH = b1
	aI = b2
	aJ = b3
	ak = b5
	K = b4
	goto aq
e:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ar
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ak
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	aT = 0
	goto g
ar:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto as
at:
	ce = m.G0
	aK = ce - 16
	m.G0 = aK
	cf = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	cg = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cf
	N = base.B2i32(cg == 0)
	O = aK
	goto au
av:
	aL = ch
	goto aw
ax:
	ci = m.G1
	aM = 0
	if base.B2i32(ci == aM)|base.B2i32(L == aM) != 0 {
		goto aL
	}
	al = y
aM:
	cl = m.G1
	if cl == 0 {
		aS = al
		goto aJ
	}
	P = al
	goto ay
aL:
	m.StepsLeft = b - 1
	cj = Fn2815(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		ao = y
		ap = N
		aq = K
		ar = 0
		goto e
	}
	al = cj
	goto aM
az:
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	Q = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	co = Fn2814(m, Q, P, 7, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cp = m.G1
	if cp == aO {
		ao = P
		ap = Q
		aq = K
		ar = aO
		goto e
	}
	z = co
	goto aC
aD:
	aP = z + 20
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = z + 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 0
	am = aP
	an = aQ
	goto aE
aF:
	m.StepsLeft = b - 1
	cs = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ao = z
		ap = am
		aq = an
		ar = 2
		goto e
	}
	aR = cs
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = aR
	goto aI
aK:
	m.G0 = O + 16
	aT = aS
	goto g
ac:
	R = w
	goto ad
ae:
	aV = 0
	m.StepsLeft = b - 1
	cJ = Fn7403(m, g, n, o, R, aV, aV)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		U = o
		V = g
		W = B
		X = R
		Y = n
		Z = 2
		goto b
	}
	S = cJ
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cM != 0 {
		T = B
		goto d
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	cO = Fn7405(m, S)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		U = o
		V = S
		W = B
		X = R
		Y = n
		Z = 3
		goto b
	}
	aW = cO
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	goto al
am:
	m.G0 = e + 16
	aX = T
	goto f
z:
	m.StepsLeft = b
	return at
A:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16820554)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aa = C
		ab = r
		ac = D
		ad = E
		ae = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c7 = *(*int32)(unsafe.Add(a, _consts[40]))
	au = c7
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aa = au
		ab = a0
		ac = a1
		ad = a2
		ae = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, e, g, Q, h, l, C, i, R, at, au, av, aw int32
	var ax, a8, a9, ba, bb, bc, bd, be, j, bf, bg, aj, c, ak, bh, ay int32
	var D, bi, az, aA, bj, x, E, y, S, al, T, bk, bl, bm, bn, bo int32
	var bp, aB, aC, v, k, aD, aE, bq, aF, F, br, bs, bt, bu, bv, z int32
	var bw, bx, by, bz, bA, bB, A, w, am, aG, an, ao, bC, bD, bE, bF int32
	var bG, bH, bI, G, bJ, bK, aH, H, bL, aI, bM, bN, U, bO, aJ, I int32
	var J, bP, bQ, bR, bS, V, bT, ap, bU, bV, aK, bW, W, X, bX, bY int32
	var bZ, aq, b0, b1, ar, as, b2, aL, b3, b4, b5, Y, Z, aa, ab, ac int32
	var ad, b6, b7, b8, b9, ca, cb, B, cc, cd, ce, cf, cg, ch, ci, aM int32
	var cj, aN, K, ck, cl, cm, cn, ae, co, aO, cp, cq, cr, af, ag, cs int32
	var ct, cu, L, N, aP, ah, cv, cw, O, P, cx, cy, cz, cA, ai, cB int32
	var cC, cD, cE, cF, n, o, p, q, r, s, t, cG, cH, cI, cJ, cK int32
	var cL, f, cM, cN, cO int32
	var cP, cQ, cR, cS int64
	_ = b3
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	e = l0
	g = l1
	Q = l2
	h = l3
	l = l4
	C = l5
	i = l6
	R = l7
	at = u
	au = u
	av = u
	aw = u
	ax = u
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	j = u
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	c = au
	ak = av
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	x = Q
	E = R
	y = at
	S = ak
	al = aw
	T = ax
o:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto p
	}
	if S != 0 {
		L = e
		N = l
		aP = S
		ah = al
		goto q
	}
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1831951131
	cP = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cP
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bo)
	cQ = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cS
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bp)
	aB = 42
	aC = c
s:
	v = aC
	k = aB
	aD = base.B2i32(h != 2)
t:
	if aD != 0 {
		goto u
	}
	aE = 1
v:
	if aE != 0 {
		goto w
	}
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aN = v
z:
	K = aN
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	ae = e
E:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	af = ae
	ag = l
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	cu = m.G1
	if cu == 0 {
		goto c
	}
	L = af
	N = ag
	aP = K
	ah = k
q:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	O = i
	P = aP
M:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	ai = g
Q:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 7) != 0 {
		goto T
	}
c:
	cF = m.G1
	if cF == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 52
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e = aV
	g = aW
	Q = aX
	h = aY
	l = aZ
	C = a0
	i = a1
	R = a2
	at = a7
	au = a3
	av = a4
	aw = a5
	ax = a6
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
	f = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 52
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	j = be
	goto k
l:
	bg = m.G0
	aj = bg + -64
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = 0
	c = aj
	ak = base.B2i32(e == 2)
	goto m
n:
	if ak != 0 {
		goto c
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	D = e + 4
d:
	bi = *(*int32)(unsafe.Add(a, _consts[49]))
	if Q == 10 {
		goto W
	}
	az = Q
X:
	if R != 0 {
		goto Y
	}
	aA = c + 56
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	x = az
	E = C & -3
	y = bi
	S = base.B2i32(i == 0)
	al = D
	T = aA
	goto o
e:
	switch e {
	case 0:
		D = 18652948
		goto d
	default:
	case 6:
		goto aa
	}
	if e&1 != 0 {
		goto ab
	}
	ay = 18654428
ac:
	D = ay
	goto d
aa:
	D = 18652944
	goto d
ab:
	ay = 18652876
	goto ac
W:
	az = 2
	goto X
Y:
	aA = R
	goto Z
p:
	v = S
	k = al
	aD = u
	goto t
r:
	aB = 35
	aC = 17890528
	goto s
u:
	aE = bk
	goto v
w:
	bq = m.G1
	aF = 0
	if base.B2i32(bq == aF)|base.B2i32(j == aF) != 0 {
		goto ad
	}
ae:
	cg = m.G1
	if cg == 0 {
		K = v
		goto A
	}
	goto x
ad:
	F = 0
	br = m.G1
	if br == 2 {
		goto af
	}
	A = v
	w = k
	am = F
	aG = F
	an = F
	ao = F
ag:
	bC = m.G1
	if bC == 2 {
		goto ah
	}
	G = F
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	H = aG
ak:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(G == aI) != 0 {
		goto al
	}
	U = am
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
	I = an
	J = ao
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	V = U
aq:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(G == 1) != 0 {
		goto ar
	}
	aK = A
as:
	bW = m.G1
	if bW == 0 {
		goto f
	}
	W = aK
	X = V
at:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 2) != 0 {
		goto au
	}
	aq = W
av:
	b0 = m.G1
	if b0 == 0 {
		goto aw
	}
	ar = aq
	as = w
ax:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(G == 3) != 0 {
		goto ay
	}
f:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
g:
	cf = m.G1
	if cf == 1 {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = 0
		goto a
	}
	goto ae
af:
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
	A = bw
	w = bB
	am = bx
	aG = by
	an = bz
	ao = bA
	goto ag
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ad
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	goto g
ah:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	G = bI
	goto ai
aj:
	bK = m.G0
	aH = bK - 16
	m.G0 = aH
	H = aH
	goto ak
al:
	m.StepsLeft = b - 1
	bM = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Y = A
		Z = w
		aa = am
		ab = an
		ac = ao
		ad = 0
		goto b
	}
	U = bM
	goto am
an:
	aJ = *(*int32)(unsafe.Add(a, _consts[50]))
	I = base.B2i32(U == aJ)
	J = aJ
	goto ao
ap:
	if I == 0 {
		goto aA
	}
aB:
	bS = *(*int32)(unsafe.Add(a, _consts[51]))
	V = bS
	goto aq
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	if 0 <= bR {
		W = A
		X = U
		goto at
	}
	goto aB
ar:
	ap = 1
	m.StepsLeft = b - 1
	bU = Fn8174(m, A, ap, w, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ap {
		Y = A
		Z = w
		aa = V
		ab = I
		ac = J
		ad = ap
		goto b
	}
	aK = bU
	goto as
au:
	m.StepsLeft = b - 1
	bY = Fn5897(m, W, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		Y = W
		Z = w
		aa = X
		ab = I
		ac = J
		ad = 2
		goto b
	}
	aq = bY
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aq
	b1 = *(*int32)(unsafe.Add(a, _consts[52]))
	ar = b1
	as = H + 12
	goto ax
ay:
	aL = 1
	m.StepsLeft = b - 1
	b3 = Fn7065(m, X, ar, aL, as)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aL {
		Y = ar
		Z = as
		aa = X
		ab = I
		ac = J
		ad = 3
		goto b
	}
	goto f
az:
	m.G0 = H + 16
	goto g
y:
	m.StepsLeft = b - 1
	ci = Fn5919(m, h, v, k)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cj = m.G1
	if cj == aM {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = aM
		goto a
	}
	aN = ci
	goto z
B:
	m.StepsLeft = b - 1
	Fn2467(m, e, h, l, C, i, y, T)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		n = e
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 2
		goto a
	}
	goto C
D:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = cn
	goto E
F:
	aO = 1
	m.StepsLeft = b - 1
	Fn2468(m, ae, x, h, aO, y)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aO {
		n = ae
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 3
		goto a
	}
	goto G
H:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	af = base.B2i32(E != 0)
	ag = cr
	goto I
J:
	m.StepsLeft = b - 1
	Fn2469(m, ag, x, g, h, af)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = af
		o = g
		p = ag
		q = i
		r = K
		s = k
		t = 4
		goto a
	}
	goto K
L:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = base.B2i32(E != 0)
	P = cw
	goto M
N:
	m.StepsLeft = b - 1
	Fn2469(m, P, x, g, h, O)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = L
		o = g
		p = N
		q = O
		r = P
		s = ah
		t = 5
		goto a
	}
	goto O
P:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = cA
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2468(m, ai, x, h, 0, y)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 6
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2467(m, L, h, N, C, 0, y, T)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 7
		goto a
	}
	goto c
U:
	m.G0 = c - -64
	goto V
}
func Fn2564(m *base.Module, l0 int32) int32 {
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
	cB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = cA
	bh = cB
	T = cF
	bi = cC
	r = cD
	s = cE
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
	Fn5918(m, c)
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
	w = 17890832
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
	Fn2371(m, aa, w)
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
	Fn2372(m, t, az)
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
	bF = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn2819(m, c, f)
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
	bK = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn2345(m, af, 16957885, d)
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
	Fn2455(m, c)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[53]))
	aN = d4
	goto aY
aZ:
	bP = 0
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16778464, bP)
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
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(em) <= uint32(L) {
		aT = ai
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	if er&1 != 0 {
		goto a8
	}
	es = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = es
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
	bU = bT
	goto a9
ba:
	aU = 0
	goto bb
Y:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16958033, ak)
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
	bV = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bV
	ez = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	bW = Fn6958(m, ez)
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
	aZ = 1672
	a0 = al
	a1 = 1673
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
	b1 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b1
	a3 = b1
	a4 = a2
	goto bj
bk:
	m.StepsLeft = b - 1
	eZ = Fn2501(m, a3, aZ, a0, a1, ap)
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
	fl = Fn5921(m, au, R, S)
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
	be = 16815926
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
	fG = Fn2444(m, av, be)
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
	Fn2474(m, bg)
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
func Fn2737(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	db = *(*int32)(unsafe.Add(a, _consts[54]))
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
	de = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aW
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
	dA = Fn6990(m, ag, aY, aZ, a0, a1, bL)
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
	d7 = Fn4447(m, o, 5, 16845851, 3377)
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
	eu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(al)+8))
	e = et
	bZ = eu
	b0 = ew
	E = ev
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
	eI = Fn1919(m, e)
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
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	if ao == n {
		q = e
		u = ao
		v = n
		w = E
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn1972(m)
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
	eN = Fn5896(m, e)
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
	eQ = Fn1926(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn1926(m, F)
	a = m.M
	b = m.StepsLeft
	ap = eR
	aq = eQ
	goto bk
bl:
	m.StepsLeft = b - 1
	eT = Fn5920(m, e, aq, ap)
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
	eW = Fn2636(m, q)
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
	eZ = Fn5926(m, ar)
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
	fy = Fn4447(m, r, 5, 16845851, 3377)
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
	fD = Fn5968(m, aw, Q)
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
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if fG != 0 {
		be = ci
		goto bQ
	}
	ay = ci
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn2345(m, ay, 16852035, 0)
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
	Fn2345(m, be, 16821241, 0)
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
	gl = Fn8078(m, S, U, 18818324, 18818328, co)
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
	gq = *(*int32)(unsafe.Add(a, _consts[56]))
	aI = T + 12
	aJ = gq
	goto b7
b8:
	m.StepsLeft = b - 1
	gs = Fn8095(m, aH, aI, 18818324, aJ)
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
		gw = *(*int32)(unsafe.Add(a, _consts[57]))
		aL = gw
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 44
	cw = bi
	goto cg
ce:
	m.StepsLeft = b - 1
	gy = Fn8070(m, aK, aL, bg, 0)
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
	if aP == 17890920 {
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
	Fn2371(m, aN, 17890920)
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
	Fn2455(m, c)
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
	gY = *(*int32)(unsafe.Add(a, uint32(g)+156))
	gZ = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = gZ
	aR = gY
	goto as
at:
	g1 = m.G1
	if g1 == 2 {
		goto cl
	}
	aS = 16791693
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
	hh = Fn2451(m, aS, bv, bw)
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
	Fn2474(m, by)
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
	Fn2372(m, bA, 16795558)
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
func Fn2835(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aY, aZ, a0, a1, a2, d, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, N, T, U, V, W, X, Y, Z, aa, ab, ac, be, bf, bg int32
	var bh, bi, bj, bk, k, bl, ad, ae, af, h, O, ag, b, ah, ai, aj int32
	var p, ak, al, am, bm, an, bn, ao, ap, aq, bo, g, q, r, i, s int32
	var j, t, bp, bq, u, br, ar, bs, as, bt, at, v, w, bu, bv, x int32
	var l, n, bw, bx, au, by, y, bz, o, av, bA, bB, aw, ax, bC, z int32
	var A, B, bD, bE, ay, az, aA, bF, aB, aC, bG, C, D, aD, aE, bH int32
	var P, aF, aG, bI, E, aH, bJ, aI, F, bK, aJ, Q, aK, bL, bM, aL int32
	var aM, bN, bO, bP, aN, bQ, R, S, aO, aP, aQ, aR, aS, bR, aT, aU int32
	var aV, aW, aX, bS, bT, bU, G, H, I, J, K, L, bV, bW, bX, bY int32
	var bZ, b0, e, b1, b2, b3 int32
	var b4 int64
	f = 0
	aY = m.G1
	if aY == 2 {
		goto b
	}
	N = l0
	T = l1
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
c:
	be = m.G1
	if be == 2 {
		goto d
	}
	k = f
e:
	bl = m.G1
	if bl == 0 {
		goto f
	}
	af = U
	h = Y
	O = Z
g:
	ag = N
	b = T
	ah = af
	ai = V
	aj = W
	p = X
	ak = aa
	al = ab
	am = ac
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = m.G1
	if bm == 0 {
		goto i
	}
	g = ag
	q = ah
	r = ai
	i = aj
	s = ak
	j = al
	t = am
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	u = r
l:
	br = m.G1
	ar = 0
	if base.B2i32(br == ar)|base.B2i32(k == ar) != 0 {
		goto m
	}
n:
	as = u
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	v = q
	w = as
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	x = v
	l = w
	n = p
s:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	y = x
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	z = y
	A = l
	B = n
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ay = z
	az = A
	aA = B
z:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	aO = b
	aP = ay
	aQ = az
	aR = i
	aS = aA
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	aT = aO
	aU = aP
	aV = aQ
	aW = aR
	aX = aS
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	m.StepsLeft = c
	return
b:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 44
	a2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = a3
	T = bd
	U = a4
	V = a5
	W = a6
	X = a7
	Y = a8
	Z = a9
	aa = ba
	ab = bb
	ac = bc
	goto c
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = L
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 44
	m.StepsLeft = c
	return
d:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	k = bk
	goto e
f:
	ad = m.G0
	ae = ad - 16
	m.G0 = ae
	af = ad
	h = ae
	O = N + 556
	goto g
i:
	an = b + 4
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = b + 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = b & -65536
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = bo
	q = ap
	r = base.B2i32(ap == 0)
	i = aq
	s = an
	j = bn
	t = ao
	goto j
k:
	if r != 0 {
		as = r
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+12)))
	u = bq
	goto l
m:
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, u)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		G = b
		H = q
		I = u
		J = i
		K = p
		L = 0
		goto a
	}
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	v = at
	w = base.B2i32(at&128 == 0)
	goto q
r:
	if w != 0 {
		ay = v
		az = w
		aA = p
		goto z
	}
	if b&3 == 0 {
		goto H
	}
I:
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	x = bv
	l = h + 12
	n = h + 8
	goto s
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = v & -129
	goto I
t:
	m.StepsLeft = c - 1
	bx = Fn5829(m, x, l, n)
	a = m.M
	c = m.StepsLeft
	au = 1
	by = m.G1
	if by == au {
		G = b
		H = x
		I = l
		J = i
		K = n
		L = au
		goto a
	}
	y = bx
	goto u
v:
	if y == 0 {
		aT = b
		aU = y
		aV = l
		aW = i
		aX = n
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if av&8192 != 0 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(o+20)))
	aw = bA
	ax = bB
K:
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	z = o
	A = bC
	B = aw - 1
	goto w
J:
	aw = int32(uint32(av)>>15) & 127
	ax = o + 12
	goto K
x:
	m.StepsLeft = c - 1
	Fn3012(m, A, B, z)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		G = b
		H = z
		I = A
		J = i
		K = B
		L = 2
		goto a
	}
	goto y
A:
	aB = *(*int32)(unsafe.Add(a, uint32(g+32)))
	aC = aB + 24
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bG - C
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = D + 2108
	b4 = *(*int64)(unsafe.Add(a, uint32(D+8)))
	aE = 4
	bH = *(*int32)(unsafe.Add(a, uint32(D+aE)))
	P = base.I32_wrap_i64(int64(uint64(b4*base.I64_extend_i32_u(b-bH)) >> 48))
	aF = int32(uint32(P) >> 2)
	aG = aD + aF&16376
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	E = base.I32_rotl(int32(-2), P)
	*(*int32)(unsafe.Add(a, uint32(aG))) = bI & E
	aH = aD + (aF|aE)&16380
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ & E
	aI = D + int32(uint32(P)>>3)&8188
	F = aI + 1596
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bK & E
	aJ = aI + 1340
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Q & E
	aK = g + 22
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	bM = bL - C
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(bM)
	aL = 20
	aM = g + aL
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	bO = bN + C
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	*(*int32)(unsafe.Add(a, uint32(s))) = bP + b
	aN = aB + aL
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = bQ + C
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if j != 0 {
		ag = g
		b = j
		ah = R
		ai = Q
		aj = S
		p = F
		ak = s
		al = j
		am = t
		goto h
	}
	aO = j
	aP = R
	aQ = Q
	aR = S
	aS = F
	goto B
C:
	m.G0 = h + 16
	m.StepsLeft = c
	return
E:
	m.StepsLeft = c - 1
	Fn2365(m, 16872996, 0)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		G = aT
		H = aU
		I = aV
		J = aW
		K = aX
		L = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3310(m *base.Module, l0 int32) int32 {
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
		s = 18652948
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
	aA = 18654428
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
	s = 18652944
	goto c
V:
	l = G
	s = 18652940
	goto c
X:
	aA = 18652876
	goto Y
q:
	if H != 0 {
		p = d
		aV = H
		S = t
		aW = F
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aB
	I = aB
	goto r
s:
	aD = 0
	aE = 1
	m.StepsLeft = b - 1
	bz = Fn2811(m, I, t, 53274, aD, aE, 36)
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
	bU = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[58])))
	ac = bU << 2
	goto ao
aj:
	m.StepsLeft = b - 1
	bW = Fn2944(m, o)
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
	ah = 2101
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
	cv = Fn5833(m, ag, 3470, ak, ai, ak)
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
	cK = *(*int32)(unsafe.Add(a, _consts[59]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cK+17))))
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aY
	T = cL<<2 + 12
	U = f & -1677721601
	V = aX
	W = aY
	goto D
E:
	aZ = 1
	m.StepsLeft = b - 1
	cN = Fn2811(m, W, S, 53274, U, aZ, T)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn2819(m, q, w)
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
func Fn3379(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bM, bN, bO, bP, bQ, n, bR, bS, bT, bU, bV, bW, bX, bY, F int32
	var aQ, al, am, aR, aS, an, ao, bZ, b0, b1, b2, b3, b4, b5, i, b6 int32
	var b7, aT, aU, b8, aV, K, o, b9, aW, aX, ca, aY, aZ, h, L, N int32
	var O, c, e, P, cb, a0, a1, a2, z, Q, R, d, cc, cd, a3, ce int32
	var a4, A, ap, cf, a5, cg, ch, j, ci, cj, aq, a6, ck, a7, a8, ar int32
	var S, as, at, cl, cm, a9, cn, ba, g, au, f, co, cp, bb, cq, cr int32
	var cs, T, U, ct, av, bc, cu, cv, cw, cx, cy, V, cz, cA, cB, cC int32
	var p, D, W, aw, cD, cE, cF, cG, cH, cI, cJ, E, cK, bd, ax, be int32
	var cL, cM, bf, cN, bg, bh, ay, az, cO, bi, cP, cQ, aA, X, cR, cS int32
	var bj, cT, bk, cU, cV, bl, bm, aB, cW, bn, aC, cX, cY, Y, cZ, c0 int32
	var c1, aD, aE, c2, c3, c4, c5, aF, c6, c7, c8, G, H, I, c9, da int32
	var db, dc, dd, de, Z, df, dg, dh, aG, di, k, dj, B, dk, bo, bp int32
	var dl, aa, dm, dn, do, aH, dp, dq, dr, bq, C, aI, ds, ab, aJ, br int32
	var bs, ac, ad, dt, aK, du, dv, dw, dx, dy, bt, dz, dA, bu, bv, dB int32
	var dC, dD, dE, dF, dG, dH, bw, dI, dJ, aL, bx, aM, aN, dK, by, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, bz, dT, dU, dV, dW, dX, dY, ae, dZ int32
	var d0, d1, aO, bA, bB, d2, bC, d3, bD, bE, af, ag, ah, ai, aj, ak int32
	var J, d4, bF, bG, bH, bI, bJ, bK, bL, d5, d6, aP, d7, d8, d9, q int32
	var r, s, t, u, v, w, x, ea, eb, ec, ed, ee, ef, y, eg, eh int32
	var ei int32
	l = 0
	bM = m.G1
	if bM == 2 {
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
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	i = l
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	aV = aQ
	K = aR
	o = aS
m:
	b9 = m.G1
	if b9 == 0 {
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
	cb = m.G1
	if cb == 0 {
		goto p
	}
	z = L
	Q = N
	R = O
	d = P
q:
	cc = m.G1
	if cc == 0 {
		goto r
	}
	A = Q
	ap = R
s:
	cf = m.G1
	a5 = 0
	if base.B2i32(cf == a5)|base.B2i32(i == a5) != 0 {
		goto t
	}
	j = z
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	S = j
	as = A
	at = ap
w:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	ba = S
y:
	g = ba
	au = as
	f = at
f:
	co = m.G1
	if co == 0 {
		goto z
	}
	T = g
	U = au
A:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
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
	bq = k
M:
	C = aH
	aI = bq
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
	bA = ac
	bB = ad
X:
	d2 = m.G1
	if d2 != 0 {
		goto Y
	}
	bC = aO + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = bC
	bE = d3
Z:
	af = bD
	ag = bB
	ah = f
	ai = c
	aj = e
	ak = d
	J = bE
d:
	d4 = m.G1
	if d4 == 0 {
		goto aa
	}
	bF = af
	bG = J
	bH = ag
	bI = ah
	bJ = ai
	bK = aj
	bL = ak
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	aP = bF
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
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = bR
	aQ = bY
	al = bS
	am = bT
	aR = bU
	aS = bV
	an = bW
	ao = bX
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
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	i = b5
	goto k
l:
	b7 = m.G0
	aT = b7 - 16
	m.G0 = aT
	aU = F + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aU
	K = b8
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
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = ca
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
	cd = *(*int32)(unsafe.Add(a, uint32(z+32)))
	a3 = z + 36
	ce = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cd + ce
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	A = a3
	ap = a4
	goto s
t:
	m.StepsLeft = b - 1
	cg = Fn3632(m, z, o, 2)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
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
	j = cg
	goto u
v:
	cj = base.B2i32(j < 0)
	if j < 0 {
		g = j
		au = A
		f = cj
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq <= j {
		goto ah
	}
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = 0
	a8 = aq - j
	ar = ck + j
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
	cm = Fn3610(m, S, e, c)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cn = m.G1
	if cn == a9 {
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
	ba = cm
	goto y
z:
	cp = base.B2i32(g == 0)
	if g == 0 {
		L = g
		N = cp
		O = f
		P = d
		goto c
	}
	if !(0 < g) {
		cq = *(*int32)(unsafe.Add(a, uint32(h)))
		cr = *(*int32)(unsafe.Add(a, uint32(cq)))
		cs = *(*int32)(unsafe.Add(a, _consts[16]))
		T = cs
		U = cr
		goto A
	}
	bb = base.B2i32(g == c)
	if g == c {
		aO = h
		bA = g
		bB = bb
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
	av = 0
	bc = 2
	cu = m.G1
	if cu == bc {
		goto aj
	}
	p = T
	D = U
	W = 5
	aw = bc
ak:
	cD = m.G1
	if cD == 2 {
		goto al
	}
	E = av
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	ax = av
	be = av
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	bf = ax
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
	ay = p
	az = D
as:
	cO = m.G1
	bi = 0
	if base.B2i32(cO == bi)|base.B2i32(E == bi) != 0 {
		goto at
	}
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
	aA = ay
	X = az
aw:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(E == 1) != 0 {
		goto ax
	}
	bk = X
ay:
	cU = m.G1
	if cU == 0 {
		goto az
	}
	bl = aA
aA:
	bm = bl
	aB = bk
aB:
	cW = m.G1
	if cW == 0 {
		goto aC
	}
	bn = bm
	aC = aB
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	Y = bn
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
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	p = cz
	D = cA
	W = cB
	aw = cC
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
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	E = cJ
	goto am
an:
	bd = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ax = bd
	be = base.B2i32(bd == 0)
	goto ao
ap:
	if be != 0 {
		bn = p
		aC = D
		goto aD
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if cM < 0 {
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
		bm = bh
		aB = bg
		goto aB
	}
	ay = bh
	az = bg
	goto as
at:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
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
	cS = Fn3375(m, X, W, aw)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cT = m.G1
	if cT == bj {
		G = aA
		H = X
		I = bj
		goto b
	}
	bk = cS
	goto ay
az:
	cV = 18818292
	*(*int32)(unsafe.Add(a, _consts[16])) = 6
	bl = cV
	goto aA
aC:
	aG = aB
	goto e
aE:
	cY = *(*int32)(unsafe.Add(a, _consts[53]))
	Y = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16834645, 0)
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
	Fn6441(m)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[53]))
	aF = c5
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, aF, 17892304, 0)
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
	bo = 0
	bp = base.B2i32(k == bo)
	if bp == bo {
		af = bp
		ag = B
		ah = f
		ai = c
		aj = e
		ak = d
		J = -1
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn2345(m, aa, 16949889, 0)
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
	dq = Fn4254(m, k)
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
	bq = dq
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
		bF = C
		bG = ab
		bH = aJ
		bI = f
		bJ = c
		bK = e
		bL = d
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	bs = base.B2i32(0 <= br)
	if 0 <= br {
		h = C
		L = bs
		N = aJ
		O = f
		P = d
		goto c
	}
	ac = bs
	ad = aJ
	goto P
Q:
	aK = 0
	du = m.G1
	if du == 2 {
		goto aS
	}
	bu = aK
	bv = aK
aT:
	dB = m.G1
	if dB == 2 {
		goto aU
	}
	bw = aK
aV:
	dI = m.G1
	if dI == 0 {
		goto aW
	}
	aM = bu
	aN = bv
aX:
	dK = m.G1
	by = 0
	if base.B2i32(dK == by)|base.B2i32(bw == by) != 0 {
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
	bt = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bt)))
	dA = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = dA
	bv = dz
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
	bz = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aN
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aM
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
	bw = dH
	goto aV
aW:
	dJ = m.G0
	aL = dJ - 16
	m.G0 = aL
	bx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bx
	aM = bx
	aN = aL
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn6440(m, aM)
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
	dY = *(*int32)(unsafe.Add(a, _consts[53]))
	ae = dY
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 17892304, 0)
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
	bD = aO
	bE = bA
	goto Z
aa:
	m.G0 = o + 16
	m.StepsLeft = b
	return J
ac:
	d6 = *(*int32)(unsafe.Add(a, _consts[53]))
	aP = d6
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2345(m, aP, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		q = aP
		r = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		x = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3426(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, aJ, aK, aL, aM, aN, o, aO, aP, aQ, aR, aS, e, af, p, h int32
	var ag, aT, aU, aV, aW, aX, aY, aZ, i, a0, a1, ah, j, A, a2, a3 int32
	var ai, a4, q, B, a5, aj, a6, ak, a7, a8, r, a9, C, ba, D, al int32
	var bb, bc, am, V, an, bd, be, E, F, G, bf, s, bg, bh, bi, bj int32
	var bk, k, bl, bm, bn, bo, bp, bq, H, I, J, ao, W, ap, br, bs int32
	var bt, bu, bv, bw, bx, X, by, bz, aq, K, L, bA, ar, bB, bC, t int32
	var bD, bE, as, at, bF, bG, au, bH, N, bI, av, bJ, aw, bK, ax, bL int32
	var ay, Y, bM, az, aA, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV, aB int32
	var aC, bW, aD, bX, Z, O, u, bY, bZ, b, b0, b1, b2, P, b3, aa int32
	var Q, ab, b4, b5, b6, c, b7, ac, b8, aE, R, aF, aG, b9, S, T int32
	var U, ca, cb, cc, v, w, x, y, cd, ce, cf, cg, ch, ci, z, cj int32
	var ck, cl int32
	var aH, f, ad, cm, aI, g, ae, cn int64
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	e = l0
	af = n
	p = n
	h = n
	ag = n
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	i = n
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	j = af
	A = ag
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	q = j
	B = p
n:
	a5 = m.G1
	if q != 0 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	aa = q
	Q = B
	ab = h
r:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	c = aa
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	aE = ab
v:
	R = c
	aF = Q
	aG = aE
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	S = R
	T = aF
	U = aG
b:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 4) != 0 {
		goto y
	}
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aO
	af = aS
	p = aP
	h = aQ
	ag = aR
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = A
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = d
	return 0
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	i = aZ
	goto j
k:
	a1 = m.G0
	ah = a1 - 16
	m.G0 = ah
	j = base.B2i32(e == 0)
	A = ah
	goto l
m:
	if j != 0 {
		S = j
		T = p
		U = h
		goto b
	}
	if e&3 != 0 {
		S = j
		T = p
		U = h
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3&31 != 11 {
		S = j
		T = p
		U = h
		goto b
	}
	ai = e + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = base.B2i32(a4 == 0)
	B = ai
	goto n
o:
	aj = a5
	goto p
q:
	a6 = m.G1
	ak = 0
	if base.B2i32(a6 == ak)|base.B2i32(i == ak) != 0 {
		goto B
	}
	r = q
C:
	a9 = m.G1
	if a9 != 0 {
		goto D
	}
	C = base.B2i32(r == 0)
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	E = r
	F = C
	G = h
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
	aD = F
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
K:
	Z = E
	O = aD
	u = G
c:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	b = Z
M:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	b2 = m.G1
	if b2 == 0 {
		goto P
	}
	aa = b
	Q = O
	ab = u
	goto r
B:
	m.StepsLeft = d - 1
	a7 = Fn3409(m, e)
	a = m.M
	d = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		v = q
		w = B
		x = h
		y = 0
		goto a
	}
	r = a7
	goto C
D:
	C = B
	goto E
F:
	if C != 0 {
		Z = r
		O = C
		u = h
		goto c
	}
	D = r + 16
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = base.B2i32(al == 0)
	if al == 0 {
		Z = D
		O = bb
		u = h
		goto c
	}
	bc = m.G0
	am = 16
	V = bc - am
	m.G0 = V
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = an
	bd = *(*int32)(unsafe.Add(a, uint32(an+28)))
	*(*int32)(unsafe.Add(a, uint32(bd+144))) = 2
	m.G0 = V + am
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	E = D
	F = be
	G = A + 12
	goto G
H:
	s = 0
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	H = F
	I = G
	J = s
	ao = s
	W = s
	ap = s
R:
	br = m.G1
	if br == 2 {
		goto S
	}
	X = s
T:
	by = m.G1
	if by == 0 {
		goto U
	}
	K = ao
	L = ap
V:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(X == ar) != 0 {
		goto W
	}
	t = J
X:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto Y
	}
	as = base.B2i32(t == 2)
Z:
	if as != 0 {
		goto aa
	}
	at = 1
ab:
	if at == 0 {
		Y = K
		goto d
	}
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(X == 1) != 0 {
		goto ac
	}
	N = W
ad:
	bI = m.G1
	if bI == 0 {
		goto ae
	}
	ay = K
af:
	Y = ay
d:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	bW = m.G1
	if bW == aC {
		v = E
		w = F
		x = G
		y = aC
		goto a
	}
	aD = aB
	goto I
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = bl
	I = bq
	J = bm
	ao = bn
	W = bp
	ap = bo
	goto R
f:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aA
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = W
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	aB = 0
	goto e
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	X = bx
	goto T
U:
	bz = m.G0
	aq = bz - 16
	m.G0 = aq
	K = 0
	L = aq
	goto V
W:
	m.StepsLeft = d - 1
	bB = Fn4887(m, H, J)
	a = m.M
	d = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		az = J
		aA = 0
		goto f
	}
	t = bB
	goto X
Y:
	as = H
	goto Z
aa:
	at = bD
	goto ab
ac:
	m.StepsLeft = d - 1
	bG = Fn2373(m, t, 17997804)
	a = m.M
	d = m.StepsLeft
	au = 1
	bH = m.G1
	if bH == au {
		az = t
		aA = au
		goto f
	}
	N = bG
	goto ad
ae:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if I != 0 {
		goto ah
	}
ai:
	aw = -1
	if av == aw {
		goto aj
	}
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ax
	bL = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	*(*int32)(unsafe.Add(a, uint32(bL+144))) = t
	ay = av
	goto af
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	goto ai
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	*(*int32)(unsafe.Add(a, _consts[16])) = bK
	Y = aw
	goto d
ag:
	m.G0 = L + 16
	aB = Y
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto K
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	b = bZ
	goto M
N:
	m.StepsLeft = d - 1
	Fn3406(m, b)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = b
		w = O
		x = u
		y = 2
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	ad = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b+20))) = ad
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	*(*int64)(unsafe.Add(a, uint32(b+52))) = f
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+84))) = f
	*(*int64)(unsafe.Add(a, uint32(b+92))) = f
	*(*int64)(unsafe.Add(a, uint32(b+100))) = f
	*(*int64)(unsafe.Add(a, uint32(b+116))) = ad
	*(*int64)(unsafe.Add(a, uint32(b+108))) = aH
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = f
	*(*int64)(unsafe.Add(a, uint32(b+72))) = f
	*(*int64)(unsafe.Add(a, uint32(b+124))) = 8589934594
	P = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+136))) = P
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+140))) = ad
	*(*int32)(unsafe.Add(a, uint32(P))) = P
	b3 = *(*int32)(unsafe.Add(a, _consts[61]))
	cm = *(*int64)(unsafe.Add(a, uint32(b3+192)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = cm
	R = b
	aF = P
	aG = u
	goto w
s:
	m.StepsLeft = d - 1
	b5 = Fn2944(m, 160)
	a = m.M
	d = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		v = aa
		w = Q
		x = ab
		y = 3
		goto a
	}
	c = b5
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = g
	ae = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = aI
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2
	ac = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	b8 = *(*int32)(unsafe.Add(a, _consts[61]))
	cn = *(*int64)(unsafe.Add(a, uint32(b8+192)))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cn
	aE = ac
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	m.G0 = A + 16
	m.StepsLeft = d
	return R
y:
	m.StepsLeft = d - 1
	Fn2348(m, e, 11)
	a = m.M
	d = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		v = S
		w = T
		x = U
		y = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, b3, b4, b5, b6, b7, t, b8, b9, ca, cb, cc, cd, ce, e, d int32
	var v, a5, a6, as, at, cf, cg, ch, ci, cj, ck, cl, g, cm, cn, P int32
	var Q, c, co, a7, a8, C, cp, au, D, cq, cr, R, av, f, cs, a9 int32
	var aw, ct, cu, cv, cw, cx, ax, cy, cz, cA, h, ba, bb, cB, cC, cD int32
	var cE, cF, cG, cH, E, cI, cJ, bc, S, y, cK, cL, cM, F, cN, bd int32
	var cO, be, cP, cQ, ay, cR, G, cS, bf, cT, bg, cU, az, cV, T, cW int32
	var cX, cY, bh, cZ, c0, bi, U, bj, c1, c2, c3, bk, c4, V, W, X int32
	var c5, c6, c7, c8, c9, da, aA, db, dc, dd, bl, de, aB, df, dg, dh int32
	var bm, H, Y, di, dj, bn, dk, I, dl, Z, dm, dn, do, i, dp, bo int32
	var w, x, dq, aa, dr, bp, ab, ds, bq, dt, du, br, dv, ac, J, dw int32
	var dx, dy, bs, dz, aC, bt, bu, aD, dA, ad, dB, aE, dC, dD, dE, dF int32
	var dG, z, dH, dI, dJ, dK, dL, dM, aF, aG, aH, ae, bv, bw, dN, dO int32
	var dP, dQ, dR, dS, dT, bx, dU, dV, aI, by, aJ, aK, dW, bz, dX, dY int32
	var bA, dZ, d0, d1, d2, d3, d4, d5, A, d6, d7, d8, bB, d9, bC, bD int32
	var bE, aL, ea, K, af, ag, ah, ai, aj, eb, bF, ec, ed, aM, aN, aO int32
	var ak, aP, aQ, ee, al, ef, eg, eh, ei, ej, am, ek, el, em, en, an int32
	var aR, bG, aS, eo, ep, eq, er, es, et, eu, aT, ev, ew, bH, ao, ex int32
	var bI, ey, ez, ap, eA, aU, eB, aV, eC, eD, aW, aX, aY, eE, eF, bJ int32
	var eG, eH, eI, bK, bL, bM, bN, eJ, eK, eL, eM, eN, eO, aq, eP, eQ int32
	var eR, bO, eS, bP, eT, eU, aZ, eV, a0, eW, eX, eY, eZ, e0, bQ, e1 int32
	var e2, L, bR, e3, e4, e5, e6, e7, e8, e9, a1, fa, fb, bS, N, bT int32
	var fc, fd, bU, fe, ff, fg, fh, a2, fi, bV, fj, fk, bW, bX, fl, fm int32
	var fn, fo, fp, fq, bY, fr, fs, ft, fu, fv, k, l, n, o, p, q int32
	var r, fw, fx, fy, fz, fA, fB, u, fC, fD, fE int32
	var fF, bZ, fG, b0, j, fH, b1, O, a3, b2, ar, a4, s int64
	_ = eF
	B = 0
	b3 = m.G1
	if b3 == 2 {
		goto k
	}
	e = l0
	d = l1
	v = l2
	a5 = B
	a6 = B
	as = B
	at = B
	bZ = 0
l:
	cf = m.G1
	if cf == 2 {
		goto m
	}
	g = B
n:
	cm = m.G1
	if cm == 0 {
		goto o
	}
	Q = a5
	c = a6
	j = bZ
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	R = Q
	av = as
	f = at
r:
	cs = m.G1
	a9 = 0
	if base.B2i32(cs == a9)|base.B2i32(g == a9) != 0 {
		goto s
	}
	aB = R
t:
	df = m.G1
	if df == 0 {
		goto u
	}
	H = aB
	Y = av
v:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	I = v
x:
	dl = m.G1
	if dl == 0 {
		goto y
	}
	Z = Y
z:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	i = H
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	w = I
	x = Z
D:
	dq = m.G1
	if dq == 0 {
		goto E
	}
	aa = e
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	ab = aa
H:
	ds = m.G1
	if ds|ab == 0 {
		goto I
	}
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	b1 = j
K:
	br = ab
	O = b1
L:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	ac = br
	J = d
N:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	bs = ac
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	bt = bs
R:
	bu = bt
	aD = J
	a3 = O
S:
	dA = m.G1
	if dA != 0 {
		goto T
	}
	ad = c + 52
U:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	bC = w
W:
	bD = ad
	bE = aD
	aL = bC
	b2 = a3
X:
	ea = m.G1
	if ea == 0 {
		goto Y
	}
	K = bD
	af = bE
	ag = aL
	ah = i
	ai = x
	aj = f
	ar = b2
d:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
aa:
	ed = m.G1
	if ed == 0 {
		goto ab
	}
	aM = K
	aN = af
	aO = ag
	ak = ah
	aP = ai
	aQ = aj
	a4 = ar
ac:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	bP = aM
ae:
	eT = m.G1
	if eT == 0 {
		goto af
	}
	aZ = bP
ag:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	fv = m.G1
	if fv == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 36
	b7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	fF = *(*int64)(unsafe.Add(a, uint32(t)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = b8
	d = ce
	v = b9
	a5 = cb
	a6 = ca
	as = cc
	at = cd
	bZ = fF
	goto l
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = r
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = s
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 36
	m.StepsLeft = b
	return 0
m:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	g = cl
	goto n
o:
	cn = m.G0
	P = cn + -64
	m.G0 = P
	fG = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = fG
	b0 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = b0
	Q = base.B2i32(e <= 0)
	c = P
	j = b0
	goto p
q:
	if Q != 0 {
		K = e
		af = d
		ag = v
		ah = Q
		ai = as
		aj = at
		ar = j
		goto d
	}
	a7 = 2
	a8 = 1
	if e == a8 {
		goto ak
	}
	C = a7
al:
	if uint32(e) <= uint32(C) {
		goto am
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C<<2+d)))
	au = cp
	D = C + 1
an:
	cq = base.B2i32(D != e)
	if D != e {
		K = e
		af = d
		ag = v
		ah = cq
		ai = D
		aj = au
		ar = j
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	R = cr
	av = D
	f = au
	goto r
ak:
	C = a8
	goto al
am:
	au = a7
	D = C
	goto an
s:
	aw = 0
	ct = m.G1
	if ct == 2 {
		goto ao
	}
	h = R
	ba = aw
	bb = aw
ap:
	cB = m.G1
	if cB == 2 {
		goto aq
	}
	E = aw
ar:
	cI = m.G1
	if cI == 0 {
		goto as
	}
	S = ba
	y = bb
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
	F = S
av:
	cN = m.G1
	if F != 0 {
		goto aw
	}
	bd = 1
ax:
	if bd != 0 {
		goto ay
	}
	G = F
az:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(E == 1) != 0 {
		goto aA
	}
	az = h
aB:
	cV = m.G1
	if cV == 0 {
		goto aC
	}
	T = az
aD:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(E == 2) != 0 {
		goto aE
	}
	bh = T
aF:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
	bi = bh
aH:
	U = bi
	bj = G
aI:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(E == 3) != 0 {
		goto aJ
	}
	bk = U
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	de = m.G1
	if de == 1 {
		k = e
		l = d
		n = v
		o = R
		p = av
		q = f
		s = j
		r = 0
		goto a
	}
	aB = bl
	goto t
ao:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(ax)))
	cz = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	h = cy
	ba = cA
	bb = cz
	goto ap
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = X
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = V
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bl = 0
	goto e
aq:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	E = cH
	goto ar
as:
	cJ = m.G0
	bc = cJ - 16
	m.G0 = bc
	S = base.B2i32(h == 0)
	y = bc
	goto at
au:
	if S != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if cL&31 == 5 {
		U = h
		bj = S
		goto aI
	}
f:
	cM = *(*int32)(unsafe.Add(a, _consts[54]))
	F = cM
	goto av
aw:
	bd = cN
	goto ax
ay:
	cO = m.G1
	be = 0
	if base.B2i32(cO == be)|base.B2i32(E == be) != 0 {
		goto aM
	}
	ay = F
aN:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
aP:
	G = ay
	goto az
aM:
	m.StepsLeft = b - 1
	cP = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		V = h
		W = F
		X = 0
		goto b
	}
	ay = cP
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[54])) = ay
	goto aP
aA:
	bf = 0
	m.StepsLeft = b - 1
	cT = Fn7116(m, h, G, bf, bf, h)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cU = m.G1
	if cU == bg {
		V = h
		W = G
		X = bg
		goto b
	}
	az = cT
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = az
	T = y + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	cX = Fn5960(m, T)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		V = T
		W = G
		X = 2
		goto b
	}
	bh = cX
	goto aF
aG:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bi = c0
	goto aH
aJ:
	m.StepsLeft = b - 1
	c2 = Fn2635(m, U)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		V = U
		W = bj
		X = 3
		goto b
	}
	bk = c2
	goto aK
aL:
	m.G0 = y + 16
	bl = bk
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	dg = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	H = dh
	Y = bm
	goto v
w:
	m.StepsLeft = b - 1
	dj = Fn2811(m, Y, v, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dk = m.G1
	if dk == bn {
		k = e
		l = d
		n = v
		o = H
		p = Y
		q = f
		s = j
		r = bn
		goto a
	}
	I = dj
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = 0
	Z = c + 32
	goto z
A:
	m.StepsLeft = b - 1
	dn = Fn3422(m, I, H, 67108864, 5, Z, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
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
	i = dn
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	bo = 2
	w = bo
	x = base.B2i32(i == bo)
	goto D
E:
	if x != 0 {
		bD = e
		bE = d
		aL = w
		b2 = j
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = base.B2i32(e != 1)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d + 4
	aa = base.B2i32(f == 2)
	goto F
G:
	if aa != 0 {
		bu = aa
		aD = d
		a3 = j
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp
	ab = base.B2i32(f&1 == bp)
	goto H
I:
	bq = f >> 1
	br = bq
	O = base.I64_extend_i32_s(bq)
	goto L
J:
	m.StepsLeft = b - 1
	fH = Fn4281(m, f)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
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
	b1 = fH
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	ac = c + 8
	J = c + 4
	goto N
O:
	m.StepsLeft = b - 1
	dx = Fn2500(m, 2306, ac, J)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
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
	bs = dx
	goto P
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC != 0 {
		aM = aC
		aN = J
		aO = w
		ak = i
		aP = x
		aQ = f
		a4 = O
		goto ac
	}
	bt = aC
	goto R
T:
	ad = bu
	goto U
V:
	aE = 0
	dC = m.G1
	if dC == 2 {
		goto aQ
	}
	aF = 2307
	aG = ad
	aH = 2304
	ae = i
	bv = aE
	bw = aE
aR:
	dN = m.G1
	if dN == 2 {
		goto aS
	}
	bx = aE
aT:
	dU = m.G1
	if dU == 0 {
		goto aU
	}
	aJ = bv
	aK = bw
aV:
	dW = m.G1
	bz = 0
	if base.B2i32(dW == bz)|base.B2i32(bx == bz) != 0 {
		goto aW
	}
	bA = ae
aX:
	dZ = m.G1
	if dZ == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		k = ad
		l = aD
		n = w
		o = i
		p = x
		q = f
		s = a3
		r = 5
		goto a
	}
	bC = bB
	goto W
aQ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 24
	dG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aF = dH
	aG = dI
	aH = dJ
	ae = dK
	bv = dM
	bw = dL
	goto aR
aZ:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aJ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	bB = 0
	goto g
aS:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bx = dT
	goto aT
aU:
	dV = m.G0
	aI = dV - 16
	m.G0 = aI
	by = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = by
	aJ = by
	aK = aI
	goto aV
aW:
	m.StepsLeft = b - 1
	dX = Fn2501(m, aJ, aF, aG, aH, ae)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aZ
	}
	bA = dX
	goto aX
aY:
	m.G0 = aK + 16
	bB = bA
	goto g
Y:
	m.G0 = c - -64
	m.StepsLeft = b
	return aL
Z:
	bF = 1
	m.StepsLeft = b - 1
	Fn6954(m, K, bF, 3)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bF {
		k = K
		l = af
		n = ag
		o = ah
		p = ai
		q = aj
		s = ar
		r = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	al = 0
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	an = ak
	aR = al
	bG = al
	aS = al
a1:
	eo = m.G1
	if eo == 2 {
		goto a2
	}
	aT = al
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	ao = bG
a5:
	ex = m.G1
	bI = 0
	if base.B2i32(ex == bI)|base.B2i32(aT == bI) != 0 {
		goto a6
	}
	ap = an
a7:
	eA = m.G1
	if eA != 0 {
		goto a8
	}
	aU = base.B2i32(ap == 0)
a9:
	eB = m.G1
	if eB == 0 {
		goto ba
	}
	aW = ap
	aX = aU
	aY = aS
bb:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aT == 1) != 0 {
		goto bc
	}
bd:
	eH = m.G1
	if eH == 0 {
		goto be
	}
c:
	eI = m.G1
	if eI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eS = m.G1
	if eS == 1 {
		k = aM
		l = aN
		n = aO
		o = ak
		p = aP
		q = aQ
		s = a4
		r = 7
		goto a
	}
	bP = bO
	goto ae
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(am)))
	el = *(*int32)(unsafe.Add(a, uint32(am)+8))
	em = *(*int32)(unsafe.Add(a, uint32(am)+12))
	en = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = ek
	aR = en
	bG = el
	aS = em
	goto a1
i:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bN
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bM
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bO = 0
	goto h
a2:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aT = eu
	goto a3
a4:
	ew = m.G0
	bH = ew - 16
	m.G0 = bH
	ao = bH
	goto a5
a6:
	m.StepsLeft = b - 1
	ey = Fn3409(m, an)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bK = an
		bL = aR
		bM = aS
		bN = 0
		goto i
	}
	ap = ey
	goto a7
a8:
	aU = aR
	goto a9
ba:
	if aU != 0 {
		goto c
	}
	aV = ap + 16
	eC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eC == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4886(m)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = aV
	aX = eD
	aY = ao + 12
	goto bb
bc:
	m.StepsLeft = b - 1
	eF = Fn4889(m, aX, aY)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eG = m.G1
	if eG == bJ {
		bK = aW
		bL = aX
		bM = aY
		bN = bJ
		goto i
	}
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	goto c
bf:
	m.G0 = ao + 16
	bO = 2
	goto h
af:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = eU
	goto ag
ah:
	a0 = 0
	eW = m.G1
	if eW == 2 {
		goto bg
	}
	L = aZ
	bR = a0
bh:
	e3 = m.G1
	if e3 == 2 {
		goto bi
	}
	a1 = a0
bj:
	fa = m.G1
	if fa == 0 {
		goto bk
	}
	N = bR
	bT = a0
bl:
	fc = m.G1
	if fc == 0 {
		goto bm
	}
bn:
	fd = m.G1
	bU = 0
	if base.B2i32(fd == bU)|base.B2i32(a1 == bU) != 0 {
		goto bo
	}
bp:
	ff = m.G1
	if ff == 0 {
		goto bq
	}
br:
	fg = m.G1
	if fg == 0 {
		goto bs
	}
	a2 = N
bt:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a1 == 1) != 0 {
		goto bu
	}
bv:
	fk = m.G1
	if fk == 0 {
		goto bw
	}
bx:
	fu = m.G1
	if fu == 1 {
		k = aZ
		l = aN
		n = aO
		o = ak
		p = aP
		q = aQ
		s = a4
		r = 8
		goto a
	}
	goto ai
bg:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 8
	e0 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	L = e1
	bR = e2
	goto bh
j:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bX
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = L
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	goto bx
bi:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	a1 = e9
	goto bj
bk:
	fb = m.G0
	bS = fb - 16
	m.G0 = bS
	N = bS
	bT = base.B2i32(4294967287 < uint32(L-9))
	goto bl
bm:
	if bT != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, N)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bW = N
		bX = 0
		goto j
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	fh = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	a2 = fh
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2494(m, a2, L)
	a = m.M
	b = m.StepsLeft
	bV = 1
	fj = m.G1
	if fj == bV {
		bW = a2
		bX = bV
		goto j
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b7, b8, b9, ca, cb, i, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var w, e, B, a7, a8, Z, aa, I, C, cl, cm, cn, co, cp, cq, cr int32
	var f, cs, ct, a9, cu, J, c, cv, aG, ba, cw, bb, aH, bc, cx, aI int32
	var D, K, L, cy, bd, aJ, cz, cA, cB, cC, cD, be, cE, cF, E, bf int32
	var cG, cH, cI, cJ, cK, cL, cM, aK, cN, bg, ab, bh, cO, ac, cP, bi int32
	var cQ, cR, aL, cS, N, bj, cT, cU, aM, cV, cW, bk, cX, bl, cY, bm int32
	var bn, bo, cZ, c0, c1, c2, c3, c4, bp, c5, c6, c7, aN, c8, ad, c9 int32
	var bq, aO, aP, aQ, aR, da, db, ae, dc, br, dd, de, j, aS, af, aT int32
	var d, df, bs, dg, O, aU, dh, aV, P, bt, di, Q, k, ag, x, F int32
	var l, dj, bu, dk, bv, dl, dm, dn, do, dp, bw, dq, dr, g, bx, ds int32
	var dt, du, dv, dw, dx, dy, by, dz, dA, aW, dB, bz, aX, dC, dD, y int32
	var dE, bA, dF, bB, ah, dG, dH, dI, dJ, dK, dL, bC, dM, dN, dO, R int32
	var dP, A, dQ, bD, ai, dR, dS, dT, aY, dU, aj, ak, dV, dW, aZ, dX int32
	var dY, dZ, d0, d1, a0, d2, d3, d4, h, bE, bF, d5, d6, d7, d8, d9 int32
	var ea, eb, S, ec, ed, bG, al, G, ee, ef, eg, T, eh, bH, ei, bI int32
	var ej, ek, a1, el, U, em, bJ, en, bK, eo, a2, ep, am, eq, er, es int32
	var bL, et, eu, bM, an, bN, ev, ew, ex, bO, ey, ao, ap, aq, ez, eA int32
	var eB, eC, eD, eE, a3, eF, eG, eH, bP, eI, a4, eJ, bQ, ar, as, at int32
	var V, W, eK, eL, eM, bR, a5, H, au, eN, bS, bT, a6, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, av, eW, eX, eY, eZ, e0, e1, e2, e3, bU, bV int32
	var e4, e5, bW, e6, e7, e8, e9, fa, fb, bX, fc, fd, fe, ff, fg, bY int32
	var fh, bZ, X, fi, fj, fk, fl, aw, ax, ay, az, fm, fn, fo, b0, b1 int32
	var b2, b3, b4, b5, fp, Y, aA, aB, aC, aD, aE, aF, fq, b6, fr, fs int32
	var n, o, p, q, r, s, t, u, ft, fu, fv, fw, fx, fy, v, fz int32
	var fA, fB int32
	z = 0
	b7 = m.G1
	if b7 == 2 {
		goto o
	}
	w = l0
	e = l1
	B = l2
	a7 = z
	a8 = z
	Z = z
	aa = z
	I = z
	C = z
p:
	cl = m.G1
	if cl == 2 {
		goto q
	}
	f = z
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	J = a7
	c = a8
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	D = J
	K = Z
	L = aa
v:
	cy = m.G1
	bd = 0
	if base.B2i32(cy == bd)|base.B2i32(f == bd) != 0 {
		goto w
	}
	ad = I
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	aO = D
	aP = K
	aQ = L
	aR = ad
z:
	da = m.G1
	if da == 0 {
		goto A
	}
	ae = w
B:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	j = ae
	aS = aO
	af = aP
	aT = aQ
	d = aR
h:
	df = m.G1
	if df == 0 {
		goto F
	}
	Q = j
	k = e
	ag = aS
	x = af
	F = aT
	l = C
G:
	dj = m.G1
	if Q != 0 {
		goto H
	}
	bu = 1
I:
	if bu == 0 {
		aj = Q
		ak = ag
		goto i
	}
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	A = Q
K:
	dQ = m.G1
	if dQ == 0 {
		goto L
	}
	ai = ag
M:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	aY = A
O:
	dU = m.G1
	if dU == 0 {
		b1 = aY
		b2 = k
		b3 = ai
		b4 = x
		b5 = F
		goto P
	}
	aj = aY
	ak = ai
i:
	dV = m.G1
	if dV == 0 {
		goto Q
	}
R:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	a4 = aj
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	ar = a4
	as = k
	at = ak
	V = x
	W = F
V:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	a5 = ar
	H = as
	au = at
Z:
	eN = m.G1
	if eN == 0 {
		goto aa
	}
	a6 = a5
ab:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	bZ = a6
ad:
	X = bZ
j:
	fi = m.G1
	if fi == 0 {
		goto ae
	}
	aw = H
	ax = au
	ay = V
	az = W
af:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	b0 = X
ah:
	b1 = b0
	b2 = aw
	b3 = ax
	b4 = ay
	b5 = az
P:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	Y = b1
	aA = b2
	aB = b3
	aC = b4
	aD = b5
	aE = d
	aF = l
d:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
ak:
	fs = m.G1
	if fs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 36
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = cc
	e = ck
	B = cd
	a7 = ce
	a8 = cf
	Z = cg
	aa = ch
	I = ci
	C = cj
	goto p
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = u
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 36
	m.StepsLeft = b
	return 0
q:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	f = cr
	goto r
s:
	ct = m.G0
	a9 = ct - 48
	m.G0 = a9
	cu = *(*int32)(unsafe.Add(a, uint32(B+12)))
	J = cu
	c = a9
	goto t
u:
	if J != 0 {
		aO = J
		aP = Z
		aQ = aa
		aR = I
		goto z
	}
	if w <= 0 {
		Y = w
		aA = e
		aB = J
		aC = Z
		aD = aa
		aE = I
		aF = C
		goto d
	}
	aG = 2
	ba = *(*int32)(unsafe.Add(a, uint32(w<<(uint(aG)%32)+e-4)))
	cw = m.G0
	bb = 16
	aH = cw - bb
	m.G0 = aH
	bc = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bc
	cx = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	aI = Fn6940(m, cx)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bb
	if aI != 0 {
		D = ba
		K = aG
		L = aI
		goto v
	}
	j = w
	aS = ba
	af = aG
	aT = aI
	d = 2
	goto h
w:
	aJ = 0
	cz = m.G1
	if cz == 2 {
		goto am
	}
	E = D
	bf = aJ
an:
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	aK = aJ
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	ab = bf
	bh = aJ
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	ac = ab
at:
	cP = m.G1
	bi = 0
	if base.B2i32(cP == bi)|base.B2i32(aK == bi) != 0 {
		goto au
	}
	aL = E
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	N = aL
	bj = ac
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	aM = bj
az:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aK == 1) != 0 {
		goto aA
	}
	bl = N
aB:
	cY = m.G1
	if cY == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c8 = m.G1
	if c8 == 1 {
		n = w
		o = e
		p = D
		q = K
		r = L
		s = I
		t = C
		u = 0
		goto a
	}
	ad = aN
	goto x
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(be)))
	cF = *(*int32)(unsafe.Add(a, uint32(be)+4))
	E = cE
	bf = cF
	goto an
k:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bo
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aN = 0
	goto e
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aK = cM
	goto ap
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = bg
	bh = bg & 32768
	goto ar
as:
	if bh != 0 {
		N = E
		bj = ab
		goto ax
	}
	ac = int32(uint32(ab)>>16) & 15
	goto at
au:
	m.StepsLeft = b - 1
	cQ = Fn3097(m, E, ac)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		bm = E
		bn = ac
		bo = 0
		goto k
	}
	aL = cQ
	goto av
aw:
	aN = aL
	goto e
ay:
	cU = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aM = cU
	goto az
aA:
	m.StepsLeft = b - 1
	cW = Fn3097(m, N, aM)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cX = m.G1
	if cX == bk {
		bm = N
		bn = aM
		bo = bk
		goto k
	}
	bl = cW
	goto aB
aC:
	aN = bl
	goto e
y:
	bq = w - 1
	if bq != 0 {
		j = bq
		aS = D
		af = K
		aT = L
		d = ad
		goto h
	}
	Y = 0
	aA = e
	aB = D
	aC = K
	aD = L
	aE = ad
	aF = C
	goto d
A:
	db = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = db
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16862157, 0)
	a = m.M
	b = m.StepsLeft
	br = 1
	dd = m.G1
	if dd == br {
		n = ae
		o = e
		p = aO
		q = aP
		r = aQ
		s = aR
		t = C
		u = br
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bs = 2
	if uint32(bs) <= uint32(j) {
		goto aD
	}
	O = 1
	aU = af
aE:
	if uint32(j) <= uint32(O) {
		aV = bs
		P = O
		goto aF
	}
	dh = *(*int32)(unsafe.Add(a, uint32(O<<2+e)))
	aV = dh
	P = O + 1
aF:
	bt = base.B2i32(P != j)
	if P != j {
		Y = j
		aA = e
		aB = bt
		aC = aU
		aD = P
		aE = d
		aF = aV
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = base.B2i32(2 < uint32(j))
	k = di
	ag = bt
	x = aU
	F = P
	l = aV
	goto G
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(e+4)))
	O = 2
	aU = dg
	goto aE
H:
	bu = dj
	goto I
J:
	bv = 0
	dl = m.G1
	if dl == 2 {
		goto aG
	}
	g = k
	bx = bv
aH:
	ds = m.G1
	if ds == 2 {
		goto aI
	}
	by = bv
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
	aW = bx
aL:
	dB = m.G1
	bz = 0
	if base.B2i32(dB == bz)|base.B2i32(by == bz) != 0 {
		goto aM
	}
	y = g
aN:
	dE = m.G1
	if dE == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dP = m.G1
	if dP == 1 {
		n = Q
		o = k
		p = ag
		q = x
		r = F
		s = d
		t = l
		u = 2
		goto a
	}
	A = R
	goto K
aG:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bw)))
	dr = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	g = dq
	bx = dr
	goto aH
aP:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aX
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = g
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aW
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	R = 0
	goto b
aI:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	by = dy
	goto aJ
aK:
	if g&1 != 0 {
		goto aQ
	}
	if g == 0 {
		goto f
	}
	if g&2 != 0 {
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if dA&31 != 10 {
		goto f
	}
	R = g
	goto b
aQ:
	R = g
	goto b
f:
	aW = 2
	goto aL
aM:
	aX = 0
	m.StepsLeft = b - 1
	dC = Fn7115(m, g, 3345, aX, aX)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aP
	}
	y = dC
	goto aN
aO:
	if y == 10 {
		ah = aW
		goto g
	}
	if y&1 != 0 {
		goto aR
	}
	bA = 2
	if y == 0 {
		ah = bA
		goto g
	}
	if y&2 != 0 {
		ah = bA
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if dF&31 != 10 {
		goto aS
	}
	bB = y
aT:
	ah = bB
g:
	R = ah
	goto b
aR:
	R = y
	goto b
aS:
	bB = 2
	goto aT
L:
	bD = base.B2i32(A == 2)
	if A == 2 {
		aj = A
		ak = bD
		goto i
	}
	ai = bD
	goto M
N:
	m.StepsLeft = b - 1
	dS = Fn3593(m, B, A, x, d)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		n = A
		o = k
		p = ai
		q = x
		r = F
		s = d
		t = l
		u = 3
		goto a
	}
	aY = dS
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	goto R
S:
	aZ = 0
	dX = m.G1
	if dX == 2 {
		goto aU
	}
	h = k
	bE = aZ
	bF = aZ
aV:
	d5 = m.G1
	if d5 == 2 {
		goto aW
	}
	S = aZ
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
	al = bE
	G = bF
aZ:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	T = al
a1:
	eh = m.G1
	if T != 0 {
		goto a2
	}
	bH = 1
a3:
	if bH != 0 {
		goto a4
	}
	U = T
a5:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(S == 1) != 0 {
		goto a6
	}
	a2 = h
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	am = a2
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(S == 2) != 0 {
		goto ba
	}
	bL = am
bb:
	et = m.G1
	if et == 0 {
		goto bc
	}
	bM = bL
bd:
	an = bM
	bN = U
be:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(S == 3) != 0 {
		goto bf
	}
	bO = an
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eI = m.G1
	if eI == 1 {
		n = aj
		o = k
		p = ak
		q = x
		r = F
		s = d
		t = l
		u = 4
		goto a
	}
	a4 = bP
	goto T
aU:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d3 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	h = d2
	bE = d4
	bF = d3
	goto aV
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aq
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ao
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bP = 0
	goto l
aW:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	S = eb
	goto aX
aY:
	ed = m.G0
	bG = ed - 16
	m.G0 = bG
	al = base.B2i32(h == 0)
	G = bG
	goto aZ
a0:
	if al != 0 {
		goto m
	}
	if h&3 != 0 {
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if ef&31 == 5 {
		an = h
		bN = al
		goto be
	}
m:
	eg = *(*int32)(unsafe.Add(a, _consts[54]))
	T = eg
	goto a1
a2:
	bH = eh
	goto a3
a4:
	ei = m.G1
	bI = 0
	if base.B2i32(ei == bI)|base.B2i32(S == bI) != 0 {
		goto bi
	}
	a1 = T
bj:
	el = m.G1
	if el == 0 {
		goto bk
	}
bl:
	U = a1
	goto a5
bi:
	m.StepsLeft = b - 1
	ej = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		ao = h
		ap = T
		aq = 0
		goto c
	}
	a1 = ej
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[54])) = a1
	goto bl
a6:
	bJ = 0
	m.StepsLeft = b - 1
	en = Fn7116(m, h, U, bJ, bJ, h)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eo = m.G1
	if eo == bK {
		ao = h
		ap = U
		aq = bK
		goto c
	}
	a2 = en
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a2
	am = G + 12
	goto a9
ba:
	m.StepsLeft = b - 1
	er = Fn5960(m, am)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ao = am
		ap = U
		aq = 2
		goto c
	}
	bL = er
	goto bb
bc:
	eu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bM = eu
	goto bd
bf:
	m.StepsLeft = b - 1
	ew = Fn2635(m, an)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		ao = an
		ap = bN
		aq = 3
		goto c
	}
	bO = ew
	goto bg
bh:
	m.G0 = G + 16
	bP = bO
	goto l
U:
	bQ = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a4
	ar = c + 40
	as = c + 36
	at = c + 32
	V = c + 12
	W = c + 28
	goto V
W:
	m.StepsLeft = b - 1
	Fn3418(m, ar, as, d, at, W, V)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		n = ar
		o = as
		p = at
		q = V
		r = W
		s = d
		t = l
		u = 5
		goto a
	}
	goto X
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = 438
	H = bR
	au = base.B2i32(bR == 2)
	goto Z
aa:
	if au != 0 {
		X = a5
		goto j
	}
	bS = 0
	bT = base.B2i32(H&1 == bS)
	if bT != bS {
		a6 = bT
		goto ab
	}
	X = H >> 1
	goto j
ac:
	eP = m.G1
	if eP == 2 {
		goto bm
	}
	av = H
bn:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bo
	}
	bU = 0
bp:
	if base.B2i32(eW == 0)|base.B2i32(bU == 0) != 0 {
		goto bq
	}
	bW = av
br:
	e6 = m.G1
	if e6 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fh = m.G1
	if fh == 1 {
		n = a6
		o = H
		p = au
		q = V
		r = W
		s = d
		t = l
		u = 6
		goto a
	}
	bZ = bY
	goto ad
bm:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	av = eV
	goto bn
bt:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bV
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bX
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = av
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + bX
	bY = 0
	goto n
bo:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bU = e3
	goto bp
bq:
	bV = 0
	m.StepsLeft = b - 1
	e4 = Fn4279(m, av, bV)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bt
	}
	bW = e4
	goto br
bs:
	bY = bW
	goto n
ae:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aw = fl
	ax = fj
	ay = c + 12
	az = fk
	goto af
ag:
	m.StepsLeft = b - 1
	fn = Fn3422(m, B, aw, ax, az, ay, X)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		n = X
		o = aw
		p = ax
		q = ay
		r = az
		s = d
		t = l
		u = 7
		goto a
	}
	b0 = fn
	goto ah
ai:
	m.G0 = c + 48
	m.StepsLeft = b
	return B
aj:
	b6 = 1
	m.StepsLeft = b - 1
	Fn6954(m, Y, b6, 3)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == b6 {
		n = Y
		o = aA
		p = aB
		q = aC
		r = aD
		s = aE
		t = aF
		u = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3668(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bo, bp, bq, br, bs, i, bt, bu, bv, bw, bx, by, h, aE, aF int32
	var aG, aH, aI, bz, bA, bB, bC, bD, bE, bF, j, bG, aJ, bH, bI, bJ int32
	var K, L, k, l, n, bK, aK, bL, bM, o, bN, bO, N, v, bP, bQ int32
	var bR, bS, bT, bU, O, bV, bW, bX, bY, e, c, aL, aM, bZ, b0, b1 int32
	var b2, b3, b4, b5, p, b6, aN, g, w, b7, b8, ab, q, b9, aO, ac int32
	var ca, cb, cc, cd, ce, aP, cf, cg, d, aQ, ch, ci, cj, ck, cl, cm int32
	var cn, P, co, x, cp, cq, Q, R, aR, aS, cr, aT, cs, ct, cu, aU int32
	var y, cv, z, cw, aV, cx, cy, aW, cz, cA, ad, cB, cC, cD, ae, af int32
	var ag, cE, cF, cG, cH, cI, cJ, aX, cK, cL, cM, aY, cN, A, cO, cP int32
	var aZ, a0, ah, r, s, cQ, S, ai, aj, cR, a1, cS, cT, a2, cU, a3 int32
	var cV, T, cW, a4, U, ak, a5, a6, a7, a8, a9, V, W, B, X, cX int32
	var C, t, D, E, cY, cZ, c0, al, ba, am, an, c1, c2, Y, c3, c4 int32
	var c5, bb, bc, bd, be, c6, c7, ao, c8, c9, da, F, G, H, I, J int32
	var db, dc, dd, de, df, dg, Z, dh, di, dj, ap, bf, aq, ar, bg, as int32
	var at, bh, bi, dk, au, av, bj, aw, bk, bl, bm, dl, dm, aa, dn, do int32
	var dp, bn, dq, ax, ay, az, aA, aB, aC, aD, dr, ds, dt, du, dv, dw int32
	var u, dx, dy, dz int32
	f = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	h = l0
	aE = f
	aF = f
	aG = f
	aH = f
	aI = f
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	j = f
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	K = aE
	L = aF
	k = aG
	l = aH
	n = aI
n:
	bK = m.G1
	aK = 0
	if base.B2i32(bK == aK)|base.B2i32(j == aK) != 0 {
		goto o
	}
	o = L
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	N = h
	v = K
r:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	au = N
	av = v
	bj = o
	aw = k
	bk = j
	bl = l
	bm = n
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	aa = au
v:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(bk == 2) != 0 {
		goto w
	}
	bn = aa
x:
	dq = m.G1
	if dq == 0 {
		goto y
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
	i = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+20))
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = bt
	aE = by
	aF = bu
	aG = bv
	aH = bw
	aI = bx
	goto j
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aD
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aC
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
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
	j = bF
	goto l
m:
	aJ = h + 4
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aJ
	L = bJ
	k = h + 8
	l = bH
	n = bI
	goto n
o:
	m.StepsLeft = b - 1
	bL = Fn3665(m, L, l, n)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ax = h
		ay = K
		az = L
		aA = k
		aB = l
		aC = n
		aD = 0
		goto b
	}
	o = bL
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	N = h + 16
	v = bO
	goto r
s:
	bQ = m.G1
	if bQ == 2 {
		goto z
	}
	e = v
	c = o
	aL = f
	aM = f
A:
	bZ = m.G1
	if bZ == 2 {
		goto B
	}
	p = f
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	g = aL
	w = aM
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	q = w
G:
	b9 = m.G1
	aO = 0
	if base.B2i32(b9 == aO)|base.B2i32(p == aO) != 0 {
		goto H
	}
	A = e
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	ah = A
	r = g
	s = q
K:
	cQ = m.G1
	if cQ == 0 {
		goto L
	}
	aj = ah
M:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 1) != 0 {
		goto N
	}
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	a2 = aj
Q:
	cU = m.G1
	if cU == 0 {
		goto R
	}
	a7 = a2
	a8 = c
	a9 = r
S:
	V = a7
	W = a8
	B = a9
	X = s
c:
	cX = m.G1
	if cX == 0 {
		ap = N
		bf = v
		aq = o
		ar = k
		bg = j
		as = l
		at = n
		bh = B
		goto g
	}
	C = V
	t = W
	D = B
	E = X
d:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(p == 2) != 0 {
		goto T
	}
U:
	c0 = m.G1
	if c0 == 0 {
		goto V
	}
	al = C
	ba = t
	am = D
	an = E
W:
	c1 = m.G1
	if c1 == 0 {
		goto X
	}
	Y = ba
Y:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(p == 3) != 0 {
		goto Z
	}
aa:
	c5 = m.G1
	if c5 == 0 {
		goto ab
	}
	bb = al
	bc = Y
	bd = am
	be = an
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	ao = bc
ae:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
ag:
	da = m.G1
	if da == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	dk = m.G1
	if dk == bi {
		ax = ap
		ay = bf
		az = aq
		aA = ar
		aB = as
		aC = at
		aD = bi
		goto b
	}
	au = ap
	av = bh
	bj = aq
	aw = ar
	bk = bg
	bl = as
	bm = at
	goto t
z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e = bY
	c = bV
	aL = bW
	aM = bX
	goto A
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = J
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = I
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	ap = N
	bf = v
	aq = o
	ar = k
	bg = j
	as = l
	at = n
	bh = 0
	goto g
B:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	p = b5
	goto C
D:
	aN = 0
	g = aN
	w = base.B2i32(e == aN)
	goto E
F:
	if w != 0 {
		V = e
		W = c
		B = g
		X = w
		goto c
	}
	if e&3 != 0 {
		V = e
		W = c
		B = g
		X = w
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ab = b8 & 8
	if ab != 0 {
		V = e
		W = c
		B = g
		X = ab
		goto c
	}
	q = ab
	goto G
H:
	ac = 0
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	d = e
	aQ = ac
aj:
	ch = m.G1
	if ch == 2 {
		goto ak
	}
	P = ac
al:
	co = m.G1
	if co != 0 {
		goto am
	}
	x = base.B2i32(d == 0)
an:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto ao
	}
	if x != 0 {
		z = x
		goto e
	}
	if d&3 != 0 {
		z = x
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&2048 != 0 {
		z = Q
		goto e
	}
	R = Q
	aR = base.B2i32(Q&16415 != 16389)
ap:
	if aR != 0 {
		goto aq
	}
	aS = 1
ar:
	if aS != 0 {
		goto as
	}
	y = R
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	z = y
e:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(P == 1) != 0 {
		goto av
	}
aw:
	cy = m.G1
	if cy == 0 {
		goto ax
	}
	aW = z
ay:
	cz = m.G1
	if cz == 0 {
		goto az
	}
	ad = d
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(P == 2) != 0 {
		goto aB
	}
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = m.G1
	if cN == 1 {
		F = e
		G = c
		H = g
		I = q
		J = 0
		goto a
	}
	A = aY
	goto I
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	cg = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d = cf
	aQ = cg
	goto aj
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ag
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ae
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aY = 0
	goto h
ak:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto al
am:
	x = aQ
	goto an
ao:
	R = x
	aR = ac
	goto ap
aq:
	aS = cp
	goto ar
as:
	cr = m.G1
	aT = 0
	if base.B2i32(cr == aT)|base.B2i32(P == aT) != 0 {
		goto aE
	}
aF:
	ct = m.G1
	if ct != 0 {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = cu
aH:
	y = aU
	goto at
aE:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		ae = d
		af = R
		ag = 0
		goto f
	}
	goto aF
aG:
	aU = R
	goto aH
au:
	if y&524288 != 0 {
		aW = y
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y | 524288
	aY = d
	goto h
av:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cx = m.G1
	if cx == aV {
		ae = d
		af = z
		ag = aV
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cA = *(*int32)(unsafe.Add(a, _consts[65]))
	ad = cA
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16845755, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ae = ad
		af = aW
		ag = 2
		goto f
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if c == 0 {
		C = A
		t = c
		D = g
		E = q
		goto d
	}
	if c&3 != 0 {
		C = A
		t = c
		D = g
		E = q
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP&31 != 12 {
		C = A
		t = c
		D = g
		E = q
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	ah = a0
	r = aZ
	s = a0
	goto K
L:
	S = ah
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17892528 {
		a2 = S
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ai != 0 {
		S = ai
		goto aI
	}
	aj = ai
	goto M
N:
	m.StepsLeft = b - 1
	Fn2371(m, s, 17892528)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cS = m.G1
	if cS == a1 {
		F = aj
		G = c
		H = r
		I = s
		J = a1
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a3 = c + 20
	if r&1 == 0 {
		goto aJ
	}
	T = a3
aK:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	a4 = cW & 2
	if a4 != 0 {
		al = T
		ba = a4
		am = r
		an = s
		goto W
	}
	U = T + 16
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if ak == -1 {
		bb = U
		bc = ak
		bd = r
		be = s
		goto ac
	}
	a5 = 1
	a6 = ak + a5
	*(*int32)(unsafe.Add(a, uint32(U))) = a6
	a7 = U
	a8 = a6
	a9 = a5
	goto S
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	T = cV
	goto aK
T:
	m.StepsLeft = b - 1
	Fn2372(m, t, 16819401)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		F = C
		G = t
		H = D
		I = E
		J = 2
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	c2 = *(*int32)(unsafe.Add(a, _consts[66]))
	Y = c2
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16949004, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		F = al
		G = Y
		H = am
		I = an
		J = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c7 = *(*int32)(unsafe.Add(a, _consts[67]))
	ao = c7
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16948975, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		F = bb
		G = ao
		H = bd
		I = be
		J = 4
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(av)
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	aa = dm
	goto v
w:
	m.StepsLeft = b - 1
	do = Fn7129(m, aa)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ax = aa
		ay = av
		az = bj
		aA = aw
		aB = bl
		aC = bm
		aD = 2
		goto b
	}
	bn = do
	goto x
y:
	m.StepsLeft = b
	return bn
}
func Fn3738(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aR, aS, aT, aU, aV, o, aW, aX, aY, aZ, a0, a1, a2, c, A int32
	var ar, f, B, as, h, a3, a4, a5, a6, a7, a8, a9, i, ba, bb, at int32
	var x, j, bc, bd, au, av, W, I, g, be, J, X, Y, bf, aw, bg int32
	var bh, ax, bi, ay, bj, az, K, k, C, bk, bl, aA, bm, L, bn, bo int32
	var bp, aB, bq, aC, d, y, l, br, bs, bt, e, bu, bv, aD, aE, Z int32
	var N, O, bw, P, aa, ab, bx, by, bz, aF, bA, aG, bB, aH, aI, aJ int32
	var aK, Q, R, S, bC, T, bD, aL, bE, bF, aM, bG, bH, aN, bI, bJ int32
	var ac, ad, ae, af, aO, bK, bL, ag, aP, z, D, E, F, G, H, bM int32
	var bN, bO, aQ, ah, ai, aj, ak, al, bP, bQ, U, bR, bS, bT, am, an int32
	var ao, V, ap, aq, bU, bV, bW, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, w, b3, b4, b5 int32
	n = 0
	aR = m.G1
	if aR == 2 {
		goto e
	}
	c = l0
	A = n
	ar = n
	f = n
	B = n
	as = n
	h = n
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	i = n
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	x = ar
	j = as
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	W = A
	I = x
	g = B
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	Y = W
n:
	bf = m.G1
	aw = 0
	if base.B2i32(bf == aw)|base.B2i32(i == aw) != 0 {
		goto o
	}
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	ax = Y
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	K = c
	k = ax
	C = I
t:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	L = K
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	d = L
	y = C
	l = h
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	e = f
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	Z = k
	N = y
	O = g
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	ab = Z
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bz = m.G1
	if bz == 0 {
		goto G
	}
	aF = ab
H:
	bA = m.G1
	if bA == 0 {
		goto I
	}
	z = d
	D = aF
	E = N
	F = e
	G = O
	H = l
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	aQ = z
	ah = D
	ai = E
	aj = F
	ak = G
	al = H
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	U = aQ
O:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
Q:
	bT = m.G1
	if bT == 0 {
		goto R
	}
	am = U
	an = ah
	ao = ai
	V = aj
	ap = ak
	aq = al
c:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
T:
	bW = m.G1
	if bW == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c = aW
	A = aX
	ar = aY
	f = a2
	B = aZ
	as = a0
	h = a1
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
	w = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 28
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
	i = a9
	goto h
i:
	bb = m.G0
	at = bb - 16
	m.G0 = at
	x = base.B2i32(c == 0)
	j = at
	goto j
k:
	if x != 0 {
		z = c
		D = A
		E = x
		F = f
		G = B
		H = h
		goto b
	}
	if c&3 != 0 {
		z = c
		D = A
		E = x
		F = f
		G = B
		H = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		z = c
		D = A
		E = x
		F = f
		G = B
		H = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	W = av
	I = av
	g = au
	goto l
m:
	J = W
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17892528 {
		ax = J
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if X != 0 {
		J = X
		goto V
	}
	Y = X
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, I, 17892528)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = c
		q = Y
		r = I
		s = f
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
	ay = c + 20
	if g&1 == 0 {
		goto W
	}
	az = ay
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	K = az
	k = j + 12
	C = j + 8
	goto t
W:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bj
	goto X
u:
	m.StepsLeft = b - 1
	bl = Fn3677(m, K, k, C)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bm = m.G1
	if bm == aA {
		p = K
		q = k
		r = C
		s = f
		t = g
		u = h
		v = aA
		goto a
	}
	L = bl
	goto v
w:
	bo = base.B2i32(L == 0)
	if L == 0 {
		aQ = bo
		ah = k
		ai = C
		aj = f
		ak = g
		al = h
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(aB) < uint32(bq) {
		goto Y
	}
	aC = 4
Z:
	d = aB
	y = aC
	l = bp
	goto x
Y:
	aC = 2
	goto Z
y:
	m.StepsLeft = b - 1
	bs = Fn3672(m, 0, d, y)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = d
		q = k
		r = y
		s = f
		t = g
		u = l
		v = 2
		goto a
	}
	e = bs
	goto z
A:
	if e&3 != 0 {
		am = d
		an = k
		ao = y
		V = e
		ap = g
		aq = l
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv&31 != 12 {
		am = d
		an = k
		ao = y
		V = e
		ap = g
		aq = l
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aE = aD & -2
	Z = aE
	N = aE
	O = aD
	goto B
C:
	P = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 17892528 {
		aF = P
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aa != 0 {
		P = aa
		goto aa
	}
	ab = aa
	goto D
E:
	m.StepsLeft = b - 1
	Fn2371(m, N, 17892528)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = d
		q = ab
		r = N
		s = e
		t = O
		u = l
		v = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = e + 20
	if O&1 == 0 {
		goto ab
	}
	aH = aG
ac:
	if d == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = d & 3
	aK = 0
	if 4 <= uint32(d) {
		goto ad
	}
	ad = aK
ae:
	ae = ad + l
	af = ad + aI
	aO = aJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bL = bK ^ -1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bL)
	ag = 1
	aP = aO - ag
	if aP != 0 {
		ae = ae + ag
		af = af + ag
		aO = aP
		goto af
	}
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bB
	goto ac
ad:
	Q = aK
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + aI
	S = Q + l
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = -1
	bD = bC ^ T
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bD)
	aL = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S+aL))))
	bF = bE ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aL))) = uint8(bF)
	aM = 2
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S+aM))))
	bH = bG ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aM))) = uint8(bH)
	aN = 3
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S+aN))))
	bJ = bI ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aN))) = uint8(bJ)
	ac = Q + 4
	if d&-4 != ac {
		Q = ac
		goto ag
	}
	if aJ == 0 {
		goto d
	}
	ad = ac
	goto ae
J:
	m.StepsLeft = b - 1
	Fn2372(m, z, 16819401)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = z
		q = D
		r = E
		s = F
		t = G
		u = H
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bQ = *(*int32)(unsafe.Add(a, _consts[69]))
	U = bQ
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16950256, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		p = U
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn2372(m, V, 16819401)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		p = am
		q = an
		r = ao
		s = V
		t = ap
		u = aq
		v = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, aS, aT, aU, d int32
	var n, g, k, c, X, Y, Z, aV, aW, aX, aY, aZ, a0, a1, r, a2 int32
	var a3, aa, ab, a4, a5, ac, D, ad, ae, af, ag, a6, a7, ah, a8, a9 int32
	var E, ai, s, aj, ba, t, ak, h, e, bb, al, bc, F, am, bd, G int32
	var be, u, bf, bg, an, bh, H, o, v, p, bi, ao, bj, bk, I, bl int32
	var i, w, x, bm, bn, ap, bo, J, y, z, bp, bq, aq, br, ar, K int32
	var q, as, bs, L, at, N, O, bt, P, au, av, aw, bu, bv, ax, bw int32
	var bx, A, B, ay, az, aA, by, bz, aB, aC, aD, Q, bA, bB, bC, R int32
	var aE, aF, aG, bD, bE, bF, S, T, U, V, W, bG, bH, bI, bJ, bK int32
	var bL, j, bM, bN, bO int32
	var C, aH int64
	l = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	d = l0
	n = l1
	g = l2
	k = l3
	c = l4
	X = l
	Y = l
	Z = l
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	r = l
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	t = X
	ak = l
	h = Y
	e = Z
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	o = g
	v = t
	p = h
m:
	bi = m.G1
	ao = 0
	if base.B2i32(bi == ao)|base.B2i32(r == ao) != 0 {
		goto n
	}
	I = v
o:
	bl = m.G1
	if bl == 0 {
		K = o
		q = I
		as = p
		goto p
	}
	i = o
	w = I
	x = p
a:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	y = w
	z = x
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	ar = y
t:
	K = i
	q = ar
	as = z
p:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	N = n
	O = as
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	R = N
	aE = K
	aF = q
	aG = O
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(r == 2) != 0 {
		goto y
	}
c:
	bF = m.G1
	if bF == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d = aN
	n = aO
	g = aP
	k = aQ
	c = aR
	X = aS
	Y = aT
	Z = aU
	goto g
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 32
	m.StepsLeft = b
	return
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	r = a1
	goto i
j:
	a3 = m.G0
	aa = a3 - 32
	m.G0 = aa
	if c == 0 {
		s = d
		goto d
	}
	if c&1 != 0 {
		goto B
	}
	D = d
	ad = c
C:
	if c == 1 {
		s = D
		goto d
	}
	ae = D
	af = ad
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(ae+ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+104)))
	ah = *(*int32)(unsafe.Add(a, uint32(a7+ag)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+86))))
	if a8&32 != 0 {
		goto E
	}
	E = 0
F:
	ai = af - 2
	if ai != 0 {
		ae = E
		af = ai
		goto D
	}
	s = E
d:
	aj = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj+86))))
	t = s
	ak = base.B2i32(ba&32 == 0)
	h = aj
	e = aa
	goto k
B:
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86))))
	if a4&32 != 0 {
		goto G
	}
	ac = 0
H:
	D = ac
	ad = c - 1
	goto C
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+104)))
	ac = a5
	goto H
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+104)))
	E = a9
	goto F
l:
	if ak == 0 {
		goto I
	}
J:
	C = *(*int64)(unsafe.Add(a, uint32(h+16)))
	F = base.I32_wrap_i64(C)
	aH = C & 1
	if aH == 0 {
		goto K
	}
	am = h + 17
L:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bd&64 == 0 {
		i = g
		w = F
		x = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aH == 0 {
		goto M
	}
	if C&16384 == 0 {
		u = 0
		goto e
	}
	u = base.I32_wrap_i64(int64(uint64(C)>>40))&255 - 1
e:
	bf = base.B2i32(G-u != k)
	if G-u != k {
		i = g
		w = bf
		x = G
		goto a
	}
	if g != 0 {
		goto N
	}
	an = -1
O:
	bh = *(*int32)(unsafe.Add(a, uint32(g+20)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c<<(uint(H)%32) | H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k<<(uint(H)%32) + 5
	o = e + 16
	v = an
	p = bh
	goto m
I:
	al = *(*int32)(unsafe.Add(a, uint32(h+108)))
	bc = base.B2i32(t != al)
	if t != al {
		i = g
		w = bc
		x = h
		goto a
	}
	goto J
K:
	am = F
	goto L
M:
	be = *(*int32)(unsafe.Add(a, uint32(F+20)))
	u = be
	goto e
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	an = bg >> 15
	goto O
n:
	m.StepsLeft = b - 1
	bj = Fn3770(m, d, v, p, 30, 2, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		S = n
		T = o
		U = v
		V = p
		W = 0
		goto b
	}
	I = bj
	goto o
q:
	if i != 0 {
		goto P
	}
	ap = -1
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(i+20)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c<<(uint(J)%32) | J
	*(*int32)(unsafe.Add(a, uint32(e))) = k<<(uint(J)%32) + 5
	y = ap
	z = bo
	goto r
P:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = bn >> 15
	goto Q
s:
	m.StepsLeft = b - 1
	bq = Fn3770(m, d, y, z, 28, 2, e)
	a = m.M
	b = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		S = n
		T = i
		U = y
		V = z
		W = aq
		goto b
	}
	ar = bq
	goto t
u:
	L = n + 12
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = at
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(at+4))) = q
	N = base.B2i32(c <= 0)
	O = L
	goto v
w:
	if N != 0 {
		goto c
	}
	if c != 1 {
		goto R
	}
	ay = K
	az = d
	aA = O
S:
	by = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+104)))
	aB = ay
	aC = bz
	aD = aA
T:
	Q = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(bA+(bB-k)<<2)))
	R = bC
	aE = aB
	aF = Q
	aG = aD
	goto x
R:
	P = c & 1
	au = d
	av = c & 2147483646
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	bu = *(*int32)(unsafe.Add(a, uint32(au+aw)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+104)))
	ax = *(*int32)(unsafe.Add(a, uint32(bv+aw)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax+86))))
	if bw&32 != 0 {
		goto V
	}
	A = 0
W:
	B = av - 2
	if B != 0 {
		au = A
		av = B
		goto U
	}
	if P == 0 {
		aB = P
		aC = A
		aD = B
		goto T
	}
	ay = P
	az = A
	aA = B
	goto S
V:
	bx = *(*int32)(unsafe.Add(a, uint32(ax+104)))
	A = bx
	goto W
y:
	m.StepsLeft = b - 1
	Fn3780(m, d, c, R)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		S = R
		T = aE
		U = aF
		V = aG
		W = 2
		goto b
	}
	goto c
z:
	m.G0 = e + 32
	goto A
}
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bq, br, bs, bt, bu, d, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, h, c, aI, n, o, p, aJ, aK, aL, aM, bF, bG, bH, bI, bJ int32
	var bK, bL, i, bM, aN, aO, aP, B, j, af, ag, ah, bN, aQ, aR, w int32
	var x, k, bO, C, aS, aT, bP, bQ, Q, D, bR, aU, aV, bS, bT, R int32
	var bU, aW, ai, aX, aY, bV, E, aZ, a0, bW, F, a1, bX, S, bY, bZ int32
	var aj, ak, a2, a3, al, am, an, b0, ao, b1, b2, ap, b3, G, a4, H int32
	var T, b4, b5, U, b6, b7, b8, V, b9, ca, cb, I, a5, J, W, cc int32
	var cd, X, ce, cf, cg, Y, ch, ci, cj, Z, aq, ck, cl, cm, ar, cn int32
	var as, y, K, at, co, au, cp, cq, cr, cs, ct, a6, cu, cv, a7, a8 int32
	var cw, cx, cy, cz, cA, cB, cC, a9, cD, cE, ba, cF, bb, aa, L, cG int32
	var cH, bc, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, bd, cR, cS, cT, be int32
	var cU, av, cV, aw, cW, z, cX, cY, cZ, c0, c1, f, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, N, ab, ax, O, bf, bg, bh, bi, bj, db, dc int32
	var dd, de, df, dg, dh, ac, di, dj, ay, bk, dk, az, dl, bl, aA, aB int32
	var ad, aC, aD, dm, bm, bn, dn, do, l, dp, dq, ae, dr, ds, bo, dt int32
	var du, dv, dw, dx, dy, dz, aE, aF, aG, dA, dB, dC, dD, dE, dF, g int32
	var dG, dH, dI, dJ, aH, dK, bp, P, dL, q, r, s, t, u, v, dM int32
	var dN, dO, dP, dQ, dR, e, dS, dT, dU int32
	A = 0
	bq = m.G1
	if bq == 2 {
		goto j
	}
	h = l0
	c = l1
	aI = l2
	n = l3
	o = l4
	p = l5
	aJ = A
	aK = A
	aL = A
	aM = A
k:
	bF = m.G1
	if bF == 2 {
		goto l
	}
	i = A
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	aP = aJ
	B = aL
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
	bN = m.G1
	if bN == 0 {
		goto p
	}
	w = af
	x = ag
	k = ah
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
s:
	C = j
	aS = w
	aT = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = m.G1
	if bP == 0 {
		goto u
	}
	Q = aS
	D = aT
v:
	bR = m.G1
	aU = 0
	if base.B2i32(bR == aU)|base.B2i32(i == aU) != 0 {
		goto w
	}
	R = Q
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	aX = C
	aY = R
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	E = aX
	aZ = aY
	a0 = D
B:
	bW = m.G1
	if bW == 0 {
		goto C
	}
	al = aZ
	am = a0
	an = k
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	ap = am
F:
	b3 = m.G1
	if b3 == 0 {
		P = ap
		goto b
	}
	G = E
	a4 = al
	H = ap
	T = an
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	U = a4
I:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	V = U
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	I = G
	a5 = V
	J = H
	W = T
M:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	X = a5
O:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	Y = X
Q:
	ch = m.G1
	if ch == 0 {
		goto R
	}
	Z = I
	aq = Y
S:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	ar = J
U:
	cn = m.G1
	if cn == 0 {
		P = ar
		goto b
	}
	as = Z
	y = aq
	K = ar
	at = W
V:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	av = c
X:
	cV = m.G1
	if cV == 0 {
		goto Y
	}
	aw = av
Z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	aH = K
g:
	dK = m.G1
	if dK != 0 {
		goto ac
	}
	bp = 0
ad:
	P = bp
b:
	dL = m.G1
	if dL == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 40
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bv
	c = bE
	aI = bw
	n = bx
	o = by
	p = bz
	aJ = bA
	aK = bB
	aL = bC
	aM = bD
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = v
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 40
	m.StepsLeft = b
	return 0
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	i = bL
	goto m
n:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	aP = aN
	B = aO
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
		y = w
		K = x
		at = k
		goto V
	case 33:
		G = j
		a4 = w
		H = x
		T = k
		goto G
	case 34:
		I = j
		a5 = w
		J = x
		W = k
		goto M
	case 35:
		E = j
		aZ = w
		a0 = x
		goto B
	}
	goto s
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(C+24)))
	Q = bQ
	D = 0
	goto v
w:
	aV = 0
	m.StepsLeft = b - 1
	bS = Fn3900(m, h, c, Q, n, o, p, aV)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = c
		r = C
		s = Q
		t = D
		u = k
		v = aV
		goto a
	}
	R = bS
	goto x
y:
	aW = base.B2i32(R == 0)
	if R == 0 {
		P = D
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if ai != 0 {
		C = ai
		aS = aW
		aT = D
		goto t
	}
	aX = ai
	aY = aW
	goto z
A:
	P = 1
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(E+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	bX = base.B2i32(a1&32512 != 11008)
	if a1&32512 != 11008 {
		a2 = bX
		a3 = k
		goto af
	}
	S = F
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S+24)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aj = int32(uint32(bZ)>>8)&127 - 59
	switch aj {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 52:
		goto ah
	default:
		a2 = S
		a3 = aj
	}
af:
	al = F
	am = a2
	an = a3
	goto D
ai:
	j = F
	af = F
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
	b1 = Fn3900(m, h, c, E, n, o, p, ao)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == ao {
		q = c
		r = E
		s = al
		t = am
		u = an
		v = ao
		goto a
	}
	ap = b1
	goto F
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(G+24)))
	U = b5
	goto I
J:
	m.StepsLeft = b - 1
	b7 = Fn3879(m, h, c, U, n, o, p)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		q = c
		r = G
		s = U
		t = H
		u = T
		v = 2
		goto a
	}
	V = b7
	goto K
L:
	ca = base.B2i32(V == 0)
	if V == 0 {
		aH = H
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G+28)))
	j = cb
	af = ca
	ag = H
	ah = T
	goto f
N:
	cd = *(*int32)(unsafe.Add(a, uint32(I+24)))
	X = cd
	goto O
P:
	m.StepsLeft = b - 1
	cf = Fn3879(m, h, c, X, n, o, p)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		q = c
		r = I
		s = X
		t = J
		u = W
		v = 3
		goto a
	}
	Y = cf
	goto Q
R:
	ci = base.B2i32(Y == 0)
	if Y == 0 {
		aH = J
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I+28)))
	Z = cj
	aq = ci
	goto S
T:
	m.StepsLeft = b - 1
	cl = Fn3900(m, h, c, Z, n, o, p, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		q = c
		r = Z
		s = aq
		t = J
		u = W
		v = 4
		goto a
	}
	ar = cl
	goto U
W:
	au = 0
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	a7 = au
	a8 = au
ak:
	cw = m.G1
	if cw == 2 {
		goto al
	}
	a9 = au
am:
	cD = m.G1
	if cD == 0 {
		goto an
	}
	aa = a7
	L = a8
ao:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
aq:
	cH = m.G1
	bc = 0
	if base.B2i32(cH == bc)|base.B2i32(a9 == bc) != 0 {
		goto ar
	}
as:
	cJ = m.G1
	if cJ == 0 {
		goto at
	}
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = m.G1
	if cU == 1 {
		q = c
		r = as
		s = y
		t = K
		u = at
		v = 5
		goto a
	}
	av = be
	goto X
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	cv = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = cv
	a8 = cu
	goto ak
aw:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = L
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = aa
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	be = 0
	goto h
al:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a9 = cC
	goto am
an:
	cE = m.G0
	ba = cE - 16
	m.G0 = ba
	if uint32(y) <= 111 {
		goto ax
	}
	bb = 0
ay:
	aa = bb
	L = ba
	goto ao
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[70])))
	bb = cF
	goto ay
ap:
	if aa != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = y
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, L)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aw
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = L + 16
	be = aa
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	aw = K >> 15
	goto Z
aa:
	z = 0
	cX = m.G1
	if cX == 2 {
		goto az
	}
	N = h
	ab = aw
	ax = 16932578
	O = B
	bf = z
	bg = z
	bh = z
	bi = z
	bj = z
aA:
	db = m.G1
	if db == 2 {
		goto aB
	}
	ac = z
aC:
	di = m.G1
	if di == 0 {
		goto aD
	}
	aA = bf
	aB = bg
	ad = bh
	aC = bi
	aD = bj
aE:
	dm = m.G1
	bm = 0
	if base.B2i32(dm == bm)|base.B2i32(ac == bm) != 0 {
		goto aF
	}
	l = O
aG:
	dp = m.G1
	if dp == 0 {
		goto aH
	}
	ae = ab
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
aK:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(ac == 1) != 0 {
		goto aL
	}
c:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ac == 2) != 0 {
		goto aM
	}
aN:
	dw = m.G1
	if dw == 0 {
		goto d
	}
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
d:
	dz = m.G1
	if dz == 0 {
		goto aQ
	}
i:
	dJ = m.G1
	if dJ == 1 {
		q = aw
		r = as
		s = y
		t = K
		u = at
		v = 6
		goto a
	}
	goto ab
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 36
	c1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = c2
	ab = da
	ax = c3
	O = c4
	bf = c5
	bg = c6
	bh = c7
	bi = c8
	bj = c9
	goto aA
e:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aG
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aD
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 36
	goto i
aB:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	ac = dh
	goto aC
aD:
	dj = m.G0
	ay = dj - 16
	m.G0 = ay
	bk = N + 8
	dk = *(*int32)(unsafe.Add(a, uint32(bk)))
	az = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.StepsLeft = b - 1
	dl = Fn4020(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = O
	if az != 6 {
		goto aR
	}
	bl = 0
aS:
	aA = az
	aB = ay
	ad = bk
	aC = bl
	aD = dl
	goto aE
aR:
	bl = az
	goto aS
aF:
	bn = 0
	m.StepsLeft = b - 1
	dn = Fn2344(m, aC, aD, ab, -1, bn, ax, O)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		aE = ab
		aF = O
		aG = bn
		goto e
	}
	l = dn
	goto aG
aH:
	switch aA {
	case 0:
		goto aO
	default:
		goto d
	case 2:
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = l
	ae = base.B2i32(l == 0)
	goto aI
aJ:
	if ae != 0 {
		goto c
	}
	if l&3 != 0 {
		goto c
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2819(m, N, l)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dt = m.G1
	if dt == bo {
		aE = ae
		aF = l
		aG = bo
		goto e
	}
	goto c
aM:
	m.StepsLeft = b - 1
	Fn2513(m, l)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aE = ae
		aF = l
		aG = 2
		goto e
	}
	goto aN
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 6
	goto d
aQ:
	m.G0 = aB + 16
	goto i
ac:
	bp = aH
	goto ad
ae:
	m.G0 = B + 16
	m.StepsLeft = b
	return P
}
func Fn3923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, S, l, ad, ae, af, ag, ah, ai, T, U, V, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, i, aj, c, W, ak, al, am, r, s int32
	var j, X, a4, an, ao, a5, a6, y, z, Y, A, e, B, C, a7, ap int32
	var a8, a9, aq, ba, Z, bb, ar, t, u, v, p, as, at, au, w, bc int32
	var bd, be, bf, bg, av, bh, D, n, o, bi, bj, aw, bk, aa, bl, ab int32
	var bm, ax, bn, E, bo, bp, bq, ay, f, az, br, aA, aB, aC, x, k int32
	var ac, bs, bt, bu, F, G, H, bv, bw, bx, aD, by, aE, bz, I, J int32
	var K, L, N, O, P, Q, R, bA, bB, bC, bD, bE, bF, g, bG, bH int32
	var bI int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	S = l0
	l = l1
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	T = h
	U = h
	V = h
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	q = h
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	y = S
	z = ad
	Y = ae
	A = af
	e = ag
	B = ah
	C = ai
j:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(q == ap) != 0 {
		goto k
	}
	aq = y
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	Z = base.B2i32(B <= 0)
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	ar = Z
	t = T
	u = U
	v = V
p:
	p = ar
	as = z
	at = Y
	au = A
	w = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto r
	}
	D = as
	n = at
	o = au
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	aa = D
u:
	bl = m.G1
	if bl != 0 {
		goto v
	}
	ab = base.B2i32(aa == 0)
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	E = ab
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	ay = o
A:
	f = E
	az = ay
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	F = f
	G = n
	H = az
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aD = F
F:
	by = m.G1
	if by == 0 {
		goto G
	}
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aK
	l = aU
	ad = aL
	ae = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	T = aR
	U = aS
	V = aT
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = R
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 44
	m.StepsLeft = b
	return
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = a1
	goto h
i:
	a3 = m.G0
	i = a3 - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&8192 != 0 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if 128 <= uint32(c) {
		goto K
	}
	W = c
L:
	r = W
	s = W
	j = 0
b:
	X = 1
	a4 = (r<<(uint(X)%32) | X) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i-j+19))) = uint8(a4)
	an = j ^ -1
	ao = S + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	z = j + X
	Y = an
	A = an + i + 20
	e = i
	B = s
	C = ao
	goto j
K:
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(c)
	ak = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		r = ak
		s = c
		j = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ak)
	al = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		r = al
		s = c
		j = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(al)
	am = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		r = am
		s = c
		j = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(am)
	r = 0
	s = c
	j = 4
	goto b
J:
	W = int32(uint32(aj)>>15) & 127
	goto L
k:
	m.StepsLeft = b - 1
	a8 = Fn5919(m, y, A, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		I = y
		J = z
		K = Y
		L = A
		N = B
		O = T
		P = U
		Q = V
		R = 0
		goto a
	}
	aq = a8
	goto l
m:
	Z = aq
	goto n
o:
	if Z != 0 {
		goto d
	}
	ar = 0
	t = l + 12
	u = e + 32
	v = l + 20
	goto p
r:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bf&32 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bg
N:
	bh = *(*int32)(unsafe.Add(a, uint32(av+p)))
	D = e + 20
	n = be
	o = bh
	goto s
M:
	av = t
	goto N
t:
	m.StepsLeft = b - 1
	bj = Fn5818(m, n, o, D)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bk = m.G1
	if bk == aw {
		I = p
		J = D
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = aw
		goto a
	}
	aa = bj
	goto u
v:
	ab = aa
	goto w
x:
	if ab == 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	E = bn
	goto y
O:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ax {
		f = ax
		az = o
		goto B
	}
	goto P
z:
	m.StepsLeft = b - 1
	bp = Fn5821(m, n, o, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		I = p
		J = E
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = 2
		goto a
	}
	ay = bp
	goto A
C:
	if uint32(f) < 128 {
		x = f
		k = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(f)
	aA = int32(uint32(f) >> 8)
	if uint32(f) < 16384 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(aA)
	aB = int32(uint32(f) >> 16)
	if uint32(f) < 2097152 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aB)
	aC = int32(uint32(f) >> 24)
	if uint32(f) < 268435456 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aC)
	x = 0
	k = 4
c:
	ac = 1
	bs = (x<<(uint(ac)%32) | ac) << (uint(k) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e-k+31))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	G = k + ac
	H = u + (k ^ -1)
	goto D
Q:
	x = aA
	k = 1
	goto c
R:
	x = aB
	k = 2
	goto c
S:
	x = aC
	k = 3
	goto c
E:
	m.StepsLeft = b - 1
	bw = Fn5919(m, F, H, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		I = p
		J = F
		K = G
		L = H
		N = w
		O = t
		P = u
		Q = v
		R = 3
		goto a
	}
	aD = bw
	goto F
G:
	aE = w - 1
	if aE != 0 {
		p = p + 4
		as = aD
		at = G
		au = H
		w = aE
		goto q
	}
	goto d
H:
	m.G0 = e + 32
	goto I
}
func Fn3963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bb, bc, bd, be, bf, d, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, j, l, G, y, z, A, H, aD, aE, n, br, bs, bt int32
	var bu, bv, bw, bx, I, by, bz, J, B, aF, bA, bB, Y, bC, aG, bD int32
	var Z, aH, o, bE, aI, bF, aa, f, bG, aJ, bH, ab, ac, bI, ad, bJ int32
	var aK, bK, bL, aL, bM, p, K, bN, ae, g, bO, aM, bP, af, ag, bQ int32
	var ah, bR, aN, bS, bT, aO, bU, q, r, ai, aj, ak, h, bV, aP, bW int32
	var al, am, bX, an, bY, aQ, bZ, b0, aR, b1, s, L, N, aS, aT, C int32
	var O, D, E, aU, c, t, F, b2, b3, aV, ao, i, b4, aW, b5, ap int32
	var aq, b6, ar, b7, aX, b8, b9, aY, ca, u, P, aZ, as, v, cb, a0 int32
	var a1, cc, cd, ce, Q, R, at, cf, S, au, cg, a2, ch, a3, a4, ci int32
	var w, T, U, cj, ck, a5, cl, V, cm, a6, a7, a8, cn, co, av, W int32
	var aw, cp, X, cq, cr, cs, a9, ax, ay, ct, ba, cu, az, aA, aB, aC int32
	var cv, cw, cx, cy, cz, cA, e, cB, cC, cD int32
	x = 0
	bb = m.G1
	if bb == 2 {
		goto v
	}
	k = l0
	j = l1
	l = l2
	G = l3
	y = l4
	z = l5
	A = l6
	H = l7
	aD = x
	aE = x
	n = x
w:
	br = m.G1
	if br == 2 {
		goto x
	}
	I = x
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	aU = x
	c = aD
	t = aE
	F = n
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	v = t
C:
	cb = m.G1
	a0 = 0
	if base.B2i32(cb == a0)|base.B2i32(I == a0) != 0 {
		goto D
	}
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	T = j
	U = F
G:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(I == 1) != 0 {
		goto H
	}
	V = T
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	av = V
	W = v
	aw = U
n:
	cp = m.G1
	if cp != 0 {
		goto K
	}
	X = c + 28
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(I == 2) != 0 {
		goto M
	}
	a9 = X
N:
	ax = a9
	ay = W
o:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 44
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bg
	j = bq
	l = bh
	G = bi
	y = bj
	z = bk
	A = bl
	H = bm
	aD = bn
	aE = bo
	n = bp
	goto w
g:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aC
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aB
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 44
	m.StepsLeft = b
	return 0
x:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	I = bx
	goto y
z:
	bz = m.G0
	J = bz - 32
	m.G0 = J
	B = 1
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = B
	if k == 0 {
		D = B
		E = n
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if uint32(aF) < 2 {
		D = B
		E = n
		goto f
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if bA&96 != 32 {
		D = B
		E = n
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(bB+aF<<2-4)))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bC != 91 {
		D = B
		E = n
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	if aG != 0 {
		goto P
	}
	aT = n
Q:
	C = 0
	O = aT
h:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = C
	D = C
	E = O
f:
	aU = base.B2i32(j == 0)
	c = J
	t = D
	F = E
	goto A
P:
	bD = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	Z = bD
	aH = aG
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	switch bE - 8 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		N = o
	}
i:
	aS = aH - 1
	if aS != 0 {
		Z = Z + 4
		aH = aS
		goto R
	}
	aT = N
	goto Q
T:
	ai = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = base.B2i32(ai == 0)
	if ai == 0 {
		N = aj
		goto i
	}
	ak = 0
	h = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch bV - 6 {
	case 0:
		goto U
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		s = ak
		goto a
	case 31:
		goto V
	case 64:
		goto W
	case 79:
		goto X
	case 80:
		goto Y
	case 81:
		goto Z
	}
	s = 1
a:
	L = s
j:
	if L == 0 {
		N = aj
		goto i
	}
	C = 1
	O = aj
	goto h
S:
	aI = 1
	bF = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aa = 0
	f = bF
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch bG - 6 {
	case 0:
		goto aa
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		p = aa
		goto b
	case 31:
		goto ab
	case 64:
		goto ac
	case 79:
		goto ad
	case 80:
		goto ae
	case 81:
		goto af
	}
	p = 1
b:
	K = p
k:
	if K != 0 {
		C = aI
		O = o
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ae = 0
	g = bN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch bO - 6 {
	case 0:
		goto ag
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		q = ae
		goto c
	case 31:
		goto ah
	case 64:
		goto ai
	case 79:
		goto aj
	case 80:
		goto ak
	case 81:
		goto al
	}
	q = 1
c:
	r = q
l:
	if r != 0 {
		C = aI
		O = r
		goto h
	}
	N = r
	goto i
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	f = bM
	goto q
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aL != 0 {
		f = aL
		goto q
	}
	p = aa
	goto b
ad:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	K = int32(uint32(bL&32) >> 5)
	goto k
af:
	aK = 2
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f+aK))))
	K = int32(uint32(bK&4) >> (uint(aK) % 32))
	goto k
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	K = base.B2i32(bJ&16 == 0)
	goto k
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aJ == 0 {
		p = aa
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ab = bH
	ac = aJ - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	ad = Fn3977(m, bI)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		p = ad
		goto b
	}
	if ac != 0 {
		ab = ab + 4
		ac = ac - 1
		goto am
	}
	p = ad
	goto b
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	g = bU
	goto r
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aO != 0 {
		g = aO
		goto r
	}
	q = ae
	goto c
aj:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	r = int32(uint32(bT&32) >> 5)
	goto l
al:
	aN = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+aN))))
	r = int32(uint32(bS&4) >> (uint(aN) % 32))
	goto l
ak:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	r = base.B2i32(bR&16 == 0)
	goto l
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aM == 0 {
		q = ae
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g+20)))
	af = bP
	ag = aM - 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	ah = Fn3977(m, bQ)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		q = ah
		goto c
	}
	if ag != 0 {
		af = af + 4
		ag = ag - 1
		goto an
	}
	q = ah
	goto c
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	h = b1
	goto p
V:
	aR = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aR != 0 {
		h = aR
		goto p
	}
	s = ak
	goto a
X:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	L = int32(uint32(b0&32) >> 5)
	goto j
Z:
	aQ = 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+aQ))))
	L = int32(uint32(bZ&4) >> (uint(aQ) % 32))
	goto j
Y:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	L = base.B2i32(bY&16 == 0)
	goto j
U:
	aP = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aP == 0 {
		s = ak
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h+20)))
	al = bW
	am = aP - 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	an = Fn3977(m, bX)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		s = an
		goto a
	}
	if am != 0 {
		al = al + 4
		am = am - 1
		goto ao
	}
	s = an
	goto a
B:
	if aU != 0 {
		av = j
		W = t
		aw = F
		goto n
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if b3 != 12 {
		av = j
		W = t
		aw = F
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aV == 0 {
		as = t
		goto s
	}
	ao = 0
	i = aV
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch b4 - 6 {
	case 0:
		goto ap
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		u = ao
		goto d
	case 31:
		goto aq
	case 64:
		goto ar
	case 79:
		goto as
	case 80:
		goto at
	case 81:
		goto au
	}
	u = 1
d:
	P = u
m:
	if P == 0 {
		as = t
		goto s
	}
	aZ = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	as = aZ
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	v = as
	goto C
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(i+16)))
	i = ca
	goto t
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aY != 0 {
		i = aY
		goto t
	}
	u = ao
	goto d
as:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	P = int32(uint32(b9&32) >> 5)
	goto m
au:
	aX = 2
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+aX))))
	P = int32(uint32(b8&4) >> (uint(aX) % 32))
	goto m
at:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	P = base.B2i32(b7&16 == 0)
	goto m
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aW == 0 {
		u = ao
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	ap = b5
	aq = aW - 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	ar = Fn3977(m, b6)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		u = ar
		goto d
	}
	if aq != 0 {
		ap = ap + 4
		aq = aq - 1
		goto av
	}
	u = ar
	goto d
D:
	a1 = 0
	m.StepsLeft = b - 1
	Fn3797(m, y, j, c, a1, A)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		az = j
		aA = v
		aB = F
		aC = a1
		goto g
	}
	goto E
F:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ce | 2
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R == 0 {
		w = Q
		goto e
	}
	at = R
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(at)))
	S = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if cf&-2 == 2 {
		goto ax
	}
	if S != 0 {
		at = S
		goto aw
	}
	w = Q
e:
	T = c + 28
	U = w
	goto G
ax:
	if S != 0 {
		goto ay
	}
az:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if ch != 2 {
		w = Q
		goto e
	}
	a3 = 0
	a4 = R + 12
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ci != 30 {
		w = a3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 32
	w = a3
	goto e
ay:
	au = S
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if cg&-2 == 2 {
		w = Q
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if a2 != 0 {
		au = a2
		goto aA
	}
	goto az
H:
	m.StepsLeft = b - 1
	ck = Fn3978(m, k, l, U, G, T, y, z, A, H)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cl = m.G1
	if cl == a5 {
		az = T
		aA = v
		aB = U
		aC = a5
		goto g
	}
	V = ck
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a6 == 0 {
		ax = V
		ay = v
		goto o
	}
	a7 = z + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = a6
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(co+8))) = a8
	ax = V
	ay = v
	goto o
K:
	X = av
	goto L
M:
	m.StepsLeft = b - 1
	cr = Fn3978(m, k, l, 0, G, X, y, z, A, H)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		az = X
		aA = W
		aB = aw
		aC = 2
		goto g
	}
	a9 = cr
	goto N
O:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba&1 == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay == cu {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ba | 4096
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return ax
}
func Fn4037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, Q, Z, aa, ab, I, J, al, A, K, ac, am int32
	var B, C, D, bI, bJ, bK, bL, bM, bN, bO, i, bP, aH, bQ, bR, h int32
	var bS, aI, bT, an, f, bU, ao, bV, bW, bX, bY, bZ, aJ, b0, b1, aK int32
	var ap, b2, b3, b4, b5, b6, b7, b8, aq, b9, ca, ad, cb, aL, cc, cd int32
	var j, ce, cf, ar, cg, ch, aM, ci, cj, ck, aN, aO, aP, cl, cm, cn int32
	var co, cp, cq, aQ, cr, cs, ct, aR, aS, cu, L, cv, aT, ae, R, g int32
	var cw, aU, cx, aV, aW, N, E, as, O, aX, cy, aY, l, S, cz, aZ int32
	var cA, cB, cC, af, cD, a0, at, cE, cF, cG, au, cH, cI, av, cJ, a1 int32
	var ag, aw, a2, a3, a4, a5, a6, a7, ax, ay, az, aA, aB, cK, T, a8 int32
	var U, V, W, a9, ba, bb, bc, bd, F, cL, cM, cN, cO, cP, be, aC int32
	var cQ, bf, aD, cR, cS, bg, bh, bi, P, G, H, bj, bk, cT, bl, X int32
	var Y, cU, ah, bm, k, aE, cV, cW, cX, ai, cY, bn, aF, cZ, bo, c0 int32
	var c1, aG, c2, c3, aj, ak, c4, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, c5, c6, c7, c8, c9, da, d, db, dc, dd int32
	_ = ch
	e = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	Q = l0
	Z = l1
	aa = l2
	ab = e
	I = e
	J = e
	al = e
	A = e
	K = e
	ac = e
	am = e
	B = e
	C = e
	D = e
i:
	bI = m.G1
	if bI == 2 {
		goto j
	}
	i = e
k:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(i == aH) != 0 {
		goto l
	}
	h = am
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	an = Q
	f = al
o:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	L = an
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	ae = L
	R = ab
	g = ac
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	aV = ae
	aW = I
	N = K
u:
	E = aV
	as = R
	O = aW
	aX = J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto w
	}
	l = as
	S = aX
x:
	cz = m.G1
	if S != 0 {
		goto y
	}
	aZ = 1
z:
	if aZ == 0 {
		av = S
		goto c
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	af = S
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	at = af
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	au = at
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	av = au
c:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	a4 = E
	a5 = l
	a6 = O
	a7 = av
J:
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = N
d:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	T = aA
	a8 = aB
	U = B
	V = C
	W = D
L:
	a9 = ax
	ba = ay
	bb = az
	bc = f
	bd = A
	F = a8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto N
	}
	aC = a9
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	bg = aC
	bh = ba
	bi = bb
	P = bc
Q:
	G = bg
	H = bh
	bj = bi
	bk = bd
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto S
	}
	X = bj
	Y = bk
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	k = X
	aE = Y
V:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	ai = aE
X:
	cY = m.G1
	if cY == 0 {
		goto Y
	}
	aF = ai
Z:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
	aG = aF
ab:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
ad:
	aj = k
	ak = aG
b:
	c4 = m.G1
	if c4 == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 56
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
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bu
	Z = bH
	aa = bv
	ab = bw
	I = bx
	J = bz
	al = by
	A = bA
	K = bB
	ac = bC
	am = bD
	B = bE
	C = bF
	D = bG
	goto i
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = z
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 56
	m.StepsLeft = b
	return
j:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	i = bO
	goto k
l:
	m.StepsLeft = b - 1
	bQ = Fn3781(m, Q)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = Q
		o = ab
		p = I
		q = J
		r = al
		s = A
		t = K
		u = ac
		v = am
		w = B
		x = C
		y = D
		z = 0
		goto a
	}
	h = bQ
	goto m
n:
	aI = Q + 4
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	an = aI
	f = bT
	goto o
p:
	ao = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	aK = ao
	ap = ao
ah:
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	aq = ao
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	ad = aK
al:
	cb = m.G1
	aL = 0
	if base.B2i32(cb == aL)|base.B2i32(aq == aL) != 0 {
		goto am
	}
	j = ad
an:
	ce = m.G1
	if ce == 0 {
		goto ao
	}
	ar = ap
ap:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aq == 1) != 0 {
		goto aq
	}
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cu = m.G1
	if cu == aS {
		n = an
		o = ab
		p = I
		q = J
		r = f
		s = A
		t = K
		u = ac
		v = h
		w = B
		x = C
		y = D
		z = aS
		goto a
	}
	L = aR
	goto q
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = b0
	ap = b1
	goto ah
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aP
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aR = 0
	goto e
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aq = b8
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, _consts[71]))
	ad = ca
	goto al
am:
	m.StepsLeft = b - 1
	cc = Fn2815(m, ad, 8, 40)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aN = ad
		aO = ap
		aP = 0
		goto f
	}
	j = cc
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = 2
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cf | 16777216
	ar = j + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	ch = Fn5804(m, ar, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		aN = j
		aO = ar
		aP = aM
		goto f
	}
	goto ar
as:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ck | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	aR = j
	goto e
r:
	if L == 0 {
		goto g
	}
	if L&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
g:
	aT = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ae = base.B2i32(aT == 0)
	R = aT
	g = L
	goto s
t:
	if ae != 0 {
		ax = ae
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = base.B2i32(aU == 0)
	if aU == 0 {
		ax = cx
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aV = 8
	aW = 0
	N = f + 68
	goto u
w:
	aY = *(*int32)(unsafe.Add(a, uint32(E+as)))
	l = aY
	S = base.B2i32(aY == 0)
	goto x
y:
	aZ = cz
	goto z
A:
	m.StepsLeft = b - 1
	cB = Fn3112(m, g, l)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = E
		o = l
		p = O
		q = S
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 2
		goto a
	}
	af = cB
	goto B
C:
	a0 = base.B2i32(af != 2)
	if af != 2 {
		av = a0
		goto c
	}
	at = a0
	goto D
E:
	m.StepsLeft = b - 1
	cF = Fn3127(m, g, l, 6)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = E
		o = l
		p = O
		q = at
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 3
		goto a
	}
	au = cF
	goto F
G:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, l, aa)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = E
		o = l
		p = O
		q = au
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 4
		goto a
	}
	goto H
I:
	a1 = E + 24
	ag = O + 1
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a3 = base.B2i32(uint32(ag) < uint32(a2))
	if uint32(ag) < uint32(a2) {
		E = a1
		as = aw
		O = ag
		aX = a3
		goto v
	}
	a4 = a1
	a5 = aw
	a6 = ag
	a7 = a3
	goto J
K:
	T = h + 4
	a8 = 0
	U = f + 86
	V = f + 88
	W = f + 80
	goto L
N:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cM&128 == 0 {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+24)))
	be = cP
au:
	aC = base.B2i32(uint32(be) <= uint32(F))
	goto O
at:
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	be = cN & 8191
	goto au
P:
	if aC != 0 {
		goto af
	}
	bf = F << 2
	aD = *(*int32)(unsafe.Add(a, uint32(bf+h)))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[72]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[73]))))
	bg = cR + 17897504
	bh = T + bf
	bi = aD + 17897264
	P = cS
	goto Q
S:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	X = bl
	Y = base.B2i32(bl == 83)
	goto T
U:
	if Y == 0 {
		goto av
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = base.B2i32(ah == 0)
	if ah == 0 {
		aj = ah
		ak = bm
		goto b
	}
	k = ah
	aE = bm
	goto V
av:
	if X != 0 {
		aj = X
		ak = Y
		goto b
	}
	a9 = G
	ba = H
	bb = X
	bc = P
	bd = Y
	F = P + F
	goto M
W:
	m.StepsLeft = b - 1
	cW = Fn3112(m, g, k)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aE
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 5
		goto a
	}
	ai = cW
	goto X
Y:
	bn = base.B2i32(ai != 2)
	if ai != 2 {
		aj = k
		ak = bn
		goto b
	}
	aF = bn
	goto Z
aa:
	bo = 6
	m.StepsLeft = b - 1
	c0 = Fn3127(m, g, k, bo)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aF
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = bo
		goto a
	}
	aG = c0
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, k, aa)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aG
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 7
		goto a
	}
	goto ad
ae:
	G = G + 1
	H = H + 4
	bj = aj
	bk = ak
	goto R
}
func Fn4281(m *base.Module, l0 int32) int64 {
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
	ai = C
	aj = C
	aO = 0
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
	E = ai
	e = aO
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
		L = I
		B = ac
		goto b
	}
	d = y
	h = H
	i = I
	j = ac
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
	L = i
	B = aS
b:
	cu = m.G1
	if cu == 0 {
		goto N
	}
	S = J
	T = K
	U = L
	ad = B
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
	Y = U
	ae = ad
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
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	ag = aY
	ah = aZ
	ai = a0
	aj = a1
	aO = dA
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
		U = E
		ad = e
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
	L = E
	B = base.I64_extend_i32_s(al)
	goto b
r:
	if g != 0 {
		d = c
		h = g
		i = O
		j = e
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
		i = l
		j = e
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
		L = l
		B = base.I64_trunc_sat_f64_s(af)
		goto b
	}
V:
	bf = *(*int32)(unsafe.Add(a, _consts[27]))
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
		q = w
		t = e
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
	by = Fn5798(m, x, 24, 16847858, F)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto af
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	at = Fn8195(m, x, 32)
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
	Fn2345(m, v, 16844063, k)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		o = G
		p = v
		q = w
		t = e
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
		q = I
		t = e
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
	dC = Fn1647(m, z, 16844174)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn2345(m, R, 16944269, 0)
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
		Y = i
		ae = j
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
		Y = i
		ae = j
		goto d
	}
	goto aw
H:
	m.StepsLeft = b - 1
	cq = Fn4451(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		o = d
		p = h
		q = i
		t = j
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
		E = i
		e = j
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
	W = 16819297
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
		q = U
		t = ad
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
	Fn2389(m, V, W, 16848005)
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
	aa = 16819297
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
		q = Y
		t = ae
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
	Fn2389(m, Z, aa, 16848005)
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
func Fn4479(m *base.Module, l0 int32) int32 {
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
	cQ = *(*int32)(unsafe.Add(a, _consts[74]))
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
	c9 = Fn6990(m, K, at, au, av, 10, be)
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
	dp = Fn6863(m, f)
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
	dv = *(*int32)(unsafe.Add(a, _consts[75]))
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
		C = 18652948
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
	bl = 18654428
aI:
	C = bl
	goto b
aG:
	C = 18652944
	goto b
aF:
	C = 18652940
	goto b
aH:
	bl = 18652876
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
	Fn2345(m, O, 16959027, P)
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
		D = 18652948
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
	bB = 18654428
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
	D = 18652944
	goto c
aL:
	D = 18652940
	goto c
aN:
	bB = 18652876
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
	dO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aD = dN
	bC = dQ
	bD = dO
	bE = dP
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
	d0 = Fn4409(m, aD)
	a = m.M
	b = m.StepsLeft
	U = d0
	V = 2
	aG = aF
	W = aF + 15
	goto aU
aV:
	m.StepsLeft = b - 1
	d2 = Fn6783(m, U, W, 3956)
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
	d7 = Fn5914(m, X)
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
	aI = 16823923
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
	eF = Fn5912(m, 120)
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
	Fn5799(m, w, aO, aI, ab)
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
	af = 2814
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
	fg = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	aR = fg
	goto bq
br:
	aS = 0
	m.StepsLeft = b - 1
	fi = Fn6480(m, af, aP, aS, aQ, aS, aR)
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
		x = 18652948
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
	b6 = 18654428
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
	x = 18652944
	goto d
bw:
	x = 18652940
	goto d
by:
	b6 = 18652876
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
	fF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aW = fE
	b7 = fH
	b8 = fF
	b9 = fG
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
	fR = Fn4409(m, aW)
	a = m.M
	b = m.StepsLeft
	ak = fR
	al = 2
	aZ = aY
	am = aY + 15
	goto bF
bG:
	m.StepsLeft = b - 1
	fT = Fn6783(m, ak, am, 3956)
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
	fY = Fn5914(m, an)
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
	a1 = 16913825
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
	gx = Fn5912(m, 120)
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
	Fn5799(m, y, a7, a1, aq)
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
func Fn4770(m *base.Module, l0 int32) int32 {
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
	bm = *(*int32)(unsafe.Add(a, _consts[26]))
	O = bm
	f = ao
	goto m
n:
	if O == 0 {
		goto V
	}
W:
	br = *(*int32)(unsafe.Add(a, _consts[77]))
	u = br
	goto o
V:
	bo = m.G0
	P = 16
	Q = bo - P
	m.G0 = Q
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bJ = Fn1414(m, aw, E)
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
	*(*int32)(unsafe.Add(a, _consts[77])) = v
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1426(m, v, 66, 2)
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
	b1 = Fn6285(m, c)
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
	T = *(*int32)(unsafe.Add(a, _consts[77]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[76]))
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
	H = 17997472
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
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aM
	cu = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	Z = cw
	aa = Y
	goto aw
ax:
	m.StepsLeft = b - 1
	cy = Fn2826(m, Z, W, X, H)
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
	Fn2819(m, d, c)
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
	z = *(*int32)(unsafe.Add(a, _consts[77]))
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
	Fn2819(m, J, d)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[76]))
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
	N = 17997472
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
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	do = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+328)))
	ak = dq
	al = aj
	goto aK
aL:
	m.StepsLeft = b - 1
	ds = Fn2826(m, ak, ah, ai, N)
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
	Fn2819(m, g, n)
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
func Fn4785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bc, bd, be, bf, bg, n, bh, bi, bj, bk, bl, e, f, Y, Z int32
	var aa, bm, bn, bo, bp, bq, br, bs, B, bt, ab, o, t, bu, ac, C int32
	var bv, ad, ae, af, ag, p, u, bw, ah, D, bx, ai, E, F, aj, c int32
	var by, ak, al, am, bz, bA, G, bB, bC, H, I, an, ao, ap, g, aq int32
	var h, J, bD, bE, ar, bF, bG, as, at, bH, au, K, bI, bJ, bK, bL int32
	var bM, L, bN, bO, bP, q, av, aw, bQ, bR, bS, bT, bU, bV, bW, ax int32
	var bX, ay, bY, bZ, az, b0, N, v, b1, b2, O, b3, aA, b4, b5, aB int32
	var aC, b6, b7, b8, b9, ca, cb, cc, P, cd, ce, cf, aD, cg, i, ch int32
	var Q, ci, cj, ck, cl, cm, R, cn, co, cp, r, aE, aF, cq, cr, cs int32
	var ct, cu, cv, cw, aG, cx, aH, cy, cz, aI, cA, S, w, cB, cC, T int32
	var cD, aJ, cE, cF, aK, aL, cG, cH, cI, cJ, cK, cL, cM, U, cN, cO int32
	var cP, aM, aN, cQ, j, cR, aO, x, cS, y, aP, z, cT, aQ, V, cU int32
	var aR, cV, cW, aS, cX, cY, aT, cZ, c0, aU, c1, W, A, X, c2, aV int32
	var aW, c3, aX, aY, aZ, k, c4, a0, c5, c6, c7, a1, c8, c9, a2, a3 int32
	var a4, a5, a6, da, a7, db, dc, dd, a8, de, df, dg, a9, d, dh, ba int32
	var bb, di, dj, dk, dl, dm, dn, s, do, dp, dq int32
	var dr, ds, dt, du int64
	l = 0
	bc = m.G1
	if bc == 2 {
		goto n
	}
	e = l0
	f = l1
	Y = l
	Z = l
	aa = l
o:
	bm = m.G1
	if bm == 2 {
		goto p
	}
	B = l
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	F = Y
	aj = Z
	c = aa
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	g = F
	aq = l
	h = aj
	J = l
u:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto v
	}
	switch aq {
	case 0:
		goto w
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
b:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	a9 = 6
y:
	d = a9
a:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = bh
	f = bi
	Y = bj
	Z = bk
	aa = bl
	goto o
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bb
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	m.StepsLeft = b
	return 0
p:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	B = bs
	goto q
r:
	if e == 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	o = e + 4
d:
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto A
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bu&8220 != 0 {
		goto B
	}
	ad = t
C:
	ae = ad
D:
	af = 0
	if f == af {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	p = f + 4
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto E
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bw&8220 != 0 {
		goto F
	}
	ai = u
G:
	E = ai
H:
	F = base.B2i32(ae != E)
	aj = E
	c = af
	goto s
j:
	switch e {
	case 0:
		o = 18652948
		goto d
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if e&1 != 0 {
		goto K
	}
	ab = 18654428
L:
	o = ab
	goto d
J:
	o = 18652944
	goto d
I:
	o = 18652940
	goto d
K:
	ab = 18652876
	goto L
A:
	ae = 0
	goto D
B:
	ac = t
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bv&8220 != 0 {
		ac = C
		goto M
	}
	ad = C
	goto C
k:
	switch f {
	case 0:
		p = 18652948
		goto e
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if f&1 != 0 {
		goto P
	}
	ag = 18654428
Q:
	p = ag
	goto e
O:
	p = 18652944
	goto e
N:
	p = 18652940
	goto e
P:
	ag = 18652876
	goto Q
E:
	E = 0
	goto H
F:
	ah = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bx&8220 != 0 {
		ah = D
		goto R
	}
	ai = D
	goto G
t:
	if F != 0 {
		d = c
		goto a
	}
	ak = 20
	al = e + ak
	am = f + ak
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bz&1 == 0 {
		goto S
	}
	G = al
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bB&1 == 0 {
		goto U
	}
	H = am
V:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if (I^an)&2816 != 0 {
		d = c
		goto a
	}
	ao = 255
	ap = I & ao
	if an&ao != ap {
		d = c
		goto a
	}
	g = G
	aq = ap
	h = H
	J = I
	goto u
S:
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	G = bA
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = bC
	goto V
g:
	dd = m.G1
	if dd == 0 {
		goto W
	}
X:
	goto b
h:
	da = m.G1
	if da == 0 {
		goto Y
	}
	goto g
f:
	c7 = m.G1
	if c7 == 0 {
		goto Z
	}
	goto h
v:
	as = J
aa:
	if as != 0 {
		goto ab
	}
	at = 1
ac:
	if at != 0 {
		goto ad
	}
ae:
	c4 = m.G1
	if c4 == 0 {
		goto af
	}
	goto f
w:
	ar = 8
	bF = *(*int32)(unsafe.Add(a, uint32(g+ar)))
	bG = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	if bF != bG {
		d = c
		goto a
	}
	as = base.B2i32(J&2048 == 0)
	goto aa
ab:
	at = bD
	goto ac
ad:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(B == au) != 0 {
		goto ag
	}
	i = e
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(B == 1) != 0 {
		goto ai
	}
	j = f
aj:
	cR = m.G1
	if cR == 0 {
		goto ak
	}
	goto ae
ag:
	K = 0
	bI = m.G1
	if bI == 2 {
		goto al
	}
	q = e
	av = K
	aw = K
am:
	bQ = m.G1
	if bQ == 2 {
		goto an
	}
	ax = K
ao:
	bX = m.G1
	if bX == 0 {
		goto ap
	}
	N = av
	v = aw
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	O = N
as:
	b3 = m.G1
	aA = 0
	if base.B2i32(b3 == aA)|base.B2i32(ax == aA) != 0 {
		goto at
	}
	aB = v
au:
	aC = aB
av:
	b6 = m.G1
	if b6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cg = m.G1
	if cg == 1 {
		ba = e
		bb = 0
		goto i
	}
	i = aD
	goto ah
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	q = bN
	av = bO
	aw = bP
	goto am
ax:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aD = 0
	goto l
an:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ax = bW
	goto ao
ap:
	ay = q + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if bY&1 != 0 {
		goto ay
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bZ
az:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	N = base.B2i32(b0&8 == 0)
	v = 2
	goto aq
ay:
	az = ay
	goto az
ar:
	if N != 0 {
		aC = v
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[78]))
	O = b2
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn6840(m, q, O)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ax
	}
	aB = b4
	goto au
aw:
	aD = aC
	goto l
ai:
	Q = 0
	ci = m.G1
	if ci == 2 {
		goto aA
	}
	r = f
	aE = Q
	aF = Q
aB:
	cq = m.G1
	if cq == 2 {
		goto aC
	}
	aG = Q
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	S = aE
	w = aF
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	T = S
aH:
	cD = m.G1
	aJ = 0
	if base.B2i32(cD == aJ)|base.B2i32(aG == aJ) != 0 {
		goto aI
	}
	aK = w
aJ:
	aL = aK
aK:
	cG = m.G1
	if cG == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aN = 1
	cQ = m.G1
	if cQ == aN {
		ba = i
		bb = aN
		goto i
	}
	j = aM
	goto aj
aA:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	co = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	r = cn
	aE = co
	aF = cp
	goto aB
aM:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aM = 0
	goto m
aC:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = cw
	goto aD
aE:
	aH = r + 20
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if cy&1 != 0 {
		goto aN
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cz
aO:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	S = base.B2i32(cA&8 == 0)
	w = 2
	goto aF
aN:
	aI = aH
	goto aO
aG:
	if S != 0 {
		aL = w
		goto aK
	}
	cC = *(*int32)(unsafe.Add(a, _consts[78]))
	T = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	cE = Fn6840(m, r, T)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aM
	}
	aK = cE
	goto aJ
aL:
	aM = aL
	goto m
ak:
	if i == j {
		k = 1
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	x = aO & 8192
	if x != 0 {
		goto aP
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	y = cS
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	z = aP & 8192
	if z != 0 {
		goto aR
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aQ = cT
aS:
	V = 0
	if y != aQ {
		k = V
		goto c
	}
	if x != 0 {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aR = cU
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if z != 0 {
		goto aV
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aS = cW
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cV != cX {
		k = V
		goto c
	}
	if x != 0 {
		goto aX
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aT = cY
aY:
	cZ = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if z != 0 {
		goto aZ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aU = c0
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if cZ != c1 {
		k = V
		goto c
	}
	if y < 4 {
		k = 1
		goto c
	}
	W = 12
	A = W
	X = y - 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto a2
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aV = c2
a3:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+A)))
	if z != 0 {
		goto a4
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aX = c3
a5:
	aY = *(*int32)(unsafe.Add(a, uint32(aX+A)))
	aZ = base.B2i32(aW == aY)
	if aW != aY {
		k = aZ
		goto c
	}
	if X != 0 {
		A = A + 4
		X = X - 1
		goto a1
	}
	k = aZ
c:
	if k != 0 {
		goto b
	}
	d = c
	goto a
aP:
	y = int32(uint32(aO)>>15) & 127
	goto aQ
aR:
	aQ = int32(uint32(aP)>>15) & 127
	goto aS
aT:
	aR = i + 12
	goto aU
aV:
	aS = j + 12
	goto aW
aX:
	aT = i + 12
	goto aY
aZ:
	aU = j + 12
	goto a0
a2:
	aV = i + W
	goto a3
a4:
	aX = j + W
	goto a5
af:
	a0 = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(g+a0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h+a0)))
	if c5 == c6 {
		goto b
	}
	d = c
	goto a
Z:
	a1 = 12
	c8 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h+a1)))
	if c8 != c9 {
		d = c
		goto a
	}
	a2 = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(h+a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+a2)))
	if a3 == a4 {
		goto b
	}
	if g+24 != a4 {
		d = c
		goto a
	}
	if h+24 != a3 {
		d = c
		goto a
	}
	a5 = 16
	dr = *(*int64)(unsafe.Add(a, uint32(g+a5)))
	ds = *(*int64)(unsafe.Add(a, uint32(h+a5)))
	a6 = 24
	dt = *(*int64)(unsafe.Add(a, uint32(g+a6)))
	du = *(*int64)(unsafe.Add(a, uint32(h+a6)))
	if dr^ds|(dt^du) == 0 {
		goto b
	}
	d = c
	goto a
Y:
	a7 = 4
	db = *(*int32)(unsafe.Add(a, uint32(g+a7)))
	dc = *(*int32)(unsafe.Add(a, uint32(h+a7)))
	if db == dc {
		goto b
	}
	d = c
	goto a
W:
	a8 = 4
	de = *(*int32)(unsafe.Add(a, uint32(g+a8)))
	df = *(*int32)(unsafe.Add(a, uint32(h+a8)))
	if de != df {
		d = c
		goto a
	}
	goto X
x:
	a9 = c
	goto y
z:
	m.StepsLeft = b
	return d
}
func Fn4833(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, H, a3, a4, a5, e, Y, k, a6, a7, a8 int32
	var a9, ba, bb, bc, g, bd, i, be, bf, Z, aa, ab, q, j, bg, I int32
	var ac, bh, ad, bi, bj, bk, ae, bl, J, bm, bn, bo, r, l, bp, bq int32
	var br, bs, bt, bu, s, bv, bw, bx, by, K, af, t, ag, bz, bA, bB int32
	var bC, bD, bE, bF, L, bG, bH, ah, ai, bI, aj, ak, al, N, c, n int32
	var bJ, d, bK, o, O, am, an, bL, ao, bM, ap, aq, ar, bN, as, at int32
	var bO, au, av, bP, P, u, bQ, aw, bR, bS, Q, bT, R, v, ax, bU int32
	var bV, ay, az, w, x, aA, bW, bX, aB, aC, aD, bY, aE, aF, y, z int32
	var A, bZ, b0, aG, b1, b2, aH, B, b3, b4, b5, aI, aJ, aK, f, b6 int32
	var aL, aM, aN, aO, b7, b8, b9, ca, cb, cc, C, cd, ce, cf, aP, aQ int32
	var cg, D, aR, aS, aT, ch, aU, aV, aW, aX, S, p, E, F, G, ci int32
	var cj, ck, T, U, V, W, cl, cm, cn, co, cp, cq, X, cr, cs, ct int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	e = l0
	Y = h
	k = h
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	g = h
k:
	bd = m.G1
	if bd != 0 {
		goto l
	}
	i = base.B2i32(e == 0)
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	ab = h
	q = i
	j = k
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
q:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(g == ad) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	r = e
	l = q
w:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	D = r
	aR = l
	aS = j
	aT = g
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	p = D
	E = aR
	F = aS
	G = aT
b:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(G == 2) != 0 {
		goto A
	}
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = a3
	Y = a4
	k = a5
	goto i
c:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = W
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	m.StepsLeft = b
	return 0
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bc
	goto k
l:
	i = Y
	goto m
n:
	if i != 0 {
		p = e
		E = i
		F = k
		G = g
		goto b
	}
	if e&3 != 0 {
		p = e
		E = i
		F = k
		G = g
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&31 != 12 {
		p = e
		E = i
		F = k
		G = g
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aa = Z & -2
	ab = aa
	q = aa
	j = Z
	goto o
p:
	I = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 17997600 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ac != 0 {
		I = ac
		goto D
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, q, 17997600)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		T = e
		U = q
		V = j
		W = 0
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = e + 20
	if j&1 == 0 {
		goto E
	}
	J = ae
F:
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	bn = *(*int32)(unsafe.Add(a, _consts[79]))
	bo = *(*int32)(unsafe.Add(a, uint32(J+16)))
	r = bo
	l = bn + bm
	goto w
E:
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = bl
	goto F
x:
	bq = m.G1
	if bq == 2 {
		goto G
	}
	K = r
	af = h
	t = l
	ag = h
H:
	bz = m.G1
	if bz == 2 {
		goto I
	}
	L = h
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	N = K
	c = af
	n = ag
L:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	P = N
	u = t
N:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(L == aw) != 0 {
		goto O
	}
	Q = c
P:
	bT = m.G1
	if bT == 0 {
		f = Q
		goto a
	}
	R = P
	v = Q
	ax = u
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	w = R
	x = v
	aA = ax
S:
	bW = m.G1
	if bW == 0 {
		goto T
	}
	y = w
	z = x
	A = aA
d:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
V:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(L == 1) != 0 {
		goto W
	}
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	aH = y
	B = z
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	aK = B
ab:
	f = aK
a:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = 1
	cg = m.G1
	if cg == aQ {
		T = r
		U = l
		V = j
		W = aQ
		goto c
	}
	D = aP
	aR = l
	aS = j
	aT = g
	goto y
G:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	by = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = by
	af = bw
	t = bv
	ag = bx
	goto H
f:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aO
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aP = 0
	goto e
I:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	L = bF
	goto J
K:
	bH = m.G0
	ah = bH - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = 15
	ak = t + bI&aj
	al = int32(uint32(ak*-862048943)>>(uint(aj)%32)) | ak*1520566272 ^ t
	N = ai
	c = int32(uint32(al*461845907)>>21) | al*967612416
	n = ah
	goto L
M:
	d = N
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = bK & 15
	switch o {
	case 0:
		aH = d
		B = c
		goto Z
	case 1:
		goto ad
	case 2, 3:
		goto ae
	case 4:
	case 5, 7, 8:
		f = c
		goto a
	case 6:
		goto af
	case 9:
		w = d
		x = c
		aA = o
		goto S
	case 10:
		R = d
		v = c
		ax = o
		goto Q
	case 11:
		goto ag
	default:
		y = d
		z = c
		A = o
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	P = d
	u = bP
	goto N
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = c + bO
	av = int32(uint32(au*-862048943)>>15) | au*1520566272 ^ c
	f = int32(uint32(av*461845907)>>21) | av*967612416
	goto a
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ap = c + bM
	aq = int32(uint32(ap*-862048943)>>15) | ap*1520566272 ^ c
	ar = int32(uint32(aq*461845907)>>21) | aq*967612416
	bN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = ar + bN
	at = int32(uint32(as*-862048943)>>15) | as*1520566272 ^ ar
	f = int32(uint32(at*461845907)>>21) | at*967612416
	goto a
ah:
	f = c
	goto a
af:
	an = 8
	bL = *(*int32)(unsafe.Add(a, uint32(d+an)))
	ao = *(*int32)(unsafe.Add(a, uint32(bL+an)))
	if ao != 0 {
		d = ao
		goto g
	}
	goto ah
ag:
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if O == 0 {
		y = O
		z = c
		A = o
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if am != 0 {
		d = am
		goto g
	}
	f = c
	goto a
O:
	m.StepsLeft = b - 1
	bR = Fn4788(m, c, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aL = P
		aM = c
		aN = u
		aO = 0
		goto f
	}
	Q = bR
	goto P
R:
	bV = *(*int32)(unsafe.Add(a, uint32(R+32)))
	ay = v + bV
	az = int32(uint32(ay*-862048943)>>15) | ay*1520566272 ^ v
	f = int32(uint32(az*461845907)>>21) | az*967612416
	goto a
T:
	bX = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aB = x + bX
	aC = int32(uint32(aB*-862048943)>>15) | aB*1520566272 ^ x
	aD = int32(uint32(aC*461845907)>>21) | aC*967612416
	bY = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aE = aD + bY
	aF = int32(uint32(aE*-862048943)>>15) | aE*1520566272 ^ aD
	f = int32(uint32(aF*461845907)>>21) | aF*967612416
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto V
W:
	m.StepsLeft = b - 1
	Fn2365(m, 16938886, n)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b1 = m.G1
	if b1 == aG {
		aL = y
		aM = z
		aN = A
		aO = aG
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	aI = B + b5
	aJ = int32(uint32(aI*-862048943)>>15) | aI*1520566272 ^ B
	aK = int32(uint32(aJ*461845907)>>21) | aJ*967612416
	goto ab
ac:
	m.G0 = n + 16
	aP = f
	goto e
z:
	aU = 16
	aV = (int32(uint32(D)>>(uint(aU)%32)) ^ D) * -2048144789
	aW = (int32(uint32(aV)>>13) ^ aV) * -1028477387
	aX = int32(uint32(aW)>>(uint(aU)%32)) ^ aW
	S = 1
	m.StepsLeft = b
	return (int32(uint32(aX)>>(uint(S)%32))&1073741824|aX&1073741823)<<(uint(S)%32) | S
A:
	m.StepsLeft = b - 1
	Fn2372(m, p, 16872902)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		T = p
		U = E
		V = F
		W = 2
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4874(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bz, bA, bB, bC, bD, ae, bE, bF, bG, u, aH, aI, bH, bI, bJ int32
	var bK, bL, bM, bN, v, bO, bP, aJ, w, aK, bQ, bR, n, bS, aL, bT int32
	var af, bU, aM, bV, bW, x, h, o, bX, aN, aO, bY, bZ, y, b0, b1 int32
	var aP, b2, ag, b3, ah, b4, b5, z, ai, b6, b7, b8, b9, ca, cb, i int32
	var cc, cd, ce, cf, cg, ch, A, aj, B, ak, C, aQ, ci, D, cj, ck int32
	var cl, cm, cn, co, cp, p, cq, aR, al, cr, cs, ct, cu, cv, aS, cw int32
	var cx, aT, am, cy, cz, cA, cB, cC, cD, cE, an, cF, cG, E, cH, aU int32
	var cI, cJ, e, cK, cL, ao, cM, cN, aV, cO, cP, cQ, aW, aX, aY, cR int32
	var cS, cT, cU, cV, cW, aZ, cX, cY, cZ, a0, c0, g, c1, a1, a2, a3 int32
	var ap, j, c2, a4, c3, aq, F, c4, a5, a6, a7, ar, q, a8, G, c5 int32
	var c6, a9, d, H, c7, c8, ba, I, c9, da, bb, db, J, dc, bc, bd int32
	var K, as, be, bf, bg, bh, bi, bj, at, au, av, aw, dd, de, df, ax int32
	var dg, ay, dh, di, dj, dk, dl, az, dm, dn, do, c, bk, r, dp, dq int32
	var dr, ds, dt, du, dv, s, dw, t, dx, L, N, O, dy, bl, dz, bm int32
	var dA, dB, dC, bn, k, dD, dE, P, bo, dF, bp, dG, dH, dI, bq, dJ int32
	var Q, R, dK, br, dL, dM, dN, S, T, dO, dP, dQ, U, V, W, dR int32
	var dS, dT, dU, dV, dW, aA, dX, dY, dZ, d0, bs, d1, X, Y, Z, aa int32
	var ab, ac, ad, d2, d3, d4, d5, d6, d7, l, d8, d9, ea, bt, bu, eb int32
	var aB, ec, aC, bv, ed, ee, bw, ef, eg, bx, by, eh, aD, aE, aF, ei int32
	var ej, ek, el, em, en, aG, eo, ep, eq int32
	_, _ = cN, da
	f = 0
	bz = m.G1
	if bz == 2 {
		goto j
	}
	u = l0
	aH = f
	aI = f
k:
	bH = m.G1
	if bH == 2 {
		goto l
	}
	v = f
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	x = u
	h = aH
	o = aI
o:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(v == aN) != 0 {
		goto p
	}
	y = x
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	z = y
	ai = h
s:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	aB = z
u:
	ec = m.G1
	if ec == 0 {
		by = aB
		goto v
	}
	aC = aB
	bv = ai
w:
	ed = m.G1
	if ed == 0 {
		goto x
	}
y:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
	bx = aC
A:
	by = bx
v:
	eh = m.G1
	if eh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	bF = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = bE
	aH = bG
	aI = bF
	goto k
d:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aF
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = o
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	m.StepsLeft = b
	return 0
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = bN
	goto m
n:
	bP = m.G0
	aJ = 16
	w = bP - aJ
	m.G0 = w
	aK = u + 20
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(u+aJ))))
	if bQ&1 == 0 {
		goto C
	}
	n = aK
D:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bS == 3 {
		goto E
	}
	aM = n
F:
	bV = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bW
	x = w + 12
	h = n
	o = w
	goto o
C:
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = bR
	goto D
E:
	aL = n
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bT+20)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bU == 3 {
		aL = af
		goto G
	}
	aM = af
	goto F
p:
	aO = 0
	m.StepsLeft = b - 1
	bY = Fn4881(m, x, 153, aO)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aD = x
		aE = h
		aF = aO
		goto d
	}
	y = bY
	goto q
r:
	if y != 0 {
		aC = y
		bv = h
		goto w
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b1 == 3 {
		goto H
	}
	ah = h
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	z = b5
	ai = ah
	goto s
H:
	aP = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(b2+20)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if b3 == 3 {
		aP = ag
		goto J
	}
	ah = ag
	goto I
t:
	b7 = m.G1
	if b7 == 2 {
		goto K
	}
	A = z
	aj = f
	B = f
	ak = f
	C = f
	aQ = 0
L:
	ci = m.G1
	if ci != 0 {
		goto M
	}
	D = 0
N:
	cj = m.G1
	if cj == 2 {
		goto O
	}
	p = f
P:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(p == aR) != 0 {
		goto Q
	}
	g = aj
R:
	c1 = m.G1
	if c1 == 0 {
		goto S
	}
	ap = A
	j = ak
T:
	c2 = m.G1
	if c2 == 0 {
		goto U
	}
	aq = ap
	F = D
V:
	c4 = m.G1
	if c4 == 0 {
		goto W
	}
	a6 = F
	a7 = C
X:
	ar = aq
	q = a6
	a8 = B
	G = a7
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
	d = ar
	H = a8
aa:
	c7 = m.G1
	if c7 == 0 {
		goto ab
	}
	I = d
ac:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(p == 1) != 0 {
		goto ad
	}
ae:
	J = I
e:
	dc = m.G1
	if dc == 0 {
		goto af
	}
	bg = J
	bh = q
	bi = H
	bj = G
ag:
	at = bg
	au = bh
	av = bi
	aw = bj
ah:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(p == 2) != 0 {
		goto ai
	}
	ax = au
aj:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 3) != 0 {
		goto ak
	}
al:
	bs = ax
am:
	d1 = m.G1
	if d1 == 0 {
		bt = bs
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = 1
	eb = m.G1
	if eb == bu {
		aD = z
		aE = ai
		aF = bu
		goto d
	}
	aB = bt
	goto u
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ad
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ac
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 24
	bt = 0
	goto g
K:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = cc
	aj = cd
	B = ce
	ak = cf
	C = cg
	aQ = ch
	goto L
M:
	D = aQ
	goto N
O:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	p = cp
	goto P
Q:
	al = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	aT = al
	am = al
ao:
	cy = m.G1
	if cy == 2 {
		goto ap
	}
	an = al
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	E = aT
as:
	cH = m.G1
	aU = 0
	if base.B2i32(cH == aU)|base.B2i32(an == aU) != 0 {
		goto at
	}
	e = E
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	ao = am
aw:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(an == 1) != 0 {
		goto ax
	}
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c0 = m.G1
	if c0 == 1 {
		X = A
		Y = D
		Z = aj
		aa = B
		ab = ak
		ac = C
		ad = 0
		goto a
	}
	g = a0
	goto R
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)))
	cx = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = cw
	am = cx
	goto ao
i:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aY
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	a0 = 0
	goto h
ap:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	an = cE
	goto aq
ar:
	cG = *(*int32)(unsafe.Add(a, _consts[71]))
	E = cG
	goto as
at:
	m.StepsLeft = b - 1
	cI = Fn2815(m, E, 8, 40)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aW = E
		aX = am
		aY = 0
		goto i
	}
	e = cI
	goto au
av:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cL | 16777216
	ao = e + 16
	goto aw
ax:
	m.StepsLeft = b - 1
	cN = Fn5804(m, ao, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cO = m.G1
	if cO == aV {
		aW = e
		aX = ao
		aY = aV
		goto i
	}
	goto ay
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	a0 = e
	goto h
S:
	a1 = 4
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(g+a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(A+a1)))
	ap = base.B2i32(a3 == a2)
	j = a3
	goto T
U:
	if ap != 0 {
		bs = D
		goto am
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	aq = a4
	F = base.B2i32(c3 == 0)
	goto V
W:
	if F != 0 {
		at = aq
		au = F
		av = B
		aw = C
		goto ah
	}
	a5 = 0
	a6 = a5
	a7 = a5
	goto X
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q+c6)))
	d = a9
	H = base.B2i32(a9 == 0)
	goto aa
ab:
	if H != 0 {
		J = d
		goto e
	}
	if base.B2i32(d&14 == 0)&base.B2i32(174 < uint32(d)) == 0 {
		J = d
		goto e
	}
	if base.B2i32(uint32(d-3904) < 144) == 0 {
		J = d
		goto e
	}
	if d&1 != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	c8 = Fn6298(m, d)
	a = m.M
	b = m.StepsLeft
	ba = c8
aB:
	I = ba
	goto ac
aA:
	ba = d<<8 | 14
	goto aB
ad:
	m.StepsLeft = b - 1
	da = Fn3101(m, g, I, 4073, 0)
	a = m.M
	b = m.StepsLeft
	bb = 1
	db = m.G1
	if db == bb {
		X = I
		Y = q
		Z = g
		aa = H
		ab = j
		ac = G
		ad = bb
		goto a
	}
	goto ae
af:
	bc = 4
	bd = q + bc
	K = G + 1
	as = *(*int32)(unsafe.Add(a, uint32(j+bc)))
	be = *(*int32)(unsafe.Add(a, uint32(as+8)))
	bf = base.B2i32(uint32(K) < uint32(be))
	if uint32(K) < uint32(be) {
		ar = as
		q = bd
		a8 = bf
		G = K
		goto Y
	}
	bg = as
	bh = bd
	bi = bf
	bj = K
	goto ag
ai:
	m.StepsLeft = b - 1
	de = Fn3137(m, g)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		X = at
		Y = au
		Z = g
		aa = av
		ab = j
		ac = aw
		ad = 2
		goto a
	}
	ax = de
	goto aj
ak:
	ay = 0
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	c = g
	bk = ay
	r = ay
aD:
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	s = ay
aF:
	dw = m.G1
	if dw != 0 {
		goto aG
	}
	t = base.B2i32(c == 0)
aH:
	dx = m.G1
	if dx == 0 {
		goto aI
	}
	N = t
	O = r
aJ:
	dy = m.G1
	if O != 0 {
		goto aK
	}
	bl = 1
aL:
	if bl != 0 {
		goto aM
	}
	k = N
aN:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto aO
	}
	P = base.B2i32(uint32(k) < 33554432)
aP:
	if P != 0 {
		goto aQ
	}
	bo = 1
aR:
	if bo != 0 {
		goto aS
	}
aT:
	dI = m.G1
	if dI == 0 {
		goto aU
	}
	Q = k
	R = P
aV:
	dK = m.G1
	if R != 0 {
		goto aW
	}
	br = 1
aX:
	if br != 0 {
		goto aY
	}
aZ:
	dN = m.G1
	if dN == 0 {
		goto b
	}
	S = Q
	T = R
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(s == 3) != 0 {
		goto a0
	}
a1:
	dQ = m.G1
	if dQ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d0 = m.G1
	if d0 == 1 {
		X = at
		Y = ax
		Z = g
		aa = av
		ab = j
		ac = aw
		ad = 3
		goto a
	}
	goto al
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	dn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	do = *(*int32)(unsafe.Add(a, uint32(az)+8))
	c = dm
	bk = dn
	r = do
	goto aD
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = W
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = c
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = V
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	goto b
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	s = dv
	goto aF
aG:
	t = bk
	goto aH
aI:
	if t != 0 {
		S = t
		T = r
		goto f
	}
	if c&3 != 0 {
		S = t
		T = r
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		S = L
		T = r
		goto f
	}
	N = L
	O = base.B2i32(L&16415 != 16389)
	goto aJ
aK:
	bl = dy
	goto aL
aM:
	dz = m.G1
	bm = 0
	if base.B2i32(dz == bm)|base.B2i32(s == bm) != 0 {
		goto a3
	}
a4:
	dB = m.G1
	if dB != 0 {
		goto a5
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = dC
a6:
	k = bn
	goto aN
a3:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		U = N
		V = O
		W = 0
		goto c
	}
	goto a4
a5:
	bn = N
	goto a6
aO:
	P = O
	goto aP
aQ:
	bo = dD
	goto aR
aS:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 1) != 0 {
		goto a7
	}
a8:
	dH = m.G1
	if dH == 0 {
		goto b
	}
	goto aT
a7:
	m.StepsLeft = b - 1
	Fn3086(m, c, 1936, 0)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dG = m.G1
	if dG == bp {
		U = k
		V = P
		W = bp
		goto c
	}
	goto a8
aU:
	if k&32768 != 0 {
		bq = c + 16
		m.StepsLeft = b - 1
		Fn5813(m, bq)
		a = m.M
		b = m.StepsLeft
		dJ = *(*int32)(unsafe.Add(a, uint32(c)))
		Q = bq
		R = base.B2i32(dJ&-33521664 != 32768)
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k & 16809983
	goto b
aW:
	br = dK
	goto aX
aY:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(s == 2) != 0 {
		goto a9
	}
ba:
	goto aZ
a9:
	m.StepsLeft = b - 1
	Fn5845(m, Q)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		U = Q
		V = R
		W = 2
		goto c
	}
	goto ba
a0:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		U = S
		V = T
		W = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1036558
	goto y
z:
	bw = 1
	m.StepsLeft = b - 1
	ef = Fn1416(m, bw, o)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bw {
		aD = aC
		aE = bv
		aF = 2
		goto d
	}
	bx = ef
	goto A
B:
	m.G0 = o + 16
	m.StepsLeft = b
	return by
}
func Fn5043(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bv, bw, bx, by, bz, d, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, h, aG, aH, aj, aI, ak, aJ, al, am, aK, an, bL, bM, bN int32
	var bO, bP, bQ, bR, i, bS, bT, aL, o, ao, bU, bV, bW, bX, bY, aM int32
	var bZ, j, ap, f, b0, aq, b1, ar, aN, as, aO, b2, L, b3, at, b4 int32
	var b5, aP, aQ, b6, aR, aS, aT, N, au, k, av, b7, aU, p, aV, q int32
	var r, s, l, aW, b8, b9, aX, O, P, ca, t, cb, aY, cc, aZ, a0 int32
	var a1, u, n, v, a2, a3, cd, ce, cf, Q, w, cg, a4, ch, ci, aw int32
	var cj, R, ck, cl, cm, S, cn, co, T, U, cp, a5, cq, ax, V, cr int32
	var a6, W, a7, a8, a9, ba, bb, cs, ct, bc, X, g, x, y, z, cu int32
	var Y, bd, be, bf, bg, ay, Z, aa, ab, ac, ad, cv, cw, bh, az, bi int32
	var cx, cy, aA, cz, bj, cA, ae, aB, cB, cC, af, cD, bk, cE, cF, aC int32
	var cG, bl, cH, aD, bm, ag, aE, A, cI, bn, bo, B, cJ, ah, cK, cL int32
	var cM, ai, bp, bq, br, bs, bt, cN, cO, bu, aF, cP, cQ, cR, C, D int32
	var E, F, G, H, I, J, K, cS, cT, cU, cV, cW, cX, e, cY, cZ int32
	var c0 int32
	c = 0
	bv = m.G1
	if bv == 2 {
		goto g
	}
	h = l0
	aG = c
	aH = c
	aj = c
	aI = c
	ak = c
	aJ = c
	al = c
	am = c
	aK = c
	an = c
h:
	bL = m.G1
	if bL == 2 {
		goto i
	}
	i = c
j:
	bS = m.G1
	if bS == 0 {
		goto k
	}
	ap = aG
	f = aI
l:
	b0 = m.G1
	if b0 == 0 {
		goto m
	}
	N = ap
	au = aH
	k = aJ
	av = aK
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	aU = al
	p = an
p:
	aV = N
	q = au
	r = aj
	s = ak
	l = aU
	aW = am
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	O = aV
	P = aW
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	a0 = O
	a1 = q
	u = P
u:
	n = a0
	v = a1
	a2 = r
	a3 = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto w
	}
	Q = a2
	w = a3
x:
	cg = m.G1
	a4 = 0
	if base.B2i32(cg == a4)|base.B2i32(i == a4) != 0 {
		goto y
	}
	aw = Q
z:
	cj = m.G1
	if cj != 0 {
		goto A
	}
	R = base.B2i32(aw == 0)
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	T = R
	U = w
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
F:
	ax = T
	V = U
e:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	a9 = n
	ba = v
	bb = ax
H:
	cs = m.G1
	if cs == 0 {
		goto I
	}
	bc = ba
J:
	X = a9
	g = bc
	x = bb
	y = V
	z = u
d:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	be = X
	bf = l
L:
	bg = be
	ay = g
	Z = x
	aa = y
	ab = bf
	ac = z
	ad = p
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	ae = bg
	aB = ay
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	af = ae
Q:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 2) != 0 {
		goto R
	}
	aC = af
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
U:
	bl = aC
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	ag = h
	aE = bl
	A = aB
X:
	cI = m.G1
	if ag != 0 {
		goto Y
	}
	bn = 1
Z:
	if bn != 0 {
		goto aa
	}
	bs = ag
	bt = aE
ab:
	cN = m.G1
	if cN == 0 {
		goto ac
	}
	aF = bt
ad:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
a:
	cR = m.G1
	if cR == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
g:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bA
	aG = bK
	aH = bB
	aj = bC
	aI = bD
	ak = bE
	aJ = bF
	al = bG
	am = bH
	aK = bI
	an = bJ
	goto h
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = K
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 44
	m.StepsLeft = b
	return
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	i = bR
	goto j
k:
	bT = m.G0
	aL = bT - 16
	m.G0 = aL
	o = 0
	ao = *(*int32)(unsafe.Add(a, _consts[61]))
	bU = *(*int32)(unsafe.Add(a, _consts[26]))
	if bU == o {
		goto ah
	}
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(ao+584)))
	if bW != 0 {
		j = o
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, _consts[80]))
	if bX != 0 {
		j = o
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bY&1 != 0 {
		j = o
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	if aM == 0 {
		j = 1
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM+332)))
	j = base.B2i32(bZ == 0)
c:
	ap = j
	f = aL
	goto l
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	if bV != 1 {
		j = o
		goto c
	}
	goto ai
m:
	if ap == 0 {
		goto aj
	}
ak:
	aR = *(*int32)(unsafe.Add(a, _consts[61]))
	aS = aR + 584
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = base.B2i32(aT == 0)
	au = aT
	k = aR
	av = aS
	goto n
aj:
	aq = 0
	b1 = m.G0
	ar = b1 - 16
	m.G0 = ar
	aN = *(*int32)(unsafe.Add(a, _consts[26]))
	if aN == aq {
		goto al
	}
	L = aN
am:
	if L != 0 {
		goto an
	}
ao:
	at = L
f:
	m.StepsLeft = b - 1
	b4 = Fn2800(m, at)
	a = m.M
	b = m.StepsLeft
	aP = b4
ap:
	aQ = 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aQ))))
	m.G0 = ar + aQ
	if int32(uint32(b6)>>7) == 0 {
		goto a
	}
	goto ak
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(L+328)))
	aP = b5
	goto ap
al:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	if as == 0 {
		at = aq
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if aO == 0 {
		at = aq
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	L = b2
	goto am
an:
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b3 == 0 {
		goto aq
	}
	goto ao
o:
	if N != 0 {
		bg = N
		ay = au
		Z = aj
		aa = ak
		ab = al
		ac = am
		ad = an
		goto M
	}
	aU = 0
	p = k + 580
	goto p
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(b9+l*12+8)))
	O = aX
	P = base.B2i32(aX == 0)
	goto s
t:
	if P != 0 {
		X = O
		g = q
		x = r
		y = s
		z = P
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(O+288)))
	cb = base.B2i32(t == 0)
	if t == 0 {
		X = cb
		g = q
		x = r
		y = s
		z = t
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[82]))
	cc = base.B2i32(aY <= 0)
	if aY <= 0 {
		X = cc
		g = q
		x = r
		y = s
		z = t
		goto d
	}
	aZ = 0
	a0 = aZ
	a1 = aZ
	u = t
	goto u
w:
	ce = *(*int32)(unsafe.Add(a, _consts[83]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+n)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cf
	Q = f + 8
	w = f + 12
	goto x
y:
	m.StepsLeft = b - 1
	ch = Fn5829(m, u, Q, w)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = h
		D = n
		E = v
		F = Q
		G = w
		H = l
		I = u
		J = p
		K = 0
		goto b
	}
	aw = ch
	goto z
A:
	R = aw
	goto B
C:
	if R != 0 {
		ax = R
		V = w
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	S = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	cn = base.B2i32(S == 0)
	if S == 0 {
		ax = S
		V = cn
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = S
	U = co
	goto D
E:
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cq = m.G1
	if cq == a5 {
		C = h
		D = n
		E = v
		F = T
		G = U
		H = l
		I = u
		J = p
		K = a5
		goto b
	}
	goto F
G:
	a6 = n + 4
	W = v + 1
	a7 = *(*int32)(unsafe.Add(a, _consts[82]))
	a8 = base.B2i32(W < a7)
	if W < a7 {
		n = a6
		v = W
		a2 = a8
		a3 = V
		goto v
	}
	a9 = a6
	ba = W
	bb = a8
	goto H
I:
	ct = *(*int32)(unsafe.Add(a, uint32(av)))
	bc = ct
	goto J
K:
	Y = l + 1
	bd = base.B2i32(uint32(Y) < uint32(g))
	if uint32(Y) < uint32(g) {
		aV = bd
		q = g
		r = x
		s = y
		l = Y
		aW = z
		goto q
	}
	be = bd
	bf = Y
	goto L
N:
	cw = *(*int32)(unsafe.Add(a, _consts[82]))
	if 0 < cw {
		goto ar
	}
	bj = ay
as:
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	cA = *(*int32)(unsafe.Add(a, _consts[84]))
	ae = base.B2i32(cA <= 16)
	aB = bj
	goto O
ar:
	bh = 0
	az = bh
	bi = bh
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, _consts[83]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+az)))
	m.StepsLeft = b - 1
	Fn2967(m, cy)
	a = m.M
	b = m.StepsLeft
	aA = bi + 1
	cz = *(*int32)(unsafe.Add(a, _consts[82]))
	if aA < cz {
		az = az + 4
		bi = aA
		goto at
	}
	bj = aA
	goto as
P:
	if ae != 0 {
		bl = ae
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 16
	cC = *(*int32)(unsafe.Add(a, _consts[83]))
	af = cC
	goto Q
R:
	bk = 16
	m.StepsLeft = b - 1
	cE = Fn2965(m, af, bk, 4, bk)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		C = h
		D = af
		E = aB
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = 2
		goto b
	}
	aC = cE
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[83])) = aC
	goto U
W:
	if h == 0 {
		goto a
	}
	aD = k + 8
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	ag = base.B2i32(bm == aD)
	aE = bm
	A = aD
	goto X
Y:
	bn = cI
	goto Z
aa:
	bo = ag
	B = aE
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ != 0 {
		goto av
	}
	ah = B - 268
aw:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 3) != 0 {
		goto ax
	}
ay:
	cM = m.G1
	if cM == 0 {
		goto az
	}
	bq = ah
	br = B
aA:
	bs = bq
	bt = br
	goto ab
av:
	ah = bo
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4980(m, ah)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		C = ah
		D = B
		E = A
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = 3
		goto b
	}
	goto ay
az:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	bp = base.B2i32(A != ai)
	if A != ai {
		bo = bp
		B = ai
		goto au
	}
	bq = bp
	br = ai
	goto aA
ac:
	cO = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if cO != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if bu == 0 {
		goto a
	}
	aF = bu
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4980(m, aF)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		C = bs
		D = aF
		E = A
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = 4
		goto b
	}
	goto a
af:
	m.G0 = f + 16
	goto ag
}
func Fn5097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bq, br, bs, bt, bu, g, bv, bw, bx, by, bz, bA, bB, d, C int32
	var u, aA, aB, aC, Z, bC, bD, bE, bF, bG, bH, bI, h, bJ, bK, aa int32
	var aD, bL, bM, ab, aE, bN, ac, bO, O, c, ad, D, bP, aF, P, E int32
	var F, bQ, Q, bR, aG, aH, bS, bT, bU, bV, bW, ae, bX, bY, bZ, R int32
	var af, aI, b0, b1, b2, b3, b4, b5, b6, aJ, b7, b8, aK, w, b9, aL int32
	var aM, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ag, ck, cl, cm, cn int32
	var co, aN, aO, ah, cp, aP, cq, cr, ai, cs, aQ, e, ct, aj, aR, aS int32
	var aT, cu, aU, aV, ak, f, j, cv, cw, cx, S, cy, cz, aW, aX, al int32
	var cA, cB, cC, am, cD, G, cE, aY, cF, cG, cH, aZ, an, cI, cJ, cK int32
	var ao, cL, T, cM, cN, cO, U, cP, x, cQ, a0, a1, a2, a3, a4, cR int32
	var cS, ap, cT, cU, cV, k, l, n, o, p, q, cW, cX, cY, cZ, c0 int32
	var c1, i, c2, c3, c4 int32
	var a5, c5, c6, y, z, c7, aq, V, a6, H, a7, ar, a8, a9, ba, bb int64
	var as, W, bc, I, bd, at, be, bf, bg, bh, au, bi, c8, bj, bk, c9 int64
	var bl, av, J, X, aw, da, K, bm, ax, ay, az, L, r, A, db, v int64
	var bn, N, Y, bo, bp, s, t int64
	B = 0
	a5 = 0
	bq = m.G1
	if bq == 2 {
		goto g
	}
	d = l0
	C = l1
	u = l2
	aA = B
	aB = B
	aC = B
	Z = B
	y = a5
	z = a5
h:
	bC = m.G1
	if bC == 2 {
		goto i
	}
	h = B
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	O = C
	c = aA
	ad = aB
	D = aC
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	P = O
	E = ad
	F = Z
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	Q = P
p:
	bR = m.G1
	aG = 0
	if base.B2i32(bR == aG)|base.B2i32(h == aG) != 0 {
		goto q
	}
r:
	co = m.G1
	if co == 0 {
		goto s
	}
	ah = Q
	X = y
	aw = z
t:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	K = aw
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	ai = ah
	ay = X
	az = K
c:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aQ = ai
y:
	e = aQ
	L = ay
	r = az
d:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	ak = u
	f = E
	j = F
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	S = ak
C:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto D
	}
	aW = base.B2i32(S != 10)
E:
	if aW != 0 {
		goto F
	}
	aX = 1
G:
	if aX == 0 {
		x = S
		Y = L
		goto b
	}
	al = S
	A = L
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	am = al
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	G = am
L:
	cE = m.G1
	if G != 0 {
		goto M
	}
	aY = 1
N:
	if aY == 0 {
		T = G
		N = A
		goto e
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	v = A
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	an = G
R:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	ao = an
T:
	cL = m.G1
	if cL == 0 {
		x = ao
		Y = v
		goto b
	}
	T = ao
	N = v
e:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
	U = T
V:
	cP = m.G1
	if base.B2i32(cP == 0)&base.B2i32(U == 10) != 0 {
		al = U
		A = N
		goto H
	}
	x = U
	Y = N
b:
	cQ = m.G1
	if cQ == 0 {
		goto W
	}
	a1 = e
	a2 = x
	a3 = f
	a4 = j
	bo = Y
	bp = r
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	ap = d
Z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 44
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bv
	C = bB
	u = bw
	aA = bx
	aB = by
	aC = bz
	Z = bA
	y = c5
	z = c6
	goto h
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = q
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = p
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 44
	m.StepsLeft = b
	return 0
i:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto j
k:
	bK = m.G0
	aa = bK + -64
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = C
	aD = C + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if bL&1 == 0 {
		goto ad
	}
	ab = aD
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aE != 0 {
		goto af
	}
	ac = 0
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	O = base.B2i32(ac != bO)
	c = aa
	ad = ac
	D = ab
	goto l
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	ab = bM
	goto ae
af:
	bN = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	ac = bN
	goto ag
m:
	if O != 0 {
		a1 = O
		a2 = u
		a3 = ad
		a4 = Z
		bo = y
		bp = z
		goto X
	}
	aF = 0
	P = aF
	E = aF
	F = u - 1
	goto n
o:
	switch F {
	case 0:
		ai = P
		ay = y
		az = z
		goto c
	case 1:
		e = P
		L = y
		r = z
		goto d
	default:
	}
	Q = c + 48
	goto p
q:
	aH = 0
	bS = m.G1
	if bS == 2 {
		goto ah
	}
	R = Q
	af = u
	aI = aH
ai:
	b0 = m.G1
	if b0 == 2 {
		goto aj
	}
	aJ = aH
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
	w = aI
am:
	b9 = m.G1
	aL = 0
	if base.B2i32(b9 == aL)|base.B2i32(aJ == aL) != 0 {
		goto an
	}
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
f:
	cn = m.G1
	if cn == 1 {
		k = d
		l = Q
		n = u
		o = E
		p = F
		s = y
		t = z
		q = 0
		goto a
	}
	goto r
ah:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	R = bX
	af = bY
	aI = bZ
	goto ai
aq:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = R
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = w
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	goto f
aj:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aJ = b6
	goto ak
al:
	b8 = m.G0
	aK = b8 - 16
	m.G0 = aK
	w = aK
	goto am
an:
	aM = 1
	m.StepsLeft = b - 1
	Fn6581(m, w, af, aM)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aM {
		goto aq
	}
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(R))) = c7
	cd = base.I32_div_s(cc, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_s(cd)
	m.G0 = w + 16
	goto f
s:
	aN = c + 16
	aq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	V = 0
	a6 = 1000000000
	H = 32
	a7 = int64(uint64(aq) >> (uint(H) % 64))
	ar = 4294967295
	a8 = aq & ar
	a9 = a6 * a8
	ba = int64(uint64(a9)>>(uint(H)%64)) + a6*a7
	bb = a8*V + ba&ar
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aq*V + V + V*a7 + int64(uint64(ba)>>(uint(H)%64)) + int64(uint64(bb)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(aN))) = a9&ar | bb<<(uint(H)%64)
	as = *(*int64)(unsafe.Add(a, uint32(c)+56))
	W = 0
	bc = 1000
	I = 32
	bd = int64(uint64(as) >> (uint(I) % 64))
	at = 4294967295
	be = as & at
	bf = bc * be
	bg = int64(uint64(bf)>>(uint(I)%64)) + bc*bd
	bh = be*W + bg&at
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as*W + W + W*bd + int64(uint64(bg)>>(uint(I)%64)) + int64(uint64(bh)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bf&at | bh<<(uint(I)%64)
	au = -1
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	c8 = *(*int64)(unsafe.Add(a, uint32(c)))
	bj = bi + c8
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	bk = bj
as:
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if c9 != 0 {
		goto at
	}
	bl = bk
au:
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if av != 0 {
		goto av
	}
	J = bl
aw:
	aO = base.B2i32(J == 0)
	if J == 0 {
		ai = aO
		ay = J
		az = av
		goto c
	}
	ah = aO
	X = J
	aw = av
	goto t
ar:
	bk = au
	goto as
at:
	bl = au
	goto au
av:
	J = au
	goto aw
u:
	m.StepsLeft = b - 1
	da = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cq = m.G1
	if cq == aP {
		k = d
		l = ah
		n = u
		o = E
		p = F
		s = X
		t = aw
		q = aP
		goto a
	}
	K = da
	goto v
w:
	bm = X + K
	if uint64(bm) < uint64(K) {
		goto ax
	}
	ax = bm
ay:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax
	e = c + 32
	L = ax
	r = K
	goto d
ax:
	ax = -1
	goto ay
x:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aQ = c + 32
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aR = 0
	aS = base.B2i32(aj == aR)
	if aS == aR {
		goto az
	}
	aU = aj
	aV = E
aA:
	ak = aU
	f = aV
	j = aS
	goto A
az:
	aT = aj + 12
	cu = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = aT
	aV = cu
	goto aA
B:
	m.StepsLeft = b - 1
	cw = Fn4989(m, f, D)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = d
		l = e
		n = ak
		o = f
		p = j
		s = L
		t = r
		q = 2
		goto a
	}
	S = cw
	goto C
D:
	aW = j
	goto E
F:
	aX = cy
	goto G
I:
	m.StepsLeft = b - 1
	cB = Fn4990(m, d, f, e)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		k = d
		l = e
		n = al
		o = f
		p = j
		s = A
		t = r
		q = 3
		goto a
	}
	am = cB
	goto J
K:
	if am != 0 {
		G = base.B2i32(e == 0)
		goto L
	}
	x = 10
	Y = A
	goto b
M:
	aY = cE
	goto N
O:
	m.StepsLeft = b - 1
	db = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = d
		l = e
		n = G
		o = f
		p = j
		s = A
		t = r
		q = 4
		goto a
	}
	v = db
	goto P
Q:
	bn = *(*int64)(unsafe.Add(a, uint32(e)))
	aZ = base.B2i32(uint64(v) < uint64(bn))
	if uint64(v) < uint64(bn) {
		T = aZ
		N = v
		goto e
	}
	an = aZ
	goto R
S:
	m.StepsLeft = b - 1
	cJ = Fn4989(m, f, D)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		k = d
		l = e
		n = an
		o = f
		p = j
		s = v
		t = r
		q = 5
		goto a
	}
	ao = cJ
	goto T
U:
	m.StepsLeft = b - 1
	cN = Fn4989(m, f, D)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = d
		l = e
		n = T
		o = f
		p = j
		s = N
		t = r
		q = 6
		goto a
	}
	U = cN
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	m.G0 = c - -64
	if x == 10 {
		goto aB
	}
	a0 = x
aC:
	m.StepsLeft = b
	return a0
aB:
	a0 = 2
	goto aC
Y:
	cS = *(*int32)(unsafe.Add(a, _consts[85]))
	ap = cS
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 16786040, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = ap
		l = a1
		n = a2
		o = a3
		p = a4
		s = bo
		t = bp
		q = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cS, cT, cU, cV, cW, z, cX, cY, cZ, c0, c1, f, i, bK, W int32
	var X, c2, c3, c4, c5, c6, c7, c8, l, c9, Y, da, bL, db, bM, Z int32
	var dc, bN, dd, de, aa, G, H, I, df, bO, dg, dh, ar, di, a4, dj int32
	var dk, dl, dm, dn, as, do, dp, dq, dr, J, A, bP, bQ, ds, dt, du int32
	var dv, dw, dx, dy, ab, dz, dA, bR, j, at, dB, bS, dC, bT, dD, dE int32
	var a5, dF, n, dG, ac, dH, dI, dJ, dK, bU, dL, a6, dM, ad, dN, au int32
	var av, dO, dP, dQ, dR, dS, aw, dT, bV, dU, dV, bW, a7, dW, ax, ay int32
	var az, aA, dX, dY, dZ, d0, d1, d2, aB, d3, d4, d5, bX, bY, d6, aC int32
	var d7, d8, aD, d9, ea, eb, a8, ec, o, k, bZ, aE, B, ed, ee, ae int32
	var ef, b0, g, a9, eg, eh, b1, b2, ei, p, b3, ej, b4, b5, b6, K int32
	var L, af, ag, ek, b7, el, em, en, eo, ep, ba, eq, er, c, b8, es int32
	var et, eu, ev, ew, ex, ey, N, ez, bb, eA, eB, b9, ca, bc, eC, cb int32
	var eD, eE, cc, eF, eG, O, eH, eI, cd, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, ce, eS, eT, cf, eU, ah, ai, eV, eW, eX, eY, eZ, e0, bd int32
	var e1, e2, e3, e4, e5, e6, aj, e7, cg, e8, e9, fa, fb, fc, be, fd int32
	var fe, d, ch, ff, fg, fh, fi, fj, fk, fl, P, fm, bf, fn, fo, ci int32
	var cj, bg, fp, ck, fq, fr, cl, fs, ft, Q, fu, fv, cm, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, cn, fF, fG, co, fH, ak, al, fI, fJ, fK int32
	var fL, fM, fN, bh, fO, fP, fQ, fR, fS, aF, am, aG, fT, fU, cp, bi int32
	var bj, fV, cq, bk, fW, aH, fX, fY, fZ, f0, f1, aI, f2, f3, f4, cr int32
	var cs, ct, f5, f6, f7, f8, f9, ga, gb, bl, gc, gd, bm, cu, ge, aJ int32
	var aK, bn, gf, cv, gg, gh, y, gi, bo, gj, gk, gl, cw, gm, gn, cx int32
	var cy, cz, gp, gq, gr, gs, gt, gu, aL, gv, gw, gx, cA, gy, bp, gz int32
	var R, cB, cC, cD, gA, cE, gB, cF, gC, gD, gE, aM, aN, aO, aP, gF int32
	var gG, gH, bq, gI, S, an, aQ, aR, aS, gJ, cG, gK, gL, gM, gN, gO int32
	var aT, gP, gQ, gR, gS, br, bs, bt, cH, gT, gU, gV, gW, gX, gY, gZ int32
	var bu, g0, g1, T, aU, aV, C, g2, cI, g3, g4, g5, g6, bv, g7, bw int32
	var g8, g9, cJ, ha, cK, cL, hb, hc, hd, he, hf, hg, aW, hh, hi, hj int32
	var cM, hk, cN, hl, q, r, s, t, u, v, hm, hn, ho, hp, hq, hr int32
	var D, hs, ht, hu int32
	var cO, hv, hw, h, e, hx, E, hy, hz, bx, by, hA, bz, bA, cP, hB float64
	var ao, U, aX, hC, F, hD, hE, bB, bC, hF, bD, bE, cQ, hG, ap, V float64
	var aY, aZ, a0, hH, cR, bF, bG, hI, a1, hJ, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cO = float64(0)
	cS = m.G1
	if cS == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	X = aq
	h = cO
	e = cO
u:
	c2 = m.G1
	if c2 == 2 {
		goto v
	}
	l = aq
w:
	c9 = m.G1
	if c9 != 0 {
		goto x
	}
	Y = i & 1
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	df = m.G1
	bO = 0
	if base.B2i32(df == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	aD = aa
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	o = a8
	k = aC
	bZ = G
	aE = H
	B = I
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ae = bZ
M:
	ef = m.G1
	if ef == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	aj = o
U:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fS = m.G1
	if fS == 0 {
		cp = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aG = ag
	aZ = aX
	a0 = aY
l:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cR = aZ
Z:
	cp = aF
	bi = am
	bj = aG
	bF = a0
	bG = cR
X:
	fV = m.G1
	if fV == 0 {
		goto aa
	}
	bk = cp
	a1 = bG
ab:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gz = m.G1
	if gz == 0 {
		goto ae
	}
	R = bp
	cB = g
	cC = bi
	cD = bj
	bI = a1
	bJ = bF
af:
	gA = m.G1
	if gA == 0 {
		goto ag
	}
	aM = k
	aN = cB
	aO = cC
	aP = cD
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gI = m.G1
	if gI == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	aS = aP
	a2 = bI
	a3 = bJ
j:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cN = S
am:
	hl = m.G1
	if hl == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 36
	cW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hv = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hw = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cX
	i = c1
	bK = cY
	W = cZ
	X = c0
	h = hv
	e = hw
	goto u
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = v
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
v:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	l = c8
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	dc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	dd = *(*int32)(unsafe.Add(a, uint32(bN)))
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = de
	H = dc
	I = dd
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	db = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		bZ = db
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 18652948
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 18654428
at:
	Z = bM
	goto g
ar:
	Z = 18652944
	goto g
aq:
	Z = 18652940
	goto g
as:
	bM = 18652876
	goto at
B:
	m.StepsLeft = b - 1
	dg = Fn4266(m, i, I)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		q = aa
		r = i
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 0
		goto a
	}
	ar = dg
	goto C
D:
	a4 = 0
	dj = m.G1
	if dj == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	ds = m.G1
	if ds == 2 {
		goto aw
	}
	ab = a4
ax:
	dz = m.G1
	if dz == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dB = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dG = m.G1
	if dG != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
aH:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dM = m.G1
	if dM == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dN = m.G1
	if dN == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	aw = au
aP:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bW = aw
aR:
	a7 = bW
n:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bY = 1
	d6 = m.G1
	if d6 == bY {
		q = aa
		r = ar
		s = G
		t = H
		u = I
		w = h
		x = e
		v = bY
		goto a
	}
	aC = bX
	goto E
au:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	dp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = do
	A = dr
	bP = dp
	bQ = dq
	goto av
h:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bX = 0
	goto o
aw:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ab = dy
	goto ax
ay:
	dA = m.G0
	bR = dA - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dB
	goto aB
aC:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dF = m.G1
	if dF == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dD = Fn4271(m, J, A)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dD
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if dI&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dK = Fn1659(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dL = m.G1
	if dL == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dK
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4236(m, au, av)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dS
	goto aP
aQ:
	bV = 1
	m.StepsLeft = b - 1
	dU = Fn6978(m, aw, 43, bV, j)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == bV {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bW = dU
	goto aR
aS:
	m.G0 = j + 16
	bX = a7
	goto o
F:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = d8
	goto G
H:
	m.StepsLeft = b - 1
	ea = Fn5226(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		q = aD
		r = aC
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 2
		goto a
	}
	a8 = ea
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = ee&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		aS = B
		a2 = h
		a3 = e
		goto j
	case 11:
		R = o
		cB = ae
		cC = aE
		cD = B
		bI = h
		bJ = e
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b0
	a9 = b0 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b3 = p & 1
	if b3 != 0 {
		aF = o
		am = p
		aG = b3
		aZ = h
		a0 = e
		goto l
	}
	ej = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = ej
		goto d
	}
	b4 = p & 2
	if b4 != 0 {
		K = p
		L = b4
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = base.B2i32(b5&31 == 10)
	if b5&31 == 10 {
		aF = o
		am = p
		aG = b6
		aZ = h
		a0 = e
		goto l
	}
	K = p
	L = b6
d:
	af = K
	ag = L
	goto Q
aV:
	eh = base.B2i32(g == 0)
	if g == 0 {
		K = eh
		L = B
		goto d
	}
	b1 = g & 2
	if b1 != 0 {
		K = b1
		L = B
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = base.B2i32(b2&31 != 10)
	if b2&31 != 10 {
		K = ei
		L = B
		goto d
	}
	goto aW
R:
	b7 = 0
	el = m.G1
	if el == 2 {
		goto aX
	}
	c = g
	b8 = b7
	E = float64(0)
aY:
	es = m.G1
	if es == 2 {
		goto aZ
	}
	N = b7
a0:
	ez = m.G1
	if ez != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
	bc = bb
a4:
	eC = m.G1
	cb = 0
	if base.B2i32(eC == cb)|base.B2i32(N == cb) != 0 {
		goto a5
	}
a6:
	eE = m.G1
	if eE == 0 {
		goto a7
	}
	cc = bc
a8:
	eF = m.G1
	if eF == 0 {
		goto a9
	}
	O = cc
ba:
	eH = m.G1
	if eH == 0 {
		goto bb
	}
bc:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	by = bx
bg:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eN = m.G1
	if eN == 0 {
		goto bj
	}
	bA = bz
bk:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eQ = m.G1
	if eQ == 0 {
		goto bn
	}
	cP = bA
bo:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cf = c
bq:
	eU = m.G1
	if eU == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e4 = m.G1
	if e4 == 1 {
		q = o
		r = k
		s = g
		t = af
		u = ag
		w = h
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ba)))
	er = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hx = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	c = eq
	b8 = er
	E = hx
	goto aY
e:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = ai
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	U = float64(0)
	goto b
aZ:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	N = ey
	goto a0
a1:
	bb = b8
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	b9 = 0
	ca = base.B2i32(c&1 == b9)
	if ca == b9 {
		goto bu
	}
	bc = ca
	goto a4
bs:
	eB = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cc = eB
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eG&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cP = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hy = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hy
	goto b
bd:
	m.StepsLeft = b - 1
	hz = Fn1650(m, c)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eJ = m.G1
	if eJ == cd {
		ah = O
		ao = E
		ai = cd
		goto e
	}
	bx = hz
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hA = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hA
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ce = 4
	m.StepsLeft = b - 1
	eS = Fn4447(m, c, ce, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ah = O
		ao = cP
		ai = ce
		goto e
	}
	cf = eS
	goto bq
br:
	hB = *(*float64)(unsafe.Add(a, uint32(cf+12)))
	U = hB
	goto b
T:
	e6 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e6
	goto U
V:
	cg = 0
	e8 = m.G1
	if e8 == 2 {
		goto bw
	}
	d = aj
	ch = cg
	F = float64(0)
bx:
	ff = m.G1
	if ff == 2 {
		goto by
	}
	P = cg
bz:
	fm = m.G1
	if fm != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fn = m.G1
	if fn == 0 {
		goto bC
	}
	bg = bf
bD:
	fp = m.G1
	ck = 0
	if base.B2i32(fp == ck)|base.B2i32(P == ck) != 0 {
		goto bE
	}
bF:
	fr = m.G1
	if fr == 0 {
		goto bG
	}
	cl = bg
bH:
	fs = m.G1
	if fs == 0 {
		goto bI
	}
	Q = cl
bJ:
	fu = m.G1
	if fu == 0 {
		goto bK
	}
bL:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fx = m.G1
	if fx == 0 {
		goto bO
	}
	bC = bB
bP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fA = m.G1
	if fA == 0 {
		goto bS
	}
	bE = bD
bT:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fD = m.G1
	if fD == 0 {
		goto bW
	}
	cQ = bE
bX:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	co = d
bZ:
	fH = m.G1
	if fH == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fR = m.G1
	if fR == 1 {
		q = aj
		r = k
		s = g
		t = af
		u = ag
		w = aX
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hC = *(*float64)(unsafe.Add(a, uint32(be)+8))
	d = fd
	ch = fe
	F = hC
	goto bx
f:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = al
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	V = float64(0)
	goto c
by:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	P = fl
	goto bz
bA:
	bf = ch
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	ci = 0
	cj = base.B2i32(d&1 == ci)
	if cj == ci {
		goto b3
	}
	bg = cj
	goto bD
b1:
	fo = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cl = fo
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ft&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cQ = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hD = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hD
	goto c
bM:
	m.StepsLeft = b - 1
	hE = Fn1650(m, d)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fw = m.G1
	if fw == cm {
		ak = Q
		ap = F
		al = cm
		goto f
	}
	bB = hE
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hF = Fn4468(m, d)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hF
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cn = 4
	m.StepsLeft = b - 1
	fF = Fn4447(m, d, cn, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ak = Q
		ap = cQ
		al = cn
		goto f
	}
	co = fF
	goto bZ
b0:
	hG = *(*float64)(unsafe.Add(a, uint32(co+12)))
	V = hG
	goto c
Y:
	m.StepsLeft = b - 1
	hH = Fn4295(m, g, am)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		q = aF
		r = k
		s = g
		t = am
		u = aG
		w = aZ
		x = a0
		v = 5
		goto a
	}
	cR = hH
	goto Z
aa:
	cq = k + 12
	hI = *(*float64)(unsafe.Add(a, uint32(cq)))
	bk = cq
	a1 = base.F64_add(bG, hI)
	goto ab
ac:
	aH = 0
	fX = m.G1
	if fX == 2 {
		goto b5
	}
	bH = a1
	cr = aH
	cs = aH
	ct = aH
b6:
	f5 = m.G1
	if f5 == 2 {
		goto b7
	}
	bl = aH
b8:
	gc = m.G1
	if gc == 0 {
		goto b9
	}
	aJ = cr
	aK = cs
	bn = ct
ca:
	gf = m.G1
	cv = 0
	if base.B2i32(gf == cv)|base.B2i32(bl == cv) != 0 {
		goto cb
	}
	y = aJ
cc:
	gi = m.G1
	if gi == 0 {
		goto cd
	}
	bo = aK
ce:
	gj = m.G1
	if gj == 0 {
		goto cf
	}
cg:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gn = m.G1
	if gn == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		q = bk
		r = k
		s = g
		t = bi
		u = bj
		w = a1
		x = bF
		v = 6
		goto a
	}
	bp = cA
	goto ad
b5:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f1)))
	hJ = *(*float64)(unsafe.Add(a, uint32(aI)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hJ
	cr = f4
	cs = f2
	ct = f3
	goto b6
q:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cz
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 20
	cA = 0
	goto p
b7:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bl = gb
	goto b8
b9:
	gd = m.G0
	bm = gd - 16
	m.G0 = bm
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cu
	ge = *(*int32)(unsafe.Add(a, _consts[32]))
	aJ = cu
	aK = ge
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gg = Fn2814(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		cx = aJ
		cy = aK
		cz = 0
		goto q
	}
	y = gg
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gk&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn6784(m, y)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gm = m.G1
	if gm == cw {
		cx = y
		cy = bo
		cz = cw
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cA = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cE = 12
	gB = *(*int32)(unsafe.Add(a, uint32(R+cE)))
	cF = 16
	gC = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	gD = *(*int32)(unsafe.Add(a, uint32(k+cE)))
	gE = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	aM = gE
	aN = gB
	aO = gC
	aP = gD
	goto ah
ai:
	m.StepsLeft = b - 1
	gG = Fn5227(m, R, aN, aO, aP, aM, 43)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		u = aP
		w = bI
		x = bJ
		v = 7
		goto a
	}
	bq = gG
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cG = 0
	gK = m.G1
	if gK == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 43
	cH = cG
ck:
	gT = m.G1
	if gT == 2 {
		goto cl
	}
	bu = cG
cm:
	g0 = m.G1
	if g0 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cH
co:
	g2 = m.G1
	cI = 0
	if base.B2i32(g2 == cI)|base.B2i32(bu == cI) != 0 {
		goto cp
	}
cq:
	g4 = m.G1
	if g4 == 0 {
		goto cr
	}
	bv = aU
cs:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cJ = aV
cu:
	ha = m.G1
	if ha == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hk = m.G1
	if hk == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		u = aS
		w = a2
		x = a3
		v = 8
		goto a
	}
	cN = cM
	goto am
cj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(aT)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gP
	bs = gQ
	bt = gR
	cH = gS
	goto ck
s:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cL
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cK
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cM = 0
	goto r
cl:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bu = gZ
	goto cm
cn:
	g1 = m.G0
	T = g1 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4236(m, aU, aV)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		cK = aU
		cL = 0
		goto s
	}
	goto cq
cr:
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g6
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	g8 = Fn6978(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == bw {
		cK = bv
		cL = bw
		goto s
	}
	cJ = g8
	goto cu
cv:
	m.G0 = C + 16
	cM = cJ
	goto r
an:
	m.StepsLeft = b
	return cN
}
func Fn5228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cS, cT, cU, cV, cW, z, cX, cY, cZ, c0, c1, f, i, bK, W int32
	var X, c2, c3, c4, c5, c6, c7, c8, l, c9, Y, da, bL, db, bM, Z int32
	var dc, bN, dd, de, aa, G, H, I, df, bO, dg, dh, ar, di, a4, dj int32
	var dk, dl, dm, dn, as, do, dp, dq, dr, J, A, bP, bQ, ds, dt, du int32
	var dv, dw, dx, dy, ab, dz, dA, bR, j, at, dB, bS, dC, bT, dD, dE int32
	var a5, dF, n, dG, ac, dH, dI, dJ, dK, bU, dL, a6, dM, ad, dN, au int32
	var av, dO, dP, dQ, dR, dS, aw, dT, bV, dU, dV, bW, a7, dW, ax, ay int32
	var az, aA, dX, dY, dZ, d0, d1, d2, aB, d3, d4, d5, bX, bY, d6, aC int32
	var d7, d8, aD, d9, ea, eb, a8, ec, o, k, bZ, aE, B, ed, ee, ae int32
	var ef, b0, g, a9, eg, eh, b1, b2, ei, p, b3, ej, b4, b5, b6, K int32
	var L, af, ag, ek, b7, el, em, en, eo, ep, ba, eq, er, c, b8, es int32
	var et, eu, ev, ew, ex, ey, N, ez, bb, eA, eB, b9, ca, bc, eC, cb int32
	var eD, eE, cc, eF, eG, O, eH, eI, cd, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, ce, eS, eT, cf, eU, ah, ai, eV, eW, eX, eY, eZ, e0, bd int32
	var e1, e2, e3, e4, e5, e6, aj, e7, cg, e8, e9, fa, fb, fc, be, fd int32
	var fe, d, ch, ff, fg, fh, fi, fj, fk, fl, P, fm, bf, fn, fo, ci int32
	var cj, bg, fp, ck, fq, fr, cl, fs, ft, Q, fu, fv, cm, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, cn, fF, fG, co, fH, ak, al, fI, fJ, fK int32
	var fL, fM, fN, bh, fO, fP, fQ, fR, fS, aF, am, aG, fT, fU, cp, bi int32
	var bj, fV, cq, bk, fW, aH, fX, fY, fZ, f0, f1, aI, f2, f3, f4, cr int32
	var cs, ct, f5, f6, f7, f8, f9, ga, gb, bl, gc, gd, bm, cu, ge, aJ int32
	var aK, bn, gf, cv, gg, gh, y, gi, bo, gj, gk, gl, cw, gm, gn, cx int32
	var cy, cz, gp, gq, gr, gs, gt, gu, aL, gv, gw, gx, cA, gy, bp, gz int32
	var R, cB, cC, cD, gA, cE, gB, cF, gC, gD, gE, aM, aN, aO, aP, gF int32
	var gG, gH, bq, gI, S, an, aQ, aR, aS, gJ, cG, gK, gL, gM, gN, gO int32
	var aT, gP, gQ, gR, gS, br, bs, bt, cH, gT, gU, gV, gW, gX, gY, gZ int32
	var bu, g0, g1, T, aU, aV, C, g2, cI, g3, g4, g5, g6, bv, g7, bw int32
	var g8, g9, cJ, ha, cK, cL, hb, hc, hd, he, hf, hg, aW, hh, hi, hj int32
	var cM, hk, cN, hl, q, r, s, t, u, v, hm, hn, ho, hp, hq, hr int32
	var D, hs, ht, hu int32
	var cO, hv, hw, h, e, hx, E, hy, hz, bx, by, hA, bz, bA, cP, hB float64
	var ao, U, aX, hC, F, hD, hE, bB, bC, hF, bD, bE, cQ, hG, ap, V float64
	var aY, aZ, a0, hH, cR, bF, bG, hI, a1, hJ, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cO = float64(0)
	cS = m.G1
	if cS == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	X = aq
	h = cO
	e = cO
u:
	c2 = m.G1
	if c2 == 2 {
		goto v
	}
	l = aq
w:
	c9 = m.G1
	if c9 != 0 {
		goto x
	}
	Y = i & 1
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	df = m.G1
	bO = 0
	if base.B2i32(df == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	aD = aa
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	o = a8
	k = aC
	bZ = G
	aE = H
	B = I
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ae = bZ
M:
	ef = m.G1
	if ef == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	aj = o
U:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fS = m.G1
	if fS == 0 {
		cp = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aG = ag
	aZ = aX
	a0 = aY
l:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cR = aZ
Z:
	cp = aF
	bi = am
	bj = aG
	bF = a0
	bG = cR
X:
	fV = m.G1
	if fV == 0 {
		goto aa
	}
	bk = cp
	a1 = bG
ab:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gz = m.G1
	if gz == 0 {
		goto ae
	}
	R = bp
	cB = g
	cC = bi
	cD = bj
	bI = a1
	bJ = bF
af:
	gA = m.G1
	if gA == 0 {
		goto ag
	}
	aM = k
	aN = cB
	aO = cC
	aP = cD
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gI = m.G1
	if gI == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	aS = aP
	a2 = bI
	a3 = bJ
j:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cN = S
am:
	hl = m.G1
	if hl == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 36
	cW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hv = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hw = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cX
	i = c1
	bK = cY
	W = cZ
	X = c0
	h = hv
	e = hw
	goto u
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = v
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
v:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	l = c8
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	dc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	dd = *(*int32)(unsafe.Add(a, uint32(bN)))
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = de
	H = dc
	I = dd
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	db = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		bZ = db
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 18652948
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 18654428
at:
	Z = bM
	goto g
ar:
	Z = 18652944
	goto g
aq:
	Z = 18652940
	goto g
as:
	bM = 18652876
	goto at
B:
	m.StepsLeft = b - 1
	dg = Fn4266(m, i, I)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		q = aa
		r = i
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 0
		goto a
	}
	ar = dg
	goto C
D:
	a4 = 0
	dj = m.G1
	if dj == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	ds = m.G1
	if ds == 2 {
		goto aw
	}
	ab = a4
ax:
	dz = m.G1
	if dz == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dB = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dG = m.G1
	if dG != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
aH:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dM = m.G1
	if dM == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dN = m.G1
	if dN == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	aw = au
aP:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bW = aw
aR:
	a7 = bW
n:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bY = 1
	d6 = m.G1
	if d6 == bY {
		q = aa
		r = ar
		s = G
		t = H
		u = I
		w = h
		x = e
		v = bY
		goto a
	}
	aC = bX
	goto E
au:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	dp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = do
	A = dr
	bP = dp
	bQ = dq
	goto av
h:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bX = 0
	goto o
aw:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ab = dy
	goto ax
ay:
	dA = m.G0
	bR = dA - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dB
	goto aB
aC:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dF = m.G1
	if dF == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dD = Fn4272(m, J, A)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dD
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if dI&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dK = Fn1664(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dL = m.G1
	if dL == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dK
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4236(m, au, av)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dS
	goto aP
aQ:
	bV = 1
	m.StepsLeft = b - 1
	dU = Fn6978(m, aw, 45, bV, j)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == bV {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bW = dU
	goto aR
aS:
	m.G0 = j + 16
	bX = a7
	goto o
F:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = d8
	goto G
H:
	m.StepsLeft = b - 1
	ea = Fn5226(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		q = aD
		r = aC
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 2
		goto a
	}
	a8 = ea
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = ee&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		aS = B
		a2 = h
		a3 = e
		goto j
	case 11:
		R = o
		cB = ae
		cC = aE
		cD = B
		bI = h
		bJ = e
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b0
	a9 = b0 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b3 = p & 1
	if b3 != 0 {
		aF = o
		am = p
		aG = b3
		aZ = h
		a0 = e
		goto l
	}
	ej = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = ej
		goto d
	}
	b4 = p & 2
	if b4 != 0 {
		K = p
		L = b4
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = base.B2i32(b5&31 == 10)
	if b5&31 == 10 {
		aF = o
		am = p
		aG = b6
		aZ = h
		a0 = e
		goto l
	}
	K = p
	L = b6
d:
	af = K
	ag = L
	goto Q
aV:
	eh = base.B2i32(g == 0)
	if g == 0 {
		K = eh
		L = B
		goto d
	}
	b1 = g & 2
	if b1 != 0 {
		K = b1
		L = B
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = base.B2i32(b2&31 != 10)
	if b2&31 != 10 {
		K = ei
		L = B
		goto d
	}
	goto aW
R:
	b7 = 0
	el = m.G1
	if el == 2 {
		goto aX
	}
	c = g
	b8 = b7
	E = float64(0)
aY:
	es = m.G1
	if es == 2 {
		goto aZ
	}
	N = b7
a0:
	ez = m.G1
	if ez != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
	bc = bb
a4:
	eC = m.G1
	cb = 0
	if base.B2i32(eC == cb)|base.B2i32(N == cb) != 0 {
		goto a5
	}
a6:
	eE = m.G1
	if eE == 0 {
		goto a7
	}
	cc = bc
a8:
	eF = m.G1
	if eF == 0 {
		goto a9
	}
	O = cc
ba:
	eH = m.G1
	if eH == 0 {
		goto bb
	}
bc:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	by = bx
bg:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eN = m.G1
	if eN == 0 {
		goto bj
	}
	bA = bz
bk:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eQ = m.G1
	if eQ == 0 {
		goto bn
	}
	cP = bA
bo:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cf = c
bq:
	eU = m.G1
	if eU == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e4 = m.G1
	if e4 == 1 {
		q = o
		r = k
		s = g
		t = af
		u = ag
		w = h
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ba)))
	er = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hx = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	c = eq
	b8 = er
	E = hx
	goto aY
e:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = ai
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	U = float64(0)
	goto b
aZ:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	N = ey
	goto a0
a1:
	bb = b8
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	b9 = 0
	ca = base.B2i32(c&1 == b9)
	if ca == b9 {
		goto bu
	}
	bc = ca
	goto a4
bs:
	eB = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cc = eB
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eG&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cP = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hy = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hy
	goto b
bd:
	m.StepsLeft = b - 1
	hz = Fn1650(m, c)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eJ = m.G1
	if eJ == cd {
		ah = O
		ao = E
		ai = cd
		goto e
	}
	bx = hz
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hA = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hA
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ce = 4
	m.StepsLeft = b - 1
	eS = Fn4447(m, c, ce, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ah = O
		ao = cP
		ai = ce
		goto e
	}
	cf = eS
	goto bq
br:
	hB = *(*float64)(unsafe.Add(a, uint32(cf+12)))
	U = hB
	goto b
T:
	e6 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e6
	goto U
V:
	cg = 0
	e8 = m.G1
	if e8 == 2 {
		goto bw
	}
	d = aj
	ch = cg
	F = float64(0)
bx:
	ff = m.G1
	if ff == 2 {
		goto by
	}
	P = cg
bz:
	fm = m.G1
	if fm != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fn = m.G1
	if fn == 0 {
		goto bC
	}
	bg = bf
bD:
	fp = m.G1
	ck = 0
	if base.B2i32(fp == ck)|base.B2i32(P == ck) != 0 {
		goto bE
	}
bF:
	fr = m.G1
	if fr == 0 {
		goto bG
	}
	cl = bg
bH:
	fs = m.G1
	if fs == 0 {
		goto bI
	}
	Q = cl
bJ:
	fu = m.G1
	if fu == 0 {
		goto bK
	}
bL:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fx = m.G1
	if fx == 0 {
		goto bO
	}
	bC = bB
bP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fA = m.G1
	if fA == 0 {
		goto bS
	}
	bE = bD
bT:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fD = m.G1
	if fD == 0 {
		goto bW
	}
	cQ = bE
bX:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	co = d
bZ:
	fH = m.G1
	if fH == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fR = m.G1
	if fR == 1 {
		q = aj
		r = k
		s = g
		t = af
		u = ag
		w = aX
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hC = *(*float64)(unsafe.Add(a, uint32(be)+8))
	d = fd
	ch = fe
	F = hC
	goto bx
f:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = al
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	V = float64(0)
	goto c
by:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	P = fl
	goto bz
bA:
	bf = ch
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	ci = 0
	cj = base.B2i32(d&1 == ci)
	if cj == ci {
		goto b3
	}
	bg = cj
	goto bD
b1:
	fo = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cl = fo
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ft&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cQ = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hD = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hD
	goto c
bM:
	m.StepsLeft = b - 1
	hE = Fn1650(m, d)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fw = m.G1
	if fw == cm {
		ak = Q
		ap = F
		al = cm
		goto f
	}
	bB = hE
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hF = Fn4468(m, d)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hF
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cn = 4
	m.StepsLeft = b - 1
	fF = Fn4447(m, d, cn, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ak = Q
		ap = cQ
		al = cn
		goto f
	}
	co = fF
	goto bZ
b0:
	hG = *(*float64)(unsafe.Add(a, uint32(co+12)))
	V = hG
	goto c
Y:
	m.StepsLeft = b - 1
	hH = Fn4295(m, g, am)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		q = aF
		r = k
		s = g
		t = am
		u = aG
		w = aZ
		x = a0
		v = 5
		goto a
	}
	cR = hH
	goto Z
aa:
	cq = k + 12
	hI = *(*float64)(unsafe.Add(a, uint32(cq)))
	bk = cq
	a1 = base.F64_sub(bG, hI)
	goto ab
ac:
	aH = 0
	fX = m.G1
	if fX == 2 {
		goto b5
	}
	bH = a1
	cr = aH
	cs = aH
	ct = aH
b6:
	f5 = m.G1
	if f5 == 2 {
		goto b7
	}
	bl = aH
b8:
	gc = m.G1
	if gc == 0 {
		goto b9
	}
	aJ = cr
	aK = cs
	bn = ct
ca:
	gf = m.G1
	cv = 0
	if base.B2i32(gf == cv)|base.B2i32(bl == cv) != 0 {
		goto cb
	}
	y = aJ
cc:
	gi = m.G1
	if gi == 0 {
		goto cd
	}
	bo = aK
ce:
	gj = m.G1
	if gj == 0 {
		goto cf
	}
cg:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gn = m.G1
	if gn == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		q = bk
		r = k
		s = g
		t = bi
		u = bj
		w = a1
		x = bF
		v = 6
		goto a
	}
	bp = cA
	goto ad
b5:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f1)))
	hJ = *(*float64)(unsafe.Add(a, uint32(aI)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hJ
	cr = f4
	cs = f2
	ct = f3
	goto b6
q:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cz
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 20
	cA = 0
	goto p
b7:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bl = gb
	goto b8
b9:
	gd = m.G0
	bm = gd - 16
	m.G0 = bm
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cu
	ge = *(*int32)(unsafe.Add(a, _consts[32]))
	aJ = cu
	aK = ge
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gg = Fn2814(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		cx = aJ
		cy = aK
		cz = 0
		goto q
	}
	y = gg
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gk&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn6784(m, y)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gm = m.G1
	if gm == cw {
		cx = y
		cy = bo
		cz = cw
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cA = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cE = 12
	gB = *(*int32)(unsafe.Add(a, uint32(R+cE)))
	cF = 16
	gC = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	gD = *(*int32)(unsafe.Add(a, uint32(k+cE)))
	gE = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	aM = gE
	aN = gB
	aO = gC
	aP = gD
	goto ah
ai:
	m.StepsLeft = b - 1
	gG = Fn5227(m, R, aN, aO, aP, aM, 45)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		u = aP
		w = bI
		x = bJ
		v = 7
		goto a
	}
	bq = gG
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cG = 0
	gK = m.G1
	if gK == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 45
	cH = cG
ck:
	gT = m.G1
	if gT == 2 {
		goto cl
	}
	bu = cG
cm:
	g0 = m.G1
	if g0 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cH
co:
	g2 = m.G1
	cI = 0
	if base.B2i32(g2 == cI)|base.B2i32(bu == cI) != 0 {
		goto cp
	}
cq:
	g4 = m.G1
	if g4 == 0 {
		goto cr
	}
	bv = aU
cs:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cJ = aV
cu:
	ha = m.G1
	if ha == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hk = m.G1
	if hk == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		u = aS
		w = a2
		x = a3
		v = 8
		goto a
	}
	cN = cM
	goto am
cj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(aT)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gP
	bs = gQ
	bt = gR
	cH = gS
	goto ck
s:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cL
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cK
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cM = 0
	goto r
cl:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bu = gZ
	goto cm
cn:
	g1 = m.G0
	T = g1 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4236(m, aU, aV)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		cK = aU
		cL = 0
		goto s
	}
	goto cq
cr:
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g6
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	g8 = Fn6978(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == bw {
		cK = bv
		cL = bw
		goto s
	}
	cJ = g8
	goto cu
cv:
	m.G0 = C + 16
	cM = cJ
	goto r
an:
	m.StepsLeft = b
	return cN
}
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn8212(m, aB, l)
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
	G = Fn8212(m, aO, s)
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
	D = Fn8212(m, aL, C)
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
	B = Fn8212(m, aJ, A)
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
	x = Fn8212(m, aE, w)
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
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, A, j, Q, x, f, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, a3, a4, a5, a6, a7, a8, a9, i, ba int32
	var ao, R, S, T, bb, ap, aq, k, B, U, V, W, ar, X, u, g int32
	var l, y, bc, bd, Y, be, bf, bg, C, bh, as, bi, bj, at, bk, bl int32
	var au, e, z, bm, bn, D, bo, av, bp, bq, aw, br, ax, v, bs, bt int32
	var E, bu, bv, bw, Z, bx, by, F, G, bz, bA, bB, w, bC, bD, H int32
	var bE, bF, bG, aa, ay, bH, az, ab, bI, bJ, I, J, n, bK, bL, bM int32
	var K, bN, bO, L, bP, bQ, bR, ac, aA, bS, aB, aC, bT, aD, aE, aF int32
	var bU, aG, aH, N, O, P, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, d, b2, b3, b4 int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	A = l0
	j = l1
	Q = l2
	x = l3
	f = l4
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	i = h
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	R = ag
	S = ah
	T = ai
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	ap = R
	aq = T
	k = aj
	B = al
	U = am
	V = an
j:
	W = ad
	ar = ae
	X = af
	u = ap
	g = S
	l = aq
	y = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto l
	}
	Y = ar
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	C = Y
o:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(i == as) != 0 {
		goto p
	}
	at = C
q:
	bk = m.G1
	if bk != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	au = bl
s:
	e = at
	z = au
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	D = W
v:
	bo = m.G1
	if D != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	v = z
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	E = D
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	Z = E
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	F = Z
	G = y
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	w = G
H:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	H = F
J:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aa = H
L:
	if aa != 0 {
		goto M
	}
	ay = -87
N:
	bH = m.G1
	if bH != 0 {
		goto O
	}
	az = ay
P:
	ab = az
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	I = ab
	J = v
	n = g
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	K = I
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = J
W:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	ac = L
Y:
	if ac != 0 {
		goto Z
	}
	aA = -87
aa:
	bS = m.G1
	if bS != 0 {
		goto ab
	}
	aB = aA
ac:
	aC = aB
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	aG = u
	aH = l
af:
	N = aG
	O = n
	P = aH
b:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + -64
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aN
	j = a2
	Q = aO
	x = aP
	f = aQ
	ad = aR
	ae = aS
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
	am = a0
	an = a1
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - -64
	m.StepsLeft = b
	return 0
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto f
g:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	R = base.B2i32(uint32(ao) < uint32(j))
	S = ao
	T = 0
	goto h
i:
	if R != 0 {
		ap = x
		aq = 0
		k = f + 48
		B = f + 8
		U = f + 12
		V = f + 20
		goto j
	}
	N = x
	O = S
	P = T
	goto b
l:
	if u != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(B)))
		Y = base.B2i32(bd != 1)
		goto m
	}
	N = -1
	O = g
	P = l
	goto b
n:
	if Y != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(V)))
		C = bg
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = bf
	z = 1
	goto t
p:
	m.StepsLeft = b - 1
	bi = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = W
		p = C
		q = X
		r = g
		s = y
		t = 0
		goto a
	}
	at = bi
	goto q
r:
	au = X
	goto s
u:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	D = base.B2i32(z == bn)
	goto v
w:
	av = bo
	goto x
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
	ax = z
ai:
	v = ax
	goto z
ah:
	m.StepsLeft = b - 1
	bq = Fn5456(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	aw = 1
	br = m.G1
	if br == aw {
		o = D
		p = e
		q = z
		r = g
		s = y
		t = aw
		goto a
	}
	ax = bq
	goto ai
A:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bt
	goto B
C:
	m.StepsLeft = b - 1
	bv = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, e, 11, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = E
		p = e
		q = v
		r = g
		s = y
		t = 2
		goto a
	}
	Z = bv
	goto D
E:
	if Z == 0 {
		N = u
		O = g
		P = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	F = -48
	G = by
	goto F
G:
	m.StepsLeft = b - 1
	bA = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = F
		p = e
		q = v
		r = g
		s = G
		t = 3
		goto a
	}
	w = bA
	goto H
I:
	if w != 0 {
		ab = F
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	H = bD
	goto J
K:
	m.StepsLeft = b - 1
	bF = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = e
		q = v
		r = g
		s = w
		t = 4
		goto a
	}
	aa = bF
	goto L
M:
	ay = -55
	goto N
O:
	az = aa
	goto P
R:
	if !(uint32(int32(uint32(ab+e^2147483632)>>4)) < uint32(l)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(k)))
		I = bJ
		J = -48
		n = v + g
		goto S
	}
	m.StepsLeft = b
	return -1
T:
	m.StepsLeft = b - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = I
		p = e
		q = J
		r = n
		s = w
		t = 5
		goto a
	}
	K = bL
	goto U
V:
	if K != 0 {
		aC = J
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	L = bO
	goto W
X:
	m.StepsLeft = b - 1
	bQ = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = K
		p = e
		q = L
		r = n
		s = w
		t = 6
		goto a
	}
	ac = bQ
	goto Y
Z:
	aA = -55
	goto aa
ab:
	aB = ac
	goto ac
ae:
	aD = u - 1
	aE = l << 4
	aF = e + aC + aE
	bU = base.B2i32(uint32(n) < uint32(j))
	if uint32(n) < uint32(j) {
		W = K
		ar = bU
		X = aE
		u = aD
		g = n
		l = aF
		y = w
		goto k
	}
	aG = aD
	aH = aF
	goto af
ag:
	if !(x-Q < N) {
		*(*int32)(unsafe.Add(a, uint32(A))) = O
		m.StepsLeft = b
		return P
	}
	m.StepsLeft = b
	return -2
}
func Fn5582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bk, bl, bm, bn, bo, aq, bp, bq, e, ar, br, bs, bt, bu, bv int32
	var bw, bx, as, by, bz, at, au, d, bA, av, G, j, H, k, aw, ax int32
	var ay, I, J, az, K, l, L, bB, aA, N, aB, aC, aD, n, o, O int32
	var aE, aF, aG, aH, aI, aJ, P, p, Q, q, aK, aL, aM, R, S, aN int32
	var T, r, U, bC, aO, V, aP, aQ, aR, s, t, W, aS, aT, aU, aV int32
	var aW, aX, X, u, Y, v, aY, aZ, a0, Z, aa, a1, ab, w, ac, bD int32
	var a2, ad, a3, a4, a5, x, y, ae, a6, a7, a8, a9, ba, bb, bE, bc int32
	var z, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, h, f, bd, be int32
	var af, bP, bQ, bR, bS, bT, bU, bV, A, bW, bX, bf, bY, bZ, ag, c int32
	var b0, B, b1, bg, b2, b3, C, b4, b5, D, b6, b7, bh, b8, ah, b9 int32
	var ca, cb, ai, aj, ak, cc, bi, cd, ce, cf, al, am, an, ao, ap, cg int32
	var ch, ci, cj, ck, cl, i, cm, cn, co, cp, E, cq, cr, cs, ct, cu int32
	var cv, cw, bj, cx, cy, cz int32
	_ = cd
	F = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	e = l2
	ar = F
o:
	br = m.G1
	if br == 2 {
		goto p
	}
	as = F
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	au = F
	d = ar
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bE = m.G1
	bc = 0
	if base.B2i32(bE == bc)|base.B2i32(as == bc) != 0 {
		goto v
	}
w:
	E = e
b:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e = bp
	ar = bq
	goto o
y:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = e
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	m.StepsLeft = b
	return 0
p:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	as = bx
	goto q
r:
	bz = m.G0
	at = bz - 16
	m.G0 = at
	au = base.B2i32(14 < l1)
	d = at
	goto s
t:
	if au != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	av = 101
	G = 16791347
	j = l0
	H = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if uint32(k-91) < 4294967270 {
		goto A
	}
	aw = k | 32
B:
	if base.I32_extend8_s(av) == aw {
		goto C
	}
	N = k
	aB = G
	aC = j
	aD = H
D:
	if base.B2i32(N != 95)&base.B2i32(N&255 != 45) != 0 {
		goto e
	}
	n = aB
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 4294967269 < uint32(O&-33-91) {
		n = o
		goto f
	}
	if 4294967285 < uint32(O-58) {
		n = o
		goto f
	}
	aE = O & 255
	if base.B2i32(aE != 95)&base.B2i32(aE != 45) != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aF == 0 {
		goto g
	}
	aG = 1
	aH = aD - aG
	if aH != 0 {
		av = aF
		G = o
		j = aC + aG
		H = aH
		goto z
	}
g:
	if l3 != 0 {
		goto E
	}
	aI = 0
F:
	E = e&-3 | aI
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if l3 != 0 {
		goto G
	}
	bb = 16784708
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	goto u
e:
	if 7 < l1 {
		goto c
	}
	aJ = 99
	P = 16789529
	p = l0
	Q = l1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(q-91) < 4294967270 {
		goto J
	}
	aK = q | 32
K:
	if base.I32_extend8_s(aJ) == aK {
		goto L
	}
	V = q
	aP = P
	aQ = p
	aR = Q
M:
	if base.B2i32(V != 95)&base.B2i32(V&255 != 45) != 0 {
		goto c
	}
	s = aP
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 4294967269 < uint32(W&-33-91) {
		s = t
		goto h
	}
	if 4294967285 < uint32(W-58) {
		s = t
		goto h
	}
	aS = W & 255
	if base.B2i32(aS != 95)&base.B2i32(aS != 45) != 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 0 {
		goto i
	}
	aU = 1
	aV = aR - aU
	if aV != 0 {
		aJ = aT
		P = t
		p = aQ + aU
		Q = aV
		goto I
	}
i:
	if l3 != 0 {
		goto N
	}
	aW = 0
O:
	E = e&-5 | aW
	goto b
A:
	aw = k
	goto B
C:
	ax = G
	ay = j
	I = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 1 {
		goto g
	}
	J = 1
	az = I - J
	K = ay + J
	l = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	L = ax + J
	bB = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if uint32(l-91) < 4294967270 {
		goto Q
	}
	aA = l | 32
R:
	if bB == aA {
		ax = L
		ay = K
		I = az
		goto P
	}
	N = l
	aB = L
	aC = K
	aD = az
	goto D
Q:
	aA = l
	goto R
E:
	aI = 2
	goto F
c:
	if 8 < l1 {
		goto a
	}
	aX = 111
	X = 16849283
	u = l0
	Y = l1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if uint32(v-91) < 4294967270 {
		goto T
	}
	aY = v | 32
U:
	if base.I32_extend8_s(aX) == aY {
		goto V
	}
	ad = v
	a3 = X
	a4 = u
	a5 = Y
W:
	if base.B2i32(ad != 95)&base.B2i32(ad&255 != 45) != 0 {
		goto a
	}
	x = a3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + 1
	ae = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 4294967269 < uint32(ae&-33-91) {
		x = y
		goto j
	}
	if 4294967285 < uint32(ae-58) {
		x = y
		goto j
	}
	a6 = ae & 255
	if base.B2i32(a6 != 95)&base.B2i32(a6 != 45) != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a7 == 0 {
		goto k
	}
	a8 = 1
	a9 = a5 - a8
	if a9 != 0 {
		aX = a7
		X = y
		u = a4 + a8
		Y = a9
		goto S
	}
k:
	if l3 != 0 {
		goto X
	}
	ba = 0
Y:
	E = e&-9 | ba
	goto b
J:
	aK = q
	goto K
L:
	aL = P
	aM = p
	R = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 1 {
		goto i
	}
	S = 1
	aN = R - S
	T = aM + S
	r = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	U = aL + S
	bC = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if uint32(r-91) < 4294967270 {
		goto aa
	}
	aO = r | 32
ab:
	if bC == aO {
		aL = U
		aM = T
		R = aN
		goto Z
	}
	V = r
	aP = U
	aQ = T
	aR = aN
	goto M
aa:
	aO = r
	goto ab
N:
	aW = 4
	goto O
T:
	aY = v
	goto U
V:
	aZ = X
	a0 = u
	Z = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 1 {
		goto k
	}
	aa = 1
	a1 = Z - aa
	ab = a0 + aa
	w = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	ac = aZ + aa
	bD = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if uint32(w-91) < 4294967270 {
		goto ad
	}
	a2 = w | 32
ae:
	if bD == a2 {
		aZ = ac
		a0 = ab
		Z = a1
		goto ac
	}
	ad = w
	a3 = ac
	a4 = ab
	a5 = a1
	goto W
ad:
	a2 = w
	goto ae
X:
	ba = 8
	goto Y
G:
	bb = 18003365
	goto H
v:
	z = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	h = 16943406
	f = d
	bd = z
	be = z
	af = z
ag:
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	A = z
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	ag = bd
	c = be
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	B = ag
am:
	b1 = m.G1
	bg = 0
	if base.B2i32(b1 == bg)|base.B2i32(A == bg) != 0 {
		goto an
	}
	C = B
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	D = af
aq:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(A == 1) != 0 {
		goto ar
	}
	ah = f
as:
	b9 = m.G1
	if b9 == 0 {
		goto at
	}
	ai = h
	aj = ah
	ak = C
au:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(A == 2) != 0 {
		goto av
	}
l:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
m:
	cp = m.G1
	if cp == 1 {
		goto y
	}
	goto w
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bK
	f = bO
	bd = bL
	be = bM
	af = bN
	goto ag
d:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	goto m
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	A = bV
	goto ai
aj:
	bX = m.G0
	bf = bX - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	bY = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ag = base.B2i32(bZ == 2)
	c = bf
	goto ak
al:
	if ag != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	B = c + 8
	goto am
an:
	m.StepsLeft = b - 1
	b2 = Fn7181(m, B)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		al = h
		am = f
		an = B
		ao = af
		ap = 0
		goto d
	}
	C = b2
	goto ao
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = b5
	goto aq
ar:
	m.StepsLeft = b - 1
	b7 = Fn2352(m, 0, C, D, h, f)
	a = m.M
	b = m.StepsLeft
	bh = 1
	b8 = m.G1
	if b8 == bh {
		al = h
		am = f
		an = C
		ao = D
		ap = bh
		goto d
	}
	ah = b7
	goto as
at:
	ca = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cb = *(*int32)(unsafe.Add(a, _consts[20]))
	ai = ca
	aj = cb
	ak = c + 12
	goto au
av:
	bi = 1
	m.StepsLeft = b - 1
	cd = Fn7065(m, ai, aj, bi, ak)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == bi {
		al = ai
		am = aj
		an = ak
		ao = D
		ap = 2
		goto d
	}
	goto l
aw:
	m.G0 = c + 16
	goto m
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return E
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bZ, b0, b1, b2, b3, s, b4, b5, b6, b7, b8, b9, aM, ah, ai int32
	var aN, aO, aP, ca, cb, cc, cd, ce, cf, cg, aQ, ch, ci, aR, aS, e int32
	var aj, z, aT, aU, aV, cj, ck, aW, c, f, aX, cl, A, aY, aZ, B int32
	var cm, C, a0, a1, D, cn, a2, E, a3, a4, F, co, a5, g, h, p int32
	var cp, N, ak, cq, a6, a7, a8, a9, al, am, O, t, u, P, ba, cr int32
	var bb, bc, an, bd, d, be, q, bf, cs, G, bg, bh, H, ct, I, bi int32
	var bj, J, cu, bk, K, bl, bm, L, cv, bn, i, j, r, cw, Q, ao int32
	var cx, bo, bp, bq, br, ap, aq, R, v, w, S, bs, cy, bt, bu, ar int32
	var n, as, cz, at, bv, T, au, U, bw, bx, by, av, aw, bz, ax, V int32
	var ay, cA, bA, bB, az, bC, bD, W, X, aA, bE, bF, bG, bH, aB, bI int32
	var Y, aC, Z, bJ, bK, bL, aD, aE, bM, aF, aa, aG, cB, bN, bO, aH int32
	var bP, bQ, ab, ac, aI, bR, bS, bT, bU, k, l, o, aJ, ad, ae, af int32
	var ag, cC, bV, cD, cE, aK, cF, bW, aL, cG, cH, cI, cJ, cK, cL, cM int32
	var x, cN, cO, cP, bX, bY int32
	y = 0
	bZ = m.G1
	if bZ == 2 {
		goto s
	}
	aM = l0
	ah = l1
	ai = l2
	aN = y
	aO = y
	aP = y
t:
	ca = m.G1
	if ca == 2 {
		goto u
	}
	aQ = y
v:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto w
	}
	aR = base.B2i32(ah <= 0)
x:
	if aR != 0 {
		goto y
	}
	aS = 1
z:
	if aS == 0 {
		aL = ai
		goto h
	}
	e = aM
	aj = ah
	z = ai
	aT = aN
	aU = aO
	aV = aP
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto B
	}
	aJ = e
	ad = aj
	ae = aT
	af = aU
	ag = aV
C:
	cC = m.G1
	bV = 0
	if base.B2i32(cC == bV)|base.B2i32(aQ == bV) != 0 {
		goto D
	}
	aK = z
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
G:
	aL = aK
h:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aM = b4
	ah = b9
	ai = b5
	aN = b6
	aO = b7
	aP = b8
	goto t
I:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ag
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
u:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aQ = cg
	goto v
w:
	aR = y
	goto x
y:
	aS = ch
	goto z
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ck != 43 {
		aL = z
		goto h
	}
	aW = 1
	c = e + aW
	f = aj - aW
	if f != 0 {
		goto J
	}
	d = 0
K:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch be - 43 {
	case 0, 2:
		goto L
	default:
	}
	q = 1
	if d <= 0 {
		goto M
	}
	bf = 0
	if c&3 == bf {
		goto i
	}
	if d == 0 {
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cs == 45 {
		goto N
	}
	G = d - 1
	bg = 0
	bh = base.B2i32(G != bg)
	H = e + 2
	if H&3 == bg {
		i = H
		j = G
		r = bh
		goto b
	}
	if G == 0 {
		i = H
		j = G
		r = bh
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ct == 45 {
		v = H
		w = G
		goto d
	}
	I = d - 2
	bi = 0
	bj = base.B2i32(I != bi)
	bY = 3
	J = e + bY
	if J&bY == bi {
		i = J
		j = I
		r = bj
		goto b
	}
	if I == 0 {
		i = J
		j = I
		r = bj
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cu == 45 {
		v = J
		w = I
		goto d
	}
	bk = 3
	K = d - bk
	bl = 0
	bm = base.B2i32(K != bl)
	L = e + 4
	if L&bk == bl {
		i = L
		j = K
		r = bm
		goto b
	}
	if K == 0 {
		i = L
		j = K
		r = bm
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cv == 45 {
		v = L
		w = K
		goto d
	}
	bn = d - 4
	i = e + 5
	j = bn
	r = base.B2i32(bn != 0)
b:
	if r == 0 {
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cw == 45 {
		aq = i
		R = j
		goto k
	}
	if uint32(j) < 4 {
		aq = i
		R = j
		goto k
	}
	Q = i
	ao = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = cx ^ 757935405
	bp = -2139062144
	if (16843008-bo|bo)&bp != bp {
		v = Q
		w = ao
		goto d
	}
	bq = 4
	br = Q + bq
	ap = ao - bq
	if 3 < uint32(ap) {
		Q = br
		ao = ap
		goto O
	}
	aq = br
	R = ap
k:
	if R == 0 {
		goto j
	}
	v = aq
	w = R
d:
	S = v
	bs = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 45 == cy {
		goto Q
	}
	bt = 1
	bu = bs - bt
	if bu != 0 {
		S = S + bt
		bs = bu
		goto P
	}
j:
	ar = 0
R:
	if ar != 0 {
		goto S
	}
	n = d
T:
	as = n + c
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cz != 45 {
		goto U
	}
	if 4 < n {
		goto f
	}
	if n == 0 {
		goto V
	}
	at = 16841599
	bv = 119
	T = c
	au = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if uint32(U-91) < 4294967270 {
		goto X
	}
	bw = U | 32
Y:
	if base.I32_extend8_s(bv) == bw {
		goto Z
	}
	bB = at
	az = U
	bC = T
	bD = au
aa:
	if base.B2i32(az != 95)&base.B2i32(az&255 != 45) != 0 {
		goto f
	}
	W = bB
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	aA = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 4294967269 < uint32(aA&-33-91) {
		W = X
		goto l
	}
	if 4294967285 < uint32(aA-58) {
		W = X
		goto l
	}
	bE = aA & 255
	if base.B2i32(bE != 95)&base.B2i32(bE != 45) != 0 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bF == 0 {
		goto m
	}
	bG = 1
	bH = bD - bG
	if bH != 0 {
		at = X
		bv = bF
		T = bC + bG
		au = bH
		goto W
	}
m:
	k = d - n
	l = as
	o = q
a:
	aJ = k + l
	ad = k
	ae = l
	af = f
	ag = o
	goto C
J:
	aX = 0
	if c&3 == aX {
		goto n
	}
	if f == 0 {
		goto n
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl == 43 {
		goto ab
	}
	A = f - 1
	aY = 0
	aZ = base.B2i32(A != aY)
	B = e + 2
	if B&3 == aY {
		g = B
		h = A
		p = aZ
		goto c
	}
	if A == 0 {
		g = B
		h = A
		p = aZ
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm == 43 {
		t = B
		u = A
		goto e
	}
	C = f - 2
	a0 = 0
	a1 = base.B2i32(C != a0)
	bX = 3
	D = e + bX
	if D&bX == a0 {
		g = D
		h = C
		p = a1
		goto c
	}
	if C == 0 {
		g = D
		h = C
		p = a1
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cn == 43 {
		t = D
		u = C
		goto e
	}
	a2 = 3
	E = f - a2
	a3 = 0
	a4 = base.B2i32(E != a3)
	F = e + 4
	if F&a2 == a3 {
		g = F
		h = E
		p = a4
		goto c
	}
	if E == 0 {
		g = F
		h = E
		p = a4
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co == 43 {
		t = F
		u = E
		goto e
	}
	a5 = f - 4
	g = e + 5
	h = a5
	p = base.B2i32(a5 != 0)
c:
	if p == 0 {
		goto o
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cp == 43 {
		am = g
		O = h
		goto p
	}
	if uint32(h) < 4 {
		am = g
		O = h
		goto p
	}
	N = g
	ak = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	a6 = cq ^ 724249387
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		t = N
		u = ak
		goto e
	}
	a8 = 4
	a9 = N + a8
	al = ak - a8
	if 3 < uint32(al) {
		N = a9
		ak = al
		goto ac
	}
	am = a9
	O = al
p:
	if O == 0 {
		goto o
	}
	t = am
	u = O
e:
	P = t
	ba = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 43 == cr {
		goto ae
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		P = P + bb
		ba = bc
		goto ad
	}
o:
	an = 0
af:
	if an != 0 {
		goto ag
	}
	bd = f
ah:
	d = bd
	goto K
n:
	g = c
	h = f
	p = base.B2i32(f != aX)
	goto c
ab:
	t = c
	u = f
	goto e
ae:
	an = P
	goto af
ag:
	bd = an - c
	goto ah
L:
	k = d - 1
	l = e + 2
	o = base.B2i32(be == 43)
	goto a
M:
	k = d
	l = c
	o = q
	goto a
i:
	i = c
	j = d
	r = base.B2i32(d != bf)
	goto b
N:
	v = c
	w = d
	goto d
Q:
	ar = S
	goto R
S:
	n = ar - c
	goto T
U:
	k = d
	l = c
	o = q
	goto a
f:
	if 7 < n {
		goto ai
	}
	if n == 0 {
		goto aj
	}
	aB = 16784640
	bI = 119
	Y = c
	aC = n
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if uint32(Z-91) < 4294967270 {
		goto al
	}
	bJ = Z | 32
am:
	if base.I32_extend8_s(bI) == bJ {
		goto an
	}
	bO = aB
	aH = Z
	bP = Y
	bQ = aC
ao:
	if aH == 95 {
		goto q
	}
	if aH&255 == 45 {
		goto q
	}
	k = d
	l = c
	o = q
	goto a
V:
	k = d
	l = c
	o = q
	goto a
X:
	bw = U
	goto Y
Z:
	bx = at
	by = T
	av = au
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 1 {
		goto m
	}
	aw = 1
	bz = av - aw
	ax = by + aw
	V = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	ay = bx + aw
	cA = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if uint32(V-91) < 4294967270 {
		goto aq
	}
	bA = V | 32
ar:
	if cA == bA {
		bx = ay
		by = ax
		av = bz
		goto ap
	}
	bB = ay
	az = V
	bC = ax
	bD = bz
	goto aa
aq:
	bA = V
	goto ar
ai:
	k = d
	l = c
	o = q
	goto a
aj:
	k = d
	l = c
	o = q
	goto a
as:
	k = d - n
	l = as
	o = 0
	goto a
g:
	goto as
al:
	bJ = Z
	goto am
an:
	bK = aB
	bL = Y
	aD = aC
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 1 {
		goto g
	}
	aE = 1
	bM = aD - aE
	aF = bL + aE
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	aG = bK + aE
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if uint32(aa-91) < 4294967270 {
		goto au
	}
	bN = aa | 32
av:
	if cB == bN {
		bK = aG
		bL = aF
		aD = bM
		goto at
	}
	bO = aG
	aH = aa
	bP = aF
	bQ = bM
	goto ao
au:
	bN = aa
	goto av
q:
	ab = bO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if 4294967269 < uint32(aI&-33-91) {
		ab = ac
		goto r
	}
	if 4294967285 < uint32(aI-58) {
		ab = ac
		goto r
	}
	bR = aI & 255
	if bR == 95 {
		goto aw
	}
	if bR != 45 {
		k = d
		l = c
		o = q
		goto a
	}
aw:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bS == 0 {
		goto g
	}
	bT = 1
	bU = bQ - bT
	if bU != 0 {
		aB = ac
		bI = bS
		Y = bP + bT
		aC = bU
		goto ak
	}
	goto g
D:
	m.StepsLeft = b - 1
	cD = Fn5582(m, ae, ad, z, ag)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto I
	}
	aK = cD
	goto E
F:
	bW = af - ad
	if 0 < bW {
		e = aJ
		aj = bW
		z = aK
		aT = ae
		aU = af
		aV = ag
		goto A
	}
	goto G
H:
	m.StepsLeft = b
	return aL
}
func Fn5701(m *base.Module, l0 int32, l1 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, _consts[86]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn4428(m, c, R)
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
	aB = base.B2i32(B == 18004156)
	if B == 18004156 {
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
	Fn2371(m, t, 18004156)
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
	if V == 18004156 {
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
	Fn2371(m, U, 18004156)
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
	if X == 18004156 {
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
	Fn2371(m, E, 18004156)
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
	Fn5658(m, d, 3421, Y)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16793559, 0)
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
	Fn2372(m, z, 16793575)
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
	Fn2372(m, A, 16793575)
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
	Fn2372(m, au, 16793575)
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
func Fn5702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[86]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn4428(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 18004156)
	if C == 18004156 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, U, 18004156)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18004156 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn2371(m, z, 18004156)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) <= uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 18004156 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn2371(m, G, 18004156)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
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
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn5658(m, d, 3421, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16793559, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn2372(m, B, 16793575)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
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
ae:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16793575)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn2372(m, av, 16793575)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5708(m *base.Module, l0 int32, l1 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, _consts[86]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn4428(m, c, R)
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
	aB = base.B2i32(B == 18004156)
	if B == 18004156 {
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
	Fn2371(m, t, 18004156)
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
	if V == 18004156 {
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
	Fn2371(m, U, 18004156)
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
	if X == 18004156 {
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
	Fn2371(m, E, 18004156)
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
	Fn5658(m, d, 3421, Y)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16793559, 0)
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
	Fn2372(m, z, 16793575)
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
	Fn2372(m, A, 16793575)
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
	Fn2372(m, au, 16793575)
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
func Fn5710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[86]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn4428(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 18004156)
	if C == 18004156 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, U, 18004156)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18004156 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn2371(m, z, 18004156)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) < uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 18004156 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn2371(m, G, 18004156)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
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
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn5658(m, d, 3421, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16793559, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn2372(m, B, 16793575)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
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
ae:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16793575)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn2372(m, av, 16793575)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b6, b7, b8, b9, ca, e, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var k, c, aV, aW, N, O, aX, P, y, ck, cl, cm, cn, co, cp, cq int32
	var h, cr, cs, aY, aZ, l, Q, I, ct, ay, a0, R, J, az, S, cu int32
	var a1, a2, aA, T, cv, a3, aB, cw, a4, cx, cy, U, cz, a5, a6, cA int32
	var cB, aC, a7, cC, a8, a9, ba, V, cD, bb, aD, aE, cE, bc, W, aF int32
	var X, cF, aG, cG, cH, cI, cJ, cK, z, cL, cM, cN, cO, cP, cQ, aH int32
	var Y, Z, aa, bd, be, cR, cS, cT, cU, cV, cW, cX, aI, cY, cZ, aJ int32
	var bf, c0, c1, c2, ab, ac, aK, c3, bg, bh, c4, c5, i, c6, c7, bi int32
	var ad, ae, aL, c8, bj, bk, bl, c9, bm, bn, bo, bp, da, bq, db, dc int32
	var br, bs, bt, bu, dd, de, df, dg, dh, di, A, dj, dk, dl, bv, bw int32
	var dm, d, dn, bx, by, bz, bA, bB, do, n, af, B, C, o, dp, dq int32
	var bC, bD, ag, bE, bF, dr, ds, dt, bG, ah, du, bH, bI, dv, dw, aM int32
	var dx, bJ, K, dy, ai, bK, dz, dA, aj, dB, dC, dD, D, dE, dF, dG int32
	var aN, dH, dI, dJ, bL, dK, E, L, aO, ak, al, am, an, ao, dL, bM int32
	var ap, dM, aP, dN, dO, dP, dQ, dR, F, dS, dT, dU, dV, dW, dX, aQ int32
	var aq, ar, as, bN, bO, dY, dZ, d0, d1, d2, d3, d4, aR, d5, d6, aS int32
	var bP, d7, d8, d9, at, au, aT, ea, bQ, bR, eb, ec, j, ed, ee, bS int32
	var av, aw, aU, ef, bT, bU, bV, eg, bW, bX, bY, bZ, eh, b0, ei, ej int32
	var b1, b2, b3, b4, ek, el, em, en, eo, ep, G, eq, er, es, b5, et int32
	var H, eu, ev, ew, ax, ex, p, q, r, s, t, u, v, w, x, ey int32
	var ez, eA, eB, eC, eD, f, eE, eF, eG int32
	g = 0
	b6 = m.G1
	if b6 == 2 {
		goto m
	}
	k = l0
	c = l1
	aV = g
	aW = g
	N = g
	O = g
	aX = g
	P = g
	y = g
n:
	ck = m.G1
	if ck == 2 {
		goto o
	}
	h = g
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	l = aV
	Q = aW
	I = aX
r:
	ct = m.G1
	if ct == 0 {
		goto s
	}
	R = Q
	J = N
	az = O
	S = P
t:
	cu = m.G1
	if cu == 0 {
		goto u
	}
	aA = l
	T = az
v:
	cv = m.G1
	if T != 0 {
		goto w
	}
	a3 = 1
x:
	aB = 0
	cw = m.G1
	if base.B2i32(cw == aB)|base.B2i32(h == aB) != 0 {
		goto y
	}
	a4 = aB
z:
	if a4 != 0 {
		goto A
	}
	U = aA
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	a8 = U
	a9 = T
D:
	ba = a8
	V = a9
E:
	cD = m.G1
	if cD == 0 {
		goto F
	}
	W = ba
	aF = R
	X = S
G:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	d = W
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
	n = k
	af = aF
	B = V
	C = X
	o = y
K:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto L
	}
	if o != 0 {
		K = J
		goto M
	}
	bC = 127
	bD = int32(uint32(n)>>22) & bC
	ag = bD
	bE = base.B2i32(bD != bC)
N:
	if bE != 0 {
		goto O
	}
	bF = 1
P:
	if bF != 0 {
		goto Q
	}
	ah = ag
R:
	du = m.G1
	if du == 0 {
		goto S
	}
	bJ = ah
T:
	K = bJ
M:
	dy = m.G1
	if dy == 0 {
		goto U
	}
	aj = af
V:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	D = c
X:
	dE = m.G1
	if dE == 0 {
		goto Y
	}
	aN = n
Z:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	bL = aN
ab:
	dK = m.G1
	if dK == 0 {
		ax = d
		goto b
	}
	E = bL
	L = D
	aO = d
	ak = aj
	al = K
	am = B
	an = C
	ao = o
e:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
	ap = aO
ad:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
	H = ap
af:
	eu = m.G1
	if eu == 0 {
		goto ag
	}
ah:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
aj:
	ax = H
b:
	ex = m.G1
	if ex == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = cb
	c = cj
	aV = cc
	aW = cd
	N = cf
	O = ce
	aX = cg
	P = ch
	y = ci
	goto n
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = x
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 36
	m.StepsLeft = b
	return 0
o:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	h = cq
	goto p
q:
	cs = m.G0
	aY = cs - 16
	m.G0 = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aZ
	Q = aZ & 8192
	I = aY
	goto r
s:
	if Q != 0 {
		E = k
		L = c
		aO = l
		ak = Q
		al = N
		am = O
		an = P
		ao = y
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 256 < uint32(ay+17) {
		E = k
		L = c
		aO = l
		ak = ay
		al = N
		am = O
		an = P
		ao = y
		goto e
	}
	a0 = 1
	R = ay
	J = a0
	az = a0
	S = base.B2i32(uint32(l&532676608) < 12582912)
	goto t
u:
	if S != 0 {
		ba = l
		V = az
		goto E
	}
	a1 = 127
	a2 = int32(uint32(l)>>22) & a1
	aA = a2
	T = base.B2i32(a2 != a1)
	goto v
w:
	a3 = cv
	goto x
y:
	a4 = a3
	goto z
A:
	m.StepsLeft = b - 1
	cx = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		p = k
		q = c
		r = aA
		s = R
		t = J
		u = T
		v = S
		w = y
		x = 0
		goto a
	}
	U = cx
	goto B
C:
	a5 = 0
	if U < a5 {
		aC = a5
		goto f
	}
	a6 = U & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[38]))
	if cA <= a6 {
		aC = 0
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[39])))
	aC = cB
f:
	a7 = aC + 12
	cC = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cC
	goto D
F:
	bb = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bb
	aD = R + V + 16
	aE = 24
	cE = base.B2i32(uint32(aE) < uint32(aD))
	if uint32(aE) < uint32(aD) {
		goto al
	}
	bc = aE
am:
	W = bc
	aF = cE
	X = bb
	goto G
al:
	bc = aD
	goto am
H:
	aG = 0
	cG = m.G1
	if cG == 2 {
		goto an
	}
	aH = X
	Y = k
	Z = 5
	aa = W
	bd = aG
	be = aG
ao:
	cR = m.G1
	if cR == 2 {
		goto ap
	}
	aI = aG
aq:
	cY = m.G1
	if cY == 0 {
		goto ar
	}
	ab = aH
	ac = bd
	aK = be
as:
	c3 = m.G1
	bg = 0
	if base.B2i32(c3 == bg)|base.B2i32(aI == bg) != 0 {
		goto at
	}
	i = ab
au:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto av
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if i&3 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad&31 != 26 {
		goto c
	}
	if ad&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad & -131078
	bk = ad
	bl = bi
aw:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	bm = bk
	bn = bl
	bo = base.B2i32(c9&64 == 0)
ax:
	if bo != 0 {
		goto ay
	}
	bp = 1
az:
	if bp != 0 {
		goto aA
	}
aB:
	dc = m.G1
	if dc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bw = 1
	dm = m.G1
	if dm == bw {
		p = k
		q = c
		r = W
		s = aF
		t = J
		u = V
		v = X
		w = y
		x = bw
		goto a
	}
	d = bv
	goto I
an:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aH = cL
	Y = cQ
	Z = cM
	aa = cN
	bd = cO
	be = cP
	goto ao
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bu
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aK
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bv = 0
	goto g
ap:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aI = cX
	goto aq
ar:
	cZ = m.G0
	aJ = cZ - 16
	m.G0 = aJ
	bf = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+bf)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	ab = c2
	ac = aJ
	aK = aJ + bf
	goto as
at:
	bh = 1
	m.StepsLeft = b - 1
	c4 = Fn2812(m, ab, Y, Z, bh, aa, aK)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == bh {
		br = ab
		bs = Z
		bt = aa
		bu = 0
		goto h
	}
	i = c4
	goto au
av:
	bm = Z
	bn = aa
	bo = Y
	goto ax
c:
	ae = int32(uint32(bi-12) >> 2)
	aL = 127
	c8 = base.B2i32(uint32(ae) < uint32(aL))
	if uint32(ae) < uint32(aL) {
		goto aD
	}
	bj = aL
aE:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bj<<19 | 1610612736
	bk = c8
	bl = ae
	goto aw
aD:
	bj = ae
	goto aE
ay:
	bp = c6
	goto az
aA:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aI == 1) != 0 {
		goto aF
	}
aG:
	goto aB
aF:
	m.StepsLeft = b - 1
	Fn2813(m, i)
	a = m.M
	b = m.StepsLeft
	bq = 1
	db = m.G1
	if db == bq {
		br = i
		bs = bm
		bt = bn
		bu = bq
		goto h
	}
	goto aG
aC:
	m.G0 = ac + 16
	bv = i
	goto g
J:
	bx = d + 16
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(by)
	bz = 12
	*(*int32)(unsafe.Add(a, uint32(d+bz))) = by
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = bA & 532676608
	do = *(*int32)(unsafe.Add(a, uint32(c+bz)))
	n = bA
	af = do
	B = bB
	C = bx
	o = base.B2i32(uint32(bB) < 12582912)
	goto K
L:
	ag = J
	bE = o
	goto N
O:
	bF = dp
	goto P
Q:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 2) != 0 {
		goto aH
	}
	bG = ag
aI:
	ah = bG
	goto R
aH:
	m.StepsLeft = b - 1
	ds = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		p = n
		q = c
		r = d
		s = af
		t = ag
		u = B
		v = C
		w = o
		x = 2
		goto a
	}
	bG = ds
	goto aI
S:
	bH = 0
	if ah < bH {
		aM = bH
		goto i
	}
	bI = ah & 16777215
	dv = *(*int32)(unsafe.Add(a, _consts[38]))
	if dv <= bI {
		aM = 0
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[39])))
	aM = dw
i:
	dx = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	bJ = dx
	goto T
U:
	ai = af + K
	if ai == 0 {
		goto j
	}
	if ai == 0 {
		goto j
	}
	base.MemoryCopy(m, C, c+16, ai)
j:
	bK = 12
	dz = *(*int32)(unsafe.Add(a, uint32(c+bK)))
	*(*int32)(unsafe.Add(a, uint32(d+bK))) = dz
	if B == 532676608 {
		aj = ai
		goto V
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dA | n&535822336
	ax = d
	goto b
W:
	m.StepsLeft = b - 1
	dC = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		p = n
		q = c
		r = d
		s = aj
		t = K
		u = B
		v = C
		w = o
		x = 3
		goto a
	}
	D = dC
	goto X
Y:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dF | n&3145728
	dG = base.B2i32(D == 0)
	if D == 0 {
		ax = d
		goto b
	}
	aN = dG
	goto Z
aa:
	m.StepsLeft = b - 1
	dI = Fn1948(m, d, D)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		p = aN
		q = D
		r = d
		s = aj
		t = K
		u = B
		v = C
		w = o
		x = 4
		goto a
	}
	bL = dI
	goto ab
ac:
	bM = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bM
	ap = bM
	goto ad
ae:
	aP = 0
	dN = m.G1
	if dN == 2 {
		goto aJ
	}
	aQ = ap
	aq = E
	ar = 8197
	as = 24
	bN = aP
	bO = aP
aK:
	dY = m.G1
	if dY == 2 {
		goto aL
	}
	aR = aP
aM:
	d5 = m.G1
	if d5 == 0 {
		goto aN
	}
	at = aQ
	au = bN
	aT = bO
aO:
	ea = m.G1
	bQ = 0
	if base.B2i32(ea == bQ)|base.B2i32(aR == bQ) != 0 {
		goto aP
	}
	j = at
aQ:
	ed = m.G1
	ee = m.G1
	if ee != 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if j&3 != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if av&31 != 26 {
		goto d
	}
	if av&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av & -131078
	bU = av
	bV = bS
aS:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	bW = bU
	bX = bV
	bY = base.B2i32(eg&64 == 0)
aT:
	if bY != 0 {
		goto aU
	}
	bZ = 1
aV:
	if bZ != 0 {
		goto aW
	}
aX:
	ej = m.G1
	if ej == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	et = m.G1
	if et == 1 {
		p = E
		q = L
		r = ap
		s = ak
		t = al
		u = am
		v = an
		w = ao
		x = 5
		goto a
	}
	H = b5
	goto af
aJ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 24
	dR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aQ = dS
	aq = dX
	ar = dT
	as = dU
	bN = dV
	bO = dW
	goto aK
l:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = b4
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aT
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 24
	b5 = 0
	goto k
aL:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aR = d4
	goto aM
aN:
	d6 = m.G0
	aS = d6 - 16
	m.G0 = aS
	bP = 12
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+bP)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+328)))
	at = d9
	au = aS
	aT = aS + bP
	goto aO
aP:
	bR = 1
	m.StepsLeft = b - 1
	eb = Fn2812(m, at, aq, ar, bR, as, aT)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bR {
		b1 = at
		b2 = ar
		b3 = as
		b4 = 0
		goto l
	}
	j = eb
	goto aQ
aR:
	bW = ar
	bX = as
	bY = aq
	goto aT
d:
	aw = int32(uint32(bS-12) >> 2)
	aU = 127
	ef = base.B2i32(uint32(aw) < uint32(aU))
	if uint32(aw) < uint32(aU) {
		goto aZ
	}
	bT = aU
a0:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bT<<19 | 1610612736
	bU = ef
	bV = aw
	goto aS
aZ:
	bT = aw
	goto a0
aU:
	bZ = ed
	goto aV
aW:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(aR == 1) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	m.StepsLeft = b - 1
	Fn2813(m, j)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	ei = m.G1
	if ei == b0 {
		b1 = j
		b2 = bW
		b3 = bX
		b4 = b0
		goto l
	}
	goto a2
aY:
	m.G0 = au + 16
	b5 = j
	goto k
ag:
	*(*int32)(unsafe.Add(a, uint32(H+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(H+12))) = 0
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5941(m, E, L, H)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = E
		q = L
		r = H
		s = ak
		t = al
		u = am
		v = an
		w = ao
		x = 6
		goto a
	}
	goto aj
ak:
	m.G0 = I + 16
	m.StepsLeft = b
	return ax
}
func Fn5913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bH, bI, bJ, bK, bL, d, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, f, L, y, U, N, V, A, B, aT, aU, W, au int32
	var O, bZ, b0, b1, b2, b3, b4, b5, j, b6, aV, aW, av, c, b7, aX int32
	var X, b8, b9, ca, cb, cc, aw, cd, ce, cf, g, aY, aZ, cg, ch, ci int32
	var cj, ck, cl, cm, a0, cn, a1, Y, ax, a2, co, a3, a4, ay, Z, cp int32
	var a5, az, cq, a6, cr, cs, aA, ct, cu, cv, cw, a7, a8, C, aB, cx int32
	var a9, cy, aC, ba, cz, cA, cB, cC, cD, cE, cF, cG, cH, aD, cI, cJ int32
	var cK, P, cL, aa, cM, cN, ab, cO, cP, bb, cQ, D, cR, aE, cS, cT int32
	var ac, ad, cU, cV, cW, h, cX, bc, bd, i, x, aF, be, bf, bg, k int32
	var cY, cZ, c0, ae, af, ag, E, F, c1, c2, c3, ah, c4, ai, c5, c6 int32
	var c7, l, G, c8, c9, da, db, dc, bh, aj, dd, de, H, ak, bi, aG int32
	var aH, al, am, Q, df, dg, dh, aI, di, an, ao, ap, aq, ar, dj, dk int32
	var dl, I, dm, dn, do, dp, dq, J, dr, ds, dt, du, dv, dw, n, bj int32
	var aJ, bk, bl, bm, dx, dy, dz, dA, dB, dC, dD, bn, dE, dF, dG, dH int32
	var bo, bp, dI, aK, bq, aL, dJ, br, bs, as, R, aM, bt, dK, dL, dM int32
	var aN, dN, bu, dO, dP, dQ, dR, aO, bv, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, K, d2, d3, d4, d5, d6, d7, d8, d9, bw, at, ea, eb int32
	var ec, ed, ee, ef, eg, eh, bx, ei, ej, S, T, ek, el, em, en, eo int32
	var ep, eq, aP, er, by, es, bz, bA, et, eu, bB, ev, aQ, ew, ex, aR int32
	var ey, ez, bC, eA, eB, bD, bE, bF, eC, eD, eE, eF, eG, eH, bG, eI int32
	var eJ, eK, eL, aS, eM, o, p, q, r, s, t, u, v, w, eN, eO int32
	var eP, eQ, eR, eS, e, eT, eU, eV int32
	_ = ez
	z = 0
	bH = m.G1
	if bH == 2 {
		goto j
	}
	f = l0
	L = l1
	y = l2
	U = l3
	N = l4
	V = l5
	A = l6
	B = l7
	aT = z
	aU = z
	W = z
	au = z
	O = z
k:
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	j = z
m:
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	av = aT
	c = aU
o:
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(j == aX) != 0 {
		goto p
	}
	aa = au
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	ab = av
s:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	D = ab
u:
	cR = m.G1
	if cR == 0 {
		goto v
	}
	ac = N
	ad = W
w:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	h = A
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	bd = ac
	i = B
	x = O
A:
	aF = L
	be = bd
	bf = D
	bg = ad
	k = aa
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto C
	}
	af = aF
	ag = be
	E = bf
	F = bg
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	ah = af
F:
	c4 = m.G1
	if c4 != 0 {
		goto G
	}
	ai = base.B2i32(ah != 2)
H:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	l = ah
	G = ai
J:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	aH = G
	al = E
	am = F
	Q = k
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
	aI = aH
P:
	di = m.G1
	if di == 0 {
		aF = l
		be = aI
		bf = al
		bg = am
		k = Q
		goto B
	}
	an = l
	ao = aI
	ap = al
	aq = am
	ar = Q
Q:
	dj = m.G1
	if dj == 0 {
		goto R
	}
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	d6 = m.G1
	if d6 == 0 {
		goto V
	}
	at = an
W:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(j == 7) != 0 {
		goto X
	}
Y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 8) != 0 {
		goto Z
	}
aa:
	aS = f
f:
	eM = m.G1
	if eM == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 52
	bL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bM
	L = bY
	y = bN
	U = bO
	N = bP
	V = bQ
	A = bR
	B = bS
	aT = bT
	aU = bU
	W = bV
	au = bW
	O = bX
	goto k
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = w
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = v
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 52
	m.StepsLeft = b
	return 0
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	j = b5
	goto m
n:
	aV = m.G0
	aW = aV - 16
	m.G0 = aW
	av = aV
	c = aW
	goto o
p:
	X = 0
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	g = f
	aY = X
	aZ = X
ad:
	cg = m.G1
	if cg == 2 {
		goto ae
	}
	a0 = X
af:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	Y = aY
	ax = aZ
	a2 = X
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	ay = Y
	Z = ax
aj:
	cp = m.G1
	if Z != 0 {
		goto ak
	}
	a5 = 1
al:
	az = 0
	cq = m.G1
	if base.B2i32(cq == az)|base.B2i32(a0 == az) != 0 {
		goto am
	}
	a6 = az
an:
	if a6 != 0 {
		goto ao
	}
	aA = ay
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	a7 = aA
	a8 = Z
ar:
	C = a7
	aB = a8
as:
	cx = m.G1
	if cx == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cL = m.G1
	if cL == 1 {
		o = L
		p = N
		q = A
		r = B
		s = av
		t = W
		u = au
		v = O
		w = 0
		goto a
	}
	aa = P
	goto q
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aw)))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	g = cd
	aY = ce
	aZ = cf
	goto ad
au:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = Z
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	P = 0
	goto b
ae:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a0 = cm
	goto af
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = a1
	ax = -17
	a2 = base.B2i32(uint32(a1&532676608) < 12582912)
	goto ah
ai:
	if a2 != 0 {
		C = Y
		aB = ax
		goto as
	}
	a3 = 127
	a4 = int32(uint32(Y)>>22) & a3
	ay = a4
	Z = base.B2i32(a4 != a3)
	goto aj
ak:
	a5 = cp
	goto al
am:
	a6 = a5
	goto an
ao:
	m.StepsLeft = b - 1
	cr = Fn1919(m, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto au
	}
	aA = cr
	goto ap
aq:
	m.StepsLeft = b - 1
	cu = Fn1926(m, aA)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = cw
	a8 = -16 - cv
	goto ar
at:
	if C&8192 == 0 {
		goto av
	}
	if C&1073745920 != 0 {
		goto aw
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	P = cB
	goto b
av:
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if C&31 != 26 {
		goto c
	}
	if C&118810 == 53274 {
		goto c
	}
	if C&131072 != 0 {
		goto ax
	}
	a9 = 1610612736
ay:
	aC = a9
az:
	ba = 66584576
	if aC&ba != ba {
		goto aA
	}
	m.StepsLeft = b - 1
	cz = Fn2810(m, g)
	a = m.M
	b = m.StepsLeft
	P = cz + aB
	goto b
c:
	cy = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aC = cy
	goto az
ax:
	a9 = 1879048193
	goto ay
aA:
	P = aB + (int32(uint32(aC)>>17)&508 + 12)
	goto b
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	P = cA
	goto b
r:
	cN = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = cN
	goto s
t:
	m.StepsLeft = b - 1
	cP = Fn4421(m, ab)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cQ = m.G1
	if cQ == bb {
		o = L
		p = N
		q = A
		r = B
		s = ab
		t = W
		u = aa
		v = O
		w = bb
		goto a
	}
	D = cP
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(D+aE))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(V+aE)))
	cT = *(*int32)(unsafe.Add(a, uint32(N+aE)))
	ac = cT
	ad = cS
	goto w
x:
	m.StepsLeft = b - 1
	cV = Fn6713(m, ac, ad, A, B)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		o = L
		p = ac
		q = A
		r = B
		s = D
		t = ad
		u = aa
		v = O
		w = 2
		goto a
	}
	h = cV
	goto y
z:
	if h != 0 {
		bc = D + 20
		*(*int32)(unsafe.Add(a, uint32(bc))) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
		bd = bc
		i = f + 16
		x = y + U
		goto A
	}
	aS = 2
	goto f
C:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cZ&32 != 0 {
		goto aB
	}
	ae = i
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF + ae
	af = c + 8
	ag = c + 4
	E = ae
	F = ae + k
	goto D
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = c0
	goto aC
E:
	m.StepsLeft = b - 1
	c2 = Fn6695(m, h, af, x, ag, F, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		o = af
		p = ag
		q = h
		r = i
		s = E
		t = F
		u = k
		v = x
		w = 3
		goto a
	}
	ah = c2
	goto F
G:
	ai = ag
	goto H
I:
	if ai != 0 {
		an = ah
		ao = ai
		ap = E
		aq = F
		ar = k
		goto Q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = c7 - E
	G = c6
	goto J
K:
	m.StepsLeft = b - 1
	Fn5915(m, f, l)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		o = l
		p = G
		q = h
		r = i
		s = E
		t = F
		u = k
		v = x
		w = 4
		goto a
	}
	goto L
M:
	db = base.B2i32(y == G)
	if y == G {
		H = k
		ak = db
		goto d
	}
	dc = base.B2i32(l == 0)
	if l == 0 {
		H = k
		ak = dc
		goto d
	}
	bh = G - y
	aj = U - bh
	dd = base.I32_div_u_s(int32(2147483647), l)
	if uint32(dd) <= uint32(aj) {
		H = k
		ak = aj
		goto d
	}
	de = base.I32_div_u_s(l*aj, bh)
	H = de
	ak = aj
d:
	bi = 2
	if uint32(H) <= uint32(bi) {
		goto aD
	}
	aG = H
aE:
	aH = aG
	al = H
	am = ak
	Q = k + aG
	goto N
aD:
	aG = bi
	goto aE
O:
	m.StepsLeft = b - 1
	dg = Fn5882(m, f, Q)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		o = l
		p = aH
		q = h
		r = i
		s = al
		t = am
		u = Q
		v = x
		w = 5
		goto a
	}
	aI = dg
	goto P
R:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dk+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	goto S
T:
	I = 0
	dm = m.G1
	if dm == 2 {
		goto aF
	}
	n = h
	bj = I
	aJ = I
	bk = I
	bl = I
	bm = I
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	bn = I
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aK = bj
	bq = aJ
	aL = bm
aK:
	dJ = m.G1
	if dJ == 0 {
		goto aL
	}
	br = aK
	bs = bq
	as = bl
aM:
	R = br
	aM = bs
	bt = bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if dK == 0 {
		goto aO
	}
	aN = bt
aP:
	dN = m.G1
	bu = 0
	if base.B2i32(dN == bu)|base.B2i32(bn == bu) != 0 {
		goto aQ
	}
aR:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
g:
	dT = m.G1
	if dT == 0 {
		goto aT
	}
h:
	d5 = m.G1
	if d5 == 1 {
		o = an
		p = ao
		q = h
		r = i
		s = ap
		t = aq
		u = ar
		v = x
		w = 6
		goto a
	}
	goto U
aF:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	ds = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	du = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n = dr
	bj = dw
	aJ = ds
	bk = dt
	bl = du
	bm = dv
	goto aG
aU:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aL
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	goto h
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bn = dD
	goto aI
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if dF != 0 {
		goto aV
	}
	bo = aJ
aW:
	bp = n + 60
	dI = *(*int32)(unsafe.Add(a, uint32(bp)))
	aK = base.B2i32(dI <= 0)
	bq = bo
	aL = bp
	goto aK
aV:
	dG = *(*int32)(unsafe.Add(a, uint32(n+16)))
	dH = *(*int32)(unsafe.Add(a, uint32(n+24)))
	m.StepsLeft = b - 1
	Fn2967(m, dG)
	a = m.M
	b = m.StepsLeft
	bo = dH
	goto aW
aL:
	if aK != 0 {
		goto g
	}
	br = 16
	bs = 0
	as = n + 48
	goto aM
aO:
	dL = *(*int32)(unsafe.Add(a, uint32(as)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+R-16)))
	aN = dM
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn6694(m, aN)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aU
	}
	goto aR
aS:
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+R-12)))
	m.StepsLeft = b - 1
	Fn2967(m, dR)
	a = m.M
	b = m.StepsLeft
	aO = aM + 1
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	dS = base.B2i32(aO < bv)
	if aO < bv {
		R = R + 24
		aM = aO
		bt = dS
		goto aN
	}
	goto g
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(n+32)))
	m.StepsLeft = b - 1
	Fn2967(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(n+48)))
	m.StepsLeft = b - 1
	Fn2967(m, dV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, n)
	a = m.M
	b = m.StepsLeft
	goto h
V:
	if an != 4 {
		goto aX
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if d8&32 != 0 {
		goto aY
	}
	bw = i
aZ:
	at = d7 - bw
	goto W
aX:
	aS = 2
	goto f
aY:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = d9
	goto aZ
X:
	m.StepsLeft = b - 1
	Fn5915(m, f, at)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		o = at
		p = ao
		q = h
		r = i
		s = ap
		t = aq
		u = ar
		v = x
		w = 7
		goto a
	}
	goto Y
Z:
	ed = m.G1
	if ed == 2 {
		goto a0
	}
	S = f
	T = V
a1:
	ek = m.G1
	if ek == 2 {
		goto a2
	}
	aP = 0
a3:
	er = m.G1
	if T != 0 {
		goto a4
	}
	by = 1
a5:
	if by != 0 {
		goto a6
	}
	aQ = S
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	aR = T
a9:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aP == 1) != 0 {
		goto ba
	}
bb:
	eB = m.G1
	if eB == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eL = m.G1
	if eL == 1 {
		o = at
		p = ao
		q = h
		r = i
		s = ap
		t = aq
		u = ar
		v = x
		w = 8
		goto a
	}
	goto aa
a0:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bx)))
	ej = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	S = ei
	T = ej
	goto a1
i:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bF
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bD
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	goto e
a2:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aP = eq
	goto a3
a4:
	by = er
	goto a5
a6:
	es = m.G1
	bz = 0
	if base.B2i32(es == bz)|base.B2i32(aP == bz) != 0 {
		goto bc
	}
	bB = S
bd:
	ev = m.G1
	if ev == 0 {
		goto e
	}
	aQ = bB
	goto a7
bc:
	bA = 0
	m.StepsLeft = b - 1
	et = Fn1948(m, S, bA)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		bD = S
		bE = T
		bF = bA
		goto i
	}
	bB = et
	goto bd
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(T+68)))
	aR = ex & 16777215
	goto a9
ba:
	m.StepsLeft = b - 1
	ez = Fn1948(m, aQ, aR)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eA = m.G1
	if eA == bC {
		bD = aQ
		bE = aR
		bF = bC
		goto i
	}
	goto bb
ab:
	m.G0 = c + 16
	m.StepsLeft = b
	return aS
}
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ct, cu, cv, cw, cx, e, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, i, c, Y, a9, K, L, ba, N, O, P, cI, cJ, cK, cL, cM int32
	var cN, cO, g, cP, cQ, Q, j, cR, bb, cS, bc, aF, cT, cU, cV, cW int32
	var cX, aG, cY, cZ, c0, k, aH, bd, c1, c2, c3, c4, c5, c6, c7, aI int32
	var c8, be, aJ, C, c9, da, db, bf, bg, dc, bh, dd, de, aK, df, aL int32
	var dg, dh, bi, di, bj, Z, dj, bk, bl, dk, dl, dm, dn, do, dp, aM int32
	var dq, dr, ds, bm, dt, aN, du, aO, bn, bo, dv, aa, bp, dw, bq, ab int32
	var aP, R, S, l, n, dx, br, bs, ac, ad, dy, bt, dz, dA, bu, dB int32
	var bv, ae, dC, bw, bx, dD, dE, aQ, by, dF, bz, bA, bB, aR, dG, aS int32
	var aT, dH, bC, af, aU, dI, aV, dJ, dK, dL, dM, dN, D, dO, dP, dQ int32
	var dR, dS, dT, aW, ag, ah, ai, bD, bE, dU, dV, dW, dX, dY, dZ, d0 int32
	var aX, d1, d2, aY, bF, d3, d4, d5, aj, ak, aZ, d6, bG, bH, d7, d8 int32
	var o, d9, ea, bI, al, am, a0, eb, bJ, bK, bL, ec, bM, bN, bO, bP int32
	var ed, bQ, ee, ef, bR, bS, bT, bU, eg, eh, ei, ej, ek, el, E, em int32
	var en, eo, bV, ep, d, eq, er, bW, bX, an, F, A, B, es, et, bY int32
	var bZ, ao, b0, b1, eu, ev, ew, b2, ap, ex, b3, b4, ey, ez, a1, eA int32
	var b5, T, eB, aq, b6, b7, eC, eD, ar, eE, eF, eG, U, eH, b8, eI int32
	var a2, eJ, eK, eL, b9, eM, V, W, as, at, au, G, av, aw, ax, eN int32
	var a3, eO, eP, eQ, eR, eS, H, eT, eU, eV, eW, eX, eY, a4, ay, az int32
	var aA, ca, cb, eZ, e0, e1, e2, e3, e4, e5, a5, e6, e7, a6, cc, e8 int32
	var e9, fa, aB, aC, a7, fb, cd, ce, fc, fd, p, fe, ff, cf, aD, aE int32
	var a8, fg, cg, ch, ci, fh, cj, ck, cl, cm, fi, cn, fj, fk, co, cp int32
	var cq, cr, fl, fm, fn, fo, fp, fq, I, fr, fs, ft, cs, fu, X, fv int32
	var fw, fx, J, fy, fz, q, r, s, t, u, v, w, x, y, z, fA int32
	var fB, fC, fD, fE, fF, f, fG, fH, fI int32
	h = 0
	ct = m.G1
	if ct == 2 {
		goto p
	}
	i = l0
	c = l1
	Y = l2
	a9 = h
	K = h
	L = h
	ba = h
	N = h
	O = h
	P = h
q:
	cI = m.G1
	if cI == 2 {
		goto r
	}
	g = h
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	Q = a9
	j = ba
u:
	cR = m.G1
	if Q != 0 {
		goto v
	}
	bb = 1
w:
	if bb != 0 {
		goto x
	}
	bo = Q
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	ab = bo
	aP = K
	R = L
	S = N
	l = O
	n = P
A:
	dx = m.G1
	if dx == 0 {
		goto B
	}
	ac = ab
	ad = aP
C:
	dy = m.G1
	if ad != 0 {
		goto D
	}
	bt = 1
E:
	if bt != 0 {
		goto F
	}
	ae = ac
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	bz = ae
	bA = ad
I:
	bB = bz
	aR = bA
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	af = bB
	aU = aR
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	d = i
N:
	eq = m.G1
	if eq == 0 {
		goto O
	}
	an = af
	F = aU
	A = j
	B = S
P:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto Q
	}
	if B != 0 {
		T = R
		goto R
	}
	bY = 127
	bZ = int32(uint32(A)>>22) & bY
	ao = bZ
	b0 = base.B2i32(bZ != bY)
S:
	if b0 != 0 {
		goto T
	}
	b1 = 1
U:
	if b1 != 0 {
		goto V
	}
	ap = ao
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	b5 = ap
Y:
	T = b5
R:
	eB = m.G1
	if eB == 0 {
		goto Z
	}
	ar = an
aa:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	U = c
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	a2 = A
ae:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
	b9 = U
ag:
	eM = m.G1
	if eM == 0 {
		J = d
		goto b
	}
	V = d
	W = b9
	as = ar
	at = F
	au = T
	G = a2
	av = B
	aw = l
	ax = n
f:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	X = V
ai:
	fv = m.G1
	if fv == 0 {
		goto aj
	}
ak:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	J = X
b:
	fy = m.G1
	if fy == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 40
	cx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = cy
	c = cH
	Y = cz
	a9 = cA
	K = cB
	L = cD
	ba = cC
	N = cE
	O = cF
	P = cG
	goto q
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = z
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 40
	m.StepsLeft = b
	return 0
r:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	g = cO
	goto s
t:
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = base.B2i32(Y == 0)
	j = cQ
	goto u
v:
	bb = cR
	goto w
x:
	cS = m.G1
	bc = 0
	if base.B2i32(cS == bc)|base.B2i32(g == bc) != 0 {
		goto ao
	}
	aN = Q
ap:
	du = m.G1
	if du == 0 {
		goto aq
	}
	bn = aN
ar:
	bo = bn
	goto y
ao:
	aF = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	k = c
	aH = 174
	bd = aF
at:
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	aI = aF
av:
	c8 = m.G1
	if c8 == 0 {
		goto aw
	}
	aJ = aF
	C = bd
ax:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto ay
	}
	if aJ != 0 {
		Z = C
		goto c
	}
	if k&3 != 0 {
		Z = C
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = base.B2i32(db&30 != 2)
az:
	if bf != 0 {
		goto aA
	}
	bg = 1
aB:
	if bg != 0 {
		goto aC
	}
	aL = k
aD:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aI == 1) != 0 {
		goto aE
	}
	bj = C
aF:
	Z = bj
c:
	dj = m.G1
	if dj == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G1
	if dt == 1 {
		q = i
		r = c
		s = Q
		t = K
		u = L
		v = j
		w = N
		x = O
		y = P
		z = 0
		goto a
	}
	aN = bm
	goto ap
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aG)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	k = cY
	aH = cZ
	bd = c0
	goto at
h:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bl
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = C
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bm = 0
	goto g
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aI = c7
	goto av
aw:
	be = 0
	aJ = base.B2i32(k == be)
	C = be
	goto ax
ay:
	bf = aJ
	goto az
aA:
	bg = c9
	goto aB
aC:
	dc = m.G1
	bh = 0
	if base.B2i32(dc == bh)|base.B2i32(aI == bh) != 0 {
		goto aH
	}
	aK = k
aI:
	df = m.G1
	if df|aK == 0 {
		Z = C
		goto c
	}
	aL = aK
	goto aD
aH:
	m.StepsLeft = b - 1
	dd = Fn6831(m, k)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bk = k
		bl = 0
		goto h
	}
	aK = dd
	goto aI
aE:
	m.StepsLeft = b - 1
	dh = Fn6861(m, aL, aH)
	a = m.M
	b = m.StepsLeft
	bi = 1
	di = m.G1
	if di == bi {
		bk = aL
		bl = bi
		goto h
	}
	bj = dh
	goto aF
aG:
	bm = Z
	goto g
aq:
	aO = aN & -3
	if aO != 0 {
		V = i
		W = c
		as = aO
		at = K
		au = L
		G = j
		av = N
		aw = O
		ax = P
		goto f
	}
	bn = aO
	goto ar
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&8192 != 0 {
		V = i
		W = c
		as = aa
		at = K
		au = L
		G = j
		av = N
		aw = O
		ax = P
		goto f
	}
	bp = c + 12
	dw = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 1
	ab = aa
	aP = bq
	R = bq
	S = bp
	l = dw
	n = base.B2i32(uint32(aa&532676608) < 12582912)
	goto A
B:
	if n != 0 {
		bB = ab
		aR = aP
		goto J
	}
	br = 127
	bs = int32(uint32(ab)>>22) & br
	ac = bs
	ad = base.B2i32(bs != br)
	goto C
D:
	bt = dy
	goto E
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 1) != 0 {
		goto aJ
	}
	bv = ac
aK:
	ae = bv
	goto G
aJ:
	m.StepsLeft = b - 1
	dA = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dB = m.G1
	if dB == bu {
		q = i
		r = c
		s = ac
		t = ad
		u = R
		v = j
		w = S
		x = l
		y = n
		z = bu
		goto a
	}
	bv = dA
	goto aK
H:
	bw = 0
	if ae < bw {
		aQ = bw
		goto i
	}
	bx = ae & 16777215
	dD = *(*int32)(unsafe.Add(a, _consts[38]))
	if dD <= bx {
		aQ = 0
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bx<<4)+uint32(_consts[39])))
	aQ = dE
i:
	by = aQ + 12
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = by
	bA = dF
	goto I
K:
	aS = aR + l + 16
	aT = 24
	dH = base.B2i32(uint32(aT) < uint32(aS))
	if uint32(aT) < uint32(aS) {
		goto aL
	}
	bC = aT
aM:
	af = bC
	aU = dH
	goto L
aL:
	bC = aS
	goto aM
M:
	aV = 0
	dJ = m.G1
	if dJ == 2 {
		goto aN
	}
	aW = i
	ag = j
	ah = 5
	ai = af
	bD = aV
	bE = aV
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aX = aV
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	aj = aW
	ak = bD
	aZ = bE
aS:
	d6 = m.G1
	bG = 0
	if base.B2i32(d6 == bG)|base.B2i32(aX == bG) != 0 {
		goto aT
	}
	o = aj
aU:
	d9 = m.G1
	ea = m.G1
	if ea != 0 {
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if o&3 != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al&31 != 26 {
		goto d
	}
	if al&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al & -131078
	bK = al
	bL = bI
aW:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	bM = bK
	bN = bL
	bO = base.B2i32(ec&64 == 0)
aX:
	if bO != 0 {
		goto aY
	}
	bP = 1
aZ:
	if bP != 0 {
		goto a0
	}
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ep = m.G1
	if ep == 1 {
		q = i
		r = c
		s = af
		t = aU
		u = R
		v = j
		w = S
		x = l
		y = n
		z = 2
		goto a
	}
	d = bV
	goto N
aN:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 24
	dN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(D)))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aW = dO
	ag = dT
	ah = dP
	ai = dQ
	bD = dR
	bE = dS
	goto aO
k:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bU
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aZ
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bV = 0
	goto j
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aX = d0
	goto aQ
aR:
	d2 = m.G0
	aY = d2 - 16
	m.G0 = aY
	bF = 12
	d3 = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+bF)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+328)))
	aj = d5
	ak = aY
	aZ = aY + bF
	goto aS
aT:
	bH = 1
	m.StepsLeft = b - 1
	d7 = Fn2812(m, aj, ag, ah, bH, ai, aZ)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bH {
		bR = aj
		bS = ah
		bT = ai
		bU = 0
		goto k
	}
	o = d7
	goto aU
aV:
	bM = ah
	bN = ai
	bO = ag
	goto aX
d:
	am = int32(uint32(bI-12) >> 2)
	a0 = 127
	eb = base.B2i32(uint32(am) < uint32(a0))
	if uint32(am) < uint32(a0) {
		goto a3
	}
	bJ = a0
a4:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bJ<<19 | 1610612736
	bK = eb
	bL = am
	goto aW
a3:
	bJ = am
	goto a4
aY:
	bP = d9
	goto aZ
a0:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aX == 1) != 0 {
		goto a5
	}
a6:
	goto a1
a5:
	m.StepsLeft = b - 1
	Fn2813(m, o)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ee = m.G1
	if ee == bQ {
		bR = o
		bS = bM
		bT = bN
		bU = bQ
		goto k
	}
	goto a6
a2:
	m.G0 = ak + 16
	bV = o
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = bW & 532676608
	an = er
	F = bX
	A = bW
	B = base.B2i32(uint32(bX) < 12582912)
	goto P
Q:
	ao = R
	b0 = B
	goto S
T:
	b1 = es
	goto U
V:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 3) != 0 {
		goto a7
	}
	b2 = ao
a8:
	ap = b2
	goto W
a7:
	m.StepsLeft = b - 1
	ev = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		q = d
		r = c
		s = an
		t = F
		u = ao
		v = A
		w = B
		x = l
		y = n
		z = 3
		goto a
	}
	b2 = ev
	goto a8
X:
	b3 = 0
	if ap < b3 {
		a1 = b3
		goto l
	}
	b4 = ap & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[38]))
	if ey <= b4 {
		a1 = 0
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b4<<4)+uint32(_consts[39])))
	a1 = ez
l:
	eA = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	b5 = eA
	goto Y
Z:
	aq = an + T
	if aq == 0 {
		goto m
	}
	if aq == 0 {
		goto m
	}
	b6 = 16
	base.MemoryCopy(m, d+b6, c+b6, aq)
m:
	b7 = 12
	eC = *(*int32)(unsafe.Add(a, uint32(c+b7)))
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = eC
	if F == 532676608 {
		ar = aq
		goto aa
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eD | A&535822336
	J = d
	goto b
ab:
	m.StepsLeft = b - 1
	eF = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		q = d
		r = c
		s = ar
		t = F
		u = T
		v = A
		w = B
		x = l
		y = n
		z = 4
		goto a
	}
	U = eF
	goto ac
ad:
	b8 = A & 3145728
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b8 | eI
	if U == 0 {
		J = d
		goto b
	}
	a2 = b8
	goto ae
af:
	m.StepsLeft = b - 1
	eK = Fn1948(m, d, U)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		q = d
		r = U
		s = ar
		t = F
		u = T
		v = a2
		w = B
		x = l
		y = n
		z = 5
		goto a
	}
	b9 = eK
	goto ag
ah:
	a3 = 0
	eO = m.G1
	if eO == 2 {
		goto a9
	}
	a4 = V
	ay = G
	az = 8197
	aA = 24
	ca = a3
	cb = a3
ba:
	eZ = m.G1
	if eZ == 2 {
		goto bb
	}
	a5 = a3
bc:
	e6 = m.G1
	if e6 == 0 {
		goto bd
	}
	aB = a4
	aC = ca
	a7 = cb
be:
	fb = m.G1
	cd = 0
	if base.B2i32(fb == cd)|base.B2i32(a5 == cd) != 0 {
		goto bf
	}
	p = aB
bg:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto bh
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if p&3 != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD&31 != 26 {
		goto e
	}
	if aD&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD & -131078
	ch = aD
	ci = cf
bi:
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	cj = ch
	ck = ci
	cl = base.B2i32(fh&64 == 0)
bj:
	if cl != 0 {
		goto bk
	}
	cm = 1
bl:
	if cm != 0 {
		goto bm
	}
bn:
	fk = m.G1
	if fk == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fu = m.G1
	if fu == 1 {
		q = V
		r = W
		s = as
		t = at
		u = au
		v = G
		w = av
		x = aw
		y = ax
		z = 6
		goto a
	}
	X = cs
	goto ai
a9:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 24
	eS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = eT
	ay = eY
	az = eU
	aA = eV
	ca = eW
	cb = eX
	goto ba
o:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cr
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = a7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	cs = 0
	goto n
bb:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	a5 = e5
	goto bc
bd:
	e7 = m.G0
	a6 = e7 - 16
	m.G0 = a6
	cc = 12
	e8 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+cc)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+328)))
	aB = fa
	aC = a6
	a7 = a6 + cc
	goto be
bf:
	ce = 1
	m.StepsLeft = b - 1
	fc = Fn2812(m, aB, ay, az, ce, aA, a7)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == ce {
		co = aB
		cp = az
		cq = aA
		cr = 0
		goto o
	}
	p = fc
	goto bg
bh:
	cj = az
	ck = aA
	cl = ay
	goto bj
e:
	aE = int32(uint32(cf-12) >> 2)
	a8 = 127
	fg = base.B2i32(uint32(aE) < uint32(a8))
	if uint32(aE) < uint32(a8) {
		goto bp
	}
	cg = a8
bq:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cg<<19 | 1610612736
	ch = fg
	ci = aE
	goto bi
bp:
	cg = aE
	goto bq
bk:
	cm = fe
	goto bl
bm:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a5 == 1) != 0 {
		goto br
	}
bs:
	goto bn
br:
	m.StepsLeft = b - 1
	Fn2813(m, p)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fj = m.G1
	if fj == cn {
		co = p
		cp = cj
		cq = ck
		cr = cn
		goto o
	}
	goto bs
bo:
	m.G0 = aC + 16
	cs = p
	goto n
aj:
	*(*int64)(unsafe.Add(a, uint32(X+16))) = 0
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5941(m, G, W, X)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		q = X
		r = W
		s = as
		t = at
		u = au
		v = G
		w = av
		x = aw
		y = ax
		z = 7
		goto a
	}
	goto am
an:
	if Y != 0 {
		goto bt
	}
bu:
	m.StepsLeft = b
	return J
bt:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = fz | 16384
	goto bu
}
func Fn5987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, bO, bP, e int32
	var c, aJ, al, B, aK, C, o, bQ, bR, bS, bT, bU, bV, bW, h, bX int32
	var aL, am, an, f, bY, aM, D, bZ, b0, b1, b2, b3, E, b4, b5, b6 int32
	var b7, b8, d, aN, aO, ao, ap, b9, ca, cb, cc, cd, ce, cf, I, cg int32
	var aP, J, K, ch, aQ, ci, aR, cj, ck, i, cl, L, aq, N, O, cm int32
	var aS, aT, P, Q, cn, aU, co, cp, aV, cq, aW, ar, cr, cs, aX, ct int32
	var aY, aZ, as, at, cu, cv, cw, cx, a0, p, cy, a1, au, av, aw, ax int32
	var ay, cz, cA, cB, cC, cD, cE, F, cF, cG, cH, cI, cJ, a2, R, S int32
	var cK, a3, a4, T, U, cL, a5, cM, cN, a6, cO, a7, V, cP, a8, a9 int32
	var ba, cQ, cR, az, cS, cT, cU, bb, W, X, Y, cV, cW, cX, aA, cY int32
	var cZ, bc, bd, j, y, be, c0, bf, Z, aa, c1, q, c2, bg, bh, bi int32
	var bj, c3, bk, c4, ab, ac, aB, aC, c5, bl, c6, c7, bm, c8, G, aD int32
	var H, aE, c9, aF, bn, bo, bp, da, bq, db, ad, ae, aG, aH, dc, br int32
	var dd, de, bs, df, bt, bu, bv, bw, k, z, A, af, ag, dg, bx, dh int32
	var by, bz, bA, di, ah, ai, aj, ak, dj, bB, dk, dl, dm, bC, aI, dn int32
	var do, dp, dq, dr, r, s, t, u, v, w, x, ds, dt, du, dv, dw int32
	var dx, l, dy, dz, dA int32
	_ = do
	n = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	e = l0
	c = l1
	aJ = n
	al = n
	B = n
	aK = n
	C = n
	o = n
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	h = n
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	an = aJ
	f = aK
m:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(h == aM) != 0 {
		goto n
	}
o:
	cJ = m.G1
	if cJ == 0 {
		goto p
	}
	R = an
	S = al
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	T = R
	U = S
s:
	cL = m.G1
	if U != 0 {
		goto t
	}
	a5 = 1
u:
	if a5 != 0 {
		goto v
	}
	V = T
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	W = V
	X = U
	Y = B
y:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	aA = W
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
	bd = X
C:
	j = aA
	y = bd
	be = Y
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	Z = be
	aa = C
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	q = aa
H:
	c2 = m.G1
	if c2 == 0 {
		goto I
	}
	ab = c
	ac = j
	aB = y
	aC = Z
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	bm = ab
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	G = bm
	aD = ac
	H = aB
	aE = aC
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	ad = G
	ae = aD
	aG = H
	aH = aE
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bs = ad
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	k = bs
	z = ae
	A = aG
	af = aH
	ag = q
c:
	dg = m.G1
	if dg == 0 {
		goto T
	}
	ah = A
	ai = af
	aj = ag
	ak = o
U:
	dj = m.G1
	bB = 0
	if ak&base.B2i32(dj == bB) == bB {
		goto V
	}
	aI = ah
W:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	dq = m.G1
	if dq == 0 {
		goto Z
	}
d:
	dr = m.G1
	if dr == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 32
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bI
	c = bP
	aJ = bJ
	al = bK
	B = bL
	aK = bM
	C = bN
	o = bO
	goto i
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = x
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 32
	m.StepsLeft = b
	return 0
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	h = bW
	goto k
l:
	aL = m.G0
	am = aL - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c
	an = aL
	f = am
	goto m
n:
	D = 0
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	d = e
	aN = D
	aO = D
	ao = D
	ap = D
ac:
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	I = D
ae:
	cg = m.G1
	if cg == 0 {
		goto af
	}
	J = aN
	K = aO
ag:
	ch = m.G1
	if K != 0 {
		goto ah
	}
	aQ = 1
ai:
	if aQ == 0 {
		p = J
		goto b
	}
	ci = m.G1
	aR = 0
	if base.B2i32(ci == aR)|base.B2i32(I == aR) != 0 {
		goto aj
	}
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	L = J
	aq = K
	N = ao
	O = ap
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	P = L
	Q = aq
ao:
	cn = m.G1
	if Q != 0 {
		goto ap
	}
	aU = 1
aq:
	if aU != 0 {
		goto ar
	}
	ar = P
as:
	cr = m.G1
	if cr == 0 {
		goto at
	}
	aY = ar
	aZ = Q
au:
	as = aY
	at = aZ
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	a0 = as
az:
	p = a0
b:
	cy = m.G1
	a1 = 3145728
	if base.B2i32(cy == 0)&base.B2i32(p&a1 == a1) != 0 {
		goto aA
	}
f:
	cI = m.G1
	if cI == 1 {
		r = c
		s = an
		t = al
		u = B
		v = C
		w = o
		x = 0
		goto a
	}
	goto o
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = b4
	aN = b8
	aO = b5
	ao = b7
	ap = b6
	goto ac
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ay
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aw
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	goto f
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	I = cf
	goto ae
af:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aP
	K = base.B2i32(aP&1074288640 == 0)
	goto ag
ah:
	aQ = ch
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5885(m, d)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		au = J
		av = K
		aw = ao
		ax = ap
		ay = 0
		goto e
	}
	goto ak
al:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&8192 == 0 {
		p = i
		goto b
	}
	if d == 0 {
		p = i
		goto b
	}
	if d&3 != 0 {
		p = i
		goto b
	}
	if i&1073745920 == 0 {
		p = i
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	L = i
	aq = 1
	N = base.B2i32(uint32(i&532676608) < 12582912)
	O = cl
	goto am
an:
	if N != 0 {
		as = L
		at = aq
		goto av
	}
	aS = 127
	aT = int32(uint32(L)>>22) & aS
	P = aT
	Q = base.B2i32(aT != aS)
	goto ao
ap:
	aU = cn
	goto aq
ar:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
	aW = P
aC:
	ar = aW
	goto as
aB:
	m.StepsLeft = b - 1
	cp = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cq = m.G1
	if cq == aV {
		au = P
		av = Q
		aw = N
		ax = O
		ay = aV
		goto e
	}
	aW = cp
	goto aC
at:
	m.StepsLeft = b - 1
	cs = Fn1926(m, ar)
	a = m.M
	b = m.StepsLeft
	aX = cs + 12
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = ct
	goto au
aw:
	m.StepsLeft = b - 1
	Fn5875(m, d, O, 0, at)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		au = as
		av = at
		aw = N
		ax = O
		ay = 2
		goto e
	}
	goto ax
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = cx
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = p & -3145729
	goto f
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	R = a2 & 3145728
	S = a2
	goto q
r:
	if R != 0 {
		j = R
		y = S
		be = B
		goto D
	}
	a3 = 127
	a4 = int32(uint32(S)>>22) & a3
	T = a4
	U = base.B2i32(a4 != a3)
	goto s
t:
	a5 = cL
	goto u
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto aD
	}
	a7 = T
aE:
	V = a7
	goto w
aD:
	m.StepsLeft = b - 1
	cN = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cO = m.G1
	if cO == a6 {
		r = c
		s = T
		t = U
		u = B
		v = C
		w = o
		x = a6
		goto a
	}
	a7 = cN
	goto aE
x:
	a8 = c + 16
	a9 = 0
	if V < a9 {
		az = a9
		goto g
	}
	ba = V & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[38]))
	if cQ <= ba {
		az = 0
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[39])))
	az = cR
g:
	cS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cT&32 != 0 {
		goto aF
	}
	bb = a8
aG:
	W = az
	X = bb
	Y = cS
	goto y
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = cU
	goto aG
z:
	m.StepsLeft = b - 1
	cW = Fn5894(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		r = c
		s = W
		t = X
		u = Y
		v = C
		w = o
		x = 2
		goto a
	}
	aA = cW
	goto A
B:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = aA | cZ&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	bd = bc
	goto C
E:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bf
	aa = base.B2i32(12582911 < uint32(bf&532676608))
	goto F
G:
	if aa != 0 {
		k = c
		z = j
		A = y
		af = Z
		ag = aa
		goto c
	}
	q = base.B2i32(j == 2097152)
	goto H
I:
	if q != 0 {
		G = c
		aD = j
		H = y
		aE = Z
		goto N
	}
	bg = base.B2i32(j != 1048576)
	if j != 1048576 {
		k = c
		z = j
		A = y
		af = bg
		ag = q
		goto c
	}
	bh = c + 16
	bi = 0
	bj = base.B2i32(y&8192 == bi)
	if bj == bi {
		goto aH
	}
	bk = bh
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = c4
	ac = bk
	aB = bj
	aC = bg
	goto J
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = c3
	goto aI
K:
	bl = 1
	m.StepsLeft = b - 1
	c6 = Fn5917(m, e, ac, ab, bl)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bl {
		r = ab
		s = ac
		t = aB
		u = aC
		v = q
		w = o
		x = 3
		goto a
	}
	bm = c6
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
O:
	aF = (H ^ aE) & 532676608
	if aF != 0 {
		k = G
		z = aD
		A = H
		af = aF
		ag = q
		goto c
	}
	bn = G + 16
	bo = 0
	bp = base.B2i32(H&8192 == bo)
	if bp == bo {
		goto aJ
	}
	bq = bn
aK:
	db = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ad = db
	ae = bq
	aG = bp
	aH = aF
	goto P
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(bn)))
	bq = da
	goto aK
Q:
	br = 1
	m.StepsLeft = b - 1
	dd = Fn5917(m, e, ae, ad, br)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == br {
		r = ad
		s = ae
		t = aG
		u = aH
		v = q
		w = o
		x = 4
		goto a
	}
	bs = dd
	goto R
S:
	bt = 2097152
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = bu & 3145728
	if bv != bt {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
aL:
	if bv == 1048576 {
		goto aN
	}
	bw = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = bu&-3145729 | bw
	goto aM
aN:
	bw = bt
	goto aO
T:
	bx = k + 16
	if A&8192 != 0 {
		goto aP
	}
	by = bx
aQ:
	bz = 127
	bA = int32(uint32(A)>>22) & bz
	di = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ah = bA
	ai = by
	aj = di
	ak = base.B2i32(bA != bz)
	goto U
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dh
	goto aQ
V:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
	bC = ah
aS:
	aI = bC
	goto W
aR:
	m.StepsLeft = b - 1
	dl = Fn1919(m, k)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		r = k
		s = z
		t = ah
		u = ai
		v = aj
		w = ak
		x = 5
		goto a
	}
	bC = dl
	goto aS
X:
	m.StepsLeft = b - 1
	do = Fn5985(m, e, ai, aj, aI, z)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		r = k
		s = z
		t = aI
		u = ai
		v = aj
		w = ak
		x = 6
		goto a
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
aa:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bq, br, bs, bt, bu, B, bv, bw, bx, by, f, T, d, ax, bz int32
	var bA, bB, bC, bD, bE, bF, l, bG, ay, U, g, bH, az, bI, aA, V int32
	var bJ, aB, bK, n, bL, bM, bN, bO, bP, bQ, bR, bS, q, bT, bU, bV int32
	var bW, bX, bY, bZ, aC, b0, b1, b2, W, b3, aD, aE, b4, b5, b6, b7 int32
	var b8, b9, ca, aF, cb, cc, cd, ce, cf, aG, cg, ch, aH, ci, cj, ck int32
	var cl, cm, cn, co, j, cp, cq, cr, cs, ct, cu, cv, X, cw, Y, cx int32
	var cy, aI, aJ, aK, Z, cz, aL, cA, cB, cC, aM, cD, cE, aN, cF, cG int32
	var cH, cI, cJ, aO, cK, cL, cM, cN, cO, cP, aP, cQ, aa, cR, cS, r int32
	var cT, cU, cV, C, cW, cX, cY, cZ, c0, c1, c2, s, c3, c4, c5, c6 int32
	var c7, D, aQ, e, aR, aS, c8, c9, da, db, dc, dd, de, E, df, aT int32
	var dg, t, F, ab, dh, aU, di, dj, o, dk, dl, G, aV, dm, u, dn int32
	var do, dp, dq, dr, v, ds, dt, du, dv, dw, c, aW, aX, ac, ad, dx int32
	var dy, dz, dA, dB, dC, dD, H, dE, aY, I, J, dF, aZ, dG, a0, dH int32
	var dI, h, dJ, K, ae, L, N, dK, a1, a2, O, P, dL, a3, dM, dN int32
	var a4, dO, a5, af, dP, dQ, a6, dR, a7, a8, ag, ah, dS, dT, dU, dV int32
	var a9, k, dW, ba, ai, aj, ak, al, am, dX, dY, dZ, d0, d1, d2, w int32
	var d3, d4, d5, bb, d6, d7, bc, an, d8, bd, ao, p, Q, d9, ea, eb int32
	var be, bf, R, bg, bh, ec, ed, ee, bi, ap, ef, bj, bk, eg, eh, aq int32
	var ar, ei, ej, bl, bm, bn, ek, as, at, au, av, el, em, en, eo, ep int32
	var eq, x, er, es, et, bo, eu, bp, aw, ev, y, z, A, ew, ex, ey int32
	var ez, eA, eB, S, eC, eD, eE int32
	i = 0
	bq = m.G1
	if bq == 2 {
		goto o
	}
	f = l0
	T = l1
	d = l2
	ax = i
p:
	bz = m.G1
	if bz == 2 {
		goto q
	}
	l = i
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	U = i
	g = ax
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	az = U
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	V = g
x:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(l == aB) != 0 {
		goto y
	}
z:
	n = V
e:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
D:
	aP = n
E:
	cQ = m.G1
	if cQ != 0 {
		goto F
	}
	aa = base.B2i32(1 < f)
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	r = aa
I:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	C = f
K:
	cW = m.G1
	if base.B2i32(cW == 0)&base.B2i32(C == 2) != 0 {
		aw = r
		goto i
	}
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 4) != 0 {
		goto L
	}
	bp = r
M:
	aw = bp
i:
	ev = m.G1
	if ev == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = bv
	T = bw
	d = bx
	ax = by
	goto p
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = A
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = z
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	m.StepsLeft = b
	return 0
q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	l = bF
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	U = base.B2i32(ay&542720 == 0)
	g = ay
	goto t
u:
	if U != 0 {
		aP = g
		goto E
	}
	az = base.B2i32(d == 0)
	goto v
w:
	if az != 0 {
		n = g
		goto e
	}
	if d&3 != 0 {
		n = g
		goto e
	}
	if g&16415 != 16389 {
		n = g
		goto e
	}
	aA = g & -16411
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	V = aA
	goto x
y:
	m.StepsLeft = b - 1
	Fn2457(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		y = f
		z = V
		A = 0
		goto a
	}
	goto z
A:
	bM = m.G1
	if bM == 2 {
		goto O
	}
	q = d
P:
	bT = m.G1
	if bT == 2 {
		goto Q
	}
	aC = 0
R:
	b0 = m.G1
	if b0 == 0 {
		goto S
	}
	W = q
T:
	b3 = m.G1
	aD = 0
	if base.B2i32(b3 == aD)|base.B2i32(aC == aD) != 0 {
		goto U
	}
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
c:
	aG = 1
	cg = m.G1
	if cg == aG {
		y = f
		z = n
		A = aG
		goto a
	}
	goto B
O:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	q = bS
	goto P
X:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aE
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aF
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = W
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aF
	goto c
Q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aC = bZ
	goto R
S:
	if q == 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if b1&8 == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[65]))
	W = b2
	goto T
U:
	aE = 0
	m.StepsLeft = b - 1
	Fn2345(m, W, 16880680, aE)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aH = 0
	ci = m.G1
	if ci == 2 {
		goto Y
	}
	j = d
Z:
	cp = m.G1
	if cp == 2 {
		goto aa
	}
	X = aH
ab:
	cw = m.G1
	if cw != 0 {
		goto ac
	}
	Y = base.B2i32(j == 0)
ad:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto ae
	}
	if Y != 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if aI&2048 != 0 {
		goto f
	}
	aJ = base.B2i32(aI&16415 != 16389)
af:
	if aJ != 0 {
		goto ag
	}
	aK = 1
ah:
	Z = 0
	cz = m.G1
	if base.B2i32(cz == Z)|base.B2i32(X == Z) != 0 {
		goto ai
	}
	aL = Z
aj:
	if aL != 0 {
		goto ak
	}
al:
	cB = m.G1
	if cB == 0 {
		goto j
	}
f:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(X == 1) != 0 {
		goto am
	}
an:
	cE = m.G1
	if cE == 0 {
		goto ao
	}
j:
	cP = m.G1
	if cP == 1 {
		y = f
		z = n
		A = 2
		goto a
	}
	goto D
Y:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	j = co
	goto Z
k:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aN
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + aO
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = j
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aO
	goto j
aa:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	X = cv
	goto ab
ac:
	Y = aH
	goto ad
ae:
	aJ = Y
	goto af
ag:
	aK = cx
	goto ah
ai:
	aL = aK
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5918(m, j)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aN = 0
		goto k
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn2455(m, j)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cD = m.G1
	if cD == aM {
		aN = aM
		goto k
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aa = aP
	goto G
H:
	if aa == 0 {
		goto ap
	}
aq:
	r = 2
	goto I
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cS == 0 {
		aw = 2
		goto i
	}
	goto aq
J:
	m.StepsLeft = b - 1
	cU = Fn6197(m, f, T)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		y = f
		z = r
		A = 3
		goto a
	}
	C = cU
	goto K
L:
	cY = m.G1
	if cY == 2 {
		goto ar
	}
	D = C
	aQ = i
	e = d
	aR = i
	aS = i
as:
	c8 = m.G1
	if c8 == 2 {
		goto at
	}
	E = i
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	t = aQ
	F = aR
	ab = aS
aw:
	dh = m.G1
	aU = 0
	if base.B2i32(dh == aU)|base.B2i32(E == aU) != 0 {
		goto ax
	}
	o = D
ay:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto az
	}
	G = base.B2i32(F <= o)
aA:
	if G != 0 {
		goto aB
	}
	aV = 1
aC:
	if aV != 0 {
		goto aD
	}
	bn = t
aE:
	ek = m.G1
	if ek == 0 {
		bo = bn
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eu = m.G1
	if eu == 1 {
		y = C
		z = r
		A = 4
		goto a
	}
	bp = bo
	goto M
ar:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = c7
	aQ = c4
	e = c3
	aR = c5
	aS = c6
	goto as
g:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = av
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ab
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 20
	bo = 0
	goto l
at:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	E = de
	goto au
av:
	aT = e + 12
	dg = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = 2
	F = dg
	ab = aT
	goto aw
ax:
	m.StepsLeft = b - 1
	di = Fn6019(m, e, D)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		as = D
		at = t
		au = F
		av = 0
		goto g
	}
	o = di
	goto ay
az:
	G = F
	goto aA
aB:
	aV = dk
	goto aC
aD:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(E == 1) != 0 {
		goto aF
	}
aG:
	d7 = m.G1
	if d7 == 0 {
		goto aH
	}
	ao = o
	p = t
	Q = G
aI:
	d9 = m.G1
	ea = m.G1
	if ea != 0 {
		goto aJ
	}
	if ao == 0 {
		goto aK
	}
	be = 127
	bf = int32(uint32(Q)>>22) & be
	R = bf
	bg = base.B2i32(bf != be)
aL:
	if bg != 0 {
		goto aM
	}
	bh = 1
aN:
	if bh != 0 {
		goto aO
	}
	ap = R
aP:
	ef = m.G1
	if ef == 0 {
		goto aQ
	}
d:
	ej = m.G1
	if ej != 0 {
		goto aR
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl&3145728 != 1048576 {
		goto aS
	}
aT:
	bm = e
aU:
	bn = bm
	goto aE
aF:
	u = 0
	dn = m.G1
	if dn == 2 {
		goto aV
	}
	c = e
	aW = u
	aX = u
	ac = u
	ad = u
aW:
	dx = m.G1
	if dx == 2 {
		goto aX
	}
	H = u
aY:
	dE = m.G1
	if dE == 0 {
		goto aZ
	}
	I = aW
	J = aX
a0:
	dF = m.G1
	if J != 0 {
		goto a1
	}
	aZ = 1
a2:
	if aZ == 0 {
		k = I
		goto b
	}
	dG = m.G1
	a0 = 0
	if base.B2i32(dG == a0)|base.B2i32(H == a0) != 0 {
		goto a3
	}
a4:
	dI = m.G1
	if dI == 0 {
		goto a5
	}
	K = I
	ae = J
	L = ac
	N = ad
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	O = K
	P = ae
a8:
	dL = m.G1
	if P != 0 {
		goto a9
	}
	a3 = 1
ba:
	if a3 != 0 {
		goto bb
	}
	af = O
bc:
	dP = m.G1
	if dP == 0 {
		goto bd
	}
	a7 = af
	a8 = P
be:
	ag = a7
	ah = a8
bf:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(H == 2) != 0 {
		goto bg
	}
bh:
	dU = m.G1
	if dU == 0 {
		goto bi
	}
	a9 = ag
bj:
	k = a9
b:
	dW = m.G1
	ba = 3145728
	if base.B2i32(dW == 0)&base.B2i32(k&ba == ba) != 0 {
		goto bk
	}
m:
	bb = 1
	d6 = m.G1
	if d6 == bb {
		as = o
		at = t
		au = G
		av = bb
		goto g
	}
	goto aG
aV:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	du = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = ds
	aW = dw
	aX = dt
	ac = dv
	ad = du
	goto aW
h:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = am
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ak
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	goto m
aX:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	H = dD
	goto aY
aZ:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aY
	J = base.B2i32(aY&1074288640 == 0)
	goto a0
a1:
	aZ = dF
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5885(m, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		ai = I
		aj = J
		ak = ac
		al = ad
		am = 0
		goto h
	}
	goto a4
a5:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h&8192 == 0 {
		k = h
		goto b
	}
	if c == 0 {
		k = h
		goto b
	}
	if c&3 != 0 {
		k = h
		goto b
	}
	if h&1073745920 == 0 {
		k = h
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = h
	ae = 1
	L = base.B2i32(uint32(h&532676608) < 12582912)
	N = dJ
	goto a6
a7:
	if L != 0 {
		ag = K
		ah = ae
		goto bf
	}
	a1 = 127
	a2 = int32(uint32(K)>>22) & a1
	O = a2
	P = base.B2i32(a2 != a1)
	goto a8
a9:
	a3 = dL
	goto ba
bb:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(H == 1) != 0 {
		goto bl
	}
	a5 = O
bm:
	af = a5
	goto bc
bl:
	m.StepsLeft = b - 1
	dN = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dO = m.G1
	if dO == a4 {
		ai = O
		aj = P
		ak = L
		al = N
		am = a4
		goto h
	}
	a5 = dN
	goto bm
bd:
	m.StepsLeft = b - 1
	dQ = Fn1926(m, af)
	a = m.M
	b = m.StepsLeft
	a6 = dQ + 12
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = a6
	a8 = dR
	goto be
bg:
	m.StepsLeft = b - 1
	Fn5875(m, c, N, 0, ah)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ai = ag
		aj = ah
		ak = L
		al = N
		am = 2
		goto h
	}
	goto bh
bi:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = dV
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(c))) = k & -3145729
	goto m
aH:
	*(*int32)(unsafe.Add(a, uint32(ab))) = o
	bc = e + 16
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an&8192 != 0 {
		goto bn
	}
	bd = bc
bo:
	ao = base.B2i32(12582911 < uint32(an&532676608))
	p = bd + o
	Q = an
	goto aI
bn:
	d8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = d8
	goto bo
aJ:
	R = ao
	bg = Q
	goto aL
aK:
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(eb)
	goto d
aM:
	bh = d9
	goto aN
aO:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(E == 2) != 0 {
		goto bp
	}
	bi = R
bq:
	ap = bi
	goto aP
bp:
	m.StepsLeft = b - 1
	ed = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		as = R
		at = p
		au = Q
		av = 2
		goto g
	}
	bi = ed
	goto bq
aQ:
	bj = 0
	if ap < bj {
		aq = bj
		goto n
	}
	bk = ap & 16777215
	eg = *(*int32)(unsafe.Add(a, _consts[38]))
	if eg <= bk {
		aq = 0
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[39])))
	aq = eh
n:
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ei)
	if ar < 2 {
		goto d
	}
	if ar == 0 {
		goto d
	}
	base.MemoryFill(m, p, int32(0), ar)
	goto d
aR:
	bm = p
	goto aU
aS:
	*(*int32)(unsafe.Add(a, uint32(e))) = bl & -3145729
	goto aT
N:
	m.StepsLeft = b
	return aw
}
func Fn6174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cd = Fn5310(m, Q, al, am, an, aQ, aR)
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
	z = *(*int32)(unsafe.Add(a, _consts[18]))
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
	c0 = Fn5298(m, S, at)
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
	dk = Fn4447(m, x, 5, 16845851, 3377)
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
	dp = Fn1951(m, c, q)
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
	Fn6007(m, c, p, H, q, 0, I)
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
	dM = Fn1948(m, J, bl)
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
	dS = Fn1948(m, V, aD)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[89]))
	W = d7
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16881373, 0)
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
	ec = *(*int32)(unsafe.Add(a, _consts[89]))
	ab = ec
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16821588, n)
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
	eh = *(*int32)(unsafe.Add(a, _consts[89]))
	ah = eh
	ai = n + 16
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16881411, ai)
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
	em = *(*int32)(unsafe.Add(a, _consts[65]))
	aM = em
	goto am
an:
	m.StepsLeft = b - 1
	Fn2345(m, aM, 16880810, 0)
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
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = Fn1919(m, d)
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
	bt = *(*int32)(unsafe.Add(a, _consts[38]))
	if bt <= aB {
		ad = 0
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[39])))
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
	bz = Fn5894(m, P, R, Q)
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
	bG = Fn5956(m, d)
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
	bK = Fn5459(m, c, e, v, v)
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
	bQ = Fn1962(m, E, f, 0, c)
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
	bU = Fn5459(m, c, e, x, f)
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
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[90]))))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[91]))
	Y = b5
	Z = s + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16807987, Z)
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
	cb = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = cb
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16806805, s)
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
func Fn6237(m *base.Module, l0 int32, l1 int32) int32 {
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
	var hz, hA, hB, hC, bv, bw, bx, cE, by, hD, hE, hF, hG, hH, hI, hJ int32
	var cF, hK, hL, Z, bz, bA, hM, cG, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var aa, hV, hW, hX, hY, hZ, h0, h1, P, h2, h3, h4, cH, aJ, aK, h5 int32
	var h6, h7, aL, h8, cI, h9, ia, ib, ic, id, ab, ie, ig, ih, ii, ij int32
	var bB, bC, bD, cJ, bE, ik, il, im, in, io, ip, iq, cK, ir, is, ac int32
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
	da = Fn6235(m, r, w)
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
	ae = 3654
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
	Fn1750(m, q, 4033, ae)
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
	Fn2348(m, q, 2)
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
	dB = *(*int32)(unsafe.Add(a, _consts[75]))
	aN = dB
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16799524, 0)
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
	R = 16783010
	aQ = 2803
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
	d7 = Fn1784(m, ai, bV, 10)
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
	ea = Fn6293(m, R)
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
	Fn7035(m, ak, aS, aQ, aR, bX)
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
	S = 16890377
	aW = 2803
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
	eG = Fn1784(m, an, bZ, 10)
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
	eJ = Fn6293(m, S)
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
	Fn7035(m, ap, aY, aW, aX, b1)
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
	T = 16800706
	a2 = 3655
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
	ff = Fn1784(m, as, b4, 10)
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
	fi = Fn6293(m, T)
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
	Fn7035(m, au, a4, a2, a3, b6)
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
	U = 16794479
	a8 = 3656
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
	fO = Fn1784(m, ax, b9, 10)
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
	fR = Fn6293(m, U)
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
	Fn7035(m, az, ba, a8, a9, cb)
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
	V = 16911680
	be = 3657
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
	gn = Fn1784(m, aC, ce, 10)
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
	gr = Fn6293(m, V)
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
	Fn7035(m, aE, bg, be, bf, cg)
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
	gN = Fn6285(m, L)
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
	g8 = *(*int32)(unsafe.Add(a, _consts[22]))
	aH = g8
	aI = cw ^ W - cw
	goto bF
bG:
	br = 1
	m.StepsLeft = b - 1
	ha = Fn1604(m, aH, br, br)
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
	hq = Fn6285(m, L)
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
	cE = cD
	by = 1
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
	cE = hC
	by = hB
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
	Fn7036(m, bv, bw, 9, bz, by)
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
	h0 = Fn6282(m, N)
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
	h4 = Fn6298(m, P)
	a = m.M
	b = m.StepsLeft
	cH = h4
	goto bZ
af:
	m.StepsLeft = b - 1
	h6 = Fn6285(m, aJ)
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
	cJ = cI
	bE = 1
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
	cJ = ij
	bE = ii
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
	Fn7036(m, bB, bC, 9, bF, bE)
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
func Fn6384(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bu, bv, bw, bx, by, d, bz, bA, bB, bC, bD, v, az, aA, aB int32
	var aC, bE, bF, bG, bH, bI, bJ, bK, g, bL, bM, aD, bN, bO, Y, aE int32
	var aF, bP, bQ, Z, c, i, H, w, bR, aG, bS, aH, bT, bU, bV, bW int32
	var bX, aa, bY, bZ, b0, ab, aI, ac, b1, b2, b3, b4, b5, b6, b7, aJ int32
	var b8, b9, ad, ca, I, J, cb, aK, aL, cc, cd, aM, ce, cf, cg, ch int32
	var ci, cj, ck, ae, cl, cm, cn, aN, co, aO, cp, K, cq, L, cr, cs int32
	var aP, af, ct, cu, ag, x, y, z, A, cv, aQ, cw, aR, aS, cx, cy int32
	var cz, cA, cB, ah, cC, cD, cE, ai, aj, aT, cF, cG, cH, cI, cJ, cK int32
	var cL, aU, cM, cN, N, cO, O, P, cP, aV, cQ, cR, aW, cS, cT, cU int32
	var cV, cW, cX, cY, ak, cZ, c0, c1, aX, aY, c2, aZ, c3, al, c4, a0 int32
	var c5, c6, a1, B, Q, R, c7, S, c8, a2, c9, da, db, dc, dd, am int32
	var de, df, dg, T, an, a3, dh, di, dj, dk, dl, dm, dn, a4, do, dp int32
	var a5, j, dq, a6, a7, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, ao int32
	var dB, dC, dD, dE, dF, a8, a9, dG, C, dH, dI, dJ, dK, ba, dL, dM int32
	var dN, ap, bb, dO, bc, U, dP, k, l, n, o, p, dQ, dR, dS, dT int32
	var dU, dV, e, dW, dX, dY int32
	var aq, dZ, d0, d1, q, r, h, d2, ar, V, bd, D, be, as, bf, bg int64
	var bh, bi, at, W, bj, E, bk, au, bl, bm, bn, bo, d3, d4, F, X int64
	var d5, G, av, bp, aw, ax, bq, d6, br, d7, bs, ay, bt, s, t, u int64
	f = 0
	aq = 0
	bu = m.G1
	if bu == 2 {
		goto f
	}
	v = l0
	az = f
	aA = f
	aB = f
	aC = f
	q = aq
	r = aq
	h = aq
g:
	bE = m.G1
	if bE == 2 {
		goto h
	}
	g = f
i:
	bL = m.G1
	if bL == 0 {
		goto j
	}
	c = az
	i = aA
	H = aB
	w = aC
k:
	bR = m.G1
	aG = 0
	if w&base.B2i32(bR == aG) == aG {
		goto l
	}
	K = v
m:
	cq = m.G1
	if cq != 0 {
		goto n
	}
	L = base.B2i32(i != 2)
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	x = K
	y = i
	z = L
	A = w
q:
	cv = m.G1
	aQ = 0
	if A&base.B2i32(cv == aQ) == aQ {
		goto r
	}
	al = x
s:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	c6 = m.G1
	if c6 == 0 {
		U = 6
		goto b
	}
	a1 = al
	B = y
	Q = z
	R = A
v:
	c7 = m.G1
	if c7 != 0 {
		goto w
	}
	S = c + 40
x:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
	C = S
	F = q
	X = r
B:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	G = h
D:
	dJ = m.G1
	if dJ == 0 {
		goto E
	}
	ba = B
	ay = F
	bt = X
F:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	ap = C
H:
	if ap != 0 {
		goto I
	}
	bb = 0
J:
	dO = m.G1
	if dO != 0 {
		goto K
	}
	bc = bb
L:
	U = bc
b:
	dP = m.G1
	if dP == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 44
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d0 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	d1 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = bz
	az = bA
	aA = bD
	aB = bB
	aC = bC
	q = dZ
	r = d0
	h = d1
	goto g
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = p
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = u
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 44
	m.StepsLeft = b
	return 0
h:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto i
j:
	bM = m.G0
	aD = bM + -64
	m.G0 = aD
	bN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bO = m.G0
	Y = bO - 16
	m.G0 = Y
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(aF+248)))
	if bP == 0 {
		goto N
	}
	Z = 2
O:
	m.G0 = Y + 16
	c = aD
	i = bN
	H = Z
	w = base.B2i32(Z == 2)
	goto k
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(aF+244)))
	Z = bQ
	goto O
l:
	bS = m.G1
	aH = 0
	if base.B2i32(bS == aH)|base.B2i32(g == aH) != 0 {
		goto P
	}
	aO = v
Q:
	cp = m.G1
	if cp == 0 {
		U = 6
		goto b
	}
	K = aO
	goto m
P:
	bT = m.G1
	if bT == 2 {
		goto R
	}
	ab = i
	aI = f
	ac = H
S:
	b1 = m.G1
	if b1 == 2 {
		goto T
	}
	aJ = f
U:
	b8 = m.G1
	if b8 == 0 {
		goto V
	}
	I = ab
	J = aI
W:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(aJ == aK) != 0 {
		goto X
	}
	aM = I
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	co = m.G1
	if co == 1 {
		k = v
		l = i
		n = H
		o = w
		s = q
		t = r
		u = h
		p = 0
		goto a
	}
	aO = aN
	goto Q
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = bZ
	aI = b0
	ac = bY
	goto S
aa:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = J
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aN = 0
	goto c
T:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aJ = b7
	goto U
V:
	b9 = m.G0
	ad = b9 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	ca = *(*int32)(unsafe.Add(a, _consts[92]))
	I = ca
	J = ad
	goto W
X:
	aL = 1
	m.StepsLeft = b - 1
	cc = Fn6978(m, ac, I, aL, J)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aL {
		goto aa
	}
	aM = cc
	goto Y
Z:
	m.G0 = J + 16
	aN = aM
	goto c
n:
	L = H
	goto o
p:
	if L != 0 {
		a1 = K
		B = i
		Q = L
		R = w
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aP
	af = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(af+248)))
	if ct != 0 {
		goto ab
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af+244)))
	ag = cu
ac:
	x = cs
	y = af
	z = ag
	A = base.B2i32(ag == 2)
	goto q
ab:
	ag = 2
	goto ac
r:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 1) != 0 {
		goto ad
	}
	aZ = x
ae:
	c3 = m.G1
	if c3 == 0 {
		U = 6
		goto b
	}
	al = aZ
	goto s
ad:
	aR = 2
	aS = 0
	cx = m.G1
	if cx == aR {
		goto af
	}
	ai = z
	aj = x
	aT = aS
ag:
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	aU = aS
ai:
	cM = m.G1
	if cM == 0 {
		goto aj
	}
	O = aj
	P = aT
ak:
	cP = m.G1
	aV = 0
	if base.B2i32(cP == aV)|base.B2i32(aU == aV) != 0 {
		goto al
	}
	aW = O
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = 1
	c2 = m.G1
	if c2 == aY {
		k = x
		l = y
		n = z
		o = A
		s = q
		t = r
		u = h
		p = aY
		goto a
	}
	aZ = aX
	goto ae
af:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cC
	aj = cD
	aT = cE
	goto ag
ao:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = P
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aX = 0
	goto d
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aU = cL
	goto ai
aj:
	cN = m.G0
	N = cN - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N))) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aR
	cO = *(*int32)(unsafe.Add(a, _consts[93]))
	O = cO
	P = N
	goto ak
al:
	m.StepsLeft = b - 1
	cQ = Fn6978(m, ai, O, 2, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ao
	}
	aW = cQ
	goto am
an:
	m.G0 = P + 16
	aX = aW
	goto d
t:
	a0 = 1
	m.StepsLeft = b - 1
	Fn6437(m, y, a0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a0 {
		k = al
		l = y
		n = z
		o = A
		s = q
		t = r
		u = h
		p = 2
		goto a
	}
	goto u
w:
	S = a1
	goto x
y:
	a2 = 0
	c9 = m.G1
	if c9 == 2 {
		goto ap
	}
	T = S
	an = B
	a3 = a2
aq:
	dh = m.G1
	if dh == 2 {
		goto ar
	}
	a4 = a2
as:
	do = m.G1
	if do == 0 {
		goto at
	}
	j = a3
au:
	dq = m.G1
	a6 = 0
	if base.B2i32(dq == a6)|base.B2i32(a4 == a6) != 0 {
		goto av
	}
aw:
	ds = m.G1
	if ds == 0 {
		goto ax
	}
e:
	dE = m.G1
	if dE == 1 {
		k = S
		l = B
		n = Q
		o = R
		s = q
		t = r
		u = h
		p = 3
		goto a
	}
	goto z
ap:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	df = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(am)+8))
	T = de
	an = df
	a3 = dg
	goto aq
ay:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = T
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto e
ar:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a4 = dn
	goto as
at:
	dp = m.G0
	a5 = dp - 16
	m.G0 = a5
	j = a5
	goto au
av:
	a7 = 1
	m.StepsLeft = b - 1
	Fn6581(m, j, an, a7)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == a7 {
		goto ay
	}
	goto aw
ax:
	dt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(T))) = d2
	du = base.I32_div_s(dt, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_s(du)
	m.G0 = j + 16
	goto e
A:
	a8 = c + 16
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	V = 0
	bd = 1000000000
	D = 32
	be = int64(uint64(ar) >> (uint(D) % 64))
	as = 4294967295
	bf = ar & as
	bg = bd * bf
	bh = int64(uint64(bg)>>(uint(D)%64)) + bd*be
	bi = bf*V + bh&as
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ar*V + V + V*be + int64(uint64(bh)>>(uint(D)%64)) + int64(uint64(bi)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(a8))) = bg&as | bi<<(uint(D)%64)
	at = *(*int64)(unsafe.Add(a, uint32(c)+48))
	W = 0
	bj = 1000
	E = 32
	bk = int64(uint64(at) >> (uint(E) % 64))
	au = 4294967295
	bl = at & au
	bm = bj * bl
	bn = int64(uint64(bm)>>(uint(E)%64)) + bj*bk
	bo = bl*W + bn&au
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at*W + W + W*bk + int64(uint64(bn)>>(uint(E)%64)) + int64(uint64(bo)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bm&au | bo<<(uint(E)%64)
	a9 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a9
	d3 = *(*int64)(unsafe.Add(a, uint32(c)))
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	C = dG
	F = d4
	X = d3
	goto B
C:
	m.StepsLeft = b - 1
	d5 = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		k = C
		l = B
		n = Q
		o = R
		s = F
		t = X
		u = h
		p = 4
		goto a
	}
	G = d5
	goto D
E:
	av = F + X
	if uint64(av) < uint64(F) {
		goto az
	}
	bp = av
aA:
	aw = G + bp
	dK = base.B2i32(uint64(aw) < uint64(G))
	ax = -1
	if uint64(aw) < uint64(G) {
		goto aB
	}
	bq = aw
aC:
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if d6 != 0 {
		goto aD
	}
	br = bq
aE:
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if d7 != 0 {
		goto aF
	}
	bs = br
aG:
	ba = dK
	ay = bs
	bt = av
	goto F
az:
	bp = -1
	goto aA
aB:
	bq = ax
	goto aC
aD:
	br = ax
	goto aE
aF:
	bs = ax
	goto aG
G:
	m.StepsLeft = b - 1
	dM = Fn6439(m, C, ay, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = C
		l = ba
		n = Q
		o = R
		s = ay
		t = bt
		u = G
		p = 5
		goto a
	}
	ap = dM
	goto H
I:
	bb = 6
	goto J
K:
	bc = ap
	goto L
M:
	m.G0 = c - -64
	m.StepsLeft = b
	return U
}
func Fn6546(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b4, b5, b6, b7, b8, A, b9, ca, cb, cc, cd, ce, x, aG, aH int32
	var X, Y, Z, cf, cg, ch, ci, cj, ck, cl, f, cm, cn, aI, L, e int32
	var co, aJ, aa, cp, cq, cr, cs, ct, ab, cu, cv, cw, i, ac, aK, cx int32
	var cy, cz, cA, cB, cC, cD, aL, cE, cF, aM, B, cG, aN, aO, cH, cI int32
	var s, cJ, cK, cL, ad, aP, ae, aQ, aR, aS, aT, aU, C, aV, aW, aX int32
	var aY, cM, cN, cO, cP, cQ, cR, af, cS, cT, cU, aZ, cV, c, cW, cX int32
	var a0, t, g, cY, K, cZ, a1, c0, ag, c1, c2, c3, c4, c5, ah, c6 int32
	var c7, c8, j, ai, a2, c9, da, db, dc, dd, de, df, a3, dg, dh, a4 int32
	var D, di, a5, a6, dj, dk, u, dl, dm, dn, aj, a7, ak, a8, a9, ba int32
	var bb, bc, E, bd, be, bf, bg, do, dp, dq, dr, ds, dt, al, du, dv int32
	var dw, bh, bi, dx, am, dy, an, dz, bj, dA, dB, dC, dD, dE, dF, dG int32
	var N, dH, dI, dJ, dK, dL, dM, dN, dO, bk, bl, dP, dQ, bm, dR, dS int32
	var dT, dU, dV, dW, bn, dX, dY, dZ, d0, d1, bo, d2, bp, w, d3, d4 int32
	var d5, bq, O, d6, ao, ap, d7, d8, aq, d9, br, F, P, ea, bs, eb int32
	var bt, ar, ec, ed, ee, ef, eg, as, eh, ei, ej, k, at, bu, ek, el int32
	var em, en, eo, ep, eq, bv, er, es, bw, G, et, bx, by, eu, ev, v int32
	var ew, ex, ey, au, bz, av, bA, bB, bC, bD, bE, H, bF, bG, bH, bI int32
	var ez, eA, eB, eC, eD, eE, aw, eF, eG, eH, bJ, eI, d, eJ, bK, eK int32
	var eL, eM, eN, eO, eP, eQ, bL, eR, eS, eT, eU, eV, eW, eX, bM, eY int32
	var eZ, Q, e0, bN, e1, e2, ax, e3, e4, e5, e6, e7, e8, bO, e9, fa int32
	var fb, fc, fd, bP, fe, h, ff, fg, fh, bQ, R, fi, ay, az, fj, fk int32
	var aA, fl, bR, fm, aB, fn, bS, fo, fp, fq, fr, fs, ft, fu, S, fv int32
	var fw, fx, fy, fz, fA, fB, fC, bT, bU, fD, fE, bV, fF, fG, fH, fI int32
	var fJ, fK, bW, fL, fM, fN, fO, fP, bX, fQ, y, fR, fS, fT, bY, T int32
	var fU, aC, aD, fV, fW, aE, fX, bZ, fY, b0, b1, I, b2, fZ, f0, f1 int32
	var b3, aF, f2, f3, f4, f5, l, n, o, p, q, r, f6, f7, f8, f9 int32
	var ga, gb, J, gc, gd, ge int32
	var U, V, W int64
	z = 0
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	x = l0
	aG = z
	aH = z
	X = z
	Y = z
	Z = z
r:
	cf = m.G1
	if cf == 2 {
		goto s
	}
	f = z
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	L = aG
	e = aH
v:
	co = m.G1
	aJ = 0
	if base.B2i32(co == aJ)|base.B2i32(f == aJ) != 0 {
		goto w
	}
	c = Y
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	t = X
	g = Z
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	K = L
B:
	cZ = m.G1
	if K != 0 {
		goto C
	}
	a1 = 1
D:
	if a1 != 0 {
		goto E
	}
	an = K
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bp = an
H:
	w = bp
c:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	O = x
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	ap = O
L:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aq = ap
d:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	F = aq
	P = w
P:
	ea = m.G1
	if F != 0 {
		goto Q
	}
	bs = 1
R:
	if bs != 0 {
		goto S
	}
	b1 = F
	I = P
	b2 = t
T:
	fZ = m.G1
	if fZ == 0 {
		goto U
	}
	aF = b1
V:
	f2 = m.G1
	if f2 == 0 {
		goto W
	}
X:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 9) != 0 {
		goto Y
	}
b:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+4))
	x = b9
	aG = ce
	aH = ca
	X = cb
	Y = cc
	Z = cd
	goto r
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	m.StepsLeft = b
	return 0
s:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	f = cl
	goto t
u:
	cn = m.G0
	aI = cn - 16
	m.G0 = aI
	L = 0
	e = aI
	goto v
w:
	aa = 0
	cp = m.G1
	if cp == 2 {
		goto aa
	}
	i = 3
	ac = aa
	aK = aa
ab:
	cx = m.G1
	if cx == 2 {
		goto ac
	}
	aL = aa
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	B = aK
af:
	cG = m.G1
	aN = 0
	if base.B2i32(cG == aN)|base.B2i32(aL == aN) != 0 {
		goto ag
	}
	s = ac
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = m.G1
	if cV == 1 {
		l = x
		n = L
		o = X
		p = Y
		q = Z
		r = 0
		goto a
	}
	c = aZ
	goto x
aa:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i = cu
	ac = cw
	aK = cv
	goto ab
aj:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aO
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	aZ = 0
	goto e
ac:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aL = cD
	goto ad
ae:
	cF = m.G0
	aM = cF - 16
	m.G0 = aM
	B = aM
	goto af
ag:
	aO = 0
	m.StepsLeft = b - 1
	cH = Fn1414(m, aO, i)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aj
	}
	s = cH
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cK&32 != 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s+20)))
	ad = cL
al:
	if i == 0 {
		goto f
	}
	aP = i & 7
	if aP == 0 {
		goto am
	}
	ae = ad
	aQ = aP
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	aR = ae + 4
	aS = aQ - 1
	if aS != 0 {
		ae = aR
		aQ = aS
		goto an
	}
	aT = aR
	aU = i & -8
ao:
	if uint32(i) < 8 {
		goto f
	}
	C = aT
	aV = aU
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 8589934594
	*(*int64)(unsafe.Add(a, uint32(C))) = U
	*(*int64)(unsafe.Add(a, uint32(C+24))) = U
	*(*int64)(unsafe.Add(a, uint32(C+16))) = U
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(C+aW))) = U
	aX = aV - aW
	if aX != 0 {
		C = C + 32
		aV = aX
		goto ap
	}
f:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY&8192 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = i
ar:
	m.G0 = B + 16
	aZ = s
	goto e
ak:
	ad = s + 12
	goto al
am:
	aT = ad
	aU = i
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(s))) = aY&-4161537 | i<<15
	goto ar
y:
	cX = *(*int32)(unsafe.Add(a, _consts[61]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cX+572)))
	t = a0
	g = base.B2i32(a0&1 == 0)
	goto z
A:
	if g != 0 {
		w = L
		goto c
	}
	K = base.B2i32(x <= 0)
	goto B
C:
	a1 = cZ
	goto D
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	am = K
at:
	dy = m.G1
	if dy == 0 {
		w = am
		goto c
	}
	an = am
	goto F
as:
	ag = 0
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	j = x
	ai = ag
	a2 = ag
av:
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	a3 = ag
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	D = a2
az:
	di = m.G1
	a5 = 0
	if base.B2i32(di == a5)|base.B2i32(a3 == a5) != 0 {
		goto aA
	}
	u = ai
aB:
	dl = m.G1
	if dl == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	dx = m.G1
	if dx == bi {
		l = x
		n = K
		o = t
		p = c
		q = g
		r = bi
		goto a
	}
	am = bh
	goto at
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j = c6
	ai = c8
	a2 = c7
	goto av
aD:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = D
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bh = 0
	goto g
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a3 = df
	goto ax
ay:
	dh = m.G0
	a4 = dh - 16
	m.G0 = a4
	D = a4
	goto az
aA:
	a6 = 0
	m.StepsLeft = b - 1
	dj = Fn1414(m, a6, j)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aD
	}
	u = dj
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dm&32 != 0 {
		goto aE
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aj = dn
aF:
	if j == 0 {
		goto h
	}
	a7 = j & 7
	if a7 == 0 {
		goto aG
	}
	ak = aj
	a8 = a7
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	a9 = ak + 4
	ba = a8 - 1
	if ba != 0 {
		ak = a9
		a8 = ba
		goto aH
	}
	bb = a9
	bc = j & -8
aI:
	if uint32(j) < 8 {
		goto h
	}
	E = bb
	bd = bc
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(E))) = V
	*(*int64)(unsafe.Add(a, uint32(E+24))) = V
	*(*int64)(unsafe.Add(a, uint32(E+16))) = V
	be = 8
	*(*int64)(unsafe.Add(a, uint32(E+be))) = V
	bf = bd - be
	if bf != 0 {
		E = E + 32
		bd = bf
		goto aJ
	}
h:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg&8192 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u+12))) = j
aL:
	m.G0 = D + 16
	bh = u
	goto g
aE:
	aj = u + 12
	goto aF
aG:
	bb = aj
	bc = j
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(u))) = bg&-4161537 | j<<15
	goto aL
G:
	bj = 0
	dA = m.G1
	if dA == 2 {
		goto aM
	}
	N = bj
aN:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	bk = bj
aP:
	if base.B2i32(dH == 0)|base.B2i32(bk == 0) != 0 {
		goto aQ
	}
	bm = N
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		l = x
		n = an
		o = t
		p = c
		q = g
		r = 2
		goto a
	}
	bp = bo
	goto H
aM:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	N = dG
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bl
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bn
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = N
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bn
	bo = 0
	goto i
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bk = dO
	goto aP
aQ:
	bl = 0
	m.StepsLeft = b - 1
	dP = Fn1414(m, bl, N)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aT
	}
	bm = dP
	goto aR
aS:
	bo = bm
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d4&32 != 0 {
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = d5
aV:
	*(*int32)(unsafe.Add(a, uint32(bq))) = w
	O = base.B2i32(w == 0)
	goto J
aU:
	bq = c + 12
	goto aV
K:
	if O != 0 {
		aq = O
		goto d
	}
	ao = w & 3
	if ao != 0 {
		aq = ao
		goto d
	}
	ap = ao
	goto L
M:
	m.StepsLeft = b - 1
	Fn2819(m, c, w)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		l = ap
		n = w
		o = t
		p = c
		q = g
		r = 3
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	br = 0
	F = base.B2i32(t&2 == br)
	P = br
	goto P
Q:
	bs = ea
	goto R
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 4) != 0 {
		goto aW
	}
	d = P
aX:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 5) != 0 {
		goto aY
	}
	h = t
aZ:
	ff = m.G1
	if ff == 0 {
		goto a0
	}
	R = F
a1:
	fi = m.G1
	if fi == 0 {
		goto a2
	}
	az = R
a3:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto a4
	}
a5:
	aA = az
j:
	fl = m.G1
	if fl == 0 {
		goto a6
	}
	aB = aA
a7:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 7) != 0 {
		goto a8
	}
	y = h
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	T = aB
bb:
	fU = m.G1
	if fU == 0 {
		goto bc
	}
	aD = T
bd:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 8) != 0 {
		goto be
	}
bf:
	aE = aD
k:
	fX = m.G1
	if fX != 0 {
		goto bg
	}
	bZ = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ
	fY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = fY
bh:
	b1 = b0
	I = d
	b2 = y
	goto T
aW:
	bt = 2
	ar = 0
	ec = m.G1
	if ec == bt {
		goto bi
	}
	k = bt
	at = ar
	bu = ar
bj:
	ek = m.G1
	if ek == 2 {
		goto bk
	}
	bv = ar
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
	G = bu
bn:
	et = m.G1
	bx = 0
	if base.B2i32(et == bx)|base.B2i32(bv == bx) != 0 {
		goto bo
	}
	v = at
bp:
	ew = m.G1
	if ew == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eI = m.G1
	if eI == 1 {
		l = F
		n = P
		o = t
		p = c
		q = g
		r = 4
		goto a
	}
	d = bJ
	goto aX
bi:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	ei = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = eh
	at = ej
	bu = ei
	goto bj
br:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = by
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bJ = 0
	goto l
bk:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bv = eq
	goto bl
bm:
	es = m.G0
	bw = es - 16
	m.G0 = bw
	G = bw
	goto bn
bo:
	by = 0
	m.StepsLeft = b - 1
	eu = Fn1414(m, by, k)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto br
	}
	v = eu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = v
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ex&32 != 0 {
		goto bs
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v+20)))
	au = ey
bt:
	if k == 0 {
		goto m
	}
	bz = k & 7
	if bz == 0 {
		goto bu
	}
	av = au
	bA = bz
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	bB = av + 4
	bC = bA - 1
	if bC != 0 {
		av = bB
		bA = bC
		goto bv
	}
	bD = bB
	bE = k & -8
bw:
	if uint32(k) < 8 {
		goto m
	}
	H = bD
	bF = bE
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(H))) = W
	*(*int64)(unsafe.Add(a, uint32(H+24))) = W
	*(*int64)(unsafe.Add(a, uint32(H+16))) = W
	bG = 8
	*(*int64)(unsafe.Add(a, uint32(H+bG))) = W
	bH = bF - bG
	if bH != 0 {
		H = H + 32
		bF = bH
		goto bx
	}
m:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = G + 12
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if bI&8192 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v+12))) = k
bz:
	m.G0 = G + 16
	bJ = v
	goto l
bs:
	au = v + 12
	goto bt
bu:
	bD = au
	bE = k
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(v))) = bI&-4161537 | k<<15
	goto bz
aY:
	bK = 0
	eK = m.G1
	if eK == 2 {
		goto bA
	}
	bL = bK
bB:
	eR = m.G1
	if eR == 2 {
		goto bC
	}
	bM = bK
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	Q = bL
bF:
	e0 = m.G1
	bN = 0
	if base.B2i32(e0 == bN)|base.B2i32(bM == bN) != 0 {
		goto bG
	}
	ax = Q
bH:
	e3 = m.G1
	if e3 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		l = F
		n = d
		o = t
		p = c
		q = g
		r = 5
		goto a
	}
	h = bP
	goto aZ
bA:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bL = eQ
	goto bB
bJ:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bO
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = Q
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bO
	bP = 0
	goto n
bC:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bM = eX
	goto bD
bE:
	eZ = *(*int32)(unsafe.Add(a, _consts[71]))
	Q = eZ
	goto bF
bG:
	m.StepsLeft = b - 1
	e1 = Fn2815(m, Q, 8, 40)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bJ
	}
	ax = e1
	goto bH
bI:
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 2
	bP = ax
	goto n
a0:
	if h == 0 {
		goto o
	}
	if h&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fg&32 != 0 {
		goto bK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bQ = fh
bL:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h
	R = base.B2i32(h == 0)
	goto a1
bK:
	bQ = d + 12
	goto bL
a2:
	if R != 0 {
		aA = R
		goto j
	}
	ay = h & 3
	if ay != 0 {
		aA = ay
		goto j
	}
	az = ay
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2819(m, d, h)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = az
		n = d
		o = h
		p = c
		q = g
		r = 6
		goto a
	}
	goto a5
a6:
	bR = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bR
	fm = *(*int32)(unsafe.Add(a, uint32(bR)))
	aB = fm
	goto a7
a8:
	bS = 0
	fo = m.G1
	if fo == 2 {
		goto bM
	}
	S = bS
bN:
	fv = m.G1
	fw = m.G1
	if fw == 2 {
		goto bO
	}
	bT = bS
bP:
	if base.B2i32(fv == 0)|base.B2i32(bT == 0) != 0 {
		goto bQ
	}
	bV = S
bR:
	fF = m.G1
	if fF == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fQ = m.G1
	if fQ == 1 {
		l = aB
		n = d
		o = h
		p = c
		q = g
		r = 7
		goto a
	}
	y = bX
	goto a9
bM:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	S = fu
	goto bN
bT:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bU
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + bW
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = S
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + bW
	bX = 0
	goto p
bO:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bT = fC
	goto bP
bQ:
	bU = 0
	m.StepsLeft = b - 1
	fD = Fn1414(m, bU, S)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bT
	}
	bV = fD
	goto bR
bS:
	bX = bV
	goto p
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fS&32 != 0 {
		goto bU
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bY = fT
bV:
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = y
	T = base.B2i32(y == 0)
	goto bb
bU:
	bY = d + 12
	goto bV
bc:
	if T != 0 {
		aE = T
		goto k
	}
	aC = y & 3
	if aC != 0 {
		aE = aC
		goto k
	}
	aD = aC
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2819(m, d, y)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		l = aD
		n = d
		o = y
		p = c
		q = g
		r = 8
		goto a
	}
	goto bf
bg:
	b0 = aE
	goto bh
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if f0&32 != 0 {
		goto bW
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b3 = f1
bX:
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = I
	aF = base.B2i32(I == 0)
	goto V
bW:
	b3 = c + 12
	goto bX
W:
	if aF != 0 {
		goto b
	}
	if I&3 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2819(m, c, I)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		l = aF
		n = I
		o = b2
		p = c
		q = g
		r = 9
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return c
}
func Fn6658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b4, b5, b6, b7, b8, q, b9, ca, cb, cc, cd, ce, cf, cg, a0 int32
	var d, ag, a1, y, ah, f, g, ch, ci, cj, ck, cl, cm, cn, e, co int32
	var cp, a2, c, F, cq, aA, aB, G, ai, cr, a3, aC, cs, a4, ct, cu int32
	var H, cv, cw, cx, cy, cz, I, cA, cB, cC, cD, cE, r, J, K, a5 int32
	var a6, cF, cG, cH, cI, cJ, cK, cL, aj, cM, cN, a7, D, L, cO, cP int32
	var a8, a9, aD, N, O, cQ, ak, aE, aF, cR, ba, cS, cT, bb, cU, bc int32
	var cV, al, cW, P, Q, R, cX, bd, cY, cZ, be, bf, bg, c0, c1, c2 int32
	var aG, c3, c4, c5, aH, aI, aJ, aK, c6, c7, c8, c9, da, db, S, dc int32
	var dd, de, bh, bi, df, s, dg, bj, dh, bk, am, an, di, aL, dj, dk int32
	var dl, dm, dn, ao, do, dp, dq, dr, aM, T, bl, bm, ds, dt, du, dv int32
	var dw, dx, dy, bn, dz, dA, aN, dB, ap, aO, aq, dC, bo, dD, dE, aP int32
	var dF, bp, bq, dG, dH, dI, dJ, dK, dL, ar, dM, dN, dO, br, dP, as int32
	var dQ, dR, z, U, dS, dT, bs, dU, dV, dW, dX, dY, aQ, dZ, bt, d0 int32
	var d1, d2, d3, d4, d5, d6, bu, d7, bv, d8, at, d9, bw, bx, ea, eb int32
	var t, ec, by, bz, bA, ed, bB, ee, ef, eg, eh, ei, ej, ek, aR, el int32
	var em, en, aS, eo, aT, ep, bC, eq, V, W, A, er, es, et, au, av int32
	var aw, eu, ev, ew, bD, ax, ay, ex, bE, w, X, ey, ez, eA, eB, eC int32
	var bF, bG, eD, eE, eF, eG, Y, Z, aa, ab, ac, eH, eI, eJ, bH, bI int32
	var bJ, bK, bL, eK, eL, aU, eM, eN, eO, eP, eQ, eR, bM, eS, eT, az int32
	var aV, eU, eV, eW, eX, eY, eZ, e0, aW, e1, bN, e2, e3, aX, e4, bO int32
	var e5, e6, bP, bQ, e7, e8, e9, fa, fb, fc, bR, fd, fe, ff, fg, fh int32
	var h, i, j, k, l, n, o, fi, fj, fk, fl, fm, fn, u, fo, fp int32
	var fq int32
	var fr, v, bS, bT, bU, fs, bV, ad, ft, fu, B, bW, bX, x, bY, bZ int64
	var ae, b0, fv, fw, b1, aY, aZ, fx, b2, E, af, b3, p int64
	_ = eE
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	a0 = l0
	d = l1
	ag = l2
	a1 = C
	y = C
	ah = C
	f = C
	g = C
	v = 0
k:
	ch = m.G1
	if ch == 2 {
		goto l
	}
	e = C
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	c = a0
	F = a1
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	G = F
	ai = ah
q:
	cr = m.G1
	if G != 0 {
		goto r
	}
	a3 = 1
s:
	aC = 0
	cs = m.G1
	if base.B2i32(cs == aC)|base.B2i32(e == aC) != 0 {
		goto t
	}
	a4 = aC
u:
	if a4 != 0 {
		goto v
	}
w:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	s = ai
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	am = G
	an = y
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	as = am
C:
	dQ = m.G1
	if dQ == 0 {
		goto D
	}
	z = as
	U = an
	ad = v
E:
	dS = m.G1
	if dS|U != 0 {
		goto F
	}
	bZ = 1
	bC = U
	ae = ad<<(uint(bZ)%64) | bZ
G:
	eq = m.G1
	if eq == 0 {
		goto H
	}
	V = bC
	W = f
	A = g
I:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	au = z
	av = V
	aw = W
	aZ = ae
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	ew = m.G1
	if ew != 0 {
		goto P
	}
	fx = *(*int64)(unsafe.Add(a, uint32(c)+72))
	b2 = fx
Q:
	bD = au
	ax = av
	ay = aw
	E = b2
R:
	ex = m.G1
	if ex == 0 {
		goto S
	}
	w = bD
	X = s
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
V:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
b:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto X
	}
	bF = base.B2i32(ag == 2)
Y:
	if bF != 0 {
		goto Z
	}
	bG = 1
aa:
	if bG != 0 {
		goto ab
	}
ac:
	eG = m.G1
	if eG == 0 {
		goto ad
	}
	Y = w
	Z = ax
	aa = X
	ab = ay
	ac = A
	af = E
c:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
af:
	eJ = m.G1
	if eJ == 0 {
		goto ag
	}
	bH = Y
	bI = Z
	bJ = aa
	bK = ab
	bL = ac
	b3 = af
ah:
	eK = m.G1
	if eK == 0 {
		goto ai
	}
	aU = c
aj:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 40
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fr = *(*int64)(unsafe.Add(a, uint32(q)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = b9
	d = cg
	ag = ca
	a1 = cb
	y = cc
	ah = cd
	f = ce
	g = cf
	v = fr
	goto k
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = o
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = n
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 40
	m.StepsLeft = b
	return 0
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	e = cn
	goto m
n:
	cp = m.G0
	a2 = cp - 80
	m.G0 = a2
	c = a2
	F = base.B2i32(d == 0)
	goto o
p:
	if F != 0 {
		Y = F
		Z = y
		aa = ah
		ab = f
		ac = g
		af = v
		goto c
	}
	if d&3 != 0 {
		Y = F
		Z = y
		aa = ah
		ab = f
		ac = g
		af = v
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = aA & 2048
	if aB != 0 {
		Y = aA
		Z = y
		aa = aB
		ab = f
		ac = g
		af = v
		goto c
	}
	G = base.B2i32(aA&16415 != 16389)
	ai = aB
	goto q
r:
	a3 = cr
	goto s
t:
	a4 = a3
	goto u
v:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = c
		i = G
		j = y
		k = ai
		l = f
		n = g
		p = v
		o = 0
		goto a
	}
	goto w
x:
	H = 0
	cv = m.G1
	if cv == 2 {
		goto an
	}
	r = d
	J = H
	K = H
	a5 = H
	a6 = H
ao:
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	aj = H
aq:
	cM = m.G1
	if cM == 0 {
		goto ar
	}
	D = a5
	L = a6
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	aD = J
	N = K
	O = D
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
	aF = aD
aw:
	cR = m.G1
	ba = 0
	if base.B2i32(cR == ba)|base.B2i32(aj == ba) != 0 {
		goto ax
	}
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
	bb = aF
aA:
	cU = m.G1
	if cU == 0 {
		goto aB
	}
	P = bb
	Q = N
	R = O
d:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aj == 1) != 0 {
		goto aC
	}
aD:
	cZ = m.G1
	if cZ == 0 {
		goto aE
	}
	be = P
	bf = Q
	bg = R
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
	aG = be
aH:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(aj == 2) != 0 {
		goto aI
	}
aJ:
	c5 = m.G1
	if c5 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	df = m.G1
	if df == bi {
		h = c
		i = G
		j = y
		k = ai
		l = f
		n = g
		p = v
		o = bi
		goto a
	}
	s = bh
	goto y
an:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+16))
	r = cA
	J = cB
	K = cE
	a5 = cC
	a6 = cD
	goto ao
e:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aK
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aI
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	bh = 0
	goto g
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aj = cL
	goto aq
ar:
	cN = m.G0
	a7 = cN - 16
	m.G0 = a7
	D = base.B2i32(r == 0)
	L = a7
	goto as
at:
	if D != 0 {
		P = J
		Q = K
		R = D
		goto d
	}
	if r&3 != 0 {
		P = J
		Q = K
		R = D
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if cP&31 != 12 {
		P = J
		Q = K
		R = D
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	a9 = a8 & -2
	aD = a9
	N = a8
	O = a9
	goto au
av:
	ak = aD
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 18008752 {
		bb = ak
		goto aA
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aE != 0 {
		ak = aE
		goto aL
	}
	aF = aE
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2371(m, O, 18008752)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aH = aF
		aI = N
		aJ = O
		aK = 0
		goto e
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bc = r + 20
	if N&1 == 0 {
		goto aM
	}
	al = bc
aN:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(al+28))))
	if cW&14336 != 6144 {
		be = al
		bf = N
		bg = O
		goto aF
	}
	m.G0 = L + 16
	bh = al
	goto g
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(bc)))
	al = cV
	goto aN
aC:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16859712)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cY = m.G1
	if cY == bd {
		aH = P
		aI = Q
		aJ = R
		aK = bd
		goto e
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c1 = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	c2 = Fn4410(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	aG = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, aG, 16959002, L)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aH = aG
		aI = bf
		aJ = bg
		aK = 2
		goto e
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bj = s + 28
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	bk = dh & 34815
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	am = c + 48
	an = bk
	goto A
B:
	aL = 0
	dj = m.G1
	if dj == 2 {
		goto aO
	}
	aM = 18587780
	T = am
	bl = aL
	bm = aL
aP:
	ds = m.G1
	if ds == 2 {
		goto aQ
	}
	bn = aL
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	ap = aM
	aO = bl
	aq = bm
aT:
	dC = m.G1
	bo = 0
	if base.B2i32(dC == bo)|base.B2i32(bn == bo) != 0 {
		goto aU
	}
	aP = ap
aV:
	dF = m.G1
	if dF == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		h = c
		i = am
		j = an
		k = s
		l = f
		n = g
		p = v
		o = 2
		goto a
	}
	as = br
	goto C
aO:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aM = do
	T = dp
	bl = dr
	bm = dq
	goto aP
aX:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aO
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	br = 0
	goto h
aQ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bn = dy
	goto aR
aS:
	dA = m.G0
	aN = dA - 16
	m.G0 = aN
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	ap = dB
	aO = aN + 8
	aq = aN
	goto aT
aU:
	m.StepsLeft = b - 1
	dD = Fn8059(m, ap, 1, aO)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aX
	}
	aP = dD
	goto aV
aW:
	if aP != 0 {
		goto aY
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bp
	bS = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	bT = 1000000000
	bU = base.I64_div_u_s(bS, bT)
	*(*int64)(unsafe.Add(a, uint32(T))) = bU
	fs = bS - bU*bT
	*(*uint32)(unsafe.Add(a, uint32(T)+8)) = uint32(fs)
	bq = bp
aZ:
	m.G0 = aq + 16
	br = bq
	goto h
aY:
	*(*int32)(unsafe.Add(a, _consts[16])) = aP
	bq = -1
	goto aZ
D:
	if as == -1 {
		bH = as
		bI = an
		bJ = s
		bK = f
		bL = g
		b3 = v
		goto ah
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = dR
	U = base.B2i32(bV - -4611686018427387904 < 0)
	ad = bV
	goto E
F:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 3) != 0 {
		goto a0
	}
	aT = U
a1:
	ep = m.G1
	if ep != 0 {
		goto a2
	}
	bY = base.I64_extend_i32_u(aT)
a3:
	bC = aT
	ae = bY
	goto G
a0:
	bs = 0
	dU = m.G1
	if dU == 2 {
		goto a4
	}
	B = ad
	bt = bs
	bW = 0
a5:
	d0 = m.G1
	if d0 == 2 {
		goto a6
	}
	bu = bs
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	at = bt
	x = bW
a9:
	d9 = m.G1
	bw = 0
	if base.B2i32(d9 == bw)|base.B2i32(bu == bw) != 0 {
		goto ba
	}
	t = at
bb:
	ec = m.G1
	if ec == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eo = m.G1
	if eo == 1 {
		h = c
		i = z
		j = U
		k = s
		l = f
		n = g
		p = ad
		o = 3
		goto a
	}
	aT = aS
	goto a1
a4:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aQ)))
	fu = *(*int64)(unsafe.Add(a, uint32(aQ)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	B = ft
	bt = dZ
	bW = fu
	goto a5
bd:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = B
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = x
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	aS = 0
	goto f
a6:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bu = d6
	goto a7
a8:
	if !(uint64(B+1073741824) <= 2147483647) {
		bX = B >> 63
		d8 = *(*int32)(unsafe.Add(a, _consts[22]))
		at = d8
		x = bX ^ B - bX
		goto a9
	}
	bv = 1
	aS = base.I32_wrap_i64(B)<<(uint(bv)%32) | bv
	goto f
ba:
	bx = 1
	m.StepsLeft = b - 1
	ea = Fn1604(m, at, 2, bx)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bx {
		goto bd
	}
	t = ea
	goto bb
bc:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if by&16384 != 0 {
		goto be
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = x
	if 4294967296 <= uint64(x) {
		goto bf
	}
	bB = base.B2i32(base.I32_wrap_i64(x) != 0)
bg:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bB
bh:
	if B < 0 {
		goto bi
	}
bj:
	aS = t
	goto f
be:
	*(*int64)(unsafe.Add(a, uint32(t+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto bk
	}
	bz = 0
bl:
	if 4294967296 <= uint64(x) {
		goto bm
	}
	bA = bz
bn:
	*(*int32)(unsafe.Add(a, uint32(t))) = by&-16744449 | bA
	goto bh
bk:
	bz = 32768
	goto bl
bm:
	bA = 65536
	goto bn
bf:
	bB = 2
	goto bg
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ee & -8193
	goto bj
a2:
	bY = ad
	goto a3
H:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
	b0 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b0
	V = c + 40
	W = c + 32
	A = c + 24
	goto I
J:
	m.StepsLeft = b - 1
	Fn6564(m, V, W, A)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		h = c
		i = z
		j = V
		k = s
		l = W
		n = A
		p = ae
		o = 4
		goto a
	}
	goto K
L:
	if z != 0 {
		fw = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fw
		b1 = 1
		aY = base.I64_extend_i32_s(z)<<(uint(b1)%64) | b1
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = aY
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
		au = c + 72
		av = c + 16
		aw = c + 8
		aZ = aY
		goto M
	}
	fv = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bD = z
	ax = V
	ay = W
	E = fv
	goto R
N:
	m.StepsLeft = b - 1
	Fn6565(m, au, av, aw)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = c
		i = au
		j = av
		k = s
		l = aw
		n = A
		p = aZ
		o = 5
		goto a
	}
	goto O
P:
	b2 = aZ
	goto Q
S:
	*(*int64)(unsafe.Add(a, uint32(s))) = E
	bE = base.I32_wrap_i64(E)
	w = bE
	X = bE & 1
	goto T
U:
	if X != 0 {
		goto b
	}
	if w == 0 {
		goto b
	}
	if w&2 != 0 {
		goto b
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn2819(m, d, w)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = c
		i = w
		j = ax
		k = X
		l = ay
		n = A
		p = E
		o = 6
		goto a
	}
	goto b
X:
	bF = w
	goto Y
Z:
	bG = eB
	goto aa
ab:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 7) != 0 {
		goto bo
	}
bp:
	goto ac
bo:
	m.StepsLeft = b - 1
	eE = Fn6646(m, d, ag)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = c
		i = w
		j = ax
		k = X
		l = ay
		n = A
		p = E
		o = 7
		goto a
	}
	goto bp
ad:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
ae:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		h = c
		i = Y
		j = Z
		k = aa
		l = ab
		n = ac
		p = af
		o = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eL = *(*int32)(unsafe.Add(a, _consts[16]))
	aU = eL
	goto aj
ak:
	eN = m.G1
	if eN == 2 {
		goto bq
	}
	az = aU
	aV = 16859477
br:
	eU = m.G1
	if eU == 2 {
		goto bs
	}
	aW = 0
bt:
	e1 = m.G1
	bN = 0
	if base.B2i32(e1 == bN)|base.B2i32(aW == bN) != 0 {
		goto bu
	}
	aX = az
bv:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aW == 1) != 0 {
		goto bw
	}
bx:
	e6 = m.G1
	if e6 == 0 {
		goto by
	}
bz:
	fg = m.G1
	if fg == 1 {
		h = aU
		i = bH
		j = bI
		k = bJ
		l = bK
		n = bL
		p = b3
		o = 9
		goto a
	}
	goto al
bq:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bM)))
	eT = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	az = eS
	aV = eT
	goto br
i:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bQ
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aV
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	goto bz
bs:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aW = e0
	goto bt
bu:
	m.StepsLeft = b - 1
	e2 = Fn2444(m, az, aV)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bP = az
		bQ = 0
		goto i
	}
	aX = e2
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2474(m, aX)
	a = m.M
	b = m.StepsLeft
	bO = 1
	e5 = m.G1
	if e5 == bO {
		bP = aX
		bQ = bO
		goto i
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b3, b4, b5, b6, b7, h, b8, b9, ca, cb, cc, cd, ce, cf, c int32
	var o, i, aS, U, aT, j, f, cg, ch, ci, cj, ck, cl, cm, s, cn int32
	var co, aU, V, t, cp, aV, W, aW, aB, X, cq, aX, aC, cr, aY, aD int32
	var cs, ct, cu, cv, cw, aZ, cx, cy, a0, a1, cz, cA, cB, cC, cD, cE int32
	var cF, a2, cG, cH, a3, cI, Y, Z, cJ, cK, a4, aa, cL, a5, cM, cN int32
	var a6, aE, cO, cP, cQ, cR, cS, cT, cU, a7, cV, cW, cX, a8, cY, g int32
	var cZ, c0, c1, c2, a9, u, ab, c3, aF, c4, ac, A, B, c5, c6, ba int32
	var c7, ad, c8, c9, bb, v, ae, af, ag, bc, da, bd, aG, aH, aI, ah int32
	var db, aJ, dc, be, dd, bf, bg, d, ai, w, x, y, de, k, df, dg int32
	var dh, di, aK, aL, bh, bi, dj, dk, dl, dm, aM, bj, bk, dn, do, bl int32
	var C, dp, dq, bm, dr, D, z, aj, E, ak, bn, ds, bo, bp, F, bq int32
	var br, bs, dt, bt, bu, bv, bw, aN, du, bx, by, bz, bA, bB, dv, dw int32
	var bC, dx, p, l, dy, G, al, dz, bD, dA, dB, dC, am, dD, H, dE int32
	var an, dF, dG, dH, dI, dJ, ao, dK, dL, dM, dN, e, ap, bE, bF, dO int32
	var dP, dQ, dR, dS, dT, dU, aO, dV, dW, bG, aq, I, dX, bH, bI, ar int32
	var bJ, dY, bK, dZ, J, d0, bL, d1, d2, as, d3, bM, at, au, d4, d5 int32
	var bN, d6, aP, d7, bO, bP, av, bQ, d8, K, aw, d9, ea, bR, bS, bT int32
	var eb, ec, bU, bV, ax, ed, bW, bX, bY, ee, ef, eg, eh, ei, ej, ay int32
	var ek, el, em, bZ, en, aQ, b0, eo, L, az, aR, ep, eq, er, aA, es int32
	var b1, q, et, N, O, P, Q, R, S, T, eu, ev, ew, ex, ey, ez int32
	var n, eA, eB, eC int32
	var b2, eD int64
	r = 0
	b3 = m.G1
	if b3 == 2 {
		goto w
	}
	c = l0
	o = l1
	i = l2
	aS = r
	U = r
	aT = r
	j = r
	f = r
x:
	cg = m.G1
	if cg == 2 {
		goto y
	}
	s = r
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	V = aS
	t = aT
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	aB = V
	X = U
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aC = aB
F:
	cr = m.G1
	aY = 0
	if base.B2i32(cr == aY)|base.B2i32(s == aY) != 0 {
		goto G
	}
	g = X
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	u = aC
	ab = j
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	ac = g
	A = ab
	B = f
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(s == 1) != 0 {
		goto M
	}
	ad = ac
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	bb = u
P:
	v = bb
	ae = ad
	af = A
	ag = B
e:
	if v != 0 {
		goto Q
	}
	bc = c + 16
R:
	da = m.G1
	if da != 0 {
		goto S
	}
	bd = bc
T:
	aG = ae
	aH = af
	aI = ag
	ah = bd
i:
	db = m.G1
	if db == 0 {
		goto U
	}
	bf = c
	bg = ah
V:
	d = bf
	ai = bg
	w = aG
	x = aH
	y = aI
f:
	de = m.G1
	if de != 0 {
		goto W
	}
	k = base.B2i32(d == 0)
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	G = i
	al = k
Z:
	dz = m.G1
	if G != 0 {
		goto aa
	}
	bD = 1
ab:
	if bD == 0 {
		H = d
		goto j
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(s == 2) != 0 {
		goto ac
	}
	am = d
ad:
	dD = m.G1
	if dD == 0 {
		goto ae
	}
	H = am
j:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(s == 3) != 0 {
		goto af
	}
	aQ = H
ag:
	b0 = 0
	eo = m.G1
	if eo == b0 {
		q = base.B2i32(aQ&5 != b0)
		goto a
	}
	L = aQ
	az = G
	aR = al
k:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(s == 4) != 0 {
		goto ah
	}
	aA = L
ai:
	es = m.G1
	if es != 0 {
		goto aj
	}
	if aA == 10 {
		q = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	b1 = 1
ak:
	q = b1
a:
	et = m.G1
	if et == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 32
	b7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = b8
	o = cf
	i = b9
	aS = ca
	U = cb
	aT = cc
	j = cd
	f = ce
	goto x
d:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = T
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = S
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 32
	m.StepsLeft = b
	return 0
y:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	s = cm
	goto z
A:
	co = m.G0
	aU = co - 16
	m.G0 = aU
	V = base.B2i32(c == 0)
	t = aU
	goto B
C:
	if V != 0 {
		d = c
		ai = V
		w = U
		x = j
		y = f
		goto f
	}
	aV = c & 3
	if aV != 0 {
		d = c
		ai = aV
		w = U
		x = j
		y = f
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = base.B2i32(W&31 != 28)
	if W&31 != 28 {
		d = c
		ai = W
		w = aW
		x = j
		y = f
		goto f
	}
	aB = base.B2i32(W&65536 == 0)
	X = aW
	goto D
E:
	if aB == 0 {
		goto am
	}
an:
	aG = X
	aH = j
	aI = f
	ah = c + 16
	goto i
ao:
	aC = aX
	goto F
am:
	aX = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aX != 0 {
		goto ao
	}
	goto an
G:
	aD = 0
	cs = m.G1
	if cs == 2 {
		goto ap
	}
	a0 = aD
	a1 = aD
aq:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	a2 = aD
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	Y = a0
	Z = a1
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	aa = Y
aw:
	cL = m.G1
	a5 = 0
	if base.B2i32(cL == a5)|base.B2i32(a2 == a5) != 0 {
		goto ax
	}
	a6 = aa
ay:
	aE = a6
l:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cY = m.G1
	if cY == 1 {
		N = c
		O = i
		P = aC
		Q = X
		R = j
		S = f
		T = 0
		goto d
	}
	g = a8
	goto H
ap:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cy = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = cx
	a1 = cy
	goto aq
aA:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = Z
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	a8 = 0
	goto m
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a2 = cF
	goto as
at:
	cH = m.G0
	a3 = cH - 16
	m.G0 = a3
	cI = *(*int32)(unsafe.Add(a, _consts[94]))
	Y = cI
	Z = a3
	goto au
av:
	if Y == 0 {
		goto aB
	}
	cK = *(*int32)(unsafe.Add(a, _consts[95]))
	if cK == 0 {
		aE = Y
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a4
	aa = a4
	goto aw
aB:
	aE = 18637072
	goto l
ax:
	m.StepsLeft = b - 1
	cM = Fn7216(m, aa)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aA
	}
	a6 = cM
	goto ay
az:
	m.G0 = Z + 16
	a8 = aE
	goto m
I:
	if g == 0 {
		goto n
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if c0 != 0 {
		goto n
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if c1 == 0 {
		aG = g
		aH = j
		aI = f
		ah = c + 16
		goto i
	}
n:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a9 = 0
	u = a9
	ab = base.B2i32(c2&1 == a9)
	goto J
K:
	if ab != 0 {
		v = u
		ae = g
		af = ab
		ag = f
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aF == 0 {
		v = u
		ae = g
		af = aF
		ag = f
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = c4
	A = aF
	B = t + 8
	goto L
M:
	m.StepsLeft = b - 1
	c6 = Fn5818(m, A, ac, B)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c7 = m.G1
	if c7 == ba {
		N = c
		O = i
		P = u
		Q = ac
		R = A
		S = B
		T = ba
		goto d
	}
	ad = c6
	goto N
O:
	if ad == 0 {
		v = u
		ae = ad
		af = A
		ag = B
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bb = c9
	goto P
Q:
	bc = v
	goto R
S:
	bd = v
	goto T
U:
	aJ = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ah+78))))
	be = base.B2i32(dc&4 == aJ)
	if be == aJ {
		q = aJ
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bf = dd
	bg = be
	goto V
W:
	k = ai
	goto X
Y:
	if k != 0 {
		goto o
	}
	if d&3 != 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if dg&30 != 2 {
		l = k
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if b2 == 0 {
		goto aC
	}
	dm = m.G0
	aM = dm - 16
	m.G0 = aM
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	if bj != 0 {
		goto aD
	}
	bk = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bk
	dn = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	bl = do
aE:
	eD = *(*int64)(unsafe.Add(a, uint32(bl+8)))
	m.G0 = aM + 16
	if base.B2i32(b2 == eD) == 0 {
		goto p
	}
	l = k
b:
	if i != 0 {
		L = d
		az = i
		aR = l
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	G = base.B2i32(dy&30 != 2)
	al = l
	goto Z
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if dp != 1 {
		goto q
	}
	if C&65536 == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if dq != 0 {
		l = C
		goto b
	}
q:
	if C&31 != 26 {
		goto r
	}
	if C&127002 == 53274 {
		goto r
	}
	if C&131072 != 0 {
		goto aF
	}
	bm = 1610612736
aG:
	D = bm
aH:
	if D&67108864 != 0 {
		l = D
		goto b
	}
	z = 0
	if 174 < uint32(o) {
		goto aI
	}
	aj = o
aJ:
	E = *(*int32)(unsafe.Add(a, _consts[59]))
	ak = E + D&524287*20
	bn = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bn == 0 {
		goto s
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if uint32(ds) < 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, _consts[97]))
	bp = bo + bn<<4 - 16
	if bp == 0 {
		p = z
		goto c
	}
	F = bp
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj != bq {
		goto aL
	}
	dt = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bA = E + dt&524287*20
aM:
	bB = 20
	dv = base.I32_div_s(bA-E, bB)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(E+dv&524287*bB+16))))
	bC = 1
	dx = dw - bC
	*(*uint8)(unsafe.Add(a, uint32(t+15))) = uint8(dx)
	p = bC
c:
	if p != 0 {
		l = D
		goto b
	}
	q = 0
	goto a
o:
	if i != 0 {
		L = d
		az = i
		aR = k
		goto k
	}
	q = 0
	goto a
aC:
	dh = *(*int32)(unsafe.Add(a, _consts[26]))
	if dh != 0 {
		l = k
		goto b
	}
	di = m.G0
	aK = 16
	aL = di - aK
	m.G0 = aL
	bh = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	dj = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(bi+aK)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+32)))
	m.G0 = aL + aK
	if dl == dj {
		l = k
		goto b
	}
	goto p
aD:
	bl = bj
	goto aE
r:
	dr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = dr
	goto aH
aF:
	bm = 1879048193
	goto aG
aI:
	aj = int32(uint32(o) >> 4)
	goto aJ
s:
	bv = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if bv == 524287 {
		p = z
		goto c
	}
	bw = bv
	aN = ak
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if du == aj {
		bA = aN
		goto aM
	}
	bx = 524287
	by = E + bw&bx*20
	bz = *(*int32)(unsafe.Add(a, uint32(by+12)))
	if bz != bx {
		bw = bz
		aN = by
		goto aN
	}
	p = z
	goto c
aO:
	p = z
	goto c
t:
	bu = bo + bt<<4 - 16
	if bu != 0 {
		F = bu
		goto aK
	}
	goto aO
aL:
	if uint32(aj) < uint32(bq) {
		goto aP
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if bs != 0 {
		bt = bs
		goto t
	}
	p = z
	goto c
aP:
	br = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if br == 0 {
		p = z
		goto c
	}
	bt = br
	goto t
aa:
	bD = dz
	goto ab
ac:
	m.StepsLeft = b - 1
	dB = Fn6831(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		N = d
		O = G
		P = al
		Q = w
		R = x
		S = y
		T = 2
		goto d
	}
	am = dB
	goto ad
ae:
	if am != 0 {
		H = am
		goto j
	}
	q = 0
	goto a
af:
	an = 0
	dF = m.G1
	if dF == 2 {
		goto aQ
	}
	e = H
	ap = o
	bE = an
	bF = an
aR:
	dO = m.G1
	if dO == 2 {
		goto aS
	}
	aO = an
aT:
	dV = m.G1
	if dV == 0 {
		goto aU
	}
	aq = bE
	I = bF
aV:
	dX = m.G1
	if dX == 0 {
		goto aW
	}
	ar = aq
	bJ = an
aX:
	dY = m.G1
	if dY == 0 {
		goto aY
	}
	J = ar
aZ:
	d0 = m.G1
	bL = 0
	if base.B2i32(d0 == bL)|base.B2i32(aO == bL) != 0 {
		goto a0
	}
	as = e
a1:
	d3 = m.G1
	if d3 == 0 {
		goto a2
	}
	at = as
	au = J
a3:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aO == 1) != 0 {
		goto a4
	}
	aP = at
a5:
	d7 = m.G1
	if d7 == 0 {
		goto a6
	}
	bP = aP
	av = au
a7:
	if av&131072 != 0 {
		goto a8
	}
	bQ = 1610612736
a9:
	d8 = m.G1
	if d8 == 0 {
		bS = av
		bT = bQ
		goto ba
	}
	K = bP
	aw = av
g:
	d9 = m.G1
	if d9 != 0 {
		goto bb
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bR = ea
bc:
	bS = aw
	bT = bR
ba:
	eb = m.G1
	if eb == 0 {
		goto bd
	}
	bV = bS
be:
	ax = bV
h:
	ed = m.G1
	if ed == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	en = m.G1
	if en == 1 {
		N = H
		O = G
		P = al
		Q = w
		R = x
		S = y
		T = 3
		goto d
	}
	aQ = bZ
	goto ag
aQ:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ao)))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	e = dK
	ap = dL
	bE = dM
	bF = dN
	goto aR
v:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bY
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = I
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bZ = 0
	goto u
aS:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aO = dU
	goto aT
aU:
	dW = m.G0
	bG = dW - 16
	m.G0 = bG
	aq = base.B2i32(e == 0)
	I = bG
	goto aV
aW:
	if aq != 0 {
		K = e
		aw = aq
		goto g
	}
	bH = e & 3
	if bH != 0 {
		K = e
		aw = bH
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bI
	bJ = base.B2i32(bI&31 != 26)
	goto aX
aY:
	if base.B2i32(bJ == 0)&base.B2i32(ar&127002 != 53274) != 0 {
		bP = e
		av = ar
		goto a7
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	dZ = base.B2i32(bK&4 == 0)
	if bK&4 == 0 {
		K = e
		aw = dZ
		goto g
	}
	J = 0
	goto aZ
a0:
	m.StepsLeft = b - 1
	d1 = Fn6831(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bW = e
		bX = J
		bY = 0
		goto v
	}
	as = d1
	goto a1
a2:
	if as == 0 {
		ax = J
		goto h
	}
	bM = as + 12
	if bM == 0 {
		ax = J
		goto h
	}
	at = bM
	au = I + 12
	goto a3
a4:
	m.StepsLeft = b - 1
	d5 = Fn5818(m, at, ap, au)
	a = m.M
	b = m.StepsLeft
	bN = 1
	d6 = m.G1
	if d6 == bN {
		bW = at
		bX = au
		bY = bN
		goto v
	}
	aP = d5
	goto a5
a6:
	if aP != 0 {
		goto bg
	}
	bO = 0
bh:
	ax = bO
	goto h
bg:
	bO = 6
	goto bh
a8:
	bQ = 1879048193
	goto a9
bb:
	bR = K
	goto bc
bd:
	m.StepsLeft = b - 1
	ec = Fn5761(m, bT, ap, I+11)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto bi
	}
	bU = 0
bj:
	bV = bU
	goto be
bi:
	bU = 6
	goto bj
bf:
	m.G0 = I + 16
	bZ = ax
	goto u
ah:
	m.StepsLeft = b - 1
	eq = Fn6838(m, L, o, 10)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		N = L
		O = az
		P = aR
		Q = w
		R = x
		S = y
		T = 4
		goto d
	}
	aA = eq
	goto ai
aj:
	b1 = aA
	goto ak
al:
	m.G0 = t + 16
	m.StepsLeft = b
	return q
}
func Fn6987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aZ, a0, a1, a2, a3, b, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, h, i, p, j, L, ae, d, o int32
	var af, ap, aq, N, ar, as, O, at, P, bl, bm, bn, bo, bp, bq, br int32
	var q, bs, au, av, aw, bt, ax, bu, ag, Q, ah, R, S, bv, ay, ai int32
	var k, bw, bx, az, by, bz, u, T, bA, aA, aB, bB, bC, aj, bD, v int32
	var U, bE, bF, aC, bG, aD, w, l, x, bH, aE, ak, aF, aG, aH, aI int32
	var g, n, V, r, s, t, bI, al, bJ, bK, am, W, aJ, an, bL, bM int32
	var bN, X, y, Y, Z, bO, bP, bQ, aa, bR, bS, bT, bU, ab, ac, bV int32
	var bW, ad, bX, bY, bZ, aK, b0, aL, aM, aN, aO, aP, aQ, b1, aR, b2 int32
	var b3, b4, b5, b6, b7, b8, aS, b9, ca, cb, cc, cd, ce, cf, aT, cg int32
	var ch, aU, aV, ao, ci, aW, aX, cj, ck, cl, cm, cn, co, cp, aY, cq int32
	var cr, cs, ct, cu, cv, cw, z, A, B, C, D, E, F, G, H, I int32
	var J, K, cx, cy, cz, cA, cB, cC, c, cD, cE, cF int32
	_ = bY
	f = 0
	aZ = m.G1
	if aZ == 2 {
		goto d
	}
	h = l0
	i = l1
	p = l2
	j = l3
	L = l4
	ae = l5
	d = l6
	o = l7
	af = l8
	ap = f
	aq = f
	N = f
	ar = f
	as = f
	O = f
	at = f
	P = f
e:
	bl = m.G1
	if bl == 2 {
		goto f
	}
	q = f
g:
	bs = m.G1
	if bs == 0 {
		goto h
	}
	ag = ap
	Q = aq
	ah = ar
	R = as
	S = at
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	ai = ag
	k = Q
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	u = d
	T = ai
m:
	bA = m.G1
	aA = 0
	if base.B2i32(bA == aA)|base.B2i32(q == aA) != 0 {
		goto n
	}
	aj = T
o:
	bD = m.G1
	if bD == 0 {
		w = u
		l = aj
		x = k
		goto b
	}
	v = u
	U = aj
c:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	aD = U
q:
	w = v
	l = aD
	x = k
b:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	g = w
	n = x
	V = N
	r = R
	s = O
	t = P
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	X = i
	y = p
	Y = o
	Z = V
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	aa = g
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	ab = X
	ac = j
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	ad = ab
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 3) != 0 {
		goto B
	}
C:
	aK = ad
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	aL = aK
	aM = y
	aN = ac
	aO = aa
	aP = Y
	aQ = Z
F:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(q == 4) != 0 {
		goto G
	}
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 68
	a3 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = a4
	i = bk
	p = a5
	j = a6
	L = a7
	ae = a8
	d = a9
	o = ba
	af = bb
	ap = bc
	aq = bd
	N = be
	ar = bf
	as = bg
	O = bh
	at = bi
	P = bj
	goto e
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 68
	m.StepsLeft = e
	return 0
f:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	q = br
	goto g
h:
	au = 2
	av = 0
	aw = base.B2i32(j == av)
	if aw == av {
		goto J
	}
	ax = au
K:
	bu = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ag = au
	Q = base.B2i32(d == 0)
	ah = ax
	R = aw
	S = bu
	goto i
J:
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = bt
	goto K
j:
	if Q != 0 {
		w = d
		l = ag
		x = Q
		goto b
	}
	ay = d & 3
	ai = ay - 1
	k = ay
	goto k
l:
	switch ai {
	case 0, 2:
		goto L
	default:
	}
	bx = base.B2i32(d&255 == 14)
	if d&255 == 14 {
		v = d
		U = bx
		goto c
	}
	if k != 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	by = base.B2i32(az&31 == 20)
	if az&31 == 20 {
		v = d
		U = by
		goto c
	}
	w = d
	l = d
	x = k
	goto b
L:
	bz = *(*int32)(unsafe.Add(a, _consts[76]))
	u = d & -4
	T = bz
	goto m
M:
	w = d
	l = d
	x = k
	goto b
n:
	aB = 0
	m.StepsLeft = e - 1
	bB = Fn6957(m, h, u, T, aB)
	a = m.M
	e = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = i
		A = p
		B = j
		C = u
		D = o
		E = T
		F = k
		G = N
		H = R
		I = O
		J = P
		K = aB
		goto a
	}
	aj = bB
	goto o
p:
	m.StepsLeft = e - 1
	bF = Fn4770(m, v)
	a = m.M
	e = m.StepsLeft
	aC = 1
	bG = m.G1
	if bG == aC {
		z = i
		A = p
		B = j
		C = v
		D = o
		E = U
		F = k
		G = N
		H = R
		I = O
		J = P
		K = aC
		goto a
	}
	aD = bF
	goto q
r:
	aE = h + 8
	ak = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 28
	aG = ak - aF
	aH = ak + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	g = ak
	n = aI
	V = base.B2i32(uint32(aG) <= uint32(aI+aF))
	r = aE
	s = aG
	t = aH
	goto s
t:
	if V != 0 {
		aL = i
		aM = p
		aN = j
		aO = g
		aP = o
		aQ = V
		goto F
	}
	al = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(i+al)))
	bK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(g-al))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	am = n + al
	if o != 0 {
		goto N
	}
	W = 1717960833
O:
	if ae != 0 {
		goto P
	}
	aJ = W
Q:
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bK | 1
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	an = 12
	*(*int32)(unsafe.Add(a, uint32(g-an))) = am
	*(*int32)(unsafe.Add(a, uint32(g-20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(g-24))) = n + an
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bL - af<<2
	*(*int32)(unsafe.Add(a, uint32(g-16))) = p
	bM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bN = *(*int32)(unsafe.Add(a, uint32(S+an)))
	X = bN
	y = bM
	Y = W
	Z = am
	goto u
N:
	W = 1717960897
	goto O
P:
	aJ = W | 1024
	goto Q
v:
	m.StepsLeft = e - 1
	bP = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ah, X, j, L, l)
	a = m.M
	e = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		z = X
		A = y
		B = j
		C = g
		D = Y
		E = l
		F = n
		G = Z
		H = r
		I = s
		J = t
		K = 2
		goto a
	}
	aa = bP
	goto w
x:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ab = base.B2i32(bT&(bU^-1) == 0)
	ac = bS
	goto y
z:
	if ab != 0 {
		aK = ab
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ad = bW
	goto A
B:
	m.StepsLeft = e - 1
	bY = Fn6366(m, ad, 0)
	a = m.M
	e = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		z = ad
		A = y
		B = ac
		C = aa
		D = Y
		E = l
		F = n
		G = Z
		H = r
		I = s
		J = t
		K = 3
		goto a
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ac + 28
	m.StepsLeft = e
	return aa
G:
	aR = 0
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	aS = aR
S:
	b9 = m.G1
	if b9 == 2 {
		goto T
	}
	aT = aR
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
	ao = aS
W:
	ci = m.G1
	aW = 0
	if base.B2i32(ci == aW)|base.B2i32(aT == aW) != 0 {
		goto X
	}
Y:
	ck = m.G1
	if ck == 0 {
		goto Z
	}
aa:
	cv = m.G1
	if cv == 1 {
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = l
		F = n
		G = aQ
		H = r
		I = s
		J = t
		K = 4
		goto a
	}
	goto H
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aS = b8
	goto S
ab:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aY
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ao
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aY
	goto aa
T:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aT = cf
	goto U
V:
	ch = m.G0
	aU = ch - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	ao = aV
	goto W
X:
	aX = 1
	m.StepsLeft = e - 1
	Fn6950(m, ao, aX)
	a = m.M
	e = m.StepsLeft
	cj = m.G1
	if cj == aX {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bq, br, bs, bt, bu, e, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, c, d, I, J, i, K, aG, aH, aI, aJ, aK, ad, bH int32
	var bI, bJ, bK, bL, bM, bN, k, bO, bP, ae, af, aL, aM, B, bQ, ag int32
	var ah, C, L, g, ai, bR, aN, aO, bS, bT, j, bU, N, bV, aP, D int32
	var O, aQ, aj, P, bW, bX, aR, bY, h, bZ, Q, b0, ak, b1, R, al int32
	var b2, am, aS, b3, b4, b5, b6, b7, S, b8, b9, ca, cb, x, T, aT int32
	var aU, cc, cd, ce, cf, cg, ch, ci, an, cj, ck, U, cl, V, W, cm int32
	var aV, cn, co, o, cp, cq, cr, cs, ao, ap, ct, cu, aW, cv, aX, aq int32
	var cw, aY, aZ, a0, a1, cx, cy, cz, cA, cB, cC, X, cD, cE, cF, a2 int32
	var cG, E, cH, F, cI, a3, l, cJ, cK, cL, y, cM, cN, a4, z, G int32
	var cO, cP, a5, a6, ar, as, a7, a8, a9, H, ba, at, cQ, cR, cS, bb int32
	var au, av, Y, aw, ax, cT, Z, aa, ay, az, aA, cU, cV, cW, bc, bd int32
	var be, bf, bg, cX, aB, cY, bh, bi, bj, cZ, aC, c0, c1, c2, c3, c4 int32
	var bk, c5, c6, p, A, c7, c8, c9, da, db, dc, dd, ab, de, df, bl int32
	var dg, ac, dh, bm, di, dj, aD, dk, bn, dl, dm, bo, dn, do, dp, dq int32
	var dr, ds, dt, du, aE, aF, dv, dw, dx, dy, dz, dA, bp, dB, dC, dD int32
	var dE, dF, q, r, s, t, u, v, w, dG, dH, dI, dJ, dK, dL, f int32
	var dM, dN, dO int32
	n = 0
	bq = m.G1
	if bq == 2 {
		goto l
	}
	c = l0
	d = l1
	I = l2
	J = l3
	i = l4
	K = l5
	aG = n
	aH = n
	aI = n
	aJ = n
	aK = n
	ad = n
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	k = n
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	ah = aG
	C = aH
	L = aI
	g = aJ
	ai = aK
q:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(k == aN) != 0 {
		goto r
	}
	j = ad
s:
	bU = m.G1
	if bU != 0 {
		goto t
	}
	N = base.B2i32(j == 0)
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	aj = N
	P = C
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	h = P
y:
	bZ = m.G1
	if bZ != 0 {
		goto z
	}
	Q = base.B2i32(h == 0)
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	al = Q
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	E = al
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	a3 = E
G:
	l = a3
b:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	y = c
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	z = y
	G = l
f:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	at = i
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	bb = at
N:
	au = z
	av = d
	Y = bb
	aw = G
	ax = h
g:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	Z = au
	aa = av
	ay = Y
	az = aw
	aA = ax
P:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	cW = m.G1
	if cW == 0 {
		goto S
	}
	bc = Z
	bd = aa
	be = ay
	bf = az
	bg = aA
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	bi = bc
	bj = bd
V:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 6) != 0 {
		goto W
	}
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bv
	d = bG
	I = bw
	J = bx
	i = by
	K = bz
	aG = bA
	aH = bB
	aI = bC
	aJ = bD
	aK = bE
	ad = bF
	goto m
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = w
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 48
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
	k = bN
	goto o
p:
	bP = m.G0
	ae = bP - 16
	m.G0 = ae
	af = 0
	aL = base.B2i32(c == af) | base.B2i32(c&3 != af)
	if aL == af {
		goto Z
	}
	switch c {
	case 0:
		B = 18652948
		goto c
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if c&1 != 0 {
		goto ac
	}
	aM = 18654428
ad:
	B = aM
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ag
	ah = ag
	C = aL
	L = bQ
	g = ag
	ai = ae
	goto q
Z:
	B = c + 4
	goto c
ab:
	B = 18652944
	goto c
aa:
	B = 18652940
	goto c
ac:
	aM = 18652876
	goto ad
r:
	aO = 1
	m.StepsLeft = b - 1
	bS = Fn7085(m, g, L, c, d, aO)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aO {
		q = c
		r = d
		s = i
		t = ah
		u = C
		v = ad
		w = 0
		goto a
	}
	j = bS
	goto s
t:
	N = ah
	goto u
v:
	if N != 0 {
		au = c
		av = d
		Y = i
		aw = N
		ax = C
		goto g
	}
	if C == 0 {
		goto ae
	}
	switch c {
	case 0:
		D = 18652948
		goto d
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if c&1 != 0 {
		goto ah
	}
	aP = 18654428
ai:
	D = aP
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = base.B2i32(O == 0)
	if O == 0 {
		Z = c
		aa = d
		ay = i
		az = aQ
		aA = O
		goto P
	}
	aj = aQ
	P = O
	goto w
ae:
	D = c + 4
	goto d
ag:
	D = 18652944
	goto d
af:
	D = 18652940
	goto d
ah:
	aP = 18652876
	goto ai
x:
	m.StepsLeft = b - 1
	bX = Fn6971(m, P, d, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bY = m.G1
	if bY == aR {
		q = c
		r = d
		s = i
		t = aj
		u = P
		v = j
		w = aR
		goto a
	}
	h = bX
	goto y
z:
	Q = aj
	goto A
B:
	if Q != 0 {
		l = Q
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ak == 0 {
		l = ak
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	R = b1&15 - 7
	switch R {
	case 0:
		l = R
		goto b
	default:
		z = c
		G = R
		goto f
	case 4:
	}
	al = R
	goto C
D:
	am = 0
	aS = 2
	b3 = m.G1
	if b3 == aS {
		goto aj
	}
	x = h
	T = aS
	aT = am
	aU = am
ak:
	cc = m.G1
	if cc == 2 {
		goto al
	}
	an = am
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	V = aT
	W = aU
ao:
	cm = m.G1
	aV = 0
	if base.B2i32(cm == aV)|base.B2i32(an == aV) != 0 {
		goto ap
	}
	o = T
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	ao = x
	ap = W
as:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(an == 1) != 0 {
		goto at
	}
	aX = o
au:
	aq = aX
h:
	cw = m.G1
	if cw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		q = c
		r = d
		s = i
		t = al
		u = h
		v = j
		w = 2
		goto a
	}
	E = a2
	goto E
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	x = cb
	T = b8
	aT = b9
	aU = ca
	goto ak
j:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a1
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	a2 = 0
	goto i
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	an = ci
	goto am
an:
	ck = m.G0
	U = ck - 16
	m.G0 = U
	cl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cl
	V = U
	W = U + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	cn = Fn7069(m, T, x, W)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = x
		aZ = T
		a0 = W
		a1 = 0
		goto j
	}
	o = cn
	goto aq
ar:
	if o == 0 {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cq != 0 {
		aq = o
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ao = cs
	ap = cr
	goto as
aw:
	aq = 0
	goto h
at:
	m.StepsLeft = b - 1
	cu = Fn6982(m, o, ao, ap)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cv = m.G1
	if cv == aW {
		aY = ao
		aZ = o
		a0 = ap
		a1 = aW
		goto j
	}
	aX = cu
	goto au
av:
	m.G0 = V + 16
	a2 = aq
	goto i
F:
	if E == 0 {
		l = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if F == 0 {
		l = F
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cI&15 != 7 {
		z = c
		G = F
		goto f
	}
	a3 = F
	goto G
H:
	m.StepsLeft = b - 1
	cK = Fn7113(m, g, L, c, d, I, J, j, i, K)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = c
		r = d
		s = i
		t = l
		u = h
		v = j
		w = 3
		goto a
	}
	y = cK
	goto I
J:
	cN = base.B2i32(y == 10)
	if y == 10 {
		goto ax
	}
	a4 = y
ay:
	au = y
	av = cN
	Y = a4
	aw = l
	ax = h
	goto g
ax:
	a4 = i
	goto ay
K:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	a5 = cP & 2
	if a5 == 0 {
		goto az
	}
	ba = a5
aA:
	at = ba
	goto L
az:
	a6 = g + 104
	m.StepsLeft = b - 1
	Fn6444(m, a6)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(a6)))
	as = *(*int32)(unsafe.Add(a, uint32(g+100)))
	if uint32(ar) < uint32(as) {
		goto aB
	}
	a7 = (ar-as)>>2 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+108)))
	a9 = int32(uint32(a8) >> 2)
	if a9 == 0 {
		goto aD
	}
	if uint32(a8) < 8196 {
		goto aE
	}
	H = base.B2i32(uint32(a9-2048) < uint32(a7))
k:
	if H != 0 {
		bc = z
		bd = d
		be = H
		bf = G
		bg = h
		goto T
	}
	ba = H
	goto aA
aB:
	a7 = (as - ar) >> 2
	goto aC
aD:
	H = 0
	goto k
aE:
	H = 1
	goto k
M:
	m.StepsLeft = b - 1
	cR = Fn6996(m, g, z, d, I, J, h, K)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		q = z
		r = d
		s = at
		t = G
		u = h
		v = j
		w = 4
		goto a
	}
	bb = cR
	goto N
O:
	m.G0 = ai + 16
	m.StepsLeft = b
	return Y
Q:
	m.StepsLeft = b - 1
	Fn7114(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = Z
		r = aa
		s = ay
		t = az
		u = aA
		v = j
		w = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aB = g + 84
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bh = cY | 2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bh)
	bi = aB
	bj = bh
	goto V
W:
	aC = 0
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	p = g
	A = aC
aG:
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	ab = aC
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	bl = aC
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	ac = A
aM:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(ab == bm) != 0 {
		goto aN
	}
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	aD = ac
aQ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ab == 1) != 0 {
		goto aR
	}
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	bo = aD
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
aW:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(ab == 2) != 0 {
		goto aX
	}
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
a0:
	dE = m.G1
	if dE == 1 {
		q = bi
		r = bj
		s = be
		t = bf
		u = bg
		v = j
		w = 6
		goto a
	}
	goto X
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	p = c5
	A = c6
	goto aG
e:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aF
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = p
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	goto a0
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ab = dd
	goto aI
aJ:
	m.StepsLeft = b - 1
	df = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	bl = df
	goto aK
aL:
	if bl != 0 {
		aD = A
		goto aQ
	}
	if 2 <= uint32(A) {
		bo = A
		goto aU
	}
	ac = A ^ 1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn6950(m, p, ac)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aE = ac
		aF = 0
		goto e
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn2365(m, 16912146, 0)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dl = m.G1
	if dl == bn {
		aE = aD
		aF = bn
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	do = 2
	*(*uint8)(unsafe.Add(a, uint32(p+84))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(p+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+216)))
	*(*int32)(unsafe.Add(a, uint32(p+76))) = dr
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2494(m, p, 6)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aE = bo
		aF = 2
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7158(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cG, cH, cI, cJ, cK, i, cL, cM, cN, cO, cP, cQ, cR, cS, bj int32
	var bk, bl, aM, bm, W, aN, bn, cT, cU, cV, cW, cX, cY, cZ, o, c0 int32
	var c1, aO, A, X, c2, c3, bo, c4, c5, bp, B, j, bq, br, c6, c7 int32
	var C, bs, bt, bu, bv, Y, Z, aa, ab, ac, aP, ad, ae, af, D, E int32
	var c8, bw, aQ, c9, da, db, dc, dd, bx, de, df, by, aR, dg, dh, di int32
	var dj, dk, dl, dm, aS, dn, do, ag, dp, bz, dq, dr, f, ds, dt, aT int32
	var du, dv, bA, dw, dx, dy, bB, bC, bD, dz, dA, dB, dC, dD, dE, bE int32
	var dF, dG, dH, bF, dI, e, dJ, bG, ah, dK, bH, bI, bJ, bK, ai, g int32
	var aj, dL, bL, bM, ak, al, F, dM, aU, bN, dN, bO, bP, bQ, bR, G int32
	var aV, am, bS, dO, dP, bT, c, an, dQ, dR, dS, dT, dU, bU, ao, aW int32
	var dV, dW, bV, dX, bW, ap, aq, dY, bX, bY, ar, dZ, aX, bZ, b0, b1 int32
	var b2, b3, b4, aY, aZ, as, k, d0, at, au, d1, b5, d2, H, d3, b6 int32
	var a0, a1, a2, d4, b7, b8, b9, p, d5, d6, ca, I, cb, a3, d7, a4 int32
	var d8, d9, ea, av, q, aw, eb, J, ec, ed, ee, ef, eg, r, eh, ei int32
	var ej, ek, el, em, ax, a5, cc, cd, ce, cf, en, eo, ep, eq, er, es int32
	var et, cg, eu, ch, ci, ev, cj, ck, cl, a6, cm, ay, a7, cn, a8, ew int32
	var ex, co, n, a9, ey, ez, eA, eB, eC, cp, ba, bb, eD, cq, cr, eE int32
	var eF, eG, bc, cs, ct, eH, eI, eJ, eK, eL, eM, eN, eO, s, eP, eQ int32
	var eR, az, eS, cu, eT, bd, eU, aA, cv, eV, be, cw, cx, t, u, v int32
	var w, x, y, eW, eX, eY, bf, eZ, bg, e0, e1, e2, e3, e4, bh, e5 int32
	var e6, e7, d, cy, K, e8, e9, fa, fb, fc, fd, fe, L, ff, N, fg int32
	var aB, aC, aD, fh, cz, fi, cA, fj, fk, fl, cB, z, fm, fn, aE, cC int32
	var fo, cD, fp, fq, fr, cE, fs, aF, aG, ft, cF, fu, fv, fw, aH, aI int32
	var fx, fy, fz, aJ, aK, aL, fA, fB, fC, fD, fE, fF, bi, fG, fH, fI int32
	var fJ, fK, O, P, Q, R, S, T, U, V, fL, fM, fN, fO, fP, fQ int32
	var l, fR, fS, fT int32
	_, _ = dv, eE
	h = 0
	cG = m.G1
	if cG == 2 {
		goto m
	}
	bj = l0
	bk = h
	bl = h
	aM = h
	bm = h
	W = h
	aN = h
	bn = h
n:
	cT = m.G1
	if cT == 2 {
		goto o
	}
	o = h
p:
	c0 = m.G1
	if c0 == 0 {
		goto q
	}
	aP = bj
	ad = bk
	ae = bl
	af = aM
	D = bm
	E = bn
r:
	c8 = m.G1
	bw = 0
	if base.B2i32(c8 == bw)|base.B2i32(o == bw) != 0 {
		goto s
	}
	e = aN
t:
	dJ = m.G1
	if dJ == 0 {
		goto u
	}
	ah = aP
v:
	dK = m.G1
	if ah != 0 {
		goto w
	}
	bH = 1
x:
	if bH == 0 {
		t = ah
		u = ad
		v = ae
		w = af
		x = D
		y = W
		goto b
	}
	bI = ah
	bJ = ad
	bK = ae
	ai = af
	g = D
	aj = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto z
	}
	ak = bI
	al = bJ
	F = bK
A:
	dM = m.G1
	if dM == 0 {
		goto B
	}
	bP = ak
	bQ = al
	bR = ai
C:
	G = bP
	aV = bQ
	am = bR
	bS = aj
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto E
	}
	c = aV
	an = bS
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	ao = c
	aW = an
H:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	bW = ao
J:
	ap = bW
	aq = aW
g:
	dY = m.G1
	if dY == 0 {
		goto K
	}
	b1 = G
	b2 = ap
	b3 = am
	b4 = aq
L:
	aY = b1
	aZ = b2
	as = b3
	k = b4
j:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	b7 = aY
	b8 = aZ
	b9 = F
	p = as
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
	ca = b7
P:
	I = ca
	cb = b8
	a3 = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	av = I
	q = cb
	aw = a3
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(o == 2) != 0 {
		goto T
	}
	cu = av
U:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	cw = cu
	cx = aw
W:
	t = cw
	u = q
	v = cx
	w = p
	x = g
	y = k
b:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	bf = t
Y:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
aa:
	fK = m.G1
	if fK == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = cL
	bk = cS
	bl = cM
	aM = cN
	bm = cO
	W = cP
	aN = cR
	bn = cQ
	goto n
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = V
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = U
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 32
	m.StepsLeft = b
	return 0
o:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	o = cZ
	goto p
q:
	c1 = m.G0
	aO = c1 - 16
	m.G0 = aO
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = A
	X = *(*int32)(unsafe.Add(a, uint32(A+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(X+44)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	bo = c3 & 128
	if bo == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bp = c5 << 2
	B = c4 + bp
	j = X + 72
	bq = bp
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 0
	c6 = base.B2i32(uint32(B) <= uint32(j-16))
	if uint32(B) <= uint32(j-16) {
		Y = j
		Z = bq
		aa = c6
		ab = B
		ac = br
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(c7)))
	bs = 0
	bt = base.B2i32(C&128 == bs)
	if bt == bs {
		goto ae
	}
	Y = j
	Z = C
	aa = bt
	ab = B
	ac = j - 16
h:
	aP = Y
	ad = Z
	ae = aa
	af = ab
	D = ac
	E = aO
	goto r
ac:
	Y = X
	Z = A
	aa = bo
	ab = aM
	ac = X + 28
	goto h
ae:
	bu = j + 28
	bv = C & 2048
	if bv != 0 {
		j = bu
		bq = C
		goto ad
	}
	Y = bu
	Z = C
	aa = bv
	ab = B
	ac = br
	goto h
s:
	aQ = 0
	c9 = m.G1
	if c9 == 2 {
		goto af
	}
	by = aQ
	aR = aQ
ag:
	dg = m.G1
	if dg == 2 {
		goto ah
	}
	aS = aQ
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	ag = by
ak:
	dp = m.G1
	bz = 0
	if base.B2i32(dp == bz)|base.B2i32(aS == bz) != 0 {
		goto al
	}
	f = ag
am:
	ds = m.G1
	if ds == 0 {
		goto an
	}
	aT = aR
ao:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aS == 1) != 0 {
		goto ap
	}
aq:
	dx = m.G1
	if dx == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G1
	if dI == 1 {
		O = aP
		P = ad
		Q = ae
		R = af
		S = D
		T = W
		U = aN
		V = 0
		goto a
	}
	e = bF
	goto t
af:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bx)))
	df = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = de
	aR = df
	goto ag
l:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bD
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bF = 0
	goto k
ah:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aS = dm
	goto ai
aj:
	do = *(*int32)(unsafe.Add(a, _consts[71]))
	ag = do
	goto ak
al:
	m.StepsLeft = b - 1
	dq = Fn2815(m, ag, 8, 40)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bB = ag
		bC = aR
		bD = 0
		goto l
	}
	f = dq
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dt | 16777216
	aT = f + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	dv = Fn5804(m, aT, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dw = m.G1
	if dw == bA {
		bB = f
		bC = aT
		bD = bA
		goto l
	}
	goto aq
ar:
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dy | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	bF = f
	goto k
u:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bG
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	ah = base.B2i32(D == bG)
	goto v
w:
	bH = dK
	goto x
z:
	bL = g + 8
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ak = bM
	al = base.B2i32(bM == 0)
	F = bL
	goto A
B:
	if al != 0 {
		aY = ak
		aZ = al
		as = ai
		k = aj
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	dN = base.B2i32(bN == 0)
	if bN == 0 {
		aY = dN
		aZ = aU
		as = ai
		k = aj
		goto j
	}
	bO = 0
	bP = bO
	bQ = aU
	bR = bO
	goto C
E:
	dP = *(*int32)(unsafe.Add(a, uint32(aV+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(dP+G)))
	c = bT
	an = base.B2i32(bT == 0)
	goto F
G:
	if an != 0 {
		ap = c
		aq = an
		goto g
	}
	dR = base.B2i32(base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) == 0)
	if base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) == 0 {
		ap = c
		aq = dR
		goto g
	}
	dS = base.B2i32(uint32(c-3904) < 144)
	if uint32(c-3904) < 144 {
		ap = c
		aq = dS
		goto g
	}
	dT = base.B2i32(c&1 == 0)
	if c&1 == 0 {
		goto as
	}
	bU = c<<8 | 14
at:
	ao = bU
	aW = dT
	goto H
as:
	m.StepsLeft = b - 1
	dU = Fn6298(m, c)
	a = m.M
	b = m.StepsLeft
	bU = dU
	goto at
I:
	m.StepsLeft = b - 1
	dW = Fn3101(m, e, ao, 4073, 0)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dX = m.G1
	if dX == bV {
		O = G
		P = ao
		Q = F
		R = am
		S = g
		T = aW
		U = e
		V = bV
		goto a
	}
	bW = dW
	goto J
K:
	bX = 4
	bY = G + bX
	ar = am + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	aX = *(*int32)(unsafe.Add(a, uint32(dZ+bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	b0 = base.B2i32(uint32(ar) < uint32(bZ))
	if uint32(ar) < uint32(bZ) {
		G = bY
		aV = aX
		am = ar
		bS = b0
		goto D
	}
	b1 = bY
	b2 = aX
	b3 = ar
	b4 = b0
	goto L
M:
	at = g + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if d1&2 != 0 {
		t = at
		u = au
		v = F
		w = as
		x = g
		y = k
		goto b
	}
	b5 = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(au-b5)))
	H = d2 & -4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	b6 = d3 & b5
	if b6 != 0 {
		b7 = at
		b8 = au
		b9 = b6
		p = H
		goto N
	}
	a0 = at
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = a0 + 28
	d4 = base.B2i32(a1 != H)
	if a1 != H {
		a0 = a2
		goto au
	}
	bI = a2
	bJ = a1
	bK = d4
	ai = H
	g = a2 - 44
	aj = k
	goto y
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = d6
	goto P
R:
	a4 = I + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if d9&16 != 0 {
		t = I
		u = a4
		v = a3
		w = p
		x = g
		y = k
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(I+4)))
	av = ea
	q = a4
	aw = E + 8
	goto S
T:
	J = 0
	ec = m.G1
	if ec == 2 {
		goto av
	}
	ax = av
	a5 = aw
	cc = J
	cd = J
	ce = J
	cf = J
aw:
	en = m.G1
	if en == 2 {
		goto ax
	}
	cg = J
ay:
	eu = m.G1
	if eu == 0 {
		goto az
	}
	ck = ax
	cl = cc
	a6 = cd
	cm = cf
aA:
	ay = ck
	a7 = cl
	cn = ce
	a8 = cm
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	n = a7
	a9 = cn
aD:
	ey = m.G1
	if ey == 0 {
		goto aE
	}
	ba = n
	bb = a9
aF:
	eD = m.G1
	cq = 0
	if base.B2i32(eD == cq)|base.B2i32(cg == cq) != 0 {
		goto aG
	}
c:
	eG = m.G1
	if eG == 0 {
		goto aH
	}
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eS = m.G1
	if eS == 1 {
		O = av
		P = q
		Q = aw
		R = p
		S = g
		T = k
		U = e
		V = 2
		goto a
	}
	cu = az
	goto U
av:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	ei = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(r)+12))
	el = *(*int32)(unsafe.Add(a, uint32(r)+16))
	em = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ax = eh
	a5 = ei
	cc = ej
	cd = em
	ce = ek
	cf = el
	goto aw
aK:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cr
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a6
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	az = 0
	goto d
ax:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cg = et
	goto ay
az:
	if ax == 0 {
		goto aL
	}
	ch = ax + 4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ev = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	if ev == 0 {
		goto aM
	}
	cj = 0
	ck = cj
	cl = ci
	a6 = ch
	cm = cj
	goto aA
aL:
	az = 0
	goto d
aM:
	az = 1
	goto d
aC:
	ex = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	co = *(*int32)(unsafe.Add(a, uint32(ex+ay)))
	n = co
	a9 = base.B2i32(co == 0)
	goto aD
aE:
	if a9 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ez = Fn6307(m, n)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	eA = Fn4765(m, n)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if n&1 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	eC = Fn6298(m, n)
	a = m.M
	b = m.StepsLeft
	cp = eC
aO:
	ba = cp
	bb = eB
	goto aF
aN:
	cp = n<<8 | 14
	goto aO
aG:
	cr = 0
	m.StepsLeft = b - 1
	eE = Fn3101(m, bb, ba, 4073, cr)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aK
	}
	goto c
aH:
	bc = a8 + 1
	cs = *(*int32)(unsafe.Add(a, uint32(a6)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	eH = base.B2i32(uint32(bc) < uint32(ct))
	if uint32(bc) < uint32(ct) {
		ay = ay + 4
		a7 = cs
		cn = eH
		a8 = bc
		goto aB
	}
	goto aI
aJ:
	az = 1
	goto d
V:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	aA = eU & 2
	if aA != 0 {
		t = bd
		u = q
		v = aA
		w = p
		x = g
		y = k
		goto b
	}
	cv = 4
	eV = *(*int32)(unsafe.Add(a, uint32(bd-cv)))
	be = *(*int32)(unsafe.Add(a, uint32(eV&-4+cv)))
	if be != 0 {
		I = be
		cb = q
		a3 = aA
		goto Q
	}
	cw = be
	cx = aA
	goto W
X:
	m.StepsLeft = b - 1
	eX = Fn3137(m, e)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = e
		V = 3
		goto a
	}
	bf = eX
	goto Y
Z:
	bg = 0
	e0 = m.G1
	if e0 == 2 {
		goto aP
	}
	d = e
	cy = bg
	K = bg
aQ:
	e8 = m.G1
	if e8 == 2 {
		goto aR
	}
	L = bg
aS:
	ff = m.G1
	if ff != 0 {
		goto aT
	}
	N = base.B2i32(d == 0)
aU:
	fg = m.G1
	if fg == 0 {
		goto aV
	}
	aC = N
	aD = K
aW:
	fh = m.G1
	if aD != 0 {
		goto aX
	}
	cz = 1
aY:
	if cz != 0 {
		goto aZ
	}
	z = aC
a0:
	fm = m.G1
	fn = m.G1
	if fn != 0 {
		goto a1
	}
	aE = base.B2i32(uint32(z) < 33554432)
a2:
	if aE != 0 {
		goto a3
	}
	cC = 1
a4:
	if cC != 0 {
		goto a5
	}
a6:
	fr = m.G1
	if fr == 0 {
		goto a7
	}
	aF = z
	aG = aE
a8:
	ft = m.G1
	if aG != 0 {
		goto a9
	}
	cF = 1
ba:
	if cF != 0 {
		goto bb
	}
bc:
	fw = m.G1
	if fw == 0 {
		goto e
	}
	aH = aF
	aI = aG
i:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(L == 3) != 0 {
		goto bd
	}
be:
	fz = m.G1
	if fz == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fJ = m.G1
	if fJ == 1 {
		O = bf
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = e
		V = 4
		goto a
	}
	goto aa
aP:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	d = e5
	cy = e6
	K = e7
	goto aQ
f:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = aL
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aK
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	goto e
aR:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	L = fe
	goto aS
aT:
	N = cy
	goto aU
aV:
	if N != 0 {
		aH = N
		aI = K
		goto i
	}
	if d&3 != 0 {
		aH = N
		aI = K
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&2048 != 0 {
		aH = aB
		aI = K
		goto i
	}
	aC = aB
	aD = base.B2i32(aB&16415 != 16389)
	goto aW
aX:
	cz = fh
	goto aY
aZ:
	fi = m.G1
	cA = 0
	if base.B2i32(fi == cA)|base.B2i32(L == cA) != 0 {
		goto bg
	}
bh:
	fk = m.G1
	if fk != 0 {
		goto bi
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = fl
bj:
	z = cB
	goto a0
bg:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		aJ = aC
		aK = aD
		aL = 0
		goto f
	}
	goto bh
bi:
	cB = aC
	goto bj
a1:
	aE = aD
	goto a2
a3:
	cC = fm
	goto a4
a5:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(L == 1) != 0 {
		goto bk
	}
bl:
	fq = m.G1
	if fq == 0 {
		goto e
	}
	goto a6
bk:
	m.StepsLeft = b - 1
	Fn3086(m, d, 1936, 0)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fp = m.G1
	if fp == cD {
		aJ = z
		aK = aE
		aL = cD
		goto f
	}
	goto bl
a7:
	if z&32768 != 0 {
		cE = d + 16
		m.StepsLeft = b - 1
		Fn5813(m, cE)
		a = m.M
		b = m.StepsLeft
		fs = *(*int32)(unsafe.Add(a, uint32(d)))
		aF = cE
		aG = base.B2i32(fs&-33521664 != 32768)
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z & 16809983
	goto e
a9:
	cF = ft
	goto ba
bb:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(L == 2) != 0 {
		goto bm
	}
bn:
	goto bc
bm:
	m.StepsLeft = b - 1
	Fn5845(m, aF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		aJ = aF
		aK = aG
		aL = 2
		goto f
	}
	goto bn
bd:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		aJ = aH
		aK = aI
		aL = 3
		goto f
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = E + 16
	m.StepsLeft = b
	return bf
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bc, bd, be, bf, bg, n, bh, bi, bj, bk, bl, w, f, N, O int32
	var an, bm, bn, bo, bp, bq, br, bs, o, bt, bu, ao, p, bv, ap, bw int32
	var bx, by, bz, bA, g, bB, bC, bD, bE, bF, bG, bH, aq, c, ar, P int32
	var Q, q, R, bI, bJ, bK, bL, bM, bN, bO, S, bP, bQ, as, bR, T int32
	var h, bS, at, U, bT, au, V, bU, bV, bW, bX, bY, av, bZ, b0, aw int32
	var ax, b1, b2, b3, b4, b5, b6, b7, ay, b8, b9, az, ca, x, y, cb int32
	var cc, aA, z, cd, aB, ce, cf, aC, W, cg, ch, ci, cj, ck, cl, cm int32
	var aD, cn, co, cp, aE, cq, j, cr, cs, ct, aF, cu, k, X, cv, aG int32
	var cw, A, Y, Z, cx, cy, aH, cz, aI, cA, cB, aJ, r, aK, cC, aL int32
	var aa, cD, aM, ab, ac, B, aN, aO, aP, aQ, aR, ad, aS, aT, ae, aU int32
	var aV, af, aW, aX, cE, ag, cF, aY, aZ, a0, a1, a2, a3, cG, cH, cI int32
	var cJ, cK, cL, i, cM, cN, cO, a4, cP, d, cQ, C, cR, cS, s, cT int32
	var cU, cV, cW, D, t, cX, cY, a5, cZ, a6, c0, c1, E, c2, c3, c4 int32
	var c5, F, G, c6, H, c7, ah, u, c8, ai, a7, c9, da, aj, a8, db int32
	var dc, ak, a9, dd, de, ba, I, al, am, bb, df, dg, l, dh, di, dj int32
	var J, K, L, dk, dl, dm, dn, do, dp, v, dq, dr, ds int32
	_ = c3
	e = 0
	bc = m.G1
	if bc == 2 {
		goto m
	}
	w = l0
	f = l1
	N = l2
	O = e
	an = e
n:
	bm = m.G1
	if bm == 2 {
		goto o
	}
	o = e
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	p = an
r:
	bv = m.G1
	ap = 0
	if base.B2i32(bv == ap)|base.B2i32(o == ap) != 0 {
		goto s
	}
	d = w
t:
	cQ = m.G1
	if cQ != 0 {
		goto u
	}
	C = base.B2i32(d == 0)
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	D = d
	t = C
x:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	a6 = D
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	E = a6
B:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	F = E
	G = t
c:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
G:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(o == 3) != 0 {
		goto H
	}
I:
	dj = m.G1
	if dj == 0 {
		goto J
	}
	m.StepsLeft = b
	return
m:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = bh
	f = bl
	N = bi
	O = bj
	an = bk
	goto n
b:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = L
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	m.StepsLeft = b
	return
o:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	o = bs
	goto p
q:
	bu = m.G0
	ao = bu - 16
	m.G0 = ao
	p = ao
	goto r
s:
	bw = m.G1
	if bw == 2 {
		goto K
	}
	aq = 0
	c = w
	ar = e
	P = e
	Q = e
	q = f
	R = e
L:
	bI = m.G1
	if bI == 2 {
		goto M
	}
	S = e
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	T = aq
	h = ar
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	U = T
R:
	bT = m.G1
	au = 0
	if base.B2i32(bT == au)|base.B2i32(S == au) != 0 {
		goto S
	}
	j = U
T:
	cr = m.G1
	if cr == 0 {
		goto U
	}
	k = P
	X = Q
V:
	cv = m.G1
	if cv == 0 {
		goto W
	}
	A = j
	Y = X
	Z = R
X:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(S == 1) != 0 {
		goto Y
	}
	aI = A
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	aJ = k
ab:
	r = aJ
d:
	if r != 0 {
		goto ac
	}
	aK = c + 16
ad:
	cC = m.G1
	if cC != 0 {
		goto ae
	}
	aL = aK
af:
	aa = aL
e:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		J = w
		K = O
		L = 0
		goto b
	}
	d = a4
	goto t
K:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = bH
	c = bB
	ar = bC
	P = bD
	Q = bE
	q = bG
	R = bF
	goto L
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a3
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a2
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 28
	a4 = 0
	goto f
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	S = bO
	goto N
O:
	bQ = m.G0
	as = bQ - 16
	m.G0 = as
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	T = base.B2i32(bR&1 == 0)
	h = as
	goto P
Q:
	if T == 0 {
		goto ah
	}
ai:
	aa = c + 16
	goto e
aj:
	U = at
	goto R
ah:
	at = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if at != 0 {
		goto aj
	}
	goto ai
S:
	V = 0
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	aw = V
	ax = V
al:
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	ay = V
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
	x = aw
	y = ax
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	z = x
ar:
	cd = m.G1
	aB = 0
	if base.B2i32(cd == aB)|base.B2i32(ay == aB) != 0 {
		goto as
	}
	aC = z
at:
	W = aC
h:
	cg = m.G1
	if cg == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cq = m.G1
	if cq == 1 {
		aZ = U
		a0 = P
		a1 = Q
		a2 = R
		a3 = 0
		goto g
	}
	j = aE
	goto T
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bZ
	ax = b0
	goto al
av:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = z
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aE = 0
	goto i
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ay = b7
	goto an
ao:
	b9 = m.G0
	az = b9 - 16
	m.G0 = az
	ca = *(*int32)(unsafe.Add(a, _consts[94]))
	x = ca
	y = az
	goto ap
aq:
	if x == 0 {
		goto aw
	}
	cc = *(*int32)(unsafe.Add(a, _consts[95]))
	if cc == 0 {
		W = x
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	z = aA
	goto ar
aw:
	W = 18637072
	goto h
as:
	m.StepsLeft = b - 1
	ce = Fn7216(m, z)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto av
	}
	aC = ce
	goto at
au:
	m.G0 = y + 16
	aE = W
	goto i
U:
	if j == 0 {
		goto j
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if cs != 0 {
		goto j
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if ct == 0 {
		aa = c + 16
		goto e
	}
j:
	aF = 0
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	k = aF
	X = base.B2i32(cu&1 == aF)
	goto V
W:
	if X != 0 {
		r = k
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aG == 0 {
		r = k
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	A = cw
	Y = aG
	Z = h + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cy = Fn5818(m, Y, A, Z)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cz = m.G1
	if cz == aH {
		aZ = A
		a0 = k
		a1 = Y
		a2 = Z
		a3 = aH
		goto g
	}
	aI = cy
	goto Z
aa:
	if aI == 0 {
		r = k
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = cB
	goto ab
ac:
	aK = r
	goto ad
ae:
	aL = c
	goto af
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ac <= ab {
		ag = ab
		goto k
	}
	if 174 < uint32(q) {
		goto ax
	}
	B = q
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = 2
	aP = aN + ac<<(uint(aO)%32)
	aQ = 1
	aR = ac - aQ
	ad = B & aR
	aS = *(*int32)(unsafe.Add(a, uint32(aP+ad<<(uint(aO)%32))))
	if B != int32(uint32(aS)>>(uint(aQ)%32)) {
		goto az
	}
	aX = ad
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(aN+aX<<2)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = cE
	ag = 1
k:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + 16
	if ag != 0 {
		goto aB
	}
	aY = 0
aC:
	a4 = aY
	goto f
ax:
	B = int32(uint32(q) >> 4)
	goto ay
az:
	aT = ad
	ae = 1
	aU = aS
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU&1 == 0 {
		ag = ab
		goto k
	}
	aV = 1
	af = (aT + ae) & aR
	aW = *(*int32)(unsafe.Add(a, uint32(aP+af<<2)))
	if B != int32(uint32(aW)>>(uint(aV)%32)) {
		aT = af
		ae = ae + aV
		aU = aW
		goto aD
	}
	aX = af
	goto aA
aB:
	aY = cF
	goto aC
u:
	C = O
	goto v
w:
	if C != 0 {
		F = d
		G = C
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(s+32)))
	if cS != cT {
		F = d
		G = s
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cU&16 == 0 {
		goto aE
	}
aF:
	cW = *(*int32)(unsafe.Add(a, _consts[98]))
	D = cW
	t = s
	goto x
aE:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if (cV&15-1)&-9 != 0 {
		F = d
		G = s
		goto c
	}
	goto aF
y:
	m.StepsLeft = b - 1
	cY = Fn5821(m, D, t, N)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cZ = m.G1
	if cZ == a5 {
		J = D
		K = t
		L = a5
		goto b
	}
	a6 = cY
	goto z
A:
	c1 = *(*int32)(unsafe.Add(a, _consts[99]))
	E = c1
	goto B
C:
	m.StepsLeft = b - 1
	c3 = Fn5821(m, E, f, 6)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		J = E
		K = t
		L = 2
		goto b
	}
	goto D
E:
	m.G0 = p + 16
	m.StepsLeft = b
	return
F:
	H = 0
	c7 = m.G0
	ah = c7 - 16
	if 174 < uint32(f) {
		goto aG
	}
	u = f
aH:
	if u == 0 {
		l = H
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(c8) <= uint32(u) {
		l = H
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	a7 = ai + 20
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if c9&1 == 0 {
		goto aI
	}
	aj = a7
aJ:
	a8 = int32(uint32(u) >> 9)
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(db) <= uint32(a8) {
		I = H
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(dc+a8<<2)))
	if ak == 0 {
		I = H
		goto l
	}
	a9 = ak + 20
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if dd&1 != 0 {
		goto aK
	}
	de = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = de
aL:
	I = ba + u&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ah + 12
	al = 0
	if I == al {
		l = al
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if am == 0 {
		l = al
		goto a
	}
	bb = am + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if df&32 == 0 {
		l = bb
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bb)))
	l = dg
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	goto G
aG:
	u = int32(uint32(f) >> 4)
	goto aH
aI:
	da = *(*int32)(unsafe.Add(a, uint32(a7)))
	aj = da
	goto aJ
aK:
	ba = a9
	goto aL
H:
	m.StepsLeft = b - 1
	Fn2365(m, 16809223, p)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		J = F
		K = G
		L = 3
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	g := m.StepsLeft
	a := m.M
	var w, h, b, x, as, y, at, z, au, A, B, av, C, aw, D, E int32
	var ax, F, ay, G, H, az, I, aA, J, K, aB, L, aC, N, O, aD int32
	var P, aE, Q, R, aF, S, aG, T, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, n, o, U, V, W, d, p int32
	var q, r, X, s, t, Y, Z, aa, ab, ac, aY, ad, ae, i, af, j int32
	var aZ, ag, ah, a0, u, a1, ai, a2, a3, k, a4, a5, a6, a7, v, aj int32
	var ak, e, f, al, l, a8, a9, am, c, ba, bb, an, bc, bd, ao, be int32
	var bf, bg, bh, ap, bi, bj, aq, bk, bl, ar, bm, bn int32
	if l0|l1 == 0 {
		w = 0
		n = w
		o = w
	} else {
		h = 2
		b = 60
		x = l0 << (uint(h) % 32) & b
		as = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
		y = int32(uint32(l1)>>(uint(h)%32)) & b
		at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
		z = int32(uint32(l0)>>(uint(h)%32)) & b
		au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
		A = 6
		B = int32(uint32(l1)>>(uint(A)%32)) & b
		av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
		C = int32(uint32(l0)>>(uint(A)%32)) & b
		aw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
		D = 10
		E = int32(uint32(l1)>>(uint(D)%32)) & b
		ax = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
		F = int32(uint32(l0)>>(uint(D)%32)) & b
		ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
		G = 14
		H = int32(uint32(l1)>>(uint(G)%32)) & b
		az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
		I = int32(uint32(l0)>>(uint(G)%32)) & b
		aA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
		J = 18
		K = int32(uint32(l1)>>(uint(J)%32)) & b
		aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
		L = int32(uint32(l0)>>(uint(J)%32)) & b
		aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[110])))
		N = 22
		O = int32(uint32(l1)>>(uint(N)%32)) & b
		aD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
		P = int32(uint32(l0)>>(uint(N)%32)) & b
		aE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
		Q = 26
		R = int32(uint32(l0)>>(uint(Q)%32)) & b
		aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[113])))
		S = int32(uint32(l1)>>(uint(Q)%32)) & b
		aG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
		T = l1 << (uint(h) % 32) & b
		aH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115])))
		aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[116])))
		aJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
		aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
		aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
		aM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
		aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
		aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
		aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
		aQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
		aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
		aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
		aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
		aU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
		aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
		aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
		aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131])))
		n = as | (at | (au | (av | (aw | (ax | (ay | (az | (aA | (aB | (aC | (aD | (aE | (aF | aG))))))))))))) | aH
		o = aI | (aJ | (aK | (aL | (aM | (aN | (aO | (aP | (aQ | (aR | (aS | (aT | (aU | (aV | (aW | aX))))))))))))))
	}
	if l4 != 0 {
		U = n
		V = o
		W = l4
		for {
			g--
			if g < 0 {
				g = base.StepsOut(m, g)
			}
			p = U
			r = 0
			s = V
			d = p
			q = r
			X = s
			for {
				g--
				if g < 0 {
					g = base.StepsOut(m, g)
				}
				t = 63
				Y = 4032
				Z = 16515072
				aa = 258048
				ab = int32(uint32(d)>>15)&t | (int32(uint32(d)>>13)&Y | (base.I32_rotl(d, int32(23))&Z | int32(uint32(d)>>11)&aa))
				ac = l6 + q
				aY = *(*int32)(unsafe.Add(a, uint32(ac)))
				ad = d<<1&62 | (d<<3&Y | (d<<7&Z | (d<<5&aa | int32(uint32(d)>>31))))
				ae = (ab ^ ad) & l5
				i = ab ^ aY ^ ae
				af = 10
				j = 252
				aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(af)%32))&j)+uint32(_consts[132])))
				ag = 16
				ah = 65532
				a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(ag)%32))&ah)+uint32(_consts[133])))
				u = 4
				a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(u)%32))&j)+uint32(_consts[134])))
				ai = 2
				a2 = *(*int32)(unsafe.Add(a, uint32(i&t<<(uint(ai)%32))+uint32(_consts[135])))
				a3 = *(*int32)(unsafe.Add(a, uint32(ac - -64)))
				k = ad ^ a3 ^ ae
				a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(ag)%32))&ah)+uint32(_consts[136])))
				a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(af)%32))&j)+uint32(_consts[137])))
				a6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(u)%32))&j)+uint32(_consts[138])))
				a7 = *(*int32)(unsafe.Add(a, uint32(k&t<<(uint(ai)%32))+uint32(_consts[139])))
				v = aZ | a0 | a1 | a2 | a4 | a5 | a6 | a7 ^ X
				aj = q + u
				if aj != 64 {
					p = v
					r = aj
					s = d
					d = p
					q = r
					X = s
					continue
				}
				break
				break
			}
			ak = W - 1
			if ak != 0 {
				U = d
				V = v
				W = ak
				continue
			}
			break
			break
		}
		e = d
		f = v
	} else {
		e = n
		f = o
	}
	al = 15
	l = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(e&al<<(uint(l)%32))+uint32(_consts[140])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f&al<<(uint(l)%32))+uint32(_consts[141])))
	am = 6
	c = 60
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(am)%32))&c)+uint32(_consts[142])))
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(am)%32))&c)+uint32(_consts[143])))
	an = 14
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(an)%32))&c)+uint32(_consts[144])))
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(an)%32))&c)+uint32(_consts[145])))
	ao = 22
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ao)%32))&c)+uint32(_consts[146])))
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ao)%32))&c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8 | (a9 | (ba | (bb | (bc | (bd | (be | bf))))))
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(l)%32))&c)+uint32(_consts[140])))
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(l)%32))&c)+uint32(_consts[141])))
	ap = 10
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ap)%32))&c)+uint32(_consts[142])))
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ap)%32))&c)+uint32(_consts[143])))
	aq = 18
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(aq)%32))&c)+uint32(_consts[144])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(aq)%32))&c)+uint32(_consts[145])))
	ar = 26
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ar)%32))&c)+uint32(_consts[146])))
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ar)%32))&c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bg | (bh | (bi | (bj | (bk | (bl | (bm | bn))))))
	m.StepsLeft = g
	return
}
func Fn8168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ay, az, aA, aB, aC, n, aD, aE, aF, aG, o, c, U, V, aH int32
	var aI, aJ, aK, aL, aM, aN, p, aO, aP, D, aQ, aR, aS, W, X, q int32
	var Y, aT, Z, aa, ab, e, aU, ac, aV, E, aW, F, G, ad, f, r int32
	var aX, ae, s, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, h, H int32
	var af, ag, t, a8, a9, ba, bb, bc, bd, be, u, bf, bg, ah, v, i int32
	var bh, j, bi, ai, aj, bj, bk, I, bl, w, ak, bm, bn, x, y, bo int32
	var bp, al, bq, am, z, an, ao, br, ap, J, K, bs, bt, A, bu, bv int32
	var bw, aq, ar, bx, L, N, O, P, by, bz, bA, bB, bC, bD, k, bE int32
	var bF, bG, as, bH, d, bI, bJ, at, au, bK, bL, av, bM, l, bN, aw int32
	var bO, bP, bQ, bR, ax, Q, bS, R, S, T, bT, bU, bV, bW, bX, bY int32
	var B, bZ, b0, b1 int32
	_, _ = aU, bP
	C = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	o = l0
	c = l1
	U = C
	V = C
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	p = C
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	f = U
	r = V
j:
	aX = m.G1
	ae = 0
	if base.B2i32(aX == ae)|base.B2i32(p == ae) != 0 {
		goto k
	}
	d = o
l:
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto m
	}
	at = base.B2i32(d < 0)
n:
	if at != 0 {
		goto o
	}
	au = 1
p:
	if au == 0 {
		Q = f
		goto c
	}
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	l = f
r:
	bN = m.G1
	if l != 0 {
		goto s
	}
	aw = 1
t:
	if aw == 0 {
		Q = l
		goto c
	}
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	bR = m.G1
	if bR != 0 {
		goto w
	}
	ax = 0
x:
	Q = ax
c:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aD
	c = aG
	U = aE
	V = aF
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = T
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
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
	p = aN
	goto h
i:
	aP = 16887359
	D = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if aQ == D&255 {
		goto z
	}
	aR = 16887360
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if aS != D&255 {
	}
	W = aR
	X = 3
A:
	q = W
	Y = X
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D&255 == aT {
		goto C
	}
	Z = 1
	aa = Y - Z
	if aa != 0 {
		q = q + Z
		Y = aa
		goto B
	}
	ab = 0
D:
	if ab == 0 {
		goto E
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aU = base.B2i32(e == 114)
	if e == 114 {
		goto F
	}
	ac = 268435456
G:
	m.StepsLeft = b - 1
	aV = Fn8195(m, c, 43)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto H
	}
	E = ac
I:
	m.StepsLeft = b - 1
	aW = Fn8195(m, c, 120)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto J
	}
	F = E
K:
	if e == 114 {
		goto L
	}
	G = F | 4096
M:
	if e == 119 {
		goto N
	}
	ad = G
O:
	f = 0
	r = ad | base.B2i32(e == 97)
	goto j
z:
	W = aP
	X = 4
	goto A
C:
	ab = q
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	m.StepsLeft = b
	return 0
F:
	ac = 67108864
	goto G
H:
	E = 335544320
	goto I
J:
	F = E | 16384
	goto K
L:
	G = F
	goto M
N:
	ad = G | 32768
	goto O
k:
	s = 0
	aY = m.G1
	if aY == 2 {
		goto P
	}
	h = o
	H = r
	af = s
	ag = s
	t = s
Q:
	a8 = m.G1
	if a8 == 2 {
		goto R
	}
	u = s
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	v = af
	i = ag
U:
	bh = m.G1
	if bh == 0 {
		goto V
	}
	j = v
W:
	bi = m.G1
	ai = 0
	if base.B2i32(bi == ai)|base.B2i32(u == ai) != 0 {
		goto X
	}
	I = h
Y:
	bl = m.G1
	if bl == 0 {
		z = I
		an = j
		ao = t
		goto Z
	}
	w = I
	ak = j
aa:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
	x = ak
	y = t
ac:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 1) != 0 {
		goto ad
	}
	am = w
ae:
	z = am
	an = x
	ao = y
Z:
	br = m.G1
	if br == 0 {
		goto af
	}
	J = an
	K = ao
ag:
	bs = m.G1
	if bs == 0 {
		goto ah
	}
	A = J
ai:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(u == 2) != 0 {
		goto aj
	}
	aq = A
ak:
	ar = aq
al:
	bx = m.G1
	if bx == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		R = o
		S = f
		T = 0
		goto a
	}
	d = as
	goto l
P:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a3
	H = a7
	af = a4
	ag = a5
	t = a6
	goto Q
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	as = 0
	goto d
R:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	u = be
	goto S
T:
	bg = m.G0
	ah = bg - 16
	m.G0 = ah
	v = 0
	i = ah
	goto U
V:
	if v != 0 {
		w = h
		ak = v
		goto aa
	}
	j = i + 12
	goto W
X:
	aj = 1
	m.StepsLeft = b - 1
	bj = Fn8078(m, h, j, 18818324, 18818328, aj)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == aj {
		L = h
		N = j
		O = t
		P = 0
		goto b
	}
	I = bj
	goto Y
ab:
	bn = *(*int32)(unsafe.Add(a, _consts[56]))
	x = i + 12
	y = bn
	goto ac
ad:
	m.StepsLeft = b - 1
	bp = Fn8095(m, w, x, 18818324, y)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		L = w
		N = x
		O = y
		P = al
		goto b
	}
	am = bp
	goto ae
af:
	ap = -1
	J = ap
	K = base.B2i32(z != ap)
	goto ag
ah:
	if K != 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[57]))
		A = bt
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 44
	ar = J
	goto al
aj:
	m.StepsLeft = b - 1
	bv = Fn8068(m, z, A, H)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		L = z
		N = A
		O = K
		P = 2
		goto b
	}
	aq = bv
	goto ak
am:
	m.G0 = i + 16
	as = ar
	goto d
m:
	at = r
	goto n
o:
	au = bI
	goto p
q:
	m.StepsLeft = b - 1
	bL = Fn8158(m, d, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bM = m.G1
	if bM == av {
		R = d
		S = f
		T = av
		goto a
	}
	l = bL
	goto r
s:
	aw = bN
	goto t
u:
	m.StepsLeft = b - 1
	bP = Fn8058(m, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		R = d
		S = l
		T = 2
		goto a
	}
	goto v
w:
	ax = l
	goto x
y:
	m.StepsLeft = b
	return Q
}
