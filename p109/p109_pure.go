package p109

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p99"
	"unsafe"
)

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
	a5 = Fn7457(m, f, c, y)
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
	bb = Fn7460(m, f, c, z)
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
	bf = Fn7459(m, f, c, A)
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
	bl = Fn4585(m, C)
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
	Fn7464(m, B, N, aJ)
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
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bA) <= uint32(x) {
		af = D
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bN = Fn7457(m, G, d, aP)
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
	K = 16878473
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
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = ce
	goto am
an:
	m.StepsLeft = c - 1
	cg = Fn7520(m, aq, K, ao, ap)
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
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	N = cv
	O = cu
	P = i + 16
	goto B
C:
	a0 = 1
	m.StepsLeft = c - 1
	cx = Fn8618(m, O, N, a0, P)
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
	U = 16837609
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
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	az = c4
	goto ax
ay:
	m.StepsLeft = c - 1
	c6 = Fn7520(m, az, U, ax, ay)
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
	dl = *(*int32)(unsafe.Add(a, _consts[3]))
	W = dl
	X = dk
	goto N
O:
	bc = 1
	m.StepsLeft = c - 1
	dn = Fn8618(m, X, W, bc, i)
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
	dv = Fn7460(m, aD, Y, 0)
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
	bC = Fn5894(m, k)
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
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = cv
	goto aq
ar:
	ay = 0
	m.StepsLeft = b - 1
	cx = Fn7545(m, Y, A, X, ay)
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
	aJ = B<<3 + 18072080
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
	cQ = Fn7558(m, c, 16777336, aa)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[4]))
	D = c9
	goto aC
aD:
	aP = 0
	m.StepsLeft = b - 1
	Fn3986(m, D, 16845204, aP)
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
	de = Fn9833(m, p)
	a = m.M
	b = m.StepsLeft
	ag = de
	goto aI
aJ:
	m.StepsLeft = b - 1
	dg = Fn7558(m, E, p, ag)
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
	dx = Fn7558(m, c, 18072068, 4)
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
	dP = Fn7519(m, K)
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
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, br, bs, bt, bu, bv, x, bw, bx, by, bz, bA, s, t, c, aK int32
	var aL, bB, bC, bD, bE, bF, bG, bH, i, bI, I, J, bJ, bK, al, am int32
	var aM, aN, y, K, g, an, bL, bM, aO, bN, bO, aP, f, bP, L, N int32
	var bQ, aQ, z, bR, bS, aR, aS, ao, ap, bT, bU, aT, bV, aU, e, d int32
	var bW, bX, O, P, aV, aW, bY, bZ, b0, Q, b1, b2, b3, b4, b5, R int32
	var b6, b7, b8, b9, q, u, A, aX, ca, cb, cc, cd, ce, cf, cg, aq int32
	var ch, v, ci, cj, aY, aZ, a0, S, T, ck, ar, a1, cl, a2, cm, cn int32
	var co, a3, cp, a4, U, V, cq, cr, as, cs, a5, ct, cu, a6, a7, a8 int32
	var a9, cv, cw, cx, cy, cz, cA, W, cB, cC, cD, ba, cE, h, cF, cG int32
	var cH, cI, cJ, X, cK, cL, cM, cN, cO, cP, cQ, bb, cR, cS, Y, at int32
	var cT, cU, cV, cW, cX, cY, cZ, au, c0, bc, c1, c2, av, c3, bd, c4 int32
	var c5, be, bf, c6, c7, c8, c9, da, db, bg, dc, dd, de, df, dg, dh int32
	var di, bh, r, B, dj, aw, C, Z, aa, ab, ac, dk, bi, dl, dm, D int32
	var E, w, F, G, dn, do, dp, bj, ax, ay, az, aA, dq, dr, ad, ds int32
	var dt, du, aB, ae, af, ag, ah, dv, dw, ai, dx, dy, dz, aC, aD, aE int32
	var aF, aG, dA, bk, dB, dC, dD, dE, dF, bl, dG, dH, aj, aH, dI, dJ int32
	var dK, dL, dM, dN, dO, aI, dP, bm, dQ, dR, aJ, dS, bn, dT, dU, bo int32
	var bp, dV, dW, dX, dY, dZ, d0, bq, d1, d2, d3, d4, d5, j, k, l int32
	var n, o, p, d6, d7, d8, d9, ea, eb, H, ec, ed, ee int32
	ak = 0
	br = m.G1
	if br == 2 {
		goto m
	}
	s = l0
	t = l1
	c = l2
	aK = ak
	aL = ak
n:
	bB = m.G1
	if bB == 2 {
		goto o
	}
	i = ak
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	I = aK
	J = aL
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	y = s
	K = t
	g = I
	an = J
t:
	bL = m.G1
	if bL|K == 0 {
		f = y >> 1
		goto u
	}
	bM = m.G1
	aO = 0
	if base.B2i32(bM == aO)|base.B2i32(i == aO) != 0 {
		goto v
	}
	aP = an
w:
	f = aP
u:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	L = y
	N = K
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	ao = L
	ap = N
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	aU = ao
C:
	e = aU
	d = ap
b:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto D
	}
	if c == 0 {
		D = e
		E = d
		w = c
		F = g
		G = f
		goto c
	}
	if c&3 != 0 {
		D = e
		E = d
		w = c
		F = g
		G = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		D = e
		E = d
		w = c
		F = O
		G = f
		goto c
	}
	P = O
	aV = base.B2i32(O&16415 != 16389)
E:
	if aV != 0 {
		goto F
	}
	aW = 1
G:
	if aW != 0 {
		goto H
	}
I:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	h = P
K:
	cF = m.G1
	if cF == 0 {
		goto L
	}
M:
	cJ = m.G1
	if cJ == 0 {
		goto N
	}
O:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	dg = m.G1
	if dg == 0 {
		goto R
	}
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bh = e
U:
	r = bh
	B = c
d:
	dj = m.G1
	if dj == 0 {
		goto V
	}
	C = r
	Z = d
	aa = B
	ab = h
	ac = f
f:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	dm = m.G1
	if dm == 0 {
		goto Y
	}
	D = C
	E = Z
	w = aa
	F = ab
	G = ac
c:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bj = D
	ax = E
	ay = w
	az = F
	aA = G
ac:
	dq = m.G1
	if dq == 0 {
		goto ad
	}
	ad = bj
ae:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 7) != 0 {
		goto af
	}
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aB = ad
	ae = ax
	af = ay
	ag = az
	ah = aA
g:
	dv = m.G1
	if dv == 0 {
		goto ai
	}
	ai = aB
aj:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(i == 8) != 0 {
		goto ak
	}
al:
	dz = m.G1
	if dz == 0 {
		goto am
	}
	aC = ai
	aD = ae
	aE = af
	aF = ag
	aG = ah
h:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 9) != 0 {
		goto an
	}
ao:
	d5 = m.G1
	if d5 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	by = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s = bw
	t = bA
	c = bx
	aK = by
	aL = bz
	goto n
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = p
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
o:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto p
q:
	I = base.B2i32(s <= 0)
	J = 1
	goto r
s:
	if I != 0 {
		C = s
		Z = t
		aa = c
		ab = I
		ac = J
		goto f
	}
	if s != 1 {
		goto aq
	}
	al = 2
	am = J
ar:
	aM = base.B2i32(am == 0)
	if am == 0 {
		C = s
		Z = t
		aa = c
		ab = al
		ac = aM
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	y = aN
	K = base.B2i32(aN&1 == 0)
	g = al
	an = aM
	goto t
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	al = bK
	am = base.B2i32(s == 2)
	goto ar
v:
	m.StepsLeft = b - 1
	bN = Fn5894(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = y
		k = K
		l = c
		n = g
		o = an
		p = 0
		goto a
	}
	aP = bN
	goto w
x:
	L = 0
	N = base.B2i32(g == 2)
	goto y
z:
	if N != 0 {
		e = L
		d = N
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	z = base.B2i32(g == aQ)
	if g == aQ {
		e = L
		d = z
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	if bR == g {
		goto as
	}
	bS = *(*int32)(unsafe.Add(a, _consts[7]))
	if bS == g {
		goto at
	}
	aR = 0
	aS = base.B2i32(g&1 == aR)
	if aS == aR {
		goto au
	}
	ao = aS
	ap = z
	goto A
as:
	e = 1
	d = z
	goto b
at:
	e = 2
	d = z
	goto b
au:
	e = g >> 1
	d = z
	goto b
B:
	m.StepsLeft = b - 1
	bU = Fn5894(m, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bV = m.G1
	if bV == aT {
		j = ao
		k = ap
		l = c
		n = g
		o = f
		p = aT
		goto a
	}
	aU = bU
	goto C
D:
	P = g
	aV = d
	goto E
F:
	aW = bW
	goto G
H:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 2) != 0 {
		goto av
	}
aw:
	goto I
av:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = e
		k = d
		l = c
		n = P
		o = f
		p = 2
		goto a
	}
	goto aw
J:
	Q = 0
	b1 = m.G1
	if b1 == 2 {
		goto ax
	}
	q = c
	u = 17315980
	A = Q
	aX = Q
ay:
	ca = m.G1
	if ca == 2 {
		goto az
	}
	aq = Q
aA:
	ch = m.G1
	if ch != 0 {
		goto aB
	}
	v = base.B2i32(q == 0)
aC:
	ci = m.G1
	if ci == 0 {
		goto aD
	}
	a0 = Q
	S = A
	T = v
aE:
	ck = m.G1
	if ck == 0 {
		goto aF
	}
aG:
	cl = m.G1
	a2 = 0
	if base.B2i32(cl == a2)|base.B2i32(aq == a2) != 0 {
		goto aH
	}
aI:
	cn = m.G1
	if cn == 0 {
		goto aJ
	}
aK:
	co = m.G1
	if co == 0 {
		goto aL
	}
	U = S
	V = T
e:
	cq = m.G1
	if cq == 0 {
		goto aM
	}
	as = u
aN:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(aq == 1) != 0 {
		goto aO
	}
aP:
	cu = m.G1
	if cu == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cE = m.G1
	if cE == 1 {
		j = e
		k = d
		l = c
		n = P
		o = f
		p = 3
		goto a
	}
	h = ba
	goto K
ax:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = b6
	u = b7
	A = b9
	aX = b8
	goto ay
j:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a9
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a7
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	ba = 0
	goto i
az:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aq = cg
	goto aA
aB:
	v = aX
	goto aC
aD:
	if v != 0 {
		U = A
		V = v
		goto e
	}
	if q&3 != 0 {
		U = A
		V = v
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cj&31 != 12 {
		U = A
		V = v
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aZ = aY & -2
	a0 = aZ
	S = aY
	T = aZ
	goto aE
aF:
	ar = a0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == ar {
		goto aK
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	if a1 != 0 {
		ar = a1
		goto aR
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4012(m, T, u)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		a6 = u
		a7 = S
		a8 = T
		a9 = 0
		goto j
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	a3 = q + 20
	if S&1 != 0 {
		goto aS
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cp
aT:
	ba = a4
	goto i
aS:
	a4 = a3
	goto aT
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	as = cr
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4013(m, q, as)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	ct = m.G1
	if ct == a5 {
		a6 = as
		a7 = U
		a8 = V
		a9 = a5
		goto j
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if h == 0 {
		bj = e
		ax = d
		ay = c
		az = h
		aA = f
		goto ac
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cG&3 == 0 {
		aB = e
		ae = d
		af = c
		ag = h
		ah = f
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+16)))
	if cI&3 == 0 {
		aB = e
		ae = d
		af = c
		ag = h
		ah = f
		goto g
	}
	goto M
N:
	switch e {
	case 0:
		r = e
		B = c
		goto d
	case 1:
		goto S
	case 2:
		goto aU
	default:
	}
	goto O
aU:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X == 2 {
		r = 0
		B = X
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = cK
	B = X
	goto d
P:
	cM = m.G1
	if cM == 2 {
		goto aV
	}
	Y = 28
	at = 16889555
aW:
	cT = m.G1
	if cT == 2 {
		goto aX
	}
	au = 0
aY:
	c0 = m.G1
	bc = 0
	if base.B2i32(c0 == bc)|base.B2i32(au == bc) != 0 {
		goto aZ
	}
	av = Y
a0:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(au == 1) != 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
a4:
	df = m.G1
	if df == 1 {
		j = e
		k = d
		l = c
		n = h
		o = f
		p = 4
		goto a
	}
	goto Q
aV:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	cS = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Y = cR
	at = cS
	goto aW
k:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bf
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto a4
aX:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	au = cZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	c1 = Fn4085(m, Y, at)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		be = Y
		bf = 0
		goto k
	}
	av = c1
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4115(m, av)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c4 = m.G1
	if c4 == bd {
		be = av
		bf = bd
		goto k
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	di = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = di
	goto U
V:
	if r^2147483647 < f {
		aC = r
		aD = d
		aE = B
		aF = h
		aG = f
		goto h
	}
	aw = r + f
	if aw < 0 {
		aC = r
		aD = d
		aE = aw
		aF = h
		aG = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	m.StepsLeft = b
	return 1
W:
	bi = 1
	m.StepsLeft = b - 1
	Fn8594(m, C, bi, 2)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bi {
		j = C
		k = Z
		l = aa
		n = ab
		o = ac
		p = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn4096(m, w)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = D
		k = E
		l = w
		n = F
		o = G
		p = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dr = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = dr
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3986(m, ad, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ad
		k = ax
		l = ay
		n = az
		o = aA
		p = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dw = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = dw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3986(m, ai, 16848303, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = ai
		k = ae
		l = af
		n = ag
		o = ah
		p = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bk = 0
	dB = m.G1
	if dB == 2 {
		goto a5
	}
	aj = 28
	aH = bk
a6:
	dI = m.G1
	if dI == 2 {
		goto a7
	}
	aI = bk
a8:
	dP = m.G1
	bm = 0
	if base.B2i32(dP == bm)|base.B2i32(aI == bm) != 0 {
		goto a9
	}
	aJ = aj
ba:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(aI == 1) != 0 {
		goto bb
	}
bc:
	dU = m.G1
	if dU == 0 {
		goto bd
	}
be:
	d4 = m.G1
	if d4 == 1 {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = 9
		goto a
	}
	goto ao
a5:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	dH = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aj = dG
	aH = dH
	goto a6
l:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bp
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aH
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	goto be
a7:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aI = dO
	goto a8
a9:
	m.StepsLeft = b - 1
	dQ = Fn4085(m, aj, aH)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bo = aj
		bp = 0
		goto l
	}
	aJ = dQ
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4115(m, aJ)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dT = m.G1
	if dT == bn {
		bo = aJ
		bp = bn
		goto l
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1123(m *base.Module, l0 int32) int32 {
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
	dm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	do = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	o = dl
	aB = dq
	aC = do
	bz = dm
	aD = dn
	p = dp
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
	w = 17316044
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
	Fn4012(m, Z, w)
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
	Fn4013(m, r, aG)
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
		H = 18723716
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
	bR = 18725212
a0:
	H = bR
	goto b
aY:
	H = 18723712
	goto b
aX:
	H = 18723708
	goto b
aZ:
	bR = 18723644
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
	aK = 16940457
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
	eD = Fn7551(m, 120)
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
	Fn7438(m, y, aQ, aK, ah)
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
		K = 18723716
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
	b7 = 18725212
bo:
	K = b7
	goto c
bm:
	K = 18723712
	goto c
bl:
	K = 18723708
	goto c
bn:
	b7 = 18723644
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
	aT = 16939895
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
	fl = Fn7551(m, 120)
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
	Fn7438(m, B, aZ, aT, al)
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
	fG = Fn1129(m, g)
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
		O = 18723716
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
	cn = 18725212
bS:
	O = cn
	goto d
bQ:
	O = 18723712
	goto d
bP:
	O = 18723708
	goto d
bR:
	cn = 18723644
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
	a4 = 16940714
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
	f6 = Fn7551(m, 120)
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
	Fn7438(m, C, ba, a4, aq)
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
	as = 16956521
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
	gJ = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = gJ
	goto ce
cf:
	cI = 0
	m.StepsLeft = b - 1
	gL = Fn7545(m, bg, as, bf, cI)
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
	hg = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = hg
	goto co
cp:
	cO = 0
	m.StepsLeft = b - 1
	hi = Fn7545(m, bn, au, bm, cO)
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
	hC = Fn7558(m, t, D, S)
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
	hF = Fn7654(m, t)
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
	hI = Fn1129(m, d)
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
		T = 18723716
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
	cW = 18725212
cC:
	T = cW
	goto e
cA:
	T = 18723712
	goto e
cz:
	T = 18723708
	goto e
cB:
	cW = 18723644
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
	bs = 16940737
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
	h8 = Fn7551(m, 120)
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
	Fn7438(m, E, by, bs, az)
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
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bu, bv, bw, bx, by, u, bz, bA, bB, bC, bD, bE, bF, e, f int32
	var Y, y, aw, ax, z, bG, bH, bI, bJ, bK, bL, bM, j, bN, bO, ay int32
	var bP, K, k, bQ, az, bR, bS, bT, bU, bV, aA, bW, bX, L, Z, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aB, b6, b7, aC, b8, b9, ca, cb, cc int32
	var cd, ce, aD, cf, cg, ch, aE, ci, aa, cj, aF, l, A, ck, cl, aG int32
	var aH, ab, g, h, cm, N, ac, ad, cn, aI, co, cp, O, cq, aJ, P int32
	var cr, aK, Q, d, cs, ae, ct, cu, cv, cw, cx, aL, cy, cz, R, aM int32
	var cA, cB, cC, cD, cE, cF, cG, aN, cH, aO, v, aP, cI, cJ, cK, aQ int32
	var cL, cM, af, cN, aR, cO, cP, cQ, cR, cS, cT, cU, aS, cV, cW, cX int32
	var aT, cY, aU, cZ, ag, aV, c0, c, F, i, c1, aW, c2, c3, c4, c5 int32
	var c6, c7, c8, S, c9, aX, da, aY, db, dc, aZ, dd, de, a0, G, df int32
	var B, dg, T, dh, ah, di, a1, dj, a2, a3, a4, a5, a6, ai, aj, ak int32
	var dk, a7, a8, al, am, an, ao, a9, dl, ap, aq, ar, as, dm, ba, dn int32
	var do, dp, dq, dr, bb, ds, dt, U, bc, du, dv, dw, dx, dy, dz, dA int32
	var bd, dB, dC, V, dD, be, at, dE, dF, C, dG, bf, dH, bg, dI, dJ int32
	var dK, dL, dM, dN, bh, dO, dP, dQ, bi, dR, bj, bk, bl, bm, bn, au int32
	var dS, D, W, E, H, I, J, dT, dU, X, dV, dW, dX, bo, bp, bq int32
	var br, bs, bt, dY, dZ, av, d0, d1, d2, n, o, p, q, r, s, t int32
	var d3, d4, d5, d6, d7, d8, w, d9, ea, eb int32
	x = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = l0
	f = l1
	Y = x
	y = x
	aw = x
	ax = x
	z = x
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	j = x
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aw
	k = ax
m:
	bQ = m.G1
	az = 0
	if base.B2i32(bQ == az)|base.B2i32(j == az) != 0 {
		goto n
	}
	aa = K
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	l = Y
	A = aa
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	ab = y
	g = A
	h = z
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	ad = ab
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	O = ad
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	Q = e
	d = l
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aU = Q
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	c = aU
	F = f
	i = O
E:
	c1 = m.G1
	if F != 0 {
		goto F
	}
	aW = 1
G:
	if aW != 0 {
		goto H
	}
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	S = F
K:
	c9 = m.G1
	if S != 0 {
		goto L
	}
	aX = 1
M:
	if aX != 0 {
		goto N
	}
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	a2 = S
	a3 = i
	a4 = g
	a5 = h
Q:
	a6 = a2
	ai = a3
	aj = a4
	ak = a5
R:
	dk = m.G1
	if dk == 0 {
		goto S
	}
	a8 = a6
T:
	al = a8
	am = ai
	an = aj
	ao = ak
U:
	a9 = 1
	dl = m.G1
	if dl == 0 {
		bk = al
		bl = am
		bm = an
		bn = ao
		au = c<<(uint(a9)%32) | a9
		goto V
	}
	ap = al
	aq = am
	ar = an
	as = ao
W:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
	bj = c
Y:
	bk = ap
	bl = aq
	bm = ar
	bn = as
	au = bj
V:
	dS = m.G1
	if dS == 0 {
		goto Z
	}
	D = au
	W = bk
	E = d
	H = bl
	I = bm
	J = bn
b:
	dT = m.G1
	if dT == 0 {
		goto aa
	}
	X = W
ab:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	dX = m.G1
	if dX == 0 {
		goto ae
	}
	bo = D
	bp = X
	bq = E
	br = H
	bs = I
	bt = J
af:
	dY = m.G1
	if dY == 0 {
		goto ag
	}
	av = bo
ah:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(j == 7) != 0 {
		goto ai
	}
aj:
	d2 = m.G1
	if d2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bz
	f = bF
	Y = bA
	y = bB
	aw = bC
	ax = bD
	z = bE
	goto i
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = t
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 28
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	j = bM
	goto k
l:
	bO = m.G0
	ay = bO - 16
	m.G0 = ay
	bP = *(*int32)(unsafe.Add(a, _consts[9]))
	K = bP
	k = ay
	goto m
n:
	bR = m.G1
	if bR == 2 {
		goto al
	}
	L = e
	Z = K
am:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto an
	}
	aB = 0
ao:
	if base.B2i32(bY == 0)|base.B2i32(aB == 0) != 0 {
		goto ap
	}
	aC = L
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		n = e
		o = f
		p = Y
		q = y
		r = K
		s = z
		t = 0
		goto a
	}
	aa = aE
	goto o
al:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	L = bW
	Z = bX
	goto am
as:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Z
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aE = 0
	goto c
an:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aB = b5
	goto ao
ap:
	m.StepsLeft = b - 1
	b6 = Fn8478(m, L, Z, 2)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto as
	}
	aC = b6
	goto aq
ar:
	aE = aC
	goto c
p:
	if aa&-3 != 0 {
		goto at
	}
	aF = 17923492
au:
	l = aF
	A = base.B2i32(e == 0)
	goto q
at:
	aF = 17923428
	goto au
r:
	if A != 0 {
		D = e
		W = f
		E = l
		H = y
		I = A
		J = z
		goto b
	}
	if e&3 != 0 {
		D = e
		W = f
		E = l
		H = y
		I = A
		J = z
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if cl&31 != 12 {
		D = e
		W = f
		E = l
		H = y
		I = A
		J = z
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aH = aG & -2
	ab = aH
	g = aH
	h = aG
	goto s
t:
	N = ab
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == N {
		O = N
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if ac != 0 {
		N = ac
		goto av
	}
	ad = ac
	goto u
v:
	m.StepsLeft = b - 1
	Fn4012(m, g, l)
	a = m.M
	b = m.StepsLeft
	aI = 1
	co = m.G1
	if co == aI {
		n = e
		o = f
		p = l
		q = ad
		r = g
		s = h
		t = aI
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = e + 20
	if h&1 == 0 {
		goto aw
	}
	aK = aJ
ax:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	Q = k + 4
	d = aK
	goto A
aw:
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cr = base.B2i32(P == 0)
	if P == 0 {
		bo = cr
		bp = f
		bq = P
		br = O
		bs = g
		bt = h
		goto af
	}
	aK = P
	goto ax
B:
	ae = 0
	ct = m.G1
	if ct == 2 {
		goto ay
	}
	R = Q
	aM = ae
az:
	cA = m.G1
	if cA == 2 {
		goto aA
	}
	aN = ae
aB:
	cH = m.G1
	if cH == 0 {
		goto aC
	}
	v = aM
	aP = ae
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
aF:
	cK = m.G1
	aQ = 0
	if base.B2i32(cK == aQ)|base.B2i32(aN == aQ) != 0 {
		goto aG
	}
	af = v
aH:
	cN = m.G1
	if cN == 0 {
		goto aI
	}
aJ:
	aR = af
aK:
	cO = m.G1
	if cO == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		n = Q
		o = f
		p = d
		q = O
		r = g
		s = h
		t = 2
		goto a
	}
	aU = aT
	goto C
ay:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	R = cy
	aM = cz
	goto az
aM:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = R
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = v
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aT = 0
	goto d
aA:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aN = cG
	goto aB
aC:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	v = aO
	aP = base.B2i32(aO == 0)
	goto aD
aE:
	if aP != 0 {
		goto e
	}
	if v&3 != 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cJ&31 == 5 {
		aR = v
		goto aK
	}
e:
	goto aF
aG:
	m.StepsLeft = b - 1
	cL = Fn6087(m, v, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aM
	}
	af = cL
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(R))) = af
	goto aJ
aL:
	aT = aR
	goto d
D:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c = aV
	F = base.B2i32(uint32(aV) <= uint32(c0))
	i = ag
	goto E
F:
	aW = c1
	goto G
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 3) != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		a6 = F
		ai = i
		aj = g
		ak = h
		goto R
	}
	goto I
aN:
	m.StepsLeft = b - 1
	Fn1419(m, d, i)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		n = c
		o = F
		p = d
		q = i
		r = g
		s = h
		t = 3
		goto a
	}
	goto aO
J:
	c6 = base.B2i32(c == 0)
	if c == 0 {
		al = c6
		am = i
		an = g
		ao = h
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = base.B2i32(uint32(c) <= uint32(c7-c8))
	goto K
L:
	aX = c9
	goto M
N:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 4) != 0 {
		goto aP
	}
aQ:
	goto O
aP:
	aY = 1
	m.StepsLeft = b - 1
	Fn1421(m, d, 0, c, aY)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aY {
		n = c
		o = S
		p = d
		q = i
		r = g
		s = h
		t = 4
		goto a
	}
	goto aQ
P:
	aZ = i + 16
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dd&32 != 0 {
		goto aR
	}
	a0 = aZ
aS:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	df = base.B2i32(uint32(G) < uint32(c))
	if uint32(G) < uint32(c) {
		goto aT
	}
	B = c
aU:
	if B != 0 {
		goto aV
	}
aW:
	if uint32(c) <= uint32(G) {
		ah = G
		goto f
	}
	T = c - B
	if T == 0 {
		ah = T
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, B+dh, int32(0), T)
	ah = T
f:
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = di + c
	a1 = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a1
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dj
	a3 = ah
	a4 = df
	a5 = B
	goto Q
aR:
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = de
	goto aS
aT:
	B = G
	goto aU
aV:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, dg, a0, B)
	goto aW
S:
	a7 = base.B2i32(1073741823 < uint32(c))
	if 1073741823 < uint32(c) {
		ap = a7
		aq = ai
		ar = aj
		as = ak
		goto W
	}
	a8 = a7
	goto T
X:
	ba = 0
	dn = m.G1
	if dn == 2 {
		goto aX
	}
	U = c
	bc = ba
aY:
	du = m.G1
	if du == 2 {
		goto aZ
	}
	bd = ba
a0:
	dB = m.G1
	if dB == 0 {
		goto a1
	}
	V = bc
a2:
	dD = m.G1
	be = 0
	if base.B2i32(dD == be)|base.B2i32(bd == be) != 0 {
		goto a3
	}
	C = V
a4:
	dG = m.G1
	if dG == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		n = c
		o = ap
		p = d
		q = aq
		r = ar
		s = as
		t = 5
		goto a
	}
	bj = bi
	goto Y
aX:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bb)))
	dt = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	U = ds
	bc = dt
	goto aY
a6:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = U
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = V
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bi = 0
	goto g
aZ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bd = dA
	goto a0
a1:
	dC = *(*int32)(unsafe.Add(a, _consts[10]))
	V = dC
	goto a2
a3:
	at = 1
	m.StepsLeft = b - 1
	dE = Fn3245(m, V, at, at)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == at {
		goto a6
	}
	C = dE
	goto a4
a5:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if bf&16384 != 0 {
		goto a7
	}
	dH = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = U
	bg = 1
a8:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bg
	bi = C
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(C))) = bf&-16744449 | 32768
	bg = U
	goto a8
Z:
	m.G0 = k + 16
	m.StepsLeft = b
	return au
aa:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	X = dU
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4013(m, D, X)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		n = D
		o = X
		p = E
		q = H
		r = I
		s = J
		t = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dZ = *(*int32)(unsafe.Add(a, _consts[4]))
	av = dZ
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3986(m, av, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		n = av
		o = bp
		p = bq
		q = br
		r = bs
		s = bt
		t = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1790(m *base.Module, l0 int32) int32 {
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
		bd = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bg = Fn1661(m)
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
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	A = base.B2i32(bk == 0)
	goto v
w:
	if A != 0 {
		as = z
		at = A
		W = q
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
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
	br = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(br) <= 39 {
		goto ak
	}
al:
	aS = *(*int64)(unsafe.Add(a, _consts[16]))
	if aS <= 0 {
		goto d
	}
	aT = base.I64_extend_i32_s(s)
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[17])))
	if aS-aT <= aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
d:
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	C = 0
	D = bs
	goto B
ak:
	*(*int32)(unsafe.Add(a, _consts[15])) = 40
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[18])) = 1
	aV = *(*int64)(unsafe.Add(a, _consts[19]))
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
	by = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bD = 18697960
	bE = *(*int32)(unsafe.Add(a, _consts[17]))
	V = U + bE
	*(*int32)(unsafe.Add(a, _consts[17])) = V
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(bF) < uint32(V) {
		goto an
	}
ao:
	bG = 18697996
	bH = *(*int32)(unsafe.Add(a, _consts[22]))
	o = bH + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = o
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = base.B2i32(uint32(o) <= uint32(aq))
	if uint32(o) <= uint32(aq) {
		d = g
		X = o
		Y = ar
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = o
	d = g
	X = o
	Y = ar
	goto e
an:
	*(*int32)(unsafe.Add(a, _consts[21])) = V
	goto ao
K:
	bJ = *(*int32)(unsafe.Add(a, _consts[13]))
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
	cd = Fn1719(m, c, N, aF)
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
	cq = Fn1792(m, c)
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
	Fn1780(m, d)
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
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	ac = 16792154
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
	ac = 16792109
	goto ak
p:
	ae = 0
	m.StepsLeft = b - 1
	Fn1651(m, 21, v, ae)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96745
	*(*int32)(unsafe.Add(a, uint32(c))) = 16871287
	goto s
t:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96749
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16871287
	o = 21
	p = c + 48
	goto z
A:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, p)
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
	Fn1725(m, d, 21)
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
	Fn1651(m, 21, 16912789, H)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96753
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16871287
	I = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, I)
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
	Fn1725(m, d, 25)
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
	Fn1723(m, s)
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
func Fn1871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, aG, aH, aI, aJ, N, aK, aL, aM, O, P, c, aN, aO, aP, aQ int32
	var aR, aS, aT, f, aU, aV, d, e, aW, Q, aX, aY, n, o, R, aZ int32
	var an, ao, a0, a1, S, ap, T, a2, U, a3, a4, p, q, V, a5, aq int32
	var a6, a7, W, ar, X, a8, Y, a9, ba, r, s, Z, bb, bc, bd, aa int32
	var as, t, be, bf, bg, u, v, bh, bi, bj, ab, at, w, bk, bl, bm int32
	var x, y, bn, bo, bp, ac, au, ad, bq, av, br, aw, z, ax, l, bs int32
	var bt, k, bu, bv, bw, ay, bx, ae, az, A, by, bz, bA, B, C, bB int32
	var bC, bD, af, aA, D, bE, bF, bG, E, F, bH, bI, bJ, ag, aB, G int32
	var bK, bL, bM, H, I, bN, bO, bP, ah, aC, J, bQ, bR, bS, K, L int32
	var bT, bU, bV, ai, aD, aj, bW, aE, bX, ak, al, bY, bZ, g, h, i int32
	var j, b0, b1, b2, b3, b4, b5, am, b6, b7, b8 int32
	aF = m.G1
	if aF == 2 {
		goto c
	}
	O = l0
	P = l1
	c = l2
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	f = 0
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	d = O
	e = P
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	n = d
	o = e
	R = c
j:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(f == an) != 0 {
		goto k
	}
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	S = n
	ap = o
	T = R
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	p = S
	q = ap
	V = T
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	W = p
	ar = q
	X = V
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	r = W
	s = ar
	Z = X
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	aa = r
	as = s
	t = Z
z:
	be = m.G1
	if be == 0 {
		goto A
	}
	u = aa
	v = as
B:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	ab = u
	at = v
	w = t
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	x = ab
	y = at
H:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	ac = x
	au = y
	ad = w
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	aw = au
	z = ad
N:
	ax = ac
	l = aw
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto P
	}
	k = ax
Q:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
	ay = l
U:
	bx = m.G1
	if bx == 0 {
		goto b
	}
	ae = k
	az = ay
	A = z
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	B = ae
	C = az
X:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	af = B
	aA = C
	D = A
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	E = af
	F = aA
ad:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
af:
	bJ = m.G1
	if bJ == 0 {
		goto ag
	}
	ag = E
	aB = F
	G = D
ah:
	bK = m.G1
	if bK == 0 {
		goto ai
	}
	H = ag
	I = aB
aj:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	ah = H
	aC = I
	J = G
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	K = ah
	L = aC
ap:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	bV = m.G1
	if bV == 0 {
		goto as
	}
	ai = K
	aD = L
	aj = J
at:
	bW = m.G1
	if bW == 0 {
		goto au
	}
	ak = ai
	al = aD
av:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
b:
	m.StepsLeft = b
	return
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = aK
	P = aL
	c = aM
	goto d
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = j
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = i
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	m.StepsLeft = b
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	f = aT
	goto f
g:
	aV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = aV
	e = P - 206
	goto h
i:
	switch e {
	case 0, 35, 36, 48, 50:
	default:
		goto b
	case 12, 13, 42, 44, 64, 75, 77, 80, 87, 91, 108:
		S = d
		ap = e
		T = c
		goto n
	case 17, 27, 28, 40, 43, 45, 49, 51, 58, 65, 74, 76, 107:
		W = d
		ar = e
		X = c
		goto t
	case 34, 41, 53, 54, 59:
		aa = d
		as = e
		t = c
		goto z
	case 37:
		ab = d
		at = e
		w = c
		goto F
	case 47, 103:
		ac = d
		au = e
		ad = c
		goto L
	case 60, 67:
		ae = d
		az = e
		A = c
		goto V
	case 70, 104, 105, 106, 109:
		af = d
		aA = e
		D = c
		goto ab
	case 83, 88:
		ag = d
		aB = e
		G = c
		goto ah
	case 85:
		ah = d
		aC = e
		J = c
		goto an
	case 111, 112, 113:
		ai = d
		aD = e
		aj = c
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = base.B2i32(Q == 0)
	if Q == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	n = aY
	o = Q
	R = aX
	goto j
k:
	ao = 1
	m.StepsLeft = b - 1
	Fn2113(m, n, o, ao)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == ao {
		g = n
		h = o
		i = R
		j = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = base.B2i32(U == 0)
	if U == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	p = a4
	q = U
	V = a3
	goto p
q:
	m.StepsLeft = b - 1
	Fn1657(m, p, q)
	a = m.M
	b = m.StepsLeft
	aq = 1
	a6 = m.G1
	if a6 == aq {
		g = p
		h = q
		i = V
		j = aq
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a9 = base.B2i32(Y == 0)
	if Y == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	r = ba
	s = Y
	Z = a9
	goto v
w:
	m.StepsLeft = b - 1
	Fn1857(m, r, s)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = r
		h = s
		i = Z
		j = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return
A:
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = bg
	v = bf
	goto B
C:
	m.StepsLeft = b - 1
	Fn2112(m, u, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = u
		h = v
		i = t
		j = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return
G:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = bm
	y = bl
	goto H
I:
	m.StepsLeft = b - 1
	Fn2116(m, x, y)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = x
		h = y
		i = w
		j = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return
M:
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if av == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	aw = av
	z = br
	goto N
P:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+36))
	k = bt
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2114(m, z, l)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = k
		h = l
		i = z
		j = 5
		goto a
	}
	goto S
T:
	if k != 0 {
		ax = k
		l = k
		goto O
	}
	ay = k
	goto U
W:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = bA
	C = bz
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1658(m, B, C)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		g = B
		h = C
		i = A
		j = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	E = bG
	F = bF
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2114(m, E, F)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = E
		h = F
		i = D
		j = 7
		goto a
	}
	goto af
ag:
	m.StepsLeft = b
	return
ai:
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	H = bM
	I = bL
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1655(m, H, I)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = H
		h = I
		i = G
		j = 8
		goto a
	}
	goto al
am:
	m.StepsLeft = b
	return
ao:
	bR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	K = bS
	L = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1658(m, K, L)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = K
		h = L
		i = J
		j = 9
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return
au:
	aE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aE == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = bX
	al = aE
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1657(m, ak, al)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		g = ak
		h = al
		i = aj
		j = 10
		goto a
	}
	goto b
	goto b
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bH, bI, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, h, W, z, A, at, au, av, aw int32
	var X, ax, ay, az, aA, aB, aC, aD, aE, b3, b4, b5, b6, b7, b8, b9 int32
	var Y, ca, cb, aF, Z, g, cc, aa, cd, aG, aH, ce, aI, aJ, aK, aL int32
	var aM, aN, ab, B, C, D, ac, n, aO, aP, f, s, j, t, E, F int32
	var cf, cg, aQ, k, G, ch, ci, aR, aS, cj, ck, H, ad, i, o, cl int32
	var p, q, I, cm, aT, cn, aU, aV, aW, u, aX, co, aY, aZ, a0, a1 int32
	var v, w, J, a2, a3, cp, cq, a4, K, x, cr, a5, cs, ct, ae, cu int32
	var a6, a7, a8, af, a9, ba, bb, cv, bc, ag, ah, y, ai, aj, cw, bd int32
	var be, cx, bf, bg, bh, ak, al, am, an, ao, cy, bi, ap, L, r, N int32
	var l, O, P, Q, cz, R, bj, bk, bl, cA, cB, bm, bn, bo, bp, S int32
	var T, aq, bq, cC, cD, br, U, V, cE, cF, bs, cG, bt, cH, bu, bv int32
	var cI, ar, cJ, bw, as, cK, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var cL, cM, cN, cO, cP, cQ, d, cR, cS, cT int32
	e = 0
	bH = m.G1
	if bH == 2 {
		goto g
	}
	h = l0
	W = l1
	z = l2
	A = l3
	at = e
	au = e
	av = e
	aw = e
	X = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	Y = e
j:
	ca = m.G1
	if ca == 0 {
		goto k
	}
	Z = at
	g = aw
l:
	cc = m.G1
	if cc == 0 {
		goto m
	}
	aK = z
	aL = Z
	aM = au
	aN = X
	ab = aA
	B = aB
	C = aC
	D = aD
	ac = aE
n:
	n = W
	aO = aK
	aP = aL
	f = aM
	s = av
	j = aN
	t = ax
	E = ay
	F = az
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto p
	}
	k = aO
	G = aP
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
	H = k
	ad = G
	i = E
	o = F
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	aY = H
	aZ = ad
	a0 = s
	a1 = t
u:
	v = aY
	w = aZ
	J = f
	a2 = a0
	a3 = a1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp == 0 {
		goto w
	}
	K = a2
	x = a3
x:
	cr = m.G1
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(Y == a5) != 0 {
		goto y
	}
	ae = K
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	a9 = v
	ba = w
	bb = J
B:
	cv = m.G1
	if cv != 0 {
		goto C
	}
	bc = 0
D:
	ag = a9
	ah = ba
	y = bc
	ai = ae
	aj = x
a:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	bf = ag
	bg = ah
	bh = y
F:
	ak = bf
	al = bg
	am = bh
	an = ai
	ao = aj
b:
	cy = m.G1
	if cy != 0 {
		goto G
	}
	bi = j + 1
H:
	ap = ak
	L = al
	r = am
	N = an
	l = bi
	O = ao
	P = i
	Q = o
c:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	bk = n
	bl = ap
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	bm = bk
	bn = bl
	bo = L
L:
	bp = bm
	S = bn
	T = bo
	aq = r
	bq = N
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto N
	}
	U = bp
	V = bq
O:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(Y == 1) != 0 {
		goto P
	}
	bt = U
Q:
	cH = m.G1
	if cH == 0 {
		goto R
	}
S:
	cI = m.G1
	if cI == 0 {
		as = l
		goto d
	}
	ar = l
e:
	cJ = m.G1
	if cJ != 0 {
		goto T
	}
	bw = 0
U:
	as = bw
d:
	cK = m.G1
	if cK == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 68
	bL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bM
	W = b2
	z = bN
	A = bO
	at = bP
	au = bQ
	av = bS
	aw = bR
	X = bT
	ax = bU
	ay = bV
	az = bW
	aA = bX
	aB = bY
	aC = bZ
	aD = b0
	aE = b1
	goto h
f:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bG
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ac
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 68
	m.StepsLeft = b
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	Y = b9
	goto j
k:
	cb = m.G0
	aF = cb - 96
	m.G0 = aF
	Z = base.B2i32(z <= 0)
	g = aF
	goto l
m:
	if Z != 0 {
		ar = X
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+56))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	aI = aH + (aa + ce)
	aJ = 0
	aK = aI
	aL = aH
	aM = aJ
	aN = aJ
	ab = aa
	B = W + z
	C = aG
	D = aa + aG
	ac = aI + 8
	goto n
p:
	cg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg+n<<2)))
	k = aQ
	G = base.B2i32(uint32(aQ) < uint32(ac))
	goto q
r:
	if G != 0 {
		ap = k
		L = G
		r = f
		N = s
		l = j
		O = t
		P = E
		Q = F
		goto c
	}
	ci = base.B2i32(uint32(D) <= uint32(k))
	if uint32(D) <= uint32(k) {
		ap = k
		L = ci
		r = f
		N = s
		l = j
		O = t
		P = E
		Q = F
		goto c
	}
	aR = (k - ab) & 65535
	aS = n << 1
	cj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aS+cj))))
	H = base.B2i32(f <= 0)
	ad = aS
	i = aR + ck
	o = aR
	goto s
t:
	if H != 0 {
		ag = H
		ah = ad
		y = f
		ai = s
		aj = t
		goto a
	}
	p = g + 48
	q = g
	I = f
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = base.B2i32(i != cm)
	if aT == 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = base.B2i32(o == cn)
	if aU == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	ak = p
	al = q
	am = f
	an = I
	ao = aU
	goto b
Z:
	co = base.B2i32(f < 10)
	if f < 10 {
		ag = co
		ah = aW
		y = f
		ai = u
		aj = aX
		goto a
	}
	aY = g + 48
	aZ = g
	a0 = u
	a1 = aX
	goto u
X:
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	ak = p
	al = q
	am = f
	an = I
	ao = aT
	goto b
Y:
	aV = 4
	aW = q + aV
	u = I - 1
	aX = base.B2i32(u == 0)
	if u == 0 {
		goto Z
	}
	p = p + aV
	q = aW
	I = u
	goto W
w:
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	K = a4
	x = cq - a4
	goto x
y:
	m.StepsLeft = b - 1
	cs = Fn2119(m, h, K, x)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		bx = n
		by = v
		bz = w
		bA = J
		bB = K
		bC = j
		bD = x
		bE = i
		bF = o
		bG = 0
		goto f
	}
	ae = cs
	goto z
A:
	a6 = 4
	a7 = w + a6
	a8 = v + a6
	af = J - 1
	if af != 0 {
		v = a8
		w = a7
		J = af
		a2 = ae
		a3 = x
		goto v
	}
	a9 = a8
	ba = a7
	bb = af
	goto B
C:
	bc = bb
	goto D
E:
	bd = y << 2
	*(*int32)(unsafe.Add(a, uint32(g+bd))) = i
	be = g + 48
	*(*int32)(unsafe.Add(a, uint32(be+bd))) = o
	cx = base.B2i32(uint32(C) < uint32(i))
	if uint32(C) < uint32(i) {
		ar = j
		goto e
	}
	bf = cx
	bg = be
	bh = y + 1
	goto F
G:
	bi = j
	goto H
I:
	R = n + 1
	bj = base.B2i32(R < B)
	if R < B {
		n = R
		aO = bj
		aP = L
		f = r
		s = N
		j = l
		t = O
		E = P
		F = Q
		goto o
	}
	bk = R
	bl = bj
	goto J
K:
	cB = base.B2i32(r <= 0)
	if r <= 0 {
		as = l
		goto d
	}
	bm = cB
	bn = g + 48
	bo = g
	goto L
N:
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	U = cD - br
	V = br
	goto O
P:
	m.StepsLeft = b - 1
	cF = Fn2119(m, h, V, U)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cG = m.G1
	if cG == bs {
		bx = U
		by = S
		bz = T
		bA = aq
		bB = V
		bC = l
		bD = O
		bE = P
		bF = Q
		bG = bs
		goto f
	}
	bt = cF
	goto Q
R:
	bu = 4
	bv = aq - 1
	if bv != 0 {
		bp = bt
		S = S + bu
		T = T + bu
		aq = bv
		bq = V
		goto M
	}
	goto S
T:
	bw = ar
	goto U
V:
	m.G0 = g + 96
	m.StepsLeft = b
	return as
}
func Fn2171(m *base.Module, l0 int32, l1 int32) int32 {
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
	bB = Fn1662(m, af)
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
	Fn1718(m, T, 16779118, 0)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[12]))
	x = base.B2i32(b0 == 0)
	goto y
z:
	if x != 0 {
		aB = x
		Y = w
		goto M
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[14]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(b7) <= 239 {
		goto aq
	}
ar:
	aQ = *(*int64)(unsafe.Add(a, _consts[16]))
	if aQ <= 0 {
		goto f
	}
	aR = base.I64_extend_i32_s(j)
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[17])))
	if aQ-aR <= aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
f:
	b8 = *(*int32)(unsafe.Add(a, _consts[13]))
	z = b8
	goto E
aq:
	*(*int32)(unsafe.Add(a, _consts[15])) = 240
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[18])) = 1
	aT = *(*int64)(unsafe.Add(a, _consts[19]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ci = 18697960
	cj = *(*int32)(unsafe.Add(a, _consts[17]))
	W = cj + V
	*(*int32)(unsafe.Add(a, _consts[17])) = W
	ck = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(ck) < uint32(W) {
		goto at
	}
au:
	cl = 18697996
	cm = *(*int32)(unsafe.Add(a, _consts[22]))
	X = cm + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = X
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(X) <= uint32(cn) {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = X
	d = g
	goto d
at:
	*(*int32)(unsafe.Add(a, _consts[21])) = W
	goto au
N:
	cp = *(*int32)(unsafe.Add(a, _consts[13]))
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
	cL = Fn1662(m, ag)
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
	Fn1718(m, ae, 16779118, 0)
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
func Fn2193(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, Z, aa, ab, ac, ad, n, ae, af, ag, ah, e, i, o, w, ai int32
	var aj, ak, al, am, an, ao, H, ap, aq, I, x, J, K, ar, L, y int32
	var as, at, au, av, aw, j, ax, ay, az, aA, aB, f, z, A, N, O int32
	var aC, aD, aE, aF, aG, aH, aI, s, aJ, P, Q, aK, aL, p, h, aM int32
	var R, aN, S, aO, aP, B, aQ, g, aR, aS, aT, aU, aV, aW, T, aX int32
	var U, t, aY, aZ, q, a0, a1, a2, C, D, a3, a4, a5, a6, a7, a8 int32
	var k, a9, ba, bb, bc, bd, be, bf, d, bg, bh, bi, bj, u, bk, E int32
	var F, bl, bm, bn, bo, bp, bq, br, r, bs, bt, bu int32
	var bv, b, bw, bx, by, v, V, bz, W, X, Y, l, bA, bB, bC, bD int64
	var bE int64
	G = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	e = l0
	i = l1
	b = l2
	o = l3
	w = G
h:
	ai = m.G1
	if ai == 2 {
		goto i
	}
	H = G
j:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto k
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = I
	J = base.B2i32(uint64(base.I64_extend_i32_u(I)+b+9) <= uint64(bw))
l:
	if J != 0 {
		goto m
	}
	K = 1
n:
	if K != 0 {
		goto o
	}
p:
	be = m.G1
	if be == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	e = ae
	i = af
	b = bv
	o = ag
	w = ah
	goto h
s:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = x
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	m.StepsLeft = c
	return
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto j
k:
	x = w
	J = w
	goto l
m:
	K = ap
	goto n
o:
	ar = m.G1
	L = 0
	if base.B2i32(ar == L)|base.B2i32(H == L) != 0 {
		goto t
	}
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	goto p
t:
	y = 0
	as = m.G1
	if as == 2 {
		goto w
	}
	f = e
	z = i
	v = b
	A = o
	N = y
	O = y
	V = 0
x:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	s = y
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	p = N
	h = O
	l = V
B:
	aM = m.G1
	if p != 0 {
		goto C
	}
	R = 1
D:
	if R != 0 {
		goto E
	}
	g = p
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
H:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(s == 1) != 0 {
		goto I
	}
	U = g
J:
	t = U
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	q = t
a:
	a0 = m.G1
	if a0 == 0 {
		goto M
	}
N:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(s == 2) != 0 {
		goto O
	}
b:
	bc = m.G1
	if bc == 1 {
		goto s
	}
	goto u
w:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 36
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = *(*int32)(unsafe.Add(a, uint32(j)+20))
	by = *(*int64)(unsafe.Add(a, uint32(j)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = ax
	z = aB
	v = bx
	A = ay
	N = az
	O = aA
	V = by
	goto x
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = h
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 36
	goto b
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = aI
	goto z
A:
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	W = bz + v
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P != 0 {
		goto P
	}
	Q = 100
Q:
	X = base.I64_extend_i32_u(Q)
	if uint64(X) < uint64(W+9) {
		goto R
	}
	Y = X
S:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aL
	h = aK
	l = Y
	goto B
P:
	Q = P << 1
	goto Q
R:
	Y = W + 109
	goto S
C:
	R = aM
	goto D
E:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(s == S) != 0 {
		goto T
	}
	B = p
U:
	aQ = m.G1
	if aQ == 0 {
		t = B
		goto K
	}
	g = B
	goto F
T:
	m.StepsLeft = c - 1
	aO = Fn1677(m, h, l)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		C = p
		D = 0
		goto c
	}
	B = aO
	goto U
G:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(aS) <= uint32(g) {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(aT) <= uint32(g) {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if uint32(g) < uint32(aU) {
		goto d
	}
	bA = int64(*(*uint16)(unsafe.Add(a, uint32(h)+334)))
	if uint64(l) <= uint64(bA) {
		q = g
		goto a
	}
d:
	goto H
V:
	if 129 <= uint64(l) {
		goto d
	}
	q = g
	goto a
I:
	m.StepsLeft = c - 1
	aW = Fn1678(m, h, g, l)
	a = m.M
	c = m.StepsLeft
	T = 1
	aX = m.G1
	if aX == T {
		C = g
		D = T
		goto c
	}
	U = aW
	goto J
L:
	if t != 0 {
		q = t
		goto a
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+35)) = uint8(aZ)
	goto b
M:
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto N
O:
	m.StepsLeft = c - 1
	Fn2193(m, f, z, v, A)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		C = q
		D = 2
		goto c
	}
	goto b
v:
	m.StepsLeft = c
	return
q:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	d = bf + x
	if uint64(b) <= 11 {
		goto W
	}
	if uint64(b) <= 255 {
		goto X
	}
	if uint64(b) <= 65535 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(b)
	bC = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bC)
	bD = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bD)
	bE = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bE)
	bj = i | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bj)
	u = 5
e:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = u + bk
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	if o == 0 {
		goto f
	}
	F = base.I32_wrap_i64(b)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F + E
	if F == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, E+bl, o, F)
f:
	goto r
W:
	bg = base.I32_wrap_i64(b)<<4 | i
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bg)
	u = 1
	goto e
X:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	bh = i | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bh)
	u = 2
	goto e
Y:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b)
	bB = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bB)
	bi = i | 208
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bi)
	u = 3
	goto e
}
func Fn2200(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, Z, aa, ab, ac, ad, i, ae, af, ag, ah, ai, e, x, y, G int32
	var H, aj, ak, al, am, an, ao, ap, s, aq, I, J, ar, as, n, h int32
	var at, K, au, L, av, aw, z, ax, g, ay, az, aA, aB, aC, aD, N int32
	var aE, O, t, aF, aG, o, aH, aI, P, aJ, aK, aL, aM, aN, p, aO int32
	var aP, aQ, aR, f, j, q, A, aS, aT, aU, aV, aW, aX, aY, Q, aZ int32
	var a0, R, B, S, T, a1, U, a2, a3, a4, a5, d, a6, a7, a8, a9 int32
	var u, ba, C, D, bb, bc, bd, be, bf, bg, bh, r, bi, bj, bk, bl int32
	var E, F, bm, bn, bo, bp, bq, br, k, bs, bt, bu int32
	var bv, bw, v, V, bx, W, X, Y, l, by, bz, b, bA, bB, bC, bD int64
	var bE int64
	w = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	e = l0
	x = l1
	v = l2
	y = l3
	G = w
	H = w
	V = 0
h:
	aj = m.G1
	if aj == 2 {
		goto i
	}
	s = w
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	n = G
	h = H
	l = V
l:
	at = m.G1
	if n != 0 {
		goto m
	}
	K = 1
n:
	if K != 0 {
		goto o
	}
	g = n
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	O = g
t:
	t = O
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	o = t
a:
	aH = m.G1
	if aH == 0 {
		goto w
	}
x:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
z:
	m.StepsLeft = c
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bw = *(*int64)(unsafe.Add(a, uint32(i)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = ae
	x = ai
	v = bv
	y = af
	G = ag
	H = ah
	V = bw
	goto h
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = F
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = h
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 36
	m.StepsLeft = c
	return
i:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = ap
	goto j
k:
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	W = bx + v
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != 0 {
		goto A
	}
	J = 100
B:
	X = base.I64_extend_i32_u(J)
	if uint64(X) < uint64(W+9) {
		goto C
	}
	Y = X
D:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	n = as
	h = ar
	l = Y
	goto l
A:
	J = I << 1
	goto B
C:
	Y = W + 109
	goto D
m:
	K = at
	goto n
o:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(s == L) != 0 {
		goto E
	}
	z = n
F:
	ax = m.G1
	if ax == 0 {
		t = z
		goto u
	}
	g = z
	goto p
E:
	m.StepsLeft = c - 1
	av = Fn1677(m, h, l)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		E = n
		F = 0
		goto b
	}
	z = av
	goto F
q:
	az = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(az) <= uint32(g) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(aA) <= uint32(g) {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if uint32(g) < uint32(aB) {
		goto c
	}
	by = int64(*(*uint16)(unsafe.Add(a, uint32(h)+334)))
	if uint64(l) <= uint64(by) {
		o = g
		goto a
	}
c:
	goto r
G:
	if 129 <= uint64(l) {
		goto c
	}
	o = g
	goto a
s:
	m.StepsLeft = c - 1
	aD = Fn1678(m, h, g, l)
	a = m.M
	c = m.StepsLeft
	N = 1
	aE = m.G1
	if aE == N {
		E = g
		F = N
		goto b
	}
	O = aD
	goto t
v:
	if t != 0 {
		o = t
		goto a
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(aG)
	m.StepsLeft = c
	return
w:
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	goto x
y:
	P = 0
	aJ = m.G1
	if aJ == 2 {
		goto H
	}
	f = e
	j = x
	b = v
	q = y
	A = P
I:
	aS = m.G1
	if aS == 2 {
		goto J
	}
	Q = P
K:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto L
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = R
	S = base.B2i32(uint64(base.I64_extend_i32_u(R)+b+9) <= uint64(bA))
M:
	if S != 0 {
		goto N
	}
	T = 1
O:
	if T != 0 {
		goto P
	}
Q:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
d:
	bl = m.G1
	if bl == 1 {
		E = o
		F = 2
		goto b
	}
	goto z
H:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	f = aO
	j = aP
	b = bz
	q = aQ
	A = aR
	goto I
S:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	goto d
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	Q = aY
	goto K
L:
	B = A
	S = A
	goto M
N:
	T = aZ
	goto O
P:
	a1 = m.G1
	U = 0
	if base.B2i32(a1 == U)|base.B2i32(Q == U) != 0 {
		goto T
	}
U:
	a3 = m.G1
	if a3 == 0 {
		goto d
	}
	goto Q
T:
	m.StepsLeft = c - 1
	Fn2200(m, f, j, b, q)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto S
	}
	goto U
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	d = a5 + B
	if uint64(b) <= 11 {
		goto V
	}
	if uint64(b) <= 255 {
		goto W
	}
	if uint64(b) <= 65535 {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(b)
	bC = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bC)
	bD = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bD)
	bE = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bE)
	a9 = j | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a9)
	u = 5
e:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = u + ba
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	if q == 0 {
		goto f
	}
	D = base.I32_wrap_i64(b)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D + C
	if D == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, C+bb, q, D)
f:
	goto d
V:
	a6 = base.I32_wrap_i64(b)<<4 | j
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a6)
	u = 1
	goto e
W:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	a7 = j | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a7)
	u = 2
	goto e
X:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b)
	bB = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bB)
	a8 = j | 208
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a8)
	u = 3
	goto e
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, d, v, q, W int32
	var X, aH, aI, aJ, aK, aL, aM, aN, f, aO, Y, Z, aP, n, w, x int32
	var aQ, aa, aR, aS, c, aT, N, O, aU, ab, y, z, r, ac, ad, aV int32
	var ae, af, ag, aW, ah, aX, A, B, aY, ai, aZ, aj, ak, P, a0, a1 int32
	var al, a2, s, a3, am, an, o, ao, a4, C, a5, a6, a7, D, a8, a9 int32
	var ba, E, bb, ap, t, bc, aq, F, e, bd, be, bf, bg, bh, bi, ar int32
	var as, Q, bj, bk, bl, R, bm, bn, G, bo, bp, H, bq, br, bs, S int32
	var bt, bu, bv, bw, bx, at, au, av, T, by, bz, I, bA, bB, bC, J int32
	var u, K, bD, U, bE, bF, g, h, i, j, k, bG, bH, bI, bJ, bK int32
	var bL, p, bM, bN, bO int32
	var bP, aw, V int64
	_, _, _ = bu, bw, bE
	L = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = l0
	v = l1
	q = l2
	W = L
	X = L
	aw = 0
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	f = L
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	n = q
	w = W
	x = X
	V = aw
j:
	aQ = m.G1
	aa = 0
	if base.B2i32(aQ == aa)|base.B2i32(f == aa) != 0 {
		goto k
	}
	c = w
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	A = n
	B = x
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	P = A
p:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	s = P
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	an = B
t:
	o = s
	ao = an
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	D = ao
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bb = m.G1
	if bb|E == 0 {
		J = d
		u = o
		K = E
		goto c
	}
	ap = o
	t = E
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	F = d
	e = ap
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	Q = F
D:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	R = Q
d:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	G = R
I:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	H = G
K:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	S = e
M:
	bt = m.G1
	if bt == 0 {
		goto N
	}
	au = H
O:
	av = au
	T = S
P:
	by = m.G1
	if by == 0 {
		goto Q
	}
	I = av
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	J = I
	u = T
	K = t
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
b:
	m.StepsLeft = b
	return
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bP = *(*int64)(unsafe.Add(a, uint32(l)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aC
	v = aG
	q = aD
	W = aE
	X = aF
	aw = bP
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = k
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = V
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	m.StepsLeft = b
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto h
i:
	if q == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Z
	w = aP
	x = Y
	V = base.I64_extend_i32_u(Z) + 1
	goto j
k:
	m.StepsLeft = b - 1
	aR = Fn1677(m, w, V)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = d
		h = n
		i = w
		j = x
		k = 0
		goto a
	}
	c = aR
	goto l
m:
	if c == 0 {
		goto b
	}
	if n != 0 {
		goto W
	}
X:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[24]))))
	ab = base.B2i32(N <= aU)
	if ab == N {
		goto Y
	}
	ah = ab
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aX
	B = ah
	goto n
W:
	base.MemoryCopy(m, c, x, n)
	goto X
Y:
	if O == 91 {
		goto aa
	}
	y = O
ab:
	z = 1
	r = c
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+c))))
	if y == ac {
		goto ad
	}
	ae = z
	af = ac
ae:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(af)
	ag = 1
	z = ae + ag
	r = r + ag
	goto ac
aa:
	y = 93
	goto ab
af:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aW)
	ah = r
	goto Z
ad:
	ad = z + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	if aV != y {
		goto af
	}
	ae = ad
	af = y
	goto ae
o:
	if A != 0 {
		o = A
		ao = B
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ai == 0 {
		goto ag
	}
	ak = ai
ah:
	P = ak
	goto p
ag:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	aj = aZ | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(aj)
	ak = aj
	goto ah
q:
	m.StepsLeft = b - 1
	a1 = Fn1838(m, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	a2 = m.G1
	if a2 == al {
		g = d
		h = P
		i = c
		j = B
		k = al
		goto a
	}
	s = a1
	goto r
s:
	am = base.B2i32(s == 0)
	if s == 0 {
		ap = s
		t = am
		goto z
	}
	an = am
	goto t
v:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+388))
	if a5 == 0 {
		J = d
		u = o
		K = C
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+201)))
	if a6 != 0 {
		J = d
		u = o
		K = C
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[25])))
	D = a7
	goto w
x:
	m.StepsLeft = b - 1
	a9 = Fn2285(m, d, 32, D, c, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = d
		h = o
		i = c
		j = D
		k = 2
		goto a
	}
	E = a9
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.B2i32(aq == 0)
	e = aq
	goto B
C:
	if F != 0 {
		R = F
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(be) <= uint32(c) {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(bf) <= uint32(c) {
		goto aj
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(c) < uint32(bh)) {
		bi = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bi
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = c
		m.StepsLeft = b
		return
	}
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+552))
	as = base.B2i32(ar == 0)
	if ar == 0 {
		R = as
		goto d
	}
	Q = as
	goto D
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = c
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn1656(m, e, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = Q
		h = e
		i = c
		j = t
		k = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b
	return
H:
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	G = base.B2i32(bn == 0)
	goto I
J:
	if G != 0 {
		av = G
		T = e
		goto P
	}
	bp = *(*int32)(unsafe.Add(a, _consts[20]))
	H = bp
	goto K
L:
	m.StepsLeft = b - 1
	br = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = H
		h = e
		i = c
		j = t
		k = 4
		goto a
	}
	S = br
	goto M
N:
	bu = 18697960
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = bv - S
	bw = 18697996
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	at = bx - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = at
	au = at
	goto O
Q:
	bz = *(*int32)(unsafe.Add(a, _consts[26]))
	I = bz
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = I
		h = T
		i = c
		j = t
		k = 5
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return
V:
	U = 0
	m.StepsLeft = b - 1
	bE = Fn2282(m, u, U, v, U, U, c, -7)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = J
		h = u
		i = c
		j = K
		k = 6
		goto a
	}
	goto b
	goto b
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))))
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[28]))))
	g = aM + 17946720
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[29]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[29]))))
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))))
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))))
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[28]))))
	i = aR + 17946720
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[29]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[29]))))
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[30]))))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[27]))))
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[28]))))
	k = aX + 17946720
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
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[29]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[29]))))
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
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[30]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[29]))))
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
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[29]))))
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
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[29]))))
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
	ap = 16993008
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	if l2 != 0 {
		goto P
	}
	aq = 16993008
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	goto t
N:
	ap = 16993007
	goto O
P:
	aq = 16993007
	goto Q
u:
	m.StepsLeft = b - 1
	Fn1718(m, o, 16917034, c)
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
func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(j)+260))
	aI = 0
	v = i
	D = j
	q = aH
	V = base.B2i32(aH == aI)
	r = aI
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
	bR = Fn1732(m, E)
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
	Fn1723(m, c)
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
	cp = Fn1719(m, d, J, aY)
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
	cC = Fn1792(m, d)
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
	dk = Fn1668(m, c)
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
	Fn1780(m, c)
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
func Fn2397(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, e, Q, R, S, T, U, V, W, X, Y, Z, aa, aY int32
	var aZ, a0, a1, a2, a3, a4, s, a5, E, a6, a7, a8, ab, d, ac, t int32
	var F, ad, ae, af, ag, k, ah, ai, aj, a9, ba, bb, ak, al, bc, am int32
	var an, bd, ao, G, be, u, v, i, l, w, o, p, bf, ap, bg, aq int32
	var bh, bi, H, bj, x, bk, ar, n, as, at, au, y, bl, bm, bn, bo int32
	var z, A, bp, av, bq, br, bs, aw, B, C, bt, ax, bu, bv, bw, ay int32
	var bx, by, az, I, bz, aA, bA, b, q, aB, bB, bC, bD, bE, aC, D int32
	var aD, bF, bG, r, bH, aE, aF, J, K, aG, L, N, O, P, bI, bJ int32
	var bK, bL, bM, bN, h, bO, bP, bQ int32
	var j int64
	f = 0
	aH = m.G1
	if aH == 2 {
		goto d
	}
	e = l0
	Q = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	s = f
g:
	a5 = m.G1
	if a5 == 0 {
		goto h
	}
	ab = Q
	d = S
	ac = V
	t = X
	F = aa
i:
	ad = ab
	ae = R
	af = T
	ag = U
	k = ac
	ah = W
	ai = Y
	aj = Z
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	u = ad
	v = ae
	i = af
	l = ag
	w = ah
	o = ai
	p = aj
l:
	bf = m.G1
	if p != 0 {
		goto m
	}
	ap = 1
n:
	if ap != 0 {
		goto o
	}
	x = u
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	as = x
	at = p
r:
	au = as
	y = at
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	z = au
	A = v
u:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	B = z
	C = A
y:
	bt = m.G1
	if B != 0 {
		goto z
	}
	ax = 1
A:
	if ax != 0 {
		goto B
	}
	I = C
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
a:
	m.StepsLeft = c
	return
d:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 48
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aM
	Q = aX
	R = aN
	S = aO
	T = aP
	U = aQ
	V = aR
	W = aS
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto e
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = P
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 48
	m.StepsLeft = c
	return
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	s = a4
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a6 = base.B2i32(E == 0)
	if E == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = a6
	d = a7
	ac = E
	t = e + 132
	F = a8
	goto i
k:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if al == 0 {
		goto E
	}
	an = al - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(an)
	bd = *(*int32)(unsafe.Add(a, uint32(t+an&255<<2)))
	ao = bd
F:
	G = *(*int32)(unsafe.Add(a, uint32(d)+108))
	be = *(*int32)(unsafe.Add(a, uint32(d)+112))
	u = G
	v = ba<<4 + bb
	i = ao
	l = ak
	w = ak + 2
	o = G + 7
	p = base.B2i32(G < be)
	goto l
E:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+48))
	am = bc + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = am
	ao = am
	goto F
m:
	ap = bf
	goto n
o:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(s == aq) != 0 {
		goto G
	}
	H = u
H:
	bj = m.G1
	if bj == 0 {
		au = H
		y = p
		goto s
	}
	x = H
	goto p
G:
	m.StepsLeft = c - 1
	bh = Fn1851(m, d, 56, w, o, l)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		L = u
		N = v
		O = p
		P = 0
		goto b
	}
	H = bh
	goto H
q:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = x + 1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+104))
	n = ar + x*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n))) = 56
	as = n
	at = ar
	goto r
t:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	z = bo
	A = bn
	goto u
v:
	m.StepsLeft = c - 1
	Fn2283(m, e, 0, z, A, 114)
	a = m.M
	c = m.StepsLeft
	av = 1
	bq = m.G1
	if bq == av {
		L = z
		N = A
		O = y
		P = av
		goto b
	}
	goto w
x:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	B = base.B2i32(aw+5 <= bs)
	C = aw
	goto y
z:
	ax = bt
	goto A
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(s == 2) != 0 {
		goto I
	}
	ay = B
J:
	bx = m.G1
	if bx != 0 {
		goto K
	}
	if ay != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+108))
	az = by
L:
	I = az
	goto C
I:
	m.StepsLeft = c - 1
	bv = Fn1840(m, d)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		L = B
		N = C
		O = y
		P = 2
		goto b
	}
	ay = bv
	goto J
K:
	az = C
	goto L
D:
	aA = I * 20
	bA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b = aA + bA
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 52
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 420906795008
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+89)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+81)) = j
	aB = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I + aB
	bB = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	bC = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bC)
	bD = 123
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bE + 5
	aC = 1
	D = l + aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	aD = l - aC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	bF = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(bF)
	bG = base.B2i32(i == q)
	if i == q {
		J = bG
		K = D
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	bH = base.B2i32(7 < uint32(r))
	if 7 < uint32(r) {
		J = r
		K = bH
		goto c
	}
	aE = r + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aE)
	aF = t + r<<2
	*(*int32)(unsafe.Add(a, uint32(aF))) = i
	J = aF
	K = aE
c:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if aG != 0 {
		ad = J
		ae = K
		af = i
		ag = aD
		k = aG
		ah = aA
		ai = o
		aj = y
		goto j
	}
	goto a
	goto a
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, b, n, C, U, ag, ah, ai, aj, ak, al, bb, bc, bd, be, bf int32
	var bg, bh, u, bi, am, V, an, ao, k, d, D, E, o, p, q, bj int32
	var ap, F, v, bk, aq, ar, as, at, bl, w, G, g, l, h, bm, au int32
	var bn, av, W, bo, bp, X, bq, H, br, bs, i, x, aw, ax, y, bt int32
	var bu, ay, bv, az, aA, bw, z, I, bx, aB, by, bz, aC, aD, aE, aF int32
	var J, bA, aG, bB, aH, bC, K, r, s, A, bD, aI, bE, bF, bG, Y int32
	var bH, L, bI, aJ, t, aK, aL, aM, Z, aa, ab, ac, ad, bJ, ae, aN int32
	var aO, aP, aQ, bK, bL, aR, bM, N, aS, aT, bN, bO, bP, aU, bQ, af int32
	var bR, bS, B, aV, bT, O, P, Q, R, S, T, bU, bV, bW, bX, bY int32
	var bZ, f, b0, b1, b2 int32
	j = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	b = l0
	n = l1
	C = l2
	U = l3
	ag = j
	ah = j
	ai = j
	aj = j
	ak = j
	al = j
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	u = j
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	an = U
	ao = ag
	k = ai
i:
	d = an
	D = ao
	E = ah
	o = aj
	p = ak
	q = al
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = m.G1
	if bj == 0 {
		goto j
	}
	F = D
	v = E
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	w = F
	G = v
	g = o
	l = p
	h = q
m:
	bm = m.G1
	if w != 0 {
		goto n
	}
	au = 1
o:
	if au != 0 {
		goto p
	}
	H = G
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	aw = w
s:
	ax = aw
	y = H
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	z = ax
	I = y
v:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	aC = z
	aD = I
	aE = g
	aF = l
	J = h
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	K = aC
	r = aD
	s = aE
	A = aF
B:
	bD = m.G1
	if A != 0 {
		goto C
	}
	aI = 1
D:
	if aI != 0 {
		goto E
	}
	L = K
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	aL = L
	aM = A
H:
	Z = aL
	aa = r
	ab = s
	ac = aM
	ad = J
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	ae = Z
	aN = aa
	aO = ab
	aP = ac
	aQ = ad
K:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto L
	}
	if ae != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	N = aR
	aS = base.B2i32(aR < bM)
M:
	if aS != 0 {
		goto N
	}
	aT = 1
O:
	if aT != 0 {
		goto P
	}
	af = b
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
a:
	bT = m.G1
	if bT == 0 {
		goto S
	}
T:
	m.StepsLeft = c
	return
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 40
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a1
	n = ba
	C = a2
	U = a3
	ag = a4
	ah = a5
	ai = a6
	aj = a7
	ak = a8
	al = a9
	goto e
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = T
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = S
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 40
	m.StepsLeft = c
	return
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	u = bh
	goto g
h:
	am = m.G0
	V = am - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	an = 0
	ao = am
	k = V
	goto i
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C+d))))
	F = ap
	v = ap - 105
	goto k
l:
	switch v {
	case 0:
		aC = F
		aD = v
		aE = o
		aF = p
		J = q
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto a
	case 10:
	default:
		ae = F
		aN = v
		aO = o
		aP = p
		aQ = q
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto U
	}
	as = 76
V:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	w = base.B2i32(at < bl)
	G = at
	g = as
	l = ar
	h = n + d
	goto m
U:
	as = 118
	goto V
n:
	au = bm
	goto o
p:
	bn = m.G1
	av = 0
	if base.B2i32(bn == av)|base.B2i32(u == av) != 0 {
		goto W
	}
	X = G
X:
	bq = m.G1
	if bq == 0 {
		ax = w
		y = X
		goto t
	}
	H = X
	goto q
W:
	W = 0
	m.StepsLeft = c - 1
	bo = Fn1851(m, b, g, W, h, W)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		O = w
		P = G
		Q = g
		R = l
		S = h
		T = W
		goto b
	}
	X = bo
	goto X
r:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = bs + H*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(x)
	aw = i
	goto s
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+83)))
	if ay != 0 {
		Z = ay
		aa = y
		ab = g
		ac = l
		ad = h
		goto I
	}
	if y < 0 {
		goto Y
	}
	az = y
Z:
	aA = az * 20
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = aA + bw
	I = aA
	goto v
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = bv - 1
	goto Z
w:
	m.StepsLeft = c - 1
	Fn1841(m, b, z, l, 0)
	a = m.M
	c = m.StepsLeft
	aB = 1
	by = m.G1
	if by == aB {
		O = z
		P = I
		Q = g
		R = l
		S = h
		T = aB
		goto b
	}
	goto x
y:
	d = d + 1
	D = z
	E = I
	o = g
	p = l
	q = h
	goto c
A:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aG + 4
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = aH
	r = n + d
	s = bB
	A = base.B2i32(aH < bC)
	goto B
C:
	aI = bD
	goto D
E:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(u == 2) != 0 {
		goto aa
	}
	Y = K
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	L = Y
	goto F
aa:
	m.StepsLeft = c - 1
	bF = Fn1851(m, b, 72, s, r, 0)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = K
		P = r
		Q = s
		R = A
		S = J
		T = 2
		goto b
	}
	Y = bF
	goto ab
ac:
	d = d + 1
	D = Y
	E = r
	o = s
	p = A
	q = J
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = aJ + L*20
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = 72
	aL = t
	aM = aJ
	goto H
J:
	d = d + 1
	D = Z
	E = aa
	o = ab
	p = ac
	q = ad
	goto c
L:
	N = ae
	aS = C
	goto M
N:
	aT = bK
	goto O
P:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(u == 3) != 0 {
		goto ad
	}
	aU = b
ae:
	bQ = m.G1
	if bQ == 0 {
		goto a
	}
	af = aU
	goto Q
ad:
	m.StepsLeft = c - 1
	bO = Fn1851(m, b, 85, n, d, 0)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		O = N
		P = aN
		Q = aO
		R = aP
		S = aQ
		T = 3
		goto b
	}
	aU = bO
	goto ae
R:
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = N + 1
	bS = *(*int32)(unsafe.Add(a, uint32(af)+104))
	B = bS + N*20
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B))) = 85
	goto a
S:
	m.G0 = k + 16
	goto T
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ab = E
	j = float64(0)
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
	ag = E
	P = N
	Z = j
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
	ab = aY
	j = cO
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
	ae = N
	aN = j
ae:
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(O))%64)&-6148914691236517206 != 0 {
		goto d
	}
	n = af
	o = O
	ag = base.B2i32(O&8 == 0)
	P = ae
	Z = aN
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
	bf = Fn1831(m, bc, A+8, bd, be)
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
	ae = base.I32_wrap_i64(aM)
	aN = k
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
	cQ = Fn1669(m, n)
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
	bm = Fn1682(m, 16863671, e)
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
	Fn1723(m, B)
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
	Fn1718(m, W, 16779118, 0)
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
	ca = Fn1912(m, f, e+24)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, _consts[12]))
	H = base.B2i32(cb == 0)
	goto E
F:
	if H != 0 {
		aD = H
		goto L
	}
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ci = 18697960
	cj = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = cj - X
	ck = 18697996
	cl = *(*int32)(unsafe.Add(a, _consts[22]))
	aB = cl - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aB
	aC = aB
	goto K
M:
	cn = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn1723(m, s)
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
func Fn2829(m *base.Module, l0 int32) int32 {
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
	aZ = Fn1832(m, f, s, z, 10, ae, O)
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
	a6 = Fn1860(m, g, B, 4, 0, 1272)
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
	ba = Fn1858(m, g)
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
	bf = Fn2793(m, w, 0, 16941868, D)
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
	bm = Fn2793(m, G, 0, 16942169, H)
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
	bu = Fn2793(m, K, 0, 16941956, c)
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
	bB = Fn2863(m, N)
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
	bF = Fn2843(m, o, 16843705, 0, 4)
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
	bJ = Fn1858(m, S)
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
func Fn2904(m *base.Module, l0 int32, l1 int32) {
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
	aF = g
	aG = g
	aH = g
	b0 = bZ
	b1 = bZ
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
	r = aF
	b3 = b0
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
	aF = cn
	aG = co
	aH = cp
	b0 = dm
	b1 = dn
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
	r = Y
	b3 = b2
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
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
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
	cO = Fn1661(m)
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
	cT = Fn1665(m, t, av)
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
	da = Fn2895(m, T, S+8)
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
func Fn2924(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, h, c, as, n, bb int32
	var bc, bd, be, bf, bg, bh, o, bi, bj, bk, p, bl, at, bm, au, bn int32
	var bo, y, bp, av, z, bq, br, bs, aw, bt, A, bu, ax, ay, az, bv int32
	var U, d, bw, aA, bx, i, V, q, W, X, B, aB, aC, C, aD, Y int32
	var aE, aF, Z, aG, aa, r, s, ab, aH, ac, ad, j, aI, aJ, ae, af int32
	var t, u, aK, aL, aM, aN, aO, D, by, E, ag, bz, bA, F, bB, bC int32
	var bD, ah, bE, bF, bG, bH, bI, aP, aQ, aR, bJ, bK, ai, bL, bM, G int32
	var H, I, J, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var aS, bW, bX, aT, K, bY, l, v, aU, w, aj, L, ak, aV, al, e int64
	var am, N, an, aW, ao, aX, aY, aZ, a0, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, O, ap, f, x, a1, P, Q, aq, ar, R, S int64
	_, _ = bF, bH
	T = 0
	aS = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	h = l0
	c = l1
	as = T
	n = T
	aT = aS
	K = aS
h:
	bb = m.G1
	if bb == 2 {
		goto i
	}
	o = T
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	p = as
	l = aT
l:
	bl = m.G1
	if p != 0 {
		goto m
	}
	at = 1
n:
	if at != 0 {
		goto o
	}
	z = p
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	v = l * 24
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	A = n
t:
	bu = m.G1
	if A != 0 {
		goto u
	}
	ax = 1
v:
	if ax == 0 {
		U = z
		d = A
		w = v
		goto w
	}
	ay = z
	az = A
	aU = v
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	U = ay
	d = az
	w = aU
w:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	E = h
	ag = U
	aq = l
	ar = w
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	F = E
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	ah = F
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	aQ = ah
G:
	aR = aQ
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	ai = aR
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
a:
	m.StepsLeft = b
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 32
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a7
	c = ba
	as = a8
	n = a9
	aT = bW
	K = bX
	goto h
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = bh
	goto j
k:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bj != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	p = bk
	l = bY
	goto l
m:
	at = bl
	goto n
o:
	bm = m.G1
	au = 0
	if base.B2i32(bm == au)|base.B2i32(o == au) != 0 {
		goto L
	}
	y = p
M:
	bp = m.G1
	if y != 0 {
		goto N
	}
	av = 1
O:
	if av == 0 {
		ay = y
		az = n
		aU = K
		goto x
	}
	z = y
	goto p
L:
	m.StepsLeft = b - 1
	bn = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		G = h
		H = p
		I = n
		R = l
		S = K
		J = 0
		goto b
	}
	y = bn
	goto M
N:
	av = bp
	goto O
q:
	v = K
	goto r
s:
	m.StepsLeft = b - 1
	bs = Fn1662(m, v)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bt = m.G1
	if bt == aw {
		G = h
		H = z
		I = n
		R = l
		S = v
		J = aw
		goto b
	}
	A = bs
	goto t
u:
	ax = bu
	goto v
y:
	if l <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 7
	m.StepsLeft = b
	return
z:
	aA = base.I32_wrap_i64(w)
	if aA != 0 {
		goto P
	}
Q:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aj < 2 {
		D = U
		P = aj
		Q = w
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = bx
	W = d
	ak = aj
	al = w
	am = 1
	i = V
	q = W
	L = ak
	aV = al
	e = am
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < L {
		goto S
	}
	f = L
	x = aV
T:
	a1 = e << 1
	if a1 < f {
		V = q
		W = i
		ak = f
		al = x
		am = a1
		i = V
		q = W
		L = ak
		aV = al
		e = am
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q == aN {
		D = i
		P = f
		Q = x
		goto c
	}
	aO = base.I32_wrap_i64(f) * 24
	if aO == 0 {
		D = i
		P = f
		Q = x
		goto c
	}
	base.MemoryCopy(m, aN, q, aO)
	D = i
	P = f
	Q = x
c:
	by = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.B2i32(by == 0)
	ag = D
	aq = P
	ar = Q
	goto A
P:
	base.MemoryFill(m, d, int32(0), aA)
	goto Q
S:
	X = 0
	N = L
	an = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = N - an
	if e < aW {
		goto V
	}
	ao = aW
W:
	aX = N - (base.I64_extend32_s(ao) + an)
	B = base.I32_wrap_i64(ao)
	aB = 0
	aC = base.B2i32(aB < B)
	if e < aX {
		goto X
	}
	aY = aX
Y:
	C = base.I32_wrap_i64(aY)
	aD = 0
	if base.B2i32(aC == aB)&base.B2i32(C <= aD) == aD {
		goto Z
	}
	O = N
aa:
	aM = X + base.I32_wrap_i64(e)<<1
	ap = base.I64_extend_i32_s(aM)
	if ap < O {
		X = aM
		N = O
		an = ap
		goto U
	}
	f = O
	x = ap
	goto T
V:
	ao = e
	goto W
X:
	aY = e
	goto Y
Z:
	Y = 0
	aE = 24
	aF = X * aE
	Z = i + aF
	aG = Z + B*aE
	aa = base.B2i32(Y < C)
	r = Y
	s = Y
	ab = aC
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 24
	ac = s * aH
	ad = r * aH
	j = ac + (aF + q + ad)
	if aa&1 == 0 {
		goto f
	}
	if ab&1 == 0 {
		goto d
	}
	aI = Z + ad
	aZ = *(*int64)(unsafe.Add(a, uint32(aI)))
	aJ = aG + ac
	a0 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if aZ < a0 {
		goto f
	}
	if aZ != a0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	if b0 < bZ {
		goto d
	}
f:
	ae = Z + ad
	b1 = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b3
	t = r + 1
	u = s
ab:
	aK = base.B2i32(u < C)
	aL = base.B2i32(t < B)
	if t < B {
		aa = aK
		r = t
		s = u
		ab = aL
		goto e
	}
	if u < C {
		aa = aK
		r = t
		s = u
		ab = aL
		goto e
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = b7
	goto aa
d:
	af = aG + ac
	b4 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b6
	t = r
	u = s + 1
	goto ab
B:
	if E != 0 {
		aR = E
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	F = bA
	goto C
D:
	m.StepsLeft = b - 1
	bC = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		G = F
		H = ag
		I = d
		R = aq
		S = ar
		J = 2
		goto b
	}
	ah = bC
	goto E
F:
	bF = 18697960
	bG = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = bG - ah
	bH = 18697996
	bI = *(*int32)(unsafe.Add(a, _consts[22]))
	aP = bI - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aP
	aQ = aP
	goto G
I:
	bK = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = bK
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		G = ai
		H = ag
		I = d
		R = aq
		S = ar
		J = 3
		goto b
	}
	goto a
	goto a
}
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = K
	ad = K
	d = 0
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
	ac = be
	ad = bf
	d = dW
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
	Fn1793(m, c, O, N, at, -1)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == at {
		t = N
		u = c
		v = O
		w = ab
		x = ac
		y = ad
		A = d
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
	Fn1793(m, c, P, -1, af, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == af {
		t = P
		u = c
		v = ae
		w = j
		x = f
		y = g
		A = d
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
		x = f
		y = g
		A = I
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
	Fn1723(m, o)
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
	Fn1793(m, U, V, -1, aG, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == aG {
		t = V
		u = U
		v = l
		w = j
		x = f
		y = g
		A = ap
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
		x = f
		y = g
		A = J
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
	Fn1723(m, q)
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
		x = f
		y = g
		A = aa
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
	Fn1723(m, s)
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
func Fn3522(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = Fn3503(m, I, y)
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
	bM = Fn3503(m, K, L)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[31]))
	O = bQ
	goto I
J:
	m.StepsLeft = b - 1
	bS = Fn6068(m, c, O)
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
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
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
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	if aS == ci {
		ao = v
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, _consts[33]))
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
	cl = Fn8616(m, u, aU)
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
	cB = *(*int32)(unsafe.Add(a, _consts[34]))
	V = cB
	goto V
W:
	aZ = 0
	m.StepsLeft = b - 1
	cD = Fn8618(m, c, V, aZ, aZ)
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
	cH = Fn3503(m, c, d)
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
	cN = Fn3503(m, Y, c)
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
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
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
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	if Z == cU {
		av = Z
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	dh = Fn8617(m, ac, w, 140, ad)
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
	if dm != 3399 {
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
	do = Fn8618(m, w, 140, aA, D)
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
func Fn3581(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, b3, b4, b5, b6, b7, j, b8, b9, ca, cb, cc, cd, ce, c, d int32
	var aN, J, aO, v, A, cf, cg, ch, ci, cj, ck, cl, g, cm, cn, aP int32
	var co, K, e, cp, L, cq, aQ, B, cr, cs, ct, cu, cv, N, cw, cx int32
	var cy, cz, O, aR, aS, aT, cA, cB, cC, cD, cE, cF, cG, aU, cH, cI int32
	var an, aV, aW, aX, aY, aZ, cJ, P, cK, a0, Q, a1, R, cL, a2, cM int32
	var a3, a4, a5, a6, a7, cN, ao, ap, cO, a8, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, S, cX, cY, cZ, c0, a9, c1, ba, T, c2, bb, C, U, c3 int32
	var D, c4, c5, bc, c6, V, c7, c8, W, bd, be, bf, aq, X, c9, da int32
	var Y, db, Z, dc, bg, aa, dd, ar, w, bh, bi, bj, bk, as, bl, bm int32
	var bn, at, bo, bp, de, E, au, bq, br, bs, bt, df, bu, bv, bw, dg int32
	var av, bx, x, by, aw, ax, ab, ac, dh, di, dj, k, dk, bz, bA, bB int32
	var bC, y, bD, bE, dl, bF, F, dm, dn, ad, do, ae, dp, bG, af, dq int32
	var ay, z, bH, bI, bJ, bK, az, bL, bM, bN, aA, bO, bP, dr, G, aB int32
	var bQ, ds, ag, aC, aD, dt, du, dv, aE, dw, bR, bS, aF, bT, bU, dx int32
	var bV, h, f, H, i, dy, dz, ah, dA, dB, aG, dC, bW, dD, I, dE int32
	var ai, dF, bX, aj, dG, dH, aH, aI, ak, aJ, dI, dJ, bY, bZ, dK, aK int32
	var aL, dL, dM, al, am, dN, dO, dP, b0, b1, b2, dQ, dR, aM, dS, dT int32
	var dU, l, n, o, p, q, r, s, dV, dW, dX, dY, dZ, d0, t, d1 int32
	var d2, d3 int32
	u = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	c = l0
	d = l1
	aN = u
	J = u
	aO = u
	v = u
	A = u
n:
	cf = m.G1
	if cf == 2 {
		goto o
	}
	g = u
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	K = aN
	e = aO
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	L = K
t:
	cq = m.G1
	aQ = 0
	if base.B2i32(cq == aQ)|base.B2i32(g == aQ) != 0 {
		goto u
	}
v:
	a9 = L
w:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	T = a9
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
	C = T
	U = J
A:
	c3 = m.G1
	if c3 == 0 {
		goto B
	}
	D = U
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	V = C
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	be = V
	bf = D
G:
	aq = be
	X = bf
g:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	br = aq
I:
	bs = br
	bt = X
J:
	df = m.G1
	if df == 0 {
		goto K
	}
	bv = bs
	bw = bt
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	aw = bv
	ax = bw
	ab = v
	ac = A
N:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	k = ax
P:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	bA = aw
	bB = ab
R:
	bC = bA
	y = k
	bD = bB
	bE = ac
S:
	dl = m.G1
	if dl == 0 {
		goto T
	}
	ag = bC
	aC = bD
	aD = bE
U:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
	aE = ag
W:
	dw = m.G1
	if dw != 0 {
		goto X
	}
	bR = base.B2i32(aE == 0)
Y:
	bS = aE
	aF = y
	bT = aC
	bU = bR
Z:
	dx = m.G1
	if dx != 0 {
		goto aa
	}
	bV = aF
ab:
	h = bV
	f = aF
	H = bT
	i = bU
b:
	dy = m.G1
	if dy == 0 {
		goto ac
	}
	I = H
ad:
	dE = m.G1
	if dE == 0 {
		goto ae
	}
	ai = d
af:
	dF = m.G1
	if dF == 0 {
		goto ag
	}
	ak = ai
	aJ = f
ah:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto ai
	}
aj:
	bY = ak
	bZ = aJ
ak:
	dK = m.G1
	if dK == 0 {
		goto al
	}
	aK = bY
	aL = bZ
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
	al = c
	am = aK
ao:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 5) != 0 {
		goto ap
	}
aq:
	dP = m.G1
	if dP == 0 {
		goto ar
	}
	b0 = al
	b1 = am
	b2 = aL
as:
	dQ = m.G1
	if dQ == 0 {
		goto at
	}
	aM = b0
au:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto av
	}
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 28
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = b8
	d = ce
	aN = b9
	J = ca
	aO = cb
	v = cc
	A = cd
	goto n
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = s
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 28
	m.StepsLeft = b
	return
o:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	g = cl
	goto p
q:
	cn = m.G0
	aP = cn - 32
	m.G0 = aP
	co = *(*int32)(unsafe.Add(a, _consts[36]))
	K = co
	e = aP
	goto r
s:
	if K != 0 {
		a9 = K
		goto w
	}
	L = e + 24
	goto t
u:
	B = 0
	cr = m.G1
	if cr == 2 {
		goto ay
	}
	O = L
	aR = B
	aS = B
	aT = B
az:
	cA = m.G1
	if cA == 2 {
		goto aA
	}
	aU = B
aB:
	cH = m.G1
	if cH == 0 {
		goto aC
	}
	a0 = B
	Q = aR
	a1 = aS
	R = aT
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	ap = a1
aF:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(aU == a8) != 0 {
		goto aG
	}
h:
	cQ = m.G1
	if cQ == 0 {
		goto aH
	}
i:
	c0 = m.G1
	if c0 == 1 {
		l = c
		n = d
		o = L
		p = J
		q = v
		r = A
		s = 0
		goto a
	}
	goto v
ay:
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
	aR = cz
	aS = cx
	aT = cy
	goto az
aI:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	goto i
aA:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aU = cG
	goto aB
aC:
	cI = m.G0
	an = cI - 16
	m.G0 = an
	aV = *(*int32)(unsafe.Add(a, _consts[37]))
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	if aW != 0 {
		P = aW
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		P = aY
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	P = cJ
j:
	cK = *(*int32)(unsafe.Add(a, uint32(aV+44)))
	a0 = base.B2i32(P != cK)
	Q = an
	a1 = P
	R = aV
	goto aD
aE:
	if a0 == 0 {
		goto aJ
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a4 != 0 {
		ao = a4
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if a7 == a6 {
		ao = a6
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ao = cN
k:
	ap = ao
	goto aF
aJ:
	a2 = R + 48
	cM = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cM + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	goto h
aG:
	m.StepsLeft = b - 1
	Fn9079(m, ap, R, O)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aI
	}
	goto h
aH:
	m.G0 = Q + 16
	goto i
x:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ba
	T = base.B2i32(d == ba)
	goto y
z:
	if T != 0 {
		bs = T
		bt = J
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, _consts[39]))
	C = bb
	U = base.B2i32(bb == 0)
	goto A
B:
	if U != 0 {
		aq = C
		X = U
		goto g
	}
	D = e + 28
	goto C
D:
	m.StepsLeft = b - 1
	c5 = Fn7457(m, C, d, D)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c6 = m.G1
	if c6 == bc {
		l = c
		n = d
		o = C
		p = D
		q = v
		r = A
		s = bc
		goto a
	}
	V = c5
	goto E
F:
	c8 = base.B2i32(V == 0)
	if V == 0 {
		aq = c8
		X = D
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bd = base.B2i32(0 <= W)
	if 0 <= W {
		bC = bd
		y = W
		bD = v
		bE = A
		goto S
	}
	be = bd
	bf = W
	goto G
H:
	if d&3 == 0 {
		w = d
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if da == 0 {
		goto aK
	}
	Y = d + 1
	if Y&3 == 0 {
		w = Y
		goto c
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if db == 0 {
		E = Y
		goto d
	}
	Z = d + 2
	if Z&3 == 0 {
		w = Z
		goto c
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dc == 0 {
		E = Z
		goto d
	}
	bg = 3
	aa = d + bg
	if aa&bg == 0 {
		w = aa
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dd == 0 {
		E = aa
		goto d
	}
	ar = d + 4
	if ar&3 != 0 {
		E = ar
		goto d
	}
	w = ar
c:
	bh = w - 5
	bi = w - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	as = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = as
		goto aL
	}
	bn = bk
	at = as
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	de = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if de != 0 {
		bn = bp
		at = at + bo
		goto aM
	}
	E = bp
d:
	au = E - d
aN:
	bq = base.B2i32(uint32(au) <= 63)
	if uint32(au) <= 63 {
		bv = bq
		bw = X
		goto L
	}
	br = bq
	goto I
aK:
	au = 0
	goto aN
K:
	bu = -1
	h = bu
	f = bu
	H = v
	i = 0
	goto b
M:
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	bx = av + 1
	if 256 < bx {
		goto aO
	}
	x = bx
aP:
	by = base.B2i32(x < 0)
	if x < 0 {
		bS = by
		aF = x
		bT = av
		bU = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = x
	aw = by
	ax = x
	ab = av
	ac = 0
	goto N
aO:
	x = -2
	goto aP
O:
	m.StepsLeft = b - 1
	di = Fn3570(m, 18712124, ab, d, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		l = c
		n = d
		o = aw
		p = ax
		q = ab
		r = ac
		s = 2
		goto a
	}
	k = di
	goto P
Q:
	bz = base.B2i32(k < 0)
	if k < 0 {
		h = k
		f = k
		H = bz
		i = ac
		goto b
	}
	bA = k
	bB = bz
	goto R
T:
	bF = -1
	F = 0
	dm = base.B2i32(c == F)
	if c == F {
		h = bF
		f = y
		H = dm
		i = F
		goto b
	}
	if c&3 == 0 {
		z = c
		goto e
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dn == 0 {
		goto aQ
	}
	ad = c + 1
	if ad&3 == 0 {
		z = ad
		goto e
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if do == 0 {
		G = ad
		goto f
	}
	ae = c + 2
	if ae&3 == 0 {
		z = ae
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dp == 0 {
		G = ae
		goto f
	}
	bG = 3
	af = c + bG
	if af&bG == 0 {
		z = af
		goto e
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dq == 0 {
		G = af
		goto f
	}
	ay = c + 4
	if ay&3 != 0 {
		G = ay
		goto f
	}
	z = ay
e:
	bH = z - 5
	bI = z - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	az = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = az
		goto aR
	}
	bN = bK
	aA = az
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if dr != 0 {
		bN = bP
		aA = aA + bO
		goto aS
	}
	G = bP
f:
	aB = G - c
aT:
	bQ = base.B2i32(63 < uint32(aB))
	if 63 < uint32(aB) {
		h = bF
		f = y
		H = bQ
		i = F
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, _consts[39]))
	ag = ds
	aC = bQ
	aD = F
	goto U
aQ:
	aB = 0
	goto aT
V:
	m.StepsLeft = b - 1
	du = Fn7465(m, ag, c, y)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		l = c
		n = d
		o = ag
		p = y
		q = aC
		r = aD
		s = 3
		goto a
	}
	aE = du
	goto W
X:
	bR = aD
	goto Y
aa:
	bV = bS
	goto ab
ac:
	dz = *(*int32)(unsafe.Add(a, _consts[36]))
	if dz == 0 {
		goto aU
	}
aV:
	I = h + 3
	goto ad
aU:
	ah = *(*int32)(unsafe.Add(a, _consts[37]))
	dA = *(*int32)(unsafe.Add(a, uint32(ah+184)))
	dB = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	if dA == dB {
	}
	aG = ah + 48
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	bW = dC - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bW
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dD == 0 {
		goto aW
	}
aX:
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(ah+44))) = 0
	goto aX
ae:
	switch I {
	case 0:
		aK = d
		aL = f
		goto am
	case 1:
		b0 = c
		b1 = d
		b2 = f
		goto as
	default:
	}
	ai = base.B2i32(i == 0)
	goto af
ag:
	if ai != 0 {
		bY = ai
		bZ = f
		goto ak
	}
	bX = 0
	if f < bX {
		aH = f
		aI = bX
		goto l
	}
	aj = f & 16777215
	dG = *(*int32)(unsafe.Add(a, _consts[40]))
	if dG <= aj {
		aH = aj
		aI = 0
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[41])))
	aH = aj
	aI = dH
l:
	ak = aI
	aJ = aH
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3571(m, c, ak)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		l = c
		n = ak
		o = h
		p = aJ
		q = I
		r = i
		s = 4
		goto a
	}
	goto aj
al:
	m.G0 = e + 32
	m.StepsLeft = b
	return
an:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
	dM = *(*int32)(unsafe.Add(a, _consts[4]))
	al = e + 16
	am = dM
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3986(m, am, 16899355, al)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		l = al
		n = am
		o = h
		p = aL
		q = I
		r = i
		s = 5
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = 256
	dR = *(*int32)(unsafe.Add(a, _consts[38]))
	aM = dR
	goto au
av:
	m.StepsLeft = b - 1
	Fn3986(m, aM, 16968924, e)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		l = aM
		n = b1
		o = h
		p = b2
		q = I
		r = i
		s = 6
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, am, e, x int32
	var y, an, W, a7, a8, a9, ba, bb, bc, bd, g, be, bf, ao, D, h int32
	var bg, bh, bi, ap, X, bj, bk, bl, bm, bn, E, bo, bp, bq, br, i int32
	var F, aq, Y, bs, bt, bu, bv, bw, bx, by, Z, bz, bA, G, bB, ar int32
	var bC, bD, f, bE, aa, bF, bG, as, bH, bI, at, bJ, au, av, aw, bK int32
	var bL, bM, bN, bO, bP, H, bQ, bR, bS, ab, bT, ax, c, bU, ay, az int32
	var I, s, J, bV, aA, ac, bW, aB, bX, bY, aC, bZ, aD, d, t, b0 int32
	var aE, aF, aG, j, ad, b1, b2, b3, K, b4, b5, L, z, b6, b7, b8 int32
	var b9, ca, cb, N, cc, cd, ce, cf, O, ae, af, ag, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aH, aI, co, cp, aJ, cq, cr, cs, ct, cu, cv, cw int32
	var P, cx, cy, cz, aK, cA, k, cB, aL, ah, cC, cD, cE, A, B, u int32
	var C, cF, aM, Q, R, cG, aN, cH, cI, cJ, cK, cL, S, cM, cN, cO int32
	var cP, aO, T, ai, aj, cQ, cR, cS, cT, cU, cV, cW, aP, cX, cY, aQ int32
	var ak, aR, cZ, c0, aS, al, c1, aT, c2, c3, aU, c4, c5, c6, c7, c8 int32
	var c9, da, U, db, dc, dd, aV, de, v, df, dg, dh, di, l, n, o int32
	var p, q, dj, dk, dl, dm, dn, do, w, dp, dq, dr int32
	V = 0
	aW = m.G1
	if aW == 2 {
		goto j
	}
	am = l0
	e = l1
	x = l2
	y = l3
	an = l4
	W = V
k:
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	g = V
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	D = am
	h = an
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
q:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(g == ap) != 0 {
		goto r
	}
	ax = D
s:
	c = ax
f:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	I = x
	s = y
	J = W
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	ac = I
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	bY = m.G1
	if bY == 0 {
		goto a
	}
	aC = ac
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	d = aC
	t = J
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	j = s
	ad = t
D:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	K = c
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	L = d
	z = ad
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	k = K
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	ah = L
L:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	cE = m.G1
	if cE == 0 {
		goto a
	}
	A = k
	B = ah
	u = j
	C = z
c:
	cF = m.G1
	if cF == 0 {
		goto O
	}
	Q = A
	R = B
P:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	v = Q
R:
	df = m.G1
	if df == 0 {
		goto S
	}
T:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
a:
	di = m.G1
	if di == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = a1
	e = a6
	x = a2
	y = a3
	an = a4
	W = a5
	goto k
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = q
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	m.StepsLeft = b
	return 0
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	g = bd
	goto m
n:
	bf = m.G0
	ao = bf - 16
	m.G0 = ao
	D = 2
	h = ao
	goto o
p:
	switch x {
	case 0:
		c = D
		goto f
	case 1:
		goto W
	default:
	}
	goto q
W:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	c = bh
	goto f
r:
	X = 0
	bj = m.G1
	if bj == 2 {
		goto X
	}
	i = x
	F = y
	aq = X
	Y = X
Y:
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	Z = X
aa:
	bz = m.G1
	if bz == 0 {
		goto ab
	}
	G = aq
ac:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(Z == ar) != 0 {
		goto ad
	}
	f = G
ae:
	bE = m.G1
	if bE != 0 {
		goto af
	}
	aa = base.B2i32(i <= 0)
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(Z == 1) != 0 {
		goto aj
	}
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
d:
	bJ = m.G1
	if bJ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bT = m.G1
	if bT == 1 {
		l = D
		n = x
		o = y
		p = W
		q = 0
		goto b
	}
	ax = ab
	goto s
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = bo
	F = br
	aq = bp
	Y = bq
	goto Y
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = av
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	ab = 0
	goto e
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Z = by
	goto aa
ab:
	bA = *(*int32)(unsafe.Add(a, _consts[42]))
	G = bA
	goto ac
ad:
	m.StepsLeft = b - 1
	bC = Fn3056(m, G, i)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		au = G
		av = Y
		aw = 0
		goto g
	}
	f = bC
	goto ae
af:
	aa = Y
	goto ag
ah:
	if aa != 0 {
		goto d
	}
	if F == 0 {
		goto d
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3060(m, f, 0, i, F, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		au = f
		av = aa
		aw = as
		goto g
	}
	goto ak
al:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at&-4161537 | i<<15
	ab = f
	goto e
am:
	ab = f
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	ay = e + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = ay
	s = az
	J = base.B2i32(az != 10)
	goto u
v:
	if J != 0 {
		aC = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	if c == 0 {
		goto a
	}
	aA = c & 3
	if aA != 0 {
		goto a
	}
	ac = aA
	goto w
x:
	m.StepsLeft = b - 1
	Fn4460(m, e, c)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bX = m.G1
	if bX == aB {
		l = c
		n = ac
		o = s
		p = J
		q = aB
		goto b
	}
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = aD
	t = base.B2i32(aD&255 == 14)
	goto B
C:
	if t == 0 {
		goto an
	}
	aG = t
ao:
	j = e + 4
	ad = aG
	goto D
an:
	if d == 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	if d&3 != 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = base.B2i32(aE&31 != 20)
	if aE&31 != 20 {
		A = c
		B = d
		u = s
		C = aF
		goto c
	}
	aG = aF
	goto ao
E:
	m.StepsLeft = b - 1
	b2 = Fn7925(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		l = c
		n = d
		o = j
		p = ad
		q = 2
		goto b
	}
	K = b2
	goto F
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	L = b5
	z = h + 12
	goto H
I:
	b7 = m.G1
	if b7 == 2 {
		goto ap
	}
	O = L
	ae = K
	af = 1
	ag = z
aq:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	aH = 0
as:
	if base.B2i32(cg == 0)|base.B2i32(aH == 0) != 0 {
		goto at
	}
	aJ = O
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cA = m.G1
	if cA == 1 {
		l = K
		n = L
		o = j
		p = z
		q = 3
		goto b
	}
	k = aK
	goto J
ap:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cc
	ae = cd
	af = ce
	ag = cf
	goto aq
aw:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aI
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ag
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aK = 0
	goto h
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aH = cn
	goto as
at:
	aI = 0
	m.StepsLeft = b - 1
	co = Fn8642(m, O, ae, af, ag, aI)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aw
	}
	aJ = co
	goto au
av:
	aK = aJ
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k == 0 {
		goto a
	}
	aL = k & 3
	if aL != 0 {
		goto a
	}
	ah = aL
	goto L
M:
	m.StepsLeft = b - 1
	Fn4460(m, e, k)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		l = k
		n = ah
		o = j
		p = z
		q = 4
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	aM = 4
	Q = h + aM
	R = e + aM
	goto P
Q:
	aN = 2
	cH = m.G1
	if cH == aN {
		goto ax
	}
	aO = V
	T = aN
	ai = Q
	aj = u
ay:
	cQ = m.G1
	if cQ == 2 {
		goto az
	}
	aP = 0
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	al = aO
aC:
	c1 = m.G1
	aT = 0
	if base.B2i32(c1 == aT)|base.B2i32(aP == aT) != 0 {
		goto aD
	}
	aU = T
aE:
	c4 = m.G1
	if c4 == 0 {
		aV = aU
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		l = Q
		n = R
		o = u
		p = C
		q = 5
		goto b
	}
	v = aV
	goto R
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aO = cP
	T = cM
	ai = cN
	aj = cO
	goto ay
aF:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	aV = 0
	goto i
az:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aP = cW
	goto aA
aB:
	cY = m.G0
	aQ = 16
	ak = cY - aQ
	m.G0 = ak
	aR = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aR
	cZ = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	c0 = Fn8580(m, cZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aQ
	if c0 != 0 {
		goto aG
	}
	aS = 1
aH:
	al = aS
	goto aC
aG:
	aS = 4
	goto aH
aD:
	m.StepsLeft = b - 1
	c2 = Fn8768(m, T, ai, aj, al)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aF
	}
	aU = c2
	goto aE
S:
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	if v == 0 {
		goto a
	}
	if v&3 != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn4460(m, e, v)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		l = v
		n = R
		o = u
		p = C
		q = 6
		goto b
	}
	goto a
V:
	m.G0 = h + 16
	m.StepsLeft = b
	return 2
}
func Fn3820(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bQ, bR, bS, bT, bU, u, bV, bW, bX, bY, bZ, b0, b1, c, a8 int32
	var G, v, H, I, w, b2, b3, b4, b5, b6, b7, b8, h, b9, y, ca int32
	var cb, a9, ba, aw, J, K, cc, L, bb, ax, ay, az, cd, bc, ce, cf int32
	var bd, be, cg, X, ch, z, bf, d, aA, i, e, f, Y, ci, cj, aB int32
	var g, ck, bg, cl, cm, Z, cn, bh, co, bi, cp, bj, bk, aa, aC, aD int32
	var cq, cr, cs, ct, cu, cv, cw, cx, aE, cy, cz, cA, cB, cC, cD, cE int32
	var bl, cF, bm, bn, cG, aF, cH, bo, cI, cJ, cK, cL, cM, cN, cO, bp int32
	var cP, cQ, cR, cS, cT, bq, cU, cV, j, aG, aH, cW, cX, br, bs, aI int32
	var A, B, cY, ab, aJ, aK, cZ, c0, c1, ac, c2, c3, ad, ae, c4, bt int32
	var aL, c5, c6, c7, c8, c9, af, da, db, dc, dd, N, O, bu, bv, de int32
	var df, dg, dh, di, dj, dk, ag, dl, dm, bw, dn, do, ah, C, dp, ai int32
	var D, dq, dr, ds, E, aj, ak, dt, P, du, bx, al, dv, dw, aM, dx int32
	var by, aN, dy, am, dz, dA, bz, dB, bA, bB, bC, dC, aO, an, aP, dD int32
	var dE, dF, aQ, aR, aS, aT, dG, dH, dI, dJ, dK, dL, ao, dM, dN, dO int32
	var dP, aU, bD, bE, bF, bG, dQ, bH, ap, aq, Q, ar, as, at, dR, F int32
	var R, S, T, U, V, W, dS, dT, dU, bI, aV, aW, aX, aY, aZ, a0 int32
	var dV, dW, au, dX, dY, dZ, av, a1, a2, a3, a4, a5, a6, d0, d1, d2 int32
	var bJ, bK, bL, bM, bN, bO, bP, d3, d4, a7, d5, d6, d7, k, l, n int32
	var o, p, q, r, s, d8, d9, ea, eb, ec, ed, x, ee, ef, eg int32
	t = 0
	bQ = m.G1
	if bQ == 2 {
		goto g
	}
	c = l0
	a8 = t
	G = t
	v = t
	H = t
	I = t
	w = t
h:
	b2 = m.G1
	if b2 == 2 {
		goto i
	}
	h = t
j:
	b9 = m.G1
	if b9 != 0 {
		goto k
	}
	y = base.B2i32(c == 0)
l:
	ca = m.G1
	if ca == 0 {
		goto m
	}
	aw = y
	J = G
	K = H
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	ay = aw
	az = I
p:
	cd = m.G1
	bc = 0
	if base.B2i32(cd == bc)|base.B2i32(h == bc) != 0 {
		goto q
	}
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	bd = ay
	be = az
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	d = bd
	aA = J
	i = v
	e = K
	f = be
	Y = w
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aB = aA
	g = Y
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	Z = aB
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	aa = c
	aC = d
	aD = Z
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	j = aa
	aG = aC
	aH = aD
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	aI = aG
	A = aH
	B = e
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	aK = aI
J:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	ac = aK
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	ae = f
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
R:
	aU = j
	bD = ac
	bE = A
	bF = B
	bG = ae
S:
	dQ = m.G1
	if dQ != 0 {
		goto T
	}
	bH = aU
U:
	ap = aU
	aq = bD
	Q = bH
	ar = bF
	as = bG
	at = g
b:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	F = ap
	R = aq
	S = Q
	T = i
	U = ar
	V = as
	W = at
c:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	dU = m.G1
	if dU == 0 {
		goto Y
	}
	bI = F
	aV = R
	aW = S
	aX = T
	aY = U
	aZ = V
	a0 = W
Z:
	dV = m.G1
	if dV == 0 {
		goto aa
	}
	au = bI
ab:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
ad:
	dZ = m.G1
	if dZ == 0 {
		goto ae
	}
	av = au
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
af:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if d2 == 0 {
		goto ai
	}
	bJ = av
	bK = a1
	bL = a2
	bM = a3
	bN = a4
	bO = a5
	bP = a6
aj:
	d3 = m.G1
	if d3 == 0 {
		goto ak
	}
	a7 = bJ
al:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 7) != 0 {
		goto am
	}
an:
	d7 = m.G1
	if d7 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 28
	bU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	c = bV
	a8 = bW
	G = bX
	v = b1
	H = bY
	I = bZ
	w = b0
	goto h
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = s
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 28
	m.StepsLeft = b
	return 0
i:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	h = b8
	goto j
k:
	y = a8
	goto l
m:
	if y != 0 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	if c&3 != 0 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ba = a9 & -2
	aw = ba
	J = a9
	K = ba
	goto n
o:
	L = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.B2i32(L == 17964644)
	if L == 17964644 {
		bd = L
		be = bb
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ax != 0 {
		L = ax
		goto ap
	}
	ay = ax
	az = bb
	goto p
q:
	m.StepsLeft = b - 1
	Fn4012(m, K, 17964644)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = c
		l = ay
		n = J
		o = v
		p = K
		q = az
		r = w
		s = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = c + 20
	if J&1 == 0 {
		goto aq
	}
	z = X
ar:
	if z == 0 {
		bI = c
		aV = z
		aW = J
		aX = v
		aY = K
		aZ = X
		a0 = w
		goto Z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[43]))))
	d = z
	aA = 0
	i = bf & 16
	e = bf
	f = X
	Y = z + 49380
	goto v
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	z = ch
	goto ar
w:
	if i != 0 {
		ap = c
		aq = d
		Q = aA
		ar = e
		as = f
		at = Y
		goto b
	}
	cj = e | 16
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cj)
	aB = c
	g = e & 3
	goto x
y:
	switch g {
	case 0:
		goto as
	default:
	case 3:
		ap = c
		aq = d
		Q = aB
		ar = e
		as = f
		at = g
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[35]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+24)))
	Z = base.B2i32(cm != d)
	goto z
as:
	bg = e | 19
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = uint8(bg)
	aU = c
	bD = d
	bE = bg
	bF = e
	bG = f
	goto S
A:
	if Z != 0 {
		j = c
		aG = d
		aH = Z
		goto F
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))))
	co = base.B2i32(bh&16 == 0)
	if bh&16 == 0 {
		ap = co
		aq = d
		Q = c
		ar = e
		as = f
		at = g
		goto b
	}
	bi = 76
	cp = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(cp+24)))
	bk = bj + bi
	*(*int32)(unsafe.Add(a, uint32(bk))) = 5
	aa = bj
	aC = bk
	aD = c
	goto B
C:
	cr = m.G1
	if cr == 2 {
		goto at
	}
	aE = aa
au:
	cy = m.G1
	if cy == 2 {
		goto av
	}
	bl = 0
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	aF = aE
ay:
	cH = m.G1
	bo = 0
	if base.B2i32(cH == bo)|base.B2i32(bl == bo) != 0 {
		goto az
	}
aA:
	cJ = m.G1
	if cJ == 0 {
		goto aB
	}
aC:
	bq = 1
	cU = m.G1
	if cU == bq {
		k = aa
		l = aC
		n = aD
		o = i
		p = e
		q = f
		r = g
		s = bq
		goto a
	}
	goto D
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aE = cx
	goto au
aD:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + bp
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aF
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + bp
	goto aC
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bl = cE
	goto aw
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(bm+16))) = bn
	cG = *(*int32)(unsafe.Add(a, uint32(bm+bn)))
	aF = cG
	goto ay
az:
	m.StepsLeft = b - 1
	Fn9654(m, aF)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if cX&31 != 12 {
		av = j
		a1 = aG
		a2 = aH
		a3 = i
		a4 = e
		a5 = f
		a6 = g
		goto af
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bs = br & -2
	aI = bs
	A = br
	B = bs
	goto H
I:
	ab = aI
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17964644 {
		ac = ab
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aJ != 0 {
		ab = aJ
		goto aE
	}
	aK = aJ
	goto J
K:
	m.StepsLeft = b - 1
	Fn4012(m, B, 17964644)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = j
		l = aK
		n = A
		o = i
		p = B
		q = f
		r = g
		s = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if A&1 == 0 {
		goto aF
	}
	ad = f
aG:
	if ad == 0 {
		bJ = j
		bK = ac
		bL = A
		bM = i
		bN = B
		bO = ad
		bP = g
		goto aj
	}
	ae = ad
	goto P
aF:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = c3
	goto aG
Q:
	bt = 2
	aL = 0
	c5 = m.G1
	if c5 == bt {
		goto aH
	}
	N = ae
	O = bt
	bu = aL
	bv = aL
aI:
	de = m.G1
	if de == 2 {
		goto aJ
	}
	ag = aL
aK:
	dl = m.G1
	if dl == 0 {
		goto aL
	}
	ah = bu
	C = bv
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	E = N
	aj = O
	ak = ah
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	P = aj
aQ:
	du = m.G1
	bx = 0
	if base.B2i32(du == bx)|base.B2i32(ag == bx) != 0 {
		goto aR
	}
	aM = ak
aS:
	dx = m.G1
	if dx == 0 {
		bB = P
		bC = aM
		goto aT
	}
	by = P
	aN = aM
aU:
	dy = m.G1
	if dy != 0 {
		goto aV
	}
	am = C + 12
aW:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ag == 1) != 0 {
		goto aX
	}
	bA = aN
aY:
	bB = am
	bC = bA
aT:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
	aO = E
	an = bB
	aP = bC
e:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ag == 2) != 0 {
		goto a0
	}
a1:
	dF = m.G1
	if dF == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dP = m.G1
	if dP == 1 {
		k = j
		l = ac
		n = A
		o = i
		p = B
		q = ae
		r = g
		s = 3
		goto a
	}
	goto R
aH:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	db = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	N = da
	O = dd
	bu = db
	bv = dc
	goto aI
d:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aT
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	goto f
aJ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ag = dk
	goto aK
aL:
	dm = m.G0
	bw = dm - 16
	m.G0 = bw
	dn = *(*int32)(unsafe.Add(a, _consts[35]))
	do = *(*int32)(unsafe.Add(a, uint32(dn+24)))
	ah = base.B2i32(do == N)
	C = bw
	goto aM
aN:
	if ah != 0 {
		aO = N
		an = O
		aP = ah
		goto e
	}
	ai = N
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(C)+12)) = O
		ds = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[43]))))
		E = ai
		aj = base.B2i32(ds&7 != 2)
		ak = D
		goto aO
	}
	dq = *(*int32)(unsafe.Add(a, _consts[35]))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+24)))
	if D != dr {
		ai = D
		goto a3
	}
	aO = D
	an = O
	aP = D
	goto e
aP:
	if aj != 0 {
		by = aj
		aN = ak
		goto aU
	}
	P = C + 12
	goto aQ
aR:
	al = 0
	m.StepsLeft = b - 1
	dv = Fn3795(m, E, -1, P, al, al, al)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aQ = E
		aR = P
		aS = ak
		aT = al
		goto d
	}
	aM = dv
	goto aS
aV:
	am = by
	goto aW
aX:
	m.StepsLeft = b - 1
	dA = Fn3806(m, E, -1, am, 0)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dB = m.G1
	if dB == bz {
		aQ = E
		aR = am
		aS = aN
		aT = bz
		goto d
	}
	bA = dA
	goto aY
aZ:
	m.G0 = C + 16
	goto f
a0:
	m.StepsLeft = b - 1
	Fn4115(m, an)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aQ = aO
		aR = an
		aS = aP
		aT = 2
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bH = bE
	goto U
V:
	m.StepsLeft = b
	return Q
W:
	m.StepsLeft = b - 1
	Fn4013(m, F, 16831107)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		k = F
		l = R
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dW = *(*int32)(unsafe.Add(a, _consts[45]))
	au = dW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3986(m, au, 16831016, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		k = au
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn4013(m, av, 16831107)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		k = av
		l = a1
		n = a2
		o = a3
		p = a4
		q = a5
		r = a6
		s = 6
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d4 = *(*int32)(unsafe.Add(a, _consts[45]))
	a7 = d4
	goto al
am:
	m.StepsLeft = b - 1
	Fn3986(m, a7, 16831016, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = a7
		l = bK
		n = bL
		o = bM
		p = bN
		q = bO
		r = bP
		s = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if ag == 17964644 {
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
	Fn4012(m, j, 17964644)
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
	bP = Fn9052(m, g, I, J, ai, ai, w)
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
	cf = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cg = Fn4572(m, 24)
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
	cj = Fn4456(m, y, 8199, 24)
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
	aN = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	Q = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	co = Fn4455(m, Q, P, 7, 24)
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
	cs = Fn4530(m, 0, 4)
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
	cJ = Fn9045(m, g, n, o, R, aV, aV)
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
	cO = Fn9047(m, S)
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
	Fn4013(m, r, 16831107)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[45]))
	au = c7
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, au, 16831016, 0)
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
func Fn3822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if ag == 17964644 {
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
	Fn4012(m, j, 17964644)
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
	bP = Fn9052(m, g, I, J, ai, ai, w)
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
	cf = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cg = Fn4572(m, 24)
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
	cj = Fn4456(m, y, 8199, 24)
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
	aN = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	Q = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	co = Fn4455(m, Q, P, 7, 24)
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
	cs = Fn4530(m, 0, 4)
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
	cJ = Fn9045(m, g, n, o, R, aV, aV)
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
	cO = Fn9050(m, S)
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
	Fn4013(m, r, 16831107)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[45]))
	au = c7
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, au, 16831016, 0)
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
func Fn4205(m *base.Module, l0 int32) int32 {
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
	Fn7557(m, c)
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
	w = 17966560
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
	Fn4012(m, aa, w)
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
	Fn4013(m, t, az)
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
	bF = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn4460(m, c, f)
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
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn3986(m, af, 16993855, d)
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
	Fn4096(m, c)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = d4
	goto aY
aZ:
	bP = 0
	m.StepsLeft = b - 1
	Fn3986(m, aN, 16778589, bP)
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
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(em) <= uint32(L) {
		aT = ai
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3986(m, ah, 16994003, ak)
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
	bV = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bV
	ez = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	bW = Fn8598(m, ez)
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
	aZ = 2353
	a0 = al
	a1 = 2354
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
	b1 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b1
	a3 = b1
	a4 = a2
	goto bj
bk:
	m.StepsLeft = b - 1
	eZ = Fn4142(m, a3, aZ, a0, a1, ap)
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
	fl = Fn7560(m, au, R, S)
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
	be = 16825604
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
	fG = Fn4085(m, av, be)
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
	Fn4115(m, bg)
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
func Fn4476(m *base.Module, l0 int32, l1 int32) {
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
	bx = Fn7468(m, x, l, n)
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
	Fn4653(m, A, B, z)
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
	Fn4006(m, 16892016, 0)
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
func Fn4478(m *base.Module, l0 int32) {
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
func Fn4638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a5, a6, a7, a8, a9, ag, ba, bb, Q, R, bc, bd, be, bf, bg int32
	var bh, bi, bj, ah, bk, bl, bm, bn, bo, h, bp, bq, br, bs, bt, ai int32
	var v, c, aj, i, bu, bv, bw, bx, by, bz, bA, e, bB, bC, ak, w int32
	var d, bD, al, x, am, y, S, bE, an, T, bF, ao, bG, bH, U, ap int32
	var z, bI, V, aq, bJ, A, W, ar, bK, j, X, bL, bM, as, bN, bO int32
	var bP, bQ, at, bR, au, k, l, bS, av, bT, bU, aw, Y, ax, bV, ay int32
	var bW, az, aA, aB, Z, f, bX, bY, bZ, B, b0, aC, b1, aa, C, b2 int32
	var D, b3, n, b4, b5, b6, b7, b8, E, b9, ca, cb, cc, F, aD, aE int32
	var aF, cd, ce, cf, cg, ch, ci, cj, aG, ck, cl, ab, aH, aI, aJ, aK int32
	var aL, cm, G, cn, aM, H, aN, I, co, aO, cp, aP, aQ, aR, aS, aT int32
	var cq, ac, ad, cr, aU, cs, ct, cu, cv, cw, cx, cy, cz, J, cA, cB int32
	var cC, cD, cE, cF, aV, K, cG, cH, L, N, cI, cJ, cK, cL, cM, O int32
	var cN, cO, ae, cP, aW, cQ, cR, o, aX, P, aY, aZ, a0, a1, cS, cT int32
	var af, cU, cV, cW, p, q, r, s, t, cX, cY, cZ, c0, c1, c2, u int32
	var c3, c4, c5, a2, c6, a3, c7, c8, c9, da, db, dc, dd, a4, de, df int32
	var dg int32
	_ = cJ
	g = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	Q = l0
	R = l1
j:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto k
	}
	ah = 0
l:
	if base.B2i32(bc == 0)|base.B2i32(ah == 0) != 0 {
		goto m
	}
	a3 = Q
n:
	c7 = m.G1
	if c7 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Q = ba
	R = bb
	goto j
p:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Q
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = R
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	m.StepsLeft = b
	return 0
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto l
m:
	bk = m.G1
	if bk == 2 {
		goto q
	}
	ai = g
	v = g
	c = R
	aj = g
	i = g
r:
	bu = m.G1
	if bu == 2 {
		goto s
	}
	e = g
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	w = ai
	d = aj
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	y = w
	S = v
x:
	bE = m.G1
	if y != 0 {
		goto y
	}
	an = 1
z:
	T = 0
	bF = m.G1
	if base.B2i32(bF == T)|base.B2i32(e == T) != 0 {
		goto A
	}
	ao = T
B:
	if ao != 0 {
		goto C
	}
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	k = y
	l = S
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	aw = k
	Y = l
	ax = i
I:
	bV = m.G1
	if bV != 0 {
		goto J
	}
	ay = Y + 328
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = ay
	aA = bW
K:
	aB = az
	Z = ax
	f = aA
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	B = aB
N:
	b0 = m.G1
	if b0 == 0 {
		goto O
	}
	aa = B
	C = Z
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	D = aa
R:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
T:
	cE = m.G1
	if cE == 0 {
		goto U
	}
	aV = D
V:
	K = aV
W:
	cG = m.G1
	if cG == 0 {
		goto X
	}
	L = f
	N = C
Y:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
aa:
	cL = m.G1
	if cL == 0 {
		goto ab
	}
	aZ = K
	a0 = L
	a1 = N
ac:
	cS = m.G1
	if cS == 0 {
		goto ad
	}
	af = c
ae:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	cW = m.G1
	if cW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c6 = m.G1
	if c6 == 1 {
		goto p
	}
	a3 = a2
	goto n
q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = bt
	v = bq
	c = bp
	aj = br
	i = bs
	goto r
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = t
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	a2 = 0
	goto c
s:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto t
u:
	bC = m.G0
	ak = bC - 16
	m.G0 = ak
	w = base.B2i32(c == 0)
	d = ak
	goto v
w:
	if w != 0 {
		k = w
		l = v
		goto b
	}
	al = c & 3
	if al != 0 {
		k = al
		l = v
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	am = x & 2048
	if am != 0 {
		k = am
		l = x
		goto b
	}
	y = base.B2i32(x&16415 != 16389)
	S = x
	goto x
y:
	an = bE
	goto z
A:
	ao = an
	goto B
C:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = y
		q = S
		r = c
		s = i
		t = 0
		goto a
	}
	goto D
E:
	U = 0
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	if ap == U {
		goto ai
	}
	A = ap
	W = i
aj:
	if A != 0 {
		goto ak
	}
al:
	j = A
	X = W
d:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bL == 1 {
		goto am
	}
an:
	if j == 0 {
		goto ao
	}
	at = j + 328
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bR
aq:
	aB = j
	Z = X
	f = au
	goto L
ai:
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	bI = base.B2i32(z == 0)
	if z == 0 {
		j = U
		X = bI
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aq = base.B2i32(V == 0)
	if V == 0 {
		j = U
		X = aq
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V+12)))
	A = bJ
	W = aq
	goto aj
ak:
	ar = *(*int32)(unsafe.Add(a, _consts[47]))
	bK = base.B2i32(ar == 0)
	if ar == 0 {
		aw = bK
		Y = A
		ax = W
		goto I
	}
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, _consts[37]))
	as = bM + 616
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if bN != 0 {
		at = as
		goto ap
	}
	goto an
ao:
	bO = *(*int32)(unsafe.Add(a, _consts[37]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+32)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+328)))
	au = bQ
	goto aq
F:
	m.StepsLeft = b - 1
	Fn4096(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bT = m.G1
	if bT == av {
		p = k
		q = l
		r = c
		s = i
		t = av
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	az = aw
	aA = Y
	goto K
M:
	bY = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+36)))
	B = base.B2i32(f != bZ)
	goto N
O:
	if B != 0 {
		aZ = B
		a0 = f
		a1 = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	b1 = *(*int32)(unsafe.Add(a, _consts[36]))
	aa = aC
	C = b1
	goto P
Q:
	if C != 0 {
		K = aa
		goto W
	}
	D = d + 12
	goto R
S:
	n = 0
	b4 = m.G1
	if b4 == 2 {
		goto ar
	}
	F = D
	aD = n
	aE = n
	aF = n
as:
	cd = m.G1
	if cd == 2 {
		goto at
	}
	aG = n
au:
	ck = m.G1
	if ck == 0 {
		goto av
	}
	aM = n
	H = aD
	aN = aE
	I = aF
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	ad = aN
ay:
	cr = m.G1
	aU = 0
	if base.B2i32(cr == aU)|base.B2i32(aG == aU) != 0 {
		goto az
	}
e:
	ct = m.G1
	if ct == 0 {
		goto aA
	}
f:
	cD = m.G1
	if cD == 1 {
		p = D
		q = f
		r = c
		s = C
		t = 2
		goto a
	}
	goto T
ar:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = b9
	aD = cc
	aE = ca
	aF = cb
	goto as
aB:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	goto f
at:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aG = cj
	goto au
av:
	cl = m.G0
	ab = cl - 16
	m.G0 = ab
	aH = *(*int32)(unsafe.Add(a, _consts[37]))
	aI = *(*int32)(unsafe.Add(a, _consts[36]))
	if aI != 0 {
		G = aI
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aJ
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if aL == aK {
		G = aK
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	G = cm
g:
	cn = *(*int32)(unsafe.Add(a, uint32(aH+44)))
	aM = base.B2i32(G != cn)
	H = ab
	aN = G
	I = aH
	goto aw
ax:
	if aM == 0 {
		goto aC
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if aQ != 0 {
		ac = aQ
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aR
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	if aT == aS {
		ac = aS
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	ac = cq
h:
	ad = ac
	goto ay
aC:
	aO = I + 48
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cp + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	goto e
az:
	m.StepsLeft = b - 1
	Fn9079(m, ad, I, F)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aB
	}
	goto e
aA:
	m.G0 = H + 16
	goto f
U:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = cF
	goto V
X:
	cH = *(*int32)(unsafe.Add(a, uint32(f+556)))
	L = d + 8
	N = cH
	goto Y
Z:
	m.StepsLeft = b - 1
	cJ = Fn7468(m, N, L, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		p = K
		q = L
		r = c
		s = N
		t = 3
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	cM = *(*int32)(unsafe.Add(a, _consts[36]))
	if cM == 0 {
		goto aD
	}
aE:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cR
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = o & -129
	if o != aX {
		goto aG
	}
aH:
	m.G0 = d + 16
	a2 = c
	goto c
aD:
	O = *(*int32)(unsafe.Add(a, _consts[37]))
	cN = *(*int32)(unsafe.Add(a, uint32(O+184)))
	cO = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if cN == cO {
	}
	ae = O + 48
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = cP - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aW
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cQ == 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	*(*int32)(unsafe.Add(a, uint32(O+44))) = 0
	goto aJ
aG:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == P {
		goto aK
	}
	aY = P
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if P != o {
		o = P
		goto aF
	}
	goto aH
aK:
	aY = aX
	goto aL
ad:
	cT = *(*int32)(unsafe.Add(a, _consts[48]))
	af = cT
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3986(m, af, 16821405, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = aZ
		q = a0
		r = af
		s = a1
		t = 4
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b
	return a3
}
func Fn4647(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, a6, aw, a7, ax, X, k, l, n, o, p, q, r, cq int32
	var cr, cs, ct, cu, cv, cw, j, cx, cy, a8, L, f, cz, a9, E, cA int32
	var cB, cC, cD, cE, N, cF, cG, cH, cI, cJ, Y, ba, bb, bc, bd, cK int32
	var cL, cM, cN, cO, cP, cQ, Z, cR, cS, be, bf, bg, ay, cT, cU, O int32
	var P, Q, aa, cV, bh, ab, cW, bi, cX, cY, R, cZ, bj, F, bk, c0 int32
	var bl, ac, c1, c2, bm, c3, G, c4, az, c5, bn, c6, c7, aA, c8, c9 int32
	var bo, da, aB, aC, aD, aE, db, dc, dd, de, df, dg, S, dh, di, dj int32
	var bp, dk, h, dl, bq, ad, dm, aF, br, dn, ae, aG, do, af, aH, dp int32
	var dq, bs, dr, ds, dt, du, bt, dv, bu, dw, bv, aI, dx, c, aJ, bw int32
	var dy, bx, dz, ag, i, dA, ah, dB, dC, dD, dE, dF, T, dG, dH, dI int32
	var dJ, dK, aK, ai, by, aL, bz, dL, dM, dN, dO, dP, dQ, dR, aM, dS int32
	var bA, aN, aO, aP, dT, bB, dU, dV, H, dW, bC, dX, dY, bD, aQ, dZ int32
	var bE, d0, d1, bF, bG, bH, d2, d3, d4, d5, d6, d7, U, d8, d9, ea int32
	var bI, bJ, eb, aj, ec, ed, ee, aR, ef, bK, eg, eh, ei, ej, ek, aS int32
	var el, em, en, ak, aT, bL, eo, ep, eq, er, es, et, eu, bM, ev, ew int32
	var aU, ex, bN, bO, ey, ez, bP, eA, eB, eC, eD, eE, eF, eG, aV, eH int32
	var eI, eJ, bQ, eK, al, eL, eM, eN, bR, eO, bS, am, an, ao, ap, aq int32
	var ar, as, bT, I, eP, eQ, eR, bU, eS, eT, eU, aW, at, bV, eV, bW int32
	var bX, aX, J, eW, au, eX, eY, eZ, e0, e1, V, e2, e3, e4, e5, e6 int32
	var aY, av, bY, aZ, bZ, e7, e8, e9, fa, fb, fc, fd, a0, fe, b0, a1 int32
	var a2, a3, ff, b1, fg, fh, K, fi, b2, fj, fk, b3, a4, fl, b4, fm int32
	var fn, b5, b6, b7, fo, fp, fq, fr, fs, ft, W, fu, fv, fw, b8, fx int32
	var a5, fy, fz, fA, fB, fC, fD, s, t, u, v, w, x, y, z, A int32
	var B, C, D, fE, fF, fG, fH, fI, fJ, g, fK, fL, fM int32
	var fN, fO float64
	var fP int64
	_ = fz
	d = 0
	b9 = m.G1
	if b9 == 2 {
		goto l
	}
	a6 = l0
	aw = d
	a7 = d
	ax = d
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
	L = a6
	f = a7
q:
	cz = m.G1
	a9 = 0
	if base.B2i32(cz == a9)|base.B2i32(j == a9) != 0 {
		goto r
	}
	h = ax
s:
	dl = m.G1
	if dl == 0 {
		goto t
	}
	c = L
	aJ = aw
	bw = X
u:
	dy = m.G1
	if dy == 0 {
		goto v
	}
	ag = aJ
	i = bw
w:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	aj = ag
y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aR = aj
A:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	al = aR
C:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
	bR = al
E:
	eO = m.G1
	if eO == 0 {
		goto F
	}
	bS = bR
	am = k
	an = l
	ao = n
	ap = o
	aq = p
	ar = q
	as = r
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
	aX = bT
	J = I
J:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(j == 5) != 0 {
		goto K
	}
	a5 = aX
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
	a6 = ce
	aw = cp
	a7 = cf
	ax = cg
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
	a8 = cy + -64
	m.G0 = a8
	L = 0
	f = a8
	goto q
r:
	E = 0
	cA = m.G1
	if cA == 2 {
		goto Q
	}
	Y = E
	ba = E
	bb = E
	bc = E
	bd = E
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
	O = ba
	P = bb
	Q = bc
	aa = bd
V:
	cV = m.G1
	if cV == 0 {
		goto W
	}
	ab = Y
X:
	cW = m.G1
	bi = 0
	if base.B2i32(cW == bi)|base.B2i32(Z == bi) != 0 {
		goto Y
	}
	R = O
Z:
	cZ = m.G1
	if cZ == 0 {
		goto aa
	}
	F = ab
	bk = R
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ac = bk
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
	az = P
ah:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(Z == 2) != 0 {
		goto ai
	}
	aA = F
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
		t = aw
		u = ax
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
	ba = cJ
	bb = cG
	bc = cH
	bd = cI
	goto R
c:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aE
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aB
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aD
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
	be = cS - 16
	m.G0 = be
	bf = Y + 17
	bg = 24
	if uint32(bg) < uint32(bf) {
		goto ao
	}
	ay = bg
ap:
	m.StepsLeft = b - 1
	cT = Fn4572(m, ay)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	O = base.B2i32(cT == 0)
	P = ay
	Q = be
	aa = cU
	goto V
ao:
	ay = bf
	goto ap
W:
	if O != 0 {
		F = Y
		bk = O
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bh
	ab = bh
	goto X
Y:
	m.StepsLeft = b - 1
	cX = Fn4455(m, ab, aa, 5, P)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		aB = ab
		aC = O
		aD = P
		aE = 0
		goto c
	}
	R = cX
	goto Z
aa:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(R+16))) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bj
	bo = R
	goto am
ac:
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bl
	ac = bl
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn4455(m, ac, aa, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c3 = m.G1
	if c3 == bm {
		aB = F
		aC = ac
		aD = P
		aE = bm
		goto c
	}
	G = c2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(G+20))) = F
	*(*int64)(unsafe.Add(a, uint32(G+12))) = 0
	az = G + 16
	goto ah
ai:
	bn = 1
	m.StepsLeft = b - 1
	c6 = Fn4610(m, F, bn)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bn {
		aB = F
		aC = G
		aD = az
		aE = 2
		goto c
	}
	aA = c6
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(c9)
	goto al
an:
	m.G0 = Q + 16
	bp = bo
	goto d
t:
	bq = *(*int32)(unsafe.Add(a, _consts[36]))
	if bq == 0 {
		goto aq
	}
	ae = bq
	aG = X
ar:
	if ae != 0 {
		goto as
	}
at:
	af = ae
	aH = aG
e:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if dp == 1 {
		goto au
	}
av:
	if af == 0 {
		goto aw
	}
	bt = af + 328
ax:
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dv
ay:
	bv = aH
	aI = bu
az:
	dx = *(*int32)(unsafe.Add(a, uint32(aI+560)))
	c = aI
	aJ = base.B2i32(dx == 0)
	bw = bv
	goto u
aA:
	dw = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	bv = aG
	aI = dw
	goto az
aq:
	ad = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ad
	dm = base.B2i32(ad == 0)
	if ad == 0 {
		af = L
		aH = dm
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	br = base.B2i32(aF == 0)
	if aF == 0 {
		af = L
		aH = br
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ae = dn
	aG = br
	goto ar
as:
	do = *(*int32)(unsafe.Add(a, _consts[47]))
	if do == 0 {
		goto aA
	}
	goto at
au:
	dq = *(*int32)(unsafe.Add(a, _consts[37]))
	bs = dq + 616
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dr != 0 {
		bt = bs
		goto ax
	}
	goto av
aw:
	ds = *(*int32)(unsafe.Add(a, _consts[37]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+32)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+328)))
	bu = du
	goto ay
v:
	if aJ != 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if bx == 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+712)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dz
	ag = f + 48
	i = bx
	goto w
x:
	ah = 0
	dB = m.G1
	if dB == 2 {
		goto aB
	}
	aK = 17007935
	ai = ag
	by = ah
	aL = ah
	bz = ah
aC:
	dL = m.G1
	if dL == 2 {
		goto aD
	}
	aM = ah
aE:
	dS = m.G1
	if dS == 0 {
		goto aF
	}
	aO = by
	aP = bz
aG:
	dT = m.G1
	bB = 0
	if base.B2i32(dT == bB)|base.B2i32(aM == bB) != 0 {
		goto aH
	}
	H = aO
aI:
	dW = m.G1
	if dW == 0 {
		goto aJ
	}
	aQ = aL
aK:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aM == 1) != 0 {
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
		t = ag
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
	aj = bI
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
	aK = dG
	ai = dK
	by = dH
	aL = dI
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
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aP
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
	aM = dR
	goto aE
aF:
	bA = m.G0
	aN = bA - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ai
	aO = bA
	aP = aN
	goto aG
aH:
	m.StepsLeft = b - 1
	dU = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bF = aO
		bG = aL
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
	aQ = bD
	goto aK
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dY
	goto aP
aL:
	m.StepsLeft = b - 1
	Fn7438(m, H, aQ, aK, ai)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d0 = m.G1
	if d0 == bE {
		bF = H
		bG = aQ
		bH = bE
		goto g
	}
	goto aM
aN:
	m.G0 = aP + 16
	bI = H
	goto f
z:
	m.StepsLeft = b - 1
	ed = Fn7626(m, h, aj)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = c
		t = aj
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
	aR = ed
	goto A
B:
	bK = 0
	eg = m.G1
	if eg == 2 {
		goto aQ
	}
	ak = 17009453
	aT = 120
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
	aU = bL
aV:
	ex = m.G1
	bN = 0
	if base.B2i32(ex == bN)|base.B2i32(bM == bN) != 0 {
		goto aW
	}
	bP = ak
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
		t = aR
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
	al = bQ
	goto C
aQ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	em = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ak = el
	aT = em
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
	aV = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ak
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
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
	ew = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = ew
	goto aV
aW:
	bO = 0
	m.StepsLeft = b - 1
	ey = Fn7545(m, aU, ak, aT, bO)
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
	eM = Fn7626(m, h, al)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = c
		t = al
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
	am = c + 568
	an = c + 588
	ao = f + 24
	ap = f + 32
	aq = c + 580
	ar = c + 584
	as = c + 576
	goto G
I:
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	eR = *(*int32)(unsafe.Add(a, uint32(an)))
	if eR == 0 {
		aW = I
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bU != eS {
		aW = I
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(as)))
	eU = base.I32_rem_u_s(eT+I, bU)
	aW = eU
i:
	at = eQ + aW*104
	bV = 16
	fN = *(*float64)(unsafe.Add(a, uint32(at+bV)))
	fO = *(*float64)(unsafe.Add(a, uint32(at+8)))
	fP = *(*int64)(unsafe.Add(a, uint32(at+92)))
	eV = *(*int32)(unsafe.Add(a, uint32(at+88)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	bW = f + bV
	*(*int64)(unsafe.Add(a, uint32(bW))) = fP
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_mul(fO, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = fN
	bX = I + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	aX = bW
	J = bX
	goto J
K:
	au = 0
	eX = m.G1
	if eX == 2 {
		goto a0
	}
	aY = 17001937
	av = f
	bY = au
	aZ = au
	bZ = au
a1:
	e7 = m.G1
	if e7 == 2 {
		goto a2
	}
	a0 = au
a3:
	fe = m.G1
	if fe == 0 {
		goto a4
	}
	a2 = bY
	a3 = bZ
a5:
	ff = m.G1
	b1 = 0
	if base.B2i32(ff == b1)|base.B2i32(a0 == b1) != 0 {
		goto a6
	}
	K = a2
a7:
	fi = m.G1
	if fi == 0 {
		goto a8
	}
	a4 = aZ
a9:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(a0 == 1) != 0 {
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
		s = aX
		t = J
		u = h
		v = i
		w = am
		x = an
		y = ao
		z = ap
		A = aq
		B = ar
		C = as
		D = 5
		goto a
	}
	a5 = b8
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
	aY = e2
	av = e6
	bY = e3
	aZ = e4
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
	*(*int32)(unsafe.Add(a, uint32(W))) = aY
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a3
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
	a0 = fd
	goto a3
a4:
	b0 = m.G0
	a1 = b0 - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = av
	a2 = b0
	a3 = a1
	goto a5
a6:
	m.StepsLeft = b - 1
	fg = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		b5 = a2
		b6 = aZ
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
	a4 = b3
	goto a9
bd:
	fk = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fk
	goto be
ba:
	m.StepsLeft = b - 1
	Fn7438(m, K, a4, aY, av)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fm = m.G1
	if fm == b4 {
		b5 = K
		b6 = a4
		b7 = b4
		goto k
	}
	goto bb
bc:
	m.G0 = a3 + 16
	b8 = K
	goto j
M:
	m.StepsLeft = b - 1
	fz = Fn7626(m, h, a5)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		s = a5
		t = J
		u = h
		v = i
		w = am
		x = an
		y = ao
		z = ap
		A = aq
		B = ar
		C = as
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
func Fn4743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ck, cl, cm, cn, co, l, cp, cq, cr, cs, ct, cu, cv, cw, c int32
	var s, x, a7, av, aw, a8, y, cx, cy, cz, cA, cB, cC, cD, e, cE int32
	var cF, a9, cG, U, E, cH, ba, cI, bb, cJ, cK, ax, cL, d, cM, ay int32
	var F, cN, V, cO, bc, az, bd, cP, be, cQ, bf, aA, bg, cR, bh, aB int32
	var aC, W, X, cS, Y, cT, cU, cV, cW, cX, G, cY, cZ, c0, c1, c2 int32
	var t, H, bi, bj, bk, c3, c4, c5, c6, c7, c8, c9, I, da, db, dc int32
	var dd, bl, Z, n, aa, aD, de, bm, df, dg, o, dh, J, di, dj, bn int32
	var dk, dl, bo, aE, dm, dn, do, ab, dp, dq, dr, ac, ad, ae, af, ds int32
	var dt, du, dv, dw, dx, K, dy, dz, dA, bp, bq, dB, br, aF, ag, L int32
	var u, dC, aG, bs, bt, aH, aI, aJ, dD, bu, bv, bw, bx, by, bz, dE int32
	var bA, ah, aK, aL, aM, dF, bB, dG, dH, aN, bC, p, v, dI, dJ, N int32
	var dK, bD, dL, dM, dN, aO, dO, ai, dP, aj, dQ, bE, dR, dS, bF, dT int32
	var bG, ak, al, dU, bH, dV, dW, dX, aP, dY, am, dZ, O, d0, d1, bI int32
	var bJ, bK, bL, aQ, P, d2, an, d3, d4, d5, d6, d7, z, d8, d9, ea int32
	var eb, ec, ed, A, ao, ap, bM, bN, bO, ee, ef, eg, eh, ei, ej, ek int32
	var aR, el, em, aq, bP, bQ, en, eo, ep, ar, Q, aS, eq, bR, bS, er int32
	var es, q, et, eu, bT, B, aT, as, aU, ev, bU, bV, bW, bX, ew, bY int32
	var bZ, b0, b1, b2, ex, b3, ey, ez, b4, b5, b6, b7, b8, eA, eB, eC int32
	var eD, eE, eF, C, eG, eH, eI, b9, eJ, D, eK, eL, ca, aV, cb, eM int32
	var eN, at, eO, cc, eP, eQ, eR, eS, eT, R, eU, eV, eW, eX, eY, aW int32
	var aX, aY, aZ, cd, eZ, e0, e1, e2, e3, e4, e5, ce, e6, e7, cf, a0 int32
	var a1, cg, e8, e9, fa, ch, fb, a2, fc, ci, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, S, fm, fn, fo, fp, fq, T, a3, a4, a5, a6, fr, fs int32
	var ft, cj, au, fu, f, g, h, i, j, k, fv, fw, fx, fy, fz, fA int32
	var r, fB, fC, fD int32
	_ = fd
	w = 0
	ck = m.G1
	if ck == 2 {
		goto n
	}
	c = l0
	s = l1
	x = l2
	a7 = w
	av = w
	aw = w
	a8 = w
	y = w
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	e = w
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	U = a7
	E = a8
s:
	cH = m.G1
	if U != 0 {
		goto t
	}
	ba = 1
u:
	if ba != 0 {
		goto v
	}
	d = x
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	ay = U
	F = av
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	aB = ay
	aC = F
	W = aw
	X = y
A:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	br = W
C:
	aF = aB
	ag = aC
	L = X
	u = br
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	bt = aF
	aH = ag
	aI = u
	aJ = L
F:
	dD = m.G1
	if dD == 0 {
		goto G
	}
	bv = bt
H:
	bw = bv
	bx = aH
	by = aI
	bz = aJ
I:
	dE = m.G1
	if dE != 0 {
		goto J
	}
	bA = c
K:
	ah = bA
	aK = bx
	aL = by
	aM = bz
L:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	aN = ah
	bC = aK
	p = aL
	v = aM
P:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
	N = bC
R:
	dK = m.G1
	if N != 0 {
		goto S
	}
	bD = 1
T:
	if bD != 0 {
		goto U
	}
	ai = N
V:
	dP = m.G1
	if dP == 0 {
		goto W
	}
	aj = aN
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	bF = aj
Z:
	dT = m.G1
	if dT == 0 {
		goto aa
	}
	ak = bF
	al = ai
ab:
	dU = m.G1
	if ak != 0 {
		goto ac
	}
	bH = 1
ad:
	if bH != 0 {
		goto ae
	}
	am = d
af:
	dZ = m.G1
	if dZ == 0 {
		goto ag
	}
	aQ = ak
	P = al
ah:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	D = am
aj:
	eK = m.G1
	if eK == 0 {
		goto ak
	}
	at = aQ
al:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
an:
	fq = m.G1
	if fq == 0 {
		au = D
		goto c
	}
	T = D
	a3 = at
	a4 = P
	a5 = p
	a6 = v
f:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	cj = T
ap:
	au = cj
c:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 32
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cp
	s = cw
	x = cq
	a7 = cr
	av = cs
	aw = ct
	a8 = cu
	y = cv
	goto o
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = k
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = j
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 32
	m.StepsLeft = b
	return 0
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e = cD
	goto q
r:
	cF = m.G0
	a9 = cF - 16
	m.G0 = a9
	cG = *(*int32)(unsafe.Add(a, _consts[49]))
	U = base.B2i32(cG == x)
	E = a9
	goto s
t:
	ba = cH
	goto u
v:
	cI = m.G1
	bb = 0
	if base.B2i32(cI == bb)|base.B2i32(e == bb) != 0 {
		goto ar
	}
	ax = x
as:
	cL = m.G1
	if cL == 0 {
		au = ax
		goto c
	}
	d = ax
	goto w
ar:
	m.StepsLeft = b - 1
	cJ = Fn6078(m, c, s, x)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		f = x
		g = U
		h = av
		i = aw
		j = y
		k = 0
		goto a
	}
	ax = cJ
	goto as
x:
	ay = base.B2i32(c <= 0)
	F = 1
	goto y
z:
	if ay == 0 {
		goto at
	}
	aA = 0
	bg = 2
	if aA <= c {
		aF = aA
		ag = F
		L = y
		u = bg
		goto D
	}
	bw = aA
	bx = F
	by = bg
	bz = y
	goto I
g:
	aB = c - 1
	aC = base.B2i32(uint32(c) < 3)
	W = V
	X = bh
	goto A
au:
	cR = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bh = cR
	goto g
at:
	V = *(*int32)(unsafe.Add(a, uint32(c<<2+s-4)))
	cO = m.G0
	bc = 16
	az = cO - bc
	m.G0 = az
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bd
	cP = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	be = Fn8580(m, cP)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + bc
	cQ = base.B2i32(be == 0)
	if be == 0 {
		bt = cQ
		aH = F
		aI = V
		aJ = y
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	if bf&32768 != 0 {
		goto au
	}
	bh = int32(uint32(bf)>>16) & 15
	goto g
B:
	Y = 0
	cT = m.G1
	if cT == 2 {
		goto av
	}
	t = W
	H = X
	bi = Y
	bj = Y
	bk = Y
aw:
	c3 = m.G1
	if c3 == 2 {
		goto ax
	}
	I = Y
ay:
	da = m.G1
	if da == 0 {
		goto az
	}
	Z = H
	n = bi
	aa = bj
	aD = bk
aA:
	de = m.G1
	bm = 0
	if base.B2i32(de == bm)|base.B2i32(I == bm) != 0 {
		goto aB
	}
	o = Z
aC:
	dh = m.G1
	if dh == 0 {
		goto aD
	}
	J = aa
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
aG:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(I == 1) != 0 {
		goto aH
	}
d:
	dl = m.G1
	if dl == 0 {
		goto aI
	}
	aE = n
aJ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(I == 2) != 0 {
		goto aK
	}
	ab = aE
aL:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(I == 3) != 0 {
		goto aM
	}
aN:
	dr = m.G1
	if dr == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = 1
	dB = m.G1
	if dB == bq {
		f = d
		g = aB
		h = aC
		i = W
		j = X
		k = bq
		goto a
	}
	br = bp
	goto C
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	t = cY
	H = c2
	bi = cZ
	bj = c0
	bk = c1
	goto aw
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = af
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aD
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	bp = 0
	goto h
ax:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	I = c9
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	dc = Fn6050(m, t)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if 4 < uint32(H) {
		goto i
	}
	if uint32(H) <= 2 {
		goto i
	}
	bl = H<<3 + 20
aP:
	Z = bl
	n = dd
	aa = db&16384 | 8
	aD = dc
	goto aA
i:
	bl = 40
	goto aP
aB:
	m.StepsLeft = b - 1
	df = Fn4456(m, aD, aa, Z)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ac = Z
		ad = n
		ae = aa
		af = 0
		goto b
	}
	o = df
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = n
	J = base.B2i32(n == 0)
	goto aE
aF:
	if J != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4460(m, o, n)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dk = m.G1
	if dk == bn {
		ac = o
		ad = n
		ae = J
		af = bn
		goto b
	}
	goto d
aI:
	bo = o + 16
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	aE = bo
	goto aJ
aK:
	m.StepsLeft = b - 1
	dn = Fn4739(m, o, t)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ac = o
		ad = aE
		ae = J
		af = 2
		goto b
	}
	ab = dn
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn8502(m, ab, t)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		ac = o
		ad = ab
		ae = J
		af = 3
		goto b
	}
	goto aN
aO:
	bp = ab
	goto h
E:
	aG = base.B2i32(ag == 0)
	if ag == 0 {
		ah = aF
		aK = aG
		aL = u
		aM = L
		goto L
	}
	bs = base.B2i32(u != 2)
	if u != 2 {
		aN = bs
		bC = aG
		p = u
		v = L
		goto P
	}
	T = d
	a3 = bs
	a4 = aG
	a5 = u
	a6 = L
	goto f
G:
	bu = base.B2i32(c == 1)
	if c == 1 {
		T = d
		a3 = bu
		a4 = aH
		a5 = aI
		a6 = aJ
		goto f
	}
	bv = bu
	goto H
J:
	bA = bw
	goto K
M:
	bB = 1
	m.StepsLeft = b - 1
	Fn8594(m, ah, 0, bB)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == bB {
		f = d
		g = ah
		h = aK
		i = aL
		j = aM
		k = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dJ = *(*int32)(unsafe.Add(a, _consts[50]))
	N = dJ
	goto R
S:
	bD = dK
	goto T
U:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 3) != 0 {
		goto aQ
	}
	aO = N
aR:
	dO = m.G1
	if dO == 0 {
		goto aS
	}
aT:
	ai = aO
	goto V
aQ:
	m.StepsLeft = b - 1
	dM = Fn7932(m, 16778203, 8)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = d
		g = aN
		h = N
		i = p
		j = v
		k = 3
		goto a
	}
	aO = dM
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[50])) = aO
	goto aT
W:
	*(*int32)(unsafe.Add(a, _consts[51])) = ai
	aj = E + 8
	goto X
Y:
	bE = 1
	m.StepsLeft = b - 1
	dR = Fn3470(m, p, 18720112, bE, aj)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bE {
		f = d
		g = aj
		h = ai
		i = p
		j = v
		k = 4
		goto a
	}
	bF = dR
	goto Z
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ak = bG & 1
	al = bG
	goto ab
ac:
	bH = dU
	goto ad
ae:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 5) != 0 {
		goto aU
	}
	aP = d
aV:
	dY = m.G1
	if dY == 0 {
		au = aP
		goto c
	}
	am = aP
	goto af
aU:
	m.StepsLeft = b - 1
	dW = Fn6078(m, c, s, d)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		f = d
		g = ak
		h = al
		i = p
		j = v
		k = 5
		goto a
	}
	aP = dW
	goto aV
ag:
	O = al >> 1
	d0 = base.B2i32(4 < uint32(O))
	if 4 < uint32(O) {
		bJ = d0
		goto j
	}
	d1 = base.B2i32(uint32(O) <= 2)
	if uint32(O) <= 2 {
		bJ = d1
		goto j
	}
	bI = O << 3
	bK = bI
	bL = bI + 20
aW:
	aQ = bK
	P = bL
	goto ah
j:
	bK = bJ
	bL = 40
	goto aW
ai:
	an = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	A = am
	ao = 8
	ap = P
	bM = an
	bN = an
	bO = an
aY:
	ee = m.G1
	if ee == 2 {
		goto aZ
	}
	aR = an
a0:
	el = m.G1
	if el == 0 {
		goto a1
	}
	ar = bM
	Q = bN
	aS = bO
a2:
	eq = m.G1
	bR = 0
	if base.B2i32(eq == bR)|base.B2i32(aR == bR) != 0 {
		goto a3
	}
	q = ap
a4:
	et = m.G1
	eu = m.G1
	if eu != 0 {
		goto a5
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if q&3 != 0 {
		aT = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&31 != 26 {
		aT = B
		goto e
	}
	if B&127002 == 53274 {
		aT = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B & -131078
	bV = B
	bW = bT
	bX = Q
a6:
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bY = bV
	bZ = bW
	b0 = bX
	b1 = base.B2i32(ew&64 == 0)
a7:
	if b1 != 0 {
		goto a8
	}
	b2 = 1
a9:
	if b2 != 0 {
		goto ba
	}
bb:
	ez = m.G1
	if ez == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eJ = m.G1
	if eJ == 1 {
		f = am
		g = aQ
		h = P
		i = p
		j = v
		k = 6
		goto a
	}
	D = b9
	goto aj
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 24
	d7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = d8
	ao = ed
	ap = d9
	bM = ea
	bN = eb
	bO = ec
	goto aY
l:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = b8
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aS
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 24
	b9 = 0
	goto k
aZ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aR = ek
	goto a0
a1:
	em = m.G0
	aq = em - 16
	m.G0 = aq
	bP = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bP
	bQ = 12
	en = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+bQ)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+328)))
	ar = aq
	Q = ep
	aS = aq + bQ
	goto a2
a3:
	bS = 1
	m.StepsLeft = b - 1
	er = Fn4453(m, Q, A, ao, bS, ap, aS)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == bS {
		b4 = A
		b5 = ao
		b6 = ap
		b7 = Q
		b8 = 0
		goto l
	}
	q = er
	goto a4
a5:
	bY = A
	bZ = ao
	b0 = Q
	b1 = A
	goto a7
e:
	as = int32(uint32(bT-12) >> 2)
	aU = 127
	ev = base.B2i32(uint32(as) < uint32(aU))
	if uint32(as) < uint32(aU) {
		goto bd
	}
	bU = aU
be:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = bU<<19 | 1610612736
	bV = aT
	bW = as
	bX = ev
	goto a6
bd:
	bU = as
	goto be
a8:
	b2 = et
	goto a9
ba:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aR == 1) != 0 {
		goto bf
	}
bg:
	goto bb
bf:
	m.StepsLeft = b - 1
	Fn4454(m, q)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	ey = m.G1
	if ey == b3 {
		b4 = bY
		b5 = bZ
		b6 = q
		b7 = b0
		b8 = b3
		goto l
	}
	goto bg
bc:
	m.G0 = ar + 16
	b9 = q
	goto k
ak:
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 2
	eL = m.G0
	ca = 16
	aV = eL - ca
	m.G0 = aV
	cb = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cb
	eM = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	eN = Fn8580(m, eM)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + ca
	at = base.B2i32(eN != 0)
	goto al
am:
	cc = 0
	eP = m.G1
	if eP == 2 {
		goto bh
	}
	aW = D
	aX = c
	aY = s
	aZ = at
	cd = cc
bi:
	eZ = m.G1
	if eZ == 2 {
		goto bj
	}
	ce = cc
bk:
	e6 = m.G1
	if e6 == 0 {
		goto bl
	}
	a2 = cd
bm:
	fc = m.G1
	ci = 0
	if base.B2i32(fc == ci)|base.B2i32(ce == ci) != 0 {
		goto bn
	}
bo:
	ff = m.G1
	if ff == 0 {
		goto bp
	}
m:
	fp = m.G1
	if fp == 1 {
		f = D
		g = at
		h = P
		i = p
		j = v
		k = 7
		goto a
	}
	goto an
bh:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	eV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aW = eU
	aX = eV
	aY = eW
	aZ = eX
	cd = eY
	goto bi
bq:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aW
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a2
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	goto m
bj:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	ce = e5
	goto bk
bl:
	e7 = m.G0
	cf = 16
	a0 = e7 - cf
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	cg = a1 + 8
	e8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	e9 = Fn8581(m, e8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1+80))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(fa+cf)))
	fb = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = fb | 2048
	a2 = a0
	goto bm
bn:
	m.StepsLeft = b - 1
	fd = Fn8762(m, aW, 3281, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bq
	}
	goto bo
bp:
	m.G0 = a2 + 16
	goto m
ao:
	m.StepsLeft = b - 1
	fs = Fn6078(m, c, s, T)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		f = T
		g = a3
		h = a4
		i = a5
		j = a6
		k = 8
		goto a
	}
	cj = fs
	goto ap
aq:
	m.G0 = E + 16
	m.StepsLeft = b
	return au
}
func Fn4951(m *base.Module, l0 int32) int32 {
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
		s = 18723716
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
	aA = 18725212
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
	s = 18723712
	goto c
V:
	l = G
	s = 18723708
	goto c
X:
	aA = 18723644
	goto Y
q:
	if H != 0 {
		p = d
		aV = H
		S = t
		aW = F
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aB
	I = aB
	goto r
s:
	aD = 0
	aE = 1
	m.StepsLeft = b - 1
	bz = Fn4452(m, I, t, 53274, aD, aE, 36)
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
	bU = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[53])))
	ac = bU << 2
	goto ao
aj:
	m.StepsLeft = b - 1
	bW = Fn4585(m, o)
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
	ah = 2782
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
	cv = Fn7472(m, ag, 4151, ak, ai, ak)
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
	cK = *(*int32)(unsafe.Add(a, _consts[54]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cK+17))))
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aY
	T = cL<<2 + 12
	U = f & -1677721601
	V = aX
	W = aY
	goto D
E:
	aZ = 1
	m.StepsLeft = b - 1
	cN = Fn4452(m, W, S, 53274, U, aZ, T)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn4460(m, q, w)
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
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	an = a2
	ao = am
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8080(m, an)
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
	cS = Fn4530(m, 8192, ap)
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
	de = *(*int32)(unsafe.Add(a, _consts[55]))
	av = de
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn4466(m, av, 24, 18083216)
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
	dM = Fn4014(m, C, 18083216)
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
	d7 = Fn8026(m, R, 2814, S)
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
	if aG == 18083216 {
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
	Fn4012(m, X, 18083216)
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
	Fn4013(m, i, 16782526)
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
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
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
	if aN == 18083216 {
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
	Fn4012(m, ad, 18083216)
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
	Fn4013(m, j, 16782526)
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
	fy = Fn8026(m, ag, 2815, ah)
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
func Fn5020(m *base.Module, l0 int32) int32 {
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
	cg = Fn5272(m, z, o, 2)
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
	cm = Fn5250(m, S, e, c)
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
		cs = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn8081(m)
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
	cS = Fn5016(m, X, W, aw)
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
	cV = 18889076
	*(*int32)(unsafe.Add(a, _consts[56])) = 6
	bl = cV
	goto aA
aC:
	aG = aB
	goto e
aE:
	cY = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3986(m, Y, 16848282, 0)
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
	Fn8081(m)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = c5
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3986(m, aF, 17968032, 0)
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
	dl = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn3986(m, aa, 16985029, 0)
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
	dq = Fn5894(m, k)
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
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bx
	aM = bx
	aN = aL
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn8080(m, aM)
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
	dY = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = dY
	goto T
U:
	m.StepsLeft = b - 1
	Fn3986(m, ae, 17968032, 0)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = d6
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3986(m, aP, 16848282, 0)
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
func Fn5090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, br, bs, bt, bu, bv, q, bw, bx, by, bz, bA, n, E, F, aF int32
	var aG, bB, bC, bD, bE, bF, bG, bH, f, bI, bJ, G, e, ag, bK, aH int32
	var H, bL, bM, bN, bO, bP, ah, bQ, bR, bS, r, aI, aJ, bT, bU, bV int32
	var bW, bX, bY, bZ, s, b0, b1, aK, aL, k, aM, t, b2, b3, b4, aN int32
	var b5, b6, ai, b7, I, b8, u, b9, ca, aO, cb, J, cc, aP, cd, K int32
	var ce, cf, cg, aQ, ch, aj, ci, cj, ck, L, N, O, cl, cm, cn, co int32
	var cp, cq, ak, cr, cs, ct, cu, cv, aR, al, cw, P, cx, cy, aS, cz int32
	var c, cA, cB, aT, aU, aV, aW, cC, Q, cD, R, aX, am, v, cE, cF int32
	var cG, an, cH, aY, cI, aZ, cJ, o, a0, cK, l, a1, cL, S, T, a2 int32
	var w, ao, cM, ap, cN, cO, cP, cQ, cR, a3, cS, cT, a4, a5, cU, cV int32
	var cW, cX, cY, cZ, c0, a6, c1, c2, a7, c3, aq, U, c4, a8, ar, as int32
	var a9, c5, x, c6, c7, V, c8, ba, at, c9, bb, y, bc, da, db, dc int32
	var dd, de, df, dg, dh, bd, di, dj, dk, dl, be, dm, W, dn, bf, do int32
	var dp, d, dq, dr, ds, X, bg, au, z, dt, du, dv, av, dw, bh, dx int32
	var bi, dy, p, bj, dz, bk, bl, Y, Z, A, dA, aw, ax, aa, dB, dC int32
	var dD, dE, bm, ay, ab, dF, ac, dG, dH, dI, B, C, ad, dJ, dK, dL int32
	var dM, dN, dO, az, dP, dQ, dR, ae, aA, aB, dS, dT, dU, dV, dW, dX int32
	var dY, aC, dZ, bn, d0, d1, aD, d2, bo, d3, d4, bp, bq, d5, d6, d7 int32
	var d8, d9, ea, aE, eb, ec, ed, ee, ef, g, h, i, j, eg, eh, ei int32
	var ej, ek, el, D, em, en, eo int32
	_, _ = cJ, dy
	af = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	n = l0
	E = l1
	F = l2
	aF = af
	aG = af
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	f = af
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	e = aF
	ag = aG
q:
	bK = m.G1
	aH = 0
	if base.B2i32(bK == aH)|base.B2i32(f == aH) != 0 {
		goto r
	}
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
u:
	aR = E
	al = F
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw != 0 {
		goto w
	}
	P = e + 20
x:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	c = al
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	aV = P
B:
	aW = aV
C:
	cC = m.G1
	if cC != 0 {
		goto D
	}
	Q = base.B2i32(c < 0)
E:
	cD = m.G1
	if cD == 0 {
		goto F
	}
	am = n
	v = Q
G:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	an = am
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	l = an
	a1 = v
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	w = a1
	ao = c
M:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	be = ao
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if dm != 0 {
		goto Q
	}
	W = e + 20
R:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	d = W
T:
	dq = m.G1
	if dq == 0 {
		goto U
	}
f:
	ds = m.G1
	if ds == 0 {
		goto V
	}
	au = l
	z = w
W:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	av = au
Y:
	dw = m.G1
	if dw == 0 {
		goto Z
	}
	bk = av
	bl = z
aa:
	Y = bk
	Z = bl
	A = d
d:
	dA = m.G1
	if dA == 0 {
		goto ab
	}
	aw = Y
	ax = Z
	aa = A
ac:
	dB = m.G1
	if dB == 0 {
		goto ad
	}
ae:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
ag:
	dE = m.G1
	if dE == 0 {
		goto ah
	}
	bm = aw
	ay = ax
	ab = aa
ai:
	dF = m.G1
	if dF == 0 {
		goto aj
	}
	ac = bm
ak:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	dI = m.G1
	if dI == 0 {
		goto an
	}
	B = ac
	C = ay
	ad = ab
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	ef = m.G1
	if ef == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	n = bw
	E = bA
	F = bx
	aF = by
	aG = bz
	goto m
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = j
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ag
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	m.StepsLeft = b
	return 0
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	f = bH
	goto o
p:
	bJ = m.G0
	G = bJ - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	e = G
	ag = G + 20
	goto q
r:
	H = 0
	bL = m.G1
	if bL == 2 {
		goto ar
	}
	r = ag
	aI = H
	aJ = H
as:
	bT = m.G1
	if bT == 2 {
		goto at
	}
	s = H
au:
	b0 = m.G1
	if b0 == 0 {
		goto av
	}
	k = aI
	aM = H
	t = aJ
aw:
	b2 = m.G1
	if b2 == 0 {
		goto ax
	}
ay:
	b4 = m.G1
	aN = 0
	if base.B2i32(b4 == aN)|base.B2i32(s == aN) != 0 {
		goto az
	}
	ai = k
aA:
	b7 = m.G1
	if b7 == 0 {
		goto aB
	}
aC:
	I = ai
aD:
	b8 = m.G1
	if b8 != 0 {
		goto aE
	}
	u = t + 12
aF:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(s == 1) != 0 {
		goto aG
	}
	J = I
aH:
	cc = m.G1
	if cc == 0 {
		goto aI
	}
	K = J
aJ:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(s == 2) != 0 {
		goto aK
	}
aL:
	cg = m.G1
	if cg == 0 {
		goto aM
	}
	aQ = K
aN:
	ch = m.G1
	if ch == 0 {
		goto aO
	}
	aj = aQ
aP:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 3) != 0 {
		goto aQ
	}
aR:
	ck = m.G1
	if ck == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cu = m.G1
	if cu == 1 {
		g = n
		h = E
		i = F
		j = 0
		goto a
	}
	goto s
ar:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	bR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	r = bQ
	aI = bR
	aJ = bS
	goto as
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = O
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = t
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	goto g
at:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = bZ
	goto au
av:
	b1 = m.G0
	aK = b1 - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	k = aL
	aM = base.B2i32(aL == 0)
	t = aK
	goto aw
ax:
	if aM != 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3&31 == 5 {
		I = k
		goto aD
	}
h:
	goto ay
az:
	m.StepsLeft = b - 1
	b5 = Fn6087(m, k, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		L = r
		N = k
		O = 0
		goto b
	}
	ai = b5
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	goto aC
aE:
	u = r
	goto aF
aG:
	m.StepsLeft = b - 1
	ca = Fn7607(m, I, u)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cb = m.G1
	if cb == aO {
		L = u
		N = I
		O = aO
		goto b
	}
	J = ca
	goto aH
aI:
	if J != 0 {
		aQ = J
		goto aN
	}
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cd != 0 {
		aj = aP
		goto aP
	}
	K = aP
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3986(m, K, 16867793, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		L = u
		N = K
		O = 2
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = t + 16
	goto g
aQ:
	m.StepsLeft = b - 1
	Fn3986(m, aj, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		L = u
		N = aj
		O = 3
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	goto u
w:
	P = aR
	goto x
y:
	m.StepsLeft = b - 1
	cy = Fn8085(m, 2826, P, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cz = m.G1
	if cz == aS {
		g = n
		h = P
		i = al
		j = aS
		goto a
	}
	c = cy
	goto z
A:
	cB = base.B2i32(0 <= c)
	if 0 <= c {
		aW = cB
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	aU = base.B2i32(aT == 27)
	if aT == 27 {
		aR = aU
		al = c
		goto v
	}
	aV = aU
	goto B
D:
	Q = aW
	goto E
F:
	if Q != 0 {
		l = n
		a1 = Q
		goto K
	}
	R = *(*int32)(unsafe.Add(a, _consts[58]))
	aX = base.B2i32(uint32(c) <= uint32(R))
	if uint32(c) <= uint32(R) {
		Y = aX
		Z = R
		A = c
		goto d
	}
	am = aX
	v = R
	goto G
H:
	m.StepsLeft = b - 1
	cF = Fn9680(m, c, 3, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = am
		h = v
		i = c
		j = 2
		goto a
	}
	an = cF
	goto I
J:
	if an == -1 {
		goto aT
	}
aU:
	aZ = v
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 18689992
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	if aZ == o {
		goto aW
	}
	a0 = o
aX:
	*(*int32)(unsafe.Add(a, _consts[58])) = a0
	cK = base.B2i32(uint32(o) < uint32(c))
	if uint32(o) < uint32(c) {
		aZ = o
		goto aV
	}
	Y = cK
	Z = o
	A = c
	goto d
aT:
	aY = *(*int32)(unsafe.Add(a, _consts[56]))
	cI = base.B2i32(aY == 8)
	if aY == 8 {
		aw = cI
		ax = v
		aa = c
		goto ac
	}
	goto aU
aW:
	a0 = c
	goto aX
L:
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	T = S - 33
	if 15 < uint32(T) {
		B = l
		C = S
		ad = T
		goto e
	}
	a2 = base.B2i32(int32(1)<<(uint(T)%32)&33025 == 0)
	if int32(1)<<(uint(T)%32)&33025 == 0 {
		B = l
		C = S
		ad = a2
		goto e
	}
	w = S
	ao = a2
	goto M
N:
	ap = 0
	cN = m.G1
	if cN == 2 {
		goto aY
	}
	a4 = ap
	a5 = ap
aZ:
	cU = m.G1
	if cU == 2 {
		goto a0
	}
	a6 = ap
a1:
	c1 = m.G1
	if c1 == 0 {
		goto a2
	}
	aq = a4
	U = a5
a3:
	c4 = m.G1
	if c4 == 0 {
		goto a4
	}
	at = aq
a5:
	c9 = m.G1
	bb = 0
	if base.B2i32(c9 == bb)|base.B2i32(a6 == bb) != 0 {
		goto a6
	}
i:
	db = m.G1
	if db == 0 {
		goto a7
	}
j:
	dl = m.G1
	if dl == 1 {
		g = l
		h = w
		i = ao
		j = 3
		goto a
	}
	goto O
aY:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a3)))
	cT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = cS
	a5 = cT
	goto aZ
a8:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bc
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = at
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = U
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto j
a0:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a6 = c0
	goto a1
a2:
	c2 = m.G0
	a7 = c2 - 16
	m.G0 = a7
	c3 = *(*int32)(unsafe.Add(a, _consts[37]))
	aq = base.B2i32(c3 == 0)
	U = a7
	goto a3
a4:
	if aq != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a8 == 0 {
		goto a9
	}
	x = a8
ba:
	if x == 0 {
		V = x
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[47]))
	if c6 != 0 {
		V = x
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x+328)))
	ba = c7
bb:
	at = ba
	goto a5
c:
	m.StepsLeft = b - 1
	c8 = Fn4441(m, V)
	a = m.M
	b = m.StepsLeft
	ba = c8
	goto bb
a9:
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ar
	as = 0
	if ar == as {
		V = as
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if a9 == 0 {
		V = as
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	x = c5
	goto ba
a6:
	y = 1
	bc = 0
	m.StepsLeft = b - 1
	Fn4570(m, at, y, y, y, bc, y)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == y {
		goto a8
	}
	goto i
a7:
	m.G0 = U + 16
	goto j
Q:
	W = be
	goto R
S:
	bf = 4
	m.StepsLeft = b - 1
	do = Fn8085(m, 2826, W, -1, 0, bf)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = l
		h = w
		i = W
		j = bf
		goto a
	}
	d = do
	goto T
U:
	if 0 <= d {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, _consts[56]))
	if dr == 27 {
		be = d
		goto P
	}
	goto f
V:
	if d < 0 {
		B = l
		C = w
		ad = d
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[58]))
	bg = base.B2i32(uint32(d) <= uint32(X))
	if uint32(d) <= uint32(X) {
		Y = bg
		Z = X
		A = d
		goto d
	}
	au = bg
	z = X
	goto W
X:
	m.StepsLeft = b - 1
	du = Fn9680(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = au
		h = z
		i = d
		j = 5
		goto a
	}
	av = du
	goto Y
Z:
	if av == -1 {
		goto bc
	}
bd:
	bi = z
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 18689992
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	if bi == p {
		goto bf
	}
	bj = p
bg:
	*(*int32)(unsafe.Add(a, _consts[58])) = bj
	dz = base.B2i32(uint32(p) < uint32(d))
	if uint32(p) < uint32(d) {
		bi = p
		goto be
	}
	bk = dz
	bl = p
	goto aa
bc:
	bh = *(*int32)(unsafe.Add(a, _consts[56]))
	dx = base.B2i32(bh == 8)
	if bh == 8 {
		bm = dx
		ay = z
		ab = d
		goto ai
	}
	goto bd
bf:
	bj = d
	goto bg
ab:
	m.G0 = e + 32
	m.StepsLeft = b
	return A
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4006(m, 16953780, e)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = aw
		h = ax
		i = aa
		j = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	ac = e + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4006(m, 16953780, ac)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = ac
		h = ay
		i = ab
		j = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dK = m.G1
	if dK == 2 {
		goto bh
	}
	ae = 16846222
	aA = C
	aB = B
bi:
	dS = m.G1
	if dS == 2 {
		goto bj
	}
	aC = 0
bk:
	dZ = m.G1
	bn = 0
	if base.B2i32(dZ == bn)|base.B2i32(aC == bn) != 0 {
		goto bl
	}
	aD = ae
bm:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aC == 1) != 0 {
		goto bn
	}
bo:
	d4 = m.G1
	if d4 == 0 {
		goto bp
	}
bq:
	ee = m.G1
	if ee == 1 {
		g = B
		h = C
		i = ad
		j = 8
		goto a
	}
	goto ap
bh:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	dQ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ae = dP
	aA = dQ
	aB = dR
	goto bi
k:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bq
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bp
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	goto bq
bj:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aC = dY
	goto bk
bl:
	m.StepsLeft = b - 1
	d0 = Fn4092(m, ae, aA, aB)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bp = ae
		bq = 0
		goto k
	}
	aD = d0
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4115(m, aD)
	a = m.M
	b = m.StepsLeft
	bo = 1
	d3 = m.G1
	if d3 == bo {
		bp = aD
		bq = bo
		goto k
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	fG = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = fG
	b0 = *(*int64)(unsafe.Add(a, _consts[60]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[61]))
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
	cP = Fn7932(m, 16856401, 7)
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
	*(*int32)(unsafe.Add(a, _consts[61])) = ay
	goto aP
aA:
	bf = 0
	m.StepsLeft = b - 1
	cT = Fn8756(m, h, G, bf, bf, h)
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
	cX = Fn7599(m, T)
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
	c2 = Fn4276(m, U)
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
	dg = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	H = dh
	Y = bm
	goto v
w:
	m.StepsLeft = b - 1
	dj = Fn4452(m, Y, v, 11, 1610612736, 0, 16)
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
	dn = Fn5063(m, I, H, 67108864, 5, Z, 0)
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
	fH = Fn5921(m, f)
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
	dx = Fn4141(m, 2987, ac, J)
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
	aF = 2988
	aG = ad
	aH = 2985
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
	by = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = by
	aJ = by
	aK = aI
	goto aV
aW:
	m.StepsLeft = b - 1
	dX = Fn4142(m, aJ, aF, aG, aH, ae)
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
	Fn8594(m, K, bF, 3)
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
	ey = Fn5050(m, an)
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
	Fn6526(m)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = aV
	aX = eD
	aY = ao + 12
	goto bb
bc:
	m.StepsLeft = b - 1
	eF = Fn6529(m, aX, aY)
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
	Fn4006(m, 16905017, N)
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
	fh = Fn4120(m)
	a = m.M
	b = m.StepsLeft
	a2 = fh
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4135(m, a2, L)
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
func Fn5388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, be, bf, bg, bh, bi, q, bj, bk, bl, bm, bn, bo, bp, bq, e int32
	var f, H, I, x, y, au, z, br, bs, bt, bu, bv, bw, bx, g, by int32
	var v, bz, bA, av, aw, V, J, A, bB, K, W, X, bC, ax, bD, bE int32
	var ay, bF, az, bG, aA, aB, Y, c, L, bH, bI, aC, N, h, d, bJ int32
	var aD, bK, bL, bM, bN, bO, bP, bQ, bR, s, bS, bT, bU, bV, bW, bX int32
	var bY, aE, bZ, aF, b0, Z, b1, aG, aH, b2, b3, b4, b5, b6, b7, b8 int32
	var aI, b9, ca, cb, cc, cd, aa, aJ, ce, O, cf, aK, aL, ab, cg, ch int32
	var ci, cj, ck, cl, cm, cn, P, co, cp, cq, cr, cs, ct, cu, cv, aM int32
	var aN, cw, cx, aO, cy, cz, cA, cB, cC, cD, aP, cE, cF, cG, cH, cI int32
	var aQ, cJ, aR, t, cK, Q, cL, ac, i, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, u, cU, cV, cW, cX, cY, cZ, c0, aS, c1, aT, c2, ad, c3, aU int32
	var aV, c4, c5, c6, c7, c8, c9, da, aW, db, dc, dd, de, df, ae, dg int32
	var R, dh, aX, aY, af, di, dj, dk, dl, dm, dn, do, dp, S, dq, dr int32
	var ds, dt, du, dv, dw, dx, aZ, a0, dy, dz, a1, dA, dB, dC, dD, dE int32
	var dF, a2, dG, dH, dI, dJ, dK, a3, dL, ag, dM, B, ah, dN, ai, a4 int32
	var aj, ak, a5, a6, dO, w, C, D, E, F, dP, dQ, dR, a7, al, am int32
	var an, ao, dS, dT, T, dU, dV, dW, a8, ap, aq, ar, as, dX, dY, U int32
	var dZ, d0, d1, a9, ba, bb, bc, bd, d2, d3, at, d4, d5, d6, j, k int32
	var l, n, o, p, d7, d8, d9, ea, eb, ec, r, ed, ee, ef int32
	G = 0
	be = m.G1
	if be == 2 {
		goto k
	}
	e = l0
	f = l1
	H = l2
	I = l3
	x = l4
	y = G
	au = G
	z = G
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	g = G
n:
	by = m.G1
	if by != 0 {
		goto o
	}
	v = base.B2i32(e == 0)
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	V = y
	J = v
	A = z
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	X = V
t:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(g == ax) != 0 {
		goto u
	}
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	ay = X
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	Y = e
	c = ay
	L = J
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	N = Y
	h = L
	d = A
B:
	bJ = m.G1
	if h != 0 {
		goto C
	}
	aD = 1
D:
	if aD == 0 {
		t = N
		goto g
	}
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	O = N
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	ab = O
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aR = ab
J:
	t = aR
g:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	Q = f
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	i = Q
N:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	R = t
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	af = R
R:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ag = af
T:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	B = ag
	ah = i
h:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	a4 = ah
W:
	aj = B
	ak = a4
	a5 = h
	a6 = d
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	w = aj
	C = ak
	D = c
	E = a5
	F = a6
b:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	dR = m.G1
	if dR == 0 {
		goto ab
	}
	a7 = w
	al = C
	am = D
	an = E
	ao = F
ac:
	dS = m.G1
	if dS == 0 {
		goto ad
	}
	T = a7
ae:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
ag:
	dW = m.G1
	if dW == 0 {
		goto ah
	}
	a8 = T
	ap = al
	aq = am
	ar = an
	as = ao
ai:
	dX = m.G1
	if dX == 0 {
		goto aj
	}
	U = a8
ak:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	d1 = m.G1
	if d1 == 0 {
		goto an
	}
	a9 = U
	ba = ap
	bb = aq
	bc = ar
	bd = as
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	at = a9
aq:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
as:
	d6 = m.G1
	if d6 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bj
	f = bq
	H = bk
	I = bl
	x = bm
	y = bn
	au = bo
	z = bp
	goto l
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = p
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 32
	m.StepsLeft = b
	return 0
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto n
o:
	v = au
	goto p
q:
	if v != 0 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	if e&3 != 0 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA&31 != 12 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aw = av & -2
	V = aw
	J = aw
	A = av
	goto r
s:
	K = V
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17968256 {
		ay = K
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto au
	}
	X = W
	goto t
u:
	m.StepsLeft = b - 1
	Fn4012(m, J, 17968256)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = e
		k = f
		l = X
		n = J
		o = A
		p = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	az = e + 20
	if A&1 == 0 {
		goto av
	}
	aA = az
aw:
	aB = 0
	Y = aB
	c = aA
	L = base.B2i32(aB < f)
	goto z
av:
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bG
	goto aw
A:
	if L != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(H)))
		N = 0
		h = base.B2i32(aC == 2)
		d = aC
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aj = Y
	ak = bI
	a5 = L
	a6 = A
	goto X
C:
	aD = bJ
	goto D
E:
	bL = m.G1
	if bL == 2 {
		goto ax
	}
	s = d
ay:
	bS = m.G1
	if bS == 2 {
		goto az
	}
	aE = 0
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
	Z = s
aC:
	b1 = m.G1
	aG = 0
	if base.B2i32(b1 == aG)|base.B2i32(aE == aG) != 0 {
		goto aD
	}
aE:
	b3 = m.G1
	if b3 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = 1
	ce = m.G1
	if ce == aJ {
		j = N
		k = f
		l = c
		n = h
		o = d
		p = aJ
		goto a
	}
	O = aa
	goto F
ax:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	s = bR
	goto ay
aG:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aH
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aI
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = Z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aI
	aa = 0
	goto c
az:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aE = bY
	goto aA
aB:
	if s&1 != 0 {
		goto aH
	}
	if s == 0 {
		goto d
	}
	if s&2 != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if aF&31 != 10 {
		goto d
	}
	aa = base.B2i32(aF&8192 == 0)
	goto c
aH:
	aa = int32(uint32(s) >> 31)
	goto c
d:
	b0 = *(*int32)(unsafe.Add(a, _consts[63]))
	Z = b0
	goto aC
aD:
	aH = 0
	m.StepsLeft = b - 1
	Fn3986(m, Z, 16829538, aH)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aG
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if O != 0 {
		a7 = O
		al = f
		am = c
		an = h
		ao = d
		goto ac
	}
	aK = 0
	aL = base.B2i32(d&1 == aK)
	if aL != aK {
		ab = aL
		goto H
	}
	t = d >> 1
	goto g
I:
	ch = m.G1
	if ch == 2 {
		goto aI
	}
	P = d
aJ:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto aK
	}
	aM = 0
aL:
	if base.B2i32(co == 0)|base.B2i32(aM == 0) != 0 {
		goto aM
	}
	aO = P
aN:
	cy = m.G1
	if cy == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cJ = m.G1
	if cJ == 1 {
		j = ab
		k = f
		l = c
		n = h
		o = d
		p = 2
		goto a
	}
	aR = aQ
	goto J
aI:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto aJ
aP:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aN
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aP
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = P
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aP
	aQ = 0
	goto i
aK:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aM = cv
	goto aL
aM:
	aN = 0
	m.StepsLeft = b - 1
	cw = Fn5919(m, P, aN)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aP
	}
	aO = cw
	goto aN
aO:
	aQ = aO
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	Q = base.B2i32(f == 1)
	goto L
M:
	if Q != 0 {
		B = t
		ah = Q
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ac == 2 {
		B = t
		ah = ac
		goto h
	}
	i = ac
	goto N
O:
	cN = m.G1
	if cN == 2 {
		goto aQ
	}
	u = i
aR:
	cU = m.G1
	if cU == 2 {
		goto aS
	}
	aS = 0
aT:
	c1 = m.G1
	if c1 == 0 {
		goto aU
	}
	ad = u
aV:
	c3 = m.G1
	aU = 0
	if base.B2i32(c3 == aU)|base.B2i32(aS == aU) != 0 {
		goto aW
	}
aX:
	c5 = m.G1
	if c5 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dg = m.G1
	if dg == 1 {
		j = t
		k = i
		l = c
		n = h
		o = d
		p = 3
		goto a
	}
	R = ae
	goto P
aQ:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	u = cT
	goto aR
aZ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aV
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aW
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + aW
	ae = 0
	goto e
aS:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aS = c0
	goto aT
aU:
	if u&1 != 0 {
		goto a0
	}
	if u == 0 {
		goto f
	}
	if u&2 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT&31 != 10 {
		goto f
	}
	ae = base.B2i32(aT&8192 == 0)
	goto e
a0:
	ae = int32(uint32(u) >> 31)
	goto e
f:
	c2 = *(*int32)(unsafe.Add(a, _consts[63]))
	ad = c2
	goto aV
aW:
	aV = 0
	m.StepsLeft = b - 1
	Fn3986(m, ad, 16829538, aV)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aZ
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if R != 0 {
		a8 = R
		ap = i
		aq = c
		ar = h
		as = d
		goto ai
	}
	aX = 0
	aY = base.B2i32(i&1 == aX)
	if aY != aX {
		af = aY
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = i >> 1
	m.StepsLeft = b
	return c
S:
	dj = m.G1
	if dj == 2 {
		goto a1
	}
	S = i
a2:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto a3
	}
	aZ = 0
a4:
	if base.B2i32(dq == 0)|base.B2i32(aZ == 0) != 0 {
		goto a5
	}
	a1 = S
a6:
	dA = m.G1
	if dA == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = m.G1
	if dL == 1 {
		j = af
		k = i
		l = c
		n = h
		o = d
		p = 4
		goto a
	}
	ag = a3
	goto T
a1:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	S = dp
	goto a2
a8:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + a2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = S
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a2
	a3 = 0
	goto j
a3:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aZ = dx
	goto a4
a5:
	a0 = 0
	m.StepsLeft = b - 1
	dy = Fn5919(m, S, a0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a8
	}
	a1 = dy
	goto a6
a7:
	a3 = a1
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	m.StepsLeft = b
	return c
V:
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(ai) < uint32(B) {
		a9 = B
		ba = ai
		bb = c
		bc = h
		bd = d
		goto ao
	}
	a4 = ai
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(x))) = ak - aj
	m.StepsLeft = b
	return c
Z:
	m.StepsLeft = b - 1
	Fn4013(m, w, 16829731)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = w
		k = C
		l = D
		n = E
		o = F
		p = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dT = *(*int32)(unsafe.Add(a, _consts[4]))
	T = dT
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3986(m, T, 16984662, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = T
		k = al
		l = am
		n = an
		o = ao
		p = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dY = *(*int32)(unsafe.Add(a, _consts[4]))
	U = dY
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3986(m, U, 16984713, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = U
		k = ap
		l = aq
		n = ar
		o = as
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	d3 = *(*int32)(unsafe.Add(a, _consts[4]))
	at = d3
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3986(m, at, 16984430, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = at
		k = ba
		l = bb
		n = bc
		o = bd
		p = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bS = Fn5540(m, h, c, Q, n, o, p, aV)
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
	b1 = Fn5540(m, h, c, E, n, o, p, ao)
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
	b7 = Fn5519(m, h, c, U, n, o, p)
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
	cf = Fn5519(m, h, c, X, n, o, p)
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
	cl = Fn5540(m, h, c, Z, n, o, p, 0)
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
	cF = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[64])))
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
	Fn4006(m, 16906719, L)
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
	ax = 16961535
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
	dl = Fn5660(m, N)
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
	dn = Fn3985(m, aC, aD, ab, -1, bn, ax, O)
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
	Fn4460(m, N, l)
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
	Fn4154(m, l)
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
func Fn5718(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cE, cF, cG, cH, cI, l, cJ, cK, cL, cM, cN, cO, j, bb, bc int32
	var bd, ao, ap, cP, cQ, cR, cS, cT, cU, cV, A, cW, be, bf, aq, c int32
	var B, cX, bg, ar, cY, cZ, c0, c1, c2, bh, c3, c4, bi, bj, c5, c6 int32
	var c7, c8, c9, da, db, bk, dc, dd, bl, de, C, D, df, dg, bm, E int32
	var dh, bn, di, dj, bo, as, dk, dl, dm, dn, do, dp, dq, bp, dr, ds int32
	var dt, bq, du, f, dv, dw, at, dx, dy, br, dz, dA, e, r, bs, dB int32
	var F, dC, G, dD, bt, H, dE, au, n, bu, bv, bw, bx, av, by, bz int32
	var bA, aw, bB, bC, dF, s, bD, dG, dH, dI, bE, dJ, g, dK, bF, bG int32
	var dL, t, ax, I, ay, az, aA, J, bH, K, L, aB, N, aC, aD, aE int32
	var O, bI, P, Q, R, dM, dN, dO, u, v, dP, d, S, aF, h, dQ int32
	var T, dR, w, dS, dT, dU, dV, dW, U, dX, dY, dZ, d0, V, bJ, bK int32
	var bL, d1, d2, d3, d4, d5, d6, d7, bM, d8, d9, aG, bN, bO, bP, bQ int32
	var bR, ea, W, eb, bS, X, bT, Y, ec, bU, ed, bV, bW, bX, bY, bZ int32
	var ee, aH, aI, ef, b0, eg, eh, ei, ej, ek, el, em, en, Z, eo, ep int32
	var eq, b1, er, b2, es, et, aJ, aK, eu, aa, aL, ev, ew, b3, ex, ey int32
	var b4, ez, eA, b5, b6, aM, aN, eB, eC, b7, eD, eE, b8, eF, eG, b9 int32
	var eH, eI, aO, aP, ab, aQ, aR, aS, ac, ca, ad, ae, aT, aU, eJ, cb int32
	var eK, eL, af, eM, ag, eN, cc, ah, eO, aV, o, cd, ce, cf, cg, aW int32
	var ch, ci, cj, aX, ck, cl, eP, x, aY, eQ, ai, eR, aj, eS, cm, ak int32
	var eT, aZ, p, cn, co, cp, cq, a0, cr, cs, ct, a1, cu, cv, eU, y int32
	var cw, a2, a3, cx, cy, cz, al, am, cA, eV, eW, eX, cB, eY, cC, z int32
	var eZ, e0, an, e1, e2, a4, e3, cD, e4, i, e5, a5, a6, a7, a8, a9 int32
	var ba, e6, e7, e8, e9, fa, fb, q, fc, fd, fe int32
	k = 0
	cE = m.G1
	if cE == 2 {
		goto x
	}
	j = l0
	bb = k
	bc = k
	bd = k
	ao = k
	ap = k
y:
	cP = m.G1
	if cP == 2 {
		goto z
	}
	A = k
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	aq = bb
	c = bc
	B = bd
C:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(A == bg) != 0 {
		goto D
	}
	f = ap
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	at = aq
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	d = j
	S = at
	aF = B
	h = ao
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	T = S
K:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(A == 1) != 0 {
		goto L
	}
M:
	b2 = T
N:
	es = m.G1
	if es == 0 {
		goto O
	}
	aJ = b2
	aK = aF
P:
	eu = m.G1
	if eu == 0 {
		goto Q
	}
	al = aJ
	am = aK
	cA = h
R:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(A == 2) != 0 {
		goto S
	}
	cB = al
T:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	cC = am
V:
	z = cC
b:
	eZ = m.G1
	if eZ == 0 {
		goto W
	}
X:
	i = z
a:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 24
	cI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = cJ
	bb = cO
	bc = cK
	bd = cL
	ao = cM
	ap = cN
	goto y
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ba
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = a9
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 24
	m.StepsLeft = b
	return 0
z:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	A = cV
	goto A
B:
	be = m.G0
	bf = be + -64
	m.G0 = bf
	aq = be
	c = bf
	B = 0
	goto C
D:
	ar = 0
	cY = m.G1
	if cY == 2 {
		goto Z
	}
	bi = ar
	bj = ar
aa:
	c5 = m.G1
	if c5 == 2 {
		goto ab
	}
	bk = ar
ac:
	dc = m.G1
	if dc == 0 {
		goto ad
	}
	C = bi
	D = bj
ae:
	df = m.G1
	if df == 0 {
		goto af
	}
	E = C
ag:
	dh = m.G1
	bn = 0
	if base.B2i32(dh == bn)|base.B2i32(bk == bn) != 0 {
		goto ah
	}
	bo = E
ai:
	as = bo
p:
	dk = m.G1
	if dk == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	du = m.G1
	if du == 1 {
		a5 = j
		a6 = aq
		a7 = B
		a8 = ao
		a9 = ap
		ba = 0
		goto j
	}
	f = bq
	goto E
Z:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = c3
	bj = c4
	goto aa
ak:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = E
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = D
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bq = 0
	goto q
ab:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bk = db
	goto ac
ad:
	dd = m.G0
	bl = dd - 16
	m.G0 = bl
	de = *(*int32)(unsafe.Add(a, _consts[65]))
	C = de
	D = bl
	goto ae
af:
	if C == 0 {
		goto al
	}
	dg = *(*int32)(unsafe.Add(a, _consts[66]))
	if dg == 0 {
		as = C
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bm
	E = bm
	goto ag
al:
	as = 18707840
	goto p
ah:
	m.StepsLeft = b - 1
	di = Fn8858(m, E)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto ak
	}
	bo = di
	goto ai
aj:
	m.G0 = D + 16
	bq = as
	goto q
F:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	at = base.B2i32(dw != 1)
	goto G
H:
	if at == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	br = j + 16
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dz&32 != 0 {
		goto ao
	}
	e = br
ap:
	r = 0
	bs = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bs == r {
		i = r
		goto a
	}
	if e&3 == 0 {
		n = e
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dB == 0 {
		goto aq
	}
	F = e + 1
	if F&3 == 0 {
		n = F
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dC == 0 {
		s = F
		goto d
	}
	G = e + 2
	if G&3 == 0 {
		n = G
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dD == 0 {
		s = G
		goto d
	}
	bt = 3
	H = e + bt
	if H&bt == 0 {
		n = H
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dE == 0 {
		s = H
		goto d
	}
	au = e + 4
	if au&3 != 0 {
		s = au
		goto d
	}
	n = au
c:
	bu = n - 5
	bv = n - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 4
	bx = bu + bw
	av = bv + bw
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	bz = -2139062144
	if (16843008-by|by)&bz == bz {
		bu = bx
		bv = av
		goto ar
	}
	bA = bx
	aw = av
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	bC = bA + bB
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dF != 0 {
		bA = bC
		aw = aw + bB
		goto as
	}
	s = bC
d:
	bD = s - e
at:
	if bD != bs {
		i = r
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dG != 46 {
		goto r
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch dH - 46 {
	case 0:
		goto au
	case 1:
		i = r
		goto a
	default:
	}
r:
	bE = 0
	m.StepsLeft = b - 1
	dJ = Fn9833(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn9824(m, e, 46, dJ+1)
	a = m.M
	b = m.StepsLeft
	dK = base.B2i32(g == 0)
	if g == 0 {
		u = bE
		v = dK
		goto e
	}
	bF = 47
	m.StepsLeft = b - 1
	bG = Fn9827(m, g, bF)
	a = m.M
	b = m.StepsLeft
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dL == bF {
		goto av
	}
	t = 0
aw:
	if t != 0 {
		u = bE
		v = t
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I == 0 {
		K = ax
		L = I
		goto k
	}
	if ax != I {
		K = ax
		L = I
		goto k
	}
	ay = g + 1
	az = 16909374
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if J == 0 {
		K = aA
		L = J
		goto k
	}
	bH = 1
	if aA == J {
		ay = ay + bH
		az = az + bH
		goto ax
	}
	K = aA
	L = J
k:
	if L-K == 0 {
		goto ay
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N == 0 {
		P = aB
		Q = N
		goto l
	}
	if aB != N {
		P = aB
		Q = N
		goto l
	}
	aC = g + 1
	aD = 16836219
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if O == 0 {
		P = aE
		Q = O
		goto l
	}
	bI = 1
	if aE == O {
		aC = aC + bI
		aD = aD + bI
		goto az
	}
	P = aE
	Q = O
l:
	if Q-P == 0 {
		goto aA
	}
	R = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dM != 46 {
		i = R
		goto a
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dN != 111 {
		i = R
		goto a
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if dO != 0 {
		i = R
		goto a
	}
	u = g
	v = R
e:
	dP = *(*int32)(unsafe.Add(a, _consts[36]))
	d = u
	S = dP
	aF = v
	h = e
	goto I
am:
	dy = *(*int32)(unsafe.Add(a, _consts[66]))
	if f != dy {
		i = B
		goto a
	}
	goto an
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(br)))
	e = dA
	goto ap
aq:
	bD = 0
	goto at
au:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if dI == 47 {
		i = r
		goto a
	}
	goto r
av:
	t = bG
	goto aw
ay:
	u = g
	v = t
	goto e
aA:
	u = g
	v = t
	goto e
J:
	if S != 0 {
		b2 = S
		goto N
	}
	T = c + 12
	goto K
L:
	w = 0
	dS = m.G1
	if dS == 2 {
		goto aB
	}
	V = T
	bJ = w
	bK = w
	bL = w
aC:
	d1 = m.G1
	if d1 == 2 {
		goto aD
	}
	bM = w
aE:
	d8 = m.G1
	if d8 == 0 {
		goto aF
	}
	bS = w
	X = bJ
	bT = bK
	Y = bL
aG:
	ec = m.G1
	if ec == 0 {
		goto aH
	}
	aI = bT
aI:
	ef = m.G1
	b0 = 0
	if base.B2i32(ef == b0)|base.B2i32(bM == b0) != 0 {
		goto aJ
	}
s:
	eh = m.G1
	if eh == 0 {
		goto aK
	}
t:
	b1 = 1
	er = m.G1
	if er == b1 {
		a5 = d
		a6 = T
		a7 = aF
		a8 = h
		a9 = f
		ba = b1
		goto j
	}
	goto M
aB:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(U)))
	dY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dX
	bJ = d0
	bK = dY
	bL = dZ
	goto aC
aL:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	goto t
aD:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bM = d7
	goto aE
aF:
	d9 = m.G0
	aG = d9 - 16
	m.G0 = aG
	bN = *(*int32)(unsafe.Add(a, _consts[37]))
	bO = *(*int32)(unsafe.Add(a, _consts[36]))
	if bO != 0 {
		W = bO
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bP
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if bR == bQ {
		W = bQ
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	W = ea
u:
	eb = *(*int32)(unsafe.Add(a, uint32(bN+44)))
	bS = base.B2i32(W != eb)
	X = aG
	bT = W
	Y = bN
	goto aG
aH:
	if bS == 0 {
		goto aM
	}
	bW = *(*int32)(unsafe.Add(a, _consts[36]))
	if bW != 0 {
		aH = bW
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bX
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	if bZ == bY {
		aH = bY
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	aH = ee
v:
	aI = aH
	goto aI
aM:
	bU = Y + 48
	ed = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = ed + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	goto s
aJ:
	m.StepsLeft = b - 1
	Fn9079(m, aI, Y, V)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aL
	}
	goto s
aK:
	m.G0 = X + 16
	goto t
O:
	et = *(*int32)(unsafe.Add(a, uint32(f+56)))
	aJ = et
	aK = 0
	goto P
Q:
	if aJ != 0 {
		z = aK
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+36)))
	aL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ev&12288 != 4096 {
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ew&12288 != 4096 {
		goto m
	}
	b3 = 16
	ex = *(*int32)(unsafe.Add(a, uint32(aa+b3)))
	ey = *(*int32)(unsafe.Add(a, uint32(aL+b3)))
	if ex != ey {
		goto m
	}
	b4 = 12
	ez = *(*int32)(unsafe.Add(a, uint32(aa+b4)))
	eA = *(*int32)(unsafe.Add(a, uint32(aL+b4)))
	if ez == eA {
		b5 = 6
		goto aN
	}
m:
	b5 = 0
aN:
	if b5&-3 == 0 {
		z = 0
		goto b
	}
	b6 = 0
	aM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if eB&12288 != 4096 {
		goto n
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eC&12288 != 4096 {
		goto n
	}
	b7 = 16
	eD = *(*int32)(unsafe.Add(a, uint32(aM+b7)))
	eE = *(*int32)(unsafe.Add(a, uint32(aN+b7)))
	if eD != eE {
		goto n
	}
	b8 = 12
	eF = *(*int32)(unsafe.Add(a, uint32(aM+b8)))
	eG = *(*int32)(unsafe.Add(a, uint32(aN+b8)))
	if eF == eG {
		b9 = 6
		goto aO
	}
n:
	b9 = 0
aO:
	if b9&-3 == 0 {
		aO = b6
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if eH != 0 {
		aO = b6
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aO = eI
w:
	if d != 0 {
		goto aP
	}
	aT = 0
aQ:
	aU = 0
	eJ = base.B2i32(aT == aU)
	cb = c + 61
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	eK = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eK
	if h&3 == aU {
		o = h
		goto f
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if eL == 0 {
		goto aR
	}
	af = h + 1
	if af&3 == 0 {
		o = af
		goto f
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eM == 0 {
		x = af
		goto g
	}
	ag = h + 2
	if ag&3 == 0 {
		o = ag
		goto f
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eN == 0 {
		x = ag
		goto g
	}
	cc = 3
	ah = h + cc
	if ah&cc == 0 {
		o = ah
		goto f
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eO == 0 {
		x = ah
		goto g
	}
	aV = h + 4
	if aV&3 != 0 {
		x = aV
		goto g
	}
	o = aV
f:
	cd = o - 5
	ce = o - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 4
	cg = cd + cf
	aW = ce + cf
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	ci = -2139062144
	if (16843008-ch|ch)&ci == ci {
		cd = cg
		ce = aW
		goto aS
	}
	cj = cg
	aX = aW
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = 1
	cl = cj + ck
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if eP != 0 {
		cj = cl
		aX = aX + ck
		goto aT
	}
	x = cl
g:
	aY = x - h
aU:
	if d != 0 {
		goto aV
	}
	a2 = aY
aW:
	a3 = 0
	*(*uint16)(unsafe.Add(a, uint32(cb))) = uint16(a3)
	*(*uint8)(unsafe.Add(a, uint32(cb)+2)) = uint8(a3)
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eJ
	if aT == aU {
		goto aX
	}
	cy = 115
aY:
	if d != 0 {
		goto aZ
	}
	cz = 0
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cz
	al = c + 20
	am = cx
	cA = a2
	goto R
aP:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ab == 0 {
		ad = aP
		ae = ab
		goto o
	}
	if aP != ab {
		ad = aP
		ae = ab
		goto o
	}
	aQ = d + 1
	aR = 16909374
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ac == 0 {
		ad = aS
		ae = ac
		goto o
	}
	ca = 1
	if aS == ac {
		aQ = aQ + ca
		aR = aR + ca
		goto a1
	}
	ad = aS
	ae = ac
o:
	aT = ae - ad
	goto aQ
aR:
	aY = 0
	goto aU
aV:
	if d&3 == 0 {
		p = d
		goto h
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eQ == 0 {
		goto a2
	}
	ai = d + 1
	if ai&3 == 0 {
		p = ai
		goto h
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if eR == 0 {
		y = ai
		goto i
	}
	aj = d + 2
	if aj&3 == 0 {
		p = aj
		goto h
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eS == 0 {
		y = aj
		goto i
	}
	cm = 3
	ak = d + cm
	if ak&cm == 0 {
		p = ak
		goto h
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if eT == 0 {
		y = ak
		goto i
	}
	aZ = d + 4
	if aZ&3 != 0 {
		y = aZ
		goto i
	}
	p = aZ
h:
	cn = p - 5
	co = p - 4
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 4
	cq = cn + cp
	a0 = co + cp
	cr = *(*int32)(unsafe.Add(a, uint32(a0)))
	cs = -2139062144
	if (16843008-cr|cr)&cs == cs {
		cn = cq
		co = a0
		goto a3
	}
	ct = cq
	a1 = a0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 1
	cv = ct + cu
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eU != 0 {
		ct = cv
		a1 = a1 + cu
		goto a4
	}
	y = cv
i:
	cw = y - d
a5:
	a2 = aY - cw
	goto aW
a2:
	cw = 0
	goto a5
aX:
	cy = 114
	goto aY
aZ:
	cz = cy
	goto a0
S:
	m.StepsLeft = b - 1
	eW = Fn5720(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		a5 = d
		a6 = al
		a7 = am
		a8 = cA
		a9 = f
		ba = 2
		goto j
	}
	cB = eW
	goto T
U:
	switch cB - 114 {
	case 0:
		z = am
		goto b
	case 1:
		goto a6
	default:
	}
	cC = 0
	goto V
a6:
	z = base.B2i32(d != 0)
	goto b
W:
	e0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e0 == 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	goto X
a7:
	an = *(*int32)(unsafe.Add(a, _consts[37]))
	e1 = *(*int32)(unsafe.Add(a, uint32(an+184)))
	e2 = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if e1 == e2 {
	}
	a4 = an + 48
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	cD = e3 - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD
	*(*int32)(unsafe.Add(a, uint32(c+12))) = cD
	e4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e4 == 0 {
		goto a9
	}
ba:
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(an+44))) = 0
	goto ba
Y:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
}
func Fn5719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bD, bE, bF, bG, bH, l, bI, bJ, bK, bL, bM, bN, e, d, x int32
	var aJ, aK, aL, bO, bP, bQ, bR, bS, bT, bU, j, bV, bW, aj, bX, bY int32
	var bZ, c, H, n, b0, b1, ak, aM, aN, aO, y, b2, aP, I, b3, b4 int32
	var b5, b6, b7, J, b8, b9, ca, cb, K, al, am, an, cc, cd, ce, cf int32
	var cg, ch, ci, ao, cj, ck, L, cl, aQ, aR, cm, cn, z, co, cp, cq int32
	var cr, ap, aq, ar, cs, ct, aS, cu, aT, cv, aU, aV, aW, aX, aY, cw int32
	var cx, cy, cz, cA, cB, N, cC, cD, cE, aZ, cF, O, cG, as, cH, cI int32
	var cJ, cK, cL, at, cM, cN, cO, f, a0, a1, cP, cQ, cR, cS, cT, cU int32
	var cV, A, cW, cX, a2, P, o, cY, cZ, c0, B, c1, a3, c2, a4, c3 int32
	var c4, au, c5, C, c6, a5, c7, a6, c8, av, c9, Q, da, db, dc, a7 int32
	var dd, de, a8, R, a9, df, dg, dh, ba, di, S, T, U, dj, dk, dl int32
	var dm, dn, do, aw, dp, dq, dr, bb, bc, ds, V, dt, bd, du, dv, dw int32
	var dx, dy, be, dz, dA, W, X, dB, dC, dD, dE, dF, dG, dH, ax, dI int32
	var bf, Y, dJ, dK, D, dL, dM, ay, dN, dO, bg, dP, dQ, bh, bi, bj int32
	var dR, dS, dT, dU, dV, dW, bk, dX, dY, dZ, bl, d0, E, d1, bm, bn int32
	var bo, d2, bp, bq, g, F, d3, G, d4, br, bs, d5, bt, az, Z, aA int32
	var aB, aC, aa, bu, ab, ac, h, d6, bv, d7, bw, d8, d9, aD, ea, k int32
	var eb, aE, ad, aF, aG, aH, ae, bx, af, ag, ec, ed, ee, ef, by, eg int32
	var eh, aI, ei, i, p, ej, ah, ek, bz, bA, el, em, bB, en, bC, ai int32
	var eo, q, r, s, t, u, ep, eq, er, es, et, eu, v, ev, ew, ex int32
	_ = dO
	w = 0
	bD = m.G1
	if bD == 2 {
		goto n
	}
	e = l0
	d = l1
	x = l2
	aJ = w
	aK = w
	aL = w
o:
	bO = m.G1
	if bO == 2 {
		goto p
	}
	j = w
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	c = aJ
	H = aK
	n = aL
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	y = H
u:
	b2 = m.G1
	aP = 0
	if base.B2i32(b2 == aP)|base.B2i32(j == aP) != 0 {
		goto v
	}
	O = d
w:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	V = O
y:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	E = y
A:
	d1 = m.G1
	if d1 == 0 {
		goto B
	}
	bp = V
	bq = E
C:
	g = bp
	F = bq
c:
	d3 = m.G1
	if d3 != 0 {
		goto D
	}
	G = base.B2i32(c == 0)
E:
	d4 = m.G1
	if d4 == 0 {
		goto F
	}
	h = G
G:
	d6 = m.G1
	if h != 0 {
		goto H
	}
	bv = 1
I:
	if bv != 0 {
		goto J
	}
	k = e
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	aI = k
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	i = aI
	p = h
b:
	ej = m.G1
	if ej != 0 {
		goto Q
	}
	ah = 1
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	bB = i
T:
	en = m.G1
	if en == 0 {
		goto U
	}
	bC = ah
V:
	ai = bC
e:
	eo = m.G1
	if eo == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bI
	d = bN
	x = bJ
	aJ = bK
	aK = bL
	aL = bM
	goto o
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = u
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	m.StepsLeft = b
	return 0
p:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	j = bU
	goto q
r:
	bW = m.G0
	aj = bW - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	bX = Fn9833(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bY = Fn9824(m, d, 46, bX+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c = bY
	H = base.B2i32(bZ != 46)
	n = aj
	goto s
t:
	if H != 0 {
		g = d
		F = H
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ak = b1 - 46
	switch ak {
	case 0:
		goto X
	case 1:
		aO = ak
	default:
		g = d
		F = ak
		goto c
	}
Y:
	y = aO
	goto u
X:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aN = base.B2i32(aM != 47)
	if aM != 47 {
		g = d
		F = aN
		goto c
	}
	aO = aN
	goto Y
v:
	I = 0
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	K = d
	al = I
	am = I
	an = I
aa:
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	ao = I
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	L = K
ae:
	cl = m.G1
	aQ = 0
	if base.B2i32(cl == aQ)|base.B2i32(ao == aQ) != 0 {
		goto af
	}
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	z = L
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	ap = al
	aq = am
	ar = an
ak:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ao == 1) != 0 {
		goto al
	}
	aT = z
am:
	cv = m.G1
	if cv == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = m.G1
	if cF == 1 {
		q = e
		r = d
		s = c
		t = y
		u = 0
		goto a
	}
	O = aZ
	goto w
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = b8
	al = cb
	am = b9
	an = ca
	goto aa
i:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aY
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aV
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aZ = 0
	goto h
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ao = ci
	goto ac
ad:
	if K != 0 {
		z = K
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	L = ck
	goto ae
af:
	aR = 0
	m.StepsLeft = b - 1
	Fn3986(m, L, 16845204, aR)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aU = L
		aV = al
		aW = am
		aX = an
		aY = aR
		goto i
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cq = Fn9833(m, z)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = cq
	aq = cr
	ar = cp
	goto ak
al:
	m.StepsLeft = b - 1
	ct = Fn7520(m, ar, z, ap, aq)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cu = m.G1
	if cu == aS {
		aU = z
		aV = ap
		aW = aq
		aX = ar
		aY = aS
		goto i
	}
	aT = ct
	goto am
an:
	aZ = aT
	goto h
x:
	as = 0
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	f = O
	a0 = as
	a1 = as
ap:
	cP = m.G1
	if cP == 2 {
		goto aq
	}
	A = as
ar:
	cW = m.G1
	if cW == 0 {
		goto as
	}
	P = a0
	o = a1
at:
	cY = m.G1
	if cY == 0 {
		goto au
	}
	B = P
av:
	c1 = m.G1
	if B != 0 {
		goto aw
	}
	a3 = 1
ax:
	if a3 != 0 {
		goto ay
	}
	C = B
az:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(A == 1) != 0 {
		goto aA
	}
	av = f
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	Q = av
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(A == 2) != 0 {
		goto aE
	}
	a7 = Q
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	a8 = a7
aH:
	R = a8
	a9 = C
aI:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(A == 3) != 0 {
		goto aJ
	}
	ba = R
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = 1
	ds = m.G1
	if ds == bc {
		q = e
		r = O
		s = c
		t = y
		u = bc
		goto a
	}
	V = bb
	goto y
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(at)))
	cN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	f = cM
	a0 = cO
	a1 = cN
	goto ap
d:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = U
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = S
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = o
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	bb = 0
	goto j
aq:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	A = cV
	goto ar
as:
	cX = m.G0
	a2 = cX - 16
	m.G0 = a2
	P = base.B2i32(f == 0)
	o = a2
	goto at
au:
	if P != 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cZ&31 == 5 {
		R = f
		a9 = P
		goto aI
	}
k:
	c0 = *(*int32)(unsafe.Add(a, _consts[61]))
	B = c0
	goto av
aw:
	a3 = c1
	goto ax
ay:
	c2 = m.G1
	a4 = 0
	if base.B2i32(c2 == a4)|base.B2i32(A == a4) != 0 {
		goto aM
	}
	au = B
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
aP:
	C = au
	goto az
aM:
	m.StepsLeft = b - 1
	c3 = Fn7932(m, 16856401, 7)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		S = f
		T = B
		U = 0
		goto d
	}
	au = c3
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[61])) = au
	goto aP
aA:
	a5 = 0
	m.StepsLeft = b - 1
	c7 = Fn8756(m, f, C, a5, a5, f)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c8 = m.G1
	if c8 == a6 {
		S = f
		T = C
		U = a6
		goto d
	}
	av = c7
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = av
	Q = o + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn7599(m, Q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		S = Q
		T = C
		U = 2
		goto d
	}
	a7 = db
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a8 = de
	goto aH
aJ:
	m.StepsLeft = b - 1
	dg = Fn4276(m, R)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		S = R
		T = a9
		U = 3
		goto d
	}
	ba = dg
	goto aK
aL:
	m.G0 = o + 16
	bb = ba
	goto j
z:
	bd = 2
	du = m.G1
	if du == bd {
		goto aQ
	}
	W = bd
	X = V
aR:
	dB = m.G1
	if dB == 2 {
		goto aS
	}
	ax = w
aT:
	dI = m.G1
	bf = 0
	if base.B2i32(dI == bf)|base.B2i32(ax == bf) != 0 {
		goto aU
	}
	D = W
aV:
	dL = m.G1
	if dL == 0 {
		goto aW
	}
	ay = X
aX:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ax == 1) != 0 {
		goto aY
	}
aZ:
	dQ = m.G1
	if dQ == 0 {
		bl = D
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d0 = m.G1
	if d0 == 1 {
		q = e
		r = V
		s = c
		t = y
		u = 2
		goto a
	}
	E = bl
	goto A
aQ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(be)))
	dA = *(*int32)(unsafe.Add(a, uint32(be)+4))
	W = dA
	X = dz
	goto aR
m:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bj
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bl = 0
	goto l
aS:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ax = dH
	goto aT
aU:
	Y = 0
	m.StepsLeft = b - 1
	dJ = Fn4295(m, X, W, Y, Y, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bh = W
		bi = X
		bj = Y
		goto m
	}
	D = dJ
	goto aV
aW:
	dM = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ay = dM
	goto aX
aY:
	m.StepsLeft = b - 1
	dO = Fn7521(m, D, ay)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dP = m.G1
	if dP == bg {
		bh = D
		bi = ay
		bj = bg
		goto m
	}
	goto aZ
B:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	bm = E + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	bo = base.B2i32(bn&32 == 0)
	if bn&32 == 0 {
		g = bm
		F = bo
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = d2
	bq = bo
	goto C
D:
	G = F
	goto E
F:
	if G != 0 {
		i = e
		p = G
		goto b
	}
	br = 47
	m.StepsLeft = b - 1
	bs = Fn9827(m, c, br)
	a = m.M
	b = m.StepsLeft
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if d5 == br {
		goto a0
	}
	bt = 0
a1:
	if bt != 0 {
		i = e
		p = G
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z == 0 {
		ab = az
		ac = Z
		goto f
	}
	if az != Z {
		ab = az
		ac = Z
		goto f
	}
	aA = c + 1
	aB = 16909374
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aa == 0 {
		ab = aC
		ac = aa
		goto f
	}
	bu = 1
	if aC == aa {
		aA = aA + bu
		aB = aB + bu
		goto a2
	}
	ab = aC
	ac = aa
f:
	h = ac - ab
	goto G
a0:
	bt = bs
	goto a1
H:
	bv = d6
	goto I
J:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(j == 3) != 0 {
		goto a3
	}
	aD = e
a4:
	ea = m.G1
	if ea == 0 {
		goto a5
	}
	k = aD
	goto K
a3:
	bw = 1
	m.StepsLeft = b - 1
	d8 = Fn5721(m, e, g, c, bw, 0, x)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == bw {
		q = e
		r = g
		s = c
		t = h
		u = 3
		goto a
	}
	aD = d8
	goto a4
a5:
	ai = base.B2i32(aD != 0)
	goto e
L:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad == 0 {
		af = aE
		ag = ad
		goto g
	}
	if aE != ad {
		af = aE
		ag = ad
		goto g
	}
	aF = c + 1
	aG = 16836219
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if ae == 0 {
		af = aH
		ag = ae
		goto g
	}
	bx = 1
	if aH == ae {
		aF = aF + bx
		aG = aG + bx
		goto a6
	}
	af = aH
	ag = ae
g:
	if ag-af != 0 {
		goto a7
	}
a8:
	goto M
a7:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ec != 46 {
		i = k
		p = h
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ed != 111 {
		i = k
		p = h
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ee != 0 {
		i = k
		p = h
		goto b
	}
	goto a8
N:
	by = 0
	m.StepsLeft = b - 1
	eg = Fn5721(m, k, g, c, by, by, x)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		q = k
		r = g
		s = c
		t = h
		u = 4
		goto a
	}
	aI = eg
	goto O
P:
	ai = base.B2i32(aI != 0)
	goto e
Q:
	ah = c
	goto R
S:
	bz = 0
	bA = 1
	m.StepsLeft = b - 1
	el = Fn5721(m, i, g, bz, bA, bz, x)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == bA {
		q = i
		r = g
		s = ah
		t = p
		u = 5
		goto a
	}
	bB = el
	goto T
U:
	if bB != 0 {
		ai = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	bC = 0
	goto V
W:
	m.G0 = n + 16
	m.StepsLeft = b
	return ai
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bi, bj, bk, bl, bm, R, bn, bo, bp, S, T, U, bq, br, bs int32
	var bt, bu, bv, bw, V, bx, by, k, u, bz, av, bA, aw, bB, bC, bD int32
	var bE, bF, W, bG, bH, bI, e, X, ax, bJ, bK, bL, bM, bN, bO, bP int32
	var v, bQ, bR, ay, l, bS, az, w, bT, bU, bV, bW, bX, x, bY, bZ int32
	var b0, b1, c, f, n, aA, b2, b3, b4, b5, b6, b7, b8, Y, b9, g int32
	var ca, cb, aB, aC, aD, y, z, cc, Z, aE, cd, aF, ce, cf, cg, aG int32
	var ch, aH, A, B, ci, cj, aa, ck, aI, cl, cm, aJ, aK, aL, aM, cn int32
	var co, cp, cq, cr, cs, C, ct, cu, cv, aN, cw, o, cx, cy, D, cz int32
	var aO, cA, cB, E, cC, cD, cE, cF, cG, aP, ab, ac, ad, cH, cI, cJ int32
	var cK, cL, cM, ae, cN, cO, cP, aQ, cQ, aR, cR, af, cS, ag, cT, cU int32
	var cV, cW, cX, ah, cY, cZ, c0, h, ai, aS, c1, c2, c3, c4, c5, c6 int32
	var c7, F, c8, c9, aT, p, da, aU, G, db, dc, dd, de, df, H, dg int32
	var dh, di, dj, d, i, q, aV, dk, dl, dm, dn, do, dp, dq, aj, dr int32
	var j, ds, dt, aW, aX, aY, I, J, du, ak, aZ, dv, a0, dw, dx, dy int32
	var a1, dz, a2, K, L, dA, dB, al, dC, a3, dD, dE, a4, a5, a6, a7 int32
	var dF, dG, dH, dI, dJ, dK, N, dL, dM, dN, a8, dO, r, dP, dQ, O int32
	var dR, a9, dS, dT, am, dU, dV, dW, dX, ba, an, ao, ap, dY, dZ, d0 int32
	var d1, d2, d3, aq, d4, d5, d6, bb, bc, d7, bd, d8, d9, P, ea, ar int32
	var eb, be, as, at, bf, ec, s, ed, ee, Q, ef, bg, bh, eg, eh, ei int32
	var ej, ek, el, au, em, en, eo int32
	t = 0
	bi = m.G1
	if bi == 2 {
		goto o
	}
	S = l0
	T = l1
	U = l3
p:
	bq = m.G1
	if bq == 2 {
		goto q
	}
	V = t
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	k = T
	u = U
t:
	bz = m.G1
	if k != 0 {
		goto u
	}
	av = 1
v:
	if av != 0 {
		goto w
	}
	af = k
x:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(V == 1) != 0 {
		goto y
	}
	bd = af
z:
	d8 = m.G1
	if d8 == 0 {
		goto A
	}
g:
	d9 = m.G1
	if d9 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bn
	T = bo
	U = bp
	goto p
h:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bh
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(au))) = S
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = u
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 12
	m.StepsLeft = b
	return 0
q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	V = bw
	goto r
s:
	if U != 0 {
		by = *(*int32)(unsafe.Add(a, uint32(T)))
		k = base.B2i32(l2 == 0)
		u = by
		goto t
	}
	m.StepsLeft = b
	return 1
u:
	av = bz
	goto v
w:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(V == aw) != 0 {
		goto C
	}
	aR = k
D:
	cR = m.G1
	if cR == 0 {
		goto g
	}
	af = aR
	goto x
C:
	bB = m.G1
	if bB == 2 {
		goto E
	}
	e = u
	X = t
	ax = t
F:
	bJ = m.G1
	if bJ == 2 {
		goto G
	}
	v = t
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	l = ax
J:
	bS = m.G1
	az = 0
	if base.B2i32(bS == az)|base.B2i32(v == az) != 0 {
		goto K
	}
	o = X
L:
	cx = m.G1
	if cx == 0 {
		goto M
	}
	D = e
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(v == 1) != 0 {
		goto O
	}
P:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	E = D
R:
	cC = m.G1
	if cC == 0 {
		goto S
	}
T:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(v == 2) != 0 {
		goto U
	}
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cQ = m.G1
	if cQ == 1 {
		bg = k
		bh = 0
		goto h
	}
	aR = aQ
	goto D
E:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	bH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e = bG
	X = bI
	ax = bH
	goto F
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ad
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aQ = 0
	goto i
G:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	v = bP
	goto H
I:
	bR = m.G0
	ay = bR - 16
	m.G0 = ay
	l = ay
	goto J
K:
	w = 0
	bT = m.G1
	if bT == 2 {
		goto X
	}
	c = e
	f = 18083856
	n = w
	aA = w
Y:
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	Y = w
aa:
	b9 = m.G1
	if b9 != 0 {
		goto ab
	}
	g = base.B2i32(c == 0)
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	aD = w
	y = n
	z = g
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
ag:
	cd = m.G1
	aF = 0
	if base.B2i32(cd == aF)|base.B2i32(Y == aF) != 0 {
		goto ah
	}
ai:
	cf = m.G1
	if cf == 0 {
		goto aj
	}
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	A = y
	B = z
c:
	ci = m.G1
	if ci == 0 {
		goto am
	}
	aa = f
an:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(Y == 1) != 0 {
		goto ao
	}
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = m.G1
	if cw == 1 {
		ab = e
		ac = X
		ad = 0
		goto b
	}
	o = aN
	goto L
X:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = bY
	f = bZ
	n = b1
	aA = b0
	goto Y
k:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aM
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aN = 0
	goto j
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	Y = b8
	goto aa
ab:
	g = aA
	goto ac
ad:
	if g != 0 {
		A = n
		B = g
		goto c
	}
	if c&3 != 0 {
		A = n
		B = g
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		A = n
		B = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = aB & -2
	aD = aC
	y = aB
	z = aC
	goto ae
af:
	Z = aD
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == Z {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aE != 0 {
		Z = aE
		goto ar
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4012(m, z, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aJ = f
		aK = y
		aL = z
		aM = 0
		goto k
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aG = c + 20
	if y&1 != 0 {
		goto as
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ch
at:
	aN = aH
	goto j
as:
	aH = aG
	goto at
am:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = cj
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4013(m, c, aa)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cl = m.G1
	if cl == aI {
		aJ = aa
		aK = A
		aL = B
		aM = aI
		goto k
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if o != 0 {
		E = e
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	cy = *(*int32)(unsafe.Add(a, _consts[70]))
	D = cy
	goto N
O:
	m.StepsLeft = b - 1
	Fn3986(m, D, 16835165, l)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cA = m.G1
	if cA == aO {
		ab = D
		ac = o
		ad = aO
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(E+20))) = 0
	goto T
U:
	m.StepsLeft = b - 1
	Fn8020(m, o)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ab = E
		ac = o
		ad = 2
		goto b
	}
	goto V
W:
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	m.G0 = l + 16
	if 4096 <= uint32(cG) {
		goto au
	}
	aP = 0
av:
	aQ = aP
	goto i
au:
	aP = 6
	goto av
y:
	ag = 0
	cT = m.G1
	if cT == 2 {
		goto aw
	}
	h = u
	ai = ag
	aS = ag
ax:
	c1 = m.G1
	if c1 == 2 {
		goto ay
	}
	F = ag
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	p = aS
aB:
	da = m.G1
	aU = 0
	if base.B2i32(da == aU)|base.B2i32(F == aU) != 0 {
		goto aC
	}
	r = ai
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	O = h
aF:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	am = O
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(F == 2) != 0 {
		goto aK
	}
aL:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = 1
	d7 = m.G1
	if d7 == bc {
		bg = af
		bh = bc
		goto h
	}
	bd = bb
	goto z
aw:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	h = cY
	ai = c0
	aS = cZ
	goto ax
d:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ap
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	bb = 0
	goto l
ay:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	F = c7
	goto az
aA:
	c9 = m.G0
	aT = c9 - 16
	m.G0 = aT
	p = aT
	goto aB
aC:
	G = 0
	db = m.G1
	if db == 2 {
		goto aN
	}
	d = h
	i = 18083856
	q = G
	aV = G
aO:
	dk = m.G1
	if dk == 2 {
		goto aP
	}
	aj = G
aQ:
	dr = m.G1
	if dr != 0 {
		goto aR
	}
	j = base.B2i32(d == 0)
aS:
	ds = m.G1
	if ds == 0 {
		goto aT
	}
	aY = G
	I = q
	J = j
aU:
	du = m.G1
	if du == 0 {
		goto aV
	}
aW:
	dv = m.G1
	a0 = 0
	if base.B2i32(dv == a0)|base.B2i32(aj == a0) != 0 {
		goto aX
	}
aY:
	dx = m.G1
	if dx == 0 {
		goto aZ
	}
a0:
	dy = m.G1
	if dy == 0 {
		goto a1
	}
	K = I
	L = J
e:
	dA = m.G1
	if dA == 0 {
		goto a2
	}
	al = i
a3:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aj == 1) != 0 {
		goto a4
	}
a5:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dO = m.G1
	if dO == 1 {
		an = h
		ao = ai
		ap = 0
		goto d
	}
	r = a8
	goto aD
aN:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	di = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d = dg
	i = dh
	q = dj
	aV = di
	goto aO
n:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = a7
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	a8 = 0
	goto m
aP:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aj = dq
	goto aQ
aR:
	j = aV
	goto aS
aT:
	if j != 0 {
		K = q
		L = j
		goto e
	}
	if d&3 != 0 {
		K = q
		L = j
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if dt&31 != 12 {
		K = q
		L = j
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = aW & -2
	aY = aX
	I = aW
	J = aX
	goto aU
aV:
	ak = aY
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ak {
		goto a0
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aZ != 0 {
		ak = aZ
		goto a7
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4012(m, J, i)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		a4 = i
		a5 = I
		a6 = J
		a7 = 0
		goto n
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	a1 = d + 20
	if I&1 != 0 {
		goto a8
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dz
a9:
	a8 = a2
	goto m
a8:
	a2 = a1
	goto a9
a2:
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	al = dB
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4013(m, d, al)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dD = m.G1
	if dD == a3 {
		a4 = al
		a5 = K
		a6 = L
		a7 = a3
		goto n
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if r != 0 {
		am = h
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	dQ = *(*int32)(unsafe.Add(a, _consts[70]))
	O = dQ
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3986(m, O, 16835165, p)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dS = m.G1
	if dS == a9 {
		an = O
		ao = r
		ap = a9
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn8020(m, r)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		an = am
		ao = r
		ap = 2
		goto d
	}
	goto aL
aM:
	dX = *(*int32)(unsafe.Add(a, uint32(am)))
	m.G0 = p + 16
	if 4096 <= uint32(dX) {
		goto ba
	}
	ba = 0
bb:
	bb = ba
	goto l
ba:
	ba = 6
	goto bb
A:
	if bd == 0 {
		goto g
	}
	m.StepsLeft = b
	return 0
B:
	P = *(*int32)(unsafe.Add(a, uint32(S)))
	ea = m.G0
	ar = ea - 16
	m.G0 = ar
	if P == 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, _consts[37]))
	if eb != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn9842(m, P)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ar + 16
	m.StepsLeft = b
	return 2
bc:
	be = *(*int32)(unsafe.Add(a, _consts[36]))
	if be == 0 {
		goto bd
	}
	s = be
be:
	if s == 0 {
		Q = s
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[47]))
	if ed != 0 {
		Q = s
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn4531(m, ee, P)
	a = m.M
	b = m.StepsLeft
	goto f
a:
	m.StepsLeft = b - 1
	ef = Fn4441(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, ef, P)
	a = m.M
	b = m.StepsLeft
	goto f
bd:
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	at = 0
	if as == at {
		Q = at
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if bf == 0 {
		Q = at
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	s = ec
	goto be
}
func Fn5902(m *base.Module, l0 int32, l1 int32) int32 {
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
	c7 = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = c7
	aa = be ^ L - be
	goto ag
ah:
	aC = 1
	m.StepsLeft = b - 1
	c9 = Fn3245(m, Z, aC, aC)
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
	dI = *(*int32)(unsafe.Add(a, _consts[10]))
	af = dI
	ag = bP ^ Q - bP
	goto aE
aF:
	aL = 1
	m.StepsLeft = b - 1
	dK = Fn3245(m, af, aL, aL)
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
	eh = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = eh
	aj = bZ ^ S - bZ
	goto aU
aV:
	aQ = 1
	m.StepsLeft = b - 1
	ej = Fn3245(m, ai, aQ, aQ)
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
	ez = Fn3322(m, R, ak)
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
	eU = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = eU
	ap = cb ^ U - cb
	goto ba
bb:
	aV = 1
	m.StepsLeft = b - 1
	eW = Fn3245(m, ao, aV, aV)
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
	fb = Fn3308(m, aq, g)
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
	fx = *(*int32)(unsafe.Add(a, _consts[10]))
	au = fx
	av = cp ^ V - cp
	goto br
bs:
	a3 = 1
	m.StepsLeft = b - 1
	fz = Fn3245(m, au, a3, a3)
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
func Fn6410(m *base.Module, l0 int32) int32 {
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
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	O = bm
	f = ao
	goto m
n:
	if O == 0 {
		goto V
	}
W:
	br = *(*int32)(unsafe.Add(a, _consts[72]))
	u = br
	goto o
V:
	bo = m.G0
	P = 16
	Q = bo - P
	m.G0 = Q
	ap = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bJ = Fn3056(m, aw, E)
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
	*(*int32)(unsafe.Add(a, _consts[72])) = v
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3068(m, v, 66, 2)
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
	b1 = Fn7925(m, c)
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
	T = *(*int32)(unsafe.Add(a, _consts[72]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[71]))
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
	H = 18073200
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
	aM = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aM
	cu = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	Z = cw
	aa = Y
	goto aw
ax:
	m.StepsLeft = b - 1
	cy = Fn4467(m, Z, W, X, H)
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
	Fn4460(m, d, c)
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
	z = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn4460(m, J, d)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[71]))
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
	N = 18073200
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
	aX = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	do = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+328)))
	ak = dq
	al = aj
	goto aK
aL:
	m.StepsLeft = b - 1
	ds = Fn4467(m, ak, ah, ai, N)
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
	Fn4460(m, g, n)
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
func Fn6521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bP, bQ, bR, bS, bT, c, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, p, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, b8, b9, ca, cb, cc, cd, ce, S, cf, aP, aQ, cg, aR int32
	var aS, y, T, U, aT, h, z, aU, V, aV, W, aW, aX, aY, ch, aZ int32
	var X, a0, a1, a2, a3, Y, A, j, B, n, q, ci, cj, a4, a5, a6 int32
	var a7, C, D, i, k, f, r, a8, ck, cl, E, cm, cn, Z, co, a9 int32
	var cp, aa, ab, ba, bb, cq, cr, o, bc, cs, ct, bd, be, cu, s, cv int32
	var cw, bf, cx, ac, ad, F, ae, G, af, H, cy, bg, ag, cz, cA, cB int32
	var cC, cD, ah, cE, cF, cG, ai, g, bh, cH, cI, cJ, cK, cL, cM, cN int32
	var aj, cO, bi, bj, I, cP, J, cQ, bk, bl, ak, cR, bm, cS, cT, bn int32
	var al, K, cU, L, am, cV, cW, an, ao, cX, cY, bo, cZ, bp, c0, bq int32
	var br, bs, bt, c1, c2, c3, c4, c5, c6, ap, c7, c8, c9, N, da, l int32
	var db, O, dc, aq, ar, dd, bu, de, as, df, dg, bv, bw, t, u, v int32
	var w, x, dh, di, bx, dj, by, at, au, bz, av, aw, dk, bA, ax, bB int32
	var bC, bD, bE, P, Q, bF, bG, bH, dl, dm, bI, dn, bJ, do, dp, ay int32
	var az, dq, bK, bL, aA, dr, bM, bN, bO, ds, dt, du, dv, dw, dx, d int32
	var dy, dz, dA int32
	var R, aB int64
	e = 0
	bP = m.G1
	if bP == 2 {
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
	b8 = m.G1
	if b8 == 2 {
		goto m
	}
	S = e
n:
	cf = m.G1
	if cf == 0 {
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
	ch = m.G1
	if ch == 0 {
		goto r
	}
	Y = aT
	A = aU
	j = aV
	B = aW
	n = aX
	q = aY
s:
	ci = m.G1
	if ci == 0 {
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
	ck = m.G1
	if ck == 0 {
		goto w
	}
	E = a8
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	Z = C
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	F = Z
	ae = D
	G = i
	af = f
	H = r
B:
	cy = m.G1
	bg = 0
	if base.B2i32(cy == bg)|base.B2i32(S == bg) != 0 {
		goto C
	}
	l = G
D:
	db = m.G1
	if db == 0 {
		goto E
	}
	O = F
F:
	dc = m.G1
	if dc == 0 {
		goto G
	}
	ar = O
H:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(S == 1) != 0 {
		goto I
	}
J:
	as = ar
c:
	df = m.G1
	if df == 0 {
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
	dh = m.G1
	if dh == 0 {
		goto M
	}
	at = t
	au = u
	bz = v
	av = w
	aw = x
N:
	dk = m.G1
	if dk == 0 {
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
	dl = m.G1
	if dl == 0 {
		goto R
	}
S:
	az = Q
d:
	dq = m.G1
	if dq != 0 {
		goto T
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	bL = bK
U:
	aA = bL
e:
	dr = m.G1
	if dr == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 56
	bT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = bU
	aC = b7
	aD = bV
	aE = bW
	aF = bX
	aG = bY
	aH = bZ
	aI = b0
	aJ = b1
	aK = b2
	aL = b3
	aM = b4
	aN = b5
	aO = b6
	goto l
f:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bO
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bN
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
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 56
	m.StepsLeft = b
	return 0
m:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	S = ce
	goto n
o:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = aP
	aS = cg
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
	cj = *(*int32)(unsafe.Add(a, uint32(A+24)))
	a4 = 0
	a5 = a4
	a6 = a4
	a7 = cj
	goto u
w:
	cl = *(*int32)(unsafe.Add(a, uint32(k+r)))
	E = base.B2i32(cl != C)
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
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f+86))))
	Z = base.B2i32(cn&32 == 0)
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
	cq = base.B2i32(bb&64 == 0)
	if bb&64 == 0 {
		t = cq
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
	cs = base.B2i32(i != o)
	if i != o {
		t = cs
		u = ab
		v = i
		w = f
		x = o
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bd
	be = 0
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	s = cu & 2147418113
	cv = base.B2i32(s == 858980353)
	if s == 858980353 {
		ac = cv
		ad = be
		goto h
	}
	cw = base.B2i32(s == 1145307137)
	if s == 1145307137 {
		ac = cw
		ad = be
		goto h
	}
	bf = j - 4
	cx = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bf
	ad = cx
h:
	F = bd
	ae = ac
	G = ad
	af = s
	H = ct + k
	goto B
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+108)))
	cp = base.B2i32(q != a9)
	if q != a9 {
		t = cp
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
	cr = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	o = cr
	goto g
C:
	ag = 0
	cz = m.G1
	if cz == 2 {
		goto ab
	}
	ai = F
	g = G
	bh = ag
ac:
	cH = m.G1
	if cH == 2 {
		goto ad
	}
	aj = ag
ae:
	cO = m.G1
	if cO == 0 {
		goto af
	}
	bj = ag
	I = bh
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	J = ai
ai:
	cQ = m.G1
	if cQ|J == 0 {
		goto aj
	}
	ak = J
ak:
	cR = m.G1
	bm = 0
	if base.B2i32(cR == bm)|base.B2i32(aj == bm) != 0 {
		goto al
	}
	bn = g
am:
	al = ak
	K = bn
i:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	L = al
	am = K
ao:
	cV = m.G1
	if cV == 0 {
		goto ap
	}
	an = am
	ao = I
aq:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aj == 1) != 0 {
		goto ar
	}
	bp = L
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	da = m.G1
	if da == 1 {
		bM = F
		bN = G
		bO = 0
		goto f
	}
	l = N
	goto D
ab:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cE
	g = cF
	bh = cG
	goto ac
j:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bt
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bs
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	N = 0
	goto b
ad:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aj = cN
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
	cS = Fn6410(m, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		bq = ak
		br = g
		bs = I
		bt = 0
		goto j
	}
	bn = cS
	goto am
an:
	N = K
	goto b
ap:
	cW = *(*int32)(unsafe.Add(a, _consts[71]))
	an = am & -4
	ao = cW
	goto aq
ar:
	m.StepsLeft = b - 1
	cY = Fn8597(m, L, an, ao, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cZ = m.G1
	if cZ == bo {
		bq = L
		br = an
		bs = ao
		bt = bo
		goto j
	}
	bp = cY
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
	Fn4460(m, h, l)
	a = m.M
	b = m.StepsLeft
	bu = 1
	de = m.G1
	if de == bu {
		bM = ar
		bN = l
		bO = bu
		goto f
	}
	goto J
K:
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = dg | 512
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	bw = bv
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	di = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bx = 16
	dj = *(*int32)(unsafe.Add(a, uint32(h+bx)))
	by = 2
	aA = k + (di + dj<<(uint(by)%32) - n<<(uint(by)%32)) - bx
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
	dm = base.B2i32(P == 0)
	if P == 0 {
		az = Q
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if dn&2 != 0 {
		goto au
	}
	bJ = 4
	do = *(*int32)(unsafe.Add(a, uint32(bI-bJ)))
	dp = *(*int32)(unsafe.Add(a, uint32(do&-4+bJ)))
	ay = dp
av:
	if ay != 0 {
		T = bE
		U = P
		aT = dm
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
	ay = 0
	goto av
T:
	bL = az
	goto U
V:
	m.G0 = y + 16
	m.StepsLeft = b
	return aA
}
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cb, cc, cd, ce, cf, o, cg, ch, ci, cj, ck, cl, cm, cn, af int32
	var k, A, aR, ag, ah, r, aS, co, cp, cq, cr, cs, ct, cu, d, cv int32
	var cw, B, cx, C, c, ai, cy, aT, aj, cz, cA, cB, cC, cD, aU, cE int32
	var cF, D, aV, cG, cH, cI, cJ, cK, cL, cM, aW, cN, aX, s, aY, cO int32
	var cP, cQ, aZ, cR, cS, ak, cT, a0, cU, cV, cW, cX, cY, cZ, c0, a1 int32
	var c1, c2, c3, a2, c4, a3, c5, a4, c6, a5, a6, E, t, w, c7, a7 int32
	var c8, c9, a8, da, a9, F, db, ba, bb, dc, dd, al, de, G, df, dg int32
	var H, dh, di, dj, bc, dk, I, bd, dl, dm, J, be, bf, dn, bg, bh int32
	var p, K, n, l, do, L, dp, am, dq, dr, ds, dt, du, bi, dv, dw int32
	var N, bj, dx, dy, dz, dA, dB, dC, dD, bk, dE, bl, u, bm, dF, dG int32
	var dH, bn, dI, dJ, an, dK, bo, dL, dM, dN, dO, dP, dQ, dR, bp, dS int32
	var dT, dU, bq, dV, br, dW, dX, bs, dY, bt, bu, y, O, bv, bw, dZ int32
	var d0, d1, bx, P, d2, by, bz, d3, d4, ao, bA, bB, d5, Q, ap, d6 int32
	var d7, d8, bC, d9, ea, bD, aq, x, eb, ar, R, as, at, au, S, bE int32
	var T, U, bF, bG, bH, av, ec, bI, ed, ee, ef, eg, eh, bJ, ei, ej int32
	var V, bK, ek, el, em, en, eo, ep, eq, bL, er, es, W, X, et, bM int32
	var eu, ev, bN, ew, ex, ey, ez, eA, eB, eC, bO, eD, eE, eF, bP, eG int32
	var z, eH, bQ, aw, eI, eJ, eK, bR, eL, ax, ay, az, Y, aA, eM, aB int32
	var eN, eO, eP, eQ, eR, aC, eS, eT, eU, Z, bS, bT, eV, eW, eX, eY int32
	var eZ, e0, e1, aD, e2, e3, bU, e4, aa, aE, e5, bV, e6, e7, aF, e8 int32
	var e9, fa, bW, fb, fc, bX, bY, fd, fe, ff, fg, fh, fi, aG, fj, fk int32
	var fl, fm, fn, bZ, aH, aI, ab, aJ, fo, fp, ac, fq, fr, fs, b0, aK int32
	var b1, b2, b3, ft, aL, fu, fv, fw, fx, fy, aM, fz, fA, fB, ad, b4 int32
	var b5, fC, fD, fE, fF, fG, fH, fI, aN, fJ, fK, b6, fL, ae, aO, fM int32
	var b7, fN, fO, aP, fP, fQ, fR, b8, fS, fT, b9, ca, fU, fV, fW, fX int32
	var fY, fZ, aQ, f0, f1, f2, f3, f4, e, f, g, h, i, j, f5, f6 int32
	var f7, f8, f9, ga, q, gb, gc, gd int32
	v = 0
	cb = m.G1
	if cb == 2 {
		goto l
	}
	af = l0
	k = l1
	A = l2
	aR = v
	ag = v
	ah = v
	r = v
	aS = v
m:
	co = m.G1
	if co == 2 {
		goto n
	}
	d = v
o:
	cv = m.G1
	if cv == 0 {
		goto p
	}
	C = af
	c = aR
	ai = aS
q:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(d == aT) != 0 {
		goto r
	}
	a3 = C
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	E = a3
	t = ag
	w = ah
u:
	c7 = m.G1
	if t != 0 {
		goto v
	}
	a7 = 1
w:
	if a7 != 0 {
		goto x
	}
	F = E
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	G = F
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	H = G
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	bc = H
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	p = bc
	K = t
	n = w
	l = r
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	L = k
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	br = L
K:
	dW = m.G1
	dX = m.G1
	if dX != 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 127
	bu = int32(uint32(dY)>>22) & bt
	y = bs
	O = bu
	bv = base.B2i32(bu != bt)
M:
	if bv != 0 {
		goto N
	}
	bw = 1
O:
	if bw != 0 {
		goto P
	}
	P = O
Q:
	d2 = m.G1
	if d2 == 0 {
		goto R
	}
	Q = y
	ap = P
S:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	bC = Q
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	bD = ap
W:
	aq = bC
	x = bD
X:
	eb = m.G1
	if eb == 0 {
		goto Y
	}
	av = p
Z:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	z = av
ab:
	eH = m.G1
	if eH == 0 {
		goto ac
	}
	aw = aq
ad:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	bR = z
af:
	eL = m.G1
	if eL == 0 {
		goto ag
	}
	ax = bR
	ay = aw
	az = x
	Y = n
	aA = l
ah:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
aj:
	fn = m.G1
	if fn == 0 {
		goto ak
	}
	bZ = ax
	aH = ay
	aI = az
	ab = Y
	aJ = aA
al:
	fo = m.G1
	if fo == 0 {
		goto am
	}
	ac = bZ
an:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
ap:
	fs = m.G1
	if fs == 0 {
		goto aq
	}
	b0 = ac
	aK = aH
	b1 = aI
	b2 = ab
	b3 = aJ
ar:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
at:
	f4 = m.G1
	if f4 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = cg
	k = cn
	A = ch
	aR = ci
	ag = cj
	ah = ck
	r = cl
	aS = cm
	goto m
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = j
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = ai
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 32
	m.StepsLeft = b
	return 0
n:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	d = cu
	goto o
p:
	cw = m.G0
	B = cw - 16
	m.G0 = B
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	C = B + 8
	c = B
	ai = cx
	goto q
r:
	aj = 0
	cz = m.G1
	if cz == 2 {
		goto av
	}
	D = C
	aV = aj
aw:
	cG = m.G1
	if cG == 2 {
		goto ax
	}
	aW = aj
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
	s = aV
	aY = aj
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
aC:
	cQ = m.G1
	aZ = 0
	if base.B2i32(cQ == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aD
	}
	ak = s
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
aG:
	a0 = ak
aH:
	cU = m.G1
	if cU == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		e = C
		f = k
		g = ag
		h = ah
		i = r
		j = 0
		goto a
	}
	a3 = a2
	goto s
av:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	cF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	D = cE
	aV = cF
	goto aw
aJ:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = D
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	a2 = 0
	goto c
ax:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aW = cM
	goto ay
az:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	s = aX
	aY = base.B2i32(aX == 0)
	goto aA
aB:
	if aY != 0 {
		goto d
	}
	if s&3 != 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if cP&31 == 5 {
		a0 = s
		goto aH
	}
d:
	goto aC
aD:
	m.StepsLeft = b - 1
	cR = Fn6087(m, s, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aJ
	}
	ak = cR
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	goto aG
aI:
	a2 = a0
	goto c
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 127
	a6 = int32(uint32(c6)>>22) & a5
	E = a6
	t = base.B2i32(a6 != a5)
	w = a4
	goto u
v:
	a7 = c7
	goto w
x:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 1) != 0 {
		goto aK
	}
	a9 = E
aL:
	F = a9
	goto y
aK:
	m.StepsLeft = b - 1
	c9 = Fn3561(m, w)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	da = m.G1
	if da == a8 {
		e = E
		f = k
		g = t
		h = w
		i = r
		j = a8
		goto a
	}
	a9 = c9
	goto aL
z:
	ba = 0
	if F < ba {
		al = ba
		goto e
	}
	bb = F & 16777215
	dc = *(*int32)(unsafe.Add(a, _consts[40]))
	if dc <= bb {
		al = 0
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[41])))
	al = dd
e:
	de = *(*int32)(unsafe.Add(a, uint32(al+12)))
	G = base.B2i32(2 <= de)
	goto A
B:
	if G != 0 {
		ax = G
		ay = k
		az = t
		Y = w
		aA = r
		goto ah
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = dg
	goto C
D:
	m.StepsLeft = b - 1
	di = Fn7606(m, H)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		e = H
		f = k
		g = t
		h = w
		i = r
		j = 2
		goto a
	}
	bc = di
	goto E
F:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = I + 16
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if dl&32 != 0 {
		goto aM
	}
	J = bd
aN:
	be = 61
	m.StepsLeft = b - 1
	bf = Fn9827(m, J, be)
	a = m.M
	b = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if dn == be {
		goto aO
	}
	bg = 0
aP:
	if bg != 0 {
		bZ = J
		aH = k
		aI = t
		ab = I
		aJ = r
		goto al
	}
	bh = 2
	p = J
	K = bh
	n = I
	l = base.B2i32(k == bh)
	goto G
aM:
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = dm
	goto aN
aO:
	bg = bf
	goto aP
H:
	if l != 0 {
		aq = k
		x = K
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	L = c + 12
	goto I
J:
	am = 0
	dq = m.G1
	if dq == 2 {
		goto aQ
	}
	N = L
	bj = am
aR:
	dx = m.G1
	if dx == 2 {
		goto aS
	}
	bk = am
aT:
	dE = m.G1
	if dE == 0 {
		goto aU
	}
	u = bj
	bm = am
aV:
	dF = m.G1
	if dF == 0 {
		goto aW
	}
aX:
	dH = m.G1
	bn = 0
	if base.B2i32(dH == bn)|base.B2i32(bk == bn) != 0 {
		goto aY
	}
	an = u
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
a1:
	bo = an
a2:
	dL = m.G1
	if dL == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		e = p
		f = L
		g = K
		h = n
		i = l
		j = 3
		goto a
	}
	br = bq
	goto K
aQ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	dw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	N = dv
	bj = dw
	goto aR
a4:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = N
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = u
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	bq = 0
	goto f
aS:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bk = dD
	goto aT
aU:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	u = bl
	bm = base.B2i32(bl == 0)
	goto aV
aW:
	if bm != 0 {
		goto g
	}
	if u&3 != 0 {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if dG&31 == 5 {
		bo = u
		goto a2
	}
g:
	goto aX
aY:
	m.StepsLeft = b - 1
	dI = Fn6087(m, u, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto a4
	}
	an = dI
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	goto a1
a3:
	bq = bo
	goto f
L:
	y = br
	O = K
	bv = l
	goto M
N:
	bw = dW
	goto O
P:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 4) != 0 {
		goto a5
	}
	bx = O
a6:
	P = bx
	goto Q
a5:
	m.StepsLeft = b - 1
	d0 = Fn3561(m, y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		e = p
		f = y
		g = O
		h = n
		i = l
		j = 4
		goto a
	}
	bx = d0
	goto a6
R:
	by = 0
	if P < by {
		ao = by
		goto h
	}
	bz = P & 16777215
	d3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if d3 <= bz {
		ao = 0
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[41])))
	ao = d4
h:
	bA = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	bB = base.B2i32(2 <= bA)
	if 2 <= bA {
		b0 = p
		aK = y
		b1 = bB
		b2 = n
		b3 = l
		goto ar
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = d5
	ap = bB
	goto S
T:
	m.StepsLeft = b - 1
	d7 = Fn7606(m, Q)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		e = p
		f = Q
		g = ap
		h = n
		i = l
		j = 5
		goto a
	}
	bC = d7
	goto U
V:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = ea
	goto W
Y:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if R == 0 {
		T = ar
		U = R
		goto b
	}
	if ar != R {
		T = ar
		U = R
		goto b
	}
	as = p + 1
	at = 16926272
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if S == 0 {
		T = au
		U = S
		goto b
	}
	bE = 1
	if au == S {
		as = as + bE
		at = at + bE
		goto a7
	}
	T = au
	U = S
b:
	bF = U - T
	if bF == 0 {
		goto a8
	}
	bH = bF
a9:
	av = bH
	goto Z
a8:
	bG = A + 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = x
	bH = bG
	goto a9
aa:
	bI = 0
	ed = m.G1
	if ed == 2 {
		goto ba
	}
	V = x
	bK = bI
bb:
	ek = m.G1
	if ek == 2 {
		goto bc
	}
	bL = bI
bd:
	er = m.G1
	if er == 0 {
		goto be
	}
	X = bK
bf:
	et = m.G1
	bM = 0
	if base.B2i32(et == bM)|base.B2i32(bL == bM) != 0 {
		goto bg
	}
	bN = V
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eG = m.G1
	if eG == 1 {
		e = av
		f = aq
		g = x
		h = n
		i = l
		j = 6
		goto a
	}
	z = bP
	goto ab
ba:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ej = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	V = ei
	bK = ej
	goto bb
bj:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = V
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = X
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	bP = 0
	goto i
bc:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bL = eq
	goto bd
be:
	es = m.G0
	W = es - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = n
	X = W
	goto bf
bg:
	m.StepsLeft = b - 1
	eu = Fn3058(m, 2, X)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bj
	}
	bN = eu
	goto bh
bi:
	m.G0 = X + 16
	bP = bN
	goto i
ac:
	bQ = z + 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	aw = bQ
	goto ad
ae:
	m.StepsLeft = b - 1
	eJ = Fn3070(m, ai, z)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		e = z
		f = aw
		g = x
		h = n
		i = l
		j = 7
		goto a
	}
	bR = eJ
	goto af
ag:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
ai:
	aB = 0
	eN = m.G1
	if eN == 2 {
		goto bk
	}
	Z = Y
	bS = aB
	bT = aB
bl:
	eV = m.G1
	if eV == 2 {
		goto bm
	}
	aD = aB
bn:
	e2 = m.G1
	if e2 == 0 {
		goto bo
	}
	aa = bS
	aE = bT
bp:
	e5 = m.G1
	bV = 0
	if base.B2i32(e5 == bV)|base.B2i32(aD == bV) != 0 {
		goto bq
	}
	aF = Z
br:
	e8 = m.G1
	if e8 == 0 {
		goto bs
	}
bt:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aD == 1) != 0 {
		goto bu
	}
bv:
	fc = m.G1
	if fc == 0 {
		goto bw
	}
bx:
	fm = m.G1
	if fm == 1 {
		e = ax
		f = ay
		g = az
		h = Y
		i = aA
		j = 8
		goto a
	}
	goto aj
bk:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	eT = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Z = eS
	bS = eU
	bT = eT
	goto bl
j:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bY
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bX
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aE
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto bx
bm:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aD = e1
	goto bn
bo:
	e3 = m.G0
	bU = e3 - 16
	m.G0 = bU
	e4 = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = bU
	aE = e4
	goto bp
bq:
	m.StepsLeft = b - 1
	e6 = Fn4278(m, Z)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		bX = Z
		bY = 0
		goto j
	}
	aF = e6
	goto br
bs:
	e9 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3986(m, aE, 16816752, aa)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fb = m.G1
	if fb == bW {
		bX = aF
		bY = bW
		goto j
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	fp = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = fp
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3986(m, ac, 16996257, c)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		e = ac
		f = aH
		g = aI
		h = ab
		i = aJ
		j = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aL = 0
	fu = m.G1
	if fu == 2 {
		goto by
	}
	ad = aK
	b4 = aL
	b5 = aL
bz:
	fC = m.G1
	if fC == 2 {
		goto bA
	}
	aN = aL
bB:
	fJ = m.G1
	if fJ == 0 {
		goto bC
	}
	ae = b4
	aO = b5
bD:
	fM = m.G1
	b7 = 0
	if base.B2i32(fM == b7)|base.B2i32(aN == b7) != 0 {
		goto bE
	}
	aP = ad
bF:
	fP = m.G1
	if fP == 0 {
		goto bG
	}
bH:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(aN == 1) != 0 {
		goto bI
	}
bJ:
	fT = m.G1
	if fT == 0 {
		goto bK
	}
bL:
	f3 = m.G1
	if f3 == 1 {
		e = b0
		f = aK
		g = b1
		h = b2
		i = b3
		j = 10
		goto a
	}
	goto at
by:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 12
	fy = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(aM)))
	fA = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ad = fz
	b4 = fB
	b5 = fA
	goto bz
k:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = ca
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b9
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aO
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	goto bL
bA:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aN = fI
	goto bB
bC:
	fK = m.G0
	b6 = fK - 16
	m.G0 = b6
	fL = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = b6
	aO = fL
	goto bD
bE:
	m.StepsLeft = b - 1
	fN = Fn4278(m, ad)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		b9 = ad
		ca = 0
		goto k
	}
	aP = fN
	goto bF
bG:
	fQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3986(m, aO, 16816752, ae)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fS = m.G1
	if fS == b8 {
		b9 = aP
		ca = b8
		goto k
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7308(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, c, aq, t, k int32
	var l, a0, a1, a2, a3, a4, a5, a6, e, a7, u, a8, G, H, v, a9 int32
	var ar, ba, as, bb, bc, bd, at, I, be, au, av, Q, J, n, bf, w int32
	var aw, R, S, T, bg, ax, bh, bi, ay, az, bj, U, aA, bk, aB, bl int32
	var K, d, V, bm, aC, x, y, bn, aD, bo, bp, bq, br, aE, aF, W int32
	var o, p, bs, L, X, Y, bt, bu, bv, aG, bw, bx, q, Z, by, aH int32
	var bz, aI, aJ, bA, bB, N, aK, aL, aa, z, A, bC, O, ab, ac, bD int32
	var bE, bF, ad, bG, bH, P, bI, bJ, ae, af, ag, ah, bK, B, C, D int32
	var E, bL, bM, bN, ai, aj, ak, al, bO, bP, bQ, am, an, ao, ap, bR int32
	var bS, bT, aM, aN, aO, aP, bU, bV, bW, f, g, h, i, j, bX, bY int32
	var bZ, b0, b1, b2, F, b3, b4, b5 int32
	r = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	c = l0
	aq = r
	t = r
	k = r
	l = r
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	e = r
h:
	a7 = m.G1
	if a7 != 0 {
		goto i
	}
	u = base.B2i32(c == 0)
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	H = u
	v = t
l:
	a9 = m.G1
	if v != 0 {
		goto m
	}
	ar = 1
n:
	if ar != 0 {
		goto o
	}
	I = H
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	Q = I
	J = v
	n = l
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	S = Q
	T = k
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	ay = S
	az = T
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	K = ay
	d = J
	V = az
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	x = K
	y = V
B:
	bn = m.G1
	if y != 0 {
		goto C
	}
	aD = 1
D:
	if aD != 0 {
		goto E
	}
F:
	br = m.G1
	if br == 0 {
		goto G
	}
	W = x
	o = y
	p = n
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	Y = W
J:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	aG = Y
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	aa = aG
	z = o
	A = p
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
	ac = aa
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	ad = ac
V:
	bG = m.G1
	if bG|A&1 == 0 {
		goto W
	}
	P = d
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	ae = ad
	af = P
	ag = z
	ah = A
d:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	B = ae
	C = af
	D = ag
	E = ah
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	ai = B
	aj = C
	ak = D
	al = E
ae:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	bQ = m.G1
	if bQ == 0 {
		goto ah
	}
	am = ai
	an = aj
	ao = ak
	ap = al
ai:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	bT = m.G1
	if bT == 0 {
		goto al
	}
	aM = am
	aN = an
	aO = ao
	aP = ap
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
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
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = aV
	aq = aW
	t = aZ
	k = aX
	l = aY
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = j
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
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
	e = a6
	goto h
i:
	u = aq
	goto j
k:
	if u != 0 {
		B = u
		C = t
		D = k
		E = l
		goto b
	}
	if c&3 != 0 {
		B = u
		C = t
		D = k
		E = l
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		B = G
		C = t
		D = k
		E = l
		goto b
	}
	H = G
	v = base.B2i32(G&16415 != 16389)
	goto l
m:
	ar = a9
	goto n
o:
	ba = m.G1
	as = 0
	if base.B2i32(ba == as)|base.B2i32(e == as) != 0 {
		goto aq
	}
ar:
	bc = m.G1
	if bc != 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bd
at:
	I = at
	goto p
aq:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = H
		g = v
		h = k
		i = l
		j = 0
		goto a
	}
	goto ar
as:
	at = H
	goto at
q:
	if I&31 != 12 {
		ai = I
		aj = v
		ak = k
		al = l
		goto ae
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	Q = av
	J = av
	n = au
	goto r
s:
	w = Q
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(w == 18079884)
	if w == 18079884 {
		ay = w
		az = aw
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if R != 0 {
		w = R
		goto au
	}
	S = R
	T = aw
	goto t
u:
	m.StepsLeft = b - 1
	Fn4012(m, J, 18079884)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bh = m.G1
	if bh == ax {
		f = S
		g = J
		h = T
		i = n
		j = ax
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	U = c + 20
	aA = n & 1
	if aA != 0 {
		goto av
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U)))
	aB = bk
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	K = base.B2i32(bl == 0)
	d = U
	V = aA
	goto z
av:
	aB = U
	goto aw
A:
	if K != 0 {
		ae = K
		af = d
		ag = V
		ah = n
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aC
	y = base.B2i32(uint32(aC) < 33554432)
	goto B
C:
	aD = bn
	goto D
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 2) != 0 {
		goto ax
	}
ay:
	bq = m.G1
	if bq == 0 {
		goto az
	}
	goto F
ax:
	m.StepsLeft = b - 1
	Fn7297(m, c, 4047, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		f = x
		g = d
		h = y
		i = n
		j = 2
		goto a
	}
	goto ay
az:
	m.StepsLeft = b
	return c
G:
	if x&31 != 12 {
		am = x
		an = d
		ao = y
		ap = n
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	W = aF
	o = aF
	p = aE
	goto H
I:
	L = W
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 18079884 {
		aG = L
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if X != 0 {
		L = X
		goto aA
	}
	Y = X
	goto J
K:
	m.StepsLeft = b - 1
	Fn4012(m, o, 18079884)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		f = Y
		g = d
		h = o
		i = p
		j = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if p&1 != 0 {
		goto aB
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bx
aC:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(Z) < 5 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aH = int32(int64(by) + int64(int32(8)<<(uint(Z)%32)))
	if aH == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z<<3)+uint32(_consts[53])))
	aI = bz << 2
	if aI == 0 {
		goto c
	}
	base.MemoryFill(m, aH, int32(0), aI)
c:
	aJ = q + 3
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bB = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bB)
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554431 < uint32(N) {
		ae = N
		af = d
		ag = o
		ah = p
		goto d
	}
	if N&31 != 12 {
		aM = N
		aN = d
		aO = o
		aP = p
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aa = aL
	z = aL
	A = aK
	goto P
aB:
	q = d
	goto aC
Q:
	O = aa
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 18079884 {
		ad = O
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ab != 0 {
		O = ab
		goto aD
	}
	ac = ab
	goto R
S:
	m.StepsLeft = b - 1
	Fn4012(m, z, 18079884)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = ac
		g = d
		h = z
		i = A
		j = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bH
	goto X
Y:
	m.StepsLeft = b - 1
	Fn7500(m, P)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = ad
		g = P
		h = z
		i = A
		j = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return c
ab:
	m.StepsLeft = b - 1
	Fn4096(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		f = B
		g = C
		h = D
		i = E
		j = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = ai
		g = aj
		h = ak
		i = al
		j = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = am
		g = an
		h = ao
		i = ap
		j = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = aM
		g = aN
		h = aO
		i = aP
		j = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7550(m *base.Module, l0 int32, l1 int32) int32 {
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
	cx = Fn3561(m, c)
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
	cA = *(*int32)(unsafe.Add(a, _consts[40]))
	if cA <= a6 {
		aC = 0
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[41])))
	aC = cB
f:
	a7 = aC + 12
	cC = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cC
	goto D
F:
	bb = *(*int32)(unsafe.Add(a, _consts[35]))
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
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	c4 = Fn4453(m, ab, Y, Z, bh, aa, aK)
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
	Fn4454(m, i)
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
	ds = Fn3561(m, c)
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
	dv = *(*int32)(unsafe.Add(a, _consts[40]))
	if dv <= bI {
		aM = 0
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[41])))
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
	dC = Fn3561(m, c)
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
	dI = Fn3590(m, d, D)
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
	bM = *(*int32)(unsafe.Add(a, _consts[35]))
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
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	eb = Fn4453(m, at, aq, ar, bR, as, aT)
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
	Fn4454(m, j)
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
	Fn7580(m, E, L, H)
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
func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4098(m, d)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[74]))
	W = b2
	goto T
U:
	aE = 0
	m.StepsLeft = b - 1
	Fn3986(m, W, 16901031, aE)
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
	Fn7557(m, j)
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
	Fn4096(m, j)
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
	cU = Fn7836(m, f, T)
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
	di = Fn7658(m, e, D)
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
	Fn7524(m, c)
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
	dN = Fn3561(m, c)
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
	dQ = Fn3568(m, af)
	a = m.M
	b = m.StepsLeft
	a6 = dQ + 12
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = a6
	a8 = dR
	goto be
bg:
	m.StepsLeft = b - 1
	Fn7514(m, c, N, 0, ah)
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
	ed = Fn3561(m, e)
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
	eg = *(*int32)(unsafe.Add(a, _consts[40]))
	if eg <= bk {
		aq = 0
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[41])))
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
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cd = Fn6949(m, Q, al, am, an, aQ, aR)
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
	z = *(*int32)(unsafe.Add(a, _consts[35]))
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
	c0 = Fn6937(m, S, at)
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
	dk = Fn6087(m, x, 5, 16860535, 3377)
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
	dp = Fn3593(m, c, q)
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
	Fn7646(m, c, p, H, q, 0, I)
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
	dM = Fn3590(m, J, bl)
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
	dS = Fn3590(m, V, aD)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[75]))
	W = d7
	goto W
X:
	m.StepsLeft = b - 1
	Fn3986(m, W, 16902087, 0)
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
	ec = *(*int32)(unsafe.Add(a, _consts[75]))
	ab = ec
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3986(m, ab, 16832173, n)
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
	eh = *(*int32)(unsafe.Add(a, _consts[75]))
	ah = eh
	ai = n + 16
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3986(m, ah, 16902125, ai)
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
	em = *(*int32)(unsafe.Add(a, _consts[74]))
	aM = em
	goto am
an:
	m.StepsLeft = b - 1
	Fn3986(m, aM, 16901366, 0)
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
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = Fn3561(m, d)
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
	bt = *(*int32)(unsafe.Add(a, _consts[40]))
	if bt <= aB {
		ad = 0
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[41])))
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
	bz = Fn7533(m, P, R, Q)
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
	bG = Fn7595(m, d)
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
	bK = Fn7098(m, c, e, v, v)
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
	bQ = Fn3604(m, E, f, 0, c)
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
	bU = Fn7098(m, c, e, x, f)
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
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[76]))))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[77]))
	Y = b5
	Z = s + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3986(m, Y, 16816166, Z)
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
	cb = *(*int32)(unsafe.Add(a, _consts[77]))
	aq = cb
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3986(m, aq, 16813651, s)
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
func Fn7876(m *base.Module, l0 int32, l1 int32) int32 {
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
	da = Fn7874(m, r, w)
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
	ae = 4335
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
	Fn3392(m, q, 4714, ae)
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
	Fn3989(m, q, 2)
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
	dB = *(*int32)(unsafe.Add(a, _consts[63]))
	aN = dB
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3986(m, aN, 16803714, 0)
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
	R = 16783770
	aQ = 3484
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
	d7 = Fn3426(m, ai, bV, 10)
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
	ea = Fn7933(m, R)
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
	Fn8675(m, ak, aS, aQ, aR, bX)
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
	S = 16912854
	aW = 3484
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
	eG = Fn3426(m, an, bZ, 10)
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
	eJ = Fn7933(m, S)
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
	Fn8675(m, ap, aY, aW, aX, b1)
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
	T = 16805228
	a2 = 4336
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
	ff = Fn3426(m, as, b4, 10)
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
	fi = Fn7933(m, T)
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
	Fn8675(m, au, a4, a2, a3, b6)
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
	U = 16797385
	a8 = 4337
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
	fO = Fn3426(m, ax, b9, 10)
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
	fR = Fn7933(m, U)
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
	Fn8675(m, az, ba, a8, a9, cb)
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
	V = 16937262
	be = 4338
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
	gn = Fn3426(m, aC, ce, 10)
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
	gr = Fn7933(m, V)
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
	Fn8675(m, aE, bg, be, bf, cg)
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
	gN = Fn7925(m, L)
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
	g8 = *(*int32)(unsafe.Add(a, _consts[10]))
	aH = g8
	aI = cw ^ W - cw
	goto bF
bG:
	br = 1
	m.StepsLeft = b - 1
	ha = Fn3245(m, aH, br, br)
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
	hq = Fn7925(m, L)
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
	Fn8676(m, bv, bw, 9, bz, by)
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
	h0 = Fn7922(m, N)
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
	h4 = Fn7938(m, P)
	a = m.M
	b = m.StepsLeft
	cH = h4
	goto bZ
af:
	m.StepsLeft = b - 1
	h6 = Fn7925(m, aJ)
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
	Fn8676(m, bB, bC, 9, bF, bE)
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
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aY, aZ, a0, a1, a2, H, a3, a4, a5, a6, f, I, c, an, a7 int32
	var a8, a9, ba, bb, bc, bd, j, be, bf, ao, ap, p, bg, aq, bh, ar int32
	var X, as, bi, bj, J, bk, at, Y, bl, bm, bn, bo, bp, au, bq, br int32
	var k, av, bs, bt, bu, bv, bw, bx, by, Z, bz, aw, K, ax, bA, L int32
	var bB, ay, bC, bD, aa, bE, q, az, bF, bG, ab, bH, bI, aA, bJ, aB int32
	var bK, aC, aD, aE, bL, bM, bN, bO, bP, bQ, aF, bR, bS, bT, ac, bU int32
	var g, bV, aG, bW, ad, bX, bY, aH, bZ, r, b0, b1, b2, b3, b4, b5 int32
	var b6, s, b7, b8, b9, ca, cb, h, aI, d, e, aJ, cc, cd, ce, cf int32
	var cg, ch, ci, l, cj, ck, aK, t, n, cl, ae, u, cm, aL, af, cn int32
	var aM, co, cp, cq, aN, cr, o, cs, v, ct, w, cu, cv, cw, ag, cx int32
	var cy, aO, cz, N, O, P, cA, cB, cC, x, y, z, A, cD, cE, cF int32
	var cG, cH, cI, B, cJ, cK, cL, aP, cM, aQ, cN, aR, C, Q, cO, aS int32
	var ah, cP, aT, aU, R, S, cQ, ai, cR, cS, aj, cT, ak, aV, al, cU int32
	var aW, T, am, U, cV, aX, cW, cX, V, cY, D, E, F, G, cZ, c0 int32
	var c1, c2, c3, c4, W, c5, c6, c7 int32
	i = 0
	aY = m.G1
	if aY == 2 {
		goto k
	}
	f = l0
	I = l1
	c = l2
	an = i
l:
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	j = i
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	ap = i
	p = an
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	J = I
r:
	bk = m.G1
	at = 0
	if base.B2i32(bk == at)|base.B2i32(j == at) != 0 {
		goto s
	}
	g = J
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	ad = f
v:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	r = ad
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aQ = r
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	R = aQ
	S = g
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	aj = c
F:
	cT = m.G1
	if cT == 0 {
		V = aj
		goto d
	}
	ak = R
	aV = S
	al = aj
G:
	cU = m.G1
	aW = 0
	if base.B2i32(cU == aW)&base.B2i32(aW <= ak) != 0 {
		V = al
		goto d
	}
	T = ak
	am = aV
	U = al
g:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	cX = m.G1
	if cX == 0 {
		goto J
	}
	V = U
d:
	cY = m.G1
	if cY == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = a3
	I = a4
	c = a5
	an = a6
	goto l
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = G
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = D
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	m.StepsLeft = b
	return 0
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	j = bd
	goto n
o:
	bf = m.G0
	ao = bf - 16
	m.G0 = ao
	ap = base.B2i32(f <= 0)
	p = ao
	goto p
q:
	if ap != 0 {
		ak = f
		aV = I
		al = c
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f<<2+I-4)))
	bh = m.G0
	ar = 16
	X = bh - ar
	m.G0 = X
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = as
	bi = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bj = Fn8580(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + ar
	if bj == 0 {
		T = f
		am = aq
		U = c
		goto g
	}
	J = aq
	goto r
s:
	Y = 0
	bl = m.G1
	if bl == 2 {
		goto L
	}
	k = J
	av = Y
M:
	bs = m.G1
	if bs == 2 {
		goto N
	}
	Z = Y
O:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	K = av
	ax = Y
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
	L = K
S:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(Z == ay) != 0 {
		goto T
	}
	aa = k
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	q = aa
	az = L
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	ab = az
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(Z == 1) != 0 {
		goto Z
	}
	aB = q
aa:
	bK = m.G1
	if bK == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bU = m.G1
	if bU == 1 {
		D = f
		E = J
		F = c
		G = 0
		goto a
	}
	g = ac
	goto t
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	br = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k = bq
	av = br
	goto M
h:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aE
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ac = 0
	goto e
N:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Z = by
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	K = aw
	ax = aw & 32768
	goto Q
R:
	if ax != 0 {
		q = k
		az = K
		goto W
	}
	L = int32(uint32(K)>>16) & 15
	goto S
T:
	m.StepsLeft = b - 1
	bC = Fn4738(m, k, L)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aC = k
		aD = L
		aE = 0
		goto h
	}
	aa = bC
	goto U
V:
	ac = aa
	goto e
X:
	bG = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ab = bG
	goto Y
Z:
	m.StepsLeft = b - 1
	bI = Fn4738(m, q, ab)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bJ = m.G1
	if bJ == aA {
		aC = q
		aD = ab
		aE = aA
		goto h
	}
	aB = bI
	goto aa
ab:
	ac = aB
	goto e
u:
	aG = f - 1
	if aG != 0 {
		T = aG
		am = g
		U = c
		goto g
	}
	bW = base.B2i32(g == 2)
	if g == 2 {
		V = c
		goto d
	}
	ad = bW
	goto v
w:
	m.StepsLeft = b - 1
	bY = Fn7897(m, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bZ = m.G1
	if bZ == aH {
		D = ad
		E = g
		F = c
		G = aH
		goto a
	}
	r = bY
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	goto z
A:
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	h = g
	aI = i
	d = r
	e = i
	aJ = i
ad:
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	l = i
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	t = aI
	n = aJ
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	u = t
aj:
	cm = m.G1
	if u != 0 {
		goto ak
	}
	aL = 1
al:
	af = 0
	cn = m.G1
	if base.B2i32(cn == af)|base.B2i32(l == af) != 0 {
		goto am
	}
	aM = af
an:
	if aM != 0 {
		goto ao
	}
ap:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 1) != 0 {
		goto aq
	}
	o = h
ar:
	cs = m.G1
	if cs != 0 {
		goto as
	}
	v = base.B2i32(e == 0)
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
	w = e
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 2) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		aO = w
		goto ay
	}
	ag = w
az:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 3) != 0 {
		goto aA
	}
aB:
	aO = ag
ay:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	N = o
	O = v
	P = aO
f:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 4) != 0 {
		goto aD
	}
aE:
	cC = m.G1
	if cC == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cM = m.G1
	if cM == 1 {
		D = r
		E = g
		F = c
		G = 2
		goto a
	}
	aQ = aP
	goto B
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = cb
	aI = b9
	d = b7
	e = b8
	aJ = ca
	goto ad
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = A
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	aP = 0
	goto i
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	l = ci
	goto af
ag:
	ck = m.G0
	aK = ck - 16
	m.G0 = aK
	t = base.B2i32(d == 0)
	n = aK
	goto ah
ai:
	if t != 0 {
		N = h
		O = t
		P = e
		goto f
	}
	if d&3 != 0 {
		N = h
		O = t
		P = e
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&2048 != 0 {
		N = h
		O = ae
		P = e
		goto f
	}
	u = base.B2i32(ae&16415 != 16389)
	goto aj
ak:
	aL = cm
	goto al
am:
	aM = aL
	goto an
ao:
	m.StepsLeft = b - 1
	Fn7557(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = h
		y = u
		z = e
		A = 0
		goto b
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cq = Fn6087(m, h, 8, 16857462, 3409)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cr = m.G1
	if cr == aN {
		x = h
		y = u
		z = e
		A = aN
		goto b
	}
	o = cq
	goto ar
as:
	v = u
	goto at
au:
	if v != 0 {
		ag = e
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	w = n + 4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4727(m, o, 2623, w)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		x = o
		y = v
		z = w
		A = 2
		goto b
	}
	goto ax
aA:
	m.StepsLeft = b - 1
	Fn4727(m, o, 2624, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		x = o
		y = v
		z = ag
		A = 3
		goto b
	}
	goto aB
aC:
	m.G0 = n + 16
	aP = d
	goto i
aD:
	m.StepsLeft = b - 1
	Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		x = N
		y = O
		z = P
		A = 4
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	C = c + 4
c:
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q == 0 {
		goto aG
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if cO&8220 != 0 {
		goto aH
	}
	aT = Q
aI:
	aU = aT
aJ:
	R = p + 12
	S = aU
	goto D
j:
	switch c {
	case 0:
		C = 18723716
		goto c
	default:
	case 2:
		goto aK
	case 6:
		goto aL
	}
	if c&1 != 0 {
		goto aM
	}
	aR = 18725212
aN:
	C = aR
	goto c
aL:
	C = 18723712
	goto c
aK:
	C = 18723708
	goto c
aM:
	aR = 18723644
	goto aN
aG:
	aU = 0
	goto aJ
aH:
	aS = Q
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if cP&8220 != 0 {
		aS = ah
		goto aO
	}
	aT = ah
	goto aI
E:
	ai = 1
	m.StepsLeft = b - 1
	cR = Fn6079(m, ai, R, S, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == ai {
		D = R
		E = S
		F = c
		G = 3
		goto a
	}
	aj = cR
	goto F
H:
	aX = 0
	m.StepsLeft = b - 1
	Fn8594(m, T, aX, aX)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		D = T
		E = am
		F = U
		G = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = p + 16
	m.StepsLeft = b
	return V
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, c, ad, ae, aG, aH, L, aI, aJ, o, p, bT, bU, bV, bW, bX int32
	var bY, bZ, k, b0, aK, af, aL, q, l, r, b1, b2, N, b3, b4, ag int32
	var aM, aN, b5, b6, aO, b7, b8, ah, ai, aP, aQ, aR, b9, aS, ca, aT int32
	var aU, aj, ak, cb, aV, cc, cd, aW, ce, aX, f, e, cf, cg, aY, ch int32
	var d, ci, al, cj, O, ck, aZ, P, Q, cl, E, cm, cn, co, cp, cq int32
	var s, cr, cs, ct, cu, cv, cw, cx, am, F, an, a0, a1, R, S, cy int32
	var cz, cA, cB, cC, cD, cE, T, cF, cG, a2, U, V, cH, cI, W, cJ int32
	var a3, a4, cK, cL, G, cM, a5, X, cN, a6, cO, a7, cP, C, cQ, a8 int32
	var cR, a9, ao, ap, cS, cT, cU, aq, cV, ar, as, at, au, av, cW, cX int32
	var cY, cZ, c0, c1, t, c2, c3, c4, ba, c5, bb, Y, bc, c6, Z, c7 int32
	var bd, c8, c9, be, bf, n, bg, i, bh, H, da, db, D, aa, dc, bi int32
	var dd, ab, aw, de, df, dg, I, dh, bj, bk, J, ax, di, dj, K, dk int32
	var dl, dm, ay, dn, do, bl, bm, dp, dq, bn, az, aA, dr, bo, bp, bq int32
	var br, bs, bt, ds, bu, dt, du, dv, dw, dx, bv, dy, dz, aB, bw, dA int32
	var dB, dC, dD, dE, dF, dG, bx, dH, dI, ac, dJ, aC, aD, dK, by, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, bz, dT, dU, dV, dW, dX, dY, aE, dZ int32
	var bA, bB, bC, d0, d1, u, v, w, x, y, z, A, B, d2, d3, d4 int32
	var d5, d6, d7, h, d8, d9, ea int32
	var aF, bD int64
	j = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	c = l0
	ad = l1
	ae = l2
	aG = j
	aH = j
	L = j
	aI = j
	aJ = j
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
	aL = aG
	q = aH
	l = aI
	r = aJ
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	aj = aL
	ak = r
q:
	cb = m.G1
	aV = 0
	if base.B2i32(cb == aV)|base.B2i32(k == aV) != 0 {
		goto r
	}
	aW = aj
s:
	ce = m.G1
	if ce != 0 {
		goto t
	}
	aX = c
u:
	f = aW
	e = aX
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
	bb = P
E:
	Y = bb
	bc = Q
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	Z = bc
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
	be = Z
	bf = p
L:
	n = Y
	bg = f
	i = be
	bh = o
	H = bf
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto N
	}
	D = bg
	aa = bh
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
	bk = aw
U:
	J = I
	ax = bk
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
	bl = ay
	bm = K
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bn = bl
ac:
	az = bn
	aA = bm
ad:
	dr = m.G1
	if dr == 0 {
		goto ae
	}
	bp = n
	bq = az
	br = i
	bs = aA
	bt = H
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
	d1 = m.G1
	if d1 == 0 {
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
	aG = bL
	aH = bM
	L = bN
	aI = bO
	aJ = bP
	o = bQ
	p = bR
	goto k
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = B
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 40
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
	aK = m.G0
	af = aK - 16
	m.G0 = af
	aL = aK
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
	aF = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if aF == 0 {
		goto ap
	}
	b4 = m.G0
	ag = b4 - 16
	m.G0 = ag
	aM = *(*int32)(unsafe.Add(a, _consts[36]))
	if aM != 0 {
		goto aq
	}
	aN = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aN
	b5 = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	aO = b6
ar:
	bD = *(*int64)(unsafe.Add(a, uint32(aO+8)))
	m.G0 = ag + 16
	b7 = base.B2i32(base.B2i32(aF == bD) == 0)
	if base.B2i32(aF == bD) == 0 {
		aT = b7
		aU = r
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
	aj = aT
	ak = aU
	goto q
as:
	b8 = m.G0
	ah = 16
	ai = b8 - ah
	m.G0 = ai
	aP = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ+ah)))
	aS = *(*int32)(unsafe.Add(a, uint32(b9+32)))
	m.G0 = ai + ah
	ca = base.B2i32(base.B2i32(aS == aR) == 0)
	if base.B2i32(aS == aR) == 0 {
		aT = ca
		aU = N
		goto g
	}
	f = c
	e = N
	goto b
ap:
	N = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b3 == N {
		goto as
	}
	f = c
	e = N
	goto b
aq:
	aO = aM
	goto ar
r:
	m.StepsLeft = b - 1
	cc = Fn8472(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		u = c
		v = aj
		w = q
		x = L
		y = ak
		z = o
		A = p
		B = 0
		goto a
	}
	aW = cc
	goto s
t:
	aX = ak
	goto u
v:
	m.StepsLeft = b - 1
	cg = Fn8503(m, f)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ch = m.G1
	if ch == aY {
		u = c
		v = f
		w = q
		x = L
		y = e
		z = o
		A = p
		B = aY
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
		bp = O
		bq = f
		br = q
		bs = o
		bt = p
		goto af
	}
	P = d << 3
	Q = l + 12
	goto C
at:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aZ = q - (d<<3+15)&-16
	m.G0 = aZ
	Y = aZ
	bc = q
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
	a0 = E
	a1 = E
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
	U = a0
	V = a1
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	W = am
aB:
	cJ = m.G1
	a3 = 0
	if base.B2i32(cJ == a3)|base.B2i32(T == a3) != 0 {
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
	C = X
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
		u = P
		v = f
		w = Q
		x = d
		y = e
		z = o
		A = p
		B = 2
		goto a
	}
	bb = ba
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
	a0 = ct
	a1 = cu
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
	t = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = au
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 28
	ba = 0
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
	a2 = cG - 16
	m.G0 = a2
	U = base.B2i32(0 <= F)
	V = a2
	goto az
aA:
	if U != 0 {
		G = am
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	W = cI
	goto aB
aC:
	a4 = 0
	m.StepsLeft = b - 1
	Fn3986(m, W, 16965297, a4)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ar = W
		as = U
		at = R
		au = S
		av = a4
		goto d
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	a5 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a5
	X = a5
	goto aH
aI:
	a6 = 0
	m.StepsLeft = b - 1
	cO = Fn4452(m, X, a6, 32794, 1610612736, a6, 16)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cP = m.G1
	if cP == a7 {
		ar = G
		as = X
		at = R
		au = S
		av = a7
		goto d
	}
	C = cO
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	a8 = C + 12
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cR)
	a9 = C + 4
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	ao = a8
	ap = a9
	goto aL
aM:
	m.StepsLeft = b - 1
	cT = Fn4585(m, F)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ar = G
		as = C
		at = ao
		au = ap
		av = 2
		goto d
	}
	aq = cT
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = F
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(an)
	m.G0 = V + 16
	ba = aq
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Y
	Z = l + 8
	goto H
I:
	bd = 1
	m.StepsLeft = b - 1
	Fn8486(m, f, 4666, Z, bd)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bd {
		u = Y
		v = f
		w = Z
		x = d
		y = e
		z = o
		A = p
		B = 3
		goto a
	}
	goto J
K:
	be = 1
	bf = 0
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
	bi = base.B2i32(D != 18)
	if D != 18 {
		J = D
		ax = bi
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = dd
	aw = bi
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn8479(m, e, ab, 10)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		u = n
		v = ab
		w = i
		x = d
		y = e
		z = aw
		A = H
		B = 4
		goto a
	}
	I = df
	goto S
T:
	bj = base.B2i32(I == 10)
	if I == 10 {
		bl = I
		bm = bj
		goto aa
	}
	bk = bj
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
		u = n
		v = J
		w = i
		x = d
		y = e
		z = K
		A = H
		B = 5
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
	bn = dq
	goto ac
ae:
	bo = 1
	n = n + 8
	bg = az
	i = i + bo
	bh = aA
	H = H + bo
	goto M
ag:
	bu = 0
	dt = m.G1
	if dt == 2 {
		goto aP
	}
	aB = d
	bw = bu
aQ:
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	bx = bu
aS:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	aC = aB
	aD = bw
aU:
	dK = m.G1
	by = 0
	if base.B2i32(dK == by)|base.B2i32(bx == by) != 0 {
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
		u = bp
		v = bq
		w = br
		x = d
		y = e
		z = bs
		A = bt
		B = 6
		goto a
	}
	goto ah
aP:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(bv)))
	dz = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aB = dy
	bw = dz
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
	bz = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aC
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aD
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
	bx = dG
	goto aS
aT:
	dI = m.G0
	ac = dI - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 8
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = dJ
	aD = ac
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3986(m, aC, 16958485, aD)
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
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB
	if bA == bB {
		goto i
	}
	bC = bA + 4
	d0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, d0)
	a = m.M
	b = m.StepsLeft
i:
	goto f
ak:
	m.G0 = l + 16
	goto al
}
func Fn8546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cq, cr, cs, ct, cu, v, cv, cw, cx, cy, cz, cA, D, s, t int32
	var aU, aV, c, cB, cC, cD, cE, cF, cG, cH, g, cI, cJ, aW, d, u int32
	var cK, aq, cL, aX, aY, ar, cM, aZ, a0, cN, cO, e, cP, a1, cQ, as int32
	var cR, cS, cT, cU, cV, a2, cW, cX, R, a3, cY, cZ, c0, c1, c2, c3 int32
	var c4, a4, c5, c6, at, c7, a5, c8, c9, a6, da, db, dc, dd, de, df int32
	var dg, a7, dh, di, dj, a8, a9, dk, au, dl, av, dm, dn, w, do, ba int32
	var dp, dq, dr, ds, dt, bb, du, dv, S, bc, dw, dx, dy, dz, dA, dB int32
	var dC, bd, dD, dE, aw, dF, be, dG, dH, bf, dI, dJ, dK, dL, dM, dN int32
	var dO, bg, dP, dQ, dR, bh, dS, E, dT, bi, dU, dV, dW, dX, dY, ax int32
	var dZ, d0, d1, F, ay, bj, d2, d3, d4, d5, d6, d7, d8, az, d9, ea int32
	var x, aA, aB, eb, bk, ec, ed, aC, ee, aD, ef, eg, aE, eh, bl, ei int32
	var ej, ek, bm, bn, el, em, en, eo, ep, eq, aF, er, es, et, eu, ev int32
	var ew, ex, bo, T, f, ey, ez, aG, eA, bp, aH, eB, aI, eC, eD, eE int32
	var eF, eG, bq, eH, eI, br, bs, eJ, eK, eL, eM, eN, eO, eP, bt, eQ int32
	var eR, bu, eS, U, V, eT, eU, bv, W, eV, bw, eW, eX, bx, aJ, eY int32
	var eZ, e0, e1, e2, e3, e4, by, e5, e6, e7, bz, e8, p, e9, fa, fb int32
	var fc, bA, y, X, fd, aK, fe, Y, G, H, ff, fg, fh, Z, fi, bB int32
	var fj, bC, bD, z, aa, ab, ac, fk, bE, bF, bG, bH, I, q, r, ad int32
	var fl, fm, o, fn, bI, fo, aL, fp, fq, fr, fs, ft, bJ, fu, fv, ae int32
	var bK, fw, fx, fy, fz, fA, fB, fC, bL, fD, fE, aM, fF, bM, fG, fH int32
	var bN, fI, fJ, fK, fL, fM, fN, fO, bO, fP, fQ, fR, bP, fS, aN, fT int32
	var af, fU, fV, ag, fW, ah, fX, J, fY, fZ, f0, f1, f2, ai, f3, f4 int32
	var f5, f6, aj, bQ, bR, bS, f7, f8, f9, ga, gb, gc, gd, bT, ge, gf int32
	var aO, bU, bV, bW, bX, bY, gg, ak, gh, bZ, al, b0, am, gi, b1, gj int32
	var b2, b3, b4, b5, b6, gk, aP, aQ, gl, b7, gm, gn, gp, gq, gr, gs int32
	var gt, gu, an, gv, gw, gx, gy, b8, gz, gA, A, gB, b9, gC, gD, gE int32
	var gF, gG, ca, gH, gI, ao, cb, gJ, gK, gL, gM, gN, gO, gP, cc, gQ int32
	var gR, aR, gS, cd, gT, gU, ce, gV, gW, gX, gY, gZ, g0, g1, cf, g2 int32
	var g3, g4, cg, g5, K, g6, g7, g8, ch, ci, ap, g9, ha, aS, hb, cj int32
	var hc, ck, L, N, B, O, P, hd, aT, cl, cm, cn, co, he, cp, hf int32
	var hg, h, i, j, k, l, n, hh, hi, hj, hk, hl, hm, C, hn, ho int32
	var hp int32
	Q = 0
	cq = m.G1
	if cq == 2 {
		goto r
	}
	D = l0
	s = l1
	t = l2
	aU = Q
	aV = Q
	c = Q
s:
	cB = m.G1
	if cB == 2 {
		goto t
	}
	g = Q
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	d = aU
	u = aV
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aq = D
y:
	cL = m.G1
	if cL|aq == 0 {
		goto z
	}
	ar = aq
A:
	cM = m.G1
	aZ = 0
	if base.B2i32(cM == aZ)|base.B2i32(g == aZ) != 0 {
		goto B
	}
	e = ar
C:
	cP = m.G1
	if e != 0 {
		goto D
	}
	a1 = 1
E:
	if a1 != 0 {
		goto F
	}
	av = t
G:
	dm = m.G1
	if dm == 0 {
		goto H
	}
	w = s
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	E = av
K:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	ev = m.G1
	if ev == 0 {
		goto N
	}
	bo = e
	T = w
	f = E
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	aG = bo
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	aH = aG
S:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	p = T
U:
	e9 = m.G1
	if e9 == 0 {
		goto V
	}
	y = aH
	X = d
W:
	fd = m.G1
	if fd == 0 {
		goto X
	}
	Y = p
	G = X
	H = c
Y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	Z = Y
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	bC = y
	bD = Z
ac:
	z = bC
	aa = bD
	ab = G
	ac = H
c:
	fk = m.G1
	if fk != 0 {
		goto ad
	}
	bE = f + 16
	if z != 0 {
		goto ae
	}
	bF = bE
af:
	bG = bE
	bH = bF
ag:
	I = bG
	q = ab
	r = ac
	ad = bH
d:
	fl = m.G1
	if fl == 0 {
		goto ah
	}
	o = ad
ai:
	fn = m.G1
	if o != 0 {
		goto aj
	}
	bI = 1
ak:
	if bI != 0 {
		goto al
	}
	af = f
am:
	fU = m.G1
	if fU == 0 {
		goto an
	}
	ag = I
ao:
	fW = m.G1
	if fW == 0 {
		goto ap
	}
	ah = ag
aq:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	b8 = ah
at:
	gz = m.G1
	if gz == 0 {
		goto au
	}
	A = b8
av:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(g == 8) != 0 {
		goto aw
	}
	K = af
ax:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 9) != 0 {
		goto ay
	}
az:
	g8 = m.G1
	if g8 == 0 {
		goto aA
	}
	ck = o
aB:
	L = ck
	N = A
	B = K
	O = q
	P = r
b:
	hd = m.G1
	if hd == 0 {
		goto aC
	}
	aT = L
	cl = N
	cm = B
	cn = O
	co = P
aD:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(g == 10) != 0 {
		goto aE
	}
aF:
	hg = m.G1
	if hg == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 24
	cu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	D = cv
	s = cA
	t = cw
	aU = cx
	aV = cy
	c = cz
	goto s
a:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = n
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 24
	m.StepsLeft = b
	return 0
t:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	g = cH
	goto u
v:
	cJ = m.G0
	aW = cJ - 16
	m.G0 = aW
	d = base.B2i32(2 <= uint32(D))
	u = aW
	goto w
x:
	if d != 0 {
		aT = D
		cl = s
		cm = t
		cn = d
		co = c
		goto aD
	}
	aq = base.B2i32(D == 0)
	goto y
z:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = base.B2i32(aX&-3 == 0)
	if aX&-3 == 0 {
		bo = aY
		T = s
		f = t
		goto O
	}
	ar = aY
	goto A
B:
	a0 = 0
	m.StepsLeft = b - 1
	cN = Fn8544(m, t, a0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = ar
		i = s
		j = t
		k = d
		l = c
		n = a0
		goto a
	}
	e = cN
	goto C
D:
	a1 = cP
	goto E
F:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 1) != 0 {
		goto aH
	}
	au = t
aI:
	dl = m.G1
	if dl == 0 {
		L = e
		N = s
		B = au
		O = d
		P = c
		goto b
	}
	av = au
	goto G
aH:
	as = 0
	cR = m.G1
	if cR == 2 {
		goto aJ
	}
	R = as
	a3 = as
aK:
	cY = m.G1
	if cY == 2 {
		goto aL
	}
	a4 = as
aM:
	c5 = m.G1
	if c5 == 0 {
		goto aN
	}
	at = a3
aO:
	c7 = m.G1
	a5 = 0
	if base.B2i32(c7 == a5)|base.B2i32(a4 == a5) != 0 {
		goto aP
	}
	a6 = R
aQ:
	da = m.G1
	if da == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = 1
	dk = m.G1
	if dk == a9 {
		h = e
		i = s
		j = t
		k = d
		l = c
		n = a9
		goto a
	}
	au = a8
	goto aI
aJ:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)))
	cX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	R = cW
	a3 = cX
	goto aK
aS:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = R
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	a8 = 0
	goto e
aL:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a4 = c4
	goto aM
aN:
	c6 = *(*int32)(unsafe.Add(a, _consts[42]))
	at = c6
	goto aO
aP:
	m.StepsLeft = b - 1
	c8 = Fn3056(m, at, R)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aS
	}
	a6 = c8
	goto aQ
aR:
	a8 = a6
	goto e
H:
	dn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	w = dn
	goto I
J:
	ba = 0
	dp = m.G1
	if dp == 2 {
		goto aT
	}
	S = w
	bc = ba
aU:
	dw = m.G1
	if dw == 2 {
		goto aV
	}
	bd = ba
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	aw = bc
aY:
	dF = m.G1
	be = 0
	if base.B2i32(dF == be)|base.B2i32(bd == be) != 0 {
		goto aZ
	}
	bf = S
a0:
	dI = m.G1
	if dI == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dS = m.G1
	if dS == 1 {
		h = e
		i = w
		j = av
		k = d
		l = c
		n = 2
		goto a
	}
	E = bh
	goto K
aT:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bb)))
	dv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	S = du
	bc = dv
	goto aU
a2:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aw
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	bh = 0
	goto f
aV:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bd = dC
	goto aW
aX:
	dE = *(*int32)(unsafe.Add(a, _consts[42]))
	aw = dE
	goto aY
aZ:
	m.StepsLeft = b - 1
	dG = Fn3056(m, aw, S)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a2
	}
	bf = dG
	goto a0
a1:
	bh = bf
	goto f
L:
	bi = 0
	dU = m.G1
	if dU == 2 {
		goto a3
	}
	F = e
	ay = 4673
	bj = bi
a4:
	d2 = m.G1
	if d2 == 2 {
		goto a5
	}
	az = bi
a6:
	d9 = m.G1
	if d9 == 0 {
		goto a7
	}
	aA = ay
	aB = bj
a8:
	eb = m.G1
	bk = 0
	if base.B2i32(eb == bk)|base.B2i32(az == bk) != 0 {
		goto a9
	}
	aC = F
ba:
	ee = m.G1
	if ee != 0 {
		goto bb
	}
	aD = base.B2i32(aC == 0)
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	aE = aD
be:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(az == 1) != 0 {
		goto bf
	}
bg:
	ej = m.G1
	if ej == 0 {
		goto bh
	}
bi:
	ek = m.G1
	if ek == 0 {
		goto bj
	}
g:
	eu = m.G1
	if eu == 1 {
		h = e
		i = w
		j = E
		k = d
		l = c
		n = 3
		goto a
	}
	goto M
a3:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	F = dZ
	ay = d0
	bj = d1
	goto a4
h:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bn
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aB
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto g
a5:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	az = d8
	goto a6
a7:
	ea = m.G0
	x = ea - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = F
	aA = x + 4
	aB = x
	goto a8
a9:
	m.StepsLeft = b - 1
	ec = Fn7475(m, F, 2609, aA)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bm = F
		bn = 0
		goto h
	}
	aC = ec
	goto ba
bb:
	aD = aC
	goto bc
bd:
	if aD != 0 {
		goto bi
	}
	eg = *(*int32)(unsafe.Add(a, _consts[74]))
	aE = eg
	goto be
bf:
	m.StepsLeft = b - 1
	Fn3986(m, aE, 16841645, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ei = m.G1
	if ei == bl {
		bm = aE
		bn = bl
		goto h
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.G0 = aB + 16
	goto g
N:
	ew = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(5 <= uint32(ex)) {
	}
	m.StepsLeft = b - 1
	Fn4608(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, e)
	a = m.M
	b = m.StepsLeft
	L = e
	N = w
	B = E
	O = d
	P = c
	goto b
P:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aG = base.B2i32(ez&1 == 0)
	goto Q
R:
	if aG == 0 {
		goto bk
	}
bl:
	I = T
	q = d
	r = c
	ad = f + 16
	goto d
bm:
	aH = bp
	goto S
bk:
	bp = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if bp != 0 {
		goto bm
	}
	goto bl
T:
	aI = 0
	eC = m.G1
	if eC == 2 {
		goto bn
	}
	br = aI
	bs = aI
bo:
	eJ = m.G1
	if eJ == 2 {
		goto bp
	}
	bt = aI
bq:
	eQ = m.G1
	if eQ == 0 {
		goto br
	}
	U = br
	V = bs
bs:
	eT = m.G1
	if eT == 0 {
		goto bt
	}
	W = U
bu:
	eV = m.G1
	bw = 0
	if base.B2i32(eV == bw)|base.B2i32(bt == bw) != 0 {
		goto bv
	}
	bx = W
bw:
	aJ = bx
i:
	eY = m.G1
	if eY == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e8 = m.G1
	if e8 == 1 {
		h = aH
		i = T
		j = f
		k = d
		l = c
		n = 4
		goto a
	}
	p = bz
	goto U
bn:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(bq)))
	eI = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = eH
	bs = eI
	goto bo
by:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(by))) = W
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = V
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	bz = 0
	goto j
bp:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bt = eP
	goto bq
br:
	eR = m.G0
	bu = eR - 16
	m.G0 = bu
	eS = *(*int32)(unsafe.Add(a, _consts[65]))
	U = eS
	V = bu
	goto bs
bt:
	if U == 0 {
		goto bz
	}
	eU = *(*int32)(unsafe.Add(a, _consts[66]))
	if eU == 0 {
		aJ = U
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bv
	W = bv
	goto bu
bz:
	aJ = 18707840
	goto i
bv:
	m.StepsLeft = b - 1
	eW = Fn8858(m, W)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto by
	}
	bx = eW
	goto bw
bx:
	m.G0 = V + 16
	bz = aJ
	goto j
V:
	if p == 0 {
		goto k
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if fa != 0 {
		goto k
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if fb == 0 {
		I = p
		q = d
		r = c
		ad = f + 16
		goto d
	}
k:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bA = 0
	y = bA
	X = base.B2i32(fc&1 == bA)
	goto W
X:
	if X != 0 {
		z = y
		aa = p
		ab = X
		ac = c
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aK == 0 {
		z = y
		aa = p
		ab = aK
		ac = c
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = fe
	G = aK
	H = u + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	fg = Fn7457(m, G, Y, H)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		h = y
		i = Y
		j = f
		k = G
		l = H
		n = 5
		goto a
	}
	Z = fg
	goto aa
ab:
	bB = base.B2i32(Z == 0)
	if Z == 0 {
		z = y
		aa = bB
		ab = G
		ac = H
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = fj
	bD = bB
	goto ac
ad:
	bG = aa
	bH = z
	goto ag
ae:
	bF = z
	goto af
ah:
	fm = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	o = fm
	goto ai
aj:
	bI = fn
	goto ak
al:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 6) != 0 {
		goto bA
	}
	aN = f
bB:
	fT = m.G1
	if fT == 0 {
		L = o
		N = I
		B = aN
		O = q
		P = r
		goto b
	}
	af = aN
	goto am
bA:
	aL = 0
	fp = m.G1
	if fp == 2 {
		goto bC
	}
	ae = aL
	bK = aL
bD:
	fw = m.G1
	if fw == 2 {
		goto bE
	}
	bL = aL
bF:
	fD = m.G1
	if fD == 0 {
		goto bG
	}
	aM = bK
bH:
	fF = m.G1
	bM = 0
	if base.B2i32(fF == bM)|base.B2i32(bL == bM) != 0 {
		goto bI
	}
	bN = ae
bJ:
	fI = m.G1
	if fI == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fS = m.G1
	if fS == 1 {
		h = o
		i = I
		j = f
		k = q
		l = r
		n = 6
		goto a
	}
	aN = bP
	goto bB
bC:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 8
	ft = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fv = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ae = fu
	bK = fv
	goto bD
bL:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ae
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aM
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	bP = 0
	goto l
bE:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bL = fC
	goto bF
bG:
	fE = *(*int32)(unsafe.Add(a, _consts[42]))
	aM = fE
	goto bH
bI:
	m.StepsLeft = b - 1
	fG = Fn3056(m, aM, ae)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bL
	}
	bN = fG
	goto bJ
bK:
	bP = bN
	goto l
an:
	fV = *(*int32)(unsafe.Add(a, _consts[36]))
	ag = fV
	goto ao
ap:
	if ag != 0 {
		b8 = ag
		goto at
	}
	ah = u + 8
	goto aq
ar:
	J = 0
	fY = m.G1
	if fY == 2 {
		goto bM
	}
	aj = ah
	bQ = J
	bR = J
	bS = J
bN:
	f7 = m.G1
	if f7 == 2 {
		goto bO
	}
	bT = J
bP:
	ge = m.G1
	if ge == 0 {
		goto bQ
	}
	bZ = J
	al = bQ
	b0 = bR
	am = bS
bR:
	gi = m.G1
	if gi == 0 {
		goto bS
	}
	aQ = b0
bT:
	gl = m.G1
	b7 = 0
	if base.B2i32(gl == b7)|base.B2i32(bT == b7) != 0 {
		goto bU
	}
m:
	gn = m.G1
	if gn == 0 {
		goto bV
	}
n:
	gy = m.G1
	if gy == 1 {
		h = o
		i = ah
		j = af
		k = q
		l = r
		n = 7
		goto a
	}
	goto as
bM:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = f3
	bQ = f6
	bR = f4
	bS = f5
	goto bN
bW:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto n
bO:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bT = gd
	goto bP
bQ:
	gf = m.G0
	aO = gf - 16
	m.G0 = aO
	bU = *(*int32)(unsafe.Add(a, _consts[37]))
	bV = *(*int32)(unsafe.Add(a, _consts[36]))
	if bV != 0 {
		ak = bV
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bW
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	if bY == bX {
		ak = bX
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	ak = gg
o:
	gh = *(*int32)(unsafe.Add(a, uint32(bU+44)))
	bZ = base.B2i32(ak != gh)
	al = aO
	b0 = ak
	am = bU
	goto bR
bS:
	if bZ == 0 {
		goto bX
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b3 != 0 {
		aP = b3
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b4
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	if b6 == b5 {
		aP = b5
		goto p
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	aP = gk
p:
	aQ = aP
	goto bT
bX:
	b1 = am + 48
	gj = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = gj + 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	goto m
bU:
	m.StepsLeft = b - 1
	Fn9079(m, aQ, am, aj)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bW
	}
	goto m
bV:
	m.G0 = al + 16
	goto n
au:
	gA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	A = gA
	goto av
aw:
	b9 = 0
	gC = m.G1
	if gC == 2 {
		goto bY
	}
	ao = A
	cb = b9
bZ:
	gJ = m.G1
	if gJ == 2 {
		goto b0
	}
	cc = b9
b1:
	gQ = m.G1
	if gQ == 0 {
		goto b2
	}
	aR = cb
b3:
	gS = m.G1
	cd = 0
	if base.B2i32(gS == cd)|base.B2i32(cc == cd) != 0 {
		goto b4
	}
	ce = ao
b5:
	gV = m.G1
	if gV == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g5 = m.G1
	if g5 == 1 {
		h = o
		i = A
		j = af
		k = q
		l = r
		n = 8
		goto a
	}
	K = cg
	goto ax
bY:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 8
	gG = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ca)))
	gI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ao = gH
	cb = gI
	goto bZ
b7:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ao
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = aR
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 8
	cg = 0
	goto q
b0:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cc = gP
	goto b1
b2:
	gR = *(*int32)(unsafe.Add(a, _consts[42]))
	aR = gR
	goto b3
b4:
	m.StepsLeft = b - 1
	gT = Fn3056(m, aR, ao)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto b7
	}
	ce = gT
	goto b5
b6:
	cg = ce
	goto q
ay:
	m.StepsLeft = b - 1
	Fn7971(m, o, 4674, K)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		h = o
		i = A
		j = K
		k = q
		l = r
		n = 9
		goto a
	}
	goto az
aA:
	ch = *(*int32)(unsafe.Add(a, _consts[36]))
	if ch != 0 {
		L = ch
		N = A
		B = K
		O = q
		P = r
		goto b
	}
	ci = u + 8
	ap = *(*int32)(unsafe.Add(a, _consts[37]))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap+184)))
	ha = *(*int32)(unsafe.Add(a, uint32(ap+44)))
	if g9 == ha {
	}
	aS = ap + 48
	hb = *(*int32)(unsafe.Add(a, uint32(aS)))
	cj = hb - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cj
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	hc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hc == 0 {
		goto b8
	}
b9:
	ck = ci
	goto aB
b8:
	*(*int32)(unsafe.Add(a, uint32(ap+44))) = 0
	goto b9
aC:
	m.G0 = u + 16
	m.StepsLeft = b
	return B
aE:
	cp = 1
	m.StepsLeft = b - 1
	Fn8594(m, aT, 0, cp)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == cp {
		h = aT
		i = cl
		j = cm
		k = cn
		l = co
		n = 10
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8572(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bM = *(*int32)(unsafe.Add(a, _consts[65]))
	H = bM
	I = az
	goto au
av:
	if H == 0 {
		goto aB
	}
	bO = *(*int32)(unsafe.Add(a, _consts[66]))
	if bO == 0 {
		ab = H
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	J = aA
	goto aw
aB:
	ab = 18707840
	goto h
ax:
	m.StepsLeft = b - 1
	bQ = Fn8858(m, J)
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
	b6 = Fn3385(m, c, q)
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
	Fn4460(m, c, o)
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
	cx = *(*int32)(unsafe.Add(a, _consts[65]))
	O = cx
	P = aP
	goto aK
aL:
	if O == 0 {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, _consts[66]))
	if cz == 0 {
		am = O
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aQ
	Q = aQ
	goto aM
aR:
	am = 18707840
	goto j
aN:
	m.StepsLeft = b - 1
	cB = Fn8858(m, Q)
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
	cU = Fn7457(m, B, S, C)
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
	Fn7971(m, s, 4678, u)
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
	c8 = Fn3070(m, D, o)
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
	Fn7971(m, s, 4678, u)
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
	Fn3088(m, aq, E)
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
func Fn8578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bt, bu, bv, bw, bx, r, by, bz, bA, bB, bC, bD, l, ac, ad int32
	var aA, aB, d, bE, bF, bG, bH, bI, bJ, bK, e, bL, bM, aC, bN, bO int32
	var c, s, ae, q, bP, bQ, D, bR, aD, bS, bT, aE, bU, bV, E, bW int32
	var af, y, bX, ag, aF, bY, bZ, ah, aG, b0, b1, ai, aH, b2, b3, aI int32
	var F, b4, aj, aJ, f, b5, aK, b6, b7, b8, b9, ca, aL, cb, cc, z int32
	var aM, cd, ce, cf, cg, ch, ci, cj, aN, ck, cl, ak, cm, aO, cn, co int32
	var aP, cp, cq, cr, cs, ct, cu, cv, aQ, cw, cx, cy, aR, aS, cz, p int32
	var cA, aT, cB, cC, al, cD, am, cE, cF, cG, cH, cI, an, cJ, cK, cL int32
	var ao, n, aU, cM, cN, cO, cP, cQ, cR, cS, ap, cT, cU, aq, aV, G int32
	var cV, cW, cX, aW, cY, cZ, ar, c0, H, c1, c2, aX, c3, aY, c4, aZ int32
	var a0, c5, c6, c7, c8, c9, da, as, db, dc, dd, a1, de, t, df, dg int32
	var dh, I, di, dj, dk, dl, at, dm, a2, au, dn, av, do, dp, dq, dr int32
	var ds, a3, dt, du, a4, a5, dv, dw, dx, dy, dz, dA, dB, a6, dC, dD int32
	var a7, dE, J, K, dF, dG, a8, L, dH, a9, dI, dJ, ba, aw, dK, dL int32
	var dM, dN, dO, dP, dQ, bb, dR, dS, dT, bc, dU, o, dV, dW, dX, dY int32
	var bd, u, N, dZ, ax, d0, O, A, B, d1, d2, d3, P, d4, d5, be int32
	var v, Q, R, S, bf, d6, bg, T, U, V, W, d7, d8, d9, X, ea int32
	var eb, ay, ec, ed, ee, ef, eg, bh, eh, ei, bi, bj, ej, ek, el, em int32
	var en, eo, ep, bk, eq, er, bl, es, Y, Z, et, eu, bm, aa, ev, bn int32
	var ew, ex, bo, az, ey, ez, eA, eB, eC, eD, eE, bp, eF, eG, eH, bq int32
	var eI, w, eJ, eK, eL, eM, eN, eO, br, ab, eP, bs, eQ, eR, eS, g int32
	var h, i, j, k, eT, eU, eV, eW, eX, eY, x, eZ, e0, e1 int32
	C = 0
	bt = m.G1
	if bt == 2 {
		goto r
	}
	l = l0
	ac = l1
	ad = l2
	aA = C
	aB = C
	d = C
s:
	bE = m.G1
	if bE == 2 {
		goto t
	}
	e = C
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	c = ac
	s = ad
	ae = aA
	q = aB
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	D = ae
y:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(e == aD) != 0 {
		goto z
	}
	aE = D
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	f = aE
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	p = l
E:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	al = s
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	t = al
I:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	I = p
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	at = I
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	au = at
Q:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	o = t
S:
	dV = m.G1
	if dV == 0 {
		goto T
	}
	u = au
	N = f
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	O = o
	A = N
	B = d
W:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	P = O
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	be = u
aa:
	v = be
	Q = P
	R = A
	S = B
c:
	if v != 0 {
		goto ab
	}
	bf = c + 16
ac:
	d6 = m.G1
	if d6 != 0 {
		goto ad
	}
	bg = bf
ae:
	T = Q
	U = R
	V = S
	W = bg
d:
	d7 = m.G1
	if d7 == 0 {
		goto af
	}
	X = W
ag:
	ea = m.G1
	if ea|X == 0 {
		ab = c + 16
		goto e
	}
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	w = X
ai:
	eJ = m.G1
	if eJ == 0 {
		goto aj
	}
ak:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	br = c
am:
	ab = br
e:
	eP = m.G1
	if eP == 0 {
		goto an
	}
b:
	eS = m.G1
	if eS == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = by
	ac = bD
	ad = bz
	aA = bA
	aB = bB
	d = bC
	goto s
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	m.StepsLeft = b
	return 0
t:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = bK
	goto u
v:
	bM = m.G0
	aC = bM - 16
	m.G0 = aC
	bN = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	c = bN
	s = bO
	ae = base.B2i32(base.B2i32(l&14 == 10)&base.B2i32(174 < uint32(l)) == 0)
	q = aC
	goto w
x:
	if ae != 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ&30 != 2 {
		goto b
	}
	D = q + 11
	goto y
z:
	m.StepsLeft = b - 1
	bS = Fn8417(m, c, D)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = l
		h = s
		i = D
		j = d
		k = 0
		goto a
	}
	aE = bS
	goto A
B:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if bV != 0 {
		goto b
	}
	E = 0
	bW = m.G0
	af = bW - 16
	if 174 < uint32(l) {
		goto ap
	}
	y = l
aq:
	if y == 0 {
		aj = E
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX) <= uint32(y) {
		aj = E
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ag
	aF = ag + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if bY&1 == 0 {
		goto ar
	}
	ah = aF
as:
	aG = int32(uint32(y) >> 9)
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(b0) <= uint32(aG) {
		F = E
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(b1+aG<<2)))
	if ai == 0 {
		F = E
		goto g
	}
	aH = ai + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if b2&1 != 0 {
		goto at
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b3
au:
	F = aI + y&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = af + 12
	if F == 0 {
		goto av
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aj = b4
f:
	aJ = aj
aw:
	f = aJ
	goto C
ap:
	y = int32(uint32(l) >> 4)
	goto aq
ar:
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	ah = bZ
	goto as
at:
	aI = aH
	goto au
av:
	aJ = 0
	goto aw
D:
	aK = 0
	b6 = m.G1
	if b6 == 2 {
		goto ax
	}
	z = s
	aM = aK
ay:
	cd = m.G1
	if cd == 2 {
		goto az
	}
	aN = aK
aA:
	ck = m.G1
	if ck == 0 {
		goto aB
	}
	ak = aM
aC:
	cm = m.G1
	aO = 0
	if base.B2i32(cm == aO)|base.B2i32(aN == aO) != 0 {
		goto aD
	}
	aP = z
aE:
	cp = m.G1
	if cp == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = 1
	cz = m.G1
	if cz == aS {
		g = l
		h = s
		i = f
		j = d
		k = aS
		goto a
	}
	p = aR
	goto E
ax:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z = cb
	aM = cc
	goto ay
aG:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = z
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ak
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aR = 0
	goto h
az:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aN = cj
	goto aA
aB:
	m.StepsLeft = b - 1
	cl = Fn6050(m, z)
	a = m.M
	b = m.StepsLeft
	ak = cl
	goto aC
aD:
	m.StepsLeft = b - 1
	cn = Fn7550(m, ak, z)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aG
	}
	aP = cn
	goto aE
aF:
	aR = aP
	goto h
F:
	aT = 2
	m.StepsLeft = b - 1
	cB = Fn7558(m, p, 16944199, aT)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = p
		h = s
		i = f
		j = d
		k = aT
		goto a
	}
	al = cB
	goto G
H:
	am = 0
	cE = m.G1
	if cE == 2 {
		goto aH
	}
	ao = p
	n = f
	aU = am
aI:
	cM = m.G1
	if cM == 2 {
		goto aJ
	}
	ap = am
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
	aV = am
	G = aU
aM:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
aO:
	cX = m.G1
	aW = 0
	if base.B2i32(cX == aW)|base.B2i32(ap == aW) != 0 {
		goto aP
	}
	ar = n
aQ:
	c0 = m.G1
	if c0 == 0 {
		goto aR
	}
aS:
	H = ar
aT:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ap == 1) != 0 {
		goto aU
	}
	aY = H
aV:
	c4 = m.G1
	if c4 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		g = p
		h = al
		i = f
		j = d
		k = 3
		goto a
	}
	t = a1
	goto I
aH:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	cK = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = cJ
	n = cK
	aU = cL
	goto aI
j:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = a0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	a1 = 0
	goto i
aJ:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ap = cS
	goto aK
aL:
	cU = m.G0
	aq = cU - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = n
	aV = base.B2i32(n == 0)
	G = aq
	goto aM
aN:
	if aV != 0 {
		goto k
	}
	if n&3 != 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if cW&31 == 5 {
		H = n
		goto aT
	}
k:
	goto aO
aP:
	m.StepsLeft = b - 1
	cY = Fn6087(m, n, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aZ = n
		a0 = 0
		goto j
	}
	ar = cY
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ar
	goto aS
aU:
	m.StepsLeft = b - 1
	c2 = Fn7626(m, ao, H)
	a = m.M
	b = m.StepsLeft
	aX = 1
	c3 = m.G1
	if c3 == aX {
		aZ = H
		a0 = aX
		goto j
	}
	aY = c2
	goto aV
aW:
	m.G0 = G + 16
	a1 = aY
	goto i
J:
	m.StepsLeft = b - 1
	dg = Fn7519(m, p)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = p
		h = t
		i = f
		j = d
		k = 4
		goto a
	}
	I = dg
	goto K
L:
	m.StepsLeft = b - 1
	Fn8519(m, c, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		g = I
		h = t
		i = f
		j = d
		k = 5
		goto a
	}
	goto M
N:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	at = base.B2i32(dl&1 == 0)
	goto O
P:
	if at == 0 {
		goto aX
	}
aY:
	T = t
	U = f
	V = d
	W = c + 16
	goto d
aZ:
	au = a2
	goto Q
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a2 != 0 {
		goto aZ
	}
	goto aY
R:
	av = 0
	do = m.G1
	if do == 2 {
		goto a0
	}
	a4 = av
	a5 = av
a1:
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	a6 = av
a3:
	dC = m.G1
	if dC == 0 {
		goto a4
	}
	J = a4
	K = a5
a5:
	dF = m.G1
	if dF == 0 {
		goto a6
	}
	L = J
a7:
	dH = m.G1
	a9 = 0
	if base.B2i32(dH == a9)|base.B2i32(a6 == a9) != 0 {
		goto a8
	}
	ba = L
a9:
	aw = ba
l:
	dK = m.G1
	if dK == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dU = m.G1
	if dU == 1 {
		g = au
		h = t
		i = f
		j = d
		k = 6
		goto a
	}
	o = bc
	goto S
a0:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a3)))
	du = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = dt
	a5 = du
	goto a1
bb:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = L
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = K
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bc = 0
	goto m
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	a6 = dB
	goto a3
a4:
	dD = m.G0
	a7 = dD - 16
	m.G0 = a7
	dE = *(*int32)(unsafe.Add(a, _consts[65]))
	J = dE
	K = a7
	goto a5
a6:
	if J == 0 {
		goto bc
	}
	dG = *(*int32)(unsafe.Add(a, _consts[66]))
	if dG == 0 {
		aw = J
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a8
	L = a8
	goto a7
bc:
	aw = 18707840
	goto l
a8:
	m.StepsLeft = b - 1
	dI = Fn8858(m, L)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bb
	}
	ba = dI
	goto a9
ba:
	m.G0 = K + 16
	bc = aw
	goto m
T:
	if o == 0 {
		goto n
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o+72))))
	if dW != 0 {
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o+73))))
	if dX == 0 {
		T = o
		U = f
		V = d
		W = c + 16
		goto d
	}
n:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bd = 0
	u = bd
	N = base.B2i32(dY&1 == bd)
	goto U
V:
	if N != 0 {
		v = u
		Q = o
		R = N
		S = d
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ax == 0 {
		v = u
		Q = o
		R = ax
		S = d
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	O = d0
	A = ax
	B = q + 12
	goto W
X:
	m.StepsLeft = b - 1
	d2 = Fn7457(m, A, O, B)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		g = u
		h = O
		i = A
		j = B
		k = 7
		goto a
	}
	P = d2
	goto Y
Z:
	if P == 0 {
		v = u
		Q = P
		R = A
		S = B
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = d5
	goto aa
ab:
	bf = v
	goto ac
ad:
	bg = v
	goto ae
af:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(W+78))))
	if d8&1 != 0 {
		goto b
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = base.B2i32(d9&64 == 0)
	goto ag
ah:
	ay = 0
	ec = m.G1
	if ec == 2 {
		goto bd
	}
	bi = ay
	bj = ay
be:
	ej = m.G1
	if ej == 2 {
		goto bf
	}
	bk = ay
bg:
	eq = m.G1
	if eq == 0 {
		goto bh
	}
	Y = bi
	Z = bj
bi:
	et = m.G1
	if et == 0 {
		goto bj
	}
	aa = Y
bk:
	ev = m.G1
	bn = 0
	if base.B2i32(ev == bn)|base.B2i32(bk == bn) != 0 {
		goto bl
	}
	bo = aa
bm:
	az = bo
o:
	ey = m.G1
	if ey == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eI = m.G1
	if eI == 1 {
		g = X
		h = T
		i = U
		j = V
		k = 8
		goto a
	}
	w = bq
	goto ai
bd:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = eh
	bj = ei
	goto be
bo:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aa
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = Z
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	bq = 0
	goto p
bf:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bk = ep
	goto bg
bh:
	er = m.G0
	bl = er - 16
	m.G0 = bl
	es = *(*int32)(unsafe.Add(a, _consts[65]))
	Y = es
	Z = bl
	goto bi
bj:
	if Y == 0 {
		goto bp
	}
	eu = *(*int32)(unsafe.Add(a, _consts[66]))
	if eu == 0 {
		az = Y
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bm
	aa = bm
	goto bk
bp:
	az = 18707840
	goto o
bl:
	m.StepsLeft = b - 1
	ew = Fn8858(m, aa)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bo
	}
	bo = ew
	goto bm
bn:
	m.G0 = Z + 16
	bq = az
	goto p
aj:
	if w == 0 {
		goto q
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if eK != 0 {
		goto q
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if eL == 0 {
		ab = c + 16
		goto e
	}
q:
	goto ak
al:
	m.StepsLeft = b - 1
	eN = Fn3385(m, c, w)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		g = w
		h = T
		i = U
		j = V
		k = 9
		goto a
	}
	br = eN
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(ab+56))) = 0
	bs = ab + 78
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	eR = eQ & 254
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(eR)
	goto b
ao:
	m.G0 = q + 16
	m.StepsLeft = b
	return 0
}
func Fn8620(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, bP, bQ, bR, b int32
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
	b = l0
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
	a8 = b + 16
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
		aJ = b
		goto f
	}
	bg = aw
	d = j
	bh = q
	ax = r
	C = H
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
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
	aJ = b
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
	b = bK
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
	*(*int32)(unsafe.Add(a, uint32(k))) = b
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
	m.StepsLeft = c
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
	I = base.B2i32(b == 0)
	n = b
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
	W = b + 16
	goto e
aq:
	ar = aq
	goto x
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(b+96)))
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
	ck = *(*int32)(unsafe.Add(a, _consts[65]))
	K = ck
	L = aW
	goto aw
ax:
	if K == 0 {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, _consts[66]))
	if cm == 0 {
		at = K
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	N = aX
	goto ay
aD:
	at = 18707840
	goto h
az:
	m.StepsLeft = c - 1
	co = Fn8858(m, N)
	a = m.M
	c = m.StepsLeft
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
		W = b + 16
		goto e
	}
j:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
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
	P = *(*int32)(unsafe.Add(a, uint32(b+96)))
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
	m.StepsLeft = c - 1
	cI = Fn7457(m, A, Q, B)
	a = m.M
	c = m.StepsLeft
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
		j = b
		q = V
		r = u
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cP = base.B2i32(i == 0)
	if i == 0 {
		p = i
		j = b
		q = cP
		r = u
		goto a
	}
	av = i & 3
	if av != 0 {
		p = i
		j = b
		q = av
		r = u
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if cQ&31 == 2 {
		goto aE
	}
	bb = b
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
	de = *(*int32)(unsafe.Add(a, _consts[65]))
	Y = de
	Z = br
	goto aO
aP:
	if Y == 0 {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, _consts[66]))
	if dg == 0 {
		aE = Y
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bs
	aa = bs
	goto aQ
aV:
	aE = 18707840
	goto l
aR:
	m.StepsLeft = c - 1
	di = Fn8858(m, aa)
	a = m.M
	c = m.StepsLeft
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
	m.StepsLeft = c - 1
	dD = Fn7457(m, D, ad, E)
	a = m.M
	c = m.StepsLeft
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
	m.StepsLeft = c
	return aJ
}
func Fn8691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bI, bJ, bK, bL, bM, f, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, c, l, n, i, j, P, ah, aV, aW, aX, ai, aY, bZ int32
	var b0, b1, b2, b3, b4, b5, o, b6, b7, aj, aZ, b8, I, Q, t, ak int32
	var b9, a0, d, J, ca, a1, cb, R, S, cc, a2, K, cd, ce, cf, cg int32
	var ch, p, ci, cj, ck, cl, cm, cn, co, al, L, am, a3, a4, T, U int32
	var cp, cq, cr, cs, ct, cu, cv, V, cw, cx, a5, W, X, cy, cz, Y int32
	var cA, a6, a7, cB, cC, N, cD, a8, Z, cE, a9, cF, ba, cG, u, cH int32
	var bb, cI, bc, an, ao, cJ, cK, cL, ap, cM, aq, ar, as, at, au, cN int32
	var cO, cP, cQ, cR, cS, q, cT, cU, cV, bd, cW, be, e, k, cX, cY int32
	var bf, cZ, bg, bh, O, aa, bi, av, ab, c0, c1, bj, c2, g, c3, c4 int32
	var ac, ad, bk, c5, c6, bl, bm, aw, ax, c7, c8, c9, ay, da, db, az int32
	var dc, bn, bo, bp, dd, aA, aB, aC, aD, aE, aF, de, bq, df, dg, dh int32
	var di, dj, br, dk, dl, aG, bs, dm, dn, do, dp, dq, dr, ds, bt, dt int32
	var du, ae, dv, aH, aI, dw, bu, dx, dy, dz, dA, dB, dC, dD, dE, bv int32
	var dF, dG, dH, dI, dJ, aJ, aK, af, aL, aM, aN, dK, bw, dL, dM, dN int32
	var dO, dP, bx, dQ, dR, aO, by, dS, dT, dU, dV, dW, dX, dY, bz, dZ int32
	var d0, ag, d1, aP, aQ, d2, bA, d3, d4, d5, d6, d7, d8, d9, ea, bB int32
	var eb, ec, ed, ee, ef, v, w, x, y, r, z, eg, bC, bD, aR, bE int32
	var aS, aT, bF, bG, bH, eh, aU, ei, ej, ek, A, B, C, D, E, F int32
	var G, H, el, em, en, eo, ep, eq, h, er, es, et int32
	s = 0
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
	aV = s
	aW = s
	aX = s
	ai = s
	aY = s
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	o = s
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	I = aV
	Q = aW
	t = aX
	ak = aY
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
	a2 = 0
	if base.B2i32(cc == a2)|base.B2i32(o == a2) != 0 {
		goto s
	}
	be = R
t:
	e = be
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
	aA = ay
	aB = aw
	aC = g
	aD = ax
	aE = e
	aF = k
E:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	aJ = aA
	aK = aB
	af = aC
	aL = aD
	aM = aE
	aN = aF
I:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	v = aJ
	w = aK
	x = af
	y = aL
	r = aM
	z = aN
b:
	eg = m.G1
	if eg == 0 {
		goto M
	}
	bC = x
	bD = y
N:
	aR = v
	bE = w
	aS = bC
	aT = bD
	bF = r
	bG = d
	bH = z
O:
	eh = m.G1
	if eh != 0 {
		goto P
	}
	aU = P | 32
Q:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
S:
	ek = m.G1
	if ek == 0 {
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
	aV = bT
	aW = bU
	aX = bV
	ai = bW
	aY = bX
	goto j
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = H
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ak
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 48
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
	aZ = c + 80
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	I = aj
	Q = base.B2i32(n == 2961)
	t = aj
	ak = b8
	goto n
o:
	if Q != 0 {
		aR = c
		bE = n
		aS = i
		aT = j
		bF = I
		bG = Q
		bH = ai
		goto O
	}
	a0 = i + 1
	d = a0
	J = base.B2i32(255 < uint32(a0))
	goto p
q:
	if J == 0 {
		goto U
	}
	cb = base.B2i32(1073741824 <= uint32(d))
	if 1073741824 <= uint32(d) {
		aA = c
		aB = n
		aC = i
		aD = j
		aE = cb
		aF = J
		goto E
	}
	R = t + 12
	S = d << 2
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	a1 = I - (d<<2+15)&-16
	m.G0 = a1
	e = a1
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
	a3 = K
	a4 = K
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
	W = a3
	X = a4
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	Y = al
ac:
	cA = m.G1
	a6 = 0
	if base.B2i32(cA == a6)|base.B2i32(V == a6) != 0 {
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
	u = Z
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
	be = bd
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
	a3 = ck
	a4 = cl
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
	q = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = at
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	bd = 0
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
	a5 = cx - 16
	m.G0 = a5
	W = base.B2i32(0 <= L)
	X = a5
	goto aa
ab:
	if W != 0 {
		N = al
		goto ag
	}
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = cz
	goto ac
ad:
	a7 = 0
	m.StepsLeft = b - 1
	Fn3986(m, Y, 16965297, a7)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aq = Y
		ar = W
		as = T
		at = U
		au = a7
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a8
	Z = a8
	goto ai
aj:
	a9 = 0
	m.StepsLeft = b - 1
	cF = Fn4452(m, Z, a9, 32794, 1610612736, a9, 16)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cG = m.G1
	if cG == ba {
		aq = N
		ar = Z
		as = T
		at = U
		au = ba
		goto d
	}
	u = cF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	bb = u + 12
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cI)
	bc = u + 4
	*(*int64)(unsafe.Add(a, uint32(bc))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	an = bb
	ao = bc
	goto am
an:
	m.StepsLeft = b - 1
	cK = Fn4585(m, L)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = N
		ar = u
		as = an
		at = ao
		au = 2
		goto d
	}
	ap = cK
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = L
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	m.G0 = X + 16
	bd = ap
	goto e
v:
	if n&1 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cY = Fn7938(m, n)
	a = m.M
	b = m.StepsLeft
	bf = cY
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	cZ = base.B2i32(1073741824 <= uint32(i))
	if 1073741824 <= uint32(i) {
		aJ = c
		aK = cZ
		af = i
		aL = j
		aM = e
		aN = k
		goto I
	}
	if i == 0 {
		goto f
	}
	bg = i << 2
	if bg == 0 {
		goto f
	}
	base.MemoryCopy(m, e+4, j, bg)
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
	bi = base.B2i32(aa == 0)
	if aa == 0 {
		v = c
		w = bi
		x = aa
		y = j
		r = e
		z = k
		goto b
	}
	av = bi
	ab = aa
	goto w
aq:
	bf = n<<8 | 14
	goto ar
g:
	switch l {
	case 0:
		O = 18723716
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
	bh = 18725212
av:
	O = bh
	goto c
at:
	O = 18723712
	goto c
as:
	O = 18723708
	goto c
au:
	bh = 18723644
	goto av
x:
	m.StepsLeft = b - 1
	c1 = Fn8611(m, ab, 2961, 0)
	a = m.M
	b = m.StepsLeft
	bj = 1
	c2 = m.G1
	if c2 == bj {
		A = c
		B = av
		C = ab
		D = j
		E = e
		F = d
		G = k
		H = bj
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
		r = e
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
		r = e
		z = k
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c5 = base.B2i32(bk&15 == 7)
	if bk&15 == 7 {
		v = c
		w = c5
		x = g
		y = ad
		r = e
		z = k
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bl = c6 & 16
	if bl != 0 {
		v = c
		w = bl
		x = g
		y = ad
		r = e
		z = k
		goto b
	}
	bm = c + 80
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	aw = bm
	ax = ad
	goto A
B:
	m.StepsLeft = b - 1
	c8 = Fn8636(m, c, l, 2961, d, e, g, ah)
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
	db = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if db != 0 {
		goto aw
	}
ax:
	m.G0 = t + 16
	m.StepsLeft = b
	return ay
aw:
	az = t + 12
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if dc == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = bo
	if bn == bo {
		goto h
	}
	bp = bn + 4
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, dd)
	a = m.M
	b = m.StepsLeft
h:
	goto ax
F:
	bq = 0
	df = m.G1
	if df == 2 {
		goto ay
	}
	aG = d
	bs = bq
az:
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	bt = bq
aB:
	dt = m.G1
	if dt == 0 {
		goto aC
	}
	aH = aG
	aI = bs
aD:
	dw = m.G1
	bu = 0
	if base.B2i32(dw == bu)|base.B2i32(bt == bu) != 0 {
		goto aE
	}
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
aH:
	dI = m.G1
	if dI == 1 {
		A = aA
		B = aB
		C = aC
		D = aD
		E = aE
		F = d
		G = aF
		H = 3
		goto a
	}
	goto G
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(br)))
	dl = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aG = dk
	bs = dl
	goto az
aI:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aH
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aI
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto aH
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bt = ds
	goto aB
aC:
	du = m.G0
	ae = du - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 4
	dv = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = dv
	aI = ae
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3986(m, aH, 16958485, aI)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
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
	dL = m.G1
	if dL == 2 {
		goto aJ
	}
	aO = 4
	by = bw
aK:
	dS = m.G1
	if dS == 2 {
		goto aL
	}
	bz = bw
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
	aP = aO
	aQ = by
aO:
	d2 = m.G1
	bA = 0
	if base.B2i32(d2 == bA)|base.B2i32(bz == bA) != 0 {
		goto aP
	}
aQ:
	d4 = m.G1
	if d4 == 0 {
		goto aR
	}
aS:
	ee = m.G1
	if ee == 1 {
		A = aJ
		B = aK
		C = af
		D = aL
		E = aM
		F = d
		G = aN
		H = 4
		goto a
	}
	goto K
aJ:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aO = dQ
	by = dR
	goto aK
aT:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aP
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aQ
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto aS
aL:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bz = dY
	goto aM
aN:
	d0 = m.G0
	ag = d0 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	d1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = d1
	aQ = ag
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3986(m, aP, 16958485, aQ)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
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
	bD = r
	goto N
P:
	aU = bE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8818(m, aR, aS, aT, l, aU)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		A = aR
		B = aU
		C = aS
		D = aT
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
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bN, bO, bP, bQ, bR, f, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, e, o, W, l, d, an, Q, k, ao, aU, aV int32
	var aW, aX, aY, b6, b7, b8, b9, ca, cb, cc, p, cd, ce, ap, aZ, a0 int32
	var a1, a2, cf, a3, a4, c, X, i, aq, ar, cg, a5, ch, ci, q, cj int32
	var r, ck, a6, a7, cl, n, cm, cn, a8, co, h, cp, x, cq, cr, a9 int32
	var R, j, y, cs, ba, Y, Z, ct, S, cu, cv, cw, cx, cy, s, cz int32
	var cA, cB, cC, cD, cE, cF, as, T, at, bb, bc, aa, ab, cG, cH, cI int32
	var cJ, cK, cL, cM, ac, cN, cO, bd, ad, ae, cP, cQ, af, cR, be, bf int32
	var cS, cT, U, cU, bg, ag, cV, bh, cW, bi, cX, z, cY, bj, cZ, bk int32
	var au, av, c0, c1, c2, aw, c3, ax, ay, az, aA, aB, c4, c5, c6, c7 int32
	var c8, c9, t, da, db, dc, bl, dd, bm, ah, u, de, df, bn, V, dg int32
	var bo, aC, aD, bp, dh, bq, ai, aj, aE, aF, di, dj, dk, br, dl, aG int32
	var dm, bs, bt, bu, dn, A, B, C, D, v, E, F, do, aH, aI, aJ int32
	var aK, ak, aL, aM, dp, bv, dq, dr, ds, dt, du, bw, dv, dw, aN, bx int32
	var dx, dy, dz, dA, dB, dC, dD, by, dE, dF, al, dG, aO, aP, dH, bz int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, bA, dQ, dR, dS, dT, dU, bB, bC int32
	var aQ, bD, bE, bF, bG, dV, bH, dW, dX, dY, dZ, d0, bI, d1, d2, aR int32
	var bJ, d3, d4, d5, d6, d7, d8, d9, bK, ea, eb, am, ec, aS, aT, ed int32
	var bL, ee, ef, eg, eh, ei, ej, ek, el, bM, em, en, eo, ep, eq, G int32
	var H, I, J, K, L, N, O, P, er, es, et, eu, ev, ew, g, ex int32
	var ey, ez int32
	w = 0
	bN = m.G1
	if bN == 2 {
		goto g
	}
	e = l0
	o = l1
	W = l2
	l = l3
	d = l4
	an = l5
	Q = l6
	k = l7
	ao = l8
	aU = w
	aV = w
	aW = w
	aX = w
	aY = w
h:
	b6 = m.G1
	if b6 == 2 {
		goto i
	}
	p = w
j:
	cd = m.G1
	if cd == 0 {
		goto k
	}
	c = aU
	X = aV
	i = aW
	aq = aX
	ar = aY
l:
	cg = m.G1
	a5 = 0
	if base.B2i32(cg == a5)|base.B2i32(p == a5) != 0 {
		goto m
	}
	q = X
n:
	cj = m.G1
	if cj != 0 {
		goto o
	}
	r = base.B2i32(q&-3 == 0)
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	n = Q
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	h = o
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	R = n
	j = k
	y = q
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	Y = R
	Z = i
x:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	bm = Z
z:
	ah = Y
	u = bm
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	ai = e
	aj = h
	aE = d
	aF = y
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	br = j
E:
	dl = m.G1
	if dl == 0 {
		goto F
	}
G:
	A = ai
	B = aj
	C = aE
	D = ah
	v = br
	E = aF
	F = u
b:
	do = m.G1
	if do == 0 {
		goto H
	}
	aH = A
	aI = B
	aJ = C
	aK = D
	ak = v
	aL = E
	aM = F
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(p == 4) != 0 {
		goto J
	}
K:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	bB = aH
	bC = aI
	aQ = aJ
	bD = aK
	bE = ak
	bF = aL
	bG = aM
M:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(p == 5) != 0 {
		goto N
	}
O:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 56
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = bS
	o = b5
	W = bT
	l = bU
	d = bV
	an = bW
	Q = bX
	k = bY
	ao = bZ
	aU = b0
	aV = b1
	aW = b2
	aX = b3
	aY = b4
	goto h
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = P
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ar
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 56
	m.StepsLeft = b
	return 0
i:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	p = cc
	goto j
k:
	ce = m.G0
	ap = ce - 48
	m.G0 = ap
	aZ = l & 1
	a0 = 0
	a1 = base.B2i32(aZ == a0)
	if a1 == a0 {
		goto Q
	}
	m.StepsLeft = b - 1
	cf = Fn7938(m, l)
	a = m.M
	b = m.StepsLeft
	a3 = a1
	a4 = cf
R:
	c = ap
	X = a4
	i = ap
	aq = a3
	ar = aZ
	goto l
Q:
	a2 = l << 8
	a3 = a2
	a4 = a2 | 14
	goto R
m:
	m.StepsLeft = b - 1
	ch = Fn8726(m, e, o, W, X, 6)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		G = e
		H = o
		I = d
		J = Q
		K = k
		L = X
		N = i
		O = aq
		P = 0
		goto a
	}
	q = ch
	goto n
o:
	r = aq
	goto p
q:
	if r != 0 {
		A = e
		B = o
		C = d
		D = Q
		v = k
		E = q
		F = i
		goto b
	}
	a6 = 0
	if q != 10 {
		goto S
	}
	a7 = a6
T:
	cl = base.B2i32(a6 < Q) | a7
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cl)
	n = c + 12
	goto r
S:
	a7 = 2
	goto T
s:
	m.StepsLeft = b - 1
	cn = Fn8611(m, o, 2961, n)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	co = m.G1
	if co == a8 {
		G = e
		H = o
		I = d
		J = n
		K = k
		L = q
		N = i
		O = r
		P = a8
		goto a
	}
	h = cn
	goto t
u:
	if h == 0 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = q
		F = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if x == 0 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = x
		F = i
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cq&15 == 7 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = x
		F = i
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if cr&16 != 0 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = x
		F = i
		goto b
	}
	a9 = d + 1
	R = base.B2i32(255 < uint32(a9))
	j = a9
	y = x
	goto v
w:
	if R == 0 {
		goto U
	}
	if 1073741824 <= uint32(j) {
		aH = e
		aI = h
		aJ = d
		aK = R
		ak = j
		aL = y
		aM = i
		goto I
	}
	Y = j << 2
	Z = c + 8
	goto x
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ba = i - (j<<2+15)&-16
	m.G0 = ba
	ah = R
	u = ba
	goto A
y:
	S = 0
	cu = m.G1
	if cu == 2 {
		goto V
	}
	as = Z
	T = Y
	at = 1
	bb = S
	bc = S
	aa = S
	ab = S
W:
	cG = m.G1
	if cG == 2 {
		goto X
	}
	ac = S
Y:
	cN = m.G1
	if cN == 0 {
		goto Z
	}
	ad = bb
	ae = bc
aa:
	cP = m.G1
	if cP == 0 {
		goto ab
	}
	af = as
ac:
	cR = m.G1
	be = 0
	if base.B2i32(cR == be)|base.B2i32(ac == be) != 0 {
		goto ad
	}
ae:
	cT = m.G1
	if cT == 0 {
		goto af
	}
	U = af
ag:
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	ag = ad
ai:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ac == 1) != 0 {
		goto aj
	}
	z = ag
ak:
	cY = m.G1
	if cY == 0 {
		goto al
	}
	au = aa
	av = ab
am:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ac == 2) != 0 {
		goto an
	}
	aw = U
ao:
	c3 = m.G1
	if c3 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dd = m.G1
	if dd == 1 {
		G = e
		H = h
		I = d
		J = Y
		K = j
		L = y
		N = Z
		O = r
		P = 2
		goto a
	}
	bm = bl
	goto z
V:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 28
	cy = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	as = cz
	T = cF
	at = cA
	bb = cB
	bc = cC
	aa = cD
	ab = cE
	goto W
c:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aA
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 28
	bl = 0
	goto d
X:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ac = cM
	goto Y
Z:
	cO = m.G0
	bd = cO - 16
	m.G0 = bd
	ad = base.B2i32(0 <= T)
	ae = bd
	goto aa
ab:
	if ad != 0 {
		U = as
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	af = cQ
	goto ac
ad:
	bf = 0
	m.StepsLeft = b - 1
	Fn3986(m, af, 16965297, bf)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ax = af
		ay = ad
		az = aa
		aA = ab
		aB = bf
		goto c
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bg = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bg
	ag = bg
	goto ai
aj:
	bh = 0
	m.StepsLeft = b - 1
	cW = Fn4452(m, ag, bh, 32794, 1610612736, bh, 16)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cX = m.G1
	if cX == bi {
		ax = U
		ay = ag
		az = aa
		aA = ab
		aB = bi
		goto c
	}
	z = cW
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	bj = z + 12
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(cZ)
	bk = z + 4
	*(*int64)(unsafe.Add(a, uint32(bk))) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	au = bj
	av = bk
	goto am
an:
	m.StepsLeft = b - 1
	c1 = Fn4585(m, T)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ax = U
		ay = z
		az = au
		aA = av
		aB = 2
		goto c
	}
	aw = c1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = T
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(at)
	m.G0 = ae + 16
	bl = aw
	goto d
B:
	if ar != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	df = Fn7938(m, l)
	a = m.M
	b = m.StepsLeft
	bn = df
ar:
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if 1073741824 <= uint32(d) {
		bB = e
		bC = h
		aQ = d
		bD = ah
		bE = j
		bF = y
		bG = u
		goto M
	}
	if d == 0 {
		aC = d
		aD = y
		goto e
	}
	V = d << 2
	dg = base.B2i32(V == 0)
	if V == 0 {
		aC = dg
		aD = V
		goto e
	}
	bo = u + 4
	base.MemoryCopy(m, bo, an, V)
	aC = bo
	aD = V
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(e+85))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp
	dh = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	bq = c + 12
	ai = bq
	aj = bq
	aE = aC
	aF = aD
	goto C
aq:
	bn = l<<8 | 14
	goto ar
D:
	m.StepsLeft = b - 1
	dj = Fn4139(m, 4734, aj, 4735, ai, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		G = ai
		H = aj
		I = aE
		J = ah
		K = j
		L = aF
		N = u
		O = r
		P = 3
		goto a
	}
	br = dj
	goto E
F:
	aG = c + 8
	dm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dm == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = bt
	if bs == bt {
		goto f
	}
	bu = bs + 4
	dn = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, dn)
	a = m.M
	b = m.StepsLeft
f:
	goto G
H:
	m.G0 = c + 48
	m.StepsLeft = b
	return v
J:
	bv = 0
	dq = m.G1
	if dq == 2 {
		goto as
	}
	aN = ak
	bx = bv
at:
	dx = m.G1
	if dx == 2 {
		goto au
	}
	by = bv
av:
	dE = m.G1
	if dE == 0 {
		goto aw
	}
	aO = aN
	aP = bx
ax:
	dH = m.G1
	bz = 0
	if base.B2i32(dH == bz)|base.B2i32(by == bz) != 0 {
		goto ay
	}
az:
	dJ = m.G1
	if dJ == 0 {
		goto aA
	}
aB:
	dT = m.G1
	if dT == 1 {
		G = aH
		H = aI
		I = aJ
		J = aK
		K = ak
		L = aL
		N = aM
		O = r
		P = 4
		goto a
	}
	goto K
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bw)))
	dw = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aN = dv
	bx = dw
	goto at
aC:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aO
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aP
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto aB
au:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	by = dD
	goto av
aw:
	dF = m.G0
	al = dF - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al))) = aN
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 4
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = dG
	aP = al
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3986(m, aO, 16958485, aP)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bH = 0
	dW = m.G1
	if dW == 2 {
		goto aD
	}
	aR = 4
	bJ = bH
aE:
	d3 = m.G1
	if d3 == 2 {
		goto aF
	}
	bK = bH
aG:
	ea = m.G1
	if ea == 0 {
		goto aH
	}
	aS = aR
	aT = bJ
aI:
	ed = m.G1
	bL = 0
	if base.B2i32(ed == bL)|base.B2i32(bK == bL) != 0 {
		goto aJ
	}
aK:
	ef = m.G1
	if ef == 0 {
		goto aL
	}
aM:
	ep = m.G1
	if ep == 1 {
		G = bB
		H = bC
		I = aQ
		J = bD
		K = bE
		L = bF
		N = bG
		O = r
		P = 5
		goto a
	}
	goto O
aD:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aR = d1
	bJ = d2
	goto aE
aN:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aS
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aT
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	goto aM
aF:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bK = d9
	goto aG
aH:
	eb = m.G0
	am = eb - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am))) = aR
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aQ
	ec = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = ec
	aT = am
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3986(m, aS, 16958485, aT)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8852(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ca = *(*int32)(unsafe.Add(a, _consts[65]))
	x = ca
	y = az
	goto ap
aq:
	if x == 0 {
		goto aw
	}
	cc = *(*int32)(unsafe.Add(a, _consts[66]))
	if cc == 0 {
		W = x
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	z = aA
	goto ar
aw:
	W = 18707840
	goto h
as:
	m.StepsLeft = b - 1
	ce = Fn8858(m, z)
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
	cy = Fn7457(m, Y, A, Z)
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
	cW = *(*int32)(unsafe.Add(a, _consts[79]))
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
	cY = Fn7460(m, D, t, N)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[80]))
	E = c1
	goto B
C:
	m.StepsLeft = b - 1
	c3 = Fn7460(m, E, f, 6)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8) <= uint32(u) {
		l = H
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4006(m, 16818245, p)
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
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bZ = Fn5649(m, H, ae, af, ag, aj, ah, aj, ai, 18690000, 2)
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
	cd = *(*int32)(unsafe.Add(a, _consts[81]))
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
	cw = Fn4456(m, am, I, an)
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
	Fn4460(m, e, f)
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
	cU = Fn8583(m, L, 2, as, e, as, as)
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
	c8 = Fn8006(m, S, 0)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	au = a8
	goto aw
ax:
	ba = 1
	m.StepsLeft = b - 1
	Fn8590(m, au, ba)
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
func Fn8859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aX, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7, a8, a9, u int32
	var ac, ad, ae, af, ag, ah, ai, ba, bb, bc, bd, be, bf, bg, P, bh int32
	var bi, aj, ak, bj, bk, al, bl, D, E, am, v, bm, Q, an, ao, w int32
	var ap, bn, aq, bo, R, bp, n, x, ar, as, c, y, o, z, d, e int32
	var h, bq, br, S, bs, at, bt, au, T, av, bu, F, G, p, bv, bw int32
	var bx, aw, by, ax, ay, H, az, I, J, aA, bz, bA, q, j, bB, aB int32
	var aC, K, U, A, bC, aD, bD, bE, k, bF, bG, V, aE, bH, bI, B int32
	var W, X, bJ, aF, aG, r, l, s, t, bK, bL, aH, aI, aJ, aK, aL int32
	var bM, aM, aN, aO, L, N, Y, O, Z, bN, bO, aP, bP, bQ, aa, ab int32
	var bR, bS, aQ, C, bT, aR, aS, aT, aU, aV, aW, bU, bV, bW, bX, bY int32
	var bZ, i, b0, b1, b2 int32
	f = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	u = l0
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	P = f
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	c = ac
	y = ad
	o = ae
	z = af
	d = ag
	e = ah
	h = ai
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	F = c
	G = y
	p = o
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	ay = F
q:
	H = l1
	az = ay
	I = p
	J = d
	aA = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto s
	}
	q = az
	j = aA
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	aC = I
	K = J
v:
	U = q
	A = aC
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	aD = 0
	if base.B2i32(bC == aD)|base.B2i32(P == aD) != 0 {
		goto x
	}
	k = U
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	aE = A
A:
	bH = m.G1
	if bH == 0 {
		goto B
	}
	B = k
	W = aE
	X = K
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	aG = B
E:
	r = aG
	l = W
	s = X
	t = j
a:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	aH = r
	aI = G
	aJ = l
	aK = s
	aL = t
G:
	bM = m.G1
	if bM == 0 {
		goto H
	}
	L = aH
	N = aI
	Y = aJ
	O = aK
	Z = aL
d:
	bN = m.G1
	if bN == 0 {
		goto I
	}
J:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(P == 1) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	aa = L
	ab = O
e:
	bR = m.G1
	if bR == 0 {
		goto N
	}
	aQ = aa
O:
	C = aQ
b:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 32
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	u = a2
	ac = a3
	ad = a4
	ae = a5
	af = a9
	ag = a6
	ah = a7
	ai = a8
	goto i
f:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aW
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 32
	m.StepsLeft = b
	return 0
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	P = bg
	goto k
l:
	bi = m.G0
	aj = 16
	ak = bi - aj
	m.G0 = ak
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+4)))
	al = bj + bk<<2
	bl = *(*int32)(unsafe.Add(a, uint32(l1+aj)))
	D = l1 + 44
	E = bl
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	v = am & 2147418113
	bm = base.B2i32(v == 1431633921)
	if v == 1431633921 {
		an = bm
		goto g
	}
	Q = base.B2i32(v == 1717960705)
	if v == 1717960705 {
		an = Q
		goto g
	}
	if am&2 == 0 {
		goto R
	}
	n = E
	x = Q
c:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = ar & 2147418113
	c = as
	y = ar
	o = base.B2i32(1145307136 < uint32(as))
	z = ak
	d = n
	e = al
	h = x
	goto m
R:
	aq = E
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	R = bo & -4
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bp&2 == 0 {
		aq = R
		goto S
	}
	n = R
	x = Q
	goto c
g:
	ao = 0
	if uint32(al) <= uint32(D-16) {
		n = ao
		x = an
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(w == 0)
	if w == 0 {
		n = ao
		x = ap
		goto c
	}
	if v != 1717960705 {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if bn&2147418113 == 1431633921 {
		n = w
		x = ap
		goto c
	}
T:
	D = D + 28
	E = w
	goto Q
n:
	if o == 0 {
		goto U
	}
	if c == 1145307137 {
		aa = c
		ab = d
		goto e
	}
	if c == 2040070145 {
		aH = c
		aI = y
		aJ = o
		aK = d
		aL = h
		goto G
	}
	br = base.B2i32(c != 1431633921)
	if c != 1431633921 {
		L = br
		N = y
		Y = o
		O = d
		Z = h
		goto d
	}
V:
	S = *(*int32)(unsafe.Add(a, uint32(d-8)))
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if bs&126976 != 24576 {
		goto W
	}
	T = S
X:
	av = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	F = bu & 15
	G = T
	p = av
	goto o
U:
	if c == 286326785 {
		goto V
	}
	if c != 858980353 {
		L = c
		N = y
		Y = o
		O = d
		Z = h
		goto d
	}
	aa = c
	ab = d
	goto e
W:
	at = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if bt&126976 == 24576 {
		goto Y
	}
	au = 0
Z:
	T = au
	goto X
Y:
	au = at
	goto Z
p:
	if F != 0 {
		r = F
		l = p
		s = d
		t = h
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bx+85))))
	by = base.B2i32(aw&32 == 0)
	if aw&32 == 0 {
		r = by
		l = p
		s = d
		t = h
		goto a
	}
	ax = base.B2i32(uint32(e) <= uint32(l1))
	if uint32(e) <= uint32(l1) {
		r = ax
		l = p
		s = d
		t = h
		goto a
	}
	ay = ax
	goto q
s:
	bA = *(*int32)(unsafe.Add(a, uint32(H+16)))
	q = H + 28
	j = base.B2i32(bA != J)
	goto t
u:
	if j != 0 {
		B = q
		W = I
		X = J
		goto C
	}
	aB = base.B2i32(uint32(e) <= uint32(q))
	if uint32(e) <= uint32(q) {
		r = q
		l = I
		s = aB
		t = j
		goto a
	}
	aC = H + 28
	K = aB
	goto v
x:
	m.StepsLeft = b - 1
	bD = Fn8859(m, u, A)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aR = U
		aS = G
		aT = A
		aU = K
		aV = j
		aW = 0
		goto f
	}
	k = bD
	goto y
z:
	if k != 0 {
		goto aa
	}
ab:
	V = A + 28
	if uint32(V) < uint32(e) {
		U = k
		A = V
		goto w
	}
	aE = V
	goto A
aa:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if bG != 0 {
		C = k
		goto b
	}
	goto ab
B:
	bI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	r = k
	l = bI
	s = K
	t = j
	goto a
D:
	aF = base.B2i32(uint32(B) < uint32(e))
	if uint32(B) < uint32(e) {
		H = B
		az = aF
		I = W
		J = X
		aA = j
		goto r
	}
	aG = aF
	goto E
F:
	bL = *(*int32)(unsafe.Add(a, uint32(l+44)))
	C = bL
	goto b
H:
	aM = *(*int32)(unsafe.Add(a, _consts[66]))
	if aM != 0 {
		C = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[65]))
	if aN != 0 {
		goto ac
	}
	aO = 18707840
ad:
	C = aO
	goto b
ac:
	aO = aN
	goto ad
I:
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	goto J
K:
	m.StepsLeft = b - 1
	Fn4006(m, 16913940, z)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bP = m.G1
	if bP == aP {
		aR = L
		aS = N
		aT = Y
		aU = O
		aV = Z
		aW = aP
		goto f
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bS = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	aQ = bS & -4
	goto O
P:
	m.G0 = z + 16
	m.StepsLeft = b
	return C
}
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cU = Fn3056(m, a0, N)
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
	du = Fn3071(m, d, E)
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
	Fn3060(m, d, P, E, ak, an)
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
	d4 = Fn3071(m, e, H)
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
	Fn3060(m, e, Q, H, ar, au)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b7
	aQ = b7
	goto aI
aJ:
	b9 = 1
	m.StepsLeft = b - 1
	Fn8590(m, aQ, b9)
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
func Fn9256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, h, j, k, l, n, o, p, q, r, u, s, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, i, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at, au, av int64
	g = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	u = g
	s = g
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = g
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = g
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = H
	j = S
	k = J
	l = K
	n = L
	o = N
	p = O
	q = P
	r = Q
	u = R
	s = I
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	i = (-12 - z) & 3
	if uint32(y) < uint32(i) {
		goto a
	}
	if !(uint32(y-i) < 56) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + t + 56
		b = i + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn9175(m, h, 56, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(s)
	ah = 7
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	m.StepsLeft = f
	return b
}
