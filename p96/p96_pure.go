package p96

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p86"
	"math"
	"unsafe"
)

func Fn208(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, u, as, at, c, v, au, av, aw, ax, ay int32
	var az, aA, o, aB, i, aC, w, x, y, aD, p, z, aE, A, f, aF int32
	var aG, B, C, aH, aI, aJ, aK, aL, D, aM, aN, d, E, aO, aP, aQ int32
	var aR, aS, aT, aU, F, aV, j, aW, aX, k, l, G, aY, H, aZ, a0 int32
	var g, a1, I, J, K, a2, a3, a4, a5, a6, a7, a8, a9, L, ba, bb int32
	var bc, bd, be, q, bf, N, O, bg, P, Q, R, S, T, U, V, W int32
	var r, X, Y, Z, aa, ab, s, ac, bh, ad, bi, bj, bk, bl, bm, bn int32
	var bo, ae, bp, bq, br, bs, bt, bu, bv, af, bw, bx, e, t, by, ag int32
	var bz, bA, bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, bM int32
	var bN, aj, ak, bO, bP, bQ, bR, bS, bT, al, bU, bV, bW int32
	var h, am int64
	_ = bz
	n = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	v = n
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	o = n
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	p = i
	z = n
l:
	aE = m.G1
	if z != 0 {
		goto m
	}
	A = 1
n:
	if A != 0 {
		goto o
	}
	O = p
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	ac = O
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = as
	v = at
	goto f
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(al))) = c
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	m.StepsLeft = b
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	o = aA
	goto h
i:
	i = v
	goto j
k:
	if i != 0 {
		ac = i
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if w != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if x != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	p = y
	z = base.B2i32(y == aD)
	goto l
v:
	m.StepsLeft = b - 1
	Fn8210(m, w)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn8210(m, x)
	a = m.M
	b = m.StepsLeft
	goto y
m:
	A = aE
	goto n
o:
	f = p
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto A
	}
B:
	aG = m.G1
	B = 0
	if base.B2i32(aG == B)|base.B2i32(o == B) != 0 {
		goto C
	}
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	N = f
F:
	O = N
	goto p
A:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f + 40
	goto B
C:
	C = 0
	aH = m.G1
	if aH == 2 {
		goto G
	}
	d = f
	E = C
H:
	aO = m.G1
	if aO == 2 {
		goto I
	}
	F = C
J:
	aV = m.G1
	if aV != 0 {
		goto K
	}
	j = base.B2i32(d == 0)
L:
	aW = m.G1
	if j|aW == 0 {
		goto M
	}
	aY = m.G1
	H = 0
	if base.B2i32(aY == H)|base.B2i32(F == H) != 0 {
		goto N
	}
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
	g = j
a:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	J = g
R:
	K = J
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto U
	}
d:
	bd = m.G1
	if bd == 1 {
		aj = f
		ak = 0
		goto c
	}
	goto D
G:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = aM
	E = aN
	goto H
V:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	goto d
I:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	F = aU
	goto J
K:
	j = E
	goto L
M:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aX - 4 {
	case 0:
		goto W
	default:
		goto b
	case 14, 15, 17:
	case 16:
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == 0 {
		goto b
	}
	K = G
	goto S
X:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		g = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn8210(m, l)
	a = m.M
	b = m.StepsLeft
	g = l
	goto a
W:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn8210(m, k)
	a = m.M
	b = m.StepsLeft
	g = k
	goto a
N:
	m.StepsLeft = b - 1
	Fn8100(m, 16833160, 16886452, 586, 16852460)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto V
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto b
	}
	J = I
	goto R
T:
	m.StepsLeft = b - 1
	Fn8210(m, K)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	goto d
E:
	q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if q != bf {
		f = q
		goto z
	}
	N = q
	goto F
q:
	P = c + 136
	Q = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if Q != 0 {
		goto Y
	}
Z:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(P))) = am
	R = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if R != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if S != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if T != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if U != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+228))
	W = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if V != W {
		goto ai
	}
	s = W
aj:
	if s != 0 {
		goto ak
	}
al:
	base.MemoryFill(m, c, int32(0), int32(248))
	m.StepsLeft = b
	return
Y:
	m.StepsLeft = b - 1
	Fn8210(m, Q)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn8210(m, R)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8210(m, S)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8210(m, T)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn8210(m, U)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	r = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = r - 8
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(r-4)))
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	if Z != 0 {
		goto an
	}
ao:
	if Y != 0 {
		goto ap
	}
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if aa != ab {
		r = aa
		goto am
	}
	s = ab
	goto aj
an:
	m.StepsLeft = b - 1
	Fn8210(m, Z)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8210(m, Y)
	a = m.M
	b = m.StepsLeft
	goto aq
ak:
	m.StepsLeft = b - 1
	Fn8210(m, s)
	a = m.M
	b = m.StepsLeft
	goto al
s:
	ad = 0
	bi = m.G1
	if bi == 2 {
		goto ar
	}
	ae = ad
as:
	bp = m.G1
	if bp == 2 {
		goto at
	}
	af = ad
au:
	bw = m.G1
	if bw == 0 {
		goto av
	}
	t = ae
aw:
	by = m.G1
	ag = 0
	if base.B2i32(by == ag)|base.B2i32(af == ag) != 0 {
		goto ax
	}
ay:
	bB = m.G1
	if bB == 0 {
		goto az
	}
aA:
	ai = 1
	bM = m.G1
	if bM == ai {
		aj = ac
		ak = ai
		goto c
	}
	goto t
ar:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ae = bo
	goto as
aB:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = t
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	goto aA
at:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	af = bv
	goto au
av:
	bx = m.G0
	e = bx - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 222
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16852441
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(e))) = 16818208
	t = e
	goto aw
ax:
	m.StepsLeft = b - 1
	bz = Fn8169(m, 18622928, 16974679, t)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	al = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ao = Fn6292(m, 16783044, 3)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	goto J
o:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 426895435
	f = d + 32
	goto p
q:
	C = 1
	m.StepsLeft = b - 1
	at = Fn6978(m, e, n, C, f)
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
	az = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aB = Fn6978(m, c, q, N, r)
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
	aG = Fn6978(m, e, 37, P, d)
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
func Fn360(m *base.Module, l0 int32) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, c, D, E, F int32
	var k, ak, al, am, an, ao, ap, aq, x, ar, as, G, y, f, at, H int32
	var b, o, au, av, z, I, p, J, K, aw, ax, l, n, ay, L, N int32
	var az, aA, A, aB, aC, q, O, P, aD, aE, Q, r, g, s, t, aF int32
	var u, aG, aH, B, aI, aJ, R, aK, aL, aM, aN, aO, S, T, U, V int32
	var W, aP, aQ, aR, aS, aT, aU, h, aV, aW, aX int32
	var aY, X, Y, i, aZ, v float32
	var a0, C, a1, a2, Z, w float64
	j = 0
	aa = m.G1
	if aa == 2 {
		goto g
	}
	c = l0
	D = j
	E = j
	F = j
	k = j
	X = float32(0)
	C = float64(0)
h:
	ak = m.G1
	if ak == 2 {
		goto i
	}
	x = j
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	y = D
	f = F
	i = X
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	b = y
	o = E
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	l = o
	n = k
p:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(x == L) != 0 {
		goto q
	}
	A = b
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	q = A
	O = l
	P = n
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	Q = c
v:
	r = Q
	g = q
	s = O
	t = P
a:
	aF = m.G1
	if aF != 0 {
		goto w
	}
	u = base.B2i32(g&1 == 0)
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(x == 1) != 0 {
		goto A
	}
	R = u
B:
	aK = m.G1
	if R|aK == 0 {
		goto d
	}
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
d:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	v = i
b:
	aN = m.G1
	if aN != 0 {
		goto F
	}
	Z = base.F64_promote_f32(v)
G:
	w = Z
c:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*float32)(unsafe.Add(a, uint32(e)+16))
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = af
	D = aj
	E = ag
	F = ah
	k = ai
	X = aY
	C = a0
	goto h
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = W
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*float32)(unsafe.Add(a, uint32(h)+16)) = i
	*(*float64)(unsafe.Add(a, uint32(h)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 32
	m.StepsLeft = d
	return float64(0)
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	x = aq
	goto j
k:
	as = m.G0
	G = as - 32
	m.G0 = G
	Y = *(*float32)(unsafe.Add(a, uint32(c)+12))
	y = base.F32_ne(base.F32_abs(Y), math.Float32frombits(uint32(0x7f800000)))
	f = G
	i = Y
	goto l
m:
	if y == 0 {
		w = base.F64_promote_f32(i)
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = H
	o = base.B2i32(H == 0)
	goto n
o:
	if o != 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	p = o
	J = av & 31
I:
	switch J - 10 {
	case 0:
		r = c
		g = b
		s = p
		t = k
		goto a
	default:
	case 5:
		goto J
	case 11:
		q = b
		O = p
		P = k
		goto t
	}
K:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	l = ax
	n = f + 16
	goto p
J:
	K = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aw = base.B2i32(K == 1)
	if K == 1 {
		v = i
		goto b
	}
	r = aw
	g = b
	s = p
	t = k
	goto a
f:
	z = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(z)%32)&43 != 0 {
		goto L
	}
	I = 0
M:
	if I != 0 {
		goto K
	}
	p = z
	J = b&1 | 20
	goto I
L:
	I = base.B2i32(uint32(z) <= 5)
	goto M
q:
	N = 1
	m.StepsLeft = d - 1
	az = Fn6978(m, b, l, N, n)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == N {
		S = c
		T = b
		U = l
		V = n
		W = 0
		goto e
	}
	A = az
	goto r
s:
	if A != 0 {
		aZ = *(*float32)(unsafe.Add(a, uint32(c)+12))
		v = aZ
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = c
	g = aC
	s = l
	t = n
	goto a
u:
	aE = base.B2i32(uint32(q) < 2)
	if uint32(q) < 2 {
		v = i
		goto b
	}
	Q = aE
	goto v
w:
	u = r
	goto x
y:
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 1
		goto z
	}
	if g < 0 {
		goto C
	}
	goto d
A:
	B = 1
	m.StepsLeft = d - 1
	aI = Fn6978(m, g, 60, B, f)
	a = m.M
	d = m.StepsLeft
	aJ = m.G1
	if aJ == B {
		S = u
		T = g
		U = s
		V = t
		W = B
		goto e
	}
	R = aI
	goto B
D:
	a1 = *(*float64)(unsafe.Add(a, _consts[2]))
	w = a1
	goto c
E:
	a2 = *(*float64)(unsafe.Add(a, _consts[3]))
	w = a2
	goto c
F:
	Z = C
	goto G
H:
	m.G0 = f + 32
	m.StepsLeft = d
	return w
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = g
	t = g
	u = g
	v = g
	K = float64(0)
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
	s = aL
	t = aM
	u = aN
	v = aO
	K = ce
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
	a1 = Fn4254(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = h
		B = k
		C = i
		D = l
		E = O
		F = s
		G = t
		H = u
		I = v
		N = K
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
	a6 = Fn4254(m, i)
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
		F = s
		G = t
		H = u
		I = v
		N = K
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
		F = s
		G = t
		H = u
		I = v
		N = K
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
	bf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cf = *(*float64)(unsafe.Add(a, uint32(X)+8))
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
	Fn2388(m, c, 16795689)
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
	ch = Fn1650(m, c)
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
	ci = Fn4468(m, c)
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
	Fn2388(m, c, 16795689)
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
	bG = Fn4447(m, c, aw, 16795689, 3505)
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
	bV = Fn345(m, h, o, x, W, P, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		A = h
		B = o
		C = x
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		N = W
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
	Fn357(m, ac, V, ad)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = ac
		B = V
		C = ad
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		N = W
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
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, d, c, u int32
	var aA, aB, aC, bx, by, bz, bA, bB, bC, bD, e, bE, bF, aD, bG, C int32
	var bH, D, bI, aE, E, bJ, Y, h, aF, aG, aH, aI, Z, aJ, aK, aL int32
	var aa, aM, aN, bK, v, ab, aO, ac, F, i, bL, bM, G, bN, aP, bO int32
	var bP, bQ, bR, bS, H, bT, bU, bV, bW, I, ad, ae, af, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, aQ, b5, b6, aR, b7, b8, b9, ca, cb, cc, cd int32
	var J, ce, cf, cg, aS, ch, K, ci, cj, aT, aU, ck, aV, ag, L, cl int32
	var cm, aW, cn, j, co, cp, cq, cr, cs, ct, cu, cv, N, cw, cx, cy int32
	var cz, O, ah, ai, aj, cA, cB, cC, cD, cE, cF, cG, cH, aX, cI, cJ int32
	var aY, cK, cL, cM, cN, cO, cP, cQ, P, cR, cS, cT, aZ, cU, Q, cV int32
	var k, a0, l, cW, R, cX, ak, cY, a1, al, am, a2, cZ, w, c0, c1 int32
	var S, c2, a3, an, f, c3, c4, c5, n, c6, c7, c8, c9, da, db, dc int32
	var dd, T, de, df, dg, dh, U, ao, ap, aq, di, dj, dk, dl, dm, dn int32
	var do, dp, a4, dq, dr, a5, ds, dt, du, dv, dw, dx, dy, V, dz, dA int32
	var dB, a6, dC, x, dD, ar, a7, dE, W, dF, dG, dH, dI, dJ, dK, dL int32
	var X, dM, dN, dO, dP, dQ, dR, dS, as, dT, a8, dU, dV, dW, dX, dY int32
	var at, dZ, d0, d1, y, a9, ba, d2, d3, d4, d5, d6, d7, d8, au, d9 int32
	var ea, bb, eb, ec, z, A, ed, av, aw, ee, bc, ef, eg, ax, eh, ei int32
	var bd, ej, be, ek, bf, bg, el, em, en, eo, ep, eq, ay, er, es, et int32
	var bh, eu, az, ev, bi, ew, ex, bj, bk, ey, ez, eA, eB, eC, bl, eD int32
	var eE, eF, eG, eH, eI, eJ, o, eK, p, q, r, s, eL, eM, eN, eO int32
	var eP, eQ, t, eR, eS, eT int32
	_ = eb
	B = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	c = l1
	u = l2
	aA = B
	aB = B
	aC = B
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	e = B
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	ac = aA
	F = aB
	i = aC
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	G = ac
t:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(e == aP) != 0 {
		goto u
	}
	K = G
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	ag = K
	L = F
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	j = ag
z:
	co = m.G1
	if co == 0 {
		goto A
	}
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	Q = j
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	k = i
F:
	a0 = Q
	l = L
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto H
	}
	an = a0
	f = l
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	n = an
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
M:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	x = n
O:
	dD = m.G1
	if dD == 0 {
		goto P
	}
	ar = x
	a7 = f
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	o = ar
b:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = br
	c = bw
	u = bs
	aA = bt
	aB = bu
	aC = bv
	goto n
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = s
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 24
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	e = bD
	goto p
q:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(aD)
	if c&3 == aD {
		h = c
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bG == 0 {
		goto V
	}
	C = c + 1
	if C&3 == 0 {
		h = C
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bH == 0 {
		v = C
		goto d
	}
	D = c + 2
	if D&3 == 0 {
		h = D
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bI == 0 {
		v = D
		goto d
	}
	aE = 3
	E = c + aE
	if E&aE == 0 {
		h = E
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bJ == 0 {
		v = E
		goto d
	}
	Y = c + 4
	if Y&3 != 0 {
		v = Y
		goto d
	}
	h = Y
c:
	aF = h - 5
	aG = h - 4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 4
	aI = aF + aH
	Z = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = Z
		goto W
	}
	aL = aI
	aa = Z
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bK != 0 {
		aL = aN
		aa = aa + aM
		goto X
	}
	v = aN
d:
	ab = v - c
Y:
	aO = 0
	ac = aO
	F = base.B2i32(ab == aO)
	i = ab
	goto r
V:
	ab = 0
	goto Y
s:
	if F != 0 {
		o = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	G = bM
	goto t
u:
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	I = G
	ad = 100
	ae = c
	af = u
aa:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	aQ = 0
ac:
	if base.B2i32(bX == 0)|base.B2i32(aQ == 0) != 0 {
		goto ad
	}
	aR = I
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		p = G
		q = F
		r = i
		s = 0
		goto a
	}
	K = aS
	goto v
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bT
	ad = bU
	ae = bV
	af = bW
	goto aa
ag:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	aS = 0
	goto g
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aQ = b4
	goto ac
ad:
	m.StepsLeft = b - 1
	b5 = Fn444(m, I, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ag
	}
	aR = b5
	goto ae
af:
	aS = aR
	goto g
w:
	if K != 0 {
		o = K
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aT == 0 {
		goto ah
	}
	aV = aT
ai:
	ag = aV
	L = 1024
	goto x
ah:
	aU = 0
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	if ck != 68 {
		o = aU
		goto b
	}
	aV = aU
	goto ai
y:
	m.StepsLeft = b - 1
	cm = Fn2944(m, 1024)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cn = m.G1
	if cn == aW {
		p = ag
		q = L
		r = i
		s = aW
		goto a
	}
	j = cm
	goto z
A:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto B
C:
	cr = m.G1
	if cr == 2 {
		goto aj
	}
	O = j
	ah = 1024
	ai = c
	aj = u
ak:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto al
	}
	aX = 0
am:
	if base.B2i32(cA == 0)|base.B2i32(aX == 0) != 0 {
		goto an
	}
	aY = O
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = m.G1
	if cU == 1 {
		p = j
		q = L
		r = i
		s = 2
		goto a
	}
	Q = aZ
	goto D
aj:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cw
	ah = cx
	ai = cy
	aj = cz
	goto ak
aq:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	aZ = 0
	goto h
al:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aX = cH
	goto am
an:
	m.StepsLeft = b - 1
	cI = Fn444(m, O, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aq
	}
	aY = cI
	goto ao
ap:
	aZ = aY
	goto h
E:
	if Q != 0 {
		o = Q
		goto b
	}
	k = i << 10
	goto F
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	cX = m.G0
	ak = cX - 16
	m.G0 = ak
	if R == 0 {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, _consts[5]))
	if cY != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn8210(m, R)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ak + 16
	a3 = base.B2i32(uint32(k) <= uint32(l))
	if uint32(k) <= uint32(l) {
		ar = a3
		a7 = l
		goto Q
	}
	an = a3
	f = l << 1
	goto I
ar:
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a1 == 0 {
		goto as
	}
	w = a1
at:
	if w == 0 {
		S = w
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if c0 != 0 {
		S = w
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn2890(m, c1, R)
	a = m.M
	b = m.StepsLeft
	goto f
e:
	m.StepsLeft = b - 1
	c2 = Fn2800(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, c2, R)
	a = m.M
	b = m.StepsLeft
	goto f
as:
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	am = 0
	if al == am {
		S = am
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if a2 == 0 {
		S = am
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	w = cZ
	goto at
J:
	m.StepsLeft = b - 1
	c4 = Fn2944(m, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		p = an
		q = f
		r = k
		s = 3
		goto a
	}
	n = c4
	goto K
L:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	goto M
N:
	c9 = m.G1
	if c9 == 2 {
		goto au
	}
	U = n
	ao = f
	ap = c
	aq = u
av:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aw
	}
	a4 = 0
ax:
	if base.B2i32(di == 0)|base.B2i32(a4 == 0) != 0 {
		goto ay
	}
	a5 = U
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dC = m.G1
	if dC == 1 {
		p = n
		q = f
		r = k
		s = 4
		goto a
	}
	x = a6
	goto O
au:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	df = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = de
	ao = df
	ap = dg
	aq = dh
	goto av
aB:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aq
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	a6 = 0
	goto i
aw:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a4 = dp
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn444(m, U, ao, ap, aq)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aB
	}
	a5 = dq
	goto az
aA:
	a6 = a5
	goto i
P:
	if x != 0 {
		o = x
		goto b
	}
	a0 = x
	l = f
	goto G
R:
	W = 0
	dF = m.G1
	if dF == 2 {
		goto aC
	}
	X = c
aD:
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	as = W
aF:
	dT = m.G1
	a8 = 0
	if base.B2i32(dT == a8)|base.B2i32(as == a8) != 0 {
		goto aG
	}
	az = X
aH:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(as == 1) != 0 {
		goto aI
	}
aJ:
	ex = m.G1
	if ex == 0 {
		goto aK
	}
aL:
	eI = m.G1
	if eI == 1 {
		p = ar
		q = a7
		r = k
		s = 5
		goto a
	}
	goto S
aC:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	X = dL
	goto aD
j:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bk
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bl
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bj
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bl
	goto aL
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	as = dS
	goto aF
aG:
	dU = m.G1
	if dU == 2 {
		goto aM
	}
	y = X
	a9 = W
	ba = W
aN:
	d2 = m.G1
	if d2 == 2 {
		goto aO
	}
	au = W
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	z = a9
	A = ba
aR:
	ed = m.G1
	if ed == 0 {
		goto aS
	}
	aw = y
aT:
	ee = m.G1
	bc = 0
	if base.B2i32(ee == bc)|base.B2i32(au == bc) != 0 {
		goto aU
	}
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	ax = aw
aX:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(au == 1) != 0 {
		goto aY
	}
	be = A
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eu = m.G1
	if eu == 1 {
		bj = X
		bk = 0
		goto j
	}
	az = bh
	goto aH
aM:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	d0 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	y = dZ
	a9 = d1
	ba = d0
	goto aN
l:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bg
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bf
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = z
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	bh = 0
	goto k
aO:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	au = d8
	goto aP
aQ:
	ea = m.G0
	bb = ea - 16
	m.G0 = bb
	eb = 18818292
	ec = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	z = bb
	A = ec
	goto aR
aS:
	if A != 0 {
		ax = y
		goto aX
	}
	if y != 0 {
		goto a1
	}
	av = 16976656
a2:
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	aw = av
	goto aT
a1:
	av = y
	goto a2
aU:
	m.StepsLeft = b - 1
	Fn2365(m, 16922360, z)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bf = aw
		bg = 0
		goto l
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	ei = Fn2444(m, A, ax)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ej = m.G1
	if ej == bd {
		bf = ax
		bg = bd
		goto l
	}
	be = ei
	goto aZ
a0:
	m.G0 = z + 16
	bh = be
	goto k
aI:
	m.StepsLeft = b - 1
	Fn2474(m, az)
	a = m.M
	b = m.StepsLeft
	bi = 1
	ew = m.G1
	if ew == bi {
		bj = az
		bk = bi
		goto j
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b
	return o
}
func Fn629(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var gI, k, fV, f7, f8, f9, bn, ga, gb, gc, bo, h, gd, q, dy, dz int32
	var dA, dB, dC, dD, dE, dF, ge, l, bp, dG, dH, r, dI, dJ, s, dK int32
	var t, dL, dM, u, v, dN, w, x, dO, y, z, dP, A, B, dQ, bq int32
	var br, dR, dS, C, b, gf, D, gg, bs, dT, E, dU, F, dV, G, dW int32
	var H, I, J, K, L, N, O, P, Q, R, S, dX, dY, gh, dZ, bt int32
	var d0, bu, d1, bv, d2, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, d3, bJ, d4, bK, d5, bL, d6, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, d7, fW, d8, fX, c, gi, d9, ea, eb, ec, ed, ee, ef int32
	var eg, gj, n, bW, eh, ei, T, ej, ek, U, el, V, em, en, W, X int32
	var eo, Y, Z, ep, aa, ab, eq, ac, ad, er, bX, bY, es, et, ae, d int32
	var gk, af, gl, bZ, eu, ag, ev, ah, ew, ai, ex, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, ey, ez, gm, eA, b0, eB, b1, eC, b2, eD int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, eE, cg, eF int32
	var ch, eG, ci, eH, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, eI, fY int32
	var gn, gp, fZ, gq, eJ, f0, gr, ct, gJ, gs, i, au, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, gt, o, cu, eS, eT, av, eU, eV, aw, eW, ax, eX int32
	var eY, ay, az, eZ, aA, aB, e0, aC, aD, e1, aE, aF, e2, cv, cw, e3 int32
	var e4, aG, e, gu, aH, gv, cx, e5, aI, e6, aJ, e7, aK, e8, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, e9, fa, gw, fb, cy, fc, cz int32
	var fd, cA, fe, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var ff, cO, fg, cP, fh, cQ, fi, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, fj, f1, gx, gy, f2, f, gz, fk, fl, fm, fn, fo, fp, fq, fr int32
	var gA, p, c1, fs, ft, aW, fu, fv, aX, fw, aY, fx, fy, aZ, a0, fz int32
	var a1, a2, fA, a3, a4, fB, a5, a6, fC, c2, c3, fD, fE, a7, g, gB int32
	var a8, gC, c4, fF, a9, fG, ba, fH, bb, fI, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, fJ, fK, gD, fL, c5, fM, c6, fN, c7, fO, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, fP, dl, fQ, dm int32
	var fR, dn, fS, do, dp, dq, dr, ds, dt, du, dv, dw, dx, fT, f3, gE int32
	var gF, f4, gG, f5, gH, f6, gK, gL, fU, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	gI = m.G0
	k = gI - 16
	m.G0 = k
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	f7 = 3
	f8 = int32(uint32(fV) >> (uint(f7) % 32))
	f9 = 63
	bn = (55-f8)&f9 + 1
	ga = bn << (uint(f7) % 32)
	gb = ga + fV
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fV
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gc
	bo = f8 & f9
	if uint32(gb) < uint32(ga) {
		goto c
	}
d:
	if bo != 0 {
		goto e
	}
	d8 = bn
	fX = 17180640
f:
	if 64 <= uint32(d8) {
		goto g
	}
	gq = fX
	eJ = d8
h:
	if eJ == 0 {
		goto a
	}
	if eJ == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, gq, eJ)
a:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = -64
	*(*int32)(unsafe.Add(a, uint32(l0))) = f0 - gr
	ct = int32(uint32(f0)>>3) & 63
	if uint32(gr) <= uint32(f0) {
		goto i
	}
j:
	if ct == 0 {
		goto k
	}
	i = l0 + 24
	if uint32(ct) <= 56 {
		goto l
	}
	au = 64 - ct
m:
	if au != 0 {
		goto n
	}
o:
	if uint32(ct+au) < 64 {
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(i)+48))
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	eO = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eP = *(*int32)(unsafe.Add(a, uint32(i)+52))
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eT = 7
	av = base.I32_rotl(eN+(gt+(o&(cu^eS)^eS))-680876936, eT) + o
	eU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eV = 12
	aw = base.I32_rotl(eQ+eS+((o^cu)&av^cu)-389564586, eV) + av
	eW = 17
	ax = base.I32_rotl(cu+eU+(aw&(av^o)^o)+606105819, eW) + aw
	eX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eY = 22
	ay = base.I32_rotl(o+eX+((av^aw)&ax^av)-1044525330, eY) + ax
	az = base.I32_rotl(eK+av+((ax^aw)&ay^aw)-176418897, eT) + ay
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aA = base.I32_rotl(aw+eR+((ay^ax)&az^ax)+1200080426, eV) + az
	aB = base.I32_rotl(eZ+ax+(aA&(ay^az)^ay)-1473231341, eW) + aA
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aC = base.I32_rotl(e0+ay+((aA^az)&aB^az)-45705983, eY) + aB
	aD = base.I32_rotl(eL+az+((aB^aA)&aC^aA)+1770035416, eT) + aC
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	aE = base.I32_rotl(aA+eO+((aC^aB)&aD^aB)-1958414417, eV) + aD
	aF = base.I32_rotl(e1+aB+(aE&(aC^aD)^aC)-42063, eW) + aE
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cv = base.I32_rotl(e2+aC+((aE^aD)&aF^aD)-1990404162, eY) + aF
	cw = base.I32_rotl(eM+aD+((aF^aE)&cv^aE)+1804603682, eT) + cv
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	aG = base.I32_rotl(aE+eP+((cv^aF)&cw^aF)-40341101, eV) + cw
	e = -1
	gu = aG ^ e
	aH = base.I32_rotl(e4+aF+(aG&cw|cv&gu)-1502002290, eW) + aG
	gv = aH ^ e
	cx = base.I32_rotl(e3+cv+(aH&aG|cw&gv)+1236535329, eY) + aH
	e5 = 5
	aI = base.I32_rotl(eQ+cw+(cx&aG|aH&gu)-165796510, e5) + cx
	e6 = 9
	aJ = base.I32_rotl(aG+eZ+(aH&aI|cx&gv)-1069501632, e6) + aI
	e7 = 14
	aK = base.I32_rotl(aH+e2+((aJ^aI)&cx^aI)+643717713, e7) + aJ
	e8 = 20
	aL = base.I32_rotl(cx+eN+((aK^aJ)&aI^aJ)-373897302, e8) + aK
	aM = base.I32_rotl(eR+aI+((aL^aK)&aJ^aK)-701558691, e5) + aL
	aN = base.I32_rotl(aJ+e1+((aL^aM)&aK^aL)+38016083, e6) + aM
	aO = base.I32_rotl(aK+e3+((aN^aM)&aL^aM)-660478335, e7) + aN
	aP = base.I32_rotl(aL+eK+((aO^aN)&aM^aN)-405537848, e8) + aO
	aQ = base.I32_rotl(eO+aM+((aP^aO)&aN^aO)+568446438, e5) + aP
	aR = base.I32_rotl(aN+e4+((aP^aQ)&aO^aP)-1019803690, e6) + aQ
	aS = base.I32_rotl(aO+eX+((aR^aQ)&aP^aQ)-187363961, e7) + aR
	aT = base.I32_rotl(aP+eL+((aS^aR)&aQ^aR)+1163531501, e8) + aS
	aU = base.I32_rotl(eP+aQ+((aT^aS)&aR^aS)-1444681467, e5) + aT
	aV = base.I32_rotl(aR+eU+((aT^aU)&aS^aT)-51403784, e6) + aU
	e9 = base.I32_rotl(aS+e0+((aV^aU)&aT^aU)+1735328473, e7) + aV
	fa = base.I32_rotl(aT+eM+((e9^aV)&aU^aV)-1926607734, e8) + e9
	gw = fa ^ e9
	fb = 4
	cy = base.I32_rotl(eR+aU+(gw^aV)-378558, fb) + fa
	fc = 11
	cz = base.I32_rotl(aV+eL+(cy^gw)-2022574463, fc) + cy
	fd = 16
	cA = base.I32_rotl(e9+e2+(cz^(cy^fa))+1839030562, fd) + cz
	fe = 23
	cB = base.I32_rotl(fa+e4+(cz^cy^cA)-35309556, fe) + cA
	cC = base.I32_rotl(eQ+cy+(cA^cz^cB)-1530992060, fb) + cB
	cD = base.I32_rotl(cz+eK+(cB^cA^cC)+1272893353, fc) + cC
	cE = base.I32_rotl(cA+e0+(cD^(cB^cC))-155497632, fd) + cD
	cF = base.I32_rotl(cB+e1+(cD^cC^cE)-1094730640, fe) + cE
	cG = base.I32_rotl(eP+cC+(cE^cD^cF)+681279174, fb) + cF
	cH = base.I32_rotl(cD+eN+(cF^cE^cG)-358537222, fc) + cG
	cI = base.I32_rotl(cE+eX+(cH^(cF^cG))-722521979, fd) + cH
	cJ = base.I32_rotl(cF+eZ+(cH^cG^cI)+76029189, fe) + cI
	cK = base.I32_rotl(eO+cG+(cI^cH^cJ)-640364487, fb) + cJ
	cL = base.I32_rotl(cH+eM+(cJ^cI^cK)-421815835, fc) + cK
	cM = base.I32_rotl(cI+e3+(cJ^cK^cL)+530742520, fd) + cL
	cN = base.I32_rotl(cJ+eU+(cL^cK^cM)-995338651, fe) + cM
	ff = 6
	cO = base.I32_rotl(eN+cK+(cN|(cL^e)^cM)-198630844, ff) + cN
	fg = 10
	cP = base.I32_rotl(cL+e0+(cO|(cM^e)^cN)+1126891415, fg) + cO
	fh = 15
	cQ = base.I32_rotl(cM+e4+(cP|(cN^e)^cO)-1416354905, fh) + cP
	fi = 21
	cR = base.I32_rotl(cN+eR+(cQ|(cO^e)^cP)-57434055, fi) + cQ
	cS = base.I32_rotl(eM+cO+(cR|(cP^e)^cQ)+1700485571, ff) + cR
	cT = base.I32_rotl(cP+eX+(cS|(cQ^e)^cR)-1894986606, fg) + cS
	cU = base.I32_rotl(cQ+e1+(cT|(cR^e)^cS)-1051523, fh) + cT
	cV = base.I32_rotl(cR+eQ+(cU|(cS^e)^cT)-2054922799, fi) + cU
	cW = base.I32_rotl(eL+cS+(cV|(cT^e)^cU)+1873313359, ff) + cV
	cX = base.I32_rotl(cT+e3+(cW|(cU^e)^cV)-30611744, fg) + cW
	cY = base.I32_rotl(cU+eZ+(cX|(cV^e)^cW)-1560198380, fh) + cX
	cZ = base.I32_rotl(cV+eP+(cY|(cW^e)^cX)+1309151649, fi) + cY
	c0 = base.I32_rotl(eK+cW+(cZ|(cX^e)^cY)-145523070, ff) + cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c0 + gt
	fj = base.I32_rotl(cX+e2+(c0|(cY^e)^cZ)-1120210379, fg) + c0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eS + fj
	f1 = base.I32_rotl(cY+eU+(fj|(cZ^e)^c0)+718787259, fh) + fj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cu + f1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f1 + o + base.I32_rotl(cZ+eO+(f1|(c0^e)^fj)-343485551, fi)
	gx = 8
	gy = k + gx + au
	f2 = gx - au
	if 64 <= uint32(f2) {
		goto p
	}
	gG = gy
	f5 = f2
q:
	if f5 == 0 {
		goto b
	}
	gH = gG
	f6 = f5
r:
	if f6 == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+24, gH, f6)
b:
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(gK)
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fU = 8
	gM = int32(uint32(gL) >> (uint(fU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(gM)
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(gN)
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(gO)
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(gP)
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gR = int32(uint32(gQ) >> (uint(fU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(gR)
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(gS)
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(gT)
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gW = int32(uint32(gV) >> (uint(fU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(gW)
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(gX)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g1 = int32(uint32(g0) >> (uint(fU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(g1)
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(g2)
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(g3)
	m.G0 = k + 16
	m.StepsLeft = j
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gc + 1
	goto d
e:
	h = l0 + 24
	gd = 64
	if uint32(gd) < uint32(bo+bn) {
		goto s
	}
	q = bn
t:
	if q != 0 {
		goto u
	}
v:
	if uint32(bo+q) < 64 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dH = 7
	r = base.I32_rotl(dB+(ge+(l&(bp^dG)^dG))-680876936, dH) + l
	dI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dJ = 12
	s = base.I32_rotl(dE+dG+((l^bp)&r^bp)-389564586, dJ) + r
	dK = 17
	t = base.I32_rotl(bp+dI+(s&(r^l)^l)+606105819, dK) + s
	dL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dM = 22
	u = base.I32_rotl(l+dL+((r^s)&t^r)-1044525330, dM) + t
	v = base.I32_rotl(dy+r+((t^s)&u^s)-176418897, dH) + u
	dN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	w = base.I32_rotl(s+dF+((u^t)&v^t)+1200080426, dJ) + v
	x = base.I32_rotl(dN+t+(w&(u^v)^u)-1473231341, dK) + w
	dO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	y = base.I32_rotl(dO+u+((w^v)&x^v)-45705983, dM) + x
	z = base.I32_rotl(dz+v+((x^w)&y^w)+1770035416, dH) + y
	dP = *(*int32)(unsafe.Add(a, uint32(h)+40))
	A = base.I32_rotl(w+dC+((y^x)&z^x)-1958414417, dJ) + z
	B = base.I32_rotl(dP+x+(A&(y^z)^y)-42063, dK) + A
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bq = base.I32_rotl(dQ+y+((A^z)&B^z)-1990404162, dM) + B
	br = base.I32_rotl(dA+z+((B^A)&bq^A)+1804603682, dH) + bq
	dR = *(*int32)(unsafe.Add(a, uint32(h)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+56))
	C = base.I32_rotl(A+dD+((bq^B)&br^B)-40341101, dJ) + br
	b = -1
	gf = C ^ b
	D = base.I32_rotl(dS+B+(C&br|bq&gf)-1502002290, dK) + C
	gg = D ^ b
	bs = base.I32_rotl(dR+bq+(D&C|br&gg)+1236535329, dM) + D
	dT = 5
	E = base.I32_rotl(dE+br+(bs&C|D&gf)-165796510, dT) + bs
	dU = 9
	F = base.I32_rotl(C+dN+(D&E|bs&gg)-1069501632, dU) + E
	dV = 14
	G = base.I32_rotl(D+dQ+((F^E)&bs^E)+643717713, dV) + F
	dW = 20
	H = base.I32_rotl(bs+dB+((G^F)&E^F)-373897302, dW) + G
	I = base.I32_rotl(dF+E+((H^G)&F^G)-701558691, dT) + H
	J = base.I32_rotl(F+dP+((H^I)&G^H)+38016083, dU) + I
	K = base.I32_rotl(G+dR+((J^I)&H^I)-660478335, dV) + J
	L = base.I32_rotl(H+dy+((K^J)&I^J)-405537848, dW) + K
	N = base.I32_rotl(dC+I+((L^K)&J^K)+568446438, dT) + L
	O = base.I32_rotl(J+dS+((L^N)&K^L)-1019803690, dU) + N
	P = base.I32_rotl(K+dL+((O^N)&L^N)-187363961, dV) + O
	Q = base.I32_rotl(L+dz+((P^O)&N^O)+1163531501, dW) + P
	R = base.I32_rotl(dD+N+((Q^P)&O^P)-1444681467, dT) + Q
	S = base.I32_rotl(O+dI+((Q^R)&P^Q)-51403784, dU) + R
	dX = base.I32_rotl(P+dO+((S^R)&Q^R)+1735328473, dV) + S
	dY = base.I32_rotl(Q+dA+((dX^S)&R^S)-1926607734, dW) + dX
	gh = dY ^ dX
	dZ = 4
	bt = base.I32_rotl(dF+R+(gh^S)-378558, dZ) + dY
	d0 = 11
	bu = base.I32_rotl(S+dz+(bt^gh)-2022574463, d0) + bt
	d1 = 16
	bv = base.I32_rotl(dX+dQ+(bu^(bt^dY))+1839030562, d1) + bu
	d2 = 23
	bw = base.I32_rotl(dY+dS+(bu^bt^bv)-35309556, d2) + bv
	bx = base.I32_rotl(dE+bt+(bv^bu^bw)-1530992060, dZ) + bw
	by = base.I32_rotl(bu+dy+(bw^bv^bx)+1272893353, d0) + bx
	bz = base.I32_rotl(bv+dO+(by^(bw^bx))-155497632, d1) + by
	bA = base.I32_rotl(bw+dP+(by^bx^bz)-1094730640, d2) + bz
	bB = base.I32_rotl(dD+bx+(bz^by^bA)+681279174, dZ) + bA
	bC = base.I32_rotl(by+dB+(bA^bz^bB)-358537222, d0) + bB
	bD = base.I32_rotl(bz+dL+(bC^(bA^bB))-722521979, d1) + bC
	bE = base.I32_rotl(bA+dN+(bC^bB^bD)+76029189, d2) + bD
	bF = base.I32_rotl(dC+bB+(bD^bC^bE)-640364487, dZ) + bE
	bG = base.I32_rotl(bC+dA+(bE^bD^bF)-421815835, d0) + bF
	bH = base.I32_rotl(bD+dR+(bE^bF^bG)+530742520, d1) + bG
	bI = base.I32_rotl(bE+dI+(bG^bF^bH)-995338651, d2) + bH
	d3 = 6
	bJ = base.I32_rotl(dB+bF+(bI|(bG^b)^bH)-198630844, d3) + bI
	d4 = 10
	bK = base.I32_rotl(bG+dO+(bJ|(bH^b)^bI)+1126891415, d4) + bJ
	d5 = 15
	bL = base.I32_rotl(bH+dS+(bK|(bI^b)^bJ)-1416354905, d5) + bK
	d6 = 21
	bM = base.I32_rotl(bI+dF+(bL|(bJ^b)^bK)-57434055, d6) + bL
	bN = base.I32_rotl(dA+bJ+(bM|(bK^b)^bL)+1700485571, d3) + bM
	bO = base.I32_rotl(bK+dL+(bN|(bL^b)^bM)-1894986606, d4) + bN
	bP = base.I32_rotl(bL+dP+(bO|(bM^b)^bN)-1051523, d5) + bO
	bQ = base.I32_rotl(bM+dE+(bP|(bN^b)^bO)-2054922799, d6) + bP
	bR = base.I32_rotl(dz+bN+(bQ|(bO^b)^bP)+1873313359, d3) + bQ
	bS = base.I32_rotl(bO+dR+(bR|(bP^b)^bQ)-30611744, d4) + bR
	bT = base.I32_rotl(bP+dN+(bS|(bQ^b)^bR)-1560198380, d5) + bS
	bU = base.I32_rotl(bQ+dD+(bT|(bR^b)^bS)+1309151649, d6) + bT
	bV = base.I32_rotl(dy+bR+(bU|(bS^b)^bT)-145523070, d3) + bU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bV + ge
	d7 = base.I32_rotl(bS+dQ+(bV|(bT^b)^bU)-1120210379, d4) + bV
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dG + d7
	fW = base.I32_rotl(bT+dI+(d7|(bU^b)^bV)+718787259, d5) + d7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp + fW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fW + l + base.I32_rotl(bU+dC+(fW|(bV^b)^d7)-343485551, d6)
	d8 = bn - q
	fX = q + 17180640
	goto f
s:
	q = gd - bo
	goto t
u:
	base.MemoryCopy(m, bo+h, int32(17180640), q)
	goto v
g:
	c = fX
	gi = d8
w:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ei = 7
	T = base.I32_rotl(ec+(gj+(n&(bW^eh)^eh))-680876936, ei) + n
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ek = 12
	U = base.I32_rotl(ef+eh+((n^bW)&T^bW)-389564586, ek) + T
	el = 17
	V = base.I32_rotl(bW+ej+(U&(T^n)^n)+606105819, el) + U
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	en = 22
	W = base.I32_rotl(n+em+((T^U)&V^T)-1044525330, en) + V
	X = base.I32_rotl(d9+T+((V^U)&W^U)-176418897, ei) + W
	eo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = base.I32_rotl(U+eg+((W^V)&X^V)+1200080426, ek) + X
	Z = base.I32_rotl(eo+V+(Y&(W^X)^W)-1473231341, el) + Y
	ep = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = base.I32_rotl(ep+W+((Y^X)&Z^X)-45705983, en) + Z
	ab = base.I32_rotl(ea+X+((Z^Y)&aa^Y)+1770035416, ei) + aa
	eq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ac = base.I32_rotl(Y+ed+((aa^Z)&ab^Z)-1958414417, ek) + ab
	ad = base.I32_rotl(eq+Z+(ac&(aa^ab)^aa)-42063, el) + ac
	er = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = base.I32_rotl(er+aa+((ac^ab)&ad^ab)-1990404162, en) + ad
	bY = base.I32_rotl(eb+ab+((ad^ac)&bX^ac)+1804603682, ei) + bX
	es = *(*int32)(unsafe.Add(a, uint32(c)+60))
	et = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ae = base.I32_rotl(ac+ee+((bX^ad)&bY^ad)-40341101, ek) + bY
	d = -1
	gk = ae ^ d
	af = base.I32_rotl(et+ad+(ae&bY|bX&gk)-1502002290, el) + ae
	gl = af ^ d
	bZ = base.I32_rotl(es+bX+(af&ae|bY&gl)+1236535329, en) + af
	eu = 5
	ag = base.I32_rotl(ef+bY+(bZ&ae|af&gk)-165796510, eu) + bZ
	ev = 9
	ah = base.I32_rotl(ae+eo+(af&ag|bZ&gl)-1069501632, ev) + ag
	ew = 14
	ai = base.I32_rotl(af+er+((ah^ag)&bZ^ag)+643717713, ew) + ah
	ex = 20
	aj = base.I32_rotl(bZ+ec+((ai^ah)&ag^ah)-373897302, ex) + ai
	ak = base.I32_rotl(eg+ag+((aj^ai)&ah^ai)-701558691, eu) + aj
	al = base.I32_rotl(ah+eq+((aj^ak)&ai^aj)+38016083, ev) + ak
	am = base.I32_rotl(ai+es+((al^ak)&aj^ak)-660478335, ew) + al
	an = base.I32_rotl(aj+d9+((am^al)&ak^al)-405537848, ex) + am
	ao = base.I32_rotl(ed+ak+((an^am)&al^am)+568446438, eu) + an
	ap = base.I32_rotl(al+et+((an^ao)&am^an)-1019803690, ev) + ao
	aq = base.I32_rotl(am+em+((ap^ao)&an^ao)-187363961, ew) + ap
	ar = base.I32_rotl(an+ea+((aq^ap)&ao^ap)+1163531501, ex) + aq
	as = base.I32_rotl(ee+ao+((ar^aq)&ap^aq)-1444681467, eu) + ar
	at = base.I32_rotl(ap+ej+((ar^as)&aq^ar)-51403784, ev) + as
	ey = base.I32_rotl(aq+ep+((at^as)&ar^as)+1735328473, ew) + at
	ez = base.I32_rotl(ar+eb+((ey^at)&as^at)-1926607734, ex) + ey
	gm = ez ^ ey
	eA = 4
	b0 = base.I32_rotl(eg+as+(gm^at)-378558, eA) + ez
	eB = 11
	b1 = base.I32_rotl(at+ea+(b0^gm)-2022574463, eB) + b0
	eC = 16
	b2 = base.I32_rotl(ey+er+(b1^(b0^ez))+1839030562, eC) + b1
	eD = 23
	b3 = base.I32_rotl(ez+et+(b1^b0^b2)-35309556, eD) + b2
	b4 = base.I32_rotl(ef+b0+(b2^b1^b3)-1530992060, eA) + b3
	b5 = base.I32_rotl(b1+d9+(b3^b2^b4)+1272893353, eB) + b4
	b6 = base.I32_rotl(b2+ep+(b5^(b3^b4))-155497632, eC) + b5
	b7 = base.I32_rotl(b3+eq+(b5^b4^b6)-1094730640, eD) + b6
	b8 = base.I32_rotl(ee+b4+(b6^b5^b7)+681279174, eA) + b7
	b9 = base.I32_rotl(b5+ec+(b7^b6^b8)-358537222, eB) + b8
	ca = base.I32_rotl(b6+em+(b9^(b7^b8))-722521979, eC) + b9
	cb = base.I32_rotl(b7+eo+(b9^b8^ca)+76029189, eD) + ca
	cc = base.I32_rotl(ed+b8+(ca^b9^cb)-640364487, eA) + cb
	cd = base.I32_rotl(b9+eb+(cb^ca^cc)-421815835, eB) + cc
	ce = base.I32_rotl(ca+es+(cb^cc^cd)+530742520, eC) + cd
	cf = base.I32_rotl(cb+ej+(cd^cc^ce)-995338651, eD) + ce
	eE = 6
	cg = base.I32_rotl(ec+cc+(cf|(cd^d)^ce)-198630844, eE) + cf
	eF = 10
	ch = base.I32_rotl(cd+ep+(cg|(ce^d)^cf)+1126891415, eF) + cg
	eG = 15
	ci = base.I32_rotl(ce+et+(ch|(cf^d)^cg)-1416354905, eG) + ch
	eH = 21
	cj = base.I32_rotl(cf+eg+(ci|(cg^d)^ch)-57434055, eH) + ci
	ck = base.I32_rotl(eb+cg+(cj|(ch^d)^ci)+1700485571, eE) + cj
	cl = base.I32_rotl(ch+em+(ck|(ci^d)^cj)-1894986606, eF) + ck
	cm = base.I32_rotl(ci+eq+(cl|(cj^d)^ck)-1051523, eG) + cl
	cn = base.I32_rotl(cj+ef+(cm|(ck^d)^cl)-2054922799, eH) + cm
	co = base.I32_rotl(ea+ck+(cn|(cl^d)^cm)+1873313359, eE) + cn
	cp = base.I32_rotl(cl+es+(co|(cm^d)^cn)-30611744, eF) + co
	cq = base.I32_rotl(cm+eo+(cp|(cn^d)^co)-1560198380, eG) + cp
	cr = base.I32_rotl(cn+ee+(cq|(co^d)^cp)+1309151649, eH) + cq
	cs = base.I32_rotl(d9+co+(cr|(cp^d)^cq)-145523070, eE) + cr
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs + gj
	eI = base.I32_rotl(cp+er+(cs|(cq^d)^cr)-1120210379, eF) + cs
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eh + eI
	fY = base.I32_rotl(cq+ej+(eI|(cr^d)^cs)+718787259, eG) + eI
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bW + fY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fY + n + base.I32_rotl(cr+ed+(fY|(cs^d)^eI)-343485551, eH)
	gn = -64
	gp = c - gn
	fZ = gi + gn
	if 63 < uint32(fZ) {
		c = gp
		gi = fZ
		goto w
	}
	gq = gp
	eJ = fZ
	goto h
i:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gJ + 1
	goto j
k:
	gs = 8
	gH = k + gs
	f6 = gs
	goto r
l:
	au = 8
	goto m
n:
	base.MemoryCopy(m, ct+i, k+8, au)
	goto o
p:
	f = gy
	gz = f2
x:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fn = *(*int32)(unsafe.Add(a, uint32(f)))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fp = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ft = 7
	aW = base.I32_rotl(fn+(gA+(p&(c1^fs)^fs))-680876936, ft) + p
	fu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fv = 12
	aX = base.I32_rotl(fq+fs+((p^c1)&aW^c1)-389564586, fv) + aW
	fw = 17
	aY = base.I32_rotl(c1+fu+(aX&(aW^p)^p)+606105819, fw) + aX
	fx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fy = 22
	aZ = base.I32_rotl(p+fx+((aW^aX)&aY^aW)-1044525330, fy) + aY
	a0 = base.I32_rotl(fk+aW+((aY^aX)&aZ^aX)-176418897, ft) + aZ
	fz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a1 = base.I32_rotl(aX+fr+((aZ^aY)&a0^aY)+1200080426, fv) + a0
	a2 = base.I32_rotl(fz+aY+(a1&(aZ^a0)^aZ)-1473231341, fw) + a1
	fA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a3 = base.I32_rotl(fA+aZ+((a1^a0)&a2^a0)-45705983, fy) + a2
	a4 = base.I32_rotl(fl+a0+((a2^a1)&a3^a1)+1770035416, ft) + a3
	fB = *(*int32)(unsafe.Add(a, uint32(f)+40))
	a5 = base.I32_rotl(a1+fo+((a3^a2)&a4^a2)-1958414417, fv) + a4
	a6 = base.I32_rotl(fB+a2+(a5&(a3^a4)^a3)-42063, fw) + a5
	fC = *(*int32)(unsafe.Add(a, uint32(f)+44))
	c2 = base.I32_rotl(fC+a3+((a5^a4)&a6^a4)-1990404162, fy) + a6
	c3 = base.I32_rotl(fm+a4+((a6^a5)&c2^a5)+1804603682, ft) + c2
	fD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+56))
	a7 = base.I32_rotl(a5+fp+((c2^a6)&c3^a6)-40341101, fv) + c3
	g = -1
	gB = a7 ^ g
	a8 = base.I32_rotl(fE+a6+(a7&c3|c2&gB)-1502002290, fw) + a7
	gC = a8 ^ g
	c4 = base.I32_rotl(fD+c2+(a8&a7|c3&gC)+1236535329, fy) + a8
	fF = 5
	a9 = base.I32_rotl(fq+c3+(c4&a7|a8&gB)-165796510, fF) + c4
	fG = 9
	ba = base.I32_rotl(a7+fz+(a8&a9|c4&gC)-1069501632, fG) + a9
	fH = 14
	bb = base.I32_rotl(a8+fC+((ba^a9)&c4^a9)+643717713, fH) + ba
	fI = 20
	bc = base.I32_rotl(c4+fn+((bb^ba)&a9^ba)-373897302, fI) + bb
	bd = base.I32_rotl(fr+a9+((bc^bb)&ba^bb)-701558691, fF) + bc
	be = base.I32_rotl(ba+fB+((bc^bd)&bb^bc)+38016083, fG) + bd
	bf = base.I32_rotl(bb+fD+((be^bd)&bc^bd)-660478335, fH) + be
	bg = base.I32_rotl(bc+fk+((bf^be)&bd^be)-405537848, fI) + bf
	bh = base.I32_rotl(fo+bd+((bg^bf)&be^bf)+568446438, fF) + bg
	bi = base.I32_rotl(be+fE+((bg^bh)&bf^bg)-1019803690, fG) + bh
	bj = base.I32_rotl(bf+fx+((bi^bh)&bg^bh)-187363961, fH) + bi
	bk = base.I32_rotl(bg+fl+((bj^bi)&bh^bi)+1163531501, fI) + bj
	bl = base.I32_rotl(fp+bh+((bk^bj)&bi^bj)-1444681467, fF) + bk
	bm = base.I32_rotl(bi+fu+((bk^bl)&bj^bk)-51403784, fG) + bl
	fJ = base.I32_rotl(bj+fA+((bm^bl)&bk^bl)+1735328473, fH) + bm
	fK = base.I32_rotl(bk+fm+((fJ^bm)&bl^bm)-1926607734, fI) + fJ
	gD = fK ^ fJ
	fL = 4
	c5 = base.I32_rotl(fr+bl+(gD^bm)-378558, fL) + fK
	fM = 11
	c6 = base.I32_rotl(bm+fl+(c5^gD)-2022574463, fM) + c5
	fN = 16
	c7 = base.I32_rotl(fJ+fC+(c6^(c5^fK))+1839030562, fN) + c6
	fO = 23
	c8 = base.I32_rotl(fK+fE+(c6^c5^c7)-35309556, fO) + c7
	c9 = base.I32_rotl(fq+c5+(c7^c6^c8)-1530992060, fL) + c8
	da = base.I32_rotl(c6+fk+(c8^c7^c9)+1272893353, fM) + c9
	db = base.I32_rotl(c7+fA+(da^(c8^c9))-155497632, fN) + da
	dc = base.I32_rotl(c8+fB+(da^c9^db)-1094730640, fO) + db
	dd = base.I32_rotl(fp+c9+(db^da^dc)+681279174, fL) + dc
	de = base.I32_rotl(da+fn+(dc^db^dd)-358537222, fM) + dd
	df = base.I32_rotl(db+fx+(de^(dc^dd))-722521979, fN) + de
	dg = base.I32_rotl(dc+fz+(de^dd^df)+76029189, fO) + df
	dh = base.I32_rotl(fo+dd+(df^de^dg)-640364487, fL) + dg
	di = base.I32_rotl(de+fm+(dg^df^dh)-421815835, fM) + dh
	dj = base.I32_rotl(df+fD+(dg^dh^di)+530742520, fN) + di
	dk = base.I32_rotl(dg+fu+(di^dh^dj)-995338651, fO) + dj
	fP = 6
	dl = base.I32_rotl(fn+dh+(dk|(di^g)^dj)-198630844, fP) + dk
	fQ = 10
	dm = base.I32_rotl(di+fA+(dl|(dj^g)^dk)+1126891415, fQ) + dl
	fR = 15
	dn = base.I32_rotl(dj+fE+(dm|(dk^g)^dl)-1416354905, fR) + dm
	fS = 21
	do = base.I32_rotl(dk+fr+(dn|(dl^g)^dm)-57434055, fS) + dn
	dp = base.I32_rotl(fm+dl+(do|(dm^g)^dn)+1700485571, fP) + do
	dq = base.I32_rotl(dm+fx+(dp|(dn^g)^do)-1894986606, fQ) + dp
	dr = base.I32_rotl(dn+fB+(dq|(do^g)^dp)-1051523, fR) + dq
	ds = base.I32_rotl(do+fq+(dr|(dp^g)^dq)-2054922799, fS) + dr
	dt = base.I32_rotl(fl+dp+(ds|(dq^g)^dr)+1873313359, fP) + ds
	du = base.I32_rotl(dq+fD+(dt|(dr^g)^ds)-30611744, fQ) + dt
	dv = base.I32_rotl(dr+fz+(du|(ds^g)^dt)-1560198380, fR) + du
	dw = base.I32_rotl(ds+fp+(dv|(dt^g)^du)+1309151649, fS) + dv
	dx = base.I32_rotl(fk+dt+(dw|(du^g)^dv)-145523070, fP) + dw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dx + gA
	fT = base.I32_rotl(du+fC+(dx|(dv^g)^dw)-1120210379, fQ) + dx
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fs + fT
	f3 = base.I32_rotl(dv+fu+(fT|(dw^g)^dx)+718787259, fR) + fT
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c1 + f3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f3 + p + base.I32_rotl(dw+fo+(f3|(dx^g)^fT)-343485551, fS)
	gE = -64
	gF = f - gE
	f4 = gz + gE
	if 63 < uint32(f4) {
		f = gF
		gz = f4
		goto x
	}
	gG = gF
	f5 = f4
	goto q
}
func Fn690(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, al, am, an, ao, ap, l, aq, ar, as, at, au, A, Q, R, S int32
	var e, av, aw, ax, ay, az, aA, aB, g, aC, aD, B, aE, aF, n, o int32
	var c, h, aG, T, U, aH, aI, C, aJ, D, aK, V, aL, W, aM, X int32
	var E, i, aN, Y, F, G, aO, d, aP, Z, aQ, aR, f, aS, p, H int32
	var aa, q, ab, aT, K, L, N, I, J, aU, aV, aW, ac, j, r, s int32
	var t, aX, ad, O, ae, af, aY, aZ, ag, P, ah, ai, a0, a1, a2, a3 int32
	var a4, aj, ak, u, v, w, x, y, a5, a6, a7, a8, a9, ba, z, bb int32
	var bc, bd int32
	_ = a1
	k = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	A = l0
	Q = k
	R = k
	S = k
	e = k
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	g = k
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	n = A
	o = Q
	c = R
	h = S
h:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(g == T) != 0 {
		goto i
	}
j:
	aI = m.G1
	if aI != 0 {
		goto k
	}
	C = base.B2i32(n&-3 == 0)
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	D = C
n:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
p:
	W = D
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	E = W
	i = o
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	F = E
	G = h
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	d = G
w:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	f = i
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	q = f
	ab = d
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	N = F
	I = ab
	J = e
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ac = q
E:
	j = N
	r = ac
	s = I
	t = J
b:
	aX = m.G1
	if aX == 0 {
		goto F
	}
G:
	ad = j
	O = r
	ae = s
	af = t
H:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = ag
	ah = base.B2i32(ag == 0)
J:
	if ah != 0 {
		goto K
	}
	ai = 1
L:
	if ai != 0 {
		goto M
	}
N:
	a3 = m.G1
	if a3 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	A = aq
	Q = au
	R = ar
	S = as
	e = at
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	m.StepsLeft = b
	return 0
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto f
g:
	aD = m.G0
	B = aD - 4160
	m.G0 = B
	base.MemoryFill(m, B+12, int32(0), int32(4148))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = aF
	o = B + 8
	c = B
	h = aE
	goto h
i:
	U = 0
	m.StepsLeft = b - 1
	Fn692(m, o, h, U, 2, n)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		u = n
		v = o
		w = h
		x = e
		y = U
		goto a
	}
	goto j
k:
	C = n
	goto l
m:
	if C != 0 {
		W = C
		goto q
	}
	D = c + 8
	goto n
o:
	m.StepsLeft = b - 1
	Fn5752(m, D)
	a = m.M
	b = m.StepsLeft
	V = 1
	aL = m.G1
	if aL == V {
		u = D
		v = o
		w = h
		x = e
		y = V
		goto a
	}
	goto p
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = base.B2i32(X == 0)
	i = X
	goto s
t:
	if E != 0 {
		ad = E
		O = i
		ae = h
		af = e
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = Y
	G = base.B2i32(Y == 0)
	goto u
v:
	if G != 0 {
		q = i
		ab = G
		goto A
	}
	d = c - -64
	goto w
x:
	Z = 1
	m.StepsLeft = b - 1
	aQ = Fn8174(m, d, Z, i, F)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == Z {
		u = F
		v = i
		w = d
		x = e
		y = 2
		goto a
	}
	f = aQ
	goto y
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(p) <= uint32(f) {
		j = 0
		r = f
		s = d
		t = p
		goto b
	}
	H = p - f
	if H == 0 {
		j = H
		r = f
		s = d
		t = p
		goto b
	}
	aa = f + d
	base.MemoryCopy(m, d, aa, H)
	j = H
	r = aa
	s = d
	t = p
	goto b
B:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == K {
		j = K
		r = q
		s = L
		t = e
		goto b
	}
	N = K
	I = L
	J = c - -64
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn5919(m, I, J, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		u = N
		v = q
		w = I
		x = J
		y = 3
		goto a
	}
	ac = aV
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	goto G
I:
	P = ad
	ah = O
	goto J
K:
	ai = aY
	goto L
M:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	goto N
P:
	m.StepsLeft = b - 1
	a1 = Fn8165(m, P)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		u = P
		v = O
		w = ae
		x = af
		y = 4
		goto a
	}
	goto Q
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 4160
	if aj != 0 {
		goto R
	}
	ak = a4
S:
	m.StepsLeft = b
	return ak
R:
	ak = aj
	goto S
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	at = Fn4221(m, p, 19, 36)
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
	aB = Fn4221(m, r, 21, 32)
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
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, aJ, aK, d, f, v int32
	var aa, w, ab, aL, aM, aN, aO, aP, aQ, aR, i, aS, aT, ac, aU, g int32
	var l, aV, ad, aW, ae, I, aX, aY, aZ, a0, a1, af, a2, a3, J, K int32
	var a4, a5, a6, a7, a8, a9, ba, L, bb, ag, bc, bd, N, be, bf, ah int32
	var bg, j, bh, ai, aj, bi, bj, bk, bl, bm, bn, ak, bo, bp, bq, al int32
	var br, x, bs, y, bt, z, bu, bv, am, bw, A, bx, by, an, B, O int32
	var P, bz, bA, bB, ao, bC, c, e, ap, C, bD, aq, bE, bF, bG, ar int32
	var bH, bI, as, Q, R, S, bJ, D, T, E, n, bK, at, bL, bM, bN int32
	var bO, bP, F, bQ, bR, bS, bT, G, U, V, au, bU, bV, bW, bX, bY int32
	var bZ, b0, av, b1, b2, W, b3, aw, b4, b5, ax, b6, b7, b8, b9, ca int32
	var cb, cc, H, cd, ce, cf, ay, cg, X, ch, ci, cj, Y, Z, ck, az int32
	var cl, cm, cn, co, cp, cq, o, p, q, r, s, t, cr, cs, ct, cu int32
	var cv, cw, k, cx, cy, cz int32
	_ = cl
	u = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	d = l0
	f = l1
	v = l2
	aa = u
	w = u
	ab = u
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	i = u
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	g = aa
	l = ab
l:
	aV = m.G1
	if g != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
	y = v
p:
	bt = m.G1
	if bt != 0 {
		goto q
	}
	z = 0
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	A = g
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	an = y
v:
	B = an
	O = A
	P = z
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ao = d
y:
	bC = m.G1
	if bC == 0 {
		goto b
	}
	c = ao
	e = B
	ap = O
	C = P
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	D = f
	T = e
	E = ap
	n = C
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	X = D
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	Y = X
	Z = T
F:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
b:
	cq = m.G1
	if cq == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aF
	f = aK
	v = aG
	aa = aH
	w = aI
	ab = aJ
	goto h
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = t
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	m.StepsLeft = b
	return
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	i = aR
	goto j
k:
	aT = m.G0
	ac = aT - 16
	m.G0 = ac
	aU = *(*int32)(unsafe.Add(a, uint32(d)+136))
	g = aU
	l = ac
	goto l
m:
	ad = aV
	goto n
o:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(i == ae) != 0 {
		goto L
	}
	x = v
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	y = x
	goto p
L:
	I = 0
	aX = m.G1
	if aX == 2 {
		goto O
	}
	J = I
	K = I
P:
	a4 = m.G1
	if a4 == 2 {
		goto Q
	}
	L = I
R:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(L == ag) != 0 {
		goto S
	}
	N = K
T:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(L == 1) != 0 {
		goto U
	}
	j = J
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	br = m.G1
	if br == 1 {
		o = d
		p = f
		q = v
		r = g
		s = w
		t = 0
		goto a
	}
	x = al
	goto M
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	J = a2
	K = a3
	goto P
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aj
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	al = 0
	goto c
Q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	L = ba
	goto R
S:
	m.StepsLeft = b - 1
	bc = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ai = K
		aj = 0
		goto d
	}
	N = bc
	goto T
U:
	m.StepsLeft = b - 1
	bf = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bg = m.G1
	if bg == ah {
		ai = N
		aj = ah
		goto d
	}
	j = bf
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(j))) = 770
	al = j
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = x
	B = x
	O = g
	P = w
	goto w
q:
	z = w
	goto r
s:
	m.StepsLeft = b - 1
	bv = Fn5818(m, g, f, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bw = m.G1
	if bw == am {
		o = d
		p = f
		q = y
		r = g
		s = z
		t = am
		goto a
	}
	A = bv
	goto t
u:
	if A != 0 {
		c = d
		e = y
		ap = A
		C = z
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+136))
	an = by
	goto v
x:
	m.StepsLeft = b - 1
	bA = Fn5821(m, B, f, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = d
		p = f
		q = B
		r = O
		s = P
		t = 2
		goto a
	}
	ao = bA
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != bE {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bF != aq {
		Q = e
		R = 0
		S = C
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar + bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as + ar
	Q = as
	R = bG
	S = bI
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	D = bJ
	T = Q
	E = R
	n = S
	goto B
X:
	Q = e
	R = 0
	S = C
	goto e
C:
	at = 0
	bL = m.G1
	if bL == 2 {
		goto Y
	}
	G = 16860072
	U = 19
	V = D
	au = at
Z:
	bU = m.G1
	if bU == 2 {
		goto aa
	}
	av = at
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	W = au
ad:
	b3 = m.G1
	aw = 0
	if base.B2i32(b3 == aw)|base.B2i32(av == aw) != 0 {
		goto ae
	}
	ax = G
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cg = m.G1
	if cg == 1 {
		o = c
		p = D
		q = T
		r = E
		s = n
		t = 3
		goto a
	}
	X = ay
	goto D
Y:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bQ
	U = bR
	V = bS
	au = bT
	goto Z
ah:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = W
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	ay = 0
	goto f
aa:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	av = b0
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	W = b2
	goto ad
ae:
	m.StepsLeft = b - 1
	b4 = Fn5881(m, W, G, U, V)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ah
	}
	ax = b4
	goto af
ag:
	ay = ax
	goto f
E:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = cj
	Z = ci
	goto F
G:
	az = 1
	m.StepsLeft = b - 1
	cl = Fn6978(m, Z, Y, az, l)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == az {
		o = c
		p = Y
		q = Z
		r = E
		s = n
		t = 4
		goto a
	}
	goto H
I:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	cp = co | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(cp)
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	goto b
J:
	m.G0 = l + 16
	goto K
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aE
	bD = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bE = Fn6941(m, bD)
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
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aF
	bH = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn6958(m, bH)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto aa
	}
	aH = 0
ab:
	m.G0 = ac + 16
	m.StepsLeft = b - 1
	bK = Fn6298(m, aH)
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
	b5 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ai = b5
	goto ah
ai:
	m.StepsLeft = b - 1
	b7 = Fn2194(m, T, ae, af, ag, ah, ai)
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
	cn = Fn1067(m, e, f, o, g)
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
	Fn5918(m, c)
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
	cM = Fn2373(m, c, 17279996)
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
	Fn2455(m, c)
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
	cW = *(*int32)(unsafe.Add(a, _consts[11]))
	U = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16834645, 0)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 16847198, 0)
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
	dg = Fn1068(m, z, V)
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
	dk = Fn7129(m, H)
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
	Fn5918(m, d)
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
	dI = Fn2373(m, d, 17279996)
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
	Fn2455(m, d)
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
	dS = *(*int32)(unsafe.Add(a, _consts[11]))
	W = dS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16834645, 0)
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
	dX = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = dX
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16847198, 0)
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
	ec = Fn1068(m, I, X)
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
	eh = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = eh
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, aA, 16858887, 0)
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
func Fn1305(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, at, au, av, aw, ax, x, ay, az, aA, aB, c, q, X, r, aC int32
	var aD, aE, aF, aG, aH, aI, f, aJ, i, aK, aL, Y, Z, K, y, z int32
	var aM, A, L, N, aN, aa, aO, aP, ab, aQ, ac, aR, O, ad, d, B int32
	var s, g, aS, aT, aU, e, h, aV, ae, aW, aX, aY, C, aZ, P, a0 int32
	var a1, a2, a3, a4, D, a5, a6, a7, a8, Q, E, af, ag, a9, ba, bb int32
	var bc, bd, be, bf, ah, bg, bh, R, ai, S, T, bi, aj, ak, bj, bk int32
	var al, bl, bm, bn, bo, bp, bq, br, F, bs, bt, bu, am, bv, G, bw int32
	var bx, by, H, bz, an, bA, bB, ao, U, I, V, bC, j, t, u, v int32
	var bD, bE, bF, ap, aq, ar, as, bG, bH, W, bI, bJ, bK, k, l, n int32
	var o, p, bL, bM, bN, bO, bP, bQ, J, bR, bS, bT int32
	w = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	c = l0
	q = w
	X = w
	r = w
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	f = w
h:
	aJ = m.G1
	if aJ != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	K = q
	y = i
	z = r
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	N = K
n:
	aN = m.G1
	aa = 0
	if base.B2i32(aN == aa)|base.B2i32(f == aa) != 0 {
		goto o
	}
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	ab = N
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	d = c
	B = ab
	s = y
	g = z
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	e = B
	h = s
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	C = d
z:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	G = C
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	H = G
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	ao = H
F:
	U = ao
	I = e
	V = h
c:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	j = U
	t = I
	u = V
	v = g
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	ap = j
	aq = t
	ar = u
	as = v
K:
	bG = m.G1
	if bG == 0 {
		goto L
	}
	W = ap
M:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = ay
	q = aB
	X = aA
	r = az
	goto f
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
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
	i = X
	goto j
k:
	if i != 0 {
		j = c
		t = q
		u = i
		v = r
		goto b
	}
	if c&3 != 0 {
		j = c
		t = q
		u = i
		v = r
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 != 12 {
		j = c
		t = q
		u = i
		v = r
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	K = Z
	y = Z
	z = Y
	goto l
m:
	A = K
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17887312 {
		ab = A
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if L != 0 {
		A = L
		goto Q
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, y, 17887312)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		k = c
		l = N
		n = y
		o = z
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = c + 20
	if z&1 == 0 {
		goto R
	}
	O = ac
S:
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	d = O
	B = 2
	s = base.B2i32(ad&1 == 0)
	g = ad
	goto t
R:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	O = aR
	goto S
u:
	if s != 0 {
		U = d
		I = B
		V = s
		goto c
	}
	if g&64 != 0 {
		ap = d
		aq = B
		ar = s
		as = g
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+80))
	e = aU
	h = aT
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aW = m.G1
	if aW == ae {
		k = d
		l = e
		n = h
		o = g
		p = ae
		goto a
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 2
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	C = aY
	goto z
A:
	P = 0
	a0 = m.G1
	if a0 == 2 {
		goto T
	}
	Q = e
	E = C
	af = P
	ag = P
U:
	a9 = m.G1
	if a9 == 2 {
		goto V
	}
	ah = P
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	S = af
	T = ag
Y:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ah == aj) != 0 {
		goto Z
	}
	al = E
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		k = C
		l = e
		n = h
		o = g
		p = 2
		goto a
	}
	G = am
	goto B
T:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Q = a5
	E = a6
	af = a8
	ag = a7
	goto U
ac:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	am = 0
	goto d
V:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ah = bf
	goto W
X:
	bh = m.G0
	R = bh - 16
	m.G0 = R
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ai
	S = ai
	T = R
	goto Y
Z:
	ak = 0
	m.StepsLeft = b - 1
	bj = Fn6988(m, S, Q, E, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto ac
	}
	al = bj
	goto aa
ab:
	m.G0 = T + 16
	am = al
	goto d
C:
	bx = base.B2i32(G == 0)
	if G == 0 {
		U = bx
		I = e
		V = h
		goto c
	}
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	H = by
	goto D
E:
	an = 0
	m.StepsLeft = b - 1
	bA = Fn6978(m, e, H, an, an)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		k = H
		l = e
		n = h
		o = g
		p = 3
		goto a
	}
	ao = bA
	goto F
G:
	m.StepsLeft = b
	return I
H:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16861593)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = j
		l = t
		n = u
		o = v
		p = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bH = *(*int32)(unsafe.Add(a, _consts[14]))
	W = bH
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = W
		l = aq
		n = ar
		o = as
		p = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1446(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, L, N, O, P, Q, j, R, S, T, U, b, e, x, y, V int32
	var W, X, Y, Z, aa, ab, g, ac, ad, z, k, f, ae, af, A, l int32
	var n, B, C, ag, D, ah, ai, aj, E, d, ak, F, al, u, G, am int32
	var an, H, ao, ap, o, I, h, aq, J, ar, as, v, at, au, p, av int32
	var aw, ax, K, w, ay, az, aA, aB, q, r, s, aC, aD, aE, aF, aG int32
	var aH, t, aI, aJ, aK int32
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	b = l0
	e = l1
	x = i
	y = i
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	g = i
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	k = x
	f = y
i:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto j
	}
	if k != 0 {
		h = k
		goto b
	}
	A = b & 3
	if A != 0 {
		h = A
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&2048 != 0 {
		h = l
		goto b
	}
	n = l
	B = base.B2i32(l&16415 != 16389)
k:
	if B != 0 {
		goto l
	}
	C = 1
m:
	if C != 0 {
		goto n
	}
	d = n
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	h = d
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	v = h
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	p = b
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	K = p
	w = v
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
D:
	aB = m.G1
	if aB == 0 {
		goto E
	}
	m.StepsLeft = c
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = R
	e = S
	x = T
	y = U
	goto e
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = s
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	m.StepsLeft = c
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = ab
	goto g
h:
	ad = m.G0
	z = ad - 16
	m.G0 = z
	k = base.B2i32(b == 0)
	f = z
	goto i
j:
	n = k
	B = i
	goto k
l:
	C = ae
	goto m
n:
	ag = m.G1
	D = 0
	if base.B2i32(ag == D)|base.B2i32(g == D) != 0 {
		goto F
	}
G:
	ai = m.G1
	if ai != 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	E = aj
I:
	d = E
	goto o
F:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = b
		r = n
		s = 0
		goto a
	}
	goto G
H:
	E = n
	goto I
p:
	if d&4096 != 0 {
		v = d
		goto t
	}
	if d&8192 != 0 {
		goto J
	}
	if d&16777216 != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+16)))
	o = ap
c:
	if o < e {
		K = b
		w = o
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&8192 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
M:
	m.G0 = f + 16
	m.StepsLeft = c
	return
J:
	if d&31 == 26 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+8)))
	u = al
O:
	G = 66584576
	if u&G != G {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am+16))))
	H = an - 12
Q:
	o = int32(uint32(H) >> 2)
	goto c
N:
	if d&131072 != 0 {
		goto R
	}
	F = 1610612736
S:
	u = F
	goto O
R:
	F = 1879048193
	goto S
P:
	H = int32(uint32(u)>>17) & 508
	goto Q
K:
	ao = *(*int32)(unsafe.Add(a, uint32(b+12)))
	o = ao
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = I&-4161537 | e<<15
	goto M
q:
	m.StepsLeft = c - 1
	Fn2455(m, b)
	a = m.M
	c = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		q = b
		r = h
		s = J
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	p = au
	goto v
w:
	m.StepsLeft = c - 1
	Fn2345(m, p, 16951547, 0)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		q = p
		r = v
		s = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto B
C:
	m.StepsLeft = c - 1
	Fn2365(m, 16874817, f)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		q = K
		r = w
		s = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, c, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, o, k, O, P, Q, R, S, T, U, V, aC, aD, aE, aF, aG int32
	var aH, aI, l, aJ, C, W, X, Y, Z, p, D, h, aa, ab, f, i int32
	var q, r, aK, ac, E, F, aL, G, aM, H, I, n, s, aN, aO, ad int32
	var J, ae, aP, aQ, af, K, aR, ag, aS, aT, L, aU, t, aV, ah, aW int32
	var aX, j, u, v, aY, aZ, g, a0, a1, a2, N, a3, w, a4, x, a5 int32
	var ai, a6, a7, a8, aj, ak, al, am, a9, y, z, A, B, ba, bb, bc int32
	var bd, be, bf, d, bg, bh, bi int32
	e = 0
	an = m.G1
	if an == 2 {
		goto c
	}
	o = l0
	k = l1
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	l = e
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	W = Q
	X = R
	Y = S
	Z = T
	p = U
	D = V
h:
	h = o
	aa = O
	ab = P
	f = W
	i = X
	q = Y
	r = Z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto j
	}
	E = aa
	F = ab
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	n = E
	s = F
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	K = h
o:
	aR = m.G1
	ag = 0
	if base.B2i32(aR == ag)|base.B2i32(l == ag) != 0 {
		goto p
	}
	L = K
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	t = L
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	j = t
	u = n
	v = s
b:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	g = u
x:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	N = v
z:
	a3 = m.G1
	if a3 != 0 {
		goto A
	}
	w = base.B2i32(N == 0)
B:
	a4 = m.G1
	if a4 == 0 {
		goto C
	}
	x = w
D:
	a5 = m.G1
	if x != 0 {
		goto E
	}
	ai = 1
F:
	if ai != 0 {
		goto G
	}
H:
	a8 = m.G1
	if a8 != 0 {
		goto I
	}
	aj = f + 1
J:
	ak = x
	al = aj
	am = r
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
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
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = as
	k = aB
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	T = ay
	U = az
	V = aA
	goto d
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 40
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
	l = aI
	goto f
g:
	C = 0
	W = C
	X = C
	Y = C
	Z = k
	p = o + 12
	D = o + 20
	goto h
j:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ac & 8192
	F = ac
	goto k
l:
	if E == 0 {
		goto M
	}
	H = int32(uint32(F)>>15) & 127
	if uint32(i) < uint32(H) {
		j = h
		u = p
		v = H
		goto b
	}
	I = H
N:
	n = base.B2i32(I != f)
	s = I
	goto m
M:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G <= i {
		I = G
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	j = h
	u = aM
	v = G
	goto b
n:
	if n != 0 {
		t = h
		goto s
	}
	aO = m.G0
	ad = 16
	J = aO - ad
	m.G0 = J
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aQ = Fn6941(m, aP)
	a = m.M
	b = m.StepsLeft
	m.G0 = J + ad
	af = base.B2i32(aQ != 0)
	if af != 0 {
		K = af
		goto o
	}
	m.StepsLeft = b
	return 2
p:
	m.StepsLeft = b - 1
	aS = Fn7129(m, k)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		y = K
		z = n
		A = s
		B = 0
		goto a
	}
	L = aS
	goto q
r:
	m.StepsLeft = b
	return L
t:
	m.StepsLeft = b - 1
	Fn1473(m, t, f)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aW = m.G1
	if aW == ah {
		y = t
		z = n
		A = s
		B = ah
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return r
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(u+q)))
	g = aZ
	goto x
y:
	m.StepsLeft = b - 1
	a1 = Fn1474(m, g, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		y = j
		z = g
		A = v
		B = 2
		goto a
	}
	N = a1
	goto z
A:
	w = N
	goto B
C:
	if w != 0 {
		x = base.B2i32(f == i)
		goto D
	}
	ak = w
	al = f
	am = g
	goto K
E:
	ai = a5
	goto F
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 3) != 0 {
		goto O
	}
P:
	goto H
O:
	m.StepsLeft = b - 1
	Fn1426(m, j, f, g)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = j
		z = g
		A = x
		B = 3
		goto a
	}
	goto P
I:
	aj = f
	goto J
L:
	h = j
	aa = g
	ab = ak
	f = al
	i = i + 1
	q = q + 4
	r = am
	goto i
}
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5918(m, c)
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
	bg = Fn1433(m, c, ae)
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
	Fn5918(m, c)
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
	bJ = Fn4254(m, x)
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
	bN = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bP = Fn1440(m, u, N, K, L)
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
	Fn6954(m, O, 0, aG)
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
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	al = bW
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16849022, 0)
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
	cd = Fn1433(m, c, T)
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
	Fn2455(m, c)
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
func Fn1572(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aA, aB, aC, aD, aE, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, h, k, E, F, G, H, I, J, K, L, N, aQ, aR, aS int32
	var aT, aU, aV, aW, w, aX, O, P, p, l, x, Q, R, g, S, T int32
	var U, aY, V, W, X, Y, y, Z, aZ, a0, a1, aa, ab, a2, z, A int32
	var ac, ad, ae, af, n, ag, f, i, ah, a3, ai, B, j, a4, aj, a5 int32
	var a6, ak, al, am, C, q, a7, an, a8, a9, D, ba, r, o, bb, bc int32
	var s, t, u, bd, be, ao, bf, v, bg, ap, aq, ar, as, at, au, bh int32
	var av, aw, ax, ay, az, bi, bj, bk, bl, bm, bn, d, bo, bp, bq int32
	e = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	h = l0
	k = l1
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
	N = e
f:
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	w = e
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	P = G
	p = J
	l = K
	x = N
j:
	Q = E
	R = F
	g = P
	S = H
	T = I
	U = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto l
	}
	ad = Q
	ae = R
	af = S
	n = T
m:
	ag = ad
	f = ae
	i = af
	ah = U
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	B = ag
	j = ah
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	C = B
	q = j
r:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(w == an) != 0 {
		goto s
	}
	D = C
t:
	ba = m.G1
	if ba == 0 {
		ar = D
		as = f
		at = i
		au = q
		goto u
	}
	r = D
	o = q
a:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	s = r
	t = f
	u = i
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	v = s
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	aq = v
A:
	ar = aq
	as = t
	at = u
	au = o
u:
	bh = m.G1
	if bh == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 44
	aE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aF
	k = aP
	E = aG
	F = aH
	G = aI
	H = aJ
	I = aL
	J = aM
	K = aK
	L = aN
	N = aO
	goto f
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = az
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 44
	m.StepsLeft = b
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	w = aW
	goto h
i:
	O = 12
	P = 0
	p = k + O
	l = h + O
	x = k + 20
	goto j
l:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = V & 8192
	if W == 0 {
		goto C
	}
	Y = int32(uint32(V)>>15) & 127
	if Y <= g {
		goto b
	}
	y = Y
D:
	Z = 2
	aZ = base.B2i32(y == 0)
	if y == 0 {
		z = aZ
		A = Z
		goto d
	}
	a0 = base.B2i32(g < 0)
	if g < 0 {
		z = a0
		A = Z
		goto d
	}
	if W != 0 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = a1
F:
	ab = aa + g<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	z = ab
	A = a2
d:
	ac = 0
	ad = z
	ae = ac
	af = ac
	n = A
	goto m
C:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if g < X {
		y = X
		goto D
	}
	goto b
E:
	aa = p
	goto F
o:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	B = ai & 8192
	j = ai
	goto p
q:
	if B == 0 {
		goto G
	}
	ak = base.B2i32(uint32(f) < uint32(int32(uint32(j)>>15)&127))
	if uint32(f) < uint32(int32(uint32(j)>>15)&127) {
		r = l
		o = ak
		goto a
	}
	al = l
	am = ak
H:
	C = al
	q = am
	goto r
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = base.B2i32(aj <= f)
	if aj <= f {
		al = a5
		am = j
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	r = a6
	o = j
	goto a
s:
	m.StepsLeft = b - 1
	a8 = Fn1428(m, h, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		av = C
		aw = f
		ax = i
		ay = q
		az = 0
		goto c
	}
	D = a8
	goto t
v:
	bc = *(*int32)(unsafe.Add(a, uint32(r+i)))
	s = bc
	t = f + 1
	u = i + 4
	goto w
x:
	m.StepsLeft = b - 1
	be = Fn1489(m, n, s)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bf = m.G1
	if bf == ao {
		av = s
		aw = t
		ax = u
		ay = o
		az = ao
		goto c
	}
	v = be
	goto y
z:
	ap = base.B2i32(v == 0)
	if v == 0 {
		ag = ap
		f = t
		i = u
		ah = o
		goto n
	}
	aq = ap
	goto A
B:
	Q = ar
	R = as
	g = g + 1
	S = at
	T = n
	U = au
	goto k
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, c, q, d, f, h, i, j, K, r, s, t, L, u, N, v int32
	var w, x, O, P, g, Q, R, e, y, z, S, T, A, B, ao, U int32
	var V, C, W, D, X, E, k, l, ap, F, aq, Y, ar, Z, as, aa int32
	var ab, n, ac, ad, o int32
	var G, ae, at, au, af, av, aw, ag, ah, H, ai, ax, ay, aj, p, ak int64
	var az, al, am, I, an int64
	J = 0
	if uint32(l3) <= uint32(l5) {
		goto e
	}
	c = l3
	q = l4
	d = l5
	f = l2
f:
	G = base.I64_extend_i32_u(l6)
	if d == 0 {
		p = G
		goto c
	}
	if d != 1 {
		goto g
	}
	L = J
	ai = G
h:
	u = L << 2
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(u+f))))
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(q+u))))
	aj = ax + (ai + ay)
	*(*uint32)(unsafe.Add(a, uint32(l0+u))) = uint32(aj)
	p = int64(uint64(aj) >> 32)
c:
	if uint32(d) < uint32(c) {
		goto i
	}
	g = d
	I = p
j:
	if uint32(g) < uint32(l1) {
		goto k
	}
	an = I
l:
	o = base.B2i32(an != 0)
a:
	m.StepsLeft = b
	return o
e:
	c = l5
	q = l2
	d = l3
	f = l4
	goto f
g:
	h = q
	i = l0
	j = f
	K = J
	ae = G
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	af = at + (ae + au)
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(af)
	r = 4
	av = int64(*(*uint32)(unsafe.Add(a, uint32(j+r))))
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(h+r))))
	ag = 32
	ah = av + (aw + int64(uint64(af)>>(uint(ag)%64)))
	*(*uint32)(unsafe.Add(a, uint32(i+r))) = uint32(ah)
	H = int64(uint64(ah) >> (uint(ag) % 64))
	s = 8
	t = K + 2
	if d&-2 != t {
		h = h + s
		i = i + s
		j = j + s
		K = t
		ae = H
		goto m
	}
	if d&1 == 0 {
		p = H
		goto c
	}
	L = t
	ai = H
	goto h
b:
	y = 0
	if base.B2i32(l0 == f)&base.B2i32(l1 == c) != 0 {
		o = y
		goto a
	}
	if uint32(e) < uint32(c) {
		goto n
	}
	n = e
o:
	if uint32(l1) <= uint32(n) {
		o = y
		goto a
	}
	ac = (l1 - n) << 2
	if ac == 0 {
		o = y
		goto a
	}
	ad = 0
	base.MemoryFill(m, l0+n<<2, ad, ac)
	m.StepsLeft = b
	return ad
i:
	N = d << 2
	v = f + N
	w = l0 + N
	x = d
	ak = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		e = x
		goto b
	}
	az = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	al = az + 1
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(al)
	O = 4
	am = int64(uint64(al) >> 32)
	P = x + 1
	if c != P {
		v = v + O
		w = w + O
		x = P
		ak = am
		goto p
	}
	g = c
	I = am
	goto j
k:
	if I == 0 {
		e = g
		goto b
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0+g<<2))) = Q
	R = g + Q
	if R != l1 {
		e = R
		goto b
	}
	an = 0
	goto l
n:
	z = (c - e) & 3
	if z != 0 {
		goto q
	}
	C = e
r:
	if uint32(e-c) <= 4294967292 {
		goto s
	}
d:
	n = c
	goto o
q:
	S = e << 2
	T = z
	A = f + S
	B = l0 + S
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	U = 4
	V = T - 1
	if V != 0 {
		T = V
		A = A + U
		B = B + U
		goto t
	}
	C = z + e
	goto r
s:
	W = C << 2
	D = l0
	X = c - C
	E = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = D + W
	l = W + E
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	F = 4
	aq = *(*int32)(unsafe.Add(a, uint32(l+F)))
	*(*int32)(unsafe.Add(a, uint32(k+F))) = aq
	Y = 8
	ar = *(*int32)(unsafe.Add(a, uint32(l+Y)))
	*(*int32)(unsafe.Add(a, uint32(k+Y))) = ar
	Z = 12
	as = *(*int32)(unsafe.Add(a, uint32(l+Z)))
	*(*int32)(unsafe.Add(a, uint32(k+Z))) = as
	aa = 16
	ab = X - F
	if ab != 0 {
		D = D + aa
		X = ab
		E = E + aa
		goto u
	}
	goto d
	goto d
}
func Fn1615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ag, ah, ai, aj, ak, l, al, am, an, ao, b, u, v, L, ap int32
	var aq, ar, as, at, au, av, n, aw, ax, N, O, h, ay, w, az, P int32
	var Q, R, d, o, x, p, aA, i, S, j, aB, T, U, V, y, q int32
	var W, aC, X, Y, z, Z, aa, r, k, aD, ab, ac, aE, aF, A, aG int32
	var B, C, aH, D, aI, aJ, E, aK, ad, ae, f, g, e, aL, af, F int32
	var G, aM, aN, aO, H, I, J, K, aP, aQ, aR, aS, aT, aU, s, aV int32
	var aW, aX int32
	t = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	b = l0
	u = l1
	v = l2
	L = t
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	n = t
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	O = t
	h = L
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	w = u
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	r = w
	k = v
n:
	aD = m.G1
	ab = 0
	if base.B2i32(aD == ab)|base.B2i32(n == ab) != 0 {
		goto o
	}
	A = r
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	C = A
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	E = b
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	ae = k
v:
	f = E
	g = C
	e = ae
a:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	af = f
	F = g
	G = e
x:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	u = am
	v = an
	L = ao
	goto f
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = c
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	n = av
	goto h
i:
	ax = m.G0
	N = ax - 32
	m.G0 = N
	O = base.B2i32(b == 2)
	h = N
	goto j
k:
	if O != 0 {
		af = b
		F = u
		G = v
		goto x
	}
	w = base.B2i32(b&1 == 0)
	goto l
m:
	if w == 0 {
		goto B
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
		goto C
	}
	i = 0
	S = d & 16744448
	if S == i {
		f = b
		g = d
		e = i
		goto a
	}
	j = b + 12
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB != 0 {
		z = j
		goto d
	}
	if S == 32768 {
		f = j
		g = d
		e = i
		goto a
	}
	T = int32(uint32(d)>>15) & 511
	if T == 0 {
		f = j
		g = d
		e = i
		goto a
	}
	U = j
	V = i
	y = T
D:
	q = y<<2 + U - 4
	W = y
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if aC != 0 {
		z = q
		goto d
	}
	X = q - 4
	Y = W - 1
	if Y != 0 {
		q = X
		W = Y
		goto E
	}
	f = X
	g = d
	e = V
	goto a
B:
	P = 1
	Q = b >> 31
	if P < b {
		goto F
	}
	R = Q
G:
	f = b
	g = Q
	e = R
	goto a
F:
	R = P
	goto G
c:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	r = h + 16
	k = aa
	goto n
d:
	if d&8192 != 0 {
		goto H
	}
	Z = -1
I:
	f = z
	g = d
	e = Z
	goto a
C:
	o = 0
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x == o {
		f = b
		g = d
		e = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if aA != 0 {
		z = p
		goto d
	}
	if x != 1 {
		U = p
		V = o
		y = x
		goto D
	}
	f = p
	g = d
	e = o
	goto a
H:
	Z = 1
	goto I
o:
	ac = 1
	m.StepsLeft = c - 1
	aE = Fn6978(m, b, 62, ac, r)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == ac {
		H = b
		I = r
		J = k
		K = 0
		goto b
	}
	A = aE
	goto p
q:
	B = A & -3
	if B != 0 {
		f = b
		g = B
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	C = B
	goto r
s:
	D = 1
	m.StepsLeft = c - 1
	aI = Fn6978(m, b, 60, D, h)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == D {
		H = b
		I = C
		J = k
		K = D
		goto b
	}
	E = aI
	goto t
u:
	if E&-3 != 0 {
		goto J
	}
	ad = 0
K:
	ae = ad
	goto v
J:
	ad = -1
	goto K
w:
	m.G0 = h + 32
	m.StepsLeft = c
	return e
y:
	m.StepsLeft = c - 1
	Fn1830(m, F, G, 16836136)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		H = af
		I = F
		J = G
		K = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1617(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, T, U, V, W, X, s, Y, Z, c, t, aa, ab, ac, ad, ae int32
	var af, ag, u, ah, l, v, ai, aj, n, w, x, i, f, y, z, ak int32
	var g, o, h, A, B, al, C, D, E, j, F, am, p, q, e, G int32
	var an, k, H, I, ao, J, ap, K, aq, L, N, r, ar, O, as, at int32
	var P, au, av, Q, R, aw, ax, ay, az, aA, aB, S, aC, aD, aE int32
	d = 0
	T = m.G1
	if T == 2 {
		goto b
	}
	c = l0
	t = d
c:
	aa = m.G1
	if aa == 2 {
		goto d
	}
	u = d
e:
	ah = m.G1
	if ah == 0 {
		goto f
	}
	x = d
	i = t
	f = d
	y = d
	z = d
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	r = i
i:
	ar = m.G1
	O = 0
	if base.B2i32(ar == O)|base.B2i32(u == O) != 0 {
		goto j
	}
k:
	at = m.G1
	if at == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
b:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = Y
	t = Z
	goto c
m:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = r
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
	m.StepsLeft = b
	return
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	u = ag
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	v = l & 16384
	if v != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = ai
	w = aj
o:
	x = base.B2i32(n == 0)
	i = w
	f = n
	y = l
	z = v
	goto g
n:
	n = int32(uint32(l)>>15) & 511
	w = c + 12
	goto o
h:
	if x == 0 {
		goto p
	}
q:
	if z != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	N = al
s:
	r = N + 1
	goto i
r:
	N = int32(uint32(y)>>15) & 511
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0 - A
	C = h + 1
	if uint32(f) <= uint32(C) {
		goto a
	}
	D = f - h
	if (D-1)&3 != 0 {
		goto u
	}
	q = C
v:
	if uint32(D-2) < 3 {
		goto a
	}
	e = i + q<<2
	G = f - q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	k = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an ^ k
	H = 4
	I = e + H
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ao ^ k
	J = e + 8
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap ^ k
	K = e + 12
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aq ^ k
	L = G - H
	if L != 0 {
		e = e + 16
		G = L
		goto w
	}
	goto a
p:
	g = i
	o = f + 3
	h = d
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != 0 {
		goto t
	}
	B = h + 1
	if f != B {
		g = g + 4
		o = o + 3
		h = B
		goto x
	}
	goto q
u:
	E = 0
	j = g + 4
	F = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am ^ -1
	p = F - 1
	if p != E-o&3 {
		j = j + 4
		F = p
		goto y
	}
	q = h - p + 1
	goto v
j:
	m.StepsLeft = b - 1
	Fn1612(m, c, r)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto m
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&16384 == 0 {
		goto z
	}
	Q = c + 12
	R = int32(uint32(P)>>15) & 511
A:
	*(*int32)(unsafe.Add(a, uint32(R<<2+Q-4))) = 1
	goto a
z:
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Q = au
	R = av
	goto A
}
func Fn1676(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, w, b, Q int32
	var R, S, T, av, aw, ax, ay, az, aA, aB, n, aC, x, U, aD, aE int32
	var V, y, o, k, p, i, W, aF, z, e, aG, aH, l, X, A, B int32
	var q, aI, Y, aJ, aK, aL, Z, C, D, E, j, aM, aN, aO, F, aa int32
	var aP, ab, ac, f, r, s, aQ, G, ad, t, u, v, aR, aS, ae, aT int32
	var af, H, ag, ah, ai, aU, aV, aW, I, J, K, L, N, O, aX, aY int32
	var aZ, a0, a1, a2, g, a3, a4, a5 int32
	var a6, P, a7, aj float64
	h = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	w = l0
	b = l1
	Q = h
	R = h
	S = h
	T = h
	P = float64(0)
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	n = h
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	o = Q
	k = R
	p = S
	i = T
	W = h
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	A = o
	B = k
	q = p
j:
	aI = m.G1
	Y = 0
	if base.B2i32(aI == Y)|base.B2i32(n == Y) != 0 {
		goto k
	}
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	Z = i
n:
	C = A
	D = B
	E = q
	j = Z
b:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	f = C
	r = D
	s = E
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	t = r
	u = s
	v = j
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	af = b
t:
	H = af
	ag = t
	ah = u
	ai = v
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	aj = P
w:
	aW = m.G1
	if aW == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ap
	b = au
	Q = aq
	R = ar
	S = as
	T = at
	P = a6
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = O
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = P
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 32
	m.StepsLeft = c
	return float64(0)
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	n = aB
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	U = x & 16384
	if U != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+12)))
	V = aD
	y = aE
z:
	o = V
	k = y
	p = base.B2i32(y == 0)
	i = x
	W = U
	goto h
y:
	V = b + 12
	y = int32(uint32(x)>>15) & 511
	goto z
i:
	if p != 0 {
		C = o
		D = k
		E = p
		j = i
		goto b
	}
	z = k<<2 + o - 4
	e = k
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 1 {
		goto B
	}
C:
	if W == 0 {
		goto D
	}
	l = int32(uint32(i)>>15) & 511
E:
	X = base.B2i32(uint32(l) <= uint32(e))
	if uint32(l) <= uint32(e) {
		C = l
		D = X
		E = e
		j = i
		goto b
	}
	A = l
	B = X
	q = e
	goto j
B:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG == 0 {
		z = z - 4
		e = e - 1
		goto A
	}
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = aH
	goto E
k:
	m.StepsLeft = c - 1
	Fn1612(m, b, q)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		I = b
		J = A
		K = B
		L = q
		N = i
		O = 0
		goto a
	}
	goto l
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aL
	goto n
o:
	if j&16384 != 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	F = aN
	aa = aO
G:
	aP = *(*int32)(unsafe.Add(a, uint32(F<<2+aa-4)))
	ab = F<<5 - base.I32_clz(aP)
	ac = ab + -64
	f = ac
	r = ab
	s = base.B2i32(ac == 0)
	goto p
F:
	F = int32(uint32(j)>>15) & 511
	aa = b + 12
	goto G
q:
	if s != 0 {
		H = b
		ag = r
		ah = s
		ai = j
		goto u
	}
	if f < 0 {
		goto H
	}
	G = f
I:
	ad = 31
	t = G & ad
	u = int32(uint32(f) >> (uint(ad) % 32))
	v = int32(uint32(G) >> 5)
	goto r
H:
	G = 64 - r
	goto I
s:
	m.StepsLeft = c - 1
	aS = Fn1678(m, b, u, v, t)
	a = m.M
	c = m.StepsLeft
	ae = 1
	aT = m.G1
	if aT == ae {
		I = b
		J = f
		K = t
		L = u
		N = v
		O = ae
		goto a
	}
	af = aS
	goto t
v:
	m.StepsLeft = c - 1
	a7 = Fn1677(m, w, H, f)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		I = H
		J = f
		K = ag
		L = ah
		N = ai
		O = 2
		goto a
	}
	aj = a7
	goto w
x:
	m.StepsLeft = c
	return aj
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, U, V, W, X, Y, f, Z, aa, ab, ac, ad, k, c, g, F int32
	var l, ae, af, ag, ah, ai, aj, ak, n, al, am, an, o, ao, ap, d int32
	var aq, G, H, ar, as, at, au, av, I, aw, ax, s, p, ay, az, aA int32
	var aB, aC, aD, aE, aF, J, K, aG, aH, L, aI, aJ, aK, aL, aM, aN int32
	var aO, N, aP, aQ, aR, O, aS, h, aT, P, t, aU, Q, R, e, u int32
	var v, aV, aW, i, q, aX, aY, S, aZ, w, a0, x, a1, a2, y, a3 int32
	var z, A, T, a4, a5, a6, B, C, D, E, a7, a8, a9, ba, bb, bc int32
	var j, bd, be, bf int32
	r = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	k = l0
	c = l1
	g = l2
	F = r
	l = r
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	n = r
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	o = F
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	d = o
m:
	aq = m.G1
	G = 0
	if base.B2i32(aq == G)|base.B2i32(n == G) != 0 {
		goto n
	}
	h = c
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	Q = d
	R = l
q:
	e = h
	u = Q
	v = R
c:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	i = u
	q = v
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	w = q
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	z = e
	A = i
	T = w
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
a:
	a6 = m.G1
	if a6 == 0 {
		goto y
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
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = Z
	c = ad
	g = aa
	F = ab
	l = ac
	goto g
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = E
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = b
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = ak
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	o = base.B2i32(an&15 != 11)
	goto k
l:
	if o != 0 {
		e = c
		u = o
		v = l
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = ap
	goto m
n:
	H = 2
	ar = m.G1
	if ar == H {
		goto z
	}
	s = c
	p = H
A:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto B
	}
	J = 0
C:
	if base.B2i32(ay == 0)|base.B2i32(J == 0) != 0 {
		goto D
	}
	L = p
E:
	aI = m.G1
	if aI == 0 {
		O = L
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = m.G1
	if aS == 1 {
		B = c
		C = d
		D = l
		E = 0
		goto b
	}
	h = O
	goto o
z:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+4))
	s = ax
	p = aw
	goto A
F:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = s
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	O = 0
	goto d
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = aF
	goto C
D:
	K = 0
	m.StepsLeft = b - 1
	aG = Fn7069(m, p, s, K)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto F
	}
	L = aG
	goto E
p:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if P != 0 {
		e = h
		u = d
		v = P
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aU = base.B2i32(d != t)
	if d != t {
		goto a
	}
	Q = aU
	R = t
	goto q
r:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 0
	q = aW
	goto s
t:
	m.StepsLeft = b - 1
	aY = Fn5818(m, q, k, 0)
	a = m.M
	b = m.StepsLeft
	S = 1
	aZ = m.G1
	if aZ == S {
		B = e
		C = i
		D = q
		E = S
		goto b
	}
	w = aY
	goto u
v:
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if x == 0 {
		y = i
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1&15 == 7 {
		y = i
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(uint32(a2)>>18) & 3
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	z = a3
	A = y
	T = x
	goto w
x:
	m.StepsLeft = b - 1
	Fn5825(m, z, k, A)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = z
		C = A
		D = T
		E = 2
		goto b
	}
	goto a
y:
	m.StepsLeft = b
	return 0
}
func Fn1863(m *base.Module, l0 int32) int32 {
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
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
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
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	if af == bh {
		H = i
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bk = Fn6976(m, h, ah)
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
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
	v = bC
	goto F
G:
	m.StepsLeft = c - 1
	bE = Fn4428(m, b, v)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[17]))
	x = bJ
	goto K
L:
	m.StepsLeft = c - 1
	bL = Fn4428(m, b, x)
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
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	z = bP
	goto R
S:
	ap = 0
	m.StepsLeft = c - 1
	bR = Fn6978(m, b, z, ap, ap)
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
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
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
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	if av == ce {
		R = k
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ch = Fn6976(m, j, ax)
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
	cx = *(*int32)(unsafe.Add(a, _consts[18]))
	D = cx
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn2345(m, D, 16838051, 0)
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
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ba, bb, bc, bd, be, v, bf, bg, bh, bi, bj, f, e, as, ab int32
	var w, bk, bl, bm, bn, bo, bp, bq, x, br, G, bs, bt, bu, at, ac int32
	var au, bv, bw, y, H, bx, by, av, ad, bz, bA, bB, bC, bD, aw, bE int32
	var bF, l, ax, bG, bH, bI, bJ, bK, bL, bM, ae, bN, ay, I, az, bO int32
	var J, bP, aA, bQ, bR, af, bS, z, aB, bT, bU, ag, bV, bW, aC, bX int32
	var aD, bY, aE, aF, aG, bZ, b0, b1, b2, b3, b4, aH, b5, b6, b7, ah int32
	var b8, K, b9, aI, i, c, ca, aJ, cb, cc, aK, L, N, d, n, cd int32
	var aL, ce, ai, cf, cg, ch, ci, cj, O, ck, cl, cm, cn, P, aM, Q int32
	var aN, co, cp, cq, cr, cs, ct, cu, aj, cv, cw, ak, j, al, cx, aO int32
	var aP, cy, cz, am, cA, an, cB, cC, R, S, cD, cE, ao, cF, aQ, cG int32
	var cH, cI, aR, ap, cJ, aS, aT, aU, cK, cL, cM, cN, cO, cP, T, cQ int32
	var cR, cS, aV, aW, cT, aX, A, cU, cV, aY, o, B, C, D, E, cW int32
	var aZ, a0, cX, cY, aq, p, g, q, r, cZ, a1, a2, s, t, h, u int32
	var k, c0, a3, a4, ar, a5, a6, c1, a7, c2, c3, c4, a8, a9, c5, U int32
	var V, W, X, Y, Z, c6, c7, c8, c9, da, db, F, dc, dd, de int32
	aa = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	f = l0
	e = l1
	as = l2
	ab = aa
	w = aa
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	x = aa
n:
	br = m.G1
	if br != 0 {
		goto o
	}
	G = base.B2i32(f <= 0)
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	y = G
	H = ab
r:
	bx = m.G1
	if bx|H == 0 {
		goto s
	}
	by = m.G1
	av = 0
	if base.B2i32(by == av)|base.B2i32(x == av) != 0 {
		goto t
	}
	K = H
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	i = f
	c = K
e:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	L = i
	N = e
	d = y
	n = w
x:
	cd = m.G1
	if L != 0 {
		goto y
	}
	aL = 1
z:
	if aL != 0 {
		goto A
	}
	A = N
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	o = L
	B = A
	C = d
	D = c
	E = n
c:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(x == 2) != 0 {
		goto D
	}
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	aq = o
	p = B
	g = C
	q = D
	r = E
f:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	a2 = aq
H:
	s = a2
	t = p
	h = g
	u = q
	k = r
a:
	c0 = m.G1
	if c0 != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = a4
	a5 = a3
	a6 = base.B2i32(a3 != a4)
J:
	c1 = m.G1
	a7 = 0
	if base.B2i32(a6|c1 == a7)&base.B2i32(k == 10) == a7 {
		goto K
	}
	a9 = h
L:
	c5 = m.G1
	if c5 == 0 {
		goto M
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
	v = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bf
	e = bj
	as = bg
	ab = bh
	w = bi
	goto l
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = Z
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Y
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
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
	x = bq
	goto n
o:
	G = as
	goto p
q:
	if G != 0 {
		o = f
		B = e
		C = G
		D = ab
		E = w
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f<<2+e-4)))
	bu = m.G0
	at = 16
	ac = bu - at
	m.G0 = ac
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = au
	bv = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bw = Fn6940(m, bv)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + at
	y = bt
	H = bw
	goto r
s:
	i = f
	c = 2
	goto e
t:
	ad = 0
	bz = m.G1
	if bz == 2 {
		goto N
	}
	l = y
	ax = ad
O:
	bG = m.G1
	if bG == 2 {
		goto P
	}
	ae = ad
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	I = ax
	az = ad
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
	J = I
U:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(ae == aA) != 0 {
		goto V
	}
	af = l
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	z = af
	aB = J
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	ag = aB
aa:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(ae == 1) != 0 {
		goto ab
	}
	aD = z
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		U = f
		V = e
		W = y
		X = H
		Y = w
		Z = 0
		goto b
	}
	K = ah
	goto u
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	l = bE
	ax = bF
	goto O
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aG
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ah = 0
	goto d
P:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ae = bM
	goto Q
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	I = ay
	az = ay & 32768
	goto S
T:
	if az != 0 {
		z = l
		aB = I
		goto Y
	}
	J = int32(uint32(I)>>16) & 15
	goto U
V:
	m.StepsLeft = b - 1
	bQ = Fn3097(m, l, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aE = l
		aF = J
		aG = 0
		goto g
	}
	af = bQ
	goto W
X:
	ah = af
	goto d
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ag = bU
	goto aa
ab:
	m.StepsLeft = b - 1
	bW = Fn3097(m, z, ag)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		aE = z
		aF = ag
		aG = aC
		goto g
	}
	aD = bW
	goto ac
ad:
	ah = aD
	goto d
v:
	aI = f - 1
	if aI != 0 {
		i = aI
		c = K
		goto e
	}
	o = 0
	B = e
	C = y
	D = K
	E = w
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(i) {
		goto ae
	}
	aK = 10
af:
	L = base.B2i32(c == 2)
	N = 1
	d = aJ
	n = aK
	goto x
ae:
	cb = base.B2i32(i != 2)
	if i != 2 {
		o = i
		B = e
		C = aJ
		D = c
		E = cb
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aK = cc
	goto af
y:
	aL = cd
	goto z
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(x == 1) != 0 {
		goto ag
	}
	aX = N
ah:
	A = aX
	goto B
ag:
	ai = 0
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	P = c
	aM = ai
	Q = 1
	aN = ai
aj:
	co = m.G1
	if co == 2 {
		goto ak
	}
	aj = ai
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
	j = aM
	al = aN
an:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(aj == aO) != 0 {
		goto ao
	}
	am = P
ap:
	cA = m.G1
	if cA != 0 {
		goto aq
	}
	an = base.B2i32(am == 0)
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	R = an
	S = Q
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	ao = R
av:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(aj == 1) != 0 {
		goto aw
	}
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
az:
	cI = m.G1
	if cI != 0 {
		goto aA
	}
	aR = 0
aB:
	ap = aR
h:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = 1
	cT = m.G1
	if cT == aW {
		U = L
		V = N
		W = d
		X = c
		Y = n
		Z = aW
		goto b
	}
	aX = aV
	goto ah
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ck
	aM = cn
	Q = cm
	aN = cl
	goto aj
j:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aU
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = al
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aV = 0
	goto i
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aj = cu
	goto al
am:
	cw = m.G0
	ak = cw - 16
	m.G0 = ak
	j = ak
	al = ak + 12
	goto an
ao:
	aP = 1
	m.StepsLeft = b - 1
	cy = Fn1828(m, P, 17900452, aP, al)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aP {
		aS = P
		aT = Q
		aU = 0
		goto j
	}
	am = cy
	goto ap
aq:
	an = am
	goto ar
as:
	if an != 0 {
		ap = Q
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = cC
	S = 1
	goto at
au:
	switch R {
	case 0:
		goto az
	default:
	case 6:
		ap = S
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 16826994
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	cE = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = cE
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 17900416, j)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cG = m.G1
	if cG == aQ {
		aS = ao
		aT = S
		aU = aQ
		goto j
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aR = S
	goto aB
aC:
	m.G0 = j + 16
	aV = ap
	goto i
C:
	cV = base.B2i32(d == 0)
	if d == 0 {
		aq = cV
		p = A
		g = d
		q = c
		r = n
		goto f
	}
	aY = d & 3
	if aY != 0 {
		aq = aY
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
D:
	aZ = 1
	a0 = 2
	m.StepsLeft = b - 1
	Fn6954(m, o, aZ, a0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == aZ {
		U = o
		V = B
		W = C
		X = D
		Y = E
		Z = a0
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch g {
	case 0:
		s = 18652948
		t = p
		h = g
		u = q
		k = r
		goto a
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if g&1 != 0 {
		goto aF
	}
	a1 = 18654428
aG:
	a2 = a1
	goto H
aE:
	s = 18652944
	t = p
	h = g
	u = q
	k = r
	goto a
aD:
	s = 18652940
	t = p
	h = g
	u = q
	k = r
	goto a
aF:
	a1 = 18652876
	goto aG
I:
	ar = s
	a5 = u
	a6 = u
	goto J
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(x == 3) != 0 {
		goto aH
	}
	a8 = h
aI:
	a9 = a8
	goto L
aH:
	m.StepsLeft = b - 1
	c3 = Fn1873(m, ar, h, k, t)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		U = ar
		V = t
		W = h
		X = a5
		Y = k
		Z = 3
		goto b
	}
	a8 = c3
	goto aI
M:
	m.StepsLeft = b
	return a9
}
func Fn2032(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bP, bQ, bR, bS, bT, B, bU, bV, bW, bX, i, W, X, Y, bY int32
	var bZ, b0, b1, b2, b3, b4, j, b5, aK, Z, b6, b7, b8, b9, ca, aa int32
	var cb, cc, cd, c, ab, aL, ce, cf, cg, ch, ci, cj, ck, aM, cl, cm int32
	var aN, k, cn, aO, aP, co, cp, e, cq, cr, cs, ac, aQ, ad, aR, aS int32
	var aT, aU, aV, l, aW, aX, aY, aZ, ct, cu, cv, cw, cx, cy, ae, cz int32
	var cA, cB, a0, cC, g, cD, a1, af, cE, ag, a2, ah, a3, cF, C, cG int32
	var ai, cH, cI, a4, cJ, a5, cK, a6, cL, a7, aj, a8, cM, cN, D, ak int32
	var cO, cP, al, a9, cQ, ba, cR, cS, E, bb, bc, cT, bd, F, am, cU int32
	var G, cV, cW, cX, cY, cZ, n, c0, c1, c2, c3, c4, c5, H, an, ao int32
	var ap, aq, be, c6, c7, c8, c9, da, db, dc, bf, dd, de, ar, df, bg int32
	var dg, dh, bh, di, dj, dk, dl, dm, dn, do, o, dp, dq, dr, bi, bj int32
	var ds, as, dt, I, d, f, du, bk, J, dv, K, dw, dx, dy, dz, dA int32
	var p, dB, dC, dD, dE, dF, dG, at, L, au, r, av, bl, dH, dI, dJ int32
	var dK, dL, dM, dN, aw, dO, dP, h, ax, N, ay, s, dQ, bm, az, dR int32
	var bn, bo, dS, dT, aA, dU, bp, aB, aC, dV, dW, bq, dX, br, dY, bs int32
	var bt, bu, bv, dZ, d0, d1, d2, d3, d4, q, d5, d6, d7, bw, d8, bx int32
	var d9, by, t, O, ea, eb, u, ec, ed, bz, ee, aD, aE, ef, aF, bA int32
	var aG, bB, eg, P, eh, aH, ei, ej, bC, ek, bD, el, aI, em, en, Q int32
	var aJ, bE, eo, bF, ep, eq, er, es, et, bG, eu, ev, R, bH, ew, ex int32
	var ey, ez, eA, eB, eC, bI, eD, eE, S, T, eF, bJ, eG, eH, bK, eI int32
	var eJ, eK, eL, eM, eN, eO, bL, eP, eQ, eR, bM, eS, bN, eT, v, w int32
	var x, y, z, eU, eV, eW, eX, eY, eZ, U, e0, e1, e2 int32
	var V, bO int64
	A = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	i = l0
	W = A
	X = A
	Y = A
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	j = A
m:
	b5 = m.G1
	aK = 0
	if base.B2i32(b5 == aK)|base.B2i32(j == aK) != 0 {
		goto n
	}
	g = W
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	D = X
	ak = Y
q:
	cO = m.G1
	if cO == 0 {
		goto r
	}
	F = g
	am = ak
s:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	as = i
u:
	dt = m.G1
	if dt == 0 {
		goto v
	}
	I = as
	d = F
	f = am
w:
	du = m.G1
	if du == 0 {
		goto x
	}
	J = D
y:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	bx = I
A:
	d9 = m.G1
	if d9 == 0 {
		goto B
	}
	t = bx
	O = J
C:
	ea = m.G1
	if ea == 0 {
		goto D
	}
	u = O
E:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	bz = u
H:
	ee = m.G1
	if ee == 0 {
		goto I
	}
	Q = t
	aJ = d
	bE = f
J:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
	bN = Q
L:
	eT = m.G1
	if eT == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = bU
	W = bX
	X = bV
	Y = bW
	goto k
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = z
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = y
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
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
	j = b4
	goto m
n:
	Z = 0
	b6 = m.G1
	if b6 == 2 {
		goto N
	}
	c = 6
	ab = Z
	aL = Z
O:
	ce = m.G1
	if ce == 2 {
		goto P
	}
	aM = Z
Q:
	cl = m.G1
	if cl == 0 {
		goto R
	}
	k = aL
S:
	cn = m.G1
	aO = 0
	if base.B2i32(cn == aO)|base.B2i32(aM == aO) != 0 {
		goto T
	}
	e = ab
U:
	cq = m.G1
	if cq == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cC = m.G1
	if cC == 1 {
		v = i
		w = W
		x = X
		y = Y
		z = 0
		goto a
	}
	g = a0
	goto o
N:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = cb
	ab = cd
	aL = cc
	goto O
W:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aP
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = c
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = k
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	a0 = 0
	goto b
P:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aM = ck
	goto Q
R:
	cm = m.G0
	aN = cm - 16
	m.G0 = aN
	k = aN
	goto S
T:
	aP = 0
	m.StepsLeft = b - 1
	co = Fn1414(m, aP, c)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto W
	}
	e = co
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cr&32 != 0 {
		goto X
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ac = cs
Y:
	if c == 0 {
		goto c
	}
	aQ = c & 7
	if aQ == 0 {
		goto Z
	}
	ad = ac
	aR = aQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	aS = ad + 4
	aT = aR - 1
	if aT != 0 {
		ad = aS
		aR = aT
		goto aa
	}
	aU = aS
	aV = c & -8
ab:
	if uint32(c) < 8 {
		goto c
	}
	l = aU
	aW = aV
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = V
	*(*int64)(unsafe.Add(a, uint32(l+24))) = V
	*(*int64)(unsafe.Add(a, uint32(l+16))) = V
	aX = 8
	*(*int64)(unsafe.Add(a, uint32(l+aX))) = V
	aY = aW - aX
	if aY != 0 {
		l = l + 32
		aW = aY
		goto ac
	}
c:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ&8192 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
ae:
	m.G0 = k + 16
	a0 = e
	goto b
X:
	ac = e + 12
	goto Y
Z:
	aU = ac
	aV = c
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ&-4161537 | c<<15
	goto ae
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1&2048 != 0 {
		goto af
	}
	af = 0
	cE = m.G0
	ag = cE - 16
	m.G0 = ag
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a2 == af {
		goto ag
	}
	C = a2
ah:
	if C != 0 {
		goto ai
	}
aj:
	ai = C
d:
	m.StepsLeft = b - 1
	cH = Fn2800(m, ai)
	a = m.M
	b = m.StepsLeft
	a4 = cH
ak:
	m.StepsLeft = b - 1
	Fn2895(m, a4, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = cJ
al:
	if a5&8192 != 0 {
		goto am
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g+20)))
	a6 = cK
an:
	cL = m.G0
	a7 = 16
	aj = cL - a7
	m.G0 = aj
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a8
	cM = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	cN = Fn6941(m, cM)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + a7
	D = base.B2i32(cN != 0)
	ak = a6
	goto q
af:
	a5 = a1
	goto al
ao:
	cI = *(*int32)(unsafe.Add(a, uint32(C+328)))
	a4 = cI
	goto ak
ag:
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	if ah == 0 {
		ai = af
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if a3 == 0 {
		ai = af
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	C = cF
	goto ah
ai:
	cG = *(*int32)(unsafe.Add(a, _consts[7]))
	if cG == 0 {
		goto ao
	}
	goto aj
am:
	a6 = g + 12
	goto an
r:
	if D != 0 {
		I = i
		d = g
		f = ak
		goto w
	}
	cP = m.G0
	al = cP - 16
	m.G0 = al
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a9
	cQ = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	ba = Fn6958(m, cQ)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto ap
	}
	E = 0
aq:
	m.G0 = al + 16
	bb = 0
	bc = base.B2i32(E&1 == bb)
	if bc == bb {
		goto ar
	}
	m.StepsLeft = b - 1
	cT = Fn6298(m, E)
	a = m.M
	b = m.StepsLeft
	bd = cT
as:
	F = bd
	am = bc
	goto s
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+32)))
	E = cS
	goto aq
ar:
	bd = E<<8 | 14
	goto as
t:
	G = 0
	cV = m.G1
	if cV == 2 {
		goto at
	}
	H = i
	an = F
	ao = G
	ap = G
	aq = 1288
	be = G
au:
	c6 = m.G1
	if c6 == 2 {
		goto av
	}
	bf = G
aw:
	dd = m.G1
	if dd == 0 {
		goto ax
	}
	ar = be
ay:
	df = m.G1
	bg = 0
	if base.B2i32(df == bg)|base.B2i32(bf == bg) != 0 {
		goto az
	}
	bh = H
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = 1
	ds = m.G1
	if ds == bj {
		v = i
		w = F
		x = D
		y = am
		z = bj
		goto a
	}
	as = bi
	goto u
at:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 24
	cZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = c0
	an = c1
	ao = c2
	ap = c3
	aq = c4
	be = c5
	goto au
aC:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ar
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	bi = 0
	goto e
av:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bf = dc
	goto aw
ax:
	m.StepsLeft = b - 1
	de = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ar = de
	goto ay
az:
	m.StepsLeft = b - 1
	dg = Fn2194(m, H, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aC
	}
	bh = dg
	goto aA
aB:
	bi = bh
	goto e
v:
	m.StepsLeft = b
	return as
x:
	bO = 42949672970
	*(*int64)(unsafe.Add(a, uint32(f))) = bO
	bk = f + 16
	*(*int64)(unsafe.Add(a, uint32(bk))) = bO
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 8589934594
	J = bk
	goto y
z:
	K = 0
	dw = m.G1
	if dw == 2 {
		goto aD
	}
	at = I
	L = 3169
	au = K
	r = 1330
	av = d
	bl = K
aE:
	dH = m.G1
	if dH == 2 {
		goto aF
	}
	aw = K
aG:
	dO = m.G1
	if dO == 0 {
		goto aH
	}
	N = at
	ay = au
	s = bl
aI:
	dQ = m.G1
	if N != 0 {
		goto aJ
	}
	bm = 1
aK:
	az = 0
	dR = m.G1
	if base.B2i32(dR == az)|base.B2i32(aw == az) != 0 {
		goto aL
	}
	bn = az
aM:
	if bn != 0 {
		goto aN
	}
	aA = ay
aO:
	dU = m.G1
	if dU == 0 {
		goto aP
	}
	aB = N
	aC = L
aQ:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
	br = r
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d8 = m.G1
	if d8 == 1 {
		v = I
		w = d
		x = J
		y = f
		z = 2
		goto a
	}
	bx = bw
	goto A
aD:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 24
	dA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = dB
	L = dC
	au = dD
	r = dE
	av = dF
	bl = dG
	goto aE
g:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bv
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = s
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	bw = 0
	goto f
aF:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aw = dN
	goto aG
aH:
	dP = m.G0
	h = dP - 32
	m.G0 = h
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	N = base.B2i32(r == ax)
	ay = ax
	s = h
	goto aI
aJ:
	bm = dQ
	goto aK
aL:
	bn = bm
	goto aM
aN:
	bo = 0
	m.StepsLeft = b - 1
	dS = Fn4766(m, r, av, bo, -1)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bs = N
		bt = L
		bu = ay
		bv = bo
		goto g
	}
	aA = dS
	goto aO
aP:
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = bp
	aB = s + 8
	aC = bp
	goto aQ
aR:
	m.StepsLeft = b - 1
	dW = Fn7136(m, 4055, aB, aA, aC)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dX = m.G1
	if dX == bq {
		bs = aB
		bt = aC
		bu = aA
		bv = bq
		goto g
	}
	br = dW
	goto aS
aT:
	m.G0 = s + 32
	bw = br
	goto f
B:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	t = by
	O = base.B2i32(by == 10)
	goto C
D:
	if O != 0 {
		bz = O
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f+20)))
	u = eb
	goto E
F:
	m.StepsLeft = b - 1
	Fn2103(m, t, t, u, u, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		v = t
		w = d
		x = u
		y = f
		z = 3
		goto a
	}
	goto G
I:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD&2048 != 0 {
		goto aU
	}
	aE = 0
	ef = m.G0
	aF = ef - 16
	m.G0 = aF
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	if bA == aE {
		goto aV
	}
	P = bA
aW:
	if P != 0 {
		goto aX
	}
aY:
	aH = P
h:
	m.StepsLeft = b - 1
	ei = Fn2800(m, aH)
	a = m.M
	b = m.StepsLeft
	bC = ei
aZ:
	m.StepsLeft = b - 1
	Fn2895(m, bC, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + 16
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = ek
a0:
	if bD&8192 != 0 {
		goto a1
	}
	el = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aI = el
a2:
	em = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	en = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	Q = em
	aJ = en
	bE = aD
	goto J
aU:
	bD = aD
	goto a0
a3:
	ej = *(*int32)(unsafe.Add(a, uint32(P+328)))
	bC = ej
	goto aZ
aV:
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	if aG == 0 {
		aH = aE
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bB == 0 {
		aH = aE
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	P = eg
	goto aW
aX:
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	if eh == 0 {
		goto a3
	}
	goto aY
a1:
	aI = d + 12
	goto a2
K:
	bF = 0
	ep = m.G1
	if ep == 2 {
		goto a4
	}
	R = aJ
	bH = bF
a5:
	ew = m.G1
	if ew == 2 {
		goto a6
	}
	bI = bF
a7:
	eD = m.G1
	if eD == 0 {
		goto a8
	}
	T = bH
a9:
	eF = m.G1
	bJ = 0
	if base.B2i32(eF == bJ)|base.B2i32(bI == bJ) != 0 {
		goto ba
	}
	bK = R
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		v = Q
		w = aJ
		x = bz
		y = bE
		z = 4
		goto a
	}
	bN = bM
	goto L
a4:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bG)))
	ev = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	R = eu
	bH = ev
	goto a5
bd:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = R
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = T
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	bM = 0
	goto i
a6:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bI = eC
	goto a7
a8:
	eE = m.G0
	S = eE - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	T = S
	goto a9
ba:
	m.StepsLeft = b - 1
	eG = Fn1416(m, 2, T)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bd
	}
	bK = eG
	goto bb
bc:
	m.G0 = T + 16
	bM = bK
	goto i
M:
	m.StepsLeft = b
	return bN
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bi, bj, bk, bl, bm, w, bn, bo, bp, bq, br, x, C, d, aD int32
	var n, bs, bt, bu, bv, bw, bx, by, e, bz, bA, aE, V, aF, bB, bC int32
	var q, bD, aG, D, E, bE, aH, aI, bF, bG, bH, bI, bJ, bK, bL, aJ int32
	var bM, bN, bO, bP, bQ, bR, bS, aK, bT, bU, F, bV, aL, aM, bW, bX int32
	var aN, bY, bZ, b0, b1, b2, b3, aO, b4, b5, b6, b7, b8, aP, b9, W int32
	var ca, r, y, G, cb, cc, aQ, aR, aS, s, f, cd, ce, H, cf, cg int32
	var aT, ch, c, ci, cj, o, ck, cl, cm, cn, co, cp, X, cq, cr, cs int32
	var I, Y, J, ct, cu, cv, cw, cx, cy, cz, Z, cA, aU, cB, cC, cD int32
	var aV, cE, cF, aW, cG, cH, cI, cJ, cK, cL, aa, cM, cN, cO, aX, cP int32
	var aY, cQ, cR, t, cS, cT, cU, cV, cW, cX, ab, cY, cZ, c0, K, ac int32
	var L, c1, c2, c3, c4, c5, c6, c7, ad, c8, aZ, c9, da, db, a0, dc int32
	var dd, a1, de, df, dg, dh, di, dj, ae, dk, dl, dm, a2, dn, a3, do int32
	var dp, z, dq, dr, ds, dt, du, dv, af, dw, dx, dy, N, ag, ah, dz int32
	var dA, dB, dC, dD, dE, dF, ai, dG, a4, dH, dI, dJ, a5, dK, dL, a6 int32
	var dM, dN, dO, dP, dQ, dR, aj, dS, dT, dU, dV, dW, O, dX, dY, dZ int32
	var d0, d1, u, d2, d3, d4, d5, d6, d7, ak, P, al, Q, am, a7, d8 int32
	var d9, ea, eb, ec, ed, ee, an, ef, eg, p, ao, R, ap, A, eh, a8 int32
	var aq, ei, a9, ba, ej, ek, ar, el, bb, as, at, em, en, bc, eo, ep int32
	var bd, be, bf, bg, eq, er, es, et, eu, ev, v, ew, ex, ey, ez, eA int32
	var bh, au, av, aw, ax, eB, eC, S, eD, eE, eF, T, ay, az, aA, aB int32
	var eG, aC, eH, eI, g, h, i, j, k, l, eJ, eK, eL, eM, eN, eO int32
	var B, eP, eQ, eR int32
	_, _, _, _ = cD, db, dJ, en
	U = 0
	bi = m.G1
	if bi == 2 {
		goto l
	}
	x = l0
	C = l1
	d = l2
	aD = U
	n = U
m:
	bs = m.G1
	if bs == 2 {
		goto n
	}
	e = U
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	q = aD
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	D = x
	E = C
s:
	bE = m.G1
	aH = 0
	if base.B2i32(bE == aH)|base.B2i32(e == aH) != 0 {
		goto t
	}
	W = q
u:
	ca = m.G1
	if ca == 0 {
		aS = D
		s = E
		f = W
		goto v
	}
	r = D
	y = E
	G = W
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	aQ = y
	aR = G
y:
	aS = r
	s = aQ
	f = aR
v:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	H = aS
A:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	c = H
C:
	ci = m.G1
	if ci == 0 {
		goto D
	}
	o = n
E:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	aY = d
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	t = aY
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	a3 = s
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	z = a3
M:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	bh = c
	au = z
	av = t
	aw = f
	ax = o
S:
	eB = m.G1
	if eB == 0 {
		goto T
	}
	S = bh
U:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	eF = m.G1
	if eF == 0 {
		goto X
	}
	T = S
	ay = au
	az = av
	aA = aw
	aB = ax
b:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	eI = m.G1
	if eI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bn
	C = br
	d = bo
	aD = bp
	n = bq
	goto m
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = l
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	m.StepsLeft = b
	return 0
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	e = by
	goto o
p:
	bA = m.G0
	aE = 16
	V = bA - aE
	m.G0 = V
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	bB = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	bC = Fn6941(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aE
	q = base.B2i32(base.B2i32(bC != 0) == 0)
	goto q
r:
	if q != 0 {
		r = x
		y = C
		G = q
		goto w
	}
	aG = base.B2i32(0 < x)
	if 0 < x {
		bh = aG
		au = C
		av = d
		aw = q
		ax = n
		goto S
	}
	D = aG
	E = 2
	goto s
t:
	aI = 0
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	aJ = aI
ac:
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	aK = aI
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	F = aJ
ag:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(aK == aL) != 0 {
		goto ah
	}
	aN = F
ai:
	bY = m.G1
	if bY == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b9 = m.G1
	if b9 == 1 {
		g = D
		h = E
		i = d
		j = q
		k = n
		l = 0
		goto a
	}
	W = aP
	goto u
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aJ = bL
	goto ac
ak:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aM
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aO
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = F
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aO
	aP = 0
	goto c
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aK = bS
	goto ae
af:
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	F = bU
	goto ag
ah:
	aM = 0
	m.StepsLeft = b - 1
	bW = Fn4769(m, F, aM)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ak
	}
	aN = bW
	goto ai
aj:
	aP = aN
	goto c
x:
	if r <= 0 {
		T = r
		ay = y
		az = d
		aA = G
		aB = n
		goto b
	}
	if r != 1 {
		T = r
		ay = y
		az = d
		aA = G
		aB = n
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	aQ = cc
	aR = 2
	goto y
z:
	ce = *(*int32)(unsafe.Add(a, _consts[24]))
	H = ce
	goto A
B:
	m.StepsLeft = b - 1
	cg = Fn4421(m, H)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ch = m.G1
	if ch == aT {
		g = H
		h = s
		i = d
		j = f
		k = n
		l = aT
		goto a
	}
	c = cg
	goto C
D:
	cj = *(*int32)(unsafe.Add(a, _consts[25]))
	o = cj
	goto E
F:
	cl = m.G1
	if cl == 2 {
		goto al
	}
	I = c
	Y = o
	J = d
am:
	ct = m.G1
	if ct == 2 {
		goto an
	}
	Z = 0
ao:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(Z == aU) != 0 {
		goto ap
	}
aq:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(Z == 1) != 0 {
		goto ar
	}
as:
	cF = m.G1
	if cF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = m.G1
	if cP == 1 {
		g = c
		h = s
		i = d
		j = f
		k = o
		l = 2
		goto a
	}
	aY = aX
	goto G
al:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	cr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+8))
	I = cq
	Y = cr
	J = cs
	goto am
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aW
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = J
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	aX = 0
	goto d
an:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	Z = cz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6851(m, I)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aW = 0
		goto e
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn6854(m, I, Y, J)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cE = m.G1
	if cE == aV {
		aW = aV
		goto e
	}
	goto as
at:
	aX = J
	goto d
H:
	cR = *(*int32)(unsafe.Add(a, _consts[26]))
	t = cR
	goto I
J:
	cT = m.G1
	if cT == 2 {
		goto au
	}
	K = c
	ac = t
	L = s
av:
	c1 = m.G1
	if c1 == 2 {
		goto aw
	}
	ad = 0
ax:
	c8 = m.G1
	aZ = 0
	if base.B2i32(c8 == aZ)|base.B2i32(ad == aZ) != 0 {
		goto ay
	}
az:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ad == 1) != 0 {
		goto aA
	}
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		g = c
		h = s
		i = t
		j = f
		k = o
		l = 3
		goto a
	}
	a3 = a2
	goto K
au:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	K = cY
	ac = cZ
	L = c0
	goto av
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a1
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = K
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = L
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	a2 = 0
	goto f
aw:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	ad = c7
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn6851(m, K)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		a1 = 0
		goto g
	}
	goto az
aA:
	m.StepsLeft = b - 1
	db = Fn6854(m, K, ac, L)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dc = m.G1
	if dc == a0 {
		a1 = a0
		goto g
	}
	goto aB
aC:
	a2 = L
	goto f
L:
	dp = *(*int32)(unsafe.Add(a, _consts[27]))
	z = dp
	goto M
N:
	dr = m.G1
	if dr == 2 {
		goto aD
	}
	N = c
	ag = z
	ah = f
aE:
	dz = m.G1
	if dz == 2 {
		goto aF
	}
	ai = 0
aG:
	dG = m.G1
	a4 = 0
	if base.B2i32(dG == a4)|base.B2i32(ai == a4) != 0 {
		goto aH
	}
aI:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ai == 1) != 0 {
		goto aJ
	}
aK:
	dL = m.G1
	if dL == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dV = m.G1
	if dV == 1 {
		g = c
		h = z
		i = t
		j = f
		k = o
		l = 4
		goto a
	}
	goto O
aD:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	dx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	N = dw
	ag = dx
	ah = dy
	goto aE
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = a6
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto h
aF:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ai = dF
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6851(m, N)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		a6 = 0
		goto i
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	dJ = Fn6854(m, N, ag, ah)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dK = m.G1
	if dK == a5 {
		a6 = a5
		goto i
	}
	goto aK
P:
	O = 0
	dX = m.G1
	if dX == 2 {
		goto aL
	}
	ak = c
	P = 3281
	al = O
	Q = 1349
	am = c
	a7 = O
aM:
	d8 = m.G1
	if d8 == 2 {
		goto aN
	}
	an = O
aO:
	ef = m.G1
	if ef == 0 {
		goto aP
	}
	R = ak
	ap = al
	A = a7
aQ:
	eh = m.G1
	if R != 0 {
		goto aR
	}
	a8 = 1
aS:
	aq = 0
	ei = m.G1
	if base.B2i32(ei == aq)|base.B2i32(an == aq) != 0 {
		goto aT
	}
	a9 = aq
aU:
	if a9 != 0 {
		goto aV
	}
	ar = ap
aW:
	el = m.G1
	if el == 0 {
		goto aX
	}
	as = R
	at = P
aY:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(an == 1) != 0 {
		goto aZ
	}
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ez = m.G1
	if ez == 1 {
		g = c
		h = z
		i = t
		j = f
		k = o
		l = 5
		goto a
	}
	goto Q
aL:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ak = d2
	P = d3
	al = d4
	Q = d5
	am = d6
	a7 = d7
	goto aM
k:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bg
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = A
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 24
	goto j
aN:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	an = ee
	goto aO
aP:
	eg = m.G0
	p = eg - 32
	m.G0 = p
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ak
	R = base.B2i32(Q == ao)
	ap = ao
	A = p
	goto aQ
aR:
	a8 = eh
	goto aS
aT:
	a9 = a8
	goto aU
aV:
	ba = 0
	m.StepsLeft = b - 1
	ej = Fn4766(m, Q, am, ba, -1)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bd = R
		be = P
		bf = ap
		bg = ba
		goto k
	}
	ar = ej
	goto aW
aX:
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bb
	as = A + 8
	at = bb
	goto aY
aZ:
	m.StepsLeft = b - 1
	en = Fn7136(m, 4055, as, ar, at)
	a = m.M
	b = m.StepsLeft
	bc = 1
	eo = m.G1
	if eo == bc {
		bd = as
		be = at
		bf = ar
		bg = bc
		goto k
	}
	goto a0
a1:
	m.G0 = A + 32
	goto j
R:
	m.StepsLeft = b
	return c
T:
	eC = *(*int32)(unsafe.Add(a, _consts[12]))
	S = eC
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16832164, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = S
		h = au
		i = av
		j = aw
		k = ax
		l = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aC = 1
	m.StepsLeft = b - 1
	Fn6954(m, T, aC, aC)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == aC {
		g = T
		h = ay
		i = az
		j = aA
		k = aB
		l = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Y, Z, aa, ab, ac, q, ad, ae, af, ag, ah, c, h, r, K int32
	var w, ai, aj, ak, al, am, an, ao, g, ap, i, aq, E, L, N, O int32
	var d, f, e, ar, F, P, as, Q, at, au, av, R, aw, x, ax, S int32
	var ay, y, az, aA, T, aB, aC, s, t, u, aD, aE, aF, z, A, B int32
	var aG, aH, C, aI, aJ, aK, D, G, H, I, aL, aM, aN, U, V, W int32
	var X, aO, aP, J, aQ, aR, aS, j, k, l, n, o, aT, aU, aV, aW int32
	var aX, aY, v, aZ, a0, a1 int32
	p = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	c = l0
	h = l1
	r = p
	K = p
	w = p
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	g = p
h:
	ap = m.G1
	if ap != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	O = p
	d = r
	f = i
	e = w
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
n:
	as = m.G1
	Q = 0
	if base.B2i32(as == Q)|base.B2i32(g == Q) != 0 {
		goto o
	}
p:
	au = m.G1
	if au == 0 {
		goto q
	}
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	y = f
t:
	az = m.G1
	if az == 0 {
		goto u
	}
v:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
b:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	s = d
	t = y
	u = e
c:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	z = s
	A = t
	B = u
d:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	C = c
C:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	D = C
	G = z
	H = A
	I = B
G:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	U = D
	V = G
	W = H
	X = I
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	J = U
M:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	aS = m.G1
	if aS == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c = ad
	h = ae
	r = ah
	K = af
	w = ag
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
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
	g = ao
	goto h
i:
	i = K
	goto j
k:
	if i != 0 {
		s = r
		t = i
		u = w
		goto c
	}
	if c&3 != 0 {
		s = r
		t = i
		u = w
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 12 {
		s = r
		t = i
		u = E
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	d = L
	f = N
	e = E
	goto l
m:
	F = O
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17889008 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if P != 0 {
		F = P
		goto Q
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17889008)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		j = c
		k = d
		l = f
		n = e
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	R = c + 20
	if d&1 == 0 {
		goto R
	}
	x = R
S:
	if x == 0 {
		z = d
		A = f
		B = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if ax == 10 {
		z = d
		A = f
		B = e
		goto d
	}
	if e&2048 != 0 {
		D = c
		G = d
		H = f
		I = e
		goto G
	}
	S = x + 24
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if ay != 10 {
		U = c
		V = d
		W = f
		X = e
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	y = base.B2i32(h == 0)
	goto t
R:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	x = aw
	goto S
u:
	if y != 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn2819(m, c, h)
	a = m.M
	b = m.StepsLeft
	T = 1
	aB = m.G1
	if aB == T {
		j = c
		k = d
		l = y
		n = e
		o = T
		goto a
	}
	goto b
x:
	m.StepsLeft = b
	return 2
y:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16813977)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		j = c
		k = s
		l = t
		n = u
		o = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	C = aH
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, C, 16813940, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		j = C
		k = z
		l = A
		n = B
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn2455(m, D)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		j = D
		k = G
		l = H
		n = I
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	J = aP
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16793182, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = J
		k = V
		l = W
		n = X
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2277(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	if B == 17889240 {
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
	Fn2371(m, q, 17889240)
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
	Fn2819(m, c, f)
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
	Fn2455(m, c)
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
	Fn2372(m, c, 16813920)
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
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	K = aO
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16813908, 0)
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
func Fn2283(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, am, an, ao, ap, aq, u, ar, as, at, au, av, b, v, w, U int32
	var E, aw, ax, ay, az, aA, aB, aC, g, aD, j, aE, O, V, W, P int32
	var h, d, i, aF, F, Q, R, aG, X, aH, aI, Y, aJ, aK, Z, aL int32
	var f, aM, aa, ab, k, G, x, ac, ad, aN, aO, ae, aP, e, aQ, aR int32
	var aS, aT, af, aU, ag, ah, H, y, aV, l, z, A, B, C, aW, aX int32
	var aY, S, I, J, K, L, aZ, a0, N, a1, a2, a3, T, ai, aj, ak int32
	var al, a4, a5, a6, n, o, p, q, r, s, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf int32
	t = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	b = l0
	v = t
	w = t
	U = t
	E = t
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	g = t
h:
	aD = m.G1
	if aD != 0 {
		goto i
	}
	j = base.B2i32(b == 0)
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	P = v
	h = w
	d = j
	i = E
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	R = P
n:
	aG = m.G1
	X = 0
	if base.B2i32(aG == X)|base.B2i32(g == X) != 0 {
		goto o
	}
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	Y = R
r:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto s
	}
	Z = b + 20
	if h&1 == 0 {
		goto t
	}
	f = Z
u:
	if f == 0 {
		S = b
		I = f
		J = h
		K = d
		L = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 10 {
		S = b
		I = f
		J = h
		K = d
		L = i
		goto d
	}
	if i&2048 != 0 {
		T = b
		ai = f
		aj = h
		ak = d
		al = i
		goto v
	}
	aa = f + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = f
	G = ab
	x = aa
	ac = base.B2i32(ab != 10)
w:
	if ac != 0 {
		goto x
	}
	ad = 1
y:
	if ad == 0 {
		H = b
		y = G
		goto b
	}
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	e = G
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
C:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	ag = b
	ah = e
G:
	H = ag
	y = ah
b:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	l = H
	z = k
	A = y
	B = d
	C = x
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	S = l
	I = z
	J = A
	K = B
	L = C
d:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	N = S
M:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	T = N
	ai = I
	aj = J
	ak = K
	al = L
v:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	au = *(*int32)(unsafe.Add(a, uint32(u)+16))
	av = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b = ar
	v = as
	w = av
	U = at
	E = au
	goto f
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = s
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = c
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
	j = U
	goto j
k:
	if j != 0 {
		l = b
		z = v
		A = w
		B = j
		C = E
		goto c
	}
	if b&3 != 0 {
		l = b
		z = v
		A = w
		B = j
		C = E
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&31 != 12 {
		l = b
		z = v
		A = w
		B = j
		C = O
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+16)))
	W = V & -2
	P = W
	h = V
	d = W
	i = O
	goto l
m:
	F = P
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F == 17889008 {
		Y = F
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if Q != 0 {
		F = Q
		goto T
	}
	R = Q
	goto n
o:
	m.StepsLeft = c - 1
	Fn2371(m, d, 17889008)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		n = b
		o = R
		p = h
		q = d
		r = i
		s = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	k = Y
	G = h
	x = i
	ac = d
	goto w
t:
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aL
	goto u
x:
	ad = aJ
	goto y
z:
	m.StepsLeft = c - 1
	aO = Fn2282(m, b, k)
	a = m.M
	c = m.StepsLeft
	ae = 1
	aP = m.G1
	if aP == ae {
		n = b
		o = k
		p = G
		q = d
		r = x
		s = ae
		goto a
	}
	e = aO
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	if e == 0 {
		H = b
		y = e
		goto b
	}
	if e&3 != 0 {
		H = b
		y = e
		goto b
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn2819(m, b, e)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = b
		o = k
		p = e
		q = d
		r = x
		s = 2
		goto a
	}
	goto E
F:
	af = k + 20
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	ah = aU
	goto G
H:
	m.StepsLeft = c
	return y
I:
	m.StepsLeft = c - 1
	Fn2372(m, l, 16813977)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = l
		o = z
		p = A
		q = B
		r = C
		s = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	N = a0
	goto M
N:
	m.StepsLeft = c - 1
	Fn2345(m, N, 16813940, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		n = N
		o = I
		p = J
		q = K
		r = L
		s = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = c - 1
	Fn2455(m, T)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		n = T
		o = ai
		p = aj
		q = ak
		r = al
		s = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2291(m *base.Module, l0 int32) int32 {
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
	if C == 17889684 {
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
	Fn2371(m, B, 17889684)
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
	aJ = Fn7129(m, f)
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
	aO = Fn6978(m, i, 3569, ad, A)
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
	aR = Fn7129(m, v)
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
	Fn2372(m, k, 16819690)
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
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	P = aY
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16819655, 0)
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
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if B == 17889008 {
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
	Fn2371(m, e, 17889008)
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
	bF = *(*int32)(unsafe.Add(a, _consts[16]))
	E = bF
	goto V
W:
	m.StepsLeft = b - 1
	bH = Fn1414(m, E, i)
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
	Fn1418(m, d, 0, i, D, d)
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
	aa = G
	ab = 1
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
	I = ab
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
	aa = b7
	ab = b6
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
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aa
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
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = *(*int32)(unsafe.Add(a, uint32(ci+24)))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	ad = aG + 49372
	r = cj
	goto al
am:
	if r != 0 {
		J = ab
		goto ar
	}
	cl = *(*int32)(unsafe.Add(a, _consts[29]))
	I = cl
	goto an
ao:
	aI = 0
	m.StepsLeft = b - 1
	Fn2345(m, I, 16820520, aI)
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	goto at
au:
	aK = 0
	ae = 1
	m.StepsLeft = b - 1
	cr = Fn2153(m, r, J, aa, aK, aK, ae)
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
	Fn2372(m, l, 16813977)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = cJ
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16813940, 0)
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
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, ct, cu, cv, cw, cx, f, cy, cz, cA, cB, cC, cD, cE, N, r int32
	var s, an, bb, bc, bd, cF, cG, cH, cI, cJ, cK, cL, l, cM, cN, ao int32
	var c, t, n, cO, u, cP, be, bf, g, cQ, cR, cS, cT, cU, v, cV int32
	var cW, cX, cY, cZ, ap, aq, bg, bh, bi, c0, c1, c2, c3, c4, c5, c6 int32
	var ar, c7, c8, bj, as, at, c9, bk, bl, bm, bn, o, au, av, aw, bo int32
	var da, bp, db, ax, bq, O, ay, az, w, aA, dc, br, bs, dd, de, P int32
	var df, Q, dg, bt, dh, bu, di, bv, bw, dj, dk, dl, dm, dn, do, x int32
	var dp, dq, dr, bx, ds, aB, dt, by, e, du, bz, d, y, dv, R, z int32
	var dw, A, dx, dy, dz, dA, dB, h, dC, dD, dE, dF, dG, dH, dI, aC int32
	var B, aD, bA, bB, S, T, dJ, dK, dL, dM, dN, dO, dP, U, dQ, dR int32
	var bC, V, W, dS, dT, X, dU, bD, bE, dV, dW, C, dX, bF, Y, dY int32
	var bG, dZ, bH, d0, p, d1, bI, d2, bJ, aE, aF, d3, d4, d5, aG, d6 int32
	var aH, aI, aJ, aK, aL, d7, d8, d9, ea, eb, ec, i, ed, ee, ef, bK int32
	var bL, eg, Z, eh, aM, aN, ei, bM, aa, bN, ab, aO, ej, ac, bO, ad int32
	var D, ae, ek, j, el, em, en, eo, ep, E, eq, er, es, et, eu, aP int32
	var aQ, bP, bQ, bR, ev, ew, ex, ey, ez, eA, eB, aR, eC, eD, bS, aS int32
	var aT, eE, bT, bU, bV, bW, q, aU, aV, aW, bX, eF, bY, eG, aX, bZ int32
	var af, aY, aZ, F, a0, eH, b0, b1, eI, eJ, ag, eK, ah, eL, b2, eM int32
	var b3, eN, b4, b5, eO, eP, eQ, eR, eS, eT, G, eU, eV, eW, b6, eX int32
	var b7, eY, ai, eZ, b8, b9, ca, e0, cb, a1, aj, a2, a3, e1, ak, a4 int32
	var a5, a6, e2, cc, e3, e4, e5, e6, e7, cd, e8, e9, a7, ce, fa, fb int32
	var fc, fd, fe, ff, fg, cf, fh, fi, al, fj, a8, a9, fk, cg, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ch, ft, fu, fv, fw, fx, ci, cj, ck, cl int32
	var fy, cm, fz, fA, fB, fC, fD, fE, fF, cn, fG, fH, fI, fJ, fK, fL int32
	var fM, co, fN, fO, cp, cq, ba, fP, cr, fQ, fR, fS, fT, fU, fV, fW int32
	var cs, fX, fY, fZ, f0, f1, f2, f3, H, I, J, K, L, f4, f5, f6 int32
	var f7, f8, f9, k, ga, gb, gc int32
	am = 0
	ct = m.G1
	if ct == 2 {
		goto l
	}
	N = l0
	r = l1
	s = l2
	an = l3
	bb = l4
	bc = am
	bd = am
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	l = am
o:
	cM = m.G1
	if cM == 0 {
		goto p
	}
	c = bb
	t = bc
	n = bd
q:
	cO = m.G1
	if cO == 0 {
		goto r
	}
	u = N
s:
	cP = m.G1
	be = 0
	if base.B2i32(cP == be)|base.B2i32(l == be) != 0 {
		goto t
	}
	aB = s
u:
	dt = m.G1
	if dt == 0 {
		a1 = u
		aj = aB
		a2 = c
		a3 = t
		goto v
	}
	by = u
	e = aB
w:
	du = m.G1
	if du == 0 {
		goto x
	}
	d = by
	y = t
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	R = c
	z = y
A:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	Z = R
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	aM = Z
	aN = z
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	bN = aM
G:
	ab = bN
	aO = aN
H:
	ej = m.G1
	if ej == 0 {
		goto I
	}
	bO = e
J:
	ad = bO
	D = ab
	ae = aO
e:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	b7 = ad
L:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	cb = d
N:
	a1 = cb
	aj = b7
	a2 = D
	a3 = ae
v:
	e1 = m.G1
	if e1 == 0 {
		goto O
	}
	ak = a1
	a4 = aj
	a5 = a2
	a6 = a3
P:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
R:
	fx = m.G1
	if fx == 0 {
		goto S
	}
	ci = ak
	cj = a4
	ck = a5
	cl = a6
T:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
V:
	f3 = m.G1
	if f3 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 28
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = cy
	r = cE
	s = cz
	an = cA
	bb = cB
	bc = cC
	bd = cD
	goto m
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = L
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 28
	m.StepsLeft = b
	return 0
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	l = cL
	goto o
p:
	cN = m.G0
	ao = cN - 16
	m.G0 = ao
	c = ao
	t = base.B2i32(s != 1)
	n = ao
	goto q
r:
	if t != 0 {
		by = N
		e = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	u = c + 8
	goto s
t:
	bf = 2
	g = 0
	cQ = m.G1
	if cQ == bf {
		goto X
	}
	ap = bf
	aq = u
	bg = g
	bh = g
	bi = g
Y:
	c0 = m.G1
	if c0 == 2 {
		goto Z
	}
	ar = g
aa:
	c7 = m.G1
	if c7 == 0 {
		goto ab
	}
	bn = g
	o = bg
	au = bh
	av = g
	aw = bi
	bo = g
ac:
	da = m.G1
	if da == 0 {
		goto ad
	}
	aA = o
ae:
	dc = m.G1
	br = 0
	if base.B2i32(dc == br)|base.B2i32(ar == br) != 0 {
		goto af
	}
ag:
	de = m.G1
	if de == 0 {
		goto ah
	}
	P = aA
ai:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ar == 1) != 0 {
		goto aj
	}
	bu = P
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		H = u
		I = s
		J = c
		K = t
		L = 0
		goto a
	}
	aB = bx
	goto u
X:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ap = cV
	aq = cW
	bg = cX
	bh = cZ
	bi = cY
	goto Y
g:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bw
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	bx = 0
	goto f
Z:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ar = c6
	goto aa
ab:
	c8 = m.G0
	bj = 16
	as = c8 - bj
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	c9 = *(*int32)(unsafe.Add(a, uint32(at+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(c9+bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = bl & 2147418113
	bn = base.B2i32(bm == 858980353)
	o = bk
	au = at
	av = bm
	aw = as
	bo = bl
	goto ac
ad:
	if bn != 0 {
		w = o
		goto b
	}
	if av == 1145307137 {
		w = o
		goto b
	}
	if bo&2 == 0 {
		goto am
	}
	O = o
	ay = av
an:
	if ay == 858980353 {
		w = O
		goto b
	}
	if ay == 1145307137 {
		w = O
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(O-4)))
	if az != 0 {
		P = az
		goto ai
	}
	w = az
b:
	aA = w
	goto ae
am:
	bp = o
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bp-4)))
	ax = db & -4
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bq&2 == 0 {
		bp = ax
		goto ao
	}
	O = ax
	ay = bq & 2147418113
	goto an
af:
	bs = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, bs)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bv = aA
		bw = bs
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Q = 0
	m.StepsLeft = b - 1
	dg = Fn7128(m, au, P, ap, aq, Q, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dh = m.G1
	if dh == bt {
		bv = P
		bw = bt
		goto g
	}
	bu = dg
	goto ak
al:
	m.G0 = aw + 16
	bx = bu
	goto f
x:
	bz = e + 1
	d = bz
	y = base.B2i32(uint32(bz) < 256)
	goto y
z:
	if y != 0 {
		aM = c
		aN = y
		goto E
	}
	if 1073741824 <= uint32(d) {
		ak = d
		a4 = e
		a5 = c
		a6 = y
		goto P
	}
	R = n + 4
	z = d << 2
	goto A
B:
	A = 0
	dx = m.G1
	if dx == 2 {
		goto ap
	}
	aC = R
	B = z
	aD = 1
	bA = A
	bB = A
	S = A
	T = A
aq:
	dJ = m.G1
	if dJ == 2 {
		goto ar
	}
	U = A
as:
	dQ = m.G1
	if dQ == 0 {
		goto at
	}
	V = bA
	W = bB
au:
	dS = m.G1
	if dS == 0 {
		goto av
	}
	X = aC
aw:
	dU = m.G1
	bD = 0
	if base.B2i32(dU == bD)|base.B2i32(U == bD) != 0 {
		goto ax
	}
ay:
	dW = m.G1
	if dW == 0 {
		goto az
	}
	C = X
aA:
	dX = m.G1
	if dX == 0 {
		goto aB
	}
	Y = V
aC:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(U == 1) != 0 {
		goto aD
	}
	p = Y
aE:
	d1 = m.G1
	if d1 == 0 {
		goto aF
	}
	aE = S
	aF = T
aG:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(U == 2) != 0 {
		goto aH
	}
	aG = C
aI:
	d6 = m.G1
	if d6 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = 1
	eg = m.G1
	if eg == bL {
		H = d
		I = e
		J = R
		K = z
		L = bL
		goto a
	}
	Z = bK
	goto C
ap:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 28
	dB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = dC
	B = dI
	aD = dD
	bA = dE
	bB = dF
	S = dG
	T = dH
	goto aq
d:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aL
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aK
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	bK = 0
	goto h
ar:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	U = dP
	goto as
at:
	dR = m.G0
	bC = dR - 16
	m.G0 = bC
	V = base.B2i32(0 <= B)
	W = bC
	goto au
av:
	if V != 0 {
		C = aC
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, _consts[12]))
	X = dT
	goto aw
ax:
	bE = 0
	m.StepsLeft = b - 1
	Fn2345(m, X, 16936162, bE)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aH = X
		aI = V
		aJ = S
		aK = T
		aL = bE
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bF
	Y = bF
	goto aC
aD:
	bG = 0
	m.StepsLeft = b - 1
	dZ = Fn2811(m, Y, bG, 32794, 1610612736, bG, 16)
	a = m.M
	b = m.StepsLeft
	bH = 1
	d0 = m.G1
	if d0 == bH {
		aH = C
		aI = Y
		aJ = S
		aK = T
		aL = bH
		goto d
	}
	p = dZ
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	bI = p + 12
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(d2)
	bJ = p + 4
	*(*int64)(unsafe.Add(a, uint32(bJ))) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	aE = bI
	aF = bJ
	goto aG
aH:
	m.StepsLeft = b - 1
	d4 = Fn2944(m, B)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aH = C
		aI = p
		aJ = aE
		aK = aF
		aL = 2
		goto d
	}
	aG = d4
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = B
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aD)
	m.G0 = W + 16
	bK = aG
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	ab = Z
	aO = z
	goto H
F:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bM
	aa = aM - (d<<2+15)&-16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	if e <= bM {
		ad = e
		D = aa
		ae = aN
		goto e
	}
	bN = aa
	goto G
I:
	ac = e << 2
	if ac == 0 {
		ad = ac
		D = ab
		ae = aO
		goto e
	}
	base.MemoryCopy(m, ab+4, an, ac)
	bO = ac
	goto J
K:
	j = 0
	el = m.G1
	if el == 2 {
		goto aK
	}
	aP = d
	aQ = D
	bP = j
	bQ = j
	bR = j
aL:
	ev = m.G1
	if ev == 2 {
		goto aM
	}
	aR = j
aN:
	eC = m.G1
	if eC == 0 {
		goto aO
	}
	bW = j
	q = bP
	aU = bQ
	aV = j
	aW = bR
	bX = j
aP:
	eF = m.G1
	if eF == 0 {
		goto aQ
	}
	a0 = q
aR:
	eH = m.G1
	b0 = 0
	if base.B2i32(eH == b0)|base.B2i32(aR == b0) != 0 {
		goto aS
	}
aT:
	eJ = m.G1
	if eJ == 0 {
		goto aU
	}
	ag = a0
aV:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aR == 1) != 0 {
		goto aW
	}
	b3 = ag
aX:
	eN = m.G1
	if eN == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eX = m.G1
	if eX == 1 {
		H = d
		I = ad
		J = D
		K = ae
		L = 2
		goto a
	}
	b7 = b6
	goto L
aK:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	er = *(*int32)(unsafe.Add(a, uint32(E)+4))
	es = *(*int32)(unsafe.Add(a, uint32(E)+8))
	et = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aP = eq
	aQ = er
	bP = es
	bQ = eu
	bR = et
	goto aL
j:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = b5
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aU
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	b6 = 0
	goto i
aM:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aR = eB
	goto aN
aO:
	eD = m.G0
	bS = 16
	aS = eD - bS
	m.G0 = aS
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aT
	eE = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	bT = *(*int32)(unsafe.Add(a, uint32(eE+bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = bU & 2147418113
	bW = base.B2i32(bV == 858980353)
	q = bT
	aU = aT
	aV = bV
	aW = aS
	bX = bU
	goto aP
aQ:
	if bW != 0 {
		F = q
		goto c
	}
	if aV == 1145307137 {
		F = q
		goto c
	}
	if bX&2 == 0 {
		goto aZ
	}
	af = q
	aY = aV
a0:
	if aY == 858980353 {
		F = af
		goto c
	}
	if aY == 1145307137 {
		F = af
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(af-4)))
	if aZ != 0 {
		ag = aZ
		goto aV
	}
	F = aZ
c:
	a0 = F
	goto aR
aZ:
	bY = q
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bY-4)))
	aX = eG & -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bZ&2 == 0 {
		bY = aX
		goto a1
	}
	af = aX
	aY = bZ & 2147418113
	goto a0
aS:
	b1 = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, b1)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		b4 = a0
		b5 = b1
		goto j
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ah = 0
	m.StepsLeft = b - 1
	eL = Fn7128(m, aU, ag, aP, aQ, ah, ah, ah, ah)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eM = m.G1
	if eM == b2 {
		b4 = ag
		b5 = b2
		goto j
	}
	b3 = eL
	goto aX
aY:
	m.G0 = aW + 16
	b6 = b3
	goto i
M:
	ai = n + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eZ == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9
	if b8 == b9 {
		goto k
	}
	ca = b8 + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, e0)
	a = m.M
	b = m.StepsLeft
k:
	cb = ai
	goto N
O:
	if aj == 10 {
		ci = a1
		cj = aj
		ck = a2
		cl = a3
		goto T
	}
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
Q:
	cc = 0
	e3 = m.G1
	if e3 == 2 {
		goto a2
	}
	a7 = ak
	ce = cc
a3:
	fa = m.G1
	if fa == 2 {
		goto a4
	}
	cf = cc
a5:
	fh = m.G1
	if fh == 0 {
		goto a6
	}
	a8 = a7
	a9 = ce
a7:
	fk = m.G1
	cg = 0
	if base.B2i32(fk == cg)|base.B2i32(cf == cg) != 0 {
		goto a8
	}
a9:
	fm = m.G1
	if fm == 0 {
		goto ba
	}
bb:
	fw = m.G1
	if fw == 1 {
		H = ak
		I = a4
		J = a5
		K = a6
		L = 3
		goto a
	}
	goto R
a2:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	a7 = e8
	ce = e9
	goto a3
bc:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = a8
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = a9
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	goto bb
a4:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	cf = fg
	goto a5
a6:
	fi = m.G0
	al = fi - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al))) = a7
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 4
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	a8 = fj
	a9 = al
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2345(m, a8, 16929902, a9)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cm = 0
	fz = m.G1
	if fz == 2 {
		goto bd
	}
	cn = cm
be:
	fG = m.G1
	if fG == 2 {
		goto bf
	}
	co = cm
bg:
	fN = m.G1
	if fN == 0 {
		goto bh
	}
	ba = cn
bi:
	fP = m.G1
	cr = 0
	if base.B2i32(fP == cr)|base.B2i32(co == cr) != 0 {
		goto bj
	}
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
bm:
	f2 = m.G1
	if f2 == 1 {
		H = ci
		I = cj
		J = ck
		K = cl
		L = 4
		goto a
	}
	goto V
bd:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cn = fF
	goto be
bn:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + cs
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ba
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + cs
	goto bm
bf:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	co = fM
	goto bg
bh:
	fO = m.G0
	cp = fO - 16
	m.G0 = cp
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = cq
	ba = cq
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn7207(m, ba, 2)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, by, bz, bA, bB, bC, E, bD, bE, bF, bG, u, F, G, aM, bH int32
	var bI, bJ, bK, bL, bM, bN, h, bO, bP, aN, aO, i, c, bQ, aP, aQ int32
	var aR, bR, H, ae, af, ag, ah, ai, bS, aS, bT, bU, I, e, J, bV int32
	var bW, K, bX, bY, bZ, b0, b1, L, b2, b3, b4, b5, N, aj, ak, al int32
	var b6, b7, b8, b9, ca, cb, cc, am, cd, ce, O, cf, aT, aU, cg, ch int32
	var v, ci, cj, ck, cl, an, ao, ap, cm, cn, aV, co, aW, cp, aX, aY int32
	var aZ, a0, a1, cq, cr, cs, ct, cu, cv, P, cw, cx, cy, a2, a3, cz int32
	var aq, cA, cB, Q, w, cC, cD, cE, R, cF, S, k, cG, ar, cH, cI int32
	var cJ, cK, cL, l, cM, cN, cO, cP, cQ, cR, j, T, as, U, a4, a5 int32
	var cS, cT, cU, cV, cW, cX, cY, a6, cZ, c0, a7, V, d, c1, a8, a9 int32
	var c2, ba, at, au, av, c3, bb, c4, c5, aw, c6, c7, c8, ax, c9, da int32
	var db, dc, dd, de, df, n, dg, dh, di, bc, dj, bd, dk, x, dl, ay int32
	var dm, dn, do, dp, dq, W, dr, ds, dt, du, f, y, be, bf, dv, dw int32
	var dx, dy, dz, dA, dB, o, dC, dD, dE, z, X, dF, bg, dG, dH, Y int32
	var dI, dJ, p, dK, dL, bh, dM, g, dN, az, dO, aA, bi, aB, dP, dQ int32
	var dR, aC, dS, aD, bj, dT, bk, Z, dU, dV, dW, dX, aE, dY, dZ, d0 int32
	var A, B, C, D, d1, d2, d3, d4, d5, d6, aa, d7, d8, d9, bl, ea int32
	var aF, eb, bm, bn, bo, ec, ed, bp, bq, ab, br, ee, aG, ef, bs, eg int32
	var eh, ei, ej, ek, aH, el, em, en, ac, aI, aJ, eo, ep, eq, er, es int32
	var et, eu, ev, bt, bu, ew, ex, bv, ey, ez, eA, eB, eC, eD, eE, aK int32
	var eF, eG, eH, bw, eI, bx, eJ, q, r, s, t, eK, eL, eM, eN, eO int32
	var eP, ad, eQ, eR, eS int32
	aL = 0
	by = m.G1
	if by == 2 {
		goto k
	}
	u = l0
	F = l1
	G = l2
	aM = aL
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	h = aL
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	i = G
	c = aM
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	ag = u
	ah = F
	ai = i
r:
	bS = m.G1
	aS = 0
	if base.B2i32(bS == aS)|base.B2i32(h == aS) != 0 {
		goto s
	}
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	I = ag
	e = ah
	J = ai
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aq = I
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	Q = aq
	w = J
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	R = Q
D:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	S = R
	k = w
F:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	bd = S
H:
	dk = m.G1
	if dk != 0 {
		goto I
	}
	x = c + 31
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	aF = e
L:
	eb = m.G1
	if eb == 0 {
		bq = x
		ab = aF
		br = k
		goto M
	}
	bm = x
	bn = aF
	bo = k
N:
	ec = m.G1
	if ec == 0 {
		goto O
	}
	bp = bn
P:
	bq = bm
	ab = bp
	br = bo
M:
	ee = m.G1
	if ee != 0 {
		goto Q
	}
	aG = c + 20
R:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	bx = ab
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = bD
	F = bG
	G = bE
	aM = bF
	goto l
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = t
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = c
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	m.StepsLeft = b
	return 0
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	h = bN
	goto n
o:
	bP = m.G0
	aN = bP - 48
	m.G0 = aN
	if G != 0 {
		goto V
	}
	aO = 2
W:
	i = aO
	c = aN
	goto p
V:
	aO = G
	goto W
q:
	if F != 0 {
		I = u
		e = F
		J = i
		goto v
	}
	if i == 2 {
		H = 16976656
		ae = i
		goto c
	}
	aP = i + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aR = base.B2i32(aQ&32 == 0)
	if aQ&32 == 0 {
		H = aP
		ae = aR
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aP)))
	H = bR
	ae = aR
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if u != 0 {
		goto X
	}
	af = 16935035
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = af
	ah = H
	ai = ae
	goto r
X:
	af = u
	goto Y
s:
	m.StepsLeft = b - 1
	Fn2365(m, 16922389, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = ag
		r = ah
		s = ai
		t = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	goto x
y:
	K = 0
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	N = I
	aj = K
	ak = K
	al = K
aa:
	b6 = m.G1
	if b6 == 2 {
		goto ab
	}
	am = K
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	O = N
ae:
	cf = m.G1
	aT = 0
	if base.B2i32(cf == aT)|base.B2i32(am == aT) != 0 {
		goto af
	}
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	v = O
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	an = aj
	ao = ak
	ap = al
ak:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(am == 1) != 0 {
		goto al
	}
	aW = v
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = 1
	cz = m.G1
	if cz == a3 {
		q = I
		r = e
		s = J
		t = a3
		goto a
	}
	aq = a2
	goto z
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = b2
	aj = b5
	ak = b3
	al = b4
	goto aa
e:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a1
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aY
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	a2 = 0
	goto d
ab:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	am = cc
	goto ac
ad:
	if N != 0 {
		v = N
		goto ai
	}
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	O = ce
	goto ae
af:
	aU = 0
	m.StepsLeft = b - 1
	Fn2345(m, O, 16831967, aU)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aX = O
		aY = aj
		aZ = ak
		a0 = al
		a1 = aU
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cj = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ck = Fn8202(m, v)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
	an = ck
	ao = cl
	ap = cj
	goto ak
al:
	m.StepsLeft = b - 1
	cn = Fn5881(m, ap, v, an, ao)
	a = m.M
	b = m.StepsLeft
	aV = 1
	co = m.G1
	if co == aV {
		aX = v
		aY = an
		aZ = ao
		a0 = ap
		a1 = aV
		goto e
	}
	aW = cn
	goto am
an:
	a2 = aW
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	cB = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = cB
	w = c + 44
	goto B
C:
	m.StepsLeft = b - 1
	cD = Fn5818(m, Q, e, w)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		q = Q
		r = e
		s = w
		t = 2
		goto a
	}
	R = cD
	goto D
E:
	if R != 0 {
		bm = R
		bn = e
		bo = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	S = c + 31
	k = c + 16
	goto F
G:
	ar = 0
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	j = S
	T = 13
	as = 16882849
	U = k
	a4 = ar
	a5 = ar
ap:
	cS = m.G1
	if cS == 2 {
		goto aq
	}
	a6 = ar
ar:
	cZ = m.G1
	if cZ == 0 {
		goto as
	}
	V = a4
	d = a5
at:
	c1 = m.G1
	if c1 == 0 {
		goto au
	}
	au = T
	av = V
av:
	c3 = m.G1
	bb = 0
	if base.B2i32(c3 == bb)|base.B2i32(a6 == bb) != 0 {
		goto aw
	}
	aw = av
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
az:
	ax = aw
f:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		q = S
		r = e
		s = k
		t = 3
		goto a
	}
	bd = bc
	goto H
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	j = cM
	T = cN
	as = cO
	U = cP
	a4 = cR
	a5 = cQ
	goto ap
aB:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = av
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bc = 0
	goto g
aq:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a6 = cY
	goto ar
as:
	c0 = m.G0
	a7 = c0 - 32
	m.G0 = a7
	V = base.B2i32(j == 0)
	d = a7
	goto at
au:
	if V == 0 {
		goto aC
	}
	a9 = V
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	c2 = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3467
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba
	if j != 0 {
		goto aE
	}
	at = ba
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	au = d + 4
	av = a9
	goto av
aC:
	a8 = -1
	if T <= 0 {
		ax = a8
		goto f
	}
	a9 = a8
	goto aD
aE:
	at = T - 1
	goto aF
aw:
	m.StepsLeft = b - 1
	c4 = Fn5797(m, au, as, U)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aB
	}
	aw = c4
	goto ax
ay:
	if j == 0 {
		ax = aw
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	goto az
aA:
	m.G0 = d + 32
	bc = ax
	goto g
I:
	x = bd
	goto J
K:
	ay = 0
	dm = m.G1
	if dm == 2 {
		goto aG
	}
	f = e
	y = x
	be = ay
	bf = ay
aH:
	dv = m.G1
	if dv == 2 {
		goto aI
	}
	o = ay
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	z = be
	X = bf
aL:
	dF = m.G1
	bg = 0
	if base.B2i32(dF == bg)|base.B2i32(o == bg) != 0 {
		goto aM
	}
	Y = y
aN:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	p = X
aP:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 1) != 0 {
		goto aQ
	}
	g = Y
aR:
	dN = m.G1
	if dN != 0 {
		goto aS
	}
	az = base.B2i32(f != 26)
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	aB = az
aV:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(o == 2) != 0 {
		goto aW
	}
	aC = aB
aX:
	dS = m.G1
	if dS == 0 {
		Z = aC
		goto aY
	}
	aD = aC
h:
	bj = 1
	dT = m.G1
	if dT != 0 {
		goto aZ
	}
	bk = f<<(uint(bj)%32) | bj
a0:
	Z = bk
aY:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(o == 3) != 0 {
		goto a1
	}
a2:
	dW = m.G1
	if dW == 0 {
		goto a3
	}
	aE = Z
a4:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(o == 4) != 0 {
		goto a5
	}
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		q = x
		r = e
		s = k
		t = 4
		goto a
	}
	aF = bl
	goto L
aG:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	du = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = dr
	y = du
	be = ds
	bf = dt
	goto aH
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = D
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = C
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bl = 0
	goto i
aI:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	o = dB
	goto aJ
aK:
	dD = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	dE = Fn8202(m, y)
	a = m.M
	b = m.StepsLeft
	z = dD
	X = dE
	goto aL
aM:
	m.StepsLeft = b - 1
	dG = Fn6292(m, y, X)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		A = y
		B = z
		C = X
		D = 0
		goto b
	}
	Y = dG
	goto aN
aO:
	dJ = *(*int32)(unsafe.Add(a, _consts[34]))
	p = dJ
	goto aP
aQ:
	m.StepsLeft = b - 1
	dL = Fn1775(m, z, Y, p)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dM = m.G1
	if dM == bh {
		A = Y
		B = z
		C = p
		D = bh
		goto b
	}
	g = dL
	goto aR
aS:
	az = z
	goto aT
aU:
	if az != 0 {
		goto a8
	}
	aA = 18648072
a9:
	*(*int32)(unsafe.Add(a, uint32(aA))) = g
	aD = aA
	goto h
ba:
	bi = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		aD = bi
		goto h
	}
	aB = bi
	goto aV
a8:
	if f != 6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = g
	aA = 18648068
	goto a9
aW:
	m.StepsLeft = b - 1
	dQ = Fn1621(m, f)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		A = g
		B = aB
		C = p
		D = 2
		goto b
	}
	aC = dQ
	goto aX
aZ:
	bk = aD
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn6911(m, g, 16825212, Z)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		A = g
		B = Z
		C = p
		D = 3
		goto b
	}
	goto a2
a3:
	dX = *(*int32)(unsafe.Add(a, _consts[32]))
	aE = dX
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5825(m, aE, f, g)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		A = g
		B = aE
		C = p
		D = 4
		goto b
	}
	goto a6
a7:
	bl = g
	goto i
O:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = ed
	goto P
Q:
	aG = bq
	goto R
S:
	bs = 2
	eg = m.G1
	if eg == bs {
		goto bb
	}
	ac = bs
	aI = aG
	aJ = ab
bc:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto bd
	}
	bt = 0
be:
	if base.B2i32(eo == 0)|base.B2i32(bt == 0) != 0 {
		goto bf
	}
	bv = ac
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eI = m.G1
	if eI == 1 {
		q = aG
		r = ab
		s = br
		t = 5
		goto a
	}
	bx = bw
	goto T
bb:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ac = el
	aI = em
	aJ = en
	goto bc
bi:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bu
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bw = 0
	goto j
bd:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bt = ev
	goto be
bf:
	bu = 0
	m.StepsLeft = b - 1
	ew = Fn4439(m, ac, aI, aJ, bu)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bi
	}
	bv = ew
	goto bg
bh:
	bw = bv
	goto j
U:
	m.G0 = c + 48
	m.StepsLeft = b
	return bx
}
func Fn2545(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cC, cD, cE, cF, cG, t, cH, cI, cJ, cK, cL, P, br, bs, av int32
	var u, cM, cN, cO, cP, cQ, cR, cS, e, cT, bt, bu, Q, c, cU, bv int32
	var h, cV, cW, cX, cY, cZ, R, c0, c1, c2, c3, i, bw, bx, by, c4 int32
	var c5, c6, c7, c8, c9, da, bz, db, dc, aw, S, dd, de, bA, bB, bC int32
	var bD, T, ax, ay, bE, df, U, dg, dh, bF, v, V, di, bG, dj, bH int32
	var dk, dl, az, dm, bI, dn, do, dp, bJ, aA, dq, dr, ds, dt, du, dv int32
	var dw, W, dx, dy, dz, bK, dA, j, dB, aB, dC, dD, w, dE, dF, X int32
	var dG, dH, dI, dJ, dK, x, dL, dM, dN, dO, dP, aC, Y, bL, aD, bM int32
	var dQ, dR, dS, dT, dU, dV, dW, aE, dX, bN, aF, aG, aH, dY, bO, dZ int32
	var d0, k, d1, bP, d2, d3, bQ, aI, d4, bR, d5, d6, bS, bT, bU, d7 int32
	var d8, d9, ea, eb, ec, y, ed, ee, ef, bV, bW, eg, aJ, eh, z, ei int32
	var bX, ej, aK, ek, aL, aM, el, em, aN, en, bY, Z, aa, eo, aO, ep int32
	var bZ, A, aP, ab, B, eq, C, b0, ac, er, aQ, D, es, aR, b1, et int32
	var eu, aS, b2, ev, ew, aT, b3, ex, ey, b4, ad, ez, aU, aV, ae, af int32
	var ag, eA, ah, eB, eC, eD, eE, eF, E, eG, eH, eI, eJ, eK, aW, ai int32
	var b5, aX, b6, eL, eM, eN, eO, eP, eQ, eR, aY, eS, b7, aZ, a0, a1 int32
	var eT, b8, eU, eV, l, eW, b9, eX, eY, ca, a2, eZ, cb, e0, e1, cc int32
	var cd, ce, e2, e3, e4, e5, e6, e7, F, e8, e9, fa, cf, fb, a3, fc int32
	var aj, ak, al, fd, fe, am, ff, an, fg, fh, fi, fj, fk, G, fl, fm int32
	var fn, fo, fp, a4, ao, cg, a5, ch, fq, fr, fs, ft, fu, fv, fw, a6 int32
	var fx, ci, a7, a8, a9, fy, cj, fz, fA, n, fB, ck, fC, fD, cl, ba int32
	var fE, cm, fF, fG, cn, co, cp, fH, fI, fJ, fK, fL, fM, H, fN, fO int32
	var fP, cq, fQ, cr, f, I, ap, fR, fS, cs, ct, fT, J, fU, fV, fW int32
	var fX, fY, K, fZ, f0, f1, f2, f3, d, bb, cu, bc, bd, f4, f5, f6 int32
	var f7, f8, f9, ga, aq, gb, gc, be, g, gd, cv, ge, gf, ar, gg, cw int32
	var bf, as, gh, gi, cx, gj, cy, gk, gl, gm, cz, gn, at, au, L, gp int32
	var bg, gq, gr, bh, gs, bi, bj, cA, gt, gu, bk, bl, gv, cB, gw, gx int32
	var gy, bm, bn, bo, bp, bq, gz, gA, gB, gC, gD, gE, N, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, gN, o, p, q, r, gO, gP, gQ, gR, gS, gT int32
	var O, gU, gV, gW int32
	_, _ = gw, gL
	s = 0
	cC = m.G1
	if cC == 2 {
		goto s
	}
	P = l0
	br = s
	bs = s
	av = s
	u = s
t:
	cM = m.G1
	if cM == 2 {
		goto u
	}
	e = s
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	Q = br
	c = bs
x:
	cU = m.G1
	bv = 0
	if base.B2i32(cU == bv)|base.B2i32(e == bv) != 0 {
		goto y
	}
	j = Q
z:
	dB = m.G1
	if dB != 0 {
		goto A
	}
	aB = base.B2i32(j == 2)
B:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	w = aB
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	aJ = j
H:
	eh = m.G1
	if eh == 0 {
		f = aJ
		I = w
		ap = u
		goto f
	}
	z = aJ
I:
	ei = m.G1
	if ei == 0 {
		goto J
	}
	ab = w
	B = u
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	ae = z
	af = ab
	ag = B
M:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	a3 = ae
O:
	fc = m.G1
	if fc == 0 {
		f = a3
		I = af
		ap = ag
		goto f
	}
	aj = a3
	ak = af
	al = ag
g:
	fd = m.G1
	if fd == 0 {
		goto P
	}
	am = aj
Q:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	cr = am
S:
	f = cr
	I = ak
	ap = al
f:
	fR = m.G1
	fS = m.G1
	if fS != 0 {
		goto T
	}
	if f == 2 {
		goto b
	}
	cs = base.B2i32(P != 2)
U:
	if cs != 0 {
		goto V
	}
	ct = 1
W:
	if ct != 0 {
		goto X
	}
Y:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
b:
	gN = m.G1
	if gN == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
s:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	P = cH
	br = cL
	bs = cI
	av = cJ
	u = cK
	goto t
a:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = r
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = q
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 20
	m.StepsLeft = b
	return
u:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	e = cS
	goto v
w:
	bt = m.G0
	bu = bt + -64
	m.G0 = bu
	Q = bt + -8
	c = bu
	goto x
y:
	h = 0
	cV = m.G1
	if cV == 2 {
		goto ac
	}
	i = Q
	bw = h
	bx = h
	by = h
ad:
	c4 = m.G1
	if c4 == 2 {
		goto ae
	}
	bz = h
af:
	db = m.G1
	if db == 0 {
		goto ag
	}
	bD = h
	T = bw
	ax = bx
	ay = by
	bE = h
ah:
	df = m.G1
	if df == 0 {
		goto ai
	}
	v = T
	V = ay
aj:
	di = m.G1
	if v != 0 {
		goto ak
	}
	bG = 1
al:
	if bG != 0 {
		goto am
	}
	bI = v
an:
	dn = m.G1
	if dn == 0 {
		goto ao
	}
	bJ = bI
ap:
	aA = bJ
h:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		o = Q
		p = av
		q = u
		r = 0
		goto a
	}
	j = bK
	goto z
ac:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	i = c0
	bw = c2
	bx = c3
	by = c1
	goto ad
ar:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ax
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bK = 0
	goto i
ae:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bz = da
	goto af
ag:
	dc = m.G0
	aw = dc - 16
	m.G0 = aw
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = S
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	de = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bA = 2
	bB = dd + de<<(uint(bA)%32)
	bC = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bD = bB
	T = bA
	ax = aw
	ay = bC
	bE = base.B2i32(uint32(bB) <= uint32(bC))
	goto ah
ai:
	if bE == 0 {
		goto as
	}
at:
	if i == 0 {
		aA = T
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aA = T
	goto h
au:
	v = base.B2i32(i == 0)
	V = U
	goto aj
as:
	U = ay
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U+16)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if dh&128 == 0 {
		goto au
	}
	bF = U + 28
	if uint32(bF) < uint32(bD) {
		U = bF
		goto av
	}
	goto at
ak:
	bG = di
	goto al
am:
	dj = m.G1
	bH = 0
	if base.B2i32(dj == bH)|base.B2i32(bz == bH) != 0 {
		goto aw
	}
	az = v
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
az:
	bI = az
	goto an
aw:
	m.StepsLeft = b - 1
	dk = Fn7396(m, V)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto ar
	}
	az = dk
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	goto az
ao:
	do = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	dp = Fn4020(m, do)
	a = m.M
	b = m.StepsLeft
	bJ = dp
	goto ap
aq:
	m.G0 = ax + 16
	bK = aA
	goto i
A:
	aB = av
	goto B
C:
	if aB != 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = dD
	goto D
E:
	if w != 0 {
		z = j
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto F
G:
	X = 0
	dG = m.G1
	if dG == 2 {
		goto aA
	}
	aC = 16956798
	Y = c
	bL = X
	aD = X
	bM = X
aB:
	dQ = m.G1
	if dQ == 2 {
		goto aC
	}
	aE = X
aD:
	dX = m.G1
	if dX == 0 {
		goto aE
	}
	aG = bL
	aH = bM
aF:
	dY = m.G1
	bO = 0
	if base.B2i32(dY == bO)|base.B2i32(aE == bO) != 0 {
		goto aG
	}
	k = aG
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	aI = aD
aJ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aE == 1) != 0 {
		goto aK
	}
aL:
	d6 = m.G1
	if d6 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bW = 1
	eg = m.G1
	if eg == bW {
		o = j
		p = w
		q = u
		r = bW
		goto a
	}
	aJ = bV
	goto H
aA:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aC = dL
	Y = dP
	bL = dM
	aD = dN
	bM = dO
	goto aB
k:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bU
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aH
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	bV = 0
	goto j
aC:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aE = dW
	goto aD
aE:
	bN = m.G0
	aF = bN - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = Y
	aG = bN
	aH = aF
	goto aF
aG:
	m.StepsLeft = b - 1
	dZ = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bS = aG
		bT = aD
		bU = 0
		goto k
	}
	k = dZ
	goto aH
aI:
	bP = k + 16
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if d2&32 != 0 {
		goto aN
	}
	bQ = bP
aO:
	aI = bQ
	goto aJ
aN:
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = d3
	goto aO
aK:
	m.StepsLeft = b - 1
	Fn5799(m, k, aI, aC, Y)
	a = m.M
	b = m.StepsLeft
	bR = 1
	d5 = m.G1
	if d5 == bR {
		bS = k
		bT = aI
		bU = bR
		goto k
	}
	goto aL
aM:
	m.G0 = aH + 16
	bV = k
	goto j
J:
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	ej = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(ej+16)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ek&2 == 0 {
		goto aP
	}
	bY = aK
aQ:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(bY-8)))
	if aa == Z {
		A = Z
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch int32(uint32(eo)>>12)&31 - 2 {
	case 0:
		goto aR
	default:
		A = Z
	case 4:
		goto aS
	}
c:
	aP = A
aT:
	ab = aP
	B = base.B2i32(aP == 0)
	goto K
aP:
	aL = aK
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL-8)))
	if aM != 0 {
		goto aV
	}
aW:
	em = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	aN = em & -4
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if en&2 == 0 {
		aL = aN
		goto aU
	}
	bY = aN
	goto aQ
aV:
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if el&126976 == 24576 {
		A = aM
		goto c
	}
	goto aW
aR:
	aO = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aO == 0 {
		A = Z
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ep&126976 == 24576 {
		goto aX
	}
	bZ = 0
aY:
	A = bZ
	goto c
aS:
	aP = aa
	goto aT
aX:
	bZ = aO
	goto aY
L:
	if B != 0 {
		aj = z
		ak = ab
		al = B
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if C == 0 {
		aj = z
		ak = C
		al = B
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ac = 0
	er = m.G0
	aQ = er - 16
	if 174 < uint32(C) {
		goto aZ
	}
	D = C
a0:
	if D == 0 {
		aU = ac
		goto l
	}
	es = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(es) <= uint32(D) {
		aU = ac
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	b1 = aR + 20
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if et&1 == 0 {
		goto a1
	}
	aS = b1
a2:
	b2 = int32(uint32(D) >> 9)
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(ev) <= uint32(b2) {
		ad = ac
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(ew+b2<<2)))
	if aT == 0 {
		ad = ac
		goto m
	}
	b3 = aT + 20
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if ex&1 != 0 {
		goto a3
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = ey
a4:
	ad = b4 + D&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aQ + 12
	if ad == 0 {
		goto a5
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	aU = ez
l:
	aV = aU
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	ae = c + 32
	af = aV
	ag = b0
	goto M
aZ:
	D = int32(uint32(C) >> 4)
	goto a0
a1:
	eu = *(*int32)(unsafe.Add(a, uint32(b1)))
	aS = eu
	goto a2
a3:
	b4 = b3
	goto a4
a5:
	aV = 0
	goto a6
N:
	ah = 0
	eB = m.G1
	if eB == 2 {
		goto a7
	}
	aW = 16956737
	ai = ae
	b5 = ah
	aX = ah
	b6 = ah
a8:
	eL = m.G1
	if eL == 2 {
		goto a9
	}
	aY = ah
ba:
	eS = m.G1
	if eS == 0 {
		goto bb
	}
	a0 = b5
	a1 = b6
bc:
	eT = m.G1
	b8 = 0
	if base.B2i32(eT == b8)|base.B2i32(aY == b8) != 0 {
		goto bd
	}
	l = a0
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	a2 = aX
bg:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aY == 1) != 0 {
		goto bh
	}
bi:
	e1 = m.G1
	if e1 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fb = m.G1
	if fb == 1 {
		o = ae
		p = af
		q = ag
		r = 2
		goto a
	}
	a3 = cf
	goto O
a7:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 20
	eF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	eH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aW = eG
	ai = eK
	b5 = eH
	aX = eI
	b6 = eJ
	goto a8
o:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = ce
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a1
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	cf = 0
	goto n
a9:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	aY = eR
	goto ba
bb:
	b7 = m.G0
	aZ = b7 - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ai
	a0 = b7
	a1 = aZ
	goto bc
bd:
	m.StepsLeft = b - 1
	eU = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		cc = a0
		cd = aX
		ce = 0
		goto o
	}
	l = eU
	goto be
bf:
	b9 = l + 16
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if eX&32 != 0 {
		goto bk
	}
	ca = b9
bl:
	a2 = ca
	goto bg
bk:
	eY = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = eY
	goto bl
bh:
	m.StepsLeft = b - 1
	Fn5799(m, l, a2, aW, ai)
	a = m.M
	b = m.StepsLeft
	cb = 1
	e0 = m.G1
	if e0 == cb {
		cc = l
		cd = a2
		ce = cb
		goto o
	}
	goto bi
bj:
	m.G0 = a1 + 16
	cf = l
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	fe = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fe
	am = c + 16
	goto Q
R:
	an = 0
	fg = m.G1
	if fg == 2 {
		goto bm
	}
	a4 = 16956727
	ao = am
	cg = an
	a5 = an
	ch = an
bn:
	fq = m.G1
	if fq == 2 {
		goto bo
	}
	a6 = an
bp:
	fx = m.G1
	if fx == 0 {
		goto bq
	}
	a8 = cg
	a9 = ch
br:
	fy = m.G1
	cj = 0
	if base.B2i32(fy == cj)|base.B2i32(a6 == cj) != 0 {
		goto bs
	}
	n = a8
bt:
	fB = m.G1
	if fB == 0 {
		goto bu
	}
	ba = a5
bv:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a6 == 1) != 0 {
		goto bw
	}
bx:
	fG = m.G1
	if fG == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fQ = m.G1
	if fQ == 1 {
		o = am
		p = ak
		q = al
		r = 3
		goto a
	}
	cr = cq
	goto S
bm:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	fm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = fl
	ao = fp
	cg = fm
	a5 = fn
	ch = fo
	goto bn
q:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cp
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a9
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	cq = 0
	goto p
bo:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a6 = fw
	goto bp
bq:
	ci = m.G0
	a7 = ci - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ao
	a8 = ci
	a9 = a7
	goto br
bs:
	m.StepsLeft = b - 1
	fz = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		cn = a8
		co = a5
		cp = 0
		goto q
	}
	n = fz
	goto bt
bu:
	ck = n + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if fC&32 != 0 {
		goto bz
	}
	cl = ck
bA:
	ba = cl
	goto bv
bz:
	fD = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fD
	goto bA
bw:
	m.StepsLeft = b - 1
	Fn5799(m, n, ba, a4, ao)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fF = m.G1
	if fF == cm {
		cn = n
		co = ba
		cp = cm
		goto q
	}
	goto bx
by:
	m.G0 = a9 + 16
	cq = n
	goto p
T:
	cs = I
	goto U
V:
	ct = fR
	goto W
X:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 4) != 0 {
		goto bB
	}
bC:
	gJ = m.G1
	if gJ == 0 {
		goto b
	}
	goto Y
bB:
	J = 0
	fU = m.G1
	if fU == 2 {
		goto bD
	}
	d = f
	bb = J
	cu = J
	bc = J
	bd = J
bE:
	f4 = m.G1
	if f4 == 2 {
		goto bF
	}
	aq = J
bG:
	gb = m.G1
	if gb == 0 {
		goto bH
	}
	g = cu
bI:
	gd = m.G1
	cv = 0
	if base.B2i32(gd == cv)|base.B2i32(aq == cv) != 0 {
		goto bJ
	}
	ar = bb
bK:
	gg = m.G1
	if gg == 0 {
		goto bL
	}
	bf = bc
	as = bd
bM:
	gh = m.G1
	if gh == 0 {
		goto bN
	}
	at = d
	au = ar
	L = bf
bO:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(aq == 1) != 0 {
		goto bP
	}
	bh = at
bQ:
	gs = m.G1
	if gs == 0 {
		goto bR
	}
	bi = bh
	bj = au
	cA = L
bS:
	gt = m.G1
	if gt == 0 {
		goto bT
	}
	bk = bi
	bl = cA
bU:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(aq == 2) != 0 {
		goto bV
	}
d:
	gy = m.G1
	if gy == 0 {
		goto bW
	}
r:
	gI = m.G1
	if gI == 1 {
		o = f
		p = I
		q = ap
		r = 4
		goto a
	}
	goto bC
bD:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(K)))
	f0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = fZ
	bb = f3
	cu = f0
	bc = f1
	bd = f2
	goto bE
e:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bq
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bp
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 20
	goto r
bF:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	aq = ga
	goto bG
bH:
	gc = m.G0
	be = gc - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = d
	g = be
	goto bI
bJ:
	m.StepsLeft = b - 1
	ge = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bm = d
		bn = bb
		bo = bc
		bp = bd
		bq = 0
		goto e
	}
	ar = ge
	goto bK
bL:
	cw = *(*int32)(unsafe.Add(a, _consts[38]))
	bf = cw
	as = base.B2i32(ar == cw)
	goto bM
bN:
	if as == 0 {
		goto bX
	}
bY:
	cy = d + 16
	gk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gl&32 != 0 {
		goto bZ
	}
	cz = cy
b0:
	gn = *(*int32)(unsafe.Add(a, _consts[39]))
	at = gn
	au = cz
	L = gk
	goto bO
bX:
	gi = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(gi+8)))
	gj = base.B2i32(0 <= cx)
	if 0 <= cx {
		bi = d
		bj = ar
		cA = gj
		goto bS
	}
	goto bY
bZ:
	gm = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = gm
	goto b0
bP:
	bg = 1
	m.StepsLeft = b - 1
	gq = Fn8174(m, au, bg, L, at)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == bg {
		bm = at
		bn = au
		bo = L
		bp = as
		bq = bg
		goto e
	}
	bh = gq
	goto bQ
bR:
	if uint32(L) <= uint32(bh) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 8
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bi
	gu = *(*int32)(unsafe.Add(a, _consts[40]))
	bk = gu
	bl = g + 12
	goto bU
bV:
	cB = 1
	m.StepsLeft = b - 1
	gw = Fn7065(m, bj, bk, cB, bl)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == cB {
		bm = bk
		bn = bj
		bo = bl
		bp = as
		bq = 2
		goto e
	}
	goto d
bW:
	m.G0 = g + 16
	goto r
Z:
	m.StepsLeft = b - 1
	gL = Fn5990(m, P, f)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		o = f
		p = I
		q = ap
		r = 5
		goto a
	}
	goto b
aa:
	m.G0 = c - -64
	goto ab
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, a8, a9, ba, bb, bc, i, bd, be, bf, bg, bh, bi, au, U, d int32
	var c, w, V, bj, bk, bl, bm, bn, bo, bp, p, bq, br, av, f, bs int32
	var aw, W, bt, bu, bv, bw, bx, x, by, bz, bA, bB, j, y, ax, ay int32
	var bC, bD, bE, bF, bG, bH, bI, X, bJ, bK, az, q, g, bL, bM, aA int32
	var bN, bO, aB, z, bP, aC, bQ, bR, Y, Z, bS, aD, bT, bU, aE, aF int32
	var aG, aH, bV, bW, bX, bY, bZ, b0, A, b1, b2, b3, aI, b4, B, b5 int32
	var aJ, aa, h, b6, b7, aK, aL, b8, b9, ab, ac, ad, C, D, ae, af int32
	var ca, ag, cb, cc, cd, ce, cf, ah, cg, ch, ci, e, aM, aN, cj, ck int32
	var cl, cm, cn, co, cp, r, cq, cr, aO, E, k, cs, ct, cu, s, cv int32
	var aP, cw, aQ, cx, cy, ai, cz, t, cA, aR, cB, aS, cC, aj, cD, F int32
	var cE, cF, cG, aT, cH, cI, aU, G, aV, cJ, cK, cL, aW, cM, H, I int32
	var J, cN, cO, cP, cQ, cR, cS, ak, cT, cU, cV, aX, aY, cW, al, cX int32
	var aZ, a0, am, cY, a1, a2, a3, an, l, ao, cZ, a4, a5, u, n, K int32
	var c0, c1, c2, ap, c3, L, aq, c4, c5, c6, ar, c7, as, N, v, c8 int32
	var c9, da, a6, a7, db, O, P, Q, R, S, T, dc, dd, de, df, dg int32
	var dh, o, di, dj, dk int32
	at = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	au = l0
	U = l1
	d = l2
	c = l3
	w = l4
	V = at
l:
	bj = m.G1
	if bj == 2 {
		goto m
	}
	p = at
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	f = au
p:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(p == aw) != 0 {
		goto q
	}
	B = U
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	aa = w
	h = V
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	ae = aa
	af = h
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	al = c
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	a2 = al
	a3 = ae
z:
	an = a2
	l = a3
	ao = af
d:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	u = B
	n = an
	K = ao
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	L = u
	aq = d
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	ar = n
F:
	c7 = m.G1
	if c7 == 0 {
		a7 = ar
		goto G
	}
	as = L
	N = aq
	v = ar
e:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 3) != 0 {
		goto H
	}
	a6 = v
I:
	a7 = a6
G:
	db = m.G1
	if db == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = bd
	U = bi
	d = be
	c = bf
	w = bg
	V = bh
	goto l
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = T
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = S
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	m.StepsLeft = b
	return 0
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	p = bp
	goto n
o:
	br = m.G0
	av = br - 16
	m.G0 = av
	f = av
	goto p
q:
	W = 0
	bt = m.G1
	if bt == 2 {
		goto K
	}
	j = w
	y = 16785952
	ax = W
	ay = W
L:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	X = W
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	q = ax
	g = ay
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(X == aA) != 0 {
		goto R
	}
S:
	bO = m.G1
	if bO != 0 {
		goto T
	}
	aB = base.B2i32(j != 2)
U:
	z = aB
f:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	aC = z
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	Y = j
	Z = y
Y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(X == 1) != 0 {
		goto Z
	}
aa:
	bU = m.G1
	if bU == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G1
	if b4 == 1 {
		O = U
		P = d
		Q = c
		R = w
		S = V
		T = 0
		goto a
	}
	B = aI
	goto r
K:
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
	j = by
	y = bz
	ax = bB
	ay = bA
	goto L
h:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aG
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aI = 0
	goto g
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	X = bI
	goto N
O:
	bK = m.G0
	az = bK - 32
	m.G0 = az
	q = 1
	g = az
	goto P
Q:
	switch j {
	case 0:
		goto ac
	default:
	case 6:
		z = q
		goto f
	}
	aC = q
	goto W
ac:
	z = 0
	goto f
R:
	m.StepsLeft = b - 1
	Fn2358(m, 17900416, g)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aE = j
		aF = y
		aG = q
		aH = 0
		goto h
	}
	goto S
T:
	aB = q
	goto U
V:
	m.G0 = g + 32
	aI = z
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = bR
	Z = g + 16
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 17900416, Z)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bT = m.G1
	if bT == aD {
		aE = Y
		aF = Z
		aG = aC
		aH = aD
		goto h
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	aJ = 2
	aa = aJ
	h = base.B2i32(c&-9 == aJ)
	goto t
u:
	if h != 0 {
		an = c
		l = aa
		ao = h
		goto d
	}
	b7 = base.B2i32(c == 0)
	if c == 0 {
		C = b7
		D = h
		goto c
	}
	aK = c & 3
	if aK != 0 {
		C = aK
		D = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = base.B2i32(aL&31 != 12)
	if aL&31 != 12 {
		C = b8
		D = h
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = b9 & -2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = base.B2i32(ab != 17890832)
	if ac == 0 {
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if ad != 0 {
		ab = ad
		goto ad
	}
	C = ad
	D = ac
c:
	ae = C
	af = D
	goto v
ae:
	an = c
	l = c
	ao = ac
	goto d
w:
	ag = 0
	cb = m.G1
	if cb == 2 {
		goto af
	}
	e = c
	aM = ag
	aN = ag
ag:
	cj = m.G1
	if cj == 2 {
		goto ah
	}
	r = ag
ai:
	cq = m.G1
	if cq == 0 {
		goto aj
	}
	E = aM
	k = aN
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	s = E
am:
	cv = m.G1
	if s != 0 {
		goto an
	}
	aP = 1
ao:
	if aP != 0 {
		goto ap
	}
	t = s
aq:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(r == 1) != 0 {
		goto ar
	}
	aj = e
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	F = aj
au:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(r == 2) != 0 {
		goto av
	}
	aT = F
aw:
	cH = m.G1
	if cH == 0 {
		goto ax
	}
	aU = aT
ay:
	G = aU
	aV = t
az:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(r == 3) != 0 {
		goto aA
	}
	aW = G
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = 1
	cW = m.G1
	if cW == aY {
		O = B
		P = d
		Q = c
		R = ae
		S = af
		T = aY
		goto a
	}
	al = aX
	goto x
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e = cg
	aM = ci
	aN = ch
	goto ag
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = J
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	aX = 0
	goto i
ah:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	r = cp
	goto ai
aj:
	cr = m.G0
	aO = cr - 16
	m.G0 = aO
	E = base.B2i32(e == 0)
	k = aO
	goto ak
al:
	if E != 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if ct&31 == 5 {
		G = e
		aV = E
		goto az
	}
j:
	cu = *(*int32)(unsafe.Add(a, _consts[41]))
	s = cu
	goto am
an:
	aP = cv
	goto ao
ap:
	cw = m.G1
	aQ = 0
	if base.B2i32(cw == aQ)|base.B2i32(r == aQ) != 0 {
		goto aD
	}
	ai = s
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
aG:
	t = ai
	goto aq
aD:
	m.StepsLeft = b - 1
	cx = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		H = e
		I = s
		J = 0
		goto b
	}
	ai = cx
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[41])) = ai
	goto aG
ar:
	aR = 0
	m.StepsLeft = b - 1
	cB = Fn7116(m, e, t, aR, aR, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cC = m.G1
	if cC == aS {
		H = e
		I = t
		J = aS
		goto b
	}
	aj = cB
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	F = k + 12
	goto au
av:
	m.StepsLeft = b - 1
	cF = Fn5960(m, F)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		H = F
		I = t
		J = 2
		goto b
	}
	aT = cF
	goto aw
ax:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = cI
	goto ay
aA:
	m.StepsLeft = b - 1
	cK = Fn2635(m, G)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		H = G
		I = aV
		J = 3
		goto b
	}
	aW = cK
	goto aB
aC:
	m.G0 = k + 16
	aX = aW
	goto i
y:
	aZ = 12
	a0 = f + aZ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(am+aZ)))
	if cY != 0 {
		goto aH
	}
	a1 = 2
aI:
	a2 = am
	a3 = a1
	goto z
aH:
	a1 = am
	goto aI
A:
	if B != 0 {
		goto aJ
	}
	a4 = 64
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	u = a5
	n = a4
	K = a5 & 8192
	goto B
aJ:
	a4 = 0
	goto aK
C:
	if K == 0 {
		goto aL
	}
	if u&4161536 != 32768 {
		as = u
		N = d
		v = n
		goto e
	}
	ap = d + 12
aM:
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	L = c3
	aq = ap
	goto D
aL:
	c1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if c1 != 1 {
		as = u
		N = d
		v = n
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ap = c2
	goto aM
E:
	m.StepsLeft = b - 1
	c5 = Fn2599(m, L, l, n)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		O = L
		P = aq
		Q = n
		R = l
		S = K
		T = 2
		goto a
	}
	ar = c5
	goto F
H:
	m.StepsLeft = b - 1
	c9 = Fn2600(m, N, l, v)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		O = as
		P = N
		Q = v
		R = l
		S = K
		T = 3
		goto a
	}
	a6 = c9
	goto I
J:
	m.G0 = f + 16
	m.StepsLeft = b
	return a7
}
func Fn2644(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aN, aO, aP, aQ, aR, q, aS, aT, aU, aV, c, aa, ab, C, aW int32
	var aX, aY, aZ, a0, a1, a2, g, a3, a4, ac, u, d, a5, ad, ae, af int32
	var D, a6, ag, ah, a7, a8, a9, ba, bb, bc, bd, h, be, bf, bg, bh int32
	var bi, bj, bk, E, bl, F, bm, bn, ai, aj, ak, G, bo, al, bp, bq int32
	var br, am, bs, bt, an, bu, bv, bw, bx, by, ao, bz, bA, bB, bC, bD int32
	var ap, bE, H, bF, bG, e, bH, aq, bI, bJ, bK, bL, bM, bN, bO, v int32
	var bP, bQ, bR, bS, bT, bU, bV, w, bW, ar, bX, as, bY, bZ, x, b0 int32
	var at, au, b1, b2, I, b3, av, b4, b5, b6, J, b7, b8, b9, K, L int32
	var ca, cb, cc, cd, ce, aw, cf, cg, ch, ci, cj, ax, ck, cl, cm, cn int32
	var ay, az, co, cp, cq, aA, aB, cr, cs, y, ct, cu, cv, z, cw, aC int32
	var o, r, cx, aD, cy, cz, p, cA, aE, N, aF, O, cB, cC, P, Q int32
	var cD, aG, R, cE, cF, cG, S, T, cH, cI, cJ, cK, cL, cM, U, cN int32
	var cO, cP, A, V, W, cQ, cR, cS, cT, cU, cV, cW, X, cX, aH, cY int32
	var cZ, Y, c0, aI, c1, c2, aJ, aK, c3, c4, c5, c6, c7, c8, Z, c9 int32
	var da, db, dc, dd, i, j, k, l, de, df, dg, dh, di, dj, s, dk int32
	var dl, dm int32
	var dn, f, do, dp, aL, B, aM, n int64
	t = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	c = l0
	aa = t
	ab = t
	C = t
	f = 0
k:
	aW = m.G1
	if aW == 2 {
		goto l
	}
	g = t
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	u = aa
	d = ab
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	D = u
q:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(g == ag) != 0 {
		goto r
	}
	H = D
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	e = H
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto x
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	ay = base.B2i32(cn&2 == 0)
y:
	if ay != 0 {
		goto z
	}
	az = 1
A:
	if az != 0 {
		goto B
	}
	aB = c
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	y = aB
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	z = y
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	o = z
	r = e
b:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	p = o
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	O = r
L:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	aL = f
N:
	P = p
	Q = O
	B = aL
e:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	aG = P
	R = Q
	aM = B
P:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	S = aG
	T = d
R:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
T:
	dd = m.G1
	if dd == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dn = *(*int64)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aS
	aa = aV
	ab = aT
	C = aU
	f = dn
	goto k
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = l
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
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
	g = a2
	goto m
n:
	a4 = m.G0
	ac = a4 - 144
	m.G0 = ac
	u = base.B2i32(c == 0)
	d = ac
	goto o
p:
	if u != 0 {
		o = c
		r = u
		goto b
	}
	ad = c & 3
	if ad != 0 {
		o = c
		r = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = base.B2i32(ae&31 != 11)
	if ae&31 != 11 {
		o = c
		r = af
		goto b
	}
	D = af
	goto q
r:
	ah = 0
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	h = c
W:
	be = m.G1
	if be == 2 {
		goto X
	}
	E = ah
Y:
	bl = m.G1
	if bl != 0 {
		goto Z
	}
	F = base.B2i32(h == 0)
aa:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto ab
	}
	if F != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai&2048 != 0 {
		goto c
	}
	aj = base.B2i32(ai&16415 != 16389)
ac:
	if aj != 0 {
		goto ad
	}
	ak = 1
ae:
	G = 0
	bo = m.G1
	if base.B2i32(bo == G)|base.B2i32(E == G) != 0 {
		goto af
	}
	al = G
ag:
	if al != 0 {
		goto ah
	}
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
c:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(E == 1) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G1
	if bE == 1 {
		i = c
		j = D
		k = d
		n = f
		l = 0
		goto a
	}
	H = ap
	goto s
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	h = bd
	goto W
g:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ao
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = h
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + ao
	ap = 0
	goto f
X:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	E = bk
	goto Y
Z:
	F = ah
	goto aa
ab:
	aj = F
	goto ac
ad:
	ak = bm
	goto ae
af:
	al = ak
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5918(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = 0
		goto g
	}
	goto ai
aj:
	ap = h
	goto f
ak:
	m.StepsLeft = b - 1
	Fn2455(m, h)
	a = m.M
	b = m.StepsLeft
	am = 1
	bs = m.G1
	if bs == am {
		an = am
		goto g
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bG = *(*int32)(unsafe.Add(a, uint32(H+12)))
	e = bG
	goto u
v:
	aq = 0
	bI = m.G1
	if bI == 2 {
		goto an
	}
	v = e
ao:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	w = aq
aq:
	bW = m.G1
	if bW != 0 {
		goto ar
	}
	ar = base.B2i32(v == 0)
as:
	bX = m.G1
	if bX == 0 {
		goto at
	}
	x = v
au:
	b0 = m.G1
	at = 0
	if base.B2i32(b0 == at)|base.B2i32(w == at) != 0 {
		goto av
	}
aw:
	b2 = m.G1
	if b2 == 0 {
		goto ax
	}
	I = x
ay:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(w == 1) != 0 {
		goto az
	}
aA:
	b5 = m.G1
	if b5 == 0 {
		goto aB
	}
	J = I
aC:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(w == 2) != 0 {
		goto aD
	}
aE:
	b9 = m.G1
	if b9 == 0 {
		goto aF
	}
h:
	ax = 1
	ck = m.G1
	if ck == ax {
		i = c
		j = e
		k = d
		n = f
		l = ax
		goto a
	}
	goto w
an:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	v = bO
	goto ao
d:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = L
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aw
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aw
	goto h
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	w = bV
	goto aq
ar:
	ar = aq
	goto as
at:
	if ar != 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[11]))
		x = bZ
		goto au
	}
	as = *(*int32)(unsafe.Add(a, uint32(v+8)))
	bY = base.B2i32(as < 0)
	if as < 0 {
		I = bY
		goto ay
	}
	goto h
av:
	au = 0
	m.StepsLeft = b - 1
	Fn2345(m, x, 16834645, au)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		K = x
		L = au
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	av = 1
	b4 = m.G1
	if b4 == av {
		K = I
		L = av
		goto d
	}
	goto aA
aB:
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	J = b6
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, J, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		K = J
		L = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = C
	goto y
z:
	az = cl
	goto A
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto aG
	}
	aA = c
aH:
	aB = aA
	goto C
aG:
	m.StepsLeft = b - 1
	cp = Fn3383(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = c
		j = e
		k = d
		n = f
		l = 2
		goto a
	}
	aA = cp
	goto aH
D:
	cs = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = cs
	goto E
F:
	m.StepsLeft = b - 1
	cu = Fn8043(m, y, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = y
		j = e
		k = d
		n = f
		l = 3
		goto a
	}
	z = cu
	goto G
H:
	aC = base.B2i32(z == -1)
	if z == -1 {
		aG = aC
		R = e
		aM = f
		goto P
	}
	do = *(*int64)(unsafe.Add(a, uint32(d)+48))
	P = aC
	Q = e
	B = do
	goto e
I:
	aD = 0
	m.StepsLeft = b - 1
	cy = Fn6978(m, o, 3121, aD, aD)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = o
		j = r
		k = d
		n = f
		l = 4
		goto a
	}
	p = cy
	goto J
K:
	aE = 0
	N = base.B2i32(p&1 == aE)
	if N != aE {
		O = N
		goto L
	}
	aF = p >> 1
	P = aF
	Q = N
	B = base.I64_extend_i32_s(aF)
	goto e
M:
	m.StepsLeft = b - 1
	dp = Fn4281(m, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = p
		j = O
		k = d
		n = f
		l = 5
		goto a
	}
	aL = dp
	goto N
O:
	m.G0 = d + 144
	m.StepsLeft = b
	return B
Q:
	cF = *(*int32)(unsafe.Add(a, uint32(R+24)))
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	S = cG
	T = cF
	goto R
S:
	cI = m.G1
	if cI == 2 {
		goto aI
	}
	A = 16848788
	V = S
	W = T
aJ:
	cQ = m.G1
	if cQ == 2 {
		goto aK
	}
	X = 0
aL:
	cX = m.G1
	aH = 0
	if base.B2i32(cX == aH)|base.B2i32(X == aH) != 0 {
		goto aM
	}
	Y = A
aN:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(X == 1) != 0 {
		goto aO
	}
aP:
	c2 = m.G1
	if c2 == 0 {
		goto aQ
	}
aR:
	dc = m.G1
	if dc == 1 {
		i = S
		j = R
		k = T
		n = aM
		l = 6
		goto a
	}
	goto T
aI:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	cO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(U)+8))
	A = cN
	V = cO
	W = cP
	goto aJ
i:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aK
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	goto aR
aK:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	X = cW
	goto aL
aM:
	m.StepsLeft = b - 1
	cY = Fn2451(m, A, V, W)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aJ = A
		aK = 0
		goto i
	}
	Y = cY
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2474(m, Y)
	a = m.M
	b = m.StepsLeft
	aI = 1
	c1 = m.G1
	if c1 == aI {
		aJ = Y
		aK = aI
		goto i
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
}
func Fn2738(m *base.Module, l0 int32, l1 int32) int32 {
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
	aB = Fn4423(m, d, c)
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
	if A == 17890920 {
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
	Fn2371(m, g, 17890920)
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
	if E == 17890920 {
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
	Fn2371(m, C, 17890920)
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
	Fn2372(m, j, 16795558)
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
	Fn2372(m, d, 16795558)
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
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	R = 0
	bn = m.G0
	S = bn - 16
	m.G0 = S
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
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
	as = *(*int32)(unsafe.Add(a, _consts[6]))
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
	br = Fn2800(m, U)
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
	T = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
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
	y = 16783268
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
	bN = Fn6543(m)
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
	bQ = Fn6458(m, 1833, B)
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
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	k = bU
	goto Y
Z:
	X = 1
	m.StepsLeft = b - 1
	bW = Fn8174(m, 16951607, 8, X, k)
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
	b1 = Fn8028(m, k, y, Y)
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
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	if aD == 0 {
		goto ak
	}
	n = aD
al:
	if n == 0 {
		o = n
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	if ch != 0 {
		o = n
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n+328)))
	aI = ci
am:
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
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
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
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
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = ck + 616
	cl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cl != 0 {
		aG = aF
		goto as
	}
	goto aq
ar:
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+32)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+328)))
	aH = co
	goto at
an:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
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
	cs = Fn2963(m, p, l, q, E)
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
	Fn2804(m)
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
	cO = Fn6459(m)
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
	cQ = Fn6543(m)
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
	cT = Fn6458(m, 1851, aW)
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
	cX = *(*int32)(unsafe.Add(a, _consts[39]))
	G = cX
	goto aH
aI:
	al = 1
	m.StepsLeft = b - 1
	cZ = Fn8174(m, 16961225, 34, al, G)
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
	Fn8101(m, aY)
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
	Fn2804(m)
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
func Fn2967(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, p, ak, B, q, r, C, al, f, am, an, g, ao, ap, D, aq int32
	var ar, as, at, E, au, F, c, G, H, I, J, h, d, e, K, L int32
	var i, N, O, s, P, t, j, Q, R, u, av, S, T, aw, U, ax int32
	var V, k, W, X, v, Y, w, l, Z, aa, x, ab, n, ac, ad, y int32
	var ae, z, o, af, ag, A, ay, ah, az, ai, aA int32
	aj = m.G0
	p = aj - 16
	m.G0 = p
	if l0 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if ak != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B == 0 {
		goto f
	}
	f = B
g:
	if f == 0 {
		g = f
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	if am != 0 {
		g = f
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+328)))
	c = an
h:
	if l0 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	H = G & 3
	if H == 1 {
		goto d
	}
	I = -8
	if H != 0 {
		goto i
	}
	J = I
j:
	h = G&I + J
k:
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(h) <= 8191 {
		goto l
	}
	if d == 0 {
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = T
	if T < d {
		goto m
	}
	V = 0 - d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	W = k - V
	if uint32(W) <= uint32(k) {
		goto o
	}
	X = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == v {
		goto q
	}
	Y = v
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if k != v {
		goto n
	}
	w = c + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = l - V
	if uint32(Z) <= uint32(l) {
		goto t
	}
	aa = 0
u:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == x {
		goto v
	}
	ab = x
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if l != x {
		goto s
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = n - h
	if uint32(ac) <= uint32(n) {
		goto x
	}
	ad = 0
y:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == y {
		goto z
	}
	ae = y
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if n != y {
		goto c
	}
	z = c + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	af = o - h
	if uint32(af) <= uint32(o) {
		goto C
	}
	ag = 0
D:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = base.B2i32(o == A)
	if o == A {
		goto E
	}
	ah = A
F:
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ay == 0 {
		goto B
	}
	goto a
b:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ao == 1 {
		goto G
	}
H:
	if g == 0 {
		goto I
	}
	E = g + 328
J:
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	F = au
K:
	c = F
	goto h
f:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	r = 0
	if q == r {
		g = r
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if C == 0 {
		g = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(C+12)))
	f = al
	goto g
G:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	D = ap + 616
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if aq != 0 {
		E = D
		goto J
	}
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+32)))
	at = *(*int32)(unsafe.Add(a, uint32(as+328)))
	F = at
	goto K
d:
	h = 0
	goto k
i:
	J = -4
	goto j
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = az + e
	ai = c + 4
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aA + e
	goto a
l:
	e = d - h
	*(*int32)(unsafe.Add(a, _consts[43])) = e
	if 4294950912 < uint32(e+-8192) {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = K
	if K < e {
		goto L
	}
	L = 0 - e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	N = i - L
	if uint32(N) <= uint32(i) {
		goto N
	}
	O = 0
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == s {
		goto P
	}
	P = s
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if i != s {
		goto M
	}
	t = c + 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = j - L
	if uint32(Q) <= uint32(j) {
		goto S
	}
	R = 0
T:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	av = base.B2i32(j == u)
	if j == u {
		goto U
	}
	S = u
V:
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if av == 0 {
		goto R
	}
	goto a
N:
	O = N
	goto O
P:
	P = O
	goto Q
S:
	R = Q
	goto T
U:
	S = R
	goto V
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + d
	U = c + 4
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + d
	goto c
o:
	X = W
	goto p
q:
	Y = X
	goto r
t:
	aa = Z
	goto u
v:
	ab = aa
	goto w
x:
	ad = ac
	goto y
z:
	ae = ad
	goto A
C:
	ag = af
	goto D
E:
	ah = ag
	goto F
}
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, az, aA, aB, aC, aD, o, aE, aF, aG, aH, aI, h, J, c, ae int32
	var af, aJ, aK, aL, aM, aN, aO, aP, g, aQ, aR, K, w, e, aS, ag int32
	var aT, ah, x, aU, ai, aV, aj, L, ak, aW, aX, y, d, aY, z, aZ int32
	var al, N, a0, am, p, a1, a2, a3, a4, a5, q, a6, a7, a8, a9, ba int32
	var r, i, an, ao, O, bb, bc, bd, be, bf, bg, bh, A, bi, bj, ap int32
	var bk, bl, P, f, bm, B, bn, aq, bo, bp, C, bq, br, D, bs, bt int32
	var ar, bu, Q, bv, bw, bx, R, S, T, by, as, bz, bA, bB, U, V int32
	var W, X, Y, bC, bD, bE, bF, bG, bH, s, bI, bJ, bK, bL, bM, bN int32
	var t, bO, at, bP, bQ, E, bR, bS, bT, bU, Z, bV, F, bW, u, bX int32
	var bY, bZ, au, b0, G, b1, b2, aa, b3, b4, av, ab, ac, H, b5, ad int32
	var aw, ax, b6, ay, b7, b8, j, k, l, n, b9, ca, cb, cc, cd, ce int32
	var v, cf, cg, ch int32
	_ = bz
	I = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	h = l0
	J = l1
	c = l2
	ae = I
	af = I
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	g = I
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	w = ae
	e = af
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	x = w
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	y = h
	d = x
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	z = y
r:
	aZ = m.G1
	if z != 0 {
		goto s
	}
	al = 1
t:
	N = 0
	a0 = m.G1
	if base.B2i32(a0 == N)|base.B2i32(g == N) != 0 {
		goto u
	}
	am = N
v:
	if am != 0 {
		goto w
	}
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	t = z
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	bQ = m.G1
	if bQ == 0 {
		aa = t
		goto c
	}
	E = t
C:
	bR = m.G1
	if bR|d == 0 {
		ab = E
		ac = d
		H = 6
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	Z = E
E:
	bV = m.G1
	if bV != 0 {
		goto F
	}
	F = base.B2i32(Z == 0)
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	u = F
I:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	bZ = m.G1
	if bZ == 0 {
		aa = u
		goto c
	}
	au = u
L:
	b0 = m.G1
	if b0 != 0 {
		goto M
	}
	G = e + 8
N:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	aa = G
c:
	b3 = m.G1
	if b3 != 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = b4
R:
	ab = aa
	ac = d
	H = av
d:
	b5 = m.G1
	if b5 == 0 {
		goto S
	}
	ad = ab
	aw = H
	ax = ac
T:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = aE
	J = aI
	c = aF
	ae = aG
	af = aH
	goto h
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	m.StepsLeft = b
	return 0
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto j
k:
	aR = m.G0
	K = aR - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	w = base.B2i32(2 <= uint32(h))
	e = K
	goto l
m:
	if w != 0 {
		ad = h
		aw = c
		ax = w
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = aT
Y:
	x = ah
	goto n
X:
	ah = int32(uint32(ag)>>16) & 15
	goto Y
o:
	ai = 0
	if x == ai {
		ab = h
		ac = x
		H = ai
		goto d
	}
	aV = m.G0
	aj = 16
	L = aV - aj
	m.G0 = L
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ak
	aW = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	aX = Fn6941(m, aW)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + aj
	y = base.B2i32(h == 0)
	d = base.B2i32(aX != 0)
	goto p
q:
	if y != 0 {
		E = y
		goto C
	}
	z = base.B2i32(d == 0)
	goto r
s:
	al = aZ
	goto t
u:
	am = al
	goto v
w:
	p = 0
	a1 = m.G1
	if a1 == 2 {
		goto Z
	}
	r = 16878565
	i = p
	an = p
	ao = p
	O = p
aa:
	bb = m.G1
	if bb == 2 {
		goto ab
	}
	A = p
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
	P = an
	f = ao
ae:
	bm = m.G1
	if bm == 0 {
		goto af
	}
	B = P
ag:
	bn = m.G1
	aq = 0
	if base.B2i32(bn == aq)|base.B2i32(A == aq) != 0 {
		goto ah
	}
	C = B
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
	D = O
ak:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(A == 1) != 0 {
		goto al
	}
	Q = i
am:
	bv = m.G1
	if bv == 0 {
		goto an
	}
	R = r
	S = Q
	T = C
ao:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(A == 2) != 0 {
		goto ap
	}
e:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
f:
	bL = m.G1
	if bL == 1 {
		j = z
		k = c
		l = d
		n = 0
		goto a
	}
	goto x
Z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = a6
	i = ba
	an = a7
	ao = a8
	O = a9
	goto aa
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = Y
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = X
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	goto f
ab:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	A = bh
	goto ac
ad:
	bj = m.G0
	ap = bj - 16
	m.G0 = ap
	m.StepsLeft = b - 1
	bk = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	P = base.B2i32(bl == 2)
	f = ap
	goto ae
af:
	if P != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	B = f + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	bo = Fn7181(m, B)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		U = r
		V = i
		W = B
		X = O
		Y = 0
		goto b
	}
	C = bo
	goto ai
aj:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = br
	goto ak
al:
	m.StepsLeft = b - 1
	bt = Fn2352(m, 0, C, D, r, i)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bu = m.G1
	if bu == ar {
		U = r
		V = i
		W = C
		X = D
		Y = ar
		goto b
	}
	Q = bt
	goto am
an:
	bw = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
	R = bw
	S = bx
	T = f + 12
	goto ao
ap:
	as = 1
	m.StepsLeft = b - 1
	bz = Fn7065(m, R, S, as, T)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == as {
		U = R
		V = S
		W = T
		X = D
		Y = 2
		goto b
	}
	goto e
aq:
	m.G0 = f + 16
	goto f
y:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN
	t = e + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn3086(m, c, 2078, t)
	a = m.M
	b = m.StepsLeft
	at = 1
	bP = m.G1
	if bP == at {
		j = t
		k = c
		l = d
		n = at
		goto a
	}
	goto B
D:
	m.StepsLeft = b - 1
	bT = Fn4780(m)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = E
		k = c
		l = d
		n = 2
		goto a
	}
	Z = bT
	goto E
F:
	F = Z
	goto G
H:
	if F != 0 {
		au = F
		goto L
	}
	u = e + 8
	goto I
J:
	m.StepsLeft = b - 1
	Fn3086(m, c, 2079, u)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = u
		k = c
		l = d
		n = 3
		goto a
	}
	goto K
M:
	G = au
	goto N
O:
	m.StepsLeft = b - 1
	Fn3086(m, c, 2080, G)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		j = G
		k = c
		l = d
		n = 4
		goto a
	}
	goto P
Q:
	av = c
	goto R
S:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
U:
	ay = 1
	m.StepsLeft = b - 1
	Fn6954(m, ad, 0, ay)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ay {
		j = ad
		k = aw
		l = ax
		n = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a7, a8, a9, ba, bb, h, bc, bd, be, bf, bg, bh, c, i, ad int32
	var Q, R, j, bi, bj, bk, bl, bm, bn, bo, k, bp, F, bq, br, bs int32
	var bt, ae, af, ag, ah, S, G, s, bu, ai, H, bv, bw, bx, by, bz int32
	var l, bA, bB, bC, bD, bE, bF, n, I, J, aj, ak, al, bG, bH, bI int32
	var bJ, bK, bL, bM, T, bN, bO, K, am, an, bP, bQ, bR, L, t, U int32
	var bS, ao, ap, bT, bU, e, bV, bW, aq, o, V, N, W, bX, ar, as int32
	var at, au, bY, av, aw, ax, ay, az, bZ, aA, b0, b1, aB, aC, aD, aE int32
	var aF, b2, b3, b4, b5, b6, b7, p, b8, b9, ca, aG, cb, d, cc, O int32
	var cd, ce, aH, P, u, cf, cg, aI, ch, aJ, ci, cj, aK, aL, X, ck int32
	var aM, aN, aO, aP, v, f, Y, aQ, Z, cl, cm, g, cn, co, cp, q int32
	var cq, cr, w, aR, cs, ct, cu, aS, aa, cv, aT, ab, aU, aV, aW, aX int32
	var aY, aZ, a0, cw, a1, a2, a3, a4, a5, a6, cx, cy, ac, cz, cA, cB int32
	var x, y, z, A, B, C, D, cC, cD, cE, cF, cG, cH, r, cI, cJ int32
	var cK int32
	E = 0
	a7 = m.G1
	if a7 == 2 {
		goto f
	}
	c = l0
	i = l1
	ad = l2
	Q = E
	R = E
	j = E
g:
	bi = m.G1
	if bi == 2 {
		goto h
	}
	k = E
i:
	bp = m.G1
	if bp != 0 {
		goto j
	}
	F = base.B2i32(c < 0)
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	S = F
	G = Q
	s = R
m:
	bu = m.G1
	ai = 0
	if base.B2i32(bu == ai)|base.B2i32(k == ai) != 0 {
		goto n
	}
	d = S
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	O = G
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	P = O
	u = s
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	aJ = P
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	aL = aJ
	X = u
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	aN = aL
y:
	aO = aN
	aP = X
z:
	v = c
	f = i
	Y = aO
	aQ = aP
	Z = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl == 0 {
		goto B
	}
	g = aQ
C:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	q = Y
E:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto F
	}
	w = base.B2i32(q == 2)
G:
	if w != 0 {
		goto H
	}
	aR = 1
I:
	if aR != 0 {
		goto J
	}
	aa = q
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	aU = v
	aV = f
M:
	aW = aU
	aX = aV
	aY = aa
	aZ = g
	a0 = w
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	a1 = aW
	a2 = aX
	a3 = d
	a4 = aY
	a5 = aZ
	a6 = a0
P:
	cx = m.G1
	if cx == 0 {
		goto Q
	}
	ac = a1
R:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
T:
	cB = m.G1
	if cB == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bc
	i = bh
	ad = bd
	Q = be
	R = bf
	j = bg
	goto g
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = D
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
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
	k = bo
	goto i
j:
	F = ad
	goto k
l:
	if F != 0 {
		a1 = c
		a2 = i
		a3 = F
		a4 = Q
		a5 = R
		a6 = j
		goto P
	}
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	bs = base.B2i32(4 < uint32(c))
	if 4 < uint32(c) {
		af = bs
		goto c
	}
	bt = base.B2i32(uint32(c) <= 2)
	if uint32(c) <= 2 {
		af = bt
		goto c
	}
	ae = c << 3
	ag = ae
	ah = ae + 20
V:
	S = ag
	G = ah
	s = br
	goto m
c:
	ag = af
	ah = 40
	goto V
n:
	H = 0
	bv = m.G1
	if bv == 2 {
		goto W
	}
	n = s
	I = 8
	J = G
	aj = H
	ak = H
	al = H
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	T = H
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	L = aj
	t = ak
	U = al
ab:
	bS = m.G1
	ao = 0
	if base.B2i32(bS == ao)|base.B2i32(T == ao) != 0 {
		goto ac
	}
	e = J
ad:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto ae
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if e&3 != 0 {
		V = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o&31 != 26 {
		V = o
		goto b
	}
	if o&127002 == 53274 {
		V = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o & -131078
	as = o
	at = aq
	au = t
af:
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	av = as
	aw = at
	ax = au
	ay = base.B2i32(bY&64 == 0)
ag:
	if ay != 0 {
		goto ah
	}
	az = 1
ai:
	if az != 0 {
		goto aj
	}
ak:
	b1 = m.G1
	if b1 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		x = c
		y = i
		z = S
		A = G
		B = s
		C = j
		D = 0
		goto a
	}
	d = aG
	goto o
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bA
	I = bF
	J = bB
	aj = bC
	ak = bD
	al = bE
	goto X
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aF
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = U
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	aG = 0
	goto d
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	T = bM
	goto Z
aa:
	bO = m.G0
	K = bO - 16
	m.G0 = K
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	an = 12
	bP = *(*int32)(unsafe.Add(a, uint32(am+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+an)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+328)))
	L = K
	t = bR
	U = K + an
	goto ab
ac:
	ap = 1
	m.StepsLeft = b - 1
	bT = Fn2812(m, t, n, I, ap, J, U)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == ap {
		aB = n
		aC = I
		aD = J
		aE = t
		aF = 0
		goto e
	}
	e = bT
	goto ad
ae:
	av = n
	aw = I
	ax = t
	ay = n
	goto ag
b:
	N = int32(uint32(aq-12) >> 2)
	W = 127
	bX = base.B2i32(uint32(N) < uint32(W))
	if uint32(N) < uint32(W) {
		goto am
	}
	ar = W
an:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ar<<19 | 1610612736
	as = V
	at = N
	au = bX
	goto af
am:
	ar = N
	goto an
ah:
	az = bV
	goto ai
aj:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(T == 1) != 0 {
		goto ao
	}
ap:
	goto ak
ao:
	m.StepsLeft = b - 1
	Fn2813(m, e)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b0 = m.G1
	if b0 == aA {
		aB = av
		aC = aw
		aD = e
		aE = ax
		aF = aA
		goto e
	}
	goto ap
al:
	m.G0 = L + 16
	aG = e
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	O = base.B2i32(uint32(c) < 5)
	goto q
r:
	if O != 0 {
		aL = O
		X = s
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if ce&16777216 != 0 {
		goto aq
	}
	aH = 17891680
ar:
	P = d + 16
	u = aH
	goto s
aq:
	aH = 17891568
	goto ar
t:
	m.StepsLeft = b - 1
	cg = Fn5804(m, P, u, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ch = m.G1
	if ch == aI {
		x = c
		y = i
		z = d
		A = P
		B = u
		C = j
		D = aI
		goto a
	}
	aJ = cg
	goto u
v:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = cj | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	aO = aK
	aP = u
	goto z
x:
	aM = base.B2i32(c == 0)
	if c == 0 {
		aW = c
		aX = i
		aY = aM
		aZ = X
		a0 = j
		goto N
	}
	aN = aM
	goto y
B:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	g = cm
	goto C
D:
	m.StepsLeft = b - 1
	co = Fn3210(m, f, g)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		x = v
		y = f
		z = d
		A = Y
		B = g
		C = Z
		D = 2
		goto a
	}
	q = co
	goto E
F:
	w = Z
	goto G
H:
	aR = cq
	goto I
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(k == 3) != 0 {
		goto as
	}
	aS = q
at:
	aa = aS
	goto K
as:
	m.StepsLeft = b - 1
	ct = Fn3127(m, d, g, q)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		x = v
		y = f
		z = d
		A = q
		B = g
		C = w
		D = 3
		goto a
	}
	aS = ct
	goto at
L:
	aT = f + 4
	ab = v - 1
	if ab != 0 {
		v = ab
		f = aT
		Y = aa
		aQ = g
		Z = w
		goto A
	}
	aU = ab
	aV = aT
	goto M
O:
	m.StepsLeft = b
	return d
Q:
	cy = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = cy
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		x = ac
		y = a2
		z = a3
		A = a4
		B = a5
		C = a6
		D = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3398(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, c, d int32
	var at, T, U, V, A, be, bf, bg, bh, bi, bj, bk, j, bl, bm, B int32
	var bn, bo, au, bp, bq, av, C, o, f, br, aw, bs, bt, D, W, bu int32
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
	au = c + 72
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+80)))
	av = au
	C = bp
	o = bq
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
	aw = 16976656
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
	bL = *(*int32)(unsafe.Add(a, _consts[48]))
	E = bL
	goto V
W:
	if E != 0 {
		G = E
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[49]))
	if !(0 <= Z) {
		ab = Z
		F = 0
		goto X
	}
	aD = Z & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[50]))
	if aD < bN {
		goto ae
	}
	aa = 0
af:
	*(*int32)(unsafe.Add(a, _consts[48])) = aa
	ad = aa
	goto d
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[51])))
	aa = bO
	goto af
Y:
	m.StepsLeft = b - 1
	bQ = Fn1965(m)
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
	bT = *(*int32)(unsafe.Add(a, _consts[50]))
	if bT <= aF {
		G = 0
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[51])))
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
	ca = Fn6713(m, p, q, f, o)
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
	cf = Fn2889(m, I, aL)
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
	cB = Fn5905(m, 16943048, 26)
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
	Fn6709(m, n, ao, ap, g)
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
	cG = Fn5919(m, g, 16943024, aW)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[52]))
	O = cJ
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn2349(m, O, g)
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
	Fn2486(m, as, 6, 10)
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
func Fn3412(m *base.Module, l0 int32) int32 {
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
	Fn5918(m, c)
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
	Fn6707(m, x)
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
	Fn6707(m, y)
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
	Fn2455(m, c)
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
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	z = aU
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16834645, 0)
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
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	O = ag
	P = N
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6440(m, O)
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
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = bt
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 17892304, 0)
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
func Fn3561(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aI, aJ, aK, aL, aM, r, aN, aO, aP, aQ, aR, n, G, y, z int32
	var A, aS, aT, aU, aV, aW, aX, aY, d, aZ, ad, a0, a1, H, a2, B int32
	var a3, c, ae, af, C, a4, a5, ag, e, I, a6, ah, a7, a8, s, a9 int32
	var ai, ba, bb, aj, bc, J, bd, t, be, bf, ak, K, al, bg, bh, u int32
	var bi, o, bj, bk, bl, bm, bn, f, bo, bp, bq, br, bs, bt, bu, bv int32
	var L, N, O, P, Q, am, an, ao, bw, bx, by, bz, bA, bB, bC, ap int32
	var bD, bE, R, S, bF, bG, aq, D, T, U, V, bH, ar, bI, bJ, as int32
	var bK, bL, bM, bN, bO, bP, bQ, g, bR, bS, bT, at, bU, W, bV, E int32
	var X, Y, bW, bX, bY, au, p, av, v, bZ, b0, aw, b1, w, b2, b3 int32
	var b4, b5, ax, b6, Z, b7, b8, b9, F, ca, ay, aa, az, aA, aB, cb int32
	var aC, cc, cd, ce, cf, cg, ch, ci, aD, cj, ck, cl, cm, cn, co, cp int32
	var aE, cq, cr, ab, cs, aF, aG, ct, cu, cv, cw, cx, cy, cz, aH, cA int32
	var cB, cC, cD, cE, cF, cG, ac, cH, h, i, j, k, l, cI, cJ, cK int32
	var cL, cM, cN, x, cO, cP, cQ int32
	q = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	n = l0
	G = q
	y = q
	z = q
	A = q
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	d = q
h:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(d == ad) != 0 {
		goto i
	}
	H = G
j:
	a2 = m.G1
	if a2 != 0 {
		goto k
	}
	B = base.B2i32(H == 0)
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	c = z
n:
	ae = B
	af = y
	C = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	e = ae
	I = af
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	s = I
s:
	a9 = m.G1
	if s != 0 {
		goto t
	}
	ai = 1
u:
	if ai != 0 {
		goto v
	}
	t = s
w:
	be = m.G1
	if be == 0 {
		goto x
	}
	u = C
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	W = e
A:
	bV = m.G1
	if bV == 0 {
		p = W
		av = t
		v = u
		goto B
	}
	E = W
	X = t
	Y = u
C:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	au = E
E:
	p = au
	av = X
	v = Y
B:
	bZ = m.G1
	if bZ == 0 {
		goto F
	}
	w = av
G:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	Z = p
K:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	F = Z
M:
	ca = m.G1
	if F != 0 {
		goto N
	}
	ay = 1
O:
	if ay == 0 {
		ae = F
		af = w
		C = v
		goto o
	}
	aa = F
	az = w
	aA = c
	aB = v
P:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	cG = m.G1
	if cG == 0 {
		goto S
	}
	ac = aa
b:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = aN
	G = aR
	y = aO
	z = aP
	A = aQ
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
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
	d = aY
	goto h
i:
	m.StepsLeft = b - 1
	a0 = Fn3446(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = G
		i = y
		j = z
		k = A
		l = 0
		goto a
	}
	H = a0
	goto j
k:
	B = H
	goto l
m:
	if B != 0 {
		aa = B
		az = y
		aA = z
		aB = A
		goto P
	}
	c = n + 20
	goto n
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	e = ag
	I = base.B2i32(ag == 0)
	goto q
r:
	if I != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = base.B2i32(ah&31 == 11)
	if ah&31 == 11 {
		E = e
		X = a7
		Y = C
		goto C
	}
c:
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
	s = a8
	goto s
t:
	ai = a9
	goto u
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	J = s
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
X:
	t = J
	goto w
U:
	m.StepsLeft = b - 1
	bb = Fn6292(m, 16884899, 4)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bc = m.G1
	if bc == aj {
		h = e
		i = s
		j = c
		k = C
		l = aj
		goto a
	}
	J = bb
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[53])) = J
	goto X
x:
	bf = m.G0
	ak = 16
	K = bf - ak
	m.G0 = K
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = al
	bg = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bh = Fn6940(m, bg)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + ak
	u = base.B2i32(bh != 0)
	goto y
z:
	o = 0
	bj = m.G1
	if bj == 2 {
		goto Y
	}
	L = e
	N = t
	O = o
	P = o
	Q = u
	am = o
	an = o
	ao = o
Z:
	bw = m.G1
	if bw == 2 {
		goto aa
	}
	ap = o
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	D = Q
	T = am
	U = an
	V = ao
ad:
	bH = m.G1
	ar = 0
	if base.B2i32(bH == ar)|base.B2i32(ap == ar) != 0 {
		goto ae
	}
	as = D
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		h = e
		i = t
		j = c
		k = u
		l = 2
		goto a
	}
	W = at
	goto A
Y:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	L = bo
	N = bp
	O = bq
	P = br
	Q = bs
	am = bv
	an = bt
	ao = bu
	goto Z
ah:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	at = 0
	goto d
aa:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ap = bC
	goto ab
ac:
	bE = m.G0
	R = bE - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	bF = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	if Q != 0 {
		goto ai
	}
	aq = 0
aj:
	D = aq
	T = bG
	U = R
	V = S
	goto ad
ai:
	aq = 3
	goto aj
ae:
	m.StepsLeft = b - 1
	bI = Fn7121(m, V, L, N, O, P, D, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ah
	}
	as = bI
	goto af
ag:
	m.G0 = U + 16
	at = as
	goto d
D:
	m.StepsLeft = b - 1
	bX = Fn3506(m, E)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = E
		i = X
		j = c
		k = Y
		l = 3
		goto a
	}
	au = bX
	goto E
F:
	if p != 2 {
		ac = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b0+41))))
	b1 = base.B2i32(aw == 255)
	if aw == 255 {
		ac = p
		goto b
	}
	w = b1
	goto G
H:
	m.StepsLeft = b - 1
	Fn3449(m, n)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		h = p
		i = w
		j = c
		k = v
		l = 4
		goto a
	}
	goto I
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = b5 + 41
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(b6)
	Z = ax
	goto K
L:
	m.StepsLeft = b - 1
	b8 = Fn3446(m, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = Z
		i = w
		j = c
		k = v
		l = 5
		goto a
	}
	F = b8
	goto M
N:
	ay = ca
	goto O
Q:
	aC = 0
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	aD = aC
al:
	cj = m.G1
	if cj == 2 {
		goto am
	}
	aE = aC
an:
	cq = m.G1
	if cq == 0 {
		goto ao
	}
	ab = aD
ap:
	cs = m.G1
	aF = 0
	if base.B2i32(cs == aF)|base.B2i32(aE == aF) != 0 {
		goto aq
	}
ar:
	cu = m.G1
	if cu == 0 {
		goto as
	}
at:
	cF = m.G1
	if cF == 1 {
		h = aa
		i = az
		j = aA
		k = aB
		l = 6
		goto a
	}
	goto R
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aD = ci
	goto al
au:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aG
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + aH
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + aH
	goto at
am:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aE = cp
	goto an
ao:
	cr = *(*int32)(unsafe.Add(a, _consts[54]))
	ab = cr
	goto ap
aq:
	aG = 0
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16881461, aG)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto au
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b
	return ac
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ar, as, at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD, g int32
	var H, I, Z, J, K, L, N, aE, aF, aG, aH, aI, aJ, aK, i, aL int32
	var aM, A, aN, aa, O, aO, aP, aQ, aR, aS, o, aT, aU, aV, aW, aX int32
	var P, Q, B, ab, ac, aY, aZ, a0, a1, a2, a3, a4, ad, a5, a6, R int32
	var ae, a7, a8, a9, S, T, ba, af, bb, bc, ag, bd, be, bf, bg, bh int32
	var bi, bj, p, bk, bl, bm, ah, bn, c, bo, U, ai, aj, bp, C, ak int32
	var j, e, k, l, bq, br, al, V, n, bs, D, W, X, bt, am, bu int32
	var bv, E, bw, bx, F, by, G, bz, an, bA, bB, q, r, s, bC, bD int32
	var bE, ao, ap, aq, bF, bG, Y, bH, bI, bJ, t, u, v, w, x, y int32
	var z, bK, bL, bM, bN, bO, bP, f, bQ, bR, bS int32
	h = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	g = l0
	H = l1
	I = l2
	Z = h
	J = h
	K = h
	L = h
	N = h
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	i = h
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	A = Z
i:
	aN = m.G1
	aa = 0
	if base.B2i32(aN == aa)|base.B2i32(i == aa) != 0 {
		goto j
	}
	c = J
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	j = A
	e = K
	k = L
	l = N
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	V = j
	n = k
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	X = V
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	E = X
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	G = e
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	q = E
	r = G
	s = n
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	ao = q
	ap = r
	aq = s
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	Y = g
F:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aw
	H = aD
	I = ax
	Z = ay
	J = az
	K = aA
	L = aB
	N = aC
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = z
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
	m.StepsLeft = b
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = aK
	goto g
h:
	aM = *(*int32)(unsafe.Add(a, _consts[55]))
	A = aM
	goto i
j:
	O = 0
	aO = m.G1
	if aO == 2 {
		goto J
	}
	P = A
	Q = 20
	B = 17892528
	ab = O
	ac = O
K:
	aY = m.G1
	if aY == 2 {
		goto L
	}
	ad = O
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	S = ab
	T = ac
O:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(ad == af) != 0 {
		goto P
	}
	ag = B
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		t = g
		u = A
		v = J
		w = K
		x = L
		y = N
		z = 0
		goto a
	}
	c = ah
	goto k
J:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	P = aT
	Q = aU
	B = aV
	ab = aX
	ac = aW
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
	p = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ah = 0
	goto c
L:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ad = a4
	goto M
N:
	a6 = m.G0
	R = a6 - 16
	m.G0 = R
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ae
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	S = a9
	T = R
	goto O
P:
	m.StepsLeft = b - 1
	bb = Fn2826(m, S, P, Q, B)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto S
	}
	ag = bb
	goto Q
R:
	m.G0 = T + 16
	ah = ag
	goto c
l:
	U = c + 20
	ai = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = ai & 1
	if aj == 0 {
		goto T
	}
	C = U
U:
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(C+16))) = ak
	*(*int64)(unsafe.Add(a, uint32(C+8))) = 8589934592
	j = base.B2i32(c == ak)
	e = U
	k = ai
	l = aj
	goto m
T:
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	C = bp
	goto U
n:
	if j != 0 {
		q = j
		r = e
		s = k
		goto b
	}
	if c&3 != 0 {
		q = j
		r = e
		s = k
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		q = j
		r = e
		s = k
		goto b
	}
	al = k & -2
	V = al
	n = al
	goto o
p:
	D = V
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17892528 {
		E = D
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if W != 0 {
		D = W
		goto V
	}
	X = W
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, n, 17892528)
	a = m.M
	b = m.StepsLeft
	am = 1
	bu = m.G1
	if bu == am {
		t = g
		u = X
		v = c
		w = e
		x = n
		y = l
		z = am
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if l == 0 {
		goto W
	}
	F = e
X:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	if by&2 != 0 {
		ao = E
		ap = F
		aq = n
		goto D
	}
	G = F
	goto w
W:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	F = bx
	goto X
x:
	an = 2
	m.StepsLeft = b - 1
	Fn3670(m, c, G, g, H, I, an)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		t = g
		u = E
		v = c
		w = G
		x = n
		y = l
		z = an
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16819401)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		t = g
		u = q
		v = c
		w = r
		x = s
		y = l
		z = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bG = *(*int32)(unsafe.Add(a, _consts[56]))
	Y = bG
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16949004, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		t = Y
		u = ao
		v = c
		w = ap
		x = aq
		y = l
		z = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a4, a5, a6, a7, a8, g, a9, ba, bb, bc, bd, be, bf, c, ab int32
	var ac, aw, ax, x, y, bg, bh, bi, bj, bk, bl, bm, h, bn, bo, ay int32
	var k, e, bp, bq, az, aA, ad, J, f, br, K, ae, af, bs, aB, bt int32
	var bu, aC, bv, aD, bw, aE, L, i, bx, by, aF, bz, l, bA, bB, N int32
	var bC, bD, bE, bF, bG, O, bH, bI, bJ, bK, d, z, aG, A, bL, bM int32
	var bN, bO, bP, bQ, bR, B, bS, n, bT, bU, aH, aI, ag, P, C, bV int32
	var Q, ah, ai, bW, aJ, bX, bY, aK, bZ, aL, aM, b0, aN, R, aj, b1 int32
	var b2, aO, b3, S, b4, ak, al, D, E, F, b5, b6, b7, aP, aQ, aR int32
	var b8, b9, am, ca, cb, cc, T, U, V, W, X, cd, ce, cf, cg, ch int32
	var ci, Y, cj, ck, cl, aS, cm, Z, cn, an, co, cp, cq, cr, cs, o int32
	var ct, cu, cv, cw, cx, cy, ao, ap, aq, aa, aT, aU, cz, cA, cB, cC int32
	var cD, cE, cF, aV, cG, cH, ar, aW, as, at, cI, aX, cJ, cK, aY, cL int32
	var cM, cN, cO, cP, cQ, cR, p, cS, cT, cU, aZ, cV, au, cW, q, G int32
	var H, I, cX, cY, cZ, a0, a1, a2, a3, c0, c1, av, c2, c3, c4, r int32
	var s, t, u, v, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	w = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	c = l0
	ab = l1
	ac = l2
	aw = w
	ax = w
	x = w
	y = w
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	h = w
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	k = aw
	e = ax
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	ad = k
	J = x
	f = y
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	af = ad
p:
	bs = m.G1
	aB = 0
	if base.B2i32(bs == aB)|base.B2i32(h == aB) != 0 {
		goto q
	}
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	aC = af
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	L = aC
	i = J
v:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	l = L
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	Z = c
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	au = Z
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	q = au
	G = l
	H = i
	I = f
c:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	a0 = q
	a1 = G
	a2 = H
	a3 = I
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	av = a0
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	be = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a9
	ab = bf
	ac = ba
	aw = bb
	ax = bc
	x = bd
	y = be
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = v
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 28
	m.StepsLeft = b
	return 0
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	h = bm
	goto j
k:
	bo = m.G0
	ay = bo - 16
	m.G0 = ay
	k = base.B2i32(c == 0)
	e = ay
	goto l
m:
	if k != 0 {
		q = c
		G = k
		H = x
		I = y
		goto c
	}
	if c&3 != 0 {
		q = c
		G = k
		H = x
		I = y
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		q = c
		G = k
		H = x
		I = y
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aA = az & -2
	ad = aA
	J = aA
	f = az
	goto n
o:
	K = ad
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17892528 {
		aC = K
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ae != 0 {
		K = ae
		goto O
	}
	af = ae
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, J, 17892528)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = c
		s = af
		t = J
		u = f
		v = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aD = c + 20
	if f&1 != 0 {
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bw
Q:
	L = aE
	i = e + 12
	goto v
P:
	aE = aD
	goto Q
w:
	m.StepsLeft = b - 1
	by = Fn3677(m, L, e, i)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bz = m.G1
	if bz == aF {
		r = c
		s = L
		t = i
		u = f
		v = aF
		goto a
	}
	l = by
	goto x
y:
	if l == 0 {
		a0 = c
		a1 = l
		a2 = i
		a3 = f
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto z
A:
	N = 0
	bC = m.G1
	if bC == 2 {
		goto R
	}
	d = c
	z = N
	aG = N
	A = N
S:
	bL = m.G1
	if bL == 2 {
		goto T
	}
	B = N
U:
	bS = m.G1
	if bS != 0 {
		goto V
	}
	n = base.B2i32(d == 0)
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	ag = z
	P = n
	C = A
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	ai = ag
aa:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(B == aJ) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	aK = ai
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	R = aK
	aj = P
ag:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(B == 1) != 0 {
		goto ah
	}
	S = aj
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	D = R
	E = S
	F = C
d:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(B == 2) != 0 {
		goto ak
	}
al:
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	aP = D
	aQ = E
	aR = F
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
	am = d
ap:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(B == 3) != 0 {
		goto aq
	}
ar:
	cc = m.G1
	if cc == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		r = c
		s = l
		t = i
		u = f
		v = 2
		goto a
	}
	Z = aS
	goto B
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	bI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d = bH
	z = bI
	aG = bK
	A = bJ
	goto S
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = X
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	aS = 0
	goto e
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	B = bR
	goto U
V:
	n = aG
	goto W
X:
	if n != 0 {
		D = z
		E = n
		F = A
		goto d
	}
	if d&3 != 0 {
		D = z
		E = n
		F = A
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if bU&31 != 12 {
		D = z
		E = n
		F = A
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aI = aH & -2
	ag = aI
	P = aI
	C = aH
	goto Y
Z:
	Q = ag
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 17892528 {
		aK = Q
		goto ae
	}
	ah = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if ah != 0 {
		Q = ah
		goto at
	}
	ai = ah
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2371(m, P, 17892528)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		T = d
		U = ai
		V = P
		W = C
		X = 0
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aL = d + 20
	aM = C & 1
	if aM != 0 {
		goto au
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = b0
av:
	R = aN
	aj = aM
	goto ag
au:
	aN = aL
	goto av
ah:
	m.StepsLeft = b - 1
	b2 = Fn3674(m, R)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b3 = m.G1
	if b3 == aO {
		T = d
		U = R
		V = aj
		W = C
		X = aO
		goto b
	}
	S = b2
	goto ai
aj:
	ak = S + 16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == -1 {
		aP = ak
		aQ = S
		aR = al
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	aS = d
	goto e
ak:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16819401)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		T = d
		U = D
		V = E
		W = F
		X = 2
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b9 = *(*int32)(unsafe.Add(a, _consts[57]))
	am = b9
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16948975, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		T = am
		U = aP
		V = aQ
		W = aR
		X = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	an = 0
	co = m.G1
	if co == 2 {
		goto aw
	}
	ao = 2346
	ap = e
	aq = 2347
	aa = Z
	aT = an
	aU = an
ax:
	cz = m.G1
	if cz == 2 {
		goto ay
	}
	aV = an
az:
	cG = m.G1
	if cG == 0 {
		goto aA
	}
	as = aT
	at = aU
aB:
	cI = m.G1
	aX = 0
	if base.B2i32(cI == aX)|base.B2i32(aV == aX) != 0 {
		goto aC
	}
	aY = aa
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G1
	if cV == 1 {
		r = Z
		s = l
		t = i
		u = f
		v = 3
		goto a
	}
	au = aZ
	goto D
aw:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 24
	cs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ao = ct
	ap = cu
	aq = cv
	aa = cw
	aT = cy
	aU = cx
	goto ax
aF:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = as
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 24
	aZ = 0
	goto f
ay:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aV = cF
	goto az
aA:
	cH = m.G0
	ar = cH - 16
	m.G0 = ar
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aW
	as = aW
	at = ar
	goto aB
aC:
	m.StepsLeft = b - 1
	cJ = Fn2501(m, as, ao, ap, aq, aa)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aF
	}
	aY = cJ
	goto aD
aE:
	m.G0 = at + 16
	aZ = aY
	goto f
E:
	m.G0 = e + 16
	m.StepsLeft = b
	return au
F:
	m.StepsLeft = b - 1
	Fn2372(m, q, 16819401)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		r = q
		s = G
		t = H
		u = I
		v = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c1 = *(*int32)(unsafe.Add(a, _consts[58]))
	av = c1
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16950256, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		r = av
		s = a1
		t = a2
		u = a3
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ah, ai, aj, ak, al, q, am, an, ao, ap, aq, g, c, d, B int32
	var K, ar, as, at, au, av, aw, ax, f, ay, az, L, e, aA, N, aB int32
	var aC, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, aN, aO, O, aP int32
	var P, aQ, C, aR, Q, R, aS, aT, aU, aV, aW, aX, aY, S, aZ, a0 int32
	var a1, a2, a3, D, a4, s, a5, t, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, u, bf, bg, bh, bi, bj, bk, bl, bm, T, U, bn, bo, V, bp int32
	var bq, br, bs, bt, bu, W, bv, bw, bx, by, bz, X, Y, bA, Z, E int32
	var bB, v, w, bC, bD, bE, bF, bG, o, p, x, bH, bI, aa, ab, bJ int32
	var F, G, bK, bL, bM, H, bN, bO, bP, ac, y, bQ, z, bR, bS, bT int32
	var I, bU, ad, ae, af, ag, bV, bW, J, bX, bY, bZ, i, j, k, l int32
	var n, b0, b1, b2, b3, b4, b5, r, b6, b7, b8 int32
	A = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	g = l0
	c = l1
	d = l2
	B = A
	K = A
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	f = A
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	e = K
k:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(f == N) != 0 {
		goto l
	}
	s = B
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	t = s
o:
	a6 = m.G1
	if a6|t != 0 {
		goto p
	}
	E = d >> 1
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	v = E
	w = t
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	o = g
	p = v
	x = w
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	G = x
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	H = G
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	ac = H
E:
	y = ac
F:
	bQ = m.G1
	if bQ != 0 {
		goto G
	}
	z = e + 4
H:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	I = z
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	ad = o
	ae = I
	af = p
	ag = y
L:
	bV = m.G1
	if bV == 0 {
		goto M
	}
	J = ad
N:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = am
	c = aq
	d = an
	B = ao
	K = ap
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = n
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = ax
	goto i
j:
	az = m.G0
	L = az - 16
	m.G0 = L
	e = L
	goto k
l:
	aB = m.G1
	if aB == 2 {
		goto R
	}
	h = d
S:
	aI = m.G1
	if aI == 2 {
		goto T
	}
	O = 0
U:
	aP = m.G1
	if aP == 0 {
		goto V
	}
	C = h
W:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(O == Q) != 0 {
		goto X
	}
Y:
	aT = m.G1
	if aT == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a4 = m.G1
	if a4 == 1 {
		i = g
		j = c
		k = d
		l = B
		n = 0
		goto a
	}
	s = D
	goto m
R:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	h = aH
	goto S
aa:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = R
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + S
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = C
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + S
	D = 0
	goto b
T:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = aO
	goto U
V:
	if h&1 != 0 {
		goto ab
	}
	if h == 0 {
		goto c
	}
	if h&2 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P&31 != 10 {
		goto c
	}
	D = base.B2i32(P&8192 == 0)
	goto b
ab:
	D = int32(uint32(h) >> 31)
	goto b
c:
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aQ
	goto W
X:
	R = 0
	m.StepsLeft = b - 1
	Fn2345(m, C, 16819254, R)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto aa
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if s != 0 {
		ad = g
		ae = c
		af = d
		ag = s
		goto L
	}
	t = base.B2i32(d&1 == 0)
	goto o
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 1) != 0 {
		goto ac
	}
	Z = d
ad:
	E = Z
	goto q
ac:
	a8 = m.G1
	if a8 == 2 {
		goto ae
	}
	u = d
af:
	bf = m.G1
	bg = m.G1
	if bg == 2 {
		goto ag
	}
	T = 0
ah:
	if base.B2i32(bf == 0)|base.B2i32(T == 0) != 0 {
		goto ai
	}
	V = u
aj:
	bp = m.G1
	if bp == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bA = m.G1
	if bA == Y {
		i = g
		j = c
		k = d
		l = t
		n = Y
		goto a
	}
	Z = X
	goto ad
ae:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	u = be
	goto af
al:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = U
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + W
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = u
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + W
	X = 0
	goto d
ag:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	T = bm
	goto ah
ai:
	U = 0
	m.StepsLeft = b - 1
	bn = Fn4279(m, u, U)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto al
	}
	V = bn
	goto aj
ak:
	X = V
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	v = e + 12
	w = e + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn3678(m, g, v, w)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = g
		j = c
		k = v
		l = w
		n = 2
		goto a
	}
	goto u
v:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = bG
	p = bF
	x = base.B2i32(c&255 == 14)
	goto w
x:
	if x != 0 {
		H = x
		goto C
	}
	bI = base.B2i32(c == 0)
	if c == 0 {
		F = bI
		goto e
	}
	aa = c & 3
	if aa != 0 {
		F = aa
		goto e
	}
	ab = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ&31 == 20 {
		y = ab
		goto F
	}
	F = ab
e:
	G = F
	goto y
z:
	m.StepsLeft = b - 1
	Fn2348(m, c, 20)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = o
		j = c
		k = p
		l = G
		n = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	bO = Fn6285(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = o
		j = c
		k = p
		l = H
		n = 4
		goto a
	}
	ac = bO
	goto E
G:
	z = c
	goto H
I:
	m.StepsLeft = b - 1
	bS = Fn3751(m, o, p, y, z)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		i = o
		j = z
		k = p
		l = y
		n = 5
		goto a
	}
	I = bS
	goto J
K:
	m.G0 = e + 16
	m.StepsLeft = b
	return I
M:
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	J = bW
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16949522, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = J
		j = ae
		k = af
		l = ag
		n = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aA, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, d, e, h, X int32
	var Y, aK, aL, aM, aN, aO, aP, aQ, s, aR, Z, aS, aa, ab, f, i int32
	var aT, aU, aV, aW, C, g, j, t, aX, D, aY, aZ, ac, a0, a1, a2 int32
	var a3, k, ad, ae, a4, a5, a6, u, v, w, c, l, a7, af, ag, a8 int32
	var a9, ba, bb, bc, E, bd, be, bf, x, n, ah, bg, y, bh, bi, bj int32
	var bk, bl, bm, bn, F, bo, ai, bp, bq, z, br, aj, bs, ak, bt, bu int32
	var al, am, bv, bw, bx, by, bz, bA, G, bB, bC, bD, an, bE, o, bF int32
	var ao, ap, A, bG, H, bH, bI, I, bJ, bK, J, K, L, N, bL, aq int32
	var ar, O, as, bM, at, bN, bO, bP, bQ, bR, au, bS, bT, P, av, bU int32
	var bV, bW, bX, bY, bZ, b0, aw, b1, b2, B, b3, Q, R, b4, ax, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, ay, cd, ce, cf, cg, ch, S, T, U int32
	var V, W, ci, cj, ck, cl, cm, cn, q, co, cp, cq int32
	var az int64
	r = 0
	aA = m.G1
	if aA == 2 {
		goto h
	}
	d = l0
	e = l1
	h = l2
	X = r
	Y = r
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	s = r
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	ab = r
	f = X
	i = Y
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	w = h
	c = f
	l = i
o:
	a7 = m.G1
	af = 0
	if base.B2i32(a7 == af)|base.B2i32(s == af) != 0 {
		goto p
	}
	o = w
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	A = e
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	I = c
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
w:
	J = A
	K = o
	L = I
	N = l
d:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	aq = J
	ar = K
	O = L
	as = N
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	m.StepsLeft = b
	return
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = aF
	e = aG
	h = aH
	X = aI
	Y = aJ
	goto i
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = W
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto k
l:
	Z = 0
	if e != 0 {
		goto C
	}
	aa = Z
D:
	ab = base.B2i32(h == 0)
	f = aa
	i = Z
	goto m
C:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = aS
	goto D
n:
	if ab != 0 {
		g = f
		j = i
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h - -64))))
	if aU&4 == 0 {
		g = f
		j = i
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if aV != 0 {
		g = f
		j = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if aW != 0 {
		g = f
		j = i
		goto a
	}
	C = 3
	if uint32(f) < uint32(C) {
		J = e
		K = h
		L = f
		N = C
		goto d
	}
	g = f - 3
	j = C
a:
	t = d + 4
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = g
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D+84))))
	switch aY & 31 {
	case 0, 3:
		goto E
	default:
	}
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 & -33554433
F:
	if g == 0 {
		J = e
		K = t
		L = g
		N = j
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int64)(unsafe.Add(a, uint32(a3+16)))
	k = base.I32_wrap_i64(az)
	if k&1 == 0 {
		goto G
	}
	u = base.I32_wrap_i64(int64(uint64(az)>>48)) & 255
	v = int32(uint32(k)>>1) & 127
c:
	w = u - v
	c = g
	l = j
	goto o
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aZ != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D+80)))
	if ac != 0 {
		goto H
	}
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 | 33554432
	goto F
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if a0 != 2 {
		goto e
	}
	goto I
J:
	ae = 0
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if a4&48 == ae {
		u = ad
		v = ae
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	u = a5
	v = a6
	goto c
G:
	ad = 0
	if k != -24 {
		goto J
	}
	u = ad
	v = 0
	goto c
p:
	ag = 0
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	x = c
	n = w
	ah = ag
L:
	bg = m.G1
	if bg != 0 {
		goto M
	}
	y = x + n
N:
	bh = m.G1
	if bh == 2 {
		goto O
	}
	F = ag
P:
	bo = m.G1
	ai = 0
	if base.B2i32(bo == ai)|base.B2i32(F == ai) != 0 {
		goto Q
	}
	z = y
R:
	br = m.G1
	if base.B2i32(br == 0)&base.B2i32(uint32(n) < 1073741824) != 0 {
		goto S
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(F == 1) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G1
	if bE == 1 {
		S = e
		T = w
		U = c
		V = l
		W = 0
		goto b
	}
	o = an
	goto q
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	x = bd
	n = bf
	ah = be
	goto L
g:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = am
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = al
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	an = 0
	goto f
M:
	y = ah
	goto N
O:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	F = bn
	goto P
Q:
	m.StepsLeft = b - 1
	bp = Fn2889(m, y, 4)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		al = y
		am = 0
		goto g
	}
	z = bp
	goto R
S:
	aj = n << 2
	if aj != 0 {
		goto W
	}
X:
	an = z
	goto f
W:
	base.MemoryFill(m, z+x<<2, int32(0), aj)
	goto X
T:
	m.StepsLeft = b - 1
	Fn2898(m, 4, n)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bt = m.G1
	if bt == ak {
		al = z
		am = ak
		goto g
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if 1073741824 <= uint32(c) {
		aq = e
		ar = o
		O = c
		as = l
		goto y
	}
	ao = c << 2
	if ao != 0 {
		goto Y
	}
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(ap+24))) = o
	if uint32(c) <= 16 {
		goto aa
	}
	A = int32(uint32(c+3) >> 2)
	goto s
Y:
	base.MemoryCopy(m, o, l<<2+e+4, ao)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(ap - -64))) = 0
	m.StepsLeft = b
	return
t:
	H = 1
	m.StepsLeft = b - 1
	bH = Fn2827(m, A, H)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == H {
		S = A
		T = o
		U = c
		V = l
		W = H
		goto b
	}
	I = bH
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(bK - -64))) = I
	goto w
x:
	m.StepsLeft = b
	return
z:
	at = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	P = 4
	av = at
ac:
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	aw = at
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	Q = P
	R = av
ag:
	b4 = m.G1
	ax = 0
	if base.B2i32(b4 == ax)|base.B2i32(aw == ax) != 0 {
		goto ah
	}
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
ak:
	cg = m.G1
	if cg == 1 {
		S = aq
		T = ar
		U = O
		V = as
		W = 2
		goto b
	}
	goto A
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	bT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	P = bS
	av = bT
	goto ac
al:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Q
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	goto ak
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aw = b0
	goto ae
af:
	b2 = m.G0
	B = b2 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = O
	b3 = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = b3
	R = B
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16929902, R)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aS = Fn3788(m, d, y)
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
	aX = Fn3788(m, d, h)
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
	bj = *(*int32)(unsafe.Add(a, _consts[60]))
	D = bj
	goto U
V:
	m.StepsLeft = b - 1
	bl = Fn4421(m, D)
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
	Fn5170(m, E, J, K, N)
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
	Fn6784(m, c)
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
	Fn4984(m, P)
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
	cd = *(*int32)(unsafe.Add(a, _consts[59]))
	R = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16871899, t)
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
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aU = Fn3788(m, f, x)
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
	aZ = Fn3788(m, f, y)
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
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	H = bl
	goto V
W:
	m.StepsLeft = b - 1
	bn = Fn1842(m, H, z, G)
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
	bS = *(*int32)(unsafe.Add(a, _consts[61]))
	N = bS
	goto af
ag:
	m.StepsLeft = b - 1
	bU = Fn5224(m, N, B, L)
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
	cb = Fn4430(m, e)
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
	ce = Fn5012(m, D)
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
	ci = *(*int32)(unsafe.Add(a, _consts[59]))
	R = ci
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16871899, o)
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
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a8 = cK
	a9 = cL
	ba = cM
	ad = cO
	B = cN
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
	cY = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	cZ = Fn2931(m, 24)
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
	c2 = Fn2815(m, q, 8199, 24)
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
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = be
	G = be
	goto ab
ac:
	m.StepsLeft = b - 1
	c7 = Fn2814(m, G, F, 7, 24)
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
	db = Fn2889(m, 0, 4)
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
	dt = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(dt) <= uint32(t) {
		aq = H
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[37]))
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
	if dy&1 != 0 {
		goto as
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dz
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
	bq = bp
	goto at
au:
	br = 0
	goto av
x:
	m.StepsLeft = b - 1
	dC = Fn1428(m, c, J)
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
	dV = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(dV) <= uint32(v) {
		aD = P
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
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
	if d0&1 != 0 {
		goto aI
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = d1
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
	dK = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(dK) <= uint32(u) {
		ax = N
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[37]))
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
	if dP&1 != 0 {
		goto aQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dQ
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
	bC = bB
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
	bI = bH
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
	em = Fn1435(m, bO, T, aF)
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
	eC = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(eC) <= 154 {
		bX = aM
		goto a4
	}
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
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
	if eH&1 != 0 {
		goto a7
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eI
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
	bW = bV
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
	V = 16927971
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
	e1 = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = e1
	goto bg
bh:
	b3 = 0
	m.StepsLeft = b - 1
	e3 = Fn5906(m, aV, V, aU, b3)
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
	fz = Fn1435(m, cb, X, aY)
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
	Y = 16917665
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
	f3 = *(*int32)(unsafe.Add(a, _consts[9]))
	a5 = f3
	goto bA
bB:
	cj = 0
	m.StepsLeft = b - 1
	f5 = Fn5906(m, a5, Y, a4, cj)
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
	gj = Fn1458(m, c, Z)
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
func Fn3989(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, L, N, O, P, Q, j, R, S, T, k, b, t, U, V, W int32
	var X, Y, Z, aa, l, ab, u, v, n, o, d, ac, ad, w, ae, af int32
	var ag, x, ah, e, ai, y, aj, z, ak, al, A, am, B, an, ao, C int32
	var f, D, E, ap, F, aq, ar, p, as, q, at, au, G, av, g, aw int32
	var r, ax, H, ay, az, h, aA, aB, I, J, aC, aD, aE, aF, aG, aH int32
	var s, aI, aJ, aK int32
	var K, aL, aM int64
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	k = l0
	b = l1
	t = i
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	l = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	n = k
	o = i
	d = t
i:
	ac = m.G1
	ad = m.G1
	if ad != 0 {
		goto j
	}
	if o == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+80)))
	h = ao
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = R
	b = S
	t = T
	goto e
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	m.StepsLeft = c
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(k+4)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u+86))))
	n = v
	o = v & 128
	d = u
	goto i
c:
	ax = m.G1
	if ax == 0 {
		goto o
	}
p:
	h = r
	goto l
j:
	f = n
	D = o
q:
	if D != 0 {
		goto r
	}
	E = 1
s:
	if E != 0 {
		goto t
	}
	q = f
u:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	g = q
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
y:
	r = g
	goto c
a:
	C = *(*int32)(unsafe.Add(a, uint32(d+80)))
	f = C
	D = base.B2i32(C == 0)
	goto q
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 8191 < uint32(w) {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if 127 < uint32(ae) {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 127 < uint32(af) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 7 < uint32(ag) {
		goto a
	}
	x = b + 16
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 511 < uint32(ah) {
		goto a
	}
	e = d + 88
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ai&-8192 | w
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	z = 8
	ak = n&32895 | aj<<(uint(z)%32)&32512
	*(*uint16)(unsafe.Add(a, uint32(d+86))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b+z)))
	A = al<<13&1040384 | y&-1040385
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = A&-7340033 | am<<20&7340032
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B&8388607 | an<<23
	m.StepsLeft = c
	return
r:
	E = ac
	goto s
t:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(l == F) != 0 {
		goto z
	}
	p = f
A:
	as = m.G1
	if as == 0 {
		r = p
		goto c
	}
	q = p
	goto u
z:
	m.StepsLeft = c - 1
	aq = Fn2962(m, f, 44, 24)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		I = f
		J = 0
		goto b
	}
	p = aq
	goto A
v:
	m.StepsLeft = c - 1
	au = Fn2944(m, 44)
	a = m.M
	c = m.StepsLeft
	G = 1
	av = m.G1
	if av == G {
		I = q
		J = G
		goto b
	}
	g = au
	goto w
x:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = r
	H = d + 86
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	az = ay | 128
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(az)
	goto p
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = aB
	aL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = aM
	goto n
}
func Fn4003(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, i, ak, al, am, an, ao, ap, c, B, C int32
	var u, D, v, aq, ar, as, at, au, av, aw, g, ax, R, S, ay, az int32
	var aA, aB, aC, E, aD, aE, aF, F, G, H, aG, aH, aI, aJ, aK, aL int32
	var aM, T, aN, w, aO, U, aP, aQ, V, aR, aS, aT, aU, aV, aW, aX int32
	var I, aY, aZ, a0, W, a1, d, a2, X, Y, J, f, a3, K, a4, a5 int32
	var e, a6, L, a7, a8, a9, ba, bb, Z, N, j, bc, x, s, bd, O int32
	var P, be, bf, y, bg, bh, bi, bj, bk, bl, bm, bn, z, bo, bp, bq int32
	var br, bs, bt, bu, bv, aa, bw, bx, by, bz, bA, bB, bC, ab, bD, bE int32
	var bF, bG, bH, ac, bI, ad, bJ, bK, ae, t, A, bL, Q, bM, bN, bO int32
	var bP, bQ, bR, bS, k, l, n, o, p, q, bT, bU, bV, bW, bX, bY int32
	var r, bZ, b0, b1 int32
	h = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
	B = h
	C = h
	u = h
	D = h
	v = h
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	g = h
h:
	ax = m.G1
	R = 0
	if base.B2i32(ax == R)|base.B2i32(g == R) != 0 {
		goto i
	}
	d = C
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	J = B
	f = D
l:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
	e = J
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	N = u
	j = v
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	x = e
	s = N
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	P = x
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	y = P
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	ad = y
x:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	ae = ad
z:
	t = ae
	A = s
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
G:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 5) != 0 {
		goto H
	}
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ak
	B = ap
	C = al
	u = am
	D = an
	v = ao
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	m.StepsLeft = b
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	g = aw
	goto h
i:
	S = 0
	ay = m.G1
	if ay == 2 {
		goto K
	}
	F = 7
	G = S
	H = 16
L:
	aG = m.G1
	if aG == 2 {
		goto M
	}
	T = S
N:
	aN = m.G1
	if aN == 0 {
		goto O
	}
	w = F
P:
	aO = m.G1
	U = 0
	if base.B2i32(aO == U)|base.B2i32(T == U) != 0 {
		goto Q
	}
	V = w
R:
	aR = m.G1
	if aR == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		k = B
		l = C
		n = u
		o = D
		p = v
		q = 0
		goto a
	}
	d = W
	goto j
K:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = aD
	G = aE
	H = aF
	goto L
T:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	W = 0
	goto c
M:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	T = aM
	goto N
O:
	w = F<<12 | 256 | 26
	goto P
Q:
	m.StepsLeft = b - 1
	aP = Fn2815(m, G, w, H)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto T
	}
	V = aP
	goto R
S:
	W = V
	goto c
k:
	X = d + 12
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = d + 4
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	J = X
	f = Y
	goto l
m:
	K = 1
	m.StepsLeft = b - 1
	a4 = Fn2827(m, K, 104)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == K {
		k = J
		l = d
		n = u
		o = f
		p = v
		q = K
		goto a
	}
	e = a4
	goto n
o:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = L
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+86)))
	a9 = a8 & 65503
	*(*uint16)(unsafe.Add(a, uint32(e)+86)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	bb = ba & 224
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(bb)
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	N = base.B2i32(Z&256 == L)
	j = Z
	goto p
q:
	if N != 0 {
		x = base.B2i32(c == 0)
		s = c & 3
		goto r
	}
	t = e
	A = c & 3
	goto A
s:
	if x != 0 {
		y = x
		goto b
	}
	O = s | j&2048
	if O != 0 {
		y = O
		goto b
	}
	P = O
	goto t
u:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = P
		l = d
		n = s
		o = f
		p = j
		q = 2
		goto a
	}
	goto v
w:
	bh = m.G1
	if bh == 2 {
		goto U
	}
	z = c
V:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto W
	}
	aa = 0
X:
	if base.B2i32(bo == 0)|base.B2i32(aa == 0) != 0 {
		goto Y
	}
Z:
	bx = m.G1
	if bx == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		k = y
		l = d
		n = s
		o = f
		p = j
		q = 3
		goto a
	}
	ad = ac
	goto x
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	z = bn
	goto V
ab:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ab
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = z
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ab
	ac = 0
	goto d
W:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aa = bv
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4984(m, z)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ab
	}
	goto Z
aa:
	ac = z
	goto d
y:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = bK
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(t+28))) = c
	Q = 0
	if base.B2i32(A == Q)&base.B2i32(c != Q) != Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t+32))) = c
	m.StepsLeft = b
	return d
D:
	m.StepsLeft = b - 1
	Fn2819(m, d, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		k = t
		l = d
		n = A
		o = f
		p = j
		q = 4
		goto a
	}
	goto E
F:
	bP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(bP+32))) = c
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, d, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		k = t
		l = d
		n = A
		o = f
		p = j
		q = 5
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return d
}
func Fn4029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, i, aj, ak, al, am, g, p, C, q, an int32
	var ao, ap, aq, ar, as, at, r, au, av, c, aw, D, ax, ay, s, az int32
	var aA, e, aB, aC, t, aD, u, v, E, F, G, H, I, j, h, k int32
	var J, K, w, x, l, L, aE, aF, aG, aH, N, aI, aJ, O, f, P int32
	var y, z, n, Q, A, R, S, T, B, U, V, W, X, Y, aK, Z int32
	var aL, aM, aa, ab, ac, ad, aN, aO, aP, aQ, aR, aS, o, aT, aU, aV int32
	d = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	g = l0
	p = l1
	C = d
	q = d
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	r = d
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	c = C
i:
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(r == D) != 0 {
		goto j
	}
	s = q
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	X = g
	Y = c
m:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = aj
	p = am
	C = ak
	q = al
	goto e
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ad
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto g
h:
	av = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c = av
	goto i
j:
	m.StepsLeft = b - 1
	ax = Fn3781(m, g)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		aa = g
		ab = c
		ac = q
		ad = 0
		goto b
	}
	s = ax
	goto k
l:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c+84))))
	if 0 <= aA {
		goto q
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+86))))
	if t&30 != 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+60)))
	u = 0
	v = aD
	E = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = v + 1
	G = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	H = int32(int64(G&127<<(uint(u)%32)) | int64(E))
	I = u + 7
	if G < 0 {
		u = I
		v = F
		E = H
		goto s
	}
	j = I
	h = F
	k = H
a:
	J = h + k
	K = j
	w = h
	x = c
	l = d
	L = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) <= uint32(w) {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	if aE&128 == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+80)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	N = aH
v:
	if uint32(N) <= uint32(l) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s+l<<2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[62]))))
	O = 0
	f = w
	P = x
	y = O
	z = O
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) <= uint32(f) {
		goto x
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	Q = int32(int64(z) | int64(n&127<<(uint(y)%32)))
	A = f + 1
	if n < 0 {
		f = A
		P = n
		y = y + 7
		z = Q
		goto w
	}
	R = A
	S = A
	T = n
	B = Q
y:
	U = 1
	V = L + (0 - B&U ^ int32(uint32(B)>>(uint(U)%32)))
	W = l + aJ
	if uint32(W) <= uint32(p) {
		K = R
		w = S
		x = T
		l = W
		L = V
		goto t
	}
	m.StepsLeft = b
	return V
q:
	e = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if e != 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(e)))
		aC = *(*int32)(unsafe.Add(a, uint32(e+4)))
		j = e
		h = aB<<3 + e + 8
		k = aC
		goto a
	}
	j = e
	h = 16976656
	k = d
	goto a
r:
	j = t
	h = c + 60
	k = int32(uint32(t)>>1) & 15
	goto a
c:
	X = K
	Y = x
	goto m
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c+88)))
	N = aF & 8191
	goto v
x:
	R = f
	S = f
	T = P
	B = z
	goto y
n:
	m.StepsLeft = b - 1
	Fn2365(m, 16821407, 0)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aL = m.G1
	if aL == Z {
		aa = X
		ab = Y
		ac = s
		ad = Z
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4043(m *base.Module, l0 int32) int32 {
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
	b1 = Fn4016(m, d)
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
		q = 18652948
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
	aJ = 18654428
aa:
	q = aJ
	goto b
Y:
	q = 18652944
	goto b
X:
	q = 18652940
	goto b
Z:
	aJ = 18652876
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
	ce = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ad = cd
	aN = cg
	aO = ce
	aP = cf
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
	cq = Fn4409(m, ad)
	a = m.M
	b = m.StepsLeft
	K = cq
	L = 2
	ag = af
	N = af + 15
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn6783(m, K, N, 3956)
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
	cx = Fn5914(m, O)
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
	ah = 16914038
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
	c7 = Fn5912(m, 120)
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
	Fn5799(m, l, an, ah, S)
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
	dL = *(*int32)(unsafe.Add(a, _consts[63]))
	U = dL
	V = bm ^ v - bm
	goto aR
aS:
	at = 1
	m.StepsLeft = b - 1
	dN = Fn1604(m, U, at, at)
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
	ay = 16914148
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
	en = Fn5912(m, 120)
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
	Fn5799(m, o, aE, ay, Y)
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
func Fn4129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, aM, e, g, af int32
	var ag, Q, A, aN, aO, aP, aQ, aR, aS, aT, i, aU, B, C, aV, ah int32
	var aW, j, R, aX, S, ai, aY, aj, l, D, n, b, d, f, aZ, E int32
	var F, a0, ak, T, U, a1, al, a2, a3, am, V, o, a4, an, ao, G int32
	var a5, H, a6, I, a7, a8, ap, a9, W, ba, aq, bb, ar, as, at, J int32
	var p, q, bc, bd, be, X, bf, r, K, L, N, O, P, bg, au, av int32
	var bh, bi, Y, Z, aa, ab, ac, ad, bj, aw, bk, bl, bm, bn, bo, bp int32
	var bq, ax, br, bs, bt, bu, bv, bw, bx, ay, by, bz, ae, bA, az, aA int32
	var bB, bC, bD, bE, bF, bG, bH, aB, bI, bJ, bK, bL, bM, bN, bO, s int32
	var t, u, v, w, x, y, bP, bQ, bR, bS, bT, bU, k, bV, bW, bX int32
	z = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = l0
	g = l1
	af = l2
	ag = z
	Q = z
	A = z
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	i = z
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	B = af
	C = ag
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	l = e
	D = g
	n = B
	b = C
	d = Q
	f = A
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	E = l
	F = D
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	U = E
q:
	a1 = m.G1
	al = 0
	if base.B2i32(a1 == al)|base.B2i32(i == al) != 0 {
		goto r
	}
	am = F
s:
	V = U
	o = am
b:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	ao = V
	G = o
u:
	a5 = m.G1
	if a5 != 0 {
		goto v
	}
	H = base.B2i32(b&1 == 0)
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	I = H
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	W = I
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
	aq = W
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	as = aq
	at = n
E:
	J = as
	p = G
	q = at
c:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	X = J
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	r = X
	K = p
	L = q
	N = b
	O = d
	P = f
d:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	Y = r
	Z = K
	aa = L
	ab = N
	ac = O
	ad = P
e:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	bO = m.G1
	if bO == 0 {
		goto N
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
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aH
	g = aM
	af = aI
	ag = aJ
	Q = aK
	A = aL
	goto g
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = y
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	m.StepsLeft = c
	return 0
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto i
j:
	B = 1
	C = base.B2i32(e <= 0)
	goto k
l:
	if C != 0 {
		r = e
		K = g
		L = B
		N = C
		O = Q
		P = A
		goto d
	}
	ah = 2
	if e != 1 {
		goto O
	}
	j = B
	R = ah
P:
	if uint32(e) <= uint32(j) {
		S = ah
		ai = j
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j<<2+g)))
	S = aX
	ai = j + 1
Q:
	if ai != e {
		r = e
		K = g
		L = j
		N = R
		O = S
		P = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = 2
	l = e - aj
	D = -1
	n = aj
	b = R
	d = S
	f = aY
	goto m
O:
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	j = 2
	R = aW
	goto P
n:
	switch l {
	case 0:
		ao = l
		G = D
		goto u
	case 1:
	default:
		J = l
		p = D
		q = n
		goto c
	}
	E = base.B2i32(d == 2)
	F = -1
	goto o
p:
	if E != 0 {
		V = E
		o = F
		goto b
	}
	ak = 0
	T = base.B2i32(d&1 == ak)
	if T != ak {
		U = T
		goto q
	}
	V = T
	o = d >> 1
	goto b
r:
	m.StepsLeft = c - 1
	a2 = Fn4254(m, d)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		s = U
		t = F
		u = n
		v = b
		w = d
		x = f
		y = 0
		goto a
	}
	am = a2
	goto s
t:
	an = base.B2i32(b != 2)
	if b != 2 {
		J = an
		p = o
		q = b
		goto c
	}
	Y = an
	Z = o
	aa = b
	ab = b
	ac = d
	ad = f
	goto e
v:
	H = ao
	goto w
x:
	if H != 0 {
		aq = H
		goto C
	}
	I = b >> 1
	goto y
z:
	m.StepsLeft = c - 1
	a8 = Fn4130(m, f, 2, I)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a9 = m.G1
	if a9 == ap {
		s = I
		t = G
		u = n
		v = b
		w = d
		x = f
		y = ap
		goto a
	}
	W = a8
	goto A
B:
	m.StepsLeft = c
	return W
D:
	ar = base.B2i32(b == 2)
	if b == 2 {
		Y = ar
		Z = G
		aa = b
		ab = b
		ac = d
		ad = f
		goto e
	}
	as = ar
	at = b
	goto E
F:
	m.StepsLeft = c - 1
	bd = Fn4130(m, f, q, p)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		s = J
		t = p
		u = q
		v = b
		w = d
		x = f
		y = 2
		goto a
	}
	X = bd
	goto G
H:
	m.StepsLeft = c
	return X
I:
	au = 1
	av = 3
	m.StepsLeft = c - 1
	Fn6954(m, r, au, av)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == au {
		s = r
		t = K
		u = L
		v = N
		w = O
		x = P
		y = av
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aw = 0
	bk = m.G1
	if bk == 2 {
		goto R
	}
	ax = aw
S:
	br = m.G1
	if br == 2 {
		goto T
	}
	ay = aw
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	ae = ax
W:
	bA = m.G1
	az = 0
	if base.B2i32(bA == az)|base.B2i32(ay == az) != 0 {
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
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 4
		goto a
	}
	goto M
R:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ax = bq
	goto S
ab:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + aB
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + aB
	goto aa
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ay = bx
	goto U
V:
	bz = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = bz
	goto W
X:
	aA = 0
	m.StepsLeft = c - 1
	Fn2345(m, ae, 16881707, aA)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, c, l int32
	var n, o, w, p, L, al, am, an, ao, ap, aq, ar, q, as, at, N int32
	var e, au, O, av, aw, ax, ay, az, r, aA, aB, aC, aD, s, x, y int32
	var z, aE, aF, aG, aH, aI, aJ, aK, aL, P, Q, aM, aN, R, aO, aP int32
	var aQ, aR, aS, aT, aU, t, aV, aW, aX, S, aY, d, aZ, a0, A, h int32
	var T, i, j, U, V, k, a1, B, C, u, a2, W, a3, a4, v, a5 int32
	var X, a6, a7, Y, a8, a9, D, E, ba, bb, bc, F, G, H, I, J int32
	var bd, be, bf, bg, bh, bi, g, bj, bk, bl int32
	K = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	c = l0
	l = l1
	n = l2
	o = l3
	w = l4
	p = l5
	L = K
h:
	al = m.G1
	if al == 2 {
		goto i
	}
	q = K
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	e = L
l:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(q == O) != 0 {
		goto m
	}
	d = o
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	B = c
	C = l
	u = n
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	v = B
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	Y = v
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	D = Y
	E = C
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = ae
	l = ak
	n = af
	o = ag
	w = ah
	p = ai
	L = aj
	goto h
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = J
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	m.StepsLeft = b
	return 0
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto j
k:
	at = m.G0
	N = at - 32
	m.G0 = N
	e = N
	goto l
m:
	av = m.G1
	if av == 2 {
		goto B
	}
	s = c
	x = l
	y = n
	z = o
C:
	aE = m.G1
	aF = m.G1
	if aF == 2 {
		goto D
	}
	P = 0
E:
	if base.B2i32(aE == 0)|base.B2i32(P == 0) != 0 {
		goto F
	}
	R = s
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G1
	if aY == 1 {
		F = c
		G = l
		H = n
		I = o
		J = 0
		goto c
	}
	d = S
	goto n
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aA
	x = aB
	y = aC
	z = aD
	goto C
I:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	S = 0
	goto d
D:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aL
	goto E
F:
	Q = 1
	m.StepsLeft = b - 1
	aM = Fn7002(m, s, x, y, z, Q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == Q {
		goto I
	}
	R = aM
	goto G
H:
	S = R
	goto d
o:
	a0 = base.B2i32(c == 0)
	if c == 0 {
		h = a0
		goto e
	}
	A = c & 3
	if A != 0 {
		h = A
		goto e
	}
	i = A
	j = c + 4
a:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	k = d + 4
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(U == a1)
	C = i
	u = U
	goto p
e:
	switch c {
	case 0:
		i = h
		j = 18652948
		goto a
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	T = 18654428
M:
	i = h
	j = T
	goto a
K:
	i = h
	j = 18652944
	goto a
J:
	i = h
	j = 18652940
	goto a
L:
	T = 18652876
	goto M
f:
	switch d {
	case 0:
		k = 18652948
		goto b
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if d&1 != 0 {
		goto P
	}
	V = 18654428
Q:
	k = V
	goto b
O:
	k = 18652944
	goto b
N:
	k = 18652940
	goto b
P:
	V = 18652876
	goto Q
q:
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = u
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
		a4 = *(*int32)(unsafe.Add(a, _consts[15]))
		v = a4
		goto r
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w+128))))
	a3 = base.B2i32(W == 0)
	if W == 0 {
		Y = a3
		goto v
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return d
s:
	m.StepsLeft = b - 1
	Fn2345(m, v, 16870840, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		F = v
		G = C
		H = u
		I = d
		J = X
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	a9 = *(*int32)(unsafe.Add(a, _consts[15]))
	D = a9
	E = e + 16
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16806062, E)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = D
		G = E
		H = u
		I = d
		J = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4285(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, T, U, V, W, X, k, Y, f, Z, aa, ab, ac, ad, ae, af int32
	var x, ag, l, y, n, ah, z, A, ai, aj, ak, al, am, g, an, ao int32
	var o, B, ap, aq, ar, as, at, au, av, C, aw, ax, p, ay, D, E int32
	var az, aA, b, aB, F, G, aC, d, H, I, J, K, e, aD, aE, aF int32
	var aG, aH, aI, h, aJ, aK, aL, q, aM, L, aN, aO, aP, aQ, aR, aS int32
	var aT, r, aU, aV, aW int32
	var N, aX, aY, O, P, s, t, Q, u, v, aZ, a0, i, j, R, S int64
	w = 0
	N = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	f = l0
	O = N
	P = N
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	x = w
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	n = f
	u = O
	v = P
h:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(x == z) != 0 {
		goto i
	}
	L = n
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int64)(unsafe.Add(a, uint32(k)+12))
	aY = *(*int64)(unsafe.Add(a, uint32(k)+4))
	f = Y
	O = aY
	P = aX
	goto d
l:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = v
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	x = af
	goto f
g:
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int64)(unsafe.Add(a, uint32(f)+8))
	Q = 0
	if t == Q {
		goto m
	}
	l = base.B2i32(t != Q)
n:
	if l == 0 {
		goto o
	}
	n = l
	u = s
	v = t
	goto h
m:
	l = base.B2i32(1073741823 < uint64(s))
	goto n
o:
	y = 1
	m.StepsLeft = c
	return base.I32_wrap_i64(s)<<(uint(y)%32) | y
i:
	A = 0
	ai = m.G1
	if ai == 2 {
		goto p
	}
	o = A
	B = w
	i = u
	j = v
q:
	ap = m.G1
	if ap == 2 {
		goto r
	}
	C = A
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	p = B
u:
	ay = m.G1
	D = 0
	if base.B2i32(ay == D)|base.B2i32(C == D) != 0 {
		goto v
	}
	b = o
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aM = m.G1
	if aM == 1 {
		goto l
	}
	L = q
	goto j
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	aZ = *(*int64)(unsafe.Add(a, uint32(g)))
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	o = ao
	B = an
	i = aZ
	j = a0
	goto q
y:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(h))) = i
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
	q = 0
	goto a
r:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	C = av
	goto s
t:
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	p = ax
	goto u
v:
	E = 1
	m.StepsLeft = c - 1
	az = Fn1604(m, p, 4, E)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == E {
		goto y
	}
	b = az
	goto w
x:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = F & 16384
	if G != 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = aC
A:
	H = base.I32_wrap_i64(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	R = 32
	S = int64(uint64(j) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(d+12))) = uint32(S)
	I = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(d+8))) = I
	J = 4
	K = base.I32_wrap_i64(int64(uint64(i) >> (uint(R) % 64)))
	*(*int32)(unsafe.Add(a, uint32(d+J))) = K
	if S != 0 {
		e = J
		goto b
	}
	if I != 0 {
		e = 3
		goto b
	}
	if K != 0 {
		e = 2
		goto b
	}
	e = base.B2i32(H != 0)
b:
	if G != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	q = b
	goto a
z:
	d = b + 12
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = F&-16744449 | e<<15
	q = b
	goto a
k:
	m.StepsLeft = c
	return L
}
func Fn4532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = 17901206
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if bf == c&255 {
		goto Q
	}
	bg = 17901207
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bh == c&255 {
		s = bg
		t = 10
		goto c
	}
	aj = 9
	ak = 17901208
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17901206
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn2345(m, w, 16806243, e)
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
	bq = 17901206
	br = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if br == c&255 {
		goto X
	}
	bs = 17901207
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bt == c&255 {
		z = bs
		A = 10
		goto d
	}
	au = 9
	av = 17901208
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 17901206
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	G = bB
	H = e + 16
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16806243, H)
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
	bG = *(*int32)(unsafe.Add(a, _consts[67]))
	W = bG
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16944828, 0)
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
func Fn4593(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, c, e int32
	var w, x, y, z, A, aj, ak, al, am, an, ao, ap, r, aq, ar, B int32
	var as, C, i, D, E, F, G, at, s, au, H, I, t, J, h, u int32
	var av, v, aw, K, L, j, N, O, ax, ay, P, k, l, az, n, aA int32
	var Q, aB, aC, o, aD, aE, p, q, aF, R, aG, aH, S, aI, aJ, aK int32
	var T, U, V, W, aL, aM, aN, aO, aP, aQ, f, aR, aS, aT int32
	g = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	e = l1
	w = g
	x = g
	y = g
	z = g
	A = g
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	r = g
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	t = w
	J = x
	h = y
	u = z
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	K = t
	L = J
k:
	j = K
	N = L
	O = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto m
	}
	k = N
	l = O
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	n = j
p:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(r == Q) != 0 {
		goto q
	}
r:
	aC = m.G1
	if aC == 0 {
		goto b
	}
	o = n
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	p = k
	q = l
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
b:
	aI = m.G1
	if aI == 0 {
		goto y
	}
a:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 28
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = ac
	e = ad
	w = ae
	x = af
	y = ag
	z = ai
	A = ah
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = W
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 28
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = ap
	goto g
h:
	ar = *(*int32)(unsafe.Add(a, uint32(e+48)))
	B = c + 224
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ar&134219720 | as&-134219721
	C = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(c+216))) = C
	i = *(*int32)(unsafe.Add(a, uint32(c+128)))
	D = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if D == 0 {
		goto B
	}
	F = D
C:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = F
D:
	if C <= 0 {
		goto E
	}
	G = i + 16
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	s = at
F:
	*(*int32)(unsafe.Add(a, uint32(i+24))) = s
	au = *(*int32)(unsafe.Add(a, uint32(e+40)))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = au
	H = c + 168
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	t = base.B2i32(I == 0)
	J = s
	h = I
	u = H
	goto i
B:
	E = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if E == 0 {
		goto D
	}
	F = E
	goto C
E:
	s = 0
	goto F
j:
	if t != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+24)))
	aw = base.B2i32(v == 0)
	if v == 0 {
		goto a
	}
	K = v
	L = aw
	goto k
m:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(uint32(ay)>>8)&127 - 14
	k = P
	l = base.B2i32(uint32(P) < 3)
	goto n
o:
	if l != 0 {
		o = j
		goto s
	}
	n = j + 4
	goto p
q:
	m.StepsLeft = b - 1
	Fn4572(m, c, n, 16866496)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		T = n
		U = k
		V = l
		W = 0
		goto c
	}
	goto r
t:
	aE = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[68])))
	p = aE
	q = o + 4
	goto u
v:
	m.StepsLeft = b - 1
	Fn4572(m, c, q, p)
	a = m.M
	b = m.StepsLeft
	R = 1
	aG = m.G1
	if aG == R {
		T = o
		U = p
		V = q
		W = R
		goto c
	}
	goto w
x:
	S = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if S != 0 {
		j = S
		N = p
		O = q
		goto l
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+28))) = h
	goto a
z:
	aK = *(*int32)(unsafe.Add(a, uint32(e+44)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	goto A
}
func Fn4636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = Fn4221(m, l, 43, 36)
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
	aB = Fn4629(m, f, o, g, p)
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
func Fn4637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = Fn4695(m, e, f, g, n)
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
	aG = Fn4695(m, i, f, c, n)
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
func Fn4782(m *base.Module, l0 int32, l1 int32) int32 {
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
	if aF != 2857 {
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
	if D == 17997600 {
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
	Fn2371(m, g, 17997600)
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
	Fn2372(m, n, 16872902)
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
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bu, bv, bw, bx, by, p, bz, bA, bB, bC, bD, c, z, A, az int32
	var aA, bE, bF, bG, bH, bI, bJ, bK, f, bL, aB, T, aC, q, B, bM int32
	var aD, U, bN, aE, aF, d, C, bO, aG, D, bP, bQ, bR, bS, bT, r int32
	var bU, bV, bW, bX, bY, V, E, aH, W, aI, bZ, b0, b1, b2, b3, b4 int32
	var b5, X, b6, aJ, Y, Z, aa, b7, aK, b8, b9, h, ca, aL, cb, cc int32
	var aM, ab, cd, aN, ce, cf, aO, aP, aQ, cg, ch, ci, cj, ck, cl, s int32
	var cm, cn, co, aR, cp, e, cq, g, aS, cr, cs, aT, ct, i, aU, cu int32
	var aV, cv, aW, cw, aX, F, cx, aY, cy, cz, cA, cB, cC, G, cD, cE int32
	var cF, cG, ac, ad, t, aZ, cH, cI, cJ, cK, cL, cM, cN, a0, cO, cP int32
	var ae, af, cQ, a1, cR, cS, a2, cT, cU, cV, cW, cX, cY, cZ, H, c0 int32
	var c1, c2, a3, a4, c3, ag, c4, ah, ai, c5, a5, I, J, c6, a6, c7 int32
	var c8, c9, da, db, K, dc, dd, de, df, aj, ak, u, a7, dg, dh, di int32
	var dj, dk, dl, dm, a8, dn, do, al, am, dp, a9, dq, dr, ba, ds, dt int32
	var du, dv, dw, dx, dy, L, dz, dA, dB, bb, dC, an, dD, bc, N, dE int32
	var dF, O, dG, bd, dH, dI, dJ, dK, dL, P, dM, dN, dO, dP, ao, ap int32
	var v, be, dQ, dR, dS, dT, dU, dV, dW, bf, dX, dY, aq, ar, dZ, bg int32
	var d0, d1, bh, d2, d3, d4, d5, d6, d7, d8, Q, d9, ea, eb, bi, ec int32
	var bj, j, w, ed, ee, bk, bl, ef, bm, eg, eh, ei, ej, ek, as, el int32
	var em, en, at, x, au, eo, ep, eq, er, es, et, eu, av, ev, ew, R int32
	var ex, bn, bo, ey, ez, aw, eA, eB, ax, eC, eD, bp, eE, eF, bq, br int32
	var bs, eG, eH, eI, eJ, eK, eL, ay, eM, eN, eO, eP, eQ, bt, eR, eS int32
	var eT, k, l, n, o, eU, eV, eW, eX, eY, eZ, y, e0, e1, e2 int32
	_, _ = eD, eR
	S = 0
	bu = m.G1
	if bu == 2 {
		goto m
	}
	c = l0
	z = l1
	A = l2
	az = S
	aA = S
n:
	bE = m.G1
	if bE == 2 {
		goto o
	}
	f = S
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	d = az
	C = aA
r:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(f == aG) != 0 {
		goto s
	}
	e = C
t:
	cq = m.G1
	if cq == 0 {
		goto u
	}
	F = z
v:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	ag = c
x:
	c4 = m.G1
	if c4 == 0 {
		j = ag
		w = F
		goto c
	}
	ah = ag
	ai = F
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	I = ah
	J = ai
A:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	an = I
C:
	dD = m.G1
	if dD == 0 {
		j = an
		w = J
		goto c
	}
	bc = an
	N = J
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	O = bc
F:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	bj = O
H:
	j = bj
	w = N
c:
	ed = m.G1
	ee = m.G1
	if ee != 0 {
		goto I
	}
	bk = base.B2i32(A == 0)
J:
	if bk != 0 {
		goto K
	}
	bl = 1
L:
	if bl != 0 {
		goto M
	}
N:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	eT = m.G1
	if eT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bz
	z = bD
	A = bA
	az = bB
	aA = bC
	goto n
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = o
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 20
	m.StepsLeft = b
	return 0
o:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto p
q:
	aB = m.G0
	T = aB + -64
	m.G0 = T
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	q = c + 4
b:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B == 0 {
		goto R
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bM&8220 != 0 {
		goto S
	}
	aE = B
T:
	aF = aE
U:
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = aF
	d = T
	C = aB + -16
	goto r
d:
	switch c {
	case 0:
		q = 18652948
		goto b
	default:
	case 2:
		goto V
	case 6:
		goto W
	}
	if c&1 != 0 {
		goto X
	}
	aC = 18654428
Y:
	q = aC
	goto b
W:
	q = 18652944
	goto b
V:
	q = 18652940
	goto b
X:
	aC = 18652876
	goto Y
R:
	aF = 0
	goto U
S:
	aD = B
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bN&8220 != 0 {
		aD = U
		goto Z
	}
	aE = U
	goto T
s:
	D = 0
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	V = 16918065
	E = C
	aH = D
	W = D
	aI = D
ab:
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	X = D
ad:
	b6 = m.G1
	if b6 == 0 {
		goto ae
	}
	Z = aH
	aa = aI
af:
	b7 = m.G1
	aK = 0
	if base.B2i32(b7 == aK)|base.B2i32(X == aK) != 0 {
		goto ag
	}
	h = Z
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
	ab = W
aj:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(X == 1) != 0 {
		goto ak
	}
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		k = c
		l = z
		n = C
		o = 0
		goto a
	}
	e = aR
	goto t
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = bU
	E = bY
	aH = bV
	W = bW
	aI = bX
	goto ab
f:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aQ
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	aR = 0
	goto e
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	X = b5
	goto ad
ae:
	aJ = m.G0
	Y = aJ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = E
	Z = aJ
	aa = Y
	goto af
ag:
	m.StepsLeft = b - 1
	b8 = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aO = Z
		aP = W
		aQ = 0
		goto f
	}
	h = b8
	goto ah
ai:
	aL = h + 16
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cb&32 != 0 {
		goto an
	}
	aM = aL
ao:
	ab = aM
	goto aj
an:
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cc
	goto ao
ak:
	m.StepsLeft = b - 1
	Fn5799(m, h, ab, V, E)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ce = m.G1
	if ce == aN {
		aO = h
		aP = ab
		aQ = aN
		goto f
	}
	goto al
am:
	m.G0 = aa + 16
	aR = h
	goto e
u:
	g = z
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aS != 3 {
		goto aq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+20)))
	g = cs
	goto ap
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	i = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	if aU&31 == 5 {
		aW = i
		goto as
	}
g:
	if aU&8192 != 0 {
		goto at
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aV = cu
au:
	cv = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cv
as:
	cw = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(cw+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	F = aX
	goto v
aq:
	switch aS {
	case 0:
	case 1:
		bc = c
		N = g
		goto D
	case 2:
		ah = c
		ai = g
		goto y
	default:
		j = c
		w = g
		goto c
	}
	goto ar
at:
	aV = i + 12
	goto au
w:
	aY = 0
	cy = m.G1
	if cy == 2 {
		goto av
	}
	ac = e
	ad = 16883257
	t = d
	aZ = aY
aw:
	cH = m.G1
	if cH == 2 {
		goto ax
	}
	a0 = aY
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	af = aZ
aA:
	cQ = m.G1
	a1 = 0
	if base.B2i32(cQ == a1)|base.B2i32(a0 == a1) != 0 {
		goto aB
	}
	a2 = t
aC:
	cT = m.G1
	if cT == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a4 = 1
	c3 = m.G1
	if c3 == a4 {
		k = c
		l = F
		n = e
		o = a4
		goto a
	}
	ag = a3
	goto x
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ac = cD
	ad = cE
	t = cF
	aZ = cG
	goto aw
aE:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = af
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	a3 = 0
	goto h
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a0 = cN
	goto ay
az:
	cP = m.G0
	ae = cP - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = t
	af = ae
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn5794(m, ac, ad, t)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aE
	}
	a2 = cR
	goto aC
aD:
	m.G0 = af + 16
	a3 = a2
	goto h
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	I = d + 16
	J = a5
	goto A
B:
	a6 = 0
	c7 = m.G1
	if c7 == 2 {
		goto aF
	}
	aj = e
	ak = 16942095
	u = I
	a7 = a6
aG:
	dg = m.G1
	if dg == 2 {
		goto aH
	}
	a8 = a6
aI:
	dn = m.G1
	if dn == 0 {
		goto aJ
	}
	am = a7
aK:
	dp = m.G1
	a9 = 0
	if base.B2i32(dp == a9)|base.B2i32(a8 == a9) != 0 {
		goto aL
	}
	ba = u
aM:
	ds = m.G1
	if ds == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dC = m.G1
	if dC == 1 {
		k = I
		l = J
		n = e
		o = 2
		goto a
	}
	an = bb
	goto C
aF:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	de = *(*int32)(unsafe.Add(a, uint32(K)+8))
	df = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aj = dc
	ak = dd
	u = de
	a7 = df
	goto aG
aO:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bb = 0
	goto i
aH:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a8 = dm
	goto aI
aJ:
	do = m.G0
	al = do - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = u
	am = al
	goto aK
aL:
	m.StepsLeft = b - 1
	dq = Fn5794(m, aj, ak, u)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aO
	}
	ba = dq
	goto aM
aN:
	m.G0 = am + 16
	bb = ba
	goto i
E:
	dF = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dF
	O = d + 32
	goto F
G:
	bd = 0
	dH = m.G1
	if dH == 2 {
		goto aP
	}
	ao = e
	ap = 16824189
	v = O
	be = bd
aQ:
	dQ = m.G1
	if dQ == 2 {
		goto aR
	}
	bf = bd
aS:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	ar = be
aU:
	dZ = m.G1
	bg = 0
	if base.B2i32(dZ == bg)|base.B2i32(bf == bg) != 0 {
		goto aV
	}
	bh = v
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ec = m.G1
	if ec == 1 {
		k = O
		l = N
		n = e
		o = 3
		goto a
	}
	bj = bi
	goto H
aP:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	dN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ao = dM
	ap = dN
	v = dO
	be = dP
	goto aQ
aY:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ar
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bi = 0
	goto j
aR:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bf = dW
	goto aS
aT:
	dY = m.G0
	aq = dY - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = v
	ar = aq
	goto aU
aV:
	m.StepsLeft = b - 1
	d0 = Fn5794(m, ao, ap, v)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aY
	}
	bh = d0
	goto aW
aX:
	m.G0 = ar + 16
	bi = bh
	goto j
I:
	bk = j
	goto J
K:
	bl = ed
	goto L
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 4) != 0 {
		goto aZ
	}
a0:
	goto N
aZ:
	bm = 0
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	at = e
	x = A
	au = bm
a2:
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	av = bm
a4:
	ev = m.G1
	if ev == 0 {
		goto a5
	}
	R = at
a6:
	ex = m.G1
	bn = 0
	if base.B2i32(ex == bn)|base.B2i32(av == bn) != 0 {
		goto a7
	}
a8:
	ez = m.G1
	if ez == 0 {
		goto a9
	}
	aw = R
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	ax = au
bc:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(av == 1) != 0 {
		goto bd
	}
be:
	eF = m.G1
	if eF == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		k = j
		l = w
		n = e
		o = 4
		goto a
	}
	goto a0
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	em = *(*int32)(unsafe.Add(a, uint32(as)+4))
	en = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = el
	x = em
	au = en
	goto a2
l:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bs
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bq
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = br
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	goto k
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	av = eu
	goto a4
a5:
	if x != 0 {
		aw = at
		goto ba
	}
	ew = *(*int32)(unsafe.Add(a, _consts[12]))
	R = ew
	goto a6
a7:
	bo = 0
	m.StepsLeft = b - 1
	Fn2345(m, R, 16831967, bo)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bq = R
		br = au
		bs = bo
		goto l
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	eB = Fn8202(m, x)
	a = m.M
	b = m.StepsLeft
	ax = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	eD = Fn5919(m, aw, x, ax)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eE = m.G1
	if eE == bp {
		bq = aw
		br = ax
		bs = bp
		goto l
	}
	goto be
O:
	bt = 1
	m.StepsLeft = b - 1
	eR = Fn5919(m, e, 16914741, bt)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bt {
		k = j
		l = w
		n = e
		o = 5
		goto a
	}
	goto P
Q:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
}
func Fn4847(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, t, aj, ak, al, am, c, O, p, q, an int32
	var ao, ap, aq, ar, as, at, g, au, h, av, aw, P, Q, u, D, d int32
	var ax, v, E, F, ay, R, az, aA, S, aB, T, U, aC, V, aD, W int32
	var X, G, Y, Z, aE, aa, aF, ab, i, e, f, aG, ac, aH, aI, w int32
	var aJ, aK, ad, aL, H, aM, I, aN, aO, x, aP, aQ, aR, y, aS, aT int32
	var aU, J, aV, K, aW, aX, L, aY, aZ, a0, N, a1, r, z, A, B int32
	var a2, a3, a4, j, k, l, n, o, a5, a6, a7, a8, a9, ba, C, bb int32
	var bc, bd int32
	s = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	c = l0
	O = s
	p = s
	q = s
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	g = s
f:
	au = m.G1
	if au != 0 {
		goto g
	}
	h = base.B2i32(c == 0)
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	u = h
	D = p
	d = q
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	F = D
l:
	ay = m.G1
	R = 0
	if base.B2i32(ay == R)|base.B2i32(g == R) != 0 {
		goto m
	}
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	S = F
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	W = c
	X = u
r:
	G = W
	Y = X
	Z = S
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = m.G1
	if aE == 0 {
		goto t
	}
	i = G
	e = Y
	f = Z
u:
	aG = m.G1
	if e != 0 {
		goto v
	}
	ac = 1
w:
	if ac != 0 {
		goto x
	}
	K = i
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	L = K
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
	N = L
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	r = N
	z = e
	A = f
	B = d
b:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 5) != 0 {
		goto E
	}
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aj
	O = am
	p = ak
	q = al
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = o
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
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
	g = at
	goto f
g:
	h = O
	goto h
i:
	if h != 0 {
		r = c
		z = h
		A = p
		B = q
		goto b
	}
	if c&3 != 0 {
		r = c
		z = h
		A = p
		B = q
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		r = c
		z = h
		A = p
		B = q
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	u = Q
	D = Q
	d = P
	goto j
k:
	v = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 17997600 {
		S = v
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if E != 0 {
		v = E
		goto H
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, u, 17997600)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		j = c
		k = u
		l = F
		n = d
		o = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = c + 20
	U = d & 1
	if U != 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	V = aC
J:
	aD = *(*int32)(unsafe.Add(a, uint32(V+16)))
	W = aD
	X = U
	goto r
I:
	V = T
	goto J
t:
	aa = *(*int32)(unsafe.Add(a, uint32(G+8)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = aF & 15
	i = aa
	e = base.B2i32(ab == 6)
	f = ab
	goto u
v:
	ac = aG
	goto w
x:
	aH = m.G1
	if aH == 0 {
		goto K
	}
	w = i
L:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	H = w
N:
	aM = m.G1
	if aM == 0 {
		goto O
	}
	I = H
P:
	aN = m.G1
	if aN == 0 {
		goto Q
	}
	x = I
R:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	y = x
T:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	J = y
V:
	aV = m.G1
	if aV == 0 {
		goto W
	}
	K = J
	goto y
K:
	switch f {
	case 0:
	default:
		L = i
		goto A
	case 4:
		I = i
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+8)))
	w = aI
	goto L
M:
	m.StepsLeft = b - 1
	aK = Fn4861(m, w)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aL = m.G1
	if aL == ad {
		j = w
		k = e
		l = f
		n = d
		o = ad
		goto a
	}
	H = aK
	goto N
O:
	m.StepsLeft = b
	return H
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(I+8)))
	x = aO
	goto R
S:
	m.StepsLeft = b - 1
	aQ = Fn4782(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = x
		k = e
		l = f
		n = d
		o = 2
		goto a
	}
	y = aQ
	goto T
U:
	m.StepsLeft = b - 1
	aT = Fn4861(m, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = y
		k = e
		l = f
		n = d
		o = 3
		goto a
	}
	J = aT
	goto V
W:
	m.StepsLeft = b
	return J
z:
	aX = *(*int32)(unsafe.Add(a, uint32(K+8)))
	G = aX
	Y = e
	Z = f
	goto s
B:
	m.StepsLeft = b - 1
	aZ = Fn4861(m, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = L
		k = e
		l = f
		n = d
		o = 4
		goto a
	}
	N = aZ
	goto C
D:
	m.StepsLeft = b
	return N
E:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16872902)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = r
		k = z
		l = A
		n = B
		o = 5
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4941(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a0, a1, a2, a3, a4, i, a5, a6, a7, a8, a9, ba, c, au, x int32
	var av, y, z, bb, bc, bd, be, bf, bg, bh, e, bi, bj, aw, j, A int32
	var bk, bl, ax, aa, J, ab, K, d, bm, L, ac, ad, bn, ay, bo, bp int32
	var az, bq, ae, aA, br, aB, bs, B, f, g, bt, N, af, ag, bu, aC int32
	var bv, bw, aD, bx, by, aE, aF, bz, ah, k, bA, l, bB, bC, bD, bE int32
	var bF, C, bG, bH, bI, bJ, bK, O, aG, aH, aI, aJ, bL, bM, bN, bO int32
	var bP, bQ, bR, P, bS, bT, aK, aL, aM, ai, bU, bV, D, E, F, Q int32
	var bW, aN, R, bX, aO, bY, bZ, G, b0, aP, n, aQ, b1, aR, S, b2 int32
	var b3, aS, b4, o, b5, aj, b6, aT, b7, b8, ak, b9, ca, aU, cb, al int32
	var am, an, ao, cc, cd, ce, cf, cg, ch, H, ci, cj, ck, aV, cl, p int32
	var cm, cn, aW, co, cp, cq, cr, cs, T, ct, cu, cv, cw, ap, aq, U int32
	var aX, cx, cy, cz, cA, cB, cC, cD, aY, cE, cF, ar, as, cG, aZ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, V, cQ, cR, cS, cT, cU, cV, cW int32
	var at, cX, I, W, X, Y, Z, cY, cZ, c0, q, r, s, t, u, v int32
	var c1, c2, c3, c4, c5, c6, w, c7, c8, c9 int32
	_ = cH
	h = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	c = l0
	au = h
	x = h
	av = h
	y = h
	z = h
g:
	bb = m.G1
	if bb == 2 {
		goto h
	}
	e = h
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	j = au
	A = av
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	J = j
	ab = x
	K = y
	d = z
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ad = ab
o:
	bn = m.G1
	ay = 0
	if base.B2i32(bn == ay)|base.B2i32(e == ay) != 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	az = ad
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	B = c
	f = az
	g = K
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	ag = J
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	aD = ag
A:
	bx = m.G1
	if bx == 0 {
		goto B
	}
	ah = B
	k = aD
C:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	p = ah
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
G:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	at = p
K:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	I = at
	W = k
	X = f
	Y = g
	Z = d
b:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	c0 = m.G1
	if c0 == 0 {
		goto O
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
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = a5
	au = a9
	x = ba
	av = a6
	y = a7
	z = a8
	goto g
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = v
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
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
	e = bh
	goto i
j:
	bj = m.G0
	aw = bj - 16
	m.G0 = aw
	j = base.B2i32(c == 0)
	A = aw
	goto k
l:
	if j != 0 {
		I = c
		W = j
		X = x
		Y = y
		Z = z
		goto b
	}
	if c&3 != 0 {
		I = c
		W = j
		X = x
		Y = y
		Z = z
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl&31 != 12 {
		I = c
		W = j
		X = x
		Y = y
		Z = z
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = ax & -2
	J = aa
	ab = aa
	K = ax
	d = aa
	goto m
n:
	L = ab
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17997804 {
		az = L
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ac != 0 {
		L = ac
		goto P
	}
	ad = ac
	goto o
p:
	m.StepsLeft = b - 1
	Fn2371(m, d, 17997804)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = c
		r = J
		s = ad
		t = K
		u = d
		v = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ae = c + 20
	aA = K & 1
	if aA != 0 {
		goto Q
	}
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	aB = br
R:
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	B = ae
	f = bs
	g = aA
	goto u
Q:
	aB = ae
	goto R
v:
	N = J
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17997804 {
		aD = N
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if af != 0 {
		N = af
		goto S
	}
	ag = af
	goto w
x:
	m.StepsLeft = b - 1
	Fn2371(m, d, 17997804)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bv = m.G1
	if bv == aC {
		q = B
		r = ag
		s = f
		t = g
		u = d
		v = aC
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if g != 0 {
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = by
U:
	aF = aE + 4
	bz = *(*int32)(unsafe.Add(a, uint32(aF)))
	ah = aF
	k = bz
	goto C
T:
	aE = B
	goto U
D:
	l = 0
	bB = m.G1
	if bB == 2 {
		goto V
	}
	O = l
	aG = l
	aH = l
	aI = l
	aJ = l
W:
	bL = m.G1
	if bL == 2 {
		goto X
	}
	P = l
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	D = aG
	E = aH
	F = aI
	Q = aJ
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
	R = O
ac:
	bX = m.G1
	aO = 0
	if base.B2i32(bX == aO)|base.B2i32(P == aO) != 0 {
		goto ad
	}
	G = D
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	n = R
	aQ = G
ag:
	b1 = m.G1
	if b1 == 0 {
		goto ah
	}
	S = aQ
ai:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(P == 1) != 0 {
		goto aj
	}
	o = S
ak:
	b5 = m.G1
	if b5 == 0 {
		goto al
	}
	aj = E
am:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(P == 2) != 0 {
		goto an
	}
	ak = n
ao:
	b9 = m.G1
	if b9 == 0 {
		goto ap
	}
aq:
	aU = o
ar:
	cb = m.G1
	if cb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cl = m.G1
	if cl == 1 {
		q = ah
		r = k
		s = f
		t = g
		u = d
		v = 2
		goto a
	}
	p = aV
	goto E
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	O = bG
	aG = bK
	aH = bH
	aI = bI
	aJ = bJ
	goto W
c:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ao
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = Q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	aV = 0
	goto d
X:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	P = bR
	goto Y
Z:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	aL = O + 17
	aM = 24
	if uint32(aM) < uint32(aL) {
		goto at
	}
	ai = aM
au:
	m.StepsLeft = b - 1
	bU = Fn2931(m, ai)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, _consts[9]))
	D = base.B2i32(bU == 0)
	E = ai
	F = aK
	Q = bV
	goto aa
at:
	ai = aL
	goto au
ab:
	if D != 0 {
		n = O
		aQ = D
		goto ag
	}
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aN
	R = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	bY = Fn2814(m, R, Q, 5, E)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		al = R
		am = D
		an = E
		ao = 0
		goto c
	}
	G = bY
	goto ae
af:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(G+16))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(G+12))) = aP
	aU = G
	goto ar
ah:
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aR
	S = aR
	goto ai
aj:
	m.StepsLeft = b - 1
	b3 = Fn2814(m, S, Q, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b4 = m.G1
	if b4 == aS {
		al = n
		am = S
		an = E
		ao = aS
		goto c
	}
	o = b3
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(o+20))) = n
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 0
	aj = o + 16
	goto am
an:
	aT = 1
	m.StepsLeft = b - 1
	b7 = Fn2969(m, n, aT)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aT {
		al = n
		am = o
		an = aj
		ao = 2
		goto c
	}
	ak = b7
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(ca)
	goto aq
as:
	m.G0 = F + 16
	aV = aU
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	goto G
H:
	aW = 0
	co = m.G1
	if co == 2 {
		goto av
	}
	ap = p
	aq = 16875002
	U = A
	aX = aW
aw:
	cx = m.G1
	if cx == 2 {
		goto ax
	}
	aY = aW
ay:
	cE = m.G1
	if cE == 0 {
		goto az
	}
	as = aX
aA:
	cG = m.G1
	aZ = 0
	if base.B2i32(cG == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aB
	}
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		q = p
		r = k
		s = f
		t = g
		u = d
		v = 3
		goto a
	}
	goto I
av:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ap = ct
	aq = cu
	U = cv
	aX = cw
	goto aw
aE:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ap
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = as
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	goto e
ax:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aY = cD
	goto ay
az:
	cF = m.G0
	ar = cF - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = U
	as = ar
	goto aA
aB:
	m.StepsLeft = b - 1
	cH = Fn5794(m, ap, aq, U)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = as + 16
	goto e
J:
	m.StepsLeft = b - 1
	cV = Fn4962(m, p, k)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		q = p
		r = k
		s = f
		t = g
		u = d
		v = 4
		goto a
	}
	at = cV
	goto K
L:
	m.G0 = A + 16
	m.StepsLeft = b
	return at
M:
	m.StepsLeft = b - 1
	Fn2372(m, I, 16796516)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = I
		r = W
		s = X
		t = Y
		u = Z
		v = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bz, bA, bB, bC, bD, u, bE, bF, bG, bH, bI, d, i, Q, aF int32
	var aG, bJ, bK, bL, bM, bN, bO, bP, g, bQ, bR, aH, R, j, bS, aI int32
	var S, T, B, aJ, U, bT, aK, bU, k, aL, v, bV, aM, bW, aN, V int32
	var bX, bY, bZ, b0, b1, C, b2, b3, b4, b5, W, X, Y, Z, b6, b7 int32
	var b8, b9, ca, cb, cc, aa, cd, aO, ce, cf, l, cg, aP, ch, ci, aQ int32
	var ab, cj, aR, ck, cl, aS, aT, aU, cm, cn, co, cp, cq, cr, D, cs int32
	var ct, cu, aV, cv, ac, cw, E, cx, cy, aW, cz, aX, cA, f, n, aY int32
	var aZ, cB, a0, cC, w, x, cD, a1, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var F, cM, cN, cO, cP, cQ, cR, cS, cT, a2, a3, cU, cV, a4, cW, cX int32
	var cY, cZ, c0, c1, a5, c2, c3, c4, c5, c6, a6, c7, G, c8, h, c9 int32
	var H, da, a7, ad, db, ae, dc, dd, de, df, dg, af, dh, di, dj, c int32
	var a8, a9, dk, dl, dm, dn, do, dp, dq, I, dr, ba, ag, e, ds, bb int32
	var bc, dt, ah, ai, bd, be, aj, ak, du, bf, dv, dw, bg, bh, dx, bi int32
	var bj, J, dy, dz, al, dA, am, dB, dC, bk, bl, an, bm, dD, K, ao int32
	var ap, dE, dF, dG, aq, ar, as, at, dH, dI, dJ, dK, dL, dM, au, dN int32
	var dO, dP, av, dQ, bn, dR, bo, dS, bp, bq, aw, y, L, dT, dU, N int32
	var dV, ax, dW, dX, dY, dZ, d0, O, d1, d2, d3, d4, ay, az, aA, aB int32
	var d5, d6, d7, d8, d9, ea, eb, aC, ec, br, ed, ee, o, ef, bs, eg int32
	var eh, bt, aD, ei, bu, ej, ek, bv, bw, bx, el, em, en, eo, ep, eq int32
	var P, er, es, et, by, eu, aE, ev, ew, ex, ey, p, q, r, s, t int32
	var ez, eA, eB, eC, eD, eE, z, eF, eG, eH int32
	_ = ew
	A = 0
	bz = m.G1
	if bz == 2 {
		goto l
	}
	d = l0
	i = l1
	Q = l2
	aF = A
	aG = A
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	g = A
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	R = A
	j = aF
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	B = Q
	aJ = R
	U = aG
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	k = B
	aL = aJ
	v = U
u:
	bV = m.G1
	if aL != 0 {
		goto v
	}
	aM = 1
w:
	if aM != 0 {
		goto x
	}
	E = i
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aX = d
A:
	cA = m.G1
	if cA == 0 {
		goto b
	}
	f = aX
	n = E
	aY = k
	aZ = v
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	w = aY
	x = aZ
D:
	cD = m.G1
	if w != 0 {
		goto E
	}
	a1 = 1
F:
	if a1 != 0 {
		goto G
	}
	h = w
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	ad = x
J:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	bn = h
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	bp = f
	bq = bn
N:
	aw = bp
	y = bq
	L = ad
e:
	dT = m.G1
	if dT == 0 {
		goto O
	}
	N = aw
P:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	aE = N
R:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
b:
	ey = m.G1
	if ey == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
l:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = bE
	i = bF
	Q = bG
	aF = bI
	aG = bH
	goto m
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = t
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	m.StepsLeft = b
	return
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	g = bP
	goto o
p:
	bR = m.G0
	aH = bR - 16
	m.G0 = aH
	R = base.B2i32(d == 0)
	j = aH
	goto q
r:
	if R != 0 {
		goto b
	}
	aI = 8
	S = d + aI
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	B = base.B2i32(aI < T)
	aJ = S
	U = T
	goto s
t:
	if B != 0 {
		f = d
		n = i
		aY = B
		aZ = U
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = bU
	aL = base.B2i32(aK != 2)
	v = aK
	goto u
v:
	aM = bV
	goto w
x:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(g == aN) != 0 {
		goto V
	}
	ac = i
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	E = ac
	goto y
V:
	V = 0
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	W = i
	X = k
	Y = V
	Z = V
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	aa = V
ab:
	cd = m.G1
	aO = 0
	if base.B2i32(cd == aO)|base.B2i32(aa == aO) != 0 {
		goto ac
	}
	l = Z
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	ab = Y
af:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(aa == 1) != 0 {
		goto ag
	}
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		p = d
		q = i
		r = k
		s = v
		t = 0
		goto a
	}
	ac = aV
	goto W
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	W = b2
	X = b5
	Y = b3
	Z = b4
	goto Z
g:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aU
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aT
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	aV = 0
	goto f
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aa = cc
	goto ab
ac:
	m.StepsLeft = b - 1
	ce = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aS = Y
		aT = Z
		aU = 0
		goto g
	}
	l = ce
	goto ad
ae:
	aP = l + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ch&32 != 0 {
		goto aj
	}
	aQ = aP
ak:
	ab = aQ
	goto af
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = ci
	goto ak
ag:
	m.StepsLeft = b - 1
	Fn5799(m, l, ab, W, X)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		aS = ab
		aT = l
		aU = aR
		goto g
	}
	goto ah
ai:
	aV = l
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	goto b
z:
	m.StepsLeft = b - 1
	cy = Fn5794(m, v, E, k)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cz = m.G1
	if cz == aW {
		p = d
		q = E
		r = k
		s = v
		t = aW
		goto a
	}
	aX = cy
	goto A
C:
	a0 = f + 4
	cC = *(*int32)(unsafe.Add(a, uint32(a0)))
	w = cC
	x = a0
	goto D
E:
	a1 = cD
	goto F
G:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 2) != 0 {
		goto al
	}
	G = w
am:
	c8 = m.G1
	if c8 == 0 {
		goto an
	}
	h = G
	goto H
al:
	cF = m.G1
	if cF == 2 {
		goto ao
	}
	F = 9
ap:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto aq
	}
	a2 = 0
ar:
	if base.B2i32(cM == 0)|base.B2i32(a2 == 0) != 0 {
		goto as
	}
	a4 = F
at:
	cW = m.G1
	if cW == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		p = f
		q = n
		r = w
		s = x
		t = 2
		goto a
	}
	G = a6
	goto am
ao:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	F = cL
	goto ap
av:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a3
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + a5
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = F
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + a5
	a6 = 0
	goto h
aq:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a2 = cT
	goto ar
as:
	a3 = 0
	m.StepsLeft = b - 1
	cU = Fn1414(m, a3, F)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto av
	}
	a4 = cU
	goto at
au:
	a6 = a4
	goto h
an:
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	aw = f
	y = G
	L = x
	goto e
I:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H&8192 != 0 {
		goto aw
	}
	da = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a7 = da
ax:
	if a7 != 9 {
		aw = f
		y = h
		L = H
		goto e
	}
	ad = H
	goto J
aw:
	a7 = int32(uint32(H)>>15) & 127
	goto ax
K:
	ae = 0
	dc = m.G1
	if dc == 2 {
		goto ay
	}
	c = h
	a8 = ae
	a9 = ae
az:
	dk = m.G1
	if dk == 2 {
		goto aA
	}
	I = ae
aB:
	dr = m.G1
	if dr == 0 {
		goto aC
	}
	ag = a8
	e = a9
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	aj = ag
	ak = e
aF:
	du = m.G1
	bf = 0
	if base.B2i32(du == bf)|base.B2i32(I == bf) != 0 {
		goto aG
	}
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	bg = aj
	bh = ak
aJ:
	dx = m.G1
	if dx != 0 {
		goto aK
	}
	bi = c + 12
aL:
	bj = bg
	J = bi
aM:
	dy = m.G1
	if dy == 0 {
		goto aN
	}
	al = bj
aO:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(I == 1) != 0 {
		goto aP
	}
	bk = c
aQ:
	bl = bk
	an = al
	bm = J
aR:
	dD = m.G1
	if dD == 0 {
		goto aS
	}
	K = bl
	ao = an
	ap = bm
i:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(I == 2) != 0 {
		goto aT
	}
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dQ = m.G1
	if dQ == 1 {
		p = f
		q = n
		r = h
		s = ad
		t = 3
		goto a
	}
	bn = av
	goto L
ay:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	di = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c = dh
	a8 = di
	a9 = dj
	goto az
d:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = at
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	av = 0
	goto c
aA:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	I = dq
	goto aB
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = ba & 8192
	e = ba
	goto aD
aE:
	if ag == 0 {
		goto aW
	}
	ah = e & 4161536
	if ah != 0 {
		bg = ah
		bh = e
		goto aJ
	}
	ai = ah
aX:
	if c == 0 {
		K = c
		ao = ai
		ap = e
		goto i
	}
	if e&2048|c&3 != 0 {
		K = c
		ao = ai
		ap = e
		goto i
	}
	bd = 2
	be = base.B2i32(e&16415 != 16389)
	if e&16415 != 16389 {
		bl = c
		an = bd
		bm = be
		goto aR
	}
	aj = bd
	ak = be
	goto aF
aW:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = base.B2i32(bb == 0)
	if bb == 0 {
		ai = bc
		goto aX
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bj = bc
	J = dt
	goto aM
aG:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aq = c
		ar = aj
		as = ak
		at = 0
		goto d
	}
	goto aH
aI:
	av = 2
	goto c
aK:
	bi = bh
	goto aL
aN:
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	al = dz
	goto aO
aP:
	am = 1
	m.StepsLeft = b - 1
	dB = Fn1433(m, c, am)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == am {
		aq = c
		ar = al
		as = J
		at = am
		goto d
	}
	bk = dB
	goto aQ
aS:
	av = an
	goto c
aT:
	m.StepsLeft = b - 1
	Fn2455(m, K)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aq = K
		ar = ao
		as = ap
		at = 2
		goto d
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bo = f + 4
	dS = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = bo
	bq = dS
	goto N
O:
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = dU
	goto P
Q:
	ax = 0
	dW = m.G1
	if dW == 2 {
		goto aY
	}
	ay = n
	az = N
	aA = ax
	aB = ax
aZ:
	d5 = m.G1
	if d5 == 2 {
		goto a0
	}
	aC = ax
a1:
	ec = m.G1
	br = 0
	if base.B2i32(ec == br)|base.B2i32(aC == br) != 0 {
		goto a2
	}
	o = aB
a3:
	ef = m.G1
	if ef == 0 {
		goto a4
	}
	aD = aA
a5:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aC == 1) != 0 {
		goto a6
	}
a7:
	ek = m.G1
	if ek == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eu = m.G1
	if eu == 1 {
		p = N
		q = n
		r = y
		s = L
		t = 4
		goto a
	}
	aE = by
	goto R
aY:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	d2 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ay = d1
	az = d4
	aA = d2
	aB = d3
	goto aZ
k:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bx
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ay
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bw
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	by = 0
	goto j
a0:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aC = eb
	goto a1
a2:
	m.StepsLeft = b - 1
	ed = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bv = aA
		bw = aB
		bx = 0
		goto k
	}
	o = ed
	goto a3
a4:
	bs = o + 16
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eg&32 != 0 {
		goto a9
	}
	bt = bs
ba:
	aD = bt
	goto a5
a9:
	eh = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = eh
	goto ba
a6:
	m.StepsLeft = b - 1
	Fn5799(m, o, aD, ay, az)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ej = m.G1
	if ej == bu {
		bv = aD
		bw = o
		bx = bu
		goto k
	}
	goto a7
a8:
	by = o
	goto j
S:
	m.StepsLeft = b - 1
	ew = Fn1428(m, y, aE)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		p = aE
		q = n
		r = y
		s = L
		t = 5
		goto a
	}
	goto b
T:
	m.G0 = j + 16
	goto U
}
func Fn5015(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aD, aE, aF, aG, aH, d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var g, S, T, U, V, W, X, y, z, aR, aS, aT, aU, aV, aW, aX int32
	var A, aY, aZ, B, C, D, e, h, a0, Y, a1, Z, aa, E, l, n int32
	var i, a2, a3, o, p, a4, ab, ac, a5, a6, a7, a8, a9, q, ba, bb int32
	var bc, bd, F, G, j, ad, be, bf, bg, bh, bi, bj, bk, ae, bl, bm int32
	var H, I, bn, af, bo, bp, ag, bq, br, bs, bt, bu, bv, bw, r, bx int32
	var by, bz, ah, bA, ai, bB, aj, k, ak, bC, J, bD, s, al, am, K int32
	var an, t, L, ao, bE, bF, bG, bH, ap, bI, N, u, bJ, aq, bK, bL int32
	var bM, bN, bO, v, bP, bQ, bR, bS, O, P, w, ar, bT, bU, bV, bW int32
	var bX, bY, bZ, as, b0, b1, Q, R, b2, at, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, x, cc, cd, ce, au, cf, cg, av, ch, ci, cj, aw, ax int32
	var ay, az, aA, aB, aC, ck, cl, cm, cn, co, cp, f, cq, cr, cs int32
	_ = b3
	c = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	g = l0
	S = c
	T = c
	U = c
	V = c
	W = c
	X = c
	y = c
	z = c
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	A = c
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	D = S
	e = U
	h = W
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	E = D
	l = T
	n = V
	i = X
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	o = E
	p = l
o:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(A == ab) != 0 {
		goto p
	}
	ai = o
q:
	bB = m.G1
	if bB != 0 {
		goto r
	}
	aj = i - 4
s:
	k = aj
	ak = p
t:
	bC = m.G1
	if bC != 0 {
		goto u
	}
	J = base.B2i32(i <= k)
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	s = J
	al = n
	am = i
	K = y
x:
	an = k
	t = al
	L = am
	ao = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE == 0 {
		goto z
	}
	N = an
	u = ao
A:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 1) != 0 {
		goto B
	}
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
a:
	ch = m.G1
	if ch == 0 {
		goto E
	}
b:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 36
	aH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aI
	S = aQ
	T = aJ
	U = aK
	V = aL
	W = aM
	X = aN
	y = aO
	z = aP
	goto g
c:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aC
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aB
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 36
	m.StepsLeft = b
	return 0
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	A = aX
	goto i
j:
	aZ = m.G0
	B = aZ - 32
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = C
	D = base.B2i32(C == 0)
	e = B
	h = C
	goto k
l:
	if D != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y&8192 != 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Z = a1
H:
	aa = *(*int32)(unsafe.Add(a, uint32(g+8)))
	E = 0
	l = base.B2i32(aa < 19)
	n = aa
	i = Z
	goto m
G:
	Z = int32(uint32(Y)>>15) & 127
	goto H
n:
	if l != 0 {
		k = E
		ak = l
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n - 13
	o = a3
	p = e + 16
	goto o
p:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	F = o
	G = 16927928
	j = p
	ad = ac
J:
	be = m.G1
	if be == 2 {
		goto K
	}
	ae = ac
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
	I = ad
N:
	bn = m.G1
	af = 0
	if base.B2i32(bn == af)|base.B2i32(ae == af) != 0 {
		goto O
	}
	ag = j
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bA = m.G1
	if bA == 1 {
		aw = o
		ax = p
		ay = n
		az = i
		aA = y
		aB = z
		aC = 0
		goto c
	}
	ai = ah
	goto q
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = ba
	G = bb
	j = bc
	ad = bd
	goto J
R:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ah = 0
	goto d
K:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ae = bk
	goto L
M:
	bm = m.G0
	H = bm - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	I = H
	goto N
O:
	m.StepsLeft = b - 1
	bo = Fn5794(m, F, G, j)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto R
	}
	ag = bo
	goto P
Q:
	m.G0 = I + 16
	ah = ag
	goto d
r:
	aj = ai
	goto s
u:
	J = ak
	goto v
w:
	if J != 0 {
		goto a
	}
	s = h + 12
	al = k << 2
	am = i - k
	K = h + 20
	goto x
z:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bG&32 != 0 {
		goto S
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	ap = bH
T:
	bI = *(*int32)(unsafe.Add(a, uint32(ap+t)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	N = s
	u = bF
	goto A
S:
	ap = s
	goto T
B:
	aq = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	O = u
	P = 16960550
	w = e
	ar = aq
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	as = aq
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	R = ar
Z:
	b2 = m.G1
	at = 0
	if base.B2i32(b2 == at)|base.B2i32(as == at) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = 1
	cf = m.G1
	if cf == au {
		aw = N
		ax = s
		ay = t
		az = L
		aA = K
		aB = u
		aC = au
		goto c
	}
	goto C
U:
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
	O = bP
	P = bQ
	w = bR
	ar = bS
	goto V
ad:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	goto e
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	as = bZ
	goto X
Y:
	b1 = m.G0
	Q = b1 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = w
	R = Q
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn5794(m, O, P, w)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ad
	}
	goto ab
ac:
	m.G0 = R + 16
	goto e
D:
	av = L - 1
	if av != 0 {
		an = N
		t = t + 4
		L = av
		ao = u
		goto y
	}
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	goto b
F:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	m.G0 = e + 32
	m.StepsLeft = b
	return cj
}
func Fn5126(m *base.Module, l0 int32, l1 int32) int32 {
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
	if B == 17998272 {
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
	Fn2371(m, A, 17998272)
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
	V = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aE = Fn1416(m, 2, c)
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
	aI = Fn4991(m, i, q, 0)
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
	Fn4987(m, r, C, 0)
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
	Fn2372(m, s, 16857033)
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
func Fn5221(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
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
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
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
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	G = aV & 4
	if G != 0 {
		d = G
		goto a
	}
	H = G
	goto s
t:
	m.StepsLeft = c - 1
	aX = Fn5994(m, e, b)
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
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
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
	bm = Fn4253(m, k, q)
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
	br = Fn4254(m, g)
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
	Fn1830(m, R, q, 16836136)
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
	b1 = Fn7002(m, w, Y, Z, aa, ar)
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
	ch = Fn1615(m, ab, e, y)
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
func Fn5520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, l, h, f, J, K, L, N, O, P, Q, R, S, ay int32
	var az, aA, aB, aC, aD, aE, n, aF, T, u, v, w, aG, U, o, x int32
	var y, z, V, A, i, g, B, aH, aI, C, aJ, aK, aL, p, aM, W int32
	var aN, aO, X, aP, aQ, Y, j, k, aR, aS, q, aT, Z, aU, aV, aa int32
	var aW, ab, r, aX, aY, s, aZ, a0, a1, ac, a2, a3, ad, ae, t, a4 int32
	var af, ag, D, E, a5, F, G, H, I, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	e = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	l = l0
	h = l1
	f = l2
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	R = e
	S = e
d:
	ay = m.G1
	if ay == 2 {
		goto e
	}
	n = e
f:
	aF = m.G1
	if aF == 0 {
		goto g
	}
	u = J
	v = L
	w = N
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	U = v
	o = P
	x = Q
	y = R
	z = S
j:
	V = u
	A = K
	i = U
	g = w
	B = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = m.G1
	if aH == 0 {
		goto l
	}
	C = V
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	p = C
o:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(n == W) != 0 {
		goto p
	}
	X = p
q:
	aP = m.G1
	if aP != 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aQ
s:
	j = X
	k = Y
t:
	aR = m.G1
	if aR == 0 {
		goto u
	}
	q = A
v:
	aT = m.G1
	if q != 0 {
		goto w
	}
	Z = 1
x:
	if Z != 0 {
		goto y
	}
	r = k
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	s = q
B:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	ac = s
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	af = i
	ag = g
F:
	D = af
	E = ag
b:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 48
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
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = am
	h = ax
	f = an
	J = ao
	K = ap
	L = aq
	N = ar
	O = as
	P = at
	Q = au
	R = av
	S = aw
	goto d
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
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 48
	m.StepsLeft = b
	return 0
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(uint32(h) <= uint32(T))
	v = 0
	w = T
	goto h
i:
	if u != 0 {
		D = v
		E = w
		goto b
	}
	U = 0
	o = f + 8
	x = f + 12
	y = f + 48
	z = f + 20
	goto j
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	C = base.B2i32(aI != 1)
	goto m
n:
	if C != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(z)))
		p = aL
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = aK
	k = 1
	goto t
p:
	m.StepsLeft = b - 1
	aN = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, h, f)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		F = p
		G = A
		H = B
		I = 0
		goto a
	}
	X = aN
	goto q
r:
	Y = B
	goto s
u:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	q = base.B2i32(k == aS)
	goto v
w:
	Z = aT
	goto x
y:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	ab = k
I:
	r = ab
	goto z
H:
	m.StepsLeft = b - 1
	aV = Fn5456(m, g, h, f)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aW = m.G1
	if aW == aa {
		F = j
		G = q
		H = k
		I = aa
		goto a
	}
	ab = aV
	goto I
A:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	s = aY
	goto B
C:
	m.StepsLeft = b - 1
	a0 = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, j, 4, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		F = j
		G = s
		H = r
		I = 2
		goto a
	}
	ac = a0
	goto D
E:
	if ac == 0 {
		D = i
		E = g
		goto b
	}
	a3 = base.I32_div_u_s(-2147483601-j, int32(10))
	ad = base.B2i32(uint32(i) <= uint32(a3))
	if ad == 0 {
		goto J
	}
	ae = i*10 + j - 48
	t = g + r
	a4 = base.B2i32(uint32(t) < uint32(h))
	if uint32(t) < uint32(h) {
		V = a4
		A = ad
		i = ae
		g = t
		B = r
		goto k
	}
	af = ae
	ag = t
	goto F
J:
	m.StepsLeft = b
	return -1
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	m.StepsLeft = b
	return D
}
func Fn5681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, an, ao, ap, aq, ar, r, as, at, au, av, aw, c, d, A, O int32
	var e, ax, ay, az, aA, aB, aC, aD, f, aE, o, aF, B, C, D, aG int32
	var P, aH, Q, aI, aJ, aK, R, p, aL, s, aM, S, T, G, g, h int32
	var aN, E, H, I, aO, U, aP, aQ, V, aR, W, aS, X, q, aT, aU int32
	var aV, t, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4, aa, a5, a6 int32
	var a7, a8, a9, ba, bb, ab, bc, bd, J, be, ac, ad, bf, bg, bh, bi int32
	var bj, bk, bl, ae, bm, bn, bo, bp, bq, br, bs, F, K, L, N, bt int32
	var bu, bv, af, ag, ah, ai, bw, u, v, w, x, bx, by, bz, aj, ak int32
	var al, am, bA, bB, bC, i, j, k, l, n, bD, bE, bF, bG, bH, bI int32
	var y, bJ, bK, bL int32
	_ = bu
	z = 0
	an = m.G1
	if an == 2 {
		goto c
	}
	c = l0
	d = l1
	A = z
	O = z
	e = z
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	f = z
f:
	aE = m.G1
	if aE != 0 {
		goto g
	}
	o = base.B2i32(c == 0)
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	C = A
	D = o
j:
	aG = m.G1
	if D != 0 {
		goto k
	}
	P = 1
l:
	if P != 0 {
		goto m
	}
	p = C
n:
	aL = m.G1
	if aL != 0 {
		goto o
	}
	s = base.B2i32(uint32(p) < 33554432)
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	G = p
	g = s
	h = e
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	I = G
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	V = I
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	q = V
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	t = d
B:
	aW = m.G1
	if t != 0 {
		goto C
	}
	Y = 1
D:
	if Y == 0 {
		af = t
		ag = q
		ah = g
		ai = h
		goto E
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	bs = m.G1
	if bs == 0 {
		goto H
	}
	F = t
	K = q
	L = g
	N = h
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	af = F
	ag = K
	ah = L
	ai = N
E:
	bw = m.G1
	if bw == 0 {
		goto L
	}
	u = af
	v = ag
	w = ah
	x = ai
b:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	aj = u
	ak = v
	al = w
	am = x
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = as
	d = aw
	A = at
	O = au
	e = av
	goto d
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = n
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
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
	f = aD
	goto f
g:
	o = O
	goto h
i:
	if o != 0 {
		u = d
		v = A
		w = o
		x = e
		goto b
	}
	if c&3 != 0 {
		u = d
		v = A
		w = o
		x = e
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&2048 != 0 {
		u = d
		v = B
		w = o
		x = e
		goto b
	}
	C = B
	D = base.B2i32(B&16415 != 16389)
	goto j
k:
	P = aG
	goto l
m:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(f == Q) != 0 {
		goto T
	}
U:
	aJ = m.G1
	if aJ != 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aK
W:
	p = R
	goto n
T:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = d
		j = C
		k = D
		l = e
		n = 0
		goto a
	}
	goto U
V:
	R = C
	goto W
o:
	s = D
	goto p
q:
	if s != 0 {
		F = d
		K = p
		L = s
		N = e
		goto I
	}
	if p&31 != 12 {
		aj = d
		ak = p
		al = s
		am = e
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	G = T
	g = T
	h = S
	goto r
s:
	E = G
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 18004156 {
		V = E
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if H != 0 {
		E = H
		goto X
	}
	I = H
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, g, 18004156)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		i = d
		j = I
		k = g
		l = h
		n = U
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	W = c + 20
	if h&1 != 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aS
Z:
	q = X
	goto z
Y:
	X = W
	goto Z
A:
	m.StepsLeft = b - 1
	aU = Fn5852(m, q, d)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = d
		j = q
		k = g
		l = h
		n = 2
		goto a
	}
	t = aU
	goto B
C:
	Y = aW
	goto D
F:
	Z = 0
	aY = m.G1
	if aY == 2 {
		goto aa
	}
	aa = Z
ab:
	a5 = m.G1
	if a5 == 2 {
		goto ac
	}
	ab = Z
ad:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
	J = aa
af:
	be = m.G1
	ac = 0
	if base.B2i32(be == ac)|base.B2i32(ab == ac) != 0 {
		goto ag
	}
ah:
	bg = m.G1
	if bg == 0 {
		goto ai
	}
aj:
	br = m.G1
	if br == 1 {
		i = t
		j = q
		k = g
		l = h
		n = 3
		goto a
	}
	goto G
aa:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	aa = a4
	goto ab
ak:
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
	goto aj
ac:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = bb
	goto ad
ae:
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	J = bd
	goto af
ag:
	ad = 0
	m.StepsLeft = b - 1
	Fn2345(m, J, 16828681, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ak
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	bu = Fn5667(m, c, F)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = F
		j = K
		k = L
		l = N
		n = 4
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = aj
		j = ak
		k = al
		l = am
		n = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, U, ar, as, at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, c, f, x, g, k, V, W, I, J, aF, aG, aH, aI, aJ, aK int32
	var aL, j, aM, aN, X, Y, Z, v, l, aO, aa, y, h, aP, z, aQ int32
	var ab, A, B, aR, ac, ad, aS, aT, K, aU, i, n, o, aV, ae, aW int32
	var aX, af, aY, aZ, a0, a1, a2, ag, a3, a4, C, ah, a5, L, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, ai, be, bf, N, bg, aj, bh, bi, O, bj int32
	var bk, bl, bm, bn, bo, ak, bp, bq, br, al, bs, D, bt, bu, bv, am int32
	var E, P, Q, R, bw, S, w, F, G, bx, by, H, bz, bA, bB, an int32
	var ao, ap, aq, bC, bD, T, bE, bF, bG, p, q, r, s, t, bH, bI int32
	var bJ, bK, bL, bM, e, bN, bO, bP int32
	u = 0
	U = 2
	ar = m.G1
	if ar == U {
		goto f
	}
	c = l0
	f = l1
	x = l2
	g = l3
	k = l4
	V = u
	W = u
	I = U
	J = u
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	j = u
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	Z = u
	v = V
	l = W
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	y = f
	h = l
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	A = y
	B = k
o:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(j == ac) != 0 {
		goto p
	}
	K = c
q:
	aU = m.G1
	if aU == 0 {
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
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	D = h
v:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
	am = i
x:
	E = am
	P = n
	Q = o
	R = D
b:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	S = E
	w = P
	F = Q
	G = R
c:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	H = S
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 4) != 0 {
		goto B
	}
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	an = H
	ao = w
	ap = F
	aq = G
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	T = an
G:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 5) != 0 {
		goto H
	}
I:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = aw
	f = ax
	x = ay
	g = az
	k = aA
	V = aE
	W = aD
	I = aC
	J = aB
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = t
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 36
	m.StepsLeft = b
	return 0
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = aL
	goto i
j:
	aN = m.G0
	X = aN - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Z = base.B2i32(f < 0-Y)
	v = X
	l = Y
	goto k
l:
	if Z != 0 {
		S = c
		w = f
		F = k
		G = l
		goto c
	}
	if l < f {
		S = c
		w = f
		F = k
		G = l
		goto c
	}
	aa = f >> 31 & l
	y = aa + f
	h = aa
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
	aQ = base.B2i32(g == 0)
	if g == 0 {
		E = c
		P = aQ
		Q = z
		R = h
		goto b
	}
	ab = base.B2i32(g < 0)
	if g < 0 {
		an = c
		ao = ab
		ap = z
		aq = h
		goto E
	}
	A = ab
	B = z
	goto o
p:
	ad = 0
	m.StepsLeft = b - 1
	aS = Fn5917(m, c, x, g, ad)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		p = c
		q = A
		r = B
		s = h
		t = ad
		goto a
	}
	K = aS
	goto q
s:
	m.StepsLeft = b - 1
	Fn5918(m, i)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aW = m.G1
	if aW == ae {
		p = i
		q = n
		r = o
		s = h
		t = ae
		goto a
	}
	goto t
u:
	af = 0
	aY = m.G1
	if aY == 2 {
		goto K
	}
	C = i
	ah = af
L:
	a5 = m.G1
	if a5 != 0 {
		goto M
	}
	L = 0
N:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto O
	}
	ai = af
P:
	if base.B2i32(a6 == 0)|base.B2i32(ai == 0) != 0 {
		goto Q
	}
	N = C
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		p = i
		q = n
		r = o
		s = h
		t = 2
		goto a
	}
	D = al
	goto v
T:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = L
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	al = 0
	goto d
K:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	C = a3
	ah = a4
	goto L
M:
	L = ah
	goto N
O:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ai = bd
	goto P
Q:
	m.StepsLeft = b - 1
	be = Fn1919(m, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto T
	}
	N = be
	goto R
S:
	if N < 0 {
		O = L
		goto e
	}
	aj = N & 16777215
	bh = *(*int32)(unsafe.Add(a, _consts[50]))
	if bh <= aj {
		O = 0
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[51])))
	O = bi
e:
	al = O
	goto d
w:
	m.StepsLeft = b - 1
	bu = Fn5913(m, i, n, x, g, o, D, J, I)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		p = i
		q = n
		r = o
		s = D
		t = 3
		goto a
	}
	am = bu
	goto x
y:
	m.G0 = v + 16
	m.StepsLeft = b
	return E
z:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	by = *(*int32)(unsafe.Add(a, _consts[59]))
	H = by
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16845202, v)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		p = H
		q = w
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
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	T = bD
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16936238, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		p = T
		q = ao
		r = ap
		s = aq
		t = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[63]))
	x = bQ
	y = aD ^ t - aD
	goto Y
Z:
	W = 1
	m.StepsLeft = b - 1
	bS = Fn1604(m, x, W, W)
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
	b8 = Fn1416(m, 2, n)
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
		u = 18652948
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
	aM = 18654428
ao:
	u = aM
	goto b
am:
	u = 18652944
	goto b
al:
	u = 18652940
	goto b
an:
	aM = 18652876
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
	cg = Fn5911(m, C, d)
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
	cp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e = co
	aR = cp
	aS = ct
	D = cq
	ab = cr
	E = cs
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
	cG = Fn2965(m, H, v, 4, G)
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
	cK = Fn4430(m, e)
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
	Fn6851(m, N)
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
	dg = Fn6854(m, N, ap, O)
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
	dx = Fn5882(m, c, Q)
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
	dA = Fn4430(m, R)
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
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bK, bL, bM, bN, bO, h, bP, bQ, bR, bS, bT, bU, f, i, x int32
	var aC, aD, aE, bV, bW, bX, bY, bZ, b0, b1, r, b2, b3, aF, ad, ae int32
	var aG, aH, y, j, s, z, b4, b5, aI, b6, b7, af, b8, aJ, b9, aK int32
	var aL, aM, t, ca, aN, aO, ag, A, u, cb, aP, B, cc, ah, cd, ce int32
	var cf, cg, ch, k, ci, cj, ck, cl, cm, cn, ai, C, D, E, aQ, aR int32
	var co, cp, cq, cr, cs, ct, cu, aj, cv, cw, ak, aS, cx, cy, cz, F int32
	var G, al, cA, aT, aU, cB, cC, d, cD, cE, aV, H, I, am, cF, aW int32
	var aX, aY, cG, aZ, a0, a1, a2, cH, a3, cI, cJ, a4, a5, a6, a7, cK int32
	var cL, cM, cN, cO, cP, l, cQ, cR, cS, a8, a9, cT, v, cU, ba, bb int32
	var an, cV, bc, J, cW, ao, cX, cY, cZ, c0, c1, n, c2, c3, c4, c5 int32
	var c6, c7, ap, K, L, N, bd, be, c8, c9, da, db, dc, dd, de, aq int32
	var df, dg, ar, bf, dh, di, dj, O, P, as, dk, bg, bh, dl, dm, e int32
	var dn, do, bi, Q, R, at, dp, bj, bk, bl, dq, bm, bn, bo, bp, dr int32
	var bq, ds, dt, br, bs, bt, bu, du, dv, dw, dx, dy, dz, o, dA, dB int32
	var dC, bv, dD, p, dE, au, dF, bw, S, dG, dH, dI, dJ, dK, T, dL int32
	var dM, dN, dO, g, bx, by, bz, dP, dQ, dR, dS, dT, dU, dV, U, dW int32
	var dX, bA, dY, av, c, dZ, bB, V, d0, bC, aw, d1, bD, d2, d3, W int32
	var d4, d5, bE, d6, ax, d7, bF, bG, d8, d9, ea, ay, az, aA, eb, ec int32
	var ed, ee, ef, eg, X, eh, ei, ej, bH, ek, aB, el, em, bI, en, Y int32
	var Z, aa, ab, ac, eo, ep, eq, er, es, et, q, eu, ev, ew int32
	var bJ int64
	w = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	f = l0
	i = l1
	x = l2
	aC = w
	aD = w
	aE = w
k:
	bV = m.G1
	if bV == 2 {
		goto l
	}
	r = w
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	y = x
	j = aC
	s = aD
	z = aE
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
q:
	b5 = m.G1
	aI = 0
	if base.B2i32(b5 == aI)|base.B2i32(r == aI) != 0 {
		goto r
	}
	af = i
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
	aK = af
	aL = z
u:
	aM = aK
	t = aL
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	A = aM
	u = y
x:
	cb = m.G1
	if cb == 0 {
		goto y
	}
	B = A
z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	v = u
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	bb = B
	an = v
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	J = bb
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(r == 2) != 0 {
		goto G
	}
	p = an
H:
	dE = m.G1
	if dE == 0 {
		goto I
	}
	au = f
J:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(r == 3) != 0 {
		goto K
	}
	aB = j
L:
	el = m.G1
	if el == 0 {
		goto M
	}
N:
	bI = p
O:
	en = m.G1
	if en == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = bP
	i = bU
	x = bQ
	aC = bR
	aD = bS
	aE = bT
	goto k
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = ac
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ab
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 24
	m.StepsLeft = b
	return 0
l:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	r = b1
	goto m
n:
	b3 = m.G0
	aF = b3 - 16
	m.G0 = aF
	ad = 1
	ae = 0
	aG = x >> (uint(ad) % 32)
	if ae < aG {
		goto Q
	}
	aH = ae
R:
	y = i - 2
	j = (ae - x&ad) & aH
	s = aF
	z = ad
	goto o
Q:
	aH = aG
	goto R
p:
	switch y {
	case 0, 8:
		aM = i
		t = z
		goto v
	default:
	}
	goto q
r:
	m.StepsLeft = b - 1
	b6 = Fn1923(m, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		Y = f
		Z = i
		aa = y
		ab = z
		ac = 0
		goto a
	}
	af = b6
	goto s
t:
	aJ = af + 8
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = aJ
	aL = b9
	goto u
w:
	aN = j + t + 16
	aO = 24
	if uint32(aO) < uint32(aN) {
		goto S
	}
	ag = aO
T:
	A = base.B2i32(base.B2i32(uint32(ag) < 513) == 0)
	u = ag
	goto x
S:
	ag = aN
	goto T
y:
	if A != 0 {
		bb = A
		an = u
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aP
	B = aP
	goto z
A:
	ah = 0
	cd = m.G1
	if cd == 2 {
		goto U
	}
	ai = B
	C = f
	D = 5
	E = u
	aQ = ah
	aR = ah
V:
	co = m.G1
	if co == 2 {
		goto W
	}
	aj = ah
X:
	cv = m.G1
	if cv == 0 {
		goto Y
	}
	F = ai
	G = aQ
	al = aR
Z:
	cA = m.G1
	aT = 0
	if base.B2i32(cA == aT)|base.B2i32(aj == aT) != 0 {
		goto aa
	}
	d = F
ab:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if d&3 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H&31 != 26 {
		goto b
	}
	if H&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H & -131078
	aX = H
	aY = aV
ad:
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	aZ = aX
	a0 = aY
	a1 = base.B2i32(cG&64 == 0)
ae:
	if a1 != 0 {
		goto af
	}
	a2 = 1
ag:
	if a2 != 0 {
		goto ah
	}
ai:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = 1
	cT = m.G1
	if cT == a9 {
		Y = f
		Z = B
		aa = u
		ab = t
		ac = a9
		goto a
	}
	v = a8
	goto B
U:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = ci
	C = cn
	D = cj
	E = ck
	aQ = cl
	aR = cm
	goto V
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a7
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = al
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 24
	a8 = 0
	goto e
W:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aj = cu
	goto X
Y:
	cw = m.G0
	ak = cw - 16
	m.G0 = ak
	aS = 12
	cx = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+aS)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+328)))
	F = cz
	G = ak
	al = ak + aS
	goto Z
aa:
	aU = 1
	m.StepsLeft = b - 1
	cB = Fn2812(m, F, C, D, aU, E, al)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aU {
		a4 = F
		a5 = D
		a6 = E
		a7 = 0
		goto f
	}
	d = cB
	goto ab
ac:
	aZ = D
	a0 = E
	a1 = C
	goto ae
b:
	I = int32(uint32(aV-12) >> 2)
	am = 127
	cF = base.B2i32(uint32(I) < uint32(am))
	if uint32(I) < uint32(am) {
		goto ak
	}
	aW = am
al:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aW<<19 | 1610612736
	aX = cF
	aY = I
	goto ad
ak:
	aW = I
	goto al
af:
	a2 = cD
	goto ag
ah:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(aj == 1) != 0 {
		goto am
	}
an:
	goto ai
am:
	m.StepsLeft = b - 1
	Fn2813(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cI = m.G1
	if cI == a3 {
		a4 = d
		a5 = aZ
		a6 = a0
		a7 = a3
		goto f
	}
	goto an
aj:
	m.G0 = G + 16
	a8 = d
	goto e
C:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = ba
	bI = v
	goto O
E:
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bc
	J = bc
	goto F
G:
	ao = 0
	cX = m.G1
	if cX == 2 {
		goto ao
	}
	ap = J
	K = f
	L = 8197
	N = 24
	bd = ao
	be = ao
ap:
	c8 = m.G1
	if c8 == 2 {
		goto aq
	}
	aq = ao
ar:
	df = m.G1
	if df == 0 {
		goto as
	}
	O = ap
	P = bd
	as = be
at:
	dk = m.G1
	bg = 0
	if base.B2i32(dk == bg)|base.B2i32(aq == bg) != 0 {
		goto au
	}
	e = O
av:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if e&3 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&31 != 26 {
		goto c
	}
	if Q&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q & -131078
	bk = Q
	bl = bi
ax:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	bm = bk
	bn = bl
	bo = base.B2i32(dq&64 == 0)
ay:
	if bo != 0 {
		goto az
	}
	bp = 1
aA:
	if bp != 0 {
		goto aB
	}
aC:
	dt = m.G1
	if dt == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		Y = f
		Z = J
		aa = an
		ab = t
		ac = 2
		goto a
	}
	p = bv
	goto H
ao:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = c2
	K = c7
	L = c3
	N = c4
	bd = c5
	be = c6
	goto ap
h:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bu
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = as
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	bv = 0
	goto g
aq:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aq = de
	goto ar
as:
	dg = m.G0
	ar = dg - 16
	m.G0 = ar
	bf = 12
	dh = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+bf)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+328)))
	O = dj
	P = ar
	as = ar + bf
	goto at
au:
	bh = 1
	m.StepsLeft = b - 1
	dl = Fn2812(m, O, K, L, bh, N, as)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bh {
		br = O
		bs = L
		bt = N
		bu = 0
		goto h
	}
	e = dl
	goto av
aw:
	bm = L
	bn = N
	bo = K
	goto ay
c:
	R = int32(uint32(bi-12) >> 2)
	at = 127
	dp = base.B2i32(uint32(R) < uint32(at))
	if uint32(R) < uint32(at) {
		goto aE
	}
	bj = at
aF:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bj<<19 | 1610612736
	bk = dp
	bl = R
	goto ax
aE:
	bj = R
	goto aF
az:
	bp = dn
	goto aA
aB:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aq == 1) != 0 {
		goto aG
	}
aH:
	goto aC
aG:
	m.StepsLeft = b - 1
	Fn2813(m, e)
	a = m.M
	b = m.StepsLeft
	bq = 1
	ds = m.G1
	if ds == bq {
		br = e
		bs = bm
		bt = bn
		bu = bq
		goto h
	}
	goto aH
aD:
	m.G0 = P + 16
	bv = e
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = j
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	au = p + 16
	goto J
K:
	bw = 1
	S = 0
	dG = m.G1
	if dG == 2 {
		goto aI
	}
	g = j
	bx = S
	by = S
	bz = S
aJ:
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	U = S
aL:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
	av = bx
	c = by
	bJ = 0
aN:
	dZ = m.G1
	if dZ == 0 {
		goto aO
	}
	aw = bz
aP:
	d1 = m.G1
	bD = 0
	if base.B2i32(d1 == bD)|base.B2i32(U == bD) != 0 {
		goto aQ
	}
aR:
	d3 = m.G1
	if d3 == 0 {
		goto aS
	}
	W = aw
aT:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(U == 1) != 0 {
		goto aU
	}
	ax = g
aV:
	d7 = m.G1
	if d7 == 0 {
		goto aW
	}
	bF = ax
	bG = W
aX:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(U == 2) != 0 {
		goto aY
	}
aZ:
	ea = m.G1
	if ea == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ek = m.G1
	if ek == 1 {
		Y = au
		Z = J
		aa = p
		ab = t
		ac = 3
		goto a
	}
	aB = bH
	goto L
aI:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(T)))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g = dL
	bx = dO
	by = dM
	bz = dN
	goto aJ
d:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aA
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ay
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = av
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	bH = 0
	goto i
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	U = dV
	goto aL
aM:
	dX = m.G0
	bA = dX - 32
	m.G0 = bA
	dY = *(*int32)(unsafe.Add(a, _consts[12]))
	av = dY
	c = bA
	bJ = base.I64_extend_i32_u(g)
	goto aN
aO:
	bB = base.I32_wrap_i64(bJ)
	V = bw + bB
	if uint32(bB) <= uint32(V) {
		W = V
		goto aT
	}
	m.StepsLeft = b - 1
	d0 = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if d0 != 0 {
		bF = g
		bG = V
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	aw = V
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2803(m, av, 16871853, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		ay = g
		az = aw
		aA = 0
		goto d
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	d5 = Fn2944(m, W)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d6 = m.G1
	if d6 == bE {
		ay = g
		az = W
		aA = bE
		goto d
	}
	ax = d5
	goto aV
aW:
	m.G0 = c + 32
	bH = ax
	goto i
aY:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		ay = bF
		az = bG
		aA = 2
		goto d
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(au))) = aB
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(em)
	goto N
P:
	m.G0 = s + 16
	m.StepsLeft = b
	return bI
}
func Fn6104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2457(m, c)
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
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	J = bd
	goto ae
af:
	ad = 0
	m.StepsLeft = b - 1
	Fn2345(m, J, 16880680, ad)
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
	Fn5918(m, n)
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
	Fn2455(m, n)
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
	b5 = Fn5990(m, c, A)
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
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	B = ca
	goto L
M:
	P = 0
	m.StepsLeft = b - 1
	cc = Fn5881(m, P, P, P, B)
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
	cu = Fn1919(m, C)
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
	cx = Fn1948(m, Q, S)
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
	cM = Fn5990(m, q, E)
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
	cQ = Fn5987(m, c, F)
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
func Fn6234(m *base.Module, l0 int32) int32 {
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
	bs = *(*int32)(unsafe.Add(a, _consts[46]))
	x = bs
	goto Y
Z:
	m.StepsLeft = b - 1
	bu = Fn2815(m, x, 8, 40)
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
	bz = Fn5804(m, N, 17891568, 0)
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
	Fn2821(m)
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
	b6 = Fn8202(m, v)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[70]))
	S = b6
	T = b7
	goto al
am:
	m.StepsLeft = b - 1
	b9 = Fn6314(m, v, S, T)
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
	cC = Fn3111(m, A, V, aF)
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
	cR = Fn3127(m, c, h, 6)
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
	cV = Fn3137(m, c)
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
	Fn6784(m, e)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = c4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16807916, u)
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
func Fn6311(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, at, au, av, aw, ax, o, ay, az, aA, aB, aC, c, U, V, W int32
	var G, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, p, X, w, x, f int32
	var aM, Y, aN, aO, g, aP, j, aQ, y, aR, z, Z, H, I, aS, aa int32
	var aT, aU, k, J, aV, ab, ac, ad, e, ae, aW, af, ag, aX, K, ah int32
	var ai, aj, ak, al, L, N, A, aY, l, h, B, aZ, O, a0, a1, a2 int32
	var a3, a4, am, a5, a6, d, an, a7, a8, a9, ba, bb, bc, bd, ao, be int32
	var C, ap, bf, bg, P, Q, bh, aq, bi, bj, ar, D, bk, bl, bm, bn int32
	var bo, bp, bq, as, br, bs, bt, E, bu, F, bv, bw, bx, by, R, S int32
	var T, bz, bA, bB, q, r, s, t, u, bC, bD, bE, bF, bG, bH, v int32
	var bI, bJ, bK int32
	n = 0
	at = m.G1
	if at == 2 {
		goto h
	}
	c = l0
	U = n
	V = n
	W = n
	G = n
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	i = n
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	w = U
	x = V
	f = W
m:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(i == Y) != 0 {
		goto n
	}
	g = w
o:
	aP = m.G1
	if aP != 0 {
		goto p
	}
	j = base.B2i32(g == 0)
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	y = x
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	H = g
	I = y
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	k = H
	J = I
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	ad = J
A:
	e = k
	ae = ad
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	aj = c
	ak = e
	al = ae
D:
	L = aj
	N = ak
	A = al
d:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	l = L
	h = N
	B = A
e:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	F = B
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
I:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	by = m.G1
	if by == 0 {
		goto L
	}
	R = l
	S = h
	T = F
f:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = ay
	U = aC
	V = az
	W = aA
	G = aB
	goto i
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = u
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto k
l:
	aL = m.G0
	p = aL - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c
	X = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = X
	w = p + 24 | 1
	x = X
	f = p
	goto m
n:
	m.StepsLeft = b - 1
	aN = Fn5866(m, 18620560, w)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		q = c
		r = w
		s = x
		t = G
		u = 0
		goto a
	}
	g = aN
	goto o
p:
	j = G
	goto q
r:
	if j != 0 {
		L = c
		N = g
		A = x
		goto d
	}
	y = base.B2i32(g&1 == 0)
	goto s
t:
	if y != 0 {
		k = g
		J = y
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	Z = base.B2i32(z&255 == 14)
	if z&255 == 14 {
		e = z
		ae = Z
		goto B
	}
	H = z
	I = Z
	goto u
v:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aT = m.G1
	if aT == aa {
		q = c
		r = H
		s = I
		t = j
		u = aa
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if k&2 != 0 {
		R = c
		S = k
		T = J
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = base.B2i32(ab&31 != 20)
	if ab&31 != 20 {
		R = c
		S = k
		T = ac
		goto f
	}
	ad = ac
	goto A
C:
	if e&255 == 14 {
		goto P
	}
	af = e & 3
	if af != 0 {
		l = c
		h = e
		B = af
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = base.B2i32(ag&31 != 20)
	if ag&31 != 20 {
		l = c
		h = e
		B = aX
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ah = K & -15
	if ah != 0 {
		goto Q
	}
	ai = 0
R:
	aj = ah
	ak = K
	al = ai
	goto D
P:
	L = c
	N = e
	A = int32(uint32(e) >> 8)
	goto d
Q:
	ai = K
	goto R
E:
	m.G0 = f + 32
	m.StepsLeft = b
	return A
F:
	O = 0
	a0 = m.G1
	if a0 == 2 {
		goto S
	}
	d = h
	an = O
T:
	a7 = m.G1
	if a7 == 2 {
		goto U
	}
	ao = O
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	C = an
	ap = O
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	Q = C
Z:
	bh = m.G1
	aq = 0
	if base.B2i32(bh == aq)|base.B2i32(ao == aq) != 0 {
		goto aa
	}
	ar = Q
ab:
	D = ar
c:
	bk = m.G1
	if bk == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		q = l
		r = h
		s = B
		t = j
		u = 2
		goto a
	}
	F = E
	goto G
S:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d = a5
	an = a6
	goto T
ad:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	E = 0
	goto b
U:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ao = bd
	goto V
W:
	if d == 2 {
		goto ae
	}
	if d&1 != 0 {
		goto af
	}
	C = 16835295
	ap = base.B2i32(d&254 == 14)
	goto X
ae:
	E = 16836156
	goto b
af:
	E = 16819297
	goto b
Y:
	if ap != 0 {
		D = C
		goto c
	}
	if d == 0 {
		goto g
	}
	if d&2 != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg&31 == 20 {
		D = C
		goto c
	}
g:
	if d == 6 {
		goto ag
	}
	P = 16856317
ah:
	switch d {
	case 0, 6:
		D = P
		goto c
	default:
	}
	Q = P
	goto Z
ag:
	P = 16850792
	goto ah
aa:
	m.StepsLeft = b - 1
	bi = Fn6793(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ad
	}
	ar = bi
	goto ab
ac:
	E = D
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	goto I
J:
	m.StepsLeft = b - 1
	Fn2365(m, 16862721, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = l
		r = h
		s = F
		t = j
		u = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = R
		r = S
		s = T
		t = j
		u = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6337(m *base.Module, l0 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	be = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+328)))
	J = bg
	K = I
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn2826(m, J, G, H, q)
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
	Fn4984(m, r)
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
	b6 = Fn2827(m, av, v)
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
	Fn6331(m, s, 3694, c)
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
func Fn6383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, d, c, i, j int32
	var I, ah, ai, aj, ak, al, am, an, k, ao, ap, J, A, l, aq, ar int32
	var K, L, N, f, r, as, B, O, at, P, au, av, aw, Q, ax, e int32
	var ay, s, t, R, S, C, az, T, D, E, u, aA, U, aB, aC, n int32
	var o, p, aD, aE, aF, v, F, G, aG, aH, H, aI, aJ, aK, w, x int32
	var y, z, aL, aM, aN, aO, aP, aQ, q, aR, aS, aT int32
	var V, W int64
	g = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	d = l0
	c = l1
	i = g
	j = g
	I = g
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	k = g
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	A = g
	l = I
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	N = A
	f = i
	r = j
l:
	as = m.G1
	if as == 0 {
		goto m
	}
n:
	at = m.G1
	P = 0
	if base.B2i32(at == P)|base.B2i32(k == P) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	D = d
	E = f
	u = r
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	n = D
	o = E
	p = u
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	v = n
	F = o
	G = p
c:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	H = v
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 3) != 0 {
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
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = ac
	c = ad
	i = ag
	j = ae
	I = af
	goto f
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	m.StepsLeft = b
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto h
i:
	ap = m.G0
	J = ap - 16
	m.G0 = J
	A = base.B2i32(c == 0)
	l = J
	goto j
k:
	if A != 0 {
		n = d
		o = i
		p = j
		goto b
	}
	if c&3 != 0 {
		n = d
		o = i
		p = j
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		n = d
		o = i
		p = j
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	N = L
	f = K
	r = L
	goto l
m:
	B = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18007488 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if O != 0 {
		B = O
		goto F
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, r, 18007488)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		w = d
		x = f
		y = r
		z = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = c + 20
	if f&1 == 0 {
		goto G
	}
	e = Q
H:
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	if V == 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+28)))
	W = *(*int64)(unsafe.Add(a, uint32(d+32)))
	if W == 0 {
		goto d
	}
	if V == W {
		goto d
	}
	v = 16820168
	F = f
	G = e
	goto c
G:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = ax
	goto H
I:
	v = 16880720
	F = f
	G = e
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	s = ay + 208
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto K
	}
	if t != e {
		s = t + 12
		goto J
	}
K:
	R = 0
	S = base.B2i32(t == R)
	if S == R {
		goto L
	}
	T = S
M:
	D = T
	E = s
	u = e
	goto t
L:
	C = e + 12
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	T = C
	goto M
u:
	m.StepsLeft = b - 1
	Fn6381(m, u)
	a = m.M
	b = m.StepsLeft
	U = 1
	aB = m.G1
	if aB == U {
		w = D
		x = E
		y = u
		z = U
		goto a
	}
	goto v
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16782005)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		w = n
		x = o
		y = p
		z = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	aH = *(*int32)(unsafe.Add(a, _consts[71]))
	H = aH
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16810140, l)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		w = H
		x = F
		y = G
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if u == 18008192 {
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
	Fn2371(m, i, 18008192)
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
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aH = Fn6393(m, g, c, w, D, E)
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
	Fn2372(m, j, 16851771)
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
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	L = aO
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16876178, p)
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
func Fn6399(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 18008192 {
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
	Fn2371(m, f, 18008192)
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
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[63]))
	z = bh
	A = aj ^ o - aj
	goto R
S:
	N = 1
	m.StepsLeft = b - 1
	bj = Fn1604(m, z, N, N)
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
	Fn2372(m, g, 16851771)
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
	bC = *(*int32)(unsafe.Add(a, _consts[18]))
	S = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16876178, l)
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
func Fn6402(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 18008192 {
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
	Fn2371(m, f, 18008192)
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
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[63]))
	z = bh
	A = aj ^ o - aj
	goto R
S:
	N = 1
	m.StepsLeft = b - 1
	bj = Fn1604(m, z, N, N)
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
	Fn2372(m, g, 16851771)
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
	bC = *(*int32)(unsafe.Add(a, _consts[18]))
	S = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16876178, l)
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
func Fn6411(m *base.Module, l0 int32, l1 int32) int32 {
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
	if s == 18008256 {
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
	Fn2371(m, e, 18008256)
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
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn6397(m, u, 2147483647)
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
	Fn2372(m, d, 16851752)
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
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	F = aH
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16876178, j)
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
func Fn6468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bh, bi, bj, bk, bl, u, bm, bn, bo, bp, bq, d, W, au, X int32
	var av, br, bs, bt, bu, bv, bw, bx, h, by, aw, ax, Y, C, bz, ay int32
	var D, bA, bB, bC, bD, bE, E, bF, bG, bH, bI, f, j, v, az, bJ int32
	var bK, bL, bM, bN, bO, bP, Z, bQ, k, bR, bS, aA, aB, aC, F, G int32
	var bT, aa, aD, bU, aE, bV, bW, bX, aF, bY, aG, H, I, bZ, b0, ab int32
	var b1, aH, b2, b3, aI, aJ, aK, aL, b4, b5, b6, b7, b8, b9, J, ca int32
	var cb, cc, aM, cd, c, ce, aN, i, e, cf, aO, cg, ch, aP, ci, ac int32
	var K, cj, ad, ck, cl, aQ, cm, aR, cn, co, cp, aS, cq, ae, af, cr int32
	var L, N, ag, cs, ct, O, P, Q, cu, ah, ai, aj, cv, R, cw, cx int32
	var cy, cz, cA, aT, cB, cC, w, aU, cD, cE, cF, cG, cH, cI, cJ, l int32
	var cK, cL, ak, aV, cM, g, aW, cN, aX, cO, aY, cP, cQ, S, cR, cS int32
	var cT, aZ, cU, al, cV, cW, T, x, cX, a0, cY, cZ, U, c0, c1, c2 int32
	var am, a1, c3, c4, c5, y, z, A, c6, c7, c8, c9, da, db, a2, dc int32
	var dd, de, df, dg, V, an, ao, dh, a3, di, dj, dk, dl, dm, dn, do int32
	var n, dp, dq, dr, ds, dt, du, dv, ap, dw, a4, dx, dy, dz, dA, dB int32
	var dC, dD, aq, dE, dF, dG, dH, dI, dJ, dK, a5, dL, dM, ar, dN, a6 int32
	var dO, dP, dQ, dR, dS, dT, dU, a7, dV, dW, dX, dY, dZ, d0, d1, a8 int32
	var d2, d3, a9, as, d4, ba, d5, d6, bb, bc, d7, d8, d9, ea, eb, bd int32
	var ec, ed, ee, ef, eg, eh, ei, be, bf, bg, ej, ek, at, el, em, en int32
	var o, p, q, r, s, eo, ep, eq, er, es, et, B, eu, ev, ew int32
	_ = dO
	t = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	d = l0
	W = t
	au = t
	X = t
	av = t
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	h = t
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	Y = au
	C = av
n:
	bz = m.G1
	ay = 0
	if base.B2i32(bz == ay)|base.B2i32(h == ay) != 0 {
		goto o
	}
	c = W
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	i = Y
	e = X
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	K = i
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	aQ = K
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	L = c
	N = aQ
	ag = e
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	O = L
	P = N
	Q = ag
c:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	ah = O
	ai = P
	aj = Q
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	V = ah
	an = ai
	ao = aj
F:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	ei = m.G1
	if ei == 0 {
		goto I
	}
	be = V
	bf = an
	bg = ao
J:
	ej = m.G1
	if ej == 0 {
		goto K
	}
	at = d
L:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
N:
	en = m.G1
	if en == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = bm
	W = bq
	au = bn
	X = bo
	av = bp
	goto j
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = s
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = C
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = b
	return 0
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	h = bx
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	Y = aw
	C = ax
	goto n
o:
	D = 0
	bA = m.G1
	if bA == 2 {
		goto P
	}
	f = d
	j = 18012304
	v = D
	az = D
Q:
	bJ = m.G1
	if bJ == 2 {
		goto R
	}
	Z = D
S:
	bQ = m.G1
	if bQ != 0 {
		goto T
	}
	k = base.B2i32(f == 0)
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
	aC = D
	F = v
	G = k
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
Y:
	bU = m.G1
	aE = 0
	if base.B2i32(bU == aE)|base.B2i32(Z == aE) != 0 {
		goto Z
	}
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
ac:
	bX = m.G1
	if bX == 0 {
		goto ad
	}
	H = F
	I = G
d:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	ab = j
af:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(Z == 1) != 0 {
		goto ag
	}
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		o = d
		p = W
		q = Y
		r = X
		s = 0
		goto a
	}
	c = aM
	goto p
P:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f = bF
	j = bG
	v = bI
	az = bH
	goto Q
f:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aL
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aJ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aM = 0
	goto e
R:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	Z = bP
	goto S
T:
	k = az
	goto U
V:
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
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS&31 != 12 {
		H = v
		I = k
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = aA & -2
	aC = aB
	F = aA
	G = aB
	goto W
X:
	aa = aC
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == aa {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aD != 0 {
		aa = aD
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2371(m, G, j)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aI = j
		aJ = F
		aK = G
		aL = 0
		goto f
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aF = f + 20
	if F&1 != 0 {
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bY
al:
	aM = aG
	goto e
ak:
	aG = aF
	goto al
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = b0
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2372(m, f, ab)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b2 = m.G1
	if b2 == aH {
		aI = ab
		aJ = H
		aK = I
		aL = aH
		goto f
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	i = aN
	e = aN & 16
	goto r
s:
	if e != 0 {
		O = c
		P = i
		Q = e
		goto c
	}
	aO = 3
	if i&aO == aO {
		O = c
		P = i
		Q = e
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+36)))
	if c == ch {
		ah = c
		ai = i
		aj = e
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if c == ci {
		V = c
		an = i
		ao = e
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+180)))
	if ac == 0 {
		be = c
		bf = ac
		bg = e
		goto J
	}
	K = ac
	goto t
u:
	ad = 1
	m.StepsLeft = b - 1
	ck = Fn1428(m, K, ad)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == ad {
		o = d
		p = c
		q = K
		r = e
		s = ad
		goto a
	}
	aQ = ck
	goto v
w:
	aR = c + 160
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	co = cn & 127
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aS = cp + 16
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	ae = cq | 2
	*(*int32)(unsafe.Add(a, uint32(aS))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c+192)))
	if af == 0 {
		O = c
		P = af
		Q = ae
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+196)))
	L = cr
	N = af
	ag = ae
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		o = d
		p = L
		q = N
		r = ag
		s = 2
		goto a
	}
	goto z
A:
	m.G0 = C + 16
	m.StepsLeft = b
	return d
C:
	R = 0
	cw = m.G1
	if cw == 2 {
		goto am
	}
	w = R
	aU = R
an:
	cD = m.G1
	if cD == 2 {
		goto ao
	}
	l = R
ap:
	cK = m.G1
	if cK != 0 {
		goto aq
	}
	cL = m.G0
	ak = cL - 16
	m.G0 = ak
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aV
	cM = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	g = ak
	aW = base.B2i32(cM == 0)
ar:
	cN = m.G1
	aX = 0
	if aW&base.B2i32(cN == aX) == aX {
		goto as
	}
	am = w
	a1 = g
at:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(l == 4) != 0 {
		goto au
	}
av:
	c5 = m.G1
	if c5 == 0 {
		goto aw
	}
ax:
	df = m.G1
	if df == 1 {
		o = d
		p = ah
		q = ai
		r = aj
		s = 3
		goto a
	}
	goto D
am:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aT)))
	cC = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	w = cB
	aU = cC
	goto an
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = A
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = y
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = z
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto ax
ao:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	l = cJ
	goto ap
aq:
	g = aU
	aW = R
	goto ar
as:
	cO = m.G1
	aY = 0
	if base.B2i32(cO == aY)|base.B2i32(l == aY) != 0 {
		goto ay
	}
	S = w
az:
	cR = m.G1
	if cR == 0 {
		goto aA
	}
aB:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 1) != 0 {
		goto aC
	}
	al = S
aD:
	cV = m.G1
	if cV == 0 {
		goto aE
	}
	T = al
	x = g
aF:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 2) != 0 {
		goto aG
	}
	U = T
aH:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 3) != 0 {
		goto aI
	}
aJ:
	c2 = m.G1
	if c2 == 0 {
		goto aK
	}
	am = U
	a1 = x
	goto at
ay:
	m.StepsLeft = b - 1
	cP = Fn4891(m, w)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		y = w
		z = g
		A = 0
		goto b
	}
	S = cP
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	goto aB
aC:
	m.StepsLeft = b - 1
	cT = Fn4915(m, 16791677)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cU = m.G1
	if cU == aZ {
		y = S
		z = g
		A = aZ
		goto b
	}
	al = cT
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	cW = *(*int32)(unsafe.Add(a, _consts[72]))
	T = g + 4
	x = cW
	goto aF
aG:
	a0 = 2
	m.StepsLeft = b - 1
	cY = Fn4440(m, a0, T, x)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		y = T
		z = x
		A = a0
		goto b
	}
	U = cY
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2474(m, U)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		y = U
		z = x
		A = 3
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn2483(m, am)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		y = am
		z = a1
		A = 4
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a3 = 0
	di = m.G1
	if di == 2 {
		goto aL
	}
	n = V
aM:
	dp = m.G1
	if dp == 2 {
		goto aN
	}
	ap = a3
aO:
	dw = m.G1
	a4 = 0
	if base.B2i32(dw == a4)|base.B2i32(ap == a4) != 0 {
		goto aP
	}
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	as = n
aS:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ap == 1) != 0 {
		goto aT
	}
aU:
	d6 = m.G1
	if d6 == 0 {
		goto aV
	}
aW:
	eh = m.G1
	if eh == 1 {
		o = d
		p = V
		q = an
		r = ao
		s = 4
		goto a
	}
	goto H
aL:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	n = do
	goto aM
g:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bc
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + bd
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bb
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bd
	goto aW
aN:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ap = dv
	goto aO
aP:
	dx = m.G1
	if dx == 2 {
		goto aX
	}
	aq = n
aY:
	dE = m.G1
	if dE == 2 {
		goto aZ
	}
	a5 = a3
a0:
	dL = m.G1
	if dL == 0 {
		goto a1
	}
	ar = aq
a2:
	dN = m.G1
	a6 = 0
	if base.B2i32(dN == a6)|base.B2i32(a5 == a6) != 0 {
		goto a3
	}
h:
	d0 = m.G1
	if d0 == 1 {
		bb = n
		bc = 0
		goto g
	}
	goto aQ
aX:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aq = dD
	goto aY
a4:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + a7
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ar
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + a7
	goto h
aZ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	a5 = dK
	goto a0
a1:
	dM = *(*int32)(unsafe.Add(a, uint32(aq+180)))
	ar = dM
	goto a2
a3:
	m.StepsLeft = b - 1
	dO = Fn1477(m, ar)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a4
	}
	goto h
aR:
	a8 = n + 160
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	d3 = d2&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(d3)
	a9 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(a9+76))) = 17
	as = a9
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2494(m, as, 8)
	a = m.M
	b = m.StepsLeft
	ba = 1
	d5 = m.G1
	if d5 == ba {
		bb = as
		bc = ba
		goto g
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ek = *(*int32)(unsafe.Add(a, _consts[71]))
	at = ek
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16882495, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		o = at
		p = be
		q = bf
		r = bg
		s = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6595(m *base.Module, l0 int32, l1 int32) int32 {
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
	a3 = av
	aw = av
	aq = 0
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
		s = aS
		a0 = Y
		goto i
	}
	bK = ak
	bL = aS
	aZ = Y
H:
	eE = m.G1
	if eE != 0 {
		goto I
	}
	bM = base.I32_wrap_i64(aZ)
J:
	aT = bK
	s = bM
	a0 = aZ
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
	a3 = ci
	aw = cj
	aq = fS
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
		U = c
		V = aw
		aa = aq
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
	if ad == 18008752 {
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
	Fn2371(m, A, 18008752)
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
	Fn2372(m, e, 16859712)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	c1 = Fn4410(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	aA = c0
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, aA, 16958983, y)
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
	if af == 18008752 {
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
		U = c
		V = p
		aa = aq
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
	if ah == 18008752 {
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
	Fn2371(m, L, 18008752)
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
	Fn2372(m, f, 16859712)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	dR = Fn4410(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	aK = dQ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16958983, J)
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
		bL = c
		aZ = ar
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
	s = bz | by
	a0 = as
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
		U = c
		V = p
		aa = Y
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
		em = *(*int32)(unsafe.Add(a, _consts[63]))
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
	eo = Fn1604(m, al, 2, bF)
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
		U = s
		V = p
		aa = Z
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
		eW = *(*int32)(unsafe.Add(a, _consts[63]))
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
	eY = Fn1604(m, an, 2, bT)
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
		U = s
		V = p
		aa = a2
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
	fv = Fn1474(m, ap, aY)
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
func Fn6648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, f, T, c, U, V, W, aj, X, Y, Z, aR, aS, aT, aU, aV int32
	var aW, aX, k, aY, aZ, ak, l, a0, al, z, a1, a2, a3, a4, a5, A int32
	var a6, a7, a8, a9, ba, g, B, C, am, an, bb, bc, bd, be, bf, bg int32
	var bh, L, bi, bj, ao, p, D, bk, bl, ap, aq, aa, E, F, bm, N int32
	var ab, ac, bn, ar, bo, bp, as, bq, at, br, O, bs, G, H, I, bt int32
	var au, bu, bv, av, aw, ax, bw, bx, by, ad, bz, bA, bB, ae, af, ag int32
	var ah, bC, bD, bE, bF, bG, bH, J, bI, bJ, bK, ay, bL, h, bM, az int32
	var aA, q, P, n, o, bN, i, bO, bP, bQ, aB, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, K, b0, b1, Q, R, b2, b3, b4, S, b5, b6, ai int32
	var b7, b8, b9, ca, r, s, t, u, v, w, x, y, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, cj int32
	var ck int64
	_, _, _ = bQ, bU, bY
	j = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	f = l0
	T = l1
	c = l2
	U = l3
	V = j
	W = j
	aj = j
	X = j
	Y = j
	Z = j
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	k = j
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	l = aj
k:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(k == al) != 0 {
		goto l
	}
	h = V
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	q = W
	P = X
	n = Y
	o = Z
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	i = P
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
s:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	bS = m.G1
	if bS == 0 {
		K = i
		goto b
	}
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bW = m.G1
	if bW == 0 {
		K = i
		goto b
	}
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	K = i
b:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	Q = h
	R = q
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 4) != 0 {
		goto D
	}
	S = c
E:
	b5 = m.G1
	if b5 == 0 {
		goto F
	}
	ai = f
G:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 5) != 0 {
		goto H
	}
I:
	b9 = m.G1
	if b9 == 0 {
		goto J
	}
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aH
	T = aQ
	c = aI
	U = aJ
	V = aM
	W = aK
	aj = aL
	X = aN
	Y = aO
	Z = aP
	goto g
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
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 40
	m.StepsLeft = b
	return 0
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto i
j:
	aZ = m.G0
	ak = aZ - 16
	m.G0 = ak
	l = ak
	goto k
l:
	z = 0
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	g = c
	B = z
	C = z
	am = z
	an = z
N:
	bb = m.G1
	if bb == 2 {
		goto O
	}
	L = z
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	p = am
	D = an
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	aa = B
	E = C
	F = p
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
	ac = aa
V:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(L == ar) != 0 {
		goto W
	}
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	as = ac
Z:
	bq = m.G1
	if bq == 0 {
		goto aa
	}
	G = as
	H = E
	I = F
c:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	av = G
	aw = H
	ax = I
ae:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	ad = av
ag:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(L == 2) != 0 {
		goto ah
	}
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = m.G1
	if bL == 1 {
		r = f
		s = c
		t = V
		u = W
		v = X
		w = Y
		x = Z
		y = 0
		goto a
	}
	h = ay
	goto m
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g = a6
	B = a7
	C = ba
	am = a8
	an = a9
	goto N
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = af
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	ay = 0
	goto e
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	L = bh
	goto P
Q:
	bj = m.G0
	ao = bj - 16
	m.G0 = ao
	p = base.B2i32(g == 0)
	D = ao
	goto R
S:
	if p != 0 {
		G = B
		H = C
		I = p
		goto c
	}
	if g&3 != 0 {
		G = B
		H = C
		I = p
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl&31 != 12 {
		G = B
		H = C
		I = p
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aq = ap & -2
	aa = aq
	E = ap
	F = aq
	goto T
U:
	N = aa
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 18008752 {
		as = N
		goto Z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ab != 0 {
		N = ab
		goto ak
	}
	ac = ab
	goto V
W:
	m.StepsLeft = b - 1
	Fn2371(m, F, 18008752)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ae = ac
		af = E
		ag = F
		ah = 0
		goto d
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	at = g + 20
	if E&1 == 0 {
		goto al
	}
	O = at
am:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(O+28))))
	if bs&14336 == 6144 {
		av = O
		aw = E
		ax = F
		goto ae
	}
	m.G0 = D + 16
	ay = O
	goto e
al:
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	O = br
	goto am
ab:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16859712)
	a = m.M
	b = m.StepsLeft
	au = 1
	bu = m.G1
	if bu == au {
		ae = G
		af = H
		ag = I
		ah = au
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bx = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	by = Fn4410(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	ad = bx
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16958983, D)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ae = ad
		af = aw
		ag = ax
		ah = 2
		goto d
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = h + 28
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	q = az
	P = aA
	n = h + 8
	o = aA & 16384
	goto o
p:
	if o != 0 {
		K = P
		goto b
	}
	i = int32(uint32(P)>>11)&7 - 1
	goto q
r:
	switch i {
	case 0:
	case 1:
		goto v
	default:
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	bQ = Fn6568(m, c)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bR = m.G1
	if bR == aB {
		r = f
		s = c
		t = h
		u = q
		v = i
		w = n
		x = o
		y = aB
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	bU = Fn6585(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		r = f
		s = c
		t = h
		u = q
		v = i
		w = n
		x = o
		y = 2
		goto a
	}
	goto x
z:
	m.StepsLeft = b - 1
	bY = Fn6586(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		r = f
		s = c
		t = h
		u = q
		v = i
		w = n
		x = o
		y = 3
		goto a
	}
	goto A
B:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ck = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ck
	Q = l + 8
	R = base.B2i32(b1&14336 == 2048)
	goto C
D:
	m.StepsLeft = b - 1
	b3 = Fn6652(m, f, T, U, c, n, Q, R)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		r = f
		s = c
		t = Q
		u = R
		v = K
		w = n
		x = o
		y = 4
		goto a
	}
	S = b3
	goto E
F:
	if S != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = b6
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16807513, l)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		r = ai
		s = S
		t = Q
		u = R
		v = K
		w = n
		x = o
		y = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = l + 16
	m.StepsLeft = b
	return S
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, u, n, v, o, b, p, E, F, G, H, w, aq, ar, as int32
	var at, au, av, aw, x, ax, ay, y, I, q, r, f, i, az, s, J int32
	var K, aA, aB, aC, L, aD, j, k, g, aE, N, aF, aG, l, aH, O int32
	var P, aI, aJ, aK, Q, z, A, aL, aM, R, aN, B, C, t, D, aO int32
	var aP, S, aQ, T, U, aR, V, W, X, Y, Z, aS, aT, aU, aV, aW int32
	var aX, d, aY, aZ, a0 int32
	h = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	u = l0
	n = l1
	v = l2
	o = l3
	b = l4
	p = l5
	E = h
	F = h
	G = h
	H = h
	w = h
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	x = h
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	q = E
	r = F
	f = G
	i = H
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	j = q
	k = r
	g = w
k:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(x == N) != 0 {
		goto l
	}
	l = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	B = j
	C = k
	t = l
	D = g
a:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(x == 1) != 0 {
		goto o
	}
	T = t
p:
	U = T
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 44
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = af
	n = ap
	v = ag
	o = ah
	b = ai
	p = aj
	E = ak
	F = al
	G = am
	H = an
	w = ao
	goto e
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 44
	m.StepsLeft = e
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	x = aw
	goto g
h:
	ay = m.G0
	y = ay - 16
	m.G0 = y
	I = *(*int32)(unsafe.Add(a, uint32(b+32)))
	q = y
	r = base.B2i32(I == 0)
	f = I
	i = y
	goto i
j:
	if r != 0 {
		B = q
		C = r
		t = f
		D = w
		goto a
	}
	s = q - (f+15)&-16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	J = 36
	K = b + J
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+J)))
	if 9 <= aB {
		goto s
	}
	L = K
t:
	if f != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	j = p | 131072
	k = i + 12
	g = s + f
	goto k
s:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aC
	goto t
u:
	aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	base.MemoryCopy(m, s, L+aD, f)
	goto v
l:
	m.StepsLeft = e - 1
	aF = Fn6756(m, k, n, g, o, b, j)
	a = m.M
	e = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		V = j
		W = k
		X = f
		Y = g
		Z = 0
		goto b
	}
	l = aF
	goto m
n:
	if l == 3 {
		B = j
		C = k
		t = l
		D = g
		goto a
	}
	O = 36
	P = b + O
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+O)))
	if 9 <= aJ {
		goto w
	}
	Q = P
x:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	A = g - z
	if z == g {
		goto c
	}
	if A == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+28)))
	base.MemoryCopy(m, aL+(Q+aM), z, A)
c:
	R = b + 32
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = A + aN
	U = l
	goto q
w:
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aK
	goto x
o:
	m.StepsLeft = e - 1
	aP = Fn6756(m, u, n, v, o, b, p)
	a = m.M
	e = m.StepsLeft
	S = 1
	aQ = m.G1
	if aQ == S {
		V = B
		W = C
		X = t
		Y = D
		Z = S
		goto b
	}
	T = aP
	goto p
r:
	m.G0 = i + 16
	m.StepsLeft = e
	return U
}
func Fn6702(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bO, bP, bQ, bR, bS, B, bT, bU, bV, bW, h, aH, aI, ae, bX int32
	var bY, bZ, b0, b1, b2, b3, d, b4, b5, af, b6, C, c, b7, D, b8 int32
	var aJ, q, b9, ca, cb, cc, cd, E, ce, cf, cg, ch, F, aK, aL, aM int32
	var ci, cj, ck, cl, cm, cn, co, aN, cp, cq, ag, aO, aP, aQ, aR, aS int32
	var cr, G, cs, aT, H, aU, I, ct, aV, cu, aW, aX, aY, aZ, a0, cv int32
	var ah, ai, cw, a1, cx, cy, cz, cA, cB, cC, cD, cE, J, cF, cG, cH int32
	var cI, a2, cJ, cK, K, e, cL, cM, a3, cN, aj, cO, ak, cP, a4, cQ int32
	var cR, r, s, cS, a5, cT, t, cU, cV, cW, cX, cY, u, cZ, c0, c1 int32
	var c2, c3, f, a6, a7, a8, a9, c4, c5, c6, c7, c8, c9, da, al, db int32
	var dc, v, dd, L, ba, bb, bc, bd, am, i, j, an, de, be, df, dg int32
	var N, dh, di, bf, dj, k, dk, dl, dm, bg, bh, dn, do, dp, dq, dr int32
	var ds, w, dt, du, dv, bi, dw, g, dx, dy, O, dz, dA, ao, dB, bj int32
	var dC, P, dD, bk, dE, dF, dG, dH, dI, Q, dJ, dK, dL, dM, ap, aq int32
	var R, bl, dN, dO, dP, dQ, dR, dS, dT, bm, dU, dV, x, ar, as, dW int32
	var bn, at, dX, dY, bo, dZ, d0, d1, d2, d3, d4, d5, S, d6, d7, d8 int32
	var bp, d9, au, ea, eb, ec, ed, T, ee, y, ef, eg, eh, ei, ej, U int32
	var ek, el, em, en, V, bq, br, bs, eo, ep, eq, er, es, et, eu, bt int32
	var ev, ew, av, bu, bv, bw, bx, by, ex, W, ey, bz, X, bA, Y, ez int32
	var bB, eA, bC, bD, bE, bF, bG, eB, aw, ax, eC, bH, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, Z, eL, eM, eN, eO, eP, bI, ay, eQ, az, eR, bJ int32
	var eS, eT, eU, eV, eW, aa, eX, eY, eZ, e0, aA, aB, aC, bK, e1, e2 int32
	var e3, e4, e5, e6, e7, bL, e8, e9, z, aD, aE, fa, bM, aF, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, ab, fk, fl, fm, fn, fo, fp, ac, fq int32
	var fr, aG, fs, bN, ft, fu, fv, l, n, o, p, fw, fx, fy, fz, fA int32
	var fB, ad, fC, fD, fE int32
	var fF, fG, fH, fI int64
	_ = fb
	A = 0
	bO = m.G1
	if bO == 2 {
		goto q
	}
	h = l0
	aH = A
	aI = A
	ae = A
r:
	bX = m.G1
	if bX == 2 {
		goto s
	}
	d = A
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	C = aH
	c = aI
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	D = C
x:
	b8 = m.G1
	aJ = 0
	if base.B2i32(b8 == aJ)|base.B2i32(d == aJ) != 0 {
		goto y
	}
z:
	a2 = D
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	K = a2
	e = ae
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	aj = K
E:
	cO = m.G1
	if cO != 0 {
		goto F
	}
	ak = base.B2i32(aj == 0)
G:
	cP = m.G1
	if cP == 0 {
		goto H
	}
	r = h
	s = ak
I:
	cS = m.G1
	if r != 0 {
		goto J
	}
	a5 = 1
K:
	if a5 != 0 {
		goto L
	}
	bI = r
	ay = s
M:
	eQ = m.G1
	if eQ != 0 {
		goto N
	}
	az = c + 16
O:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
b:
	fo = m.G1
	if fo == 0 {
		goto Q
	}
c:
	fu = m.G1
	if fu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = bT
	aH = bW
	aI = bU
	ae = bV
	goto r
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = p
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = l
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = o
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 16
	m.StepsLeft = b
	return 0
s:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	d = b3
	goto t
u:
	b5 = m.G0
	af = b5 - 32
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	C = b6
	c = af
	goto v
w:
	if C != 0 {
		a2 = C
		goto A
	}
	D = c + 12
	goto x
y:
	q = 0
	b9 = m.G1
	if b9 == 2 {
		goto S
	}
	F = D
	aK = q
	aL = q
	aM = q
T:
	ci = m.G1
	if ci == 2 {
		goto U
	}
	aN = q
V:
	cp = m.G1
	if cp == 0 {
		goto W
	}
	aT = q
	H = aK
	aU = aL
	I = aM
X:
	ct = m.G1
	if ct == 0 {
		goto Y
	}
	ai = aU
Z:
	cw = m.G1
	a1 = 0
	if base.B2i32(cw == a1)|base.B2i32(aN == a1) != 0 {
		goto aa
	}
d:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
e:
	cI = m.G1
	if cI == 1 {
		l = h
		n = D
		o = ae
		p = 0
		goto a
	}
	goto z
S:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ce
	aK = ch
	aL = cf
	aM = cg
	goto T
ac:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	goto e
U:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aN = co
	goto V
W:
	cq = m.G0
	ag = cq - 16
	m.G0 = ag
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP != 0 {
		G = aP
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if aS == aR {
		G = aR
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	G = cr
f:
	cs = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aT = base.B2i32(G != cs)
	H = ag
	aU = G
	I = aO
	goto X
Y:
	if aT == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX != 0 {
		ah = aX
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		ah = aZ
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	ah = cv
g:
	ai = ah
	goto Z
ad:
	aV = I + 48
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cu + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	goto d
aa:
	m.StepsLeft = b - 1
	Fn7437(m, ai, I, F)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ac
	}
	goto d
ab:
	m.G0 = H + 16
	goto e
B:
	cK = *(*int32)(unsafe.Add(a, _consts[73]))
	K = cK
	e = c + 28
	goto C
D:
	m.StepsLeft = b - 1
	cM = Fn5818(m, K, h, e)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cN = m.G1
	if cN == a3 {
		l = h
		n = K
		o = e
		p = a3
		goto a
	}
	aj = cM
	goto E
F:
	ak = aj
	goto G
H:
	if ak != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	if cQ != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	cR = *(*int32)(unsafe.Add(a, _consts[6]))
	r = cR
	s = a4
	goto I
J:
	a5 = cS
	goto K
L:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 2) != 0 {
		goto ae
	}
	g = r
af:
	dx = m.G1
	if dx == 0 {
		goto ag
	}
	P = s
ah:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
	au = P
aj:
	ea = m.G1
	if ea == 0 {
		goto ak
	}
	T = g
al:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
an:
	eP = m.G1
	if eP == 0 {
		goto b
	}
	bI = T
	ay = au
	goto M
ae:
	t = 0
	cU = m.G1
	if cU == 2 {
		goto ao
	}
	f = s
	a6 = t
	a7 = t
	a8 = t
	a9 = t
ap:
	c4 = m.G1
	if c4 == 2 {
		goto aq
	}
	al = t
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
	am = a6
	i = a7
	j = a8
	an = a9
at:
	de = m.G1
	be = 0
	if base.B2i32(de == be)|base.B2i32(al == be) != 0 {
		goto au
	}
	N = an
av:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(al == 1) != 0 {
		goto aw
	}
	k = am
ax:
	dk = m.G1
	if dk == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dw = m.G1
	if dw == 1 {
		l = r
		n = s
		o = e
		p = 2
		goto a
	}
	g = bi
	goto af
ao:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = cZ
	a6 = c3
	a7 = c0
	a8 = c1
	a9 = c2
	goto ap
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bh
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bg
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	bi = 0
	goto h
aq:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	al = da
	goto ar
as:
	dc = m.G0
	v = dc - 32
	m.G0 = v
	dd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dd
	fF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = fG
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ba = int32(12) << (uint(L) % 32)
	if 5 <= uint32(L) {
		goto az
	}
	bc = L
	bd = 0
aA:
	am = bc
	i = v
	j = int32(int64(bd) + int64(ba))
	an = ba
	goto at
az:
	bb = *(*int32)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[74])))
	bc = bb
	bd = bb << 2
	goto aA
au:
	m.StepsLeft = b - 1
	df = Fn2944(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bg = an
		bh = 0
		goto i
	}
	N = df
	goto av
aw:
	m.StepsLeft = b - 1
	di = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dj = m.G1
	if dj == bf {
		bg = N
		bh = bf
		goto i
	}
	k = di
	goto ax
ay:
	if j == 0 {
		goto j
	}
	if j == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f+20)))
	base.MemoryCopy(m, N, dl, j)
j:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dm
	fH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = fI
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	m.G0 = i + 32
	bi = k
	goto h
ag:
	dy = *(*int32)(unsafe.Add(a, _consts[6]))
	if dy == 0 {
		goto aB
	}
aC:
	P = c + 16
	goto ah
aB:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	dz = *(*int32)(unsafe.Add(a, uint32(O+184)))
	dA = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if dz == dA {
	}
	ao = O + 48
	dB = *(*int32)(unsafe.Add(a, uint32(ao)))
	bj = dB - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bj
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bj
	dC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dC == 0 {
		goto aD
	}
aE:
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(O+44))) = 0
	goto aE
ai:
	bk = 0
	dE = m.G1
	if dE == 2 {
		goto aF
	}
	ap = g
	aq = 3918
	R = P
	bl = bk
aG:
	dN = m.G1
	if dN == 2 {
		goto aH
	}
	bm = bk
aI:
	dU = m.G1
	if dU == 0 {
		goto aJ
	}
	ar = aq
	as = bl
aK:
	dW = m.G1
	bn = 0
	if base.B2i32(dW == bn)|base.B2i32(bm == bn) != 0 {
		goto aL
	}
	bo = R
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d9 = m.G1
	if d9 == 1 {
		l = g
		n = P
		o = e
		p = 3
		goto a
	}
	au = bp
	goto aj
aF:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ap = dJ
	aq = dK
	R = dL
	bl = dM
	goto aG
aO:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = at
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = as
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bp = 0
	goto k
aH:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bm = dT
	goto aI
aJ:
	dV = m.G0
	x = dV - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aq
	ar = x + 8
	as = x
	goto aK
aL:
	at = 0
	m.StepsLeft = b - 1
	dX = Fn5833(m, ap, 3470, at, ar, at)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aO
	}
	bo = dX
	goto aM
aN:
	m.G0 = as + 16
	bp = bo
	goto k
ak:
	eb = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if !(5 <= uint32(ec)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, eb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, g)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, _consts[6]))
	if ed != 0 {
		goto c
	}
	T = c + 12
	goto al
am:
	y = 0
	ef = m.G1
	if ef == 2 {
		goto aP
	}
	V = T
	bq = y
	br = y
	bs = y
aQ:
	eo = m.G1
	if eo == 2 {
		goto aR
	}
	bt = y
aS:
	ev = m.G1
	if ev == 0 {
		goto aT
	}
	bz = y
	X = bq
	bA = br
	Y = bs
aU:
	ez = m.G1
	if ez == 0 {
		goto aV
	}
	ax = bA
aW:
	eC = m.G1
	bH = 0
	if base.B2i32(eC == bH)|base.B2i32(bt == bH) != 0 {
		goto aX
	}
l:
	eE = m.G1
	if eE == 0 {
		goto aY
	}
m:
	eO = m.G1
	if eO == 1 {
		l = T
		n = au
		o = e
		p = 4
		goto a
	}
	goto an
aP:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	el = *(*int32)(unsafe.Add(a, uint32(U)+4))
	em = *(*int32)(unsafe.Add(a, uint32(U)+8))
	en = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = ek
	bq = en
	br = el
	bs = em
	goto aQ
aZ:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	goto m
aR:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bt = eu
	goto aS
aT:
	ew = m.G0
	av = ew - 16
	m.G0 = av
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	if bv != 0 {
		W = bv
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	if by == bx {
		W = bx
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(by+12)))
	W = ex
n:
	ey = *(*int32)(unsafe.Add(a, uint32(bu+44)))
	bz = base.B2i32(W != ey)
	X = av
	bA = W
	Y = bu
	goto aU
aV:
	if bz == 0 {
		goto a0
	}
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	if bD != 0 {
		aw = bD
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bE
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	if bG == bF {
		aw = bF
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	aw = eB
o:
	ax = aw
	goto aW
a0:
	bB = Y + 48
	eA = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = eA + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	goto l
aX:
	m.StepsLeft = b - 1
	Fn7437(m, ax, Y, V)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aZ
	}
	goto l
aY:
	m.G0 = X + 16
	goto m
N:
	az = bI
	goto O
P:
	bJ = 0
	eS = m.G1
	if eS == 2 {
		goto a1
	}
	aA = ay
	aB = 3918
	aC = az
	bK = bJ
a2:
	e1 = m.G1
	if e1 == 2 {
		goto a3
	}
	bL = bJ
a4:
	e8 = m.G1
	if e8 == 0 {
		goto a5
	}
	aD = aB
	aE = bK
a6:
	fa = m.G1
	bM = 0
	if base.B2i32(fa == bM)|base.B2i32(bL == bM) != 0 {
		goto a7
	}
a8:
	fd = m.G1
	if fd == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fn = m.G1
	if fn == 1 {
		l = az
		n = ay
		o = e
		p = 5
		goto a
	}
	goto b
a1:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aA = eX
	aB = eY
	aC = eZ
	bK = e0
	goto a2
ba:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = aF
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aE
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	goto p
a3:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bL = e7
	goto a4
a5:
	e9 = m.G0
	z = e9 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aB
	aD = z + 8
	aE = z
	goto a6
a7:
	aF = 0
	m.StepsLeft = b - 1
	fb = Fn5833(m, aA, 3470, aF, aD, aF)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto ba
	}
	goto a8
a9:
	m.G0 = aE + 16
	goto p
Q:
	fp = *(*int32)(unsafe.Add(a, _consts[6]))
	if fp != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	fq = *(*int32)(unsafe.Add(a, uint32(ac+184)))
	fr = *(*int32)(unsafe.Add(a, uint32(ac+44)))
	if fq == fr {
	}
	aG = ac + 48
	fs = *(*int32)(unsafe.Add(a, uint32(aG)))
	bN = fs - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bN
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bN
	ft = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ft == 0 {
		goto bb
	}
bc:
	goto c
bb:
	*(*int32)(unsafe.Add(a, uint32(ac+44))) = 0
	goto bc
R:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 32
	m.StepsLeft = b
	return fv
}
func Fn6803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, a9, ba, bb, e, j int32
	var ah, l, ai, L, N, bc, bd, be, bf, bg, bh, bi, n, bj, bk, aj int32
	var bl, s, g, bm, t, bn, ak, o, bo, bp, bq, br, bs, u, bt, bu int32
	var bv, bw, v, al, am, an, bx, by, bz, bA, bB, bC, bD, ao, bE, bF int32
	var O, ap, aq, ar, as, at, bG, w, bH, au, x, av, y, bI, aw, bJ int32
	var ax, ay, az, aA, aB, bK, P, Q, bL, aC, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, z, bU, bV, bW, bX, aD, bY, aE, R, S, A, aF, aG, aH int32
	var aI, aJ, T, aK, aL, U, aM, aN, V, aO, aP, bZ, W, b0, aQ, aR int32
	var d, p, q, b1, b2, X, Y, aS, aT, b3, b4, b5, b6, aU, b7, Z int32
	var b8, B, b9, ca, aV, cb, c, cc, cd, ce, h, cf, C, cg, aa, ch int32
	var ci, cj, ck, cl, cm, ab, cn, co, cp, ac, r, ad, cq, cr, cs, ct int32
	var cu, cv, cw, aW, cx, aX, ae, cy, aY, cz, cA, cB, cC, cD, cE, cF int32
	var cG, af, cH, cI, cJ, cK, D, cL, cM, E, cN, cO, ag, cP, aZ, cQ int32
	var F, G, H, I, J, K, cR, cS, cT, cU, cV, cW, i, cX, cY, cZ int32
	k = 0
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	e = l0
	j = l1
	ah = k
	l = 1
	ai = k
	L = k
	N = k
k:
	bc = m.G1
	if bc == 2 {
		goto l
	}
	n = k
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	s = ah
	g = ai
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	t = s
q:
	bn = m.G1
	ak = 0
	if base.B2i32(bn == ak)|base.B2i32(n == ak) != 0 {
		goto r
	}
s:
	aD = t
t:
	bY = m.G1
	if bY == 0 {
		goto u
	}
	d = aD
	p = L
	q = N
v:
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	B = l
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	c = j
z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
	h = d
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	aa = B
D:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
F:
	D = h
b:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = a5
	j = bb
	ah = a6
	l = ba
	ai = a7
	L = a8
	N = a9
	goto k
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = K
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 28
	m.StepsLeft = b
	return 0
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = bi
	goto m
n:
	bk = m.G0
	aj = bk - 16
	m.G0 = aj
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	s = bl
	g = aj
	goto o
p:
	if s != 0 {
		aD = s
		goto t
	}
	t = g + 8
	goto q
r:
	o = 0
	bo = m.G1
	if bo == 2 {
		goto H
	}
	v = t
	al = o
	am = o
	an = o
I:
	bx = m.G1
	if bx == 2 {
		goto J
	}
	ao = o
K:
	bE = m.G1
	if bE == 0 {
		goto L
	}
	au = o
	x = al
	av = am
	y = an
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	Q = av
O:
	bL = m.G1
	aC = 0
	if base.B2i32(bL == aC)|base.B2i32(ao == aC) != 0 {
		goto P
	}
c:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
d:
	bX = m.G1
	if bX == 1 {
		F = j
		G = t
		H = l
		I = L
		J = N
		K = 0
		goto a
	}
	goto s
H:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bt
	al = bw
	am = bu
	an = bv
	goto I
R:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	goto d
J:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bD
	goto K
L:
	bF = m.G0
	O = bF - 16
	m.G0 = O
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	if aq != 0 {
		w = aq
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if at == as {
		w = as
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(at+12)))
	w = bG
e:
	bH = *(*int32)(unsafe.Add(a, uint32(ap+44)))
	au = base.B2i32(w != bH)
	x = O
	av = w
	y = ap
	goto M
N:
	if au == 0 {
		goto S
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if ay != 0 {
		P = ay
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if aB == aA {
		P = aA
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	P = bK
f:
	Q = P
	goto O
S:
	aw = y + 48
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	goto c
P:
	m.StepsLeft = b - 1
	Fn7437(m, Q, y, v)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto R
	}
	goto c
Q:
	m.G0 = x + 16
	goto d
u:
	aE = *(*int32)(unsafe.Add(a, _consts[75]))
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	if S <= R {
		W = R
		goto g
	}
	if 174 < uint32(e) {
		goto T
	}
	A = e
U:
	aF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aG = 2
	aH = aF + S<<(uint(aG)%32)
	aI = 1
	aJ = S - aI
	T = A & aJ
	aK = *(*int32)(unsafe.Add(a, uint32(aH+T<<(uint(aG)%32))))
	if A != int32(uint32(aK)>>(uint(aI)%32)) {
		goto V
	}
	aP = T
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(aF+aP<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bZ
	W = 1
g:
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if W != 0 {
		goto X
	}
	aR = 0
Y:
	d = aR
	p = b0
	q = aQ
	goto v
T:
	A = int32(uint32(e) >> 4)
	goto U
V:
	aL = T
	U = 1
	aM = aK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM&1 == 0 {
		W = R
		goto g
	}
	aN = 1
	V = (aL + U) & aJ
	aO = *(*int32)(unsafe.Add(a, uint32(aH+V<<2)))
	if A != int32(uint32(aO)>>(uint(aN)%32)) {
		aL = V
		U = U + aN
		aM = aO
		goto Z
	}
	aP = V
	goto W
X:
	aR = aQ
	goto Y
w:
	if p != 0 {
		goto h
	}
	b2 = m.G0
	X = 16
	Y = b2 - X
	m.G0 = Y
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aT+X)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+32)))
	m.G0 = Y + X
	if b5 == b3 {
		goto h
	}
	if d != 0 {
		goto aa
	}
	aU = 1
ab:
	b7 = aU & 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b7)
	D = d
	goto b
h:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	b8 = base.B2i32(l == Z)
	if l == Z {
		D = d
		goto b
	}
	if d != 0 {
		D = d
		goto b
	}
	B = b8
	goto x
aa:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	aU = b6 ^ 1
	goto ab
y:
	m.StepsLeft = b - 1
	ca = Fn2944(m, 40)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cb = m.G1
	if cb == aV {
		F = j
		G = d
		H = B
		I = p
		J = q
		K = aV
		goto a
	}
	c = ca
	goto z
A:
	m.StepsLeft = b - 1
	cd = Fn2944(m, 12)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		F = c
		G = d
		H = B
		I = p
		J = q
		K = 2
		goto a
	}
	h = cd
	goto B
C:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3963
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3964
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3965
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3966
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	cg = *(*int32)(unsafe.Add(a, _consts[75]))
	aa = cg
	goto D
E:
	ci = m.G1
	if ci == 2 {
		goto ac
	}
	ac = aa
	r = e
	ad = h
ad:
	cq = m.G1
	if cq == 2 {
		goto ae
	}
	aW = 0
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	ae = r
ah:
	cy = m.G1
	aY = 0
	if base.B2i32(cy == aY)|base.B2i32(aW == aY) != 0 {
		goto ai
	}
aj:
	cA = m.G1
	if cA == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cK = m.G1
	if cK == 1 {
		F = c
		G = h
		H = aa
		I = p
		J = q
		K = 3
		goto a
	}
	goto F
ac:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	co = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = cn
	r = co
	ad = cp
	goto ad
ak:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	goto i
ae:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aW = cw
	goto af
ag:
	if 174 < uint32(r) {
		goto al
	}
	aX = r
am:
	ae = aX
	goto ah
al:
	aX = int32(uint32(r) >> 4)
	goto am
ai:
	m.StepsLeft = b - 1
	Fn6329(m, ac, ae, ad)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ak
	}
	goto aj
G:
	cM = *(*int32)(unsafe.Add(a, _consts[6]))
	if cM == 0 {
		goto an
	}
ao:
	m.G0 = g + 16
	m.StepsLeft = b
	return D
an:
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	cN = *(*int32)(unsafe.Add(a, uint32(E+184)))
	cO = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if cN == cO {
	}
	ag = E + 48
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	aZ = cP - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aZ
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aZ
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cQ == 0 {
		goto ap
	}
aq:
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	goto aq
}
func Fn6875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bk, bl, bm, bn, bo, f, bp, bq, br, bs, bt, bu, bv, c, n int32
	var ar, as, o, p, g, bw, bx, by, bz, bA, bB, bC, t, bD, bE, at int32
	var bF, u, d, bG, P, au, Q, bH, av, R, bI, bJ, bK, bL, bM, aw int32
	var bN, bO, ax, ay, bP, bQ, bR, bS, bT, bU, bV, az, bW, bX, aA, bY int32
	var v, w, bZ, b0, aB, x, b1, aC, b2, b3, aD, S, b4, b5, b6, b7 int32
	var b8, b9, ca, aE, cb, cc, cd, aF, ce, e, cf, cg, ch, aG, ci, j int32
	var y, cj, T, ck, z, q, r, cl, cm, aH, cn, A, co, aI, cp, aJ int32
	var aK, B, k, C, D, aL, cq, aM, U, V, W, X, E, cr, aN, l int32
	var Y, cs, ct, Z, cu, aa, cv, s, cw, cx, cy, cz, cA, F, cB, cC int32
	var cD, cE, G, aO, aP, aQ, cF, cG, cH, cI, cJ, cK, cL, aR, cM, cN int32
	var ab, aS, aT, aU, aV, aW, cO, H, cP, aX, I, aY, J, cQ, aZ, cR int32
	var a0, a1, a2, a3, a4, cS, ac, ad, cT, a5, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, K, c2, c3, c4, c5, c6, ae, af, L, a6, a7, a8, a9, ba int32
	var ag, bb, bc, ah, bd, be, ai, bf, bg, c7, N, c8, O, c9, da, aj int32
	var db, bh, dc, dd, de, ak, df, bi, bj, dg, al, am, an, ao, ap, aq int32
	var dh, di, dj, dk, dl, dm, h, dn, do, dp int32
	i = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	c = l0
	n = l1
	ar = i
	as = i
	o = i
	p = i
	g = i
o:
	bw = m.G1
	if bw == 2 {
		goto p
	}
	t = i
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	u = ar
	d = as
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	Q = u
u:
	bH = m.G1
	av = 0
	if base.B2i32(bH == av)|base.B2i32(t == av) != 0 {
		goto v
	}
	e = Q
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	j = o
	y = p
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	z = e
	q = y
	r = g
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(t == 1) != 0 {
		goto B
	}
	A = z
C:
	co = m.G1
	if co == 0 {
		goto D
	}
	aJ = A
	aK = j
E:
	B = aJ
	k = aK
	C = q
	D = r
a:
	if k != 0 {
		goto F
	}
	aL = c + 16
G:
	cq = m.G1
	if cq != 0 {
		goto H
	}
	aM = aL
I:
	U = B
	V = k
	W = C
	X = D
	E = aM
c:
	cr = m.G1
	if cr == 0 {
		goto J
	}
	l = E
	Y = U
K:
	cs = m.G1
	if cs == 0 {
		goto L
	}
	Z = Y
M:
	cu = m.G1
	if cu == 0 {
		goto N
	}
	aa = Z
O:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 2) != 0 {
		goto P
	}
d:
	c6 = m.G1
	if c6 == 0 {
		goto Q
	}
	ak = l
e:
	df = m.G1
	if df != 0 {
		goto R
	}
	bi = 0
S:
	bj = bi
T:
	dg = m.G1
	if dg == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 28
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bp
	n = bv
	ar = bq
	as = br
	o = bs
	p = bt
	g = bu
	goto o
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aq
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ap
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	m.StepsLeft = b
	return 0
p:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	t = bC
	goto q
r:
	bE = m.G0
	at = bE - 16
	m.G0 = at
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = base.B2i32(bF&1 == 0)
	d = at
	goto s
t:
	if u == 0 {
		goto V
	}
	au = u
W:
	U = au
	V = o
	W = p
	X = g
	E = c + 16
	goto c
X:
	Q = P
	goto u
V:
	P = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if P != 0 {
		goto X
	}
	au = P
	goto W
v:
	R = 0
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	ax = R
	ay = R
Z:
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	az = R
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	v = ax
	w = ay
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	x = v
af:
	b1 = m.G1
	aC = 0
	if base.B2i32(b1 == aC)|base.B2i32(az == aC) != 0 {
		goto ag
	}
	aD = x
ah:
	S = aD
f:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ce = m.G1
	if ce == 1 {
		al = c
		am = Q
		an = o
		ao = p
		ap = g
		aq = 0
		goto b
	}
	e = aF
	goto w
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = bN
	ay = bO
	goto Z
aj:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = x
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = w
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	aF = 0
	goto g
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	az = bV
	goto ab
ac:
	bX = m.G0
	aA = bX - 16
	m.G0 = aA
	bY = *(*int32)(unsafe.Add(a, _consts[76]))
	v = bY
	w = aA
	goto ad
ae:
	if v == 0 {
		goto ak
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[77]))
	if b0 == 0 {
		S = v
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aB
	x = aB
	goto af
ak:
	S = 18637072
	goto f
ag:
	m.StepsLeft = b - 1
	b2 = Fn7216(m, x)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto aj
	}
	aD = b2
	goto ah
ai:
	m.G0 = w + 16
	aF = S
	goto g
x:
	if e == 0 {
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if cg != 0 {
		goto h
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if ch == 0 {
		U = e
		V = o
		W = p
		X = g
		E = c + 16
		goto c
	}
h:
	aG = 0
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = aG
	y = base.B2i32(ci&1 == aG)
	goto y
z:
	if y != 0 {
		B = e
		k = j
		C = y
		D = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if T == 0 {
		B = e
		k = j
		C = T
		D = g
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	z = ck
	q = T
	r = d + 4
	goto A
B:
	m.StepsLeft = b - 1
	cm = Fn5818(m, q, z, r)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cn = m.G1
	if cn == aH {
		al = c
		am = z
		an = j
		ao = q
		ap = r
		aq = aH
		goto b
	}
	A = cm
	goto C
D:
	aI = base.B2i32(A == 0)
	if A == 0 {
		B = aI
		k = j
		C = q
		D = r
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = aI
	aK = cp
	goto E
F:
	aL = k
	goto G
H:
	aM = c
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(E+20)))
	l = aN
	Y = base.B2i32(aN == 0)
	goto K
L:
	if Y != 0 {
		ak = l
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = ct
	goto M
N:
	if Z != 0 {
		goto d
	}
	aa = d + 8
	goto O
P:
	s = 0
	cw = m.G1
	if cw == 2 {
		goto al
	}
	G = aa
	aO = s
	aP = s
	aQ = s
am:
	cF = m.G1
	if cF == 2 {
		goto an
	}
	aR = s
ao:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
	aX = s
	I = aO
	aY = aP
	J = aQ
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	ad = aY
as:
	cT = m.G1
	a5 = 0
	if base.B2i32(cT == a5)|base.B2i32(aR == a5) != 0 {
		goto at
	}
i:
	cV = m.G1
	if cV == 0 {
		goto au
	}
j:
	c5 = m.G1
	if c5 == 1 {
		al = l
		am = aa
		an = V
		ao = W
		ap = X
		aq = 2
		goto b
	}
	goto d
al:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cB
	aO = cE
	aP = cC
	aQ = cD
	goto am
av:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	goto j
an:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aR = cL
	goto ao
ap:
	cN = m.G0
	ab = cN - 16
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	if aT != 0 {
		H = aT
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if aW == aV {
		H = aV
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	H = cO
k:
	cP = *(*int32)(unsafe.Add(a, uint32(aS+44)))
	aX = base.B2i32(H != cP)
	I = ab
	aY = H
	J = aS
	goto aq
ar:
	if aX == 0 {
		goto aw
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a1 != 0 {
		ac = a1
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a2
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	if a4 == a3 {
		ac = a3
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	ac = cS
l:
	ad = ac
	goto as
aw:
	aZ = J + 48
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cR + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	goto i
at:
	m.StepsLeft = b - 1
	Fn7437(m, ad, J, G)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto av
	}
	goto i
au:
	m.G0 = I + 16
	goto j
Q:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if af <= ae {
		N = ae
		goto m
	}
	if 174 < uint32(n) {
		goto ax
	}
	L = n
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	a7 = 2
	a8 = a6 + af<<(uint(a7)%32)
	a9 = 1
	ba = af - a9
	ag = L & ba
	bb = *(*int32)(unsafe.Add(a, uint32(a8+ag<<(uint(a7)%32))))
	if L != int32(uint32(bb)>>(uint(a9)%32)) {
		goto az
	}
	bg = ag
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(a6+bg<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c7
	N = 1
m:
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c8 == 0 {
		goto aB
	}
aC:
	dd = base.B2i32(N == 0)
	if N == 0 {
		ak = dd
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = de
	goto T
ax:
	L = int32(uint32(n) >> 4)
	goto ay
az:
	bc = ag
	ah = 1
	bd = bb
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd&1 == 0 {
		N = ae
		goto m
	}
	be = 1
	ai = (bc + ah) & ba
	bf = *(*int32)(unsafe.Add(a, uint32(a8+ai<<2)))
	if L != int32(uint32(bf)>>(uint(be)%32)) {
		bc = ai
		ah = ah + be
		bd = bf
		goto aD
	}
	bg = ai
	goto aA
aB:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	c9 = *(*int32)(unsafe.Add(a, uint32(O+184)))
	da = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if c9 == da {
	}
	aj = O + 48
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	bh = db - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bh
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dc == 0 {
		goto aE
	}
aF:
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(O+44))) = 0
	goto aF
R:
	bi = ak
	goto S
U:
	m.G0 = d + 16
	m.StepsLeft = b
	return bj
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bb, bc, bd, be, bf, e, bg, bh, bi, bj, bk, bl, bm, bn, c int32
	var k, o, ai, I, aj, p, q, bo, bp, bq, br, bs, bt, bu, r, bv int32
	var bw, ak, bx, s, d, by, t, bz, al, l, bA, bB, bC, bD, bE, u int32
	var bF, bG, bH, bI, v, am, an, ao, bJ, bK, bL, bM, bN, bO, bP, ap int32
	var bQ, bR, J, aq, ar, as, at, au, bS, w, bT, av, x, aw, y, bU int32
	var ax, bV, ay, az, aA, aB, aC, bW, K, L, bX, aD, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, z, b6, b7, b8, b9, aE, ca, cb, f, N, cc, aF int32
	var cd, O, ce, P, cf, cg, ch, ci, cj, aG, ck, cl, aH, aI, cm, cn int32
	var co, cp, cq, cr, cs, aJ, ct, cu, aK, cv, A, B, cw, cx, aL, C int32
	var cy, aM, cz, cA, aN, Q, cB, cC, cD, cE, cF, cG, cH, aO, cI, cJ int32
	var cK, aP, aQ, cL, i, cM, cN, cO, cP, aR, j, R, cQ, aS, cR, D int32
	var S, T, cS, cT, cU, aT, cV, cW, aU, n, aV, cX, aW, E, cY, aX int32
	var U, F, V, G, aY, aZ, a0, a1, a2, W, a3, a4, X, a5, a6, Y int32
	var a7, a8, cZ, Z, a9, aa, c0, H, c1, c2, ab, c3, ba, c4, ac, ad int32
	var ae, af, ag, ah, c5, c6, c7, c8, c9, da, g, db, dc, dd int32
	var de, df int64
	h = 0
	bb = m.G1
	if bb == 2 {
		goto m
	}
	c = l0
	k = l1
	o = l2
	ai = h
	I = h
	aj = h
	p = h
	q = h
n:
	bo = m.G1
	if bo == 2 {
		goto o
	}
	r = h
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	s = ai
	d = aj
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	t = s
t:
	bz = m.G1
	al = 0
	if base.B2i32(bz == al)|base.B2i32(r == al) != 0 {
		goto u
	}
v:
	aE = t
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	f = aE
	N = I
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	O = N
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	i = O
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	j = p
	R = q
E:
	cQ = m.G1
	if cQ == 0 {
		goto F
	}
	D = c
	S = i
	T = R
G:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
	aT = D
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	aU = j
K:
	n = aU
a:
	if n != 0 {
		goto L
	}
	aV = f
M:
	cX = m.G1
	if cX != 0 {
		goto N
	}
	aW = aV
O:
	E = aW
b:
	cY = m.G1
	if cY == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 32
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bg
	k = bn
	o = bh
	ai = bi
	I = bj
	aj = bk
	p = bl
	q = bm
	goto n
c:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ah
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 32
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
	r = bu
	goto p
q:
	bw = m.G0
	ak = bw - 16
	m.G0 = ak
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	s = bx
	d = ak
	goto r
s:
	if s != 0 {
		aE = s
		goto w
	}
	t = d + 8
	goto t
u:
	l = 0
	bA = m.G1
	if bA == 2 {
		goto Q
	}
	v = t
	am = l
	an = l
	ao = l
R:
	bJ = m.G1
	if bJ == 2 {
		goto S
	}
	ap = l
T:
	bQ = m.G1
	if bQ == 0 {
		goto U
	}
	av = l
	x = am
	aw = an
	y = ao
V:
	bU = m.G1
	if bU == 0 {
		goto W
	}
	L = aw
X:
	bX = m.G1
	aD = 0
	if base.B2i32(bX == aD)|base.B2i32(ap == aD) != 0 {
		goto Y
	}
d:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
e:
	b9 = m.G1
	if b9 == 1 {
		ac = c
		ad = t
		ae = I
		af = p
		ag = q
		ah = 0
		goto c
	}
	goto v
Q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bF
	am = bI
	an = bG
	ao = bH
	goto R
aa:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	goto e
S:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ap = bP
	goto T
U:
	bR = m.G0
	J = bR - 16
	m.G0 = J
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	if ar != 0 {
		w = ar
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = as
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if au == at {
		w = at
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(au+12)))
	w = bS
f:
	bT = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	av = base.B2i32(w != bT)
	x = J
	aw = w
	y = aq
	goto V
W:
	if av == 0 {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	if az != 0 {
		K = az
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if aC == aB {
		K = aB
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	K = bW
g:
	L = K
	goto X
ab:
	ax = y + 48
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bV + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	goto d
Y:
	m.StepsLeft = b - 1
	Fn7437(m, L, y, v)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto aa
	}
	goto d
Z:
	m.G0 = x + 16
	goto e
x:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	f = c + 16
	N = base.B2i32(cb&1 == 0)
	goto y
z:
	if N != 0 {
		E = f
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+96)))
	cd = base.B2i32(aF == 0)
	if aF == 0 {
		E = f
		goto b
	}
	O = cd
	goto A
B:
	P = 0
	cf = m.G1
	if cf == 2 {
		goto ac
	}
	aH = P
	aI = P
ad:
	cm = m.G1
	if cm == 2 {
		goto ae
	}
	aJ = P
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
	A = aH
	B = aI
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	C = A
aj:
	cy = m.G1
	aM = 0
	if base.B2i32(cy == aM)|base.B2i32(aJ == aM) != 0 {
		goto ak
	}
	aN = C
al:
	Q = aN
h:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = 1
	cL = m.G1
	if cL == aQ {
		ac = c
		ad = f
		ae = O
		af = p
		ag = q
		ah = aQ
		goto c
	}
	i = aP
	goto C
ac:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aG)))
	cl = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = ck
	aI = cl
	goto ad
an:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = B
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aP = 0
	goto i
ae:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aJ = cs
	goto af
ag:
	cu = m.G0
	aK = cu - 16
	m.G0 = aK
	cv = *(*int32)(unsafe.Add(a, _consts[76]))
	A = cv
	B = aK
	goto ah
ai:
	if A == 0 {
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, _consts[77]))
	if cx == 0 {
		Q = A
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aL
	C = aL
	goto aj
ao:
	Q = 18637072
	goto h
ak:
	m.StepsLeft = b - 1
	cz = Fn7216(m, C)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto an
	}
	aN = cz
	goto al
am:
	m.G0 = B + 16
	aP = Q
	goto i
D:
	if i == 0 {
		goto j
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if cN != 0 {
		goto j
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if cO != 1 {
		E = f
		goto b
	}
j:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aR = 0
	j = aR
	R = base.B2i32(cP&1 == aR)
	goto E
F:
	if R != 0 {
		n = j
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aS == 0 {
		n = j
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	D = aS
	S = cR
	T = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	cT = Fn5818(m, D, S, T)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ac = D
		ad = f
		ae = S
		af = j
		ag = T
		ah = 2
		goto c
	}
	aT = cT
	goto I
J:
	if aT == 0 {
		n = j
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = cW
	goto K
L:
	aV = n
	goto M
N:
	aW = f
	goto O
P:
	aX = 0
	U = *(*int32)(unsafe.Add(a, uint32(E+20)))
	if U == aX {
		aa = aX
		goto k
	}
	F = 0
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V <= F {
		Z = F
		goto l
	}
	if 174 < uint32(k) {
		goto ap
	}
	G = k
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aZ = 2
	a0 = aY + V<<(uint(aZ)%32)
	a1 = 1
	a2 = V - a1
	W = G & a2
	a3 = *(*int32)(unsafe.Add(a, uint32(a0+W<<(uint(aZ)%32))))
	if G != int32(uint32(a3)>>(uint(a1)%32)) {
		goto ar
	}
	a8 = W
as:
	cZ = *(*int32)(unsafe.Add(a, uint32(aY+a8<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = cZ
	Z = 1
l:
	if Z == 0 {
		aa = F
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	de = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(o))) = de
	df = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = df
	aa = 1
k:
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c0 == 0 {
		goto at
	}
au:
	m.G0 = d + 16
	m.StepsLeft = b
	return aa
ap:
	G = int32(uint32(k) >> 4)
	goto aq
ar:
	a4 = W
	X = 1
	a5 = a3
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5&1 == 0 {
		Z = F
		goto l
	}
	a6 = 1
	Y = (a4 + X) & a2
	a7 = *(*int32)(unsafe.Add(a, uint32(a0+Y<<2)))
	if G != int32(uint32(a7)>>(uint(a6)%32)) {
		a4 = Y
		X = X + a6
		a5 = a7
		goto av
	}
	a8 = Y
	goto as
at:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	c1 = *(*int32)(unsafe.Add(a, uint32(H+184)))
	c2 = *(*int32)(unsafe.Add(a, uint32(H+44)))
	if c1 == c2 {
	}
	ab = H + 48
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ba = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ba
	c4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c4 == 0 {
		goto aw
	}
ax:
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(H+44))) = 0
	goto ax
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, aZ, f, c, d int32
	var g, ac, ad, a0, a1, a2, a3, a4, a5, a6, F, a7, a8, s, o, a9 int32
	var G, p, ae, ba, j, af, v, bb, ag, ah, ai, H, aj, bc, I, w int32
	var J, bd, ak, be, bf, K, bg, al, bh, bi, L, am, bj, bk, N, O int32
	var P, an, bl, bm, ao, Q, ap, aq, ar, as, at, R, bn, bo, k, h int32
	var l, n, bp, x, bq, S, br, bs, bt, bu, bv, y, bw, bx, by, bz int32
	var bA, T, z, q, au, av, bB, bC, bD, bE, bF, bG, bH, U, bI, aw int32
	var A, ax, ay, az, bJ, B, V, W, bK, bL, bM, X, bN, bO, Y, Z int32
	var E, aa, bP, aA, bQ, bR, i, bS, bT, bU, aB, bV, t, bW, bX, aC int32
	var aD, bY, bZ, b0, b1, b2, b3, C, b4, b5, b6, aE, aF, b7, ab, b8 int32
	var aG, b9, aH, ca, aI, aJ, e, cb, aK, aL, aM, aN, aO, cc, cd, ce int32
	var cf, cg, ch, u, ci, cj, ck int32
	D = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	f = l0
	c = l1
	d = l2
	g = l3
	ac = D
	ad = D
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	F = D
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	s = ac
	o = ad
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	j = s
	af = D
	v = o
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	I = f
	w = g
	J = v
r:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(F == ak) != 0 {
		goto s
	}
	K = I
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	as = K
	at = w
	R = J
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
x:
	k = as
	h = at
	l = j
	n = R
b:
	bp = m.G1
	if bp != 0 {
		goto y
	}
	x = 10
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(F == 1) != 0 {
		goto A
	}
	ab = h
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	aJ = x
D:
	e = aJ
a:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	f = aU
	c = aV
	d = aW
	g = aX
	ac = aY
	ad = aZ
	goto j
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aO
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aN
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	m.StepsLeft = b
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	F = a6
	goto l
m:
	a8 = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	s = a8 & 8192
	o = base.B2i32(c != d)
	goto n
o:
	if o == 0 {
		goto F
	}
	if s != 0 {
		k = f
		h = g
		l = s
		n = o
		goto b
	}
	p = 0
	if c == p {
		e = p
		goto a
	}
	if c&3 != 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	j = p
	af = base.B2i32(ae != ba)
	v = ae
	goto p
F:
	if s != 0 {
		k = f
		h = g
		l = s
		n = o
		goto b
	}
	G = 6
	if c == 0 {
		e = G
		goto a
	}
	if c&3 == 0 {
		k = f
		h = g
		l = G
		n = o
		goto b
	}
	e = G
	goto a
G:
	if c&1 == 0 {
		e = p
		goto a
	}
	if d == 0 {
		e = p
		goto a
	}
	if d&3 == 0 {
		k = f
		h = g
		l = p
		n = o
		goto b
	}
	e = p
	goto a
q:
	if af != 0 {
		as = f
		at = g
		R = v
		goto v
	}
	if d == 0 {
		k = f
		h = g
		l = j
		n = v
		goto b
	}
	if d&3 != 0 {
		k = f
		h = g
		l = j
		n = v
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = base.B2i32(ag&31 != 5)
	if ag&31 != 5 {
		k = f
		h = g
		l = j
		n = ah
		goto b
	}
	ai = 12
	H = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+ai)))
	bc = base.B2i32(H != aj)
	if H != aj {
		e = j
		goto a
	}
	I = bc
	w = H
	J = ah
	goto r
s:
	m.StepsLeft = b - 1
	be = Fn5993(m, c, d)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aK = I
		aL = w
		aM = j
		aN = J
		aO = 0
		goto e
	}
	K = be
	goto t
u:
	if K == 0 {
		e = j
		goto a
	}
	al = c + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bh&32 != 0 {
		goto H
	}
	L = al
I:
	am = d + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bj&32 != 0 {
		goto J
	}
	N = am
K:
	if N == L {
		goto L
	}
	if w != 0 {
		goto M
	}
N:
	aq = 0
O:
	if aq != 0 {
		goto P
	}
	ar = 6
Q:
	m.StepsLeft = b
	return ar
H:
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	L = bi
	goto I
J:
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	N = bk
	goto K
L:
	m.StepsLeft = b
	return 6
M:
	O = L
	P = N
	an = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ao = bl - bm
	if ao != 0 {
		aq = ao
		goto O
	}
	Q = 1
	ap = an - Q
	if ap != 0 {
		O = O + Q
		P = P + Q
		an = ap
		goto R
	}
	goto N
P:
	ar = 0
	goto Q
w:
	bo = *(*int32)(unsafe.Add(a, _consts[20]))
	if bo == R {
		e = j
		goto a
	}
	goto x
y:
	x = l
	goto z
A:
	S = 0
	br = m.G1
	if br == 2 {
		goto S
	}
	T = k
	z = h
	q = c
	au = S
	av = S
T:
	bB = m.G1
	if bB == 2 {
		goto U
	}
	U = S
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	B = q
	V = au
	W = av
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	Y = T
	Z = z
	E = B
	aa = V
Z:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(U == aA) != 0 {
		goto aa
	}
	i = aa
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(U == 1) != 0 {
		goto ae
	}
af:
	t = i
c:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aK = k
		aL = h
		aM = x
		aN = n
		aO = aF
		goto e
	}
	ab = aE
	goto B
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	by = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = bw
	z = bA
	q = bx
	au = by
	av = bz
	goto T
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aD
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = W
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	aE = 0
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
	if q == 0 {
		goto h
	}
	if q&3 != 0 {
		goto h
	}
	A = q + 4
d:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(z+ay)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az+ay)))
	B = az
	V = base.B2i32(ax != bJ)
	W = ax
	goto X
h:
	switch q {
	case 0:
		A = 18652948
		goto d
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if q&1 != 0 {
		goto aj
	}
	aw = 18654428
ak:
	A = aw
	goto d
ai:
	A = 18652944
	goto d
ah:
	A = 18652940
	goto d
aj:
	aw = 18652876
	goto ak
Y:
	if V != 0 {
		goto al
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	if bM&128 == 0 {
		t = B
		goto c
	}
al:
	X = 18012192
	if B == X {
		t = X
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = z + 4
	Z = bO
	E = bN
	aa = X
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn6969(m, Z, W)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aC = aa
		aD = 0
		goto g
	}
	i = bQ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	if E == 0 {
		t = i
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bT&64 != 0 {
		t = i
		goto c
	}
	if i&3 != 0 {
		t = i
		goto c
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2819(m, E, i)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		aC = i
		aD = aB
		goto g
	}
	goto af
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(t+8)))
	aE = bX
	goto f
C:
	if ab == 0 {
		e = x
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b9&15 != 1 {
		e = x
		goto a
	}
	if c == d {
		goto am
	}
	aH = 0
an:
	ca = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if ca != 2718 {
		goto ao
	}
	aI = aH
ap:
	aJ = aI
	goto D
am:
	aH = 6
	goto an
ao:
	aI = 10
	goto ap
E:
	m.StepsLeft = b
	return e
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bx, by, bz, bA, bB, p, bC, bD, bE, bF, bG, bH, aG, c, I int32
	var aH, q, r, bI, bJ, bK, bL, bM, bN, bO, k, bP, bQ, aI, J, l int32
	var bR, A, bS, aJ, bT, aK, aL, bU, bV, bW, bX, bY, bZ, b0, aM, b1 int32
	var b2, b3, b4, b5, b6, b7, aN, b8, b9, K, ca, aO, cb, cc, aj, cd int32
	var ce, cf, cg, ch, ci, aP, cj, ck, cl, cm, cn, aQ, co, ak, cp, al int32
	var cq, L, cr, cs, ct, cu, cv, N, cw, cx, cy, cz, n, aR, aS, aT int32
	var cA, cB, cC, cD, cE, cF, cG, O, cH, aU, cI, P, cJ, cK, aV, Q int32
	var s, R, cL, aW, cM, cN, o, cO, S, cP, cQ, aX, cR, cS, cT, cU int32
	var cV, aY, cW, am, an, ao, cX, cY, cZ, c0, c1, c2, T, c3, c4, c5 int32
	var aZ, a0, c6, ap, c7, U, c8, a1, aq, ar, a2, c9, a3, d, f, g int32
	var da, db, dc, dd, de, df, dg, dh, V, di, dj, dk, dl, dm, dn, do int32
	var dp, a4, dq, dr, a5, ds, dt, du, dv, dw, dx, a6, dy, dz, dA, dB int32
	var dC, a7, dD, h, dE, dF, a8, a9, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var W, dO, dP, dQ, dR, dS, dT, dU, dV, ba, dW, dX, bb, dY, dZ, d0 int32
	var d1, d2, d3, bc, d4, d5, d6, d7, d8, bd, d9, e, ea, eb, ec, X int32
	var ed, ee, ef, eg, eh, B, ei, ej, ek, el, em, i, C, as, at, au int32
	var en, eo, ep, eq, er, es, et, Y, eu, Z, ev, ew, be, ex, bf, bg int32
	var ey, bh, aa, bi, ab, D, E, ez, bj, eA, eB, j, eC, eD, ac, bk int32
	var av, eE, eF, bl, eG, bm, ad, bn, bo, bp, eH, eI, eJ, aw, ax, ay int32
	var az, aA, eK, eL, eM, eN, eO, eP, F, eQ, eR, eS, bq, eT, br, bs int32
	var bt, eU, bu, bv, bw, aB, ae, aC, aD, aE, eV, G, af, ag, ah, ai int32
	var eW, eX, eY, t, u, v, w, x, y, eZ, e0, e1, e2, e3, e4, z int32
	var e5, e6, e7 int32
	var aF int64
	H = 0
	bx = m.G1
	if bx == 2 {
		goto n
	}
	aG = l0
	c = l1
	I = l2
	aH = H
	q = H
	r = H
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	k = H
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	J = aG
	l = aH
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	A = I
u:
	bS = m.G1
	if A != 0 {
		goto v
	}
	aJ = 1
w:
	if aJ != 0 {
		goto x
	}
	al = A
y:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	ap = al
A:
	c7 = m.G1
	if c7 == 0 {
		aB = c
		ae = ap
		aC = l
		aD = q
		aE = r
		goto f
	}
	U = ap
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	d = l
	f = q
	g = r
D:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	h = U
F:
	dE = m.G1
	dF = m.G1
	if dF != 0 {
		goto G
	}
	a8 = base.B2i32(c == 2)
H:
	if a8 != 0 {
		goto I
	}
	a9 = 1
J:
	if a9 != 0 {
		goto K
	}
	bs = c
	bt = h
L:
	eU = m.G1
	if eU == 0 {
		goto M
	}
	bw = bs
N:
	aB = bw
	ae = bt
	aC = d
	aD = f
	aE = g
f:
	eV = m.G1
	if eV == 0 {
		goto O
	}
	G = aB
	af = ae
	ag = aC
	ah = aD
	ai = aE
b:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(k == 5) != 0 {
		goto P
	}
Q:
	eY = m.G1
	if eY == 0 {
		goto R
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
	p = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = bC
	c = bH
	I = bD
	aH = bE
	q = bF
	r = bG
	goto o
a:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = y
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = J
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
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
	k = bO
	goto q
r:
	bQ = m.G0
	aI = bQ - 16
	m.G0 = aI
	J = aI
	l = base.B2i32(I != 2)
	goto s
t:
	if l != 0 {
		U = I
		goto B
	}
	A = base.B2i32(c != 2)
	goto u
v:
	aJ = bS
	goto w
x:
	bT = m.G1
	aK = 0
	if base.B2i32(bT == aK)|base.B2i32(k == aK) != 0 {
		goto S
	}
	ak = A
T:
	cp = m.G1
	if cp == 0 {
		aB = c
		ae = ak
		aC = l
		aD = q
		aE = r
		goto f
	}
	al = ak
	goto y
S:
	aL = 0
	bU = m.G1
	if bU == 2 {
		goto U
	}
	aM = aL
V:
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	aN = aL
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	K = aM
Z:
	ca = m.G1
	aO = 0
	if base.B2i32(ca == aO)|base.B2i32(aN == aO) != 0 {
		goto aa
	}
	aj = K
ab:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	co = m.G1
	if co == 1 {
		t = c
		u = A
		v = l
		w = q
		x = r
		y = 0
		goto a
	}
	ak = aQ
	goto T
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aM = b0
	goto V
ad:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aP
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = K
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aP
	aQ = 0
	goto g
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aN = b7
	goto X
Y:
	b9 = *(*int32)(unsafe.Add(a, _consts[46]))
	K = b9
	goto Z
aa:
	m.StepsLeft = b - 1
	cb = Fn2815(m, K, 8, 40)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ad
	}
	aj = cb
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(aj+12))) = 2
	aQ = aj
	goto g
z:
	L = 0
	cr = m.G1
	if cr == 2 {
		goto ae
	}
	n = c
	aR = L
	aS = L
	aT = L
af:
	cA = m.G1
	if cA == 2 {
		goto ag
	}
	O = L
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
	}
	Q = aR
	s = aS
	R = aT
aj:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(O == aW) != 0 {
		goto ak
	}
	o = Q
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	S = R
an:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
ap:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(O == 1) != 0 {
		goto aq
	}
c:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
as:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(O == 2) != 0 {
		goto at
	}
	aY = n
au:
	cW = m.G1
	if cW == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = 1
	c6 = m.G1
	if c6 == a0 {
		t = c
		u = al
		v = l
		w = q
		x = r
		y = a0
		goto a
	}
	ap = aZ
	goto A
ae:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = cw
	aR = cz
	aS = cx
	aT = cy
	goto af
d:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ao
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = an
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aZ = 0
	goto h
ag:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	O = cG
	goto ah
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if aU&32768 == 0 {
		goto aw
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n+28)))
	P = cI
ax:
	cJ = *(*int32)(unsafe.Add(a, _consts[46]))
	cK = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if 4 < uint32(P) {
		goto i
	}
	if uint32(P) <= 2 {
		goto i
	}
	aV = P<<3 + 20
ay:
	Q = aV
	s = cK
	R = cJ
	goto aj
aw:
	P = int32(uint32(aU)>>16) & 15
	goto ax
i:
	aV = 40
	goto ay
ak:
	m.StepsLeft = b - 1
	cM = Fn2815(m, R, 8, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		am = Q
		an = R
		ao = 0
		goto d
	}
	o = cM
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = s
	S = base.B2i32(s == 0)
	goto an
ao:
	if S != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2819(m, o, s)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cR = m.G1
	if cR == aX {
		am = o
		an = S
		ao = aX
		goto d
	}
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 0
	goto as
at:
	m.StepsLeft = b - 1
	cU = Fn3098(m, o, n)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		am = o
		an = S
		ao = 2
		goto d
	}
	aY = cU
	goto au
av:
	aZ = aY
	goto h
C:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a1
	aq = a1 + 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 28
	a2 = ar + 32
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	d = aq
	f = a3
	g = c9
	goto D
E:
	db = m.G1
	if db == 2 {
		goto az
	}
	V = U
aA:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aB
	}
	a4 = 0
aC:
	if base.B2i32(di == 0)|base.B2i32(a4 == 0) != 0 {
		goto aD
	}
	a5 = V
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dD = m.G1
	if dD == 1 {
		t = c
		u = U
		v = d
		w = f
		x = g
		y = 2
		goto a
	}
	h = a7
	goto F
az:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	V = dh
	goto aA
aG:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + a6
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = V
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + a6
	a7 = 0
	goto j
aB:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a4 = dp
	goto aC
aD:
	m.StepsLeft = b - 1
	dq = Fn4447(m, V, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aG
	}
	a5 = dq
	goto aE
aF:
	a7 = a5
	goto j
G:
	a8 = f
	goto H
I:
	a9 = dE
	goto J
K:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(k == 3) != 0 {
		goto aH
	}
	e = c
aI:
	ea = m.G1
	if ea == 0 {
		goto aJ
	}
aK:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(k == 4) != 0 {
		goto aL
	}
	br = h
aM:
	bs = e
	bt = br
	goto L
aH:
	dH = m.G1
	if dH == 2 {
		goto aN
	}
	W = c
aO:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aP
	}
	ba = 0
aQ:
	if base.B2i32(dO == 0)|base.B2i32(ba == 0) != 0 {
		goto aR
	}
	bb = W
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d9 = m.G1
	if d9 == 1 {
		t = c
		u = h
		v = d
		w = f
		x = g
		y = 3
		goto a
	}
	e = bd
	goto aI
aN:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	W = dN
	goto aO
aU:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bc
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = W
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bc
	bd = 0
	goto k
aP:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ba = dV
	goto aQ
aR:
	m.StepsLeft = b - 1
	dW = Fn4447(m, W, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aU
	}
	bb = dW
	goto aS
aT:
	bd = bb
	goto k
aJ:
	if e == 0 {
		G = e
		af = h
		ag = d
		ah = f
		ai = g
		goto b
	}
	if e&3 != 0 {
		G = e
		af = h
		ag = d
		ah = f
		ai = g
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if eb&31 != 8 {
		G = e
		af = h
		ag = d
		ah = f
		ai = g
		goto b
	}
	goto aK
aL:
	X = 0
	ed = m.G1
	if ed == 2 {
		goto aV
	}
	i = e
	C = h
	as = X
	at = X
	au = X
aW:
	en = m.G1
	if en == 2 {
		goto aX
	}
	Y = X
aY:
	eu = m.G1
	if eu != 0 {
		goto aZ
	}
	Z = base.B2i32(as == 0)
a0:
	ev = m.G1
	if ev == 0 {
		goto a1
	}
	ab = Z
	D = at
	E = au
a2:
	ez = m.G1
	bj = 0
	if base.B2i32(ez == bj)|base.B2i32(Y == bj) != 0 {
		goto a3
	}
	j = ab
a4:
	eC = m.G1
	if eC == 0 {
		goto a5
	}
	av = D
a6:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(Y == 1) != 0 {
		goto a7
	}
	bm = i
a8:
	ad = bm
	bn = j
	bo = av
	bp = E
a9:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(Y == 2) != 0 {
		goto ba
	}
bb:
	eJ = m.G1
	if eJ == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eT = m.G1
	if eT == 1 {
		t = e
		u = h
		v = d
		w = f
		x = g
		y = 4
		goto a
	}
	br = bq
	goto aM
aV:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	ej = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(B)+12))
	el = *(*int32)(unsafe.Add(a, uint32(B)+16))
	em = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = ei
	C = em
	as = ej
	at = ek
	au = el
	goto aW
e:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aA
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = az
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 20
	bq = 0
	goto l
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	Y = et
	goto aY
aZ:
	Z = as
	goto a0
a1:
	if Z != 0 {
		ad = i
		bn = Z
		bo = at
		bp = au
		goto a9
	}
	ew = *(*int32)(unsafe.Add(a, _consts[46]))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if be&32768 == 0 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bf = ex
be:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if bg&32768 == 0 {
		goto bf
	}
	ey = *(*int32)(unsafe.Add(a, uint32(C+28)))
	bh = ey
bg:
	aa = bf + bh
	if 4 < uint32(aa) {
		goto m
	}
	if uint32(aa) <= 2 {
		goto m
	}
	bi = aa<<3 + 20
bh:
	ab = bi
	D = aa
	E = ew
	goto a2
m:
	bi = 40
	goto bh
bd:
	bf = int32(uint32(be)>>16) & 15
	goto be
bf:
	bh = int32(uint32(bg)>>16) & 15
	goto bg
a3:
	m.StepsLeft = b - 1
	eA = Fn2815(m, E, 8, ab)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		aw = i
		ax = ab
		ay = D
		az = E
		aA = 0
		goto e
	}
	j = eA
	goto a4
a5:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = 2
	if 5 <= uint32(D) {
		goto bi
	}
	bk = D
bj:
	av = bk
	goto a6
bi:
	eD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eD | 32768
	ac = j + 16
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(ac))) = aF
	bk = ac
	goto bj
a7:
	m.StepsLeft = b - 1
	eF = Fn3098(m, j, i)
	a = m.M
	b = m.StepsLeft
	bl = 1
	eG = m.G1
	if eG == bl {
		aw = i
		ax = j
		ay = av
		az = E
		aA = bl
		goto e
	}
	bm = eF
	goto a8
ba:
	m.StepsLeft = b - 1
	Fn3086(m, C, 1943, ad)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aw = ad
		ax = bn
		ay = bo
		az = bp
		aA = 2
		goto e
	}
	goto bb
bc:
	bq = ad
	goto l
M:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = g
	bv = bu - 28
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	bw = bv
	goto N
O:
	m.G0 = J + 16
	m.StepsLeft = b
	return ae
P:
	m.StepsLeft = b - 1
	Fn2348(m, G, 8)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		t = G
		u = af
		v = ag
		w = ah
		x = ai
		y = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, az, aA, aB, aC, aD, l, aE, aF, aG, aH, aI, c, e, n, U int32
	var F, aJ, aK, aL, aM, aN, aO, aP, f, aQ, t, aR, u, d, V, G int32
	var o, W, aS, aT, X, Y, Z, H, I, v, aU, aa, aV, aW, aX, aY int32
	var aZ, a0, a1, w, a2, a3, a4, a5, a6, a7, a8, a9, ab, p, ba, bb int32
	var ac, bc, bd, be, bf, bg, bh, ad, bi, bj, bk, bl, bm, ae, bn, x int32
	var bo, bp, bq, br, y, q, bs, bt, z, bu, bv, af, bw, J, bx, K int32
	var L, N, by, bz, bA, bB, bC, bD, bE, bF, A, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, ag, r, bO, bP, ah, bQ, bR, bS, bT, bU, bV, ai, bW int32
	var bX, bY, bZ, b0, aj, b1, ak, B, g, C, b2, b3, b4, b5, b6, b7 int32
	var O, b8, b9, ca, D, P, Q, cb, cc, cd, ce, cf, cg, ch, R, ci int32
	var al, cj, ck, cl, am, cm, cn, an, co, cp, cq, cr, cs, ct, S, cu int32
	var cv, cw, cx, cy, cz, cA, cB, ao, ap, aq, cC, ar, cD, cE, cF, cG int32
	var cH, cI, cJ, as, cK, cL, cM, cN, cO, cP, cQ, at, cR, cS, au, av int32
	var T, cT, aw, ax, cU, cV, cW, cX, cY, cZ, c0, ay, c1, c2, c3, c4 int32
	var c5, c6, c7, h, i, j, k, c8, c9, da, db, dc, dd, s, de, df int32
	var dg int32
	_, _, _ = bv, cl, cz
	E = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	c = l0
	e = l1
	n = l3
	U = E
	F = E
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	f = E
i:
	aQ = m.G1
	if aQ != 0 {
		goto j
	}
	t = base.B2i32(e == 0)
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	H = e
	I = t
	v = F
m:
	aU = m.G1
	aa = 0
	if base.B2i32(aU == aa)|base.B2i32(f == aa) != 0 {
		goto n
	}
	x = I
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	y = H
	q = v
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	z = y
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	J = z
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	K = J
	L = x
	N = q
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ak = L
z:
	B = K
	g = ak
	C = N
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	ao = B
	ap = g
	aq = C
G:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = aE
	e = aF
	n = aG
	U = aH
	F = aI
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = k
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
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
	f = aP
	goto i
j:
	t = U
	goto k
l:
	if t != 0 {
		K = e
		L = t
		N = F
		goto x
	}
	u = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	V = 28
	G = d - V
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(G) <= uint32(o+V) {
		ao = e
		ap = d
		aq = u
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	W = 4
	*(*int64)(unsafe.Add(a, uint32(o+W))) = 8762034562910912512
	aS = *(*int32)(unsafe.Add(a, uint32(e+W)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = 8
	*(*int64)(unsafe.Add(a, uint32(d-X))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-20))) = e
	*(*int32)(unsafe.Add(a, uint32(d-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	Y = 12
	*(*int32)(unsafe.Add(a, uint32(d-Y))) = o + X
	Z = d - 24
	*(*int32)(unsafe.Add(a, uint32(Z))) = o + Y
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	H = Z
	I = d
	v = u
	goto m
n:
	aV = m.G1
	if aV == 2 {
		goto K
	}
	w = c
L:
	a2 = m.G1
	a3 = m.G1
	if a3 == 2 {
		goto M
	}
	ab = 0
N:
	if base.B2i32(a2 == 0)|base.B2i32(ab == 0) != 0 {
		goto O
	}
	ac = w
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = m.G1
	if bn == 1 {
		h = H
		i = I
		j = v
		k = 0
		goto a
	}
	x = ae
	goto o
K:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	w = a1
	goto L
R:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = p
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ad
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ad
	ae = 0
	goto b
M:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = a9
	goto N
O:
	p = 0
	m.StepsLeft = b - 1
	ba = Fn7403(m, w, p, -1, p, p, p)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto R
	}
	ac = ba
	goto P
Q:
	ae = ac
	goto b
p:
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = base.B2i32(bq&(br^-1) == 0)
	q = bp
	goto q
r:
	if y != 0 {
		J = y
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+28)))
	z = bt
	goto s
t:
	m.StepsLeft = b - 1
	bv = Fn6366(m, z, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bw = m.G1
	if bw == af {
		h = z
		i = x
		j = q
		k = af
		goto a
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q + 28
	B = J
	g = x
	C = q
	goto A
y:
	bz = m.G1
	if bz == 2 {
		goto S
	}
	A = c
T:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto U
	}
	ag = 0
V:
	if base.B2i32(bG == 0)|base.B2i32(ag == 0) != 0 {
		goto W
	}
	ah = A
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		h = K
		i = L
		j = N
		k = 2
		goto a
	}
	ak = aj
	goto z
S:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	A = bF
	goto T
Z:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = r
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ai
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = A
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ai
	aj = 0
	goto c
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ag = bN
	goto V
W:
	r = 0
	m.StepsLeft = b - 1
	bO = Fn7403(m, A, r, -1, r, r, r)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto Z
	}
	ah = bO
	goto X
Y:
	aj = ah
	goto c
B:
	b3 = m.G1
	if b3 == 2 {
		goto aa
	}
	D = n
	P = 3553
	Q = g
ab:
	cb = m.G1
	if cb == 2 {
		goto ac
	}
	R = 0
ad:
	ci = m.G1
	al = 0
	if base.B2i32(ci == al)|base.B2i32(R == al) != 0 {
		goto ae
	}
af:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(R == 1) != 0 {
		goto ag
	}
ah:
	cn = m.G1
	if cn == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		h = B
		i = g
		j = C
		k = 3
		goto a
	}
	goto C
aa:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+8))
	D = b8
	P = b9
	Q = ca
	goto ab
e:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = an
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(S))) = D
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	goto d
ac:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	R = ch
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6851(m, D)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		an = 0
		goto e
	}
	goto af
ag:
	m.StepsLeft = b - 1
	cl = Fn6854(m, D, P, Q)
	a = m.M
	b = m.StepsLeft
	am = 1
	cm = m.G1
	if cm == am {
		an = am
		goto e
	}
	goto ah
D:
	m.StepsLeft = b - 1
	cz = Fn2381(m, n, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = B
		i = g
		j = C
		k = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return n
H:
	ar = 0
	cD = m.G1
	if cD == 2 {
		goto ai
	}
	as = ar
aj:
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	at = ar
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	T = as
an:
	cT = m.G1
	aw = 0
	if base.B2i32(cT == aw)|base.B2i32(at == aw) != 0 {
		goto ao
	}
ap:
	cV = m.G1
	if cV == 0 {
		goto aq
	}
ar:
	c6 = m.G1
	if c6 == 1 {
		h = ao
		i = ap
		j = aq
		k = 5
		goto a
	}
	goto I
ai:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	as = cJ
	goto aj
as:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + ay
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = T
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + ay
	goto ar
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	at = cQ
	goto al
am:
	cS = m.G0
	au = cS - 16
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	T = av
	goto an
ao:
	ax = 1
	m.StepsLeft = b - 1
	Fn6950(m, T, ax)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == ax {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, as, at, au, av, aw, c, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, h, S, b, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, aN, aO, aP, aQ, aR, aS, aT, y, aU int32
	var aV, i, aW, aX, z, A, T, U, V, aY, W, X, aZ, j, B, a0 int32
	var Y, Z, a1, a2, g, C, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, bi, bj, aa, bk, ab, bl, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, bm, bn, bo, bp, bq, br, d int32
	var bs, bt, bu int32
	e = 0
	as = m.G1
	if as == 2 {
		goto c
	}
	h = l0
	S = l1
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
	v = e
	w = e
	x = e
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	y = e
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	i = S
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	j = h
	B = i
j:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(y == Y) != 0 {
		goto k
	}
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	g = j
	C = B
a:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	D = C
	E = b
	F = l
	G = n
	H = o
	I = p
	J = q
	K = r
	L = s
	N = t
	O = u
	P = v
	Q = w
	R = x
o:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(y == 1) != 0 {
		goto p
	}
	ab = g
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + -64
	aw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = ax
	S = ay
	b = az
	k = aA
	l = aM
	n = aB
	o = aC
	p = aD
	q = aE
	r = aF
	s = aG
	t = aH
	u = aI
	v = aJ
	w = aK
	x = aL
	goto d
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ar
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = af
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - -64
	m.StepsLeft = f
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	y = aT
	goto f
g:
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	i = aV
	goto h
i:
	if i != 0 {
		g = h
		C = i
		goto a
	}
	aX = m.G0
	z = 16
	A = aX - z
	m.G0 = A
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T+28)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(U+z)))
	W = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	m.G0 = A + z
	X = base.B2i32(W == V)
	if W == V {
		g = h
		C = X
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[79]))
	j = aZ
	B = X
	goto j
k:
	Z = 0
	m.StepsLeft = f - 1
	Fn2345(m, j, 16811110, Z)
	a = m.M
	f = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		ac = j
		ad = B
		ae = b
		af = l
		ag = n
		ah = o
		ai = p
		aj = q
		ak = r
		al = s
		am = t
		an = u
		ao = v
		ap = w
		aq = x
		ar = Z
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+36)))
	be = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+52)))
	D = a4
	E = bh
	F = bg
	G = a5
	H = a6
	I = a7
	J = a8
	K = a9
	L = ba
	N = bb
	O = bc
	P = bd
	Q = be
	R = bf
	goto o
p:
	m.StepsLeft = f - 1
	bj = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, D, G, H, I, J, K, L, N, O, P, Q, R, F, E)
	a = m.M
	f = m.StepsLeft
	aa = 1
	bk = m.G1
	if bk == aa {
		ac = g
		ad = D
		ae = E
		af = F
		ag = G
		ah = H
		ai = I
		aj = J
		ak = K
		al = L
		am = N
		an = O
		ao = P
		ap = Q
		aq = R
		ar = aa
		goto b
	}
	ab = bj
	goto q
r:
	m.StepsLeft = f
	return ab
}
func Fn7415(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aK, aL, aM, aN, aO, w, aP, aQ, aR, aS, c, ah, k, l, aT int32
	var aU, aV, aW, aX, aY, aZ, h, a0, i, a1, a2, ai, aj, x, Q, y int32
	var a3, z, R, S, a4, ak, a5, a6, al, a7, am, a8, an, ao, ap, aq int32
	var A, B, e, C, a9, ba, bb, f, d, bc, bd, be, ar, D, j, bf int32
	var E, bg, bh, bi, bj, bk, bl, as, bm, bn, F, T, bo, U, bp, bq int32
	var br, bs, bt, bu, bv, bw, at, bx, by, au, bz, bA, bB, bC, bD, bE int32
	var bF, av, bG, bH, bI, aw, ax, bJ, V, bK, W, bL, bM, bN, ay, n int32
	var G, bO, az, H, X, Y, bP, aA, I, Z, aa, bQ, ab, bR, bS, bT int32
	var bU, bV, ac, bW, bX, bY, o, aB, aC, bZ, b0, b1, b2, b3, b4, b5 int32
	var aD, b6, aE, b7, J, K, b8, aF, ad, b9, ca, g, cb, ae, aG, cc int32
	var aH, aI, cd, ce, cf, cg, ch, ci, af, cj, ck, cl, aJ, cm, ag, cn int32
	var p, L, N, O, co, cp, cq, q, r, s, t, u, cr, cs, ct, cu int32
	var cv, cw, P, cx, cy, cz int32
	v = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	c = l0
	ah = v
	k = v
	l = v
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	h = v
j:
	a0 = m.G1
	if a0 != 0 {
		goto k
	}
	i = base.B2i32(c == 0)
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	x = i
	Q = k
	y = l
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	S = Q
p:
	a4 = m.G1
	ak = 0
	if base.B2i32(a4 == ak)|base.B2i32(h == ak) != 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	al = S
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	A = c
	B = x
	e = al
	C = y
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	f = B
	d = C
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	D = A
	j = f
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	E = D
B:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	V = E
D:
	bK = m.G1
	if bK == 0 {
		n = V
		G = j
		goto c
	}
	W = V
E:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	ay = W
G:
	n = ay
	G = j
c:
	bO = m.G1
	az = 0
	if base.B2i32(bO == az)&base.B2i32(n+1073741824 < az) != 0 {
		I = n
		Z = G
		aa = d
		goto H
	}
	H = n
	X = G
	Y = d
d:
	bP = m.G1
	if bP == 0 {
		goto I
	}
	I = H
	Z = X
	aa = Y
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	ag = I
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	p = ag
	L = Z
	N = e
	O = aa
b:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aP
	ah = aS
	k = aQ
	l = aR
	goto h
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = u
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = t
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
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
	h = aZ
	goto j
k:
	i = ah
	goto l
m:
	if i != 0 {
		p = c
		L = i
		N = k
		O = l
		goto b
	}
	if c&3 != 0 {
		p = c
		L = i
		N = k
		O = l
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 12 {
		p = c
		L = i
		N = k
		O = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = ai & -2
	x = aj
	Q = aj
	y = ai
	goto n
o:
	z = Q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 18013944 {
		al = z
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if R != 0 {
		z = R
		goto P
	}
	S = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, x, 18013944)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		q = c
		r = x
		s = S
		t = y
		u = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	am = c + 20
	if y&1 != 0 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = a8
R:
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	aq = 0
	A = aq
	B = base.B2i32(ap == aq)
	e = ap
	C = ao
	goto v
Q:
	an = am
	goto R
w:
	if B != 0 {
		H = A
		X = B
		Y = C
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = bb
	d = ba
	goto x
y:
	if d != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(f)))
		D = ar
		j = base.B2i32(d == ar)
		goto z
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bd&31 == 0 {
		H = A
		X = f
		Y = d
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+36)))
	n = be
	G = f
	goto c
A:
	if j != 0 {
		W = D
		goto E
	}
	E = (d - D) >> 2
	goto B
C:
	bh = m.G1
	if bh == 2 {
		goto S
	}
	F = e
	T = E
T:
	bo = m.G1
	if bo != 0 {
		goto U
	}
	U = T - 1
V:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto W
	}
	at = 0
X:
	if base.B2i32(bp == 0)|base.B2i32(at == 0) != 0 {
		goto Y
	}
	au = F
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = 1
	bJ = m.G1
	if bJ == ax {
		q = E
		r = j
		s = e
		t = d
		u = ax
		goto a
	}
	V = aw
	goto D
ab:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	aw = 0
	goto e
S:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	bn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	F = bm
	T = bn
	goto T
U:
	U = T
	goto V
W:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	at = bw
	goto X
Y:
	m.StepsLeft = b - 1
	bx = Fn4027(m, F, U)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ab
	}
	au = bx
	goto Z
aa:
	aw = au
	goto e
F:
	m.StepsLeft = b - 1
	bM = Fn4027(m, e, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		q = W
		r = j
		s = e
		t = d
		u = 2
		goto a
	}
	ay = bM
	goto G
I:
	aA = 1
	m.StepsLeft = b
	return H<<(uint(aA)%32) | aA
J:
	ab = 0
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	o = I
	aB = ab
	aC = ab
ad:
	bZ = m.G1
	if bZ == 2 {
		goto ae
	}
	aD = ab
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	J = aB
	K = aC
ah:
	b8 = m.G1
	aF = 0
	if base.B2i32(b8 == aF)|base.B2i32(aD == aF) != 0 {
		goto ai
	}
	g = J
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		q = I
		r = Z
		s = e
		t = aa
		u = 3
		goto a
	}
	ag = aJ
	goto K
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ac)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	o = bW
	aB = bX
	aC = bY
	goto ad
al:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(af))) = o
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = K
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	aJ = 0
	goto f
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
	aE = o >> 31
	b7 = *(*int32)(unsafe.Add(a, _consts[63]))
	J = b7
	K = aE ^ o - aE
	goto ah
ai:
	ad = 1
	m.StepsLeft = b - 1
	b9 = Fn1604(m, J, ad, ad)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == ad {
		goto al
	}
	g = b9
	goto aj
ak:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae&16384 != 0 {
		goto am
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = K
	aH = ae
	aI = 1
an:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aI
	if o < 0 {
		goto ao
	}
ap:
	aJ = g
	goto f
am:
	aG = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	aH = aG
	aI = K
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = aH & -8193
	goto ap
L:
	m.StepsLeft = b
	return ag
M:
	m.StepsLeft = b - 1
	Fn2372(m, p, 16825521)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		q = p
		r = L
		s = N
		t = O
		u = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7427(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aJ, aK, aL, aM, aN, x, aO, aP, y, U, aQ, aR, aS, aT, aU int32
	var aV, aW, V, aX, aY, k, z, c, aZ, W, A, a0, a1, a2, a3, a4 int32
	var X, a5, a6, l, Y, a7, a8, a9, ba, bb, bc, bd, Z, be, aa, h int32
	var ab, bf, bg, bh, ac, bi, bj, ad, bk, bl, bm, bn, bo, bp, bq, br int32
	var ae, bs, bt, bu, bv, bw, B, af, bx, by, n, o, ag, p, q, d int32
	var bz, e, ah, r, C, ai, D, s, E, aj, F, ak, al, am, bA, bB int32
	var f, t, g, i, G, an, H, u, I, ao, J, ap, aq, ar, bC, bD int32
	var K, bE, bF, bG, bH, bI, bJ, L, bK, bL, bM int32
	var bN, j, N, as, bO, v, bP, bQ, bR, O, at, au, bS, av, P, bT int64
	var bU, bV, aw, ax, ay, Q, az, bW, w, bX, bY, bZ, R, aA, aB, b0 int64
	var aC, S, b1, b2, b3, aD, aE, aF, aG, aH, aI int64
	T = 0
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	y = l0
	j = l1
	U = T
l:
	aQ = m.G1
	if aQ == 2 {
		goto m
	}
	V = T
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	z = y
	c = U
p:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(V == W) != 0 {
		goto q
	}
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bN = *(*int64)(unsafe.Add(a, uint32(x)+4))
	y = aO
	j = bN
	U = aP
	goto l
t:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return 0
m:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	V = aW
	goto n
o:
	aY = m.G0
	k = aY - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	z = k + 12
	c = k
	goto p
q:
	A = 0
	a0 = m.G1
	if a0 == 2 {
		goto u
	}
	l = z
	Y = A
v:
	a7 = m.G1
	if a7 == 2 {
		goto w
	}
	Z = A
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	h = Y
	ab = A
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
B:
	bh = m.G1
	ac = 0
	if base.B2i32(bh == ac)|base.B2i32(Z == ac) != 0 {
		goto C
	}
	ad = h
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
e:
	bl = m.G1
	if bl == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		goto t
	}
	goto r
u:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	l = a5
	Y = a6
	goto v
F:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = h
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	goto f
w:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Z = bd
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	h = aa
	ab = base.B2i32(aa == 0)
	goto z
A:
	if ab != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg&31 == 5 {
		goto e
	}
g:
	goto B
C:
	m.StepsLeft = b - 1
	bi = Fn4447(m, h, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto F
	}
	ad = bi
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	goto e
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = B + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bx&32 != 0 {
		goto G
	}
	n = af
H:
	o = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int64)(unsafe.Add(a, uint32(c))) = -3750763034362895579
	ag = 0
	if o != 0 {
		goto I
	}
	t = ag
J:
	if uint32(o) <= uint32(t) {
		goto a
	}
	g = t + n
	i = o - t
	G = 0
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	if i == G {
		S = Q
		goto h
	}
	an = i & 3
	if 4 <= uint32(i) {
		goto K
	}
	aA = Q
	ao = G
L:
	J = g + ao
	aB = aA
	ap = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(J))))
	aC = (aB ^ b0) * 1099511628211
	aq = 1
	ar = ap - aq
	if ar != 0 {
		J = J + aq
		aB = aC
		ap = ar
		goto M
	}
	S = aC
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	switch i - 7 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
a:
	aG = 1
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(aH) <= uint64(aG) {
		goto Q
	}
	aI = aH
R:
	K = base.B2i32(aI == j)
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return K
G:
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	n = by
	goto H
I:
	p = 0
	q = ag
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = p + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p+n))))
	if bz != 10 {
		f = q
		goto b
	}
	e = q + n
	ah = p - q
	r = ah + 1
	C = 0
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	if r == C {
		P = N
		goto j
	}
	ai = r & 3
	if 4 <= uint32(r) {
		goto T
	}
	at = N
	aj = C
U:
	F = e + aj
	au = at
	ak = ai
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(F))))
	av = (au ^ bS) * 1099511628211
	al = 1
	am = ak - al
	if am != 0 {
		F = F + al
		au = av
		ak = am
		goto V
	}
	P = av
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	switch ah - 6 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	f = d
b:
	if d != o {
		p = d
		q = f
		goto S
	}
	t = f
	goto J
T:
	as = N
	D = C
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = e + D
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	v = 1099511628211
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	O = ((((as^bO)*v^bP)*v^bQ)*v ^ bR) * v
	E = D + 4
	if r&-4 != E {
		as = O
		D = E
		goto Z
	}
	if ai == 0 {
		P = O
		goto j
	}
	at = O
	aj = E
	goto U
c:
	aw = 1
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(ax) <= uint64(aw) {
		goto aa
	}
	ay = ax
ab:
	if ay != j {
		f = d
		goto b
	}
	K = 1
	goto i
X:
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	if bV != 747420810142375775 {
		f = d
		goto b
	}
	goto c
Y:
	bT = *(*int64)(unsafe.Add(a, uint32(e)))
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bT^963593592256159583|(bU^10) == 0 {
		goto c
	}
	f = d
	goto b
W:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if bA^1313169247|(bB^1600078926) == 0 {
		goto c
	}
	f = d
	goto b
aa:
	ay = aw
	goto ab
K:
	az = Q
	H = G
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = g + H
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = 1099511628211
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	R = ((((az^bW)*w^bX)*w^bY)*w ^ bZ) * w
	I = H + 4
	if i&-4 != I {
		az = R
		H = I
		goto ac
	}
	if an == 0 {
		S = R
		goto h
	}
	aA = R
	ao = I
	goto L
d:
	aD = 1
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(aE) <= uint64(aD) {
		goto ad
	}
	aF = aE
ae:
	if aF != j {
		goto a
	}
	K = 1
	goto i
N:
	bC = *(*int32)(unsafe.Add(a, uint32(g+3)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC^1600078926|(bD^1313169247) != 0 {
		goto a
	}
	goto d
O:
	b3 = *(*int64)(unsafe.Add(a, uint32(g)))
	if b3 != 747420810142375775 {
		goto a
	}
	goto d
P:
	b1 = *(*int64)(unsafe.Add(a, uint32(g)))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if b1^963593592256159583|(b2^10) == 0 {
		goto d
	}
	goto a
ad:
	aF = aD
	goto ae
Q:
	aI = aG
	goto R
}
func Fn7533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ap, aq, ar, as, at, j, au, av, aw, ax, ay, az, f, p, q int32
	var S, H, I, aA, aB, aC, aD, aE, aF, aG, u, aH, v, aI, T, U int32
	var V, d, W, e, w, X, x, g, c, aJ, Y, aK, r, y, s, aL int32
	var Z, aM, aN, h, aO, i, z, k, aP, aQ, A, B, aR, aS, aa, aT int32
	var l, aU, ab, J, aV, ac, ad, ae, af, t, ag, ah, aW, ai, C, D int32
	var E, F, G, aX, aj, aY, aZ, a0, a1, a2, a3, a4, ak, a5, a6, a7 int32
	var a8, a9, ba, bb, al, bc, bd, K, be, am, an, bf, bg, bh, bi, bj int32
	var bk, bl, bm, ao, bn, bo, bp, bq, br, bs, bt, L, N, O, P, Q int32
	var R, bu, bv, bw, bx, by, bz, n, bA, bB, bC int32
	_ = bf
	o = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	f = l0
	p = l1
	q = l2
	S = o
	H = o
	I = o
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	u = o
g:
	aH = m.G1
	if aH != 0 {
		goto h
	}
	v = base.B2i32(uint32(0-q) < uint32(p))
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	w = q
	X = o
	x = v
	g = H
	c = I
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	r = f
	y = w
	s = x
m:
	aL = m.G1
	Z = 0
	if base.B2i32(aL == Z)|base.B2i32(u == Z) != 0 {
		goto n
	}
	h = y
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	i = r
	z = h
	k = s
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	A = z
	B = c
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	l = A
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	ad = i
	ae = k
w:
	af = ad
	t = l
	ag = ae
	ah = B
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	C = af
	D = t
	E = ag
	F = g
	G = ah
b:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(u == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f = au
	p = av
	q = aw
	S = ax
	H = az
	I = ay
	goto e
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 24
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
	u = aG
	goto g
h:
	v = S
	goto i
j:
	if v != 0 {
		C = f
		D = q
		E = v
		F = H
		G = I
		goto b
	}
	T = q - 1
	U = T + p
	V = 8
	d = *(*int32)(unsafe.Add(a, uint32(f+V)))
	if uint32(d) < uint32(V) {
		e = 8192
		goto a
	}
	if uint32(d) < 16 {
		e = 16384
		goto a
	}
	if uint32(d) < 24 {
		e = 32768
		goto a
	}
	if uint32(d) < 32 {
		e = 65536
		goto a
	}
	if uint32(d) < 40 {
		e = 131072
		goto a
	}
	if uint32(d) < 48 {
		e = 262144
		goto a
	}
	if 55 < uint32(d) {
		goto C
	}
	W = 524288
D:
	e = W
a:
	w = d
	X = base.B2i32(uint32(U) <= uint32(int32(uint32(e)>>1)))
	x = e
	g = T
	c = U
	goto k
C:
	W = 1048576
	goto D
l:
	if X != 0 {
		i = f
		z = w
		k = x
		goto q
	}
	if 4294967284 <= uint32(c) {
		C = f
		D = w
		E = x
		F = g
		G = c
		goto b
	}
	Y = f + 4
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = Y
	y = c + 12
	s = aK
	goto m
n:
	m.StepsLeft = b - 1
	aM = Fn2944(m, y)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		L = r
		N = y
		O = s
		P = g
		Q = c
		R = 0
		goto c
	}
	h = aM
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = c
	af = r
	t = h
	ag = s
	ah = c
	goto x
r:
	if z == -1 {
		C = i
		D = z
		E = k
		F = g
		G = c
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	A = k + 12
	B = aQ
	goto s
t:
	m.StepsLeft = b - 1
	aS = Fn2944(m, A)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aT = m.G1
	if aT == aa {
		L = i
		N = A
		O = k
		P = g
		Q = B
		R = aa
		goto c
	}
	l = aS
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(l+ab))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+4))) = k
	J = i + ab
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = aV + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ac
	ad = J
	ae = ac
	goto w
y:
	ai = g & (-12 - t)
	*(*int32)(unsafe.Add(a, uint32(t+8))) = p + ai
	m.StepsLeft = b
	return ai + t + 12
z:
	aj = 0
	aY = m.G1
	if aY == 2 {
		goto E
	}
	ak = aj
F:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	al = aj
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	K = ak
J:
	be = m.G1
	am = 0
	if base.B2i32(be == am)|base.B2i32(al == am) != 0 {
		goto K
	}
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
N:
	bs = m.G1
	if bs == 1 {
		L = C
		N = D
		O = E
		P = F
		Q = G
		R = 2
		goto c
	}
	goto A
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ak = a4
	goto F
O:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ao
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = K
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ao
	goto N
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	al = bb
	goto H
I:
	bd = *(*int32)(unsafe.Add(a, _consts[39]))
	K = bd
	goto J
K:
	an = 1
	m.StepsLeft = b - 1
	bf = Fn8174(m, 16965872, 33, an, K)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == an {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, av, aw, D int32
	var h, i, q, y, E, F, G, ax, ay, az, aA, aB, aC, aD, d, aE int32
	var T, aF, aG, r, aH, aI, aJ, s, t, aK, aL, U, aM, e, aN, aO int32
	var aP, aQ, aR, z, aS, V, W, c, H, I, J, aT, aU, aV, x, aW int32
	var aX, K, X, L, Y, Z, N, aa, O, ab, P, ac, ad, Q, ae, af int32
	var R, ag, ah, S, ai, aY, aZ, u, v, a0, a1, a2, f, a3, a4, a5 int32
	var a6, a7, A, a8, aj, a9, B, C, ba, j, k, l, n, o, bb, bc int32
	var bd, be, bf, bg, p, bh, bi, bj int32
	w = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	D = l0
	h = l1
	i = l2
	q = l3
	y = w
	E = w
	F = w
	G = w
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
	r = F
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	s = E
	t = G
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
	H = z
	I = W
	J = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 4) != 0 {
		goto t
	}
	x = I
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	u = H
	v = J
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(d == 5) != 0 {
		goto x
	}
	f = c
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 6) != 0 {
		goto z
	}
A:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 7) != 0 {
		goto B
	}
	A = u
C:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
E:
	B = f
	C = A
b:
	ba = m.G1
	if ba == 0 {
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
	D = ap
	h = aw
	i = aq
	q = ar
	y = as
	E = at
	F = au
	G = av
	goto d
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = o
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = n
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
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
	aF = Fn7929(m, i, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		j = y
		k = E
		l = F
		n = G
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
	aL = Fn2944(m, 576)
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
	Fn7714(m, h, e, s, t, q)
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
	aQ = Fn7721(m, e)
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
		B = e
		C = z
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if V != 0 {
		B = e
		C = z
		goto b
	}
	W = V
	goto r
t:
	m.StepsLeft = b - 1
	aU = Fn7929(m, i, q)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		j = c
		k = H
		l = I
		n = J
		o = 4
		goto a
	}
	x = aU
	goto u
v:
	aX = *(*int32)(unsafe.Add(a, uint32(c+432)))
	m.StepsLeft = b - 1
	Fn2967(m, aX)
	a = m.M
	b = m.StepsLeft
	K = c + 4
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if X != 0 {
		goto G
	}
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Z != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	O = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if ab != 0 {
		goto K
	}
L:
	ad = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ad != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, c)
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
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	u = aY
	v = aZ
	goto w
G:
	L = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn2967(m, L)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		L = Y
		goto S
	}
	goto H
I:
	N = Z
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn2967(m, N)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		N = aa
		goto T
	}
	goto J
K:
	P = ab
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn2967(m, P)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		P = ac
		goto U
	}
	goto L
M:
	Q = ad
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn2967(m, Q)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		Q = ae
		goto V
	}
	goto N
O:
	R = af
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn2967(m, R)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		R = ag
		goto W
	}
	goto P
Q:
	S = ah
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn2967(m, S)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		S = ai
		goto X
	}
	goto R
x:
	m.StepsLeft = b - 1
	a1 = Fn2944(m, 576)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		j = c
		k = u
		l = x
		n = v
		o = 5
		goto a
	}
	f = a1
	goto y
z:
	m.StepsLeft = b - 1
	Fn7714(m, h, f, u, v, q)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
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
	a6 = Fn7721(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		j = f
		k = u
		l = x
		n = v
		o = 7
		goto a
	}
	A = a6
	goto C
D:
	if x != 0 {
		B = f
		C = A
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+260))
	a9 = base.B2i32(aj == 0)
	if aj == 0 {
		c = f
		H = A
		I = a9
		J = v
		goto s
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	m.StepsLeft = b
	return C
}
func Fn7894(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, e, u, G, H, I, J, K, L, N, O, az, aA, aB, aC, aD int32
	var aE, aF, v, aG, aH, h, P, w, aI, j, aJ, k, aK, Q, aL, R int32
	var aM, aN, aO, c, x, l, n, o, p, q, r, aP, S, aQ, aR, aS int32
	var aT, y, s, T, t, i, U, z, V, aU, W, X, A, Y, B, C int32
	var D, Z, E, F, aV, aa, aW, aX, aY, ab, ac, ad, ae, af, ag, ah int32
	var aZ, a0, a1, a2, a3, a4, f, a5, a6, a7 int32
	var a8, ai, aj, a9, ba int64
	g = 0
	ak = m.G1
	if ak == 2 {
		goto b
	}
	e = l0
	u = l1
	G = g
	H = g
	I = g
	J = g
	K = g
	L = g
	N = g
	O = g
c:
	az = m.G1
	if az == 2 {
		goto d
	}
	v = g
e:
	aG = m.G1
	if aG == 0 {
		goto f
	}
	c = G
	x = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
g:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(v == S) != 0 {
		goto h
	}
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	B = e
	C = l
	D = n
	Z = o
	E = p
	F = q
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(v == 1) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 40
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e = ap
	u = aq
	G = ar
	H = ay
	I = as
	J = at
	K = au
	L = av
	N = aw
	O = ax
	goto c
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ah
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 40
	m.StepsLeft = b
	return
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
	aH = m.G0
	h = aH - 48
	m.G0 = h
	P = 16
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e+P))))
	if w&P != 0 {
		goto p
	}
	j = 0
q:
	if w&4 != 0 {
		goto r
	}
	k = j
s:
	if w&8 != 0 {
		goto t
	}
	Q = k
u:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+8)))
	c = h
	x = aO
	l = Q
	n = R
	o = h + 32
	p = aM
	q = aN
	r = aL
	goto g
p:
	aI = 109
	*(*uint8)(unsafe.Add(a, uint32(h)+45)) = uint8(aI)
	j = 1
	goto q
r:
	aJ = 105
	*(*uint8)(unsafe.Add(a, uint32(j+(h+45)))) = uint8(aJ)
	k = j + 1
	goto s
t:
	aK = 120
	*(*uint8)(unsafe.Add(a, uint32(k+(h+45)))) = uint8(aK)
	Q = k + 1
	goto u
h:
	m.StepsLeft = b - 1
	Fn7902(m, o, p, q, x)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		ab = e
		ac = l
		ad = n
		ae = o
		af = p
		ag = q
		ah = 0
		goto a
	}
	goto i
j:
	aS = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+20)))
	y = *(*int32)(unsafe.Add(a, uint32(c+40)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s != 0 {
		goto v
	}
	A = n
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	if A != 0 {
		goto x
	}
	Y = s
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 45
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	B = r + 4
	C = r + 276
	D = c + 8
	Z = s
	E = aS
	F = aT
	goto k
v:
	T = 0
	t = y
	i = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 8 {
		goto A
	}
	U = 8
	a8 = *(*int64)(unsafe.Add(a, uint32(t)))
	ai = a8 ^ base.I64_extend_i32_u(T)*72340172838076673
	aj = -9187201950435737472
	if (72340172838076672-ai|ai)&aj == aj {
		t = t + U
		i = i - U
		goto z
	}
B:
	z = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = z + t
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aU == T {
		X = V
		goto D
	}
	W = z + 1
	if i != W {
		z = W
		goto C
	}
E:
	X = 0
D:
	A = X
	goto w
A:
	if i == 0 {
		goto E
	}
	goto B
x:
	Y = A - y
	goto y
l:
	m.StepsLeft = b - 1
	Fn7583(m, B, C, F, E, u, D, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aW = m.G1
	if aW == aa {
		ab = B
		ac = C
		ad = D
		ae = Z
		af = E
		ag = F
		ah = aa
		goto a
	}
	goto m
n:
	aY = *(*int32)(unsafe.Add(a, uint32(c+40)))
	m.StepsLeft = b - 1
	Fn2967(m, aY)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 48
	goto o
}
func Fn7953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, aZ, a0, w, x int32
	var ac, I, J, C, y, a1, a2, a3, a4, a5, a6, a7, h, a8, a9, ad int32
	var f, ba, ae, af, bb, bc, bd, be, bf, bg, bh, K, bi, bj, bk, bl int32
	var bm, bn, bo, bp, ag, ah, bq, br, D, bs, bt, bu, bv, bw, bx, ai int32
	var by, bz, bA, bB, bC, aj, bD, c, bE, E, bF, bG, ak, bH, d, bI int32
	var bJ, bK, bL, u, z, r, bM, al, bN, bO, bP, bQ, bR, am, bS, bT int32
	var F, an, bU, L, bV, bW, bX, bY, bZ, b0, b1, b2, ao, b3, b4, N int32
	var b5, ap, b6, b7, O, b8, b9, ca, cb, cc, cd, aq, ce, cf, cg, ar int32
	var ch, s, ci, as, cj, ck, cl, cm, cn, co, cp, P, cq, cr, cs, ct int32
	var cu, cv, cw, cx, at, au, cy, cz, av, cA, cB, cC, cD, cE, cF, aw int32
	var cG, cH, cI, cJ, cK, ax, cL, e, cM, ay, cN, cO, cP, cQ, cR, A int32
	var cS, cT, cU, cV, cW, Q, R, S, T, U, cX, cY, cZ, c0, c1, c2 int32
	var c3, V, c4, az, c5, c6, G, c7, aA, c8, c9, aB, aC, da, db, dc int32
	var dd, de, df, B, dg, dh, di, aD, dj, g, dk, dl, dm, aE, dn, H int32
	var do, dp, dq, aF, W, aG, aH, X, aI, dr, ds, dt, aJ, aK, du, Y int32
	var aL, dv, dw, aM, dx, dy, dz, Z, dA, dB, aa, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, ab, dK, dL, dM, dN, dO, dP, dQ, dR, aN, dS, dT, dU int32
	var dV, dW, dX, dY, aO, dZ, d0, d1, d2, d3, d4, d5, d6, i, j, k int32
	var l, n, o, p, d7, d8, d9, ea, eb, ec, t, ed, ee, ef int32
	v = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	w = l0
	x = l1
	ac = l2
	I = v
	J = v
	C = v
	y = v
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	h = v
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	f = ac
n:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(h == ae) != 0 {
		goto o
	}
	c = J
p:
	bE = m.G1
	if bE != 0 {
		goto q
	}
	E = f + 12
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	d = x
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	u = w
	z = E
	r = C
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	s = y
x:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	e = z
z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	g = u
B:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	aE = r
D:
	dn = m.G1
	if dn != 0 {
		goto E
	}
	H = f + 4
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
	Z = g
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	aa = Z
L:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 7) != 0 {
		goto M
	}
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	w = aU
	x = a0
	ac = aV
	I = aW
	J = aY
	C = aX
	y = aZ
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
	t = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto l
m:
	a9 = m.G0
	ad = a9 - 16
	m.G0 = ad
	f = ad
	goto n
o:
	af = 0
	bb = m.G1
	if bb == 2 {
		goto R
	}
	K = af
S:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto T
	}
	ag = af
U:
	if base.B2i32(bi == 0)|base.B2i32(ag == 0) != 0 {
		goto V
	}
	D = K
W:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = m.G1
	if bD == 1 {
		i = w
		j = x
		k = I
		l = J
		n = C
		o = y
		p = 0
		goto a
	}
	c = aj
	goto p
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	K = bh
	goto S
Y:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + ai
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ai
	aj = 0
	goto b
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ag = bp
	goto U
V:
	ah = 1
	m.StepsLeft = b - 1
	bq = Fn2827(m, ah, 52)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == ah {
		goto Y
	}
	D = bq
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	aj = D
	goto b
q:
	E = I
	goto r
s:
	m.StepsLeft = b - 1
	bG = Fn7971(m, w, x, c, E)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bH = m.G1
	if bH == ak {
		i = w
		j = x
		k = E
		l = c
		n = C
		o = y
		p = ak
		goto a
	}
	d = bG
	goto t
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = bJ
	z = bL
	r = bK
	goto v
w:
	al = 0
	bN = m.G1
	if bN == 2 {
		goto Z
	}
	F = z
	an = al
aa:
	bU = m.G1
	if bU != 0 {
		goto ab
	}
	L = 0
ac:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto ad
	}
	ao = al
ae:
	if base.B2i32(bV == 0)|base.B2i32(ao == 0) != 0 {
		goto af
	}
	N = F
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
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
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = L
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ar = 0
	goto c
Z:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(am)))
	bT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = bS
	an = bT
	goto aa
ab:
	L = an
	goto ac
ad:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ao = b2
	goto ae
af:
	m.StepsLeft = b - 1
	b3 = Fn1919(m, F)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ai
	}
	N = b3
	goto ag
ah:
	if N < 0 {
		O = L
		goto d
	}
	ap = N & 16777215
	b6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if b6 <= ap {
		O = 0
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ap<<4)+uint32(_consts[51])))
	O = b7
d:
	ar = O
	goto c
y:
	as = 0
	cj = m.G1
	if cj == 2 {
		goto aj
	}
	P = as
ak:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto al
	}
	at = as
am:
	if base.B2i32(cq == 0)|base.B2i32(at == 0) != 0 {
		goto an
	}
	av = P
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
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
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	P = cp
	goto ak
aq:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aw
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = P
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aw
	ax = 0
	goto e
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	at = cx
	goto am
an:
	au = 1
	m.StepsLeft = b - 1
	cy = Fn2827(m, au, 12)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == au {
		goto aq
	}
	av = cy
	goto ao
ap:
	ax = av
	goto e
A:
	ay = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	Q = e
	R = u
	S = r
	T = c
	U = ay
as:
	cX = m.G1
	if cX == 2 {
		goto at
	}
	V = ay
au:
	c4 = m.G1
	az = 0
	if base.B2i32(c4 == az)|base.B2i32(V == az) != 0 {
		goto av
	}
	G = U
aw:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(V == 1) != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dj = m.G1
	if dj == 1 {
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
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Q = cS
	R = cT
	S = cU
	T = cV
	U = cW
	goto as
g:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aC
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aB
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	aD = 0
	goto f
at:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	V = c3
	goto au
av:
	m.StepsLeft = b - 1
	c5 = Fn2944(m, 576)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aB = U
		aC = 0
		goto g
	}
	G = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn7714(m, Q, G, R, S, T)
	a = m.M
	b = m.StepsLeft
	aA = 1
	c8 = m.G1
	if c8 == aA {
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
	dl = Fn7721(m, g)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = g
		j = d
		k = e
		l = c
		n = r
		o = s
		p = 5
		goto a
	}
	aE = dl
	goto D
E:
	H = aE
	goto F
G:
	m.StepsLeft = b - 1
	Fn7973(m, H, g, c, s)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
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
	Fn7555(m, g+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, g+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, g+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, g)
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
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch dr - 2 {
	case 0:
		goto aE
	default:
	case 2:
		goto aF
	}
h:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = 0
	aK = c + 32
	du = *(*int32)(unsafe.Add(a, uint32(aK)))
	if du != 0 {
		goto aG
	}
aH:
	dy = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, dy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = base.B2i32(dz == 0)
	goto J
aA:
	W = aF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn2967(m, W)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		W = aG
		goto aI
	}
	goto aB
aC:
	X = aH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn2967(m, X)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		X = aI
		goto aJ
	}
	goto aD
aF:
	dt = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn7556(m, dt)
	a = m.M
	b = m.StepsLeft
	goto h
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2967(m, ds)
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
	dv = *(*int32)(unsafe.Add(a, uint32(c+36)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+Y+4)))
	m.StepsLeft = b - 1
	Fn2967(m, dw)
	a = m.M
	b = m.StepsLeft
	aM = aL + 1
	dx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(aM) < uint32(dx) {
		Y = Y + 12
		aL = aM
		goto aK
	}
	goto aH
K:
	if Z != 0 {
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = dB
	goto L
M:
	dD = m.G1
	if dD == 2 {
		goto aL
	}
	ab = aa
aM:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aN
	}
	aN = 0
aO:
	if base.B2i32(dK == 0)|base.B2i32(aN == 0) != 0 {
		goto aP
	}
aQ:
	dT = m.G1
	if dT == 0 {
		goto aR
	}
aS:
	d4 = m.G1
	if d4 == 1 {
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
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	ab = dJ
	goto aM
aT:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + aO
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ab
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + aO
	goto aS
aN:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aN = dR
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2486(m, ab, 6, 10)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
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
func Fn8115(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	a := m.M
	var o, b, d, p, N, q, O, r, s, P, t, Q, u, v, R, w int32
	var x, S, y, T, z, U, A, e, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, B, j, C, n, c, ah, k, D, f, l, ai, E int32
	var h, aj, F, ak, G, al, H, am, I, an, J, ao, K, ap, g, aq int32
	var ar, as, at, au, av, aw, ax, L int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	b = 2
	d = 60
	p = int32(uint32(o)>>(uint(b)%32)) & d
	N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	O = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(b)%32))&d)+uint32(_consts[81])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	s = int32(uint32(r)>>(uint(b)%32)) & d
	P = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(b)%32))&d)+uint32(_consts[83])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	v = int32(uint32(u)>>(uint(b)%32)) & d
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = int32(uint32(w)>>(uint(b)%32)) & d
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(b)%32))&d)+uint32(_consts[86])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	U = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(b)%32))&d)+uint32(_consts[87])))
	A = N | (O | (P | (Q | (R | (S | T))))) | U
	e = 15
	V = *(*int32)(unsafe.Add(a, uint32(z&e<<(uint(b)%32))+uint32(_consts[88])))
	W = *(*int32)(unsafe.Add(a, uint32(o&e<<(uint(b)%32))+uint32(_consts[89])))
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	Y = *(*int32)(unsafe.Add(a, uint32(q&e<<(uint(b)%32))+uint32(_consts[91])))
	Z = *(*int32)(unsafe.Add(a, uint32(r&e<<(uint(b)%32))+uint32(_consts[92])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	ab = *(*int32)(unsafe.Add(a, uint32(t&e<<(uint(b)%32))+uint32(_consts[94])))
	ac = *(*int32)(unsafe.Add(a, uint32(u&e<<(uint(b)%32))+uint32(_consts[95])))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	ae = *(*int32)(unsafe.Add(a, uint32(y&e<<(uint(b)%32))+uint32(_consts[97])))
	af = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	ag = *(*int32)(unsafe.Add(a, uint32(w&e<<(uint(b)%32))+uint32(_consts[99])))
	B = V | (W | (X | (Y | (Z | (aa | (ab | (ac | (ad | (ae | (af | ag))))))))))
	j = l1
	C = 0
	n = -16
	for {
		i--
		if i < 0 {
			i = base.StepsOut(m, i)
		}
		c = 28
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))))
		k = C + ah
		D = c - k
		f = int32(int64(int32(uint32(B)>>(uint(D)%32))) | int64(B<<(uint(k)%32)))
		l = 2
		ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(l)%32))&c)+uint32(_consts[101])))
		E = 5
		h = 60
		aj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(E)%32))&h)+uint32(_consts[102])))
		F = 9
		ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(F)%32))&c)+uint32(_consts[103])))
		G = 12
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(G)%32))&h)+uint32(_consts[104])))
		H = 16
		am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(H)%32))&c)+uint32(_consts[105])))
		I = 23
		an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(I)%32))&c)+uint32(_consts[106])))
		J = 19
		ao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(J)%32))&h)+uint32(_consts[107])))
		K = 15
		ap = *(*int32)(unsafe.Add(a, uint32(f&K<<(uint(l)%32))+uint32(_consts[108])))
		*(*int32)(unsafe.Add(a, uint32(j - -64))) = ai | (aj | (ak | (al | (am | (an | ao))))) | ap
		g = int32(int64(A<<(uint(k)%32)) | int64(int32(uint32(A)>>(uint(D)%32))))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(l)%32))&c)+uint32(_consts[109])))
		ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(E)%32))&h)+uint32(_consts[110])))
		as = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(F)%32))&c)+uint32(_consts[111])))
		at = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(G)%32))&h)+uint32(_consts[112])))
		au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(H)%32))&c)+uint32(_consts[113])))
		av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(I)%32))&c)+uint32(_consts[100])))
		aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(J)%32))&h)+uint32(_consts[114])))
		ax = *(*int32)(unsafe.Add(a, uint32(g&K<<(uint(l)%32))+uint32(_consts[115])))
		*(*int32)(unsafe.Add(a, uint32(j))) = aq | (ar | (as | (at | (au | (av | aw))))) | ax
		L = n + 1
		if L != 0 {
			j = j + 4
			C = k
			n = L
			continue
		}
		break
		break
	}
	m.StepsLeft = i
	return
}
func Fn8157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, c, k int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	return k
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[116]))
	if f != 0 {
		goto f
	}
	g = 18818372
	*(*int32)(unsafe.Add(b, _consts[116])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 25
l:
	c = -1
a:
	k = c
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 == 57216 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 25
	goto l
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, f, l, p, b, L, C, N, D, O, E, aA, aB, aC, aD, aE int32
	var aF, aG, F, aH, aI, q, d, aJ, P, Q, R, G, aK, S, aL, T int32
	var U, V, r, s, j, aM, aN, t, aO, W, aP, aQ, H, aR, X, u int32
	var aS, v, aT, Y, aU, I, n, aV, Z, aW, w, J, k, K, aX, aY int32
	var aa, aZ, x, a0, a1, ab, ac, ad, y, i, z, A, B, a2, a3, ae int32
	var o, a4, af, a5, ag, ah, ai, aj, ak, a6, a7, a8, a9, ba, bb, g int32
	var bc, bd, be int32
	h = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	f = l0
	l = l1
	p = l2
	b = l3
	L = h
	C = h
	N = h
	D = h
	O = h
	E = h
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	F = h
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	q = L
	d = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	r = q
	s = C
	j = O
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	t = r
m:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(F == W) != 0 {
		goto n
	}
	H = s
o:
	aR = m.G1
	if aR == 0 {
		o = H
		goto a
	}
	X = t
	u = H
p:
	aS = m.G1
	if aS != 0 {
		goto q
	}
	v = 0
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	w = X
	J = u
	k = v
	K = E
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(F == 1) != 0 {
		goto u
	}
	x = J
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	ab = f
	ac = w
	ad = j
x:
	y = ab
	i = ac
	z = x
	A = k
	B = ad
b:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ae = z
z:
	o = ae
a:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 40
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+36))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aq
	l = az
	p = ar
	b = as
	L = at
	C = av
	N = au
	D = aw
	O = ax
	E = ay
	goto e
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ak
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aj
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 40
	m.StepsLeft = c
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto g
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = aI
	d = l * p
	goto i
j:
	if q != 0 {
		goto B
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q - 1 | Q
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R&8 != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + aK
	S = 0
D:
	if S != 0 {
		o = P
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = P
	U = aL
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = base.B2i32(uint32(d) <= uint32(U-V))
	s = T
	j = V
	goto k
B:
	T = C
	U = q
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = R | 32
	S = -1
	goto D
l:
	if r != 0 {
		X = r
		u = s
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = aN
	goto m
n:
	m.StepsLeft = c - 1
	aP = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, f, d)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		ag = t
		ah = s
		ai = D
		aj = E
		ak = 0
		goto c
	}
	H = aP
	goto o
q:
	v = D
	goto r
s:
	if d == 0 {
		goto F
	}
	Y = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU < Y {
		goto G
	}
	I = f + d
	n = Y
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n+I-1))))
	if aV == 10 {
		goto I
	}
	Z = n - 1
	if d+Z != 0 {
		n = Z
		goto H
	}
	y = f
	i = d
	z = I
	A = 0
	B = j
	goto b
F:
	y = f
	i = d
	z = u
	A = v
	B = j
	goto b
G:
	y = f
	i = d
	z = u
	A = v
	B = j
	goto b
I:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = n
	J = I
	k = n + d
	K = aW
	goto t
u:
	m.StepsLeft = c - 1
	aY = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, b, f, k)
	a = m.M
	c = m.StepsLeft
	aa = 1
	aZ = m.G1
	if aZ == aa {
		ag = w
		ah = J
		ai = k
		aj = K
		ak = aa
		goto c
	}
	x = aY
	goto v
w:
	if uint32(x) < uint32(k) {
		o = x
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = f + k
	ac = 0 - w
	ad = a1
	goto x
y:
	if i != 0 {
		goto J
	}
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + a3
	ae = i + A
	goto z
J:
	base.MemoryCopy(m, B, y, i)
	goto K
A:
	if o != d {
		a5 = base.I32_div_u_s(o, l)
		m.StepsLeft = c
		return a5
	}
	if l != 0 {
		goto L
	}
	af = 0
M:
	m.StepsLeft = c
	return af
L:
	af = p
	goto M
}
