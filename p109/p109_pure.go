package p109

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p99"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn9848(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = Fn7464(m, f, c, y)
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
	bb = Fn7467(m, f, c, z)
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
	bf = Fn7466(m, f, c, A)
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
	bl = Fn4592(m, C)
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
	Fn7471(m, B, N, aJ)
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
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bN = Fn7464(m, G, d, aP)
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
	K = 16878731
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
	cg = Fn7527(m, aq, K, ao, ap)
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
	cx = Fn8625(m, O, N, a0, P)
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
	U = 16837810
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
	c6 = Fn7527(m, az, U, ax, ay)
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
	dn = Fn8625(m, X, W, bc, i)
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
	dv = Fn7467(m, aD, Y, 0)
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
func Fn964(m *base.Module, l0 int32, l1 int32) int32 {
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
	bC = Fn5901(m, k)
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
	cx = Fn7552(m, Y, A, X, ay)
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
	aJ = B<<3 + 18073376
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
	cQ = Fn7565(m, c, 16777336, aa)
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
	Fn3993(m, D, 16845420, aP)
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
	de = Fn9840(m, p)
	a = m.M
	b = m.StepsLeft
	ag = de
	goto aI
aJ:
	m.StepsLeft = b - 1
	dg = Fn7565(m, E, p, ag)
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
	dx = Fn7565(m, c, 18073364, 4)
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
	dP = Fn7526(m, K)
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
func Fn1130(m *base.Module, l0 int32) int32 {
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
	w = 17317340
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
	Fn4019(m, Z, w)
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
	Fn4020(m, r, aG)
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
		H = 18725124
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
	bR = 18726620
a0:
	H = bR
	goto b
aY:
	H = 18725120
	goto b
aX:
	H = 18725116
	goto b
aZ:
	bR = 18725052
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
	aK = 16941665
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
	eD = Fn7558(m, 120)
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
	Fn7445(m, y, aQ, aK, ah)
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
		K = 18725124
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
	b7 = 18726620
bo:
	K = b7
	goto c
bm:
	K = 18725120
	goto c
bl:
	K = 18725116
	goto c
bn:
	b7 = 18725052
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
	aT = 16941103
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
	fl = Fn7558(m, 120)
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
	Fn7445(m, B, aZ, aT, al)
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
	fG = Fn1136(m, g)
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
		O = 18725124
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
	cn = 18726620
bS:
	O = cn
	goto d
bQ:
	O = 18725120
	goto d
bP:
	O = 18725116
	goto d
bR:
	cn = 18725052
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
	a4 = 16941922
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
	f6 = Fn7558(m, 120)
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
	Fn7445(m, C, ba, a4, aq)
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
	as = 16957738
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
	gL = Fn7552(m, bg, as, bf, cI)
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
	hi = Fn7552(m, bn, au, bm, cO)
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
	hC = Fn7565(m, t, D, S)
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
	hF = Fn7661(m, t)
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
	hI = Fn1136(m, d)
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
		T = 18725124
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
	cW = 18726620
cC:
	T = cW
	goto e
cA:
	T = 18725120
	goto e
cz:
	T = 18725116
	goto e
cB:
	cW = 18725052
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
	bs = 16941945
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
	h8 = Fn7558(m, 120)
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
	Fn7445(m, E, by, bs, az)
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
func Fn1704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aB, aC, aD, aE, aF, r, aG, aH, aI, aJ, aK, aL, Z, n, d int32
	var aa, ab, q, aM, aN, aO, aP, aQ, aR, aS, e, aT, aU, ac, ad, ae int32
	var aV, c, af, N, x, aW, aX, y, aY, ag, aZ, a0, o, a1, ah, O int32
	var ai, aj, a2, a3, z, a4, a5, ak, a6, v, a7, A, a8, a9, ba, bb int32
	var B, bc, bd, be, C, bf, al, am, P, Q, bg, D, bh, R, bi, bj int32
	var bk, bl, bm, S, bn, bo, bp, E, an, ao, bq, br, bs, bt, bu, bv int32
	var bw, ap, bx, by, F, T, G, bz, aq, ar, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, U, bJ, bK, bL, bM, bN, bO, p, f, as, bP, bQ, s int32
	var H, bR, at, bS, bT, V, bU, t, bV, bW, bX, au, av, bY, bZ, I int32
	var b0, b1, b2, J, b3, aw, ax, ay, W, b4, b5, K, b6, b7, b8, X int32
	var b9, L, ca, az, cb, aA, cc, cd, Y, ce, g, h, i, j, k, l int32
	var cf, cg, ch, ci, cj, ck, u, cl, cm, cn int32
	var co, cp, cq int64
	_ = bA
	w = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	Z = l0
	n = l1
	d = l2
	aa = w
	ab = w
	q = w
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	e = w
h:
	aT = m.G1
	if aT == 0 {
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
	aW = m.G1
	if aW == 0 {
		goto k
	}
	y = N
l:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(e == ag) != 0 {
		goto m
	}
	o = y
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	z = x
p:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	v = z
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	A = o
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	ba = m.G1
	if ba == 0 {
		goto w
	}
	B = A
x:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	C = B
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	am = C
B:
	P = am
	Q = v
C:
	bg = m.G1
	if bg != 0 {
		goto D
	}
	D = c + 72
E:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
	p = D
	f = P
	as = Q
I:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	s = as
	H = q
K:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	V = H
M:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	t = V
O:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 6) != 0 {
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
	bY = m.G1
	if bY == 0 {
		goto S
	}
	I = av
T:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	J = I
V:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
	ay = J
X:
	W = ay
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	K = d
aa:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
	X = K
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	aA = f
ae:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	Y = p
c:
	ce = m.G1
	if ce == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = aG
	n = aL
	d = aH
	aa = aI
	ab = aJ
	q = aK
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = l
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	m.StepsLeft = b
	return 0
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto h
i:
	aU = m.G0
	ac = aU - 80
	m.G0 = ac
	ad = 0
	ae = base.B2i32(n == ad)
	if ae == ad {
		goto ai
	}
aj:
	aV = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(aV)
	c = ac
	af = ae
	goto j
ai:
	base.MemoryFill(m, d, int32(0), n)
	goto aj
k:
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	y = aX
	goto l
m:
	m.StepsLeft = b - 1
	aZ = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, 16847971, 67108864, 420)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = n
		h = d
		i = y
		j = x
		k = q
		l = 0
		goto a
	}
	o = aZ
	goto n
o:
	ah = 0
	O = base.B2i32(ah <= o)
	if O == ah {
		goto ak
	}
	a2 = base.B2i32(2 < uint32(o))
	if 2 < uint32(o) {
		p = n
		f = o
		as = a2
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	z = a3
	goto p
ak:
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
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
	a5 = m.T0[z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a6 = m.G1
	if a6 == ak {
		g = n
		h = d
		i = o
		j = z
		k = q
		l = ak
		goto a
	}
	v = a5
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16847971
	A = c - -64
	goto t
u:
	m.StepsLeft = b - 1
	Fn1658(m, 28, 16905416, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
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
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	B = bb
	goto x
y:
	m.StepsLeft = b - 1
	bd = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, 16849289, 67108864, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		g = n
		h = d
		i = B
		j = v
		k = q
		l = 3
		goto a
	}
	C = bd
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
	bi = m.G1
	if bi == 2 {
		goto al
	}
	E = D
	an = R
	ao = R
am:
	bq = m.G1
	if bq == 2 {
		goto an
	}
	ap = R
ao:
	bx = m.G1
	if bx == 0 {
		goto ap
	}
	T = an
	G = ao
aq:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(ap == aq) != 0 {
		goto ar
	}
as:
	bC = m.G1
	if bC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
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
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+8))
	E = bn
	an = bp
	ao = bo
	goto am
au:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	goto d
an:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = bw
	goto ao
ap:
	by = m.G0
	F = by - 16
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	T = F + 8
	G = F
	goto aq
ar:
	ar = 0
	m.StepsLeft = b - 1
	bA = Fn9710(m, ar, 1000000000, T)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto au
	}
	goto as
at:
	co = *(*int64)(unsafe.Add(a, uint32(G)+8))
	cp = base.I64_div_u_s(co, int64(1000000000))
	if E != 0 {
		goto av
	}
aw:
	m.G0 = G + 16
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(E))) = cp
	goto aw
H:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(d))) = cq
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO
	Y = 12
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
	s = bQ
	H = c + 48
	goto K
L:
	at = 1
	m.StepsLeft = b - 1
	bS = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, at, H)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == at {
		g = p
		h = d
		i = f
		j = s
		k = H
		l = 5
		goto a
	}
	V = bS
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V | 1
	t = c + 32
	goto O
P:
	m.StepsLeft = b - 1
	bW = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, 2, t)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		g = p
		h = d
		i = f
		j = s
		k = t
		l = 6
		goto a
	}
	au = bW
	goto Q
S:
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	I = bZ
	goto T
U:
	m.StepsLeft = b - 1
	b1 = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, d, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = p
		h = d
		i = f
		j = I
		k = t
		l = 7
		goto a
	}
	J = b1
	goto V
W:
	if 0 <= J {
		W = J
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = base.B2i32(aw == 27)
	if aw == 27 {
		av = ax
		goto R
	}
	ay = ax
	goto X
Z:
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	K = b5
	goto aa
ab:
	m.StepsLeft = b - 1
	b7 = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = p
		h = K
		i = f
		j = W
		k = t
		l = 8
		goto a
	}
	X = b7
	goto ac
ad:
	if X == 0 {
		Y = p
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	if ca != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 18890564
ax:
	if uint32(L) <= 76 {
		goto ay
	}
	az = 0
az:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[12]))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = cb + 18664880
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17013876
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16872498
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 49066
	aA = L
	goto ae
ay:
	az = L
	goto az
af:
	m.StepsLeft = b - 1
	Fn1658(m, 4106, 16819514, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		g = p
		h = X
		i = aA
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
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, b, i, aN, ay, aO, az, C, aP, D, E, bO, bP, bQ, bR, bS int32
	var bT, bU, t, bV, bW, aQ, aR, bX, u, F, v, bY, bZ, aS, b0, G int32
	var H, I, b1, aT, aA, b2, b3, J, b4, aU, aV, aW, aX, K, b5, aY int32
	var aZ, l, L, w, b6, b7, aB, b8, a0, a1, N, O, P, b9, ca, Q int32
	var R, cb, cc, a2, cd, a3, ce, cf, a4, aC, a5, cg, aD, aE, aF, aG int32
	var ch, x, d, a6, a7, a8, S, T, U, ci, a9, cj, V, W, g, ck int32
	var cl, ba, aH, cm, cn, bb, X, bc, bd, be, co, bf, cp, cq, cr, bg int32
	var cs, ct, Y, Z, n, o, p, cu, cv, cw, aa, cx, cy, cz, ab, cA int32
	var cB, ac, ad, cC, aI, cD, cE, cF, cG, cH, y, cI, cJ, cK, cL, cM int32
	var bh, z, aJ, bi, bj, cN, cO, cP, cQ, cR, cS, cT, bk, j, bl, bm int32
	var cU, bn, ae, q, cV, cW, bo, bp, aK, cX, bq, br, cY, cZ, r, c0 int32
	var bs, bt, af, ag, c1, bu, c2, c3, c4, c5, c6, c7, A, c8, c9, da int32
	var db, k, ah, ai, aj, ak, dc, bv, al, dd, am, an, ao, ap, aq, ar int32
	var as, at, au, de, df, dg, dh, di, dj, f, dk, dl, dm int32
	var dn, B, bw, do, aL, aM, av, bx, dp, by, s, dq, dr, aw, ax int64
	h = 0
	bz = m.G1
	if bz == 2 {
		goto g
	}
	b = l0
	i = l1
	aN = h
	ay = h
	aO = h
	az = h
	C = h
	aP = h
	D = h
	E = h
	B = 0
h:
	bO = m.G1
	if bO == 2 {
		goto i
	}
	t = h
j:
	bV = m.G1
	if bV == 0 {
		goto k
	}
	u = aN
	F = aO
	v = aP
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	G = ay
	H = F
	I = az
n:
	b1 = m.G1
	aT = 0
	if base.B2i32(b1 == aT)|base.B2i32(t == aT) != 0 {
		goto o
	}
	J = u
p:
	b4 = m.G1
	if J != 0 {
		goto q
	}
	aU = 1
r:
	if aU == 0 {
		al = J
		goto b
	}
	aV = J
	aW = G
	aX = H
	K = I
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	l = aV
	L = aW
	w = aX
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	N = L
	O = w
	P = K
	aL = B
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	Q = l
	R = N
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	a3 = Q
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	a4 = a3
C:
	aC = a4
	a5 = R
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
F:
	aD = aC
	aE = a5
	aF = O
	aG = P
	aM = aL
e:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	x = D
H:
	d = i
	a6 = aD
	a7 = aE
	a8 = aF
	S = aG
	T = C
	U = E
	av = aM
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ci = m.G1
	if ci == 0 {
		goto J
	}
	V = a6
	W = a7
	g = a8
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	Y = V
	Z = W
	n = S
	o = T
	p = U
	s = av
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto N
	}
	aa = Y
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	ac = Z
	ad = n
Q:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(t == 3) != 0 {
		goto R
	}
S:
	k = aa
	ah = ac
	ai = ad
	aj = o
	ak = p
	aw = s
c:
	dc = m.G1
	if dc == 0 {
		goto T
	}
U:
	al = k
b:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 48
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bE
	i = bN
	aN = bF
	ay = bG
	aO = bH
	az = bI
	C = bJ
	aP = bK
	D = bL
	E = bM
	B = dn
	goto h
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = at
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 48
	m.StepsLeft = c
	return 0
i:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	t = bU
	goto j
k:
	bW = m.G0
	aQ = bW - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aR
	F = bX
	v = aQ
	goto l
m:
	if F != 0 {
		aV = u
		aW = ay
		aX = F
		K = az
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	G = bZ&17334113 | 30
	H = aS
	I = b0
	goto n
o:
	aA = 0
	m.StepsLeft = c - 1
	b2 = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, aA, u, G, aA)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		am = i
		an = u
		ao = G
		ap = H
		aq = I
		ar = C
		as = D
		at = E
		ax = B
		au = aA
		goto a
	}
	J = b2
	goto p
q:
	aU = b4
	goto r
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = aY
	L = base.B2i32(uint32(aY) <= uint32(aZ))
	w = aZ
	goto u
v:
	if L != 0 {
		aD = l
		aE = L
		aF = w
		aG = K
		aM = B
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if b7 == 0 {
		goto W
	}
X:
	bw = base.I64_extend_i32_u(l)
	do = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bw * do
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	N = a1
	O = a0
	P = base.B2i32(a1 == 0)
	aL = bw
	goto w
W:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b8 = base.B2i32(uint32(aB) <= uint32(w))
	if uint32(aB) <= uint32(w) {
		aD = l
		aE = aB
		aF = b8
		aG = K
		aM = B
		goto e
	}
	goto X
x:
	if P != 0 {
		aC = l
		a5 = N
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)+40))
	Q = v + 8
	R = ca
	goto y
z:
	m.StepsLeft = c - 1
	cc = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, O, 5, Q)
	a = m.M
	c = m.StepsLeft
	a2 = 1
	cd = m.G1
	if cd == a2 {
		am = i
		an = Q
		ao = R
		ap = O
		aq = P
		ar = C
		as = D
		at = E
		ax = aL
		au = a2
		goto a
	}
	a3 = cc
	goto A
B:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = cf
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	goto F
G:
	if i != 0 {
		x = b + 112
		goto H
	}
	al = 0
	goto b
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = 0
	W = base.B2i32(uint32(cj) < uint32(a9))
	g = a9
	goto K
L:
	if W != 0 {
		k = V
		ah = W
		ai = S
		aj = T
		ak = U
		aw = av
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	ba = cl & 16
	if ba != 0 {
		k = V
		ah = ba
		ai = S
		aj = T
		ak = U
		aw = av
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aH = 1
	cm = base.B2i32(g != aH)
	if g != aH {
		goto Y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	X = 16711935
	bc = 8
	bd = 24
	be = base.I32_rotr(bb&X, bc) | base.I32_rotr(bb, bd)&X + 1
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = base.I32_rotr(be&X, bc) | base.I32_rotr(be, bd)&X
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = bf
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cp)+92)) = bf
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cq)+96)) = -1734529536
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	by = dp
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	Y = bg
	Z = cm
	n = cr
	o = base.I32_wrap_i64(by)
	p = ct
	s = bx * base.I64_extend_i32_u(g-aH)
	goto M
Y:
	by = bx
	goto Z
N:
	m.StepsLeft = c - 1
	cv = m.T0[p].(func(*base.Module, int32, int32, int32, int64) int32)(m, Y, n, o, s)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		am = d
		an = Y
		ao = Z
		ap = g
		aq = n
		ar = o
		as = x
		at = p
		ax = s
		au = 2
		goto a
	}
	aa = cv
	goto O
P:
	if Z == 0 {
		goto aa
	}
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(cy) < uint32(g) {
		goto ac
	}
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cA = base.B2i32(ab == 0)
	if ab == 0 {
		k = aa
		ah = ab
		ai = cA
		aj = o
		ak = p
		aw = s
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = ab
	ad = cB
	goto Q
aa:
	dq = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(x))) = dr
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	goto ad
R:
	aI = 0
	cD = m.G1
	if cD == 2 {
		goto ae
	}
	bh = ac
	z = g
	aJ = ad
	bi = aI
	bj = aI
af:
	cN = m.G1
	if cN == 2 {
		goto ag
	}
	bk = aI
ah:
	j = bh
	bl = bi
	bm = bj
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	ae = bl
	q = bm
ak:
	cV = m.G1
	if cV == 0 {
		goto al
	}
	aK = ae
am:
	cX = m.G1
	bq = 0
	if base.B2i32(cX == bq)|base.B2i32(bk == bq) != 0 {
		goto an
	}
	r = aK
ao:
	c0 = m.G1
	if c0 == 0 {
		goto ap
	}
	bt = q
aq:
	af = r
	ag = bt
d:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
f:
	db = m.G1
	if db == 1 {
		am = d
		an = aa
		ao = ac
		ap = g
		aq = ad
		ar = o
		as = x
		at = p
		ax = s
		au = 3
		goto a
	}
	goto S
ae:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bh = cI
	z = cM
	aJ = cJ
	bi = cK
	bj = cL
	goto af
as:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	goto f
ag:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bk = cT
	goto ah
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ae = bn
	q = base.B2i32(bn == 0)
	goto ak
al:
	if q == 0 {
		goto at
	}
au:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = base.B2i32(uint32(bo) <= uint32(z))
	if uint32(bo) <= uint32(z) {
		af = bp
		ag = q
		goto d
	}
	aK = bp
	goto am
at:
	cW = base.B2i32(1 < uint32(ae&255-5))
	if 1 < uint32(ae&255-5) {
		af = cW
		ag = q
		goto d
	}
	goto au
an:
	br = 1
	m.StepsLeft = c - 1
	cY = Fn1748(m, j, z, aJ, br)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == br {
		goto as
	}
	r = cY
	goto ao
ap:
	bs = base.B2i32(r == 0)
	if r == 0 {
		af = r
		ag = bs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	bt = bs
	goto aq
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if bu != 0 {
		j = bu
		bl = af
		bm = ag
		goto ai
	}
	goto f
T:
	if k != 0 {
		al = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bv != 0 {
		d = bv
		a6 = k
		a7 = ah
		a8 = g
		S = ai
		T = aj
		U = ak
		av = aw
		goto I
	}
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = c
	return al
}
func Fn1797(m *base.Module, l0 int32) int32 {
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
		bd = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bg = Fn1668(m)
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
	bk = *(*int32)(unsafe.Add(a, _consts[14]))
	A = base.B2i32(bk == 0)
	goto v
w:
	if A != 0 {
		as = z
		at = A
		W = q
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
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
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(br) <= 39 {
		goto ak
	}
al:
	aS = *(*int64)(unsafe.Add(a, _consts[18]))
	if aS <= 0 {
		goto d
	}
	aT = base.I64_extend_i32_s(s)
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[19])))
	if aS-aT <= aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
d:
	bs = *(*int32)(unsafe.Add(a, _consts[15]))
	C = 0
	D = bs
	goto B
ak:
	*(*int32)(unsafe.Add(a, _consts[17])) = 40
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[20])) = 1
	aV = *(*int64)(unsafe.Add(a, _consts[21]))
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
	by = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bD = 18699368
	bE = *(*int32)(unsafe.Add(a, _consts[19]))
	V = U + bE
	*(*int32)(unsafe.Add(a, _consts[19])) = V
	bF = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(bF) < uint32(V) {
		goto an
	}
ao:
	bG = 18699404
	bH = *(*int32)(unsafe.Add(a, _consts[24]))
	o = bH + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = o
	aq = *(*int32)(unsafe.Add(a, _consts[25]))
	ar = base.B2i32(uint32(o) <= uint32(aq))
	if uint32(o) <= uint32(aq) {
		d = g
		X = o
		Y = ar
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = o
	d = g
	X = o
	Y = ar
	goto e
an:
	*(*int32)(unsafe.Add(a, _consts[23])) = V
	goto ao
K:
	bJ = *(*int32)(unsafe.Add(a, _consts[15]))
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
	cd = Fn1726(m, c, N, aF)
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
	cq = Fn1799(m, c)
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
	Fn1787(m, d)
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
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	Fn1658(m, 21, v, ae)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96745
	*(*int32)(unsafe.Add(a, uint32(c))) = 16871545
	goto s
t:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96749
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16871545
	o = 21
	p = c + 48
	goto z
A:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, p)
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
	Fn1732(m, d, 21)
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
	Fn1658(m, 21, 16913133, H)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96753
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16871545
	I = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, I)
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
	Fn1732(m, d, 25)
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
	Fn1730(m, s)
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
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2120(m, n, o, ao)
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
	Fn1664(m, p, q)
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
	Fn1864(m, r, s)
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
	Fn2119(m, u, v)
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
	Fn2123(m, x, y)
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
	Fn2121(m, z, l)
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
	Fn1665(m, B, C)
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
	Fn2121(m, E, F)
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
	Fn1662(m, H, I)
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
	Fn1665(m, K, L)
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
	Fn1664(m, ak, al)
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
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bj, bk, bl, bm, bn, b, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, g, p, j, E, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, bF, bG, bH, bI, bJ, bK, bL int32
	var F, bM, bN, aw, ax, G, f, q, bO, bP, bQ, ay, az, aA, aB, bR int32
	var aC, H, aD, I, r, bS, aE, aF, aG, J, K, L, aH, aI, h, s int32
	var aJ, t, N, O, bT, bU, P, bV, bW, Q, u, aK, R, S, T, bX int32
	var aL, bY, bZ, U, b0, V, b1, aM, aN, v, aO, k, b2, W, aP, aQ int32
	var X, aR, Y, w, x, y, z, b3, aS, aT, aU, Z, A, l, aa, b4 int32
	var aV, B, b5, b6, aW, ab, ac, i, n, b7, C, b8, aX, b9, ca, aY int32
	var cb, aZ, ad, ae, af, a0, cc, a1, a2, a3, ag, a4, cd, a5, a6, ce int32
	var a7, ah, ai, cf, D, a8, a9, cg, ba, o, ch, bb, bc, bd, be, bf int32
	var bg, bh, bi, ci, cj, ck, cl, cm, cn, c, co, cp, cq int32
	e = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	g = l0
	p = l1
	j = l2
	E = e
	aj = e
	ak = e
	al = e
	am = e
	an = e
	ao = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
	au = e
	av = e
g:
	bF = m.G1
	if bF == 2 {
		goto h
	}
	F = e
i:
	bM = m.G1
	if bM == 0 {
		goto j
	}
	G = aj
	f = ak
	q = ap
k:
	bO = m.G1
	if bO == 0 {
		goto l
	}
	H = G
	aD = al
	I = am
	r = as
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	aG = H
	J = aq
	K = at
	L = au
o:
	aH = E
	aI = aG
	h = aD
	s = I
	aJ = an
	t = ao
	N = ar
	O = av
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bT = m.G1
	if bT == 0 {
		goto q
	}
	P = aI
r:
	bV = m.G1
	if bV|P == 0 {
		goto s
	}
	R = aH
	S = P
	T = aJ
t:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(F == aL) != 0 {
		goto u
	}
	U = R
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	aM = S
	aN = T
x:
	v = U
	aO = aM
	k = aN
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	Y = v
	w = aO
	x = k
	y = N
	z = O
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	aS = w
	aT = s
	aU = t
C:
	Z = Y
	A = aS
	l = aT
	aa = aU
D:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	ac = Z
	i = l
	n = aa
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	C = ac
H:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 1) != 0 {
		goto I
	}
J:
	ca = m.G1
	if ca == 0 {
		o = C
		goto a
	}
	aY = C
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	af = aY
	a0 = A
M:
	cc = m.G1
	if i != 0 {
		goto N
	}
	a1 = 1
O:
	if a1 == 0 {
		ah = af
		ai = i
		goto b
	}
	a2 = af
	a3 = a0
	ag = i
	a4 = n
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	a6 = a2
R:
	ce = m.G1
	if ce != 0 {
		goto S
	}
	a7 = 0
T:
	ah = a6
	ai = a7
b:
	cf = m.G1
	if cf == 0 {
		goto U
	}
	D = ah
V:
	a8 = 1
	if uint32(D) <= uint32(a8) {
		goto W
	}
	a9 = D
X:
	cg = m.G1
	if cg != 0 {
		goto Y
	}
	ba = a9
Z:
	o = ba
a:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = bo
	p = bE
	j = bp
	E = bq
	aj = br
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = bw
	ap = bx
	aq = by
	ar = bz
	as = bA
	at = bB
	au = bC
	av = bD
	goto g
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = bi
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bh
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 68
	m.StepsLeft = d
	return 0
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	F = bL
	goto i
j:
	bN = m.G0
	aw = bN - 32
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+68))
	G = base.B2i32(ax == 0)
	f = aw
	q = ax
	goto k
l:
	if G == 0 {
		goto ab
	}
ac:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	o = ay
	goto a
d:
	az = 33
	aA = 12
	aB = int32(uint32(q+az) >> (uint(aA) % 32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+100))
	aC = int32(uint32(bR+az) >> (uint(aA) % 32))
	H = base.B2i32(uint32(aB) < uint32(aC))
	aD = aB
	I = 0
	r = aC
	goto m
ab:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+40)))
	if bP != 0 {
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	if bQ != 0 {
		goto d
	}
	goto ac
n:
	if H != 0 {
		ah = E
		ai = I
		goto b
	}
	aE = p * 383
	aF = aE & 8191
	aG = aE
	J = aF << 1
	K = f + 24
	L = aF
	goto o
q:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	P = base.B2i32(bU <= h)
	goto r
s:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	Q = bW + h<<2
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	aK = 0
	if u != 0 {
		v = aK
		aO = Q
		k = u
		goto y
	}
	R = aK
	S = Q
	T = u
	goto t
u:
	m.StepsLeft = d - 1
	bY = Fn1987(m, g, h, K)
	a = m.M
	d = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		bb = R
		bc = S
		bd = s
		be = T
		bf = t
		bg = N
		bh = O
		bi = 0
		goto c
	}
	U = bY
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = base.B2i32(V == 0)
	if V == 0 {
		D = U
		goto V
	}
	aM = b1
	aN = V
	goto x
z:
	W = k + 16384
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	if h == 0 {
		goto ad
	}
	aQ = k
	X = h<<12 - 34
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	if v != 0 {
		o = v
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(J+W))))
	Y = aR
	w = base.B2i32(aR == 0)
	x = aQ
	y = W
	z = X
	goto A
ad:
	aP = k + 136
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aP
	aQ = aP
	X = 0
	goto ae
B:
	if w != 0 {
		a2 = Y
		a3 = w
		ag = s
		a4 = t
		goto P
	}
	aS = L
	aT = 0
	aU = -8193
	goto C
E:
	aV = Z & 65535
	B = z + aV
	if uint32(q) < uint32(B) {
		ab = l
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(B) < uint32(b5) {
		ab = l
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x+(aV-1)&4095<<2)))
	if b6 == p {
		goto af
	}
	aW = l
ag:
	ab = aW
e:
	ac = B
	i = ab
	n = aa + 1
	goto F
af:
	aW = B
	goto ag
G:
	if n != 0 {
		aY = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 71931
	*(*int32)(unsafe.Add(a, uint32(f))) = 16838181
	C = 11
	goto H
I:
	m.StepsLeft = d - 1
	Fn1658(m, 11, 16913046, f)
	a = m.M
	d = m.StepsLeft
	aX = 1
	b9 = m.G1
	if b9 == aX {
		bb = C
		bc = A
		bd = i
		be = x
		bf = n
		bg = y
		bh = z
		bi = aX
		goto c
	}
	goto J
L:
	aZ = 1
	ad = (A + aZ) & 8191
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y+ad<<(uint(aZ)%32)))))
	if ae != 0 {
		Z = ae
		A = ad
		l = i
		aa = n
		goto D
	}
	af = ae
	a0 = ad
	goto M
N:
	a1 = cc
	goto O
Q:
	a5 = base.B2i32(r < h)
	if r < h {
		aH = a5
		aI = a3
		h = h - 1
		s = ag
		aJ = x
		t = a4
		N = y
		O = z
		goto p
	}
	a6 = a5
	goto R
S:
	a7 = ag
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	o = 0
	goto a
W:
	a9 = a8
	goto X
Y:
	ba = D
	goto Z
aa:
	m.G0 = f + 32
	m.StepsLeft = d
	return o
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cs = Fn2126(m, h, K, x)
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
	cF = Fn2126(m, h, V, U)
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
func Fn2178(m *base.Module, l0 int32, l1 int32) int32 {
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
	bB = Fn1669(m, af)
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
	Fn1725(m, T, 16779118, 0)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[14]))
	x = base.B2i32(b0 == 0)
	goto y
z:
	if x != 0 {
		aB = x
		Y = w
		goto M
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(b7) <= 239 {
		goto aq
	}
ar:
	aQ = *(*int64)(unsafe.Add(a, _consts[18]))
	if aQ <= 0 {
		goto f
	}
	aR = base.I64_extend_i32_s(j)
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[19])))
	if aQ-aR <= aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
f:
	b8 = *(*int32)(unsafe.Add(a, _consts[15]))
	z = b8
	goto E
aq:
	*(*int32)(unsafe.Add(a, _consts[17])) = 240
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[20])) = 1
	aT = *(*int64)(unsafe.Add(a, _consts[21]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ci = 18699368
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	W = cj + V
	*(*int32)(unsafe.Add(a, _consts[19])) = W
	ck = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(ck) < uint32(W) {
		goto at
	}
au:
	cl = 18699404
	cm = *(*int32)(unsafe.Add(a, _consts[24]))
	X = cm + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = X
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(X) <= uint32(cn) {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = X
	d = g
	goto d
at:
	*(*int32)(unsafe.Add(a, _consts[23])) = W
	goto au
N:
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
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
	cL = Fn1669(m, ag)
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
	Fn1725(m, ae, 16779118, 0)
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
func Fn2200(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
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
	aO = Fn1684(m, h, l)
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
	aW = Fn1685(m, h, g, l)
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
	Fn2200(m, f, z, v, A)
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
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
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
	av = Fn1684(m, h, l)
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
	aD = Fn1685(m, h, g, l)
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
	Fn2207(m, f, j, b, q)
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
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))))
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))))
	g = aM + 17948016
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[28]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[28]))))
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))))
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))))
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))))
	i = aR + 17948016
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[28]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[28]))))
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[29]))))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[26]))))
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[27]))))
	k = aX + 17948016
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
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[28]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[28]))))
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
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[29]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[28]))))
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
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[28]))))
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
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[28]))))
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
	ap = 16994231
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	if l2 != 0 {
		goto P
	}
	aq = 16994231
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	goto t
N:
	ap = 16994230
	goto O
P:
	aq = 16994230
	goto Q
u:
	m.StepsLeft = b - 1
	Fn1725(m, o, 16917711, c)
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
func Fn2390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = Fn1739(m, E)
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
	Fn1730(m, c)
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
	cp = Fn1726(m, d, J, aY)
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
	cC = Fn1799(m, d)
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
	dk = Fn1675(m, c)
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
	Fn1787(m, c)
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
func Fn2404(m *base.Module, l0 int32) {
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
	bh = Fn1858(m, d, 56, w, o, l)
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
	Fn2290(m, e, 0, z, A, 114)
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
	bv = Fn1847(m, d)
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
func Fn2630(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bf = Fn1838(m, bc, A+8, bd, be)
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
	cQ = Fn1676(m, n)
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
	bm = Fn1689(m, 16863916, e)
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
	Fn1730(m, B)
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
	Fn1725(m, W, 16779118, 0)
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
	ca = Fn1919(m, f, e+24)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, _consts[14]))
	H = base.B2i32(cb == 0)
	goto E
F:
	if H != 0 {
		aD = H
		goto L
	}
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ci = 18699368
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = cj - X
	ck = 18699404
	cl = *(*int32)(unsafe.Add(a, _consts[24]))
	aB = cl - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aB
	aC = aB
	goto K
M:
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn1730(m, s)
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
func Fn2836(m *base.Module, l0 int32) int32 {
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
	aZ = Fn1839(m, f, s, z, 10, ae, O)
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
	a6 = Fn1867(m, g, B, 4, 0, 1279)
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
	ba = Fn1865(m, g)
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
	bf = Fn2800(m, w, 0, 16943076, D)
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
	bm = Fn2800(m, G, 0, 16943377, H)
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
	bu = Fn2800(m, K, 0, 16943164, c)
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
	bB = Fn2870(m, N)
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
	bF = Fn2850(m, o, 16843906, 0, 4)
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
	bJ = Fn1865(m, S)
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
func Fn2911(m *base.Module, l0 int32, l1 int32) {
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
	cL = *(*int32)(unsafe.Add(a, _consts[13]))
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
	cO = Fn1668(m)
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
	cT = Fn1672(m, t, av)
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
	da = Fn2902(m, T, S+8)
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
func Fn2931(m *base.Module, l0 int32, l1 int32) {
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
	bk = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bn = Fn1668(m)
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
	bs = Fn1669(m, v)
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
	by = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bF = 18699368
	bG = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = bG - ah
	bH = 18699404
	bI = *(*int32)(unsafe.Add(a, _consts[24]))
	aP = bI - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aP
	aQ = aP
	goto G
I:
	bK = *(*int32)(unsafe.Add(a, _consts[30]))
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
func Fn3030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1800(m, c, O, N, at, -1)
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
	Fn1800(m, c, P, -1, af, 0)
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
	Fn1730(m, o)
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
	Fn1800(m, U, V, -1, aG, 0)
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
	Fn1730(m, q)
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
	Fn1730(m, s)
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
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aY
	bY = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	bZ = Fn8588(m, bY)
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
	y = 16898753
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
	cm = Fn8728(m)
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
	cq = Fn8830(m, H)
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
	cv = Fn4000(m, 0, I, J, y, o)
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
	cy = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	cz = *(*int32)(unsafe.Add(a, _consts[33]))
	ak = cy
	al = cz
	am = g + 12
	goto an
ao:
	a6 = 1
	m.StepsLeft = b - 1
	cB = Fn8712(m, ak, al, a6, am)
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
	cU = Fn8625(m, C, 141, au, v)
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
	Fn8601(m, L, 0, bf)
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
	c7 = Fn8777(m, P)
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
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[34])))
	E = bG
	F = aG
	e = aH
	n = aI + 18699984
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
	bJ = *(*int32)(unsafe.Add(a, _consts[35]))
	T = bJ
	goto t
u:
	aL = 1
	m.StepsLeft = b - 1
	bL = Fn3252(m, T, 2, aL)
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
	aM = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[36])))
	bf = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[37])))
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
	bR = Fn3284(m, U, G, H)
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
	bU = Fn3317(m, V)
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
	Fn3260(m, o, aa)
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
	*(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[38]))) = K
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
	a1 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	au = Fn9851(m, cl, at<<2)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn4013(m, 16778800, a6)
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
	cy = *(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	goto az
U:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	goto V
W:
	m.StepsLeft = b - 1
	Fn4013(m, 16969014, l)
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
func Fn3504(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bZ = Fn8618(m, r, Z, aK)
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
	cj = Fn5913(m, b, d)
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
	cp = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cI = Fn8618(m, u, ai, aY)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	dk = Fn8618(m, w, am, a5)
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
	dE = Fn5892(m, b, d)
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
	dI = Fn6875(m, b, d)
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
		o = 18725124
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
	a9 = 18726620
aZ:
	ba = a9
	goto ae
aX:
	y = n
	o = 18725120
	goto d
aW:
	y = n
	o = 18725116
	goto d
aY:
	a9 = 18725052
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
	d7 = Fn8618(m, z, av, bf)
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
	ep = Fn8625(m, b, 42, bi, q)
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
func Fn3529(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = Fn3510(m, I, y)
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
	bM = Fn3510(m, K, L)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[42]))
	O = bQ
	goto I
J:
	m.StepsLeft = b - 1
	bS = Fn6075(m, c, O)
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
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	cj = *(*int32)(unsafe.Add(a, _consts[44]))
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
	cl = Fn8623(m, u, aU)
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
	cB = *(*int32)(unsafe.Add(a, _consts[45]))
	V = cB
	goto V
W:
	aZ = 0
	m.StepsLeft = b - 1
	cD = Fn8625(m, c, V, aZ, aZ)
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
	cH = Fn3510(m, c, d)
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
	cN = Fn3510(m, Y, c)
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
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	dh = Fn8624(m, ac, w, 140, ad)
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
	if dm != 3406 {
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
	do = Fn8625(m, w, 140, aA, D)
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
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, _consts[46]))
	if bU <= aK {
		A = 0
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[47])))
	A = bV
f:
	if h < 0 {
		X = z
		goto g
	}
	aL = h & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[46]))
	if bW <= aL {
		X = z
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[47])))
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
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	if bS <= aJ {
		c = W
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[47])))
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
	b6 = Fn7542(m, j)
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
	cC = Fn3568(m, k)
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
	cF = Fn3575(m, ai)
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
	cK = Fn7540(m, K, ak, aj)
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
	dn = Fn3568(m, l)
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
	dq = Fn3575(m, as)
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
	dv = Fn7540(m, R, au, at)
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
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if ag == 17965940 {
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
	Fn4019(m, j, 17965940)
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
	bP = Fn9059(m, g, I, J, ai, ai, w)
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
	cf = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	cg = Fn4579(m, 24)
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
	cj = Fn4463(m, y, 8199, 24)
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
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	Q = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	co = Fn4462(m, Q, P, 7, 24)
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
	cs = Fn4537(m, 0, 4)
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
	cJ = Fn9052(m, g, n, o, R, aV, aV)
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
	cO = Fn9054(m, S)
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
	Fn4020(m, r, 16831287)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[49]))
	au = c7
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16831196, 0)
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
func Fn3829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if ag == 17965940 {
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
	Fn4019(m, j, 17965940)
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
	bP = Fn9059(m, g, I, J, ai, ai, w)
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
	cf = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	cg = Fn4579(m, 24)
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
	cj = Fn4463(m, y, 8199, 24)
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
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	Q = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	co = Fn4462(m, Q, P, 7, 24)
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
	cs = Fn4537(m, 0, 4)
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
	cJ = Fn9052(m, g, n, o, R, aV, aV)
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
	cO = Fn9057(m, S)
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
	Fn4020(m, r, 16831287)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[49]))
	au = c7
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16831196, 0)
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
func Fn4212(m *base.Module, l0 int32) int32 {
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
	Fn7564(m, c)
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
	w = 17967856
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
	Fn4019(m, aa, w)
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
	Fn4020(m, t, az)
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
	bF = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn4467(m, c, f)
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
	bK = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn3993(m, af, 16995078, d)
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
	Fn4103(m, c)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[50]))
	aN = d4
	goto aY
aZ:
	bP = 0
	m.StepsLeft = b - 1
	Fn3993(m, aN, 16778589, bP)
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
	Fn3993(m, ah, 16995226, ak)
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
	bV = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bV
	ez = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	bW = Fn8605(m, ez)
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
	aZ = 2360
	a0 = al
	a1 = 2361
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
	b1 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b1
	a3 = b1
	a4 = a2
	goto bj
bk:
	m.StepsLeft = b - 1
	eZ = Fn4149(m, a3, aZ, a0, a1, ap)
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
	fl = Fn7567(m, au, R, S)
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
	be = 16825784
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
	fG = Fn4092(m, av, be)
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
	Fn4122(m, bg)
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
func Fn4385(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7564(m, c)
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
	db = *(*int32)(unsafe.Add(a, _consts[51]))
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
	de = Fn7939(m, 16856631, 7)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = aW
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
	dA = Fn8637(m, ag, aY, aZ, a0, a1, bL)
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
	d7 = Fn6094(m, o, 5, 16860765, 3377)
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
	eI = Fn3568(m, e)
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
	ao = *(*int32)(unsafe.Add(a, _consts[52]))
	if ao == n {
		q = e
		u = ao
		v = n
		w = E
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn3621(m)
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
	eN = Fn7542(m, e)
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
	eQ = Fn3575(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn3575(m, F)
	a = m.M
	b = m.StepsLeft
	ap = eR
	aq = eQ
	goto bk
bl:
	m.StepsLeft = b - 1
	eT = Fn7566(m, e, aq, ap)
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
	eW = Fn4284(m, q)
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
	eZ = Fn7572(m, ar)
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
	fy = Fn6094(m, r, 5, 16860765, 3377)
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
	fD = Fn7614(m, aw, Q)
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
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if fG != 0 {
		be = ci
		goto bQ
	}
	ay = ci
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn3993(m, ay, 16868051, 0)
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
	Fn3993(m, be, 16831979, 0)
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
	gl = Fn9729(m, S, U, 18890516, 18890520, co)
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
	gq = *(*int32)(unsafe.Add(a, _consts[53]))
	aI = T + 12
	aJ = gq
	goto b7
b8:
	m.StepsLeft = b - 1
	gs = Fn9748(m, aH, aI, 18890516, aJ)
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
		gw = *(*int32)(unsafe.Add(a, _consts[54]))
		aL = gw
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 44
	cw = bi
	goto cg
ce:
	m.StepsLeft = b - 1
	gy = Fn9721(m, aK, aL, bg, 0)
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
	if aP == 17967944 {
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
	Fn4019(m, aN, 17967944)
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
	Fn4103(m, c)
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
	gZ = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = gZ
	aR = gY
	goto as
at:
	g1 = m.G1
	if g1 == 2 {
		goto cl
	}
	aS = 16794187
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
	hh = Fn4099(m, aS, bv, bw)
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
	Fn4122(m, by)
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
	Fn4020(m, bA, 16798736)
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
func Fn4483(m *base.Module, l0 int32, l1 int32) {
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
	bx = Fn7475(m, x, l, n)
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
	Fn4660(m, A, B, z)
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
	Fn4013(m, 16892331, 0)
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
func Fn4485(m *base.Module, l0 int32) {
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
func Fn4750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cG = *(*int32)(unsafe.Add(a, _consts[55]))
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
	cJ = Fn6085(m, c, s, x)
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
	bd = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bd
	cP = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	be = Fn8587(m, cP)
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
	dc = Fn6057(m, t)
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
	df = Fn4463(m, aD, aa, Z)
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
	Fn4467(m, o, n)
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
	dn = Fn4746(m, o, t)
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
	Fn8509(m, ab, t)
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
	Fn8601(m, ah, 0, bB)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[56]))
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
	dM = Fn7939(m, 16778203, 8)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = aO
	goto aT
W:
	*(*int32)(unsafe.Add(a, _consts[57])) = ai
	aj = E + 8
	goto X
Y:
	bE = 1
	m.StepsLeft = b - 1
	dR = Fn3477(m, p, 18721520, bE, aj)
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
	dW = Fn6085(m, c, s, d)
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
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	bP = *(*int32)(unsafe.Add(a, _consts[31]))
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
	er = Fn4460(m, Q, A, ao, bS, ap, aS)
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
	Fn4461(m, q)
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
	cb = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cb
	eM = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	eN = Fn8587(m, eM)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	cg = a1 + 8
	e8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	e9 = Fn8588(m, e8)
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
	fd = Fn8769(m, aW, 3281, aX, aY, aZ)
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
	fs = Fn6085(m, c, s, T)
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
func Fn4958(m *base.Module, l0 int32) int32 {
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
		s = 18725124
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
	aA = 18726620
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
	s = 18725120
	goto c
V:
	l = G
	s = 18725116
	goto c
X:
	aA = 18725052
	goto Y
q:
	if H != 0 {
		p = d
		aV = H
		S = t
		aW = F
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aB
	I = aB
	goto r
s:
	aD = 0
	aE = 1
	m.StepsLeft = b - 1
	bz = Fn4459(m, I, t, 53274, aD, aE, 36)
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
	bU = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[59])))
	ac = bU << 2
	goto ao
aj:
	m.StepsLeft = b - 1
	bW = Fn4592(m, o)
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
	ah = 2789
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
	cv = Fn7479(m, ag, 4158, ak, ai, ak)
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
	cK = *(*int32)(unsafe.Add(a, _consts[60]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cK+17))))
	aY = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aY
	T = cL<<2 + 12
	U = f & -1677721601
	V = aX
	W = aY
	goto D
E:
	aZ = 1
	m.StepsLeft = b - 1
	cN = Fn4459(m, W, S, 53274, U, aZ, T)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn4467(m, q, w)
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
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	an = a2
	ao = am
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8087(m, an)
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
	cS = Fn4537(m, 8192, ap)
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
	de = *(*int32)(unsafe.Add(a, _consts[61]))
	av = de
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn4473(m, av, 24, 18084512)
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
	dM = Fn4021(m, C, 18084512)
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
	d7 = Fn8033(m, R, 2821, S)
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
	if aG == 18084512 {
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
	Fn4019(m, X, 18084512)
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
	Fn4020(m, i, 16782526)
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
	bG = *(*int32)(unsafe.Add(a, _consts[31]))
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
	if aN == 18084512 {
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
	Fn4019(m, ad, 18084512)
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
	Fn4020(m, j, 16782526)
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
	fy = Fn8033(m, ag, 2822, ah)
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
func Fn5027(m *base.Module, l0 int32) int32 {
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
	cg = Fn5279(m, z, o, 2)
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
	cm = Fn5257(m, S, e, c)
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
		cs = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8088(m)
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
	cS = Fn5023(m, X, W, aw)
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
	cV = 18890484
	*(*int32)(unsafe.Add(a, _consts[8])) = 6
	bl = cV
	goto aA
aC:
	aG = aB
	goto e
aE:
	cY = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16848498, 0)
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
	Fn8088(m)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[50]))
	aF = c5
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, aF, 17969328, 0)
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
	dl = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn3993(m, aa, 16986252, 0)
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
	dq = Fn5901(m, k)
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
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bx
	aM = bx
	aN = aL
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn8087(m, aM)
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
	dY = *(*int32)(unsafe.Add(a, _consts[50]))
	ae = dY
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 17969328, 0)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[50]))
	aP = d6
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3993(m, aP, 16848498, 0)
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
func Fn5074(m *base.Module, l0 int32) int32 {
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
	a7 = Fn5057(m, e)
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
	an = *(*int32)(unsafe.Add(a, _consts[31]))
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
	bB = Fn6534(m, H, J)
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
	bG = Fn4021(m, t, 18074828)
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
	ax = *(*int32)(unsafe.Add(a, _consts[31]))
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
	*(*int32)(unsafe.Add(a, _consts[8])) = bK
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
	Fn5054(m, b)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[63]))
	cm = *(*int64)(unsafe.Add(a, uint32(b3+192)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = cm
	R = b
	aF = P
	aG = u
	goto w
s:
	m.StepsLeft = d - 1
	b5 = Fn4592(m, 160)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn3996(m, e, 11)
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
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	fG = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = fG
	b0 = *(*int64)(unsafe.Add(a, _consts[65]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[51]))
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
	cP = Fn7939(m, 16856631, 7)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = ay
	goto aP
aA:
	bf = 0
	m.StepsLeft = b - 1
	cT = Fn8763(m, h, G, bf, bf, h)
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
	cX = Fn7606(m, T)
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
	c2 = Fn4283(m, U)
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
	dg = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	H = dh
	Y = bm
	goto v
w:
	m.StepsLeft = b - 1
	dj = Fn4459(m, Y, v, 11, 1610612736, 0, 16)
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
	dn = Fn5070(m, I, H, 67108864, 5, Z, 0)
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
	fH = Fn5928(m, f)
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
	dx = Fn4148(m, 2994, ac, J)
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
	aF = 2995
	aG = ad
	aH = 2992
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
	by = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = by
	aJ = by
	aK = aI
	goto aV
aW:
	m.StepsLeft = b - 1
	dX = Fn4149(m, aJ, aF, aG, aH, ae)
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
	Fn8601(m, K, bF, 3)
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
	ey = Fn5057(m, an)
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
	Fn6533(m)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = aV
	aX = eD
	aY = ao + 12
	goto bb
bc:
	m.StepsLeft = b - 1
	eF = Fn6536(m, aX, aY)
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
	Fn4013(m, 16905361, N)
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
	fh = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	a2 = fh
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4142(m, a2, L)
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
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bS = Fn5547(m, h, c, Q, n, o, p, aV)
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
	b1 = Fn5547(m, h, c, E, n, o, p, ao)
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
	b7 = Fn5526(m, h, c, U, n, o, p)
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
	cf = Fn5526(m, h, c, X, n, o, p)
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
	cl = Fn5547(m, h, c, Z, n, o, p, 0)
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
	cF = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[67])))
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
	Fn4013(m, 16907063, L)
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
	ax = 16962758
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
	dl = Fn5667(m, N)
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
	dn = Fn3992(m, aC, aD, ab, -1, bn, ax, O)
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
	Fn4467(m, N, l)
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
	Fn4161(m, l)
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
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bQ = Fn5428(m, Q)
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
	ca = *(*int32)(unsafe.Add(a, _consts[55]))
	ad = ca
	goto al
am:
	m.StepsLeft = b - 1
	cc = Fn4463(m, ad, 8, 40)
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
	ch = Fn7450(m, ar, 17968592, 0)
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
	Fn4469(m)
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
	cB = Fn4760(m, g, l)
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
	cF = Fn4775(m, g, l, 6)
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
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[68]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[69]))))
	bg = cR + 17974528
	bh = T + bf
	bi = aD + 17974288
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
	cW = Fn4760(m, g, k)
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
	c0 = Fn4775(m, g, k, bo)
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
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = 18085152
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
	Fn4019(m, z, f)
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
	Fn4020(m, c, aa)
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
	Fn3993(m, D, 16835347, l)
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
	Fn8027(m, o)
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
	i = 18085152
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
	Fn4019(m, J, i)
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
	Fn4020(m, d, al)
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
	Fn3993(m, O, 16835347, p)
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
	Fn8027(m, r)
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
	eb = *(*int32)(unsafe.Add(a, _consts[63]))
	if eb != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn9849(m, P)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ar + 16
	m.StepsLeft = b
	return 2
bc:
	be = *(*int32)(unsafe.Add(a, _consts[39]))
	if be == 0 {
		goto bd
	}
	s = be
be:
	if s == 0 {
		Q = s
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[71]))
	if ed != 0 {
		Q = s
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn4538(m, ee, P)
	a = m.M
	b = m.StepsLeft
	goto f
a:
	m.StepsLeft = b - 1
	ef = Fn4448(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ef, P)
	a = m.M
	b = m.StepsLeft
	goto f
bd:
	as = *(*int32)(unsafe.Add(a, _consts[31]))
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
func Fn5909(m *base.Module, l0 int32, l1 int32) int32 {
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
	c7 = *(*int32)(unsafe.Add(a, _consts[35]))
	Z = c7
	aa = be ^ L - be
	goto ag
ah:
	aC = 1
	m.StepsLeft = b - 1
	c9 = Fn3252(m, Z, aC, aC)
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
	dI = *(*int32)(unsafe.Add(a, _consts[35]))
	af = dI
	ag = bP ^ Q - bP
	goto aE
aF:
	aL = 1
	m.StepsLeft = b - 1
	dK = Fn3252(m, af, aL, aL)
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
	eh = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = eh
	aj = bZ ^ S - bZ
	goto aU
aV:
	aQ = 1
	m.StepsLeft = b - 1
	ej = Fn3252(m, ai, aQ, aQ)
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
	ez = Fn3329(m, R, ak)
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
	eU = *(*int32)(unsafe.Add(a, _consts[35]))
	ao = eU
	ap = cb ^ U - cb
	goto ba
bb:
	aV = 1
	m.StepsLeft = b - 1
	eW = Fn3252(m, ao, aV, aV)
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
	fb = Fn3315(m, aq, g)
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
	fx = *(*int32)(unsafe.Add(a, _consts[35]))
	au = fx
	av = cp ^ V - cp
	goto br
bs:
	a3 = 1
	m.StepsLeft = b - 1
	fz = Fn3252(m, au, a3, a3)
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
func Fn6126(m *base.Module, l0 int32) int32 {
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
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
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
	c9 = Fn8637(m, K, at, au, av, 10, be)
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
	dp = Fn8510(m, f)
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
	dv = *(*int32)(unsafe.Add(a, _consts[73]))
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
		C = 18725124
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
	bl = 18726620
aI:
	C = bl
	goto b
aG:
	C = 18725120
	goto b
aF:
	C = 18725116
	goto b
aH:
	bl = 18725052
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
	Fn3993(m, O, 16996220, P)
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
		D = 18725124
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
	bB = 18726620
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
	D = 18725120
	goto c
aL:
	D = 18725116
	goto c
aN:
	bB = 18725052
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
	d0 = Fn6056(m, aD)
	a = m.M
	b = m.StepsLeft
	U = d0
	V = 2
	aG = aF
	W = aF + 15
	goto aU
aV:
	m.StepsLeft = b - 1
	d2 = Fn8430(m, U, W, 4644)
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
	d7 = Fn7560(m, X)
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
	aI = 16835107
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
	eF = Fn7558(m, 120)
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
	Fn7445(m, w, aO, aI, ab)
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
	af = 3502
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
	fg = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	aR = fg
	goto bq
br:
	aS = 0
	m.StepsLeft = b - 1
	fi = Fn8127(m, af, aP, aS, aQ, aS, aR)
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
		x = 18725124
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
	b6 = 18726620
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
	x = 18725120
	goto d
bw:
	x = 18725116
	goto d
by:
	b6 = 18725052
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
	fR = Fn6056(m, aW)
	a = m.M
	b = m.StepsLeft
	ak = fR
	al = 2
	aZ = aY
	am = aY + 15
	goto bF
bG:
	m.StepsLeft = b - 1
	fT = Fn8430(m, ak, am, 4644)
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
	fY = Fn7560(m, an)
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
	a1 = 16941092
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
	gx = Fn7558(m, 120)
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
	Fn7445(m, y, a7, a1, aq)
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
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8228(m, w, af, aM)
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
	da = Fn8053(m)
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
	cw = Fn6635(m, f, D)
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
	cB = Fn6636(m, d, f, e)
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
	db = Fn8053(m)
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
	cJ = Fn6635(m, f, D)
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
	cN = Fn6635(m, f, D)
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
	cS = *(*int32)(unsafe.Add(a, _consts[74]))
	ap = cS
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16787597, 0)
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
func Fn7088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn9851(m, aB, l)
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
	G = Fn9851(m, aO, s)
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
	D = Fn9851(m, aL, C)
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
	B = Fn9851(m, aJ, A)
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
	x = Fn9851(m, aE, w)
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
func Fn7229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = 16856117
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
	aB = 16785959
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
	cD = Fn7228(m, ae, ad, z, ag)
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
func Fn7347(m *base.Module, l0 int32, l1 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, _consts[75]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn6075(m, c, R)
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
	aB = base.B2i32(B == 18081180)
	if B == 18081180 {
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
	Fn4019(m, t, 18081180)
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
	if V == 18081180 {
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
	Fn4019(m, U, 18081180)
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
	if X == 18081180 {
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
	Fn4019(m, E, 18081180)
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
	Fn7304(m, d, 4109, Y)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16796372, 0)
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
	Fn4020(m, z, 16796388)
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
	Fn4020(m, A, 16796388)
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
	Fn4020(m, au, 16796388)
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
func Fn7354(m *base.Module, l0 int32, l1 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, _consts[75]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn6075(m, c, R)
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
	aB = base.B2i32(B == 18081180)
	if B == 18081180 {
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
	Fn4019(m, t, 18081180)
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
	if V == 18081180 {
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
	Fn4019(m, U, 18081180)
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
	if X == 18081180 {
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
	Fn4019(m, E, 18081180)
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
	Fn7304(m, d, 4109, Y)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16796372, 0)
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
	Fn4020(m, z, 16796388)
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
	Fn4020(m, A, 16796388)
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
	Fn4020(m, au, 16796388)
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
func Fn7557(m *base.Module, l0 int32, l1 int32) int32 {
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
	cx = Fn3568(m, c)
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
	cA = *(*int32)(unsafe.Add(a, _consts[46]))
	if cA <= a6 {
		aC = 0
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[47])))
	aC = cB
f:
	a7 = aC + 12
	cC = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cC
	goto D
F:
	bb = *(*int32)(unsafe.Add(a, _consts[31]))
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
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	c4 = Fn4460(m, ab, Y, Z, bh, aa, aK)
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
	Fn4461(m, i)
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
	ds = Fn3568(m, c)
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
	dv = *(*int32)(unsafe.Add(a, _consts[46]))
	if dv <= bI {
		aM = 0
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[47])))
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
	dC = Fn3568(m, c)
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
	dI = Fn3597(m, d, D)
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
	bM = *(*int32)(unsafe.Add(a, _consts[31]))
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
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	eb = Fn4460(m, at, aq, ar, bR, as, aT)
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
	Fn4461(m, j)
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
	Fn7587(m, E, L, H)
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
func Fn7590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cQ = *(*int32)(unsafe.Add(a, _consts[2]))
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
	dd = Fn8478(m, k)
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
	dh = Fn8508(m, aL, aH)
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
	dA = Fn3568(m, c)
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
	dD = *(*int32)(unsafe.Add(a, _consts[46]))
	if dD <= bx {
		aQ = 0
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bx<<4)+uint32(_consts[47])))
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
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	d7 = Fn4460(m, aj, ag, ah, bH, ai, aZ)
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
	Fn4461(m, o)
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
	ev = Fn3568(m, c)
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
	ey = *(*int32)(unsafe.Add(a, _consts[46]))
	if ey <= b4 {
		a1 = 0
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b4<<4)+uint32(_consts[47])))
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
	eF = Fn3568(m, c)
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
	eK = Fn3597(m, d, U)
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
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	fc = Fn4460(m, aB, ay, az, ce, aA, a7)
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
	Fn4461(m, p)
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
	Fn7587(m, G, W, X)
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
func Fn7772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4105(m, d)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[76]))
	W = b2
	goto T
U:
	aE = 0
	m.StepsLeft = b - 1
	Fn3993(m, W, 16901375, aE)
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
	Fn7564(m, j)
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
	Fn4103(m, j)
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
	cU = Fn7843(m, f, T)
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
	di = Fn7665(m, e, D)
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
	Fn7531(m, c)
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
	dN = Fn3568(m, c)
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
	dQ = Fn3575(m, af)
	a = m.M
	b = m.StepsLeft
	a6 = dQ + 12
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = a6
	a8 = dR
	goto be
bg:
	m.StepsLeft = b - 1
	Fn7521(m, c, N, 0, ah)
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
	ed = Fn3568(m, e)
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
	eg = *(*int32)(unsafe.Add(a, _consts[46]))
	if eg <= bk {
		aq = 0
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[47])))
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
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cd = Fn6956(m, Q, al, am, an, aQ, aR)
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
	z = *(*int32)(unsafe.Add(a, _consts[31]))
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
	c0 = Fn6944(m, S, at)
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
	dk = Fn6094(m, x, 5, 16860765, 3377)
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
	dp = Fn3600(m, c, q)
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
	Fn7653(m, c, p, H, q, 0, I)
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
	dM = Fn3597(m, J, bl)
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
	dS = Fn3597(m, V, aD)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[77]))
	W = d7
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16902431, 0)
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
	ec = *(*int32)(unsafe.Add(a, _consts[77]))
	ab = ec
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16832353, n)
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
	eh = *(*int32)(unsafe.Add(a, _consts[77]))
	ah = eh
	ai = n + 16
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16902469, ai)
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
	em = *(*int32)(unsafe.Add(a, _consts[76]))
	aM = em
	goto am
an:
	m.StepsLeft = b - 1
	Fn3993(m, aM, 16901710, 0)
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
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = Fn3568(m, d)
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
	bt = *(*int32)(unsafe.Add(a, _consts[46]))
	if bt <= aB {
		ad = 0
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[47])))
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
	bz = Fn7540(m, P, R, Q)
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
	bG = Fn7602(m, d)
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
	bK = Fn7105(m, c, e, v, v)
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
	bQ = Fn3611(m, E, f, 0, c)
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
	bU = Fn7105(m, c, e, x, f)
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
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[78]))))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[79]))
	Y = b5
	Z = s + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16816346, Z)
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
	cb = *(*int32)(unsafe.Add(a, _consts[79]))
	aq = cb
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16813831, s)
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
func Fn7883(m *base.Module, l0 int32, l1 int32) int32 {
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
	da = Fn7881(m, r, w)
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
	ae = 4342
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
	Fn3399(m, q, 4721, ae)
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
	Fn3996(m, q, 2)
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
	dB = *(*int32)(unsafe.Add(a, _consts[73]))
	aN = dB
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, aN, 16803866, 0)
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
	aQ = 3491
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
	d7 = Fn3433(m, ai, bV, 10)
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
	ea = Fn7940(m, R)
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
	Fn8682(m, ak, aS, aQ, aR, bX)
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
	S = 16913198
	aW = 3491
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
	eG = Fn3433(m, an, bZ, 10)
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
	eJ = Fn7940(m, S)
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
	Fn8682(m, ap, aY, aW, aX, b1)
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
	T = 16805408
	a2 = 4343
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
	ff = Fn3433(m, as, b4, 10)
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
	fi = Fn7940(m, T)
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
	Fn8682(m, au, a4, a2, a3, b6)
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
	a8 = 4344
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
	fO = Fn3433(m, ax, b9, 10)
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
	fR = Fn7940(m, U)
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
	Fn8682(m, az, ba, a8, a9, cb)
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
	V = 16938470
	be = 4345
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
	gn = Fn3433(m, aC, ce, 10)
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
	gr = Fn7940(m, V)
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
	Fn8682(m, aE, bg, be, bf, cg)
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
	gN = Fn7932(m, L)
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
	g8 = *(*int32)(unsafe.Add(a, _consts[35]))
	aH = g8
	aI = cw ^ W - cw
	goto bF
bG:
	br = 1
	m.StepsLeft = b - 1
	ha = Fn3252(m, aH, br, br)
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
	hq = Fn7932(m, L)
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
	Fn8683(m, bv, bw, 9, bz, by)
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
	h0 = Fn7929(m, N)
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
	h4 = Fn7945(m, P)
	a = m.M
	b = m.StepsLeft
	cH = h4
	goto bZ
af:
	m.StepsLeft = b - 1
	h6 = Fn7932(m, aJ)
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
	Fn8683(m, bB, bC, 9, bF, bE)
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
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = as
	bi = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bj = Fn8587(m, bi)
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
	bC = Fn4745(m, k, L)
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
	bI = Fn4745(m, q, ab)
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
	bY = Fn7904(m, c)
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
	Fn7564(m, d)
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
	cq = Fn6094(m, h, 8, 16857692, 3409)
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
	Fn4734(m, o, 2630, w)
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
	Fn4734(m, o, 2631, d)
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
	Fn4103(m, d)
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
		C = 18725124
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
	aR = 18726620
aN:
	C = aR
	goto c
aL:
	C = 18725120
	goto c
aK:
	C = 18725116
	goto c
aM:
	aR = 18725052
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
	cR = Fn6086(m, ai, R, S, ai)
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
	Fn8601(m, T, aX, aX)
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
func Fn8031(m *base.Module, l0 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ca = *(*int32)(unsafe.Add(a, _consts[80]))
	I = ca
	J = ad
	goto W
X:
	aL = 1
	m.StepsLeft = b - 1
	cc = Fn8625(m, ac, I, aL, J)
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
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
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
	cO = *(*int32)(unsafe.Add(a, _consts[81]))
	O = cO
	P = N
	goto ak
al:
	m.StepsLeft = b - 1
	cQ = Fn8625(m, ai, O, 2, P)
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
	Fn8084(m, y, a0)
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
	Fn8228(m, j, an, a7)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	d5 = Fn8053(m)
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
	dM = Fn8086(m, C, ay, 0)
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
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7564(m, d)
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
	if ak == 18085776 {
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
	Fn4019(m, O, 18085776)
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
	Fn4020(m, r, 16877298)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	c2 = Fn6057(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	aG = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3993(m, aG, 16996195, L)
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
	aM = 18664804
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
	dD = Fn9710(m, ap, 1, aO)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = aP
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
		d8 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	ea = Fn3252(m, at, 2, bx)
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
	Fn8211(m, V, W, A)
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
	Fn8212(m, au, av, aw)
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
	Fn4467(m, d, w)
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
	eE = Fn8293(m, d, ag)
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
	Fn4103(m, d)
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
	eL = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = eL
	goto aj
ak:
	eN = m.G1
	if eN == 2 {
		goto bq
	}
	az = aU
	aV = 16877050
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
	e2 = Fn4092(m, az, aV)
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
	Fn4122(m, aX)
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
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cN = Fn8551(m, t, a0)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[48]))
	at = c6
	goto aO
aP:
	m.StepsLeft = b - 1
	c8 = Fn3063(m, at, R)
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
	dE = *(*int32)(unsafe.Add(a, _consts[48]))
	aw = dE
	goto aY
aZ:
	m.StepsLeft = b - 1
	dG = Fn3063(m, aw, S)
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
	ay = 4680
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
	ec = Fn7482(m, F, 2616, aA)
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
	eg = *(*int32)(unsafe.Add(a, _consts[76]))
	aE = eg
	goto be
bf:
	m.StepsLeft = b - 1
	Fn3993(m, aE, 16841846, 0)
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
	Fn4615(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, e)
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
	eS = *(*int32)(unsafe.Add(a, _consts[82]))
	U = eS
	V = bu
	goto bs
bt:
	if U == 0 {
		goto bz
	}
	eU = *(*int32)(unsafe.Add(a, _consts[83]))
	if eU == 0 {
		aJ = U
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bv
	W = bv
	goto bu
bz:
	aJ = 18709248
	goto i
bv:
	m.StepsLeft = b - 1
	eW = Fn8865(m, W)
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
	fg = Fn7464(m, G, Y, H)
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
	fE = *(*int32)(unsafe.Add(a, _consts[48]))
	aM = fE
	goto bH
bI:
	m.StepsLeft = b - 1
	fG = Fn3063(m, aM, ae)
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
	fV = *(*int32)(unsafe.Add(a, _consts[39]))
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
	bU = *(*int32)(unsafe.Add(a, _consts[63]))
	bV = *(*int32)(unsafe.Add(a, _consts[39]))
	if bV != 0 {
		ak = bV
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[39]))
	if b3 != 0 {
		aP = b3
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9086(m, aQ, am, aj)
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
	gR = *(*int32)(unsafe.Add(a, _consts[48]))
	aR = gR
	goto b3
b4:
	m.StepsLeft = b - 1
	gT = Fn3063(m, aR, ao)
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
	Fn7978(m, o, 4681, K)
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
	ch = *(*int32)(unsafe.Add(a, _consts[39]))
	if ch != 0 {
		L = ch
		N = A
		B = K
		O = q
		P = r
		goto b
	}
	ci = u + 8
	ap = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn8601(m, aT, 0, cp)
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
func Fn8579(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bM = *(*int32)(unsafe.Add(a, _consts[82]))
	H = bM
	I = az
	goto au
av:
	if H == 0 {
		goto aB
	}
	bO = *(*int32)(unsafe.Add(a, _consts[83]))
	if bO == 0 {
		ab = H
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	J = aA
	goto aw
aB:
	ab = 18709248
	goto h
ax:
	m.StepsLeft = b - 1
	bQ = Fn8865(m, J)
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
	b6 = Fn3392(m, c, q)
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
	Fn4467(m, c, o)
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
	cx = *(*int32)(unsafe.Add(a, _consts[82]))
	O = cx
	P = aP
	goto aK
aL:
	if O == 0 {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, _consts[83]))
	if cz == 0 {
		am = O
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aQ
	Q = aQ
	goto aM
aR:
	am = 18709248
	goto j
aN:
	m.StepsLeft = b - 1
	cB = Fn8865(m, Q)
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
	cU = Fn7464(m, B, S, C)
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
	Fn7978(m, s, 4685, u)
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
	c8 = Fn3077(m, D, o)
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
	Fn7978(m, s, 4685, u)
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
	Fn3095(m, aq, E)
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
func Fn8627(m *base.Module, l0 int32, l1 int32) int32 {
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
	ck = *(*int32)(unsafe.Add(a, _consts[82]))
	K = ck
	L = aW
	goto aw
ax:
	if K == 0 {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, _consts[83]))
	if cm == 0 {
		at = K
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	N = aX
	goto ay
aD:
	at = 18709248
	goto h
az:
	m.StepsLeft = c - 1
	co = Fn8865(m, N)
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
	cI = Fn7464(m, A, Q, B)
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
	de = *(*int32)(unsafe.Add(a, _consts[82]))
	Y = de
	Z = br
	goto aO
aP:
	if Y == 0 {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, _consts[83]))
	if dg == 0 {
		aE = Y
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bs
	aa = bs
	goto aQ
aV:
	aE = 18709248
	goto l
aR:
	m.StepsLeft = c - 1
	di = Fn8865(m, aa)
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
	dD = Fn7464(m, D, ad, E)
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
func Fn8634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, _consts[84]))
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
	bB = Fn8604(m, h, u, T, aB)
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
	bF = Fn6417(m, v)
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
	bY = Fn8013(m, ad, 0)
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
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	ao = aV
	goto W
X:
	aX = 1
	m.StepsLeft = e - 1
	Fn8597(m, ao, aX)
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
func Fn8807(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[31]))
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
	do = *(*int32)(unsafe.Add(a, _consts[55]))
	ag = do
	goto ak
al:
	m.StepsLeft = b - 1
	dq = Fn4463(m, ag, 8, 40)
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
	dv = Fn7450(m, aT, 17968592, 0)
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
	Fn4469(m)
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
	dU = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	bU = dU
	goto at
I:
	m.StepsLeft = b - 1
	dW = Fn4749(m, e, ao, 4761, 0)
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
	ez = Fn7954(m, n)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	eA = Fn6412(m, n)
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
	eC = Fn7945(m, n)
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
	eE = Fn4749(m, bb, ba, 4761, cr)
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
	eX = Fn4785(m, e)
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
	Fn7564(m, d)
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
	Fn4734(m, d, 2624, 0)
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
		Fn7459(m, cE)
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
	Fn7491(m, aF)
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
	Fn4103(m, d)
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
func Fn8859(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ca = *(*int32)(unsafe.Add(a, _consts[82]))
	x = ca
	y = az
	goto ap
aq:
	if x == 0 {
		goto aw
	}
	cc = *(*int32)(unsafe.Add(a, _consts[83]))
	if cc == 0 {
		W = x
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	z = aA
	goto ar
aw:
	W = 18709248
	goto h
as:
	m.StepsLeft = b - 1
	ce = Fn8865(m, z)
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
	cy = Fn7464(m, Y, A, Z)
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
	cW = *(*int32)(unsafe.Add(a, _consts[85]))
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
	cY = Fn7467(m, D, t, N)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[86]))
	E = c1
	goto B
C:
	m.StepsLeft = b - 1
	c3 = Fn7467(m, E, f, 6)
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
	Fn4013(m, 16818425, p)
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
func Fn8863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[31]))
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
	bZ = Fn5656(m, H, ae, af, ag, aj, ah, aj, ai, 18691296, 2)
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
	cd = *(*int32)(unsafe.Add(a, _consts[87]))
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
	cw = Fn4463(m, am, I, an)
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
	Fn4467(m, e, f)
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
	cU = Fn8590(m, L, 2, as, e, as, as)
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
	c8 = Fn8013(m, S, 0)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	au = a8
	goto aw
ax:
	ba = 1
	m.StepsLeft = b - 1
	Fn8597(m, au, ba)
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
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a7 = Fn8918(m, k, c, n, o, e, h)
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
	Fn8919(m, k, g, c, p, e, h)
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
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	J = az
	goto H
I:
	aB = 1
	m.StepsLeft = b - 1
	Fn8597(m, J, aB)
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
func Fn8924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cU = Fn3063(m, a0, N)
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
	du = Fn3078(m, d, E)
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
	Fn3067(m, d, P, E, ak, an)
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
	d4 = Fn3078(m, e, H)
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
	Fn3067(m, e, Q, H, ar, au)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b7
	aQ = b7
	goto aI
aJ:
	b9 = 1
	m.StepsLeft = b - 1
	Fn8597(m, aQ, b9)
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
